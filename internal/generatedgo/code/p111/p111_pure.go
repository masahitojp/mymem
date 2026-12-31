package p111

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p110"
	"sync/atomic"
	p "unsafe"
)

func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aA, aB, aC, aD, aE, aF, aG, L, aH, o, aI, aJ, aK, N, aL i
	var aM, aN, aO, aP, aQ, O, aR, aS, aT, aU, P, aV, aW, aX, aY, aZ i
	var Q, R, a0, S, a1, a2, T, a3, V, a4, a5, a6, W, a7, a8, a9 i
	var X, ba, bb, bc, bd, be, Y, Z, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, aa, bw, ab, bx, d, f, by i
	var bz, bA, bB, ac, ad, q, r, ae, af, ag, s, t, bC, w, bD, bE i
	var e, bF, x, bG, g, y, z, ah, bH, bI, ai, A, aj, ak, al, bJ i
	var C, D, h, am, bK, bL, E, bM, an, bN, bO, bP, bQ, bR, j, bS i
	var l, ao, bT, bU, F, ap, bV, bW, aq, bX, bY, ar, bZ, G, J, n i
	var as, b0, b1, K, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd i
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct i
	var cu, cv, cw, cx, cy, cz, at, cA, au, cB, av, cC, aw, cD, cE, ax i
	var cF, cG, cH, ay, cI, cJ, az, cK, cL, cM, b i
	c = 0
	if l0 == c {
		b = c
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aA != 0 {
		b = c
		goto b
	}
	switch l1 + -55 {
	case 0:
		goto l
	case 1, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 39, 40, 41, 44, 45, 55, 57, 58, 59, 64, 65, 66, 67, 68, 69, 70, 71, 73, 74, 75, 76, 81, 84:
		b = c
		goto b
	case 2:
		goto m
	case 10:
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
	case 33:
		goto u
	case 34:
		goto v
	case 35:
		goto w
	case 36:
		goto x
	case 37:
		goto y
	case 38:
		goto z
	case 42:
		goto A
	case 43:
		goto B
	case 46:
		goto C
	case 47:
		goto D
	case 48:
		goto E
	case 49:
		goto F
	case 50:
		goto G
	case 51:
		goto H
	case 52:
		goto I
	case 53:
		goto J
	case 54:
		goto K
	case 56:
		goto L
	case 60:
		goto M
	case 61:
		goto N
	case 62:
		goto O
	case 63:
		goto P
	case 72:
		goto Q
	case 77:
		goto R
	case 78:
		goto S
	case 79:
		goto T
	case 80:
		goto U
	case 82:
		goto V
	case 83:
		goto W
	case 85:
		goto X
	case 86:
		goto Y
	default:
	}
	switch l1 + -3 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		b = c
	case 3:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	case 9:
		goto ae
	case 10:
		goto af
	case 13:
		goto ag
	}
b:
	return b
c:
	b = 1
	goto b
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4))) = l3
	goto c
U:
	if l3 == 0 {
		goto ah
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = cL
ah:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2136, 4)))
	return cM
L:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2124, 4)))
	if az == 0 {
		b = c
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = az
	cK = *I(p.Add(a, v(u(l0))+2120))
	return cK
S:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if cH == 0 {
		b = c
		goto b
	}
	ay = *I(p.Add(a, v(u(l0))+608))
	if ay == 0 {
		b = c
		goto b
	}
	cI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ay, i(28), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < cI) == 0 {
		b = c
		goto b
	}
	cJ = *I(p.Add(a, v(u(l0))+608))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = cJ
	goto c
K:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if cE == 0 {
		b = c
		goto b
	}
	ax = *I(p.Add(a, v(u(l0))+916))
	if ax == 0 {
		b = c
		goto b
	}
	cF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ax, i(28), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < cF) == 0 {
		b = c
		goto b
	}
	cG = *I(p.Add(a, v(u(l0))+916))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = cG
	goto c
R:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	if aw == 0 {
		b = c
		goto b
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = cD
	goto c
X:
	if l3 == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	if av == 0 {
		b = c
		goto b
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = cC
	goto c
J:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	if au == 0 {
		b = c
		goto b
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = cB
	goto c
Y:
	if l3 == 0 {
		b = c
		goto b
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	if at == 0 {
		b = c
		goto b
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = cA
	goto c
W:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = cz
	return 1
V:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = cx
	return 1
I:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	cu = Fn216(m, ct, l3, 1, l2)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	return cu
H:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	cr = Fn216(m, cq, l3, 0, l2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	return cr
G:
	co = Fn215(m, l0, 0, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	return co
F:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if ck == 0 {
		b = c
		goto b
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	cm = Fn150(m, cl, l3, l2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	return cm
E:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if cg != 0 {
		b = c
		goto b
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	if ch == 0 {
		b = c
		goto b
	}
	if l3 == 0 {
		goto ai
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ci
ai:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 648, 4)))
	return cj
D:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	ce = Fn548(m, cc, cd, l3, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	return ce
C:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	ca = Fn552(m, b9, l3, l2, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	return ca
B:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	b7 = Fn548(m, b5, b6, l3, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	return b7
A:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	b3 = Fn552(m, b2, l3, l2, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	return b3
T:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 116, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 40, 1))))
	if bW&8 != 0 {
		goto d
	}
	aq = *I(p.Add(a, u(ap)))
	if aq < 772 {
		goto d
	}
	if aq == 65536 {
		goto d
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 913, 1))))
	if bX == 0 {
		goto d
	}
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 914, 2))))
	G = bY
f:
	J = G & 65535
	if J != 0 {
		goto aj
	}
	K = 0
g:
	return K
z:
	j = Fn506(m, l0, l2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if l2 == -1 {
		b = j
		goto b
	}
	if j != 0 {
		goto ak
	}
	F = 0
h:
	return F
y:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bQ = Fn509(m, bP, l0+2132, l0+2128, l0+2148, l0+2144, l0+2156, l0+2152, l3)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	return bQ
x:
	bN = Fn508(m, l0+2132, l0+2128, l0+2148, l0+2144, l0+2156, l0+2152, l3, l2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	return bN
w:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if bF == 0 {
		b = c
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2136, 4)))
	if l3 == 0 {
		b = x
		goto b
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2140, 4)))
	g = bG
	y = x
	z = l3
al:
	if y == 0 {
		b = x
		goto b
	}
	ah = *I(p.Add(a, v(u(l0))+4))
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 848, 4)))
	ai = bI + 1
	A = 16
am:
	aj = ai + -1
	if aj != 0 {
		goto an
	}
	C = 0
ao:
	if C == 0 {
		goto ap
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 2))))
	if D != 0 {
		goto aq
	}
	E = 0
i:
	an = E
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = an
	g = g + 2
	y = y + -1
	z = z + 4
	goto al
O:
	if l2 != 3 {
		goto as
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if bv == 0 {
		b = c
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if aa == 0 {
		b = c
		goto b
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 1))))
	if bw&68 == 0 {
		goto at
	}
	return 2
N:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	bt = Fn192(m, bs, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	return bt
M:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = br
	goto c
v:
	if l2 == 0 {
		goto au
	}
	bl = Fn191(m, l0, 0, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	return bl
u:
	if l2 == 0 {
		goto av
	}
	bh = Fn189(m, l0, 0, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	return bh
t:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2096, 4)))
	Fn3734(m, bf, 531707, 4093)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2100, 4))) = l2
	*I(p.Add(a, v(u(l0))+2096)) = l3
	goto c
s:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2096, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = be
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2100, 4)))
	if Y < 1 {
		goto aw
	}
	Z = Y
ax:
	return Z
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2088, 4))) = l3
	goto c
q:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2088, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bd
	goto c
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2092, 4))) = l3
	goto c
o:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2092, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bc
	goto c
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2072, 4))) = l2
	goto c
Q:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2072, 4)))
	return bb
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2064, 4))) = l3
	goto c
l:
	if l2 != 0 {
		goto ay
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2068, 4)))
	Fn3734(m, aY, 531707, 4031)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+2068)) = Q
	R = 1
	if l3 == Q {
		b = R
		goto b
	}
	a0 = Fn9478(m, l3)
	a = m.M
	S = -256
	if u(S) < u(a0+S) {
		goto az
	}
	Fn2571(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2573(m, 531707, 4039, 305109)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 20, 319, T, T)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	return 0
aa:
	if l3 != 0 {
		goto aA
	}
	Fn2571(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn2573(m, 531707, 4007, 305109)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 20, 786690, P, P)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return 0
P:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4))) = l2
	goto c
ab:
	Fn2571(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn2573(m, 531707, 3997, 305109)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 20, 786689, O, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	return 0
Z:
	if l3 != 0 {
		goto aB
	}
	Fn2571(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn2573(m, 531707, 3982, 305109)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 20, 786690, L, L)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return 0
af:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	return aE
ae:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	return aD
ad:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	*I(p.Add(a, v(u(l0))+324)) = 0
	return aC
ac:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	return aB
aB:
	o = Fn599(m, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if o != 0 {
		goto aC
	}
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 531707, 3987, 305109)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 20, 524293, N, N)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		return 0
	}
a:
	return 0
aC:
	aM = Fn379(m, l0, o)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto c
	}
	Fn3229(m, o)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return 0
aA:
	aW = Fn600(m, l0+2132, l0+2128, l0+2148, l0+2144, l0+2156, l0+2152, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return aW
ay:
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 531707, 4047, 305109)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 20, 320, X, X)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return 0
az:
	V = Fn3747(m, l3, 531707, 4042)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2068)) = V
	if V != 0 {
		b = R
		goto b
	}
	Fn2571(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn2573(m, 531707, 4043, 305109)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 20, 786691, W, W)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	return 0
aw:
	Z = -1
	goto ax
av:
	bj = Fn188(m, l0, 0, l3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	return bj
au:
	bn = Fn190(m, l0, 0, l3)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	return bn
as:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	f = 0
	if d == f {
		e = f
		goto e
	}
	switch l2 + -1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
		e = f
	}
e:
	return e
at:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	if ab == 0 {
		b = c
		goto b
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4))) = ab
	goto c
j:
	ae = 0
	af = q - r
	if u(q) < u(af) {
		goto aF
	}
	ag = af
aG:
	s = ag
	t = r * 20
aH:
	if s == 0 {
		e = ae
		goto e
	}
	bC = *I(p.Add(a, v(u(d))+20))
	w = bC + t
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bD == 0 {
		goto k
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	if bE == 0 {
		goto k
	}
	*I(p.Add(a, u(d))) = w
	e = 1
	goto e
aE:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	bB = base.I32_div_s(bz-bA, i(20))
	ac = bB + 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if u(ad) <= u(ac) {
		e = f
		goto e
	}
	q = ad
	r = ac
	goto j
aD:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	q = by
	r = 0
	goto j
aF:
	ag = ae
	goto aG
k:
	s = s + -1
	t = t + 20
	goto aH
ap:
	bM = i(*H(p.Add(a, u(g))))
	an = bM | 16777216
	goto ar
aI:
	C = ak + al + -56
	goto ao
an:
	ak = *I(p.Add(a, v(u(ah))+844))
	al = A + 40
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak+A)), 0, 2))))
	if bJ != bH {
		ai = aj
		A = al
		goto am
	}
	goto aI
aq:
	h = -368
aJ:
	am = h + 8
	if am == 0 {
		goto aK
	}
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+i(k[0]))), 0, 2))))
	if bK != D {
		h = am
		goto aJ
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[1]))), 0, 4)))
	E = bL
	goto i
aK:
	E = D | 16777216
	goto i
ak:
	l = -368
aL:
	ao = l + 8
	if ao == 0 {
		goto aM
	}
	bT = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+i(k[0]))), 0, 2))))
	if bT != j {
		l = ao
		goto aL
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[1]))), 0, 4)))
	F = bU
	goto h
aM:
	F = j | 16777216
	goto h
d:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if ar == 0 {
		G = 0
		goto f
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 716, 4)))
	G = bZ
	goto f
aj:
	n = -368
aN:
	as = n + 8
	if as == 0 {
		goto aO
	}
	b0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+i(k[0]))), 0, 2))))
	if b0 != J {
		n = as
		goto aN
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[1]))), 0, 4)))
	K = b1
	goto g
aO:
	K = J | 16777216
	goto g
}
func Fn583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, bg, b, o, N, O, bh, w, bi, P, bj, bk, bl, Q, bm, bn i
	var R, bo, bp, x, bq, br, bs, S, bt, bu, f, bv, bw, T, bx, by i
	var bz, bA, U, bB, V, W, q, bC, y, X, z, A, bD, bE, B, bF i
	var h, bG, bH, bI, Y, bJ, bK, Z, bL, j, bM, bN, bO, bP, bQ, bR i
	var bS, bT, bU, aa, bV, bW, r, bX, ab, ac, bY, bZ, b0, b1, ad, b2 i
	var b3, b4, C, ae, b5, b6, af, b7, ag, ah, b8, b9, ca, D, cb, ai i
	var aj, cc, cd, ak, ce, al, am, cf, cg, ch, E, ci, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, F, aP, G, s, H, aQ, aR, aS i
	var aT, aU, aV, J, c, cj, ck, aW, cl, aX, cm, cn, co, aY, cp, cq i
	var cr, cs, K, ct, cu, aZ, cv, a0, a1, cw, cx, g, a2, cy, cz, cA i
	var cB, a3, cC, cD, a4, cE, a5, a6, a7, cF, cG, cH, cI, cJ, cK, k i
	var t, cL, cM, cN, cO, a8, cP, a9, cQ, cR, cS, cT, cU, cV, cW, cX i
	var ba, bb, cY, cZ, c0, c1, L, c2, c3, c4, c5, c6, c7, d, e, bc i
	var bd, c8, be, c9, da, db, dc, l, dd, de, bf, df i
	n = 0
	bg = m.G0
	b = bg - 256
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4))) = b + 240
	*I(p.Add(a, v(u(b))+28)) = n
	*I(p.Add(a, v(u(b))+24)) = n
	*I(p.Add(a, v(u(b))+20)) = n
	*I(p.Add(a, v(u(b))+16)) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(b))+8)) = 16
	N = 18
	if l1&N == N {
		goto p
	}
	O = 33
	if l1&O != O {
		goto q
	}
p:
	if l1&64 == 0 {
		goto r
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 708, 4)))
	bi = *I(p.Add(a, v(u(l0))+288))
	P = Fn1277(m, bi, 3, 0, b+160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 0 < P {
		goto s
	}
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 530835, 530, 374399)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Q = 0
	Fn863(m, l0, 80, 332, Q, Q)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	bc = 0
t:
	bd = *I(p.Add(a, v(u(b))+20))
	if bd != 0 {
		goto u
	}
	be = 0
v:
	if be&2097152 != 0 {
		goto w
	}
	c9 = *I(p.Add(a, v(u(b))+24))
	Fn260(m, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
w:
	db = *I(p.Add(a, v(u(b))+20))
	Fn261(m, db)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	l = bc
d:
	Fn3737(m, b+160, 64)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn3737(m, b+96, 64)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(b))+236))
	if bf == b+240 {
		goto x
	}
	Fn3734(m, bf, 530835, 767)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
x:
	m.G0 = b + 256
	return l
b:
	if e == 0 {
		l = d
		goto d
	}
	bc = d
	goto t
h:
	c = l1 & 64
	if c != 0 {
		K = aP
		goto y
	}
	cj = *I(p.Add(a, v(u(l0))+4))
	ck = Fn167(m, l0)
	a = m.M
	aW = ck & 255
	if 13 < u(aW) {
		aX = 0
		goto z
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(cj+aW<<2)), 716, 4)))
	aX = cl
z:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 4)))
	*I(p.Add(a, v(u(b))+20)) = cm
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 668, 4)))
	*I(p.Add(a, v(u(b))+24)) = cn
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 672, 4)))
	*I(p.Add(a, v(u(b))+16)) = co
	aY = 0
	cp = Fn139(m, l0, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		l = aY
		goto d
	}
	cr = Fn359(m, l0, b+32, 64, b+28)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		l = aY
		goto d
	}
	K = aX
y:
	if G == 0 {
		goto i
	}
	ct = *I(p.Add(a, v(u(l0))+4))
	cu = Fn167(m, l0)
	a = m.M
	aZ = cu & 255
	if 13 < u(aZ) {
		a0 = 0
		goto A
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(ct+aZ<<2)), 716, 4)))
	a0 = cv
A:
	a1 = *I(p.Add(a, v(u(b))+28))
	cw = Fn571(m, l0, a0, s, 9372786, 10, b+32, a1, l0+1192, a1, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto i
	}
	d = 0
	e = c
	goto b
j:
	F = 0
	aP = F
	G = aH
	s = aI
	H = aJ
	aQ = aK
	aR = aL
	aS = aM
	aT = F
	aU = aN
	aV = F
	J = aO
	goto h
k:
	aP = ax
	G = ay
	s = az
	H = aA
	aQ = aB
	aR = aC
	aS = aD
	aT = aE
	aU = aF
	aV = aG
	J = 0
	goto h
l:
	aw = 0
	ax = aw
	ay = ao
	az = ap
	aA = aq
	aB = ar
	aC = as
	aD = at
	aE = aw
	aF = au
	aG = av
	goto k
q:
	if l1&128 == 0 {
		goto B
	}
	aj = 0
	cc = *I(p.Add(a, v(u(l0))+4))
	cd = Fn167(m, l0)
	a = m.M
	ak = cd & 255
	if 13 < u(ak) {
		al = aj
		goto C
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cc+ak<<2)), 716, 4)))
	al = ce
C:
	am = Fn2821(m, al)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if 0 < am {
		goto D
	}
	Fn2571(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn2573(m, 530835, 649, 374399)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	E = 0
	Fn863(m, l0, 80, 786691, E, E)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = E
	e = l1 & 64
	goto b
r:
	if l1&128 == 0 {
		goto E
	}
	ae = 0
	b5 = *I(p.Add(a, v(u(l0))+4))
	b6 = Fn167(m, l0)
	a = m.M
	af = b6 & 255
	if 13 < u(af) {
		ag = ae
		goto F
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b5+af<<2)), 716, 4)))
	ag = b7
F:
	ah = Fn2821(m, ag)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if 0 < ah {
		goto G
	}
	Fn2571(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn2573(m, 530835, 613, 374399)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	D = 0
	Fn863(m, l0, 80, 786691, D, D)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	l = D
	goto d
H:
	C = 0
	ax = j
	ay = C
	az = ab
	aA = b + 32
	aB = C
	aC = 11
	aD = 9372711
	aE = 1
	aF = 785475
	aG = C
	goto k
s:
	bn = *I(p.Add(a, v(u(l0))+164))
	if bn != 2 {
		f = w
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4)))
	if R == 0 {
		f = w
		goto e
	}
	bo = *I(p.Add(a, v(u(l0))+1880))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 748, 4)))
	if bp != 0 {
		f = w
		goto e
	}
	x = *I(p.Add(a, v(u(l0))+1884))
	if x == 0 {
		goto I
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 748, 4)))
	if R == bq {
		goto J
	}
I:
	Fn2571(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn2573(m, 530835, 544, 374399)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	S = 0
	Fn863(m, l0, 80, 786691, S, S)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		goto c
	}
a:
	return 0
e:
	if f != 0 {
		goto K
	}
	Fn2571(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn2573(m, 530835, 550, 374399)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	T = 0
	Fn863(m, l0, 80, 219, T, T)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
J:
	bu = *I(p.Add(a, v(u(x))+708))
	f = bu
	goto e
K:
	by = Fn225(m, o, f, b+20)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto L
	}
	Fn862(m, l0, 80)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
L:
	U = *I(p.Add(a, v(u(b))+20))
	if U != 0 {
		goto M
	}
	V = 0
N:
	if V&2097152 != 0 {
		goto m
	}
	W = b + 24
	q = b + 16
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	y = Fn226(m, 9361952, 14, bC)
	a = m.M
	if y != -1 {
		goto O
	}
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = X
	if q == X {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 0
n:
	B = 1
o:
	if B != 0 {
		goto m
	}
	Fn862(m, l0, 80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
m:
	h = Fn2607(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if h != 0 {
		goto P
	}
	Fn2571(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn2573(m, 530835, 578, 374399)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Y = 0
	Fn863(m, l0, 80, 524294, Y, Y)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
M:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	V = bB
	goto N
O:
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o+y<<2+716)), 0, 4)))
	if A == z {
		B = z
		goto o
	}
	bD = Fn378(m, A)
	a = m.M
	if bD == 0 {
		B = z
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = A
	if q == 0 {
		goto Q
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(o+y<<2+564)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bE
Q:
	goto n
P:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	Z = bK & 255
	if 13 < u(Z) {
		j = 0
		goto R
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(o+Z<<2)), 716, 4)))
	j = bL
R:
	if j == 0 {
		goto f
	}
	bM = Fn2614(m, h, j, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto f
	}
	bO = *I(p.Add(a, v(u(b))+160))
	bP = Fn2615(m, h, bO, P)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto f
	}
	bR = Fn2617(m, h, b+32, b+96)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto S
	}
f:
	Fn2571(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn2573(m, 530835, 586, 374399)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aa = 0
	Fn863(m, l0, 80, 786691, aa, aa)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn2608(m, h)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
S:
	r = *I(p.Add(a, v(u(b))+96))
	*I(p.Add(a, v(u(b))+28)) = r
	Fn2608(m, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ab = l0 + 1000
	ac = l0 + 1704
	bY = Fn571(m, l0, j, ab, 9372797, 12, b+32, r, ac, r, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto T
	}
	Fn2571(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn2573(m, 530835, 599, 374399)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ad = 0
	Fn863(m, l0, 80, 786691, ad, ad)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
T:
	b3 = Fn371(m, l0, 785453, ac, r)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto H
	}
	goto c
E:
	ai = 0
	ao = 1
	ap = l0 + 1128
	aq = l0 + 1384
	ar = ai
	as = 12
	at = 9372736
	au = 1077544
	av = ai
	goto l
G:
	aH = ae
	aI = l0 + 1064
	aJ = l0 + 1448
	aK = ah
	aL = 12
	aM = 9372723
	aN = 785503
	aO = l0 + 1256
	goto j
B:
	an = 0
	ao = an
	ap = l0 + 1128
	aq = l0 + 1384
	ar = an
	as = 12
	at = 9372762
	au = 1077568
	av = 1
	goto l
D:
	aH = aj
	aI = l0 + 1064
	aJ = b + 32
	aK = am
	aL = 12
	aM = 9372749
	aN = 785535
	aO = l0 + 1320
	goto j
i:
	g = 0
	a2 = *I(p.Add(a, v(u(b))+20))
	if a2 == g {
		d = g
		e = c
		goto b
	}
	cy = *I(p.Add(a, v(u(b))+16))
	cz = *I(p.Add(a, v(u(b))+24))
	cA = Fn584(m, l0, K, a2, cy, cz, s, H, aS, aR, b+96, b+160, b+12, b+236, b+8, b+4)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		d = g
		e = c
		goto b
	}
	if aV == 0 {
		goto U
	}
	a3 = *I(p.Add(a, v(u(b))+28))
	if a3 == 0 {
		goto V
	}
	base.MemoryCopy(m, l0+1576, b+96, a3)
V:
	cC = *I(p.Add(a, v(u(l0))+4))
	cD = Fn167(m, l0)
	a = m.M
	a4 = cD & 255
	if 13 < u(a4) {
		a5 = 0
		goto W
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cC+a4<<2)), 716, 4)))
	a5 = cE
W:
	a6 = *I(p.Add(a, v(u(b))+28))
	a7 = l0 + 1640
	cF = Fn571(m, l0, a5, s, 9372775, 10, H, a6, a7, a6, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		d = g
		e = c
		goto b
	}
	cH = *I(p.Add(a, v(u(b))+28))
	cI = Fn371(m, l0, 785459, a7, cH)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		d = g
		e = c
		goto b
	}
	cK = *I(p.Add(a, v(u(b))+28))
	t = cK
g:
	cL = Fn371(m, l0, aU, b+96, t)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		d = g
		e = c
		goto b
	}
	if J == 0 {
		goto X
	}
	cN = *I(p.Add(a, v(u(l0))+4))
	cO = Fn167(m, l0)
	a = m.M
	a8 = cO & 255
	if 13 < u(a8) {
		a9 = 0
		goto Y
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cN+a8<<2)), 716, 4)))
	a9 = cP
Y:
	cQ = Fn574(m, l0, a9, b+96, J, aQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		d = g
		e = c
		goto b
	}
X:
	if l1&2 == 0 {
		goto Z
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	cT = *I(p.Add(a, v(u(l0))+60))
	cU = *I(p.Add(a, v(u(l0))+2328))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 52, 4)))
	m.T0[cV].(func(*base.Module, i, i))(m, cS, aT&base.B2i32(cT == 0))
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
Z:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l1&128 != 0 {
		goto aa
	}
	ba = 3
ab:
	if c != 0 {
		goto ac
	}
	bb = ba
ad:
	cY = *I(p.Add(a, v(u(b))+28))
	cZ = *I(p.Add(a, v(u(b))+12))
	c0 = *I(p.Add(a, v(u(b))+236))
	c1 = *I(p.Add(a, v(u(b))+8))
	L = 0
	c2 = *I(p.Add(a, v(u(b))+20))
	c3 = *I(p.Add(a, v(u(b))+4))
	c4 = *I(p.Add(a, v(u(b))+16))
	c5 = *I(p.Add(a, v(u(b))+24))
	c6 = Fn616(m, l0, cX, (l1^-1)&1, bb, b+96, cY, b+160, cZ, c0, c1, L, L, c2, c3, c4, c5, L, K)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	d = base.B2i32(c6 != 0)
	e = c
	goto b
U:
	k = *I(p.Add(a, v(u(b))+28))
	if G == 0 {
		t = k
		goto g
	}
	if k == 0 {
		t = k
		goto g
	}
	base.MemoryCopy(m, l0+1512, b+96, k)
	t = k
	goto g
aa:
	ba = 2
	goto ab
ac:
	bb = 1
	goto ad
u:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 16, 4)))
	be = c8
	goto v
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aC, b, W, f, aD, aE, X, Y, r, aF, aG, s, Z, t, aH, aI i
	var w, aJ, n, d, g, aK, aL, aM, aN, h, aO, aP, aQ, aR, aS, x i
	var aT, y, aU, aV, aW, aX, aa, aY, aZ, a0, a1, a2, a3, a4, ab, a5 i
	var a6, a7, z, A, C, D, a8, a9, ac, ba, bb, E, bc, ad, bd, be i
	var bf, bg, bh, bi, F, bj, bk, bl, bm, bn, bo, bp, bq, br, G, bs i
	var bt, ae, af, ag, K, bu, bv, o, ah, L, ai, aj, ak, N, bw, bx i
	var O, by, al, bz, l, bA, bB, bC, bD, bE, bF, bG, P, bH, am, bI i
	var bJ, bK, bL, an, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX i
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, Q, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, R, cm, cn, co, cp, cq, cr i
	var cs, ct, cu, cv, cw, cx, S, cy, cz, cA, cB, cC, cD, cE, cF, cG i
	var cH, cI, cJ, cK, ao, cL, ap, cM, cN, cO, cP, cQ, T, cR, cS, cT i
	var cU, cV, cW, U, cX, cY, V, cZ, c, aq, q, ar i
	var e, as, c0, at, au, av, aw, ax, ay, az, aA, aB, c1, c2 j
	_ = bA
	aC = m.G0
	b = aC - 4400
	m.G0 = b
	W = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 148, 4)))
	if aD == 0 {
		c = W
		goto b
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 221, 1))))
	if aE&8 == 0 {
		c = W
		goto b
	}
	aq = b + i(k[2])
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(Y) < 2 {
		t = X
		goto h
	}
	r = *I(p.Add(a, u(l1)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	s = aF<<8 | aG
	if Y+-2 != s {
		t = X
		goto h
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	Z = r + 2
	*I(p.Add(a, u(l1))) = Z + s
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = s
	*I(p.Add(a, u(aq))) = Z
	t = 1
h:
	if t != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2573(m, 523925, 1040, 420891)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 50, 159, w, w)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = w
b:
	m.G0 = b + 4400
	return c
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4396, 4)))
	if u(n) < 32 {
		goto m
	}
	d = *I(p.Add(a, v(u(b))+v(k[2])))
	g = Fn2607(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(f)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 560, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	h = Fn3236(m, aL, 1005045, aM, aN+428, 32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	if h != 0 {
		goto o
	}
n:
	Fn2608(m, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn3229(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 523925, 1063, 420891)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	x = 0
	Fn863(m, l0, 80, 524294, x, x)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		c = x
		goto b
	}
a:
	return 0
m:
	Fn2571(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn2573(m, 523925, 1049, 420891)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	V = 0
	Fn863(m, l0, 50, 159, V, V)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c = V
	goto b
o:
	*I(p.Add(a, v(u(b))+12)) = 32
	y = 0
	aU = *I(p.Add(a, u(f)))
	aV = *I(p.Add(a, v(u(f))+560))
	aW = Fn3053(m, g, y, 1045207, aU, aV, h, y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 1 {
		goto i
	}
	aa = n + -32
	aY = Fn3063(m, g, b+4320, b+12, d, aa)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 1 {
		goto i
	}
	a0 = *I(p.Add(a, v(u(b))+12))
	if a0 == 32 {
		goto p
	}
i:
	Fn2608(m, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn3229(m, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn2573(m, 523925, 1077, 420891)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ab = 0
	Fn863(m, l0, 80, 786691, ab, ab)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	c = y
	goto b
p:
	Fn2608(m, g)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn3229(m, h)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	z = b + 4320
	A = d + aa
	C = 32
	D = 0
q:
	if C == 0 {
		goto r
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ac = 1
	z = z + ac
	A = A + ac
	C = C + -1
	D = a8 ^ a9 | D
	goto q
s:
	ad = 1
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if bd<<8|be != ad {
		c = ad
		goto b
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	if bf<<8|bg == 772 {
		goto t
	}
	Fn2571(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2573(m, 523925, 1109, 420891)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	F = 0
	Fn863(m, l0, 47, 116, F, F)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = F
	goto b
r:
	if D&255 == 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn2573(m, 523925, 1085, 420891)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	E = 0
	Fn863(m, l0, 47, 308, E, E)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = E
	goto b
t:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	bm = i(*H(p.Add(a, v(u(l0))+914)))
	if bk<<8|bl != bm {
		goto u
	}
	bn = *I(p.Add(a, v(u(l0))+604))
	bo = Fn248(m, l0, d+6, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bn == bo {
		goto v
	}
u:
	Fn2571(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn2573(m, 523925, 1130, 420891)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 47, 186, G, G)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c = G
	goto b
v:
	*I(p.Add(a, v(u(b))+v(k[3]))) = n + -17
	*I(p.Add(a, v(u(b))+v(k[2]))) = d + 17
	e = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 8)))
	bt = i(*B(p.Add(a, v(u(d))+8)))
	q = b + i(k[2])
	ar = b + i(k[4])
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if u(af) < 2 {
		L = ae
		goto j
	}
	ag = af + -2
	K = *I(p.Add(a, u(q)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 1, 1))))
	o = bu<<8 | bv
	if u(ag) < u(o) {
		L = ae
		goto j
	}
	*I(p.Add(a, v(u(q))+4)) = ag - o
	ah = K + 2
	*I(p.Add(a, u(q))) = ah + o
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = o
	*I(p.Add(a, u(ar))) = ah
	L = 1
j:
	if L == 0 {
		goto e
	}
	ai = *I(p.Add(a, v(u(b))+v(k[3])))
	if ai == 0 {
		goto e
	}
	aj = ai + -1
	ak = *I(p.Add(a, v(u(b))+v(k[2])))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if u(aj) < u(N) {
		goto e
	}
	if aj-N == 32 {
		goto w
	}
e:
	Fn2571(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn2573(m, 523925, 1139, 420891)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	O = 0
	Fn863(m, l0, 50, 159, O, O)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c = O
	goto b
w:
	al = 1
	bz = m.G0
	l = bz - 16
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = 0
	as = 1000000000
	bA = Fn9115(m, 0, as, l+8)
	a = m.M
	c0 = *J(p.Add(a, v(u(l))+8))
	at = base.I64_div_u_s(c0, as)
	m.G0 = l + 16
	au = 56
	av = 65280
	aw = 40
	ax = 16711680
	ay = 24
	az = 4278190080
	aA = 8
	aB = e<<(uint(au)%64) | e&av<<(uint(aw)%64) | (e&ax<<(uint(ay)%64) | e&az<<(uint(aA)%64)) | (j(v(e)>>(uint(aA)%64))&az | j(v(e)>>(uint(ay)%64))&ax | (j(v(e)>>(uint(aw)%64))&av | j(v(e)>>(uint(au)%64))))
	if v(at) < v(aB) {
		c = al
		goto b
	}
	if 600 < v(at-aB) {
		c = al
		goto b
	}
	bB = *I(p.Add(a, v(u(l0))+32))
	bC = *I(p.Add(a, v(u(f))+148))
	bD = m.T0[bC].(func(*base.Module, i, i, i) i)(m, bB, ak+1, N)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto x
	}
	Fn2571(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn2573(m, 523925, 1155, 420891)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 47, 308, P, P)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c = P
	goto b
x:
	am = 0
	bI = Fn3778(m, b+4356, b+16, 4300, am)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto y
	}
	Fn2571(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn2573(m, 523925, 1165, 420891)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	an = 0
	Fn863(m, l0, 80, 786691, an, an)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c = am
	goto b
y:
	bN = Fn3788(m, b+4356, 2, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto c
	}
	bP = Fn3774(m, b+4356, 3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto c
	}
	bR = Fn3788(m, b+4356, 771, 2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto c
	}
	bT = Fn3792(m, b+4356, 9374768, 32)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto c
	}
	bV = *I(p.Add(a, v(u(l0))+1932))
	bW = Fn3793(m, b+4356, l0+1900, bV, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto c
	}
	bY = *I(p.Add(a, v(u(l0))+604))
	bZ = *I(p.Add(a, v(u(l0))+12))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 96, 4)))
	b1 = m.T0[b0].(func(*base.Module, i, i, i) i)(m, bY, b+4356, b+4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto c
	}
	b3 = Fn3788(m, b+4356, 0, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto c
	}
	b5 = Fn3774(m, b+4356, 2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto z
	}
c:
	Fn3797(m, b+4356)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn2573(m, 523925, 1179, 420891)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Q = 0
	Fn863(m, l0, 80, 786691, Q, Q)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c = Q
	goto b
z:
	cb = Fn3788(m, b+4356, 43, 2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto f
	}
	cd = Fn3774(m, b+4356, 2)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto f
	}
	c1 = j(*I(p.Add(a, v(u(l0))+36)))
	cf = Fn3788(m, b+4356, c1, 2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto f
	}
	ch = Fn3775(m, b+4356)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto A
	}
f:
	Fn3797(m, b+4356)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn2573(m, 523925, 1187, 420891)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	R = 0
	Fn863(m, l0, 80, 786691, R, R)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	c = R
	goto b
A:
	if bt&255 == 0 {
		goto k
	}
	cn = Fn3788(m, b+4356, 51, 2)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto g
	}
	cp = Fn3774(m, b+4356, 2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto g
	}
	c2 = j(*H(p.Add(a, v(u(l0))+914)))
	cr = Fn3788(m, b+4356, c2, 2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto g
	}
	ct = Fn3775(m, b+4356)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto k
	}
g:
	Fn3797(m, b+4356)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn2573(m, 523925, 1196, 420891)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	S = 0
	Fn863(m, l0, 80, 786691, S, S)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	c = S
	goto b
k:
	cz = Fn3788(m, b+4356, 44, 2)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto d
	}
	cB = Fn3774(m, b+4356, 2)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto d
	}
	cD = Fn3793(m, b+4356, d, n, 2)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		goto d
	}
	cF = Fn3775(m, b+4356)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto d
	}
	cH = Fn3775(m, b+4356)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto d
	}
	cJ = Fn3775(m, b+4356)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto d
	}
	ao = b + 8
	if ao != 0 {
		goto B
	}
	ap = 0
C:
	if ap == 0 {
		goto d
	}
	cM = Fn3789(m, b+4356)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto D
	}
d:
	Fn3797(m, b+4356)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn2573(m, 523925, 1209, 420891)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	T = 0
	Fn863(m, l0, 80, 786691, T, T)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	c = T
	goto b
D:
	cS = *I(p.Add(a, v(u(b))+v(k[4])))
	cT = *I(p.Add(a, v(u(b))+v(k[5])))
	cU = *I(p.Add(a, v(u(b))+8))
	cV = Fn966(m, l0, cS, cT, b+16, cU)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto E
	}
	c = 0
	goto b
B:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[6]))), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = cL
	ap = 1
	goto C
E:
	U = 1
	*I(p.Add(a, v(u(l0))+2220)) = U
	*I(p.Add(a, v(u(l0))+1840)) = U
	c = U
	goto b
}
func Fn7894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var jS, am, a7, e, a8, a9, o, ba, bb, c, ds, an, bc, eV, eW, eX i
	var bd, be, bf, eY, eZ, bg, bh, e0, bi, bj, e1, jT, e2, bk, bl, e3 i
	var e4, bm, bn, bo, e5, bp, ao, e6, e7, bq, br, e8, bs, ap, e9, fa i
	var bt, bu, fb, fc, F, bv, bw, fd, fe, bx, by, ff, bz, bA, fg, jU i
	var fh, bB, bC, fi, bD, aq, ar, G, fj, bE, bF, fk, bG, as, fl, fm i
	var dt, fn, du, dv, dw, dx, dy, dz, dA, fo, fp, bH, fq, fr, fs, ft i
	var fu, fv, dB, dC, bI, dD, dE, fw, fx, bJ, fy, fz, fA, fB, fC, l i
	var dF, H, dG, fD, fE, fF, dH, J, fG, jV, at, au, jW, fH, fI, fJ i
	var fK, dI, fL, dJ, dK, dL, fM, dM, fN, dN, dO, dP, fO, fP, dQ, fQ i
	var K, fR, jX, av, aw, jY, fS, fT, fU, fV, dR, fW, fX, dS, bK, ax i
	var fY, L, ay, jZ, fZ, f0, f1, f2, dT, f3, dU, dV, f4, dW, f5, dX i
	var dY, dZ, f6, f7, d0, f8, N, f9, j0, az, aA, j1, ga, gb, gc, gd i
	var d1, ge, gf, gg, aB, gh, d2, d3, gi, gj, gk, gl, gm, bL, gn, j2 i
	var aC, gp, aD, j3, gq, gr, gs, gt, q, d4, bM, j4, gu, gv, gw, gx i
	var gy, d5, gz, d6, gA, d7, d8, d9, ea, eb, gB, gC, gD, g, r, bN i
	var gE, gF, bO, bP, gG, j5, bQ, aE, j6, gH, j7, gI, A, bR, bS, gJ i
	var gK, bT, bU, gL, j8, bV, aF, j9, gM, ka, gN, bW, bX, gO, gP, bY i
	var bZ, gQ, kb, b0, aG, kc, gR, b1, kd, aH, aI, s, gS, O, ke, gT i
	var gU, ec, kf, b2, gV, gW, b3, b4, gX, kg, b5, aJ, kh, gY, ki, gZ i
	var aK, g0, kj, t, kk, P, kl, g1, ed, km, C, g2, ee, kn, b6, ko i
	var kp, g3, ef, eg, g4, g5, aL, g6, g7, b7, g8, eh, ei, kq, g9, f i
	var kr, Q, ks, ha, ej, kt, n, hb, ek, ku, R, kv, kw, kx, b8, el i
	var hc, b9, ca, S, ky, kz, kA, kB, T, kC, kD, kE, kF, hd, he, kG i
	var hf, kH, em, hg, aM, hh, aN, hi, hj, hk, hl, hm, hn, ho, hp, hq i
	var hr, hs, cb, ht, hu, aO, U, kI, kJ, kK, kL, hv, hw, en, kM, hx i
	var aP, V, W, eo, X, kN, kO, kP, kQ, hy, hz, ep, kR, hA, hB, kS i
	var hC, kT, kU, hD, hE, kV, eq, hF, aQ, er, kW, kX, hG, kY, es, hH i
	var hI, Y, hJ, et, kZ, k0, cc, cd, k1, h, k2, eu, hK, hL, hM, ce i
	var cf, cg, hN, hO, ch, ci, hP, cj, ck, hQ, k3, hR, cl, cm, hS, hT i
	var cn, co, cp, hU, cq, aR, hV, hW, cr, cs, hX, ct, aS, hY, hZ, cu i
	var cv, h0, h1, Z, cw, cx, h2, h3, cy, cz, h4, cA, cB, h5, k4, h6 i
	var cC, cD, h7, cE, aT, aU, aa, h8, cF, cG, h9, cH, aV, ia, ib, cI i
	var cJ, aW, w, ic, ab, k5, id, ie, ig, ih, ii, ij, ev, aX, ew, ex i
	var ey, ez, eA, eB, ik, cK, il, im, in, io, ip, iq, ir, is, it, cL i
	var D, d, eC, iu, iv, iw, cM, cN, cO, ix, iy, cP, cQ, iz, cR, cS i
	var iA, k6, iB, cT, cU, iC, iD, cV, cW, cX, iE, cY, aY, iF, iG, cZ i
	var c0, iH, c1, aZ, iI, iJ, c2, c3, iK, iL, ac, c4, c5, iM, iN, c6 i
	var c7, iO, c8, c9, iP, k7, iQ, da, db, iR, dc, a0, a1, ad, iS, dd i
	var de, iT, df, a2, iU, iV, dg, dh, a3, x, iW, ae, k8, iX, iY, iZ i
	var i0, i1, eD, a4, eE, eF, eG, eH, eI, eJ, i2, di, i3, i4, i5, i6 i
	var i7, i8, i9, ja, jb, dj, af i
	var jc, eK, eL, jd, je, ag, jf, jg, a5, jh, ji, ah, jj, jk, a6, dk j
	var dl, jl, dm, dn, k, y, jm, jn, jo, jp, jq, jr, js, ai, jt, eM j
	var eN, ju, jv, eO, jw, jx, jy, eP, jz, z, jA, jB, jC, jD, jE, aj j
	var jF, eQ, eR, jG, jH, eS, jI, jJ, jK, ak, do, dp, jL, dq, dr, E j
	var al, eT, jM, jN, jO, jP, eU, jQ, jR j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = jW, jY, jZ, j1, j3, j6, j9, kc, ke, kh, kU, k5, k8
	jS = m.G0
	am = jS - 16
	m.G0 = am
	a7 = l0
	e = l1
	a8 = l2
	a9 = l3
f:
	o = e + -4
	ba = e + -12
	bb = e + -8
	c = a7
	ds = a8
	an = a9
z:
	bc = (e - c) >> 2
	switch bc {
	case 0, 1:
		goto a
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	default:
	}
	if 23 < bc {
		goto E
	}
	dt = c + 4
	fn = base.B2i32(c == e) | base.B2i32(dt == e)
	if an&1 == 0 {
		goto F
	}
	if fn != 0 {
		goto a
	}
	dv = 0
	dx = c
	dz = dt
	du = dv
	dw = dx
	dy = dz
G:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 4, 4)))
	fo = *I(p.Add(a, u(dw)))
	if fo <= dA {
		goto H
	}
	fp = fo
	bH = du
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bH+4)), 0, 4))) = fp
	if bH != 0 {
		goto J
	}
	ft = c
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 4))) = dA
H:
	fu = 4
	fv = dy + fu
	if fv == e {
		goto a
	}
	dv = du + fu
	dx = dy
	dz = fv
	du = dv
	dw = dx
	dy = dz
	goto G
L:
	m.G0 = am + 16
	return
a:
	goto L
M:
	g9 = am + 4
	f = *I(p.Add(a, u(c)))
	kr = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	if f < kr {
		goto N
	}
	Q = c + 4
O:
	if u(e) <= u(Q) {
		n = Q
		goto l
	}
	ks = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if ks <= f {
		Q = Q + 4
		goto O
	}
	n = Q
l:
	if u(e) <= u(n) {
		R = e
		goto P
	}
	hb = e
Q:
	ek = hb + -4
	ku = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4)))
	if f < ku {
		hb = ek
		goto Q
	}
	R = ek
P:
	kv = base.B2i32(u(R) <= u(n))
	if u(R) <= u(n) {
		b8 = n
		goto R
	}
	kw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	kx = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(n))) = kx
	*I(p.Add(a, u(R))) = kw
	b8 = n + 4
R:
	el = R + -4
	hc = el - b8
	if hc < 505 {
		goto S
	}
	jc = 0
	b9 = b8
	ca = el
	eK = jc
	eL = jc
T:
	if eL != 0 {
		a5 = eL
		goto U
	}
	jd = 0
	S = b9
	je = jd
	ag = jd
V:
	ky = *I(p.Add(a, base.MemoryEA(m, v(u(S+12)), 0, 4)))
	kz = *I(p.Add(a, base.MemoryEA(m, v(u(S+8)), 0, 4)))
	kA = *I(p.Add(a, base.MemoryEA(m, v(u(S+4)), 0, 4)))
	kB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	jf = base.I64_extend_i32_u(base.B2i32(f <= ky))<<(uint(ag+3)%64) | (base.I64_extend_i32_u(base.B2i32(f <= kz))<<(uint(ag+2)%64) | (base.I64_extend_i32_u(base.B2i32(f <= kA))<<(uint(ag+1)%64) | (base.I64_extend_i32_u(base.B2i32(f <= kB))<<(uint(ag)%64) | je)))
	jg = ag + 4
	if jg != 64 {
		S = S + 16
		je = jf
		ag = jg
		goto V
	}
	a5 = jf
U:
	if eK != 0 {
		a6 = eK
		goto W
	}
	jh = 0
	T = ca
	ji = jh
	ah = jh
X:
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(T+-12)), 0, 4)))
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(T+-8)), 0, 4)))
	kE = *I(p.Add(a, base.MemoryEA(m, v(u(T+-4)), 0, 4)))
	kF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	jj = base.I64_extend_i32_u(base.B2i32(kC < f))<<(uint(ah+3)%64) | (base.I64_extend_i32_u(base.B2i32(kD < f))<<(uint(ah+2)%64) | (base.I64_extend_i32_u(base.B2i32(kE < f))<<(uint(ah+1)%64) | (base.I64_extend_i32_u(base.B2i32(kF < f))<<(uint(ah)%64) | ji)))
	jk = ah + 4
	if jk != 64 {
		T = T + -16
		ji = jj
		ah = jk
		goto X
	}
	a6 = jj
W:
	if a5 == 0 {
		k = a6
		y = a5
		goto g
	}
	if a6 == 0 {
		k = a6
		y = a5
		goto g
	}
	dk = a6
	dl = a5
Y:
	hd = 2
	he = b9 + base.I32_wrap_i64(base.I64_ctz(dl))<<(uint(hd)%32)
	kG = *I(p.Add(a, base.MemoryEA(m, v(u(he)), 0, 4)))
	hf = ca - base.I32_wrap_i64(base.I64_ctz(dk))<<(uint(hd)%32)
	kH = *I(p.Add(a, base.MemoryEA(m, v(u(hf)), 0, 4)))
	*I(p.Add(a, u(he))) = kH
	*I(p.Add(a, u(hf))) = kG
	jl = -1
	dm = (dl + jl) & dl
	dn = (dk + jl) & dk
	if dn == 0 {
		k = dn
		y = dm
		goto g
	}
	if dm != 0 {
		dk = dn
		dl = dm
		goto Y
	}
	k = dn
	y = dm
g:
	em = base.B2i32(k == 0)
	if k == 0 {
		goto Z
	}
	hg = 0
aa:
	aM = ca + hg
	if y == 0 {
		goto ab
	}
	hh = 0
ac:
	aN = b9 + hh
	hi = aM - aN
	if 504 < hi {
		b9 = aN
		ca = aM
		eK = k
		eL = y
		goto T
	}
	hj = hi >> 2
	if y|k == 0 {
		hm = hj
		hn = em
		ho = aN
		hp = aM
		jm = k
		goto m
	}
	hk = hj + -63
	hl = 64
	if y == 0 {
		hs = em
		cb = aN
		ht = aM
		jn = k
		hu = hl
		aO = hk
		goto n
	}
	hx = em
	aP = aN
	V = aM
	jz = k
	z = y
	W = hk
	eo = hl
ad:
	if hx == 0 {
		ak = jz
		goto o
	}
	if W < 1 {
		goto ae
	}
	jA = base.I64_extend_i32_u(W)
	jB = jA & 3
	if 4 <= u(W) {
		goto af
	}
	jC = 0
	hz = V
	eR = jC
	jG = jC
ag:
	if jB == 0 {
		ak = eR
		goto o
	}
	ep = hz
	jH = eR
	eS = jG
	jI = jB
ah:
	kR = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 0, 4)))
	jJ = base.I64_extend_i32_u(base.B2i32(kR < f))<<(uint(eS)%64) | jH
	jK = jI + -1
	if jK != 0 {
		ep = ep + -4
		jH = jJ
		eS = eS + 1
		jI = jK
		goto ah
	}
	ak = jJ
o:
	if z == 0 {
		E = ak
		al = z
		goto h
	}
	if ak == 0 {
		E = ak
		al = z
		goto h
	}
	do = ak
	dp = z
ai:
	hA = 2
	hB = aP + base.I32_wrap_i64(base.I64_ctz(dp))<<(uint(hA)%32)
	kS = *I(p.Add(a, base.MemoryEA(m, v(u(hB)), 0, 4)))
	hC = V - base.I32_wrap_i64(base.I64_ctz(do))<<(uint(hA)%32)
	kT = *I(p.Add(a, base.MemoryEA(m, v(u(hC)), 0, 4)))
	*I(p.Add(a, u(hB))) = kT
	*I(p.Add(a, u(hC))) = kS
	jL = -1
	dq = (dp + jL) & dp
	dr = (do + jL) & do
	if dr == 0 {
		E = dr
		al = dq
		goto h
	}
	if dq != 0 {
		do = dr
		dp = dq
		goto ai
	}
	E = dr
	al = dq
h:
	kU = base.B2i32(E == 0)
	if E == 0 {
		goto aj
	}
	hD = 0
ak:
	hE = V - hD<<2
	kV = base.B2i32(al == 0)
	if al == 0 {
		goto al
	}
	eq = 0
am:
	if kV == 0 {
		hH = hE
		hI = eq
		jP = al
		goto p
	}
	hF = aP + eq<<2
	if E == 0 {
		cc = hF
		goto i
	}
	aQ = hF
	eT = E
an:
	jM = -1
	jN = base.I64_clz(eT)
	jO = eT & (jM<<(uint(jN^63)%64) ^ jM)
	er = hE + -252 + base.I32_wrap_i64(jN)<<2
	if aQ == er {
		goto ao
	}
	kW = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 0, 4)))
	kX = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	*I(p.Add(a, u(er))) = kX
	*I(p.Add(a, u(aQ))) = kW
ao:
	hG = aQ + 4
	if base.B2i32(jO == 0) == 0 {
		aQ = hG
		eT = jO
		goto an
	}
	cc = hG
i:
	cd = cc + -4
	if c == cd {
		goto ap
	}
	k1 = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	*I(p.Add(a, u(c))) = k1
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(g9)), 0, 4))) = cd
	*I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(g9)), 4, 1))) = b(kv)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	k2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 1))))
	if k2 != 1 {
		goto q
	}
	eu = 1
	switch (h - c) >> 2 {
	case 0, 1:
		cL = eu
		goto d
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	default:
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if cJ < cI {
		goto au
	}
	aW = cJ
av:
	w = *I(p.Add(a, u(c)))
	if w < aW {
		goto aw
	}
	ic = w
ax:
	*I(p.Add(a, v(u(c))+8)) = ic
	if cI < cJ {
		goto ay
	}
	ab = cJ
az:
	k5 = base.B2i32(w < ab)
	if w < ab {
		goto aA
	}
	id = ab
aB:
	*I(p.Add(a, u(c))) = id
	if aW < w {
		goto aC
	}
	ie = w
aD:
	if w < ab {
		goto aE
	}
	ig = ie
aF:
	*I(p.Add(a, v(u(c))+4)) = ig
	ih = c + 12
	if ih == h {
		cL = eu
		goto d
	}
	ii = 8
	ev = c + ii
	ew = ih
	ey = 0
	eA = ii
	ij = ev
	aX = ew
	ex = ey
	ez = eA
aG:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	ik = *I(p.Add(a, base.MemoryEA(m, v(u(ij)), 0, 4)))
	if ik <= eB {
		ir = ex
		goto r
	}
	cK = ez
	il = ik
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+cK+4)), 0, 4))) = il
	if cK != 0 {
		goto aI
	}
	ip = c
aJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(ip)), 0, 4))) = eB
	iq = ex + 1
	if iq != 8 {
		ir = iq
		goto r
	}
	D = base.B2i32(aX+4 == h)
b:
	d = h + 4
	eC = 1
	switch (e - d) >> 2 {
	case 0, 1:
		dj = eC
		goto e
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	default:
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if dh < dg {
		goto aO
	}
	a3 = dh
aP:
	x = *I(p.Add(a, u(d)))
	if x < a3 {
		goto aQ
	}
	iW = x
aR:
	*I(p.Add(a, v(u(d))+8)) = iW
	if dg < dh {
		goto aS
	}
	ae = dh
aT:
	k8 = base.B2i32(x < ae)
	if x < ae {
		goto aU
	}
	iX = ae
aV:
	*I(p.Add(a, u(d))) = iX
	if a3 < x {
		goto aW
	}
	iY = x
aX:
	if x < ae {
		goto aY
	}
	iZ = iY
aZ:
	*I(p.Add(a, v(u(d))+4)) = iZ
	i0 = h + 16
	if i0 == e {
		dj = eC
		goto e
	}
	eD = h + 12
	eE = i0
	eG = 0
	eI = 8
	i1 = eD
	a4 = eE
	eF = eG
	eH = eI
a0:
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	i2 = *I(p.Add(a, base.MemoryEA(m, v(u(i1)), 0, 4)))
	if i2 <= eJ {
		i9 = eF
		goto s
	}
	di = eH
	i3 = i2
a1:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+di+4)), 0, 4))) = i3
	if di != 0 {
		goto a2
	}
	i7 = d
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(i7)), 0, 4))) = eJ
	i8 = eF + 1
	if i8 != 8 {
		i9 = i8
		goto s
	}
	af = base.B2i32(a4+4 == e)
c:
	if af == 0 {
		goto a4
	}
	if D == 0 {
		a7 = c
		e = h
		a8 = aK
		a9 = an
		goto f
	}
	goto a
D:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if bu < bt {
		goto a5
	}
	fb = bu
a6:
	*I(p.Add(a, v(u(c))+4)) = fb
	if bt < bu {
		goto a7
	}
	fc = bu
a8:
	*I(p.Add(a, u(c))) = fc
	F = e + -4
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if bw < bv {
		goto a9
	}
	fd = bw
ba:
	*I(p.Add(a, u(F))) = fd
	if bv < bw {
		goto bb
	}
	fe = bw
bc:
	*I(p.Add(a, v(u(c))+12)) = fe
	bx = *I(p.Add(a, u(F)))
	by = *I(p.Add(a, v(u(c))+8))
	if by < bx {
		goto bd
	}
	ff = by
be:
	*I(p.Add(a, u(F))) = ff
	if bx < by {
		goto bf
	}
	bz = by
bg:
	bA = *I(p.Add(a, v(u(c))+12))
	if bA < bz {
		goto bh
	}
	fg = bA
bi:
	*I(p.Add(a, v(u(c))+12)) = fg
	jU = *I(p.Add(a, v(u(c))+8))
	if bz < bA {
		goto bj
	}
	fh = bA
bk:
	*I(p.Add(a, v(u(c))+8)) = fh
	bB = *I(p.Add(a, v(u(c))+4))
	bC = *I(p.Add(a, u(F)))
	if bC < bB {
		goto bl
	}
	fi = bC
bm:
	*I(p.Add(a, u(F))) = fi
	bD = *I(p.Add(a, v(u(c))+12))
	aq = *I(p.Add(a, u(c)))
	if aq < bD {
		goto bn
	}
	ar = aq
bo:
	if bB < bC {
		goto bp
	}
	G = bC
bq:
	if G < ar {
		goto br
	}
	fj = G
bs:
	*I(p.Add(a, v(u(c))+12)) = fj
	bE = *I(p.Add(a, v(u(c))+8))
	if bD < aq {
		goto bt
	}
	bF = aq
bu:
	if bF < bE {
		goto bv
	}
	fk = bE
bw:
	*I(p.Add(a, u(c))) = fk
	if ar < G {
		goto bx
	}
	bG = G
by:
	if bE < bF {
		goto bz
	}
	as = bE
bA:
	if as < bG {
		goto bB
	}
	fl = as
bC:
	*I(p.Add(a, v(u(c))+8)) = fl
	if bG < as {
		goto bD
	}
	fm = as
bE:
	*I(p.Add(a, v(u(c))+4)) = fm
	goto a
C:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if bl < bk {
		goto bF
	}
	e3 = bl
bG:
	*I(p.Add(a, v(u(c))+8)) = e3
	if bk < bl {
		goto bH
	}
	e4 = bl
bI:
	*I(p.Add(a, u(c))) = e4
	bm = e + -4
	bn = *I(p.Add(a, v(u(c))+4))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	if bo < bn {
		goto bJ
	}
	e5 = bo
bK:
	*I(p.Add(a, u(bm))) = e5
	bp = *I(p.Add(a, u(c)))
	if bn < bo {
		goto bL
	}
	ao = bo
bM:
	if ao < bp {
		goto bN
	}
	e6 = ao
bO:
	*I(p.Add(a, v(u(c))+4)) = e6
	if bp < ao {
		goto bP
	}
	e7 = ao
bQ:
	*I(p.Add(a, u(c))) = e7
	bq = *I(p.Add(a, v(u(c))+8))
	br = *I(p.Add(a, u(bm)))
	if br < bq {
		goto bR
	}
	e8 = br
bS:
	*I(p.Add(a, u(bm))) = e8
	bs = *I(p.Add(a, v(u(c))+4))
	if bq < br {
		goto bT
	}
	ap = br
bU:
	if ap < bs {
		goto bV
	}
	e9 = ap
bW:
	*I(p.Add(a, v(u(c))+8)) = e9
	if bs < ap {
		goto bX
	}
	fa = ap
bY:
	*I(p.Add(a, v(u(c))+4)) = fa
	goto a
B:
	bd = e + -4
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if bf < be {
		goto bZ
	}
	eY = bf
b0:
	*I(p.Add(a, u(bd))) = eY
	if be < bf {
		goto b1
	}
	eZ = bf
b2:
	*I(p.Add(a, v(u(c))+4)) = eZ
	bg = *I(p.Add(a, u(bd)))
	bh = *I(p.Add(a, u(c)))
	if bh < bg {
		goto b3
	}
	e0 = bh
b4:
	*I(p.Add(a, u(bd))) = e0
	if bg < bh {
		goto b5
	}
	bi = bh
b6:
	bj = *I(p.Add(a, v(u(c))+4))
	if bj < bi {
		goto b7
	}
	e1 = bj
b8:
	*I(p.Add(a, v(u(c))+4)) = e1
	jT = *I(p.Add(a, u(c)))
	if bi < bj {
		goto b9
	}
	e2 = bj
ca:
	*I(p.Add(a, u(c))) = e2
	goto a
A:
	eV = e + -4
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 0, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if eX <= eW {
		goto a
	}
	*I(p.Add(a, u(c))) = eW
	*I(p.Add(a, u(eV))) = eX
	goto a
bZ:
	eY = be
	goto b0
b1:
	eZ = be
	goto b2
b3:
	e0 = bg
	goto b4
b5:
	bi = bg
	goto b6
b7:
	e1 = bi
	goto b8
b9:
	e2 = jT
	goto ca
bF:
	e3 = bk
	goto bG
bH:
	e4 = bk
	goto bI
bJ:
	e5 = bn
	goto bK
bL:
	ao = bn
	goto bM
bN:
	e6 = bp
	goto bO
bP:
	e7 = bp
	goto bQ
bR:
	e8 = bq
	goto bS
bT:
	ap = bq
	goto bU
bV:
	e9 = bs
	goto bW
bX:
	fa = bs
	goto bY
a5:
	fb = bt
	goto a6
a7:
	fc = bt
	goto a8
a9:
	fd = bv
	goto ba
bb:
	fe = bv
	goto bc
bd:
	ff = bx
	goto be
bf:
	bz = bx
	goto bg
bh:
	fg = bz
	goto bi
bj:
	fh = jU
	goto bk
bl:
	fi = bB
	goto bm
bn:
	ar = bD
	goto bo
bp:
	G = bB
	goto bq
br:
	fj = ar
	goto bs
bt:
	bF = bD
	goto bu
bv:
	fk = aq
	goto bw
bx:
	bG = ar
	goto by
bz:
	as = bF
	goto bA
bB:
	fl = bG
	goto bC
bD:
	fm = G
	goto bE
E:
	if ds != 0 {
		goto cb
	}
	if c == e {
		goto a
	}
	if c == e {
		goto t
	}
	fB = e - c
	fC = 2
	l = fB >> (uint(fC) % 32)
	if l < fC {
		goto cc
	}
	dF = i(u(l+-2) >> 1)
	H = dF
cd:
	if u(dF) < u(H) {
		goto u
	}
	dG = 2
	fD = c + H<<(uint(dG)%32)
	fE = 1
	fF = H << (uint(fE) % 32)
	dH = fF | fE
	J = c + dH<<(uint(dG)%32)
	fG = fF + dG
	if fG < l {
		goto ce
	}
	jV = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	fK = J
	dI = jV
	fL = dH
cf:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(fD)), 0, 4)))
	if dI < dJ {
		goto u
	}
	dL = fK
	dM = fD
	dN = dI
	dP = fL
	dK = dL
	fM = dM
	fN = dN
	dO = dP
cg:
	*I(p.Add(a, base.MemoryEA(m, v(u(fM)), 0, 4))) = fN
	if dF < dO {
		goto ch
	}
	fO = 1
	fP = dO << (uint(fO) % 32)
	dQ = fP | fO
	fQ = 2
	K = c + dQ<<(uint(fQ)%32)
	fR = fP + fQ
	if fR < l {
		goto ci
	}
	jX = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	fV = K
	dR = jX
	fW = dQ
cj:
	if dJ <= dR {
		dL = fV
		dM = dK
		dN = dR
		dP = fW
		dK = dL
		fM = dM
		fN = dN
		dO = dP
		goto cg
	}
ch:
	*I(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 4))) = dJ
u:
	if 0 < H {
		H = H + -1
		goto cd
	}
cc:
	if e == e {
		goto ck
	}
	fX = c + 8
	dS = c + 4
	bK = e
cl:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if fY <= ax {
		goto j
	}
	*I(p.Add(a, u(bK))) = fY
	*I(p.Add(a, u(c))) = ax
	if l < 2 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4)))
	if fB != 8 {
		goto cm
	}
	f2 = dS
	dT = L
	f3 = 1
cn:
	if dT < ax {
		goto j
	}
	dV = f2
	dW = c
	dX = dT
	dZ = f3
	dU = dV
	f4 = dW
	f5 = dX
	dY = dZ
co:
	*I(p.Add(a, base.MemoryEA(m, v(u(f4)), 0, 4))) = f5
	if i(u(l+-2)>>1) < dY {
		goto cp
	}
	f6 = 1
	f7 = dY << (uint(f6) % 32)
	d0 = f7 | f6
	f8 = 2
	N = c + d0<<(uint(f8)%32)
	f9 = f7 + f8
	if f9 < l {
		goto cq
	}
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	gd = N
	d1 = j0
	ge = d0
cr:
	if ax <= d1 {
		dV = gd
		dW = dU
		dX = d1
		dZ = ge
		dU = dV
		f4 = dW
		f5 = dX
		dY = dZ
		goto co
	}
cp:
	*I(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 4))) = ax
j:
	gf = bK + 4
	if gf != e {
		bK = gf
		goto cl
	}
ck:
	if l < 2 {
		goto t
	}
	gg = e
	aB = l
cs:
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d2 = c
	d3 = 0
ct:
	gi = 1
	gj = d3 << (uint(gi) % 32)
	gk = gj | gi
	gl = 2
	gm = d2 + d3<<(uint(gl)%32)
	bL = gm + 4
	gn = gj + gl
	if gn < aB {
		goto cu
	}
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	gt = j2
	q = bL
	d4 = gk
cv:
	*I(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 4))) = gt
	if d4 <= i(u(aB+-2)>>1) {
		d2 = q
		d3 = d4
		goto ct
	}
	bM = gg + -4
	if q != bM {
		goto cw
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = gh
k:
	if 2 < aB {
		gg = bM
		aB = aB + -1
		goto cs
	}
t:
	goto a
F:
	if fn != 0 {
		goto a
	}
	dC = c
	dD = dt
	dB = dC
	bI = dD
cx:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 4, 4)))
	fw = *I(p.Add(a, u(dB)))
	if fw <= dE {
		goto cy
	}
	fx = fw
	bJ = bI
cz:
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = fx
	fy = bJ + -4
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+-8)), 0, 4)))
	if dE < fz {
		fx = fz
		bJ = fy
		goto cz
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fy)), 0, 4))) = dE
cy:
	fA = bI + 4
	if fA == e {
		goto a
	}
	dC = bI
	dD = fA
	dB = dC
	bI = dD
	goto cx
cA:
	ft = fr + 4
	goto K
J:
	fq = bH + -4
	fr = fq + c
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(fr)), 0, 4)))
	if dA < fs {
		fp = fs
		bH = fq
		goto I
	}
	goto cA
cb:
	g = c + bc<<1&-4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(bc) < 129 {
		goto cB
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if r < bN {
		goto cC
	}
	gE = r
cD:
	*I(p.Add(a, u(o))) = gE
	if bN < r {
		goto cE
	}
	gF = r
cF:
	*I(p.Add(a, u(g))) = gF
	bO = *I(p.Add(a, u(o)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bP < bO {
		goto cG
	}
	gG = bP
cH:
	*I(p.Add(a, u(o))) = gG
	j5 = *I(p.Add(a, u(c)))
	bQ = *I(p.Add(a, u(g)))
	if bO < bP {
		goto cI
	}
	aE = bP
cJ:
	j6 = base.B2i32(aE < bQ)
	if aE < bQ {
		goto cK
	}
	gH = bQ
cL:
	*I(p.Add(a, u(c))) = gH
	j7 = *I(p.Add(a, u(g)))
	if aE < bQ {
		goto cM
	}
	gI = aE
cN:
	*I(p.Add(a, u(g))) = gI
	A = g + -4
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if bS < bR {
		goto cO
	}
	gJ = bS
cP:
	*I(p.Add(a, u(bb))) = gJ
	if bR < bS {
		goto cQ
	}
	gK = bS
cR:
	*I(p.Add(a, u(A))) = gK
	bT = *I(p.Add(a, u(bb)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if bU < bT {
		goto cS
	}
	gL = bU
cT:
	*I(p.Add(a, u(bb))) = gL
	j8 = *I(p.Add(a, v(u(c))+4))
	bV = *I(p.Add(a, u(A)))
	if bT < bU {
		goto cU
	}
	aF = bU
cV:
	j9 = base.B2i32(aF < bV)
	if aF < bV {
		goto cW
	}
	gM = bV
cX:
	*I(p.Add(a, v(u(c))+4)) = gM
	ka = *I(p.Add(a, u(A)))
	if aF < bV {
		goto cY
	}
	gN = aF
cZ:
	*I(p.Add(a, u(A))) = gN
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if bX < bW {
		goto c0
	}
	gO = bX
c1:
	*I(p.Add(a, u(ba))) = gO
	if bW < bX {
		goto c2
	}
	gP = bX
c3:
	*I(p.Add(a, v(u(g))+4)) = gP
	bY = *I(p.Add(a, u(ba)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if bZ < bY {
		goto c4
	}
	gQ = bZ
c5:
	*I(p.Add(a, u(ba))) = gQ
	kb = *I(p.Add(a, v(u(c))+8))
	b0 = *I(p.Add(a, v(u(g))+4))
	if bY < bZ {
		goto c6
	}
	aG = bZ
c7:
	kc = base.B2i32(aG < b0)
	if aG < b0 {
		goto c8
	}
	gR = b0
c9:
	*I(p.Add(a, v(u(c))+8)) = gR
	b1 = *I(p.Add(a, u(g)))
	kd = *I(p.Add(a, v(u(g))+4))
	if aG < b0 {
		goto da
	}
	aH = aG
db:
	if aH < b1 {
		goto dc
	}
	aI = aH
dd:
	s = *I(p.Add(a, u(A)))
	if s < aI {
		goto de
	}
	gS = s
df:
	*I(p.Add(a, v(u(g))+4)) = gS
	if b1 < aH {
		goto dg
	}
	O = aH
dh:
	ke = base.B2i32(s < O)
	if s < O {
		goto di
	}
	gT = O
dj:
	*I(p.Add(a, u(A))) = gT
	if aI < s {
		goto dk
	}
	gU = s
dl:
	if s < O {
		goto dm
	}
	ec = gU
dn:
	*I(p.Add(a, u(g))) = ec
	kf = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = ec
	*I(p.Add(a, u(g))) = kf
do:
	aK = ds + -1
	g0 = an & 1
	if g0 != 0 {
		goto v
	}
	kj = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
	t = *I(p.Add(a, u(c)))
	if kj < t {
		goto v
	}
	kk = *I(p.Add(a, u(o)))
	if t < kk {
		goto dp
	}
	P = c + 4
dq:
	if u(e) <= u(P) {
		C = P
		goto w
	}
	kl = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if kl <= t {
		P = P + 4
		goto dq
	}
	C = P
w:
	if u(e) <= u(C) {
		b6 = e
		goto dr
	}
	g2 = e
ds:
	ee = g2 + -4
	kn = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 4)))
	if t < kn {
		g2 = ee
		goto ds
	}
	b6 = ee
dr:
	if u(b6) <= u(C) {
		eh = C
		goto dt
	}
	ko = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	kp = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	g3 = ko
	ef = b6
	eg = C
	g4 = kp
du:
	*I(p.Add(a, base.MemoryEA(m, v(u(eg)), 0, 4))) = g3
	*I(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 4))) = g4
	g5 = eg
dv:
	aL = g5 + 4
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if g6 <= t {
		g5 = aL
		goto dv
	}
	g7 = ef
dw:
	b7 = g7 + -4
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if t < g8 {
		g7 = b7
		goto dw
	}
	if u(aL) < u(b7) {
		g3 = g8
		ef = b7
		eg = aL
		g4 = g6
		goto du
	}
	eh = aL
dt:
	ei = eh + -4
	if c == ei {
		goto dx
	}
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4)))
	*I(p.Add(a, u(c))) = kq
dx:
	*I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4))) = t
	c = eh
	ds = aK
	an = 0
	goto z
ce:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	jW = base.B2i32(at < au)
	if at < au {
		goto dy
	}
	fH = J
dz:
	if at < au {
		goto dA
	}
	fI = dH
dB:
	if au < at {
		goto dC
	}
	fJ = au
dD:
	fK = fH
	dI = fJ
	fL = fI
	goto cf
dy:
	fH = J + 4
	goto dz
dA:
	fI = fG
	goto dB
dC:
	fJ = at
	goto dD
ci:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	jY = base.B2i32(av < aw)
	if av < aw {
		goto dE
	}
	fS = K
dF:
	if av < aw {
		goto dG
	}
	fT = dQ
dH:
	if aw < av {
		goto dI
	}
	fU = aw
dJ:
	fV = fS
	dR = fU
	fW = fT
	goto cj
dE:
	fS = K + 4
	goto dF
dG:
	fT = fR
	goto dH
dI:
	fU = av
	goto dJ
cm:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 4)))
	jZ = base.B2i32(L < ay)
	if L < ay {
		goto dK
	}
	fZ = 1
dL:
	if L < ay {
		goto dM
	}
	f0 = dS
dN:
	if ay < L {
		goto dO
	}
	f1 = ay
dP:
	f2 = f0
	dT = f1
	f3 = fZ
	goto cn
dK:
	fZ = 2
	goto dL
dM:
	f0 = fX
	goto dN
dO:
	f1 = L
	goto dP
cq:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	j1 = base.B2i32(az < aA)
	if az < aA {
		goto dQ
	}
	ga = N
dR:
	if az < aA {
		goto dS
	}
	gb = d0
dT:
	if aA < az {
		goto dU
	}
	gc = aA
dV:
	gd = ga
	d1 = gc
	ge = gb
	goto cr
dQ:
	ga = N + 4
	goto dR
dS:
	gb = f9
	goto dT
dU:
	gc = az
	goto dV
cu:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	gp = gm + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(gp)), 0, 4)))
	j3 = base.B2i32(aC < aD)
	if aC < aD {
		goto dW
	}
	gq = gk
dX:
	if aC < aD {
		goto dY
	}
	gr = bL
dZ:
	if aD < aC {
		goto d0
	}
	gs = aD
d1:
	gt = gs
	q = gr
	d4 = gq
	goto cv
dW:
	gq = gn
	goto dX
dY:
	gr = gp
	goto dZ
d0:
	gs = aC
	goto d1
cw:
	j4 = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = j4
	*I(p.Add(a, u(bM))) = gh
	gu = 2
	gv = (q - c + 4) >> (uint(gu) % 32)
	if gv < gu {
		goto k
	}
	gw = i(u(gv+-2) >> 1)
	gx = c + gw<<2
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(gx)), 0, 4)))
	d5 = *I(p.Add(a, u(q)))
	if d5 <= gy {
		goto k
	}
	d6 = gy
	d7 = q
	d9 = gx
	eb = gw
	gz = d6
	gA = d7
	d8 = d9
	ea = eb
d2:
	*I(p.Add(a, base.MemoryEA(m, v(u(gA)), 0, 4))) = gz
	if ea == 0 {
		goto d3
	}
	gB = i(u(ea+-1) >> 1)
	gC = c + gB<<2
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(gC)), 0, 4)))
	if gD < d5 {
		d6 = gD
		d7 = d8
		d9 = gC
		eb = gB
		gz = d6
		gA = d7
		d8 = d9
		ea = eb
		goto d2
	}
d3:
	*I(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 4))) = d5
	goto k
cB:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r < b2 {
		goto d4
	}
	gV = r
d5:
	*I(p.Add(a, u(o))) = gV
	if b2 < r {
		goto d6
	}
	gW = r
d7:
	*I(p.Add(a, u(c))) = gW
	b3 = *I(p.Add(a, u(o)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if b4 < b3 {
		goto d8
	}
	gX = b4
d9:
	*I(p.Add(a, u(o))) = gX
	kg = *I(p.Add(a, u(g)))
	b5 = *I(p.Add(a, u(c)))
	if b3 < b4 {
		goto ea
	}
	aJ = b4
eb:
	kh = base.B2i32(aJ < b5)
	if aJ < b5 {
		goto ec
	}
	gY = b5
ed:
	*I(p.Add(a, u(g))) = gY
	ki = *I(p.Add(a, u(c)))
	if aJ < b5 {
		goto ee
	}
	gZ = aJ
ef:
	*I(p.Add(a, u(c))) = gZ
	goto do
cC:
	gE = bN
	goto cD
cE:
	gF = bN
	goto cF
cG:
	gG = bO
	goto cH
cI:
	aE = bO
	goto cJ
cK:
	gH = j5
	goto cL
cM:
	gI = j7
	goto cN
cO:
	gJ = bR
	goto cP
cQ:
	gK = bR
	goto cR
cS:
	gL = bT
	goto cT
cU:
	aF = bT
	goto cV
cW:
	gM = j8
	goto cX
cY:
	gN = ka
	goto cZ
c0:
	gO = bW
	goto c1
c2:
	gP = bW
	goto c3
c4:
	gQ = bY
	goto c5
c6:
	aG = bY
	goto c7
c8:
	gR = kb
	goto c9
da:
	aH = kd
	goto db
dc:
	aI = b1
	goto dd
de:
	gS = aI
	goto df
dg:
	O = b1
	goto dh
di:
	gT = s
	goto dj
dk:
	gU = aI
	goto dl
dm:
	ec = O
	goto dn
d4:
	gV = b2
	goto d5
d6:
	gW = b2
	goto d7
d8:
	gX = b3
	goto d9
ea:
	aJ = b3
	goto eb
ec:
	gY = kg
	goto ed
ee:
	gZ = ki
	goto ef
v:
	goto M
dp:
	g1 = c
eg:
	ed = g1 + 4
	km = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 4)))
	if km <= t {
		g1 = ed
		goto eg
	}
	C = ed
	goto w
N:
	ha = c
eh:
	ej = ha + 4
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 4)))
	if kt <= f {
		ha = ej
		goto eh
	}
	n = ej
	goto l
n:
	if 1 <= aO {
		goto ei
	}
	eP = 0
x:
	hx = hs
	aP = cb
	V = ht
	jz = jn
	z = eP
	W = hu
	eo = aO
	goto ad
m:
	hq = hm + 1
	hr = base.I32_div_s(hq, i(2))
	hs = hn
	cb = ho
	ht = hp
	jn = jm
	hu = hq - hr
	aO = hr
	goto n
S:
	hm = hc >> 2
	hn = 1
	ho = b8
	hp = el
	jm = 0
	goto m
Z:
	hg = -256
	goto aa
ab:
	hh = 256
	goto ac
ei:
	jo = base.I64_extend_i32_u(aO)
	jp = jo & 3
	if 4 <= u(aO) {
		goto ej
	}
	jq = 0
	hw = cb
	eN = jq
	ju = jq
ek:
	if jp == 0 {
		eP = eN
		goto x
	}
	en = hw
	jv = eN
	eO = ju
	jw = jp
el:
	kM = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 4)))
	jx = base.I64_extend_i32_u(base.B2i32(f <= kM))<<(uint(eO)%64) | jv
	jy = jw + -1
	if jy != 0 {
		en = en + 4
		jv = jx
		eO = eO + 1
		jw = jy
		goto el
	}
	eP = jx
	goto x
ej:
	jr = 0
	U = cb
	js = jr
	ai = jr
em:
	kI = *I(p.Add(a, base.MemoryEA(m, v(u(U+12)), 0, 4)))
	kJ = *I(p.Add(a, base.MemoryEA(m, v(u(U+8)), 0, 4)))
	kK = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	kL = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	jt = base.I64_extend_i32_u(base.B2i32(f <= kI))<<(uint(ai+3)%64) | (base.I64_extend_i32_u(base.B2i32(f <= kJ))<<(uint(ai+2)%64) | (base.I64_extend_i32_u(base.B2i32(f <= kK))<<(uint(ai+1)%64) | (base.I64_extend_i32_u(base.B2i32(f <= kL))<<(uint(ai)%64) | js)))
	hv = U + 16
	eM = ai + 4
	if eM != jo&2147483644 {
		U = hv
		js = jt
		ai = eM
		goto em
	}
	hw = hv
	eN = jt
	ju = eM
	goto ek
p:
	Y = hH
	eU = jP
en:
	jQ = -1
	hJ = base.I32_wrap_i64(base.I64_clz(eU)) ^ 63
	jR = eU & (jQ<<(uint(base.I64_extend_i32_u(hJ))%64) ^ jQ)
	et = aP + hI<<2 + hJ<<2
	if Y == et {
		goto eo
	}
	kZ = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 4)))
	k0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(et))) = k0
	*I(p.Add(a, u(Y))) = kZ
eo:
	if base.B2i32(jR == 0) == 0 {
		Y = Y + -4
		eU = jR
		goto en
	}
	cc = Y + 0
	goto i
ae:
	kY = base.B2i32(z == 0)
	if z == 0 {
		goto ep
	}
	es = 0
eq:
	if kY == 0 {
		goto er
	}
	cc = aP + es<<2
	goto i
af:
	jD = 0
	X = V
	jE = jD
	aj = jD
es:
	kN = *I(p.Add(a, base.MemoryEA(m, v(u(X+-12)), 0, 4)))
	kO = *I(p.Add(a, base.MemoryEA(m, v(u(X+-8)), 0, 4)))
	kP = *I(p.Add(a, base.MemoryEA(m, v(u(X+-4)), 0, 4)))
	kQ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	jF = base.I64_extend_i32_u(base.B2i32(kN < f))<<(uint(aj+3)%64) | (base.I64_extend_i32_u(base.B2i32(kO < f))<<(uint(aj+2)%64) | (base.I64_extend_i32_u(base.B2i32(kP < f))<<(uint(aj+1)%64) | (base.I64_extend_i32_u(base.B2i32(kQ < f))<<(uint(aj)%64) | jE)))
	hy = X + -16
	eQ = aj + 4
	if eQ != jA&2147483644 {
		X = hy
		jE = jF
		aj = eQ
		goto es
	}
	hz = hy
	eR = jF
	jG = eQ
	goto ag
aj:
	hD = W
	goto ak
al:
	eq = eo
	goto am
ep:
	es = eo
	goto eq
er:
	hH = V - W<<2
	hI = es
	jP = z
	goto p
q:
	Fn7894(m, c, h, aK, g0)
	a = m.M
	a7 = h + 4
	a8 = aK
	a9 = 0
	goto f
d:
	D = cL
	goto b
at:
	cu = *I(p.Add(a, u(c)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if cv < cu {
		goto et
	}
	h0 = cv
eu:
	*I(p.Add(a, v(u(c))+4)) = h0
	if cu < cv {
		goto ev
	}
	h1 = cv
ew:
	*I(p.Add(a, u(c))) = h1
	Z = h + -4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if cx < cw {
		goto ex
	}
	h2 = cx
ey:
	*I(p.Add(a, u(Z))) = h2
	if cw < cx {
		goto ez
	}
	h3 = cx
eA:
	*I(p.Add(a, v(u(c))+12)) = h3
	cy = *I(p.Add(a, u(Z)))
	cz = *I(p.Add(a, v(u(c))+8))
	if cz < cy {
		goto eB
	}
	h4 = cz
eC:
	*I(p.Add(a, u(Z))) = h4
	if cy < cz {
		goto eD
	}
	cA = cz
eE:
	cB = *I(p.Add(a, v(u(c))+12))
	if cB < cA {
		goto eF
	}
	h5 = cB
eG:
	*I(p.Add(a, v(u(c))+12)) = h5
	k4 = *I(p.Add(a, v(u(c))+8))
	if cA < cB {
		goto eH
	}
	h6 = cB
eI:
	*I(p.Add(a, v(u(c))+8)) = h6
	cC = *I(p.Add(a, v(u(c))+4))
	cD = *I(p.Add(a, u(Z)))
	if cD < cC {
		goto eJ
	}
	h7 = cD
eK:
	*I(p.Add(a, u(Z))) = h7
	cE = *I(p.Add(a, v(u(c))+12))
	aT = *I(p.Add(a, u(c)))
	if aT < cE {
		goto eL
	}
	aU = aT
eM:
	if cC < cD {
		goto eN
	}
	aa = cD
eO:
	if aa < aU {
		goto eP
	}
	h8 = aa
eQ:
	*I(p.Add(a, v(u(c))+12)) = h8
	cF = *I(p.Add(a, v(u(c))+8))
	if cE < aT {
		goto eR
	}
	cG = aT
eS:
	if cG < cF {
		goto eT
	}
	h9 = cF
eU:
	*I(p.Add(a, u(c))) = h9
	if aU < aa {
		goto eV
	}
	cH = aa
eW:
	if cF < cG {
		goto eX
	}
	aV = cF
eY:
	if aV < cH {
		goto eZ
	}
	ia = aV
e0:
	*I(p.Add(a, v(u(c))+8)) = ia
	if cH < aV {
		goto e1
	}
	ib = aV
e2:
	*I(p.Add(a, v(u(c))+4)) = ib
	D = 1
	goto b
as:
	cl = *I(p.Add(a, u(c)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if cm < cl {
		goto e3
	}
	hS = cm
e4:
	*I(p.Add(a, v(u(c))+8)) = hS
	if cl < cm {
		goto e5
	}
	hT = cm
e6:
	*I(p.Add(a, u(c))) = hT
	cn = h + -4
	co = *I(p.Add(a, v(u(c))+4))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if cp < co {
		goto e7
	}
	hU = cp
e8:
	*I(p.Add(a, u(cn))) = hU
	cq = *I(p.Add(a, u(c)))
	if co < cp {
		goto e9
	}
	aR = cp
fa:
	if aR < cq {
		goto fb
	}
	hV = aR
fc:
	*I(p.Add(a, v(u(c))+4)) = hV
	if cq < aR {
		goto fd
	}
	hW = aR
fe:
	*I(p.Add(a, u(c))) = hW
	cr = *I(p.Add(a, v(u(c))+8))
	cs = *I(p.Add(a, u(cn)))
	if cs < cr {
		goto ff
	}
	hX = cs
fg:
	*I(p.Add(a, u(cn))) = hX
	ct = *I(p.Add(a, v(u(c))+4))
	if cr < cs {
		goto fh
	}
	aS = cs
fi:
	if aS < ct {
		goto fj
	}
	hY = aS
fk:
	*I(p.Add(a, v(u(c))+8)) = hY
	if ct < aS {
		goto fl
	}
	hZ = aS
fm:
	*I(p.Add(a, v(u(c))+4)) = hZ
	D = 1
	goto b
ar:
	ce = h + -4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	if cg < cf {
		goto fn
	}
	hN = cg
fo:
	*I(p.Add(a, u(ce))) = hN
	if cf < cg {
		goto fp
	}
	hO = cg
fq:
	*I(p.Add(a, v(u(c))+4)) = hO
	ch = *I(p.Add(a, u(ce)))
	ci = *I(p.Add(a, u(c)))
	if ci < ch {
		goto fr
	}
	hP = ci
fs:
	*I(p.Add(a, u(ce))) = hP
	if ch < ci {
		goto ft
	}
	cj = ci
fu:
	ck = *I(p.Add(a, v(u(c))+4))
	if ck < cj {
		goto fv
	}
	hQ = ck
fw:
	*I(p.Add(a, v(u(c))+4)) = hQ
	k3 = *I(p.Add(a, u(c)))
	if cj < ck {
		goto fx
	}
	hR = ck
fy:
	*I(p.Add(a, u(c))) = hR
	D = 1
	goto b
aq:
	hK = h + -4
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(hK)), 0, 4)))
	hM = *I(p.Add(a, u(c)))
	if hM <= hL {
		cL = eu
		goto d
	}
	*I(p.Add(a, u(c))) = hL
	*I(p.Add(a, u(hK))) = hM
	D = 1
	goto b
fn:
	hN = cf
	goto fo
fp:
	hO = cf
	goto fq
fr:
	hP = ch
	goto fs
ft:
	cj = ch
	goto fu
fv:
	hQ = cj
	goto fw
fx:
	hR = k3
	goto fy
e3:
	hS = cl
	goto e4
e5:
	hT = cl
	goto e6
e7:
	hU = co
	goto e8
e9:
	aR = co
	goto fa
fb:
	hV = cq
	goto fc
fd:
	hW = cq
	goto fe
ff:
	hX = cr
	goto fg
fh:
	aS = cr
	goto fi
fj:
	hY = ct
	goto fk
fl:
	hZ = ct
	goto fm
et:
	h0 = cu
	goto eu
ev:
	h1 = cu
	goto ew
ex:
	h2 = cw
	goto ey
ez:
	h3 = cw
	goto eA
eB:
	h4 = cy
	goto eC
eD:
	cA = cy
	goto eE
eF:
	h5 = cA
	goto eG
eH:
	h6 = k4
	goto eI
eJ:
	h7 = cC
	goto eK
eL:
	aU = cE
	goto eM
eN:
	aa = cC
	goto eO
eP:
	h8 = aU
	goto eQ
eR:
	cG = cE
	goto eS
eT:
	h9 = aT
	goto eU
eV:
	cH = aU
	goto eW
eX:
	aV = cG
	goto eY
eZ:
	ia = cH
	goto e0
e1:
	ib = aa
	goto e2
au:
	aW = cI
	goto av
aw:
	ic = aW
	goto ax
ay:
	ab = cI
	goto az
aA:
	id = w
	goto aB
aC:
	ie = aW
	goto aD
aE:
	ig = ab
	goto aF
fz:
	cL = 1
	goto d
r:
	is = 4
	it = aX + is
	if it != h {
		ev = aX
		ew = it
		ey = ir
		eA = ez + is
		ij = ev
		aX = ew
		ex = ey
		ez = eA
		goto aG
	}
	goto fz
fA:
	ip = in + 4
	goto aJ
aI:
	im = cK + -4
	in = im + c
	io = *I(p.Add(a, base.MemoryEA(m, v(u(in)), 0, 4)))
	if eB < io {
		cK = im
		il = io
		goto aH
	}
	goto fA
a4:
	if D == 0 {
		goto q
	}
	a7 = d
	a8 = aK
	a9 = an
	goto f
e:
	af = dj
	goto c
aN:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if c3 < c2 {
		goto fB
	}
	iK = c3
fC:
	*I(p.Add(a, v(u(d))+4)) = iK
	if c2 < c3 {
		goto fD
	}
	iL = c3
fE:
	*I(p.Add(a, u(d))) = iL
	ac = e + -4
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if c5 < c4 {
		goto fF
	}
	iM = c5
fG:
	*I(p.Add(a, u(ac))) = iM
	if c4 < c5 {
		goto fH
	}
	iN = c5
fI:
	*I(p.Add(a, v(u(d))+12)) = iN
	c6 = *I(p.Add(a, u(ac)))
	c7 = *I(p.Add(a, v(u(d))+8))
	if c7 < c6 {
		goto fJ
	}
	iO = c7
fK:
	*I(p.Add(a, u(ac))) = iO
	if c6 < c7 {
		goto fL
	}
	c8 = c7
fM:
	c9 = *I(p.Add(a, v(u(d))+12))
	if c9 < c8 {
		goto fN
	}
	iP = c9
fO:
	*I(p.Add(a, v(u(d))+12)) = iP
	k7 = *I(p.Add(a, v(u(d))+8))
	if c8 < c9 {
		goto fP
	}
	iQ = c9
fQ:
	*I(p.Add(a, v(u(d))+8)) = iQ
	da = *I(p.Add(a, v(u(d))+4))
	db = *I(p.Add(a, u(ac)))
	if db < da {
		goto fR
	}
	iR = db
fS:
	*I(p.Add(a, u(ac))) = iR
	dc = *I(p.Add(a, v(u(d))+12))
	a0 = *I(p.Add(a, u(d)))
	if a0 < dc {
		goto fT
	}
	a1 = a0
fU:
	if da < db {
		goto fV
	}
	ad = db
fW:
	if ad < a1 {
		goto fX
	}
	iS = ad
fY:
	*I(p.Add(a, v(u(d))+12)) = iS
	dd = *I(p.Add(a, v(u(d))+8))
	if dc < a0 {
		goto fZ
	}
	de = a0
f0:
	if de < dd {
		goto f1
	}
	iT = dd
f2:
	*I(p.Add(a, u(d))) = iT
	if a1 < ad {
		goto f3
	}
	df = ad
f4:
	if dd < de {
		goto f5
	}
	a2 = dd
f6:
	if a2 < df {
		goto f7
	}
	iU = a2
f8:
	*I(p.Add(a, v(u(d))+8)) = iU
	if df < a2 {
		goto f9
	}
	iV = a2
ga:
	*I(p.Add(a, v(u(d))+4)) = iV
	af = 1
	goto c
aM:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if cU < cT {
		goto gb
	}
	iC = cU
gc:
	*I(p.Add(a, v(u(d))+8)) = iC
	if cT < cU {
		goto gd
	}
	iD = cU
ge:
	*I(p.Add(a, u(d))) = iD
	cV = e + -4
	cW = *I(p.Add(a, v(u(d))+4))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4)))
	if cX < cW {
		goto gf
	}
	iE = cX
gg:
	*I(p.Add(a, u(cV))) = iE
	cY = *I(p.Add(a, u(d)))
	if cW < cX {
		goto gh
	}
	aY = cX
gi:
	if aY < cY {
		goto gj
	}
	iF = aY
gk:
	*I(p.Add(a, v(u(d))+4)) = iF
	if cY < aY {
		goto gl
	}
	iG = aY
gm:
	*I(p.Add(a, u(d))) = iG
	cZ = *I(p.Add(a, v(u(d))+8))
	c0 = *I(p.Add(a, u(cV)))
	if c0 < cZ {
		goto gn
	}
	iH = c0
gp:
	*I(p.Add(a, u(cV))) = iH
	c1 = *I(p.Add(a, v(u(d))+4))
	if cZ < c0 {
		goto gq
	}
	aZ = c0
gr:
	if aZ < c1 {
		goto gs
	}
	iI = aZ
gt:
	*I(p.Add(a, v(u(d))+8)) = iI
	if c1 < aZ {
		goto gu
	}
	iJ = aZ
gv:
	*I(p.Add(a, v(u(d))+4)) = iJ
	af = 1
	goto c
aL:
	cM = e + -4
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	if cO < cN {
		goto gw
	}
	ix = cO
gx:
	*I(p.Add(a, u(cM))) = ix
	if cN < cO {
		goto gy
	}
	iy = cO
gz:
	*I(p.Add(a, v(u(d))+4)) = iy
	cP = *I(p.Add(a, u(cM)))
	cQ = *I(p.Add(a, u(d)))
	if cQ < cP {
		goto gA
	}
	iz = cQ
gB:
	*I(p.Add(a, u(cM))) = iz
	if cP < cQ {
		goto gC
	}
	cR = cQ
gD:
	cS = *I(p.Add(a, v(u(d))+4))
	if cS < cR {
		goto gE
	}
	iA = cS
gF:
	*I(p.Add(a, v(u(d))+4)) = iA
	k6 = *I(p.Add(a, u(d)))
	if cR < cS {
		goto gG
	}
	iB = cS
gH:
	*I(p.Add(a, u(d))) = iB
	af = 1
	goto c
aK:
	iu = e + -4
	iv = *I(p.Add(a, base.MemoryEA(m, v(u(iu)), 0, 4)))
	iw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if iw <= iv {
		dj = eC
		goto e
	}
	*I(p.Add(a, u(d))) = iv
	*I(p.Add(a, u(iu))) = iw
	af = 1
	goto c
gw:
	ix = cN
	goto gx
gy:
	iy = cN
	goto gz
gA:
	iz = cP
	goto gB
gC:
	cR = cP
	goto gD
gE:
	iA = cR
	goto gF
gG:
	iB = k6
	goto gH
gb:
	iC = cT
	goto gc
gd:
	iD = cT
	goto ge
gf:
	iE = cW
	goto gg
gh:
	aY = cW
	goto gi
gj:
	iF = cY
	goto gk
gl:
	iG = cY
	goto gm
gn:
	iH = cZ
	goto gp
gq:
	aZ = cZ
	goto gr
gs:
	iI = c1
	goto gt
gu:
	iJ = c1
	goto gv
fB:
	iK = c2
	goto fC
fD:
	iL = c2
	goto fE
fF:
	iM = c4
	goto fG
fH:
	iN = c4
	goto fI
fJ:
	iO = c6
	goto fK
fL:
	c8 = c6
	goto fM
fN:
	iP = c8
	goto fO
fP:
	iQ = k7
	goto fQ
fR:
	iR = da
	goto fS
fT:
	a1 = dc
	goto fU
fV:
	ad = da
	goto fW
fX:
	iS = a1
	goto fY
fZ:
	de = dc
	goto f0
f1:
	iT = a0
	goto f2
f3:
	df = a1
	goto f4
f5:
	a2 = de
	goto f6
f7:
	iU = df
	goto f8
f9:
	iV = ad
	goto ga
aO:
	a3 = dg
	goto aP
aQ:
	iW = a3
	goto aR
aS:
	ae = dg
	goto aT
aU:
	iX = x
	goto aV
aW:
	iY = a3
	goto aX
aY:
	iZ = ae
	goto aZ
gI:
	dj = 1
	goto e
s:
	ja = 4
	jb = a4 + ja
	if jb != e {
		eD = a4
		eE = jb
		eG = i9
		eI = eH + ja
		i1 = eD
		a4 = eE
		eF = eG
		eH = eI
		goto a0
	}
	goto gI
y:
	i7 = i5 + 4
	goto a3
a2:
	i4 = di + -4
	i5 = i4 + d
	i6 = *I(p.Add(a, base.MemoryEA(m, v(u(i5)), 0, 4)))
	if eJ < i6 {
		di = i4
		i3 = i6
		goto a1
	}
	goto y
	goto y
}
func Fn7899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var jS, am, a7, e, a8, a9, o, ba, bb, c, ds, an, bc, eV, eW, eX i
	var bd, be, bf, eY, eZ, bg, bh, e0, bi, bj, e1, jT, e2, bk, bl, e3 i
	var e4, bm, bn, bo, e5, bp, ao, e6, e7, bq, br, e8, bs, ap, e9, fa i
	var bt, bu, fb, fc, F, bv, bw, fd, fe, bx, by, ff, bz, bA, fg, jU i
	var fh, bB, bC, fi, bD, aq, ar, G, fj, bE, bF, fk, bG, as, fl, fm i
	var dt, fn, du, dv, dw, dx, dy, dz, dA, fo, fp, bH, fq, fr, fs, ft i
	var fu, fv, dB, dC, bI, dD, dE, fw, fx, bJ, fy, fz, fA, fB, fC, l i
	var dF, H, dG, fD, fE, fF, dH, J, fG, jV, at, au, jW, fH, fI, fJ i
	var fK, dI, fL, dJ, dK, dL, fM, dM, fN, dN, dO, dP, fO, fP, dQ, fQ i
	var K, fR, jX, av, aw, jY, fS, fT, fU, fV, dR, fW, fX, dS, bK, ax i
	var fY, L, ay, jZ, fZ, f0, f1, f2, dT, f3, dU, dV, f4, dW, f5, dX i
	var dY, dZ, f6, f7, d0, f8, N, f9, j0, az, aA, j1, ga, gb, gc, gd i
	var d1, ge, gf, gg, aB, gh, d2, d3, gi, gj, gk, gl, gm, bL, gn, j2 i
	var aC, gp, aD, j3, gq, gr, gs, gt, q, d4, bM, j4, gu, gv, gw, gx i
	var gy, d5, gz, d6, gA, d7, d8, d9, ea, eb, gB, gC, gD, g, r, bN i
	var gE, gF, bO, bP, gG, j5, bQ, aE, j6, gH, j7, gI, A, bR, bS, gJ i
	var gK, bT, bU, gL, j8, bV, aF, j9, gM, ka, gN, bW, bX, gO, gP, bY i
	var bZ, gQ, kb, b0, aG, kc, gR, b1, kd, aH, aI, s, gS, O, ke, gT i
	var gU, ec, kf, b2, gV, gW, b3, b4, gX, kg, b5, aJ, kh, gY, ki, gZ i
	var aK, g0, kj, t, kk, P, kl, g1, ed, km, C, g2, ee, kn, b6, ko i
	var kp, g3, ef, eg, g4, g5, aL, g6, g7, b7, g8, eh, ei, kq, g9, f i
	var kr, Q, ks, ha, ej, kt, n, hb, ek, ku, R, kv, kw, kx, b8, el i
	var hc, b9, ca, S, ky, kz, kA, kB, T, kC, kD, kE, kF, hd, he, kG i
	var hf, kH, em, hg, aM, hh, aN, hi, hj, hk, hl, hm, hn, ho, hp, hq i
	var hr, hs, cb, ht, hu, aO, U, kI, kJ, kK, kL, hv, hw, en, kM, hx i
	var aP, V, W, eo, X, kN, kO, kP, kQ, hy, hz, ep, kR, hA, hB, kS i
	var hC, kT, kU, hD, hE, kV, eq, hF, aQ, er, kW, kX, hG, kY, es, hH i
	var hI, Y, hJ, et, kZ, k0, cc, cd, k1, h, k2, eu, hK, hL, hM, ce i
	var cf, cg, hN, hO, ch, ci, hP, cj, ck, hQ, k3, hR, cl, cm, hS, hT i
	var cn, co, cp, hU, cq, aR, hV, hW, cr, cs, hX, ct, aS, hY, hZ, cu i
	var cv, h0, h1, Z, cw, cx, h2, h3, cy, cz, h4, cA, cB, h5, k4, h6 i
	var cC, cD, h7, cE, aT, aU, aa, h8, cF, cG, h9, cH, aV, ia, ib, cI i
	var cJ, aW, w, ic, ab, k5, id, ie, ig, ih, ii, ij, ev, aX, ew, ex i
	var ey, ez, eA, eB, ik, cK, il, im, in, io, ip, iq, ir, is, it, cL i
	var D, d, eC, iu, iv, iw, cM, cN, cO, ix, iy, cP, cQ, iz, cR, cS i
	var iA, k6, iB, cT, cU, iC, iD, cV, cW, cX, iE, cY, aY, iF, iG, cZ i
	var c0, iH, c1, aZ, iI, iJ, c2, c3, iK, iL, ac, c4, c5, iM, iN, c6 i
	var c7, iO, c8, c9, iP, k7, iQ, da, db, iR, dc, a0, a1, ad, iS, dd i
	var de, iT, df, a2, iU, iV, dg, dh, a3, x, iW, ae, k8, iX, iY, iZ i
	var i0, i1, eD, a4, eE, eF, eG, eH, eI, eJ, i2, di, i3, i4, i5, i6 i
	var i7, i8, i9, ja, jb, dj, af i
	var jc, eK, eL, jd, je, ag, jf, jg, a5, jh, ji, ah, jj, jk, a6, dk j
	var dl, jl, dm, dn, k, y, jm, jn, jo, jp, jq, jr, js, ai, jt, eM j
	var eN, ju, jv, eO, jw, jx, jy, eP, jz, z, jA, jB, jC, jD, jE, aj j
	var jF, eQ, eR, jG, jH, eS, jI, jJ, jK, ak, do, dp, jL, dq, dr, E j
	var al, eT, jM, jN, jO, jP, eU, jQ, jR j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = jW, jY, jZ, j1, j3, j6, j9, kc, ke, kh, kU, k5, k8
	jS = m.G0
	am = jS - 16
	m.G0 = am
	a7 = l0
	e = l1
	a8 = l2
	a9 = l3
f:
	o = e + -4
	ba = e + -12
	bb = e + -8
	c = a7
	ds = a8
	an = a9
z:
	bc = (e - c) >> 2
	switch bc {
	case 0, 1:
		goto a
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	default:
	}
	if 23 < bc {
		goto E
	}
	dt = c + 4
	fn = base.B2i32(c == e) | base.B2i32(dt == e)
	if an&1 == 0 {
		goto F
	}
	if fn != 0 {
		goto a
	}
	dv = 0
	dx = c
	dz = dt
	du = dv
	dw = dx
	dy = dz
G:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 4, 4)))
	fo = *I(p.Add(a, u(dw)))
	if u(fo) <= u(dA) {
		goto H
	}
	fp = fo
	bH = du
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bH+4)), 0, 4))) = fp
	if bH != 0 {
		goto J
	}
	ft = c
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 4))) = dA
H:
	fu = 4
	fv = dy + fu
	if fv == e {
		goto a
	}
	dv = du + fu
	dx = dy
	dz = fv
	du = dv
	dw = dx
	dy = dz
	goto G
L:
	m.G0 = am + 16
	return
a:
	goto L
M:
	g9 = am + 4
	f = *I(p.Add(a, u(c)))
	kr = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	if u(f) < u(kr) {
		goto N
	}
	Q = c + 4
O:
	if u(e) <= u(Q) {
		n = Q
		goto l
	}
	ks = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if u(ks) <= u(f) {
		Q = Q + 4
		goto O
	}
	n = Q
l:
	if u(e) <= u(n) {
		R = e
		goto P
	}
	hb = e
Q:
	ek = hb + -4
	ku = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4)))
	if u(f) < u(ku) {
		hb = ek
		goto Q
	}
	R = ek
P:
	kv = base.B2i32(u(R) <= u(n))
	if u(R) <= u(n) {
		b8 = n
		goto R
	}
	kw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	kx = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(n))) = kx
	*I(p.Add(a, u(R))) = kw
	b8 = n + 4
R:
	el = R + -4
	hc = el - b8
	if hc < 505 {
		goto S
	}
	jc = 0
	b9 = b8
	ca = el
	eK = jc
	eL = jc
T:
	if eL != 0 {
		a5 = eL
		goto U
	}
	jd = 0
	S = b9
	je = jd
	ag = jd
V:
	ky = *I(p.Add(a, base.MemoryEA(m, v(u(S+12)), 0, 4)))
	kz = *I(p.Add(a, base.MemoryEA(m, v(u(S+8)), 0, 4)))
	kA = *I(p.Add(a, base.MemoryEA(m, v(u(S+4)), 0, 4)))
	kB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	jf = base.I64_extend_i32_u(base.B2i32(u(f) <= u(ky)))<<(uint(ag+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kz)))<<(uint(ag+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kA)))<<(uint(ag+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kB)))<<(uint(ag)%64) | je)))
	jg = ag + 4
	if jg != 64 {
		S = S + 16
		je = jf
		ag = jg
		goto V
	}
	a5 = jf
U:
	if eK != 0 {
		a6 = eK
		goto W
	}
	jh = 0
	T = ca
	ji = jh
	ah = jh
X:
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(T+-12)), 0, 4)))
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(T+-8)), 0, 4)))
	kE = *I(p.Add(a, base.MemoryEA(m, v(u(T+-4)), 0, 4)))
	kF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	jj = base.I64_extend_i32_u(base.B2i32(u(kC) < u(f)))<<(uint(ah+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(kD) < u(f)))<<(uint(ah+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(kE) < u(f)))<<(uint(ah+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(kF) < u(f)))<<(uint(ah)%64) | ji)))
	jk = ah + 4
	if jk != 64 {
		T = T + -16
		ji = jj
		ah = jk
		goto X
	}
	a6 = jj
W:
	if a5 == 0 {
		k = a6
		y = a5
		goto g
	}
	if a6 == 0 {
		k = a6
		y = a5
		goto g
	}
	dk = a6
	dl = a5
Y:
	hd = 2
	he = b9 + base.I32_wrap_i64(base.I64_ctz(dl))<<(uint(hd)%32)
	kG = *I(p.Add(a, base.MemoryEA(m, v(u(he)), 0, 4)))
	hf = ca - base.I32_wrap_i64(base.I64_ctz(dk))<<(uint(hd)%32)
	kH = *I(p.Add(a, base.MemoryEA(m, v(u(hf)), 0, 4)))
	*I(p.Add(a, u(he))) = kH
	*I(p.Add(a, u(hf))) = kG
	jl = -1
	dm = (dl + jl) & dl
	dn = (dk + jl) & dk
	if dn == 0 {
		k = dn
		y = dm
		goto g
	}
	if dm != 0 {
		dk = dn
		dl = dm
		goto Y
	}
	k = dn
	y = dm
g:
	em = base.B2i32(k == 0)
	if k == 0 {
		goto Z
	}
	hg = 0
aa:
	aM = ca + hg
	if y == 0 {
		goto ab
	}
	hh = 0
ac:
	aN = b9 + hh
	hi = aM - aN
	if 504 < hi {
		b9 = aN
		ca = aM
		eK = k
		eL = y
		goto T
	}
	hj = hi >> 2
	if y|k == 0 {
		hm = hj
		hn = em
		ho = aN
		hp = aM
		jm = k
		goto m
	}
	hk = hj + -63
	hl = 64
	if y == 0 {
		hs = em
		cb = aN
		ht = aM
		jn = k
		hu = hl
		aO = hk
		goto n
	}
	hx = em
	aP = aN
	V = aM
	jz = k
	z = y
	W = hk
	eo = hl
ad:
	if hx == 0 {
		ak = jz
		goto o
	}
	if W < 1 {
		goto ae
	}
	jA = base.I64_extend_i32_u(W)
	jB = jA & 3
	if 4 <= u(W) {
		goto af
	}
	jC = 0
	hz = V
	eR = jC
	jG = jC
ag:
	if jB == 0 {
		ak = eR
		goto o
	}
	ep = hz
	jH = eR
	eS = jG
	jI = jB
ah:
	kR = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 0, 4)))
	jJ = base.I64_extend_i32_u(base.B2i32(u(kR) < u(f)))<<(uint(eS)%64) | jH
	jK = jI + -1
	if jK != 0 {
		ep = ep + -4
		jH = jJ
		eS = eS + 1
		jI = jK
		goto ah
	}
	ak = jJ
o:
	if z == 0 {
		E = ak
		al = z
		goto h
	}
	if ak == 0 {
		E = ak
		al = z
		goto h
	}
	do = ak
	dp = z
ai:
	hA = 2
	hB = aP + base.I32_wrap_i64(base.I64_ctz(dp))<<(uint(hA)%32)
	kS = *I(p.Add(a, base.MemoryEA(m, v(u(hB)), 0, 4)))
	hC = V - base.I32_wrap_i64(base.I64_ctz(do))<<(uint(hA)%32)
	kT = *I(p.Add(a, base.MemoryEA(m, v(u(hC)), 0, 4)))
	*I(p.Add(a, u(hB))) = kT
	*I(p.Add(a, u(hC))) = kS
	jL = -1
	dq = (dp + jL) & dp
	dr = (do + jL) & do
	if dr == 0 {
		E = dr
		al = dq
		goto h
	}
	if dq != 0 {
		do = dr
		dp = dq
		goto ai
	}
	E = dr
	al = dq
h:
	kU = base.B2i32(E == 0)
	if E == 0 {
		goto aj
	}
	hD = 0
ak:
	hE = V - hD<<2
	kV = base.B2i32(al == 0)
	if al == 0 {
		goto al
	}
	eq = 0
am:
	if kV == 0 {
		hH = hE
		hI = eq
		jP = al
		goto p
	}
	hF = aP + eq<<2
	if E == 0 {
		cc = hF
		goto i
	}
	aQ = hF
	eT = E
an:
	jM = -1
	jN = base.I64_clz(eT)
	jO = eT & (jM<<(uint(jN^63)%64) ^ jM)
	er = hE + -252 + base.I32_wrap_i64(jN)<<2
	if aQ == er {
		goto ao
	}
	kW = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 0, 4)))
	kX = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	*I(p.Add(a, u(er))) = kX
	*I(p.Add(a, u(aQ))) = kW
ao:
	hG = aQ + 4
	if base.B2i32(jO == 0) == 0 {
		aQ = hG
		eT = jO
		goto an
	}
	cc = hG
i:
	cd = cc + -4
	if c == cd {
		goto ap
	}
	k1 = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	*I(p.Add(a, u(c))) = k1
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(g9)), 0, 4))) = cd
	*I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(g9)), 4, 1))) = b(kv)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	k2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 1))))
	if k2 != 1 {
		goto q
	}
	eu = 1
	switch (h - c) >> 2 {
	case 0, 1:
		cL = eu
		goto d
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	default:
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(cJ) < u(cI) {
		goto au
	}
	aW = cJ
av:
	w = *I(p.Add(a, u(c)))
	if u(w) < u(aW) {
		goto aw
	}
	ic = w
ax:
	*I(p.Add(a, v(u(c))+8)) = ic
	if u(cI) < u(cJ) {
		goto ay
	}
	ab = cJ
az:
	k5 = base.B2i32(u(w) < u(ab))
	if u(w) < u(ab) {
		goto aA
	}
	id = ab
aB:
	*I(p.Add(a, u(c))) = id
	if u(aW) < u(w) {
		goto aC
	}
	ie = w
aD:
	if u(w) < u(ab) {
		goto aE
	}
	ig = ie
aF:
	*I(p.Add(a, v(u(c))+4)) = ig
	ih = c + 12
	if ih == h {
		cL = eu
		goto d
	}
	ii = 8
	ev = c + ii
	ew = ih
	ey = 0
	eA = ii
	ij = ev
	aX = ew
	ex = ey
	ez = eA
aG:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	ik = *I(p.Add(a, base.MemoryEA(m, v(u(ij)), 0, 4)))
	if u(ik) <= u(eB) {
		ir = ex
		goto r
	}
	cK = ez
	il = ik
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+cK+4)), 0, 4))) = il
	if cK != 0 {
		goto aI
	}
	ip = c
aJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(ip)), 0, 4))) = eB
	iq = ex + 1
	if iq != 8 {
		ir = iq
		goto r
	}
	D = base.B2i32(aX+4 == h)
b:
	d = h + 4
	eC = 1
	switch (e - d) >> 2 {
	case 0, 1:
		dj = eC
		goto e
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	default:
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(dh) < u(dg) {
		goto aO
	}
	a3 = dh
aP:
	x = *I(p.Add(a, u(d)))
	if u(x) < u(a3) {
		goto aQ
	}
	iW = x
aR:
	*I(p.Add(a, v(u(d))+8)) = iW
	if u(dg) < u(dh) {
		goto aS
	}
	ae = dh
aT:
	k8 = base.B2i32(u(x) < u(ae))
	if u(x) < u(ae) {
		goto aU
	}
	iX = ae
aV:
	*I(p.Add(a, u(d))) = iX
	if u(a3) < u(x) {
		goto aW
	}
	iY = x
aX:
	if u(x) < u(ae) {
		goto aY
	}
	iZ = iY
aZ:
	*I(p.Add(a, v(u(d))+4)) = iZ
	i0 = h + 16
	if i0 == e {
		dj = eC
		goto e
	}
	eD = h + 12
	eE = i0
	eG = 0
	eI = 8
	i1 = eD
	a4 = eE
	eF = eG
	eH = eI
a0:
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	i2 = *I(p.Add(a, base.MemoryEA(m, v(u(i1)), 0, 4)))
	if u(i2) <= u(eJ) {
		i9 = eF
		goto s
	}
	di = eH
	i3 = i2
a1:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+di+4)), 0, 4))) = i3
	if di != 0 {
		goto a2
	}
	i7 = d
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(i7)), 0, 4))) = eJ
	i8 = eF + 1
	if i8 != 8 {
		i9 = i8
		goto s
	}
	af = base.B2i32(a4+4 == e)
c:
	if af == 0 {
		goto a4
	}
	if D == 0 {
		a7 = c
		e = h
		a8 = aK
		a9 = an
		goto f
	}
	goto a
D:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(bu) < u(bt) {
		goto a5
	}
	fb = bu
a6:
	*I(p.Add(a, v(u(c))+4)) = fb
	if u(bt) < u(bu) {
		goto a7
	}
	fc = bu
a8:
	*I(p.Add(a, u(c))) = fc
	F = e + -4
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if u(bw) < u(bv) {
		goto a9
	}
	fd = bw
ba:
	*I(p.Add(a, u(F))) = fd
	if u(bv) < u(bw) {
		goto bb
	}
	fe = bw
bc:
	*I(p.Add(a, v(u(c))+12)) = fe
	bx = *I(p.Add(a, u(F)))
	by = *I(p.Add(a, v(u(c))+8))
	if u(by) < u(bx) {
		goto bd
	}
	ff = by
be:
	*I(p.Add(a, u(F))) = ff
	if u(bx) < u(by) {
		goto bf
	}
	bz = by
bg:
	bA = *I(p.Add(a, v(u(c))+12))
	if u(bA) < u(bz) {
		goto bh
	}
	fg = bA
bi:
	*I(p.Add(a, v(u(c))+12)) = fg
	jU = *I(p.Add(a, v(u(c))+8))
	if u(bz) < u(bA) {
		goto bj
	}
	fh = bA
bk:
	*I(p.Add(a, v(u(c))+8)) = fh
	bB = *I(p.Add(a, v(u(c))+4))
	bC = *I(p.Add(a, u(F)))
	if u(bC) < u(bB) {
		goto bl
	}
	fi = bC
bm:
	*I(p.Add(a, u(F))) = fi
	bD = *I(p.Add(a, v(u(c))+12))
	aq = *I(p.Add(a, u(c)))
	if u(aq) < u(bD) {
		goto bn
	}
	ar = aq
bo:
	if u(bB) < u(bC) {
		goto bp
	}
	G = bC
bq:
	if u(G) < u(ar) {
		goto br
	}
	fj = G
bs:
	*I(p.Add(a, v(u(c))+12)) = fj
	bE = *I(p.Add(a, v(u(c))+8))
	if u(bD) < u(aq) {
		goto bt
	}
	bF = aq
bu:
	if u(bF) < u(bE) {
		goto bv
	}
	fk = bE
bw:
	*I(p.Add(a, u(c))) = fk
	if u(ar) < u(G) {
		goto bx
	}
	bG = G
by:
	if u(bE) < u(bF) {
		goto bz
	}
	as = bE
bA:
	if u(as) < u(bG) {
		goto bB
	}
	fl = as
bC:
	*I(p.Add(a, v(u(c))+8)) = fl
	if u(bG) < u(as) {
		goto bD
	}
	fm = as
bE:
	*I(p.Add(a, v(u(c))+4)) = fm
	goto a
C:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(bl) < u(bk) {
		goto bF
	}
	e3 = bl
bG:
	*I(p.Add(a, v(u(c))+8)) = e3
	if u(bk) < u(bl) {
		goto bH
	}
	e4 = bl
bI:
	*I(p.Add(a, u(c))) = e4
	bm = e + -4
	bn = *I(p.Add(a, v(u(c))+4))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	if u(bo) < u(bn) {
		goto bJ
	}
	e5 = bo
bK:
	*I(p.Add(a, u(bm))) = e5
	bp = *I(p.Add(a, u(c)))
	if u(bn) < u(bo) {
		goto bL
	}
	ao = bo
bM:
	if u(ao) < u(bp) {
		goto bN
	}
	e6 = ao
bO:
	*I(p.Add(a, v(u(c))+4)) = e6
	if u(bp) < u(ao) {
		goto bP
	}
	e7 = ao
bQ:
	*I(p.Add(a, u(c))) = e7
	bq = *I(p.Add(a, v(u(c))+8))
	br = *I(p.Add(a, u(bm)))
	if u(br) < u(bq) {
		goto bR
	}
	e8 = br
bS:
	*I(p.Add(a, u(bm))) = e8
	bs = *I(p.Add(a, v(u(c))+4))
	if u(bq) < u(br) {
		goto bT
	}
	ap = br
bU:
	if u(ap) < u(bs) {
		goto bV
	}
	e9 = ap
bW:
	*I(p.Add(a, v(u(c))+8)) = e9
	if u(bs) < u(ap) {
		goto bX
	}
	fa = ap
bY:
	*I(p.Add(a, v(u(c))+4)) = fa
	goto a
B:
	bd = e + -4
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if u(bf) < u(be) {
		goto bZ
	}
	eY = bf
b0:
	*I(p.Add(a, u(bd))) = eY
	if u(be) < u(bf) {
		goto b1
	}
	eZ = bf
b2:
	*I(p.Add(a, v(u(c))+4)) = eZ
	bg = *I(p.Add(a, u(bd)))
	bh = *I(p.Add(a, u(c)))
	if u(bh) < u(bg) {
		goto b3
	}
	e0 = bh
b4:
	*I(p.Add(a, u(bd))) = e0
	if u(bg) < u(bh) {
		goto b5
	}
	bi = bh
b6:
	bj = *I(p.Add(a, v(u(c))+4))
	if u(bj) < u(bi) {
		goto b7
	}
	e1 = bj
b8:
	*I(p.Add(a, v(u(c))+4)) = e1
	jT = *I(p.Add(a, u(c)))
	if u(bi) < u(bj) {
		goto b9
	}
	e2 = bj
ca:
	*I(p.Add(a, u(c))) = e2
	goto a
A:
	eV = e + -4
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 0, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(eX) <= u(eW) {
		goto a
	}
	*I(p.Add(a, u(c))) = eW
	*I(p.Add(a, u(eV))) = eX
	goto a
bZ:
	eY = be
	goto b0
b1:
	eZ = be
	goto b2
b3:
	e0 = bg
	goto b4
b5:
	bi = bg
	goto b6
b7:
	e1 = bi
	goto b8
b9:
	e2 = jT
	goto ca
bF:
	e3 = bk
	goto bG
bH:
	e4 = bk
	goto bI
bJ:
	e5 = bn
	goto bK
bL:
	ao = bn
	goto bM
bN:
	e6 = bp
	goto bO
bP:
	e7 = bp
	goto bQ
bR:
	e8 = bq
	goto bS
bT:
	ap = bq
	goto bU
bV:
	e9 = bs
	goto bW
bX:
	fa = bs
	goto bY
a5:
	fb = bt
	goto a6
a7:
	fc = bt
	goto a8
a9:
	fd = bv
	goto ba
bb:
	fe = bv
	goto bc
bd:
	ff = bx
	goto be
bf:
	bz = bx
	goto bg
bh:
	fg = bz
	goto bi
bj:
	fh = jU
	goto bk
bl:
	fi = bB
	goto bm
bn:
	ar = bD
	goto bo
bp:
	G = bB
	goto bq
br:
	fj = ar
	goto bs
bt:
	bF = bD
	goto bu
bv:
	fk = aq
	goto bw
bx:
	bG = ar
	goto by
bz:
	as = bF
	goto bA
bB:
	fl = bG
	goto bC
bD:
	fm = G
	goto bE
E:
	if ds != 0 {
		goto cb
	}
	if c == e {
		goto a
	}
	if c == e {
		goto t
	}
	fB = e - c
	fC = 2
	l = fB >> (uint(fC) % 32)
	if l < fC {
		goto cc
	}
	dF = i(u(l+-2) >> 1)
	H = dF
cd:
	if u(dF) < u(H) {
		goto u
	}
	dG = 2
	fD = c + H<<(uint(dG)%32)
	fE = 1
	fF = H << (uint(fE) % 32)
	dH = fF | fE
	J = c + dH<<(uint(dG)%32)
	fG = fF + dG
	if fG < l {
		goto ce
	}
	jV = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	fK = J
	dI = jV
	fL = dH
cf:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(fD)), 0, 4)))
	if u(dI) < u(dJ) {
		goto u
	}
	dL = fK
	dM = fD
	dN = dI
	dP = fL
	dK = dL
	fM = dM
	fN = dN
	dO = dP
cg:
	*I(p.Add(a, base.MemoryEA(m, v(u(fM)), 0, 4))) = fN
	if dF < dO {
		goto ch
	}
	fO = 1
	fP = dO << (uint(fO) % 32)
	dQ = fP | fO
	fQ = 2
	K = c + dQ<<(uint(fQ)%32)
	fR = fP + fQ
	if fR < l {
		goto ci
	}
	jX = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	fV = K
	dR = jX
	fW = dQ
cj:
	if u(dJ) <= u(dR) {
		dL = fV
		dM = dK
		dN = dR
		dP = fW
		dK = dL
		fM = dM
		fN = dN
		dO = dP
		goto cg
	}
ch:
	*I(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 4))) = dJ
u:
	if 0 < H {
		H = H + -1
		goto cd
	}
cc:
	if e == e {
		goto ck
	}
	fX = c + 8
	dS = c + 4
	bK = e
cl:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(fY) <= u(ax) {
		goto j
	}
	*I(p.Add(a, u(bK))) = fY
	*I(p.Add(a, u(c))) = ax
	if l < 2 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4)))
	if fB != 8 {
		goto cm
	}
	f2 = dS
	dT = L
	f3 = 1
cn:
	if u(dT) < u(ax) {
		goto j
	}
	dV = f2
	dW = c
	dX = dT
	dZ = f3
	dU = dV
	f4 = dW
	f5 = dX
	dY = dZ
co:
	*I(p.Add(a, base.MemoryEA(m, v(u(f4)), 0, 4))) = f5
	if i(u(l+-2)>>1) < dY {
		goto cp
	}
	f6 = 1
	f7 = dY << (uint(f6) % 32)
	d0 = f7 | f6
	f8 = 2
	N = c + d0<<(uint(f8)%32)
	f9 = f7 + f8
	if f9 < l {
		goto cq
	}
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	gd = N
	d1 = j0
	ge = d0
cr:
	if u(ax) <= u(d1) {
		dV = gd
		dW = dU
		dX = d1
		dZ = ge
		dU = dV
		f4 = dW
		f5 = dX
		dY = dZ
		goto co
	}
cp:
	*I(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 4))) = ax
j:
	gf = bK + 4
	if gf != e {
		bK = gf
		goto cl
	}
ck:
	if l < 2 {
		goto t
	}
	gg = e
	aB = l
cs:
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d2 = c
	d3 = 0
ct:
	gi = 1
	gj = d3 << (uint(gi) % 32)
	gk = gj | gi
	gl = 2
	gm = d2 + d3<<(uint(gl)%32)
	bL = gm + 4
	gn = gj + gl
	if gn < aB {
		goto cu
	}
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	gt = j2
	q = bL
	d4 = gk
cv:
	*I(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 4))) = gt
	if d4 <= i(u(aB+-2)>>1) {
		d2 = q
		d3 = d4
		goto ct
	}
	bM = gg + -4
	if q != bM {
		goto cw
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = gh
k:
	if 2 < aB {
		gg = bM
		aB = aB + -1
		goto cs
	}
t:
	goto a
F:
	if fn != 0 {
		goto a
	}
	dC = c
	dD = dt
	dB = dC
	bI = dD
cx:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 4, 4)))
	fw = *I(p.Add(a, u(dB)))
	if u(fw) <= u(dE) {
		goto cy
	}
	fx = fw
	bJ = bI
cz:
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = fx
	fy = bJ + -4
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+-8)), 0, 4)))
	if u(dE) < u(fz) {
		fx = fz
		bJ = fy
		goto cz
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fy)), 0, 4))) = dE
cy:
	fA = bI + 4
	if fA == e {
		goto a
	}
	dC = bI
	dD = fA
	dB = dC
	bI = dD
	goto cx
cA:
	ft = fr + 4
	goto K
J:
	fq = bH + -4
	fr = fq + c
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(fr)), 0, 4)))
	if u(dA) < u(fs) {
		fp = fs
		bH = fq
		goto I
	}
	goto cA
cb:
	g = c + bc<<1&-4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(bc) < 129 {
		goto cB
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(r) < u(bN) {
		goto cC
	}
	gE = r
cD:
	*I(p.Add(a, u(o))) = gE
	if u(bN) < u(r) {
		goto cE
	}
	gF = r
cF:
	*I(p.Add(a, u(g))) = gF
	bO = *I(p.Add(a, u(o)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(bP) < u(bO) {
		goto cG
	}
	gG = bP
cH:
	*I(p.Add(a, u(o))) = gG
	j5 = *I(p.Add(a, u(c)))
	bQ = *I(p.Add(a, u(g)))
	if u(bO) < u(bP) {
		goto cI
	}
	aE = bP
cJ:
	j6 = base.B2i32(u(aE) < u(bQ))
	if u(aE) < u(bQ) {
		goto cK
	}
	gH = bQ
cL:
	*I(p.Add(a, u(c))) = gH
	j7 = *I(p.Add(a, u(g)))
	if u(aE) < u(bQ) {
		goto cM
	}
	gI = aE
cN:
	*I(p.Add(a, u(g))) = gI
	A = g + -4
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if u(bS) < u(bR) {
		goto cO
	}
	gJ = bS
cP:
	*I(p.Add(a, u(bb))) = gJ
	if u(bR) < u(bS) {
		goto cQ
	}
	gK = bS
cR:
	*I(p.Add(a, u(A))) = gK
	bT = *I(p.Add(a, u(bb)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(bU) < u(bT) {
		goto cS
	}
	gL = bU
cT:
	*I(p.Add(a, u(bb))) = gL
	j8 = *I(p.Add(a, v(u(c))+4))
	bV = *I(p.Add(a, u(A)))
	if u(bT) < u(bU) {
		goto cU
	}
	aF = bU
cV:
	j9 = base.B2i32(u(aF) < u(bV))
	if u(aF) < u(bV) {
		goto cW
	}
	gM = bV
cX:
	*I(p.Add(a, v(u(c))+4)) = gM
	ka = *I(p.Add(a, u(A)))
	if u(aF) < u(bV) {
		goto cY
	}
	gN = aF
cZ:
	*I(p.Add(a, u(A))) = gN
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if u(bX) < u(bW) {
		goto c0
	}
	gO = bX
c1:
	*I(p.Add(a, u(ba))) = gO
	if u(bW) < u(bX) {
		goto c2
	}
	gP = bX
c3:
	*I(p.Add(a, v(u(g))+4)) = gP
	bY = *I(p.Add(a, u(ba)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(bZ) < u(bY) {
		goto c4
	}
	gQ = bZ
c5:
	*I(p.Add(a, u(ba))) = gQ
	kb = *I(p.Add(a, v(u(c))+8))
	b0 = *I(p.Add(a, v(u(g))+4))
	if u(bY) < u(bZ) {
		goto c6
	}
	aG = bZ
c7:
	kc = base.B2i32(u(aG) < u(b0))
	if u(aG) < u(b0) {
		goto c8
	}
	gR = b0
c9:
	*I(p.Add(a, v(u(c))+8)) = gR
	b1 = *I(p.Add(a, u(g)))
	kd = *I(p.Add(a, v(u(g))+4))
	if u(aG) < u(b0) {
		goto da
	}
	aH = aG
db:
	if u(aH) < u(b1) {
		goto dc
	}
	aI = aH
dd:
	s = *I(p.Add(a, u(A)))
	if u(s) < u(aI) {
		goto de
	}
	gS = s
df:
	*I(p.Add(a, v(u(g))+4)) = gS
	if u(b1) < u(aH) {
		goto dg
	}
	O = aH
dh:
	ke = base.B2i32(u(s) < u(O))
	if u(s) < u(O) {
		goto di
	}
	gT = O
dj:
	*I(p.Add(a, u(A))) = gT
	if u(aI) < u(s) {
		goto dk
	}
	gU = s
dl:
	if u(s) < u(O) {
		goto dm
	}
	ec = gU
dn:
	*I(p.Add(a, u(g))) = ec
	kf = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = ec
	*I(p.Add(a, u(g))) = kf
do:
	aK = ds + -1
	g0 = an & 1
	if g0 != 0 {
		goto v
	}
	kj = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
	t = *I(p.Add(a, u(c)))
	if u(kj) < u(t) {
		goto v
	}
	kk = *I(p.Add(a, u(o)))
	if u(t) < u(kk) {
		goto dp
	}
	P = c + 4
dq:
	if u(e) <= u(P) {
		C = P
		goto w
	}
	kl = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if u(kl) <= u(t) {
		P = P + 4
		goto dq
	}
	C = P
w:
	if u(e) <= u(C) {
		b6 = e
		goto dr
	}
	g2 = e
ds:
	ee = g2 + -4
	kn = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 4)))
	if u(t) < u(kn) {
		g2 = ee
		goto ds
	}
	b6 = ee
dr:
	if u(b6) <= u(C) {
		eh = C
		goto dt
	}
	ko = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	kp = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	g3 = ko
	ef = b6
	eg = C
	g4 = kp
du:
	*I(p.Add(a, base.MemoryEA(m, v(u(eg)), 0, 4))) = g3
	*I(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 4))) = g4
	g5 = eg
dv:
	aL = g5 + 4
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if u(g6) <= u(t) {
		g5 = aL
		goto dv
	}
	g7 = ef
dw:
	b7 = g7 + -4
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if u(t) < u(g8) {
		g7 = b7
		goto dw
	}
	if u(aL) < u(b7) {
		g3 = g8
		ef = b7
		eg = aL
		g4 = g6
		goto du
	}
	eh = aL
dt:
	ei = eh + -4
	if c == ei {
		goto dx
	}
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4)))
	*I(p.Add(a, u(c))) = kq
dx:
	*I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4))) = t
	c = eh
	ds = aK
	an = 0
	goto z
ce:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	jW = base.B2i32(u(at) < u(au))
	if u(at) < u(au) {
		goto dy
	}
	fH = J
dz:
	if u(at) < u(au) {
		goto dA
	}
	fI = dH
dB:
	if u(au) < u(at) {
		goto dC
	}
	fJ = au
dD:
	fK = fH
	dI = fJ
	fL = fI
	goto cf
dy:
	fH = J + 4
	goto dz
dA:
	fI = fG
	goto dB
dC:
	fJ = at
	goto dD
ci:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	jY = base.B2i32(u(av) < u(aw))
	if u(av) < u(aw) {
		goto dE
	}
	fS = K
dF:
	if u(av) < u(aw) {
		goto dG
	}
	fT = dQ
dH:
	if u(aw) < u(av) {
		goto dI
	}
	fU = aw
dJ:
	fV = fS
	dR = fU
	fW = fT
	goto cj
dE:
	fS = K + 4
	goto dF
dG:
	fT = fR
	goto dH
dI:
	fU = av
	goto dJ
cm:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 4)))
	jZ = base.B2i32(u(L) < u(ay))
	if u(L) < u(ay) {
		goto dK
	}
	fZ = 1
dL:
	if u(L) < u(ay) {
		goto dM
	}
	f0 = dS
dN:
	if u(ay) < u(L) {
		goto dO
	}
	f1 = ay
dP:
	f2 = f0
	dT = f1
	f3 = fZ
	goto cn
dK:
	fZ = 2
	goto dL
dM:
	f0 = fX
	goto dN
dO:
	f1 = L
	goto dP
cq:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	j1 = base.B2i32(u(az) < u(aA))
	if u(az) < u(aA) {
		goto dQ
	}
	ga = N
dR:
	if u(az) < u(aA) {
		goto dS
	}
	gb = d0
dT:
	if u(aA) < u(az) {
		goto dU
	}
	gc = aA
dV:
	gd = ga
	d1 = gc
	ge = gb
	goto cr
dQ:
	ga = N + 4
	goto dR
dS:
	gb = f9
	goto dT
dU:
	gc = az
	goto dV
cu:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	gp = gm + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(gp)), 0, 4)))
	j3 = base.B2i32(u(aC) < u(aD))
	if u(aC) < u(aD) {
		goto dW
	}
	gq = gk
dX:
	if u(aC) < u(aD) {
		goto dY
	}
	gr = bL
dZ:
	if u(aD) < u(aC) {
		goto d0
	}
	gs = aD
d1:
	gt = gs
	q = gr
	d4 = gq
	goto cv
dW:
	gq = gn
	goto dX
dY:
	gr = gp
	goto dZ
d0:
	gs = aC
	goto d1
cw:
	j4 = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = j4
	*I(p.Add(a, u(bM))) = gh
	gu = 2
	gv = (q - c + 4) >> (uint(gu) % 32)
	if gv < gu {
		goto k
	}
	gw = i(u(gv+-2) >> 1)
	gx = c + gw<<2
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(gx)), 0, 4)))
	d5 = *I(p.Add(a, u(q)))
	if u(d5) <= u(gy) {
		goto k
	}
	d6 = gy
	d7 = q
	d9 = gx
	eb = gw
	gz = d6
	gA = d7
	d8 = d9
	ea = eb
d2:
	*I(p.Add(a, base.MemoryEA(m, v(u(gA)), 0, 4))) = gz
	if ea == 0 {
		goto d3
	}
	gB = i(u(ea+-1) >> 1)
	gC = c + gB<<2
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(gC)), 0, 4)))
	if u(gD) < u(d5) {
		d6 = gD
		d7 = d8
		d9 = gC
		eb = gB
		gz = d6
		gA = d7
		d8 = d9
		ea = eb
		goto d2
	}
d3:
	*I(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 4))) = d5
	goto k
cB:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(r) < u(b2) {
		goto d4
	}
	gV = r
d5:
	*I(p.Add(a, u(o))) = gV
	if u(b2) < u(r) {
		goto d6
	}
	gW = r
d7:
	*I(p.Add(a, u(c))) = gW
	b3 = *I(p.Add(a, u(o)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(b4) < u(b3) {
		goto d8
	}
	gX = b4
d9:
	*I(p.Add(a, u(o))) = gX
	kg = *I(p.Add(a, u(g)))
	b5 = *I(p.Add(a, u(c)))
	if u(b3) < u(b4) {
		goto ea
	}
	aJ = b4
eb:
	kh = base.B2i32(u(aJ) < u(b5))
	if u(aJ) < u(b5) {
		goto ec
	}
	gY = b5
ed:
	*I(p.Add(a, u(g))) = gY
	ki = *I(p.Add(a, u(c)))
	if u(aJ) < u(b5) {
		goto ee
	}
	gZ = aJ
ef:
	*I(p.Add(a, u(c))) = gZ
	goto do
cC:
	gE = bN
	goto cD
cE:
	gF = bN
	goto cF
cG:
	gG = bO
	goto cH
cI:
	aE = bO
	goto cJ
cK:
	gH = j5
	goto cL
cM:
	gI = j7
	goto cN
cO:
	gJ = bR
	goto cP
cQ:
	gK = bR
	goto cR
cS:
	gL = bT
	goto cT
cU:
	aF = bT
	goto cV
cW:
	gM = j8
	goto cX
cY:
	gN = ka
	goto cZ
c0:
	gO = bW
	goto c1
c2:
	gP = bW
	goto c3
c4:
	gQ = bY
	goto c5
c6:
	aG = bY
	goto c7
c8:
	gR = kb
	goto c9
da:
	aH = kd
	goto db
dc:
	aI = b1
	goto dd
de:
	gS = aI
	goto df
dg:
	O = b1
	goto dh
di:
	gT = s
	goto dj
dk:
	gU = aI
	goto dl
dm:
	ec = O
	goto dn
d4:
	gV = b2
	goto d5
d6:
	gW = b2
	goto d7
d8:
	gX = b3
	goto d9
ea:
	aJ = b3
	goto eb
ec:
	gY = kg
	goto ed
ee:
	gZ = ki
	goto ef
v:
	goto M
dp:
	g1 = c
eg:
	ed = g1 + 4
	km = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 4)))
	if u(km) <= u(t) {
		g1 = ed
		goto eg
	}
	C = ed
	goto w
N:
	ha = c
eh:
	ej = ha + 4
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 4)))
	if u(kt) <= u(f) {
		ha = ej
		goto eh
	}
	n = ej
	goto l
n:
	if 1 <= aO {
		goto ei
	}
	eP = 0
x:
	hx = hs
	aP = cb
	V = ht
	jz = jn
	z = eP
	W = hu
	eo = aO
	goto ad
m:
	hq = hm + 1
	hr = base.I32_div_s(hq, i(2))
	hs = hn
	cb = ho
	ht = hp
	jn = jm
	hu = hq - hr
	aO = hr
	goto n
S:
	hm = hc >> 2
	hn = 1
	ho = b8
	hp = el
	jm = 0
	goto m
Z:
	hg = -256
	goto aa
ab:
	hh = 256
	goto ac
ei:
	jo = base.I64_extend_i32_u(aO)
	jp = jo & 3
	if 4 <= u(aO) {
		goto ej
	}
	jq = 0
	hw = cb
	eN = jq
	ju = jq
ek:
	if jp == 0 {
		eP = eN
		goto x
	}
	en = hw
	jv = eN
	eO = ju
	jw = jp
el:
	kM = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 4)))
	jx = base.I64_extend_i32_u(base.B2i32(u(f) <= u(kM)))<<(uint(eO)%64) | jv
	jy = jw + -1
	if jy != 0 {
		en = en + 4
		jv = jx
		eO = eO + 1
		jw = jy
		goto el
	}
	eP = jx
	goto x
ej:
	jr = 0
	U = cb
	js = jr
	ai = jr
em:
	kI = *I(p.Add(a, base.MemoryEA(m, v(u(U+12)), 0, 4)))
	kJ = *I(p.Add(a, base.MemoryEA(m, v(u(U+8)), 0, 4)))
	kK = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	kL = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	jt = base.I64_extend_i32_u(base.B2i32(u(f) <= u(kI)))<<(uint(ai+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kJ)))<<(uint(ai+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kK)))<<(uint(ai+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kL)))<<(uint(ai)%64) | js)))
	hv = U + 16
	eM = ai + 4
	if eM != jo&2147483644 {
		U = hv
		js = jt
		ai = eM
		goto em
	}
	hw = hv
	eN = jt
	ju = eM
	goto ek
p:
	Y = hH
	eU = jP
en:
	jQ = -1
	hJ = base.I32_wrap_i64(base.I64_clz(eU)) ^ 63
	jR = eU & (jQ<<(uint(base.I64_extend_i32_u(hJ))%64) ^ jQ)
	et = aP + hI<<2 + hJ<<2
	if Y == et {
		goto eo
	}
	kZ = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 4)))
	k0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(et))) = k0
	*I(p.Add(a, u(Y))) = kZ
eo:
	if base.B2i32(jR == 0) == 0 {
		Y = Y + -4
		eU = jR
		goto en
	}
	cc = Y + 0
	goto i
ae:
	kY = base.B2i32(z == 0)
	if z == 0 {
		goto ep
	}
	es = 0
eq:
	if kY == 0 {
		goto er
	}
	cc = aP + es<<2
	goto i
af:
	jD = 0
	X = V
	jE = jD
	aj = jD
es:
	kN = *I(p.Add(a, base.MemoryEA(m, v(u(X+-12)), 0, 4)))
	kO = *I(p.Add(a, base.MemoryEA(m, v(u(X+-8)), 0, 4)))
	kP = *I(p.Add(a, base.MemoryEA(m, v(u(X+-4)), 0, 4)))
	kQ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	jF = base.I64_extend_i32_u(base.B2i32(u(kN) < u(f)))<<(uint(aj+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(kO) < u(f)))<<(uint(aj+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(kP) < u(f)))<<(uint(aj+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(kQ) < u(f)))<<(uint(aj)%64) | jE)))
	hy = X + -16
	eQ = aj + 4
	if eQ != jA&2147483644 {
		X = hy
		jE = jF
		aj = eQ
		goto es
	}
	hz = hy
	eR = jF
	jG = eQ
	goto ag
aj:
	hD = W
	goto ak
al:
	eq = eo
	goto am
ep:
	es = eo
	goto eq
er:
	hH = V - W<<2
	hI = es
	jP = z
	goto p
q:
	Fn7899(m, c, h, aK, g0)
	a = m.M
	a7 = h + 4
	a8 = aK
	a9 = 0
	goto f
d:
	D = cL
	goto b
at:
	cu = *I(p.Add(a, u(c)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(cv) < u(cu) {
		goto et
	}
	h0 = cv
eu:
	*I(p.Add(a, v(u(c))+4)) = h0
	if u(cu) < u(cv) {
		goto ev
	}
	h1 = cv
ew:
	*I(p.Add(a, u(c))) = h1
	Z = h + -4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if u(cx) < u(cw) {
		goto ex
	}
	h2 = cx
ey:
	*I(p.Add(a, u(Z))) = h2
	if u(cw) < u(cx) {
		goto ez
	}
	h3 = cx
eA:
	*I(p.Add(a, v(u(c))+12)) = h3
	cy = *I(p.Add(a, u(Z)))
	cz = *I(p.Add(a, v(u(c))+8))
	if u(cz) < u(cy) {
		goto eB
	}
	h4 = cz
eC:
	*I(p.Add(a, u(Z))) = h4
	if u(cy) < u(cz) {
		goto eD
	}
	cA = cz
eE:
	cB = *I(p.Add(a, v(u(c))+12))
	if u(cB) < u(cA) {
		goto eF
	}
	h5 = cB
eG:
	*I(p.Add(a, v(u(c))+12)) = h5
	k4 = *I(p.Add(a, v(u(c))+8))
	if u(cA) < u(cB) {
		goto eH
	}
	h6 = cB
eI:
	*I(p.Add(a, v(u(c))+8)) = h6
	cC = *I(p.Add(a, v(u(c))+4))
	cD = *I(p.Add(a, u(Z)))
	if u(cD) < u(cC) {
		goto eJ
	}
	h7 = cD
eK:
	*I(p.Add(a, u(Z))) = h7
	cE = *I(p.Add(a, v(u(c))+12))
	aT = *I(p.Add(a, u(c)))
	if u(aT) < u(cE) {
		goto eL
	}
	aU = aT
eM:
	if u(cC) < u(cD) {
		goto eN
	}
	aa = cD
eO:
	if u(aa) < u(aU) {
		goto eP
	}
	h8 = aa
eQ:
	*I(p.Add(a, v(u(c))+12)) = h8
	cF = *I(p.Add(a, v(u(c))+8))
	if u(cE) < u(aT) {
		goto eR
	}
	cG = aT
eS:
	if u(cG) < u(cF) {
		goto eT
	}
	h9 = cF
eU:
	*I(p.Add(a, u(c))) = h9
	if u(aU) < u(aa) {
		goto eV
	}
	cH = aa
eW:
	if u(cF) < u(cG) {
		goto eX
	}
	aV = cF
eY:
	if u(aV) < u(cH) {
		goto eZ
	}
	ia = aV
e0:
	*I(p.Add(a, v(u(c))+8)) = ia
	if u(cH) < u(aV) {
		goto e1
	}
	ib = aV
e2:
	*I(p.Add(a, v(u(c))+4)) = ib
	D = 1
	goto b
as:
	cl = *I(p.Add(a, u(c)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(cm) < u(cl) {
		goto e3
	}
	hS = cm
e4:
	*I(p.Add(a, v(u(c))+8)) = hS
	if u(cl) < u(cm) {
		goto e5
	}
	hT = cm
e6:
	*I(p.Add(a, u(c))) = hT
	cn = h + -4
	co = *I(p.Add(a, v(u(c))+4))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if u(cp) < u(co) {
		goto e7
	}
	hU = cp
e8:
	*I(p.Add(a, u(cn))) = hU
	cq = *I(p.Add(a, u(c)))
	if u(co) < u(cp) {
		goto e9
	}
	aR = cp
fa:
	if u(aR) < u(cq) {
		goto fb
	}
	hV = aR
fc:
	*I(p.Add(a, v(u(c))+4)) = hV
	if u(cq) < u(aR) {
		goto fd
	}
	hW = aR
fe:
	*I(p.Add(a, u(c))) = hW
	cr = *I(p.Add(a, v(u(c))+8))
	cs = *I(p.Add(a, u(cn)))
	if u(cs) < u(cr) {
		goto ff
	}
	hX = cs
fg:
	*I(p.Add(a, u(cn))) = hX
	ct = *I(p.Add(a, v(u(c))+4))
	if u(cr) < u(cs) {
		goto fh
	}
	aS = cs
fi:
	if u(aS) < u(ct) {
		goto fj
	}
	hY = aS
fk:
	*I(p.Add(a, v(u(c))+8)) = hY
	if u(ct) < u(aS) {
		goto fl
	}
	hZ = aS
fm:
	*I(p.Add(a, v(u(c))+4)) = hZ
	D = 1
	goto b
ar:
	ce = h + -4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	if u(cg) < u(cf) {
		goto fn
	}
	hN = cg
fo:
	*I(p.Add(a, u(ce))) = hN
	if u(cf) < u(cg) {
		goto fp
	}
	hO = cg
fq:
	*I(p.Add(a, v(u(c))+4)) = hO
	ch = *I(p.Add(a, u(ce)))
	ci = *I(p.Add(a, u(c)))
	if u(ci) < u(ch) {
		goto fr
	}
	hP = ci
fs:
	*I(p.Add(a, u(ce))) = hP
	if u(ch) < u(ci) {
		goto ft
	}
	cj = ci
fu:
	ck = *I(p.Add(a, v(u(c))+4))
	if u(ck) < u(cj) {
		goto fv
	}
	hQ = ck
fw:
	*I(p.Add(a, v(u(c))+4)) = hQ
	k3 = *I(p.Add(a, u(c)))
	if u(cj) < u(ck) {
		goto fx
	}
	hR = ck
fy:
	*I(p.Add(a, u(c))) = hR
	D = 1
	goto b
aq:
	hK = h + -4
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(hK)), 0, 4)))
	hM = *I(p.Add(a, u(c)))
	if u(hM) <= u(hL) {
		cL = eu
		goto d
	}
	*I(p.Add(a, u(c))) = hL
	*I(p.Add(a, u(hK))) = hM
	D = 1
	goto b
fn:
	hN = cf
	goto fo
fp:
	hO = cf
	goto fq
fr:
	hP = ch
	goto fs
ft:
	cj = ch
	goto fu
fv:
	hQ = cj
	goto fw
fx:
	hR = k3
	goto fy
e3:
	hS = cl
	goto e4
e5:
	hT = cl
	goto e6
e7:
	hU = co
	goto e8
e9:
	aR = co
	goto fa
fb:
	hV = cq
	goto fc
fd:
	hW = cq
	goto fe
ff:
	hX = cr
	goto fg
fh:
	aS = cr
	goto fi
fj:
	hY = ct
	goto fk
fl:
	hZ = ct
	goto fm
et:
	h0 = cu
	goto eu
ev:
	h1 = cu
	goto ew
ex:
	h2 = cw
	goto ey
ez:
	h3 = cw
	goto eA
eB:
	h4 = cy
	goto eC
eD:
	cA = cy
	goto eE
eF:
	h5 = cA
	goto eG
eH:
	h6 = k4
	goto eI
eJ:
	h7 = cC
	goto eK
eL:
	aU = cE
	goto eM
eN:
	aa = cC
	goto eO
eP:
	h8 = aU
	goto eQ
eR:
	cG = cE
	goto eS
eT:
	h9 = aT
	goto eU
eV:
	cH = aU
	goto eW
eX:
	aV = cG
	goto eY
eZ:
	ia = cH
	goto e0
e1:
	ib = aa
	goto e2
au:
	aW = cI
	goto av
aw:
	ic = aW
	goto ax
ay:
	ab = cI
	goto az
aA:
	id = w
	goto aB
aC:
	ie = aW
	goto aD
aE:
	ig = ab
	goto aF
fz:
	cL = 1
	goto d
r:
	is = 4
	it = aX + is
	if it != h {
		ev = aX
		ew = it
		ey = ir
		eA = ez + is
		ij = ev
		aX = ew
		ex = ey
		ez = eA
		goto aG
	}
	goto fz
fA:
	ip = in + 4
	goto aJ
aI:
	im = cK + -4
	in = im + c
	io = *I(p.Add(a, base.MemoryEA(m, v(u(in)), 0, 4)))
	if u(eB) < u(io) {
		cK = im
		il = io
		goto aH
	}
	goto fA
a4:
	if D == 0 {
		goto q
	}
	a7 = d
	a8 = aK
	a9 = an
	goto f
e:
	af = dj
	goto c
aN:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(c3) < u(c2) {
		goto fB
	}
	iK = c3
fC:
	*I(p.Add(a, v(u(d))+4)) = iK
	if u(c2) < u(c3) {
		goto fD
	}
	iL = c3
fE:
	*I(p.Add(a, u(d))) = iL
	ac = e + -4
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if u(c5) < u(c4) {
		goto fF
	}
	iM = c5
fG:
	*I(p.Add(a, u(ac))) = iM
	if u(c4) < u(c5) {
		goto fH
	}
	iN = c5
fI:
	*I(p.Add(a, v(u(d))+12)) = iN
	c6 = *I(p.Add(a, u(ac)))
	c7 = *I(p.Add(a, v(u(d))+8))
	if u(c7) < u(c6) {
		goto fJ
	}
	iO = c7
fK:
	*I(p.Add(a, u(ac))) = iO
	if u(c6) < u(c7) {
		goto fL
	}
	c8 = c7
fM:
	c9 = *I(p.Add(a, v(u(d))+12))
	if u(c9) < u(c8) {
		goto fN
	}
	iP = c9
fO:
	*I(p.Add(a, v(u(d))+12)) = iP
	k7 = *I(p.Add(a, v(u(d))+8))
	if u(c8) < u(c9) {
		goto fP
	}
	iQ = c9
fQ:
	*I(p.Add(a, v(u(d))+8)) = iQ
	da = *I(p.Add(a, v(u(d))+4))
	db = *I(p.Add(a, u(ac)))
	if u(db) < u(da) {
		goto fR
	}
	iR = db
fS:
	*I(p.Add(a, u(ac))) = iR
	dc = *I(p.Add(a, v(u(d))+12))
	a0 = *I(p.Add(a, u(d)))
	if u(a0) < u(dc) {
		goto fT
	}
	a1 = a0
fU:
	if u(da) < u(db) {
		goto fV
	}
	ad = db
fW:
	if u(ad) < u(a1) {
		goto fX
	}
	iS = ad
fY:
	*I(p.Add(a, v(u(d))+12)) = iS
	dd = *I(p.Add(a, v(u(d))+8))
	if u(dc) < u(a0) {
		goto fZ
	}
	de = a0
f0:
	if u(de) < u(dd) {
		goto f1
	}
	iT = dd
f2:
	*I(p.Add(a, u(d))) = iT
	if u(a1) < u(ad) {
		goto f3
	}
	df = ad
f4:
	if u(dd) < u(de) {
		goto f5
	}
	a2 = dd
f6:
	if u(a2) < u(df) {
		goto f7
	}
	iU = a2
f8:
	*I(p.Add(a, v(u(d))+8)) = iU
	if u(df) < u(a2) {
		goto f9
	}
	iV = a2
ga:
	*I(p.Add(a, v(u(d))+4)) = iV
	af = 1
	goto c
aM:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(cU) < u(cT) {
		goto gb
	}
	iC = cU
gc:
	*I(p.Add(a, v(u(d))+8)) = iC
	if u(cT) < u(cU) {
		goto gd
	}
	iD = cU
ge:
	*I(p.Add(a, u(d))) = iD
	cV = e + -4
	cW = *I(p.Add(a, v(u(d))+4))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4)))
	if u(cX) < u(cW) {
		goto gf
	}
	iE = cX
gg:
	*I(p.Add(a, u(cV))) = iE
	cY = *I(p.Add(a, u(d)))
	if u(cW) < u(cX) {
		goto gh
	}
	aY = cX
gi:
	if u(aY) < u(cY) {
		goto gj
	}
	iF = aY
gk:
	*I(p.Add(a, v(u(d))+4)) = iF
	if u(cY) < u(aY) {
		goto gl
	}
	iG = aY
gm:
	*I(p.Add(a, u(d))) = iG
	cZ = *I(p.Add(a, v(u(d))+8))
	c0 = *I(p.Add(a, u(cV)))
	if u(c0) < u(cZ) {
		goto gn
	}
	iH = c0
gp:
	*I(p.Add(a, u(cV))) = iH
	c1 = *I(p.Add(a, v(u(d))+4))
	if u(cZ) < u(c0) {
		goto gq
	}
	aZ = c0
gr:
	if u(aZ) < u(c1) {
		goto gs
	}
	iI = aZ
gt:
	*I(p.Add(a, v(u(d))+8)) = iI
	if u(c1) < u(aZ) {
		goto gu
	}
	iJ = aZ
gv:
	*I(p.Add(a, v(u(d))+4)) = iJ
	af = 1
	goto c
aL:
	cM = e + -4
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	if u(cO) < u(cN) {
		goto gw
	}
	ix = cO
gx:
	*I(p.Add(a, u(cM))) = ix
	if u(cN) < u(cO) {
		goto gy
	}
	iy = cO
gz:
	*I(p.Add(a, v(u(d))+4)) = iy
	cP = *I(p.Add(a, u(cM)))
	cQ = *I(p.Add(a, u(d)))
	if u(cQ) < u(cP) {
		goto gA
	}
	iz = cQ
gB:
	*I(p.Add(a, u(cM))) = iz
	if u(cP) < u(cQ) {
		goto gC
	}
	cR = cQ
gD:
	cS = *I(p.Add(a, v(u(d))+4))
	if u(cS) < u(cR) {
		goto gE
	}
	iA = cS
gF:
	*I(p.Add(a, v(u(d))+4)) = iA
	k6 = *I(p.Add(a, u(d)))
	if u(cR) < u(cS) {
		goto gG
	}
	iB = cS
gH:
	*I(p.Add(a, u(d))) = iB
	af = 1
	goto c
aK:
	iu = e + -4
	iv = *I(p.Add(a, base.MemoryEA(m, v(u(iu)), 0, 4)))
	iw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(iw) <= u(iv) {
		dj = eC
		goto e
	}
	*I(p.Add(a, u(d))) = iv
	*I(p.Add(a, u(iu))) = iw
	af = 1
	goto c
gw:
	ix = cN
	goto gx
gy:
	iy = cN
	goto gz
gA:
	iz = cP
	goto gB
gC:
	cR = cP
	goto gD
gE:
	iA = cR
	goto gF
gG:
	iB = k6
	goto gH
gb:
	iC = cT
	goto gc
gd:
	iD = cT
	goto ge
gf:
	iE = cW
	goto gg
gh:
	aY = cW
	goto gi
gj:
	iF = cY
	goto gk
gl:
	iG = cY
	goto gm
gn:
	iH = cZ
	goto gp
gq:
	aZ = cZ
	goto gr
gs:
	iI = c1
	goto gt
gu:
	iJ = c1
	goto gv
fB:
	iK = c2
	goto fC
fD:
	iL = c2
	goto fE
fF:
	iM = c4
	goto fG
fH:
	iN = c4
	goto fI
fJ:
	iO = c6
	goto fK
fL:
	c8 = c6
	goto fM
fN:
	iP = c8
	goto fO
fP:
	iQ = k7
	goto fQ
fR:
	iR = da
	goto fS
fT:
	a1 = dc
	goto fU
fV:
	ad = da
	goto fW
fX:
	iS = a1
	goto fY
fZ:
	de = dc
	goto f0
f1:
	iT = a0
	goto f2
f3:
	df = a1
	goto f4
f5:
	a2 = de
	goto f6
f7:
	iU = df
	goto f8
f9:
	iV = ad
	goto ga
aO:
	a3 = dg
	goto aP
aQ:
	iW = a3
	goto aR
aS:
	ae = dg
	goto aT
aU:
	iX = x
	goto aV
aW:
	iY = a3
	goto aX
aY:
	iZ = ae
	goto aZ
gI:
	dj = 1
	goto e
s:
	ja = 4
	jb = a4 + ja
	if jb != e {
		eD = a4
		eE = jb
		eG = i9
		eI = eH + ja
		i1 = eD
		a4 = eE
		eF = eG
		eH = eI
		goto a0
	}
	goto gI
y:
	i7 = i5 + 4
	goto a3
a2:
	i4 = di + -4
	i5 = i4 + d
	i6 = *I(p.Add(a, base.MemoryEA(m, v(u(i5)), 0, 4)))
	if u(eJ) < u(i6) {
		di = i4
		i3 = i6
		goto a1
	}
	goto y
	goto y
}
func Fn7904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var jS, am, a7, e, a8, a9, o, ba, bb, c, ds, an, bc, eV, eW, eX i
	var bd, be, bf, eY, eZ, bg, bh, e0, bi, bj, e1, jT, e2, bk, bl, e3 i
	var e4, bm, bn, bo, e5, bp, ao, e6, e7, bq, br, e8, bs, ap, e9, fa i
	var bt, bu, fb, fc, F, bv, bw, fd, fe, bx, by, ff, bz, bA, fg, jU i
	var fh, bB, bC, fi, bD, aq, ar, G, fj, bE, bF, fk, bG, as, fl, fm i
	var dt, fn, du, dv, dw, dx, dy, dz, dA, fo, fp, bH, fq, fr, fs, ft i
	var fu, fv, dB, dC, bI, dD, dE, fw, fx, bJ, fy, fz, fA, fB, fC, l i
	var dF, H, dG, fD, fE, fF, dH, J, fG, jV, at, au, jW, fH, fI, fJ i
	var fK, dI, fL, dJ, dK, dL, fM, dM, fN, dN, dO, dP, fO, fP, dQ, fQ i
	var K, fR, jX, av, aw, jY, fS, fT, fU, fV, dR, fW, fX, dS, bK, ax i
	var fY, L, ay, jZ, fZ, f0, f1, f2, dT, f3, dU, dV, f4, dW, f5, dX i
	var dY, dZ, f6, f7, d0, f8, N, f9, j0, az, aA, j1, ga, gb, gc, gd i
	var d1, ge, gf, gg, aB, gh, d2, d3, gi, gj, gk, gl, gm, bL, gn, j2 i
	var aC, gp, aD, j3, gq, gr, gs, gt, q, d4, bM, j4, gu, gv, gw, gx i
	var gy, d5, gz, d6, gA, d7, d8, d9, ea, eb, gB, gC, gD, g, r, bN i
	var gE, gF, bO, bP, gG, j5, bQ, aE, j6, gH, j7, gI, A, bR, bS, gJ i
	var gK, bT, bU, gL, j8, bV, aF, j9, gM, ka, gN, bW, bX, gO, gP, bY i
	var bZ, gQ, kb, b0, aG, kc, gR, b1, kd, aH, aI, s, gS, O, ke, gT i
	var gU, ec, kf, b2, gV, gW, b3, b4, gX, kg, b5, aJ, kh, gY, ki, gZ i
	var aK, g0, kj, t, kk, P, kl, g1, ed, km, C, g2, ee, kn, b6, ko i
	var kp, g3, ef, eg, g4, g5, aL, g6, g7, b7, g8, eh, ei, kq, g9, f i
	var kr, Q, ks, ha, ej, kt, n, hb, ek, ku, R, kv, kw, kx, b8, el i
	var hc, b9, ca, S, ky, kz, kA, kB, T, kC, kD, kE, kF, hd, he, kG i
	var hf, kH, em, hg, aM, hh, aN, hi, hj, hk, hl, hm, hn, ho, hp, hq i
	var hr, hs, cb, ht, hu, aO, U, kI, kJ, kK, kL, hv, hw, en, kM, hx i
	var aP, V, W, eo, X, kN, kO, kP, kQ, hy, hz, ep, kR, hA, hB, kS i
	var hC, kT, kU, hD, hE, kV, eq, hF, aQ, er, kW, kX, hG, kY, es, hH i
	var hI, Y, hJ, et, kZ, k0, cc, cd, k1, h, k2, eu, hK, hL, hM, ce i
	var cf, cg, hN, hO, ch, ci, hP, cj, ck, hQ, k3, hR, cl, cm, hS, hT i
	var cn, co, cp, hU, cq, aR, hV, hW, cr, cs, hX, ct, aS, hY, hZ, cu i
	var cv, h0, h1, Z, cw, cx, h2, h3, cy, cz, h4, cA, cB, h5, k4, h6 i
	var cC, cD, h7, cE, aT, aU, aa, h8, cF, cG, h9, cH, aV, ia, ib, cI i
	var cJ, aW, w, ic, ab, k5, id, ie, ig, ih, ii, ij, ev, aX, ew, ex i
	var ey, ez, eA, eB, ik, cK, il, im, in, io, ip, iq, ir, is, it, cL i
	var D, d, eC, iu, iv, iw, cM, cN, cO, ix, iy, cP, cQ, iz, cR, cS i
	var iA, k6, iB, cT, cU, iC, iD, cV, cW, cX, iE, cY, aY, iF, iG, cZ i
	var c0, iH, c1, aZ, iI, iJ, c2, c3, iK, iL, ac, c4, c5, iM, iN, c6 i
	var c7, iO, c8, c9, iP, k7, iQ, da, db, iR, dc, a0, a1, ad, iS, dd i
	var de, iT, df, a2, iU, iV, dg, dh, a3, x, iW, ae, k8, iX, iY, iZ i
	var i0, i1, eD, a4, eE, eF, eG, eH, eI, eJ, i2, di, i3, i4, i5, i6 i
	var i7, i8, i9, ja, jb, dj, af i
	var jc, eK, eL, jd, je, ag, jf, jg, a5, jh, ji, ah, jj, jk, a6, dk j
	var dl, jl, dm, dn, k, y, jm, jn, jo, jp, jq, jr, js, ai, jt, eM j
	var eN, ju, jv, eO, jw, jx, jy, eP, jz, z, jA, jB, jC, jD, jE, aj j
	var jF, eQ, eR, jG, jH, eS, jI, jJ, jK, ak, do, dp, jL, dq, dr, E j
	var al, eT, jM, jN, jO, jP, eU, jQ, jR j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = jW, jY, jZ, j1, j3, j6, j9, kc, ke, kh, kU, k5, k8
	jS = m.G0
	am = jS - 16
	m.G0 = am
	a7 = l0
	e = l1
	a8 = l2
	a9 = l3
f:
	o = e + -4
	ba = e + -12
	bb = e + -8
	c = a7
	ds = a8
	an = a9
z:
	bc = (e - c) >> 2
	switch bc {
	case 0, 1:
		goto a
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	default:
	}
	if 23 < bc {
		goto E
	}
	dt = c + 4
	fn = base.B2i32(c == e) | base.B2i32(dt == e)
	if an&1 == 0 {
		goto F
	}
	if fn != 0 {
		goto a
	}
	dv = 0
	dx = c
	dz = dt
	du = dv
	dw = dx
	dy = dz
G:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 4, 4)))
	fo = *I(p.Add(a, u(dw)))
	if u(fo) <= u(dA) {
		goto H
	}
	fp = fo
	bH = du
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bH+4)), 0, 4))) = fp
	if bH != 0 {
		goto J
	}
	ft = c
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 4))) = dA
H:
	fu = 4
	fv = dy + fu
	if fv == e {
		goto a
	}
	dv = du + fu
	dx = dy
	dz = fv
	du = dv
	dw = dx
	dy = dz
	goto G
L:
	m.G0 = am + 16
	return
a:
	goto L
M:
	g9 = am + 4
	f = *I(p.Add(a, u(c)))
	kr = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	if u(f) < u(kr) {
		goto N
	}
	Q = c + 4
O:
	if u(e) <= u(Q) {
		n = Q
		goto l
	}
	ks = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if u(ks) <= u(f) {
		Q = Q + 4
		goto O
	}
	n = Q
l:
	if u(e) <= u(n) {
		R = e
		goto P
	}
	hb = e
Q:
	ek = hb + -4
	ku = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4)))
	if u(f) < u(ku) {
		hb = ek
		goto Q
	}
	R = ek
P:
	kv = base.B2i32(u(R) <= u(n))
	if u(R) <= u(n) {
		b8 = n
		goto R
	}
	kw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	kx = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(n))) = kx
	*I(p.Add(a, u(R))) = kw
	b8 = n + 4
R:
	el = R + -4
	hc = el - b8
	if hc < 505 {
		goto S
	}
	jc = 0
	b9 = b8
	ca = el
	eK = jc
	eL = jc
T:
	if eL != 0 {
		a5 = eL
		goto U
	}
	jd = 0
	S = b9
	je = jd
	ag = jd
V:
	ky = *I(p.Add(a, base.MemoryEA(m, v(u(S+12)), 0, 4)))
	kz = *I(p.Add(a, base.MemoryEA(m, v(u(S+8)), 0, 4)))
	kA = *I(p.Add(a, base.MemoryEA(m, v(u(S+4)), 0, 4)))
	kB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	jf = base.I64_extend_i32_u(base.B2i32(u(f) <= u(ky)))<<(uint(ag+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kz)))<<(uint(ag+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kA)))<<(uint(ag+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kB)))<<(uint(ag)%64) | je)))
	jg = ag + 4
	if jg != 64 {
		S = S + 16
		je = jf
		ag = jg
		goto V
	}
	a5 = jf
U:
	if eK != 0 {
		a6 = eK
		goto W
	}
	jh = 0
	T = ca
	ji = jh
	ah = jh
X:
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(T+-12)), 0, 4)))
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(T+-8)), 0, 4)))
	kE = *I(p.Add(a, base.MemoryEA(m, v(u(T+-4)), 0, 4)))
	kF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	jj = base.I64_extend_i32_u(base.B2i32(u(kC) < u(f)))<<(uint(ah+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(kD) < u(f)))<<(uint(ah+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(kE) < u(f)))<<(uint(ah+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(kF) < u(f)))<<(uint(ah)%64) | ji)))
	jk = ah + 4
	if jk != 64 {
		T = T + -16
		ji = jj
		ah = jk
		goto X
	}
	a6 = jj
W:
	if a5 == 0 {
		k = a6
		y = a5
		goto g
	}
	if a6 == 0 {
		k = a6
		y = a5
		goto g
	}
	dk = a6
	dl = a5
Y:
	hd = 2
	he = b9 + base.I32_wrap_i64(base.I64_ctz(dl))<<(uint(hd)%32)
	kG = *I(p.Add(a, base.MemoryEA(m, v(u(he)), 0, 4)))
	hf = ca - base.I32_wrap_i64(base.I64_ctz(dk))<<(uint(hd)%32)
	kH = *I(p.Add(a, base.MemoryEA(m, v(u(hf)), 0, 4)))
	*I(p.Add(a, u(he))) = kH
	*I(p.Add(a, u(hf))) = kG
	jl = -1
	dm = (dl + jl) & dl
	dn = (dk + jl) & dk
	if dn == 0 {
		k = dn
		y = dm
		goto g
	}
	if dm != 0 {
		dk = dn
		dl = dm
		goto Y
	}
	k = dn
	y = dm
g:
	em = base.B2i32(k == 0)
	if k == 0 {
		goto Z
	}
	hg = 0
aa:
	aM = ca + hg
	if y == 0 {
		goto ab
	}
	hh = 0
ac:
	aN = b9 + hh
	hi = aM - aN
	if 504 < hi {
		b9 = aN
		ca = aM
		eK = k
		eL = y
		goto T
	}
	hj = hi >> 2
	if y|k == 0 {
		hm = hj
		hn = em
		ho = aN
		hp = aM
		jm = k
		goto m
	}
	hk = hj + -63
	hl = 64
	if y == 0 {
		hs = em
		cb = aN
		ht = aM
		jn = k
		hu = hl
		aO = hk
		goto n
	}
	hx = em
	aP = aN
	V = aM
	jz = k
	z = y
	W = hk
	eo = hl
ad:
	if hx == 0 {
		ak = jz
		goto o
	}
	if W < 1 {
		goto ae
	}
	jA = base.I64_extend_i32_u(W)
	jB = jA & 3
	if 4 <= u(W) {
		goto af
	}
	jC = 0
	hz = V
	eR = jC
	jG = jC
ag:
	if jB == 0 {
		ak = eR
		goto o
	}
	ep = hz
	jH = eR
	eS = jG
	jI = jB
ah:
	kR = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 0, 4)))
	jJ = base.I64_extend_i32_u(base.B2i32(u(kR) < u(f)))<<(uint(eS)%64) | jH
	jK = jI + -1
	if jK != 0 {
		ep = ep + -4
		jH = jJ
		eS = eS + 1
		jI = jK
		goto ah
	}
	ak = jJ
o:
	if z == 0 {
		E = ak
		al = z
		goto h
	}
	if ak == 0 {
		E = ak
		al = z
		goto h
	}
	do = ak
	dp = z
ai:
	hA = 2
	hB = aP + base.I32_wrap_i64(base.I64_ctz(dp))<<(uint(hA)%32)
	kS = *I(p.Add(a, base.MemoryEA(m, v(u(hB)), 0, 4)))
	hC = V - base.I32_wrap_i64(base.I64_ctz(do))<<(uint(hA)%32)
	kT = *I(p.Add(a, base.MemoryEA(m, v(u(hC)), 0, 4)))
	*I(p.Add(a, u(hB))) = kT
	*I(p.Add(a, u(hC))) = kS
	jL = -1
	dq = (dp + jL) & dp
	dr = (do + jL) & do
	if dr == 0 {
		E = dr
		al = dq
		goto h
	}
	if dq != 0 {
		do = dr
		dp = dq
		goto ai
	}
	E = dr
	al = dq
h:
	kU = base.B2i32(E == 0)
	if E == 0 {
		goto aj
	}
	hD = 0
ak:
	hE = V - hD<<2
	kV = base.B2i32(al == 0)
	if al == 0 {
		goto al
	}
	eq = 0
am:
	if kV == 0 {
		hH = hE
		hI = eq
		jP = al
		goto p
	}
	hF = aP + eq<<2
	if E == 0 {
		cc = hF
		goto i
	}
	aQ = hF
	eT = E
an:
	jM = -1
	jN = base.I64_clz(eT)
	jO = eT & (jM<<(uint(jN^63)%64) ^ jM)
	er = hE + -252 + base.I32_wrap_i64(jN)<<2
	if aQ == er {
		goto ao
	}
	kW = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 0, 4)))
	kX = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	*I(p.Add(a, u(er))) = kX
	*I(p.Add(a, u(aQ))) = kW
ao:
	hG = aQ + 4
	if base.B2i32(jO == 0) == 0 {
		aQ = hG
		eT = jO
		goto an
	}
	cc = hG
i:
	cd = cc + -4
	if c == cd {
		goto ap
	}
	k1 = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	*I(p.Add(a, u(c))) = k1
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(g9)), 0, 4))) = cd
	*I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(g9)), 4, 1))) = b(kv)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	k2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 1))))
	if k2 != 1 {
		goto q
	}
	eu = 1
	switch (h - c) >> 2 {
	case 0, 1:
		cL = eu
		goto d
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	default:
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(cJ) < u(cI) {
		goto au
	}
	aW = cJ
av:
	w = *I(p.Add(a, u(c)))
	if u(w) < u(aW) {
		goto aw
	}
	ic = w
ax:
	*I(p.Add(a, v(u(c))+8)) = ic
	if u(cI) < u(cJ) {
		goto ay
	}
	ab = cJ
az:
	k5 = base.B2i32(u(w) < u(ab))
	if u(w) < u(ab) {
		goto aA
	}
	id = ab
aB:
	*I(p.Add(a, u(c))) = id
	if u(aW) < u(w) {
		goto aC
	}
	ie = w
aD:
	if u(w) < u(ab) {
		goto aE
	}
	ig = ie
aF:
	*I(p.Add(a, v(u(c))+4)) = ig
	ih = c + 12
	if ih == h {
		cL = eu
		goto d
	}
	ii = 8
	ev = c + ii
	ew = ih
	ey = 0
	eA = ii
	ij = ev
	aX = ew
	ex = ey
	ez = eA
aG:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	ik = *I(p.Add(a, base.MemoryEA(m, v(u(ij)), 0, 4)))
	if u(ik) <= u(eB) {
		ir = ex
		goto r
	}
	cK = ez
	il = ik
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+cK+4)), 0, 4))) = il
	if cK != 0 {
		goto aI
	}
	ip = c
aJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(ip)), 0, 4))) = eB
	iq = ex + 1
	if iq != 8 {
		ir = iq
		goto r
	}
	D = base.B2i32(aX+4 == h)
b:
	d = h + 4
	eC = 1
	switch (e - d) >> 2 {
	case 0, 1:
		dj = eC
		goto e
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	default:
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(dh) < u(dg) {
		goto aO
	}
	a3 = dh
aP:
	x = *I(p.Add(a, u(d)))
	if u(x) < u(a3) {
		goto aQ
	}
	iW = x
aR:
	*I(p.Add(a, v(u(d))+8)) = iW
	if u(dg) < u(dh) {
		goto aS
	}
	ae = dh
aT:
	k8 = base.B2i32(u(x) < u(ae))
	if u(x) < u(ae) {
		goto aU
	}
	iX = ae
aV:
	*I(p.Add(a, u(d))) = iX
	if u(a3) < u(x) {
		goto aW
	}
	iY = x
aX:
	if u(x) < u(ae) {
		goto aY
	}
	iZ = iY
aZ:
	*I(p.Add(a, v(u(d))+4)) = iZ
	i0 = h + 16
	if i0 == e {
		dj = eC
		goto e
	}
	eD = h + 12
	eE = i0
	eG = 0
	eI = 8
	i1 = eD
	a4 = eE
	eF = eG
	eH = eI
a0:
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	i2 = *I(p.Add(a, base.MemoryEA(m, v(u(i1)), 0, 4)))
	if u(i2) <= u(eJ) {
		i9 = eF
		goto s
	}
	di = eH
	i3 = i2
a1:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+di+4)), 0, 4))) = i3
	if di != 0 {
		goto a2
	}
	i7 = d
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(i7)), 0, 4))) = eJ
	i8 = eF + 1
	if i8 != 8 {
		i9 = i8
		goto s
	}
	af = base.B2i32(a4+4 == e)
c:
	if af == 0 {
		goto a4
	}
	if D == 0 {
		a7 = c
		e = h
		a8 = aK
		a9 = an
		goto f
	}
	goto a
D:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(bu) < u(bt) {
		goto a5
	}
	fb = bu
a6:
	*I(p.Add(a, v(u(c))+4)) = fb
	if u(bt) < u(bu) {
		goto a7
	}
	fc = bu
a8:
	*I(p.Add(a, u(c))) = fc
	F = e + -4
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if u(bw) < u(bv) {
		goto a9
	}
	fd = bw
ba:
	*I(p.Add(a, u(F))) = fd
	if u(bv) < u(bw) {
		goto bb
	}
	fe = bw
bc:
	*I(p.Add(a, v(u(c))+12)) = fe
	bx = *I(p.Add(a, u(F)))
	by = *I(p.Add(a, v(u(c))+8))
	if u(by) < u(bx) {
		goto bd
	}
	ff = by
be:
	*I(p.Add(a, u(F))) = ff
	if u(bx) < u(by) {
		goto bf
	}
	bz = by
bg:
	bA = *I(p.Add(a, v(u(c))+12))
	if u(bA) < u(bz) {
		goto bh
	}
	fg = bA
bi:
	*I(p.Add(a, v(u(c))+12)) = fg
	jU = *I(p.Add(a, v(u(c))+8))
	if u(bz) < u(bA) {
		goto bj
	}
	fh = bA
bk:
	*I(p.Add(a, v(u(c))+8)) = fh
	bB = *I(p.Add(a, v(u(c))+4))
	bC = *I(p.Add(a, u(F)))
	if u(bC) < u(bB) {
		goto bl
	}
	fi = bC
bm:
	*I(p.Add(a, u(F))) = fi
	bD = *I(p.Add(a, v(u(c))+12))
	aq = *I(p.Add(a, u(c)))
	if u(aq) < u(bD) {
		goto bn
	}
	ar = aq
bo:
	if u(bB) < u(bC) {
		goto bp
	}
	G = bC
bq:
	if u(G) < u(ar) {
		goto br
	}
	fj = G
bs:
	*I(p.Add(a, v(u(c))+12)) = fj
	bE = *I(p.Add(a, v(u(c))+8))
	if u(bD) < u(aq) {
		goto bt
	}
	bF = aq
bu:
	if u(bF) < u(bE) {
		goto bv
	}
	fk = bE
bw:
	*I(p.Add(a, u(c))) = fk
	if u(ar) < u(G) {
		goto bx
	}
	bG = G
by:
	if u(bE) < u(bF) {
		goto bz
	}
	as = bE
bA:
	if u(as) < u(bG) {
		goto bB
	}
	fl = as
bC:
	*I(p.Add(a, v(u(c))+8)) = fl
	if u(bG) < u(as) {
		goto bD
	}
	fm = as
bE:
	*I(p.Add(a, v(u(c))+4)) = fm
	goto a
C:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(bl) < u(bk) {
		goto bF
	}
	e3 = bl
bG:
	*I(p.Add(a, v(u(c))+8)) = e3
	if u(bk) < u(bl) {
		goto bH
	}
	e4 = bl
bI:
	*I(p.Add(a, u(c))) = e4
	bm = e + -4
	bn = *I(p.Add(a, v(u(c))+4))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	if u(bo) < u(bn) {
		goto bJ
	}
	e5 = bo
bK:
	*I(p.Add(a, u(bm))) = e5
	bp = *I(p.Add(a, u(c)))
	if u(bn) < u(bo) {
		goto bL
	}
	ao = bo
bM:
	if u(ao) < u(bp) {
		goto bN
	}
	e6 = ao
bO:
	*I(p.Add(a, v(u(c))+4)) = e6
	if u(bp) < u(ao) {
		goto bP
	}
	e7 = ao
bQ:
	*I(p.Add(a, u(c))) = e7
	bq = *I(p.Add(a, v(u(c))+8))
	br = *I(p.Add(a, u(bm)))
	if u(br) < u(bq) {
		goto bR
	}
	e8 = br
bS:
	*I(p.Add(a, u(bm))) = e8
	bs = *I(p.Add(a, v(u(c))+4))
	if u(bq) < u(br) {
		goto bT
	}
	ap = br
bU:
	if u(ap) < u(bs) {
		goto bV
	}
	e9 = ap
bW:
	*I(p.Add(a, v(u(c))+8)) = e9
	if u(bs) < u(ap) {
		goto bX
	}
	fa = ap
bY:
	*I(p.Add(a, v(u(c))+4)) = fa
	goto a
B:
	bd = e + -4
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if u(bf) < u(be) {
		goto bZ
	}
	eY = bf
b0:
	*I(p.Add(a, u(bd))) = eY
	if u(be) < u(bf) {
		goto b1
	}
	eZ = bf
b2:
	*I(p.Add(a, v(u(c))+4)) = eZ
	bg = *I(p.Add(a, u(bd)))
	bh = *I(p.Add(a, u(c)))
	if u(bh) < u(bg) {
		goto b3
	}
	e0 = bh
b4:
	*I(p.Add(a, u(bd))) = e0
	if u(bg) < u(bh) {
		goto b5
	}
	bi = bh
b6:
	bj = *I(p.Add(a, v(u(c))+4))
	if u(bj) < u(bi) {
		goto b7
	}
	e1 = bj
b8:
	*I(p.Add(a, v(u(c))+4)) = e1
	jT = *I(p.Add(a, u(c)))
	if u(bi) < u(bj) {
		goto b9
	}
	e2 = bj
ca:
	*I(p.Add(a, u(c))) = e2
	goto a
A:
	eV = e + -4
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 0, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(eX) <= u(eW) {
		goto a
	}
	*I(p.Add(a, u(c))) = eW
	*I(p.Add(a, u(eV))) = eX
	goto a
bZ:
	eY = be
	goto b0
b1:
	eZ = be
	goto b2
b3:
	e0 = bg
	goto b4
b5:
	bi = bg
	goto b6
b7:
	e1 = bi
	goto b8
b9:
	e2 = jT
	goto ca
bF:
	e3 = bk
	goto bG
bH:
	e4 = bk
	goto bI
bJ:
	e5 = bn
	goto bK
bL:
	ao = bn
	goto bM
bN:
	e6 = bp
	goto bO
bP:
	e7 = bp
	goto bQ
bR:
	e8 = bq
	goto bS
bT:
	ap = bq
	goto bU
bV:
	e9 = bs
	goto bW
bX:
	fa = bs
	goto bY
a5:
	fb = bt
	goto a6
a7:
	fc = bt
	goto a8
a9:
	fd = bv
	goto ba
bb:
	fe = bv
	goto bc
bd:
	ff = bx
	goto be
bf:
	bz = bx
	goto bg
bh:
	fg = bz
	goto bi
bj:
	fh = jU
	goto bk
bl:
	fi = bB
	goto bm
bn:
	ar = bD
	goto bo
bp:
	G = bB
	goto bq
br:
	fj = ar
	goto bs
bt:
	bF = bD
	goto bu
bv:
	fk = aq
	goto bw
bx:
	bG = ar
	goto by
bz:
	as = bF
	goto bA
bB:
	fl = bG
	goto bC
bD:
	fm = G
	goto bE
E:
	if ds != 0 {
		goto cb
	}
	if c == e {
		goto a
	}
	if c == e {
		goto t
	}
	fB = e - c
	fC = 2
	l = fB >> (uint(fC) % 32)
	if l < fC {
		goto cc
	}
	dF = i(u(l+-2) >> 1)
	H = dF
cd:
	if u(dF) < u(H) {
		goto u
	}
	dG = 2
	fD = c + H<<(uint(dG)%32)
	fE = 1
	fF = H << (uint(fE) % 32)
	dH = fF | fE
	J = c + dH<<(uint(dG)%32)
	fG = fF + dG
	if fG < l {
		goto ce
	}
	jV = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	fK = J
	dI = jV
	fL = dH
cf:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(fD)), 0, 4)))
	if u(dI) < u(dJ) {
		goto u
	}
	dL = fK
	dM = fD
	dN = dI
	dP = fL
	dK = dL
	fM = dM
	fN = dN
	dO = dP
cg:
	*I(p.Add(a, base.MemoryEA(m, v(u(fM)), 0, 4))) = fN
	if dF < dO {
		goto ch
	}
	fO = 1
	fP = dO << (uint(fO) % 32)
	dQ = fP | fO
	fQ = 2
	K = c + dQ<<(uint(fQ)%32)
	fR = fP + fQ
	if fR < l {
		goto ci
	}
	jX = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	fV = K
	dR = jX
	fW = dQ
cj:
	if u(dJ) <= u(dR) {
		dL = fV
		dM = dK
		dN = dR
		dP = fW
		dK = dL
		fM = dM
		fN = dN
		dO = dP
		goto cg
	}
ch:
	*I(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 4))) = dJ
u:
	if 0 < H {
		H = H + -1
		goto cd
	}
cc:
	if e == e {
		goto ck
	}
	fX = c + 8
	dS = c + 4
	bK = e
cl:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(fY) <= u(ax) {
		goto j
	}
	*I(p.Add(a, u(bK))) = fY
	*I(p.Add(a, u(c))) = ax
	if l < 2 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4)))
	if fB != 8 {
		goto cm
	}
	f2 = dS
	dT = L
	f3 = 1
cn:
	if u(dT) < u(ax) {
		goto j
	}
	dV = f2
	dW = c
	dX = dT
	dZ = f3
	dU = dV
	f4 = dW
	f5 = dX
	dY = dZ
co:
	*I(p.Add(a, base.MemoryEA(m, v(u(f4)), 0, 4))) = f5
	if i(u(l+-2)>>1) < dY {
		goto cp
	}
	f6 = 1
	f7 = dY << (uint(f6) % 32)
	d0 = f7 | f6
	f8 = 2
	N = c + d0<<(uint(f8)%32)
	f9 = f7 + f8
	if f9 < l {
		goto cq
	}
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	gd = N
	d1 = j0
	ge = d0
cr:
	if u(ax) <= u(d1) {
		dV = gd
		dW = dU
		dX = d1
		dZ = ge
		dU = dV
		f4 = dW
		f5 = dX
		dY = dZ
		goto co
	}
cp:
	*I(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 4))) = ax
j:
	gf = bK + 4
	if gf != e {
		bK = gf
		goto cl
	}
ck:
	if l < 2 {
		goto t
	}
	gg = e
	aB = l
cs:
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d2 = c
	d3 = 0
ct:
	gi = 1
	gj = d3 << (uint(gi) % 32)
	gk = gj | gi
	gl = 2
	gm = d2 + d3<<(uint(gl)%32)
	bL = gm + 4
	gn = gj + gl
	if gn < aB {
		goto cu
	}
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	gt = j2
	q = bL
	d4 = gk
cv:
	*I(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 4))) = gt
	if d4 <= i(u(aB+-2)>>1) {
		d2 = q
		d3 = d4
		goto ct
	}
	bM = gg + -4
	if q != bM {
		goto cw
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = gh
k:
	if 2 < aB {
		gg = bM
		aB = aB + -1
		goto cs
	}
t:
	goto a
F:
	if fn != 0 {
		goto a
	}
	dC = c
	dD = dt
	dB = dC
	bI = dD
cx:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 4, 4)))
	fw = *I(p.Add(a, u(dB)))
	if u(fw) <= u(dE) {
		goto cy
	}
	fx = fw
	bJ = bI
cz:
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = fx
	fy = bJ + -4
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+-8)), 0, 4)))
	if u(dE) < u(fz) {
		fx = fz
		bJ = fy
		goto cz
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fy)), 0, 4))) = dE
cy:
	fA = bI + 4
	if fA == e {
		goto a
	}
	dC = bI
	dD = fA
	dB = dC
	bI = dD
	goto cx
cA:
	ft = fr + 4
	goto K
J:
	fq = bH + -4
	fr = fq + c
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(fr)), 0, 4)))
	if u(dA) < u(fs) {
		fp = fs
		bH = fq
		goto I
	}
	goto cA
cb:
	g = c + bc<<1&-4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(bc) < 129 {
		goto cB
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(r) < u(bN) {
		goto cC
	}
	gE = r
cD:
	*I(p.Add(a, u(o))) = gE
	if u(bN) < u(r) {
		goto cE
	}
	gF = r
cF:
	*I(p.Add(a, u(g))) = gF
	bO = *I(p.Add(a, u(o)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(bP) < u(bO) {
		goto cG
	}
	gG = bP
cH:
	*I(p.Add(a, u(o))) = gG
	j5 = *I(p.Add(a, u(c)))
	bQ = *I(p.Add(a, u(g)))
	if u(bO) < u(bP) {
		goto cI
	}
	aE = bP
cJ:
	j6 = base.B2i32(u(aE) < u(bQ))
	if u(aE) < u(bQ) {
		goto cK
	}
	gH = bQ
cL:
	*I(p.Add(a, u(c))) = gH
	j7 = *I(p.Add(a, u(g)))
	if u(aE) < u(bQ) {
		goto cM
	}
	gI = aE
cN:
	*I(p.Add(a, u(g))) = gI
	A = g + -4
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if u(bS) < u(bR) {
		goto cO
	}
	gJ = bS
cP:
	*I(p.Add(a, u(bb))) = gJ
	if u(bR) < u(bS) {
		goto cQ
	}
	gK = bS
cR:
	*I(p.Add(a, u(A))) = gK
	bT = *I(p.Add(a, u(bb)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(bU) < u(bT) {
		goto cS
	}
	gL = bU
cT:
	*I(p.Add(a, u(bb))) = gL
	j8 = *I(p.Add(a, v(u(c))+4))
	bV = *I(p.Add(a, u(A)))
	if u(bT) < u(bU) {
		goto cU
	}
	aF = bU
cV:
	j9 = base.B2i32(u(aF) < u(bV))
	if u(aF) < u(bV) {
		goto cW
	}
	gM = bV
cX:
	*I(p.Add(a, v(u(c))+4)) = gM
	ka = *I(p.Add(a, u(A)))
	if u(aF) < u(bV) {
		goto cY
	}
	gN = aF
cZ:
	*I(p.Add(a, u(A))) = gN
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if u(bX) < u(bW) {
		goto c0
	}
	gO = bX
c1:
	*I(p.Add(a, u(ba))) = gO
	if u(bW) < u(bX) {
		goto c2
	}
	gP = bX
c3:
	*I(p.Add(a, v(u(g))+4)) = gP
	bY = *I(p.Add(a, u(ba)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(bZ) < u(bY) {
		goto c4
	}
	gQ = bZ
c5:
	*I(p.Add(a, u(ba))) = gQ
	kb = *I(p.Add(a, v(u(c))+8))
	b0 = *I(p.Add(a, v(u(g))+4))
	if u(bY) < u(bZ) {
		goto c6
	}
	aG = bZ
c7:
	kc = base.B2i32(u(aG) < u(b0))
	if u(aG) < u(b0) {
		goto c8
	}
	gR = b0
c9:
	*I(p.Add(a, v(u(c))+8)) = gR
	b1 = *I(p.Add(a, u(g)))
	kd = *I(p.Add(a, v(u(g))+4))
	if u(aG) < u(b0) {
		goto da
	}
	aH = aG
db:
	if u(aH) < u(b1) {
		goto dc
	}
	aI = aH
dd:
	s = *I(p.Add(a, u(A)))
	if u(s) < u(aI) {
		goto de
	}
	gS = s
df:
	*I(p.Add(a, v(u(g))+4)) = gS
	if u(b1) < u(aH) {
		goto dg
	}
	O = aH
dh:
	ke = base.B2i32(u(s) < u(O))
	if u(s) < u(O) {
		goto di
	}
	gT = O
dj:
	*I(p.Add(a, u(A))) = gT
	if u(aI) < u(s) {
		goto dk
	}
	gU = s
dl:
	if u(s) < u(O) {
		goto dm
	}
	ec = gU
dn:
	*I(p.Add(a, u(g))) = ec
	kf = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = ec
	*I(p.Add(a, u(g))) = kf
do:
	aK = ds + -1
	g0 = an & 1
	if g0 != 0 {
		goto v
	}
	kj = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
	t = *I(p.Add(a, u(c)))
	if u(kj) < u(t) {
		goto v
	}
	kk = *I(p.Add(a, u(o)))
	if u(t) < u(kk) {
		goto dp
	}
	P = c + 4
dq:
	if u(e) <= u(P) {
		C = P
		goto w
	}
	kl = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if u(kl) <= u(t) {
		P = P + 4
		goto dq
	}
	C = P
w:
	if u(e) <= u(C) {
		b6 = e
		goto dr
	}
	g2 = e
ds:
	ee = g2 + -4
	kn = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 4)))
	if u(t) < u(kn) {
		g2 = ee
		goto ds
	}
	b6 = ee
dr:
	if u(b6) <= u(C) {
		eh = C
		goto dt
	}
	ko = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	kp = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	g3 = ko
	ef = b6
	eg = C
	g4 = kp
du:
	*I(p.Add(a, base.MemoryEA(m, v(u(eg)), 0, 4))) = g3
	*I(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 4))) = g4
	g5 = eg
dv:
	aL = g5 + 4
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if u(g6) <= u(t) {
		g5 = aL
		goto dv
	}
	g7 = ef
dw:
	b7 = g7 + -4
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if u(t) < u(g8) {
		g7 = b7
		goto dw
	}
	if u(aL) < u(b7) {
		g3 = g8
		ef = b7
		eg = aL
		g4 = g6
		goto du
	}
	eh = aL
dt:
	ei = eh + -4
	if c == ei {
		goto dx
	}
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4)))
	*I(p.Add(a, u(c))) = kq
dx:
	*I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4))) = t
	c = eh
	ds = aK
	an = 0
	goto z
ce:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	jW = base.B2i32(u(at) < u(au))
	if u(at) < u(au) {
		goto dy
	}
	fH = J
dz:
	if u(at) < u(au) {
		goto dA
	}
	fI = dH
dB:
	if u(au) < u(at) {
		goto dC
	}
	fJ = au
dD:
	fK = fH
	dI = fJ
	fL = fI
	goto cf
dy:
	fH = J + 4
	goto dz
dA:
	fI = fG
	goto dB
dC:
	fJ = at
	goto dD
ci:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	jY = base.B2i32(u(av) < u(aw))
	if u(av) < u(aw) {
		goto dE
	}
	fS = K
dF:
	if u(av) < u(aw) {
		goto dG
	}
	fT = dQ
dH:
	if u(aw) < u(av) {
		goto dI
	}
	fU = aw
dJ:
	fV = fS
	dR = fU
	fW = fT
	goto cj
dE:
	fS = K + 4
	goto dF
dG:
	fT = fR
	goto dH
dI:
	fU = av
	goto dJ
cm:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 4)))
	jZ = base.B2i32(u(L) < u(ay))
	if u(L) < u(ay) {
		goto dK
	}
	fZ = 1
dL:
	if u(L) < u(ay) {
		goto dM
	}
	f0 = dS
dN:
	if u(ay) < u(L) {
		goto dO
	}
	f1 = ay
dP:
	f2 = f0
	dT = f1
	f3 = fZ
	goto cn
dK:
	fZ = 2
	goto dL
dM:
	f0 = fX
	goto dN
dO:
	f1 = L
	goto dP
cq:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	j1 = base.B2i32(u(az) < u(aA))
	if u(az) < u(aA) {
		goto dQ
	}
	ga = N
dR:
	if u(az) < u(aA) {
		goto dS
	}
	gb = d0
dT:
	if u(aA) < u(az) {
		goto dU
	}
	gc = aA
dV:
	gd = ga
	d1 = gc
	ge = gb
	goto cr
dQ:
	ga = N + 4
	goto dR
dS:
	gb = f9
	goto dT
dU:
	gc = az
	goto dV
cu:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	gp = gm + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(gp)), 0, 4)))
	j3 = base.B2i32(u(aC) < u(aD))
	if u(aC) < u(aD) {
		goto dW
	}
	gq = gk
dX:
	if u(aC) < u(aD) {
		goto dY
	}
	gr = bL
dZ:
	if u(aD) < u(aC) {
		goto d0
	}
	gs = aD
d1:
	gt = gs
	q = gr
	d4 = gq
	goto cv
dW:
	gq = gn
	goto dX
dY:
	gr = gp
	goto dZ
d0:
	gs = aC
	goto d1
cw:
	j4 = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = j4
	*I(p.Add(a, u(bM))) = gh
	gu = 2
	gv = (q - c + 4) >> (uint(gu) % 32)
	if gv < gu {
		goto k
	}
	gw = i(u(gv+-2) >> 1)
	gx = c + gw<<2
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(gx)), 0, 4)))
	d5 = *I(p.Add(a, u(q)))
	if u(d5) <= u(gy) {
		goto k
	}
	d6 = gy
	d7 = q
	d9 = gx
	eb = gw
	gz = d6
	gA = d7
	d8 = d9
	ea = eb
d2:
	*I(p.Add(a, base.MemoryEA(m, v(u(gA)), 0, 4))) = gz
	if ea == 0 {
		goto d3
	}
	gB = i(u(ea+-1) >> 1)
	gC = c + gB<<2
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(gC)), 0, 4)))
	if u(gD) < u(d5) {
		d6 = gD
		d7 = d8
		d9 = gC
		eb = gB
		gz = d6
		gA = d7
		d8 = d9
		ea = eb
		goto d2
	}
d3:
	*I(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 4))) = d5
	goto k
cB:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(r) < u(b2) {
		goto d4
	}
	gV = r
d5:
	*I(p.Add(a, u(o))) = gV
	if u(b2) < u(r) {
		goto d6
	}
	gW = r
d7:
	*I(p.Add(a, u(c))) = gW
	b3 = *I(p.Add(a, u(o)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(b4) < u(b3) {
		goto d8
	}
	gX = b4
d9:
	*I(p.Add(a, u(o))) = gX
	kg = *I(p.Add(a, u(g)))
	b5 = *I(p.Add(a, u(c)))
	if u(b3) < u(b4) {
		goto ea
	}
	aJ = b4
eb:
	kh = base.B2i32(u(aJ) < u(b5))
	if u(aJ) < u(b5) {
		goto ec
	}
	gY = b5
ed:
	*I(p.Add(a, u(g))) = gY
	ki = *I(p.Add(a, u(c)))
	if u(aJ) < u(b5) {
		goto ee
	}
	gZ = aJ
ef:
	*I(p.Add(a, u(c))) = gZ
	goto do
cC:
	gE = bN
	goto cD
cE:
	gF = bN
	goto cF
cG:
	gG = bO
	goto cH
cI:
	aE = bO
	goto cJ
cK:
	gH = j5
	goto cL
cM:
	gI = j7
	goto cN
cO:
	gJ = bR
	goto cP
cQ:
	gK = bR
	goto cR
cS:
	gL = bT
	goto cT
cU:
	aF = bT
	goto cV
cW:
	gM = j8
	goto cX
cY:
	gN = ka
	goto cZ
c0:
	gO = bW
	goto c1
c2:
	gP = bW
	goto c3
c4:
	gQ = bY
	goto c5
c6:
	aG = bY
	goto c7
c8:
	gR = kb
	goto c9
da:
	aH = kd
	goto db
dc:
	aI = b1
	goto dd
de:
	gS = aI
	goto df
dg:
	O = b1
	goto dh
di:
	gT = s
	goto dj
dk:
	gU = aI
	goto dl
dm:
	ec = O
	goto dn
d4:
	gV = b2
	goto d5
d6:
	gW = b2
	goto d7
d8:
	gX = b3
	goto d9
ea:
	aJ = b3
	goto eb
ec:
	gY = kg
	goto ed
ee:
	gZ = ki
	goto ef
v:
	goto M
dp:
	g1 = c
eg:
	ed = g1 + 4
	km = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 4)))
	if u(km) <= u(t) {
		g1 = ed
		goto eg
	}
	C = ed
	goto w
N:
	ha = c
eh:
	ej = ha + 4
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 4)))
	if u(kt) <= u(f) {
		ha = ej
		goto eh
	}
	n = ej
	goto l
n:
	if 1 <= aO {
		goto ei
	}
	eP = 0
x:
	hx = hs
	aP = cb
	V = ht
	jz = jn
	z = eP
	W = hu
	eo = aO
	goto ad
m:
	hq = hm + 1
	hr = base.I32_div_s(hq, i(2))
	hs = hn
	cb = ho
	ht = hp
	jn = jm
	hu = hq - hr
	aO = hr
	goto n
S:
	hm = hc >> 2
	hn = 1
	ho = b8
	hp = el
	jm = 0
	goto m
Z:
	hg = -256
	goto aa
ab:
	hh = 256
	goto ac
ei:
	jo = base.I64_extend_i32_u(aO)
	jp = jo & 3
	if 4 <= u(aO) {
		goto ej
	}
	jq = 0
	hw = cb
	eN = jq
	ju = jq
ek:
	if jp == 0 {
		eP = eN
		goto x
	}
	en = hw
	jv = eN
	eO = ju
	jw = jp
el:
	kM = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 4)))
	jx = base.I64_extend_i32_u(base.B2i32(u(f) <= u(kM)))<<(uint(eO)%64) | jv
	jy = jw + -1
	if jy != 0 {
		en = en + 4
		jv = jx
		eO = eO + 1
		jw = jy
		goto el
	}
	eP = jx
	goto x
ej:
	jr = 0
	U = cb
	js = jr
	ai = jr
em:
	kI = *I(p.Add(a, base.MemoryEA(m, v(u(U+12)), 0, 4)))
	kJ = *I(p.Add(a, base.MemoryEA(m, v(u(U+8)), 0, 4)))
	kK = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	kL = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	jt = base.I64_extend_i32_u(base.B2i32(u(f) <= u(kI)))<<(uint(ai+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kJ)))<<(uint(ai+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kK)))<<(uint(ai+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(f) <= u(kL)))<<(uint(ai)%64) | js)))
	hv = U + 16
	eM = ai + 4
	if eM != jo&2147483644 {
		U = hv
		js = jt
		ai = eM
		goto em
	}
	hw = hv
	eN = jt
	ju = eM
	goto ek
p:
	Y = hH
	eU = jP
en:
	jQ = -1
	hJ = base.I32_wrap_i64(base.I64_clz(eU)) ^ 63
	jR = eU & (jQ<<(uint(base.I64_extend_i32_u(hJ))%64) ^ jQ)
	et = aP + hI<<2 + hJ<<2
	if Y == et {
		goto eo
	}
	kZ = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 4)))
	k0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(et))) = k0
	*I(p.Add(a, u(Y))) = kZ
eo:
	if base.B2i32(jR == 0) == 0 {
		Y = Y + -4
		eU = jR
		goto en
	}
	cc = Y + 0
	goto i
ae:
	kY = base.B2i32(z == 0)
	if z == 0 {
		goto ep
	}
	es = 0
eq:
	if kY == 0 {
		goto er
	}
	cc = aP + es<<2
	goto i
af:
	jD = 0
	X = V
	jE = jD
	aj = jD
es:
	kN = *I(p.Add(a, base.MemoryEA(m, v(u(X+-12)), 0, 4)))
	kO = *I(p.Add(a, base.MemoryEA(m, v(u(X+-8)), 0, 4)))
	kP = *I(p.Add(a, base.MemoryEA(m, v(u(X+-4)), 0, 4)))
	kQ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	jF = base.I64_extend_i32_u(base.B2i32(u(kN) < u(f)))<<(uint(aj+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(kO) < u(f)))<<(uint(aj+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(kP) < u(f)))<<(uint(aj+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(kQ) < u(f)))<<(uint(aj)%64) | jE)))
	hy = X + -16
	eQ = aj + 4
	if eQ != jA&2147483644 {
		X = hy
		jE = jF
		aj = eQ
		goto es
	}
	hz = hy
	eR = jF
	jG = eQ
	goto ag
aj:
	hD = W
	goto ak
al:
	eq = eo
	goto am
ep:
	es = eo
	goto eq
er:
	hH = V - W<<2
	hI = es
	jP = z
	goto p
q:
	Fn7904(m, c, h, aK, g0)
	a = m.M
	a7 = h + 4
	a8 = aK
	a9 = 0
	goto f
d:
	D = cL
	goto b
at:
	cu = *I(p.Add(a, u(c)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(cv) < u(cu) {
		goto et
	}
	h0 = cv
eu:
	*I(p.Add(a, v(u(c))+4)) = h0
	if u(cu) < u(cv) {
		goto ev
	}
	h1 = cv
ew:
	*I(p.Add(a, u(c))) = h1
	Z = h + -4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if u(cx) < u(cw) {
		goto ex
	}
	h2 = cx
ey:
	*I(p.Add(a, u(Z))) = h2
	if u(cw) < u(cx) {
		goto ez
	}
	h3 = cx
eA:
	*I(p.Add(a, v(u(c))+12)) = h3
	cy = *I(p.Add(a, u(Z)))
	cz = *I(p.Add(a, v(u(c))+8))
	if u(cz) < u(cy) {
		goto eB
	}
	h4 = cz
eC:
	*I(p.Add(a, u(Z))) = h4
	if u(cy) < u(cz) {
		goto eD
	}
	cA = cz
eE:
	cB = *I(p.Add(a, v(u(c))+12))
	if u(cB) < u(cA) {
		goto eF
	}
	h5 = cB
eG:
	*I(p.Add(a, v(u(c))+12)) = h5
	k4 = *I(p.Add(a, v(u(c))+8))
	if u(cA) < u(cB) {
		goto eH
	}
	h6 = cB
eI:
	*I(p.Add(a, v(u(c))+8)) = h6
	cC = *I(p.Add(a, v(u(c))+4))
	cD = *I(p.Add(a, u(Z)))
	if u(cD) < u(cC) {
		goto eJ
	}
	h7 = cD
eK:
	*I(p.Add(a, u(Z))) = h7
	cE = *I(p.Add(a, v(u(c))+12))
	aT = *I(p.Add(a, u(c)))
	if u(aT) < u(cE) {
		goto eL
	}
	aU = aT
eM:
	if u(cC) < u(cD) {
		goto eN
	}
	aa = cD
eO:
	if u(aa) < u(aU) {
		goto eP
	}
	h8 = aa
eQ:
	*I(p.Add(a, v(u(c))+12)) = h8
	cF = *I(p.Add(a, v(u(c))+8))
	if u(cE) < u(aT) {
		goto eR
	}
	cG = aT
eS:
	if u(cG) < u(cF) {
		goto eT
	}
	h9 = cF
eU:
	*I(p.Add(a, u(c))) = h9
	if u(aU) < u(aa) {
		goto eV
	}
	cH = aa
eW:
	if u(cF) < u(cG) {
		goto eX
	}
	aV = cF
eY:
	if u(aV) < u(cH) {
		goto eZ
	}
	ia = aV
e0:
	*I(p.Add(a, v(u(c))+8)) = ia
	if u(cH) < u(aV) {
		goto e1
	}
	ib = aV
e2:
	*I(p.Add(a, v(u(c))+4)) = ib
	D = 1
	goto b
as:
	cl = *I(p.Add(a, u(c)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(cm) < u(cl) {
		goto e3
	}
	hS = cm
e4:
	*I(p.Add(a, v(u(c))+8)) = hS
	if u(cl) < u(cm) {
		goto e5
	}
	hT = cm
e6:
	*I(p.Add(a, u(c))) = hT
	cn = h + -4
	co = *I(p.Add(a, v(u(c))+4))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if u(cp) < u(co) {
		goto e7
	}
	hU = cp
e8:
	*I(p.Add(a, u(cn))) = hU
	cq = *I(p.Add(a, u(c)))
	if u(co) < u(cp) {
		goto e9
	}
	aR = cp
fa:
	if u(aR) < u(cq) {
		goto fb
	}
	hV = aR
fc:
	*I(p.Add(a, v(u(c))+4)) = hV
	if u(cq) < u(aR) {
		goto fd
	}
	hW = aR
fe:
	*I(p.Add(a, u(c))) = hW
	cr = *I(p.Add(a, v(u(c))+8))
	cs = *I(p.Add(a, u(cn)))
	if u(cs) < u(cr) {
		goto ff
	}
	hX = cs
fg:
	*I(p.Add(a, u(cn))) = hX
	ct = *I(p.Add(a, v(u(c))+4))
	if u(cr) < u(cs) {
		goto fh
	}
	aS = cs
fi:
	if u(aS) < u(ct) {
		goto fj
	}
	hY = aS
fk:
	*I(p.Add(a, v(u(c))+8)) = hY
	if u(ct) < u(aS) {
		goto fl
	}
	hZ = aS
fm:
	*I(p.Add(a, v(u(c))+4)) = hZ
	D = 1
	goto b
ar:
	ce = h + -4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	if u(cg) < u(cf) {
		goto fn
	}
	hN = cg
fo:
	*I(p.Add(a, u(ce))) = hN
	if u(cf) < u(cg) {
		goto fp
	}
	hO = cg
fq:
	*I(p.Add(a, v(u(c))+4)) = hO
	ch = *I(p.Add(a, u(ce)))
	ci = *I(p.Add(a, u(c)))
	if u(ci) < u(ch) {
		goto fr
	}
	hP = ci
fs:
	*I(p.Add(a, u(ce))) = hP
	if u(ch) < u(ci) {
		goto ft
	}
	cj = ci
fu:
	ck = *I(p.Add(a, v(u(c))+4))
	if u(ck) < u(cj) {
		goto fv
	}
	hQ = ck
fw:
	*I(p.Add(a, v(u(c))+4)) = hQ
	k3 = *I(p.Add(a, u(c)))
	if u(cj) < u(ck) {
		goto fx
	}
	hR = ck
fy:
	*I(p.Add(a, u(c))) = hR
	D = 1
	goto b
aq:
	hK = h + -4
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(hK)), 0, 4)))
	hM = *I(p.Add(a, u(c)))
	if u(hM) <= u(hL) {
		cL = eu
		goto d
	}
	*I(p.Add(a, u(c))) = hL
	*I(p.Add(a, u(hK))) = hM
	D = 1
	goto b
fn:
	hN = cf
	goto fo
fp:
	hO = cf
	goto fq
fr:
	hP = ch
	goto fs
ft:
	cj = ch
	goto fu
fv:
	hQ = cj
	goto fw
fx:
	hR = k3
	goto fy
e3:
	hS = cl
	goto e4
e5:
	hT = cl
	goto e6
e7:
	hU = co
	goto e8
e9:
	aR = co
	goto fa
fb:
	hV = cq
	goto fc
fd:
	hW = cq
	goto fe
ff:
	hX = cr
	goto fg
fh:
	aS = cr
	goto fi
fj:
	hY = ct
	goto fk
fl:
	hZ = ct
	goto fm
et:
	h0 = cu
	goto eu
ev:
	h1 = cu
	goto ew
ex:
	h2 = cw
	goto ey
ez:
	h3 = cw
	goto eA
eB:
	h4 = cy
	goto eC
eD:
	cA = cy
	goto eE
eF:
	h5 = cA
	goto eG
eH:
	h6 = k4
	goto eI
eJ:
	h7 = cC
	goto eK
eL:
	aU = cE
	goto eM
eN:
	aa = cC
	goto eO
eP:
	h8 = aU
	goto eQ
eR:
	cG = cE
	goto eS
eT:
	h9 = aT
	goto eU
eV:
	cH = aU
	goto eW
eX:
	aV = cG
	goto eY
eZ:
	ia = cH
	goto e0
e1:
	ib = aa
	goto e2
au:
	aW = cI
	goto av
aw:
	ic = aW
	goto ax
ay:
	ab = cI
	goto az
aA:
	id = w
	goto aB
aC:
	ie = aW
	goto aD
aE:
	ig = ab
	goto aF
fz:
	cL = 1
	goto d
r:
	is = 4
	it = aX + is
	if it != h {
		ev = aX
		ew = it
		ey = ir
		eA = ez + is
		ij = ev
		aX = ew
		ex = ey
		ez = eA
		goto aG
	}
	goto fz
fA:
	ip = in + 4
	goto aJ
aI:
	im = cK + -4
	in = im + c
	io = *I(p.Add(a, base.MemoryEA(m, v(u(in)), 0, 4)))
	if u(eB) < u(io) {
		cK = im
		il = io
		goto aH
	}
	goto fA
a4:
	if D == 0 {
		goto q
	}
	a7 = d
	a8 = aK
	a9 = an
	goto f
e:
	af = dj
	goto c
aN:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(c3) < u(c2) {
		goto fB
	}
	iK = c3
fC:
	*I(p.Add(a, v(u(d))+4)) = iK
	if u(c2) < u(c3) {
		goto fD
	}
	iL = c3
fE:
	*I(p.Add(a, u(d))) = iL
	ac = e + -4
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if u(c5) < u(c4) {
		goto fF
	}
	iM = c5
fG:
	*I(p.Add(a, u(ac))) = iM
	if u(c4) < u(c5) {
		goto fH
	}
	iN = c5
fI:
	*I(p.Add(a, v(u(d))+12)) = iN
	c6 = *I(p.Add(a, u(ac)))
	c7 = *I(p.Add(a, v(u(d))+8))
	if u(c7) < u(c6) {
		goto fJ
	}
	iO = c7
fK:
	*I(p.Add(a, u(ac))) = iO
	if u(c6) < u(c7) {
		goto fL
	}
	c8 = c7
fM:
	c9 = *I(p.Add(a, v(u(d))+12))
	if u(c9) < u(c8) {
		goto fN
	}
	iP = c9
fO:
	*I(p.Add(a, v(u(d))+12)) = iP
	k7 = *I(p.Add(a, v(u(d))+8))
	if u(c8) < u(c9) {
		goto fP
	}
	iQ = c9
fQ:
	*I(p.Add(a, v(u(d))+8)) = iQ
	da = *I(p.Add(a, v(u(d))+4))
	db = *I(p.Add(a, u(ac)))
	if u(db) < u(da) {
		goto fR
	}
	iR = db
fS:
	*I(p.Add(a, u(ac))) = iR
	dc = *I(p.Add(a, v(u(d))+12))
	a0 = *I(p.Add(a, u(d)))
	if u(a0) < u(dc) {
		goto fT
	}
	a1 = a0
fU:
	if u(da) < u(db) {
		goto fV
	}
	ad = db
fW:
	if u(ad) < u(a1) {
		goto fX
	}
	iS = ad
fY:
	*I(p.Add(a, v(u(d))+12)) = iS
	dd = *I(p.Add(a, v(u(d))+8))
	if u(dc) < u(a0) {
		goto fZ
	}
	de = a0
f0:
	if u(de) < u(dd) {
		goto f1
	}
	iT = dd
f2:
	*I(p.Add(a, u(d))) = iT
	if u(a1) < u(ad) {
		goto f3
	}
	df = ad
f4:
	if u(dd) < u(de) {
		goto f5
	}
	a2 = dd
f6:
	if u(a2) < u(df) {
		goto f7
	}
	iU = a2
f8:
	*I(p.Add(a, v(u(d))+8)) = iU
	if u(df) < u(a2) {
		goto f9
	}
	iV = a2
ga:
	*I(p.Add(a, v(u(d))+4)) = iV
	af = 1
	goto c
aM:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(cU) < u(cT) {
		goto gb
	}
	iC = cU
gc:
	*I(p.Add(a, v(u(d))+8)) = iC
	if u(cT) < u(cU) {
		goto gd
	}
	iD = cU
ge:
	*I(p.Add(a, u(d))) = iD
	cV = e + -4
	cW = *I(p.Add(a, v(u(d))+4))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4)))
	if u(cX) < u(cW) {
		goto gf
	}
	iE = cX
gg:
	*I(p.Add(a, u(cV))) = iE
	cY = *I(p.Add(a, u(d)))
	if u(cW) < u(cX) {
		goto gh
	}
	aY = cX
gi:
	if u(aY) < u(cY) {
		goto gj
	}
	iF = aY
gk:
	*I(p.Add(a, v(u(d))+4)) = iF
	if u(cY) < u(aY) {
		goto gl
	}
	iG = aY
gm:
	*I(p.Add(a, u(d))) = iG
	cZ = *I(p.Add(a, v(u(d))+8))
	c0 = *I(p.Add(a, u(cV)))
	if u(c0) < u(cZ) {
		goto gn
	}
	iH = c0
gp:
	*I(p.Add(a, u(cV))) = iH
	c1 = *I(p.Add(a, v(u(d))+4))
	if u(cZ) < u(c0) {
		goto gq
	}
	aZ = c0
gr:
	if u(aZ) < u(c1) {
		goto gs
	}
	iI = aZ
gt:
	*I(p.Add(a, v(u(d))+8)) = iI
	if u(c1) < u(aZ) {
		goto gu
	}
	iJ = aZ
gv:
	*I(p.Add(a, v(u(d))+4)) = iJ
	af = 1
	goto c
aL:
	cM = e + -4
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	if u(cO) < u(cN) {
		goto gw
	}
	ix = cO
gx:
	*I(p.Add(a, u(cM))) = ix
	if u(cN) < u(cO) {
		goto gy
	}
	iy = cO
gz:
	*I(p.Add(a, v(u(d))+4)) = iy
	cP = *I(p.Add(a, u(cM)))
	cQ = *I(p.Add(a, u(d)))
	if u(cQ) < u(cP) {
		goto gA
	}
	iz = cQ
gB:
	*I(p.Add(a, u(cM))) = iz
	if u(cP) < u(cQ) {
		goto gC
	}
	cR = cQ
gD:
	cS = *I(p.Add(a, v(u(d))+4))
	if u(cS) < u(cR) {
		goto gE
	}
	iA = cS
gF:
	*I(p.Add(a, v(u(d))+4)) = iA
	k6 = *I(p.Add(a, u(d)))
	if u(cR) < u(cS) {
		goto gG
	}
	iB = cS
gH:
	*I(p.Add(a, u(d))) = iB
	af = 1
	goto c
aK:
	iu = e + -4
	iv = *I(p.Add(a, base.MemoryEA(m, v(u(iu)), 0, 4)))
	iw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(iw) <= u(iv) {
		dj = eC
		goto e
	}
	*I(p.Add(a, u(d))) = iv
	*I(p.Add(a, u(iu))) = iw
	af = 1
	goto c
gw:
	ix = cN
	goto gx
gy:
	iy = cN
	goto gz
gA:
	iz = cP
	goto gB
gC:
	cR = cP
	goto gD
gE:
	iA = cR
	goto gF
gG:
	iB = k6
	goto gH
gb:
	iC = cT
	goto gc
gd:
	iD = cT
	goto ge
gf:
	iE = cW
	goto gg
gh:
	aY = cW
	goto gi
gj:
	iF = cY
	goto gk
gl:
	iG = cY
	goto gm
gn:
	iH = cZ
	goto gp
gq:
	aZ = cZ
	goto gr
gs:
	iI = c1
	goto gt
gu:
	iJ = c1
	goto gv
fB:
	iK = c2
	goto fC
fD:
	iL = c2
	goto fE
fF:
	iM = c4
	goto fG
fH:
	iN = c4
	goto fI
fJ:
	iO = c6
	goto fK
fL:
	c8 = c6
	goto fM
fN:
	iP = c8
	goto fO
fP:
	iQ = k7
	goto fQ
fR:
	iR = da
	goto fS
fT:
	a1 = dc
	goto fU
fV:
	ad = da
	goto fW
fX:
	iS = a1
	goto fY
fZ:
	de = dc
	goto f0
f1:
	iT = a0
	goto f2
f3:
	df = a1
	goto f4
f5:
	a2 = de
	goto f6
f7:
	iU = df
	goto f8
f9:
	iV = ad
	goto ga
aO:
	a3 = dg
	goto aP
aQ:
	iW = a3
	goto aR
aS:
	ae = dg
	goto aT
aU:
	iX = x
	goto aV
aW:
	iY = a3
	goto aX
aY:
	iZ = ae
	goto aZ
gI:
	dj = 1
	goto e
s:
	ja = 4
	jb = a4 + ja
	if jb != e {
		eD = a4
		eE = jb
		eG = i9
		eI = eH + ja
		i1 = eD
		a4 = eE
		eF = eG
		eH = eI
		goto a0
	}
	goto gI
y:
	i7 = i5 + 4
	goto a3
a2:
	i4 = di + -4
	i5 = i4 + d
	i6 = *I(p.Add(a, base.MemoryEA(m, v(u(i5)), 0, 4)))
	if u(eJ) < u(i6) {
		di = i4
		i3 = i6
		goto a1
	}
	goto y
	goto y
}
func Fn7909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var jK, ak, a7, e, a8, a9, o, ba, bb, c, dr, al, bc, eU, bd, be i
	var G, ds, eV, dt, du, dv, dw, dx, dy, bf, eW, eX, eY, eZ, e0, dz i
	var dA, bg, dB, bh, e1, e2, e3, l, dC, H, e4, e5, e6, e7, dD, K i
	var e8, jL, e9, fa, fb, fc, dE, dF, fd, dG, dH, dI, fe, ff, dJ, L i
	var fg, jM, fh, fi, fj, fk, fl, dK, bi, jN, fm, fn, fo, fp, dL, dM i
	var fq, dN, dO, dP, fr, fs, dQ, N, ft, jO, fu, fv, fw, fx, fy, fz i
	var am, dR, dS, fA, fB, fC, fD, bj, fE, fF, jP, fG, fH, q, dT, bk i
	var fI, fJ, fK, dU, dV, fL, dW, dX, dY, fM, fN, g, jQ, z, jR, jS i
	var jT, jU, an, fO, O, fP, dZ, A, fQ, d0, bl, d1, d2, fR, ao, fS i
	var bm, d3, d4, fT, P, fU, d5, n, fV, d6, Q, jV, bn, d7, fW, bo i
	var bp, R, S, fX, fY, fZ, d8, f0, ap, f1, aq, f2, f3, f4, f5, f6 i
	var f7, f8, f9, ga, gb, gc, bq, gd, ar, ge, T, gf, gg, d9, gh, ea i
	var as, at, gi, U, gj, gk, eb, gl, gm, gn, jW, gp, gq, jX, gr, ec i
	var V, gs, ed, au, ee, gt, ef, br, h, jY, eg, gu, bs, bt, W, jZ i
	var gv, gw, gx, eh, av, ei, ej, ek, el, em, bu, gy, gz, gA, gB, gC i
	var gD, gE, bv, C, d, en, gF, bw, bx, X, j0, gG, gH, eo, aw, ep i
	var eq, er, es, et, by, gI, gJ, gK, gL, gM, gN, gO, bz, Y i
	var gP, gQ, bA, bB, gR, gS, bC, bD, gT, bE, bF, gU, j1, gV, bG, bH j
	var gW, gX, bI, bJ, gY, bK, ax, gZ, g0, bL, bM, g1, bN, ay, g2, g3 j
	var bO, bP, g4, g5, bQ, bR, g6, g7, bS, bT, g8, bU, bV, g9, j2, ha j
	var bW, bX, hb, bY, az, aA, Z, hc, bZ, b0, hd, b1, aB, he, hf, eu j
	var hg, hh, hi, ev, hj, hk, hl, j3, aC, aD, hm, ew, ex, hn, ey, j4 j
	var aE, aF, ho, ez, aG, hp, aa, aH, hq, eA, hr, eB, j5, aI, aJ, hs j
	var eC, ht, j6, aK, aL, hu, hv, j7, hw, eD, hx, eE, hy, r, b2, hz j
	var hA, b3, b4, hB, j8, b5, aM, hC, j9, hD, b6, b7, hE, hF, b8, b9 j
	var hG, ka, ca, aN, hH, kb, hI, cb, cc, hJ, hK, cd, ce, hL, kc, cf j
	var aO, hM, cg, kd, aP, aQ, s, hN, ab, hO, hP, eF, ke, ch, hQ, hR j
	var ci, cj, hS, kf, ck, aR, hT, kg, hU, kh, t, ki, kj, kk, kl, km j
	var kn, hV, hW, hX, hY, ko, f, kp, kq, kr, ks, kt, ku, hZ, eG, eH j
	var h0, h1, ac, kv, kw, kx, ky, h2, h3, aS, h4, h5, ad, kz, kA, kB j
	var kC, h6, h7, aT, cl, cm, kD, kE, h8, cn, co, w, k, h9, ia, ib j
	var ic, id, ie, ig, ae, kF, kG, kH, kI, ih, eI, eJ, ii, ij, eK, ik j
	var kJ, il, im, eL, aU, eM, in, io, ip, iq, ir, af, kK, kL, kM, kN j
	var is, eN, eO, it, iu, eP, iv, kO, iw, ix, D, cp, cq, kP, kQ, iy j
	var cr, cs, E, F, eQ, iz, iA, kR, kS, eR, iB, iC, iD, kT, kU, kV j
	var iE, iF, ct, cu, iG, iH, cv, cw, iI, cx, cy, iJ, kW, iK, cz, cA j
	var iL, iM, cB, cC, iN, cD, aV, iO, iP, cE, cF, iQ, cG, aW, iR, iS j
	var cH, cI, iT, iU, cJ, cK, iV, iW, cL, cM, iX, cN, cO, iY, kX, iZ j
	var cP, cQ, i0, cR, aX, aY, ag, i1, cS, cT, i2, cU, aZ, i3, i4, cV j
	var cW, a0, x, i5, ah, i6, i7, i8, eS, i9, ja, jb, jc, jd, cX, cY j
	var je, jf, cZ, c0, jg, c1, c2, jh, kY, ji, c3, c4, jj, jk, c5, c6 j
	var jl, c7, a1, jm, jn, c8, c9, jo, da, a2, jp, jq, db, dc, jr, js j
	var dd, de, jt, ju, df, dg, jv, dh, di, jw, kZ, jx, dj, dk, jy, dl j
	var a3, a4, ai, jz, dm, dn, jA, do, a5, jB, jC, dp, dq, a6, y, jD j
	var aj, jE, jF, jG, eT, jH, jI, jJ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jW, jX, jZ, j0
	jK = m.G0
	ak = jK - 16
	m.G0 = ak
	a7 = l0
	e = l1
	a8 = l2
	a9 = l3
f:
	o = e + -8
	ba = e + -24
	bb = e + -16
	c = a7
	dr = a8
	al = a9
y:
	bc = (e - c) >> 3
	switch bc {
	case 0, 1:
		goto a
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	default:
	}
	if 23 < bc {
		goto D
	}
	ds = c + 8
	eV = base.B2i32(c == e) | base.B2i32(ds == e)
	if al&1 == 0 {
		goto E
	}
	if eV != 0 {
		goto a
	}
	du = 0
	dw = c
	dy = ds
	dt = du
	dv = dw
	dx = dy
F:
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(dv)), 8, 8)))
	hg = *J(p.Add(a, u(dv)))
	if v(hg) <= v(eu) {
		goto G
	}
	bf = dt
	hh = hg
H:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bf+8)), 0, 8))) = hh
	if bf != 0 {
		goto I
	}
	eY = c
J:
	*J(p.Add(a, base.MemoryEA(m, v(u(eY)), 0, 8))) = eu
G:
	eZ = 8
	e0 = dx + eZ
	if e0 == e {
		goto a
	}
	du = dt + eZ
	dw = dx
	dy = e0
	dt = du
	dv = dw
	dx = dy
	goto F
K:
	m.G0 = ak + 16
	return
a:
	goto K
L:
	fT = ak + 4
	f = *J(p.Add(a, u(c)))
	kp = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	if v(f) < v(kp) {
		goto M
	}
	P = c + 8
N:
	if u(e) <= u(P) {
		n = P
		goto l
	}
	kq = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	if v(kq) <= v(f) {
		P = P + 8
		goto N
	}
	n = P
l:
	if u(e) <= u(n) {
		Q = e
		goto O
	}
	fV = e
P:
	d6 = fV + -8
	ks = *J(p.Add(a, base.MemoryEA(m, v(u(d6)), 0, 8)))
	if v(f) < v(ks) {
		fV = d6
		goto P
	}
	Q = d6
O:
	jV = base.B2i32(u(Q) <= u(n))
	if u(Q) <= u(n) {
		bn = n
		goto Q
	}
	kt = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	ku = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, u(n))) = ku
	*J(p.Add(a, u(Q))) = kt
	bn = n + 8
Q:
	d7 = Q + -8
	fW = d7 - bn
	if fW < 1009 {
		goto R
	}
	hZ = 0
	bo = bn
	eG = hZ
	bp = d7
	eH = hZ
S:
	if eG != 0 {
		aS = eG
		goto T
	}
	h0 = 0
	R = bo
	h1 = h0
	ac = h0
U:
	kv = *J(p.Add(a, base.MemoryEA(m, v(u(R+24)), 0, 8)))
	kw = *J(p.Add(a, base.MemoryEA(m, v(u(R+16)), 0, 8)))
	kx = *J(p.Add(a, base.MemoryEA(m, v(u(R+8)), 0, 8)))
	ky = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	h2 = base.I64_extend_i32_u(base.B2i32(v(f) <= v(kv)))<<(uint(ac+3)%64) | (base.I64_extend_i32_u(base.B2i32(v(f) <= v(kw)))<<(uint(ac+2)%64) | (base.I64_extend_i32_u(base.B2i32(v(f) <= v(kx)))<<(uint(ac+1)%64) | (base.I64_extend_i32_u(base.B2i32(v(f) <= v(ky)))<<(uint(ac)%64) | h1)))
	h3 = ac + 4
	if h3 != 64 {
		R = R + 32
		h1 = h2
		ac = h3
		goto U
	}
	aS = h2
T:
	if eH != 0 {
		aT = eH
		goto V
	}
	h4 = 0
	S = bp
	h5 = h4
	ad = h4
W:
	kz = *J(p.Add(a, base.MemoryEA(m, v(u(S+-24)), 0, 8)))
	kA = *J(p.Add(a, base.MemoryEA(m, v(u(S+-16)), 0, 8)))
	kB = *J(p.Add(a, base.MemoryEA(m, v(u(S+-8)), 0, 8)))
	kC = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	h6 = base.I64_extend_i32_u(base.B2i32(v(kz) < v(f)))<<(uint(ad+3)%64) | (base.I64_extend_i32_u(base.B2i32(v(kA) < v(f)))<<(uint(ad+2)%64) | (base.I64_extend_i32_u(base.B2i32(v(kB) < v(f)))<<(uint(ad+1)%64) | (base.I64_extend_i32_u(base.B2i32(v(kC) < v(f)))<<(uint(ad)%64) | h5)))
	h7 = ad + 4
	if h7 != 64 {
		S = S + -32
		h5 = h6
		ad = h7
		goto W
	}
	aT = h6
V:
	if aS == 0 {
		w = aS
		k = aT
		goto g
	}
	if aT == 0 {
		w = aS
		k = aT
		goto g
	}
	cl = aS
	cm = aT
X:
	fX = 3
	fY = bo + base.I32_wrap_i64(base.I64_ctz(cl))<<(uint(fX)%32)
	kD = *J(p.Add(a, base.MemoryEA(m, v(u(fY)), 0, 8)))
	fZ = bp - base.I32_wrap_i64(base.I64_ctz(cm))<<(uint(fX)%32)
	kE = *J(p.Add(a, base.MemoryEA(m, v(u(fZ)), 0, 8)))
	*J(p.Add(a, u(fY))) = kE
	*J(p.Add(a, u(fZ))) = kD
	h8 = -1
	cn = (cl + h8) & cl
	co = (cm + h8) & cm
	if co == 0 {
		w = cn
		k = co
		goto g
	}
	if cn != 0 {
		cl = cn
		cm = co
		goto X
	}
	w = cn
	k = co
g:
	d8 = base.B2i32(k == 0)
	if k == 0 {
		goto Y
	}
	f0 = 0
Z:
	ap = bp + f0
	if w == 0 {
		goto aa
	}
	f1 = 0
ab:
	aq = bo + f1
	f2 = ap - aq
	if 1008 < f2 {
		bo = aq
		eG = w
		bp = ap
		eH = k
		goto S
	}
	f3 = f2 >> 3
	if w|k == 0 {
		f6 = f3
		f7 = d8
		f8 = aq
		f9 = ap
		h9 = k
		goto m
	}
	f4 = f3 + -63
	f5 = 64
	if w == 0 {
		gc = d8
		bq = aq
		gd = ap
		ia = k
		ar = f4
		ge = f5
		goto n
	}
	gh = d8
	ea = aq
	aU = w
	as = ap
	eM = k
	at = f4
	gi = f5
ac:
	if gh == 0 {
		D = eM
		goto h
	}
	if at < 1 {
		D = eM
		goto h
	}
	in = base.I64_extend_i32_u(at)
	io = in & 3
	if 4 <= u(at) {
		goto ad
	}
	ip = 0
	gk = as
	eO = ip
	it = ip
ae:
	if io == 0 {
		D = eO
		goto h
	}
	eb = gk
	iu = eO
	eP = it
	iv = io
af:
	kO = *J(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 8)))
	iw = base.I64_extend_i32_u(base.B2i32(v(kO) < v(f)))<<(uint(eP)%64) | iu
	ix = iv + -1
	if ix != 0 {
		eb = eb + -8
		iu = iw
		eP = eP + 1
		iv = ix
		goto af
	}
	D = iw
h:
	if aU == 0 {
		E = aU
		F = D
		goto i
	}
	if D == 0 {
		E = aU
		F = D
		goto i
	}
	cp = aU
	cq = D
ag:
	gl = 3
	gm = ea + base.I32_wrap_i64(base.I64_ctz(cp))<<(uint(gl)%32)
	kP = *J(p.Add(a, base.MemoryEA(m, v(u(gm)), 0, 8)))
	gn = as - base.I32_wrap_i64(base.I64_ctz(cq))<<(uint(gl)%32)
	kQ = *J(p.Add(a, base.MemoryEA(m, v(u(gn)), 0, 8)))
	*J(p.Add(a, u(gm))) = kQ
	*J(p.Add(a, u(gn))) = kP
	iy = -1
	cr = (cp + iy) & cp
	cs = (cq + iy) & cq
	if cs == 0 {
		E = cr
		F = cs
		goto i
	}
	if cr != 0 {
		cp = cr
		cq = cs
		goto ag
	}
	E = cr
	F = cs
i:
	jW = base.B2i32(F == 0)
	if F == 0 {
		goto ah
	}
	gp = 0
ai:
	gq = as - gp<<3
	jX = base.B2i32(E == 0)
	if E == 0 {
		goto aj
	}
	gr = 0
ak:
	ec = ea + gr<<3
	if E == 0 {
		goto al
	}
	V = gq
	eQ = E
am:
	iz = -1
	gs = base.I32_wrap_i64(base.I64_clz(eQ)) ^ 63
	iA = eQ & (iz<<(uint(base.I64_extend_i32_u(gs))%64) ^ iz)
	ed = ec + gs<<3
	if V == ed {
		goto an
	}
	kR = *J(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 8)))
	kS = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, u(ed))) = kS
	*J(p.Add(a, u(V))) = kR
an:
	if base.B2i32(iA == 0) == 0 {
		V = V + -8
		eQ = iA
		goto am
	}
	ef = V + 0
o:
	br = ef + -8
	if c == br {
		goto ao
	}
	kV = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8)))
	*J(p.Add(a, u(c))) = kV
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(fT)), 0, 4))) = br
	*J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(fT)), 4, 1))) = b(jV)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	jY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 1))))
	if jY != 1 {
		goto p
	}
	eg = 1
	switch (h - c) >> 3 {
	case 0, 1:
		bv = eg
		goto d
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	case 5:
		goto as
	default:
	}
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if v(cW) < v(cV) {
		goto at
	}
	a0 = cW
au:
	x = *J(p.Add(a, u(c)))
	if v(x) < v(a0) {
		goto av
	}
	i5 = x
aw:
	*J(p.Add(a, v(u(c))+16)) = i5
	if v(cV) < v(cW) {
		goto ax
	}
	ah = cW
ay:
	jZ = base.B2i32(v(x) < v(ah))
	if v(x) < v(ah) {
		goto az
	}
	i6 = ah
aA:
	*J(p.Add(a, u(c))) = i6
	if v(a0) < v(x) {
		goto aB
	}
	i7 = x
aC:
	if v(x) < v(ah) {
		goto aD
	}
	i8 = i7
aE:
	*J(p.Add(a, v(u(c))+8)) = i8
	gv = c + 24
	if gv == h {
		bv = eg
		goto d
	}
	gw = 16
	eh = c + gw
	ei = gv
	ek = gw
	em = 0
	gx = eh
	av = ei
	ej = ek
	el = em
aF:
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	i9 = *J(p.Add(a, base.MemoryEA(m, v(u(gx)), 0, 8)))
	if v(i9) <= v(eS) {
		gC = el
		goto q
	}
	bu = ej
	ja = i9
aG:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bu+8)), 0, 8))) = ja
	if bu != 0 {
		goto aH
	}
	gA = c
aI:
	*J(p.Add(a, base.MemoryEA(m, v(u(gA)), 0, 8))) = eS
	gB = el + 1
	if gB != 8 {
		gC = gB
		goto q
	}
	C = base.B2i32(av+8 == h)
b:
	d = h + 8
	en = 1
	switch (e - d) >> 3 {
	case 0, 1:
		bz = en
		goto e
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	default:
	}
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if v(dq) < v(dp) {
		goto aN
	}
	a6 = dq
aO:
	y = *J(p.Add(a, u(d)))
	if v(y) < v(a6) {
		goto aP
	}
	jD = y
aQ:
	*J(p.Add(a, v(u(d))+16)) = jD
	if v(dp) < v(dq) {
		goto aR
	}
	aj = dq
aS:
	j0 = base.B2i32(v(y) < v(aj))
	if v(y) < v(aj) {
		goto aT
	}
	jE = aj
aU:
	*J(p.Add(a, u(d))) = jE
	if v(a6) < v(y) {
		goto aV
	}
	jF = y
aW:
	if v(y) < v(aj) {
		goto aX
	}
	jG = jF
aY:
	*J(p.Add(a, v(u(d))+8)) = jG
	gG = h + 32
	if gG == e {
		bz = en
		goto e
	}
	eo = h + 24
	ep = gG
	er = 16
	et = 0
	gH = eo
	aw = ep
	eq = er
	es = et
aZ:
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	jH = *J(p.Add(a, base.MemoryEA(m, v(u(gH)), 0, 8)))
	if v(jH) <= v(eT) {
		gM = es
		goto r
	}
	by = eq
	jI = jH
a0:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+by+8)), 0, 8))) = jI
	if by != 0 {
		goto a1
	}
	gK = d
a2:
	*J(p.Add(a, base.MemoryEA(m, v(u(gK)), 0, 8))) = eT
	gL = es + 1
	if gL != 8 {
		gM = gL
		goto r
	}
	Y = base.B2i32(aw+8 == e)
c:
	if Y == 0 {
		goto a3
	}
	if C == 0 {
		a7 = c
		e = h
		a8 = an
		a9 = al
		goto f
	}
	goto a
C:
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if v(bP) < v(bO) {
		goto a4
	}
	g4 = bP
a5:
	*J(p.Add(a, v(u(c))+8)) = g4
	if v(bO) < v(bP) {
		goto a6
	}
	g5 = bP
a7:
	*J(p.Add(a, u(c))) = g5
	G = e + -8
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	if v(bR) < v(bQ) {
		goto a8
	}
	g6 = bR
a9:
	*J(p.Add(a, u(G))) = g6
	if v(bQ) < v(bR) {
		goto ba
	}
	g7 = bR
bb:
	*J(p.Add(a, v(u(c))+24)) = g7
	bS = *J(p.Add(a, u(G)))
	bT = *J(p.Add(a, v(u(c))+16))
	if v(bT) < v(bS) {
		goto bc
	}
	g8 = bT
bd:
	*J(p.Add(a, u(G))) = g8
	if v(bS) < v(bT) {
		goto be
	}
	bU = bT
bf:
	bV = *J(p.Add(a, v(u(c))+24))
	if v(bV) < v(bU) {
		goto bg
	}
	g9 = bV
bh:
	*J(p.Add(a, v(u(c))+24)) = g9
	j2 = *J(p.Add(a, v(u(c))+16))
	if v(bU) < v(bV) {
		goto bi
	}
	ha = bV
bj:
	*J(p.Add(a, v(u(c))+16)) = ha
	bW = *J(p.Add(a, v(u(c))+8))
	bX = *J(p.Add(a, u(G)))
	if v(bX) < v(bW) {
		goto bk
	}
	hb = bX
bl:
	*J(p.Add(a, u(G))) = hb
	bY = *J(p.Add(a, v(u(c))+24))
	az = *J(p.Add(a, u(c)))
	if v(az) < v(bY) {
		goto bm
	}
	aA = az
bn:
	if v(bW) < v(bX) {
		goto bo
	}
	Z = bX
bp:
	if v(Z) < v(aA) {
		goto bq
	}
	hc = Z
br:
	*J(p.Add(a, v(u(c))+24)) = hc
	bZ = *J(p.Add(a, v(u(c))+16))
	if v(bY) < v(az) {
		goto bs
	}
	b0 = az
bt:
	if v(b0) < v(bZ) {
		goto bu
	}
	hd = bZ
bv:
	*J(p.Add(a, u(c))) = hd
	if v(aA) < v(Z) {
		goto bw
	}
	b1 = Z
bx:
	if v(bZ) < v(b0) {
		goto by
	}
	aB = bZ
bz:
	if v(aB) < v(b1) {
		goto bA
	}
	he = aB
bB:
	*J(p.Add(a, v(u(c))+16)) = he
	if v(b1) < v(aB) {
		goto bC
	}
	hf = aB
bD:
	*J(p.Add(a, v(u(c))+8)) = hf
	goto a
B:
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if v(bH) < v(bG) {
		goto bE
	}
	gW = bH
bF:
	*J(p.Add(a, v(u(c))+16)) = gW
	if v(bG) < v(bH) {
		goto bG
	}
	gX = bH
bH:
	*J(p.Add(a, u(c))) = gX
	be = e + -8
	bI = *J(p.Add(a, v(u(c))+8))
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	if v(bJ) < v(bI) {
		goto bI
	}
	gY = bJ
bJ:
	*J(p.Add(a, u(be))) = gY
	bK = *J(p.Add(a, u(c)))
	if v(bI) < v(bJ) {
		goto bK
	}
	ax = bJ
bL:
	if v(ax) < v(bK) {
		goto bM
	}
	gZ = ax
bN:
	*J(p.Add(a, v(u(c))+8)) = gZ
	if v(bK) < v(ax) {
		goto bO
	}
	g0 = ax
bP:
	*J(p.Add(a, u(c))) = g0
	bL = *J(p.Add(a, v(u(c))+16))
	bM = *J(p.Add(a, u(be)))
	if v(bM) < v(bL) {
		goto bQ
	}
	g1 = bM
bR:
	*J(p.Add(a, u(be))) = g1
	bN = *J(p.Add(a, v(u(c))+8))
	if v(bL) < v(bM) {
		goto bS
	}
	ay = bM
bT:
	if v(ay) < v(bN) {
		goto bU
	}
	g2 = ay
bV:
	*J(p.Add(a, v(u(c))+16)) = g2
	if v(bN) < v(ay) {
		goto bW
	}
	g3 = ay
bX:
	*J(p.Add(a, v(u(c))+8)) = g3
	goto a
A:
	bd = e + -8
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8)))
	if v(bB) < v(bA) {
		goto bY
	}
	gR = bB
bZ:
	*J(p.Add(a, u(bd))) = gR
	if v(bA) < v(bB) {
		goto b0
	}
	gS = bB
b1:
	*J(p.Add(a, v(u(c))+8)) = gS
	bC = *J(p.Add(a, u(bd)))
	bD = *J(p.Add(a, u(c)))
	if v(bD) < v(bC) {
		goto b2
	}
	gT = bD
b3:
	*J(p.Add(a, u(bd))) = gT
	if v(bC) < v(bD) {
		goto b4
	}
	bE = bD
b5:
	bF = *J(p.Add(a, v(u(c))+8))
	if v(bF) < v(bE) {
		goto b6
	}
	gU = bF
b7:
	*J(p.Add(a, v(u(c))+8)) = gU
	j1 = *J(p.Add(a, u(c)))
	if v(bE) < v(bF) {
		goto b8
	}
	gV = bF
b9:
	*J(p.Add(a, u(c))) = gV
	goto a
z:
	eU = e + -8
	gP = *J(p.Add(a, base.MemoryEA(m, v(u(eU)), 0, 8)))
	gQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if v(gQ) <= v(gP) {
		goto a
	}
	*J(p.Add(a, u(c))) = gP
	*J(p.Add(a, u(eU))) = gQ
	goto a
bY:
	gR = bA
	goto bZ
b0:
	gS = bA
	goto b1
b2:
	gT = bC
	goto b3
b4:
	bE = bC
	goto b5
b6:
	gU = bE
	goto b7
b8:
	gV = j1
	goto b9
bE:
	gW = bG
	goto bF
bG:
	gX = bG
	goto bH
bI:
	gY = bI
	goto bJ
bK:
	ax = bI
	goto bL
bM:
	gZ = bK
	goto bN
bO:
	g0 = bK
	goto bP
bQ:
	g1 = bL
	goto bR
bS:
	ay = bL
	goto bT
bU:
	g2 = bN
	goto bV
bW:
	g3 = bN
	goto bX
a4:
	g4 = bO
	goto a5
a6:
	g5 = bO
	goto a7
a8:
	g6 = bQ
	goto a9
ba:
	g7 = bQ
	goto bb
bc:
	g8 = bS
	goto bd
be:
	bU = bS
	goto bf
bg:
	g9 = bU
	goto bh
bi:
	ha = j2
	goto bj
bk:
	hb = bW
	goto bl
bm:
	aA = bY
	goto bn
bo:
	Z = bW
	goto bp
bq:
	hc = aA
	goto br
bs:
	b0 = bY
	goto bt
bu:
	hd = az
	goto bv
bw:
	b1 = aA
	goto bx
by:
	aB = b0
	goto bz
bA:
	he = b1
	goto bB
bC:
	hf = Z
	goto bD
D:
	if dr != 0 {
		goto ca
	}
	if c == e {
		goto a
	}
	if c == e {
		goto s
	}
	e3 = e - c
	l = e3 >> 3
	if l < 2 {
		goto cb
	}
	dC = i(u(l+-2) >> 1)
	H = dC
cc:
	if u(dC) < u(H) {
		goto t
	}
	e4 = 3
	e5 = c + H<<(uint(e4)%32)
	e6 = 1
	e7 = H << (uint(e6) % 32)
	dD = e7 | e6
	K = c + dD<<(uint(e4)%32)
	e8 = e7 + 2
	if e8 < l {
		goto cd
	}
	j3 = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	fb = K
	fc = dD
	ew = j3
ce:
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(e5)), 0, 8)))
	if v(ew) < v(ex) {
		goto t
	}
	dF = fb
	dG = e5
	dI = fc
	ey = ew
	dE = dF
	fd = dG
	dH = dI
	hn = ey
cf:
	*J(p.Add(a, base.MemoryEA(m, v(u(fd)), 0, 8))) = hn
	if dC < dH {
		goto cg
	}
	fe = 1
	ff = dH << (uint(fe) % 32)
	dJ = ff | fe
	L = c + dJ<<3
	fg = ff + 2
	if fg < l {
		goto ch
	}
	j4 = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	fj = L
	fk = dJ
	ez = j4
ci:
	if v(ex) <= v(ez) {
		dF = fj
		dG = dE
		dI = fk
		ey = ez
		dE = dF
		fd = dG
		dH = dI
		hn = ey
		goto cf
	}
cg:
	*J(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 8))) = ex
t:
	if 0 < H {
		H = H + -1
		goto cc
	}
cb:
	if e == e {
		goto cj
	}
	fl = c + 16
	dK = c + 8
	bi = e
ck:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	hp = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if v(hp) <= v(aG) {
		goto j
	}
	*J(p.Add(a, u(bi))) = hp
	*J(p.Add(a, u(c))) = aG
	if l < 2 {
		goto j
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 8)))
	if e3 != 16 {
		goto cl
	}
	fo = dK
	fp = 1
	eA = aa
cm:
	if v(eA) < v(aG) {
		goto j
	}
	dM = fo
	dN = c
	dP = fp
	eB = eA
	dL = dM
	fq = dN
	dO = dP
	hr = eB
cn:
	*J(p.Add(a, base.MemoryEA(m, v(u(fq)), 0, 8))) = hr
	if i(u(l+-2)>>1) < dO {
		goto co
	}
	fr = 1
	fs = dO << (uint(fr) % 32)
	dQ = fs | fr
	N = c + dQ<<3
	ft = fs + 2
	if ft < l {
		goto cp
	}
	j5 = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	fw = N
	fx = dQ
	eC = j5
cq:
	if v(aG) <= v(eC) {
		dM = fw
		dN = dL
		dP = fx
		eB = eC
		dL = dM
		fq = dN
		dO = dP
		hr = eB
		goto cn
	}
co:
	*J(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 8))) = aG
j:
	fy = bi + 8
	if fy != e {
		bi = fy
		goto ck
	}
cj:
	if l < 2 {
		goto s
	}
	fz = e
	am = l
cr:
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	dR = c
	dS = 0
cs:
	fA = 1
	fB = dS << (uint(fA) % 32)
	fC = fB | fA
	fD = dR + dS<<3
	bj = fD + 8
	fE = fB + 2
	if fE < am {
		goto ct
	}
	j6 = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	q = bj
	dT = fC
	hv = j6
cu:
	*J(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 8))) = hv
	if dT <= i(u(am+-2)>>1) {
		dR = q
		dS = dT
		goto cs
	}
	bk = fz + -8
	if q != bk {
		goto cv
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = ht
k:
	if 2 < am {
		fz = bk
		am = am + -1
		goto cr
	}
s:
	goto a
E:
	if eV != 0 {
		goto a
	}
	dA = c
	dB = ds
	dz = dA
	bg = dB
cw:
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(dz)), 8, 8)))
	hj = *J(p.Add(a, u(dz)))
	if v(hj) <= v(ev) {
		goto cx
	}
	bh = bg
	hk = hj
cy:
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = hk
	e1 = bh + -8
	hl = *J(p.Add(a, base.MemoryEA(m, v(u(bh+-16)), 0, 8)))
	if v(ev) < v(hl) {
		bh = e1
		hk = hl
		goto cy
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e1)), 0, 8))) = ev
cx:
	e2 = bg + 8
	if e2 == e {
		goto a
	}
	dA = bg
	dB = e2
	dz = dA
	bg = dB
	goto cw
cz:
	eY = eX + 8
	goto J
I:
	eW = bf + -8
	eX = eW + c
	hi = *J(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 8)))
	if v(eu) < v(hi) {
		bf = eW
		hh = hi
		goto H
	}
	goto cz
ca:
	g = c + bc<<2&-8
	r = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if u(bc) < 129 {
		goto cA
	}
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if v(r) < v(b2) {
		goto cB
	}
	hz = r
cC:
	*J(p.Add(a, u(o))) = hz
	if v(b2) < v(r) {
		goto cD
	}
	hA = r
cE:
	*J(p.Add(a, u(g))) = hA
	b3 = *J(p.Add(a, u(o)))
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if v(b4) < v(b3) {
		goto cF
	}
	hB = b4
cG:
	*J(p.Add(a, u(o))) = hB
	j8 = *J(p.Add(a, u(c)))
	b5 = *J(p.Add(a, u(g)))
	if v(b3) < v(b4) {
		goto cH
	}
	aM = b4
cI:
	jQ = base.B2i32(v(aM) < v(b5))
	if v(aM) < v(b5) {
		goto cJ
	}
	hC = b5
cK:
	*J(p.Add(a, u(c))) = hC
	j9 = *J(p.Add(a, u(g)))
	if v(aM) < v(b5) {
		goto cL
	}
	hD = aM
cM:
	*J(p.Add(a, u(g))) = hD
	z = g + -8
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8)))
	if v(b7) < v(b6) {
		goto cN
	}
	hE = b7
cO:
	*J(p.Add(a, u(bb))) = hE
	if v(b6) < v(b7) {
		goto cP
	}
	hF = b7
cQ:
	*J(p.Add(a, u(z))) = hF
	b8 = *J(p.Add(a, u(bb)))
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if v(b9) < v(b8) {
		goto cR
	}
	hG = b9
cS:
	*J(p.Add(a, u(bb))) = hG
	ka = *J(p.Add(a, v(u(c))+8))
	ca = *J(p.Add(a, u(z)))
	if v(b8) < v(b9) {
		goto cT
	}
	aN = b9
cU:
	jR = base.B2i32(v(aN) < v(ca))
	if v(aN) < v(ca) {
		goto cV
	}
	hH = ca
cW:
	*J(p.Add(a, v(u(c))+8)) = hH
	kb = *J(p.Add(a, u(z)))
	if v(aN) < v(ca) {
		goto cX
	}
	hI = aN
cY:
	*J(p.Add(a, u(z))) = hI
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8)))
	if v(cc) < v(cb) {
		goto cZ
	}
	hJ = cc
c0:
	*J(p.Add(a, u(ba))) = hJ
	if v(cb) < v(cc) {
		goto c1
	}
	hK = cc
c2:
	*J(p.Add(a, v(u(g))+8)) = hK
	cd = *J(p.Add(a, u(ba)))
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if v(ce) < v(cd) {
		goto c3
	}
	hL = ce
c4:
	*J(p.Add(a, u(ba))) = hL
	kc = *J(p.Add(a, v(u(c))+16))
	cf = *J(p.Add(a, v(u(g))+8))
	if v(cd) < v(ce) {
		goto c5
	}
	aO = ce
c6:
	jS = base.B2i32(v(aO) < v(cf))
	if v(aO) < v(cf) {
		goto c7
	}
	hM = cf
c8:
	*J(p.Add(a, v(u(c))+16)) = hM
	cg = *J(p.Add(a, u(g)))
	kd = *J(p.Add(a, v(u(g))+8))
	if v(aO) < v(cf) {
		goto c9
	}
	aP = aO
da:
	if v(aP) < v(cg) {
		goto db
	}
	aQ = aP
dc:
	s = *J(p.Add(a, u(z)))
	if v(s) < v(aQ) {
		goto dd
	}
	hN = s
de:
	*J(p.Add(a, v(u(g))+8)) = hN
	if v(cg) < v(aP) {
		goto df
	}
	ab = aP
dg:
	jT = base.B2i32(v(s) < v(ab))
	if v(s) < v(ab) {
		goto dh
	}
	hO = ab
di:
	*J(p.Add(a, u(z))) = hO
	if v(aQ) < v(s) {
		goto dj
	}
	hP = s
dk:
	if v(s) < v(ab) {
		goto dl
	}
	eF = hP
dm:
	*J(p.Add(a, u(g))) = eF
	ke = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(c))) = eF
	*J(p.Add(a, u(g))) = ke
dn:
	an = dr + -1
	fO = al & 1
	if fO != 0 {
		goto u
	}
	kh = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	t = *J(p.Add(a, u(c)))
	if v(kh) < v(t) {
		goto u
	}
	ki = *J(p.Add(a, u(o)))
	if v(t) < v(ki) {
		goto do
	}
	O = c + 8
dp:
	if u(e) <= u(O) {
		A = O
		goto v
	}
	kj = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	if v(kj) <= v(t) {
		O = O + 8
		goto dp
	}
	A = O
v:
	if u(e) <= u(A) {
		bl = e
		goto dq
	}
	fQ = e
dr:
	d0 = fQ + -8
	kl = *J(p.Add(a, base.MemoryEA(m, v(u(d0)), 0, 8)))
	if v(t) < v(kl) {
		fQ = d0
		goto dr
	}
	bl = d0
dq:
	if u(bl) <= u(A) {
		d3 = A
		goto ds
	}
	km = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	kn = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	d1 = bl
	d2 = A
	hV = km
	hW = kn
dt:
	*J(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 8))) = hV
	*J(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 8))) = hW
	fR = d2
du:
	ao = fR + 8
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	if v(hX) <= v(t) {
		fR = ao
		goto du
	}
	fS = d1
dv:
	bm = fS + -8
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8)))
	if v(t) < v(hY) {
		fS = bm
		goto dv
	}
	if u(ao) < u(bm) {
		d1 = bm
		d2 = ao
		hV = hY
		hW = hX
		goto dt
	}
	d3 = ao
ds:
	d4 = d3 + -8
	if c == d4 {
		goto dw
	}
	ko = *J(p.Add(a, base.MemoryEA(m, v(u(d4)), 0, 8)))
	*J(p.Add(a, u(c))) = ko
dw:
	*J(p.Add(a, base.MemoryEA(m, v(u(d4)), 0, 8))) = t
	c = d3
	dr = an
	al = 0
	goto y
cd:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	jL = base.B2i32(v(aC) < v(aD))
	if v(aC) < v(aD) {
		goto dx
	}
	e9 = K
dy:
	if v(aC) < v(aD) {
		goto dz
	}
	fa = dD
dA:
	if v(aD) < v(aC) {
		goto dB
	}
	hm = aD
dC:
	fb = e9
	fc = fa
	ew = hm
	goto ce
dx:
	e9 = K + 8
	goto dy
dz:
	fa = e8
	goto dA
dB:
	hm = aC
	goto dC
ch:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	jM = base.B2i32(v(aE) < v(aF))
	if v(aE) < v(aF) {
		goto dD
	}
	fh = L
dE:
	if v(aE) < v(aF) {
		goto dF
	}
	fi = dJ
dG:
	if v(aF) < v(aE) {
		goto dH
	}
	ho = aF
dI:
	fj = fh
	fk = fi
	ez = ho
	goto ci
dD:
	fh = L + 8
	goto dE
dF:
	fi = fg
	goto dG
dH:
	ho = aE
	goto dI
cl:
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(fl)), 0, 8)))
	jN = base.B2i32(v(aa) < v(aH))
	if v(aa) < v(aH) {
		goto dJ
	}
	fm = 1
dK:
	if v(aa) < v(aH) {
		goto dL
	}
	fn = dK
dM:
	if v(aH) < v(aa) {
		goto dN
	}
	hq = aH
dO:
	fo = fn
	fp = fm
	eA = hq
	goto cm
dJ:
	fm = 2
	goto dK
dL:
	fn = fl
	goto dM
dN:
	hq = aa
	goto dO
cp:
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	jO = base.B2i32(v(aI) < v(aJ))
	if v(aI) < v(aJ) {
		goto dP
	}
	fu = N
dQ:
	if v(aI) < v(aJ) {
		goto dR
	}
	fv = dQ
dS:
	if v(aJ) < v(aI) {
		goto dT
	}
	hs = aJ
dU:
	fw = fu
	fx = fv
	eC = hs
	goto cq
dP:
	fu = N + 8
	goto dQ
dR:
	fv = ft
	goto dS
dT:
	hs = aI
	goto dU
ct:
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	fF = fD + 16
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(fF)), 0, 8)))
	jP = base.B2i32(v(aK) < v(aL))
	if v(aK) < v(aL) {
		goto dV
	}
	fG = fC
dW:
	if v(aK) < v(aL) {
		goto dX
	}
	fH = bj
dY:
	if v(aL) < v(aK) {
		goto dZ
	}
	hu = aL
d0:
	q = fH
	dT = fG
	hv = hu
	goto cu
dV:
	fG = fE
	goto dW
dX:
	fH = fF
	goto dY
dZ:
	hu = aK
	goto d0
cv:
	j7 = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = j7
	*J(p.Add(a, u(bk))) = ht
	fI = (q - c + 8) >> 3
	if fI < 2 {
		goto k
	}
	fJ = i(u(fI+-2) >> 1)
	fK = c + fJ<<3
	hw = *J(p.Add(a, base.MemoryEA(m, v(u(fK)), 0, 8)))
	eD = *J(p.Add(a, u(q)))
	if v(eD) <= v(hw) {
		goto k
	}
	dV = fK
	dW = q
	dY = fJ
	eE = hw
	dU = dV
	fL = dW
	dX = dY
	hx = eE
d1:
	*J(p.Add(a, base.MemoryEA(m, v(u(fL)), 0, 8))) = hx
	if dX == 0 {
		goto d2
	}
	fM = i(u(dX+-1) >> 1)
	fN = c + fM<<3
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(fN)), 0, 8)))
	if v(hy) < v(eD) {
		dV = fN
		dW = dU
		dY = fM
		eE = hy
		dU = dV
		fL = dW
		dX = dY
		hx = eE
		goto d1
	}
d2:
	*J(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 8))) = eD
	goto k
cA:
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if v(r) < v(ch) {
		goto d3
	}
	hQ = r
d4:
	*J(p.Add(a, u(o))) = hQ
	if v(ch) < v(r) {
		goto d5
	}
	hR = r
d6:
	*J(p.Add(a, u(c))) = hR
	ci = *J(p.Add(a, u(o)))
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if v(cj) < v(ci) {
		goto d7
	}
	hS = cj
d8:
	*J(p.Add(a, u(o))) = hS
	kf = *J(p.Add(a, u(g)))
	ck = *J(p.Add(a, u(c)))
	if v(ci) < v(cj) {
		goto d9
	}
	aR = cj
ea:
	jU = base.B2i32(v(aR) < v(ck))
	if v(aR) < v(ck) {
		goto eb
	}
	hT = ck
ec:
	*J(p.Add(a, u(g))) = hT
	kg = *J(p.Add(a, u(c)))
	if v(aR) < v(ck) {
		goto ed
	}
	hU = aR
ee:
	*J(p.Add(a, u(c))) = hU
	goto dn
cB:
	hz = b2
	goto cC
cD:
	hA = b2
	goto cE
cF:
	hB = b3
	goto cG
cH:
	aM = b3
	goto cI
cJ:
	hC = j8
	goto cK
cL:
	hD = j9
	goto cM
cN:
	hE = b6
	goto cO
cP:
	hF = b6
	goto cQ
cR:
	hG = b8
	goto cS
cT:
	aN = b8
	goto cU
cV:
	hH = ka
	goto cW
cX:
	hI = kb
	goto cY
cZ:
	hJ = cb
	goto c0
c1:
	hK = cb
	goto c2
c3:
	hL = cd
	goto c4
c5:
	aO = cd
	goto c6
c7:
	hM = kc
	goto c8
c9:
	aP = kd
	goto da
db:
	aQ = cg
	goto dc
dd:
	hN = aQ
	goto de
df:
	ab = cg
	goto dg
dh:
	hO = s
	goto di
dj:
	hP = aQ
	goto dk
dl:
	eF = ab
	goto dm
d3:
	hQ = ch
	goto d4
d5:
	hR = ch
	goto d6
d7:
	hS = ci
	goto d8
d9:
	aR = ci
	goto ea
eb:
	hT = kf
	goto ec
ed:
	hU = kg
	goto ee
u:
	goto L
do:
	fP = c
ef:
	dZ = fP + 8
	kk = *J(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 8)))
	if v(kk) <= v(t) {
		fP = dZ
		goto ef
	}
	A = dZ
	goto v
M:
	fU = c
eg:
	d5 = fU + 8
	kr = *J(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 8)))
	if v(kr) <= v(f) {
		fU = d5
		goto eg
	}
	n = d5
	goto l
n:
	if 1 <= ar {
		goto eh
	}
	eL = 0
w:
	gh = gc
	ea = bq
	aU = eL
	as = gd
	eM = ia
	at = ge
	gi = ar
	goto ac
m:
	ga = f6 + 1
	gb = base.I32_div_s(ga, i(2))
	gc = f7
	bq = f8
	gd = f9
	ia = h9
	ar = gb
	ge = ga - gb
	goto n
R:
	f6 = fW >> 3
	f7 = 1
	f8 = bn
	f9 = d7
	h9 = 0
	goto m
Y:
	f0 = -512
	goto Z
aa:
	f1 = 512
	goto ab
eh:
	ib = base.I64_extend_i32_u(ar)
	ic = ib & 3
	if 4 <= u(ar) {
		goto ei
	}
	id = 0
	gg = bq
	eJ = id
	ii = id
ej:
	if ic == 0 {
		eL = eJ
		goto w
	}
	d9 = gg
	ij = eJ
	eK = ii
	ik = ic
ek:
	kJ = *J(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 8)))
	il = base.I64_extend_i32_u(base.B2i32(v(f) <= v(kJ)))<<(uint(eK)%64) | ij
	im = ik + -1
	if im != 0 {
		d9 = d9 + 8
		ij = il
		eK = eK + 1
		ik = im
		goto ek
	}
	eL = il
	goto w
ei:
	ie = 0
	T = bq
	ig = ie
	ae = ie
el:
	kF = *J(p.Add(a, base.MemoryEA(m, v(u(T+24)), 0, 8)))
	kG = *J(p.Add(a, base.MemoryEA(m, v(u(T+16)), 0, 8)))
	kH = *J(p.Add(a, base.MemoryEA(m, v(u(T+8)), 0, 8)))
	kI = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	ih = base.I64_extend_i32_u(base.B2i32(v(f) <= v(kF)))<<(uint(ae+3)%64) | (base.I64_extend_i32_u(base.B2i32(v(f) <= v(kG)))<<(uint(ae+2)%64) | (base.I64_extend_i32_u(base.B2i32(v(f) <= v(kH)))<<(uint(ae+1)%64) | (base.I64_extend_i32_u(base.B2i32(v(f) <= v(kI)))<<(uint(ae)%64) | ig)))
	gf = T + 32
	eI = ae + 4
	if eI != ib&2147483644 {
		T = gf
		ig = ih
		ae = eI
		goto el
	}
	gg = gf
	eJ = ih
	ii = eI
	goto ej
ad:
	iq = 0
	U = as
	ir = iq
	af = iq
em:
	kK = *J(p.Add(a, base.MemoryEA(m, v(u(U+-24)), 0, 8)))
	kL = *J(p.Add(a, base.MemoryEA(m, v(u(U+-16)), 0, 8)))
	kM = *J(p.Add(a, base.MemoryEA(m, v(u(U+-8)), 0, 8)))
	kN = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	is = base.I64_extend_i32_u(base.B2i32(v(kK) < v(f)))<<(uint(af+3)%64) | (base.I64_extend_i32_u(base.B2i32(v(kL) < v(f)))<<(uint(af+2)%64) | (base.I64_extend_i32_u(base.B2i32(v(kM) < v(f)))<<(uint(af+1)%64) | (base.I64_extend_i32_u(base.B2i32(v(kN) < v(f)))<<(uint(af)%64) | ir)))
	gj = U + -32
	eN = af + 4
	if eN != in&2147483644 {
		U = gj
		ir = is
		af = eN
		goto em
	}
	gk = gj
	eO = is
	it = eN
	goto ae
ah:
	gp = at
	goto ai
aj:
	gr = gi
	goto ak
al:
	if F == 0 {
		ef = ec
		goto o
	}
	au = ec
	eR = F
en:
	iB = -1
	iC = base.I64_clz(eR)
	iD = eR & (iB<<(uint(iC^63)%64) ^ iB)
	ee = gq + -504 + base.I32_wrap_i64(iC)<<3
	if au == ee {
		goto eo
	}
	kT = *J(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 8)))
	kU = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, u(ee))) = kU
	*J(p.Add(a, u(au))) = kT
eo:
	gt = au + 8
	if base.B2i32(iD == 0) == 0 {
		au = gt
		eR = iD
		goto en
	}
	ef = gt
	goto o
p:
	Fn7909(m, c, h, an, fO)
	a = m.M
	a7 = h + 8
	a8 = an
	a9 = 0
	goto f
d:
	C = bv
	goto b
as:
	cH = *J(p.Add(a, u(c)))
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if v(cI) < v(cH) {
		goto ep
	}
	iT = cI
eq:
	*J(p.Add(a, v(u(c))+8)) = iT
	if v(cH) < v(cI) {
		goto er
	}
	iU = cI
es:
	*J(p.Add(a, u(c))) = iU
	W = h + -8
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	if v(cK) < v(cJ) {
		goto et
	}
	iV = cK
eu:
	*J(p.Add(a, u(W))) = iV
	if v(cJ) < v(cK) {
		goto ev
	}
	iW = cK
ew:
	*J(p.Add(a, v(u(c))+24)) = iW
	cL = *J(p.Add(a, u(W)))
	cM = *J(p.Add(a, v(u(c))+16))
	if v(cM) < v(cL) {
		goto ex
	}
	iX = cM
ey:
	*J(p.Add(a, u(W))) = iX
	if v(cL) < v(cM) {
		goto ez
	}
	cN = cM
eA:
	cO = *J(p.Add(a, v(u(c))+24))
	if v(cO) < v(cN) {
		goto eB
	}
	iY = cO
eC:
	*J(p.Add(a, v(u(c))+24)) = iY
	kX = *J(p.Add(a, v(u(c))+16))
	if v(cN) < v(cO) {
		goto eD
	}
	iZ = cO
eE:
	*J(p.Add(a, v(u(c))+16)) = iZ
	cP = *J(p.Add(a, v(u(c))+8))
	cQ = *J(p.Add(a, u(W)))
	if v(cQ) < v(cP) {
		goto eF
	}
	i0 = cQ
eG:
	*J(p.Add(a, u(W))) = i0
	cR = *J(p.Add(a, v(u(c))+24))
	aX = *J(p.Add(a, u(c)))
	if v(aX) < v(cR) {
		goto eH
	}
	aY = aX
eI:
	if v(cP) < v(cQ) {
		goto eJ
	}
	ag = cQ
eK:
	if v(ag) < v(aY) {
		goto eL
	}
	i1 = ag
eM:
	*J(p.Add(a, v(u(c))+24)) = i1
	cS = *J(p.Add(a, v(u(c))+16))
	if v(cR) < v(aX) {
		goto eN
	}
	cT = aX
eO:
	if v(cT) < v(cS) {
		goto eP
	}
	i2 = cS
eQ:
	*J(p.Add(a, u(c))) = i2
	if v(aY) < v(ag) {
		goto eR
	}
	cU = ag
eS:
	if v(cS) < v(cT) {
		goto eT
	}
	aZ = cS
eU:
	if v(aZ) < v(cU) {
		goto eV
	}
	i3 = aZ
eW:
	*J(p.Add(a, v(u(c))+16)) = i3
	if v(cU) < v(aZ) {
		goto eX
	}
	i4 = aZ
eY:
	*J(p.Add(a, v(u(c))+8)) = i4
	C = 1
	goto b
ar:
	cz = *J(p.Add(a, u(c)))
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if v(cA) < v(cz) {
		goto eZ
	}
	iL = cA
e0:
	*J(p.Add(a, v(u(c))+16)) = iL
	if v(cz) < v(cA) {
		goto e1
	}
	iM = cA
e2:
	*J(p.Add(a, u(c))) = iM
	bt = h + -8
	cB = *J(p.Add(a, v(u(c))+8))
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8)))
	if v(cC) < v(cB) {
		goto e3
	}
	iN = cC
e4:
	*J(p.Add(a, u(bt))) = iN
	cD = *J(p.Add(a, u(c)))
	if v(cB) < v(cC) {
		goto e5
	}
	aV = cC
e6:
	if v(aV) < v(cD) {
		goto e7
	}
	iO = aV
e8:
	*J(p.Add(a, v(u(c))+8)) = iO
	if v(cD) < v(aV) {
		goto e9
	}
	iP = aV
fa:
	*J(p.Add(a, u(c))) = iP
	cE = *J(p.Add(a, v(u(c))+16))
	cF = *J(p.Add(a, u(bt)))
	if v(cF) < v(cE) {
		goto fb
	}
	iQ = cF
fc:
	*J(p.Add(a, u(bt))) = iQ
	cG = *J(p.Add(a, v(u(c))+8))
	if v(cE) < v(cF) {
		goto fd
	}
	aW = cF
fe:
	if v(aW) < v(cG) {
		goto ff
	}
	iR = aW
fg:
	*J(p.Add(a, v(u(c))+16)) = iR
	if v(cG) < v(aW) {
		goto fh
	}
	iS = aW
fi:
	*J(p.Add(a, v(u(c))+8)) = iS
	C = 1
	goto b
aq:
	bs = h + -8
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8)))
	if v(cu) < v(ct) {
		goto fj
	}
	iG = cu
fk:
	*J(p.Add(a, u(bs))) = iG
	if v(ct) < v(cu) {
		goto fl
	}
	iH = cu
fm:
	*J(p.Add(a, v(u(c))+8)) = iH
	cv = *J(p.Add(a, u(bs)))
	cw = *J(p.Add(a, u(c)))
	if v(cw) < v(cv) {
		goto fn
	}
	iI = cw
fo:
	*J(p.Add(a, u(bs))) = iI
	if v(cv) < v(cw) {
		goto fp
	}
	cx = cw
fq:
	cy = *J(p.Add(a, v(u(c))+8))
	if v(cy) < v(cx) {
		goto fr
	}
	iJ = cy
fs:
	*J(p.Add(a, v(u(c))+8)) = iJ
	kW = *J(p.Add(a, u(c)))
	if v(cx) < v(cy) {
		goto ft
	}
	iK = cy
fu:
	*J(p.Add(a, u(c))) = iK
	C = 1
	goto b
ap:
	gu = h + -8
	iE = *J(p.Add(a, base.MemoryEA(m, v(u(gu)), 0, 8)))
	iF = *J(p.Add(a, u(c)))
	if v(iF) <= v(iE) {
		bv = eg
		goto d
	}
	*J(p.Add(a, u(c))) = iE
	*J(p.Add(a, u(gu))) = iF
	C = 1
	goto b
fj:
	iG = ct
	goto fk
fl:
	iH = ct
	goto fm
fn:
	iI = cv
	goto fo
fp:
	cx = cv
	goto fq
fr:
	iJ = cx
	goto fs
ft:
	iK = kW
	goto fu
eZ:
	iL = cz
	goto e0
e1:
	iM = cz
	goto e2
e3:
	iN = cB
	goto e4
e5:
	aV = cB
	goto e6
e7:
	iO = cD
	goto e8
e9:
	iP = cD
	goto fa
fb:
	iQ = cE
	goto fc
fd:
	aW = cE
	goto fe
ff:
	iR = cG
	goto fg
fh:
	iS = cG
	goto fi
ep:
	iT = cH
	goto eq
er:
	iU = cH
	goto es
et:
	iV = cJ
	goto eu
ev:
	iW = cJ
	goto ew
ex:
	iX = cL
	goto ey
ez:
	cN = cL
	goto eA
eB:
	iY = cN
	goto eC
eD:
	iZ = kX
	goto eE
eF:
	i0 = cP
	goto eG
eH:
	aY = cR
	goto eI
eJ:
	ag = cP
	goto eK
eL:
	i1 = aY
	goto eM
eN:
	cT = cR
	goto eO
eP:
	i2 = aX
	goto eQ
eR:
	cU = aY
	goto eS
eT:
	aZ = cT
	goto eU
eV:
	i3 = cU
	goto eW
eX:
	i4 = ag
	goto eY
at:
	a0 = cV
	goto au
av:
	i5 = a0
	goto aw
ax:
	ah = cV
	goto ay
az:
	i6 = x
	goto aA
aB:
	i7 = a0
	goto aC
aD:
	i8 = ah
	goto aE
fv:
	bv = 1
	goto d
q:
	gD = 8
	gE = av + gD
	if gE != h {
		eh = av
		ei = gE
		ek = ej + gD
		em = gC
		gx = eh
		av = ei
		ej = ek
		el = em
		goto aF
	}
	goto fv
fw:
	gA = gz + 8
	goto aI
aH:
	gy = bu + -8
	gz = gy + c
	jb = *J(p.Add(a, base.MemoryEA(m, v(u(gz)), 0, 8)))
	if v(eS) < v(jb) {
		bu = gy
		ja = jb
		goto aG
	}
	goto fw
a3:
	if C == 0 {
		goto p
	}
	a7 = d
	a8 = an
	a9 = al
	goto f
e:
	Y = bz
	goto c
aM:
	db = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if v(dc) < v(db) {
		goto fx
	}
	jr = dc
fy:
	*J(p.Add(a, v(u(d))+8)) = jr
	if v(db) < v(dc) {
		goto fz
	}
	js = dc
fA:
	*J(p.Add(a, u(d))) = js
	X = e + -8
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	de = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	if v(de) < v(dd) {
		goto fB
	}
	jt = de
fC:
	*J(p.Add(a, u(X))) = jt
	if v(dd) < v(de) {
		goto fD
	}
	ju = de
fE:
	*J(p.Add(a, v(u(d))+24)) = ju
	df = *J(p.Add(a, u(X)))
	dg = *J(p.Add(a, v(u(d))+16))
	if v(dg) < v(df) {
		goto fF
	}
	jv = dg
fG:
	*J(p.Add(a, u(X))) = jv
	if v(df) < v(dg) {
		goto fH
	}
	dh = dg
fI:
	di = *J(p.Add(a, v(u(d))+24))
	if v(di) < v(dh) {
		goto fJ
	}
	jw = di
fK:
	*J(p.Add(a, v(u(d))+24)) = jw
	kZ = *J(p.Add(a, v(u(d))+16))
	if v(dh) < v(di) {
		goto fL
	}
	jx = di
fM:
	*J(p.Add(a, v(u(d))+16)) = jx
	dj = *J(p.Add(a, v(u(d))+8))
	dk = *J(p.Add(a, u(X)))
	if v(dk) < v(dj) {
		goto fN
	}
	jy = dk
fO:
	*J(p.Add(a, u(X))) = jy
	dl = *J(p.Add(a, v(u(d))+24))
	a3 = *J(p.Add(a, u(d)))
	if v(a3) < v(dl) {
		goto fP
	}
	a4 = a3
fQ:
	if v(dj) < v(dk) {
		goto fR
	}
	ai = dk
fS:
	if v(ai) < v(a4) {
		goto fT
	}
	jz = ai
fU:
	*J(p.Add(a, v(u(d))+24)) = jz
	dm = *J(p.Add(a, v(u(d))+16))
	if v(dl) < v(a3) {
		goto fV
	}
	dn = a3
fW:
	if v(dn) < v(dm) {
		goto fX
	}
	jA = dm
fY:
	*J(p.Add(a, u(d))) = jA
	if v(a4) < v(ai) {
		goto fZ
	}
	do = ai
f0:
	if v(dm) < v(dn) {
		goto f1
	}
	a5 = dm
f2:
	if v(a5) < v(do) {
		goto f3
	}
	jB = a5
f4:
	*J(p.Add(a, v(u(d))+16)) = jB
	if v(do) < v(a5) {
		goto f5
	}
	jC = a5
f6:
	*J(p.Add(a, v(u(d))+8)) = jC
	Y = 1
	goto c
aL:
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if v(c4) < v(c3) {
		goto f7
	}
	jj = c4
f8:
	*J(p.Add(a, v(u(d))+16)) = jj
	if v(c3) < v(c4) {
		goto f9
	}
	jk = c4
ga:
	*J(p.Add(a, u(d))) = jk
	bx = e + -8
	c5 = *J(p.Add(a, v(u(d))+8))
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8)))
	if v(c6) < v(c5) {
		goto gb
	}
	jl = c6
gc:
	*J(p.Add(a, u(bx))) = jl
	c7 = *J(p.Add(a, u(d)))
	if v(c5) < v(c6) {
		goto gd
	}
	a1 = c6
ge:
	if v(a1) < v(c7) {
		goto gf
	}
	jm = a1
gg:
	*J(p.Add(a, v(u(d))+8)) = jm
	if v(c7) < v(a1) {
		goto gh
	}
	jn = a1
gi:
	*J(p.Add(a, u(d))) = jn
	c8 = *J(p.Add(a, v(u(d))+16))
	c9 = *J(p.Add(a, u(bx)))
	if v(c9) < v(c8) {
		goto gj
	}
	jo = c9
gk:
	*J(p.Add(a, u(bx))) = jo
	da = *J(p.Add(a, v(u(d))+8))
	if v(c8) < v(c9) {
		goto gl
	}
	a2 = c9
gm:
	if v(a2) < v(da) {
		goto gn
	}
	jp = a2
gp:
	*J(p.Add(a, v(u(d))+16)) = jp
	if v(da) < v(a2) {
		goto gq
	}
	jq = a2
gr:
	*J(p.Add(a, v(u(d))+8)) = jq
	Y = 1
	goto c
aK:
	bw = e + -8
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8)))
	if v(cY) < v(cX) {
		goto gs
	}
	je = cY
gt:
	*J(p.Add(a, u(bw))) = je
	if v(cX) < v(cY) {
		goto gu
	}
	jf = cY
gv:
	*J(p.Add(a, v(u(d))+8)) = jf
	cZ = *J(p.Add(a, u(bw)))
	c0 = *J(p.Add(a, u(d)))
	if v(c0) < v(cZ) {
		goto gw
	}
	jg = c0
gx:
	*J(p.Add(a, u(bw))) = jg
	if v(cZ) < v(c0) {
		goto gy
	}
	c1 = c0
gz:
	c2 = *J(p.Add(a, v(u(d))+8))
	if v(c2) < v(c1) {
		goto gA
	}
	jh = c2
gB:
	*J(p.Add(a, v(u(d))+8)) = jh
	kY = *J(p.Add(a, u(d)))
	if v(c1) < v(c2) {
		goto gC
	}
	ji = c2
gD:
	*J(p.Add(a, u(d))) = ji
	Y = 1
	goto c
aJ:
	gF = e + -8
	jc = *J(p.Add(a, base.MemoryEA(m, v(u(gF)), 0, 8)))
	jd = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if v(jd) <= v(jc) {
		bz = en
		goto e
	}
	*J(p.Add(a, u(d))) = jc
	*J(p.Add(a, u(gF))) = jd
	Y = 1
	goto c
gs:
	je = cX
	goto gt
gu:
	jf = cX
	goto gv
gw:
	jg = cZ
	goto gx
gy:
	c1 = cZ
	goto gz
gA:
	jh = c1
	goto gB
gC:
	ji = kY
	goto gD
f7:
	jj = c3
	goto f8
f9:
	jk = c3
	goto ga
gb:
	jl = c5
	goto gc
gd:
	a1 = c5
	goto ge
gf:
	jm = c7
	goto gg
gh:
	jn = c7
	goto gi
gj:
	jo = c8
	goto gk
gl:
	a2 = c8
	goto gm
gn:
	jp = da
	goto gp
gq:
	jq = da
	goto gr
fx:
	jr = db
	goto fy
fz:
	js = db
	goto fA
fB:
	jt = dd
	goto fC
fD:
	ju = dd
	goto fE
fF:
	jv = df
	goto fG
fH:
	dh = df
	goto fI
fJ:
	jw = dh
	goto fK
fL:
	jx = kZ
	goto fM
fN:
	jy = dj
	goto fO
fP:
	a4 = dl
	goto fQ
fR:
	ai = dj
	goto fS
fT:
	jz = a4
	goto fU
fV:
	dn = dl
	goto fW
fX:
	jA = a3
	goto fY
fZ:
	do = a4
	goto f0
f1:
	a5 = dn
	goto f2
f3:
	jB = do
	goto f4
f5:
	jC = ai
	goto f6
aN:
	a6 = dp
	goto aO
aP:
	jD = a6
	goto aQ
aR:
	aj = dp
	goto aS
aT:
	jE = y
	goto aU
aV:
	jF = a6
	goto aW
aX:
	jG = aj
	goto aY
gE:
	bz = 1
	goto e
r:
	gN = 8
	gO = aw + gN
	if gO != e {
		eo = aw
		ep = gO
		er = eq + gN
		et = gM
		gH = eo
		aw = ep
		eq = er
		es = et
		goto aZ
	}
	goto gE
x:
	gK = gJ + 8
	goto a2
a1:
	gI = by + -8
	gJ = gI + d
	jJ = *J(p.Add(a, base.MemoryEA(m, v(u(gJ)), 0, 8)))
	if v(eT) < v(jJ) {
		by = gI
		jI = jJ
		goto a0
	}
	goto x
	goto x
}
func Fn9600(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var t, a, h, k, e, c i
	var l, d, n, o, f, g, w, q, x, r, s j
	t = m.G0
	a = t - 16
	m.G0 = a
	if l1 != 0 {
		h = l1 >> 31
		k = l1 ^ h - h
		d = base.I64_extend_i32_u(k)
		n = 0
		e = base.I32_clz(k)
		c = e + 81
		if c&64 == 0 {
			if c == 0 {
				f = d
				g = n
			} else {
				o = base.I64_extend_i32_u(c)
				f = d << (uint(o) % 64)
				g = j(v(d)>>(uint(base.I64_extend_i32_u(64-c))%64)) | n<<(uint(o)%64)
			}
		} else {
			f = 0
			g = d << (uint(base.I64_extend_i32_u(e+17)) % 64)
		}
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = g
		w = *J(p.Add(b, v(u(a))+8))
		if l1 < 0 {
			q = j(-9223372036854775807 - 1)
		} else {
			q = 0
		}
		x = *J(p.Add(b, u(a)))
		r = x
		s = w ^ 281474976710656 + base.I64_extend_i32_u(16414-e)<<48 | q
	} else {
		l = 0
		r = l
		s = l
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8))) = r
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = s
	m.G0 = a + 16
	return
}
func Fn16739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, bF, c, bG, bH, Z, bI, bJ, bK, bL, bM, bN, bO, as, e, bP i
	var bQ, f, bR, bS, bT, bU, at, aa, d, bV, bW, ab, bX, bY, bZ, b0 i
	var au, b1, b2, b3, av, ac, aw, ax, b4, ay, az, b5, aA, b6, b7, y i
	var b8, aB, b9, aC, ca, aD, g, cb, cc, z, cd, aE, n, ce, cf, A i
	var cg, aF, ad, ch, ci, cj, ck, aG, cl, cm, cn, aH, ae, aI, aJ, co i
	var aK, aL, cp, aM, cq, cr, C, cs, ct, aN, h, cu, cv, D, cw, aO i
	var o, cx, cy, E, cz, aP, cA, aQ, cB, af, cC, cD, cE, aR, aS, q i
	var aT, aU, F, G, H, cF, ag, aV, aW, aX, cG, cH, cI, cJ, aY, cK i
	var aZ, ah, a0, cL, a1, cM, a2, a3, cN, a4, cO, cP, K, cQ, cR, a5 i
	var cS, cT, a6, L, cU, a7, r, cV, cW, N, cX, a8, s, cY, cZ, a9 i
	var O, c0, ba, bb, bc, k, t, c1, c2, P, c3, bd, l, w, c4, c5 i
	var Q, c6, be, ai, c7, c8, c9, da, db, dc, x, bf, bg, R, S, T i
	var dd, aj, bh, bi, bj, de, df, dg, dh, bk, di, bl, ak, bm, dj, bn i
	var dk, bo, bp, dl, bq, dm, dn, V, do, dp, dq, dr, W i
	var ds, dt, du, dv, dw, dx, dy, dz, br, dA, bs, dB, bt, bu, bv, dC j
	var bw, bx, dD, al, by, bz, bA, X, am, dE, an, bB, dF, dG, dH, dI j
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Y, bC, dT, bD, ao, ap j
	var dU, aq, bE, dV j
	_, _ = cG, de
	ar = 0
	bF = m.G0
	c = bF - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = ar
	*I(p.Add(a, v(u(c))+72)) = 9
	*B(p.Add(a, v(u(c))+76)) = b(ar)
	*J(p.Add(a, v(u(c))+64)) = 1
	*I(p.Add(a, v(u(c))+80)) = c + 84
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if bG != 1 {
		goto k
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if bH != 4 {
		goto e
	}
	Z = *I(p.Add(a, v(u(l0))+164))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 369, 1))))
	if bI != 0 {
		goto l
	}
	bJ = i(*B(p.Add(a, v(u(Z))+272)))
	if bJ != 1 {
		goto f
	}
	bK = i(*B(p.Add(a, v(u(Z))+57)))
	if bK != 0 {
		goto f
	}
	bL = *I(p.Add(a, u(l0)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 776, 4)))
	m.T0[bM].(func(*base.Module, i))(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
f:
	bO = *I(p.Add(a, v(u(l0))+116))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	e = l0 + 224
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 152, 4)))
	f = m.T0[bQ].(func(*base.Module, i, i) i)(m, as, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, v(u(l0))+116))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 106, 1))))
	if bU != 0 {
		goto m
	}
	at = 0
	*I(p.Add(a, v(u(c))+28)) = at
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(at)
	*J(p.Add(a, v(u(c))+8)) = 1
	aa = c + 28
	*I(p.Add(a, v(u(c))+24)) = aa
	d = l0 + 280
	bV = *I(p.Add(a, v(u(l0))+164))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 370, 1))))
	if bW != 1 {
		goto n
	}
	ab = c + 8
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if bX != bY {
		goto o
	}
	bZ = Fn52037(m, d, f, ab)
	a = m.M
	au = bZ
p:
	b1 = Fn28811(m, ab, 30, au)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = i(*B(p.Add(a, v(u(c))+20)))
	if b1&2 == 0 {
		goto q
	}
	*I(p.Add(a, v(u(c))+8)) = 65
	av = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = 99
	ac = 4
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(av+ac)), 0, 4))) = 999999999
	aw = ac + 4
	if aw != 32 {
		ac = aw
		goto r
	}
	*I(p.Add(a, v(u(c))+12)) = 0
q:
	if b3&1 == 0 {
		goto g
	}
	ax = *I(p.Add(a, v(u(c))+24))
	b4 = *I(p.Add(a, v(u(c))+8))
	ay = 8
	az = 9
	b5 = base.I32_div_s(b4+ay, az)
	aA = 2
	b6 = *I(p.Add(a, v(u(c))+12))
	b7 = base.I32_div_s(b6+ay, az)
	y = ax
s:
	if u(ax+b5<<(uint(aA)%32)+b7<<(uint(aA)%32)) <= u(y) {
		goto t
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if b8 == 0 {
		y = y + 4
		goto s
	}
g:
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = ds
	dt = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = dt
	aD = c + 140
	base.MemoryCopy(m, aD, aa, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = aD
	g = c + 8
	if g == d {
		goto u
	}
	du = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = du
	cb = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = cb
	cc = i(*B(p.Add(a, v(u(d))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(cc)
	z = 20
v:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4))) = cd
	aE = z + 4
	if aE != 56 {
		z = aE
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = c + 28
u:
	n = c + 120
	if d == n {
		goto w
	}
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(d))) = dv
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = ce
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, v(u(d))+12)) = b(cf)
	A = 20
x:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(n+A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 4))) = cg
	aF = A + 4
	if aF != 56 {
		A = aF
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l0 + 300
w:
	br = -1
y:
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	bs = dA + br
	*J(p.Add(a, v(u(l0))+344)) = bs
	cA = *I(p.Add(a, v(u(l0))+164))
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	af = cA
	bz = bs
	bA = dB
z:
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 368, 1))))
	if cC != 0 {
		aR = 1
		goto A
	}
	cD = *I(p.Add(a, v(u(af))+24))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 128, 4)))
	aR = base.B2i32(cE == 0)
A:
	if aR == 0 {
		goto h
	}
	X = bz - bA
	if X < 1 {
		goto h
	}
	aS = 0
	*B(p.Add(a, v(u(c))+76)) = b(aS)
	q = c + 64
	if base.B2i32(X == 0) == aS {
		goto B
	}
	F = 1
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if F < G {
		goto D
	}
	H = G
E:
	*I(p.Add(a, u(q))) = H * 9
	if G == 0 {
		goto F
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	an = X
	ag = H<<2 + cF + -4
	aV = H
G:
	bB = base.I64_div_u_s(an, j(1000000000))
	dF = bB*3294967296 + an
	*U(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = u(dF)
	aW = aV + -1
	if aW != 0 {
		an = bB
		ag = ag + -4
		aV = aW
		goto G
	}
F:
	if G < F {
		goto H
	}
	aX = 0
I:
	cG = Fn28811(m, q, 30, aX)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	cJ = Fn52040(m, l0+280, c+64, e, 0, cI)
	a = m.M
	aY = Fn28811(m, e, 30, cJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if aY&2 == 0 {
		goto J
	}
	*I(p.Add(a, v(u(l0))+224)) = 65
	aZ = *I(p.Add(a, v(u(l0))+240))
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = 99
	ah = 4
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ+ah)), 0, 4))) = 999999999
	a0 = ah + 4
	if a0 != 32 {
		ah = a0
		goto K
	}
	*I(p.Add(a, v(u(l0))+228)) = 0
J:
	if aY == 4 {
		goto c
	}
	cL = i(*B(p.Add(a, v(u(l0))+236)))
	if cL != 1 {
		goto c
	}
	a1 = *I(p.Add(a, v(u(l0))+240))
	cM = *I(p.Add(a, v(u(l0))+224))
	a2 = 8
	a3 = 9
	cN = base.I32_div_s(cM+a2, a3)
	a4 = 2
	cO = *I(p.Add(a, v(u(l0))+228))
	cP = base.I32_div_s(cO+a2, a3)
	K = a1
L:
	if u(a1+cN<<(uint(a4)%32)+cP<<(uint(a4)%32)) <= u(K) {
		goto M
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if cQ == 0 {
		K = K + 4
		goto L
	}
c:
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = dG
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = dH
	a5 = c + 140
	base.MemoryCopy(m, a5, l1+20, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = a5
	if l1 == e {
		goto N
	}
	dI = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(l1))) = dI
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = cS
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(cT)
	a6 = 20
	L = a6
O:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(e+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+L)), 0, 4))) = cU
	a7 = L + 4
	if a7 != 56 {
		L = a7
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + a6
N:
	r = c + 120
	if e == r {
		goto i
	}
	dJ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = dJ
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = cV
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(cW)
	N = 20
P:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(r+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 4))) = cX
	a8 = N + 4
	if a8 != 56 {
		N = a8
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = l0 + 244
i:
	dL = *J(p.Add(a, v(u(l0))+344))
	dM = *J(p.Add(a, v(u(l0))+352))
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(dL == dM))
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = dN
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = dO
	bb = c + 28
	base.MemoryCopy(m, bb, l1+20, i(36))
	*I(p.Add(a, v(u(c))+24)) = bb
	dP = *J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = dP
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = dQ
	bc = c + 140
	base.MemoryCopy(m, bc, l0+396, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bc
	k = l0 + 376
	t = c + 8
	if k == t {
		goto Q
	}
	dR = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = dR
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = c1
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(c2)
	P = 20
R:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(t+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+P)), 0, 4))) = c3
	bd = P + 4
	if bd != 56 {
		P = bd
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = l0 + 396
Q:
	l = c + 8
	w = c + 120
	if l == w {
		goto b
	}
	dS = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = dS
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = c4
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))) = b(c5)
	Q = 20
S:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(w+Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+Q)), 0, 4))) = c6
	be = Q + 4
	if be != 56 {
		Q = be
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = c + 28
b:
	W = l1
d:
	m.G0 = c + 176
	return W
e:
	dq = Fn13000(m, l0, l1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	W = dq
	goto d
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if ai == 0 {
		goto T
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 24, 4)))
	m.T0[c8].(func(*base.Module, i))(m, ai)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
T:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	if Y != 0 {
		goto U
	}
	da = 1
	*B(p.Add(a, v(u(l0))+106)) = b(da)
	W = 0
	goto d
m:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	aQ = *I(p.Add(a, v(u(l0))+164))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 370, 1))))
	if cB != 1 {
		goto V
	}
	bu = -1
	bv = bt + bu
	*J(p.Add(a, v(u(l0))+352)) = bv
	dC = *J(p.Add(a, v(u(l0))+344))
	al = dC + bu
	by = bv
W:
	*J(p.Add(a, v(u(l0))+344)) = al
	af = aQ
	bz = al
	bA = by
	goto z
n:
	ad = c + 8
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if ch != ci {
		goto X
	}
	cj = Fn52036(m, d, f, ad)
	a = m.M
	aG = cj
Y:
	cl = Fn28811(m, ad, 30, aG)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = i(*B(p.Add(a, v(u(c))+20)))
	if cl&2 == 0 {
		goto Z
	}
	*I(p.Add(a, v(u(c))+8)) = 65
	aH = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = 99
	ae = 4
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH+ae)), 0, 4))) = 999999999
	aI = ae + 4
	if aI != 32 {
		ae = aI
		goto aa
	}
	*I(p.Add(a, v(u(c))+12)) = 0
Z:
	if cn&1 == 0 {
		goto j
	}
	aJ = *I(p.Add(a, v(u(c))+24))
	co = *I(p.Add(a, v(u(c))+8))
	aK = 8
	aL = 9
	cp = base.I32_div_s(co+aK, aL)
	aM = 2
	cq = *I(p.Add(a, v(u(c))+12))
	cr = base.I32_div_s(cq+aK, aL)
	C = aJ
ab:
	if u(aJ+cp<<(uint(aM)%32)+cr<<(uint(aM)%32)) <= u(C) {
		goto ac
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if cs == 0 {
		C = C + 4
		goto ab
	}
j:
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = dw
	dx = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = dx
	aN = c + 140
	base.MemoryCopy(m, aN, aa, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = aN
	h = c + 8
	if h == d {
		goto ad
	}
	dy = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = dy
	cu = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = cu
	cv = i(*B(p.Add(a, v(u(d))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(cv)
	D = 20
ae:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+D)), 0, 4))) = cw
	aO = D + 4
	if aO != 56 {
		D = aO
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = c + 28
ad:
	o = c + 120
	if d == o {
		goto af
	}
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(d))) = dz
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = cx
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	*B(p.Add(a, v(u(d))+12)) = b(cy)
	E = 20
ag:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(o+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 4))) = cz
	aP = E + 4
	if aP != 56 {
		E = aP
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l0 + 300
af:
	br = 1
	goto y
t:
	ca = 0
	*B(p.Add(a, v(u(c))+20)) = b(ca)
	goto g
l:
	aB = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aB)
	if aB != 0 {
		W = 0
		goto d
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4))) = aC
	*B(p.Add(a, v(u(l1))+12)) = b(aC)
	*J(p.Add(a, u(l1))) = 1
	goto b
a:
	return 0
o:
	b0 = Fn52036(m, d, f, ab)
	a = m.M
	au = b0
	goto p
X:
	ck = Fn52037(m, d, f, ad)
	a = m.M
	aG = ck
	goto Y
ac:
	ct = 0
	*B(p.Add(a, v(u(c))+20)) = b(ct)
	goto j
V:
	bw = 1
	bx = bt + bw
	*J(p.Add(a, v(u(l0))+352)) = bx
	dD = *J(p.Add(a, v(u(l0))+344))
	al = dD + bw
	by = bx
	goto W
h:
	s = l0 + 280
	if l1 == s {
		goto ah
	}
	dK = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = dK
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = cY
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(cZ)
	a9 = 20
	O = a9
ai:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(s+O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+O)), 0, 4))) = c0
	ba = O + 4
	if ba != 56 {
		O = ba
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + a9
ah:
	goto i
B:
	aT = 0
	am = X
aj:
	aU = aT + 1
	dE = base.I64_div_u_s(am, j(1000000000))
	if 999999999 < v(am) {
		aT = aU
		am = dE
		goto aj
	}
	F = aU
	goto C
D:
	H = F
	goto E
H:
	aX = 2
	goto I
M:
	cR = 0
	*B(p.Add(a, v(u(l0))+236)) = b(cR)
	goto c
U:
	db = *I(p.Add(a, v(u(l0))+212))
	if db != 4 {
		goto e
	}
	bC = 63
	dT = j(v(Y) >> (uint(bC) % 64))
	*B(p.Add(a, v(u(c))+76)) = b(dT)
	dc = *I(p.Add(a, v(u(l0))+336))
	x = c + 64
	bD = Y >> (uint(bC) % 64)
	ao = Y ^ bD - bD
	if base.B2i32(ao == 0) == 0 {
		goto ak
	}
	R = 1
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if R < S {
		goto am
	}
	T = S
an:
	*I(p.Add(a, u(x))) = T * 9
	if S == 0 {
		goto ao
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	aq = ao
	aj = T<<2 + dd + -4
	bh = T
ap:
	bE = base.I64_div_u_s(aq, j(1000000000))
	dV = bE*3294967296 + aq
	*U(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = u(dV)
	bi = bh + -1
	if bi != 0 {
		aq = bE
		aj = aj + -4
		bh = bi
		goto ap
	}
ao:
	if S < R {
		goto aq
	}
	bj = 0
ar:
	de = Fn28811(m, x, 30, bj)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	dh = Fn52040(m, l0+dc*56+224, c+64, l1, 0, dg)
	a = m.M
	bk = Fn28811(m, l1, 30, dh)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if bk&2 == 0 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4))) = 99
	ak = 4
at:
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+ak)), 0, 4))) = 999999999
	bm = ak + 4
	if bm != 32 {
		ak = bm
		goto at
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
as:
	if bk == 4 {
		goto b
	}
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if dj != 1 {
		goto b
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	dk = *I(p.Add(a, u(l1)))
	bo = 8
	bp = 9
	dl = base.I32_div_s(dk+bo, bp)
	bq = 2
	dm = *I(p.Add(a, v(u(l1))+4))
	dn = base.I32_div_s(dm+bo, bp)
	V = bn
au:
	if u(bn+dl<<(uint(bq)%32)+dn<<(uint(bq)%32)) <= u(V) {
		goto av
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if do == 0 {
		V = V + 4
		goto au
	}
	goto b
ak:
	bf = 0
	ap = ao
aw:
	bg = bf + 1
	dU = base.I64_div_u_s(ap, j(1000000000))
	if 999999999 < v(ap) {
		bf = bg
		ap = dU
		goto aw
	}
	R = bg
	goto al
am:
	T = R
	goto an
aq:
	bj = 2
	goto ar
av:
	dp = 0
	*B(p.Add(a, v(u(l1))+12)) = b(dp)
	goto b
}
func Fn17376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, aP, c, T, U, aQ, aR, aS, aT, aU, aV, aW, aX, f, g, z i
	var V, W, aY, X, aZ, A, a0, a1, Y, a2, a3, a4, Z, C, a5, a6 i
	var a7, aa, a8, D, ab, a9, ba, ac, bb, bc, ad, bd, ae, af, be, ag i
	var bf, bg, bh, q, e, h, E, ah, bi, bj, r, bk, bl, ai, bm, aj i
	var F, ak, bn, al, bo, am, an, ao, bp, bq, br, ap, s, bs, bt, bu i
	var bv, bw, bx, by, aq, bz, ar, bA, G, as, bB, bC, at, bD, bE, au i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, av i
	var bU, aw, bV, bW, ax, bX, bY, bZ, b0, b1, ay, az, b2, b3, aA, b4 i
	var b5, b6, K, b7, L, N, aB, aC, O, aD, b8, aE, b9, ca, cb, aF i
	var cc, aG, cd, ce, cf, cg, t, ch, w, ci, cj, ck, cl, cm, cn, co i
	var aH, k, cp, cq, cr, cs, ct, x, cu, aI, cv, aJ, d, cw, cx, cy i
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, l, n, cK, aK, aL i
	var aM, cL, cM, cN, cO, cP, cQ, aN, cR, cS, cT, cU, cV, cW, cX, aO i
	var cY, cZ, c0, c1, c2, P, c3, c4, c5, Q, c6, c7, c8, c9, da, db i
	var o, dc, dd, R, de, df, dg i
	var dh, di, y, dj, dk j
	_, _, _, _ = bI, ch, cu, cY
	S = 0
	aP = m.G0
	c = aP - 160
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(S)
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))) = b(T)
	*B(p.Add(a, v(u(c))+132)) = b(T)
	*I(p.Add(a, v(u(c))+128)) = S
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	aQ = *I(p.Add(a, v(u(l0))+116))
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 664, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	aV = Fn17311(m, aQ, 0, l0+940, aT, c+128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	if aV == 0 {
		goto u
	}
	aX = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aX)
g:
	o = 1
f:
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))))
	if dc != 1 {
		goto h
	}
	dd = i(*B(p.Add(a, v(u(c))+132)))
	if dd&1 != 0 {
		goto h
	}
	R = *I(p.Add(a, v(u(c))+128))
	if R == 0 {
		goto h
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 4, 4)))
	m.T0[df].(func(*base.Module, i))(m, R)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto k
	}
h:
	m.G0 = c + 160
	return o
l:
	o = 0
	goto f
e:
	db = 1
	*B(p.Add(a, v(u(l0))+106)) = b(db)
	goto l
m:
	da = 1
	*B(p.Add(a, v(u(l0))+106)) = b(da)
	goto l
n:
	c6 = *I(p.Add(a, v(u(c))+20))
	if -1 < c6 {
		goto v
	}
	c7 = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, c7)
	a = m.M
v:
	c8 = *I(p.Add(a, v(u(c))+60))
	if -1 < c8 {
		o = Q
		goto f
	}
	c9 = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, c9)
	a = m.M
	o = Q
	goto f
a:
	c0 = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))))
	if c1 != 1 {
		goto i
	}
	c2 = i(*B(p.Add(a, v(u(c))+132)))
	if c2&1 != 0 {
		goto i
	}
	P = *I(p.Add(a, v(u(c))+128))
	if P == 0 {
		goto i
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 4, 4)))
	m.T0[c4].(func(*base.Module, i))(m, P)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto k
	}
i:
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
k:
	return 0
w:
	if h == 0 {
		goto x
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1828, 4)))
	bU = *I(p.Add(a, v(u(l0))+116))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 280, 4)))
	ax = m.T0[bW].(func(*base.Module, i) i)(m, aw)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 116, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i) i)(m, ax)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ay = av + 64
	az = 0
	if b0 != 1 {
		L = az
		N = ay
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 68, 4))) = 0
	L = az
	N = ay
o:
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = y
	*J(p.Add(a, v(u(c))+60)) = y
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+56)) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = y
	*J(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(c))+16)) = aC
	if E == aB {
		goto p
	}
	O = 12
	aD = E
y:
	b8 = *I(p.Add(a, v(u(l0))+924))
	aE = b8 + O
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE+-4)), 0, 1))))
	if b9 != 1 {
		aG = 0
		goto z
	}
	ca = *I(p.Add(a, v(u(l0))+248))
	cb = *I(p.Add(a, v(u(l0))+244))
	if cb < 0 {
		goto A
	}
	aF = ah
B:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aG = aF + cc*84
z:
	cd = Fn17362(m, aG, c+16, c+128)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	if cd == 0 {
		goto C
	}
	cf = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(cf)
q:
	Q = 1
	goto n
d:
	bH = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	if bH == 0 {
		goto D
	}
	m.ExcPending = 1
	goto a
u:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if f == 0 {
		goto E
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1828, 4)))
	if z == 0 {
		goto F
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 2))))
	W = i(1) << (uint(V&7) % 32)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	X = i(u(V) >> 3)
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+X)), 0, 1))))
	A = W & aZ
	a0 = *I(p.Add(a, u(z)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0+X)), 0, 1))))
	Y = W & a1
	a2 = *I(p.Add(a, v(u(l0))+116))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 106, 1))))
	if a4 != 0 {
		goto G
	}
	Z = 0
	q = g
	e = base.B2i32(A != Z)
	h = base.B2i32(Y != Z)
r:
	E = U + -1
	ah = l0 + 248
	bi = m.G1
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+384)), 0, 4)))
	r = 0
s:
	if u(r) < u(E) {
		goto H
	}
	bk = *I(p.Add(a, v(u(l0))+248))
	bl = *I(p.Add(a, v(u(l0))+244))
	if bl < 0 {
		goto I
	}
	ai = ah
J:
	bm = *I(p.Add(a, v(u(l0))+924))
	aj = U
	F = bm + 12
K:
	ak = aj + -1
	if ak == 0 {
		goto w
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	al = ai + bn*84
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	am = *I(p.Add(a, v(u(al))+4))
	if am < 0 {
		goto L
	}
	an = am
M:
	if an != 0 {
		aj = ak
		F = F + 8
		goto K
	}
	ao = 0
	Fn52178(m, 3153, ao, ao)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bq)
	goto g
F:
	ag = 0
	bf = *I(p.Add(a, v(u(l0))+116))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 106, 1))))
	if bh != 0 {
		goto e
	}
	q = g
	e = ag
	h = ag
	goto r
G:
	if Y == 0 {
		goto N
	}
	aa = *I(p.Add(a, v(u(g))+1828))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 36, 4)))
	D = i(*H(p.Add(a, v(u(f))+104)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(a8+D<<2)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	if a9 == 0 {
		goto O
	}
	*I(p.Add(a, v(u(ab))+8)) = 0
O:
	ba = *I(p.Add(a, u(aa)))
	ac = ba + i(u(D)>>3)
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	bc = bb & base.I32_rotl(i(-2), D&7)
	*B(p.Add(a, u(ac))) = b(bc)
	if A == 0 {
		goto e
	}
	ad = *I(p.Add(a, v(u(l0))+936))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	ae = ad
	af = bd
P:
	Fn28203(m, af, ae)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	goto e
E:
	C = 0
	a5 = *I(p.Add(a, v(u(l0))+116))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 106, 1))))
	if a7 != 0 {
		goto e
	}
	q = C
	e = C
	h = C
	goto r
N:
	if A == 0 {
		goto e
	}
	ae = f
	af = g
	goto P
Q:
	if h == 0 {
		goto R
	}
	aq = *I(p.Add(a, v(u(l0))+936))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 24, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 1828, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 36, 4)))
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 104, 2))))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bA+G<<2)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	if bB == 0 {
		goto S
	}
	*I(p.Add(a, v(u(as))+8)) = 0
S:
	bC = *I(p.Add(a, u(ar)))
	at = bC + i(u(G)>>3)
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	bE = bD & base.I32_rotl(i(-2), G&7)
	*B(p.Add(a, u(at))) = b(bE)
R:
	if e == 0 {
		goto m
	}
	au = *I(p.Add(a, v(u(l0))+936))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 24, 4)))
	Fn28203(m, bF, au)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	goto m
H:
	br = *I(p.Add(a, v(u(l0))+116))
	ap = 1
	s = r + ap
	bs = Fn17279(m, l0+220, bj, br, s, ap)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	if bs == 0 {
		goto T
	}
	bu = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bu)
	goto g
I:
	ai = bk
	goto J
L:
	an = bo
	goto M
T:
	bv = *I(p.Add(a, v(u(l0))+924))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv+s<<3)), 0, 1))))
	if bw != 1 {
		goto U
	}
	bx = *I(p.Add(a, v(u(l0))+244))
	if -1 < bx {
		r = s
		goto s
	}
	by = *I(p.Add(a, v(u(l0))+248))
	if by != 0 {
		r = s
		goto s
	}
U:
	goto Q
D:
	m.G0 = c
	bI = Fn9042(m, i(dh))
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 664, 4)))
	bM = m.T0[bL].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto t
	}
	Fn25232(m, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto t
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(bS)
	Fn9043(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	o = 1
	goto f
t:
	bP = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		{
			m.ExcTag = u(bP)
			m.ExcVals[0] = v(di)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b2 = i(*B(p.Add(a, v(u(c))+152)))
	if b2 != 1 {
		goto V
	}
	b3 = *I(p.Add(a, v(u(c))+128))
	K = b3
W:
	if K == 0 {
		goto X
	}
	L = K
	N = 0
	goto o
V:
	aA = Fn28850(m, c+128)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = 1
	*B(p.Add(a, v(u(c))+152)) = b(b5)
	*I(p.Add(a, v(u(c))+128)) = aA
	b6 = 0
	*B(p.Add(a, v(u(c))+132)) = b(b6)
	K = aA
	goto W
X:
	b7 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(b7)
	goto g
p:
	cY = Fn28887(m, l1, c+128)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Q = aB
	goto n
A:
	aF = ca
	goto B
b:
	aO = aD + -1
	if aO != 0 {
		O = O + 8
		aD = aO
		goto y
	}
	goto p
c:
	cT = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if -1 < cU {
		goto Y
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn9058(m, cV)
	a = m.M
Y:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if -1 < cW {
		goto Z
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	Fn9058(m, cX)
	a = m.M
Z:
	{
		m.ExcTag = u(cT)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto a
j:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1828, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 52, 4)))
	cP = *I(p.Add(a, v(u(l0))+936))
	cQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(cP)), 104, 2))))
	aN = 2
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cO+cQ<<(uint(aN)%32))), 0, 4)))
	Fn28829(m, cR, c+16, aN)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	goto b
aa:
	ct = *I(p.Add(a, v(u(c))+68))
	x = *I(p.Add(a, v(u(c))+60))
	cu = base.B2i32(x < 0)
	if x < 0 {
		goto ab
	}
	aI = x
ac:
	if aI == 0 {
		goto b
	}
	cv = *I(p.Add(a, v(u(c))+64))
	if x < 0 {
		goto ad
	}
	aJ = c + 64
ae:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, d)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	if cy != 6 {
		goto af
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if cA != 0 {
		goto b
	}
	cB = Fn28858(m, d, k+20)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	if e&cB != 0 {
		goto j
	}
	goto b
C:
	cg = *I(p.Add(a, v(u(c))+28))
	t = *I(p.Add(a, v(u(c))+20))
	ch = base.B2i32(t < 0)
	if t < 0 {
		goto ag
	}
	w = t
ah:
	if w == 0 {
		goto b
	}
	if h == 0 {
		goto ai
	}
	ci = 0
	*B(p.Add(a, v(u(c))+15)) = b(ci)
	cj = *I(p.Add(a, v(u(l0))+936))
	ck = Fn28929(m, c+128, cj, c+16, N, c+15)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	if ck == 0 {
		goto aj
	}
	cm = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(cm)
	goto q
ag:
	w = cg
	goto ah
ai:
	co = *I(p.Add(a, v(u(c))+24))
	if t < 0 {
		goto ak
	}
	aH = c + 24
al:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aH+w<<2+-4)), 0, 4)))
	cp = *I(p.Add(a, v(u(c))+60))
	if cp < 0 {
		goto am
	}
	*I(p.Add(a, v(u(c))+60)) = 0
an:
	cq = Fn28904(m, L, c+16, w+-1, c+56, 0, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto c
	}
	if cq == 0 {
		goto aa
	}
	cs = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(cs)
	goto q
aj:
	cn = i(*B(p.Add(a, v(u(c))+15)))
	if e&cn != 0 {
		goto j
	}
	goto b
ak:
	aH = co
	goto al
am:
	*I(p.Add(a, v(u(c))+68)) = 0
	goto an
ab:
	aI = ct
	goto ac
ad:
	aJ = cv
	goto ae
af:
	cD = *I(p.Add(a, u(d)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 8, 4)))
	cF = m.T0[cE].(func(*base.Module, i) i)(m, d)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	if cF != 7 {
		goto b
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if cH != 1 {
		goto b
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	cJ = *I(p.Add(a, v(u(d))+8))
	l = (cI - cJ) >> 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))))
	if cK != 1 {
		goto ao
	}
	if u(n) < u(l) {
		goto ap
	}
	aK = 0
aq:
	aM = aK
ar:
	if u(l) <= u(n) {
		goto b
	}
	cL = Fn28870(m, d, aM)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	if e&cL != 1 {
		goto b
	}
	goto j
ao:
	if u(l) < u(n) {
		goto as
	}
	aL = n
at:
	aM = aL
	goto ar
ap:
	aK = l + (n ^ -1)
	goto aq
as:
	aL = l
	goto at
}
func Fn30986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dr, b, E, Z, aN, aO, aP, aQ, ds, dt, du, dv, F, aR, aS, dw i
	var aT, dx, aU, aV, aW, aX, aY, aZ, dy, dz, dA, ar, dB, l, aa, a0 i
	var ab, a1, a2, a3, a4, a5, dC, a6, a7, dD, a8, dE, a9, G, n, H i
	var ba, dF, dG, dH, bb, dI, dJ, dK, dL, dM, dN, bc, dO, bd, dP, be i
	var bf, dQ, bg, dR, bh, bi, ac, ad, bj, dS, g, dT, dU, dV, dW, dX i
	var dY, dZ, bk, d0, bl, d1, bm, d2, bn, bo, d3, bp, d4, bq, br, ae i
	var af, ag, bs, d5, e, d6, d7, d8, d9, ea, eb, ec, ed, as, ee, o i
	var bt, bu, bv, ah, bw, bx, by, bz, bA, bB, bC, bD, bE, h, q, bF i
	var ef, bG, bH, bI, eg, bJ, ai, at, k, au, aj, av, bK, bL, eh, ei i
	var bM, ej, bN, bO, bP, ek, bQ, bR, bS, bT, bU, bV, el, aw, bW, em i
	var c, en, bX, bY, bZ, b0, eo, b1, b2, ep, eq, er, es, ax, b3, et i
	var eu, r, K, ay, b4, b5, ev, b6, ew, b7, b8, b9, ex, az, ey, aA i
	var aB, ez, ca, cb, eA, L, s, N, cc, eB, d, eC, eD, eE, eF, aC i
	var eG, eH, eI, eJ, C, cd, eK, ce, eL, O, t, P, cf, eM, eN, eO i
	var cg, eP, eQ, eR, eS, eT, eU, ch, eV, ci, cj, eW, ck, eX, Q, w i
	var R, cl, eY, eZ, e0, cm, e1, e2, e3, e4, e5, e6, cn, e7, co, cp i
	var e8, cq, e9, S, x, T, cr, fa, fb, fc, cs, fd, fe, ff, fg, fh i
	var fi, ct, fj, cu, fk, cv, fl, V, y, W, cw, fm, fn, fo, cx, fp i
	var fq, fr, fs, ft, fu, cy, fv, fw, z, ak, cz, al, cA, cB, cC, cD i
	var cE, fx, cF, fy, X, A, Y, cG, fz, fA, fB, cH, fC, fD, fE, fF i
	var fG, fH, cI, cJ, fI, cK, cL, cM, cN, cO, fJ, fK, fL, aD, D, f i
	var fM, cP, am, fN, aE, fO, fP, an, cQ, cR, cS, fQ, cT, cU, cV, cW i
	var fR, cX, cY, fS, cZ, fT, fU, c0, c1, c2, fV, fW, c3, c4, aF, c5 i
	var fX, fY, fZ, f0, f1, f2, f3, f4, c6, f5, f6, f7, f8, f9, c7, ga j
	var gb, gc, aG, aH, aI, gd, ge, gf, gg, c8, gh, gi, gj, gk, aJ, aK j
	var aL, aM, ao, c9, gl, gm, gn, gp, gq, gr, da, gs, gt, gu, gv, gw j
	var gx, gy, gz, db, dc, dd, ap, de, gA, gB, gC, df, dg, dh, aq, di j
	var dj, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR j
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 j
	var g8, g9, ha, hb, hc, hd, he, dk, dl, hf, dm, dn, do, hg, dp, hh j
	var dq, hi j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dC, dO, dP, dT, d0, d1, d2, ep, eI, eK, eL, eV, eW, eX, e7, e8
	_, _, _, _, _, _, _, _ = e9, fj, fk, fl, fv, fx, fy, fI
	dr = m.G0
	b = dr - 720
	m.G0 = b
	E = l4
	Z = l3 + -1
w:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aN != aO {
		goto x
	}
	F = 0
y:
	switch F {
	case 0, 1:
		goto a
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	default:
	}
	if 23 < F {
		goto D
	}
	ao = *J(p.Add(a, u(l0)))
	if E&1 == 0 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 600, 8))) = ao
	c9 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(b))) = c9
	*J(p.Add(a, v(u(b))+8)) = ao
	*J(p.Add(a, v(u(b))+592)) = c9
	as = b + 8
	ee = m.G0
	o = ee - 176
	m.G0 = o
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	bu = *I(p.Add(a, v(u(b))+4))
	if bt == bu {
		goto j
	}
	bv = bt + 168
	ah = *I(p.Add(a, u(as)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bv-bw == 4032 {
		goto F
	}
	by = bw
	bz = bv
	bA = ah
G:
	bB = o + 32
	bC = o + 16
	bD = by
	bE = bu
	h = bz
	q = bA
H:
	if h == bE {
		goto j
	}
	if h != bD {
		bG = h
		bH = q
		goto I
	}
	bF = q + -4
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	bG = ef + 4032
	bH = bF
I:
	bI = bG + -168
	eg = Fn30988(m, l2, h, bI)
	a = m.M
	if eg == 0 {
		goto J
	}
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8))) = gl
	bJ = o + 24
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8))) = gm
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = 10841320
	base.MemoryCopy(m, bB, h+24, i(144))
	at = h
	au = bI
	av = bH
	ai = at
	k = au
	aj = av
K:
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8))) = gn
	bK = 16
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(k+bK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai+bK)), 0, 8))) = gp
	bL = k + 24
	base.MemoryCopy(m, ai+24, bL, i(144))
	eh = *I(p.Add(a, v(u(as))+4))
	if k == eh {
		goto L
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if k == ei {
		goto M
	}
	bN = k
	bO = aj
N:
	bP = bN + -168
	ek = Fn30988(m, l2, o+8, bP)
	a = m.M
	if ek != 0 {
		at = k
		au = bP
		av = bO
		ai = at
		k = au
		aj = av
		goto K
	}
L:
	gq = *J(p.Add(a, u(bC)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = gq
	gr = *J(p.Add(a, u(bJ)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = gr
	base.MemoryCopy(m, bL, bB, i(144))
J:
	bQ = h + 168
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bQ-bR != 4032 {
		bT = bR
		bU = bQ
		bV = q
		goto O
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bT = bS
	bU = bS
	bV = q + 4
O:
	el = *I(p.Add(a, v(u(b))+4))
	bD = bT
	bE = el
	h = bU
	q = bV
	goto H
a:
	m.G0 = b + 720
	return
C:
	gd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 8))) = gd
	bk = b + 632
	ge = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = ge
	d0 = Fn31002(m, bk, 1)
	a = m.M
	bl = b + 624
	gf = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8))) = gf
	d1 = Fn31002(m, bl, 2)
	a = m.M
	bm = b + 616
	gg = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = gg
	d2 = Fn31002(m, bm, 3)
	a = m.M
	bn = *I(p.Add(a, v(u(l1))+4))
	bo = *I(p.Add(a, u(l1)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	if bn != d3 {
		bq = bn
		goto P
	}
	bp = bo + -4
	*I(p.Add(a, u(l1))) = bp
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	bq = d4 + 4032
P:
	*I(p.Add(a, v(u(l1))+4)) = bq + -168
	c8 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+608)) = c8
	gh = *J(p.Add(a, v(u(b))+640))
	*J(p.Add(a, v(u(b))+344)) = gh
	gi = *J(p.Add(a, v(u(b))+632))
	*J(p.Add(a, v(u(b))+336)) = gi
	gj = *J(p.Add(a, v(u(b))+624))
	*J(p.Add(a, v(u(b))+328)) = gj
	gk = *J(p.Add(a, v(u(b))+616))
	*J(p.Add(a, v(u(b))+320)) = gk
	*J(p.Add(a, v(u(b))+312)) = c8
	br = b + 344
	ae = b + 336
	af = b + 328
	ag = b + 320
	bs = b + 312
	d5 = m.G0
	e = d5 - 64
	m.G0 = e
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, v(u(e))+16)) = aM
	*J(p.Add(a, u(e))) = aL
	*J(p.Add(a, v(u(e))+24)) = aJ
	*J(p.Add(a, v(u(e))+8)) = aK
	*J(p.Add(a, v(u(e))+48)) = aM
	*J(p.Add(a, v(u(e))+40)) = aK
	*J(p.Add(a, v(u(e))+32)) = aL
	Fn30992(m, e+24, e+16, e+8, e, l2)
	a = m.M
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	d7 = Fn30988(m, l2, d6, base.I32_wrap_i64(j(v(aL)>>32)))
	a = m.M
	if d7 == 0 {
		goto b
	}
	Fn30989(m, ag, bs)
	a = m.M
	d8 = *I(p.Add(a, v(u(ag))+4))
	d9 = Fn30988(m, l2, d8, base.I32_wrap_i64(j(v(aK)>>32)))
	a = m.M
	if d9 == 0 {
		goto b
	}
	Fn30989(m, af, ag)
	a = m.M
	ea = *I(p.Add(a, v(u(af))+4))
	eb = Fn30988(m, l2, ea, base.I32_wrap_i64(j(v(aM)>>32)))
	a = m.M
	if eb == 0 {
		goto b
	}
	Fn30989(m, ae, af)
	a = m.M
	ec = *I(p.Add(a, v(u(ae))+4))
	ed = Fn30988(m, l2, ec, base.I32_wrap_i64(j(v(aJ)>>32)))
	a = m.M
	if ed == 0 {
		goto b
	}
	Fn30989(m, br, ae)
	a = m.M
b:
	m.G0 = e + 64
	goto a
B:
	f7 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 672, 8))) = f7
	bc = b + 664
	f8 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = f8
	dO = Fn31002(m, bc, 1)
	a = m.M
	bd = b + 656
	f9 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = f9
	dP = Fn31002(m, bd, 2)
	a = m.M
	be = *I(p.Add(a, v(u(l1))+4))
	bf = *I(p.Add(a, u(l1)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	if be != dQ {
		bh = be
		goto Q
	}
	bg = bf + -4
	*I(p.Add(a, u(l1))) = bg
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bh = dR + 4032
Q:
	*I(p.Add(a, v(u(l1))+4)) = bh + -168
	c7 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+648)) = c7
	ga = *J(p.Add(a, v(u(b))+672))
	*J(p.Add(a, v(u(b))+304)) = ga
	gb = *J(p.Add(a, v(u(b))+664))
	*J(p.Add(a, v(u(b))+296)) = gb
	gc = *J(p.Add(a, v(u(b))+656))
	*J(p.Add(a, v(u(b))+288)) = gc
	*J(p.Add(a, v(u(b))+280)) = c7
	bi = b + 304
	ac = b + 296
	ad = b + 288
	bj = b + 280
	dS = m.G0
	g = dS - 48
	m.G0 = g
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, v(u(g))+8)) = aI
	*J(p.Add(a, v(u(g))+16)) = aG
	*J(p.Add(a, u(g))) = aH
	*J(p.Add(a, v(u(g))+32)) = aI
	*J(p.Add(a, v(u(g))+24)) = aH
	dT = Fn30991(m, g+16, g+8, g, l2)
	a = m.M
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	dV = Fn30988(m, l2, dU, base.I32_wrap_i64(j(v(aH)>>32)))
	a = m.M
	if dV == 0 {
		goto i
	}
	Fn30989(m, ad, bj)
	a = m.M
	dW = *I(p.Add(a, v(u(ad))+4))
	dX = Fn30988(m, l2, dW, base.I32_wrap_i64(j(v(aI)>>32)))
	a = m.M
	if dX == 0 {
		goto i
	}
	Fn30989(m, ac, ad)
	a = m.M
	dY = *I(p.Add(a, v(u(ac))+4))
	dZ = Fn30988(m, l2, dY, base.I32_wrap_i64(j(v(aG)>>32)))
	a = m.M
	if dZ == 0 {
		goto i
	}
	Fn30989(m, bi, ac)
	a = m.M
i:
	m.G0 = g + 48
	goto a
A:
	f3 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 696, 8))) = f3
	a5 = b + 688
	f4 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8))) = f4
	dC = Fn31002(m, a5, 1)
	a = m.M
	a6 = *I(p.Add(a, v(u(l1))+4))
	a7 = *I(p.Add(a, u(l1)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if a6 != dD {
		a9 = a6
		goto R
	}
	a8 = a7 + -4
	*I(p.Add(a, u(l1))) = a8
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = dE + 4032
R:
	*I(p.Add(a, v(u(l1))+4)) = a9 + -168
	c6 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+680)) = c6
	f5 = *J(p.Add(a, v(u(b))+696))
	*J(p.Add(a, v(u(b))+272)) = f5
	f6 = *J(p.Add(a, v(u(b))+688))
	*J(p.Add(a, v(u(b))+264)) = f6
	*J(p.Add(a, v(u(b))+256)) = c6
	G = b + 272
	n = b + 264
	H = b + 256
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	dG = Fn30988(m, l2, ba, dF)
	a = m.M
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	bb = Fn30988(m, l2, dH, ba)
	a = m.M
	if dG != 0 {
		goto S
	}
	if bb == 0 {
		goto c
	}
	Fn30989(m, n, H)
	a = m.M
	dI = *I(p.Add(a, v(u(n))+4))
	dJ = *I(p.Add(a, v(u(G))+4))
	dK = Fn30988(m, l2, dI, dJ)
	a = m.M
	if dK == 0 {
		goto c
	}
	Fn30989(m, G, n)
	a = m.M
k:
	goto a
z:
	aR = *I(p.Add(a, v(u(l1))+4))
	aS = *I(p.Add(a, u(l1)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if aR != dw {
		aU = aR
		goto T
	}
	aT = aS + -4
	*I(p.Add(a, u(l1))) = aT
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = dx + 4032
T:
	*I(p.Add(a, v(u(l1))+4)) = aU + -168
	aV = *I(p.Add(a, v(u(l1))+4))
	aW = *I(p.Add(a, v(u(l0))+4))
	aX = 44
	aY = aV + aX
	aZ = aW + aX
	dy = Fn29683(m, aY, aZ)
	a = m.M
	if dy == 0 {
		goto U
	}
	ar = 1
l:
	if ar == 0 {
		goto a
	}
	dB = m.G0
	l = dB - 176
	m.G0 = l
	aa = *I(p.Add(a, v(u(l1))+4))
	a0 = l + 168
	ab = *I(p.Add(a, v(u(l0))+4))
	a1 = ab + 16
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8))) = fX
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 8))) = fY
	a2 = ab + 24
	base.MemoryCopy(m, l+8, a2, i(144))
	a3 = aa + 16
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8)))
	*J(p.Add(a, u(a1))) = fZ
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	*J(p.Add(a, v(u(ab))+8)) = f0
	a4 = aa + 24
	base.MemoryCopy(m, a2, a4, i(144))
	f1 = *J(p.Add(a, u(a0)))
	*J(p.Add(a, u(a3))) = f1
	f2 = *J(p.Add(a, v(u(l))+160))
	*J(p.Add(a, v(u(aa))+8)) = f2
	base.MemoryCopy(m, a4, l+8, i(144))
	m.G0 = l + 176
	goto a
x:
	aP = *I(p.Add(a, u(l1)))
	aQ = *I(p.Add(a, u(l0)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	dt = base.I32_div_s(aN-ds, i(168))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	dv = base.I32_div_s(aO-du, i(-168))
	F = i(u(aP-aQ)>>2)*24 + dt + dv
	goto y
U:
	dz = Fn29684(m, aY, aZ)
	a = m.M
	if dz == 0 {
		ar = 0
		goto l
	}
	dA = Fn31003(m, aV, aW)
	a = m.M
	ar = dA
	goto l
c:
	goto k
S:
	if bb != 0 {
		Fn30989(m, G, H)
		a = m.M
		goto k
	}
	Fn30989(m, G, n)
	a = m.M
	dL = *I(p.Add(a, v(u(H))+4))
	dM = *I(p.Add(a, v(u(n))+4))
	dN = Fn30988(m, l2, dL, dM)
	a = m.M
	if dN == 0 {
		goto c
	}
	Fn30989(m, n, H)
	a = m.M
	goto c
D:
	if Z != -1 {
		goto V
	}
	db = *J(p.Add(a, u(l0)))
	dc = 32
	dd = j(v(db) >> (uint(dc) % 64))
	ap = *J(p.Add(a, u(l1)))
	de = j(v(ap) >> (uint(dc) % 64))
	if dd == de {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 420, 4))) = u(dd)
	*U(p.Add(a, v(u(b))+416)) = u(db)
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 716, 4))) = u(de)
	*U(p.Add(a, v(u(b))+712)) = u(ap)
	*J(p.Add(a, v(u(b))+704)) = ap
	*J(p.Add(a, v(u(b))+32)) = ap
	gA = *J(p.Add(a, v(u(b))+416))
	*J(p.Add(a, v(u(b))+48)) = gA
	gB = *J(p.Add(a, v(u(b))+712))
	*J(p.Add(a, v(u(b))+40)) = gB
	L = b + 568
	s = b + 48
	N = b + 40
	cc = b + 32
	eB = m.G0
	d = eB - 96
	m.G0 = d
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if eC != eD {
		goto W
	}
	gC = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = gC
X:
	m.G0 = d + 96
	goto a
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 584, 8))) = ao
	da = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+16)) = da
	*J(p.Add(a, v(u(b))+24)) = ao
	*J(p.Add(a, v(u(b))+576)) = da
	aw = b + 24
	bW = b + 16
	em = m.G0
	c = em - 192
	m.G0 = c
	en = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	if en == bX {
		goto m
	}
	bY = 1
	Fn30997(m, c+184, aw, bY)
	a = m.M
	Fn30990(m, c+176, aw, bY)
	a = m.M
	bZ = c + 24
	b0 = c + 8
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	b1 = eo
	b2 = bX
Y:
	if b1 == b2 {
		goto m
	}
	gs = *J(p.Add(a, v(u(c))+176))
	*J(p.Add(a, v(u(c))+168)) = gs
	ep = Fn31002(m, c+168, -1)
	a = m.M
	eq = *I(p.Add(a, v(u(c))+180))
	er = *I(p.Add(a, v(u(c))+172))
	es = Fn30988(m, l2, eq, er)
	a = m.M
	if es == 0 {
		goto Z
	}
	ax = *I(p.Add(a, v(u(c))+180))
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 8))) = gt
	c5 = 16
	b3 = c + c5
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(ax+c5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 8))) = gu
	*I(p.Add(a, u(c))) = 10841320
	base.MemoryCopy(m, bZ, ax+24, i(144))
	et = *I(p.Add(a, v(u(c))+172))
	eu = *I(p.Add(a, v(u(c))+168))
	gv = *J(p.Add(a, v(u(c))+176))
	*J(p.Add(a, v(u(c))+168)) = gv
	r = et
	K = eu
aa:
	ay = *I(p.Add(a, v(u(c))+172))
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8))) = gw
	b4 = 16
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(r+b4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay+b4)), 0, 8))) = gx
	b5 = 24
	base.MemoryCopy(m, ay+b5, r+b5, i(144))
	*I(p.Add(a, v(u(c))+172)) = r
	*I(p.Add(a, v(u(c))+168)) = K
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if r != ev {
		b7 = r
		b8 = K
		goto ab
	}
	b6 = K + -4
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b7 = ew + 4032
	b8 = b6
ab:
	b9 = b7 + -168
	ex = Fn30988(m, l2, c, b9)
	a = m.M
	if ex != 0 {
		r = b9
		K = b8
		goto aa
	}
	az = *I(p.Add(a, v(u(c))+172))
	gy = *J(p.Add(a, u(b0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 8))) = gy
	gz = *J(p.Add(a, u(b3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+16)), 0, 8))) = gz
	base.MemoryCopy(m, az+24, bZ, i(144))
Z:
	ey = *I(p.Add(a, v(u(c))+180))
	aA = ey + 168
	*I(p.Add(a, v(u(c))+180)) = aA
	aB = *I(p.Add(a, v(u(c))+176))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if aA-ez != 4032 {
		cb = aA
		goto ac
	}
	*I(p.Add(a, v(u(c))+176)) = aB + 4
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	*I(p.Add(a, v(u(c))+180)) = ca
	cb = ca
ac:
	eA = *I(p.Add(a, v(u(bW))+4))
	b1 = cb
	b2 = eA
	goto Y
j:
	m.G0 = o + 176
	goto a
F:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	by = bx
	bz = bx
	bA = ah + 4
	goto G
M:
	bM = aj + -4
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	bN = ej + 4032
	bO = bM
	goto N
m:
	m.G0 = c + 192
	goto a
V:
	C = i(u(F) >> 1)
	if u(F) < 129 {
		goto ad
	}
	gD = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 8))) = gD
	cd = b + 552
	gE = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 8))) = gE
	eK = Fn31002(m, cd, C)
	a = m.M
	ce = b + 544
	gF = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 8))) = gF
	eL = Fn31004(m, ce, 1)
	a = m.M
	gG = *J(p.Add(a, v(u(b))+560))
	*J(p.Add(a, v(u(b))+224)) = gG
	gH = *J(p.Add(a, v(u(b))+552))
	*J(p.Add(a, v(u(b))+216)) = gH
	gI = *J(p.Add(a, v(u(b))+544))
	*J(p.Add(a, v(u(b))+208)) = gI
	O = b + 224
	t = b + 216
	P = b + 208
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	eN = Fn30988(m, l2, cf, eM)
	a = m.M
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	cg = Fn30988(m, l2, eO, cf)
	a = m.M
	if eN != 0 {
		goto ae
	}
	if cg == 0 {
		goto d
	}
	Fn30989(m, t, P)
	a = m.M
	eP = *I(p.Add(a, v(u(t))+4))
	eQ = *I(p.Add(a, v(u(O))+4))
	eR = Fn30988(m, l2, eP, eQ)
	a = m.M
	if eR == 0 {
		goto d
	}
	Fn30989(m, O, t)
	a = m.M
n:
	ch = b + 536
	gJ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8))) = gJ
	eV = Fn31002(m, ch, 1)
	a = m.M
	ci = b + 528
	cj = C + -1
	gK = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = gK
	eW = Fn31002(m, ci, cj)
	a = m.M
	ck = b + 520
	gL = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8))) = gL
	eX = Fn31004(m, ck, 2)
	a = m.M
	gM = *J(p.Add(a, v(u(b))+536))
	*J(p.Add(a, v(u(b))+200)) = gM
	gN = *J(p.Add(a, v(u(b))+528))
	*J(p.Add(a, v(u(b))+192)) = gN
	gO = *J(p.Add(a, v(u(b))+520))
	*J(p.Add(a, v(u(b))+184)) = gO
	Q = b + 200
	w = b + 192
	R = b + 184
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	eZ = Fn30988(m, l2, cl, eY)
	a = m.M
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	cm = Fn30988(m, l2, e0, cl)
	a = m.M
	if eZ != 0 {
		goto af
	}
	if cm == 0 {
		goto e
	}
	Fn30989(m, w, R)
	a = m.M
	e1 = *I(p.Add(a, v(u(w))+4))
	e2 = *I(p.Add(a, v(u(Q))+4))
	e3 = Fn30988(m, l2, e1, e2)
	a = m.M
	if e3 == 0 {
		goto e
	}
	Fn30989(m, Q, w)
	a = m.M
o:
	cn = b + 512
	gP = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 8))) = gP
	e7 = Fn31002(m, cn, 2)
	a = m.M
	co = b + 504
	cp = C + 1
	gQ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8))) = gQ
	e8 = Fn31002(m, co, cp)
	a = m.M
	cq = b + 496
	gR = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 8))) = gR
	e9 = Fn31004(m, cq, 3)
	a = m.M
	gS = *J(p.Add(a, v(u(b))+512))
	*J(p.Add(a, v(u(b))+176)) = gS
	gT = *J(p.Add(a, v(u(b))+504))
	*J(p.Add(a, v(u(b))+168)) = gT
	gU = *J(p.Add(a, v(u(b))+496))
	*J(p.Add(a, v(u(b))+160)) = gU
	S = b + 176
	x = b + 168
	T = b + 160
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	fb = Fn30988(m, l2, cr, fa)
	a = m.M
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	cs = Fn30988(m, l2, fc, cr)
	a = m.M
	if fb != 0 {
		goto ag
	}
	if cs == 0 {
		goto f
	}
	Fn30989(m, x, T)
	a = m.M
	fd = *I(p.Add(a, v(u(x))+4))
	fe = *I(p.Add(a, v(u(S))+4))
	ff = Fn30988(m, l2, fd, fe)
	a = m.M
	if ff == 0 {
		goto f
	}
	Fn30989(m, S, x)
	a = m.M
p:
	ct = b + 488
	gV = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8))) = gV
	fj = Fn31002(m, ct, cj)
	a = m.M
	cu = b + 480
	gW = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8))) = gW
	fk = Fn31002(m, cu, C)
	a = m.M
	cv = b + 472
	gX = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 8))) = gX
	fl = Fn31002(m, cv, cp)
	a = m.M
	gY = *J(p.Add(a, v(u(b))+488))
	*J(p.Add(a, v(u(b))+152)) = gY
	gZ = *J(p.Add(a, v(u(b))+480))
	*J(p.Add(a, v(u(b))+144)) = gZ
	g0 = *J(p.Add(a, v(u(b))+472))
	*J(p.Add(a, v(u(b))+136)) = g0
	V = b + 152
	y = b + 144
	W = b + 136
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	fn = Fn30988(m, l2, cw, fm)
	a = m.M
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	cx = Fn30988(m, l2, fo, cw)
	a = m.M
	if fn != 0 {
		goto ah
	}
	if cx == 0 {
		goto g
	}
	Fn30989(m, y, W)
	a = m.M
	fp = *I(p.Add(a, v(u(y))+4))
	fq = *I(p.Add(a, v(u(V))+4))
	fr = Fn30988(m, l2, fp, fq)
	a = m.M
	if fr == 0 {
		goto g
	}
	Fn30989(m, V, y)
	a = m.M
q:
	cy = b + 416
	g1 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8))) = g1
	fv = Fn31002(m, cy, C)
	a = m.M
	fw = m.G0
	z = fw - 176
	m.G0 = z
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+416)), 4, 4)))
	cz = z + 168
	al = *I(p.Add(a, v(u(l0))+4))
	cA = al + 16
	g2 = *J(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 8))) = g2
	g3 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 8))) = g3
	cB = al + 24
	base.MemoryCopy(m, z+8, cB, i(144))
	cC = ak + 16
	g4 = *J(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 8)))
	*J(p.Add(a, u(cA))) = g4
	g5 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	*J(p.Add(a, v(u(al))+8)) = g5
	cD = ak + 24
	base.MemoryCopy(m, cB, cD, i(144))
	g6 = *J(p.Add(a, u(cz)))
	*J(p.Add(a, u(cC))) = g6
	g7 = *J(p.Add(a, v(u(z))+160))
	*J(p.Add(a, v(u(ak))+8)) = g7
	base.MemoryCopy(m, cD, z+8, i(144))
	m.G0 = z + 176
ai:
	cI = E & 1
	if cI != 0 {
		goto r
	}
	cJ = b + 416
	he = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 8))) = he
	fI = Fn31004(m, cJ, 1)
	a = m.M
	cK = *I(p.Add(a, v(u(b))+420))
	cL = *I(p.Add(a, v(u(l0))+4))
	cM = 44
	cN = cK + cM
	cO = cL + cM
	fJ = Fn29683(m, cN, cO)
	a = m.M
	if fJ == 0 {
		goto aj
	}
	aD = 1
s:
	if aD != 0 {
		goto r
	}
	dk = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+440)) = dk
	dl = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+120)) = dl
	*J(p.Add(a, v(u(b))+128)) = dk
	*J(p.Add(a, v(u(b))+432)) = dl
	Fn30999(m, b+416, b+128, b+120, l2)
	a = m.M
	hf = *J(p.Add(a, v(u(b))+416))
	*J(p.Add(a, u(l0))) = hf
ak:
	aF = 0
t:
	E = aF
	Z = Z + -1
	goto w
W:
	df = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = df
	dg = *J(p.Add(a, u(N)))
	*J(p.Add(a, v(u(d))+32)) = dg
	*J(p.Add(a, v(u(d))+40)) = df
	*J(p.Add(a, v(u(d))+80)) = dg
	Fn31009(m, d+40, d+32, l2)
	a = m.M
	eE = Fn30985(m, N, s)
	a = m.M
	dh = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = dh
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	aC = base.I32_wrap_i64(j(v(dh) >> 32))
al:
	if aC == eF {
		goto am
	}
	eG = *I(p.Add(a, v(u(s))+4))
	eH = Fn30988(m, l2, aC, eG)
	a = m.M
	if eH == 0 {
		goto an
	}
	Fn30989(m, L, s)
	a = m.M
	aq = *J(p.Add(a, u(s)))
	*J(p.Add(a, v(u(d))+72)) = aq
	*J(p.Add(a, v(u(d))+64)) = aq
	*J(p.Add(a, v(u(d))+24)) = aq
	*J(p.Add(a, v(u(d))+16)) = aq
	Fn31010(m, d+24, l2, eE, d+16)
	a = m.M
an:
	eI = Fn30984(m, L)
	a = m.M
	eJ = *I(p.Add(a, v(u(L))+4))
	aC = eJ
	goto al
am:
	di = *J(p.Add(a, u(s)))
	*J(p.Add(a, v(u(d))+56)) = di
	dj = *J(p.Add(a, u(N)))
	*J(p.Add(a, u(d))) = dj
	*J(p.Add(a, v(u(d))+8)) = di
	*J(p.Add(a, v(u(d))+48)) = dj
	Fn31011(m, d+8, d, l2)
	a = m.M
	goto X
ad:
	cE = b + 464
	g8 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8))) = g8
	fx = Fn31002(m, cE, C)
	a = m.M
	g9 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 456, 8))) = g9
	cF = b + 448
	ha = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 8))) = ha
	fy = Fn31004(m, cF, 1)
	a = m.M
	hb = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 464, 8)))
	*J(p.Add(a, v(u(b))+248)) = hb
	hc = *J(p.Add(a, v(u(b))+456))
	*J(p.Add(a, v(u(b))+240)) = hc
	hd = *J(p.Add(a, v(u(b))+448))
	*J(p.Add(a, v(u(b))+232)) = hd
	X = b + 248
	A = b + 240
	Y = b + 232
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	fA = Fn30988(m, l2, cG, fz)
	a = m.M
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	cH = Fn30988(m, l2, fB, cG)
	a = m.M
	if fA != 0 {
		goto ao
	}
	if cH == 0 {
		goto h
	}
	Fn30989(m, A, Y)
	a = m.M
	fC = *I(p.Add(a, v(u(A))+4))
	fD = *I(p.Add(a, v(u(X))+4))
	fE = Fn30988(m, l2, fC, fD)
	a = m.M
	if fE == 0 {
		goto h
	}
	Fn30989(m, X, A)
	a = m.M
u:
	goto ai
d:
	goto n
ae:
	if cg != 0 {
		Fn30989(m, O, P)
		a = m.M
		goto n
	}
	Fn30989(m, O, t)
	a = m.M
	eS = *I(p.Add(a, v(u(P))+4))
	eT = *I(p.Add(a, v(u(t))+4))
	eU = Fn30988(m, l2, eS, eT)
	a = m.M
	if eU == 0 {
		goto d
	}
	Fn30989(m, t, P)
	a = m.M
	goto d
e:
	goto o
af:
	if cm != 0 {
		Fn30989(m, Q, R)
		a = m.M
		goto o
	}
	Fn30989(m, Q, w)
	a = m.M
	e4 = *I(p.Add(a, v(u(R))+4))
	e5 = *I(p.Add(a, v(u(w))+4))
	e6 = Fn30988(m, l2, e4, e5)
	a = m.M
	if e6 == 0 {
		goto e
	}
	Fn30989(m, w, R)
	a = m.M
	goto e
f:
	goto p
ag:
	if cs != 0 {
		Fn30989(m, S, T)
		a = m.M
		goto p
	}
	Fn30989(m, S, x)
	a = m.M
	fg = *I(p.Add(a, v(u(T))+4))
	fh = *I(p.Add(a, v(u(x))+4))
	fi = Fn30988(m, l2, fg, fh)
	a = m.M
	if fi == 0 {
		goto f
	}
	Fn30989(m, x, T)
	a = m.M
	goto f
g:
	goto q
ah:
	if cx != 0 {
		Fn30989(m, V, W)
		a = m.M
		goto q
	}
	Fn30989(m, V, y)
	a = m.M
	fs = *I(p.Add(a, v(u(W))+4))
	ft = *I(p.Add(a, v(u(y))+4))
	fu = Fn30988(m, l2, fs, ft)
	a = m.M
	if fu == 0 {
		goto g
	}
	Fn30989(m, y, W)
	a = m.M
	goto g
h:
	goto u
ao:
	if cH != 0 {
		Fn30989(m, X, Y)
		a = m.M
		goto u
	}
	Fn30989(m, X, A)
	a = m.M
	fF = *I(p.Add(a, v(u(Y))+4))
	fG = *I(p.Add(a, v(u(A))+4))
	fH = Fn30988(m, l2, fF, fG)
	a = m.M
	if fH == 0 {
		goto h
	}
	Fn30989(m, A, Y)
	a = m.M
	goto h
r:
	dm = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+408)) = dm
	dn = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+104)) = dn
	*J(p.Add(a, v(u(b))+112)) = dm
	*J(p.Add(a, v(u(b))+400)) = dn
	Fn31000(m, b+416, b+112, b+104, l2)
	a = m.M
	D = *I(p.Add(a, v(u(b))+420))
	f = *I(p.Add(a, v(u(b))+416))
	fM = i(*B(p.Add(a, v(u(b))+424)))
	if fM != 1 {
		goto v
	}
	*I(p.Add(a, v(u(b))+388)) = D
	*I(p.Add(a, v(u(b))+384)) = f
	do = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+392)) = do
	*J(p.Add(a, v(u(b))+96)) = do
	hg = *J(p.Add(a, v(u(b))+384))
	*J(p.Add(a, v(u(b))+88)) = hg
	cP = Fn31001(m, b+96, b+88, l2)
	a = m.M
	*I(p.Add(a, v(u(b))+380)) = D
	*I(p.Add(a, v(u(b))+376)) = f
	am = b + 376
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	aE = *I(p.Add(a, u(am)))
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	fP = base.I32_div_s(fN-fO, i(168))
	an = fP + 1
	if an < 1 {
		goto ap
	}
	cQ = 24
	cR = base.I32_div_u_s(an, cQ)
	cS = aE + cR<<2
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	cX = fQ + (an-cR*cQ)*168
	cY = cS
aq:
	*I(p.Add(a, v(u(am))+4)) = cX
	*I(p.Add(a, u(am))) = cY
	dp = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+368)) = dp
	hh = *J(p.Add(a, v(u(b))+376))
	*J(p.Add(a, v(u(b))+80)) = hh
	*J(p.Add(a, v(u(b))+72)) = dp
	fS = Fn31001(m, b+80, b+72, l2)
	a = m.M
	if fS == 0 {
		goto ar
	}
	if cP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = D
	*I(p.Add(a, u(l1))) = f
	aF = E
	goto t
aj:
	fK = Fn29684(m, cN, cO)
	a = m.M
	if fK == 0 {
		aD = 0
		goto s
	}
	fL = Fn31003(m, cK, cL)
	a = m.M
	aD = fL
	goto s
v:
	dq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+360)) = dq
	*J(p.Add(a, v(u(b))+64)) = dq
	*I(p.Add(a, v(u(b))+352)) = f
	*I(p.Add(a, v(u(b))+356)) = D
	hi = *J(p.Add(a, v(u(b))+352))
	*J(p.Add(a, v(u(b))+56)) = hi
	Fn30986(m, b+64, b+56, l2, Z, cI)
	a = m.M
	c2 = D + 168
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c2-fV == 4032 {
		goto as
	}
	c3 = f
	c4 = c2
at:
	*I(p.Add(a, v(u(l0))+4)) = c4
	*I(p.Add(a, u(l0))) = c3
	goto ak
ap:
	cT = 23 - an
	cU = 24
	cV = base.I32_div_u_s(cT, cU)
	cW = aE - cV<<2
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	cX = (cV*cU-cT)*168 + fR + 3864
	cY = cW
	goto aq
ar:
	if cP == 0 {
		goto v
	}
	cZ = D + 168
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cZ-fT == 4032 {
		goto au
	}
	c0 = cZ
	c1 = f
av:
	*I(p.Add(a, v(u(l0))+4)) = c0
	*I(p.Add(a, u(l0))) = c1
	aF = E
	goto t
au:
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c0 = fU
	c1 = f + 4
	goto av
as:
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c3 = f + 4
	c4 = fW
	goto at
}
func Fn33018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dr, b, E, Z, aN, aO, aP, aQ, ds, dt, du, dv, F, aR, aS, dw i
	var aT, dx, aU, aV, aW, aX, aY, aZ, dy, dz, dA, ar, dB, l, aa, a0 i
	var ab, a1, a2, a3, a4, a5, dC, a6, a7, dD, a8, dE, a9, G, n, H i
	var ba, dF, dG, dH, bb, dI, dJ, dK, dL, dM, dN, bc, dO, bd, dP, be i
	var bf, dQ, bg, dR, bh, bi, ac, ad, bj, dS, g, dT, dU, dV, dW, dX i
	var dY, dZ, bk, d0, bl, d1, bm, d2, bn, bo, d3, bp, d4, bq, br, ae i
	var af, ag, bs, d5, e, d6, d7, d8, d9, ea, eb, ec, ed, as, ee, o i
	var bt, bu, bv, ah, bw, bx, by, bz, bA, bB, bC, bD, bE, h, q, bF i
	var ef, bG, bH, bI, eg, bJ, ai, at, k, au, aj, av, bK, bL, eh, ei i
	var bM, ej, bN, bO, bP, ek, bQ, bR, bS, bT, bU, bV, el, aw, bW, em i
	var c, en, bX, bY, bZ, b0, eo, b1, b2, ep, eq, er, es, ax, b3, et i
	var eu, r, K, ay, b4, b5, ev, b6, ew, b7, b8, b9, ex, az, ey, aA i
	var aB, ez, ca, cb, eA, L, s, N, cc, eB, d, eC, eD, eE, eF, aC i
	var eG, eH, eI, eJ, C, cd, eK, ce, eL, O, t, P, cf, eM, eN, eO i
	var cg, eP, eQ, eR, eS, eT, eU, ch, eV, ci, cj, eW, ck, eX, Q, w i
	var R, cl, eY, eZ, e0, cm, e1, e2, e3, e4, e5, e6, cn, e7, co, cp i
	var e8, cq, e9, S, x, T, cr, fa, fb, fc, cs, fd, fe, ff, fg, fh i
	var fi, ct, fj, cu, fk, cv, fl, V, y, W, cw, fm, fn, fo, cx, fp i
	var fq, fr, fs, ft, fu, cy, fv, fw, z, ak, cz, al, cA, cB, cC, cD i
	var cE, fx, cF, fy, X, A, Y, cG, fz, fA, fB, cH, fC, fD, fE, fF i
	var fG, fH, cI, cJ, fI, cK, cL, cM, cN, cO, fJ, fK, fL, aD, D, f i
	var fM, cP, am, fN, aE, fO, fP, an, cQ, cR, cS, fQ, cT, cU, cV, cW i
	var fR, cX, cY, fS, cZ, fT, fU, c0, c1, c2, fV, fW, c3, c4, aF, c5 i
	var fX, fY, fZ, f0, f1, f2, f3, f4, c6, f5, f6, f7, f8, f9, c7, ga j
	var gb, gc, aG, aH, aI, gd, ge, gf, gg, c8, gh, gi, gj, gk, aJ, aK j
	var aL, aM, ao, c9, gl, gm, gn, gp, gq, gr, da, gs, gt, gu, gv, gw j
	var gx, gy, gz, db, dc, dd, ap, de, gA, gB, gC, df, dg, dh, aq, di j
	var dj, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR j
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 j
	var g8, g9, ha, hb, hc, hd, he, dk, dl, hf, dm, dn, do, hg, dp, hh j
	var dq, hi j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dC, dO, dP, dT, d0, d1, d2, ep, eI, eK, eL, eV, eW, eX, e7, e8
	_, _, _, _, _, _, _, _ = e9, fj, fk, fl, fv, fx, fy, fI
	dr = m.G0
	b = dr - 720
	m.G0 = b
	E = l4
	Z = l3 + -1
w:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aN != aO {
		goto x
	}
	F = 0
y:
	switch F {
	case 0, 1:
		goto a
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	default:
	}
	if 23 < F {
		goto D
	}
	ao = *J(p.Add(a, u(l0)))
	if E&1 == 0 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 600, 8))) = ao
	c9 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(b))) = c9
	*J(p.Add(a, v(u(b))+8)) = ao
	*J(p.Add(a, v(u(b))+592)) = c9
	as = b + 8
	ee = m.G0
	o = ee - 176
	m.G0 = o
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	bu = *I(p.Add(a, v(u(b))+4))
	if bt == bu {
		goto j
	}
	bv = bt + 168
	ah = *I(p.Add(a, u(as)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bv-bw == 4032 {
		goto F
	}
	by = bw
	bz = bv
	bA = ah
G:
	bB = o + 32
	bC = o + 16
	bD = by
	bE = bu
	h = bz
	q = bA
H:
	if h == bE {
		goto j
	}
	if h != bD {
		bG = h
		bH = q
		goto I
	}
	bF = q + -4
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	bG = ef + 4032
	bH = bF
I:
	bI = bG + -168
	eg = Fn33020(m, l2, h, bI)
	a = m.M
	if eg == 0 {
		goto J
	}
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8))) = gl
	bJ = o + 24
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8))) = gm
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = 10841392
	base.MemoryCopy(m, bB, h+24, i(144))
	at = h
	au = bI
	av = bH
	ai = at
	k = au
	aj = av
K:
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8))) = gn
	bK = 16
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(k+bK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai+bK)), 0, 8))) = gp
	bL = k + 24
	base.MemoryCopy(m, ai+24, bL, i(144))
	eh = *I(p.Add(a, v(u(as))+4))
	if k == eh {
		goto L
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if k == ei {
		goto M
	}
	bN = k
	bO = aj
N:
	bP = bN + -168
	ek = Fn33020(m, l2, o+8, bP)
	a = m.M
	if ek != 0 {
		at = k
		au = bP
		av = bO
		ai = at
		k = au
		aj = av
		goto K
	}
L:
	gq = *J(p.Add(a, u(bC)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = gq
	gr = *J(p.Add(a, u(bJ)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = gr
	base.MemoryCopy(m, bL, bB, i(144))
J:
	bQ = h + 168
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bQ-bR != 4032 {
		bT = bR
		bU = bQ
		bV = q
		goto O
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bT = bS
	bU = bS
	bV = q + 4
O:
	el = *I(p.Add(a, v(u(b))+4))
	bD = bT
	bE = el
	h = bU
	q = bV
	goto H
a:
	m.G0 = b + 720
	return
C:
	gd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 8))) = gd
	bk = b + 632
	ge = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = ge
	d0 = Fn33034(m, bk, 1)
	a = m.M
	bl = b + 624
	gf = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8))) = gf
	d1 = Fn33034(m, bl, 2)
	a = m.M
	bm = b + 616
	gg = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = gg
	d2 = Fn33034(m, bm, 3)
	a = m.M
	bn = *I(p.Add(a, v(u(l1))+4))
	bo = *I(p.Add(a, u(l1)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	if bn != d3 {
		bq = bn
		goto P
	}
	bp = bo + -4
	*I(p.Add(a, u(l1))) = bp
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	bq = d4 + 4032
P:
	*I(p.Add(a, v(u(l1))+4)) = bq + -168
	c8 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+608)) = c8
	gh = *J(p.Add(a, v(u(b))+640))
	*J(p.Add(a, v(u(b))+344)) = gh
	gi = *J(p.Add(a, v(u(b))+632))
	*J(p.Add(a, v(u(b))+336)) = gi
	gj = *J(p.Add(a, v(u(b))+624))
	*J(p.Add(a, v(u(b))+328)) = gj
	gk = *J(p.Add(a, v(u(b))+616))
	*J(p.Add(a, v(u(b))+320)) = gk
	*J(p.Add(a, v(u(b))+312)) = c8
	br = b + 344
	ae = b + 336
	af = b + 328
	ag = b + 320
	bs = b + 312
	d5 = m.G0
	e = d5 - 64
	m.G0 = e
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, v(u(e))+16)) = aM
	*J(p.Add(a, u(e))) = aL
	*J(p.Add(a, v(u(e))+24)) = aJ
	*J(p.Add(a, v(u(e))+8)) = aK
	*J(p.Add(a, v(u(e))+48)) = aM
	*J(p.Add(a, v(u(e))+40)) = aK
	*J(p.Add(a, v(u(e))+32)) = aL
	Fn33024(m, e+24, e+16, e+8, e, l2)
	a = m.M
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	d7 = Fn33020(m, l2, d6, base.I32_wrap_i64(j(v(aL)>>32)))
	a = m.M
	if d7 == 0 {
		goto b
	}
	Fn33021(m, ag, bs)
	a = m.M
	d8 = *I(p.Add(a, v(u(ag))+4))
	d9 = Fn33020(m, l2, d8, base.I32_wrap_i64(j(v(aK)>>32)))
	a = m.M
	if d9 == 0 {
		goto b
	}
	Fn33021(m, af, ag)
	a = m.M
	ea = *I(p.Add(a, v(u(af))+4))
	eb = Fn33020(m, l2, ea, base.I32_wrap_i64(j(v(aM)>>32)))
	a = m.M
	if eb == 0 {
		goto b
	}
	Fn33021(m, ae, af)
	a = m.M
	ec = *I(p.Add(a, v(u(ae))+4))
	ed = Fn33020(m, l2, ec, base.I32_wrap_i64(j(v(aJ)>>32)))
	a = m.M
	if ed == 0 {
		goto b
	}
	Fn33021(m, br, ae)
	a = m.M
b:
	m.G0 = e + 64
	goto a
B:
	f7 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 672, 8))) = f7
	bc = b + 664
	f8 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = f8
	dO = Fn33034(m, bc, 1)
	a = m.M
	bd = b + 656
	f9 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = f9
	dP = Fn33034(m, bd, 2)
	a = m.M
	be = *I(p.Add(a, v(u(l1))+4))
	bf = *I(p.Add(a, u(l1)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	if be != dQ {
		bh = be
		goto Q
	}
	bg = bf + -4
	*I(p.Add(a, u(l1))) = bg
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bh = dR + 4032
Q:
	*I(p.Add(a, v(u(l1))+4)) = bh + -168
	c7 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+648)) = c7
	ga = *J(p.Add(a, v(u(b))+672))
	*J(p.Add(a, v(u(b))+304)) = ga
	gb = *J(p.Add(a, v(u(b))+664))
	*J(p.Add(a, v(u(b))+296)) = gb
	gc = *J(p.Add(a, v(u(b))+656))
	*J(p.Add(a, v(u(b))+288)) = gc
	*J(p.Add(a, v(u(b))+280)) = c7
	bi = b + 304
	ac = b + 296
	ad = b + 288
	bj = b + 280
	dS = m.G0
	g = dS - 48
	m.G0 = g
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, v(u(g))+8)) = aI
	*J(p.Add(a, v(u(g))+16)) = aG
	*J(p.Add(a, u(g))) = aH
	*J(p.Add(a, v(u(g))+32)) = aI
	*J(p.Add(a, v(u(g))+24)) = aH
	dT = Fn33023(m, g+16, g+8, g, l2)
	a = m.M
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	dV = Fn33020(m, l2, dU, base.I32_wrap_i64(j(v(aH)>>32)))
	a = m.M
	if dV == 0 {
		goto i
	}
	Fn33021(m, ad, bj)
	a = m.M
	dW = *I(p.Add(a, v(u(ad))+4))
	dX = Fn33020(m, l2, dW, base.I32_wrap_i64(j(v(aI)>>32)))
	a = m.M
	if dX == 0 {
		goto i
	}
	Fn33021(m, ac, ad)
	a = m.M
	dY = *I(p.Add(a, v(u(ac))+4))
	dZ = Fn33020(m, l2, dY, base.I32_wrap_i64(j(v(aG)>>32)))
	a = m.M
	if dZ == 0 {
		goto i
	}
	Fn33021(m, bi, ac)
	a = m.M
i:
	m.G0 = g + 48
	goto a
A:
	f3 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 696, 8))) = f3
	a5 = b + 688
	f4 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8))) = f4
	dC = Fn33034(m, a5, 1)
	a = m.M
	a6 = *I(p.Add(a, v(u(l1))+4))
	a7 = *I(p.Add(a, u(l1)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if a6 != dD {
		a9 = a6
		goto R
	}
	a8 = a7 + -4
	*I(p.Add(a, u(l1))) = a8
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = dE + 4032
R:
	*I(p.Add(a, v(u(l1))+4)) = a9 + -168
	c6 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+680)) = c6
	f5 = *J(p.Add(a, v(u(b))+696))
	*J(p.Add(a, v(u(b))+272)) = f5
	f6 = *J(p.Add(a, v(u(b))+688))
	*J(p.Add(a, v(u(b))+264)) = f6
	*J(p.Add(a, v(u(b))+256)) = c6
	G = b + 272
	n = b + 264
	H = b + 256
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	dG = Fn33020(m, l2, ba, dF)
	a = m.M
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	bb = Fn33020(m, l2, dH, ba)
	a = m.M
	if dG != 0 {
		goto S
	}
	if bb == 0 {
		goto c
	}
	Fn33021(m, n, H)
	a = m.M
	dI = *I(p.Add(a, v(u(n))+4))
	dJ = *I(p.Add(a, v(u(G))+4))
	dK = Fn33020(m, l2, dI, dJ)
	a = m.M
	if dK == 0 {
		goto c
	}
	Fn33021(m, G, n)
	a = m.M
k:
	goto a
z:
	aR = *I(p.Add(a, v(u(l1))+4))
	aS = *I(p.Add(a, u(l1)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if aR != dw {
		aU = aR
		goto T
	}
	aT = aS + -4
	*I(p.Add(a, u(l1))) = aT
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = dx + 4032
T:
	*I(p.Add(a, v(u(l1))+4)) = aU + -168
	aV = *I(p.Add(a, v(u(l1))+4))
	aW = *I(p.Add(a, v(u(l0))+4))
	aX = 44
	aY = aV + aX
	aZ = aW + aX
	dy = Fn29683(m, aY, aZ)
	a = m.M
	if dy == 0 {
		goto U
	}
	ar = 1
l:
	if ar == 0 {
		goto a
	}
	dB = m.G0
	l = dB - 176
	m.G0 = l
	aa = *I(p.Add(a, v(u(l1))+4))
	a0 = l + 168
	ab = *I(p.Add(a, v(u(l0))+4))
	a1 = ab + 16
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8))) = fX
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 8))) = fY
	a2 = ab + 24
	base.MemoryCopy(m, l+8, a2, i(144))
	a3 = aa + 16
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8)))
	*J(p.Add(a, u(a1))) = fZ
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	*J(p.Add(a, v(u(ab))+8)) = f0
	a4 = aa + 24
	base.MemoryCopy(m, a2, a4, i(144))
	f1 = *J(p.Add(a, u(a0)))
	*J(p.Add(a, u(a3))) = f1
	f2 = *J(p.Add(a, v(u(l))+160))
	*J(p.Add(a, v(u(aa))+8)) = f2
	base.MemoryCopy(m, a4, l+8, i(144))
	m.G0 = l + 176
	goto a
x:
	aP = *I(p.Add(a, u(l1)))
	aQ = *I(p.Add(a, u(l0)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	dt = base.I32_div_s(aN-ds, i(168))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	dv = base.I32_div_s(aO-du, i(-168))
	F = i(u(aP-aQ)>>2)*24 + dt + dv
	goto y
U:
	dz = Fn29684(m, aY, aZ)
	a = m.M
	if dz == 0 {
		ar = 0
		goto l
	}
	dA = Fn33035(m, aV, aW)
	a = m.M
	ar = dA
	goto l
c:
	goto k
S:
	if bb != 0 {
		Fn33021(m, G, H)
		a = m.M
		goto k
	}
	Fn33021(m, G, n)
	a = m.M
	dL = *I(p.Add(a, v(u(H))+4))
	dM = *I(p.Add(a, v(u(n))+4))
	dN = Fn33020(m, l2, dL, dM)
	a = m.M
	if dN == 0 {
		goto c
	}
	Fn33021(m, n, H)
	a = m.M
	goto c
D:
	if Z != -1 {
		goto V
	}
	db = *J(p.Add(a, u(l0)))
	dc = 32
	dd = j(v(db) >> (uint(dc) % 64))
	ap = *J(p.Add(a, u(l1)))
	de = j(v(ap) >> (uint(dc) % 64))
	if dd == de {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 420, 4))) = u(dd)
	*U(p.Add(a, v(u(b))+416)) = u(db)
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 716, 4))) = u(de)
	*U(p.Add(a, v(u(b))+712)) = u(ap)
	*J(p.Add(a, v(u(b))+704)) = ap
	*J(p.Add(a, v(u(b))+32)) = ap
	gA = *J(p.Add(a, v(u(b))+416))
	*J(p.Add(a, v(u(b))+48)) = gA
	gB = *J(p.Add(a, v(u(b))+712))
	*J(p.Add(a, v(u(b))+40)) = gB
	L = b + 568
	s = b + 48
	N = b + 40
	cc = b + 32
	eB = m.G0
	d = eB - 96
	m.G0 = d
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if eC != eD {
		goto W
	}
	gC = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = gC
X:
	m.G0 = d + 96
	goto a
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 584, 8))) = ao
	da = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+16)) = da
	*J(p.Add(a, v(u(b))+24)) = ao
	*J(p.Add(a, v(u(b))+576)) = da
	aw = b + 24
	bW = b + 16
	em = m.G0
	c = em - 192
	m.G0 = c
	en = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	if en == bX {
		goto m
	}
	bY = 1
	Fn33029(m, c+184, aw, bY)
	a = m.M
	Fn33022(m, c+176, aw, bY)
	a = m.M
	bZ = c + 24
	b0 = c + 8
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	b1 = eo
	b2 = bX
Y:
	if b1 == b2 {
		goto m
	}
	gs = *J(p.Add(a, v(u(c))+176))
	*J(p.Add(a, v(u(c))+168)) = gs
	ep = Fn33034(m, c+168, -1)
	a = m.M
	eq = *I(p.Add(a, v(u(c))+180))
	er = *I(p.Add(a, v(u(c))+172))
	es = Fn33020(m, l2, eq, er)
	a = m.M
	if es == 0 {
		goto Z
	}
	ax = *I(p.Add(a, v(u(c))+180))
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 8))) = gt
	c5 = 16
	b3 = c + c5
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(ax+c5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 8))) = gu
	*I(p.Add(a, u(c))) = 10841392
	base.MemoryCopy(m, bZ, ax+24, i(144))
	et = *I(p.Add(a, v(u(c))+172))
	eu = *I(p.Add(a, v(u(c))+168))
	gv = *J(p.Add(a, v(u(c))+176))
	*J(p.Add(a, v(u(c))+168)) = gv
	r = et
	K = eu
aa:
	ay = *I(p.Add(a, v(u(c))+172))
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8))) = gw
	b4 = 16
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(r+b4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay+b4)), 0, 8))) = gx
	b5 = 24
	base.MemoryCopy(m, ay+b5, r+b5, i(144))
	*I(p.Add(a, v(u(c))+172)) = r
	*I(p.Add(a, v(u(c))+168)) = K
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if r != ev {
		b7 = r
		b8 = K
		goto ab
	}
	b6 = K + -4
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b7 = ew + 4032
	b8 = b6
ab:
	b9 = b7 + -168
	ex = Fn33020(m, l2, c, b9)
	a = m.M
	if ex != 0 {
		r = b9
		K = b8
		goto aa
	}
	az = *I(p.Add(a, v(u(c))+172))
	gy = *J(p.Add(a, u(b0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 8))) = gy
	gz = *J(p.Add(a, u(b3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+16)), 0, 8))) = gz
	base.MemoryCopy(m, az+24, bZ, i(144))
Z:
	ey = *I(p.Add(a, v(u(c))+180))
	aA = ey + 168
	*I(p.Add(a, v(u(c))+180)) = aA
	aB = *I(p.Add(a, v(u(c))+176))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if aA-ez != 4032 {
		cb = aA
		goto ac
	}
	*I(p.Add(a, v(u(c))+176)) = aB + 4
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	*I(p.Add(a, v(u(c))+180)) = ca
	cb = ca
ac:
	eA = *I(p.Add(a, v(u(bW))+4))
	b1 = cb
	b2 = eA
	goto Y
j:
	m.G0 = o + 176
	goto a
F:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	by = bx
	bz = bx
	bA = ah + 4
	goto G
M:
	bM = aj + -4
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	bN = ej + 4032
	bO = bM
	goto N
m:
	m.G0 = c + 192
	goto a
V:
	C = i(u(F) >> 1)
	if u(F) < 129 {
		goto ad
	}
	gD = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 8))) = gD
	cd = b + 552
	gE = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 8))) = gE
	eK = Fn33034(m, cd, C)
	a = m.M
	ce = b + 544
	gF = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 8))) = gF
	eL = Fn33036(m, ce, 1)
	a = m.M
	gG = *J(p.Add(a, v(u(b))+560))
	*J(p.Add(a, v(u(b))+224)) = gG
	gH = *J(p.Add(a, v(u(b))+552))
	*J(p.Add(a, v(u(b))+216)) = gH
	gI = *J(p.Add(a, v(u(b))+544))
	*J(p.Add(a, v(u(b))+208)) = gI
	O = b + 224
	t = b + 216
	P = b + 208
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	eN = Fn33020(m, l2, cf, eM)
	a = m.M
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	cg = Fn33020(m, l2, eO, cf)
	a = m.M
	if eN != 0 {
		goto ae
	}
	if cg == 0 {
		goto d
	}
	Fn33021(m, t, P)
	a = m.M
	eP = *I(p.Add(a, v(u(t))+4))
	eQ = *I(p.Add(a, v(u(O))+4))
	eR = Fn33020(m, l2, eP, eQ)
	a = m.M
	if eR == 0 {
		goto d
	}
	Fn33021(m, O, t)
	a = m.M
n:
	ch = b + 536
	gJ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8))) = gJ
	eV = Fn33034(m, ch, 1)
	a = m.M
	ci = b + 528
	cj = C + -1
	gK = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = gK
	eW = Fn33034(m, ci, cj)
	a = m.M
	ck = b + 520
	gL = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8))) = gL
	eX = Fn33036(m, ck, 2)
	a = m.M
	gM = *J(p.Add(a, v(u(b))+536))
	*J(p.Add(a, v(u(b))+200)) = gM
	gN = *J(p.Add(a, v(u(b))+528))
	*J(p.Add(a, v(u(b))+192)) = gN
	gO = *J(p.Add(a, v(u(b))+520))
	*J(p.Add(a, v(u(b))+184)) = gO
	Q = b + 200
	w = b + 192
	R = b + 184
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	eZ = Fn33020(m, l2, cl, eY)
	a = m.M
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	cm = Fn33020(m, l2, e0, cl)
	a = m.M
	if eZ != 0 {
		goto af
	}
	if cm == 0 {
		goto e
	}
	Fn33021(m, w, R)
	a = m.M
	e1 = *I(p.Add(a, v(u(w))+4))
	e2 = *I(p.Add(a, v(u(Q))+4))
	e3 = Fn33020(m, l2, e1, e2)
	a = m.M
	if e3 == 0 {
		goto e
	}
	Fn33021(m, Q, w)
	a = m.M
o:
	cn = b + 512
	gP = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 8))) = gP
	e7 = Fn33034(m, cn, 2)
	a = m.M
	co = b + 504
	cp = C + 1
	gQ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8))) = gQ
	e8 = Fn33034(m, co, cp)
	a = m.M
	cq = b + 496
	gR = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 8))) = gR
	e9 = Fn33036(m, cq, 3)
	a = m.M
	gS = *J(p.Add(a, v(u(b))+512))
	*J(p.Add(a, v(u(b))+176)) = gS
	gT = *J(p.Add(a, v(u(b))+504))
	*J(p.Add(a, v(u(b))+168)) = gT
	gU = *J(p.Add(a, v(u(b))+496))
	*J(p.Add(a, v(u(b))+160)) = gU
	S = b + 176
	x = b + 168
	T = b + 160
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	fb = Fn33020(m, l2, cr, fa)
	a = m.M
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	cs = Fn33020(m, l2, fc, cr)
	a = m.M
	if fb != 0 {
		goto ag
	}
	if cs == 0 {
		goto f
	}
	Fn33021(m, x, T)
	a = m.M
	fd = *I(p.Add(a, v(u(x))+4))
	fe = *I(p.Add(a, v(u(S))+4))
	ff = Fn33020(m, l2, fd, fe)
	a = m.M
	if ff == 0 {
		goto f
	}
	Fn33021(m, S, x)
	a = m.M
p:
	ct = b + 488
	gV = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8))) = gV
	fj = Fn33034(m, ct, cj)
	a = m.M
	cu = b + 480
	gW = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8))) = gW
	fk = Fn33034(m, cu, C)
	a = m.M
	cv = b + 472
	gX = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 8))) = gX
	fl = Fn33034(m, cv, cp)
	a = m.M
	gY = *J(p.Add(a, v(u(b))+488))
	*J(p.Add(a, v(u(b))+152)) = gY
	gZ = *J(p.Add(a, v(u(b))+480))
	*J(p.Add(a, v(u(b))+144)) = gZ
	g0 = *J(p.Add(a, v(u(b))+472))
	*J(p.Add(a, v(u(b))+136)) = g0
	V = b + 152
	y = b + 144
	W = b + 136
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	fn = Fn33020(m, l2, cw, fm)
	a = m.M
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	cx = Fn33020(m, l2, fo, cw)
	a = m.M
	if fn != 0 {
		goto ah
	}
	if cx == 0 {
		goto g
	}
	Fn33021(m, y, W)
	a = m.M
	fp = *I(p.Add(a, v(u(y))+4))
	fq = *I(p.Add(a, v(u(V))+4))
	fr = Fn33020(m, l2, fp, fq)
	a = m.M
	if fr == 0 {
		goto g
	}
	Fn33021(m, V, y)
	a = m.M
q:
	cy = b + 416
	g1 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8))) = g1
	fv = Fn33034(m, cy, C)
	a = m.M
	fw = m.G0
	z = fw - 176
	m.G0 = z
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+416)), 4, 4)))
	cz = z + 168
	al = *I(p.Add(a, v(u(l0))+4))
	cA = al + 16
	g2 = *J(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 8))) = g2
	g3 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 8))) = g3
	cB = al + 24
	base.MemoryCopy(m, z+8, cB, i(144))
	cC = ak + 16
	g4 = *J(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 8)))
	*J(p.Add(a, u(cA))) = g4
	g5 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	*J(p.Add(a, v(u(al))+8)) = g5
	cD = ak + 24
	base.MemoryCopy(m, cB, cD, i(144))
	g6 = *J(p.Add(a, u(cz)))
	*J(p.Add(a, u(cC))) = g6
	g7 = *J(p.Add(a, v(u(z))+160))
	*J(p.Add(a, v(u(ak))+8)) = g7
	base.MemoryCopy(m, cD, z+8, i(144))
	m.G0 = z + 176
ai:
	cI = E & 1
	if cI != 0 {
		goto r
	}
	cJ = b + 416
	he = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 8))) = he
	fI = Fn33036(m, cJ, 1)
	a = m.M
	cK = *I(p.Add(a, v(u(b))+420))
	cL = *I(p.Add(a, v(u(l0))+4))
	cM = 44
	cN = cK + cM
	cO = cL + cM
	fJ = Fn29683(m, cN, cO)
	a = m.M
	if fJ == 0 {
		goto aj
	}
	aD = 1
s:
	if aD != 0 {
		goto r
	}
	dk = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+440)) = dk
	dl = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+120)) = dl
	*J(p.Add(a, v(u(b))+128)) = dk
	*J(p.Add(a, v(u(b))+432)) = dl
	Fn33031(m, b+416, b+128, b+120, l2)
	a = m.M
	hf = *J(p.Add(a, v(u(b))+416))
	*J(p.Add(a, u(l0))) = hf
ak:
	aF = 0
t:
	E = aF
	Z = Z + -1
	goto w
W:
	df = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = df
	dg = *J(p.Add(a, u(N)))
	*J(p.Add(a, v(u(d))+32)) = dg
	*J(p.Add(a, v(u(d))+40)) = df
	*J(p.Add(a, v(u(d))+80)) = dg
	Fn33041(m, d+40, d+32, l2)
	a = m.M
	eE = Fn33017(m, N, s)
	a = m.M
	dh = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = dh
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	aC = base.I32_wrap_i64(j(v(dh) >> 32))
al:
	if aC == eF {
		goto am
	}
	eG = *I(p.Add(a, v(u(s))+4))
	eH = Fn33020(m, l2, aC, eG)
	a = m.M
	if eH == 0 {
		goto an
	}
	Fn33021(m, L, s)
	a = m.M
	aq = *J(p.Add(a, u(s)))
	*J(p.Add(a, v(u(d))+72)) = aq
	*J(p.Add(a, v(u(d))+64)) = aq
	*J(p.Add(a, v(u(d))+24)) = aq
	*J(p.Add(a, v(u(d))+16)) = aq
	Fn33042(m, d+24, l2, eE, d+16)
	a = m.M
an:
	eI = Fn33016(m, L)
	a = m.M
	eJ = *I(p.Add(a, v(u(L))+4))
	aC = eJ
	goto al
am:
	di = *J(p.Add(a, u(s)))
	*J(p.Add(a, v(u(d))+56)) = di
	dj = *J(p.Add(a, u(N)))
	*J(p.Add(a, u(d))) = dj
	*J(p.Add(a, v(u(d))+8)) = di
	*J(p.Add(a, v(u(d))+48)) = dj
	Fn33043(m, d+8, d, l2)
	a = m.M
	goto X
ad:
	cE = b + 464
	g8 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8))) = g8
	fx = Fn33034(m, cE, C)
	a = m.M
	g9 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 456, 8))) = g9
	cF = b + 448
	ha = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 8))) = ha
	fy = Fn33036(m, cF, 1)
	a = m.M
	hb = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 464, 8)))
	*J(p.Add(a, v(u(b))+248)) = hb
	hc = *J(p.Add(a, v(u(b))+456))
	*J(p.Add(a, v(u(b))+240)) = hc
	hd = *J(p.Add(a, v(u(b))+448))
	*J(p.Add(a, v(u(b))+232)) = hd
	X = b + 248
	A = b + 240
	Y = b + 232
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	fA = Fn33020(m, l2, cG, fz)
	a = m.M
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	cH = Fn33020(m, l2, fB, cG)
	a = m.M
	if fA != 0 {
		goto ao
	}
	if cH == 0 {
		goto h
	}
	Fn33021(m, A, Y)
	a = m.M
	fC = *I(p.Add(a, v(u(A))+4))
	fD = *I(p.Add(a, v(u(X))+4))
	fE = Fn33020(m, l2, fC, fD)
	a = m.M
	if fE == 0 {
		goto h
	}
	Fn33021(m, X, A)
	a = m.M
u:
	goto ai
d:
	goto n
ae:
	if cg != 0 {
		Fn33021(m, O, P)
		a = m.M
		goto n
	}
	Fn33021(m, O, t)
	a = m.M
	eS = *I(p.Add(a, v(u(P))+4))
	eT = *I(p.Add(a, v(u(t))+4))
	eU = Fn33020(m, l2, eS, eT)
	a = m.M
	if eU == 0 {
		goto d
	}
	Fn33021(m, t, P)
	a = m.M
	goto d
e:
	goto o
af:
	if cm != 0 {
		Fn33021(m, Q, R)
		a = m.M
		goto o
	}
	Fn33021(m, Q, w)
	a = m.M
	e4 = *I(p.Add(a, v(u(R))+4))
	e5 = *I(p.Add(a, v(u(w))+4))
	e6 = Fn33020(m, l2, e4, e5)
	a = m.M
	if e6 == 0 {
		goto e
	}
	Fn33021(m, w, R)
	a = m.M
	goto e
f:
	goto p
ag:
	if cs != 0 {
		Fn33021(m, S, T)
		a = m.M
		goto p
	}
	Fn33021(m, S, x)
	a = m.M
	fg = *I(p.Add(a, v(u(T))+4))
	fh = *I(p.Add(a, v(u(x))+4))
	fi = Fn33020(m, l2, fg, fh)
	a = m.M
	if fi == 0 {
		goto f
	}
	Fn33021(m, x, T)
	a = m.M
	goto f
g:
	goto q
ah:
	if cx != 0 {
		Fn33021(m, V, W)
		a = m.M
		goto q
	}
	Fn33021(m, V, y)
	a = m.M
	fs = *I(p.Add(a, v(u(W))+4))
	ft = *I(p.Add(a, v(u(y))+4))
	fu = Fn33020(m, l2, fs, ft)
	a = m.M
	if fu == 0 {
		goto g
	}
	Fn33021(m, y, W)
	a = m.M
	goto g
h:
	goto u
ao:
	if cH != 0 {
		Fn33021(m, X, Y)
		a = m.M
		goto u
	}
	Fn33021(m, X, A)
	a = m.M
	fF = *I(p.Add(a, v(u(Y))+4))
	fG = *I(p.Add(a, v(u(A))+4))
	fH = Fn33020(m, l2, fF, fG)
	a = m.M
	if fH == 0 {
		goto h
	}
	Fn33021(m, A, Y)
	a = m.M
	goto h
r:
	dm = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+408)) = dm
	dn = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+104)) = dn
	*J(p.Add(a, v(u(b))+112)) = dm
	*J(p.Add(a, v(u(b))+400)) = dn
	Fn33032(m, b+416, b+112, b+104, l2)
	a = m.M
	D = *I(p.Add(a, v(u(b))+420))
	f = *I(p.Add(a, v(u(b))+416))
	fM = i(*B(p.Add(a, v(u(b))+424)))
	if fM != 1 {
		goto v
	}
	*I(p.Add(a, v(u(b))+388)) = D
	*I(p.Add(a, v(u(b))+384)) = f
	do = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+392)) = do
	*J(p.Add(a, v(u(b))+96)) = do
	hg = *J(p.Add(a, v(u(b))+384))
	*J(p.Add(a, v(u(b))+88)) = hg
	cP = Fn33033(m, b+96, b+88, l2)
	a = m.M
	*I(p.Add(a, v(u(b))+380)) = D
	*I(p.Add(a, v(u(b))+376)) = f
	am = b + 376
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	aE = *I(p.Add(a, u(am)))
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	fP = base.I32_div_s(fN-fO, i(168))
	an = fP + 1
	if an < 1 {
		goto ap
	}
	cQ = 24
	cR = base.I32_div_u_s(an, cQ)
	cS = aE + cR<<2
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	cX = fQ + (an-cR*cQ)*168
	cY = cS
aq:
	*I(p.Add(a, v(u(am))+4)) = cX
	*I(p.Add(a, u(am))) = cY
	dp = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+368)) = dp
	hh = *J(p.Add(a, v(u(b))+376))
	*J(p.Add(a, v(u(b))+80)) = hh
	*J(p.Add(a, v(u(b))+72)) = dp
	fS = Fn33033(m, b+80, b+72, l2)
	a = m.M
	if fS == 0 {
		goto ar
	}
	if cP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = D
	*I(p.Add(a, u(l1))) = f
	aF = E
	goto t
aj:
	fK = Fn29684(m, cN, cO)
	a = m.M
	if fK == 0 {
		aD = 0
		goto s
	}
	fL = Fn33035(m, cK, cL)
	a = m.M
	aD = fL
	goto s
v:
	dq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+360)) = dq
	*J(p.Add(a, v(u(b))+64)) = dq
	*I(p.Add(a, v(u(b))+352)) = f
	*I(p.Add(a, v(u(b))+356)) = D
	hi = *J(p.Add(a, v(u(b))+352))
	*J(p.Add(a, v(u(b))+56)) = hi
	Fn33018(m, b+64, b+56, l2, Z, cI)
	a = m.M
	c2 = D + 168
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c2-fV == 4032 {
		goto as
	}
	c3 = f
	c4 = c2
at:
	*I(p.Add(a, v(u(l0))+4)) = c4
	*I(p.Add(a, u(l0))) = c3
	goto ak
ap:
	cT = 23 - an
	cU = 24
	cV = base.I32_div_u_s(cT, cU)
	cW = aE - cV<<2
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	cX = (cV*cU-cT)*168 + fR + 3864
	cY = cW
	goto aq
ar:
	if cP == 0 {
		goto v
	}
	cZ = D + 168
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cZ-fT == 4032 {
		goto au
	}
	c0 = cZ
	c1 = f
av:
	*I(p.Add(a, v(u(l0))+4)) = c0
	*I(p.Add(a, u(l0))) = c1
	aF = E
	goto t
au:
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c0 = fU
	c1 = f + 4
	goto av
as:
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c3 = f + 4
	c4 = fW
	goto at
}
func Fn36821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, y, ai, aj, ak, al, z, am, an, ao, ap, A, aq, ar, as i
	var at, B, au, av, aw, ax, C, ay, az, aA, aB, D, aC, aD, aE, aF i
	var E, aG, F, aH, G, aI, aJ, aK, aL, c, aM, aN, aO, aP, h, aQ i
	var aR, aS, aT, aU, aV, aW, H, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var J, a6, K, a7, a8, a9, L, ba, bb, bc, bd, be, bf, bg, N, bh i
	var bi, bj, O, bk, bl, bm, l, bn, bo, bp, bq, br, bs, P, bt, bu i
	var bv, bw, bx, by, bz, bA, Q, o, bB, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, e, bO, bP, bQ, bR, bS, bT, R, bU, bV, bW i
	var bX, bY, bZ, b0, b1, b2, S, b3, T, b4, b5, b6, U, b7, b8, b9 i
	var ca, cb, cc, cd, ce, cf, q, r, cg, ch, ci, s, cj, ck, cl, f i
	var cm, cn, V, co, W, cp, cq, cr, X, cs, Y, ct, cu, Z, cv, cw i
	var cx, cy, cz, cA, cB, cC, cD, t, cE, cF, cG, cH, cI, cJ, d, cK i
	var cL, cM, cN, k, cO, cP, cQ, cR, cS, aa, cT, cU, cV, cW, ab, cX i
	var ac, cY, cZ, c0, c1, c2, c3, c4, ad, c5, c6, c7, n, c8, c9, da i
	var db, dc, dd, de, df, dg, dh, di, ae, dj, dk, dl, dm, dn, do, dp i
	var dq, dr, ds, dt, w, du, dv, dw, dx, dy, dz, x, af, dA, dB, dC i
	var ag, dD, dE, dF, g i
	var dG, dH, dI, dJ, dK, dL, dM, dN j
	ah = m.G0
	b = ah - 80
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 2 {
		goto f
	}
	z = *I(p.Add(a, u(l2)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 3 {
		goto f
	}
	A = *I(p.Add(a, u(l2)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 4 {
		goto f
	}
	B = *I(p.Add(a, u(l2)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, B)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 5 {
		goto f
	}
	C = *I(p.Add(a, u(l2)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, C)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 7 {
		goto f
	}
	D = *I(p.Add(a, u(l2)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, D)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 899342
	E = aE + -1
	if 6 < u(E) {
		F = 842672
		goto r
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(E<<2)), 10844992, 4)))
	F = aG
r:
	*I(p.Add(a, v(u(b))+64)) = F
	Fn52178(m, 4032, 0, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = 1
e:
	m.G0 = b + 80
	return g
f:
	G = *I(p.Add(a, u(l2)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	switch aK + -2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		g = 1
		goto e
	case 5:
		goto w
	}
a:
	return 0
k:
	dD = *I(p.Add(a, u(c)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 4, 4)))
	m.T0[dE].(func(*base.Module, i))(m, c)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	g = ag
	goto e
l:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 4, 4)))
	m.T0[dB].(func(*base.Module, i))(m, x)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ag = af
	goto k
u:
	d = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 16, 4)))
	cM = m.T0[cL].(func(*base.Module, i) i)(m, d)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto h
	}
	k = Fn34723(m, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto h
	}
	cP = *I(p.Add(a, u(d)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 44, 4)))
	cR = m.T0[cQ].(func(*base.Module, i) i)(m, d)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	aa = base.B2i32(u(cR) < 2)
	if aa == 0 {
		goto m
	}
	cT = *I(p.Add(a, u(d)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 12, 4)))
	cV = m.T0[cU].(func(*base.Module, i) i)(m, d)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 899342
	ab = cV + -1
	if 6 < u(ab) {
		ac = 842672
		goto x
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 10844992, 4)))
	ac = cX
x:
	*I(p.Add(a, v(u(b))+16)) = ac
	Fn52178(m, 4032, 0, b+16)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto c
	}
	w = k
y:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 4, 4)))
	m.T0[dv].(func(*base.Module, i))(m, w)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
z:
	dx = *I(p.Add(a, u(d)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 4, 4)))
	m.T0[dy].(func(*base.Module, i))(m, d)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g = aa
	goto e
v:
	f = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 44, 4)))
	V = m.T0[cn].(func(*base.Module, i) i)(m, f)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto g
	}
	W = *I(p.Add(a, u(f)))
	if V == 1 {
		goto A
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, f)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 899342
	X = cq + -1
	if 6 < u(X) {
		Y = 842672
		goto B
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(X<<2)), 10844992, 4)))
	Y = cs
B:
	*I(p.Add(a, v(u(b))+32)) = Y
	Fn52178(m, 4032, 0, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto g
	}
n:
	cH = *I(p.Add(a, u(f)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 4, 4)))
	m.T0[cI].(func(*base.Module, i))(m, f)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	g = base.B2i32(V != 1)
	goto e
w:
	e = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 44, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	if bQ != 1 {
		goto C
	}
	bS = *I(p.Add(a, u(e)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 56, 4)))
	R = m.T0[bT].(func(*base.Module, i) i)(m, e)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto d
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 12, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, R)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto d
	}
	if bX == 2 {
		goto D
	}
C:
	bZ = *I(p.Add(a, u(e)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 12, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 899342
	S = b1 + -1
	if 6 < u(S) {
		T = 842672
		goto E
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10844992, 4)))
	T = b3
E:
	*I(p.Add(a, v(u(b))+48)) = T
	Fn52178(m, 4032, 0, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto d
	}
	s = 1
o:
	cj = *I(p.Add(a, u(e)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 4, 4)))
	m.T0[ck].(func(*base.Module, i))(m, e)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	g = s
	goto e
s:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bN = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l3))) = bN
	*I(p.Add(a, u(l2))) = bM
	g = 0
	goto e
t:
	c = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto i
	}
	h = Fn34723(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto i
	}
	aR = *I(p.Add(a, u(c)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT != 1 {
		goto F
	}
	aV = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 44, 4)))
	H = m.T0[aW].(func(*base.Module, i) i)(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 40, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, H)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 == 0 {
		goto p
	}
F:
	a2 = *I(p.Add(a, u(c)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 12, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 899342
	J = a4 + -1
	if 6 < u(J) {
		K = 842672
		goto G
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(J<<2)), 10844992, 4)))
	K = a6
G:
	*I(p.Add(a, u(b))) = K
	Fn52178(m, 4032, 0, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	x = h
	af = 1
	goto l
i:
	bI = i(m.ExcTag)
	dI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 4, 4)))
	m.T0[bK].(func(*base.Module, i))(m, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(dI)
		m.ExcPending = 1
	}
	goto a
b:
	bE = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	m.T0[bG].(func(*base.Module, i))(m, h)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
	goto i
p:
	a8 = *I(p.Add(a, u(c)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 44, 4)))
	L = m.T0[a9].(func(*base.Module, i) i)(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 40, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, L)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd != 0 {
		goto H
	}
	bf = *I(p.Add(a, u(c)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 44, 4)))
	N = m.T0[bg].(func(*base.Module, i) i)(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 60, 4)))
	O = m.T0[bj].(func(*base.Module, i) i)(m, N)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	l = m.T0[bm].(func(*base.Module, i) i)(m, O)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 28, 4)))
	m.T0[bp].(func(*base.Module, i, i))(m, h, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto j
	}
	br = *I(p.Add(a, u(c)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 44, 4)))
	P = m.T0[bs].(func(*base.Module, i) i)(m, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto j
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 36, 4)))
	m.T0[bv].(func(*base.Module, i))(m, P)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto j
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	m.T0[bC].(func(*base.Module, i))(m, l)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto p
H:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = h
	o = 0
	if Q == o {
		ag = o
		goto k
	}
	x = Q
	af = o
	goto l
j:
	bx = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	m.T0[bz].(func(*base.Module, i))(m, l)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
	goto b
I:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = ca
	r = 0
	if q == r {
		s = r
		goto o
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	m.T0[ch].(func(*base.Module, i))(m, q)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	s = r
	goto o
d:
	cc = i(m.ExcTag)
	dJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 4, 4)))
	m.T0[ce].(func(*base.Module, i))(m, e)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(dJ)
		m.ExcPending = 1
	}
	goto a
D:
	b5 = *I(p.Add(a, u(e)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 56, 4)))
	U = m.T0[b6].(func(*base.Module, i) i)(m, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 4)))
	ca = m.T0[b9].(func(*base.Module, i) i)(m, U)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto d
	}
	goto I
J:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = cy
	if t == 0 {
		goto n
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 4, 4)))
	m.T0[cF].(func(*base.Module, i))(m, t)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto n
g:
	cA = i(m.ExcTag)
	dK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 4, 4)))
	m.T0[cC].(func(*base.Module, i))(m, f)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(dK)
		m.ExcPending = 1
	}
	goto a
A:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 56, 4)))
	Z = m.T0[cu].(func(*base.Module, i) i)(m, f)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto g
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, Z)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto g
	}
	goto J
h:
	dq = i(m.ExcTag)
	dN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 4, 4)))
	m.T0[ds].(func(*base.Module, i))(m, d)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	{
		m.ExcTag = u(dq)
		m.ExcVals[0] = v(dN)
		m.ExcPending = 1
	}
	goto a
c:
	dm = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 4, 4)))
	m.T0[do].(func(*base.Module, i))(m, k)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	{
		m.ExcTag = u(dm)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto h
m:
	cZ = *I(p.Add(a, u(d)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 40, 4)))
	c1 = m.T0[c0].(func(*base.Module, i) i)(m, d)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto c
	}
	if c1 != 0 {
		goto K
	}
	c3 = *I(p.Add(a, u(d)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 56, 4)))
	ad = m.T0[c4].(func(*base.Module, i) i)(m, d)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 8, 4)))
	n = m.T0[c7].(func(*base.Module, i) i)(m, ad)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 28, 4)))
	m.T0[da].(func(*base.Module, i, i))(m, k, n)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto q
	}
	dc = *I(p.Add(a, u(d)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 36, 4)))
	m.T0[dd].(func(*base.Module, i))(m, d)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto q
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 4, 4)))
	m.T0[dk].(func(*base.Module, i))(m, n)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto m
K:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = k
	if ae == 0 {
		goto z
	}
	w = ae
	goto y
q:
	df = i(m.ExcTag)
	dL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 4, 4)))
	m.T0[dh].(func(*base.Module, i))(m, n)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(dL)
		m.ExcPending = 1
	}
	goto c
	goto a
}
func Fn37926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gh, c, b, e, ad, a9, ba, A, ao, bP, bQ, gi, gj, bR, bS, gk i
	var gl, bT, bU, gm, bV, bW, gn, bX, gp, ap, bY, bZ, b0, N, O, bb i
	var gq, B, gr, gs, gt, b1, P, Q, R, bc, gu, w, gv, gw, gx, gy i
	var C, bd, ae, b2, b3, gz, gA, b4, b5, gB, gC, b6, b7, gD, b8, b9 i
	var gE, ca, gF, aq, cb, ar, cc, cd, ce, cf, af, cg, ch, gG, gH, ci i
	var cj, gI, gJ, ck, cl, gK, cm, cn, gL, co, gM, as, cp, cq, D, be i
	var ag, cr, cs, gN, gO, ct, cu, gP, gQ, cv, cw, gR, cx, cy, gS, cz i
	var gT, at, cA, x, cB, cC, cD, cE, gU, gV, cF, cG, gW, gX, cH, cI i
	var gY, cJ, cK, gZ, cL, g0, au, cM, bf, Y, cN, ah, bg, bh, cO, cP i
	var cQ, cR, Z, av, cS, bi, cT, cU, g1, g2, cV, cW, g3, g4, cX, cY i
	var g5, cZ, c0, g6, c1, g7, ai, c2, c3, k, bj, aw, c4, c5, g8, c6 i
	var aj, c7, c8, c9, g9, ha, da, db, dc, hb, hc, dd, de, hd, df, dg i
	var he, dh, hf, ax, di, dj, bk, bl, bm, ay, bn, dk, dl, ak, dm, dn i
	var do, hg, hh, dp, dq, hi, hj, dr, ds, hk, dt, du, hl, dv, hm, az i
	var dw, hn, dx, al, dy, dz, dA, dB, bo, aA, dC, dD, dE, dF, dG, bp i
	var dH, ho, dI, bq, aB, br, bs, bt, dJ, dK, bu, aC, dL, dM, dN, dO i
	var dP, bv, dQ, hp, dR, l, E, hq, n, hr, dS, hs, ht, j, d, hu i
	var o, hv, dT, hw, hx, dU, F, g, G, hy, q, hz, dV, hA, hB, H i
	var dW, h, J, hC, r, hD, dX, hE, hF, hG, s, hH, dY, hI, hJ, dZ i
	var d0, hK, t, hL, d1, hM, hN, aD, d2, d3, d4, d5, hO, hP, d6, d7 i
	var hQ, hR, d8, d9, hS, ea, eb, hT, ec, hU, aE, ed, ee, hV, hW, ef i
	var eg, hX, hY, eh, ei, hZ, ej, ek, h0, el, h1, aF, y, em, en, eo i
	var h2, h3, ep, eq, er, h4, h5, es, et, h6, eu, ev, h7, ew, h8, aG i
	var aH, aI, ex, ey, h9, ia, ez, eA, ib, ic, eB, eC, id, eD, eE, ie i
	var eF, ig, aJ, aK, aL, aM, eG, eH, ih, ii, eI, eJ, ij, ik, eK, eL i
	var il, eM, eN, im, eO, in, aN, eP, S, am, eQ, eR, aO, aP, eS, eT i
	var io, ip, eU, eV, iq, ir, eW, eX, is, eY, eZ, it, e0, iu, aQ, aR i
	var aS, e1, e2, iv, iw, e3, e4, ix, iy, e5, e6, iz, e7, e8, iA, e9 i
	var iB, aT, bw, fa, bx, T, fb, fc, fd, iC, iD, fe, ff, fg, iE, iF i
	var fh, fi, iG, fj, fk, iH, fl, iI, aU, aa, aV, fm, fn, iJ, iK, fo i
	var fp, iL, iM, fq, fr, iN, fs, ft, iO, fu, iP, aW, aX, aY, fv, fw i
	var iQ, iR, fx, fy, iS, iT, fz, fA, iU, fB, fC, iV, fD, iW, aZ, a0 i
	var f, an, fE, fF, a1, a2, fG, fH, iX, iY, fI, fJ, iZ, i0, fK, fL i
	var i1, fM, fN, i2, fO, i3, a3, a4, a5, fP, fQ, i4, i5, fR, fS, i6 i
	var i7, fT, fU, i8, fV, fW, i9, fX, ja, a6, K, jb, fY, U, ab, jc i
	var by, jd, fZ, f0, f1, bz, V, bA, bB, bC, bD, bE, je, a7, bF, f2 i
	var jf, f3, f4, f5, f6, z, jg, f7, W, ac, jh, bG, ji, f8, f9, ga i
	var bH, X, bI, bJ, bK, bL, bM, jj, a8, bN, gb, jk, gc, gd, ge, gf i
	var L, gg, bO i
	gh = m.G0
	c = gh - 320
	m.G0 = c
	b = l0
	e = l1
	ad = l2
	a9 = l3
k:
	ba = e - b
	A = base.I32_div_s(ba, i(160))
	switch A {
	case 0, 1:
		goto a
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	default:
	}
	if 3839 < ba {
		goto ao
	}
	if a9&1 == 0 {
		goto ap
	}
	if b == e {
		goto a
	}
	C = b
	bd = 0
aq:
	ae = C + 160
	if ae == e {
		goto a
	}
	b2 = C + 260
	b3 = C + 100
	gz = Fn29683(m, b2, b3)
	a = m.M
	if gz == 0 {
		goto ar
	}
	aq = 1
l:
	if aq == 0 {
		goto as
	}
	cb = 160
	base.MemoryCopy(m, c+cb, ae, cb)
	ar = bd
at:
	cc = b + ar
	cd = 160
	base.MemoryCopy(m, cc+cd, cc, cd)
	if ar != 0 {
		goto au
	}
	cp = b
av:
	cq = 160
	base.MemoryCopy(m, cp, c+cq, cq)
as:
	C = ae
	bd = bd + 160
	goto aq
I:
	b = gg
	ad = aD
	a9 = 0
	goto k
a:
	m.G0 = c + 320
	return
aw:
	j = e + -160
	d = b + i(u(A)>>1)*160
	if u(ba) < 20481 {
		goto ax
	}
	hu = m.G0
	o = hu - 160
	m.G0 = o
	hv = Fn38839(m, d, b)
	a = m.M
	dT = Fn38839(m, j, d)
	a = m.M
	if hv != 0 {
		goto ay
	}
	if dT == 0 {
		goto d
	}
	base.MemoryCopy(m, o, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, o, i(160))
	hw = Fn38839(m, d, b)
	a = m.M
	if hw == 0 {
		goto d
	}
	base.MemoryCopy(m, o, b, i(160))
	base.MemoryCopy(m, b, d, i(160))
	base.MemoryCopy(m, d, o, i(160))
d:
	m.G0 = o + 160
	dU = 160
	F = b + dU
	g = d + -160
	G = e + -320
	hy = m.G0
	q = hy - dU
	m.G0 = q
	hz = Fn38839(m, g, F)
	a = m.M
	dV = Fn38839(m, G, g)
	a = m.M
	if hz != 0 {
		goto az
	}
	if dV == 0 {
		goto e
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, G, i(160))
	base.MemoryCopy(m, G, q, i(160))
	hA = Fn38839(m, g, F)
	a = m.M
	if hA == 0 {
		goto e
	}
	base.MemoryCopy(m, q, F, i(160))
	base.MemoryCopy(m, F, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
e:
	m.G0 = q + 160
	H = b + 320
	dW = 160
	h = d + dW
	J = e + -480
	hC = m.G0
	r = hC - dW
	m.G0 = r
	hD = Fn38839(m, h, H)
	a = m.M
	dX = Fn38839(m, J, h)
	a = m.M
	if hD != 0 {
		goto aA
	}
	if dX == 0 {
		goto f
	}
	base.MemoryCopy(m, r, h, i(160))
	base.MemoryCopy(m, h, J, i(160))
	base.MemoryCopy(m, J, r, i(160))
	hE = Fn38839(m, h, H)
	a = m.M
	if hE == 0 {
		goto f
	}
	base.MemoryCopy(m, r, H, i(160))
	base.MemoryCopy(m, H, h, i(160))
	base.MemoryCopy(m, h, r, i(160))
f:
	m.G0 = r + 160
	hG = m.G0
	s = hG - 160
	m.G0 = s
	hH = Fn38839(m, d, g)
	a = m.M
	dY = Fn38839(m, h, d)
	a = m.M
	if hH != 0 {
		goto aB
	}
	if dY == 0 {
		goto g
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, h, i(160))
	base.MemoryCopy(m, h, s, i(160))
	hI = Fn38839(m, d, g)
	a = m.M
	if hI == 0 {
		goto g
	}
	base.MemoryCopy(m, s, g, i(160))
	base.MemoryCopy(m, g, d, i(160))
	base.MemoryCopy(m, d, s, i(160))
g:
	m.G0 = s + 160
	dZ = 160
	base.MemoryCopy(m, c+dZ, b, dZ)
	base.MemoryCopy(m, b, d, i(160))
	d0 = 160
	base.MemoryCopy(m, d, c+d0, d0)
aC:
	aD = ad + -1
	d2 = a9 & 1
	if d2 != 0 {
		goto J
	}
	d3 = b + -160
	d4 = b + -60
	d5 = b + 100
	hO = Fn29683(m, d4, d5)
	a = m.M
	if hO == 0 {
		goto aD
	}
	aE = 1
m:
	if aE != 0 {
		goto J
	}
	base.MemoryCopy(m, c, b, i(160))
	ed = c + 100
	ee = e + -60
	hV = Fn29683(m, ed, ee)
	a = m.M
	if hV == 0 {
		goto aE
	}
	aF = 1
n:
	if aF != 0 {
		goto aF
	}
	y = b + 160
aG:
	if u(e) <= u(y) {
		aK = y
		goto K
	}
	em = 100
	en = c + em
	eo = y + em
	h2 = Fn29683(m, en, eo)
	a = m.M
	if h2 == 0 {
		goto aH
	}
	aG = 1
o:
	if aG == 0 {
		y = y + 160
		goto aG
	}
	aK = y
K:
	if u(e) <= u(aK) {
		eP = e
		goto aI
	}
	aL = e
aJ:
	aM = aL + -160
	eG = c + 100
	eH = aL + -60
	ih = Fn29683(m, eG, eH)
	a = m.M
	if ih == 0 {
		goto aK
	}
	aN = 1
p:
	if aN != 0 {
		aL = aM
		goto aJ
	}
	eP = aM
aI:
	S = aK
	am = eP
aL:
	if u(am) <= u(S) {
		goto aM
	}
	eQ = 160
	base.MemoryCopy(m, c+eQ, S, eQ)
	base.MemoryCopy(m, S, am, i(160))
	eR = 160
	base.MemoryCopy(m, am, c+eR, eR)
	aO = S
aN:
	aP = aO + 160
	eS = c + 100
	eT = aO + 260
	io = Fn29683(m, eS, eT)
	a = m.M
	if io == 0 {
		goto aO
	}
	aQ = 1
q:
	if aQ == 0 {
		aO = aP
		goto aN
	}
	aR = am
aP:
	aS = aR + -160
	e1 = c + 100
	e2 = aR + -60
	iv = Fn29683(m, e1, e2)
	a = m.M
	if iv == 0 {
		goto aQ
	}
	aT = 1
r:
	if aT != 0 {
		aR = aS
		goto aP
	}
	S = aP
	am = aS
	goto aL
al:
	dR = 160
	l = b + dR
	E = e + -160
	hq = m.G0
	n = hq - dR
	m.G0 = n
	hr = Fn38839(m, l, b)
	a = m.M
	dS = Fn38839(m, E, l)
	a = m.M
	if hr != 0 {
		goto aR
	}
	if dS == 0 {
		goto h
	}
	base.MemoryCopy(m, n, l, i(160))
	base.MemoryCopy(m, l, E, i(160))
	base.MemoryCopy(m, E, n, i(160))
	hs = Fn38839(m, l, b)
	a = m.M
	if hs == 0 {
		goto h
	}
	base.MemoryCopy(m, n, b, i(160))
	base.MemoryCopy(m, b, l, i(160))
	base.MemoryCopy(m, l, n, i(160))
h:
	m.G0 = n + 160
	goto a
an:
	b1 = 160
	P = b + b1
	Q = b + 320
	R = b + 480
	bc = e + -160
	gu = m.G0
	w = gu - b1
	m.G0 = w
	Fn38840(m, b, P, Q, R)
	a = m.M
	gv = Fn38839(m, bc, R)
	a = m.M
	if gv == 0 {
		goto j
	}
	base.MemoryCopy(m, w, R, i(160))
	base.MemoryCopy(m, R, bc, i(160))
	base.MemoryCopy(m, bc, w, i(160))
	gw = Fn38839(m, R, Q)
	a = m.M
	if gw == 0 {
		goto j
	}
	base.MemoryCopy(m, w, Q, i(160))
	base.MemoryCopy(m, Q, R, i(160))
	base.MemoryCopy(m, R, w, i(160))
	gx = Fn38839(m, Q, P)
	a = m.M
	if gx == 0 {
		goto j
	}
	base.MemoryCopy(m, w, P, i(160))
	base.MemoryCopy(m, P, Q, i(160))
	base.MemoryCopy(m, Q, w, i(160))
	gy = Fn38839(m, P, b)
	a = m.M
	if gy == 0 {
		goto j
	}
	base.MemoryCopy(m, w, b, i(160))
	base.MemoryCopy(m, b, P, i(160))
	base.MemoryCopy(m, P, w, i(160))
j:
	m.G0 = w + 160
	goto a
am:
	b0 = 160
	N = b + b0
	O = b + 320
	bb = e + -160
	gq = m.G0
	B = gq - b0
	m.G0 = B
	Fn38843(m, b, N, O)
	a = m.M
	gr = Fn38839(m, bb, O)
	a = m.M
	if gr == 0 {
		goto s
	}
	base.MemoryCopy(m, B, O, i(160))
	base.MemoryCopy(m, O, bb, i(160))
	base.MemoryCopy(m, bb, B, i(160))
	gs = Fn38839(m, O, N)
	a = m.M
	if gs == 0 {
		goto s
	}
	base.MemoryCopy(m, B, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, B, i(160))
	gt = Fn38839(m, N, b)
	a = m.M
	if gt == 0 {
		goto s
	}
	base.MemoryCopy(m, B, b, i(160))
	base.MemoryCopy(m, b, N, i(160))
	base.MemoryCopy(m, N, B, i(160))
s:
	m.G0 = B + 160
	goto a
ak:
	ao = e + -160
	bP = e + -60
	bQ = b + 100
	gi = Fn29683(m, bP, bQ)
	a = m.M
	if gi == 0 {
		goto aS
	}
	ap = 1
t:
	if ap == 0 {
		goto a
	}
	bY = 160
	base.MemoryCopy(m, c+bY, b, bY)
	base.MemoryCopy(m, b, ao, i(160))
	bZ = 160
	base.MemoryCopy(m, ao, c+bZ, bZ)
	goto a
aS:
	gj = Fn29684(m, bP, bQ)
	a = m.M
	if gj == 0 {
		ap = 0
		goto t
	}
	bR = e + -40
	bS = b + 120
	gk = Fn29687(m, bR, bS)
	a = m.M
	if gk == 0 {
		goto L
	}
	gl = Fn29651(m, ao, b)
	a = m.M
	if gl == 0 {
		goto L
	}
	bT = -1
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 96, 4)))
	if 5 < u(bU) {
		bV = bT
		goto aT
	}
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(bU<<2)), 10889172, 4)))
	bV = gm
aT:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if 5 < u(bW) {
		bX = bT
		goto aU
	}
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(bW<<2)), 10889172, 4)))
	bX = gn
aU:
	ap = base.B2i32(bV < bX)
	goto t
L:
	gp = Fn29606(m, bR, bS)
	a = m.M
	ap = gp
	goto t
ao:
	if ad != 0 {
		goto aw
	}
	if b == e {
		goto a
	}
	cM = i(u(A+-2) >> 1)
	bf = cM
	Y = b + cM*160
aV:
	if -1 < bf {
		goto aW
	}
	cN = e
	ah = A
aX:
	if ah < 2 {
		goto a
	}
	base.MemoryCopy(m, c, b, i(160))
	bg = 0
	bh = b
aY:
	cO = 1
	cP = bg << (uint(cO) % 32)
	cQ = cP | cO
	cR = 160
	Z = bh + bg*cR
	av = Z + cR
	cS = cP + 2
	if cS < ah {
		goto aZ
	}
	k = av
	bj = cQ
a0:
	base.MemoryCopy(m, bh, k, i(160))
	if bj <= i(u(ah+-2)>>1) {
		bg = bj
		bh = k
		goto aY
	}
	aw = cN + -160
	if k != aw {
		goto a1
	}
	base.MemoryCopy(m, k, c, i(160))
u:
	cN = aw
	ah = ah + -1
	goto aX
ap:
	if b == e {
		goto a
	}
	D = b
	be = b + -160
a2:
	ag = D + 160
	if ag == e {
		goto a
	}
	cr = D + 260
	cs = D + 100
	gN = Fn29683(m, cr, cs)
	a = m.M
	if gN == 0 {
		goto a3
	}
	at = 1
v:
	if at == 0 {
		goto a4
	}
	cA = 160
	base.MemoryCopy(m, c+cA, ag, cA)
	x = be
a5:
	cB = 160
	base.MemoryCopy(m, x+320, x+cB, cB)
	cC = c + 160
	cD = c + 260
	cE = x + 100
	gU = Fn29683(m, cD, cE)
	a = m.M
	if gU == 0 {
		goto a6
	}
	au = 1
w:
	if au != 0 {
		x = x + -160
		goto a5
	}
	bO = 160
	base.MemoryCopy(m, x+bO, c+bO, bO)
a4:
	D = ag
	be = be + 160
	goto a2
ar:
	gA = Fn29684(m, b2, b3)
	a = m.M
	if gA == 0 {
		aq = 0
		goto l
	}
	b4 = C + 280
	b5 = C + 120
	gB = Fn29687(m, b4, b5)
	a = m.M
	if gB == 0 {
		goto M
	}
	gC = Fn29651(m, ae, C)
	a = m.M
	if gC == 0 {
		goto M
	}
	b6 = -1
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 96, 4)))
	if 5 < u(b7) {
		b8 = b6
		goto a7
	}
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(b7<<2)), 10889172, 4)))
	b8 = gD
a7:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	if 5 < u(b9) {
		ca = b6
		goto a8
	}
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(b9<<2)), 10889172, 4)))
	ca = gE
a8:
	aq = base.B2i32(b8 < ca)
	goto l
M:
	gF = Fn29606(m, b4, b5)
	a = m.M
	aq = gF
	goto l
a9:
	cp = af + 160
	goto av
au:
	ce = c + 160
	cf = ar + -160
	af = cf + b
	cg = c + 260
	ch = af + 100
	gG = Fn29683(m, cg, ch)
	a = m.M
	if gG == 0 {
		goto ba
	}
	as = 1
x:
	if as != 0 {
		ar = cf
		goto at
	}
	goto a9
ba:
	gH = Fn29684(m, cg, ch)
	a = m.M
	if gH == 0 {
		as = 0
		goto x
	}
	ci = c + 280
	cj = af + 120
	gI = Fn29687(m, ci, cj)
	a = m.M
	if gI == 0 {
		goto N
	}
	gJ = Fn29651(m, ce, af)
	a = m.M
	if gJ == 0 {
		goto N
	}
	ck = -1
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 96, 4)))
	if 5 < u(cl) {
		cm = ck
		goto bb
	}
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(cl<<2)), 10889172, 4)))
	cm = gK
bb:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 96, 4)))
	if 5 < u(cn) {
		co = ck
		goto bc
	}
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(cn<<2)), 10889172, 4)))
	co = gL
bc:
	as = base.B2i32(cm < co)
	goto x
N:
	gM = Fn29606(m, ci, cj)
	a = m.M
	as = gM
	goto x
a3:
	gO = Fn29684(m, cr, cs)
	a = m.M
	if gO == 0 {
		at = 0
		goto v
	}
	ct = D + 280
	cu = D + 120
	gP = Fn29687(m, ct, cu)
	a = m.M
	if gP == 0 {
		goto O
	}
	gQ = Fn29651(m, ag, D)
	a = m.M
	if gQ == 0 {
		goto O
	}
	cv = -1
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 96, 4)))
	if 5 < u(cw) {
		cx = cv
		goto bd
	}
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(cw<<2)), 10889172, 4)))
	cx = gR
bd:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 96, 4)))
	if 5 < u(cy) {
		cz = cv
		goto be
	}
	gS = *I(p.Add(a, base.MemoryEA(m, v(u(cy<<2)), 10889172, 4)))
	cz = gS
be:
	at = base.B2i32(cx < cz)
	goto v
O:
	gT = Fn29606(m, ct, cu)
	a = m.M
	at = gT
	goto v
a6:
	gV = Fn29684(m, cD, cE)
	a = m.M
	if gV == 0 {
		au = 0
		goto w
	}
	cF = c + 280
	cG = x + 120
	gW = Fn29687(m, cF, cG)
	a = m.M
	if gW == 0 {
		goto P
	}
	gX = Fn29651(m, cC, x)
	a = m.M
	if gX == 0 {
		goto P
	}
	cH = -1
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 96, 4)))
	if 5 < u(cI) {
		cJ = cH
		goto bf
	}
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(cI<<2)), 10889172, 4)))
	cJ = gY
bf:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 5 < u(cK) {
		cL = cH
		goto bg
	}
	gZ = *I(p.Add(a, base.MemoryEA(m, v(u(cK<<2)), 10889172, 4)))
	cL = gZ
bg:
	au = base.B2i32(cJ < cL)
	goto w
P:
	g0 = Fn29606(m, cF, cG)
	a = m.M
	au = g0
	goto w
aW:
	hn = m.G0
	dx = 160
	al = hn - dx
	m.G0 = al
	dy = base.I32_div_s(Y-b, dx)
	if A < 2 {
		goto y
	}
	dz = i(u(A+-2) >> 1)
	if dz < dy {
		goto y
	}
	dA = 1
	dB = dy << (uint(dA) % 32)
	bo = dB | dA
	aA = b + bo*160
	dC = dB + 2
	if A <= dC {
		bp = aA
		dH = bo
		goto bh
	}
	dD = aA + 160
	dE = Fn38839(m, aA, dD)
	a = m.M
	if dE != 0 {
		goto bi
	}
	dF = aA
bj:
	if dE != 0 {
		goto bk
	}
	dG = bo
bl:
	bp = dF
	dH = dG
bh:
	ho = Fn38839(m, bp, Y)
	a = m.M
	if ho != 0 {
		goto y
	}
	base.MemoryCopy(m, al, Y, i(160))
	bq = Y
	br = bp
	bt = dH
	dI = bq
	aB = br
	bs = bt
bm:
	base.MemoryCopy(m, dI, aB, i(160))
	if dz < bs {
		goto bn
	}
	dJ = 1
	dK = bs << (uint(dJ) % 32)
	bu = dK | dJ
	aC = b + bu*160
	dL = dK + 2
	if A <= dL {
		bv = aC
		dQ = bu
		goto bo
	}
	dM = aC + 160
	dN = Fn38839(m, aC, dM)
	a = m.M
	if dN != 0 {
		goto bp
	}
	dO = aC
bq:
	if dN != 0 {
		goto br
	}
	dP = bu
bs:
	bv = dO
	dQ = dP
bo:
	hp = Fn38839(m, bv, al)
	a = m.M
	if hp == 0 {
		bq = aB
		br = bv
		bt = dQ
		dI = bq
		aB = br
		bs = bt
		goto bm
	}
bn:
	base.MemoryCopy(m, aB, al, i(160))
y:
	m.G0 = al + 160
	bf = bf + -1
	Y = Y + -160
	goto aV
aZ:
	bi = Z + 320
	cT = Z + 260
	cU = Z + 420
	g1 = Fn29683(m, cT, cU)
	a = m.M
	if g1 == 0 {
		goto bt
	}
	ai = 1
z:
	if ai != 0 {
		goto bu
	}
	c2 = av
bv:
	if ai != 0 {
		goto bw
	}
	c3 = cQ
bx:
	k = c2
	bj = c3
	goto a0
bt:
	g2 = Fn29684(m, cT, cU)
	a = m.M
	if g2 == 0 {
		ai = 0
		goto z
	}
	cV = Z + 280
	cW = Z + 440
	g3 = Fn29687(m, cV, cW)
	a = m.M
	if g3 == 0 {
		goto Q
	}
	g4 = Fn29651(m, av, bi)
	a = m.M
	if g4 == 0 {
		goto Q
	}
	cX = -1
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 96, 4)))
	if 5 < u(cY) {
		cZ = cX
		goto by
	}
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(cY<<2)), 10889172, 4)))
	cZ = g5
by:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 96, 4)))
	if 5 < u(c0) {
		c1 = cX
		goto bz
	}
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(c0<<2)), 10889172, 4)))
	c1 = g6
bz:
	ai = base.B2i32(cZ < c1)
	goto z
Q:
	g7 = Fn29606(m, cV, cW)
	a = m.M
	ai = g7
	goto z
bu:
	c2 = bi
	goto bv
bw:
	c3 = cS
	goto bx
a1:
	base.MemoryCopy(m, k, aw, i(160))
	base.MemoryCopy(m, aw, c, i(160))
	c4 = k - b + 160
	if c4 < 161 {
		goto u
	}
	c5 = 160
	g8 = base.I32_div_u_s(c4, c5)
	c6 = i(u(g8+-2) >> 1)
	aj = b + c6*c5
	c7 = 100
	c8 = aj + c7
	c9 = k + c7
	g9 = Fn29683(m, c8, c9)
	a = m.M
	if g9 == 0 {
		goto bA
	}
	ax = 1
A:
	if ax == 0 {
		goto u
	}
	di = 160
	base.MemoryCopy(m, c+di, k, di)
	bk = k
	bm = c6
	bn = aj
	dj = bk
	bl = bm
	ay = bn
bB:
	base.MemoryCopy(m, dj, ay, i(160))
	if bl == 0 {
		goto bC
	}
	dk = i(u(bl+-1) >> 1)
	dl = 160
	ak = b + dk*dl
	dm = c + dl
	dn = ak + 100
	do = c + 260
	hg = Fn29683(m, dn, do)
	a = m.M
	if hg == 0 {
		goto bD
	}
	az = 1
B:
	if az != 0 {
		bk = ay
		bm = dk
		bn = ak
		dj = bk
		bl = bm
		ay = bn
		goto bB
	}
bC:
	dw = 160
	base.MemoryCopy(m, ay, c+dw, dw)
	goto u
bA:
	ha = Fn29684(m, c8, c9)
	a = m.M
	if ha == 0 {
		ax = 0
		goto A
	}
	da = 120
	db = aj + da
	dc = k + da
	hb = Fn29687(m, db, dc)
	a = m.M
	if hb == 0 {
		goto R
	}
	hc = Fn29651(m, aj, k)
	a = m.M
	if hc == 0 {
		goto R
	}
	dd = -1
	de = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 96, 4)))
	if 5 < u(de) {
		df = dd
		goto bE
	}
	hd = *I(p.Add(a, base.MemoryEA(m, v(u(de<<2)), 10889172, 4)))
	df = hd
bE:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	if 5 < u(dg) {
		dh = dd
		goto bF
	}
	he = *I(p.Add(a, base.MemoryEA(m, v(u(dg<<2)), 10889172, 4)))
	dh = he
bF:
	ax = base.B2i32(df < dh)
	goto A
R:
	hf = Fn29606(m, db, dc)
	a = m.M
	ax = hf
	goto A
bD:
	hh = Fn29684(m, dn, do)
	a = m.M
	if hh == 0 {
		az = 0
		goto B
	}
	dp = ak + 120
	dq = c + 280
	hi = Fn29687(m, dp, dq)
	a = m.M
	if hi == 0 {
		goto S
	}
	hj = Fn29651(m, ak, dm)
	a = m.M
	if hj == 0 {
		goto S
	}
	dr = -1
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 96, 4)))
	if 5 < u(ds) {
		dt = dr
		goto bG
	}
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(ds<<2)), 10889172, 4)))
	dt = hk
bG:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 96, 4)))
	if 5 < u(du) {
		dv = dr
		goto bH
	}
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(du<<2)), 10889172, 4)))
	dv = hl
bH:
	az = base.B2i32(dt < dv)
	goto B
S:
	hm = Fn29606(m, dp, dq)
	a = m.M
	az = hm
	goto B
bi:
	dF = dD
	goto bj
bk:
	dG = dC
	goto bl
bp:
	dO = dM
	goto bq
br:
	dP = dL
	goto bs
aR:
	if dS != 0 {
		base.MemoryCopy(m, n, b, i(160))
		base.MemoryCopy(m, b, E, i(160))
		base.MemoryCopy(m, E, n, i(160))
		goto h
	}
	base.MemoryCopy(m, n, b, i(160))
	base.MemoryCopy(m, b, l, i(160))
	base.MemoryCopy(m, l, n, i(160))
	ht = Fn38839(m, E, l)
	a = m.M
	if ht == 0 {
		goto h
	}
	base.MemoryCopy(m, n, l, i(160))
	base.MemoryCopy(m, l, E, i(160))
	base.MemoryCopy(m, E, n, i(160))
	goto h
ax:
	hK = m.G0
	t = hK - 160
	m.G0 = t
	hL = Fn38839(m, b, d)
	a = m.M
	d1 = Fn38839(m, j, b)
	a = m.M
	if hL != 0 {
		goto bI
	}
	if d1 == 0 {
		goto i
	}
	base.MemoryCopy(m, t, b, i(160))
	base.MemoryCopy(m, b, j, i(160))
	base.MemoryCopy(m, j, t, i(160))
	hM = Fn38839(m, b, d)
	a = m.M
	if hM == 0 {
		goto i
	}
	base.MemoryCopy(m, t, d, i(160))
	base.MemoryCopy(m, d, b, i(160))
	base.MemoryCopy(m, b, t, i(160))
i:
	m.G0 = t + 160
	goto aC
ay:
	if dT != 0 {
		base.MemoryCopy(m, o, b, i(160))
		base.MemoryCopy(m, b, j, i(160))
		base.MemoryCopy(m, j, o, i(160))
		goto d
	}
	base.MemoryCopy(m, o, b, i(160))
	base.MemoryCopy(m, b, d, i(160))
	base.MemoryCopy(m, d, o, i(160))
	hx = Fn38839(m, j, d)
	a = m.M
	if hx == 0 {
		goto d
	}
	base.MemoryCopy(m, o, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, o, i(160))
	goto d
az:
	if dV != 0 {
		base.MemoryCopy(m, q, F, i(160))
		base.MemoryCopy(m, F, G, i(160))
		base.MemoryCopy(m, G, q, i(160))
		goto e
	}
	base.MemoryCopy(m, q, F, i(160))
	base.MemoryCopy(m, F, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	hB = Fn38839(m, G, g)
	a = m.M
	if hB == 0 {
		goto e
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, G, i(160))
	base.MemoryCopy(m, G, q, i(160))
	goto e
aA:
	if dX != 0 {
		base.MemoryCopy(m, r, H, i(160))
		base.MemoryCopy(m, H, J, i(160))
		base.MemoryCopy(m, J, r, i(160))
		goto f
	}
	base.MemoryCopy(m, r, H, i(160))
	base.MemoryCopy(m, H, h, i(160))
	base.MemoryCopy(m, h, r, i(160))
	hF = Fn38839(m, J, h)
	a = m.M
	if hF == 0 {
		goto f
	}
	base.MemoryCopy(m, r, h, i(160))
	base.MemoryCopy(m, h, J, i(160))
	base.MemoryCopy(m, J, r, i(160))
	goto f
aB:
	if dY != 0 {
		base.MemoryCopy(m, s, g, i(160))
		base.MemoryCopy(m, g, h, i(160))
		base.MemoryCopy(m, h, s, i(160))
		goto g
	}
	base.MemoryCopy(m, s, g, i(160))
	base.MemoryCopy(m, g, d, i(160))
	base.MemoryCopy(m, d, s, i(160))
	hJ = Fn38839(m, h, d)
	a = m.M
	if hJ == 0 {
		goto g
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, h, i(160))
	base.MemoryCopy(m, h, s, i(160))
	goto g
bI:
	if d1 != 0 {
		base.MemoryCopy(m, t, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, t, i(160))
		goto i
	}
	base.MemoryCopy(m, t, d, i(160))
	base.MemoryCopy(m, d, b, i(160))
	base.MemoryCopy(m, b, t, i(160))
	hN = Fn38839(m, j, b)
	a = m.M
	if hN == 0 {
		goto i
	}
	base.MemoryCopy(m, t, b, i(160))
	base.MemoryCopy(m, b, j, i(160))
	base.MemoryCopy(m, j, t, i(160))
	goto i
J:
	base.MemoryCopy(m, c, b, i(160))
	fa = 0
bJ:
	bx = fa + 160
	T = bx + b
	fb = 100
	fc = T + fb
	fd = c + fb
	iC = Fn29683(m, fc, fd)
	a = m.M
	if iC == 0 {
		goto bK
	}
	aU = 1
C:
	if aU != 0 {
		fa = bx
		goto bJ
	}
	if bx != 160 {
		goto bL
	}
	aa = e
bM:
	if u(aa) <= u(T) {
		a0 = aa
		goto T
	}
	aV = aa + -160
	fm = aa + -60
	fn = c + 100
	iJ = Fn29683(m, fm, fn)
	a = m.M
	if iJ == 0 {
		goto bN
	}
	aW = 1
D:
	if aW == 0 {
		aa = aV
		goto bM
	}
	a0 = aV
T:
	f = T
	an = a0
bO:
	if u(an) <= u(f) {
		goto bP
	}
	fE = 160
	base.MemoryCopy(m, c+fE, f, fE)
	base.MemoryCopy(m, f, an, i(160))
	fF = 160
	base.MemoryCopy(m, an, c+fF, fF)
	a1 = f
bQ:
	a2 = a1 + 160
	fG = a1 + 260
	fH = c + 100
	iX = Fn29683(m, fG, fH)
	a = m.M
	if iX == 0 {
		goto bR
	}
	a3 = 1
E:
	if a3 != 0 {
		a1 = a2
		goto bQ
	}
	a4 = an
bS:
	a5 = a4 + -160
	fP = a4 + -60
	fQ = c + 100
	i4 = Fn29683(m, fP, fQ)
	a = m.M
	if i4 == 0 {
		goto bT
	}
	a6 = 1
F:
	if a6 == 0 {
		a4 = a5
		goto bS
	}
	f = a2
	an = a5
	goto bO
aD:
	hP = Fn29684(m, d4, d5)
	a = m.M
	if hP == 0 {
		aE = 0
		goto m
	}
	d6 = b + -40
	d7 = b + 120
	hQ = Fn29687(m, d6, d7)
	a = m.M
	if hQ == 0 {
		goto U
	}
	hR = Fn29651(m, d3, b)
	a = m.M
	if hR == 0 {
		goto U
	}
	d8 = -1
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 96, 4)))
	if 5 < u(d9) {
		ea = d8
		goto bU
	}
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(d9<<2)), 10889172, 4)))
	ea = hS
bU:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if 5 < u(eb) {
		ec = d8
		goto bV
	}
	hT = *I(p.Add(a, base.MemoryEA(m, v(u(eb<<2)), 10889172, 4)))
	ec = hT
bV:
	aE = base.B2i32(ea < ec)
	goto m
U:
	hU = Fn29606(m, d6, d7)
	a = m.M
	aE = hU
	goto m
aF:
	aH = b
bW:
	aI = aH + 160
	ex = c + 100
	ey = aH + 260
	h9 = Fn29683(m, ex, ey)
	a = m.M
	if h9 == 0 {
		goto bX
	}
	aJ = 1
G:
	if aJ == 0 {
		aH = aI
		goto bW
	}
	aK = aI
	goto K
aE:
	hW = Fn29684(m, ed, ee)
	a = m.M
	if hW == 0 {
		aF = 0
		goto n
	}
	ef = c + 120
	eg = e + -40
	hX = Fn29687(m, ef, eg)
	a = m.M
	if hX == 0 {
		goto V
	}
	hY = Fn29651(m, c, j)
	a = m.M
	if hY == 0 {
		goto V
	}
	eh = -1
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(ei) {
		ej = eh
		goto bY
	}
	hZ = *I(p.Add(a, base.MemoryEA(m, v(u(ei<<2)), 10889172, 4)))
	ej = hZ
bY:
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	if 5 < u(ek) {
		el = eh
		goto bZ
	}
	h0 = *I(p.Add(a, base.MemoryEA(m, v(u(ek<<2)), 10889172, 4)))
	el = h0
bZ:
	aF = base.B2i32(ej < el)
	goto n
V:
	h1 = Fn29606(m, ef, eg)
	a = m.M
	aF = h1
	goto n
aH:
	h3 = Fn29684(m, en, eo)
	a = m.M
	if h3 == 0 {
		aG = 0
		goto o
	}
	ep = 120
	eq = c + ep
	er = y + ep
	h4 = Fn29687(m, eq, er)
	a = m.M
	if h4 == 0 {
		goto W
	}
	h5 = Fn29651(m, c, y)
	a = m.M
	if h5 == 0 {
		goto W
	}
	es = -1
	et = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(et) {
		eu = es
		goto b0
	}
	h6 = *I(p.Add(a, base.MemoryEA(m, v(u(et<<2)), 10889172, 4)))
	eu = h6
b0:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 96, 4)))
	if 5 < u(ev) {
		ew = es
		goto b1
	}
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(ev<<2)), 10889172, 4)))
	ew = h7
b1:
	aG = base.B2i32(eu < ew)
	goto o
W:
	h8 = Fn29606(m, eq, er)
	a = m.M
	aG = h8
	goto o
bX:
	ia = Fn29684(m, ex, ey)
	a = m.M
	if ia == 0 {
		aJ = 0
		goto G
	}
	ez = c + 120
	eA = aH + 280
	ib = Fn29687(m, ez, eA)
	a = m.M
	if ib == 0 {
		goto X
	}
	ic = Fn29651(m, c, aI)
	a = m.M
	if ic == 0 {
		goto X
	}
	eB = -1
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(eC) {
		eD = eB
		goto b2
	}
	id = *I(p.Add(a, base.MemoryEA(m, v(u(eC<<2)), 10889172, 4)))
	eD = id
b2:
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 96, 4)))
	if 5 < u(eE) {
		eF = eB
		goto b3
	}
	ie = *I(p.Add(a, base.MemoryEA(m, v(u(eE<<2)), 10889172, 4)))
	eF = ie
b3:
	aJ = base.B2i32(eD < eF)
	goto G
X:
	ig = Fn29606(m, ez, eA)
	a = m.M
	aJ = ig
	goto G
aK:
	ii = Fn29684(m, eG, eH)
	a = m.M
	if ii == 0 {
		aN = 0
		goto p
	}
	eI = c + 120
	eJ = aL + -40
	ij = Fn29687(m, eI, eJ)
	a = m.M
	if ij == 0 {
		goto Y
	}
	ik = Fn29651(m, c, aM)
	a = m.M
	if ik == 0 {
		goto Y
	}
	eK = -1
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(eL) {
		eM = eK
		goto b4
	}
	il = *I(p.Add(a, base.MemoryEA(m, v(u(eL<<2)), 10889172, 4)))
	eM = il
b4:
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 96, 4)))
	if 5 < u(eN) {
		eO = eK
		goto b5
	}
	im = *I(p.Add(a, base.MemoryEA(m, v(u(eN<<2)), 10889172, 4)))
	eO = im
b5:
	aN = base.B2i32(eM < eO)
	goto p
Y:
	in = Fn29606(m, eI, eJ)
	a = m.M
	aN = in
	goto p
aM:
	bw = S + -160
	if b == bw {
		goto b6
	}
	base.MemoryCopy(m, b, bw, i(160))
b6:
	base.MemoryCopy(m, bw, c, i(160))
	gg = S
	goto I
aO:
	ip = Fn29684(m, eS, eT)
	a = m.M
	if ip == 0 {
		aQ = 0
		goto q
	}
	eU = c + 120
	eV = aO + 280
	iq = Fn29687(m, eU, eV)
	a = m.M
	if iq == 0 {
		goto Z
	}
	ir = Fn29651(m, c, aP)
	a = m.M
	if ir == 0 {
		goto Z
	}
	eW = -1
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(eX) {
		eY = eW
		goto b7
	}
	is = *I(p.Add(a, base.MemoryEA(m, v(u(eX<<2)), 10889172, 4)))
	eY = is
b7:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 96, 4)))
	if 5 < u(eZ) {
		e0 = eW
		goto b8
	}
	it = *I(p.Add(a, base.MemoryEA(m, v(u(eZ<<2)), 10889172, 4)))
	e0 = it
b8:
	aQ = base.B2i32(eY < e0)
	goto q
Z:
	iu = Fn29606(m, eU, eV)
	a = m.M
	aQ = iu
	goto q
aQ:
	iw = Fn29684(m, e1, e2)
	a = m.M
	if iw == 0 {
		aT = 0
		goto r
	}
	e3 = c + 120
	e4 = aR + -40
	ix = Fn29687(m, e3, e4)
	a = m.M
	if ix == 0 {
		goto aa
	}
	iy = Fn29651(m, c, aS)
	a = m.M
	if iy == 0 {
		goto aa
	}
	e5 = -1
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(e6) {
		e7 = e5
		goto b9
	}
	iz = *I(p.Add(a, base.MemoryEA(m, v(u(e6<<2)), 10889172, 4)))
	e7 = iz
b9:
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 96, 4)))
	if 5 < u(e8) {
		e9 = e5
		goto ca
	}
	iA = *I(p.Add(a, base.MemoryEA(m, v(u(e8<<2)), 10889172, 4)))
	e9 = iA
ca:
	aT = base.B2i32(e7 < e9)
	goto r
aa:
	iB = Fn29606(m, e3, e4)
	a = m.M
	aT = iB
	goto r
bK:
	iD = Fn29684(m, fc, fd)
	a = m.M
	if iD == 0 {
		aU = 0
		goto C
	}
	fe = 120
	ff = T + fe
	fg = c + fe
	iE = Fn29687(m, ff, fg)
	a = m.M
	if iE == 0 {
		goto ab
	}
	iF = Fn29651(m, T, c)
	a = m.M
	if iF == 0 {
		goto ab
	}
	fh = -1
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 96, 4)))
	if 5 < u(fi) {
		fj = fh
		goto cb
	}
	iG = *I(p.Add(a, base.MemoryEA(m, v(u(fi<<2)), 10889172, 4)))
	fj = iG
cb:
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(fk) {
		fl = fh
		goto cc
	}
	iH = *I(p.Add(a, base.MemoryEA(m, v(u(fk<<2)), 10889172, 4)))
	fl = iH
cc:
	aU = base.B2i32(fj < fl)
	goto C
ab:
	iI = Fn29606(m, ff, fg)
	a = m.M
	aU = iI
	goto C
bL:
	aX = e
cd:
	aY = aX + -160
	fv = aX + -60
	fw = c + 100
	iQ = Fn29683(m, fv, fw)
	a = m.M
	if iQ == 0 {
		goto ce
	}
	aZ = 1
H:
	if aZ == 0 {
		aX = aY
		goto cd
	}
	a0 = aY
	goto T
bN:
	iK = Fn29684(m, fm, fn)
	a = m.M
	if iK == 0 {
		aW = 0
		goto D
	}
	fo = aa + -40
	fp = c + 120
	iL = Fn29687(m, fo, fp)
	a = m.M
	if iL == 0 {
		goto ac
	}
	iM = Fn29651(m, aV, c)
	a = m.M
	if iM == 0 {
		goto ac
	}
	fq = -1
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 96, 4)))
	if 5 < u(fr) {
		fs = fq
		goto cf
	}
	iN = *I(p.Add(a, base.MemoryEA(m, v(u(fr<<2)), 10889172, 4)))
	fs = iN
cf:
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(ft) {
		fu = fq
		goto cg
	}
	iO = *I(p.Add(a, base.MemoryEA(m, v(u(ft<<2)), 10889172, 4)))
	fu = iO
cg:
	aW = base.B2i32(fs < fu)
	goto D
ac:
	iP = Fn29606(m, fo, fp)
	a = m.M
	aW = iP
	goto D
ce:
	iR = Fn29684(m, fv, fw)
	a = m.M
	if iR == 0 {
		aZ = 0
		goto H
	}
	fx = aX + -40
	fy = c + 120
	iS = Fn29687(m, fx, fy)
	a = m.M
	if iS == 0 {
		goto ad
	}
	iT = Fn29651(m, aY, c)
	a = m.M
	if iT == 0 {
		goto ad
	}
	fz = -1
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 96, 4)))
	if 5 < u(fA) {
		fB = fz
		goto ch
	}
	iU = *I(p.Add(a, base.MemoryEA(m, v(u(fA<<2)), 10889172, 4)))
	fB = iU
ch:
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(fC) {
		fD = fz
		goto ci
	}
	iV = *I(p.Add(a, base.MemoryEA(m, v(u(fC<<2)), 10889172, 4)))
	fD = iV
ci:
	aZ = base.B2i32(fB < fD)
	goto H
ad:
	iW = Fn29606(m, fx, fy)
	a = m.M
	aZ = iW
	goto H
bP:
	K = f + -160
	if b == K {
		goto cj
	}
	base.MemoryCopy(m, b, K, i(160))
cj:
	base.MemoryCopy(m, K, c, i(160))
	if u(T) < u(a0) {
		goto ae
	}
	jb = m.G0
	fY = 160
	U = jb - fY
	m.G0 = U
	ab = 1
	jc = base.I32_div_s(K-b, fY)
	switch jc {
	case 0, 1:
		z = ab
		goto b
	case 2:
		goto ck
	case 3:
		goto cl
	case 4:
		goto cm
	case 5:
		goto cn
	default:
	}
	fZ = b + 320
	Fn38843(m, b, b+160, fZ)
	a = m.M
	f0 = 0
	bz = fZ
	bA = b + 480
	bC = f0
	bE = f0
	f1 = bz
	V = bA
	bB = bC
	bD = bE
co:
	if V == K {
		z = 1
		goto b
	}
	je = Fn38839(m, V, f1)
	a = m.M
	if je == 0 {
		f5 = bD
		goto af
	}
	base.MemoryCopy(m, U, V, i(160))
	a7 = bB
cp:
	bF = b + a7
	base.MemoryCopy(m, bF+480, bF+320, i(160))
	if a7 != -320 {
		goto cq
	}
	f3 = b
cr:
	base.MemoryCopy(m, f3, U, i(160))
	f4 = bD + 1
	if f4 != 8 {
		f5 = f4
		goto af
	}
	z = base.B2i32(V+160 == K)
b:
	m.G0 = U + 160
	jg = m.G0
	f7 = 160
	W = jg - f7
	m.G0 = W
	ac = 1
	jh = base.I32_div_s(e-f, f7)
	switch jh {
	case 0, 1:
		L = ac
		goto c
	case 2:
		goto cs
	case 3:
		goto ct
	case 4:
		goto cu
	case 5:
		goto cv
	default:
	}
	f8 = f + 320
	Fn38843(m, f, f+160, f8)
	a = m.M
	f9 = 0
	bH = f8
	bI = f + 480
	bK = f9
	bM = f9
	ga = bH
	X = bI
	bJ = bK
	bL = bM
cw:
	if X == e {
		L = 1
		goto c
	}
	jj = Fn38839(m, X, ga)
	a = m.M
	if jj == 0 {
		ge = bL
		goto ag
	}
	base.MemoryCopy(m, W, X, i(160))
	a8 = bJ
cx:
	bN = f + a8
	base.MemoryCopy(m, bN+480, bN+320, i(160))
	if a8 != -320 {
		goto cy
	}
	gc = f
cz:
	base.MemoryCopy(m, gc, W, i(160))
	gd = bL + 1
	if gd != 8 {
		ge = gd
		goto ag
	}
	L = base.B2i32(X+160 == e)
c:
	m.G0 = W + 160
	if L == 0 {
		goto cA
	}
	if z == 0 {
		e = K
		ad = aD
		goto k
	}
	goto a
bR:
	iY = Fn29684(m, fG, fH)
	a = m.M
	if iY == 0 {
		a3 = 0
		goto E
	}
	fI = a1 + 280
	fJ = c + 120
	iZ = Fn29687(m, fI, fJ)
	a = m.M
	if iZ == 0 {
		goto ah
	}
	i0 = Fn29651(m, a2, c)
	a = m.M
	if i0 == 0 {
		goto ah
	}
	fK = -1
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 96, 4)))
	if 5 < u(fL) {
		fM = fK
		goto cB
	}
	i1 = *I(p.Add(a, base.MemoryEA(m, v(u(fL<<2)), 10889172, 4)))
	fM = i1
cB:
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(fN) {
		fO = fK
		goto cC
	}
	i2 = *I(p.Add(a, base.MemoryEA(m, v(u(fN<<2)), 10889172, 4)))
	fO = i2
cC:
	a3 = base.B2i32(fM < fO)
	goto E
ah:
	i3 = Fn29606(m, fI, fJ)
	a = m.M
	a3 = i3
	goto E
bT:
	i5 = Fn29684(m, fP, fQ)
	a = m.M
	if i5 == 0 {
		a6 = 0
		goto F
	}
	fR = a4 + -40
	fS = c + 120
	i6 = Fn29687(m, fR, fS)
	a = m.M
	if i6 == 0 {
		goto ai
	}
	i7 = Fn29651(m, a5, c)
	a = m.M
	if i7 == 0 {
		goto ai
	}
	fT = -1
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 96, 4)))
	if 5 < u(fU) {
		fV = fT
		goto cD
	}
	i8 = *I(p.Add(a, base.MemoryEA(m, v(u(fU<<2)), 10889172, 4)))
	fV = i8
cD:
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(fW) {
		fX = fT
		goto cE
	}
	i9 = *I(p.Add(a, base.MemoryEA(m, v(u(fW<<2)), 10889172, 4)))
	fX = i9
cE:
	a6 = base.B2i32(fV < fX)
	goto F
ai:
	ja = Fn29606(m, fR, fS)
	a = m.M
	a6 = ja
	goto F
ae:
	Fn37926(m, b, K, aD, d2)
	a = m.M
	gg = f
	goto I
cl:
	Fn38843(m, b, b+160, f+-320)
	a = m.M
	z = ab
	goto b
cn:
	Fn38841(m, b, b+160, b+320, b+480, f+-320)
	a = m.M
	z = ab
	goto b
cm:
	Fn38840(m, b, b+160, b+320, f+-320)
	a = m.M
	z = ab
	goto b
ck:
	by = f + -320
	jd = Fn38839(m, by, b)
	a = m.M
	if jd == 0 {
		z = ab
		goto b
	}
	base.MemoryCopy(m, U, b, i(160))
	base.MemoryCopy(m, b, by, i(160))
	base.MemoryCopy(m, by, U, i(160))
	z = ab
	goto b
af:
	f6 = 160
	bz = V
	bA = V + f6
	bC = bB + f6
	bE = f5
	f1 = bz
	V = bA
	bB = bC
	bD = bE
	goto co
cF:
	f3 = b + f2 + 480
	goto cr
cq:
	f2 = a7 + -160
	jf = Fn38839(m, U, bF+160)
	a = m.M
	if jf != 0 {
		a7 = f2
		goto cp
	}
	goto cF
cA:
	if z != 0 {
		b = f
		ad = aD
		goto k
	}
	goto ae
ct:
	Fn38843(m, f, f+160, e+-160)
	a = m.M
	L = ac
	goto c
cv:
	Fn38841(m, f, f+160, f+320, f+480, e+-160)
	a = m.M
	L = ac
	goto c
cu:
	Fn38840(m, f, f+160, f+320, e+-160)
	a = m.M
	L = ac
	goto c
cs:
	bG = e + -160
	ji = Fn38839(m, bG, f)
	a = m.M
	if ji == 0 {
		L = ac
		goto c
	}
	base.MemoryCopy(m, W, f, i(160))
	base.MemoryCopy(m, f, bG, i(160))
	base.MemoryCopy(m, bG, W, i(160))
	L = ac
	goto c
ag:
	gf = 160
	bH = X
	bI = X + gf
	bK = bJ + gf
	bM = ge
	ga = bH
	X = bI
	bJ = bK
	bL = bM
	goto cw
aj:
	gc = f + gb + 480
	goto cz
cy:
	gb = a8 + -160
	jk = Fn38839(m, W, bN+160)
	a = m.M
	if jk != 0 {
		a8 = gb
		goto cx
	}
	goto aj
	goto aj
}
func Fn39046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gh, c, b, e, ad, a9, ba, A, ao, bP, bQ, gi, gj, bR, bS, gk i
	var gl, bT, bU, gm, bV, bW, gn, bX, gp, ap, bY, bZ, b0, N, O, bb i
	var gq, B, gr, gs, gt, b1, P, Q, R, bc, gu, w, gv, gw, gx, gy i
	var C, bd, ae, b2, b3, gz, gA, b4, b5, gB, gC, b6, b7, gD, b8, b9 i
	var gE, ca, gF, aq, cb, ar, cc, cd, ce, cf, af, cg, ch, gG, gH, ci i
	var cj, gI, gJ, ck, cl, gK, cm, cn, gL, co, gM, as, cp, cq, D, be i
	var ag, cr, cs, gN, gO, ct, cu, gP, gQ, cv, cw, gR, cx, cy, gS, cz i
	var gT, at, cA, x, cB, cC, cD, cE, gU, gV, cF, cG, gW, gX, cH, cI i
	var gY, cJ, cK, gZ, cL, g0, au, cM, bf, Y, cN, ah, bg, bh, cO, cP i
	var cQ, cR, Z, av, cS, bi, cT, cU, g1, g2, cV, cW, g3, g4, cX, cY i
	var g5, cZ, c0, g6, c1, g7, ai, c2, c3, k, bj, aw, c4, c5, g8, c6 i
	var aj, c7, c8, c9, g9, ha, da, db, dc, hb, hc, dd, de, hd, df, dg i
	var he, dh, hf, ax, di, dj, bk, bl, bm, ay, bn, dk, dl, ak, dm, dn i
	var do, hg, hh, dp, dq, hi, hj, dr, ds, hk, dt, du, hl, dv, hm, az i
	var dw, hn, dx, al, dy, dz, dA, dB, bo, aA, dC, dD, dE, dF, dG, bp i
	var dH, ho, dI, bq, aB, br, bs, bt, dJ, dK, bu, aC, dL, dM, dN, dO i
	var dP, bv, dQ, hp, dR, l, E, hq, n, hr, dS, hs, ht, j, d, hu i
	var o, hv, dT, hw, hx, dU, F, g, G, hy, q, hz, dV, hA, hB, H i
	var dW, h, J, hC, r, hD, dX, hE, hF, hG, s, hH, dY, hI, hJ, dZ i
	var d0, hK, t, hL, d1, hM, hN, aD, d2, d3, d4, d5, hO, hP, d6, d7 i
	var hQ, hR, d8, d9, hS, ea, eb, hT, ec, hU, aE, ed, ee, hV, hW, ef i
	var eg, hX, hY, eh, ei, hZ, ej, ek, h0, el, h1, aF, y, em, en, eo i
	var h2, h3, ep, eq, er, h4, h5, es, et, h6, eu, ev, h7, ew, h8, aG i
	var aH, aI, ex, ey, h9, ia, ez, eA, ib, ic, eB, eC, id, eD, eE, ie i
	var eF, ig, aJ, aK, aL, aM, eG, eH, ih, ii, eI, eJ, ij, ik, eK, eL i
	var il, eM, eN, im, eO, in, aN, eP, S, am, eQ, eR, aO, aP, eS, eT i
	var io, ip, eU, eV, iq, ir, eW, eX, is, eY, eZ, it, e0, iu, aQ, aR i
	var aS, e1, e2, iv, iw, e3, e4, ix, iy, e5, e6, iz, e7, e8, iA, e9 i
	var iB, aT, bw, fa, bx, T, fb, fc, fd, iC, iD, fe, ff, fg, iE, iF i
	var fh, fi, iG, fj, fk, iH, fl, iI, aU, aa, aV, fm, fn, iJ, iK, fo i
	var fp, iL, iM, fq, fr, iN, fs, ft, iO, fu, iP, aW, aX, aY, fv, fw i
	var iQ, iR, fx, fy, iS, iT, fz, fA, iU, fB, fC, iV, fD, iW, aZ, a0 i
	var f, an, fE, fF, a1, a2, fG, fH, iX, iY, fI, fJ, iZ, i0, fK, fL i
	var i1, fM, fN, i2, fO, i3, a3, a4, a5, fP, fQ, i4, i5, fR, fS, i6 i
	var i7, fT, fU, i8, fV, fW, i9, fX, ja, a6, K, jb, fY, U, ab, jc i
	var by, jd, fZ, f0, f1, bz, V, bA, bB, bC, bD, bE, je, a7, bF, f2 i
	var jf, f3, f4, f5, f6, z, jg, f7, W, ac, jh, bG, ji, f8, f9, ga i
	var bH, X, bI, bJ, bK, bL, bM, jj, a8, bN, gb, jk, gc, gd, ge, gf i
	var L, gg, bO i
	gh = m.G0
	c = gh - 320
	m.G0 = c
	b = l0
	e = l1
	ad = l2
	a9 = l3
k:
	ba = e - b
	A = base.I32_div_s(ba, i(160))
	switch A {
	case 0, 1:
		goto a
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	default:
	}
	if 3839 < ba {
		goto ao
	}
	if a9&1 == 0 {
		goto ap
	}
	if b == e {
		goto a
	}
	C = b
	bd = 0
aq:
	ae = C + 160
	if ae == e {
		goto a
	}
	b2 = C + 260
	b3 = C + 100
	gz = Fn29683(m, b2, b3)
	a = m.M
	if gz == 0 {
		goto ar
	}
	aq = 1
l:
	if aq == 0 {
		goto as
	}
	cb = 160
	base.MemoryCopy(m, c+cb, ae, cb)
	ar = bd
at:
	cc = b + ar
	cd = 160
	base.MemoryCopy(m, cc+cd, cc, cd)
	if ar != 0 {
		goto au
	}
	cp = b
av:
	cq = 160
	base.MemoryCopy(m, cp, c+cq, cq)
as:
	C = ae
	bd = bd + 160
	goto aq
I:
	b = gg
	ad = aD
	a9 = 0
	goto k
a:
	m.G0 = c + 320
	return
aw:
	j = e + -160
	d = b + i(u(A)>>1)*160
	if u(ba) < 20481 {
		goto ax
	}
	hu = m.G0
	o = hu - 160
	m.G0 = o
	hv = Fn39089(m, d, b)
	a = m.M
	dT = Fn39089(m, j, d)
	a = m.M
	if hv != 0 {
		goto ay
	}
	if dT == 0 {
		goto d
	}
	base.MemoryCopy(m, o, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, o, i(160))
	hw = Fn39089(m, d, b)
	a = m.M
	if hw == 0 {
		goto d
	}
	base.MemoryCopy(m, o, b, i(160))
	base.MemoryCopy(m, b, d, i(160))
	base.MemoryCopy(m, d, o, i(160))
d:
	m.G0 = o + 160
	dU = 160
	F = b + dU
	g = d + -160
	G = e + -320
	hy = m.G0
	q = hy - dU
	m.G0 = q
	hz = Fn39089(m, g, F)
	a = m.M
	dV = Fn39089(m, G, g)
	a = m.M
	if hz != 0 {
		goto az
	}
	if dV == 0 {
		goto e
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, G, i(160))
	base.MemoryCopy(m, G, q, i(160))
	hA = Fn39089(m, g, F)
	a = m.M
	if hA == 0 {
		goto e
	}
	base.MemoryCopy(m, q, F, i(160))
	base.MemoryCopy(m, F, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
e:
	m.G0 = q + 160
	H = b + 320
	dW = 160
	h = d + dW
	J = e + -480
	hC = m.G0
	r = hC - dW
	m.G0 = r
	hD = Fn39089(m, h, H)
	a = m.M
	dX = Fn39089(m, J, h)
	a = m.M
	if hD != 0 {
		goto aA
	}
	if dX == 0 {
		goto f
	}
	base.MemoryCopy(m, r, h, i(160))
	base.MemoryCopy(m, h, J, i(160))
	base.MemoryCopy(m, J, r, i(160))
	hE = Fn39089(m, h, H)
	a = m.M
	if hE == 0 {
		goto f
	}
	base.MemoryCopy(m, r, H, i(160))
	base.MemoryCopy(m, H, h, i(160))
	base.MemoryCopy(m, h, r, i(160))
f:
	m.G0 = r + 160
	hG = m.G0
	s = hG - 160
	m.G0 = s
	hH = Fn39089(m, d, g)
	a = m.M
	dY = Fn39089(m, h, d)
	a = m.M
	if hH != 0 {
		goto aB
	}
	if dY == 0 {
		goto g
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, h, i(160))
	base.MemoryCopy(m, h, s, i(160))
	hI = Fn39089(m, d, g)
	a = m.M
	if hI == 0 {
		goto g
	}
	base.MemoryCopy(m, s, g, i(160))
	base.MemoryCopy(m, g, d, i(160))
	base.MemoryCopy(m, d, s, i(160))
g:
	m.G0 = s + 160
	dZ = 160
	base.MemoryCopy(m, c+dZ, b, dZ)
	base.MemoryCopy(m, b, d, i(160))
	d0 = 160
	base.MemoryCopy(m, d, c+d0, d0)
aC:
	aD = ad + -1
	d2 = a9 & 1
	if d2 != 0 {
		goto J
	}
	d3 = b + -160
	d4 = b + -60
	d5 = b + 100
	hO = Fn29683(m, d4, d5)
	a = m.M
	if hO == 0 {
		goto aD
	}
	aE = 1
m:
	if aE != 0 {
		goto J
	}
	base.MemoryCopy(m, c, b, i(160))
	ed = c + 100
	ee = e + -60
	hV = Fn29683(m, ed, ee)
	a = m.M
	if hV == 0 {
		goto aE
	}
	aF = 1
n:
	if aF != 0 {
		goto aF
	}
	y = b + 160
aG:
	if u(e) <= u(y) {
		aK = y
		goto K
	}
	em = 100
	en = c + em
	eo = y + em
	h2 = Fn29683(m, en, eo)
	a = m.M
	if h2 == 0 {
		goto aH
	}
	aG = 1
o:
	if aG == 0 {
		y = y + 160
		goto aG
	}
	aK = y
K:
	if u(e) <= u(aK) {
		eP = e
		goto aI
	}
	aL = e
aJ:
	aM = aL + -160
	eG = c + 100
	eH = aL + -60
	ih = Fn29683(m, eG, eH)
	a = m.M
	if ih == 0 {
		goto aK
	}
	aN = 1
p:
	if aN != 0 {
		aL = aM
		goto aJ
	}
	eP = aM
aI:
	S = aK
	am = eP
aL:
	if u(am) <= u(S) {
		goto aM
	}
	eQ = 160
	base.MemoryCopy(m, c+eQ, S, eQ)
	base.MemoryCopy(m, S, am, i(160))
	eR = 160
	base.MemoryCopy(m, am, c+eR, eR)
	aO = S
aN:
	aP = aO + 160
	eS = c + 100
	eT = aO + 260
	io = Fn29683(m, eS, eT)
	a = m.M
	if io == 0 {
		goto aO
	}
	aQ = 1
q:
	if aQ == 0 {
		aO = aP
		goto aN
	}
	aR = am
aP:
	aS = aR + -160
	e1 = c + 100
	e2 = aR + -60
	iv = Fn29683(m, e1, e2)
	a = m.M
	if iv == 0 {
		goto aQ
	}
	aT = 1
r:
	if aT != 0 {
		aR = aS
		goto aP
	}
	S = aP
	am = aS
	goto aL
al:
	dR = 160
	l = b + dR
	E = e + -160
	hq = m.G0
	n = hq - dR
	m.G0 = n
	hr = Fn39089(m, l, b)
	a = m.M
	dS = Fn39089(m, E, l)
	a = m.M
	if hr != 0 {
		goto aR
	}
	if dS == 0 {
		goto h
	}
	base.MemoryCopy(m, n, l, i(160))
	base.MemoryCopy(m, l, E, i(160))
	base.MemoryCopy(m, E, n, i(160))
	hs = Fn39089(m, l, b)
	a = m.M
	if hs == 0 {
		goto h
	}
	base.MemoryCopy(m, n, b, i(160))
	base.MemoryCopy(m, b, l, i(160))
	base.MemoryCopy(m, l, n, i(160))
h:
	m.G0 = n + 160
	goto a
an:
	b1 = 160
	P = b + b1
	Q = b + 320
	R = b + 480
	bc = e + -160
	gu = m.G0
	w = gu - b1
	m.G0 = w
	Fn39090(m, b, P, Q, R)
	a = m.M
	gv = Fn39089(m, bc, R)
	a = m.M
	if gv == 0 {
		goto j
	}
	base.MemoryCopy(m, w, R, i(160))
	base.MemoryCopy(m, R, bc, i(160))
	base.MemoryCopy(m, bc, w, i(160))
	gw = Fn39089(m, R, Q)
	a = m.M
	if gw == 0 {
		goto j
	}
	base.MemoryCopy(m, w, Q, i(160))
	base.MemoryCopy(m, Q, R, i(160))
	base.MemoryCopy(m, R, w, i(160))
	gx = Fn39089(m, Q, P)
	a = m.M
	if gx == 0 {
		goto j
	}
	base.MemoryCopy(m, w, P, i(160))
	base.MemoryCopy(m, P, Q, i(160))
	base.MemoryCopy(m, Q, w, i(160))
	gy = Fn39089(m, P, b)
	a = m.M
	if gy == 0 {
		goto j
	}
	base.MemoryCopy(m, w, b, i(160))
	base.MemoryCopy(m, b, P, i(160))
	base.MemoryCopy(m, P, w, i(160))
j:
	m.G0 = w + 160
	goto a
am:
	b0 = 160
	N = b + b0
	O = b + 320
	bb = e + -160
	gq = m.G0
	B = gq - b0
	m.G0 = B
	Fn39093(m, b, N, O)
	a = m.M
	gr = Fn39089(m, bb, O)
	a = m.M
	if gr == 0 {
		goto s
	}
	base.MemoryCopy(m, B, O, i(160))
	base.MemoryCopy(m, O, bb, i(160))
	base.MemoryCopy(m, bb, B, i(160))
	gs = Fn39089(m, O, N)
	a = m.M
	if gs == 0 {
		goto s
	}
	base.MemoryCopy(m, B, N, i(160))
	base.MemoryCopy(m, N, O, i(160))
	base.MemoryCopy(m, O, B, i(160))
	gt = Fn39089(m, N, b)
	a = m.M
	if gt == 0 {
		goto s
	}
	base.MemoryCopy(m, B, b, i(160))
	base.MemoryCopy(m, b, N, i(160))
	base.MemoryCopy(m, N, B, i(160))
s:
	m.G0 = B + 160
	goto a
ak:
	ao = e + -160
	bP = e + -60
	bQ = b + 100
	gi = Fn29683(m, bP, bQ)
	a = m.M
	if gi == 0 {
		goto aS
	}
	ap = 1
t:
	if ap == 0 {
		goto a
	}
	bY = 160
	base.MemoryCopy(m, c+bY, b, bY)
	base.MemoryCopy(m, b, ao, i(160))
	bZ = 160
	base.MemoryCopy(m, ao, c+bZ, bZ)
	goto a
aS:
	gj = Fn29684(m, bP, bQ)
	a = m.M
	if gj == 0 {
		ap = 0
		goto t
	}
	bR = e + -40
	bS = b + 120
	gk = Fn29687(m, bR, bS)
	a = m.M
	if gk == 0 {
		goto L
	}
	gl = Fn30112(m, ao, b)
	a = m.M
	if gl == 0 {
		goto L
	}
	bT = -1
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 96, 4)))
	if 5 < u(bU) {
		bV = bT
		goto aT
	}
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(bU<<2)), 10889172, 4)))
	bV = gm
aT:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if 5 < u(bW) {
		bX = bT
		goto aU
	}
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(bW<<2)), 10889172, 4)))
	bX = gn
aU:
	ap = base.B2i32(bV < bX)
	goto t
L:
	gp = Fn29606(m, bR, bS)
	a = m.M
	ap = gp
	goto t
ao:
	if ad != 0 {
		goto aw
	}
	if b == e {
		goto a
	}
	cM = i(u(A+-2) >> 1)
	bf = cM
	Y = b + cM*160
aV:
	if -1 < bf {
		goto aW
	}
	cN = e
	ah = A
aX:
	if ah < 2 {
		goto a
	}
	base.MemoryCopy(m, c, b, i(160))
	bg = 0
	bh = b
aY:
	cO = 1
	cP = bg << (uint(cO) % 32)
	cQ = cP | cO
	cR = 160
	Z = bh + bg*cR
	av = Z + cR
	cS = cP + 2
	if cS < ah {
		goto aZ
	}
	k = av
	bj = cQ
a0:
	base.MemoryCopy(m, bh, k, i(160))
	if bj <= i(u(ah+-2)>>1) {
		bg = bj
		bh = k
		goto aY
	}
	aw = cN + -160
	if k != aw {
		goto a1
	}
	base.MemoryCopy(m, k, c, i(160))
u:
	cN = aw
	ah = ah + -1
	goto aX
ap:
	if b == e {
		goto a
	}
	D = b
	be = b + -160
a2:
	ag = D + 160
	if ag == e {
		goto a
	}
	cr = D + 260
	cs = D + 100
	gN = Fn29683(m, cr, cs)
	a = m.M
	if gN == 0 {
		goto a3
	}
	at = 1
v:
	if at == 0 {
		goto a4
	}
	cA = 160
	base.MemoryCopy(m, c+cA, ag, cA)
	x = be
a5:
	cB = 160
	base.MemoryCopy(m, x+320, x+cB, cB)
	cC = c + 160
	cD = c + 260
	cE = x + 100
	gU = Fn29683(m, cD, cE)
	a = m.M
	if gU == 0 {
		goto a6
	}
	au = 1
w:
	if au != 0 {
		x = x + -160
		goto a5
	}
	bO = 160
	base.MemoryCopy(m, x+bO, c+bO, bO)
a4:
	D = ag
	be = be + 160
	goto a2
ar:
	gA = Fn29684(m, b2, b3)
	a = m.M
	if gA == 0 {
		aq = 0
		goto l
	}
	b4 = C + 280
	b5 = C + 120
	gB = Fn29687(m, b4, b5)
	a = m.M
	if gB == 0 {
		goto M
	}
	gC = Fn30112(m, ae, C)
	a = m.M
	if gC == 0 {
		goto M
	}
	b6 = -1
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 96, 4)))
	if 5 < u(b7) {
		b8 = b6
		goto a7
	}
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(b7<<2)), 10889172, 4)))
	b8 = gD
a7:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	if 5 < u(b9) {
		ca = b6
		goto a8
	}
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(b9<<2)), 10889172, 4)))
	ca = gE
a8:
	aq = base.B2i32(b8 < ca)
	goto l
M:
	gF = Fn29606(m, b4, b5)
	a = m.M
	aq = gF
	goto l
a9:
	cp = af + 160
	goto av
au:
	ce = c + 160
	cf = ar + -160
	af = cf + b
	cg = c + 260
	ch = af + 100
	gG = Fn29683(m, cg, ch)
	a = m.M
	if gG == 0 {
		goto ba
	}
	as = 1
x:
	if as != 0 {
		ar = cf
		goto at
	}
	goto a9
ba:
	gH = Fn29684(m, cg, ch)
	a = m.M
	if gH == 0 {
		as = 0
		goto x
	}
	ci = c + 280
	cj = af + 120
	gI = Fn29687(m, ci, cj)
	a = m.M
	if gI == 0 {
		goto N
	}
	gJ = Fn30112(m, ce, af)
	a = m.M
	if gJ == 0 {
		goto N
	}
	ck = -1
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 96, 4)))
	if 5 < u(cl) {
		cm = ck
		goto bb
	}
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(cl<<2)), 10889172, 4)))
	cm = gK
bb:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 96, 4)))
	if 5 < u(cn) {
		co = ck
		goto bc
	}
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(cn<<2)), 10889172, 4)))
	co = gL
bc:
	as = base.B2i32(cm < co)
	goto x
N:
	gM = Fn29606(m, ci, cj)
	a = m.M
	as = gM
	goto x
a3:
	gO = Fn29684(m, cr, cs)
	a = m.M
	if gO == 0 {
		at = 0
		goto v
	}
	ct = D + 280
	cu = D + 120
	gP = Fn29687(m, ct, cu)
	a = m.M
	if gP == 0 {
		goto O
	}
	gQ = Fn30112(m, ag, D)
	a = m.M
	if gQ == 0 {
		goto O
	}
	cv = -1
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 96, 4)))
	if 5 < u(cw) {
		cx = cv
		goto bd
	}
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(cw<<2)), 10889172, 4)))
	cx = gR
bd:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 96, 4)))
	if 5 < u(cy) {
		cz = cv
		goto be
	}
	gS = *I(p.Add(a, base.MemoryEA(m, v(u(cy<<2)), 10889172, 4)))
	cz = gS
be:
	at = base.B2i32(cx < cz)
	goto v
O:
	gT = Fn29606(m, ct, cu)
	a = m.M
	at = gT
	goto v
a6:
	gV = Fn29684(m, cD, cE)
	a = m.M
	if gV == 0 {
		au = 0
		goto w
	}
	cF = c + 280
	cG = x + 120
	gW = Fn29687(m, cF, cG)
	a = m.M
	if gW == 0 {
		goto P
	}
	gX = Fn30112(m, cC, x)
	a = m.M
	if gX == 0 {
		goto P
	}
	cH = -1
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 96, 4)))
	if 5 < u(cI) {
		cJ = cH
		goto bf
	}
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(cI<<2)), 10889172, 4)))
	cJ = gY
bf:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 5 < u(cK) {
		cL = cH
		goto bg
	}
	gZ = *I(p.Add(a, base.MemoryEA(m, v(u(cK<<2)), 10889172, 4)))
	cL = gZ
bg:
	au = base.B2i32(cJ < cL)
	goto w
P:
	g0 = Fn29606(m, cF, cG)
	a = m.M
	au = g0
	goto w
aW:
	hn = m.G0
	dx = 160
	al = hn - dx
	m.G0 = al
	dy = base.I32_div_s(Y-b, dx)
	if A < 2 {
		goto y
	}
	dz = i(u(A+-2) >> 1)
	if dz < dy {
		goto y
	}
	dA = 1
	dB = dy << (uint(dA) % 32)
	bo = dB | dA
	aA = b + bo*160
	dC = dB + 2
	if A <= dC {
		bp = aA
		dH = bo
		goto bh
	}
	dD = aA + 160
	dE = Fn39089(m, aA, dD)
	a = m.M
	if dE != 0 {
		goto bi
	}
	dF = aA
bj:
	if dE != 0 {
		goto bk
	}
	dG = bo
bl:
	bp = dF
	dH = dG
bh:
	ho = Fn39089(m, bp, Y)
	a = m.M
	if ho != 0 {
		goto y
	}
	base.MemoryCopy(m, al, Y, i(160))
	bq = Y
	br = bp
	bt = dH
	dI = bq
	aB = br
	bs = bt
bm:
	base.MemoryCopy(m, dI, aB, i(160))
	if dz < bs {
		goto bn
	}
	dJ = 1
	dK = bs << (uint(dJ) % 32)
	bu = dK | dJ
	aC = b + bu*160
	dL = dK + 2
	if A <= dL {
		bv = aC
		dQ = bu
		goto bo
	}
	dM = aC + 160
	dN = Fn39089(m, aC, dM)
	a = m.M
	if dN != 0 {
		goto bp
	}
	dO = aC
bq:
	if dN != 0 {
		goto br
	}
	dP = bu
bs:
	bv = dO
	dQ = dP
bo:
	hp = Fn39089(m, bv, al)
	a = m.M
	if hp == 0 {
		bq = aB
		br = bv
		bt = dQ
		dI = bq
		aB = br
		bs = bt
		goto bm
	}
bn:
	base.MemoryCopy(m, aB, al, i(160))
y:
	m.G0 = al + 160
	bf = bf + -1
	Y = Y + -160
	goto aV
aZ:
	bi = Z + 320
	cT = Z + 260
	cU = Z + 420
	g1 = Fn29683(m, cT, cU)
	a = m.M
	if g1 == 0 {
		goto bt
	}
	ai = 1
z:
	if ai != 0 {
		goto bu
	}
	c2 = av
bv:
	if ai != 0 {
		goto bw
	}
	c3 = cQ
bx:
	k = c2
	bj = c3
	goto a0
bt:
	g2 = Fn29684(m, cT, cU)
	a = m.M
	if g2 == 0 {
		ai = 0
		goto z
	}
	cV = Z + 280
	cW = Z + 440
	g3 = Fn29687(m, cV, cW)
	a = m.M
	if g3 == 0 {
		goto Q
	}
	g4 = Fn30112(m, av, bi)
	a = m.M
	if g4 == 0 {
		goto Q
	}
	cX = -1
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 96, 4)))
	if 5 < u(cY) {
		cZ = cX
		goto by
	}
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(cY<<2)), 10889172, 4)))
	cZ = g5
by:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 96, 4)))
	if 5 < u(c0) {
		c1 = cX
		goto bz
	}
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(c0<<2)), 10889172, 4)))
	c1 = g6
bz:
	ai = base.B2i32(cZ < c1)
	goto z
Q:
	g7 = Fn29606(m, cV, cW)
	a = m.M
	ai = g7
	goto z
bu:
	c2 = bi
	goto bv
bw:
	c3 = cS
	goto bx
a1:
	base.MemoryCopy(m, k, aw, i(160))
	base.MemoryCopy(m, aw, c, i(160))
	c4 = k - b + 160
	if c4 < 161 {
		goto u
	}
	c5 = 160
	g8 = base.I32_div_u_s(c4, c5)
	c6 = i(u(g8+-2) >> 1)
	aj = b + c6*c5
	c7 = 100
	c8 = aj + c7
	c9 = k + c7
	g9 = Fn29683(m, c8, c9)
	a = m.M
	if g9 == 0 {
		goto bA
	}
	ax = 1
A:
	if ax == 0 {
		goto u
	}
	di = 160
	base.MemoryCopy(m, c+di, k, di)
	bk = k
	bm = c6
	bn = aj
	dj = bk
	bl = bm
	ay = bn
bB:
	base.MemoryCopy(m, dj, ay, i(160))
	if bl == 0 {
		goto bC
	}
	dk = i(u(bl+-1) >> 1)
	dl = 160
	ak = b + dk*dl
	dm = c + dl
	dn = ak + 100
	do = c + 260
	hg = Fn29683(m, dn, do)
	a = m.M
	if hg == 0 {
		goto bD
	}
	az = 1
B:
	if az != 0 {
		bk = ay
		bm = dk
		bn = ak
		dj = bk
		bl = bm
		ay = bn
		goto bB
	}
bC:
	dw = 160
	base.MemoryCopy(m, ay, c+dw, dw)
	goto u
bA:
	ha = Fn29684(m, c8, c9)
	a = m.M
	if ha == 0 {
		ax = 0
		goto A
	}
	da = 120
	db = aj + da
	dc = k + da
	hb = Fn29687(m, db, dc)
	a = m.M
	if hb == 0 {
		goto R
	}
	hc = Fn30112(m, aj, k)
	a = m.M
	if hc == 0 {
		goto R
	}
	dd = -1
	de = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 96, 4)))
	if 5 < u(de) {
		df = dd
		goto bE
	}
	hd = *I(p.Add(a, base.MemoryEA(m, v(u(de<<2)), 10889172, 4)))
	df = hd
bE:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	if 5 < u(dg) {
		dh = dd
		goto bF
	}
	he = *I(p.Add(a, base.MemoryEA(m, v(u(dg<<2)), 10889172, 4)))
	dh = he
bF:
	ax = base.B2i32(df < dh)
	goto A
R:
	hf = Fn29606(m, db, dc)
	a = m.M
	ax = hf
	goto A
bD:
	hh = Fn29684(m, dn, do)
	a = m.M
	if hh == 0 {
		az = 0
		goto B
	}
	dp = ak + 120
	dq = c + 280
	hi = Fn29687(m, dp, dq)
	a = m.M
	if hi == 0 {
		goto S
	}
	hj = Fn30112(m, ak, dm)
	a = m.M
	if hj == 0 {
		goto S
	}
	dr = -1
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 96, 4)))
	if 5 < u(ds) {
		dt = dr
		goto bG
	}
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(ds<<2)), 10889172, 4)))
	dt = hk
bG:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 96, 4)))
	if 5 < u(du) {
		dv = dr
		goto bH
	}
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(du<<2)), 10889172, 4)))
	dv = hl
bH:
	az = base.B2i32(dt < dv)
	goto B
S:
	hm = Fn29606(m, dp, dq)
	a = m.M
	az = hm
	goto B
bi:
	dF = dD
	goto bj
bk:
	dG = dC
	goto bl
bp:
	dO = dM
	goto bq
br:
	dP = dL
	goto bs
aR:
	if dS != 0 {
		base.MemoryCopy(m, n, b, i(160))
		base.MemoryCopy(m, b, E, i(160))
		base.MemoryCopy(m, E, n, i(160))
		goto h
	}
	base.MemoryCopy(m, n, b, i(160))
	base.MemoryCopy(m, b, l, i(160))
	base.MemoryCopy(m, l, n, i(160))
	ht = Fn39089(m, E, l)
	a = m.M
	if ht == 0 {
		goto h
	}
	base.MemoryCopy(m, n, l, i(160))
	base.MemoryCopy(m, l, E, i(160))
	base.MemoryCopy(m, E, n, i(160))
	goto h
ax:
	hK = m.G0
	t = hK - 160
	m.G0 = t
	hL = Fn39089(m, b, d)
	a = m.M
	d1 = Fn39089(m, j, b)
	a = m.M
	if hL != 0 {
		goto bI
	}
	if d1 == 0 {
		goto i
	}
	base.MemoryCopy(m, t, b, i(160))
	base.MemoryCopy(m, b, j, i(160))
	base.MemoryCopy(m, j, t, i(160))
	hM = Fn39089(m, b, d)
	a = m.M
	if hM == 0 {
		goto i
	}
	base.MemoryCopy(m, t, d, i(160))
	base.MemoryCopy(m, d, b, i(160))
	base.MemoryCopy(m, b, t, i(160))
i:
	m.G0 = t + 160
	goto aC
ay:
	if dT != 0 {
		base.MemoryCopy(m, o, b, i(160))
		base.MemoryCopy(m, b, j, i(160))
		base.MemoryCopy(m, j, o, i(160))
		goto d
	}
	base.MemoryCopy(m, o, b, i(160))
	base.MemoryCopy(m, b, d, i(160))
	base.MemoryCopy(m, d, o, i(160))
	hx = Fn39089(m, j, d)
	a = m.M
	if hx == 0 {
		goto d
	}
	base.MemoryCopy(m, o, d, i(160))
	base.MemoryCopy(m, d, j, i(160))
	base.MemoryCopy(m, j, o, i(160))
	goto d
az:
	if dV != 0 {
		base.MemoryCopy(m, q, F, i(160))
		base.MemoryCopy(m, F, G, i(160))
		base.MemoryCopy(m, G, q, i(160))
		goto e
	}
	base.MemoryCopy(m, q, F, i(160))
	base.MemoryCopy(m, F, g, i(160))
	base.MemoryCopy(m, g, q, i(160))
	hB = Fn39089(m, G, g)
	a = m.M
	if hB == 0 {
		goto e
	}
	base.MemoryCopy(m, q, g, i(160))
	base.MemoryCopy(m, g, G, i(160))
	base.MemoryCopy(m, G, q, i(160))
	goto e
aA:
	if dX != 0 {
		base.MemoryCopy(m, r, H, i(160))
		base.MemoryCopy(m, H, J, i(160))
		base.MemoryCopy(m, J, r, i(160))
		goto f
	}
	base.MemoryCopy(m, r, H, i(160))
	base.MemoryCopy(m, H, h, i(160))
	base.MemoryCopy(m, h, r, i(160))
	hF = Fn39089(m, J, h)
	a = m.M
	if hF == 0 {
		goto f
	}
	base.MemoryCopy(m, r, h, i(160))
	base.MemoryCopy(m, h, J, i(160))
	base.MemoryCopy(m, J, r, i(160))
	goto f
aB:
	if dY != 0 {
		base.MemoryCopy(m, s, g, i(160))
		base.MemoryCopy(m, g, h, i(160))
		base.MemoryCopy(m, h, s, i(160))
		goto g
	}
	base.MemoryCopy(m, s, g, i(160))
	base.MemoryCopy(m, g, d, i(160))
	base.MemoryCopy(m, d, s, i(160))
	hJ = Fn39089(m, h, d)
	a = m.M
	if hJ == 0 {
		goto g
	}
	base.MemoryCopy(m, s, d, i(160))
	base.MemoryCopy(m, d, h, i(160))
	base.MemoryCopy(m, h, s, i(160))
	goto g
bI:
	if d1 != 0 {
		base.MemoryCopy(m, t, d, i(160))
		base.MemoryCopy(m, d, j, i(160))
		base.MemoryCopy(m, j, t, i(160))
		goto i
	}
	base.MemoryCopy(m, t, d, i(160))
	base.MemoryCopy(m, d, b, i(160))
	base.MemoryCopy(m, b, t, i(160))
	hN = Fn39089(m, j, b)
	a = m.M
	if hN == 0 {
		goto i
	}
	base.MemoryCopy(m, t, b, i(160))
	base.MemoryCopy(m, b, j, i(160))
	base.MemoryCopy(m, j, t, i(160))
	goto i
J:
	base.MemoryCopy(m, c, b, i(160))
	fa = 0
bJ:
	bx = fa + 160
	T = bx + b
	fb = 100
	fc = T + fb
	fd = c + fb
	iC = Fn29683(m, fc, fd)
	a = m.M
	if iC == 0 {
		goto bK
	}
	aU = 1
C:
	if aU != 0 {
		fa = bx
		goto bJ
	}
	if bx != 160 {
		goto bL
	}
	aa = e
bM:
	if u(aa) <= u(T) {
		a0 = aa
		goto T
	}
	aV = aa + -160
	fm = aa + -60
	fn = c + 100
	iJ = Fn29683(m, fm, fn)
	a = m.M
	if iJ == 0 {
		goto bN
	}
	aW = 1
D:
	if aW == 0 {
		aa = aV
		goto bM
	}
	a0 = aV
T:
	f = T
	an = a0
bO:
	if u(an) <= u(f) {
		goto bP
	}
	fE = 160
	base.MemoryCopy(m, c+fE, f, fE)
	base.MemoryCopy(m, f, an, i(160))
	fF = 160
	base.MemoryCopy(m, an, c+fF, fF)
	a1 = f
bQ:
	a2 = a1 + 160
	fG = a1 + 260
	fH = c + 100
	iX = Fn29683(m, fG, fH)
	a = m.M
	if iX == 0 {
		goto bR
	}
	a3 = 1
E:
	if a3 != 0 {
		a1 = a2
		goto bQ
	}
	a4 = an
bS:
	a5 = a4 + -160
	fP = a4 + -60
	fQ = c + 100
	i4 = Fn29683(m, fP, fQ)
	a = m.M
	if i4 == 0 {
		goto bT
	}
	a6 = 1
F:
	if a6 == 0 {
		a4 = a5
		goto bS
	}
	f = a2
	an = a5
	goto bO
aD:
	hP = Fn29684(m, d4, d5)
	a = m.M
	if hP == 0 {
		aE = 0
		goto m
	}
	d6 = b + -40
	d7 = b + 120
	hQ = Fn29687(m, d6, d7)
	a = m.M
	if hQ == 0 {
		goto U
	}
	hR = Fn30112(m, d3, b)
	a = m.M
	if hR == 0 {
		goto U
	}
	d8 = -1
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 96, 4)))
	if 5 < u(d9) {
		ea = d8
		goto bU
	}
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(d9<<2)), 10889172, 4)))
	ea = hS
bU:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if 5 < u(eb) {
		ec = d8
		goto bV
	}
	hT = *I(p.Add(a, base.MemoryEA(m, v(u(eb<<2)), 10889172, 4)))
	ec = hT
bV:
	aE = base.B2i32(ea < ec)
	goto m
U:
	hU = Fn29606(m, d6, d7)
	a = m.M
	aE = hU
	goto m
aF:
	aH = b
bW:
	aI = aH + 160
	ex = c + 100
	ey = aH + 260
	h9 = Fn29683(m, ex, ey)
	a = m.M
	if h9 == 0 {
		goto bX
	}
	aJ = 1
G:
	if aJ == 0 {
		aH = aI
		goto bW
	}
	aK = aI
	goto K
aE:
	hW = Fn29684(m, ed, ee)
	a = m.M
	if hW == 0 {
		aF = 0
		goto n
	}
	ef = c + 120
	eg = e + -40
	hX = Fn29687(m, ef, eg)
	a = m.M
	if hX == 0 {
		goto V
	}
	hY = Fn30112(m, c, j)
	a = m.M
	if hY == 0 {
		goto V
	}
	eh = -1
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(ei) {
		ej = eh
		goto bY
	}
	hZ = *I(p.Add(a, base.MemoryEA(m, v(u(ei<<2)), 10889172, 4)))
	ej = hZ
bY:
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	if 5 < u(ek) {
		el = eh
		goto bZ
	}
	h0 = *I(p.Add(a, base.MemoryEA(m, v(u(ek<<2)), 10889172, 4)))
	el = h0
bZ:
	aF = base.B2i32(ej < el)
	goto n
V:
	h1 = Fn29606(m, ef, eg)
	a = m.M
	aF = h1
	goto n
aH:
	h3 = Fn29684(m, en, eo)
	a = m.M
	if h3 == 0 {
		aG = 0
		goto o
	}
	ep = 120
	eq = c + ep
	er = y + ep
	h4 = Fn29687(m, eq, er)
	a = m.M
	if h4 == 0 {
		goto W
	}
	h5 = Fn30112(m, c, y)
	a = m.M
	if h5 == 0 {
		goto W
	}
	es = -1
	et = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(et) {
		eu = es
		goto b0
	}
	h6 = *I(p.Add(a, base.MemoryEA(m, v(u(et<<2)), 10889172, 4)))
	eu = h6
b0:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 96, 4)))
	if 5 < u(ev) {
		ew = es
		goto b1
	}
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(ev<<2)), 10889172, 4)))
	ew = h7
b1:
	aG = base.B2i32(eu < ew)
	goto o
W:
	h8 = Fn29606(m, eq, er)
	a = m.M
	aG = h8
	goto o
bX:
	ia = Fn29684(m, ex, ey)
	a = m.M
	if ia == 0 {
		aJ = 0
		goto G
	}
	ez = c + 120
	eA = aH + 280
	ib = Fn29687(m, ez, eA)
	a = m.M
	if ib == 0 {
		goto X
	}
	ic = Fn30112(m, c, aI)
	a = m.M
	if ic == 0 {
		goto X
	}
	eB = -1
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(eC) {
		eD = eB
		goto b2
	}
	id = *I(p.Add(a, base.MemoryEA(m, v(u(eC<<2)), 10889172, 4)))
	eD = id
b2:
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 96, 4)))
	if 5 < u(eE) {
		eF = eB
		goto b3
	}
	ie = *I(p.Add(a, base.MemoryEA(m, v(u(eE<<2)), 10889172, 4)))
	eF = ie
b3:
	aJ = base.B2i32(eD < eF)
	goto G
X:
	ig = Fn29606(m, ez, eA)
	a = m.M
	aJ = ig
	goto G
aK:
	ii = Fn29684(m, eG, eH)
	a = m.M
	if ii == 0 {
		aN = 0
		goto p
	}
	eI = c + 120
	eJ = aL + -40
	ij = Fn29687(m, eI, eJ)
	a = m.M
	if ij == 0 {
		goto Y
	}
	ik = Fn30112(m, c, aM)
	a = m.M
	if ik == 0 {
		goto Y
	}
	eK = -1
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(eL) {
		eM = eK
		goto b4
	}
	il = *I(p.Add(a, base.MemoryEA(m, v(u(eL<<2)), 10889172, 4)))
	eM = il
b4:
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 96, 4)))
	if 5 < u(eN) {
		eO = eK
		goto b5
	}
	im = *I(p.Add(a, base.MemoryEA(m, v(u(eN<<2)), 10889172, 4)))
	eO = im
b5:
	aN = base.B2i32(eM < eO)
	goto p
Y:
	in = Fn29606(m, eI, eJ)
	a = m.M
	aN = in
	goto p
aM:
	bw = S + -160
	if b == bw {
		goto b6
	}
	base.MemoryCopy(m, b, bw, i(160))
b6:
	base.MemoryCopy(m, bw, c, i(160))
	gg = S
	goto I
aO:
	ip = Fn29684(m, eS, eT)
	a = m.M
	if ip == 0 {
		aQ = 0
		goto q
	}
	eU = c + 120
	eV = aO + 280
	iq = Fn29687(m, eU, eV)
	a = m.M
	if iq == 0 {
		goto Z
	}
	ir = Fn30112(m, c, aP)
	a = m.M
	if ir == 0 {
		goto Z
	}
	eW = -1
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(eX) {
		eY = eW
		goto b7
	}
	is = *I(p.Add(a, base.MemoryEA(m, v(u(eX<<2)), 10889172, 4)))
	eY = is
b7:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 96, 4)))
	if 5 < u(eZ) {
		e0 = eW
		goto b8
	}
	it = *I(p.Add(a, base.MemoryEA(m, v(u(eZ<<2)), 10889172, 4)))
	e0 = it
b8:
	aQ = base.B2i32(eY < e0)
	goto q
Z:
	iu = Fn29606(m, eU, eV)
	a = m.M
	aQ = iu
	goto q
aQ:
	iw = Fn29684(m, e1, e2)
	a = m.M
	if iw == 0 {
		aT = 0
		goto r
	}
	e3 = c + 120
	e4 = aR + -40
	ix = Fn29687(m, e3, e4)
	a = m.M
	if ix == 0 {
		goto aa
	}
	iy = Fn30112(m, c, aS)
	a = m.M
	if iy == 0 {
		goto aa
	}
	e5 = -1
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(e6) {
		e7 = e5
		goto b9
	}
	iz = *I(p.Add(a, base.MemoryEA(m, v(u(e6<<2)), 10889172, 4)))
	e7 = iz
b9:
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 96, 4)))
	if 5 < u(e8) {
		e9 = e5
		goto ca
	}
	iA = *I(p.Add(a, base.MemoryEA(m, v(u(e8<<2)), 10889172, 4)))
	e9 = iA
ca:
	aT = base.B2i32(e7 < e9)
	goto r
aa:
	iB = Fn29606(m, e3, e4)
	a = m.M
	aT = iB
	goto r
bK:
	iD = Fn29684(m, fc, fd)
	a = m.M
	if iD == 0 {
		aU = 0
		goto C
	}
	fe = 120
	ff = T + fe
	fg = c + fe
	iE = Fn29687(m, ff, fg)
	a = m.M
	if iE == 0 {
		goto ab
	}
	iF = Fn30112(m, T, c)
	a = m.M
	if iF == 0 {
		goto ab
	}
	fh = -1
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 96, 4)))
	if 5 < u(fi) {
		fj = fh
		goto cb
	}
	iG = *I(p.Add(a, base.MemoryEA(m, v(u(fi<<2)), 10889172, 4)))
	fj = iG
cb:
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(fk) {
		fl = fh
		goto cc
	}
	iH = *I(p.Add(a, base.MemoryEA(m, v(u(fk<<2)), 10889172, 4)))
	fl = iH
cc:
	aU = base.B2i32(fj < fl)
	goto C
ab:
	iI = Fn29606(m, ff, fg)
	a = m.M
	aU = iI
	goto C
bL:
	aX = e
cd:
	aY = aX + -160
	fv = aX + -60
	fw = c + 100
	iQ = Fn29683(m, fv, fw)
	a = m.M
	if iQ == 0 {
		goto ce
	}
	aZ = 1
H:
	if aZ == 0 {
		aX = aY
		goto cd
	}
	a0 = aY
	goto T
bN:
	iK = Fn29684(m, fm, fn)
	a = m.M
	if iK == 0 {
		aW = 0
		goto D
	}
	fo = aa + -40
	fp = c + 120
	iL = Fn29687(m, fo, fp)
	a = m.M
	if iL == 0 {
		goto ac
	}
	iM = Fn30112(m, aV, c)
	a = m.M
	if iM == 0 {
		goto ac
	}
	fq = -1
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 96, 4)))
	if 5 < u(fr) {
		fs = fq
		goto cf
	}
	iN = *I(p.Add(a, base.MemoryEA(m, v(u(fr<<2)), 10889172, 4)))
	fs = iN
cf:
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(ft) {
		fu = fq
		goto cg
	}
	iO = *I(p.Add(a, base.MemoryEA(m, v(u(ft<<2)), 10889172, 4)))
	fu = iO
cg:
	aW = base.B2i32(fs < fu)
	goto D
ac:
	iP = Fn29606(m, fo, fp)
	a = m.M
	aW = iP
	goto D
ce:
	iR = Fn29684(m, fv, fw)
	a = m.M
	if iR == 0 {
		aZ = 0
		goto H
	}
	fx = aX + -40
	fy = c + 120
	iS = Fn29687(m, fx, fy)
	a = m.M
	if iS == 0 {
		goto ad
	}
	iT = Fn30112(m, aY, c)
	a = m.M
	if iT == 0 {
		goto ad
	}
	fz = -1
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 96, 4)))
	if 5 < u(fA) {
		fB = fz
		goto ch
	}
	iU = *I(p.Add(a, base.MemoryEA(m, v(u(fA<<2)), 10889172, 4)))
	fB = iU
ch:
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(fC) {
		fD = fz
		goto ci
	}
	iV = *I(p.Add(a, base.MemoryEA(m, v(u(fC<<2)), 10889172, 4)))
	fD = iV
ci:
	aZ = base.B2i32(fB < fD)
	goto H
ad:
	iW = Fn29606(m, fx, fy)
	a = m.M
	aZ = iW
	goto H
bP:
	K = f + -160
	if b == K {
		goto cj
	}
	base.MemoryCopy(m, b, K, i(160))
cj:
	base.MemoryCopy(m, K, c, i(160))
	if u(T) < u(a0) {
		goto ae
	}
	jb = m.G0
	fY = 160
	U = jb - fY
	m.G0 = U
	ab = 1
	jc = base.I32_div_s(K-b, fY)
	switch jc {
	case 0, 1:
		z = ab
		goto b
	case 2:
		goto ck
	case 3:
		goto cl
	case 4:
		goto cm
	case 5:
		goto cn
	default:
	}
	fZ = b + 320
	Fn39093(m, b, b+160, fZ)
	a = m.M
	f0 = 0
	bz = fZ
	bA = b + 480
	bC = f0
	bE = f0
	f1 = bz
	V = bA
	bB = bC
	bD = bE
co:
	if V == K {
		z = 1
		goto b
	}
	je = Fn39089(m, V, f1)
	a = m.M
	if je == 0 {
		f5 = bD
		goto af
	}
	base.MemoryCopy(m, U, V, i(160))
	a7 = bB
cp:
	bF = b + a7
	base.MemoryCopy(m, bF+480, bF+320, i(160))
	if a7 != -320 {
		goto cq
	}
	f3 = b
cr:
	base.MemoryCopy(m, f3, U, i(160))
	f4 = bD + 1
	if f4 != 8 {
		f5 = f4
		goto af
	}
	z = base.B2i32(V+160 == K)
b:
	m.G0 = U + 160
	jg = m.G0
	f7 = 160
	W = jg - f7
	m.G0 = W
	ac = 1
	jh = base.I32_div_s(e-f, f7)
	switch jh {
	case 0, 1:
		L = ac
		goto c
	case 2:
		goto cs
	case 3:
		goto ct
	case 4:
		goto cu
	case 5:
		goto cv
	default:
	}
	f8 = f + 320
	Fn39093(m, f, f+160, f8)
	a = m.M
	f9 = 0
	bH = f8
	bI = f + 480
	bK = f9
	bM = f9
	ga = bH
	X = bI
	bJ = bK
	bL = bM
cw:
	if X == e {
		L = 1
		goto c
	}
	jj = Fn39089(m, X, ga)
	a = m.M
	if jj == 0 {
		ge = bL
		goto ag
	}
	base.MemoryCopy(m, W, X, i(160))
	a8 = bJ
cx:
	bN = f + a8
	base.MemoryCopy(m, bN+480, bN+320, i(160))
	if a8 != -320 {
		goto cy
	}
	gc = f
cz:
	base.MemoryCopy(m, gc, W, i(160))
	gd = bL + 1
	if gd != 8 {
		ge = gd
		goto ag
	}
	L = base.B2i32(X+160 == e)
c:
	m.G0 = W + 160
	if L == 0 {
		goto cA
	}
	if z == 0 {
		e = K
		ad = aD
		goto k
	}
	goto a
bR:
	iY = Fn29684(m, fG, fH)
	a = m.M
	if iY == 0 {
		a3 = 0
		goto E
	}
	fI = a1 + 280
	fJ = c + 120
	iZ = Fn29687(m, fI, fJ)
	a = m.M
	if iZ == 0 {
		goto ah
	}
	i0 = Fn30112(m, a2, c)
	a = m.M
	if i0 == 0 {
		goto ah
	}
	fK = -1
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 96, 4)))
	if 5 < u(fL) {
		fM = fK
		goto cB
	}
	i1 = *I(p.Add(a, base.MemoryEA(m, v(u(fL<<2)), 10889172, 4)))
	fM = i1
cB:
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(fN) {
		fO = fK
		goto cC
	}
	i2 = *I(p.Add(a, base.MemoryEA(m, v(u(fN<<2)), 10889172, 4)))
	fO = i2
cC:
	a3 = base.B2i32(fM < fO)
	goto E
ah:
	i3 = Fn29606(m, fI, fJ)
	a = m.M
	a3 = i3
	goto E
bT:
	i5 = Fn29684(m, fP, fQ)
	a = m.M
	if i5 == 0 {
		a6 = 0
		goto F
	}
	fR = a4 + -40
	fS = c + 120
	i6 = Fn29687(m, fR, fS)
	a = m.M
	if i6 == 0 {
		goto ai
	}
	i7 = Fn30112(m, a5, c)
	a = m.M
	if i7 == 0 {
		goto ai
	}
	fT = -1
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 96, 4)))
	if 5 < u(fU) {
		fV = fT
		goto cD
	}
	i8 = *I(p.Add(a, base.MemoryEA(m, v(u(fU<<2)), 10889172, 4)))
	fV = i8
cD:
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(fW) {
		fX = fT
		goto cE
	}
	i9 = *I(p.Add(a, base.MemoryEA(m, v(u(fW<<2)), 10889172, 4)))
	fX = i9
cE:
	a6 = base.B2i32(fV < fX)
	goto F
ai:
	ja = Fn29606(m, fR, fS)
	a = m.M
	a6 = ja
	goto F
ae:
	Fn39046(m, b, K, aD, d2)
	a = m.M
	gg = f
	goto I
cl:
	Fn39093(m, b, b+160, f+-320)
	a = m.M
	z = ab
	goto b
cn:
	Fn39091(m, b, b+160, b+320, b+480, f+-320)
	a = m.M
	z = ab
	goto b
cm:
	Fn39090(m, b, b+160, b+320, f+-320)
	a = m.M
	z = ab
	goto b
ck:
	by = f + -320
	jd = Fn39089(m, by, b)
	a = m.M
	if jd == 0 {
		z = ab
		goto b
	}
	base.MemoryCopy(m, U, b, i(160))
	base.MemoryCopy(m, b, by, i(160))
	base.MemoryCopy(m, by, U, i(160))
	z = ab
	goto b
af:
	f6 = 160
	bz = V
	bA = V + f6
	bC = bB + f6
	bE = f5
	f1 = bz
	V = bA
	bB = bC
	bD = bE
	goto co
cF:
	f3 = b + f2 + 480
	goto cr
cq:
	f2 = a7 + -160
	jf = Fn39089(m, U, bF+160)
	a = m.M
	if jf != 0 {
		a7 = f2
		goto cp
	}
	goto cF
cA:
	if z != 0 {
		b = f
		ad = aD
		goto k
	}
	goto ae
ct:
	Fn39093(m, f, f+160, e+-160)
	a = m.M
	L = ac
	goto c
cv:
	Fn39091(m, f, f+160, f+320, f+480, e+-160)
	a = m.M
	L = ac
	goto c
cu:
	Fn39090(m, f, f+160, f+320, e+-160)
	a = m.M
	L = ac
	goto c
cs:
	bG = e + -160
	ji = Fn39089(m, bG, f)
	a = m.M
	if ji == 0 {
		L = ac
		goto c
	}
	base.MemoryCopy(m, W, f, i(160))
	base.MemoryCopy(m, f, bG, i(160))
	base.MemoryCopy(m, bG, W, i(160))
	L = ac
	goto c
ag:
	gf = 160
	bH = X
	bI = X + gf
	bK = bJ + gf
	bM = ge
	ga = bH
	X = bI
	bJ = bK
	bL = bM
	goto cw
aj:
	gc = f + gb + 480
	goto cz
cy:
	gb = a8 + -160
	jk = Fn39089(m, W, bN+160)
	a = m.M
	if jk != 0 {
		a8 = gb
		goto cx
	}
	goto aj
	goto aj
}
func Fn40872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b4, c, b5, b6, b7, b8, b9, aN, X, y, z, Y, Z, aa, aO, A i
	var k, o, aP, aQ, aR, aS, C, E, ca, aT, q, F, cb, aU, r, G i
	var aV, aW, cc, aX, s, aY, ai, aj, cd, aZ, t, a0, ak, al, ce, a1 i
	var H, cf, a2, am, K, cg, a3, an, ch, a4, ao, L, ci, a5, N, cj i
	var a6, ap, ck, cl, a7, aq, a8, a9, cm, ba, O, cn, bb, ar, co, cp i
	var bc, as, bd, cq, be, at, cr, cs, bf, au, ct, cu, bg, av, cv, cw i
	var bh, aw, cx, bi, ab, cy, bj, ax, cz, bk, cA, bl, ay, cB, cC, bm i
	var P, ac, bn, bo, bp, cD, bq, Q, az, aA, br, aB, bs, bt, cE, bu i
	var R, bv, bw, bx, by, bz, bA, S, aC, aD, cF, e, cG, cH, cI, bB i
	var cJ, ad, bC, aE, bD, cK, bE, w, cL, bF, aF, cM, bG, aG, cN, bH i
	var T, cO, h, cP, cQ, bI, U, aH, aI, cR, f, cS, cT, cU, bJ, cV i
	var ae, af, V, cW, cX, bK, aJ, bL, bM, x, cY, bN, cZ, bO, c0, bP i
	var bQ, c1, bR, bS, aK, bT i
	var c2, c3, bU j
	var c4, c5, c6, g, l, n, c7, c8, bV, bW, c9, da, db, dc, dd, de d
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, bX, dq, dr, ds, dt d
	var du, dv, dw, dx, dy, ag, bY, dz, dA, dB, dC, W, bZ, dD, dE, dF d
	var aL, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, b0, b1, b2, dQ, b3 d
	var ah, dR, dS, aM, dT, dU, dV, dW, dX, dY, dZ d
	b4 = m.G0
	c = b4 - 160
	m.G0 = c
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 44, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto r
	}
	if u(b7) < 4 {
		bT = -1
		goto s
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = c2
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = c3
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(X)
	bU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = bU
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = bU
	y = aN
	z = aN + -24
	Y = X
	Z = X
	aa = X
d:
	aO = 0
	A = aO
t:
	k = z + A
	if k == b9 {
		bM = aO
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = 4614256656552045848
	*J(p.Add(a, v(u(c))+112)) = 4609753056924675352
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, v(u(c))+104)) = c4
	o = y + A
	aP = -16
	aQ = o + aP
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	*D(p.Add(a, v(u(c))+96)) = c5
	aR = k + aP
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	*D(p.Add(a, v(u(c))+88)) = c6
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(c))+80)) = g
	aS = -8
	C = o + aS
	l = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	E = k + aS
	n = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	ca = m.G0
	aT = 16
	q = ca - aT
	m.G0 = q
	c7 = Fn29860(m, c+96, c+104)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = c7
	*J(p.Add(a, u(q))) = 0
	F = Fn29370(m, q+8, q)
	a = m.M
	m.G0 = q + aT
	cb = m.G0
	aU = 16
	r = cb - aU
	m.G0 = r
	c8 = Fn29860(m, c+88, c+104)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = c8
	*J(p.Add(a, u(r))) = 0
	G = Fn29370(m, r+8, r)
	a = m.M
	m.G0 = r + aU
	bV = *D(p.Add(a, v(u(c))+104))
	if base.F64_le(bV, d(0)) != 0 {
		goto v
	}
	bW = d(-3.141592653589793)
w:
	*D(p.Add(a, v(u(c))+72)) = base.F64_add(bV, bW)
	aV = 1
	aW = 0
	if F != 0 {
		ai = aV
		aj = aW
		goto x
	}
	cc = m.G0
	aX = 16
	s = cc - aX
	m.G0 = s
	c9 = Fn29860(m, c+96, c+72)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = c9
	*J(p.Add(a, u(s))) = 0
	aY = Fn29370(m, s+8, s)
	a = m.M
	m.G0 = s + aX
	ai = aY
	aj = aY
x:
	if G != 0 {
		ak = aV
		al = aW
		goto y
	}
	cd = m.G0
	aZ = 16
	t = cd - aZ
	m.G0 = t
	da = Fn29860(m, c+88, c+72)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = da
	*J(p.Add(a, u(t))) = 0
	a0 = Fn29370(m, t+8, t)
	a = m.M
	m.G0 = t + aZ
	ak = a0
	al = a0
y:
	ce = m.G0
	a1 = 16
	H = ce - a1
	m.G0 = H
	db = *D(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	dc = *D(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = base.F64_sub(db, dc)
	Fn29844(m, H+8)
	a = m.M
	dd = *D(p.Add(a, v(u(H))+8))
	m.G0 = H + a1
	*D(p.Add(a, v(u(c))+64)) = dd
	cf = m.G0
	a2 = 16
	am = cf - a2
	m.G0 = am
	K = Fn29441(m, c+64, c+136, am+15)
	a = m.M
	m.G0 = am + a2
	if K == 0 {
		ao = ak
		L = ai
		goto z
	}
	*D(p.Add(a, v(u(c))+56)) = base.F64_abs(g)
	cg = m.G0
	a3 = 16
	an = cg - a3
	m.G0 = an
	ch = Fn29441(m, c+56, c+112, an+15)
	a = m.M
	m.G0 = an + a3
	a4 = ai | (ak | ch)
	ao = a4
	L = a4
z:
	ci = m.G0
	a5 = 16
	N = ci - a5
	m.G0 = N
	de = *D(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	df = *D(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8))) = base.F64_sub(de, df)
	Fn29844(m, N+8)
	a = m.M
	dg = *D(p.Add(a, v(u(N))+8))
	m.G0 = N + a5
	if base.F64_ne(dg, d(0)) != 0 {
		goto i
	}
	dh = *D(p.Add(a, u(C)))
	*D(p.Add(a, v(u(c))+56)) = dh
	cj = m.G0
	a6 = 16
	ap = cj - a6
	m.G0 = ap
	ck = Fn29441(m, c+56, c+112, ap+15)
	a = m.M
	m.G0 = ap + a6
	di = *D(p.Add(a, u(C)))
	*D(p.Add(a, v(u(c))+56)) = di
	dj = *D(p.Add(a, v(u(c))+112))
	*D(p.Add(a, v(u(c))+48)) = base.F64_neg(dj)
	cl = m.G0
	a7 = 16
	aq = cl - a7
	m.G0 = aq
	a8 = Fn29441(m, c+56, c+48, aq+15)
	a = m.M
	m.G0 = aq + a7
	if ck != 0 {
		goto A
	}
	if a8 == 0 {
		goto i
	}
A:
	if a8 != 0 {
		goto B
	}
	a9 = base.F64_lt(n, g)
C:
	if a9 == 0 {
		ab = K
		goto c
	}
a:
	bM = 1
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = Z
	*I(p.Add(a, v(u(c))+28)) = aa
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(bM)
	*I(p.Add(a, v(u(c))+32)) = Y
D:
	x = c + 24
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if cY != 0 {
		bS = 0
		goto j
	}
	bN = *I(p.Add(a, v(u(x))+8))
	if bN == 0 {
		goto k
	}
	cZ = *I(p.Add(a, v(u(x))+12))
	if cZ == 0 {
		goto k
	}
	bO = *I(p.Add(a, u(x)))
	if bN < 1 {
		goto E
	}
	c0 = *I(p.Add(a, v(u(x))+4))
	if bO == 0-c0 {
		goto F
	}
	bP = 1
G:
	aK = bP
l:
	bT = aK
s:
	m.G0 = c + 160
	return bT
r:
	return 0
c:
	*J(p.Add(a, v(u(c))+136)) = 4609753056924675352
	ds = *D(p.Add(a, u(C)))
	*D(p.Add(a, v(u(c))+112)) = base.F64_abs(ds)
	cy = m.G0
	bj = 16
	ax = cy - bj
	m.G0 = ax
	cz = Fn29441(m, c+112, c+136, ax+15)
	a = m.M
	m.G0 = ax + bj
	dt = *D(p.Add(a, u(E)))
	*D(p.Add(a, v(u(c))+112)) = base.F64_abs(dt)
	bk = -24
	cA = m.G0
	bl = 16
	ay = cA - bl
	m.G0 = ay
	cB = Fn29441(m, c+112, c+136, ay+15)
	a = m.M
	m.G0 = ay + bl
	if cz == 0 {
		goto H
	}
	if cB != 0 {
		goto e
	}
H:
	du = *D(p.Add(a, u(l0)))
	*D(p.Add(a, v(u(c))+112)) = du
	dv = *D(p.Add(a, u(aQ)))
	*D(p.Add(a, v(u(c))+104)) = dv
	dw = *D(p.Add(a, u(aR)))
	*D(p.Add(a, v(u(c))+96)) = dw
	cC = m.G0
	bm = 16
	P = cC - bm
	m.G0 = P
	dx = *D(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	dy = *D(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8))) = base.F64_sub(dx, dy)
	Fn29844(m, P+8)
	a = m.M
	ag = *D(p.Add(a, v(u(P))+8))
	m.G0 = P + bm
	if ab == 0 {
		goto I
	}
	if base.F64_lt(ag, d(0)) != 0 {
		goto J
	}
	ac = 2
K:
	bn = 0
	bo = base.B2i32(bn < ac) - base.B2i32(ac < bn)
	bY = d(3.141592653589793)
	dz = *D(p.Add(a, u(C)))
	dA = *D(p.Add(a, u(E)))
	if base.F64_le(base.F64_sub(base.F64_sub(bY, dz), dA), bY) != 0 {
		goto L
	}
	bp = bo
M:
	af = bp
	V = ac
m:
	if af != 0 {
		goto N
	}
O:
	*I(p.Add(a, v(u(c))+36)) = Z
	*I(p.Add(a, v(u(c))+28)) = aa
	cW = 1
	*B(p.Add(a, v(u(c))+40)) = b(cW)
	*I(p.Add(a, v(u(c))+32)) = Y
	*I(p.Add(a, v(u(c))+24)) = 0
	goto D
n:
	ab = 1
	goto c
P:
	if bd != 0 {
		goto Q
	}
	bi = base.F64_lt(l, g)
R:
	if bi != 0 {
		goto a
	}
	ab = K
	goto c
v:
	bW = d(3.141592653589793)
	goto w
i:
	cm = m.G0
	ba = 16
	O = cm - ba
	m.G0 = O
	dk = *D(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	dl = *D(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = base.F64_sub(dk, dl)
	Fn29844(m, O+8)
	a = m.M
	dm = *D(p.Add(a, v(u(O))+8))
	m.G0 = O + ba
	if base.F64_ne(dm, d(0)) != 0 {
		goto S
	}
	dn = *D(p.Add(a, u(E)))
	*D(p.Add(a, v(u(c))+56)) = dn
	cn = m.G0
	bb = 16
	ar = cn - bb
	m.G0 = ar
	co = Fn29441(m, c+56, c+112, ar+15)
	a = m.M
	m.G0 = ar + bb
	do = *D(p.Add(a, u(E)))
	*D(p.Add(a, v(u(c))+56)) = do
	dp = *D(p.Add(a, v(u(c))+112))
	*D(p.Add(a, v(u(c))+48)) = base.F64_neg(dp)
	cp = m.G0
	bc = 16
	as = cp - bc
	m.G0 = as
	bd = Fn29441(m, c+56, c+48, as+15)
	a = m.M
	m.G0 = as + bc
	if co != 0 {
		goto o
	}
	if bd != 0 {
		goto o
	}
S:
	if L&ao == 0 {
		ab = K
		goto c
	}
	if K != 0 {
		goto T
	}
	if base.F64_le(l, g) == 0 {
		goto U
	}
	if base.F64_ge(n, g) != 0 {
		goto V
	}
U:
	if base.F64_ge(l, g) == 0 {
		goto b
	}
	if base.F64_le(n, g) == 0 {
		goto b
	}
	if aj&al == 0 {
		goto a
	}
b:
	A = A + -24
	goto t
B:
	a9 = base.F64_gt(n, g)
	goto C
o:
	goto P
V:
	if aj&al == 0 {
		goto a
	}
	goto b
T:
	bX = *D(p.Add(a, v(u(c))+136))
	if base.F64_le(base.F64_sub(base.F64_sub(bX, l), n), bX) == 0 {
		goto W
	}
	if F&base.F64_le(l, g) != 0 {
		goto a
	}
	if G&base.F64_le(n, g) != 0 {
		goto a
	}
	cq = m.G0
	be = 16
	at = cq - be
	m.G0 = at
	cr = Fn29441(m, c+80, c+112, at+15)
	a = m.M
	m.G0 = at + be
	if cr != 0 {
		goto a
	}
	if F|G != 0 {
		goto b
	}
	dq = *D(p.Add(a, v(u(c))+112))
	*D(p.Add(a, v(u(c))+56)) = base.F64_neg(dq)
	cs = m.G0
	bf = 16
	au = cs - bf
	m.G0 = au
	ct = Fn29441(m, c+80, c+56, au+15)
	a = m.M
	m.G0 = au + bf
	if ct == 0 {
		goto b
	}
	goto n
W:
	if F&base.F64_ge(l, g) != 0 {
		goto a
	}
	if G&base.F64_ge(n, g) != 0 {
		goto a
	}
	dr = *D(p.Add(a, v(u(c))+112))
	*D(p.Add(a, v(u(c))+56)) = base.F64_neg(dr)
	cu = m.G0
	bg = 16
	av = cu - bg
	m.G0 = av
	cv = Fn29441(m, c+80, c+56, av+15)
	a = m.M
	m.G0 = av + bg
	if cv != 0 {
		goto a
	}
	if F|G != 0 {
		goto b
	}
	cw = m.G0
	bh = 16
	aw = cw - bh
	m.G0 = aw
	cx = Fn29441(m, c+80, c+112, aw+15)
	a = m.M
	m.G0 = aw + bh
	if cx != 0 {
		goto n
	}
	goto b
Q:
	bi = base.F64_gt(l, g)
	goto R
e:
	y = o + bk
	z = k + bk
	goto d
p:
	bL = -24
	y = o + bL
	z = k + bL
	Z = Z - aJ
	aa = aa - aJ
	goto d
N:
	if af*V < 1 {
		goto X
	}
	cX = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+24)) = cX + V
X:
	bK = -24
	y = o + bK
	z = k + bK
	Y = V + Y
	goto d
I:
	cD = m.G0
	bq = 16
	Q = cD - bq
	m.G0 = Q
	dB = *D(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	dC = *D(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8))) = base.F64_sub(dB, dC)
	Fn29844(m, Q+8)
	a = m.M
	W = *D(p.Add(a, v(u(Q))+8))
	m.G0 = Q + bq
	if L|ao != 0 {
		goto Y
	}
	bZ = d(0)
	az = base.F64_gt(W, bZ)
	aA = base.F64_lt(W, bZ)
	if aA != 0 {
		goto Z
	}
	br = 0
aa:
	if az != 0 {
		goto ab
	}
	aB = br
ac:
	if base.F64_lt(ag, d(0)) != 0 {
		goto ad
	}
	bs = 0
ae:
	if base.F64_gt(ag, d(0)) != 0 {
		goto af
	}
	bt = base.B2i32(aB == bs)
ag:
	if bt != 1 {
		goto ah
	}
	if base.F64_lt(base.F64_abs(ag), base.F64_abs(W)) != 0 {
		goto ai
	}
ah:
	dD = *D(p.Add(a, v(u(c))+112))
	*D(p.Add(a, v(u(c))+88)) = base.F64_add(dD, d(3.141592653589793))
	cE = m.G0
	bu = 16
	R = cE - bu
	m.G0 = R
	dE = *D(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8))) = base.F64_sub(dE, dF)
	Fn29844(m, R+8)
	a = m.M
	aL = *D(p.Add(a, v(u(R))+8))
	m.G0 = R + bu
	if base.F64_lt(aL, d(0)) != 0 {
		goto aj
	}
	bv = 0
ak:
	if base.F64_gt(aL, d(0)) != 0 {
		goto al
	}
	bw = base.B2i32(aB == bv)
am:
	if bw != 1 {
		goto e
	}
	if base.F64_lt(base.F64_abs(aL), base.F64_abs(W)) == 0 {
		goto e
	}
	if aA != 0 {
		goto an
	}
	bx = 2
ao:
	aJ = bx
	goto p
J:
	ac = -2
	goto K
L:
	bp = 0 - bo
	goto M
Y:
	dM = *D(p.Add(a, v(u(c))+112))
	*D(p.Add(a, v(u(c))+88)) = base.F64_add(dM, d(3.141592653589793))
	bC = base.F64_lt(W, d(0))
	if bC != 0 {
		goto ap
	}
	aE = 1
aq:
	if L != 0 {
		goto ar
	}
	bD = c + 96
as:
	cK = m.G0
	bE = 16
	w = cK - bE
	m.G0 = w
	dN = Fn29860(m, c+88, bD)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = dN
	*J(p.Add(a, u(w))) = 0
	cL = Fn29370(m, w+8, w)
	a = m.M
	m.G0 = w + bE
	if cL != 0 {
		aJ = aE
		goto p
	}
	dO = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+136)) = dO
	if L != 0 {
		goto at
	}
	bF = z
au:
	aF = bF + A + -24
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 16, 8)))
	*D(p.Add(a, v(u(c))+112)) = dP
	cM = m.G0
	bG = 16
	aG = cM - bG
	m.G0 = aG
	cN = Fn29441(m, c+136, c+112, aG+15)
	a = m.M
	m.G0 = aG + bG
	if cN != 0 {
		goto O
	}
	bH = 10841392
	*I(p.Add(a, v(u(c))+136)) = bH
	*I(p.Add(a, v(u(c))+112)) = bH
	b0 = *D(p.Add(a, v(u(aF))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = b0
	*D(p.Add(a, v(u(c))+128)) = b0
	b1 = *D(p.Add(a, v(u(aF))+8))
	*D(p.Add(a, v(u(c))+144)) = b1
	if bC != 0 {
		goto av
	}
	b2 = d(0.017453292519943295)
aw:
	*D(p.Add(a, v(u(c))+104)) = base.F64_add(b1, b2)
	T = c + 104
	cO = m.G0
	h = cO - 16
	m.G0 = h
	dQ = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = base.F64_abs(dQ)
	*J(p.Add(a, u(h))) = 4614256656552045848
	cP = Fn29370(m, h+8, h)
	a = m.M
	if cP != 0 {
		aM = d(3.141592653589793)
		goto f
	}
	b3 = d(3.141592653589793)
	ah = *D(p.Add(a, u(T)))
	if base.F64_gt(ah, b3) == 0 {
		goto ax
	}
	dR = Fn11973(m, base.F64_add(ah, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(T))) = base.F64_add(dR, d(-3.141592653589793))
	*J(p.Add(a, v(u(h))+8)) = -4609115380302729960
	cQ = Fn29370(m, T, h+8)
	a = m.M
	if cQ != 0 {
		aM = b3
		goto f
	}
q:
	m.G0 = h + 16
	dT = *D(p.Add(a, v(u(c))+104))
	*D(p.Add(a, v(u(c))+120)) = dT
	bI = c + 8
	U = c + 136
	aH = c + 112
	aI = 0
	cR = m.G0
	f = cR - 80
	m.G0 = f
	cS = Fn30294(m, l0, U)
	a = m.M
	if cS != 0 {
		ae = aI
		goto g
	}
	cT = Fn30294(m, l0, aH)
	a = m.M
	if cT != 0 {
		ae = aI
		goto g
	}
	cU = Fn29296(m, U, aH)
	a = m.M
	if cU != 0 {
		ae = aI
		goto g
	}
	dU = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = dU
	dV = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	*D(p.Add(a, v(u(f))+24)) = dV
	dW = *D(p.Add(a, u(l0)))
	*D(p.Add(a, v(u(f))+16)) = dW
	dX = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(f))+8)) = dX
	bJ = f + 40
	Fn30096(m, bJ, f+32, f+24, f+16, f+8, bI)
	a = m.M
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	*D(p.Add(a, u(f))) = dY
	dZ = Fn40739(m, U, aH, bI)
	a = m.M
	*D(p.Add(a, v(u(f))+40)) = dZ
	cV = Fn30049(m, f, bJ)
	a = m.M
	ae = cV
g:
	m.G0 = f + 80
	af = ae
	V = aE
	goto m
ai:
	if aA != 0 {
		goto ay
	}
	by = 2
az:
	bz = c + 8
	bA = -24
	S = o + bA
	aC = k + bA
	aD = 0
	cF = m.G0
	e = cF - 80
	m.G0 = e
	cG = Fn30294(m, l0, S)
	a = m.M
	if cG != 0 {
		ad = aD
		goto h
	}
	cH = Fn30294(m, l0, aC)
	a = m.M
	if cH != 0 {
		ad = aD
		goto h
	}
	cI = Fn29296(m, S, aC)
	a = m.M
	if cI != 0 {
		ad = aD
		goto h
	}
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = dG
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = dH
	dI = *D(p.Add(a, u(l0)))
	*D(p.Add(a, v(u(e))+16)) = dI
	dJ = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(e))+8)) = dJ
	bB = e + 40
	Fn30096(m, bB, e+32, e+24, e+16, e+8, bz)
	a = m.M
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*D(p.Add(a, u(e))) = dK
	dL = Fn40739(m, S, aC, bz)
	a = m.M
	*D(p.Add(a, v(u(e))+40)) = dL
	cJ = Fn30049(m, e, bB)
	a = m.M
	ad = cJ
h:
	m.G0 = e + 80
	af = ad
	V = by
	goto m
Z:
	br = -1
	goto aa
ab:
	aB = 1
	goto ac
ad:
	bs = -1
	goto ae
af:
	bt = az
	goto ag
aj:
	bv = -1
	goto ak
al:
	bw = az
	goto am
an:
	bx = -2
	goto ao
ay:
	by = -2
	goto az
ap:
	aE = -1
	goto aq
ar:
	bD = c + 104
	goto as
at:
	bF = y
	goto au
av:
	b2 = d(-0.017453292519943295)
	goto aw
f:
	*D(p.Add(a, u(T))) = aM
	goto q
ax:
	if base.F64_lt(ah, d(-3.141592653589793)) == 0 {
		goto q
	}
	dS = Fn11973(m, base.F64_add(ah, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	aM = base.F64_add(dS, d(3.141592653589793))
	goto f
j:
	aK = bS
	goto l
k:
	c1 = *I(p.Add(a, u(x)))
	if c1 != 0 {
		goto aA
	}
	bR = -1
aB:
	bS = bR
	goto j
E:
	if bO != 0 {
		goto aC
	}
	bQ = -1
aD:
	aK = bQ
	goto l
F:
	bP = -1
	goto G
aC:
	bQ = 1
	goto aD
aA:
	bR = 1
	goto aB
}
func Fn43717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, c, aw, s, l, ax, ay, az, aA, aB, R, aC, aD, T, aE, aF i
	var V, n, aG, W, aH, aI, g, aJ, X, aK, aL, aM, aN, aO, aP, aQ i
	var aR, Y, Z, aS, aT, aU, aV, d, aW, aX, aY, aa, aZ, a0, a1, a2 i
	var a3, f, a4, a5, t, ab, a6, w, ac, x, ad, a7, y, ae, o, af i
	var z, ag, A, a8, C, D, a9, E, F, ah, ba, bb, bc, ai, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, e, br, bs, bt i
	var G, bu, bv, bw, bx, by, H, bz, bA, bB, bC, bD, bE, bF, K, L i
	var q, aj, N, bG, ak, bH, al, am, bI, bJ, bK, an, O, bL, ao, bM i
	var P, ap, bN, bO, h, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, b1, b2, aq, ar, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd i
	var ce, cf, cg, ch, ci, cj, ck, cl, Q, as, cm, at, au, cn, co, cp i
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE i
	var r, cF, cG, cH, cI, cJ, cK, cL, cM j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = az, aC, aE, aI, aT, aV, a2, bd, bk, bp, bC, bI, b3, b8, cb, ce
	_, _, _, _, _, _ = ck, cq, cs, cy, cA, cD
	av = m.G0
	c = av - 976
	m.G0 = c
	aw = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 968, 4))) = l
	*I(p.Add(a, v(u(c))+964)) = l
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 8))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(c+952)), 0, 1))) = b(l)
	*I(p.Add(a, v(u(c))+896)) = l
	*I(p.Add(a, v(u(c))+868)) = l
	*J(p.Add(a, v(u(c))+908)) = r
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+904)) = ax
	*J(p.Add(a, v(u(c))+956)) = r
	*J(p.Add(a, v(u(c))+944)) = r
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	*I(p.Add(a, v(u(c))+900)) = ay
	az = Fn44920(m, c+868, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	Fn44921(m, c+868, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	R = 0
	aC = Fn44923(m, c+868, c+968, R, R)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	T = 0
	aE = Fn44923(m, l2, c+964, T, T)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	V = 0
	*B(p.Add(a, v(u(c))+864)) = b(V)
	*I(p.Add(a, v(u(c))+860)) = V
	*I(p.Add(a, v(u(c))+856)) = 15060140
	*J(p.Add(a, v(u(c))+848)) = 0
	n = s + 3128
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aG&15 != 0 {
		goto l
	}
	W = 0
	aH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if aH == W {
		goto m
	}
l:
	aI = Fn9547(m, n, 0)
	a = m.M
m:
	g = Fn9646(m, c+48, 452691)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	X = Fn26452(m, s+1264, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto n
	}
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aP {
		goto o
	}
	aQ = *I(p.Add(a, u(g)))
	aR = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
o:
	if X == 0 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if Z == 0 {
		goto f
	}
	aS = *I(p.Add(a, u(Y)))
	aT = Fn28756(m, c+848, aS, Z, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
f:
	aV = Fn9550(m, n)
	a = m.M
	d = Fn15420(m, c+708)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	aX = Fn9639(m, d, 1496903, 132)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(c))+968))
	aZ = Fn9478(m, aa)
	a = m.M
	a0 = Fn9639(m, aX, aa, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = Fn9639(m, a0, 1498852, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	f = Fn9626(m, c+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = 0
	ab = Fn64572(m, a5, 65536, t, t)
	a = m.M
	if ab == t {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 2
p:
	a6 = *I(p.Add(a, u(f)))
	w = 0
	ac = Fn64572(m, a6, 2, w, w)
	a = m.M
	if ac == w {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 11809
q:
	x = 513253
r:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ad == 47 {
		goto g
	}
	if ad == 92 {
		goto g
	}
	x = x + -1
	goto r
s:
	Fn9058(m, H)
	a = m.M
	Fn9058(m, G)
	a = m.M
	Q = *I(p.Add(a, k[7]))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Q
	as = Q + -12
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+cm)), 0, 4))) = at
	au = 9686584
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = au
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if -1 < cn {
		goto t
	}
	co = *I(p.Add(a, v(u(e))+36))
	cp = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, co, cp&2147483647)
	a = m.M
t:
	*I(p.Add(a, v(u(e))+4)) = 9686480
	cq = Fn8423(m, e+8)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto d
	}
	cs = Fn8075(m, e+56)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Q
	cu = *I(p.Add(a, u(as)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+cu)), 0, 4))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = au
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < cv {
		goto u
	}
	cw = *I(p.Add(a, v(u(d))+36))
	cx = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, cw, cx&2147483647)
	a = m.M
u:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	cy = Fn8423(m, d+8)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto d
	}
	cA = Fn8075(m, d+56)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto d
	}
	cC = i(*B(p.Add(a, v(u(c))+864)))
	if cC != 1 {
		goto v
	}
	Fn9058(m, ah)
	a = m.M
v:
	cD = Fn44910(m, c+868)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto d
	}
	m.G0 = c + 976
	return
e:
	cj = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ck = Fn44910(m, c+868)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto d
	}
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
d:
	return
c:
	cg = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 864, 1))))
	if ch != 1 {
		goto w
	}
	ci = *I(p.Add(a, v(u(c))+848))
	Fn9058(m, ci)
	a = m.M
w:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto e
n:
	aL = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aM {
		goto x
	}
	aN = *I(p.Add(a, u(g)))
	aO = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto c
b:
	cd = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = Fn15421(m, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto c
	}
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto c
g:
	a7 = *I(p.Add(a, u(f)))
	y = 0
	ae = Fn64572(m, a7, 128, y, y)
	a = m.M
	if ae == y {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 9349
y:
	o = 26
z:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[8]))), 0, 1))))
	if af == 47 {
		goto h
	}
	if af == 92 {
		goto h
	}
	z = -1
	ag = o + z
	if ag != z {
		o = ag
		goto z
	}
	A = z
A:
	a8 = *I(p.Add(a, u(f)))
	C = 0
	D = Fn64572(m, a8, 64, C, C)
	a = m.M
	if D == C {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 25 - A
	*I(p.Add(a, u(D))) = A + 513228
B:
	a9 = *I(p.Add(a, u(f)))
	E = 0
	F = Fn64572(m, a9, 256, E, E)
	a = m.M
	if F == E {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 20
	*I(p.Add(a, u(F))) = 165029
C:
	ah = *I(p.Add(a, v(u(c))+848))
	Fn15195(m, c+568, d+4, c+36)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto i
	}
	bb = *I(p.Add(a, v(u(c))+568))
	bc = i(*S(p.Add(a, v(u(c))+579)))
	*I(p.Add(a, v(u(c))+16)) = ah
	if bc < 0 {
		goto D
	}
	ai = c + 568
E:
	*I(p.Add(a, v(u(c))+20)) = ai
	bd = Fn9627(m, f, 11809, c+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto F
	}
	bm = i(*S(p.Add(a, v(u(c))+579)))
	if -1 < bm {
		goto G
	}
	bn = *I(p.Add(a, v(u(c))+568))
	bo = *I(p.Add(a, v(u(c))+576))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
G:
	bp = Fn9629(m, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	e = Fn15420(m, c+568)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	bs = Fn9639(m, e, 1495806, 37)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(c))+964))
	bu = Fn9478(m, G)
	a = m.M
	bv = Fn9639(m, bs, G, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn9639(m, bv, 1496865, 37)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(c))+968))
	bz = Fn9478(m, H)
	a = m.M
	bA = Fn9639(m, bx, H, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn9639(m, bA, 1498852, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1756, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 52, 4)))
	K = 1789
	L = 0
	q = -40
H:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[9]))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[10]))), 0, 4)))
	if K < N {
		goto j
	}
	if aj+N <= K {
		goto j
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	ak = 2
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG+(K-N)<<(uint(ak)%32)+L<<(uint(ak)%32))), 0, 4)))
	am = bH
I:
	bI = Fn7951(m, l3, am)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	O = e + 4
	Fn15195(m, c+48, O, c+36)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if an < 0 {
		goto J
	}
	ao = an
K:
	bM = *I(p.Add(a, v(u(c))+52))
	P = i(*S(p.Add(a, v(u(c))+59)))
	if P < 0 {
		goto L
	}
	ap = P
M:
	if -1 < P {
		goto N
	}
	bN = *I(p.Add(a, v(u(c))+48))
	bO = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
N:
	if u(ao+ap+-2) < 513 {
		goto k
	}
	h = Fn9646(m, c+48, 788145)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn15196(m, O, h)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto O
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bV {
		goto k
	}
	bW = *I(p.Add(a, u(h)))
	bX = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
k:
	base.MemoryFill(m, c+48, i(0), i(512))
	bY = *I(p.Add(a, u(l3)))
	bZ = i(*S(p.Add(a, v(u(l3))+11)))
	Fn15195(m, c+36, O, c+975)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *I(p.Add(a, v(u(c))+36))
	b2 = i(*S(p.Add(a, v(u(c))+47)))
	if b2 < 0 {
		goto P
	}
	aq = c + 36
Q:
	*I(p.Add(a, u(c))) = aq
	if bZ < 0 {
		goto R
	}
	ar = l3
S:
	b3 = Fn9423(m, c+48, 512, ar, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < b5 {
		goto T
	}
	b6 = *I(p.Add(a, v(u(c))+36))
	b7 = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
T:
	b8 = Fn7951(m, l3, c+48)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto s
h:
	A = o
	goto A
i:
	bj = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = Fn9629(m, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto b
D:
	ai = bb
	goto E
F:
	bf = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 579, 1))))
	if -1 < bg {
		goto U
	}
	bh = *I(p.Add(a, v(u(c))+568))
	bi = *I(p.Add(a, v(u(c))+576))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto i
a:
	ca = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = Fn15421(m, e)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto b
V:
	am = 433701
	goto I
j:
	al = q + 4
	if al != 0 {
		L = aj + L
		q = al
		goto H
	}
	goto V
J:
	ao = bK
	goto K
L:
	ap = bM
	goto M
O:
	bR = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bS {
		goto W
	}
	bT = *I(p.Add(a, u(h)))
	bU = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bT, bU&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
P:
	aq = b1
	goto Q
R:
	ar = bY
	goto S
}
func Fn43752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, c, ax, s, t, ay, T, az, aA, aB, aC, V, l, aD, W, aE i
	var aF, g, aG, X, aH, aI, aJ, aK, aL, aM, aN, aO, Y, Z, aP, aQ i
	var aR, aS, n, aT, aU, aa, aV, aW, d, aX, aY, aZ, ab, a0, a1, a2 i
	var a3, a4, f, a5, a6, w, ac, a7, x, ad, y, ae, a8, z, af, o i
	var ag, A, ah, C, a9, D, E, ba, F, G, ai, bb, bc, bd, aj, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, e, bs, bt i
	var bu, H, bv, bw, bx, by, bz, K, bA, bB, bC, bD, bE, bF, bG, L i
	var N, q, ak, O, bH, al, bI, am, an, bJ, bK, bL, ao, P, bM, ap i
	var bN, Q, aq, bO, bP, h, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, b1, b2, b3, ar, as, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd i
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, R, at, cn, au, av, co, cp i
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF i
	var r, cG, cH, cI, cJ, cK, cL, cM, cN j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aF, aQ, aS, aT, aV, a3, be, bl, bq, bD, bJ, b4, b9, cc, cf
	_, _, _, _, _, _ = cl, cr, ct, cz, cB, cE
	aw = m.G0
	c = aw - 976
	m.G0 = c
	ax = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ax+384)), 0, 4)))
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+924)), 0, 8))) = r
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+960)), 0, 1))) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 904, 4))) = t
	*I(p.Add(a, v(u(c))+876)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 916, 8))) = r
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+912)) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 964, 8))) = r
	*J(p.Add(a, v(u(c))+952)) = r
	T = *I(p.Add(a, k[11]))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 104, 4)))
	*I(p.Add(a, v(u(c))+908)) = az
	aA = Fn44920(m, c+876, T+72)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	Fn44921(m, c+876, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	V = 0
	*B(p.Add(a, v(u(c))+872)) = b(V)
	*I(p.Add(a, v(u(c))+868)) = V
	*I(p.Add(a, v(u(c))+864)) = 15060140
	*J(p.Add(a, v(u(c))+856)) = 0
	l = s + 3128
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aD&15 != 0 {
		goto l
	}
	W = 0
	aE = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if aE == W {
		goto m
	}
l:
	aF = Fn9547(m, l, 0)
	a = m.M
m:
	g = Fn9646(m, c+48, 452691)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	X = Fn26452(m, s+1264, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto n
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aM {
		goto o
	}
	aN = *I(p.Add(a, u(g)))
	aO = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
o:
	if X == 0 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if Z == 0 {
		goto f
	}
	aP = *I(p.Add(a, u(Y)))
	aQ = Fn28756(m, c+856, aP, Z, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
f:
	aS = Fn9550(m, l)
	a = m.M
	n = 0
	*I(p.Add(a, v(u(c))+852)) = n
	*I(p.Add(a, v(u(c))+848)) = n
	aT = Fn44923(m, c+876, c+852, n, n)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	aa = 0
	aV = Fn44923(m, l1, c+848, aa, aa)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	d = Fn15420(m, c+708)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	aY = Fn9639(m, d, 1497005, 30)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(c))+852))
	a0 = Fn9478(m, ab)
	a = m.M
	a1 = Fn9639(m, aY, ab, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = Fn9639(m, a1, 1498852, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	f = Fn9626(m, c+48)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = 0
	ac = Fn64572(m, a6, 65536, w, w)
	a = m.M
	if ac == w {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 2
p:
	a7 = *I(p.Add(a, u(f)))
	x = 0
	ad = Fn64572(m, a7, 2, x, x)
	a = m.M
	if ad == x {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 11809
q:
	y = 513253
r:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if ae == 47 {
		goto g
	}
	if ae == 92 {
		goto g
	}
	y = y + -1
	goto r
s:
	Fn9058(m, K)
	a = m.M
	Fn9058(m, H)
	a = m.M
	R = *I(p.Add(a, k[7]))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = R
	at = R + -12
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+cn)), 0, 4))) = au
	av = 9686584
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = av
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if -1 < co {
		goto t
	}
	cp = *I(p.Add(a, v(u(e))+36))
	cq = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, cp, cq&2147483647)
	a = m.M
t:
	*I(p.Add(a, v(u(e))+4)) = 9686480
	cr = Fn8423(m, e+8)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	ct = Fn8075(m, e+56)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = R
	cv = *I(p.Add(a, u(at)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+cv)), 0, 4))) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = av
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < cw {
		goto u
	}
	cx = *I(p.Add(a, v(u(d))+36))
	cy = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
u:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	cz = Fn8423(m, d+8)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto d
	}
	cB = Fn8075(m, d+56)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto d
	}
	cD = i(*B(p.Add(a, v(u(c))+872)))
	if cD != 1 {
		goto v
	}
	Fn9058(m, ai)
	a = m.M
v:
	cE = Fn44910(m, c+876)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto d
	}
	m.G0 = c + 976
	return
e:
	ck = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = Fn44910(m, c+876)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto d
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
d:
	return
c:
	ch = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 1))))
	if ci != 1 {
		goto w
	}
	cj = *I(p.Add(a, v(u(c))+856))
	Fn9058(m, cj)
	a = m.M
w:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto e
n:
	aI = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aJ {
		goto x
	}
	aK = *I(p.Add(a, u(g)))
	aL = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto c
b:
	ce = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cf = Fn15421(m, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto c
g:
	a8 = *I(p.Add(a, u(f)))
	z = 0
	af = Fn64572(m, a8, 128, z, z)
	a = m.M
	if af == z {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 9283
y:
	o = 26
z:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[8]))), 0, 1))))
	if ag == 47 {
		goto h
	}
	if ag == 92 {
		goto h
	}
	A = -1
	ah = o + A
	if ah != A {
		o = ah
		goto z
	}
	C = A
A:
	a9 = *I(p.Add(a, u(f)))
	D = 0
	E = Fn64572(m, a9, 64, D, D)
	a = m.M
	if E == D {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 25 - C
	*I(p.Add(a, u(E))) = C + 513228
B:
	ba = *I(p.Add(a, u(f)))
	F = 0
	G = Fn64572(m, ba, 256, F, F)
	a = m.M
	if G == F {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 27
	*I(p.Add(a, u(G))) = 165050
C:
	ai = *I(p.Add(a, v(u(c))+856))
	Fn15195(m, c+568, d+4, c+36)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto i
	}
	bc = *I(p.Add(a, v(u(c))+568))
	bd = i(*S(p.Add(a, v(u(c))+579)))
	*I(p.Add(a, v(u(c))+16)) = ai
	if bd < 0 {
		goto D
	}
	aj = c + 568
E:
	*I(p.Add(a, v(u(c))+20)) = aj
	be = Fn9627(m, f, 11809, c+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto F
	}
	bn = i(*S(p.Add(a, v(u(c))+579)))
	if -1 < bn {
		goto G
	}
	bo = *I(p.Add(a, v(u(c))+568))
	bp = *I(p.Add(a, v(u(c))+576))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
G:
	bq = Fn9629(m, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	e = Fn15420(m, c+568)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = Fn9639(m, e, 1495806, 37)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(c))+848))
	bv = Fn9478(m, H)
	a = m.M
	bw = Fn9639(m, bt, H, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn9639(m, bw, 1496865, 37)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(c))+852))
	bA = Fn9478(m, K)
	a = m.M
	bB = Fn9639(m, by, K, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn9639(m, bB, 1498852, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1756, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 52, 4)))
	L = 1789
	N = 0
	q = -40
H:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[9]))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[10]))), 0, 4)))
	if L < O {
		goto j
	}
	if ak+O <= L {
		goto j
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	al = 2
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH+(L-O)<<(uint(al)%32)+N<<(uint(al)%32))), 0, 4)))
	an = bI
I:
	bJ = Fn7951(m, l2, an)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	P = e + 4
	Fn15195(m, c+48, P, c+36)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ao < 0 {
		goto J
	}
	ap = ao
K:
	bN = *I(p.Add(a, v(u(c))+52))
	Q = i(*S(p.Add(a, v(u(c))+59)))
	if Q < 0 {
		goto L
	}
	aq = Q
M:
	if -1 < Q {
		goto N
	}
	bO = *I(p.Add(a, v(u(c))+48))
	bP = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
N:
	if ap+aq+-2 < 513 {
		goto k
	}
	h = Fn9646(m, c+48, 788145)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15196(m, P, h)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto O
	}
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bW {
		goto k
	}
	bX = *I(p.Add(a, u(h)))
	bY = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bX, bY&2147483647)
	a = m.M
k:
	base.MemoryFill(m, c+48, i(0), i(512))
	bZ = *I(p.Add(a, u(l2)))
	b0 = i(*S(p.Add(a, v(u(l2))+11)))
	Fn15195(m, c+36, P, c+975)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, v(u(c))+36))
	b3 = i(*S(p.Add(a, v(u(c))+47)))
	if b3 < 0 {
		goto P
	}
	ar = c + 36
Q:
	*I(p.Add(a, u(c))) = ar
	if b0 < 0 {
		goto R
	}
	as = l2
S:
	b4 = Fn9423(m, c+48, 512, as, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < b6 {
		goto T
	}
	b7 = *I(p.Add(a, v(u(c))+36))
	b8 = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
T:
	b9 = Fn7951(m, l2, c+48)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto s
h:
	C = o
	goto A
i:
	bk = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = Fn9629(m, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto b
D:
	aj = bc
	goto E
F:
	bg = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 579, 1))))
	if -1 < bh {
		goto U
	}
	bi = *I(p.Add(a, v(u(c))+568))
	bj = *I(p.Add(a, v(u(c))+576))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto i
a:
	cb = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cc = Fn15421(m, e)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto b
V:
	an = 433701
	goto I
j:
	am = q + 4
	if am != 0 {
		N = ak + N
		q = am
		goto H
	}
	goto V
J:
	ap = bL
	goto K
L:
	aq = bN
	goto M
O:
	bS = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bT {
		goto W
	}
	bU = *I(p.Add(a, u(h)))
	bV = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
P:
	ar = b2
	goto Q
R:
	as = bZ
	goto S
}
func Fn46372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, c, aN, aO, Z, aa, ab, ac, g, aP, aQ, aR, aS, aT, aU, aV i
	var ad, ae, A, af, ag, C, aW, aX, aY, aZ, a0, a1, a2, a3, D, ah i
	var ai, E, a4, a5, a6, a7, a8, a9, ba, bb, aj, ak, bc, bd, be, bf i
	var bg, F, q, bh, bi, G, d, r, bj, bk, bl, bm, bn, bo, bp, al i
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, s, bB, bC, bD, K i
	var L, am, bE, bF, bG, bH, bI, bJ, bK, an, bL, bM, bN, bO, bP, bQ i
	var ao, bR, ap, bS, bT, bU, aq, bV, bW, ar, bX, bY, N, bZ, as, b0 i
	var b1, at, b2, au, b3, av, b4, b5, aw, b6, O, b7, b8, b9, ca, cb i
	var cc, cd, ce, cf, cg, ax, P, ay, ch, ci, az, cj, Q, ck, cl, cm i
	var cn, co, cp, cq, cr, cs, R, ct, cu, cv, cw, cx, cy, cz, cA, cB i
	var cC, cD, cE, cF, aA, cG, t, aB, cH, aC, cI, w, cJ, T, cK, cL i
	var e, f, cM, cN, cO, cP, U, x, cQ, cR, aD, V, W, aE, y, k i
	var aF, l, cS, cT, aG, cU, X, aH, cV, cW, aI, z, n, aJ, o, cX i
	var cY, aK, cZ, Y, aL, c0 i
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd j
	_, _, _ = cn, cw, cM
	aM = m.G0
	c = aM - 160
	m.G0 = c
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 194, 1))))
	if aO&1 != 0 {
		goto p
	}
	Z = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(Z)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
q:
	m.G0 = c + 160
	return
b:
	cW = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = c + 36
	aI = c + 108
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if n == 0 {
		goto r
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if n == aJ {
		Y = n
		aL = z
		goto s
	}
	o = aJ + -12
t:
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+11)), 0, 1))))
	if -1 < cX {
		goto u
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, cY)
	a = m.M
u:
	if o != n {
		o = o + -12
		goto t
	}
	aK = *I(p.Add(a, u(aI)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	Y = cZ
	aL = aK
s:
	*I(p.Add(a, v(u(z))+4)) = n
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	Fn9018(m, Y, c0-Y)
	a = m.M
r:
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	return
p:
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = aa
	*J(p.Add(a, v(u(c))+36)) = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6456, 4)))
	ac = *I(p.Add(a, v(u(l2))+24))
	if ac == aa {
		goto i
	}
	g = Fn11138(m, c+112, ac)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	Fn46373(m, c+36, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto v
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aU {
		goto i
	}
	aV = *I(p.Add(a, u(g)))
	Fn9058(m, aV)
	a = m.M
i:
	if ab == 0 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if ae == 0 {
		goto e
	}
	A = ae
	af = ad
w:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4)))
	if ag == 0 {
		goto j
	}
	C = Fn11138(m, c+112, ag)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	Fn46373(m, c+36, C)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto x
	}
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < a1 {
		goto j
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, a2)
	a = m.M
j:
	a3 = *I(p.Add(a, u(A)))
	D = a3
y:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if ah == 0 {
		goto z
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 52, 4)))
	if ai == 0 {
		goto k
	}
	E = Fn11138(m, c+112, ai)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	Fn46373(m, c+36, E)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto A
	}
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < a9 {
		goto k
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, ba)
	a = m.M
k:
	bb = *I(p.Add(a, u(D)))
	D = bb
	goto y
v:
	aR = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aS {
		goto B
	}
	aT = *I(p.Add(a, u(g)))
	Fn9058(m, aT)
	a = m.M
B:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto b
e:
	bc = *I(p.Add(a, v(u(l2))+24))
	bd = *I(p.Add(a, v(u(l2))+144))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 140, 4)))
	bf = m.T0[be].(func(*base.Module, i, i) i)(m, bc, c+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf == 0 {
		goto C
	}
	V = 0
	W = 1
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(V)
	*B(p.Add(a, u(l0))) = b(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = c + 36
	aE = c + 112
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if k == 0 {
		goto D
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if k == aF {
		X = k
		aH = y
		goto E
	}
	l = aF + -12
F:
	cS = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+11)), 0, 1))))
	if -1 < cS {
		goto G
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, cT)
	a = m.M
G:
	if l != k {
		l = l + -12
		goto F
	}
	aG = *I(p.Add(a, u(aE)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	X = cU
	aH = aG
E:
	*I(p.Add(a, v(u(y))+4)) = k
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	Fn9018(m, X, cV-X)
	a = m.M
D:
	goto q
x:
	aY = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < aZ {
		goto H
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, a0)
	a = m.M
H:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto b
z:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if ak != 0 {
		A = ak
		af = aj
		goto w
	}
	goto e
A:
	a6 = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < a7 {
		goto I
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, a8)
	a = m.M
I:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto b
C:
	F = *I(p.Add(a, v(u(c))+36))
	q = *I(p.Add(a, v(u(c))+40))
	if F == q {
		goto J
	}
	if q-F != 12 {
		goto f
	}
	bh = *I(p.Add(a, v(u(l2))+24))
	if bh == 0 {
		goto f
	}
	bi = *I(p.Add(a, v(u(c))+32))
	if bi != 5 {
		goto f
	}
J:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(G)
	V = G
	W = G
	goto l
f:
	d = F
	r = 0
K:
	if d == q {
		aD = r
		goto L
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if bj < 0 {
		goto M
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = bk
	c4 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = c4
N:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if bp < 0 {
		goto O
	}
	al = c + 48
P:
	bq = *I(p.Add(a, v(u(l2))+144))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 140, 4)))
	bs = m.T0[br].(func(*base.Module, i, i) i)(m, al, c+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	if bs != 0 {
		goto Q
	}
	bu = *I(p.Add(a, v(u(c))+32))
	switch bu + -3 {
	case 0, 2:
		U = 0
		x = r
		goto m
	default:
	}
	bv = i(*S(p.Add(a, v(u(c))+59)))
	if bv < 0 {
		goto R
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = bw
	c5 = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = c5
S:
	bA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bA)
	s = *I(p.Add(a, v(u(l1))+1028))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = s
	base.MemoryFill(m, c+116, i(0), i(40))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = bB
	*I(p.Add(a, v(u(s))+184)) = c + 112
	*I(p.Add(a, v(u(c))+108)) = 0
	bC = Fn46967(m, s, c+64, c+108)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	K = 1
	L = 0
	if bC != 0 {
		e = K
		f = L
		goto c
	}
	am = *I(p.Add(a, v(u(c))+108))
	if am != 0 {
		goto T
	}
	bE = i(*S(p.Add(a, v(u(c))+75)))
	if bE < 0 {
		goto U
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = bF
	c6 = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+96)) = c6
V:
	bJ = *I(p.Add(a, v(u(c))+96))
	bK = i(*S(p.Add(a, v(u(c))+107)))
	if bK < 0 {
		goto W
	}
	an = c + 96
X:
	*I(p.Add(a, u(c))) = an
	Fn52178(m, 3510, 0, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto Y
	}
	cK = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < cK {
		e = K
		f = L
		goto c
	}
	cL = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, cL)
	a = m.M
	e = K
	f = L
c:
	cM = Fn46843(m, c+112)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	cO = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < cO {
		goto Z
	}
	cP = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, cP)
	a = m.M
Z:
	if e == 0 {
		U = f
		x = r
		goto m
	}
Q:
	U = 0
	x = 1
m:
	cQ = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < cQ {
		goto aa
	}
	cR = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, cR)
	a = m.M
aa:
	if U == 0 {
		d = d + 12
		r = x
		goto K
	}
	aD = x
L:
	V = base.B2i32(d != q)
	W = aD
	goto l
M:
	bl = *I(p.Add(a, u(d)))
	bm = *I(p.Add(a, v(u(d))+4))
	Fn16351(m, c+48, bl, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	goto N
g:
	e = 0
	f = T
	goto c
ab:
	cD = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < cD {
		goto ac
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, cE)
	a = m.M
ac:
	cF = 1
	*B(p.Add(a, u(l3))) = b(cF)
	aA = 0
	cG = *I(p.Add(a, v(u(c))+100))
	t = i(*S(p.Add(a, v(u(c))+107)))
	if t < aA {
		goto ad
	}
	aB = t
ae:
	switch aB {
	case 0:
		w = aA
		goto n
	case 1:
		goto af
	default:
	}
	w = 1
n:
	if -1 < t {
		T = w
		goto g
	}
	cJ = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, cJ)
	a = m.M
	T = w
	goto g
d:
	cA = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < cB {
		goto ag
	}
	cC = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, cC)
	a = m.M
ag:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto b
O:
	al = bo
	goto P
R:
	bx = *I(p.Add(a, v(u(c))+48))
	by = *I(p.Add(a, v(u(c))+52))
	Fn16351(m, c+64, bx, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto d
	}
	goto S
a:
	cv = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = Fn46843(m, c+112)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto d
	}
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if 0 <= cy {
		goto ah
	}
	cz = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, cz)
	a = m.M
ah:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto d
T:
	*I(p.Add(a, v(u(c))+92)) = 0
	*I(p.Add(a, v(u(c))+88)) = 5
	bP = Fn46338(m, l1, am, c+92)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ao = 1
	if bP != 0 {
		e = ao
		f = 0
		goto c
	}
	bR = *I(p.Add(a, v(u(c))+92))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 136, 4)))
	if ap == 0 {
		goto o
	}
	bS = *I(p.Add(a, v(u(c))+108))
	bT = m.T0[ap].(func(*base.Module, i, i) i)(m, bS, c+88)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto o
	}
	aq = *I(p.Add(a, v(u(c))+108))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV+-48)), 0, 4)))
	ar = aq + bW
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 20, 4)))
	N = m.T0[bY].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	as = 0
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if b1 < as {
		goto ai
	}
	at = N
aj:
	*I(p.Add(a, v(u(c))+16)) = at
	Fn52178(m, 3831, 0, c+16)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = ao
	f = as
	goto c
U:
	bG = *I(p.Add(a, v(u(c))+64))
	bH = *I(p.Add(a, v(u(c))+68))
	Fn16351(m, c+96, bG, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto V
W:
	an = bJ
	goto X
Y:
	bM = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < bN {
		goto ak
	}
	bO = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, bO)
	a = m.M
ak:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto a
o:
	au = 0
	b3 = *I(p.Add(a, v(u(c))+88))
	if b3 == 5 {
		T = au
		goto g
	}
	av = *I(p.Add(a, v(u(c))+108))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 60, 4)))
	aw = m.T0[b5].(func(*base.Module, i) i)(m, av)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	O = Fn11138(m, c+96, 263085)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 40, 4)))
	ca = m.T0[b9].(func(*base.Module, i, i) i)(m, aw, O)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto al
	}
	cf = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < cf {
		goto am
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn9058(m, cg)
	a = m.M
am:
	ax = 0
	if ca == ax {
		e = ax
		f = au
		goto c
	}
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = P
	*J(p.Add(a, v(u(c))+96)) = 0
	ay = *I(p.Add(a, v(u(c))+108))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 60, 4)))
	az = m.T0[ci].(func(*base.Module, i) i)(m, ay)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		R = P
		goto h
	}
	Q = Fn11138(m, c+76, 263085)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		R = P
		goto h
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 52, 4)))
	cn = m.T0[cm].(func(*base.Module, i, i, i) i)(m, az, Q, c+96)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto an
	}
	goto ab
ai:
	at = b0
	goto aj
al:
	cc = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < cd {
		goto ao
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn9058(m, ce)
	a = m.M
ao:
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto a
h:
	ct = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(R) {
		goto ap
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn9058(m, cu)
	a = m.M
ap:
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto a
an:
	cp = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 87, 1))))
	if -1 < cq {
		goto aq
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, cr)
	a = m.M
aq:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	R = cs
	goto h
af:
	cH = *I(p.Add(a, v(u(c))+96))
	if t < 0 {
		goto ar
	}
	aC = c + 96
as:
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	w = base.B2i32(cI&223 != 78)
	goto n
ad:
	aB = cG
	goto ae
ar:
	aC = cH
	goto as
}
func Fn49963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aS, c, af, r, aT, ag, ah, aU, d, aV, n, aW, aX, aY, s, aZ i
	var F, a0, ai, a1, a2, a3, a4, a5, aj, o, e, a6, a7, a8, G, a9 i
	var ba, ak, al, bb, bc, bd, t, be, am, bf, an, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, w, bp, f, K, bq, ao, br, ap, bs, bt, bu, bv i
	var bw, aq, q, bx, by, x, bz, y, bA, z, bB, ar, bC, as, bD, at i
	var L, N, O, au, av, aw, ax, ay, P, bE, bF, bG, bH, bI, A, bJ i
	var az, bK, aA, bL, bM, bN, bO, bP, g, Q, bQ, bR, bS, aB, bT, bU i
	var bV, bW, bX, bY, bZ, C, b0, aC, b1, aD, b2, b3, b4, b5, b6, k i
	var b7, b8, R, b9, ca, cb, aE, cc, cd, ce, cf, cg, ch, ci, D, cj i
	var aF, ck, aG, cl, cm, cn, co, cp, l, cq, cr, cs, ct, cu, cv, cw i
	var cx, cy, cz, cA, cB, cC, aH, cD, cE, cF, cG, cH, cI, cJ, E, cK i
	var aI, cL, aJ, cM, cN, cO, cP, cQ, cR, cS, aK, T, U, cT, V, aL i
	var cU, cV, aM, W, X, cW, Y, aN, cX, cY, aO, Z, aa, cZ, ab, aP i
	var c0, c1, aQ, ac, aR, ad, ae, c2, c3, c4, c5 i
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aT, aW, aZ, a3, be, bg, bz, bB, bE, bJ, bL, b0, b2, b7, cj, cl
	_, _, _, _, _, _ = cs, cx, cz, cK, cM, c4
	aS = m.G0
	c = aS - 176
	m.G0 = c
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))))
	aT = base.B2i32(r < 0)
	if r < 0 {
		goto o
	}
	ag = r
p:
	if ag == 0 {
		goto q
	}
	ah = l1 + 28
	if r < 0 {
		goto r
	}
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c6
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = aU
d:
	m.G0 = c + 176
	return
a:
	c3 = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c4 = Fn23160(m, d)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	{
		m.ExcTag = u(c3)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
b:
	return
s:
	bn = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bn {
		goto t
	}
	bo = *I(p.Add(a, u(e)))
	Fn9058(m, bo)
	a = m.M
t:
	w = c + 12
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	f = bp
e:
	if f != l1+56 {
		goto u
	}
	K = c + 12
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	g = bq
f:
	if g != l1+80 {
		goto v
	}
	Q = c + 12
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	k = bQ
g:
	if k != l1+104 {
		goto w
	}
	b7 = Fn9639(m, n, 1475707, 2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	R = c + 12
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	l = b9
h:
	if l != l1+128 {
		goto x
	}
	cq = 0
	cr = i(*B(p.Add(a, base.MemoryEA(m, 0, 18389768, 1))))
	if cr == cq {
		goto y
	}
	cs = Fn9639(m, n, 1493240, 15)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
y:
	Fn23159(m, l0, d+12, c+8)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = 10274716
	*I(p.Add(a, u(d))) = 10274676
	*I(p.Add(a, v(u(d))+12)) = 10275044
	*I(p.Add(a, v(u(d))+8)) = 10274696
	cv = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < cv {
		goto z
	}
	cw = *I(p.Add(a, v(u(d))+44))
	Fn9058(m, cw)
	a = m.M
z:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	cx = Fn8423(m, d+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn8075(m, d+64)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto d
r:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	Fn16351(m, l0, bl, af)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto d
q:
	d = Fn23158(m, c+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	n = d + 8
	aW = Fn9639(m, n, 1534944, 13)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(l1))+8))
	s = i(*S(p.Add(a, v(u(l1))+15)))
	aZ = base.B2i32(s < 0)
	if s < 0 {
		goto A
	}
	F = s
B:
	if F == 0 {
		goto C
	}
	a0 = *I(p.Add(a, v(u(l1))+4))
	if s < 0 {
		goto D
	}
	ai = l1 + 4
E:
	a1 = Fn9639(m, n, ai, F)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn9639(m, a1, 1409169, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
C:
	a5 = *I(p.Add(a, v(u(l1))+20))
	aj = i(*S(p.Add(a, v(u(l1))+27)))
	if aj < 0 {
		goto F
	}
	o = aj
G:
	e = Fn48049(m, c+8, o+2, c+175)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if a8 < 0 {
		goto H
	}
	G = e
I:
	if o == 0 {
		goto i
	}
	if o == 0 {
		goto i
	}
	a9 = *I(p.Add(a, v(u(l1))+16))
	ba = i(*S(p.Add(a, v(u(l1))+27)))
	if ba < 0 {
		goto J
	}
	ak = l1 + 16
K:
	base.MemoryCopy(m, G, ak, o)
i:
	al = G + o
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 2, 1))) = b(bb)
	bc = 2600
	*H(p.Add(a, u(al))) = h(bc)
	bd = *I(p.Add(a, u(e)))
	t = i(*S(p.Add(a, v(u(e))+11)))
	be = base.B2i32(t < 0)
	if t < 0 {
		goto L
	}
	am = e
M:
	bf = *I(p.Add(a, v(u(e))+4))
	if t < 0 {
		goto N
	}
	an = t
O:
	bg = Fn9639(m, n, am, an)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto P
	}
	goto s
o:
	ag = af
	goto p
A:
	F = aY
	goto B
D:
	ai = a0
	goto E
F:
	o = a5
	goto G
H:
	G = a7
	goto I
J:
	ak = a9
	goto K
P:
	bi = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bj {
		goto Q
	}
	bk = *I(p.Add(a, u(e)))
	Fn9058(m, bk)
	a = m.M
Q:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto a
L:
	am = bd
	goto M
N:
	an = bf
	goto O
R:
	c0 = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < c0 {
		goto S
	}
	c1 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, c1)
	a = m.M
S:
	aQ = *I(p.Add(a, v(u(f))+4))
	if aQ == 0 {
		goto T
	}
	ac = aQ
U:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if aR != 0 {
		ac = aR
		goto U
	}
	f = ac
	goto e
u:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = ao
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 31, 1))))
	if br < 0 {
		goto V
	}
	ap = 20
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(f+ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = c8
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 4))) = bs
	aq = ao
W:
	q = *I(p.Add(a, v(u(l1))+52))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if aq != bx {
		goto j
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	bz = base.B2i32(x < 0)
	if x < 0 {
		goto X
	}
	y = x
Y:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 31, 1))))
	bB = base.B2i32(z < 0)
	if z < 0 {
		goto Z
	}
	ar = z
aa:
	if y != ar {
		goto j
	}
	bC = *I(p.Add(a, v(u(c))+12))
	if x < 0 {
		goto ab
	}
	as = w
ac:
	bD = *I(p.Add(a, v(u(q))+20))
	if z < 0 {
		goto ad
	}
	at = q + 20
ae:
	L = 0
	if y == L {
		P = L
		goto k
	}
	N = as
	O = at
	au = y
af:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if av != aw {
		goto ag
	}
	ax = 1
	ay = au + -1
	if ay != 0 {
		N = N + ax
		O = O + ax
		au = ay
		goto af
	}
	P = L
k:
	if P == 0 {
		goto ah
	}
j:
	bE = Fn9639(m, n, 9330612, 2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
ah:
	bG = Fn9639(m, n, 1555544, 2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	bJ = base.B2i32(A < 0)
	if A < 0 {
		goto ai
	}
	az = w
aj:
	bK = *I(p.Add(a, v(u(c))+16))
	if A < 0 {
		goto ak
	}
	aA = A
al:
	bL = Fn9639(m, bG, az, aA)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	goto R
V:
	bt = *I(p.Add(a, v(u(f))+20))
	bu = *I(p.Add(a, v(u(f))+24))
	Fn16351(m, w, bt, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(c))+8))
	aq = bw
	goto W
c:
	bN = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bO {
		goto am
	}
	bP = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bP)
	a = m.M
am:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto a
X:
	y = by
	goto Y
Z:
	ar = bA
	goto aa
ab:
	as = bC
	goto ac
ad:
	at = bD
	goto ae
ag:
	P = av - aw
	goto k
ai:
	az = bI
	goto aj
ak:
	aA = bK
	goto al
an:
	cX = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < cX {
		goto ao
	}
	cY = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cY)
	a = m.M
ao:
	aO = *I(p.Add(a, v(u(g))+4))
	if aO != 0 {
		goto ap
	}
	Z = g
aq:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if base.B2i32(Z == cZ) == 0 {
		Z = aa
		goto aq
	}
	g = aa
	goto f
v:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bR
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 31, 1))))
	if bS < 0 {
		goto ar
	}
	aB = 20
	da = *J(p.Add(a, base.MemoryEA(m, v(u(g+aB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = da
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aB)), 0, 4))) = bT
as:
	bX = Fn9639(m, n, 1555542, 4)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto l
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	b0 = base.B2i32(C < 0)
	if C < 0 {
		goto at
	}
	aC = K
au:
	b1 = *I(p.Add(a, v(u(c))+16))
	if C < 0 {
		goto av
	}
	aD = C
aw:
	b2 = Fn9639(m, bX, aC, aD)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto l
	}
	goto an
ar:
	bU = *I(p.Add(a, v(u(g))+20))
	bV = *I(p.Add(a, v(u(g))+24))
	Fn16351(m, K, bU, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto as
l:
	b4 = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < b5 {
		goto ax
	}
	b6 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, b6)
	a = m.M
ax:
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto a
at:
	aC = bZ
	goto au
av:
	aD = b1
	goto aw
ay:
	cU = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < cU {
		goto az
	}
	cV = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cV)
	a = m.M
az:
	aM = *I(p.Add(a, v(u(k))+4))
	if aM != 0 {
		goto aA
	}
	W = k
aB:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if base.B2i32(W == cW) == 0 {
		W = X
		goto aB
	}
	k = X
	goto g
w:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = ca
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 31, 1))))
	if cb < 0 {
		goto aC
	}
	aE = 20
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(k+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = dc
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(k+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aE)), 0, 4))) = cc
aD:
	cg = Fn9639(m, n, 1555542, 4)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto m
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	cj = base.B2i32(D < 0)
	if D < 0 {
		goto aE
	}
	aF = Q
aF:
	ck = *I(p.Add(a, v(u(c))+16))
	if D < 0 {
		goto aG
	}
	aG = D
aH:
	cl = Fn9639(m, cg, aF, aG)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto m
	}
	goto ay
aC:
	cd = *I(p.Add(a, v(u(k))+20))
	ce = *I(p.Add(a, v(u(k))+24))
	Fn16351(m, Q, cd, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto aD
m:
	cn = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < co {
		goto aI
	}
	cp = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cp)
	a = m.M
aI:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto a
aE:
	aF = ci
	goto aF
aG:
	aG = ck
	goto aH
x:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = cB
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 31, 1))))
	if cC < 0 {
		goto aJ
	}
	aH = 20
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l+aH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = de
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aH)), 0, 4))) = cD
aK:
	cH = Fn9639(m, n, 1555618, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto n
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	cK = base.B2i32(E < 0)
	if E < 0 {
		goto aL
	}
	aI = R
aM:
	cL = *I(p.Add(a, v(u(c))+16))
	if E < 0 {
		goto aN
	}
	aJ = E
aO:
	cM = Fn9639(m, cH, aI, aJ)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto n
	}
	cR = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < cR {
		goto aP
	}
	cS = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cS)
	a = m.M
aP:
	aK = *I(p.Add(a, v(u(l))+4))
	if aK != 0 {
		goto aQ
	}
	T = l
aR:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if base.B2i32(T == cT) == 0 {
		T = U
		goto aR
	}
	l = U
	goto h
aJ:
	cE = *I(p.Add(a, v(u(l))+20))
	cF = *I(p.Add(a, v(u(l))+24))
	Fn16351(m, R, cE, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aK
n:
	cO = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < cP {
		goto aS
	}
	cQ = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cQ)
	a = m.M
aS:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
aL:
	aI = cJ
	goto aM
aN:
	aJ = cL
	goto aO
aQ:
	V = aK
aT:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if aL != 0 {
		V = aL
		goto aT
	}
	l = V
	goto h
aA:
	Y = aM
aU:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aN != 0 {
		Y = aN
		goto aU
	}
	k = Y
	goto g
ap:
	ab = aO
aV:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aP != 0 {
		ab = aP
		goto aV
	}
	g = ab
	goto f
T:
	ad = f
aW:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if base.B2i32(ad == c2) == 0 {
		ad = ae
		goto aW
	}
	f = ae
	goto e
}
func Fn51906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bX, c, s, bY, bZ, b0, b1, b2, C, D, aB, aC, aD, b3, U, aE i
	var b4, aF, b5, b6, b7, q, b8, b9, d, aG, aH, aI, e, ca, cb, V i
	var cc, cd, ce, E, l, F, cf, cg, ch, G, K, ci, cj, ck, L, W i
	var N, cl, cm, cn, O, co, cp, cq, cr, P, cs, ct, cu, cv, aJ, cw i
	var cx, X, cy, cz, cA, cB, cC, aK, cD, cE, aL, cF, aM, cG, cH, cI i
	var cJ, cK, cL, Y, cM, cN, cO, cP, cQ, cR, cS, Z, cT, cU, cV, cW i
	var cX, aa, cY, cZ, c0, c1, c2, ab, c3, c4, c5, c6, c7, c8, c9, da i
	var db, aN, aO, Q, dc, aP, aQ, aR, aS, aT, aU, aV, aW, aX, dd, de i
	var aY, df, dg, dh, di, dj, g, dk, dl, w, aZ, a0, dm, dn, do, dp i
	var dq, R, dr, a1, ds, a2, ac, ad, a3, a4, a5, a6, a7, a8, a9, dt i
	var du, ba, dv, dw, ae, dx, dy, dz, dA, af, ag, bb, bc, bd, be, bf i
	var bg, dB, dC, dD, ah, bh, bi, ai, z, f, aj, ak, bj, dE, bk, bl i
	var bm, al, bn, bo, bp, bq, br, bs, bt, dF, bu, bv, dG, bw, bx, by i
	var am, bz, bA, bB, bC, bD, bE, dH, dI, dJ, dK, A, r, dL, dM, dN i
	var an, dO, dP, dQ, dR, dS, bF, dT, dU, bG, n, dV, x, dW, o, dX i
	var dY, ao, bH, dZ, ap, bI, t, bJ, aq, d0, d1, d2, bK, y, d3, ar i
	var as, d4, d5, at, bL, T, bM, au, bN, av, d6, aw, ax, d7, ay, az i
	var d8, d9, bO, ea, eb, bP, ec, ed, aA, ee, ef, eg, eh, ei, ej, bQ i
	var bR, bS, ek, el, em, en, eo, ep, eq, er, bT, es, et i
	var eu, bU, ev, ew, ex, ey, ez, bV, bW, eA j
	_, _, _, _, _ = dc, dr, ek, en, ep
	bX = m.G0
	c = bX - 64
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	Fn51909(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	b1 = *I(p.Add(a, u(s)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D == 0 {
		goto j
	}
	aB = D + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aD = 0
	*I(p.Add(a, u(D))) = aD
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4))) = b3 - aB
	if aC == aD {
		goto j
	}
	U = aC
q:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Fn9058(m, U)
	a = m.M
	if aE != 0 {
		U = aE
		goto q
	}
j:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 52, 4)))
	eu = m.T0[b6].(func(*base.Module, i) j)(m, aF)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = eu
	q = Fn51920(m, b4, c+32)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	b9 = *I(p.Add(a, u(s)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	aH = *I(p.Add(a, v(u(d))+1752))
	aI = *I(p.Add(a, v(u(d))+1736))
	bU = *J(p.Add(a, v(u(d))+1432))
	e = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 0
	Fn23153(m, e, c+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	Fn23154(m, d, e, c+16)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	V = Fn23081(m, e)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	*I(p.Add(a, v(u(d))+1736)) = cd
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, v(u(d))+1752)) = ce
	E = 1
	l = *I(p.Add(a, v(u(d))+1736))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if l == F {
		G = E
		goto f
	}
	if F == 0 {
		G = 1
		goto f
	}
	if F == 15060140 {
		G = 1
		goto f
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	ch = Fn9471(m, cf, cg)
	a = m.M
	G = base.B2i32(l == 15060140) | base.B2i32(ch == 0)
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6332, 1))) = b(G)
	K = *I(p.Add(a, v(u(d))+1752))
	if l == K {
		L = E
		goto g
	}
	if K == 0 {
		L = E
		goto g
	}
	if K == 15060140 {
		L = E
		goto g
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	ck = Fn9471(m, ci, cj)
	a = m.M
	L = base.B2i32(l == 15060140) | base.B2i32(ck == 0)
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6333, 1))) = b(L)
	W = 1
	N = *I(p.Add(a, v(u(d))+1732))
	if l == N {
		O = W
		goto h
	}
	if N == 0 {
		O = W
		goto h
	}
	if N == 15060140 {
		O = W
		goto h
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	cn = Fn9471(m, cl, cm)
	a = m.M
	O = base.B2i32(l == 15060140) | base.B2i32(cn == 0)
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6334, 1))) = b(O)
	co = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 60, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, e)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 27, 1))))
	cs = *I(p.Add(a, v(u(q))+20))
	ct = *I(p.Add(a, v(u(q))+16))
	cu = *I(p.Add(a, u(e)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu+-48)), 0, 4)))
	aJ = e + cv
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 20, 4)))
	X = m.T0[cx].(func(*base.Module, i) i)(m, aJ)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	cA = *I(p.Add(a, u(X)))
	cB = *I(p.Add(a, u(e)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB+-48)), 0, 4)))
	aK = e + cC
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 20, 4)))
	aL = m.T0[cE].(func(*base.Module, i) i)(m, aK)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(aL)), 11, 1))))
	cG = *I(p.Add(a, v(u(aL))+4))
	cH = *I(p.Add(a, u(e)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 120, 4)))
	ev = m.T0[cI].(func(*base.Module, i) j)(m, e)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *I(p.Add(a, u(e)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 80, 4)))
	Y = m.T0[cL].(func(*base.Module, i) i)(m, e)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 11, 1))))
	cO = *I(p.Add(a, u(Y)))
	cP = i(*S(p.Add(a, v(u(c))+27)))
	cQ = *I(p.Add(a, v(u(c))+16))
	cR = *I(p.Add(a, u(e)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 64, 4)))
	Z = m.T0[cS].(func(*base.Module, i) i)(m, e)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 11, 1))))
	cV = *I(p.Add(a, u(Z)))
	cW = *I(p.Add(a, u(e)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 128, 4)))
	aa = m.T0[cX].(func(*base.Module, i) i)(m, e)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	c0 = *I(p.Add(a, u(aa)))
	c1 = *I(p.Add(a, u(e)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 132, 4)))
	ab = m.T0[c2].(func(*base.Module, i) i)(m, e)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	c5 = *I(p.Add(a, u(ab)))
	c6 = *I(p.Add(a, u(e)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 164, 4)))
	ew = m.T0[c7].(func(*base.Module, i, i) j)(m, e, 1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *I(p.Add(a, u(e)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 172, 4)))
	ex = m.T0[da].(func(*base.Module, i, i) j)(m, e, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aN = 1
	if cq == aN {
		goto r
	}
	aO = 2
s:
	Q = q + 16
	dc = base.B2i32(P < 0)
	if P < 0 {
		goto t
	}
	aP = Q
u:
	if P < 0 {
		goto v
	}
	aQ = P
w:
	if cz < 0 {
		goto x
	}
	aR = X
y:
	if aM < 0 {
		goto z
	}
	aS = aM
A:
	if cN < 0 {
		goto B
	}
	aT = Y
C:
	if cP < 0 {
		goto D
	}
	aU = c + 16
E:
	if cU < 0 {
		goto F
	}
	aV = Z
G:
	if cZ < 0 {
		goto H
	}
	aW = aa
I:
	if c4 < 0 {
		goto J
	}
	aX = ab
K:
	dd = Fn23085(m, d, aO, aP, aQ, aR, aS, c+60, ev, aT, aU, aV, c+32, aW, aX, ew, ex, V)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(c))+60))
	if aY == 0 {
		goto L
	}
	Fn23201(m, aY)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
L:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	if dd == 0 {
		goto M
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4)))
	a0 = base.B2i32(dk == 1064)
N:
	dm = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < dm {
		goto O
	}
	dn = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, dn)
	a = m.M
O:
	*I(p.Add(a, v(u(d))+1764)) = aG
	*I(p.Add(a, v(u(d))+1752)) = aH
	*I(p.Add(a, v(u(d))+1736)) = aI
	*J(p.Add(a, v(u(d))+1432)) = bU
	if a0 == 0 {
		goto l
	}
	do = i(*B(p.Add(a, k[12])))
	if do != 0 {
		goto c
	}
	dp = *I(p.Add(a, base.MemoryEA(m, 0, 18385920, 4)))
	if 80399 < u(dp) {
		goto c
	}
	dq = *I(p.Add(a, v(u(q))+20))
	R = i(*S(p.Add(a, v(u(q))+27)))
	dr = base.B2i32(R < 0)
	if R < 0 {
		goto P
	}
	a1 = R
Q:
	if a1 != 3 {
		goto c
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if R < 0 {
		goto R
	}
	a2 = Q
S:
	ac = a2
	ad = 100811
	a3 = 3
T:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if a4 != a5 {
		goto U
	}
	a6 = 1
	a7 = a3 + -1
	if a7 != 0 {
		ac = ac + a6
		ad = ad + a6
		a3 = a7
		goto T
	}
	a8 = 0
V:
	if a8 != 0 {
		goto c
	}
	a9 = *I(p.Add(a, u(l1)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt+-48)), 0, 4)))
	ba = a9 + du
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 20, 4)))
	ae = m.T0[dw].(func(*base.Module, i) i)(m, ba)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	dy = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
	if -1 < dy {
		goto c
	}
	dz = *I(p.Add(a, v(u(ae))+4))
	if dz != 11 {
		goto c
	}
	dA = *I(p.Add(a, u(ae)))
	af = dA
	ag = 166460
	bb = 11
W:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if bc != bd {
		goto X
	}
	be = 1
	bf = bb + -1
	if bf != 0 {
		af = af + be
		ag = ag + be
		bb = bf
		goto W
	}
	bg = 0
Y:
	if bg != 0 {
		goto c
	}
	dB = 0
	dC = *I(p.Add(a, base.MemoryEA(m, 0, 18389932, 4)))
	dD = i(*S(p.Add(a, base.MemoryEA(m, 0, 18389943, 1))))
	if dD < dB {
		goto Z
	}
	ah = 18389932
aa:
	bh = 791023
	bi = i(*S(p.Add(a, base.MemoryEA(m, 791023, 0, 1))))
	ai = bi & 255
	if ai != 0 {
		goto ab
	}
	r = ah
d:
	if r == 0 {
		goto c
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	dM = 0
	dN = *I(p.Add(a, k[13]))
	*I(p.Add(a, k[13])) = dN + -1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 8, 4)))
	if an == dM {
		goto ac
	}
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = dO + -1
ac:
	dP = i(*S(p.Add(a, k[14])))
	if -1 < dP {
		goto ad
	}
	dQ = 0
	*I(p.Add(a, k[15])) = dQ
	dR = *I(p.Add(a, k[16]))
	bF = dR
ae:
	dT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))) = b(dT)
	dU = *I(p.Add(a, u(s)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 8964, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if dV != 3 {
		goto af
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 600, 4))) = x
	*I(p.Add(a, v(u(n))+588)) = x
	*B(p.Add(a, v(u(n))+76)) = b(x)
	*H(p.Add(a, v(u(n))+68)) = h(x)
	bW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 608, 8))) = bW
	*I(p.Add(a, v(u(n))+72)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(n+616)), 0, 8))) = bW
	*I(p.Add(a, base.MemoryEA(m, v(u(n+624)), 0, 4))) = x
af:
	dW = 0
	*B(p.Add(a, v(u(bG))+v(k[17]))) = b(dW)
l:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 0, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	et = *I(p.Add(a, u(bT)))
	m.G0 = c + 64
	return base.B2i32(es < et)
b:
	return 0
k:
	dj = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = aG
	*I(p.Add(a, v(u(d))+1752)) = aH
	*I(p.Add(a, v(u(d))+1736)) = aI
	*J(p.Add(a, v(u(d))+1432)) = bU
	{
		m.ExcTag = u(dj)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto b
a:
	dg = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < dh {
		goto ag
	}
	di = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, di)
	a = m.M
ag:
	{
		m.ExcTag = u(dg)
		m.ExcVals[0] = v(ey)
		m.ExcPending = 1
	}
	goto k
r:
	aO = aN
	goto s
t:
	aP = ct
	goto u
v:
	aQ = cs
	goto w
x:
	aR = cA
	goto y
z:
	aS = cG
	goto A
B:
	aT = cO
	goto C
D:
	aU = cQ
	goto E
F:
	aV = cV
	goto G
H:
	aW = c0
	goto I
J:
	aX = c5
	goto K
M:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if dl != 3 {
		goto ah
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4))) = w
	*I(p.Add(a, v(u(g))+588)) = w
	*B(p.Add(a, v(u(g))+76)) = b(w)
	*H(p.Add(a, v(u(g))+68)) = h(w)
	bV = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 608, 8))) = bV
	*I(p.Add(a, v(u(g))+72)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(g+616)), 0, 8))) = bV
	*I(p.Add(a, base.MemoryEA(m, v(u(g+624)), 0, 4))) = w
ah:
	aZ = 0
	*B(p.Add(a, v(u(d))+v(k[17]))) = b(aZ)
	a0 = aZ
	goto N
c:
	o = Fn9626(m, c+32)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ao = 0
	bH = Fn64572(m, dY, 65536, ao, ao)
	a = m.M
	if bH == ao {
		goto ai
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 8))) = 1
ai:
	dZ = *I(p.Add(a, u(o)))
	ap = 0
	bI = Fn64572(m, dZ, 2, ap, ap)
	a = m.M
	if bI == ap {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8))) = 13235
aj:
	t = 46
ak:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[18]))), 0, 1))))
	if bJ == 47 {
		goto m
	}
	if bJ == 92 {
		goto m
	}
	t = t + -1
	goto ak
P:
	a1 = dq
	goto Q
R:
	a2 = ds
	goto S
U:
	a8 = a4 - a5
	goto V
X:
	bg = bc - bd
	goto Y
Z:
	ah = dC
	goto aa
ab:
	z = 0
	f = Fn9469(m, ah, bi)
	a = m.M
	if f == z {
		A = z
		goto e
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, 791023, 1, 1))))
	if aj != 0 {
		goto al
	}
	r = f
	goto d
e:
	r = A
	goto d
al:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if ak == 0 {
		A = z
		goto e
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, 791023, 2, 1))))
	if bj != 0 {
		goto am
	}
	dE = i(*B(p.Add(a, u(f))))
	bk = 8
	bl = dE<<(uint(bk)%32) | ak
	bm = ai<<(uint(bk)%32) | aj
	if bl != bm {
		goto an
	}
	r = f
	goto d
am:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	if bt == 0 {
		A = z
		goto e
	}
	dF = i(*B(p.Add(a, base.MemoryEA(m, 791023, 3, 1))))
	if dF != 0 {
		goto ao
	}
	bu = 8
	bv = 16
	dG = i(*B(p.Add(a, u(f))))
	bw = 24
	bx = bt<<(uint(bu)%32) | ak<<(uint(bv)%32) | dG<<(uint(bw)%32)
	by = aj<<(uint(bv)%32) | ai<<(uint(bw)%32) | bj<<(uint(bu)%32)
	if bx != by {
		goto ap
	}
	r = f
	goto d
an:
	al = f
	bn = bl
aq:
	bo = al + 1
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(al+2)), 0, 1))))
	bq = bp & 255
	if bq == 0 {
		goto ar
	}
	br = bn<<8&65280 | bq
	if br != bm {
		al = bo
		bn = br
		goto aq
	}
ar:
	if bp&255 != 0 {
		goto as
	}
	bs = 0
at:
	r = bs
	goto d
as:
	bs = bo
	goto at
ao:
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	if dH == 0 {
		A = z
		goto e
	}
	dI = i(*B(p.Add(a, base.MemoryEA(m, 791023, 4, 1))))
	if dI != 0 {
		goto au
	}
	dJ = Fn9490(m, f, bh)
	a = m.M
	r = dJ
	goto d
ap:
	am = f
	bz = bx
av:
	bA = am + 1
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+3)), 0, 1))))
	bC = bB & 255
	if bC == 0 {
		goto aw
	}
	bD = (bz | bC) << 8
	if bD != by {
		am = bA
		bz = bD
		goto av
	}
aw:
	if bB&255 != 0 {
		goto ax
	}
	bE = 0
ay:
	r = bE
	goto d
ax:
	bE = bA
	goto ay
au:
	dK = Fn9491(m, f, bh)
	a = m.M
	A = dK
	goto e
ad:
	dS = 0
	*B(p.Add(a, k[14])) = b(dS)
	bF = 18389932
	goto ae
m:
	aq = 0
	if j(1)<<(uint(base.I64_extend_i32_u(t+-3))%64)&309506080768 == 0 {
		y = aq
		goto i
	}
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[19]))), 0, 1))))
	if d0 != 112 {
		y = aq
		goto i
	}
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[20]))), 0, 1))))
	if d1 != 108 {
		y = aq
		goto i
	}
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[21]))), 0, 1))))
	if d2 == 95 {
		goto az
	}
	bK = 0
aA:
	y = bK
i:
	if y == 0 {
		goto n
	}
	d3 = *I(p.Add(a, u(o)))
	ar = 0
	as = Fn64572(m, d3, 512, ar, ar)
	a = m.M
	if as == ar {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = y
	d4 = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = d4
n:
	d5 = *I(p.Add(a, u(o)))
	at = 0
	bL = Fn64572(m, d5, 128, at, at)
	a = m.M
	if bL == at {
		goto aB
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 8))) = 1035
aB:
	T = 42
aC:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+i(k[21]))), 0, 1))))
	if bM == 47 {
		goto o
	}
	if bM == 92 {
		goto o
	}
	au = -1
	bN = T + au
	if bN != au {
		T = bN
		goto aC
	}
	av = au
aD:
	d6 = *I(p.Add(a, u(o)))
	aw = 0
	ax = Fn64572(m, d6, 64, aw, aw)
	a = m.M
	if ax == aw {
		goto aE
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4))) = 41 - av
	*I(p.Add(a, u(ax))) = av + 507855
aE:
	d7 = *I(p.Add(a, u(o)))
	ay = 0
	az = Fn64572(m, d7, 256, ay, ay)
	a = m.M
	if az == ay {
		goto aF
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = 10
	*I(p.Add(a, u(az))) = 1466707
aF:
	d8 = *I(p.Add(a, v(u(q))+16))
	d9 = i(*S(p.Add(a, v(u(q))+27)))
	bO = *I(p.Add(a, u(l1)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ea+-48)), 0, 4)))
	bP = bO + eb
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 20, 4)))
	aA = m.T0[ed].(func(*base.Module, i) i)(m, bP)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto p
	}
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	eg = i(*S(p.Add(a, base.MemoryEA(m, v(u(aA)), 11, 1))))
	eh = 0
	ei = *I(p.Add(a, base.MemoryEA(m, 0, 18389932, 4)))
	ej = i(*S(p.Add(a, base.MemoryEA(m, 0, 18389943, 1))))
	if d9 < eh {
		goto aG
	}
	bQ = Q
aH:
	*I(p.Add(a, v(u(c))+4)) = bQ
	*I(p.Add(a, u(c))) = 394350
	if ej < 0 {
		goto aI
	}
	bR = 18389932
aJ:
	*I(p.Add(a, v(u(c))+12)) = bR
	if eg < 0 {
		goto aK
	}
	bS = aA
aL:
	*I(p.Add(a, v(u(c))+8)) = bS
	ek = Fn9627(m, o, 13235, c)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto p
	}
	ep = Fn9629(m, o)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto b
	}
	goto l
az:
	bK = 305676
	goto aA
p:
	em = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	en = Fn9629(m, o)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto b
	}
	{
		m.ExcTag = u(em)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto b
o:
	av = T
	goto aD
aG:
	bQ = d8
	goto aH
aI:
	bR = ei
	goto aJ
aK:
	bS = ef
	goto aL
}
func Fn54211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, ap, b, aq, O, ar, P, as, at, au, x, f, av, aw, ax, ay i
	var az, aA, aB, aC, Q, aD, R, T, aE, aF, V, W, D, e, E, g i
	var X, Y, Z, aa, y, z, ab, ac, aG, h, aH, aI, aJ, aK, aL, aM i
	var aN, aO, ad, ae, F, aP, G, H, K, aQ, aR, k, aS, c, aT, l i
	var aU, aV, aW, aX, aY, n, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, af, bc, bd, be, bf, bg, bh, o, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, q, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, r, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, bY, s, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, b7, d, b8, ag, t, b9, ca, cb, cc, cd, ah, ce, cf, cg, ch i
	var ai, aj, ci, ak, al, cj, ck, cl, cm, cn, co, A, am, cp, w, cq i
	var an, cr, cs, ct, ao, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE i
	var cF, cG, cH, L, cI, cJ, cK, N i
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ j
	_ = cf
	C = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = C
	*I(p.Add(a, v(u(b))+80)) = 5966
	*I(p.Add(a, v(u(b))+76)) = 517148
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 100, 4)))
	cL = *J(p.Add(a, v(u(b))+76))
	*J(p.Add(a, v(u(b))+8)) = cL
	O = Fn59087(m, l1, aq, C, -1, b+8, b+92)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	P = Fn48446(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+-60)), 0, 4)))
	x = P + au
	f = Fn11138(m, b+16, 927083)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 28, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, x, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto m
	}
	Q = ay + 2
	if Q == 0 {
		R = C
		goto n
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(O+Q<<2)), 8, 4)))
	R = aD & 268435455
n:
	T = l1 + R
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aE {
		goto o
	}
	aF = *I(p.Add(a, u(f)))
	Fn9058(m, aF)
	a = m.M
o:
	V = 11153792
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if W != 0 {
		goto p
	}
	ab = V
	ac = 0
q:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if ac-aG != 0 {
		goto g
	}
	h = Fn11138(m, b+16, 1009460)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *I(p.Add(a, u(x)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 28, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i) i)(m, x, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto r
	}
	ad = O + 8
	ae = 0
	F = aK + 2
	if F == ae {
		G = ae
		goto s
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ad+F<<2)), 0, 4)))
	G = aP & 268435455
s:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ad+F<<2+4)), 0, 4)))
	if 0 <= H {
		goto t
	}
	K = 1
h:
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aQ {
		goto u
	}
	aR = *I(p.Add(a, u(h)))
	Fn9058(m, aR)
	a = m.M
u:
	if K != 0 {
		goto g
	}
	k = Fn11138(m, b+64, l1+G)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	c = Fn46546(m, k)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	l = Fn11138(m, b+16, 459957)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	aX = m.T0[aW].(func(*base.Module, i, i) i)(m, c, l)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	if aX == 0 {
		af = 1
		goto w
	}
	n = Fn11138(m, b+48, 456897)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	a0 = *I(p.Add(a, u(c)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 40, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i) i)(m, c, n)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto x
	}
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ba {
		goto y
	}
	bb = *I(p.Add(a, u(n)))
	Fn9058(m, bb)
	a = m.M
y:
	af = a2 ^ 1
w:
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bc {
		goto z
	}
	bd = *I(p.Add(a, u(l)))
	Fn9058(m, bd)
	a = m.M
z:
	if af == 0 {
		goto A
	}
	be = *I(p.Add(a, u(c)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 64, 4)))
	m.T0[bf].(func(*base.Module, i))(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
v:
	Fn57561(m, l7)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
c:
	L = 0
B:
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < cI {
		N = L
		goto i
	}
	cJ = *I(p.Add(a, u(k)))
	Fn9058(m, cJ)
	a = m.M
	N = L
i:
	m.G0 = b + 96
	return N
b:
	return 0
m:
	aA = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aB {
		goto C
	}
	aC = *I(p.Add(a, u(f)))
	Fn9058(m, aC)
	a = m.M
C:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto b
f:
	goto b
g:
	Fn57561(m, l7)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	N = 0
	goto i
p:
	D = T + 1
	e = V
	E = 5
	g = W
D:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if g&255 != X {
		y = e
		z = g
		goto e
	}
	if X == 0 {
		y = e
		z = g
		goto e
	}
	if E == 0 {
		y = e
		z = g
		goto e
	}
	Y = 1
	Z = e + Y
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aa != 0 {
		D = D + Y
		e = Z
		E = E + -1
		g = aa
		goto D
	}
	y = Z
	z = 0
e:
	ab = y
	ac = z & 255
	goto q
r:
	aM = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aN {
		goto E
	}
	aO = *I(p.Add(a, u(h)))
	Fn9058(m, aO)
	a = m.M
E:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto b
t:
	if H&805306368 != 0 {
		K = 0
		goto h
	}
	K = base.B2i32(u(H&268435455-G+1) < 2)
	goto h
a:
	cF = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < cG {
		goto F
	}
	cH = *I(p.Add(a, u(k)))
	Fn9058(m, cH)
	a = m.M
F:
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto b
A:
	o = Fn11138(m, b+16, 459957)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn46405(m, c, o, b+88)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto G
	}
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bo {
		goto H
	}
	bp = *I(p.Add(a, u(o)))
	Fn9058(m, bp)
	a = m.M
H:
	if bj == 0 {
		goto I
	}
	bq = *I(p.Add(a, u(c)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 64, 4)))
	m.T0[br].(func(*base.Module, i))(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	Fn57561(m, l7)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
d:
	a7 = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a8 {
		goto J
	}
	a9 = *I(p.Add(a, u(l)))
	Fn9058(m, a9)
	a = m.M
J:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto a
x:
	a4 = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a5 {
		goto K
	}
	a6 = *I(p.Add(a, u(n)))
	Fn9058(m, a6)
	a = m.M
K:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto d
G:
	bl = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bm {
		goto L
	}
	bn = *I(p.Add(a, u(o)))
	Fn9058(m, bn)
	a = m.M
L:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
I:
	q = Fn11138(m, b+16, 456897)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn46405(m, c, q, b+84)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto M
	}
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bA {
		goto N
	}
	bB = *I(p.Add(a, u(q)))
	Fn9058(m, bB)
	a = m.M
N:
	if bv == 0 {
		goto O
	}
	bC = *I(p.Add(a, u(c)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 64, 4)))
	m.T0[bD].(func(*base.Module, i))(m, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	Fn57561(m, l7)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
M:
	bx = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < by {
		goto P
	}
	bz = *I(p.Add(a, u(q)))
	Fn9058(m, bz)
	a = m.M
P:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto a
O:
	bG = *I(p.Add(a, v(u(b))+84))
	if bG != -2 {
		goto Q
	}
	bH = *I(p.Add(a, u(c)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 64, 4)))
	m.T0[bI].(func(*base.Module, i))(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	Fn57561(m, l7)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
Q:
	r = Fn11138(m, b+16, 456402)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, u(c)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 40, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i) i)(m, c, r)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto R
	}
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bT {
		goto S
	}
	bU = *I(p.Add(a, u(r)))
	Fn9058(m, bU)
	a = m.M
S:
	if bO != 0 {
		goto T
	}
	bV = *I(p.Add(a, u(c)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 64, 4)))
	m.T0[bW].(func(*base.Module, i))(m, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	Fn57561(m, l7)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
R:
	bQ = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bR {
		goto U
	}
	bS = *I(p.Add(a, u(r)))
	Fn9058(m, bS)
	a = m.M
U:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto a
T:
	s = Fn11138(m, b+16, 456402)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn46407(m, c, s, b+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto V
	}
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < b5 {
		goto W
	}
	b6 = *I(p.Add(a, u(s)))
	Fn9058(m, b6)
	a = m.M
W:
	if b0 != 0 {
		goto X
	}
	b7 = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b7+384)), 0, 4)))
	Fn57561(m, l7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	cU = *J(p.Add(a, v(u(b))+48))
	ag = 1
	t = Fn54112(m, cU, d, l3, ag, ag)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if t != 0 {
		goto Y
	}
	ca = *I(p.Add(a, u(c)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 64, 4)))
	m.T0[cb].(func(*base.Module, i))(m, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	goto c
V:
	b2 = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < b3 {
		goto Z
	}
	b4 = *I(p.Add(a, u(s)))
	Fn9058(m, b4)
	a = m.M
Z:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
X:
	cB = *I(p.Add(a, u(c)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 64, 4)))
	m.T0[cC].(func(*base.Module, i))(m, c)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	Fn57561(m, l7)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto c
Y:
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 50, 1))))
	if cd&2 == 0 {
		A = t
		goto j
	}
	ah = *I(p.Add(a, v(u(t))+20))
	ce = Fn9478(m, ah)
	a = m.M
	cf = Fn54811(m, b+16, ah, ce)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	cV = *J(p.Add(a, v(u(b))+24))
	Fn54131(m, t, d, l3, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ai = 1
	aj = Fn54112(m, cV, d, l5, ai, ai)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aj
	if aj == 0 {
		goto aa
	}
	cW = *J(p.Add(a, v(u(b))+48))
	ak = 1
	al = Fn54112(m, cW, d, l3, ak, ak)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if al != 0 {
		A = al
		goto j
	}
	ck = *I(p.Add(a, u(l4)))
	Fn54131(m, ck, d, l5, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
aa:
	cm = *I(p.Add(a, u(c)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 64, 4)))
	m.T0[cn].(func(*base.Module, i))(m, c)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	goto c
j:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 100, 4)))
	if am == 0 {
		goto ab
	}
	cX = j(*U(p.Add(a, v(u(b))+88)))
	cp = *I(p.Add(a, v(u(b))+84))
	w = am
ac:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if cq != cp {
		goto k
	}
	cY = *J(p.Add(a, u(w)))
	if cY != cX {
		goto k
	}
	*I(p.Add(a, u(l2))) = w
k:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 348, 4)))
	if an != 0 {
		w = an
		goto ac
	}
ab:
	cr = *I(p.Add(a, u(l2)))
	if cr != 0 {
		goto ad
	}
	Fn54131(m, A, d, l3, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = i(*B(p.Add(a, v(u(A))+50)))
	if ct&2 == 0 {
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if ao == 0 {
		goto l
	}
	Fn54131(m, ao, d, l5, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
l:
	cv = *I(p.Add(a, u(c)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 64, 4)))
	m.T0[cw].(func(*base.Module, i))(m, c)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto c
ad:
	cy = *I(p.Add(a, u(c)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 64, 4)))
	m.T0[cz].(func(*base.Module, i))(m, c)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	L = 1
	goto B
	goto b
}
func Fn55113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var au, c, av, aw, ax, ay, R, az, S, aA, aB, aC, aD, aE, aF, aG i
	var T, W, aH, X, aI, z, aJ, aK, aL, aM, aN, aO, aP, Y, aQ, aR i
	var aS, aT, aU, aV, aW, Z, aa, aX, ab, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, l, a6, ac, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi i
	var bj, bk, A, C, ad, g, ae, D, af, E, F, bl, n, ag, o, q i
	var bm, G, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, H, ah, ai i
	var by, aj, bz, bA, bB, bC, r, bD, bE, bF, bG, bH, bI, bJ, s, bK i
	var bL, bM, bN, bO, bP, d, bQ, t, bR, K, bS, L, N, O, ak, bT i
	var bU, bV, bW, f, bX, bY, bZ, b0, b1, b2, b3, b4, b5, al, b6, am i
	var an, b7, b8, b9, ca, cb, cc, cd, ce, ao, cf, cg, ch, ci, cj, w i
	var ck, cl, cm, cn, co, cp, cq, x, ap, cr, cs, ct, cu, cv, cw, cx i
	var cy, e i
	var cz, cA, cB, cC, y, cD, cE, cF, cG, cH, cI, h, cJ, P, cK, Q j
	var aq, cL, ar, as, cM, cN, cO, cP, cQ, at, cR, cS j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aC, aO, aV, a4, a7, a9, bc, bj, bn, bp, br, bu, bH, bO, b4, cb
	_, _, _, _ = ch, co, cv, cx
	au = m.G0
	c = au - 224
	m.G0 = c
	base.MemoryFill(m, l3, i(0), i(2048))
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57117(m, av, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = 1416
	*I(p.Add(a, v(u(c))+68)) = 339915
	cz = *J(p.Add(a, v(u(c))+68))
	*J(p.Add(a, v(u(c))+40)) = cz
	Fn52839(m, l0, c+40)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if ay != 4 {
		goto g
	}
	R = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(R))
	az = base.AtomicLoad32_8u(m, l0, i(28))
	if az != 1 {
		e = R
		goto b
	}
	S = 0
	base.AtomicStore32_8(m, l0, i(28), S)
	aA = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = aD + 1
	e = S
b:
	m.G0 = c + 224
	return e
a:
	return 0
g:
	aE = Fn55114(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto h
	}
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if aG < 5 {
		goto i
	}
	T = 1317
	W = 0
	Fn52178(m, T, W, W)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = T
j:
	aJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(aJ))
	aK = base.AtomicLoad32_8u(m, l0, i(28))
	if aK != 1 {
		e = z
		goto b
	}
	aL = 0
	base.AtomicStore32_8(m, l0, i(28), aL)
	aM = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = aP + 1
	e = z
	goto b
h:
	Y = *I(p.Add(a, v(u(l0))+32))
	if Y == 0 {
		goto k
	}
	if Y != 5 {
		goto d
	}
	aQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(aQ))
	aR = base.AtomicLoad32_8u(m, l0, i(28))
	if aR != 1 {
		goto l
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
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = aW + 1
l:
	Z = 1317
	aa = 0
	Fn52178(m, Z, aa, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = Z
	goto b
i:
	*I(p.Add(a, v(u(c))+32)) = 345239
	X = 1815
	Fn52178(m, X, 0, c+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = X
	goto j
m:
	cx = Fn59015(m, l)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e = ab
	goto b
d:
	*I(p.Add(a, v(u(c))+64)) = 305
	*I(p.Add(a, v(u(c))+60)) = 513371
	cB = *J(p.Add(a, v(u(c))+60))
	*J(p.Add(a, v(u(c))+24)) = cB
	be = 0
	bf = *I(p.Add(a, k[23]))
	Fn52839(m, bf+1224, c+24)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+56)) = 306
	*I(p.Add(a, v(u(c))+52)) = 513371
	cC = *J(p.Add(a, v(u(c))+52))
	*J(p.Add(a, v(u(c))+16)) = cC
	bh = *I(p.Add(a, k[23]))
	Fn52839(m, bh+1600, c+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	bk = *I(p.Add(a, k[23]))
	y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bk, i(2856), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = y
	A = *I(p.Add(a, k[23]))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+1648)), 4, 4)))
	ad = A + 1656
	if C == ad {
		ag = C
		goto e
	}
	g = C
n:
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	if v(y) < v(cD) {
		goto o
	}
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	if v(y) < v(cE) {
		ag = g
		goto e
	}
o:
	ae = *I(p.Add(a, v(u(g))+4))
	if ae == 0 {
		goto p
	}
	D = ae
q:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if af != 0 {
		D = af
		goto q
	}
	n = D
r:
	if n != ad {
		g = n
		goto n
	}
	o = n
s:
	if o != A+1656 {
		goto t
	}
	q = Fn52838(m, c+68, 1, 11842)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150416
	G = q + 4
	bn = Fn9639(m, G, 225259, 24)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	bp = Fn9639(m, G, 357210, 27)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	br = Fn9639(m, G, 212638, 26)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	ch = Fn59015(m, q)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 0
	w = *I(p.Add(a, k[23]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(1600), 4))), u(cj))
	ck = base.AtomicLoad32_8u(m, w, i(1628))
	if ck != 1 {
		goto u
	}
	cl = 0
	base.AtomicStore32_8(m, w, i(1628), cl)
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1604, 4)))
	Fn57688(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = 0
	cp = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = cp + 1
u:
	cq = 0
	x = *I(p.Add(a, k[23]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(1224), 4))), u(cq))
	ap = 1815
	cr = base.AtomicLoad32_8u(m, x, i(1252))
	if cr != 1 {
		e = ap
		goto b
	}
	cs = 0
	base.AtomicStore32_8(m, x, i(1252), cs)
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1228, 4)))
	Fn57688(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = 0
	cw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = cw + 1
	e = ap
	goto b
k:
	ab = Fn55078(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ab == 0 {
		goto d
	}
	aZ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(aZ))
	a0 = base.AtomicLoad32_8u(m, l0, i(28))
	if a0 != 1 {
		goto v
	}
	a1 = 0
	base.AtomicStore32_8(m, l0, i(28), a1)
	a2 = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = a5 + 1
v:
	l = Fn52838(m, c+68, 1, 11842)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150416
	ac = l + 4
	a7 = Fn9639(m, ac, 225259, 24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto w
	}
	a9 = Fn9639(m, ac, 315376, 16)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		goto m
	}
w:
	bb = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = Fn59015(m, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
t:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	cG = Fn55115(m, o+24, y)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+32))
	switch H {
	case 0, 3:
		goto x
	default:
		ah = be
	}
y:
	if H == 1 {
		goto z
	}
	*I(p.Add(a, v(u(l0))+32)) = 1
	ai = -3
	if u(ai) < u(H+ai) {
		goto A
	}
	by = *I(p.Add(a, k[23]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = l0 + 80
	aj = c + 220
	Fn57138(m, c+68, by+2484, aj, aj)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
A:
	bA = *I(p.Add(a, k[24]))
	Fn57688(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
z:
	bC = 0
	r = *I(p.Add(a, k[23]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(1600), 4))), u(bC))
	bD = base.AtomicLoad32_8u(m, r, i(1628))
	if bD != 1 {
		goto B
	}
	bE = 0
	base.AtomicStore32_8(m, r, i(1628), bE)
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1604, 4)))
	Fn57688(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = bI + 1
B:
	bJ = 0
	s = *I(p.Add(a, k[23]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(1224), 4))), u(bJ))
	bK = base.AtomicLoad32_8u(m, s, i(1252))
	if bK != 1 {
		goto C
	}
	bL = 0
	base.AtomicStore32_8(m, s, i(1252), bL)
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1228, 4)))
	Fn57688(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = bP + 1
C:
	if ah == 0 {
		goto D
	}
	d = Fn9055(m, 184)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if d == 0 {
		goto E
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 8))) = h
	t = 0
	*I(p.Add(a, v(u(d))+80)) = t
	*I(p.Add(a, v(u(d))+64)) = 2048
	*J(p.Add(a, v(u(d))+40)) = 9223372036854775807
	*I(p.Add(a, v(u(d))+28)) = t
	*J(p.Add(a, v(u(d))+20)) = h
	*I(p.Add(a, v(u(d))+12)) = t
	*I(p.Add(a, v(u(d))+4)) = t
	bR = 1
	*B(p.Add(a, u(d))) = b(bR)
	*J(p.Add(a, v(u(d))+88)) = h
	cJ = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(d))+32)) = cJ
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = h
	base.MemoryFill(m, d+128, i(0), i(52))
	*I(p.Add(a, v(u(d))+56)) = 32
	P = 0
	*J(p.Add(a, v(u(d))+48)) = P
	K = -1
	*I(p.Add(a, v(u(d))+16)) = K
	*I(p.Add(a, v(u(d))+8)) = K
	*I(p.Add(a, v(u(d))+112)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = d
	bS = m.G1
	Fn59007(m)
	a = m.M
	L = bS + 528
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	N = 14870720
	Q = P
	aq = P
F:
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(N+base.I32_wrap_i64(j(v(cK)>>(uint(Q)%64)))&255<<6)), 0, 8)))
	ar = cL ^ aq
	as = Q + 8
	if as != 64 {
		N = N + 8
		Q = as
		aq = ar
		goto F
	}
	Fn59007(m)
	a = m.M
	*J(p.Add(a, u(L))) = ar
	Fn59007(m)
	a = m.M
	cM = *J(p.Add(a, u(L)))
	cN = base.I64_rem_u_s(cM, j(4294967295))
	O = *I(p.Add(a, v(u(l0))+60))
	ak = *I(p.Add(a, k[23]))
	if ak != 0 {
		goto G
	}
	cO = *J(p.Add(a, base.MemoryEA(m, 0, 18469336, 8)))
	at = j(v(cO) >> 5)
H:
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 72, 8))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 80, 4))) = base.I32_wrap_i64(cN) + 1
	bU = Fn55076(m, O+88, 11159456, 11159468, 11159479, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 10 {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = cG & -512
	*I(p.Add(a, v(u(l0))+68)) = bw
	*I(p.Add(a, v(u(l0))+64)) = 1048576
	Fn55039(m, l0+48, l0+60)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
D:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	*I(p.Add(a, v(u(f))+28)) = bX + 1
	if l4 == 0 {
		goto J
	}
	bY = *I(p.Add(a, v(u(f))+24))
	*I(p.Add(a, v(u(f))+24)) = bY + 1
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(an))
	b7 = base.AtomicLoad32_8u(m, l0, i(28))
	if b7 != 1 {
		goto K
	}
	b8 = 0
	base.AtomicStore32_8(m, l0, i(28), b8)
	b9 = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 0
	cc = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = cc + 1
K:
	cd = *I(p.Add(a, u(l1)))
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(cd)), 32, 8)))
	cS = *J(p.Add(a, u(l2)))
	Fn55116(m, l0, l3, cR&-512, cS)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	e = an
	goto b
e:
	o = ag
	goto s
p:
	E = g
L:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if E != bl {
		E = F
		goto L
	}
	n = F
	goto r
c:
	bt = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = Fn59015(m, q)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto a
x:
	cH = *J(p.Add(a, u(l2)))
	cI = cH & -512
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8))), v(cI))
	ah = 1
	goto y
E:
	ao = Fn9036(m, 4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 9706628
	Fn9040(m, ao, 9706744, 3542)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	am = *I(p.Add(a, v(u(f))+20))
	if am == -1 {
		goto f
	}
	*I(p.Add(a, v(u(f))+20)) = am + 1
	goto f
I:
	bZ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(bZ))
	b0 = base.AtomicLoad32_8u(m, l0, i(28))
	if b0 != 1 {
		goto M
	}
	b1 = 0
	base.AtomicStore32_8(m, l0, i(28), b1)
	b2 = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = 0
	b5 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = b5 + 1
M:
	*I(p.Add(a, u(c))) = 96
	al = 1037
	Fn52178(m, al, 0, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e = al
	goto b
G:
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 1728, 8)))
	cQ = Fn57209(m, cP)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	at = cQ
	goto H
}
func Fn59598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, aB, d, aC, aD, aE, aF, F, aG, aH, aI, aJ, aK, z, A, G i
	var aL, H, aM, K, e, L, aN, aO, aP, aQ, h, aR, b, aS, N, aT i
	var O, aU, aV, aW, aX, P, aY, Q, aZ, R, a0, a1, a2, a3, S, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, T, bg, bh, bi, bj i
	var bk, U, bl, bm, V, k, f, W, bn, bo, bp, bq, br, X, bs, bt i
	var bu, bv, Y, bw, q, r, Z, bx, by, bz, bA, bB, bC, aa, bD, bE i
	var bF, bG, ab, l, s, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var ac, t, c, ad, bS, bT, bU, bV, ae, bW, bX, bY, bZ, b0, b1, af i
	var b2, b3, b4, b5, ag, b6, b7, b8, b9, ca, cb, cc, cd, B, ce, cf i
	var cg, ch, ci, cj, ck, cl, cm, ah, cn, co, cp, cq, cr, cs, ai, ct i
	var cu, cv, cw, cx, cy, w, aj, cz, cA, cB, cC, ak, cD, cE, cF, cG i
	var cH, cI, al, cJ, cK, cL, cM, g, cN, C, x, cO, cP, cQ, cR, am i
	var cS, cT, cU, n, D, cV, cW, o i
	var E, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4, aq, c5, c6, ar j
	var c7, c8, as, c9, da, at, db, dc, au, dd, de, av, df, dg, aw, dh j
	var di, ax, dj, dk, ay, dl, dm, az, dn, do, aA j
	_, _, _, _, _, _ = aE, b0, cl, cr, cB, cH
	y = 0
	aB = m.G0
	d = aB - 544
	m.G0 = d
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if y < aC {
		o = y
		goto b
	}
	E = base.I64_extend_i32_s(l2)
	Fn60583(m, l1, E)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn60580(m, l1, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aG = *I(p.Add(a, v(u(l1))+28))
	if aG < F {
		goto o
	}
	cX = *J(p.Add(a, v(u(l1))+32))
	an = cX + base.I64_extend_i32_s(F)
p:
	if base.I64_extend_i32_s(l3) <= an {
		o = y
		goto b
	}
	Fn60583(m, l1, E)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	z = 0
q:
	A = d + z
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 8))) = 4294967295
	G = z + 180
	if G != 540 {
		z = G
		goto q
	}
	Fn60583(m, l1, E)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	H = 0
	aM = *I(p.Add(a, u(l6)))
	if H < aM {
		n = H
		goto e
	}
	K = l0 + 460
	e = 0
r:
	L = *I(p.Add(a, v(u(l1))+40))
	aN = *I(p.Add(a, v(u(l1))+28))
	if aN < L {
		goto s
	}
	cZ = *J(p.Add(a, v(u(l1))+32))
	ao = cZ + base.I64_extend_i32_u(L)
t:
	h = base.I32_wrap_i64(ao)
	if l3 <= h {
		n = e
		goto e
	}
	aR = base.I32_rem_u_s(e, i(3))
	b = d + aR*180
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 764, 4)))
	N = Fn59592(m, b, l1, aS, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if N == 1 {
		goto c
	}
	if 2 <= N {
		goto u
	}
	V = 1
	k = e
	f = 0
v:
	W = *I(p.Add(a, v(u(l1))+40))
	bn = *I(p.Add(a, v(u(l1))+28))
	if bn < W {
		goto w
	}
	c5 = *J(p.Add(a, v(u(l1))+32))
	ar = c5 + base.I64_extend_i32_u(W)
x:
	if V^1|base.B2i32(l3 <= base.I32_wrap_i64(ar)) != 0 {
		goto g
	}
	br = base.I32_rem_u_s(k, i(3))
	X = d + br*180
	bs = *I(p.Add(a, v(u(l0))+764))
	bt = Fn59592(m, X, l1, bs, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if 0 < bt {
		goto h
	}
	if f == 0 {
		goto y
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if 2 < bv {
		goto h
	}
y:
	Y = f + h
	bw = base.I32_rem_u_s(k+1, i(3))
	q = 0
	r = l3 - Y
f:
	Z = *I(p.Add(a, v(u(l1))+40))
	bx = *I(p.Add(a, v(u(l1))+28))
	if bx < Z {
		goto z
	}
	c7 = *J(p.Add(a, v(u(l1))+32))
	as = c7 + base.I64_extend_i32_u(Z)
A:
	bB = Fn60581(m, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+40))
	bD = *I(p.Add(a, v(u(l1))+28))
	if bD < aa {
		goto B
	}
	c9 = *J(p.Add(a, v(u(l1))+32))
	at = c9 + base.I64_extend_i32_u(aa)
C:
	ab = base.I32_wrap_i64(at) - base.I32_wrap_i64(as)
	l = ab + q
	s = r - ab
	if s < 1 {
		goto D
	}
	bH = Fn60585(m, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn60258(m, l0+156, bB)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		q = l
		r = s
		goto f
	}
	bL = Fn60258(m, l0+308, bH)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		q = l
		r = s
		goto f
	}
	bN = *I(p.Add(a, v(u(l0))+764))
	bO = Fn59592(m, d+bw*180, l1, bN, l3)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn60583(m, l1, base.I64_extend_i32_s(l+Y))
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bO < 1 {
		q = l
		r = s
		goto f
	}
D:
	ac = l + f
	t = k + base.B2i32(f < 1)
E:
	c = ac
F:
	ad = *I(p.Add(a, v(u(l1))+40))
	bS = *I(p.Add(a, v(u(l1))+28))
	if bS < ad {
		goto G
	}
	db = *J(p.Add(a, v(u(l1))+32))
	au = db + base.I64_extend_i32_u(ad)
H:
	ae = base.I32_wrap_i64(au)
	if l3 <= ae {
		goto i
	}
	bW = Fn60585(m, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn60258(m, l0+612, bW)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto i
	}
	b0 = Fn60581(m, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l1))+40))
	b2 = *I(p.Add(a, v(u(l1))+28))
	if b2 < af {
		goto I
	}
	dd = *J(p.Add(a, v(u(l1))+32))
	av = dd + base.I64_extend_i32_u(af)
J:
	c = c - ae + base.I32_wrap_i64(av)
	goto F
b:
	m.G0 = d + 544
	return o
a:
	return 0
o:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4)))
	cY = m.T0[aI].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	an = cY
	goto p
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if D < 1 {
		goto K
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV+D<<2+-4)), 0, 4)))
	if cW < l3 {
		o = n
		goto b
	}
	*I(p.Add(a, v(u(l4))+4)) = D + -1
j:
	o = n + -1
	goto b
L:
	n = t
	goto e
s:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 40, 4)))
	c0 = m.T0[aP].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ao = c0
	goto t
c:
	T = b + 20
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(T+bg<<2)), 0, 4)))
	bi = *I(p.Add(a, v(u(b))+8))
	Fn60583(m, l1, base.I64_extend_i32_s(bh+bi))
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, v(u(b))+12))
	U = bk << 2
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(T+U)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(b+U+100)), 0, 4)))
	V = base.B2i32(bm < 3)
	k = e + 1
	f = bl
	goto v
u:
	O = *I(p.Add(a, v(u(l1))+40))
	aU = *I(p.Add(a, v(u(l1))+28))
	if aU < O {
		goto M
	}
	c1 = *J(p.Add(a, v(u(l1))+32))
	ap = c1 + base.I64_extend_i32_u(O)
N:
	if l3 <= base.I32_wrap_i64(ap) {
		goto c
	}
	P = 3
	aY = base.I32_rem_u_s(e+2, P)
	Q = 180
	aZ = base.I32_rem_u_s(e+1, P)
	R = d + aZ*Q
O:
	a0 = *I(p.Add(a, v(u(l0))+764))
	a1 = Fn59592(m, R, l1, a0, l3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 1 {
		goto k
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+12)) = a3
	S = *I(p.Add(a, v(u(l1))+40))
	a4 = *I(p.Add(a, v(u(l1))+28))
	if a4 < S {
		goto P
	}
	c3 = *J(p.Add(a, v(u(l1))+32))
	aq = c3 + base.I64_extend_i32_u(S)
Q:
	if l3 <= base.I32_wrap_i64(aq) {
		goto c
	}
R:
	a8 = *I(p.Add(a, v(u(l0))+764))
	a9 = Fn59592(m, d+aY*Q, l1, a8, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto S
	}
	bb = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = bb
	goto c
M:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	c2 = m.T0[aW].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ap = c2
	goto N
k:
	be = Fn59593(m, b, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto O
	}
	goto c
P:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 4)))
	c4 = m.T0[a6].(func(*base.Module, i) j)(m, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aq = c4
	goto Q
S:
	bc = Fn59593(m, R, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto R
	}
	goto k
w:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 40, 4)))
	c6 = m.T0[bp].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ar = c6
	goto x
g:
	ac = f
	t = k
	goto E
h:
	Fn60583(m, l1, base.I64_extend_i32_s(f+h))
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto g
z:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 40, 4)))
	c8 = m.T0[bz].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	as = c8
	goto A
B:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 40, 4)))
	da = m.T0[bF].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	at = da
	goto C
T:
	ag = *I(p.Add(a, v(u(l1))+40))
	b6 = *I(p.Add(a, v(u(l1))+28))
	if b6 < ag {
		goto U
	}
	df = *J(p.Add(a, v(u(l1))+32))
	aw = df + base.I64_extend_i32_u(ag)
V:
	if l3 <= base.I32_wrap_i64(aw) {
		g = c
		goto d
	}
	if c < 1 {
		g = c
		goto d
	}
	ca = base.I32_rem_u_s(t, i(3))
	cb = *I(p.Add(a, v(u(l0))+764))
	cc = Fn59592(m, d+ca*180, l1, cb, l3)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if 0 < cc {
		goto l
	}
	B = Fn60585(m, l1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn60258(m, K, B)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto l
	}
	if B != 3631 {
		w = c
		aj = B
		goto W
	}
	ch = Fn60582(m, l1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn60258(m, K, ch)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn60581(m, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cj != 0 {
		C = c
		goto m
	}
	ah = *I(p.Add(a, v(u(l1))+40))
	cn = *I(p.Add(a, v(u(l1))+28))
	if cn < ah {
		goto X
	}
	dh = *J(p.Add(a, v(u(l1))+32))
	ax = dh + base.I64_extend_i32_u(ah)
Y:
	cr = Fn60581(m, l1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l1))+40))
	ct = *I(p.Add(a, v(u(l1))+28))
	if ct < ai {
		goto Z
	}
	dj = *J(p.Add(a, v(u(l1))+32))
	ay = dj + base.I64_extend_i32_u(ai)
aa:
	cx = Fn60585(m, l1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	w = c - base.I32_wrap_i64(ax) + base.I32_wrap_i64(ay)
	aj = cx
W:
	if aj != 3654 {
		g = w
		goto d
	}
	cz = Fn60582(m, l1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn60581(m, l1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cz == 3654 {
		g = w
		goto d
	}
	ak = *I(p.Add(a, v(u(l1))+40))
	cD = *I(p.Add(a, v(u(l1))+28))
	if cD < ak {
		goto ab
	}
	dl = *J(p.Add(a, v(u(l1))+32))
	az = dl + base.I64_extend_i32_u(ak)
ac:
	cH = Fn60581(m, l1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(l1))+40))
	cJ = *I(p.Add(a, v(u(l1))+28))
	if cJ < al {
		goto ad
	}
	dn = *J(p.Add(a, v(u(l1))+32))
	aA = dn + base.I64_extend_i32_u(al)
ae:
	g = w - base.I32_wrap_i64(az) + base.I32_wrap_i64(aA)
d:
	if g < 1 {
		goto n
	}
	C = g
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if x < -1 {
		goto af
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if x < cO {
		am = x
		goto ag
	}
af:
	cP = Fn60648(m, l4, x+1, l6)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto n
	}
	cR = *I(p.Add(a, v(u(l4))+4))
	am = cR
ag:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cS+am<<2)), 0, 4))) = C + h
	cT = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(l4))+4)) = cT + 1
n:
	cU = *I(p.Add(a, u(l6)))
	if cU < 1 {
		e = t
		goto r
	}
	goto L
G:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 40, 4)))
	dc = m.T0[bU].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	au = dc
	goto H
i:
	goto T
I:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 40, 4)))
	de = m.T0[b4].(func(*base.Module, i) j)(m, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	av = de
	goto J
U:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 40, 4)))
	dg = m.T0[b8].(func(*base.Module, i) j)(m, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aw = dg
	goto V
l:
	Fn60583(m, l1, base.I64_extend_i32_s(c+h))
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	C = c
	goto m
X:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 40, 4)))
	di = m.T0[cp].(func(*base.Module, i) j)(m, l1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ax = di
	goto Y
Z:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 40, 4)))
	dk = m.T0[cv].(func(*base.Module, i) j)(m, l1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ay = dk
	goto aa
ab:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 40, 4)))
	dm = m.T0[cF].(func(*base.Module, i) j)(m, l1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	az = dm
	goto ac
ad:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 40, 4)))
	do = m.T0[cL].(func(*base.Module, i) j)(m, l1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aA = do
	goto ae
K:
	if 0 < l3 {
		o = n
		goto b
	}
	goto j
	goto j
}
func Fn60824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bc, b, bd, z, be, aC, bf, bg, aD, c, bh, bi, A, aE, bj, C i
	var aF, g, aG, D, bk, bl, bm, aH, o, bn, E, F, bo, bp, G, aI i
	var t, aJ, H, aK, K, bq, L, N, br, O, P, bs, bt, bu, bv, bw i
	var bx, d, by, bz, Q, aL, bA, R, aM, h, aN, S, bB, bC, bD, aO i
	var q, bE, T, V, bF, bG, W, aP, w, aQ, X, aR, Y, bH, Z, aa i
	var bI, ab, ac, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, e, bS, bT, ad i
	var aS, bU, ae, aT, l, aU, af, bV, bW, bX, aV, r, bY, ag, ah, bZ i
	var b0, ai, aW, x, aX, aj, aY, ak, b1, al, am, b2, an, ao, b3, b4 i
	var b5, b6, b7, b8, b9, aZ, a0, ap, a1, f, ca, cb, aq, a2, cc, ar i
	var a3, n, a4, as, cd, ce, cf, a5, s, cg, at, au, ch, ci, av, a6 i
	var y, a7, aw, a8, ax, cj, ay, az, ck, aA, aB, cl, cm, a9, cn, co i
	var cp, cq, cr, cs, ct, ba, cu, bb, cv i
	var cw, cx, cy, cz j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bg, bt, bw, bJ, bM, bO, bQ, b3, b6, b8, cn, cq, cs, cv
	bc = m.G0
	b = bc - 1104
	m.G0 = b
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = bd + 704
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if be&15 != 0 {
		goto v
	}
	aC = 0
	bf = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(4), 4))), base.Ui32(aC), base.Ui32(i(10))))
	if bf == aC {
		goto w
	}
v:
	bg = Fn9547(m, z, 0)
	a = m.M
w:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if aD == 0 {
		goto x
	}
	c = Fn9626(m, b+80)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = 0
	aE = Fn64572(m, bi, 65536, A, A)
	a = m.M
	if aE == A {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 1
y:
	bj = *I(p.Add(a, u(c)))
	C = 0
	aF = Fn64572(m, bj, 2, C, C)
	a = m.M
	if aF == C {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 10238
z:
	g = 25
A:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[25]))), 0, 1))))
	if aG == 47 {
		goto f
	}
	if aG == 92 {
		goto f
	}
	g = g + -1
	goto A
g:
	if l1 == 0 {
		goto h
	}
	e = Fn9626(m, b+80)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ad = 0
	aS = Fn64572(m, bT, 65536, ad, ad)
	a = m.M
	if aS == ad {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = 1
B:
	bU = *I(p.Add(a, u(e)))
	ae = 0
	aT = Fn64572(m, bU, 2, ae, ae)
	a = m.M
	if aT == ae {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = 11063
C:
	l = 25
D:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[25]))), 0, 1))))
	if aU == 47 {
		goto i
	}
	if aU == 92 {
		goto i
	}
	l = l + -1
	goto D
E:
	bQ = Fn9629(m, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto g
x:
	d = Fn9626(m, b+80)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = 0
	aL = Fn64572(m, bz, 65536, Q, Q)
	a = m.M
	if aL == Q {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 1
F:
	bA = *I(p.Add(a, u(d)))
	R = 0
	aM = Fn64572(m, bA, 2, R, R)
	a = m.M
	if aM == R {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 10239
G:
	h = 25
H:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[25]))), 0, 1))))
	if aN == 47 {
		goto j
	}
	if aN == 92 {
		goto j
	}
	h = h + -1
	goto H
a:
	return
f:
	D = 0
	if g != 0 {
		o = D
		goto b
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[26]))), 0, 1))))
	if bk != 112 {
		o = D
		goto b
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[27]))), 0, 1))))
	if bl != 108 {
		o = D
		goto b
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[28]))), 0, 1))))
	if bm == 95 {
		goto I
	}
	aH = 0
J:
	o = aH
b:
	if o == 0 {
		goto k
	}
	bn = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, bn, 512, E, E)
	a = m.M
	if F == E {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = o
	bo = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = bo
k:
	bp = *I(p.Add(a, u(c)))
	G = 0
	aI = Fn64572(m, bp, 128, G, G)
	a = m.M
	if aI == G {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 610
K:
	t = 40
L:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[29]))), 0, 1))))
	if aJ == 47 {
		goto l
	}
	if aJ == 92 {
		goto l
	}
	H = -1
	aK = t + H
	if aK != H {
		t = aK
		goto L
	}
	K = H
M:
	bq = *I(p.Add(a, u(c)))
	L = 0
	N = Fn64572(m, bq, 64, L, L)
	a = m.M
	if N == L {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 39 - K
	*I(p.Add(a, u(N))) = K + 511425
N:
	br = *I(p.Add(a, u(c)))
	O = 0
	P = Fn64572(m, br, 256, O, O)
	a = m.M
	if P == O {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 18
	*I(p.Add(a, u(P))) = 483379
O:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = l3
	*I(p.Add(a, v(u(b))+52)) = l2
	*I(p.Add(a, v(u(b))+48)) = bs
	bt = Fn9627(m, c, 10238, b+48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto P
	}
	goto E
I:
	aH = 305676
	goto J
P:
	bv = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = Fn9629(m, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
l:
	K = t
	goto M
j:
	S = 0
	if h != 0 {
		q = S
		goto c
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[26]))), 0, 1))))
	if bB != 112 {
		q = S
		goto c
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[27]))), 0, 1))))
	if bC != 108 {
		q = S
		goto c
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[28]))), 0, 1))))
	if bD == 95 {
		goto Q
	}
	aO = 0
R:
	q = aO
c:
	if q == 0 {
		goto m
	}
	bE = *I(p.Add(a, u(d)))
	T = 0
	V = Fn64572(m, bE, 512, T, T)
	a = m.M
	if V == T {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = q
	bF = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = bF
m:
	bG = *I(p.Add(a, u(d)))
	W = 0
	aP = Fn64572(m, bG, 128, W, W)
	a = m.M
	if aP == W {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 612
S:
	w = 40
T:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[29]))), 0, 1))))
	if aQ == 47 {
		goto n
	}
	if aQ == 92 {
		goto n
	}
	X = -1
	aR = w + X
	if aR != X {
		w = aR
		goto T
	}
	Y = X
U:
	bH = *I(p.Add(a, u(d)))
	Z = 0
	aa = Fn64572(m, bH, 64, Z, Z)
	a = m.M
	if aa == Z {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 39 - Y
	*I(p.Add(a, u(aa))) = Y + 511425
V:
	bI = *I(p.Add(a, u(d)))
	ab = 0
	ac = Fn64572(m, bI, 256, ab, ab)
	a = m.M
	if ac == ab {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 18
	*I(p.Add(a, u(ac))) = 483379
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l3
	*I(p.Add(a, v(u(b))+32)) = l2
	bJ = Fn9627(m, d, 10239, b+32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto X
	}
	bO = Fn9629(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto g
Q:
	aO = 305676
	goto R
X:
	bL = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bM = Fn9629(m, d)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
n:
	Y = w
	goto U
h:
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 444, 4)))
	if a0 == 0 {
		bb = aZ
		goto o
	}
	ap = a0
Y:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	f = Fn9626(m, b+64)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aq = 0
	a2 = Fn64572(m, cb, 65536, aq, aq)
	a = m.M
	if a2 == aq {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = 1
Z:
	cc = *I(p.Add(a, u(f)))
	ar = 0
	a3 = Fn64572(m, cc, 2, ar, ar)
	a = m.M
	if a3 == ar {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = 11063
aa:
	n = 25
ab:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[25]))), 0, 1))))
	if a4 == 47 {
		goto p
	}
	if a4 == 92 {
		goto p
	}
	n = n + -1
	goto ab
i:
	af = 0
	if l != 0 {
		r = af
		goto d
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[26]))), 0, 1))))
	if bV != 112 {
		r = af
		goto d
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[27]))), 0, 1))))
	if bW != 108 {
		r = af
		goto d
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[28]))), 0, 1))))
	if bX == 95 {
		goto ac
	}
	aV = 0
ad:
	r = aV
d:
	if r == 0 {
		goto q
	}
	bY = *I(p.Add(a, u(e)))
	ag = 0
	ah = Fn64572(m, bY, 512, ag, ag)
	a = m.M
	if ah == ag {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = r
	bZ = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = bZ
q:
	b0 = *I(p.Add(a, u(e)))
	ai = 0
	aW = Fn64572(m, b0, 128, ai, ai)
	a = m.M
	if aW == ai {
		goto ae
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 614
ae:
	x = 40
af:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[29]))), 0, 1))))
	if aX == 47 {
		goto r
	}
	if aX == 92 {
		goto r
	}
	aj = -1
	aY = x + aj
	if aY != aj {
		x = aY
		goto af
	}
	ak = aj
ag:
	b1 = *I(p.Add(a, u(e)))
	al = 0
	am = Fn64572(m, b1, 64, al, al)
	a = m.M
	if am == al {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = 39 - ak
	*I(p.Add(a, u(am))) = ak + 511425
ah:
	b2 = *I(p.Add(a, u(e)))
	an = 0
	ao = Fn64572(m, b2, 256, an, an)
	a = m.M
	if ao == an {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 18
	*I(p.Add(a, u(ao))) = 483379
ai:
	*I(p.Add(a, v(u(b))+16)) = l1
	b3 = Fn9627(m, e, 11063, b+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto aj
	}
	b8 = Fn9629(m, e)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto h
ac:
	aV = 305676
	goto ad
aj:
	b5 = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b6 = Fn9629(m, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
r:
	ak = x
	goto ag
o:
	cv = Fn9550(m, bb+704)
	a = m.M
	m.G0 = b + 1104
	return
ak:
	cu = *I(p.Add(a, u(l0)))
	bb = cu
	goto o
p:
	as = 0
	if n != 0 {
		s = as
		goto e
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[26]))), 0, 1))))
	if cd != 112 {
		s = as
		goto e
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[27]))), 0, 1))))
	if ce != 108 {
		s = as
		goto e
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[28]))), 0, 1))))
	if cf == 95 {
		goto al
	}
	a5 = 0
am:
	s = a5
e:
	if s == 0 {
		goto s
	}
	cg = *I(p.Add(a, u(f)))
	at = 0
	au = Fn64572(m, cg, 512, at, at)
	a = m.M
	if au == at {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = s
	ch = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = ch
s:
	ci = *I(p.Add(a, u(f)))
	av = 0
	a6 = Fn64572(m, ci, 128, av, av)
	a = m.M
	if a6 == av {
		goto an
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8))) = 620
an:
	y = 40
ao:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[29]))), 0, 1))))
	if a7 == 47 {
		goto t
	}
	if a7 == 92 {
		goto t
	}
	aw = -1
	a8 = y + aw
	if a8 != aw {
		y = a8
		goto ao
	}
	ax = aw
ap:
	cj = *I(p.Add(a, u(f)))
	ay = 0
	az = Fn64572(m, cj, 64, ay, ay)
	a = m.M
	if az == ay {
		goto aq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = 39 - ax
	*I(p.Add(a, u(az))) = ax + 511425
aq:
	ck = *I(p.Add(a, u(f)))
	aA = 0
	aB = Fn64572(m, ck, 256, aA, aA)
	a = m.M
	if aB == aA {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4))) = 18
	*I(p.Add(a, u(aB))) = 483379
ar:
	if a1 != 0 {
		goto as
	}
	a9 = 416763
at:
	*I(p.Add(a, u(b))) = a9
	cn = Fn9627(m, f, 11063, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto u
	}
	cs = Fn9629(m, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(ap))+4))
	if ba != 0 {
		ap = ba
		goto Y
	}
	goto ak
al:
	a5 = 305676
	goto am
u:
	cp = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cq = Fn9629(m, f)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
t:
	ax = y
	goto ap
as:
	cl = Fn27271(m, a1, b+80, 1024, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto u
	}
	a9 = cl
	goto at
}
func Fn61070(m *base.Module, l0 int32, l1 int32) int32 {
	var aH u
	a := m.M
	var V, c, aI, aJ, aK, W, aL, l, w, E, x, aM, X, aN, aO, n i
	var o, aP, Y, aQ, Z, aa, aR, aS, ab, y, aT, ac, ad, aU, ae, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, af, a6, a7, ag, a8, h i
	var g, a9, ba, bb, bc, bd, be, bf, bg, ah, bh, bi, bj, k, bk, bl i
	var q, bm, bn, bo, bp, bq, F, br, z, r, bs, ai, G, aj, H, bt i
	var bu, ak, al, bv, am, K, bw, bx, by, bz, bA, L, bB, N, bC, an i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ao, ap, bQ i
	var O, bR, bS, bT, aq, bU, bV, bW, e, bX, bY, bZ, b0, b1, b2, b3 i
	var b4, b5, b6, b7, f, b8, ar, A, P, b9, as, ca, at, cb, cc, cd i
	var au, av, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, aw, ax i
	var cq, cr, cs, ct, cu, ay, cv, az, cw, s, aA, C, Q, cx, cy, cz i
	var cA, cB, cC, cD, aB, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO i
	var cP, cQ, cR, aC, aD, cS, cT, cU, cV, cW, cX, R, cY, cZ, t, aE i
	var D, S, c0, c1, d, c2, T i
	var c3, aF, c4, aG j
	_, _, _, _, _, _, _, _, _, _ = aO, bo, bu, bF, bG, cr, ct, cU, cW, c2
	V = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 529, 1))))
	if aI&128 != 0 {
		T = V
		goto g
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if aJ == l1 {
		T = V
		goto g
	}
	if l1 != -1 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+336)) = -1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4)))
	W = 1
	*I(p.Add(a, v(u(c))+572)) = aK + W
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4)))
	*I(p.Add(a, v(u(c))+580)) = aL + W
	l = l0 + 148
	w = *I(p.Add(a, v(u(c))+444))
	if w == 0 {
		goto n
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if E == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = l
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = E
	*I(p.Add(a, u(w))) = l
p:
	*I(p.Add(a, v(u(c))+444)) = l
	*I(p.Add(a, v(u(l0))+152)) = w
	return 0
g:
	return T
m:
	x = c + 704
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aM&15 != 0 {
		goto q
	}
	X = 0
	aN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(4), 4))), base.Ui32(X), base.Ui32(i(10))))
	if aN == X {
		goto r
	}
q:
	aO = Fn9547(m, x, 0)
	a = m.M
r:
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	if o < n {
		d = n
		goto b
	}
	switch l1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
		d = n
	}
b:
	c2 = Fn9550(m, x)
	a = m.M
	T = d
	goto g
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
	goto p
v:
	c0 = m.G1
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0+496)), 0, 4)))
	d = c1
	goto b
t:
	cx = *I(p.Add(a, v(u(l0))+336))
	if cx != 0 {
		goto j
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	if cy != 1 {
		goto j
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
	cA = Fn61012(m, o, 1, cz|32)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto w
	}
	cC = m.G1
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC+496)), 0, 4)))
	d = cD
	goto b
s:
	ca = *I(p.Add(a, v(u(l0))+336))
	if ca != 1 {
		goto x
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4)))
	if at != 1 {
		au = at
		goto y
	}
	cb = Fn61012(m, o, 0, 32)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto v
	}
	cd = *I(p.Add(a, v(u(c))+572))
	au = cd
y:
	av = 0
	*I(p.Add(a, v(u(l0))+336)) = av
	*I(p.Add(a, v(u(c))+572)) = au + -1
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	*I(p.Add(a, v(u(c))+576)) = ce + 1
	d = av
	goto b
u:
	Fn60915(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+336))
	if Y != 0 {
		goto z
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	Z = -1
	aa = aQ + Z
	*I(p.Add(a, v(u(c))+576)) = aa
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4)))
	*I(p.Add(a, v(u(c))+580)) = aR + Z
	h = aa
	g = 0
d:
	a9 = i(*B(p.Add(a, v(u(l0))+296)))
	if a9&18 == 0 {
		k = g
		goto k
	}
	ba = Fn52094(m, l0+368)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		k = g
		goto k
	}
	bc = m.G1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+496)), 0, 4)))
	be = *I(p.Add(a, u(l0)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 456, 4)))
	Fn61061(m, 126, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(l0)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 200, 1))))
	bi = bh | 2
	*B(p.Add(a, v(u(ah))+200)) = b(bi)
	Fn60824(m, l0, 0, 513557, 91)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	k = bd
k:
	if h != 0 {
		f = k
		goto c
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 597, 1))))
	if bk != 1 {
		e = k
		goto h
	}
	bl = *I(p.Add(a, v(u(c))+572))
	if bl != 0 {
		e = k
		goto h
	}
	q = *I(p.Add(a, u(l0)))
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 736, 8)))
	aF = *J(p.Add(a, v(u(q))+64))
	if c3 == aF {
		goto e
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 744, 4)))
	if u(bm) < 1001 {
		goto e
	}
	bn = i(*B(p.Add(a, v(u(q))+602)))
	if bn != 1 {
		aG = aF
		goto A
	}
	bo = Fn9563(m, q+748, 0)
	a = m.M
	bp = *I(p.Add(a, u(l0)))
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(bp)), 64, 8)))
	aG = c4
A:
	Fn61036(m, l0, aG)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 744, 4))) = 0
	br = i(*B(p.Add(a, v(u(F))+602)))
	if br != 1 {
		goto e
	}
	z = F + 748
B:
	aH++
	if aH&16383 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ai = 0
	G = r & 2147483647
	if G == 1 {
		goto C
	}
	aj = r + -1
D:
	if G == 2147483647 {
		goto E
	}
	H = aj
F:
	bt = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(r), base.Ui32(H)))
	if r != bt {
		goto B
	}
	if H != 0 {
		goto e
	}
	if bs != 0 {
		goto G
	}
	if -1 < r {
		goto e
	}
G:
	bu = Fn9368(m, z, G)
	a = m.M
e:
	ak = *I(p.Add(a, v(u(c))+516))
	*I(p.Add(a, v(u(c))+520)) = ak
	*I(p.Add(a, v(u(c))+104)) = ak
	al = *I(p.Add(a, v(u(l0))+208))
	*I(p.Add(a, v(u(l0))+212)) = al
	*I(p.Add(a, v(u(c))+108)) = al
	bv = *I(p.Add(a, v(u(l0))+216))
	am = 1
	K = bv + am
	*I(p.Add(a, v(u(l0))+216)) = K
	*I(p.Add(a, v(u(l0))+220)) = K
	*I(p.Add(a, v(u(c))+112)) = K
	bw = *I(p.Add(a, v(u(c))+556))
	bx = Fn61096(m, bw, c, am)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = 0
	*B(p.Add(a, v(u(c))+597)) = b(bz)
	bA = m.G1
	L = bA + 496
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if bx != 0 {
		goto H
	}
	N = k
I:
	bC = i(*B(p.Add(a, base.MemoryEA(m, 0, 18527628, 1))))
	if bC != 1 {
		goto J
	}
	an = *I(p.Add(a, v(u(c))+460))
	if an == 0 {
		goto K
	}
	bD = *I(p.Add(a, v(u(l0))+292))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 4)))
	bF = Fn7886(m, an, bE, 4)
	a = m.M
	bG = Fn52238(m, bD, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
K:
	bI = *I(p.Add(a, v(u(c))+556))
	bJ = Fn52238(m, bI, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, u(L)))
	bM = *I(p.Add(a, v(u(l0))+292))
	bN = Fn52238(m, bM, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *I(p.Add(a, u(L)))
	if bJ != 0 {
		goto L
	}
	ao = N
M:
	if bN != 0 {
		goto N
	}
	ap = ao
O:
	O = ap
P:
	if O != 0 {
		goto Q
	}
	e = 0
h:
	bX = *I(p.Add(a, v(u(l0))+336))
	if bX == -1 {
		f = e
		goto c
	}
	bY = *I(p.Add(a, v(u(c))+576))
	if bY == 0 {
		goto R
	}
	bZ = *I(p.Add(a, v(u(c))+556))
	b0 = Fn61012(m, bZ, 0, 48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto c
	}
	if b0 != 0 {
		goto l
	}
	f = e
c:
	*I(p.Add(a, v(u(l0))+336)) = 2
	b8 = *I(p.Add(a, v(u(l0))+296))
	*I(p.Add(a, v(u(l0))+296)) = b8 & -19
	ar = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+152))
	P = *I(p.Add(a, v(u(l0))+148))
	if P == 0 {
		as = A
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = A
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 444, 4)))
	as = b9
S:
	if A == 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = P
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 444, 4))) = as
	d = f
	goto b
a:
	return 0
z:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4)))
	ab = -1
	y = aS + ab
	*I(p.Add(a, v(u(c))+572)) = y
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4)))
	*I(p.Add(a, v(u(c))+580)) = aT + ab
	ac = 0
	if Y != 1 {
		h = y
		g = ac
		goto d
	}
	if y != 0 {
		h = y
		g = ac
		goto d
	}
	ad = 0
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 601, 1))))
	if aU != 0 {
		h = ad
		g = ad
		goto d
	}
	ae = 0
	aV = *I(p.Add(a, v(u(c))+464))
	aW = Fn60877(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(c))+556))
	aZ = Fn52113(m, aV, aW, aY, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		h = ae
		g = ae
		goto d
	}
	a1 = m.G1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+496)), 0, 4)))
	a3 = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 456, 4)))
	Fn61061(m, 126, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	af = *I(p.Add(a, u(l0)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 200, 1))))
	a7 = a6 | 2
	*B(p.Add(a, v(u(af))+200)) = b(a7)
	ag = 0
	Fn60824(m, l0, ag, 513557, 85)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = ag
	g = a2
	goto d
C:
	aj = ai
	goto D
E:
	H = ai
	goto F
H:
	N = bB
	goto I
J:
	bQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 599, 1))) = b(bQ)
	O = N
	goto P
L:
	ao = bL
	goto M
N:
	ap = bP
	goto O
Q:
	bR = *I(p.Add(a, u(l0)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 456, 4)))
	Fn61061(m, 126, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(l0)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 200, 1))))
	bV = bU | 2
	*B(p.Add(a, v(u(aq))+200)) = b(bV)
	Fn60824(m, l0, 0, 513557, 125)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = O
	goto h
l:
	b6 = m.G1
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6+496)), 0, 4)))
	f = b7
	goto c
R:
	b2 = *I(p.Add(a, v(u(c))+572))
	if b2 != 0 {
		f = e
		goto c
	}
	b3 = *I(p.Add(a, v(u(c))+556))
	b4 = Fn61012(m, b3, 2, 48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto c
	}
	if b4 == 0 {
		f = e
		goto c
	}
	goto l
x:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	if cf != 0 {
		goto i
	}
	cg = *I(p.Add(a, v(u(c))+572))
	if cg != 0 {
		goto i
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
	ci = Fn61012(m, o, 0, ch|32)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto U
	}
	ck = m.G1
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck+496)), 0, 4)))
	d = cl
	goto b
i:
	ct = Fn61071(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ay = 0
	*I(p.Add(a, v(u(l0))+336)) = ay
	cv = *I(p.Add(a, v(u(c))+576))
	az = 1
	*I(p.Add(a, v(u(c))+576)) = cv + az
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4)))
	*I(p.Add(a, v(u(c))+580)) = cw + az
	s = l0 + 148
	aA = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 444, 4)))
	if C == ay {
		goto V
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if Q == 0 {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = s
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = Q
	*I(p.Add(a, u(C))) = s
X:
	*I(p.Add(a, v(u(aA))+444)) = s
	*I(p.Add(a, v(u(l0))+152)) = C
	d = 0
	goto b
U:
	cm = *I(p.Add(a, v(u(c))+556))
	cn = Fn61097(m, cm, c, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto i
	}
	cp = m.G1
	aw = cp + 496
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cq = *I(p.Add(a, v(u(c))+556))
	cr = Fn61012(m, cq, 2, 32)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*I(p.Add(a, u(aw))) = ax
	d = ax
	goto b
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 0
	goto X
j:
	cG = i(*B(p.Add(a, v(u(c))+529)))
	if cG&128 != 0 {
		goto f
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4)))
	if cH != 0 {
		goto f
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
	cJ = Fn61012(m, o, 1, cI|32)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto Y
	}
	cL = m.G1
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL+496)), 0, 4)))
	d = cM
	goto b
w:
	aB = 1
	*I(p.Add(a, v(u(l0))+336)) = aB
	cE = *I(p.Add(a, v(u(c))+576))
	*I(p.Add(a, v(u(c))+576)) = cE + -1
	cF = *I(p.Add(a, v(u(c))+572))
	*I(p.Add(a, v(u(c))+572)) = cF + aB
	d = n
	goto b
f:
	cW = Fn61071(m, l0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	R = 1
	*I(p.Add(a, v(u(l0))+336)) = R
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4)))
	*I(p.Add(a, v(u(c))+572)) = cY + R
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4)))
	*I(p.Add(a, v(u(c))+580)) = cZ + R
	t = l0 + 148
	aE = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 444, 4)))
	if D == 0 {
		goto Z
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if S == 0 {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = t
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = S
	*I(p.Add(a, u(D))) = t
ab:
	*I(p.Add(a, v(u(aE))+444)) = t
	*I(p.Add(a, v(u(l0))+152)) = D
	d = n
	goto b
Y:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	if cN != 0 {
		goto f
	}
	cO = *I(p.Add(a, v(u(c))+556))
	cP = Fn61097(m, cO, c, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto f
	}
	cR = m.G1
	aC = cR + 496
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	cS = *I(p.Add(a, v(u(c))+556))
	cT = *I(p.Add(a, v(u(l0))+556))
	cU = Fn61012(m, cS, 2, cT|32)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*I(p.Add(a, u(aC))) = aD
	d = aD
	goto b
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 0
	goto ab
}
func Fn61195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32 {
	a := m.M
	var ba, k, ak, bb, bc, s, bd, al, E, be, am, an, ao, Y, bf, y i
	var bg, bh, bi, Z, ap, aq, bj, bk, ar, bl, as, bm, aa, at, au, bn i
	var bo, av, bp, bq, F, n, aw, ax, ay, br, P, bs, bt, bu, G, az i
	var bv, bw, aA, aB, Q, bx, aC, by, bz, bA, bB, aD, bC, ab, bD, bE i
	var bF, R, bG, bH, bI, bJ, bK, bL, bM, aE, aF, bN, aG, bO, bP, bQ i
	var bR, bS, o, c, aH, bT, bU, d, aI, bV, bW, aJ, e, aK, l, aL i
	var q, z, g, bX, bY, bZ, aM, aN, b0, t, b1, b2, A, aO, r, C i
	var T, ac, aP, b3, aQ, J, ad, aR, b4, aS, aT, U, b5, D, aU, b6 i
	var ae, aV, aW, aX, af, b7, aY, b8, b9, ca, cb, cc, cd, ce, cf, cg i
	var K, aZ, L, V, ag, ch, ci, W, N, ah, cj, ai, ck, a0, a1, a2 i
	var a3, aj, a4, a5, cl, cm, cn, co, cp, cq, cr, f i
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH j
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, a6, w, cU, cV j
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db j
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, a7, x, O, X, a8, a9 j
	_, _, _, _, _ = be, bE, b6, b7, ck
	ba = m.G0
	k = ba - 1200
	m.G0 = k
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if -1 < ak {
		s = 0
		goto j
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 300, 4)))
	s = bc
j:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	al = ak&255<<8&32512 | bd
	E = l3 + al
	be = base.B2i32(l4 != E)
	if l4 != E {
		goto k
	}
	am = 0
l:
	an = l3 + s
	ao = an + 2
	if l4 == ao {
		goto m
	}
	Y = l5
n:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	y = m.T0[bf].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, s, am, Y, Y, l2, k+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if y < 1 {
		goto o
	}
	bh = i(*H(p.Add(a, v(u(l1))+18)))
	if u(y) < u(bh<<1+8) {
		goto p
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 456, 4)))
	ap = Fn9478(m, Z)
	a = m.M
	if 64 < u(ap) {
		goto q
	}
	aq = Z
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = aq
	Fn52178(m, 126, 64, k)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bk+496)), 0, 4))) = 126
c:
	f = -1
b:
	m.G0 = k + 1200
	return f
f:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	m.T0[bp].(func(*base.Module, i, i, i))(m, l1, l4, k+32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	F = y + al
	*B(p.Add(a, v(u(l3))+1)) = b(F)
	n = 0
	if s != 0 {
		goto s
	}
	aw = n
t:
	ax = i(u(F+aw) >> 8)
	*B(p.Add(a, u(l3))) = b(ax)
	ay = i(*H(p.Add(a, v(u(l1))+10)))
	if u(ay) < u(F) {
		goto u
	}
	if 31 < u(ay-F) {
		f = n
		goto b
	}
	if l4 != E {
		f = n
		goto b
	}
	br = i(*H(p.Add(a, v(u(l1))+6)))
	if br&128 == 0 {
		f = n
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 300, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 544, 4)))
	if u(bt) < u(bs) {
		f = n
		goto b
	}
	bu = i(*B(p.Add(a, v(u(P))+528)))
	if bu&5 == 0 {
		f = n
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if az == 255 {
		goto v
	}
	aA = az
	aB = l2 + 1
w:
	if aA != G {
		f = n
		goto b
	}
	Q = i(*H(p.Add(a, v(u(P))+358)))
	bx = *I(p.Add(a, v(u(l1))+32))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 112, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 12, 4)))
	bA = m.T0[bz].(func(*base.Module, i, i, i, i, i) i)(m, aC, aB, G, an+3, G)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		f = n
		goto b
	}
	aD = Fn52206(m, 24, 16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = aD
	ab = 0
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 18527716, 4)))
	bE = Fn61025(m, aD, bD, Q, ab, 300, 50)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if s != 0 {
		f = ab
		goto b
	}
	R = s + Q + G + l3 + 5
x:
	if u(l3+F) <= u(R) {
		goto y
	}
	bG = *I(p.Add(a, v(u(l0))+100))
	bH = Fn61026(m, bG, R)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		R = R + (Q + 2)
		goto x
	}
	bJ = *I(p.Add(a, u(l0)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 456, 4)))
	Fn61061(m, 128, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bM+496)), 0, 4))) = 128
	goto c
o:
	bl = i(*H(p.Add(a, v(u(l1))+18)))
	as = 0 - y
	if u(as) < u(bl<<1+8) {
		goto z
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 456, 4)))
	at = Fn9478(m, aa)
	a = m.M
	if 64 < u(at) {
		goto A
	}
	au = aa
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = au
	Fn52178(m, 126, 64, k+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bo+496)), 0, 4))) = 126
	goto c
k:
	am = l4
	goto l
m:
	Y = 0
	goto n
a:
	return 0
p:
	ar = E - l4
	if ar == 0 {
		goto f
	}
	base.MemoryCopy(m, l4+y, l4, ar)
	goto f
q:
	aq = Z + ap + -64
	goto r
z:
	av = y - l4 + E
	if av == 0 {
		goto f
	}
	base.MemoryCopy(m, l4, l4+as, av)
	goto f
A:
	au = aa + at + -64
	goto B
s:
	aw = 32768
	goto t
u:
	aG = l9 & base.B2i32(s == 0)
	if aG != 0 {
		goto g
	}
	if l6 == 0 {
		goto g
	}
	bO = i(*H(p.Add(a, v(u(l1))+6)))
	if bO&40 != 0 {
		goto g
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 1, 1))))
	bQ = i(*B(p.Add(a, u(l6))))
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 1))) = b(bR)
	bS = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 300, 4)))
	c = i(*H(p.Add(a, v(u(l1))+14)))
	aH = o + c
	if l7 == bP+(l6+bQ<<8&32512) {
		goto C
	}
	bT = *I(p.Add(a, v(u(l0))+4))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 1))))
	if bU&1 != 0 {
		goto h
	}
	if l7 == l6+o+2 {
		goto h
	}
D:
	aJ = l7 - aH
	e = aJ - o
	switch o + -1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	default:
		a7 = -1
	}
L:
	x = a7
d:
	aK = *I(p.Add(a, v(u(l0))+164))
	l = aK
	aL = aK
	q = aJ
	z = 0
	g = l3
	O = x
M:
	bX = Fn61133(m, l0, l1, O, 3, aL, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto c
	}
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aM = 8
	aN = 32512
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	t = bZ<<(uint(aM)%32)&aN | b0
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	A = b1<<(uint(aM)%32)&aN | b2
	aO = t + A
	if -1 < base.I32_extend8_s(ax) {
		goto N
	}
	r = o
O:
	C = r + c
	T = base.I32_div_u_s(aO-r<<1+-4, C)
	ac = 0 - t
	if z != 0 {
		goto P
	}
	aP = A
Q:
	b3 = i(*H(p.Add(a, v(u(l1))+10)))
	if u(b3) < u(aP+C) {
		goto R
	}
	aQ = r + 2
	J = i(u(T)>>1)*C + aQ
	*B(p.Add(a, v(u(l))+1)) = b(J)
	if r != 0 {
		goto S
	}
	ad = 0
T:
	aR = 8
	b4 = i(u(J+ad) >> (uint(aR) % 32))
	*B(p.Add(a, u(l))) = b(b4)
	aS = 1
	aT = i(u(T+aS)>>(uint(aS)%32)) * C
	U = aT + aQ
	b5 = i(u(U+ad) >> (uint(aR) % 32))
	*B(p.Add(a, u(g))) = b(b5)
	*B(p.Add(a, v(u(g))+1)) = b(U)
	D = g + 2
	if u(J) <= u(A) {
		goto U
	}
	aU = l + A
	b6 = base.B2i32(c == 0)
	if c == 0 {
		goto V
	}
	base.MemoryCopy(m, aU, q, c)
V:
	ae = J - (A + c)
	if ae == 0 {
		goto W
	}
	base.MemoryCopy(m, aU+c, D, ae)
W:
	aV = D + ae
	if c == 0 {
		goto X
	}
	base.MemoryCopy(m, q, aV, c)
X:
	aW = aT + r
	if aW == 0 {
		goto i
	}
	base.MemoryCopy(m, D, aV+c, aW)
i:
	b8 = *I(p.Add(a, v(u(l0))+164))
	b9 = Fn61134(m, l0, l1, O, 3, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto c
	}
	cb = Fn61134(m, l0, l1, l8, 3, l6)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto c
	}
	f = 0
	goto b
v:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	aA = bv<<8 | bw
	aB = l2 + 3
	goto w
y:
	aE = Q + G + 4
	aF = 8
	bN = aE<<(uint(aF)%32) | i(u(aE&65280)>>(uint(aF)%32))
	*H(p.Add(a, u(l3))) = h(bN)
	f = ab
	goto b
g:
	bV = Fn61196(m, l0, l1, l2, l3, l5, aG)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f = bV
	goto b
h:
	d = l7 + aH - o
	switch o + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	default:
		a6 = -1
	}
af:
	w = a6
e:
	aI = *I(p.Add(a, v(u(l0))+164))
	l = l3
	aL = aI
	q = l7
	z = 1
	g = aI
	O = w
	goto M
C:
	if l7 != l6+o+2 {
		goto D
	}
	goto h
Y:
	cT = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	a6 = cT << 10
	goto af
Z:
	cR = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	cS = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	w = cR<<18 | cS<<10
	goto e
aa:
	cO = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	cP = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	cQ = j(*B(p.Add(a, u(d))))
	w = cO<<18 | cP<<10 | cQ<<26
	goto e
ab:
	cK = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	cL = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	cM = j(*B(p.Add(a, v(u(d))+1)))
	cN = j(*B(p.Add(a, u(d))))
	w = cK<<18 | cL<<10 | cM<<26 | cN<<34
	goto e
ac:
	cF = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	cG = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	cH = j(*B(p.Add(a, v(u(d))+2)))
	cI = j(*B(p.Add(a, v(u(d))+1)))
	cJ = j(*B(p.Add(a, u(d))))
	w = cF<<18 | cG<<10 | cH<<26 | cI<<34 | cJ<<42
	goto e
ad:
	cz = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	cA = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	cB = j(*B(p.Add(a, v(u(d))+3)))
	cC = j(*B(p.Add(a, v(u(d))+2)))
	cD = j(*B(p.Add(a, v(u(d))+1)))
	cE = j(*B(p.Add(a, u(d))))
	w = cz<<18 | cA<<10 | cB<<26 | cC<<34 | cD<<42 | cE<<50
	goto e
ae:
	cs = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	ct = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	cu = j(*B(p.Add(a, v(u(d))+4)))
	cv = j(*B(p.Add(a, v(u(d))+3)))
	cw = j(*B(p.Add(a, v(u(d))+2)))
	cx = j(*B(p.Add(a, v(u(d))+1)))
	cy = j(*B(p.Add(a, u(d))))
	w = cs<<18 | ct<<10 | cu<<26 | cv<<34 | cw<<42 | cx<<50 | cy<<58
	goto e
E:
	dl = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	a7 = dl << 10
	goto L
F:
	dj = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	dk = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	x = dj<<18 | dk<<10
	goto d
G:
	dg = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	dh = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	di = j(*B(p.Add(a, u(e))))
	x = dg<<18 | dh<<10 | di<<26
	goto d
H:
	dc = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	dd = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	de = j(*B(p.Add(a, v(u(e))+1)))
	df = j(*B(p.Add(a, u(e))))
	x = dc<<18 | dd<<10 | de<<26 | df<<34
	goto d
I:
	c7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	c8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	c9 = j(*B(p.Add(a, v(u(e))+2)))
	da = j(*B(p.Add(a, v(u(e))+1)))
	db = j(*B(p.Add(a, u(e))))
	x = c7<<18 | c8<<10 | c9<<26 | da<<34 | db<<42
	goto d
J:
	c1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	c2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	c3 = j(*B(p.Add(a, v(u(e))+3)))
	c4 = j(*B(p.Add(a, v(u(e))+2)))
	c5 = j(*B(p.Add(a, v(u(e))+1)))
	c6 = j(*B(p.Add(a, u(e))))
	x = c1<<18 | c2<<10 | c3<<26 | c4<<34 | c5<<42 | c6<<50
	goto d
K:
	cU = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	cV = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	cW = j(*B(p.Add(a, v(u(e))+4)))
	cX = j(*B(p.Add(a, v(u(e))+3)))
	cY = j(*B(p.Add(a, v(u(e))+2)))
	cZ = j(*B(p.Add(a, v(u(e))+1)))
	c0 = j(*B(p.Add(a, u(e))))
	x = cU<<18 | cV<<10 | cW<<26 | cX<<34 | cY<<42 | cZ<<50 | c0<<58
	goto d
N:
	r = 0
	goto O
R:
	cd = *I(p.Add(a, v(u(l0))+164))
	ce = *I(p.Add(a, u(l0)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 320, 4)))
	cg = base.I32_div_u_s(T+1, i(3))
	K = r + cg*C + 2
	if T == 5 {
		goto ag
	}
	aZ = 0
ah:
	L = K - aZ
	*B(p.Add(a, v(u(l))+1)) = b(L)
	if r != 0 {
		goto ai
	}
	V = 0
aj:
	ag = 8
	ch = i(u(L+V) >> (uint(ag) % 32))
	*B(p.Add(a, u(l))) = b(ch)
	ci = i(u(K+V) >> (uint(ag) % 32))
	*B(p.Add(a, u(g))) = b(ci)
	*B(p.Add(a, v(u(g))+1)) = b(K)
	W = cd + cf
	N = aO - (K + c + L)
	ah = N + 2
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))) = b(ah)
	cj = i(u(ah+V) >> (uint(ag) % 32))
	*B(p.Add(a, u(W))) = b(cj)
	ai = g + t - N
	if N == 0 {
		goto ak
	}
	base.MemoryCopy(m, W+2, ai, N)
ak:
	ck = base.B2i32(c == 0)
	if c == 0 {
		goto al
	}
	base.MemoryCopy(m, k+80, ai+(0-c), c)
al:
	a0 = N + c
	a1 = t - a0 + -2
	if a1 == 0 {
		goto am
	}
	base.MemoryCopy(m, a0+(g+K+ac)+2, ah+(ai+ac), a1)
am:
	a2 = l + L
	a3 = g + 2
	aj = A - (L + c)
	if aj == 0 {
		goto an
	}
	base.MemoryCopy(m, a3, a2+c, aj)
an:
	if c == 0 {
		goto ao
	}
	base.MemoryCopy(m, a3+aj, q, c)
ao:
	if c == 0 {
		goto ap
	}
	if z != 0 {
		goto aq
	}
	a4 = q
ar:
	base.MemoryCopy(m, a4, a2, c)
ap:
	if c == 0 {
		goto as
	}
	if z != 0 {
		goto at
	}
	a5 = l2
au:
	base.MemoryCopy(m, a5, k+80, c)
as:
	X = Fn61136(m, l0, l1, 3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if X == -1 {
		goto c
	}
	Fn61157(m, l0, l2+c, X)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if z != 0 {
		goto av
	}
	a8 = O
aw:
	cn = *I(p.Add(a, v(u(l0))+164))
	co = Fn61134(m, l0, l1, a8, 3, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto c
	}
	if z != 0 {
		goto ax
	}
	a9 = X
ay:
	cq = Fn61134(m, l0, l1, a9, 3, W)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto c
	}
	f = 1
	goto b
P:
	aP = t
	goto Q
S:
	ad = 32768
	goto T
U:
	aX = t + -2
	if aX == 0 {
		goto az
	}
	base.MemoryCopy(m, g+U+ac+2, D, aX)
az:
	af = U - (t + c)
	b7 = base.B2i32(c == 0)
	if c == 0 {
		goto aA
	}
	base.MemoryCopy(m, D+af, q, c)
aA:
	aY = l + J
	if c == 0 {
		goto aB
	}
	base.MemoryCopy(m, q, aY, c)
aB:
	if af == 0 {
		goto i
	}
	base.MemoryCopy(m, D, aY+c, af)
	goto i
ag:
	aZ = C
	goto ah
ai:
	V = 32768
	goto aj
aq:
	a4 = l2
	goto ar
at:
	a5 = q
	goto au
av:
	a8 = X
	goto aw
ax:
	a9 = O
	goto ay
}
func Fn61951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var N u
	a := m.M
	var z, bN, c, aC, aD, bO, O, bP, bQ, bR, q, aE, bS, bT, P, bU i
	var bV, bW, Q, bX, aF, R, aG, bY, aH, bZ, A, T, b0, b1, V, W i
	var aI, b2, X, aJ, Y, b3, Z, aa, ab, aK, aL, aM, aN, aO, ac, aP i
	var b4, b5, aQ, ad, aR, r, aS, aT, b6, b7, b8, aU, b9, aV, aW, ae i
	var aX, af, aY, ca, cb, aZ, ag, cc, C, cd, ce, cf, cg, ch, ci, cj i
	var a0, l, ah, a1, ai, aj, ak, a2, ck, f, cl, al, cm, am, a3, a4 i
	var an, ao, a5, cn, ap, D, a6, co, a7, cp, aq, a8, cq, s, ar, a9 i
	var ba, cr, bb, cs, ct, bc, d, cu, o, E, cv, cw, bd, cx, cy, cz i
	var cA, cB, be, cC, cD, bf, cE, t, bg, cF, cG, cH, cI, cJ, cK, cL i
	var cM, bh, cN, cO, cP, bi, cQ, g, cR, as, cS, at, bj, bk, au, av i
	var bl, cT, aw, F, bm, cU, bn, cV, ax, bo, cW, bp, e, cX, G, h i
	var cY, bq, H, cZ, c0, J, c1, c2, c3, c4, c5, c6, n, ay, K, c7 i
	var c8, c9, da, db, dc, dd, br, de, df, dg, bs, dh, bt, L, di, dj i
	var dk, bu, w, bv, bw, dl, dm, dn, bx, do, by, dp, az, bz, x, bA i
	var bB, dq, dr, ds, bC, dt, bD, bE, du, dv, bF, dw, y, dx, aA, bG i
	var dy, dz, bH, aB, dA, bI, dB, dC, dD, bJ, dE, dF, dG, dH, bK, dI i
	var bL, bM, dJ, dK, dL, dM, j i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bQ, bZ, ca, ct, cv, cw, cx, cy, cA, cE, cL, cP, cQ, cZ, c0, c1
	_, _, _, _, _, _, _, _, _ = c2, c4, c7, c8, c9, da, dc, dg, dy
	z = 0
	bN = m.G0
	c = bN - 416
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = z
	*B(p.Add(a, v(u(c))+24)) = b(z)
	*I(p.Add(a, v(u(c))+216)) = z
	*B(p.Add(a, v(u(c))+220)) = b(z)
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if aC != 0 {
		q = aC
		goto f
	}
	aD = 0
	bO = i(*B(p.Add(a, base.MemoryEA(m, 0, 18701336, 1))))
	if bO == aD {
		goto x
	}
	O = Fn52043(m, 18701204)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+472)) = O
	if O != 0 {
		q = O
		goto f
	}
x:
	bQ = 0
	bR = *I(p.Add(a, k[30]))
	*I(p.Add(a, k[30])) = bR + 1
	j = aD
b:
	m.G0 = c + 416
	return j
f:
	if l1 != 0 {
		goto y
	}
	aE = 4
z:
	*B(p.Add(a, v(u(c))+20)) = b(aE)
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 208, 4)))
	bT = *I(p.Add(a, v(u(l2))+204))
	P = c + 24
	bU = *I(p.Add(a, v(u(l2))+196))
	bV = *I(p.Add(a, v(u(l2))+200))
	Fn61976(m, P, bU, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Q = c + 220
	Fn61977(m, Q, bT, bS)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aF = 1
	*B(p.Add(a, v(u(c))+19)) = b(aF)
	*B(p.Add(a, v(u(c))+18)) = b(aF)
	R = 0
A:
	aG = Fn52062(m, 18701184, q, c+20, 396)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if u(aG) < 2 {
		goto B
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = aH
	bZ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aH, i(412), 4))), base.Ui32(i(1))))
	A = *I(p.Add(a, v(u(c))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 404, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 372, 4)))
	if T != b0 {
		aQ = A
		goto g
	}
	if T == 0 {
		C = A
		goto d
	}
	b1 = *I(p.Add(a, v(u(l2))+120))
	V = b1 + 56
	W = A + 420
	aI = T
C:
	b2 = 0
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4)))))
	if X == b2 {
		goto D
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Y = Fn9478(m, aJ)
	a = m.M
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 196, 4)))
	if Y != b3 {
		goto h
	}
	Z = 0
	if Y == Z {
		ac = Z
		goto i
	}
	aa = X + 4
	ab = aJ
	aK = Y
E:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if aL != aM {
		goto F
	}
	aN = 1
	aO = aK + -1
	if aO != 0 {
		aa = aa + aN
		ab = ab + aN
		aK = aO
		goto E
	}
	ac = Z
i:
	if ac != 0 {
		goto h
	}
D:
	aP = aI + -1
	if aP != 0 {
		V = V + 112
		W = W + 4
		aI = aP
		goto C
	}
	b4 = *I(p.Add(a, v(u(c))+12))
	C = b4
d:
	cd = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(8), 4))), u(cd))
	j = C
	goto b
a:
	return 0
y:
	aE = 6
	goto z
G:
	dL = 0
	dM = *I(p.Add(a, base.MemoryEA(m, 0, 18576044, 4)))
	*I(p.Add(a, k[30])) = dM + 1
	j = dL
	goto b
j:
	dJ = 0
	dK = *I(p.Add(a, base.MemoryEA(m, 0, 18576044, 4)))
	*I(p.Add(a, k[30])) = dK + 1
	j = dJ
	goto b
B:
	ce = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(8), 4))), u(ce))
	if R != 0 {
		goto H
	}
	cf = i(*S(p.Add(a, v(u(c))+20)))
	Fn62128(m, l0, cf, P, Q, c+19, c+18)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
H:
	ch = base.AtomicLoad32_8u(m, i(0), i(18576049))
	if ch != 1 {
		goto I
	}
	ci = 0
	cj = *I(p.Add(a, base.MemoryEA(m, 0, 18576044, 4)))
	*I(p.Add(a, k[30])) = cj + 1
	j = ci
	goto b
g:
	ad = 0
J:
	aR = 0
	r = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, aQ+420+ad, i(0), 4))), base.Ui32(aR)))
	if r == aR {
		goto k
	}
	aS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 336, 4))) = aS
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 340, 4)))
	b6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4)))))
	b7 = b6 & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), u(b7))
	b8 = base.AtomicLoad32_8u(m, aT, aS)
	if b8 != 1 {
		goto K
	}
	aU = 0
	base.AtomicStore32_8(m, aT, aU, aU)
K:
	b9 = base.AtomicLoad32_8u(m, i(0), i(18609177))
	if b9 != 1 {
		goto k
	}
	aV = 0
	base.AtomicStore32_8(m, aV, i(18609177), aV)
k:
	aW = ad + 4
	if aW != 260 {
		ad = aW
		goto J
	}
	ae = *I(p.Add(a, v(u(c))+12))
	aX = *I(p.Add(a, v(u(l2))+372))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 404, 4))) = aX
	if aX == 0 {
		C = ae
		goto d
	}
	af = 0
	aY = ae
L:
	ca = Fn61922(m, aY, l2, af)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aZ = af + 1
	ag = *I(p.Add(a, v(u(c))+12))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 404, 4)))
	if u(aZ) < u(cc) {
		af = aZ
		aY = ag
		goto L
	}
	C = ag
	goto d
h:
	b5 = *I(p.Add(a, v(u(c))+12))
	aQ = b5
	goto g
F:
	ac = aL - aM
	goto i
I:
	a0 = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a0, i(18576120), 4)))))
	if l == a0 {
		goto l
	}
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576056), 4)))))
	a1 = ah + l
	if u(ah) < u(a1) {
		aj = a1
		ak = ah
		goto M
	}
	ai = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ai, i(18576056), 4))), u(ai))
	aj = l
	ak = ai
M:
	if u(aj) <= u(ak) {
		goto l
	}
	a2 = ak
N:
	ck = base.I32_rem_u_s(a2, l)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ck<<2, i(18576192), 4)))))
	if f == 0 {
		goto O
	}
	cl = base.AtomicLoad32_8u(m, f, i(0))
	if cl != 0 {
		goto m
	}
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	cm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	a3 = am + al
	if u(am) < u(a3) {
		an = am
		ao = a3
		goto P
	}
	a4 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), u(a4))
	an = a4
	ao = al
P:
	if u(ao) <= u(an) {
		goto n
	}
	a5 = an
Q:
	N++
	if N&8191 == 0 {
		base.SpinRelax()
	}
	cn = base.I32_rem_u_s(a5, al)
	ap = cm + cn*704
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ap, i(0), 4)))))
	if D&3 != 0 {
		goto o
	}
	a6 = D | 1
	co = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ap, i(0), 4))), base.Ui32(D), base.Ui32(a6)))
	if co != D {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = a6
	aq = ap
R:
	if aq != 0 {
		bp = f
		e = aq
		goto p
	}
O:
	a8 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576056), 4))), base.Ui32(i(1))))
	if u(a8) < u(aj) {
		a2 = a8
		goto N
	}
l:
	cq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576184), 4)))))
	if u(cq) <= u(l) {
		goto q
	}
	s = l<<2 + 18576192
	ar = l
S:
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	if a9 != 0 {
		g = a9
		goto T
	}
	ba = 18592580
	cr = i(*B(p.Add(a, base.MemoryEA(m, 18592580, 0, 1))))
	if cr&15 != 0 {
		goto U
	}
	bb = 0
	cs = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ba, i(4), 4))), base.Ui32(bb), base.Ui32(i(10))))
	if cs == bb {
		goto V
	}
U:
	ct = Fn9547(m, ba, 0)
	a = m.M
V:
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	if bc != 0 {
		bi = bc
		goto W
	}
	d = Fn9012(m, 80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.MemoryFill(m, d, i(0), i(80))
	o = 0
	E = 1
	base.AtomicStore32_8(m, o, i(18666816), E)
	cv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666820), 4))), base.Ui32(E)))
	cw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666840), 4))), base.Ui32(E)))
	bd = 80
	cx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666828), 4))), base.Ui32(bd)))
	cy = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666848), 4))), base.Ui32(bd)))
	cz = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(18666836), 4))), base.Ui32(E)))
	if cz != 0 {
		goto X
	}
	cA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
X:
	cB = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(cB) {
		goto Y
	}
	be = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, be, i(18666844), 4))), u(be))
Y:
	cC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576184), 4)))))
	if u(ar+1) < u(cC) {
		bf = 4096
		goto Z
	}
	cD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576188), 4)))))
	bf = cD
Z:
	cE = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4))), u(bf))
	t = 0
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(18592576), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(t))
	cF = 1
	base.AtomicStore32_8(m, d, t, cF)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(t))
	cG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if cG == t {
		goto aa
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	cI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	cJ = Fn61769(m, cH, cI, 704, 32)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(cJ))
	cM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	if cM == 0 {
		goto ab
	}
	bh = 0
	base.AtomicStore32_8(m, d, bh, bh)
aa:
	cN = 18576044
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(76), 4))), u(cN))
	cO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), u(d))
	cP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, cO, i(18576120), 4))), base.Ui32(i(1))))
	bi = d
W:
	cQ = Fn9550(m, 18592580)
	a = m.M
	g = bi
T:
	cR = base.AtomicLoad32_8u(m, g, i(0))
	if cR != 0 {
		goto r
	}
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	cS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	bj = at + as
	if u(at) < u(bj) {
		au = at
		av = bj
		goto ac
	}
	bk = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), u(bk))
	au = bk
	av = as
ac:
	if u(av) <= u(au) {
		goto s
	}
	bl = au
ad:
	N++
	if N&8191 == 0 {
		base.SpinRelax()
	}
	cT = base.I32_rem_u_s(bl, as)
	aw = cS + cT*704
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aw, i(0), 4)))))
	if F&3 != 0 {
		goto t
	}
	bm = F | 1
	cU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aw, i(0), 4))), base.Ui32(F), base.Ui32(bm)))
	if cU != F {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = bm
	ax = aw
ae:
	if ax != 0 {
		bp = g
		e = ax
		goto p
	}
	bo = ar + 1
	cW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576184), 4)))))
	if u(cW) <= u(bo) {
		goto q
	}
	s = s + 4
	ar = bo
	goto S
c:
	di = i(*B(p.Add(a, v(u(c))+19)))
	*B(p.Add(a, v(u(e))+4)) = b(di)
	dj = i(*B(p.Add(a, v(u(c))+18)))
	*B(p.Add(a, v(u(e))+5)) = b(dj)
	dk = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(412), 4))), u(dk))
	bu = 0
	w = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, e, i(416), 4))), base.Ui32(bu)))
	if w == bu {
		goto u
	}
	bv = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 328, 4))) = bv
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 332, 4)))
	dl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	dm = dl & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(dm))
	dn = base.AtomicLoad32_8u(m, bw, bv)
	if dn != 1 {
		goto af
	}
	bx = 0
	base.AtomicStore32_8(m, bw, bx, bx)
af:
	do = base.AtomicLoad32_8u(m, i(0), i(18592613))
	if do != 1 {
		goto u
	}
	by = 0
	base.AtomicStore32_8(m, by, i(18592613), by)
u:
	dp = *I(p.Add(a, v(u(c))+12))
	az = 0
ag:
	bz = 0
	x = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, dp+420+az, i(0), 4))), base.Ui32(bz)))
	if x == bz {
		goto v
	}
	bA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 336, 4))) = bA
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 340, 4)))
	dq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	dr = dq & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), u(dr))
	ds = base.AtomicLoad32_8u(m, bB, bA)
	if ds != 1 {
		goto ah
	}
	bC = 0
	base.AtomicStore32_8(m, bB, bC, bC)
ah:
	dt = base.AtomicLoad32_8u(m, i(0), i(18609177))
	if dt != 1 {
		goto v
	}
	bD = 0
	base.AtomicStore32_8(m, bD, i(18609177), bD)
v:
	bE = az + 4
	if bE != 260 {
		az = bE
		goto ag
	}
	du = *I(p.Add(a, v(u(c))+12))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 372, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(du)), 404, 4))) = dv
	bF = Fn52057(m, 18701184, q, c+12)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+12))
	if bF != 0 {
		goto ai
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 404, 4)))
	if dx == 0 {
		bI = y
		goto aj
	}
	aA = 0
	bG = y
ak:
	dy = Fn61922(m, bG, l2, aA)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bH = aA + 1
	aB = *I(p.Add(a, v(u(c))+12))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 404, 4)))
	if u(bH) < u(dA) {
		aA = bH
		bG = aB
		goto ak
	}
	bI = aB
aj:
	dB = *I(p.Add(a, v(u(c))+8))
	dC = dB&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bI, i(0), 4))), u(dC))
	dD = *I(p.Add(a, v(u(c))+12))
	j = dD
	goto b
e:
	L = *I(p.Add(a, v(u(c))+412))
	if 191 < u(L+-1) {
		goto al
	}
	*I(p.Add(a, v(u(e))+400)) = L
	if L == 0 {
		goto c
	}
	base.MemoryCopy(m, e+208, Q, L)
	goto c
am:
	*I(p.Add(a, v(u(e))+204)) = 0
	goto e
q:
	bs = 0
	dh = *I(p.Add(a, base.MemoryEA(m, 0, 18576044, 4)))
	bt = 1
	*I(p.Add(a, k[30])) = dh + bt
	base.AtomicStore32_8(m, bs, i(18576049), bt)
	j = bs
	goto b
ab:
	h = *I(p.Add(a, u(bg)))
	cY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	if bq == 0 {
		goto w
	}
	Fn9058(m, bq)
	a = m.M
	H = 1
	base.AtomicStore32_8(m, h, i(192), H)
	cZ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(200), 4))), base.Ui32(H)))
	c0 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(212), 4))), base.Ui32(H)))
	J = 704 * cY
	c1 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(208), 4))), base.Ui32(J)))
	c2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(220), 4))), base.Ui32(J)))
	c3 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(H)))
	if c3 != 0 {
		goto an
	}
	c4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(i(1))))
an:
	c5 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), base.Ui32(J)))
	if u(J) <= u(c5) {
		goto w
	}
	c6 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), u(c6))
w:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(n))
	ay = 80
	Fn9018(m, d, ay)
	a = m.M
	K = 1
	base.AtomicStore32_8(m, n, i(18666816), K)
	c7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(18666824), 4))), base.Ui32(K)))
	c8 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(18666836), 4))), base.Ui32(K)))
	c9 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(18666832), 4))), base.Ui32(ay)))
	da = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(18666844), 4))), base.Ui32(ay)))
	db = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(18666840), 4))), base.Ui32(K)))
	if db != 0 {
		goto ao
	}
	dc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
ao:
	dd = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(dd) {
		goto ap
	}
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, br, i(18666848), 4))), u(br))
ap:
	de = 0
	df = *I(p.Add(a, base.MemoryEA(m, 0, 18576044, 4)))
	*I(p.Add(a, k[30])) = df + 1
	dg = Fn9550(m, 18592580)
	a = m.M
	j = de
	goto b
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 408, 4))) = bp
	cX = i(*B(p.Add(a, v(u(c))+20)))
	*B(p.Add(a, v(u(e))+8)) = b(cX)
	*I(p.Add(a, v(u(c))+12)) = e
	if e+8 == c+20 {
		goto c
	}
	G = *I(p.Add(a, v(u(c))+216))
	if 191 < u(G+-1) {
		goto am
	}
	*I(p.Add(a, v(u(e))+204)) = G
	if G == 0 {
		goto e
	}
	base.MemoryCopy(m, e+12, P, G)
	goto e
m:
	aq = 0
	goto R
n:
	cp = 1
	base.AtomicStore32_8(m, f, i(0), cp)
	goto m
o:
	a7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	if u(a7) < u(ao) {
		a5 = a7
		goto Q
	}
	goto n
r:
	ax = 0
	goto ae
s:
	cV = 1
	base.AtomicStore32_8(m, g, i(0), cV)
	goto r
t:
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	if u(bn) < u(av) {
		bl = bn
		goto ad
	}
	goto s
al:
	*I(p.Add(a, v(u(e))+400)) = 0
	goto c
ai:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 408, 4)))
	dE = *I(p.Add(a, v(u(c))+8))
	dF = dE & -4
	dG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(dF))
	dH = base.AtomicLoad32_8u(m, bJ, dG)
	if dH != 1 {
		goto aq
	}
	bK = 0
	base.AtomicStore32_8(m, bJ, bK, bK)
aq:
	dI = base.AtomicLoad32_8u(m, i(0), i(18576049))
	if dI != 1 {
		goto ar
	}
	bL = 0
	base.AtomicStore32_8(m, bL, i(18576049), bL)
ar:
	if bF < 1 {
		goto G
	}
	bM = R + 1
	if bM != 4 {
		R = bM
		goto A
	}
	goto j
	goto j
}
func Fn64953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, c, h, o, q, ai, r, s, k, e, t, l, aj, d, w, ak i
	var al, am, an, x, ao, ap, aq, ar, y, as, at, au, av, z, aw, ax i
	var ay, az, aA, A, aB, aC, aD, aE, C, aF, aG, aH, aI, aJ, D, aK i
	var aL, aM, aN, E, aO, aP, aQ, aR, aS, F, aT, aU, aV, aW, G, aX i
	var aY, aZ, a0, a1, H, a2, a3, a4, a5, J, a6, a7, a8, a9, ba, K i
	var bb, bc, bd, be, L, bf, bg, bh, bi, bj, N, bk, bl, bm, bn, O i
	var bo, bp, bq, br, bs, P, bt, bu, bv, bw, Q, bx, by, bz, bA, bB i
	var R, bC, bD, bE, bF, S, bG, bH, bI, bJ, bK, T, bL, bM, bN, bO i
	var U, bP, bQ, bR, bS, bT, V, bU, bV, bW, bX, W, bY, bZ, b0, b1 i
	var b2, g, b3, b4, X, b5, b6, b7, Y, Z, b8, aa, b9, ca, ab, cb i
	var cc, cd, ce, cf, cg, ch, ci, cj, ac, ad, ck, cl, cm, cn, co, cp i
	var cq, cr, cs, ct, cu, ae, n, cv, cw, cx, cy, af, cz, cA, cB, cC i
	var cD, ag, cE, cF, cG, cH, cI, f i
	var cJ, cK, cL j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = am, au, aD, aM, aV, a4, bd, bm, bv, bE, bN, bW, cd, cp, cB, cG
	ah = m.G0
	c = ah - 16
	m.G0 = c
	if l0 == 0 {
		f = 1
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 896, 4)))
	if o != 0 {
		s = o
		k = h
		goto g
	}
	q = Fn28607(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 896, 4))) = q
	s = q
	k = r
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if t != 0 {
		d = t
		goto h
	}
	l = Fn9012(m, 48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.MemoryFill(m, l, i(0), i(48))
	*I(p.Add(a, v(u(e))+12)) = l
	d = l
h:
	switch l1 + -1024 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	default:
	}
	ch = Fn28618(m, k, l1, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto c
	}
b:
	f = 0
d:
	m.G0 = c + 16
	return f
c:
	f = 1
	goto d
A:
	ag = *I(p.Add(a, v(u(c))+4))
	if ag == 0 {
		f = g
		goto d
	}
	cE = *I(p.Add(a, v(u(c))+8))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 8, 4)))
	cG = m.T0[cF].(func(*base.Module, i) i)(m, ag)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto B
	}
	f = g
	goto d
C:
	ae = 0
	*B(p.Add(a, v(u(e))+4)) = b(ae)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 780, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4260, 4)))
	cw = Fn64790(m, cv, 281690, 61030, ae, b4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto e
	}
	if cw != 0 {
		goto A
	}
	*I(p.Add(a, u(e))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = n
	cy = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cy)), 888, 4))) = n
	af = *I(p.Add(a, v(u(c))+4))
	if af == 0 {
		goto b
	}
	cz = *I(p.Add(a, v(u(c))+8))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 8, 4)))
	cB = m.T0[cA].(func(*base.Module, i) i)(m, af)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto D
	}
	goto b
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = l2
	*I(p.Add(a, u(e))) = cl
	cu = 1
	*B(p.Add(a, v(u(e))+4)) = b(cu)
	goto b
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto E
a:
	co = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	if co == 0 {
		goto G
	}
	m.ExcPending = 1
	goto f
H:
	ad = Fn9012(m, 792)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn29202(m, ad, 28271, 23988180, l2)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto I
	}
	goto F
v:
	if l2 != 0 {
		goto J
	}
	ac = 314158
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = ac
	goto b
w:
	if l2 != 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = 281690
	goto b
x:
	if l2 != 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = 61030
	goto b
y:
	if l2 != 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = 0
	goto b
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 1))) = b(base.B2i32(l2 != 0))
	goto b
O:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, u(d))) = cg
	goto b
u:
	if l2 != 0 {
		goto H
	}
	g = 1
	b3 = i(*B(p.Add(a, v(u(e))+4)))
	if b3 != 0 {
		f = g
		goto d
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 640, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = X
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	b6 = m.T0[b5].(func(*base.Module, i, i) i)(m, 220006, c+4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		f = g
		goto d
	}
	Y = *I(p.Add(a, v(u(c))+4))
	if Y == 0 {
		f = g
		goto d
	}
	Z = 0
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = m.T0[b8].(func(*base.Module, i, i) i)(m, Z, Z)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto P
	}
	goto C
t:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if V == 0 {
		goto Q
	}
	bU = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 8, 4)))
	bW = m.T0[bV].(func(*base.Module, i) i)(m, V)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
Q:
	if l2 != 0 {
		goto R
	}
	W = 222916
S:
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i, i) i)(m, W, c+12)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto c
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+44)) = b2
	goto b
s:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if T == 0 {
		goto T
	}
	bL = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 4)))
	bN = m.T0[bM].(func(*base.Module, i) i)(m, T)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
T:
	if l2 != 0 {
		goto U
	}
	U = 223300
V:
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i) i)(m, U, c+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto c
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+40)) = bT
	goto b
r:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if R == 0 {
		goto W
	}
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 8, 4)))
	bE = m.T0[bD].(func(*base.Module, i) i)(m, R)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
W:
	if l2 != 0 {
		goto X
	}
	S = 223383
Y:
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	bI = m.T0[bH].(func(*base.Module, i, i) i)(m, S, c+12)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto c
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+36)) = bK
	goto b
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if P == 0 {
		goto Z
	}
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, P)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
Z:
	if l2 != 0 {
		goto aa
	}
	Q = 223433
ab:
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	bz = m.T0[by].(func(*base.Module, i, i) i)(m, Q, c+12)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto c
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+32)) = bB
	goto b
p:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if N == 0 {
		goto ac
	}
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, N)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
ac:
	if l2 != 0 {
		goto ad
	}
	O = 223174
ae:
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	bq = m.T0[bp].(func(*base.Module, i, i) i)(m, O, c+12)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto c
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+28)) = bs
	goto b
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if K == 0 {
		goto af
	}
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, K)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
af:
	if l2 != 0 {
		goto ag
	}
	L = 223251
ah:
	bf = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i) i)(m, L, c+12)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto c
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+24)) = bj
	goto b
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if H == 0 {
		goto ai
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, H)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
ai:
	if l2 != 0 {
		goto aj
	}
	J = 223014
ak:
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i) i)(m, J, c+12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto c
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+20)) = ba
	goto b
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if F == 0 {
		goto al
	}
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, F)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
al:
	if l2 != 0 {
		goto am
	}
	G = 223129
an:
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i) i)(m, G, c+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto c
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+16)) = a1
	goto b
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if D == 0 {
		goto ao
	}
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, D)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
ao:
	if l2 != 0 {
		goto ap
	}
	E = 222972
aq:
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, E, c+12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = aS
	goto b
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if A == 0 {
		goto ar
	}
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, A)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
ar:
	if l2 != 0 {
		goto as
	}
	C = 222588
at:
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i) i)(m, C, c+12)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+8)) = aJ
	goto b
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if y == 0 {
		goto au
	}
	as = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, y)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
au:
	if l2 != 0 {
		goto av
	}
	z = 223507
aw:
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, z, c+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto c
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+4)) = aA
	goto b
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if w == 0 {
		goto ax
	}
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
ax:
	if l2 != 0 {
		goto ay
	}
	x = 222673
az:
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, x, c+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto O
	}
	goto c
ay:
	x = l2
	goto az
av:
	z = l2
	goto aw
as:
	C = l2
	goto at
ap:
	E = l2
	goto aq
am:
	G = l2
	goto an
aj:
	J = l2
	goto ak
ag:
	L = l2
	goto ah
ad:
	O = l2
	goto ae
aa:
	Q = l2
	goto ab
X:
	S = l2
	goto Y
U:
	U = l2
	goto V
R:
	W = l2
	goto S
P:
	ca = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ab == 0 {
		goto aA
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 8, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, ab)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto aB
	}
aA:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
aB:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = cj
	goto b
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = l2
	goto b
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = l2
	goto b
J:
	ac = l2
	goto K
I:
	cn = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, ad, 792)
	a = m.M
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
G:
	m.G0 = c
	cp = Fn9042(m, i(cL))
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto f
	}
	Fn52473(m, 93010)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto f
	}
	Fn9043(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto f
	}
	f = 1
	goto d
e:
	return 0
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, g, d, c, cI, aS, ap, aT, cJ, h, cK, cL, aU, aq, aV, cM i
	var aW, aX, aY, ar, W, X, cN, Y, A, Z, aZ, a0, a1, a2, as, a3 i
	var a4, a5, at, a6, a7, cO, cP, au, av, k, a8, a9, ba, bb, bc, bd i
	var aw, cQ, aa, be, bf, ab, ax, ay, cR, cS, C, bg, bh, bi, az, bj i
	var bk, bl, aA, bm, bn, bo, cT, D, bp, bq, ac, br, cU, bs, ad, E i
	var aB, cV, bt, bu, bv, bw, bx, by, bz, bA, bB, F, ae, bC, bD, bE i
	var af, G, K, L, bF, bG, aC, bH, bI, bJ, bK, bL, aD, l, aE, aF i
	var cW, cX, bM, bN, ag, bO, aG, bP, bQ, bR, n, N, cY, cZ, bS, o i
	var aH, c0, c1, bT, q, ah, bU, r, aI, aJ, bV, c2, aK, c3, bW, bX i
	var bY, bZ, b0, b1, b2, b3, O, aL, b4, b5, b6, ai, aM, aj, e, c4 i
	var b7, aN, ak, b8, aO, c5, P, b9, al, ca, cb, cc, s, cd, ce, cf i
	var cg, ch, Q, t, c6, c7, ci, aP, w, c8, c9, cj, f, am, ck, cl i
	var cm, cn, co, x, cp, cq, cr, cs, ct, R, y, da, db, cu, aQ, z i
	var dc, dd, cv, aR, cw, an, ao, cx, S, cy i
	var de, cz, cA, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, cB, cC j
	var T, cD, cE, cF, V, cG j
	cH = m.G0
	g = cH - 256
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aS = i(1) << (uint(cI) % 32)
	ap = *I(p.Add(a, v(u(l0))+16))
	if u(aS) < u(c-ap) {
		goto o
	}
	aT = ap
p:
	cJ = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+180))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	cz = de * -3523014627271114752
	cL = *I(p.Add(a, v(u(h))+36))
	aU = base.I32_wrap_i64(j(v(cz) >> (uint(base.I64_extend_i32_u(56-cL)) % 64)))
	aq = 4
	aV = i(u(aU)>>(uint(aq)%32)) & 268435440
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	aW = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if u(aX) < u(aq) {
		goto q
	}
	aY = aq
r:
	cA = *J(p.Add(a, v(u(l0))+80))
	ar = *I(p.Add(a, v(u(l0))+36))
	W = *I(p.Add(a, v(u(l0))+40))
	X = *I(p.Add(a, v(u(l0))+92))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if cN != 0 {
		goto s
	}
	Y = l0 + 44
	A = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-A) {
		goto t
	}
	ab = A
	ax = W
	ay = X
c:
	if u(c) <= u(ab) {
		goto u
	}
	cR = *I(p.Add(a, v(u(l0))+4))
	cS = *I(p.Add(a, v(u(l0))+36))
	C = ab
v:
	bg = Y + C&7<<2
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(cR+8+C)), 0, 8)))
	dm = *J(p.Add(a, v(u(l0))+80))
	dn = j(v(dl*-3523014627271114752^dm) >> (uint(base.I64_extend_i32_u(56-cS)) % 64))
	*U(p.Add(a, u(bg))) = u(dn)
	bi = i(u(bh)>>4) & 268435440
	az = ax + bi
	bj = 15
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if bk&bj == 1 {
		goto w
	}
	bl = 0
x:
	aA = bl + (bk+-1)&15
	*B(p.Add(a, u(az))) = b(aA)
	*B(p.Add(a, base.MemoryEA(m, v(u(az+aA)), 0, 1))) = b(bh)
	bm = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+bi<<(uint(bm)%32)+aA<<(uint(bm)%32))), 0, 4))) = C
	bn = C + 1
	if u(bn) < u(c) {
		C = bn
		goto v
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = c
	bo = Y + c&7<<2
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	do = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	dp = j(v(do*-3523014627271114752^cA) >> (uint(base.I64_extend_i32_u(56-ar)) % 64))
	*U(p.Add(a, u(bo))) = u(dp)
	D = cT
y:
	if cJ != 0 {
		goto z
	}
	bp = aT
A:
	bq = cK + aV
	ac = d + aW
	br = i(1) << (uint(aY) % 32)
	cU = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cU + D
	bs = i(u(D)>>4) & 268435440
	ad = W + bs
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	aB = 20
	cB = 0
B:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aB+-8)), 0, 4)))
	bt = cV ^ D&255*16843009
	bu = -2139062144
	cC = cB<<4 | base.I64_extend_i32_u(i(u((bt|bu+-16843009|bt)&bu*2113665)>>28))
	bv = aB + -4
	if 7 < u(bv) {
		aB = bv
		cB = cC
		goto B
	}
	bw = X + bs<<2
	bx = base.I32_wrap_i64(cC)
	by = 65535
	if bx&by != by {
		goto C
	}
	K = 0
	L = br
b:
	bF = 15
	if E&bF == 1 {
		goto D
	}
	bG = 0
E:
	aC = bG + (E+-1)&15
	*B(p.Add(a, u(ad))) = b(aC)
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+aC)), 0, 1))) = b(D)
	bH = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bH + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bw+aC<<2)), 0, 4))) = bH
	if K != 0 {
		goto F
	}
	r = 3
d:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 1))))
	aJ = *I(p.Add(a, u(h)))
	bV = *I(p.Add(a, v(u(h))+4))
	c2 = *I(p.Add(a, v(u(h))+12))
	aK = 20
	cE = 0
G:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(bq+aK+-8)), 0, 4)))
	bW = c3 ^ aU&255*16843009
	bX = -2139062144
	cF = cE<<4 | base.I64_extend_i32_u(i(u((bW|bX+-16843009|bW)&bX*2113665)>>28))
	bY = aK + -4
	if 7 < u(bY) {
		aK = bY
		cE = cF
		goto G
	}
	bZ = base.I32_wrap_i64(cF)
	b0 = 65535
	if bZ&b0 == b0 {
		S = r
		goto a
	}
	if L == 0 {
		S = r
		goto a
	}
	b1 = bZ ^ -1
	b2 = 15
	b3 = 0
	O = b3
	V = base.I64_extend_i32_u(i(j(i(u(b1&65535)>>(uint(aI&b2)%32)))|j(b1<<(uint((b3-aI)&b2)%32)))) & 65535
	aL = L
H:
	if V == 0 {
		goto I
	}
	b4 = base.I32_ctz(base.I32_wrap_i64(V))
J:
	b5 = (b4 + aI) & 15
	if b5 == 0 {
		ai = O
		aM = aL
		goto K
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(cM+aV<<2+b5<<2)), 0, 4)))
	if u(b6) < u(c2) {
		aj = O
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+O<<2)), 0, 4))) = b6
	ai = O + 1
	aM = aL + -1
K:
	cG = (V + -1) & V
	if cG == 0 {
		aj = ai
		goto e
	}
	if aM != 0 {
		O = ai
		V = cG
		aL = aM
		goto H
	}
	aj = ai
e:
	if aj == 0 {
		S = r
		goto a
	}
	e = l1 + 4
	c4 = *I(p.Add(a, u(l1)))
	b7 = aj
	aN = g
	ak = r
L:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = bV + b8
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if c5 != c4 {
		ao = ak
		goto f
	}
	P = aO + 4
	b9 = e + (aJ - P)
	if u(b9) < u(l2) {
		goto M
	}
	al = l2
N:
	ca = al + -3
	if u(ca) <= u(e) {
		Q = P
		t = e
		goto g
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if cb != cc {
		goto O
	}
	cy = 8
	s = 0
P:
	cd = l1 + cy + s
	if u(ca) <= u(cd) {
		goto Q
	}
	ce = s + 4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aO+cy+s)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if cf == cg {
		s = ce
		goto P
	}
	f = i(u(base.I32_ctz(cg^cf))>>3) + ce
h:
	if P+f != aJ {
		cw = f
		goto R
	}
	am = e + f
	ck = l2 + -3
	if u(am) < u(ck) {
		goto S
	}
	R = ac
	y = am
T:
	if u(l2+-1) <= u(y) {
		aQ = R
		z = y
		goto i
	}
	da = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if da != db {
		aQ = R
		z = y
		goto i
	}
	cu = 2
	aQ = R + cu
	z = y + cu
i:
	if u(l2) <= u(z) {
		cv = z
		goto U
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cv = z + base.B2i32(dc == dd)
U:
	aR = cv - am
j:
	cw = aR + f
R:
	an = cw + 4
	if u(an) <= u(ak) {
		ao = ak
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + aJ + 3 - (aW + bV + b8)
	if l1+an == l2 {
		S = an
		goto a
	}
	ao = an
f:
	cx = b7 + -1
	if cx != 0 {
		b7 = cx
		aN = aN + 4
		ak = ao
		goto L
	}
	S = ao
a:
	m.G0 = g + 256
	return S
o:
	aT = c - aS
	goto p
q:
	aY = aX
	goto r
s:
	*I(p.Add(a, v(u(l0))+28)) = c
	D = base.I32_wrap_i64(j(v(cz^cA) >> (uint(base.I64_extend_i32_u(56-ar)) % 64)))
	goto y
t:
	if 4294967199 < u(A) {
		au = W
		av = X
		goto V
	}
	Z = 0
W:
	aZ = A + Z
	a0 = Y + aZ&7<<2
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	df = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+A+Z)), 0, 8)))
	dg = *J(p.Add(a, v(u(l0))+80))
	dh = j(v(df*-3523014627271114752^dg) >> (uint(base.I64_extend_i32_u(56-ar)) % 64))
	*U(p.Add(a, u(a0))) = u(dh)
	a2 = i(u(a1)>>4) & 268435440
	as = W + a2
	a3 = 15
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if a4&a3 == 1 {
		goto X
	}
	a5 = 0
Y:
	at = a5 + (a4+-1)&15
	*B(p.Add(a, u(as))) = b(at)
	*B(p.Add(a, base.MemoryEA(m, v(u(as+at)), 0, 1))) = b(a1)
	a6 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(X+a2<<(uint(a6)%32)+at<<(uint(a6)%32))), 0, 4))) = aZ
	a7 = Z + 1
	if a7 != 96 {
		Z = a7
		goto W
	}
	cO = *I(p.Add(a, v(u(l0))+40))
	cP = *I(p.Add(a, v(u(l0))+92))
	au = cO
	av = cP
V:
	k = c + -32
	a8 = 1
	a9 = l1 + a8
	ba = d + k
	bb = a9 - ba + a8
	bc = 8
	if u(bb) < u(bc) {
		goto Z
	}
	bd = bc
aa:
	if u(a9) < u(ba) {
		goto ab
	}
	aw = bd
ac:
	if u(k+aw) <= u(k) {
		ab = k
		ax = au
		ay = av
		goto c
	}
	cQ = *I(p.Add(a, v(u(l0))+36))
	di = *J(p.Add(a, v(u(l0))+80))
	aa = k
	be = aw
ad:
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aa)), 0, 8)))
	dk = j(v(dj*-3523014627271114752^di) >> (uint(base.I64_extend_i32_u(56-cQ)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(Y+aa&7<<2)), 0, 4))) = u(dk)
	bf = be + -1
	if bf != 0 {
		aa = aa + 1
		be = bf
		goto ad
	}
	ab = k
	ax = au
	ay = av
	goto c
X:
	a5 = a3
	goto Y
Z:
	bd = bb
	goto aa
ab:
	aw = 0
	goto ac
w:
	bl = bj
	goto x
z:
	bp = ap
	goto A
C:
	bz = bx ^ -1
	bA = 15
	bB = 0
	T = base.I64_extend_i32_u(i(j(i(u(bz&65535)>>(uint(E&bA)%32)))|j(bz<<(uint((bB-E)&bA)%32)))) & 65535
	F = bB
	ae = br
ae:
	if T == 0 {
		goto af
	}
	bC = base.I32_ctz(base.I32_wrap_i64(T))
ag:
	bD = (bC + E) & 15
	if bD == 0 {
		af = F
		G = ae
		goto ah
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bw+bD<<2)), 0, 4)))
	if u(bE) < u(bp) {
		K = F
		L = ae
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+F<<2)), 0, 4))) = bE
	af = F + 1
	G = ae + -1
ah:
	cD = (T + -1) & T
	if cD == 0 {
		K = af
		L = G
		goto b
	}
	if G != 0 {
		T = cD
		F = af
		ae = G
		goto ae
	}
	K = af
	L = G
	goto b
af:
	bC = 0
	goto ag
D:
	bG = bF
	goto E
F:
	bI = -3
	bJ = 4
	bK = 3
	bL = l2 + bI
	aD = 0
	l = bK
ai:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g+aD<<2)), 0, 4)))
	aF = d + aE
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(aF+l+-3)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bI+l)), 0, 4)))
	if cW != cX {
		ah = l
		goto k
	}
	if u(l1) < u(bL) {
		goto aj
	}
	n = l1
	N = aF
ak:
	if u(l2+-1) <= u(n) {
		o = n
		aH = N
		goto l
	}
	cY = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	cZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if cY != cZ {
		o = n
		aH = N
		goto l
	}
	bS = 2
	o = n + bS
	aH = N + bS
l:
	if u(l2) <= u(o) {
		bT = o
		goto al
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bT = o + base.B2i32(c0 == c1)
al:
	q = bT - l1
m:
	if u(q) <= u(l) {
		ah = l
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bK - aE
	if l1+q == l2 {
		r = q
		goto d
	}
	ah = q
k:
	bU = aD + 1
	if bU != K {
		aD = bU
		l = ah
		goto ai
	}
	r = ah
	goto d
aj:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bN = *I(p.Add(a, u(l1)))
	if bM != bN {
		goto am
	}
	ag = 0
an:
	bO = d + bJ + aE + ag
	aG = l1 + bJ + ag
	if u(bL) <= u(aG) {
		n = aG
		N = bO
		goto ak
	}
	bP = ag + 4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if bQ == bR {
		ag = bP
		goto an
	}
	q = i(u(base.I32_ctz(bR^bQ))>>3) + bP
	goto m
am:
	q = i(u(base.I32_ctz(bN^bM)) >> 3)
	goto m
I:
	b4 = 0
	goto J
O:
	f = i(u(base.I32_ctz(cc^cb)) >> 3)
	goto h
g:
	if u(al+-1) <= u(t) {
		aP = Q
		w = t
		goto n
	}
	c6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if c6 != c7 {
		aP = Q
		w = t
		goto n
	}
	ci = 2
	aP = Q + ci
	w = t + ci
n:
	if u(al) <= u(w) {
		cj = w
		goto ao
	}
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cj = w + base.B2i32(c8 == c9)
ao:
	f = cj - e
	goto h
M:
	al = b9
	goto N
Q:
	ch = 4
	Q = P + s + ch
	t = e + s + ch
	goto g
ap:
	aR = i(u(base.I32_ctz(cm^cl)) >> 3)
	goto j
S:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if cl != cm {
		goto ap
	}
	cn = 4
	co = e + f
	x = 0
aq:
	cp = co + cn + x
	if u(ck) <= u(cp) {
		goto ar
	}
	cq = x + 4
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(ac+cn+x)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	if cr == cs {
		x = cq
		goto aq
	}
	aR = i(u(base.I32_ctz(cs^cr))>>3) + cq
	goto j
ar:
	ct = 4
	R = ac + x + ct
	y = co + x + ct
	goto T
}
func Fn65869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, g, d, c, cI, aS, ap, aT, cJ, h, cK, cL, aU, aq, aV, cM i
	var aW, aX, aY, ar, W, X, cN, Y, A, Z, aZ, a0, a1, a2, as, a3 i
	var a4, a5, at, a6, a7, cO, cP, au, av, k, a8, a9, ba, bb, bc, bd i
	var aw, cQ, aa, be, bf, ab, ax, ay, cR, cS, C, bg, bh, bi, az, bj i
	var bk, bl, aA, bm, bn, bo, cT, D, bp, bq, ac, br, cU, bs, ad, E i
	var aB, cV, bt, bu, bv, bw, bx, by, bz, bA, bB, F, ae, bC, bD, bE i
	var af, G, K, L, bF, bG, aC, bH, bI, bJ, bK, bL, aD, l, aE, aF i
	var cW, cX, bM, bN, ag, bO, aG, bP, bQ, bR, n, N, cY, cZ, bS, o i
	var aH, c0, c1, bT, q, ah, bU, r, aI, aJ, bV, c2, aK, c3, bW, bX i
	var bY, bZ, b0, b1, b2, b3, O, aL, b4, b5, b6, ai, aM, aj, e, c4 i
	var b7, aN, ak, b8, aO, c5, P, b9, al, ca, cb, cc, s, cd, ce, cf i
	var cg, ch, Q, t, c6, c7, ci, aP, w, c8, c9, cj, f, am, ck, cl i
	var cm, cn, co, x, cp, cq, cr, cs, ct, R, y, da, db, cu, aQ, z i
	var dc, dd, cv, aR, cw, an, ao, cx, S, cy i
	var de, cz, cA, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, cB, cC j
	var T, cD, cE, cF, V, cG j
	cH = m.G0
	g = cH - 256
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aS = i(1) << (uint(cI) % 32)
	ap = *I(p.Add(a, v(u(l0))+16))
	if u(aS) < u(c-ap) {
		goto o
	}
	aT = ap
p:
	cJ = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+180))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	cz = de * -3523014627193847808
	cL = *I(p.Add(a, v(u(h))+36))
	aU = base.I32_wrap_i64(j(v(cz) >> (uint(base.I64_extend_i32_u(56-cL)) % 64)))
	aq = 4
	aV = i(u(aU)>>(uint(aq)%32)) & 268435440
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	aW = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if u(aX) < u(aq) {
		goto q
	}
	aY = aq
r:
	cA = *J(p.Add(a, v(u(l0))+80))
	ar = *I(p.Add(a, v(u(l0))+36))
	W = *I(p.Add(a, v(u(l0))+40))
	X = *I(p.Add(a, v(u(l0))+92))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if cN != 0 {
		goto s
	}
	Y = l0 + 44
	A = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-A) {
		goto t
	}
	ab = A
	ax = W
	ay = X
c:
	if u(c) <= u(ab) {
		goto u
	}
	cR = *I(p.Add(a, v(u(l0))+4))
	cS = *I(p.Add(a, v(u(l0))+36))
	C = ab
v:
	bg = Y + C&7<<2
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(cR+8+C)), 0, 8)))
	dm = *J(p.Add(a, v(u(l0))+80))
	dn = j(v(dl*-3523014627193847808^dm) >> (uint(base.I64_extend_i32_u(56-cS)) % 64))
	*U(p.Add(a, u(bg))) = u(dn)
	bi = i(u(bh)>>4) & 268435440
	az = ax + bi
	bj = 15
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if bk&bj == 1 {
		goto w
	}
	bl = 0
x:
	aA = bl + (bk+-1)&15
	*B(p.Add(a, u(az))) = b(aA)
	*B(p.Add(a, base.MemoryEA(m, v(u(az+aA)), 0, 1))) = b(bh)
	bm = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+bi<<(uint(bm)%32)+aA<<(uint(bm)%32))), 0, 4))) = C
	bn = C + 1
	if u(bn) < u(c) {
		C = bn
		goto v
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = c
	bo = Y + c&7<<2
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	do = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	dp = j(v(do*-3523014627193847808^cA) >> (uint(base.I64_extend_i32_u(56-ar)) % 64))
	*U(p.Add(a, u(bo))) = u(dp)
	D = cT
y:
	if cJ != 0 {
		goto z
	}
	bp = aT
A:
	bq = cK + aV
	ac = d + aW
	br = i(1) << (uint(aY) % 32)
	cU = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cU + D
	bs = i(u(D)>>4) & 268435440
	ad = W + bs
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	aB = 20
	cB = 0
B:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aB+-8)), 0, 4)))
	bt = cV ^ D&255*16843009
	bu = -2139062144
	cC = cB<<4 | base.I64_extend_i32_u(i(u((bt|bu+-16843009|bt)&bu*2113665)>>28))
	bv = aB + -4
	if 7 < u(bv) {
		aB = bv
		cB = cC
		goto B
	}
	bw = X + bs<<2
	bx = base.I32_wrap_i64(cC)
	by = 65535
	if bx&by != by {
		goto C
	}
	K = 0
	L = br
b:
	bF = 15
	if E&bF == 1 {
		goto D
	}
	bG = 0
E:
	aC = bG + (E+-1)&15
	*B(p.Add(a, u(ad))) = b(aC)
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+aC)), 0, 1))) = b(D)
	bH = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bH + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bw+aC<<2)), 0, 4))) = bH
	if K != 0 {
		goto F
	}
	r = 3
d:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 1))))
	aJ = *I(p.Add(a, u(h)))
	bV = *I(p.Add(a, v(u(h))+4))
	c2 = *I(p.Add(a, v(u(h))+12))
	aK = 20
	cE = 0
G:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(bq+aK+-8)), 0, 4)))
	bW = c3 ^ aU&255*16843009
	bX = -2139062144
	cF = cE<<4 | base.I64_extend_i32_u(i(u((bW|bX+-16843009|bW)&bX*2113665)>>28))
	bY = aK + -4
	if 7 < u(bY) {
		aK = bY
		cE = cF
		goto G
	}
	bZ = base.I32_wrap_i64(cF)
	b0 = 65535
	if bZ&b0 == b0 {
		S = r
		goto a
	}
	if L == 0 {
		S = r
		goto a
	}
	b1 = bZ ^ -1
	b2 = 15
	b3 = 0
	O = b3
	V = base.I64_extend_i32_u(i(j(i(u(b1&65535)>>(uint(aI&b2)%32)))|j(b1<<(uint((b3-aI)&b2)%32)))) & 65535
	aL = L
H:
	if V == 0 {
		goto I
	}
	b4 = base.I32_ctz(base.I32_wrap_i64(V))
J:
	b5 = (b4 + aI) & 15
	if b5 == 0 {
		ai = O
		aM = aL
		goto K
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(cM+aV<<2+b5<<2)), 0, 4)))
	if u(b6) < u(c2) {
		aj = O
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+O<<2)), 0, 4))) = b6
	ai = O + 1
	aM = aL + -1
K:
	cG = (V + -1) & V
	if cG == 0 {
		aj = ai
		goto e
	}
	if aM != 0 {
		O = ai
		V = cG
		aL = aM
		goto H
	}
	aj = ai
e:
	if aj == 0 {
		S = r
		goto a
	}
	e = l1 + 4
	c4 = *I(p.Add(a, u(l1)))
	b7 = aj
	aN = g
	ak = r
L:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = bV + b8
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if c5 != c4 {
		ao = ak
		goto f
	}
	P = aO + 4
	b9 = e + (aJ - P)
	if u(b9) < u(l2) {
		goto M
	}
	al = l2
N:
	ca = al + -3
	if u(ca) <= u(e) {
		Q = P
		t = e
		goto g
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if cb != cc {
		goto O
	}
	cy = 8
	s = 0
P:
	cd = l1 + cy + s
	if u(ca) <= u(cd) {
		goto Q
	}
	ce = s + 4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aO+cy+s)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if cf == cg {
		s = ce
		goto P
	}
	f = i(u(base.I32_ctz(cg^cf))>>3) + ce
h:
	if P+f != aJ {
		cw = f
		goto R
	}
	am = e + f
	ck = l2 + -3
	if u(am) < u(ck) {
		goto S
	}
	R = ac
	y = am
T:
	if u(l2+-1) <= u(y) {
		aQ = R
		z = y
		goto i
	}
	da = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if da != db {
		aQ = R
		z = y
		goto i
	}
	cu = 2
	aQ = R + cu
	z = y + cu
i:
	if u(l2) <= u(z) {
		cv = z
		goto U
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cv = z + base.B2i32(dc == dd)
U:
	aR = cv - am
j:
	cw = aR + f
R:
	an = cw + 4
	if u(an) <= u(ak) {
		ao = ak
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + aJ + 3 - (aW + bV + b8)
	if l1+an == l2 {
		S = an
		goto a
	}
	ao = an
f:
	cx = b7 + -1
	if cx != 0 {
		b7 = cx
		aN = aN + 4
		ak = ao
		goto L
	}
	S = ao
a:
	m.G0 = g + 256
	return S
o:
	aT = c - aS
	goto p
q:
	aY = aX
	goto r
s:
	*I(p.Add(a, v(u(l0))+28)) = c
	D = base.I32_wrap_i64(j(v(cz^cA) >> (uint(base.I64_extend_i32_u(56-ar)) % 64)))
	goto y
t:
	if 4294967199 < u(A) {
		au = W
		av = X
		goto V
	}
	Z = 0
W:
	aZ = A + Z
	a0 = Y + aZ&7<<2
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	df = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+A+Z)), 0, 8)))
	dg = *J(p.Add(a, v(u(l0))+80))
	dh = j(v(df*-3523014627193847808^dg) >> (uint(base.I64_extend_i32_u(56-ar)) % 64))
	*U(p.Add(a, u(a0))) = u(dh)
	a2 = i(u(a1)>>4) & 268435440
	as = W + a2
	a3 = 15
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if a4&a3 == 1 {
		goto X
	}
	a5 = 0
Y:
	at = a5 + (a4+-1)&15
	*B(p.Add(a, u(as))) = b(at)
	*B(p.Add(a, base.MemoryEA(m, v(u(as+at)), 0, 1))) = b(a1)
	a6 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(X+a2<<(uint(a6)%32)+at<<(uint(a6)%32))), 0, 4))) = aZ
	a7 = Z + 1
	if a7 != 96 {
		Z = a7
		goto W
	}
	cO = *I(p.Add(a, v(u(l0))+40))
	cP = *I(p.Add(a, v(u(l0))+92))
	au = cO
	av = cP
V:
	k = c + -32
	a8 = 1
	a9 = l1 + a8
	ba = d + k
	bb = a9 - ba + a8
	bc = 8
	if u(bb) < u(bc) {
		goto Z
	}
	bd = bc
aa:
	if u(a9) < u(ba) {
		goto ab
	}
	aw = bd
ac:
	if u(k+aw) <= u(k) {
		ab = k
		ax = au
		ay = av
		goto c
	}
	cQ = *I(p.Add(a, v(u(l0))+36))
	di = *J(p.Add(a, v(u(l0))+80))
	aa = k
	be = aw
ad:
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aa)), 0, 8)))
	dk = j(v(dj*-3523014627193847808^di) >> (uint(base.I64_extend_i32_u(56-cQ)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(Y+aa&7<<2)), 0, 4))) = u(dk)
	bf = be + -1
	if bf != 0 {
		aa = aa + 1
		be = bf
		goto ad
	}
	ab = k
	ax = au
	ay = av
	goto c
X:
	a5 = a3
	goto Y
Z:
	bd = bb
	goto aa
ab:
	aw = 0
	goto ac
w:
	bl = bj
	goto x
z:
	bp = ap
	goto A
C:
	bz = bx ^ -1
	bA = 15
	bB = 0
	T = base.I64_extend_i32_u(i(j(i(u(bz&65535)>>(uint(E&bA)%32)))|j(bz<<(uint((bB-E)&bA)%32)))) & 65535
	F = bB
	ae = br
ae:
	if T == 0 {
		goto af
	}
	bC = base.I32_ctz(base.I32_wrap_i64(T))
ag:
	bD = (bC + E) & 15
	if bD == 0 {
		af = F
		G = ae
		goto ah
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bw+bD<<2)), 0, 4)))
	if u(bE) < u(bp) {
		K = F
		L = ae
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+F<<2)), 0, 4))) = bE
	af = F + 1
	G = ae + -1
ah:
	cD = (T + -1) & T
	if cD == 0 {
		K = af
		L = G
		goto b
	}
	if G != 0 {
		T = cD
		F = af
		ae = G
		goto ae
	}
	K = af
	L = G
	goto b
af:
	bC = 0
	goto ag
D:
	bG = bF
	goto E
F:
	bI = -3
	bJ = 4
	bK = 3
	bL = l2 + bI
	aD = 0
	l = bK
ai:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g+aD<<2)), 0, 4)))
	aF = d + aE
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(aF+l+-3)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bI+l)), 0, 4)))
	if cW != cX {
		ah = l
		goto k
	}
	if u(l1) < u(bL) {
		goto aj
	}
	n = l1
	N = aF
ak:
	if u(l2+-1) <= u(n) {
		o = n
		aH = N
		goto l
	}
	cY = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	cZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if cY != cZ {
		o = n
		aH = N
		goto l
	}
	bS = 2
	o = n + bS
	aH = N + bS
l:
	if u(l2) <= u(o) {
		bT = o
		goto al
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bT = o + base.B2i32(c0 == c1)
al:
	q = bT - l1
m:
	if u(q) <= u(l) {
		ah = l
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bK - aE
	if l1+q == l2 {
		r = q
		goto d
	}
	ah = q
k:
	bU = aD + 1
	if bU != K {
		aD = bU
		l = ah
		goto ai
	}
	r = ah
	goto d
aj:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bN = *I(p.Add(a, u(l1)))
	if bM != bN {
		goto am
	}
	ag = 0
an:
	bO = d + bJ + aE + ag
	aG = l1 + bJ + ag
	if u(bL) <= u(aG) {
		n = aG
		N = bO
		goto ak
	}
	bP = ag + 4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if bQ == bR {
		ag = bP
		goto an
	}
	q = i(u(base.I32_ctz(bR^bQ))>>3) + bP
	goto m
am:
	q = i(u(base.I32_ctz(bN^bM)) >> 3)
	goto m
I:
	b4 = 0
	goto J
O:
	f = i(u(base.I32_ctz(cc^cb)) >> 3)
	goto h
g:
	if u(al+-1) <= u(t) {
		aP = Q
		w = t
		goto n
	}
	c6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if c6 != c7 {
		aP = Q
		w = t
		goto n
	}
	ci = 2
	aP = Q + ci
	w = t + ci
n:
	if u(al) <= u(w) {
		cj = w
		goto ao
	}
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cj = w + base.B2i32(c8 == c9)
ao:
	f = cj - e
	goto h
M:
	al = b9
	goto N
Q:
	ch = 4
	Q = P + s + ch
	t = e + s + ch
	goto g
ap:
	aR = i(u(base.I32_ctz(cm^cl)) >> 3)
	goto j
S:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if cl != cm {
		goto ap
	}
	cn = 4
	co = e + f
	x = 0
aq:
	cp = co + cn + x
	if u(ck) <= u(cp) {
		goto ar
	}
	cq = x + 4
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(ac+cn+x)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	if cr == cs {
		x = cq
		goto aq
	}
	aR = i(u(base.I32_ctz(cs^cr))>>3) + cq
	goto j
ar:
	ct = 4
	R = ac + x + ct
	y = co + x + ct
	goto T
}
func Fn65876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, ae, d, c, dn, bd, aF, be, do, af, aG, K, dp, bf, bg, aH i
	var ag, ah, dq, ai, L, aj, bh, bi, bj, bk, aI, bl, bm, bn, aJ, bo i
	var bp, dr, ds, aK, aL, l, bq, br, bs, bt, bu, bv, aM, dt, ak, bw i
	var bx, al, aN, aO, du, dv, N, by, bz, bA, aP, bB, bC, bD, aQ, bE i
	var bF, bG, dw, O, bH, bI, e, bJ, dx, bK, am, P, aR, dy, bL, bM i
	var bN, bO, bP, bQ, bR, bS, bT, Q, an, bU, bV, bW, ao, R, S, ap i
	var bX, bY, aS, bZ, b0, b1, b2, b3, aT, n, aU, aV, dz, dA, b4, b5 i
	var aq, b6, aW, b7, b8, b9, o, T, dB, dC, ca, q, aX, dD, dE, cb i
	var r, ar, cc, as, dF, cd, V, aY, ce, cf, cg, ch, dG, at, f, aZ i
	var a0, a1, W, ci, a2, a3, dH, dI, X, cj, au, ck, cl, cm, s, cn i
	var co, cp, cq, cr, Y, t, dJ, dK, cs, a4, w, dL, dM, ct, h, av i
	var cu, cv, cw, cx, cy, x, cz, cA, cB, cC, cD, Z, y, dN, dO, cE i
	var a5, z, dP, dQ, cF, a6, cG, aw, ax, cH, cI, a7, cJ, cK, ay, cL i
	var cM, g, dR, a8, cN, az, cO, a9, dS, aa, cP, aA, cQ, cR, cS, A i
	var cT, cU, cV, cW, cX, ab, C, dT, dU, cY, ba, D, dV, dW, cZ, k i
	var aB, c0, c1, c2, c3, c4, E, c5, c6, c7, c8, c9, ac, F, dX, dY i
	var da, bb, G, dZ, d0, db, bc, dc, aC, aD, dd, de, aE, df, dg i
	var d1, dh, di, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, dj, dk j
	var ad, dl j
	dm = m.G0
	ae = dm - 256
	m.G0 = ae
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	bd = i(1) << (uint(dn) % 32)
	aF = *I(p.Add(a, v(u(l0))+16))
	if u(bd) < u(c-aF) {
		goto u
	}
	be = aF
v:
	do = *I(p.Add(a, v(u(l0))+24))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aG = 4
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	dh = d1 * -3523014627271114752
	K = *I(p.Add(a, v(u(l0))+180))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	bf = *I(p.Add(a, v(u(l0))+12))
	if u(af) < u(aG) {
		goto w
	}
	bg = aG
x:
	di = *J(p.Add(a, v(u(l0))+80))
	aH = *I(p.Add(a, v(u(l0))+36))
	ag = *I(p.Add(a, v(u(l0))+40))
	ah = *I(p.Add(a, v(u(l0))+92))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if dq != 0 {
		goto y
	}
	ai = l0 + 44
	L = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-L) {
		goto z
	}
	al = L
	aN = ag
	aO = ah
c:
	if u(c) <= u(al) {
		goto A
	}
	du = *I(p.Add(a, v(u(l0))+4))
	dv = *I(p.Add(a, v(u(l0))+36))
	N = al
B:
	by = ai + N&7<<2
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(du+8+N)), 0, 8)))
	d9 = *J(p.Add(a, v(u(l0))+80))
	ea = j(v(d8*-3523014627271114752^d9) >> (uint(base.I64_extend_i32_u(56-dv)) % 64))
	*U(p.Add(a, u(by))) = u(ea)
	bA = i(u(bz)>>4) & 268435440
	aP = aN + bA
	bB = 15
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if bC&bB == 1 {
		goto C
	}
	bD = 0
D:
	aQ = bD + (bC+-1)&15
	*B(p.Add(a, u(aP))) = b(aQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+aQ)), 0, 1))) = b(bz)
	bE = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+bA<<(uint(bE)%32)+aQ<<(uint(bE)%32))), 0, 4))) = N
	bF = N + 1
	if u(bF) < u(c) {
		N = bF
		goto B
	}
A:
	*I(p.Add(a, v(u(l0))+28)) = c
	bG = ai + c&7<<2
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	ec = j(v(eb*-3523014627271114752^di) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bG))) = u(ec)
	O = dw
E:
	if do != 0 {
		goto F
	}
	bH = be
G:
	if u(aG) < u(af) {
		goto H
	}
	bI = 0
I:
	e = d + bf
	bJ = i(1) << (uint(bg) % 32)
	dx = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = dx + O
	bK = i(u(O)>>4) & 268435440
	am = ag + bK
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	aR = 20
	dj = 0
J:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(am+aR+-8)), 0, 4)))
	bL = dy ^ O&255*16843009
	bM = -2139062144
	dk = dj<<4 | base.I64_extend_i32_u(i(u((bL|bM+-16843009|bL)&bM*2113665)>>28))
	bN = aR + -4
	if 7 < u(bN) {
		aR = bN
		dj = dk
		goto J
	}
	bO = ah + bK<<2
	bP = base.I32_wrap_i64(dk)
	bQ = 65535
	if bP&bQ != bQ {
		goto K
	}
	S = 0
	ap = bJ
a:
	bX = 15
	if P&bX == 1 {
		goto L
	}
	bY = 0
M:
	aS = bY + (P+-1)&15
	*B(p.Add(a, u(am))) = b(aS)
	*B(p.Add(a, base.MemoryEA(m, v(u(am+aS)), 0, 1))) = b(O)
	bZ = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bZ + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bO+aS<<2)), 0, 4))) = bZ
	if S != 0 {
		goto N
	}
	as = 3
d:
	dF = *I(p.Add(a, v(u(K))+92))
	cd = dF + base.I32_wrap_i64(j(v(dh)>>(uint(base.I64_extend_i32_u(66-dp))%64)))<<2<<2
	V = *I(p.Add(a, u(K)))
	aY = *I(p.Add(a, v(u(K))+4))
	ce = 0
O:
	cf = ce + 4
	if cf != 12 {
		ce = cf
		goto O
	}
	cg = V - (bf + aY)
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	dG = *I(p.Add(a, v(u(K))+100))
	at = ap + bI
	if at != 0 {
		goto P
	}
	cI = 0
	a7 = as
Q:
	cJ = at - cI
	cK = ch & 255
	if u(cJ) < u(cK) {
		goto R
	}
	ay = cK
S:
	if ay == 0 {
		de = a7
		goto e
	}
	cL = ay
T:
	cM = cL + -1
	if cM != 0 {
		cL = cM
		goto T
	}
	g = l1 + 4
	dR = *I(p.Add(a, u(l1)))
	a8 = dG + i(u(ch)>>8)<<2
	cN = ay
	az = a7
U:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = aY + cO
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if dS != dR {
		aD = az
		goto f
	}
	aa = a9 + 4
	cP = g + (V - aa)
	if u(cP) < u(l2) {
		goto V
	}
	aA = l2
W:
	cQ = aA + -3
	if u(cQ) <= u(g) {
		ab = aa
		C = g
		goto g
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cR != cS {
		goto X
	}
	dg = 8
	A = 0
Y:
	cT = l1 + dg + A
	if u(cQ) <= u(cT) {
		goto Z
	}
	cU = A + 4
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a9+dg+A)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	if cV == cW {
		A = cU
		goto Y
	}
	k = i(u(base.I32_ctz(cW^cV))>>3) + cU
h:
	if aa+k != V {
		dc = k
		goto aa
	}
	aB = g + k
	c0 = l2 + -3
	if u(aB) < u(c0) {
		goto ab
	}
	ac = e
	F = aB
ac:
	if u(l2+-1) <= u(F) {
		bb = ac
		G = F
		goto i
	}
	dX = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	dY = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if dX != dY {
		bb = ac
		G = F
		goto i
	}
	da = 2
	bb = ac + da
	G = F + da
i:
	if u(l2) <= u(G) {
		db = G
		goto ad
	}
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	db = G + base.B2i32(dZ == d0)
ad:
	bc = db - aB
j:
	dc = bc + k
aa:
	aC = dc + 4
	if u(aC) <= u(az) {
		aD = az
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + 3 - cO
	if l1+aC == l2 {
		aE = aC
		goto b
	}
	aD = aC
f:
	dd = cN + -1
	if dd != 0 {
		a8 = a8 + 4
		cN = dd
		az = aD
		goto U
	}
	aE = aD
b:
	m.G0 = ae + 256
	return aE
u:
	be = c - bd
	goto v
w:
	bg = af
	goto x
y:
	*I(p.Add(a, v(u(l0))+28)) = c
	O = base.I32_wrap_i64(j(v(dh^di) >> (uint(base.I64_extend_i32_u(56-aH)) % 64)))
	goto E
z:
	if 4294967199 < u(L) {
		aK = ag
		aL = ah
		goto ae
	}
	aj = 0
af:
	bh = L + aj
	bi = ai + bh&7<<2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	d2 = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+L+aj)), 0, 8)))
	d3 = *J(p.Add(a, v(u(l0))+80))
	d4 = j(v(d2*-3523014627271114752^d3) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bi))) = u(d4)
	bk = i(u(bj)>>4) & 268435440
	aI = ag + bk
	bl = 15
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if bm&bl == 1 {
		goto ag
	}
	bn = 0
ah:
	aJ = bn + (bm+-1)&15
	*B(p.Add(a, u(aI))) = b(aJ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 1))) = b(bj)
	bo = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+bk<<(uint(bo)%32)+aJ<<(uint(bo)%32))), 0, 4))) = bh
	bp = aj + 1
	if bp != 96 {
		aj = bp
		goto af
	}
	dr = *I(p.Add(a, v(u(l0))+40))
	ds = *I(p.Add(a, v(u(l0))+92))
	aK = dr
	aL = ds
ae:
	l = c + -32
	bq = 1
	br = l1 + bq
	bs = d + l
	bt = br - bs + bq
	bu = 8
	if u(bt) < u(bu) {
		goto ai
	}
	bv = bu
aj:
	if u(br) < u(bs) {
		goto ak
	}
	aM = bv
al:
	if u(l+aM) <= u(l) {
		al = l
		aN = aK
		aO = aL
		goto c
	}
	dt = *I(p.Add(a, v(u(l0))+36))
	d5 = *J(p.Add(a, v(u(l0))+80))
	ak = l
	bw = aM
am:
	d6 = *J(p.Add(a, base.MemoryEA(m, v(u(d+ak)), 0, 8)))
	d7 = j(v(d6*-3523014627271114752^d5) >> (uint(base.I64_extend_i32_u(56-dt)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(ai+ak&7<<2)), 0, 4))) = u(d7)
	bx = bw + -1
	if bx != 0 {
		ak = ak + 1
		bw = bx
		goto am
	}
	al = l
	aN = aK
	aO = aL
	goto c
ag:
	bn = bl
	goto ah
ai:
	bv = bt
	goto aj
ak:
	aM = 0
	goto al
C:
	bD = bB
	goto D
F:
	bH = aF
	goto G
H:
	bI = i(1) << (uint(af+-4) % 32)
	goto I
K:
	bR = bP ^ -1
	bS = 15
	bT = 0
	ad = base.I64_extend_i32_u(i(j(i(u(bR&65535)>>(uint(P&bS)%32)))|j(bR<<(uint((bT-P)&bS)%32)))) & 65535
	Q = bT
	an = bJ
an:
	if ad == 0 {
		goto ao
	}
	bU = base.I32_ctz(base.I32_wrap_i64(ad))
ap:
	bV = (bU + P) & 15
	if bV == 0 {
		ao = Q
		R = an
		goto aq
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bO+bV<<2)), 0, 4)))
	if u(bW) < u(bH) {
		S = Q
		ap = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+Q<<2)), 0, 4))) = bW
	ao = Q + 1
	R = an + -1
aq:
	dl = (ad + -1) & ad
	if dl == 0 {
		S = ao
		ap = R
		goto a
	}
	if R != 0 {
		ad = dl
		Q = ao
		an = R
		goto an
	}
	S = ao
	ap = R
	goto a
ao:
	bU = 0
	goto ap
L:
	bY = bX
	goto M
N:
	b0 = -3
	b1 = 4
	b2 = 3
	b3 = l2 + b0
	aT = 0
	n = b2
ar:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ae+aT<<2)), 0, 4)))
	aV = d + aU
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aV+n+-3)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b0+n)), 0, 4)))
	if dz != dA {
		ar = n
		goto k
	}
	if u(l1) < u(b3) {
		goto as
	}
	o = l1
	T = aV
at:
	if u(l2+-1) <= u(o) {
		q = o
		aX = T
		goto l
	}
	dB = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	dC = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if dB != dC {
		q = o
		aX = T
		goto l
	}
	ca = 2
	q = o + ca
	aX = T + ca
l:
	if u(l2) <= u(q) {
		cb = q
		goto au
	}
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	cb = q + base.B2i32(dD == dE)
au:
	r = cb - l1
m:
	if u(r) <= u(n) {
		ar = n
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + b2 - aU
	if l1+r == l2 {
		as = r
		goto d
	}
	ar = r
k:
	cc = aT + 1
	if cc != S {
		aT = cc
		n = ar
		goto ar
	}
	as = ar
	goto d
as:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	b5 = *I(p.Add(a, u(l1)))
	if b4 != b5 {
		goto av
	}
	aq = 0
aw:
	b6 = d + b1 + aU + aq
	aW = l1 + b1 + aq
	if u(b3) <= u(aW) {
		o = aW
		T = b6
		goto at
	}
	b7 = aq + 4
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if b8 == b9 {
		aq = b7
		goto aw
	}
	r = i(u(base.I32_ctz(b9^b8))>>3) + b7
	goto m
av:
	r = i(u(base.I32_ctz(b5^b4)) >> 3)
	goto m
e:
	aE = de
	goto b
P:
	f = l1 + 4
	aZ = 3
	if u(at) < u(aZ) {
		goto ax
	}
	a0 = aZ
ay:
	a1 = cd
	W = as
	ci = a0
az:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a2 == 0 {
		de = W
		goto e
	}
	a3 = aY + a2
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dI = *I(p.Add(a, u(l1)))
	if dH != dI {
		ax = W
		goto n
	}
	X = a3 + 4
	cj = f + (V - X)
	if u(cj) < u(l2) {
		goto aA
	}
	au = l2
aB:
	ck = au + -3
	if u(ck) <= u(f) {
		Y = X
		t = f
		goto o
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cl != cm {
		goto aC
	}
	df = 8
	s = 0
aD:
	cn = l1 + df + s
	if u(ck) <= u(cn) {
		goto aE
	}
	co = s + 4
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(a3+df+s)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if cp == cq {
		s = co
		goto aD
	}
	h = i(u(base.I32_ctz(cq^cp))>>3) + co
p:
	if X+h != V {
		cG = h
		goto aF
	}
	av = f + h
	cu = l2 + -3
	if u(av) < u(cu) {
		goto aG
	}
	Z = e
	y = av
aH:
	if u(l2+-1) <= u(y) {
		a5 = Z
		z = y
		goto q
	}
	dN = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	dO = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dN != dO {
		a5 = Z
		z = y
		goto q
	}
	cE = 2
	a5 = Z + cE
	z = y + cE
q:
	if u(l2) <= u(z) {
		cF = z
		goto aI
	}
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cF = z + base.B2i32(dP == dQ)
aI:
	a6 = cF - av
r:
	cG = a6 + h
aF:
	aw = cG + 4
	if u(aw) <= u(W) {
		ax = W
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + aZ - a2
	if l1+aw == l2 {
		aE = aw
		goto b
	}
	ax = aw
n:
	cH = ci + -1
	if cH != 0 {
		a1 = a1 + 4
		W = ax
		ci = cH
		goto az
	}
	cI = a0
	a7 = ax
	goto Q
ax:
	a0 = at
	goto ay
aC:
	h = i(u(base.I32_ctz(cm^cl)) >> 3)
	goto p
o:
	if u(au+-1) <= u(t) {
		a4 = Y
		w = t
		goto s
	}
	dJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	dK = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dJ != dK {
		a4 = Y
		w = t
		goto s
	}
	cs = 2
	a4 = Y + cs
	w = t + cs
s:
	if u(au) <= u(w) {
		ct = w
		goto aJ
	}
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ct = w + base.B2i32(dL == dM)
aJ:
	h = ct - f
	goto p
aA:
	au = cj
	goto aB
aE:
	cr = 4
	Y = X + s + cr
	t = f + s + cr
	goto o
aK:
	a6 = i(u(base.I32_ctz(cw^cv)) >> 3)
	goto r
aG:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if cv != cw {
		goto aK
	}
	cx = 4
	cy = f + h
	x = 0
aL:
	cz = cy + cx + x
	if u(cu) <= u(cz) {
		goto aM
	}
	cA = x + 4
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(e+cx+x)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	if cB == cC {
		x = cA
		goto aL
	}
	a6 = i(u(base.I32_ctz(cC^cB))>>3) + cA
	goto r
aM:
	cD = 4
	Z = e + x + cD
	y = cy + x + cD
	goto aH
R:
	ay = cJ
	goto S
X:
	k = i(u(base.I32_ctz(cS^cR)) >> 3)
	goto h
g:
	if u(aA+-1) <= u(C) {
		ba = ab
		D = C
		goto t
	}
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	dU = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if dT != dU {
		ba = ab
		D = C
		goto t
	}
	cY = 2
	ba = ab + cY
	D = C + cY
t:
	if u(aA) <= u(D) {
		cZ = D
		goto aN
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cZ = D + base.B2i32(dV == dW)
aN:
	k = cZ - g
	goto h
V:
	aA = cP
	goto W
Z:
	cX = 4
	ab = aa + A + cX
	C = g + A + cX
	goto g
aO:
	bc = i(u(base.I32_ctz(c2^c1)) >> 3)
	goto j
ab:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if c1 != c2 {
		goto aO
	}
	c3 = 4
	c4 = g + k
	E = 0
aP:
	c5 = c4 + c3 + E
	if u(c0) <= u(c5) {
		goto aQ
	}
	c6 = E + 4
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e+c3+E)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	if c7 == c8 {
		E = c6
		goto aP
	}
	bc = i(u(base.I32_ctz(c8^c7))>>3) + c6
	goto j
aQ:
	c9 = 4
	ac = e + E + c9
	F = c4 + E + c9
	goto ac
}
func Fn65879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, ae, d, c, dn, bd, aF, be, do, af, aG, K, dp, bf, bg, aH i
	var ag, ah, dq, ai, L, aj, bh, bi, bj, bk, aI, bl, bm, bn, aJ, bo i
	var bp, dr, ds, aK, aL, l, bq, br, bs, bt, bu, bv, aM, dt, ak, bw i
	var bx, al, aN, aO, du, dv, N, by, bz, bA, aP, bB, bC, bD, aQ, bE i
	var bF, bG, dw, O, bH, bI, e, bJ, dx, bK, am, P, aR, dy, bL, bM i
	var bN, bO, bP, bQ, bR, bS, bT, Q, an, bU, bV, bW, ao, R, S, ap i
	var bX, bY, aS, bZ, b0, b1, b2, b3, aT, n, aU, aV, dz, dA, b4, b5 i
	var aq, b6, aW, b7, b8, b9, o, T, dB, dC, ca, q, aX, dD, dE, cb i
	var r, ar, cc, as, dF, cd, V, aY, ce, cf, cg, ch, dG, at, f, aZ i
	var a0, a1, W, ci, a2, a3, dH, dI, X, cj, au, ck, cl, cm, s, cn i
	var co, cp, cq, cr, Y, t, dJ, dK, cs, a4, w, dL, dM, ct, h, av i
	var cu, cv, cw, cx, cy, x, cz, cA, cB, cC, cD, Z, y, dN, dO, cE i
	var a5, z, dP, dQ, cF, a6, cG, aw, ax, cH, cI, a7, cJ, cK, ay, cL i
	var cM, g, dR, a8, cN, az, cO, a9, dS, aa, cP, aA, cQ, cR, cS, A i
	var cT, cU, cV, cW, cX, ab, C, dT, dU, cY, ba, D, dV, dW, cZ, k i
	var aB, c0, c1, c2, c3, c4, E, c5, c6, c7, c8, c9, ac, F, dX, dY i
	var da, bb, G, dZ, d0, db, bc, dc, aC, aD, dd, de, aE, df, dg i
	var d1, dh, di, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, dj, dk j
	var ad, dl j
	dm = m.G0
	ae = dm - 256
	m.G0 = ae
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	bd = i(1) << (uint(dn) % 32)
	aF = *I(p.Add(a, v(u(l0))+16))
	if u(bd) < u(c-aF) {
		goto u
	}
	be = aF
v:
	do = *I(p.Add(a, v(u(l0))+24))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aG = 4
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	dh = d1 * -3523014627193847808
	K = *I(p.Add(a, v(u(l0))+180))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	bf = *I(p.Add(a, v(u(l0))+12))
	if u(af) < u(aG) {
		goto w
	}
	bg = aG
x:
	di = *J(p.Add(a, v(u(l0))+80))
	aH = *I(p.Add(a, v(u(l0))+36))
	ag = *I(p.Add(a, v(u(l0))+40))
	ah = *I(p.Add(a, v(u(l0))+92))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if dq != 0 {
		goto y
	}
	ai = l0 + 44
	L = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-L) {
		goto z
	}
	al = L
	aN = ag
	aO = ah
c:
	if u(c) <= u(al) {
		goto A
	}
	du = *I(p.Add(a, v(u(l0))+4))
	dv = *I(p.Add(a, v(u(l0))+36))
	N = al
B:
	by = ai + N&7<<2
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(du+8+N)), 0, 8)))
	d9 = *J(p.Add(a, v(u(l0))+80))
	ea = j(v(d8*-3523014627193847808^d9) >> (uint(base.I64_extend_i32_u(56-dv)) % 64))
	*U(p.Add(a, u(by))) = u(ea)
	bA = i(u(bz)>>4) & 268435440
	aP = aN + bA
	bB = 15
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if bC&bB == 1 {
		goto C
	}
	bD = 0
D:
	aQ = bD + (bC+-1)&15
	*B(p.Add(a, u(aP))) = b(aQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+aQ)), 0, 1))) = b(bz)
	bE = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+bA<<(uint(bE)%32)+aQ<<(uint(bE)%32))), 0, 4))) = N
	bF = N + 1
	if u(bF) < u(c) {
		N = bF
		goto B
	}
A:
	*I(p.Add(a, v(u(l0))+28)) = c
	bG = ai + c&7<<2
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	ec = j(v(eb*-3523014627193847808^di) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bG))) = u(ec)
	O = dw
E:
	if do != 0 {
		goto F
	}
	bH = be
G:
	if u(aG) < u(af) {
		goto H
	}
	bI = 0
I:
	e = d + bf
	bJ = i(1) << (uint(bg) % 32)
	dx = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = dx + O
	bK = i(u(O)>>4) & 268435440
	am = ag + bK
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	aR = 20
	dj = 0
J:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(am+aR+-8)), 0, 4)))
	bL = dy ^ O&255*16843009
	bM = -2139062144
	dk = dj<<4 | base.I64_extend_i32_u(i(u((bL|bM+-16843009|bL)&bM*2113665)>>28))
	bN = aR + -4
	if 7 < u(bN) {
		aR = bN
		dj = dk
		goto J
	}
	bO = ah + bK<<2
	bP = base.I32_wrap_i64(dk)
	bQ = 65535
	if bP&bQ != bQ {
		goto K
	}
	S = 0
	ap = bJ
a:
	bX = 15
	if P&bX == 1 {
		goto L
	}
	bY = 0
M:
	aS = bY + (P+-1)&15
	*B(p.Add(a, u(am))) = b(aS)
	*B(p.Add(a, base.MemoryEA(m, v(u(am+aS)), 0, 1))) = b(O)
	bZ = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bZ + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bO+aS<<2)), 0, 4))) = bZ
	if S != 0 {
		goto N
	}
	as = 3
d:
	dF = *I(p.Add(a, v(u(K))+92))
	cd = dF + base.I32_wrap_i64(j(v(dh)>>(uint(base.I64_extend_i32_u(66-dp))%64)))<<2<<2
	V = *I(p.Add(a, u(K)))
	aY = *I(p.Add(a, v(u(K))+4))
	ce = 0
O:
	cf = ce + 4
	if cf != 12 {
		ce = cf
		goto O
	}
	cg = V - (bf + aY)
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	dG = *I(p.Add(a, v(u(K))+100))
	at = ap + bI
	if at != 0 {
		goto P
	}
	cI = 0
	a7 = as
Q:
	cJ = at - cI
	cK = ch & 255
	if u(cJ) < u(cK) {
		goto R
	}
	ay = cK
S:
	if ay == 0 {
		de = a7
		goto e
	}
	cL = ay
T:
	cM = cL + -1
	if cM != 0 {
		cL = cM
		goto T
	}
	g = l1 + 4
	dR = *I(p.Add(a, u(l1)))
	a8 = dG + i(u(ch)>>8)<<2
	cN = ay
	az = a7
U:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = aY + cO
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if dS != dR {
		aD = az
		goto f
	}
	aa = a9 + 4
	cP = g + (V - aa)
	if u(cP) < u(l2) {
		goto V
	}
	aA = l2
W:
	cQ = aA + -3
	if u(cQ) <= u(g) {
		ab = aa
		C = g
		goto g
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cR != cS {
		goto X
	}
	dg = 8
	A = 0
Y:
	cT = l1 + dg + A
	if u(cQ) <= u(cT) {
		goto Z
	}
	cU = A + 4
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a9+dg+A)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	if cV == cW {
		A = cU
		goto Y
	}
	k = i(u(base.I32_ctz(cW^cV))>>3) + cU
h:
	if aa+k != V {
		dc = k
		goto aa
	}
	aB = g + k
	c0 = l2 + -3
	if u(aB) < u(c0) {
		goto ab
	}
	ac = e
	F = aB
ac:
	if u(l2+-1) <= u(F) {
		bb = ac
		G = F
		goto i
	}
	dX = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	dY = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if dX != dY {
		bb = ac
		G = F
		goto i
	}
	da = 2
	bb = ac + da
	G = F + da
i:
	if u(l2) <= u(G) {
		db = G
		goto ad
	}
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	db = G + base.B2i32(dZ == d0)
ad:
	bc = db - aB
j:
	dc = bc + k
aa:
	aC = dc + 4
	if u(aC) <= u(az) {
		aD = az
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + 3 - cO
	if l1+aC == l2 {
		aE = aC
		goto b
	}
	aD = aC
f:
	dd = cN + -1
	if dd != 0 {
		a8 = a8 + 4
		cN = dd
		az = aD
		goto U
	}
	aE = aD
b:
	m.G0 = ae + 256
	return aE
u:
	be = c - bd
	goto v
w:
	bg = af
	goto x
y:
	*I(p.Add(a, v(u(l0))+28)) = c
	O = base.I32_wrap_i64(j(v(dh^di) >> (uint(base.I64_extend_i32_u(56-aH)) % 64)))
	goto E
z:
	if 4294967199 < u(L) {
		aK = ag
		aL = ah
		goto ae
	}
	aj = 0
af:
	bh = L + aj
	bi = ai + bh&7<<2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	d2 = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+L+aj)), 0, 8)))
	d3 = *J(p.Add(a, v(u(l0))+80))
	d4 = j(v(d2*-3523014627193847808^d3) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bi))) = u(d4)
	bk = i(u(bj)>>4) & 268435440
	aI = ag + bk
	bl = 15
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if bm&bl == 1 {
		goto ag
	}
	bn = 0
ah:
	aJ = bn + (bm+-1)&15
	*B(p.Add(a, u(aI))) = b(aJ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 1))) = b(bj)
	bo = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+bk<<(uint(bo)%32)+aJ<<(uint(bo)%32))), 0, 4))) = bh
	bp = aj + 1
	if bp != 96 {
		aj = bp
		goto af
	}
	dr = *I(p.Add(a, v(u(l0))+40))
	ds = *I(p.Add(a, v(u(l0))+92))
	aK = dr
	aL = ds
ae:
	l = c + -32
	bq = 1
	br = l1 + bq
	bs = d + l
	bt = br - bs + bq
	bu = 8
	if u(bt) < u(bu) {
		goto ai
	}
	bv = bu
aj:
	if u(br) < u(bs) {
		goto ak
	}
	aM = bv
al:
	if u(l+aM) <= u(l) {
		al = l
		aN = aK
		aO = aL
		goto c
	}
	dt = *I(p.Add(a, v(u(l0))+36))
	d5 = *J(p.Add(a, v(u(l0))+80))
	ak = l
	bw = aM
am:
	d6 = *J(p.Add(a, base.MemoryEA(m, v(u(d+ak)), 0, 8)))
	d7 = j(v(d6*-3523014627193847808^d5) >> (uint(base.I64_extend_i32_u(56-dt)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(ai+ak&7<<2)), 0, 4))) = u(d7)
	bx = bw + -1
	if bx != 0 {
		ak = ak + 1
		bw = bx
		goto am
	}
	al = l
	aN = aK
	aO = aL
	goto c
ag:
	bn = bl
	goto ah
ai:
	bv = bt
	goto aj
ak:
	aM = 0
	goto al
C:
	bD = bB
	goto D
F:
	bH = aF
	goto G
H:
	bI = i(1) << (uint(af+-4) % 32)
	goto I
K:
	bR = bP ^ -1
	bS = 15
	bT = 0
	ad = base.I64_extend_i32_u(i(j(i(u(bR&65535)>>(uint(P&bS)%32)))|j(bR<<(uint((bT-P)&bS)%32)))) & 65535
	Q = bT
	an = bJ
an:
	if ad == 0 {
		goto ao
	}
	bU = base.I32_ctz(base.I32_wrap_i64(ad))
ap:
	bV = (bU + P) & 15
	if bV == 0 {
		ao = Q
		R = an
		goto aq
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bO+bV<<2)), 0, 4)))
	if u(bW) < u(bH) {
		S = Q
		ap = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+Q<<2)), 0, 4))) = bW
	ao = Q + 1
	R = an + -1
aq:
	dl = (ad + -1) & ad
	if dl == 0 {
		S = ao
		ap = R
		goto a
	}
	if R != 0 {
		ad = dl
		Q = ao
		an = R
		goto an
	}
	S = ao
	ap = R
	goto a
ao:
	bU = 0
	goto ap
L:
	bY = bX
	goto M
N:
	b0 = -3
	b1 = 4
	b2 = 3
	b3 = l2 + b0
	aT = 0
	n = b2
ar:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ae+aT<<2)), 0, 4)))
	aV = d + aU
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aV+n+-3)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b0+n)), 0, 4)))
	if dz != dA {
		ar = n
		goto k
	}
	if u(l1) < u(b3) {
		goto as
	}
	o = l1
	T = aV
at:
	if u(l2+-1) <= u(o) {
		q = o
		aX = T
		goto l
	}
	dB = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	dC = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if dB != dC {
		q = o
		aX = T
		goto l
	}
	ca = 2
	q = o + ca
	aX = T + ca
l:
	if u(l2) <= u(q) {
		cb = q
		goto au
	}
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	cb = q + base.B2i32(dD == dE)
au:
	r = cb - l1
m:
	if u(r) <= u(n) {
		ar = n
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + b2 - aU
	if l1+r == l2 {
		as = r
		goto d
	}
	ar = r
k:
	cc = aT + 1
	if cc != S {
		aT = cc
		n = ar
		goto ar
	}
	as = ar
	goto d
as:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	b5 = *I(p.Add(a, u(l1)))
	if b4 != b5 {
		goto av
	}
	aq = 0
aw:
	b6 = d + b1 + aU + aq
	aW = l1 + b1 + aq
	if u(b3) <= u(aW) {
		o = aW
		T = b6
		goto at
	}
	b7 = aq + 4
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if b8 == b9 {
		aq = b7
		goto aw
	}
	r = i(u(base.I32_ctz(b9^b8))>>3) + b7
	goto m
av:
	r = i(u(base.I32_ctz(b5^b4)) >> 3)
	goto m
e:
	aE = de
	goto b
P:
	f = l1 + 4
	aZ = 3
	if u(at) < u(aZ) {
		goto ax
	}
	a0 = aZ
ay:
	a1 = cd
	W = as
	ci = a0
az:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a2 == 0 {
		de = W
		goto e
	}
	a3 = aY + a2
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dI = *I(p.Add(a, u(l1)))
	if dH != dI {
		ax = W
		goto n
	}
	X = a3 + 4
	cj = f + (V - X)
	if u(cj) < u(l2) {
		goto aA
	}
	au = l2
aB:
	ck = au + -3
	if u(ck) <= u(f) {
		Y = X
		t = f
		goto o
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cl != cm {
		goto aC
	}
	df = 8
	s = 0
aD:
	cn = l1 + df + s
	if u(ck) <= u(cn) {
		goto aE
	}
	co = s + 4
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(a3+df+s)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if cp == cq {
		s = co
		goto aD
	}
	h = i(u(base.I32_ctz(cq^cp))>>3) + co
p:
	if X+h != V {
		cG = h
		goto aF
	}
	av = f + h
	cu = l2 + -3
	if u(av) < u(cu) {
		goto aG
	}
	Z = e
	y = av
aH:
	if u(l2+-1) <= u(y) {
		a5 = Z
		z = y
		goto q
	}
	dN = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	dO = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dN != dO {
		a5 = Z
		z = y
		goto q
	}
	cE = 2
	a5 = Z + cE
	z = y + cE
q:
	if u(l2) <= u(z) {
		cF = z
		goto aI
	}
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cF = z + base.B2i32(dP == dQ)
aI:
	a6 = cF - av
r:
	cG = a6 + h
aF:
	aw = cG + 4
	if u(aw) <= u(W) {
		ax = W
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + aZ - a2
	if l1+aw == l2 {
		aE = aw
		goto b
	}
	ax = aw
n:
	cH = ci + -1
	if cH != 0 {
		a1 = a1 + 4
		W = ax
		ci = cH
		goto az
	}
	cI = a0
	a7 = ax
	goto Q
ax:
	a0 = at
	goto ay
aC:
	h = i(u(base.I32_ctz(cm^cl)) >> 3)
	goto p
o:
	if u(au+-1) <= u(t) {
		a4 = Y
		w = t
		goto s
	}
	dJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	dK = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dJ != dK {
		a4 = Y
		w = t
		goto s
	}
	cs = 2
	a4 = Y + cs
	w = t + cs
s:
	if u(au) <= u(w) {
		ct = w
		goto aJ
	}
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ct = w + base.B2i32(dL == dM)
aJ:
	h = ct - f
	goto p
aA:
	au = cj
	goto aB
aE:
	cr = 4
	Y = X + s + cr
	t = f + s + cr
	goto o
aK:
	a6 = i(u(base.I32_ctz(cw^cv)) >> 3)
	goto r
aG:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if cv != cw {
		goto aK
	}
	cx = 4
	cy = f + h
	x = 0
aL:
	cz = cy + cx + x
	if u(cu) <= u(cz) {
		goto aM
	}
	cA = x + 4
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(e+cx+x)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	if cB == cC {
		x = cA
		goto aL
	}
	a6 = i(u(base.I32_ctz(cC^cB))>>3) + cA
	goto r
aM:
	cD = 4
	Z = e + x + cD
	y = cy + x + cD
	goto aH
R:
	ay = cJ
	goto S
X:
	k = i(u(base.I32_ctz(cS^cR)) >> 3)
	goto h
g:
	if u(aA+-1) <= u(C) {
		ba = ab
		D = C
		goto t
	}
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	dU = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if dT != dU {
		ba = ab
		D = C
		goto t
	}
	cY = 2
	ba = ab + cY
	D = C + cY
t:
	if u(aA) <= u(D) {
		cZ = D
		goto aN
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cZ = D + base.B2i32(dV == dW)
aN:
	k = cZ - g
	goto h
V:
	aA = cP
	goto W
Z:
	cX = 4
	ab = aa + A + cX
	C = g + A + cX
	goto g
aO:
	bc = i(u(base.I32_ctz(c2^c1)) >> 3)
	goto j
ab:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if c1 != c2 {
		goto aO
	}
	c3 = 4
	c4 = g + k
	E = 0
aP:
	c5 = c4 + c3 + E
	if u(c0) <= u(c5) {
		goto aQ
	}
	c6 = E + 4
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e+c3+E)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	if c7 == c8 {
		E = c6
		goto aP
	}
	bc = i(u(base.I32_ctz(c8^c7))>>3) + c6
	goto j
aQ:
	c9 = 4
	ac = e + E + c9
	F = c4 + E + c9
	goto ac
}
