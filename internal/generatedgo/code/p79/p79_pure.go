package p79

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p78"
	"sync/atomic"
	p "unsafe"
)

func Fn2407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aB, b, h, aC, aD, aE, G, aF, x, X, aG, Y, aH, A, y, Z i
	var aI, aa, aJ, aK, aL, aM, aN, H, aO, aP, ab, aQ, aR, aS, c, aT i
	var aU, aV, K, aW, aX, aY, aZ, a0, a1, a2, ac, f, a3, ad, a4, L i
	var a5, a6, a7, N, a8, O, a9, ba, bb, o, ae, bc, P, Q, bd, be i
	var l, R, bf, bg, bh, bi, S, af, bj, T, bk, bl, bm, bn, ag, bo i
	var ah, bp, bq, br, bs, bt, bu, bv, bw, g, bx, ai, by, aj, bz, ak i
	var bA, al, bB, bC, bD, bE, am, bF, bG, bH, bI, bJ, bK, bL, an, ao i
	var k, d, bM, bN, bO, U, bP, q, ap, bQ, bR, bS, bT, bU, aq, ar i
	var bV, bW, as, bX, bY, bZ, r, e, b0, at, au, b1, av, aw, b2, b3 i
	var b4, b5, b6, b7, ax, b8, b9, s, t, C, D, E, ca, cb, ay, cc i
	var cd, ce, F, cf, cg, az, ch, ci, V, cj, z, ck, aA, cl, n, cm i
	var cn, co, cp, W, cq, cr, w i
	var cs, ct, cu, cv j
	_, _, _ = aS, bH, cg
	aB = m.G0
	b = aB - 128
	m.G0 = b
	base.MemoryFill(m, b+32, i(0), i(60))
	h = Fn3499(m, l5, 20)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if h != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 520464, 839, 26722)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 60, 524348, G, G)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	w = G
d:
	m.G0 = b + 128
	return w
s:
	if l2 != 0 {
		goto t
	}
	A = b + 32
u:
	if l6 == 0 {
		goto v
	}
	y = b + 92
	Z = 0
	if l6 == Z {
		aa = Z
		goto w
	}
	aI = Fn9478(m, l6)
	a = m.M
	aa = aI
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4))) = -1
	*I(p.Add(a, v(u(y))+12)) = aa
	*I(p.Add(a, v(u(y))+8)) = l6
	*I(p.Add(a, v(u(y))+4)) = 4
	*I(p.Add(a, u(y))) = 155499
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+16)), 0, 4))) = aJ
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 8))) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cv
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l6
	*I(p.Add(a, v(u(b))+20)) = l4
	*I(p.Add(a, v(u(b))+16)) = l3
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aL = Fn9558(m, aK)
	a = m.M
	if aL == 0 {
		goto x
	}
	Fn2571(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2573(m, 520464, 857, 26722)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 60, 524303, H, H)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		w = H
		goto d
	}
a:
	return 0
t:
	x = b + 92
	X = 0
	if l2 == X {
		Y = X
		goto y
	}
	aG = Fn9478(m, l2)
	a = m.M
	Y = aG
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4))) = -1
	*I(p.Add(a, v(u(x))+12)) = Y
	*I(p.Add(a, v(u(x))+8)) = l2
	*I(p.Add(a, v(u(x))+4)) = 4
	*I(p.Add(a, u(x))) = 384686
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = aH
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 8)))
	*J(p.Add(a, v(u(b))+32)) = ct
	A = b + 52
	goto u
x:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ab = Fn3458(m, aP, b+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ab != 0 {
		an = ab
		goto i
	}
	aR = *I(p.Add(a, u(h)))
	aS = Fn9562(m, aR)
	a = m.M
	c = Fn2382(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if c != 0 {
		goto z
	}
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 520464, 873, 26722)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 60, 524348, K, K)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	w = K
	goto d
c:
	Fn2571(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn2573(m, 520464, 901, 26722)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 60, 524348, W, W)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn2384(m, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	w = W
	goto d
b:
	Fn2411(m, f)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn4415(m, n)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto c
j:
	Fn2384(m, aA)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	w = 0
	goto d
e:
	Fn2405(m, g)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aA = z
	goto j
k:
	Fn2571(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn2573(m, 520464, az, 26722)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 60, 524303, V, V)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	z = V
	goto e
g:
	cf = *I(p.Add(a, u(h)))
	cg = Fn9562(m, cf)
	a = m.M
	w = F
	goto d
l:
	d = Fn2382(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if d != 0 {
		goto A
	}
	Fn2571(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn2573(m, 520464, 587, 240890)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 60, 524348, U, U)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	F = U
	goto g
i:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4)))
	if ao != 0 {
		k = ao
		goto l
	}
	F = 0
	goto g
z:
	aX = Fn2342(m, c, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto c
	}
	aZ = Fn2343(m, c, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto c
	}
	a1 = Fn2341(m, c, l4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto c
	}
	ac = 0
	base.MemoryFill(m, b+92, i(0), i(36))
	f = Fn3731(m, 28, 520464, 461)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if f == 0 {
		n = ac
		goto b
	}
	if l6 == 0 {
		goto B
	}
	ad = Fn3747(m, l6, 520464, 464)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = ad
	if ad == 0 {
		n = ac
		goto b
	}
B:
	L = Fn4780(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if L != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn2573(m, 520464, 470, 26784)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 60, 524303, N, N)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = N
	goto b
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l5
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = O
	*I(p.Add(a, v(u(f))+12)) = L
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = a9
	if l6 == O {
		o = O
		goto D
	}
	ba = Fn4413(m, l5, l6, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = ba
D:
	ae = Fn4367(m, l5, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ae == 0 {
		goto m
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if P == 0 {
		goto m
	}
	if o != 0 {
		goto E
	}
	l = 0
	R = P
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = L
	*I(p.Add(a, v(u(b))+92)) = l5
	*I(p.Add(a, v(u(b))+96)) = c
	*I(p.Add(a, v(u(b))+120)) = R
	*I(p.Add(a, v(u(b))+100)) = l3
	Fn2986(m, l5, 744, b+92)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = i(*B(p.Add(a, v(u(b))+116)))
	if bg != 0 {
		n = l
		goto b
	}
	Fn2380(m, l5, 745, b+92)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = i(*B(p.Add(a, v(u(b))+116)))
	if bi != 0 {
		n = l
		goto b
	}
	S = 0
	if c == S {
		T = S
		goto o
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if af == 0 {
		T = S
		goto o
	}
	bj = Fn4797(m, af)
	a = m.M
	T = bj
o:
	if T == 0 {
		goto F
	}
	bk = Fn2355(m, c, 746)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		n = l
		goto b
	}
	bm = Fn2356(m, c, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		n = l
		goto b
	}
	ag = Fn2357(m, c, 747)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if ag != 0 {
		goto G
	}
	ah = f
H:
	Fn2411(m, ah)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn4415(m, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ag != 0 {
		goto p
	}
	goto c
m:
	l = o
	R = o
	goto n
E:
	Q = Fn4416(m, o, P)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn4415(m, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if Q != 0 {
		l = Q
		R = Q
		goto n
	}
	n = 0
	goto b
p:
	bt = Fn2351(m, c, l5, l6)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto c
	}
	if l6 == 0 {
		goto I
	}
	bv = Fn2383(m, c, b+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto c
	}
I:
	g = Fn3731(m, 24, 520464, 906)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if g == 0 {
		aA = c
		goto j
	}
	if l1 == 0 {
		goto J
	}
	ai = Fn3747(m, l1, 520464, 913)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ai
	if ai == 0 {
		z = c
		goto e
	}
J:
	if l2 == 0 {
		goto K
	}
	aj = Fn3747(m, l2, 520464, 918)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = aj
	if aj == 0 {
		z = c
		goto e
	}
K:
	if l3 == 0 {
		goto L
	}
	ak = Fn3747(m, l3, 520464, 923)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = ak
	if ak == 0 {
		z = c
		goto e
	}
L:
	if l6 == 0 {
		goto M
	}
	al = Fn3747(m, l6, 520464, 928)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = al
	if al == 0 {
		z = c
		goto e
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = c
	*I(p.Add(a, v(u(g))+12)) = l4
	bC = *I(p.Add(a, u(h)))
	bD = Fn9564(m, bC)
	a = m.M
	if bD == 0 {
		goto N
	}
	az = 937
	goto k
F:
	Fn2411(m, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn4415(m, l)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto p
G:
	ah = 0
	goto H
N:
	bE = *I(p.Add(a, v(u(h))+4))
	am = Fn3458(m, bE, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if am != 0 {
		goto O
	}
	bG = *I(p.Add(a, v(u(h))+4))
	bH = Fn3455(m, bG, g)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, v(u(h))+4))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 56, 4)))
	if bK == 0 {
		k = c
		goto l
	}
	az = 945
	goto k
O:
	Fn2405(m, g)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	an = am
	goto i
A:
	q = 524348
	ap = 593
	bQ = Fn2342(m, d, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		s = q
		t = ap
		goto f
	}
	bS = Fn2343(m, d, l2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		s = q
		t = ap
		goto f
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = bU
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if aq == 0 {
		goto q
	}
	ar = Fn4779(m, aq, 748, 727)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ar
	if ar != 0 {
		goto q
	}
	s = q
	t = 604
f:
	C = 0
	D = s
	E = t
h:
	Fn2571(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn2573(m, 520464, E, 240890)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ay = 0
	Fn2574(m, 60, D, ay, ay)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn2411(m, C)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn2384(m, d)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	F = 0
	goto g
q:
	if k != 0 {
		goto P
	}
	as = 0
Q:
	bX = Fn2355(m, d, as)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		s = q
		t = 611
		goto f
	}
	if k != 0 {
		goto R
	}
	r = 0
S:
	if r == 0 {
		goto r
	}
	e = Fn3731(m, 28, 520464, 617)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if e != 0 {
		goto T
	}
	s = 524303
	t = 619
	goto f
P:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	as = bW
	goto Q
r:
	if k != 0 {
		goto U
	}
	ax = 0
V:
	b8 = Fn2357(m, d, ax)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto W
	}
	F = d
	goto g
R:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	r = bZ
	goto S
T:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if at == 0 {
		goto X
	}
	au = Fn3747(m, at, 520464, 623)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = au
	if au == 0 {
		C = e
		D = 524303
		E = 625
		goto h
	}
X:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if av == 0 {
		goto Y
	}
	aw = Fn4779(m, av, 749, 750)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aw
	if aw == 0 {
		C = e
		D = 524294
		E = 636
		goto h
	}
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = d
	b3 = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(e))) = b3
	b4 = *I(p.Add(a, v(u(r))+8))
	*I(p.Add(a, v(u(e))+8)) = b4
	b5 = Fn2356(m, d, e)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto r
	}
	C = e
	D = q
	E = 646
	goto h
W:
	s = q
	t = 654
	goto f
U:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	ax = b7
	goto V
}
func Fn4269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aj, a3, b, a4, a5, ak, al, am, an, q, f, n, a6, a7, a8, a9 i
	var d, ba, ao, N, e, bb, ap, bc, bd, be, bf, O, r, bg, bh, s i
	var bi, aq, bj, t, g, w, ar, P, bk, bl, bm, as, bn, bo, at, Q i
	var au, av, aw, bp, bq, br, bs, bt, bu, ax, bv, bw, R, bx, ay, o i
	var by, bz, x, y, z, A, S, bA, bB, bC, bD, az, C, D, bE, bF i
	var T, U, bG, aA, aB, bH, bI, V, bJ, bK, aC, W, bL, aD, bM, bN i
	var X, aE, E, Y, Z, aa, bO, bP, bQ, aF, bR, bS, bT, bU, bV, bW i
	var bX, bY, aG, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb i
	var cc, cd, ce, cf, aH, cg, aI, ch, ci, cj, ck, cl, c, cm, aJ, aK i
	var ab, ac, cn, F, co, cp, cq, cr, cs, ct, cu, h, cv, cw, cx, cy i
	var cz, cA, G, aL, cB, cC, cD, cE, cF, cG, cH, cI, ad, cJ, cK, j i
	var cL, cM, cN, cO, cP, cQ, H, aM, cR, cS, cT, cU, cV, cW, cX, cY i
	var ae, cZ, af, c0, c1, J, c2, c3, c4, c5, c6, c7, c8, c9, ag, aN i
	var aO, da, db, dc, dd, ah, aP, de, df, K, dg, dh, di, dj, dk, dl i
	var dm, dn, do, ai, aQ, aR, dp, dq, dr, ds, dt, du, dv, dw, dx, aS i
	var dy, aT, k, l, aU, aV, aW, aX, L, aY, aZ, a0, dz, dA, dB, dC i
	var dD, dE, a1, a2 i
	_, _, _, _, _, _, _, _, _, _, _, _ = a4, a7, bp, br, bt, bv, bA, bC, bE, bJ, b9, cj
	aj = 0
	a3 = m.G0
	b = a3 - 368
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 4))) = aj
	if l4 < 129 {
		goto y
	}
	a4 = Fn1278(m, l0, 1574292)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a1 = b
	a2 = aj
z:
	m.G0 = a1 + 368
	return a2
y:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4))) = ak
	if l5 != 0 {
		goto A
	}
	al = 0
B:
	am = l4 + 1
	an = ak + l2
	q = l2
C:
	if 1 <= q {
		goto D
	}
	k = 1
	l = 0
e:
	aU = 0
	aV = k
	aW = l
E:
	aX = aU
	L = b
	aY = aV
	aZ = aW
	a0 = 0
F:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 216, 4)))
	Fn1109(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn1146(m, aZ)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn1151(m, aX)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn1154(m, a0)
	a = m.M
	dD = m.ExcPending
	if dD == 0 {
		dE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 236, 4)))
		*I(p.Add(a, u(l1))) = dE
		a1 = L
		a2 = aY
		goto z
	}
a:
	return 0
A:
	al = l4
	goto B
G:
	k = 0
	l = aT
	goto e
D:
	f = *I(p.Add(a, v(u(b))+236))
	n = Fn1062(m, b+236, b+228, b+224, b+220, q)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if n&128 == 0 {
		goto H
	}
	a7 = Fn1278(m, l0, 1570473)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
b:
	aS = 0
	k = aS
	l = aS
	goto e
r:
	goto G
f:
	dy = *I(p.Add(a, v(u(b))+228))
	q = U - dy
	goto C
H:
	a9 = *I(p.Add(a, v(u(b))+236))
	d = a9 - f
	ba = *I(p.Add(a, u(l1)))
	ao = f - ba + l3
	N = *I(p.Add(a, v(u(b))+220))
	e = *I(p.Add(a, v(u(b))+224))
	if n == 33 {
		goto I
	}
	bb = *I(p.Add(a, v(u(b))+228))
	if n&32 != 0 {
		goto J
	}
	ap = 1541240
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 4))) = ap
	*I(p.Add(a, v(u(b))+204)) = bb
	*I(p.Add(a, v(u(b))+200)) = d
	*I(p.Add(a, v(u(b))+196)) = l4
	*I(p.Add(a, v(u(b))+192)) = ao
	bc = Fn1308(m, b+240, 128, 184251, b+192)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if 1 <= bc {
		goto s
	}
t:
	az = 0
	C = az
	D = az
k:
	bE = Fn1260(m, C)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	T = 0
	if D == T {
		aT = T
		goto r
	}
	U = q - d
	if n&32 == 0 {
		goto L
	}
	bG = *I(p.Add(a, v(u(b))+228))
	aA = *I(p.Add(a, v(u(b))+236))
	aB = 0
	bH = Fn1274(m, l0, 9359890, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH < 1 {
		aT = aB
		goto r
	}
	V = *I(p.Add(a, v(u(b))+228))
	if V <= U {
		goto M
	}
	*I(p.Add(a, v(u(b))+80)) = U
	bJ = Fn1302(m, l0, 1572300, b+80)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
s:
	if l0 != 0 {
		goto N
	}
	O = 0
	at = O
	Q = O
	au = -1
	av = O
O:
	aw = 192
	if N&aw != aw {
		goto P
	}
	*I(p.Add(a, v(u(b))+112)) = e
	bp = Fn1308(m, b+240, 128, 1529176, b+112)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	o = b + 240
g:
	*I(p.Add(a, v(u(b))+96)) = o
	by = Fn1302(m, Q, 169402, b+96)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	x = at
	y = Q
	z = base.B2i32(0 < by)
	A = au
	S = av
u:
	if A < 0 {
		goto Q
	}
	bA = Fn1277(m, y, 80, A, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
Q:
	if S == 0 {
		C = x
		D = z
		goto k
	}
	bC = Fn1284(m, y)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	C = x
	D = z
	goto k
I:
	*I(p.Add(a, v(u(b))+188)) = 1538332
	*I(p.Add(a, v(u(b))+184)) = d
	*I(p.Add(a, v(u(b))+180)) = l4
	*I(p.Add(a, v(u(b))+176)) = ao
	be = Fn1308(m, b+240, 128, 202193, b+176)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be < 1 {
		goto t
	}
	goto s
J:
	ap = 1538332
	goto K
N:
	r = 0
	bg = Fn1277(m, l0, 79, r, b+240)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if 0 < bg {
		t = r
		g = l0
		w = r
		goto v
	}
	s = Fn1259(m, 9493768)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if s == 0 {
		goto t
	}
	aq = Fn1283(m, s, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aq != 0 {
		t = s
		g = aq
		w = 1
		goto v
	}
	C = s
	D = 0
	goto k
v:
	ar = 0
	P = Fn1277(m, g, 81, ar, ar)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn1277(m, g, 79, 0, b+240)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl < 1 {
		x = t
		y = g
		z = r
		A = P
		S = w
		goto u
	}
	as = 0
	bn = Fn1277(m, g, 80, al, as)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn < 1 {
		x = t
		y = g
		z = as
		A = P
		S = w
		goto u
	}
	at = t
	Q = g
	au = P
	av = w
	goto O
P:
	if N&128 == 0 {
		goto R
	}
	*I(p.Add(a, v(u(b))+160)) = e
	br = Fn1308(m, b+240, 128, 747360, b+160)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	o = b + 240
	goto g
R:
	if N&64 == 0 {
		goto S
	}
	*I(p.Add(a, v(u(b))+144)) = e
	bt = Fn1308(m, b+240, 128, 747372, b+144)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	o = b + 240
	goto g
S:
	if e < 31 {
		goto T
	}
	*I(p.Add(a, v(u(b))+128)) = e
	ax = 128
	bv = Fn1308(m, b+240, ax, 1017827, b+ax)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	o = b + 240
	goto g
T:
	if e&-9 == 258 {
		goto U
	}
	R = e
V:
	if 30 < u(R) {
		ay = 1426752
		goto W
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(R<<2)), 9583328, 4)))
	ay = bx
W:
	o = ay
	goto g
U:
	R = e & 10
	goto V
d:
	k = 0
	l = c
	goto e
l:
	du = *I(p.Add(a, v(u(b))+236))
	dv = *I(p.Add(a, v(u(b))+228))
	*I(p.Add(a, v(u(b))+236)) = du + dv
	dw = *I(p.Add(a, v(u(b))+224))
	dx = *I(p.Add(a, v(u(b))+220))
	if dw|dx != 0 {
		goto f
	}
	k = 2
	l = T
	goto e
c:
	ds = Fn1274(m, l0, 9359890, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds < 1 {
		goto b
	}
	goto l
X:
	dm = Fn1274(m, l0, 9359890, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm < 1 {
		goto d
	}
	do = *I(p.Add(a, v(u(b))+232))
	ai = *I(p.Add(a, u(c)))
	if l6 < ai {
		goto Y
	}
	aQ = ai
Z:
	if l6 == -1 {
		goto aa
	}
	aR = aQ
ab:
	dp = Fn1257(m, l0, do, aR, 6)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp < 1 {
		goto d
	}
	Fn1146(m, c)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto l
h:
	Fn1146(m, c)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto c
m:
	if l6 != 0 {
		goto X
	}
	de = Fn1274(m, l0, 1028284, 11)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de < 1 {
		goto d
	}
	K = 0
ac:
	dg = *I(p.Add(a, u(c)))
	if dg <= K {
		goto h
	}
	dh = *I(p.Add(a, v(u(b))+232))
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(dh+K)), 0, 1))))
	*I(p.Add(a, v(u(b))+32)) = di
	dj = Fn1302(m, l0, 763970, b+32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if 1 <= dj {
		K = K + 1
		goto ac
	}
	goto d
i:
	aP = 0
	aU = h
	aV = aP
	aW = aP
	goto E
j:
	ah = 0
	aX = ah
	L = b
	aY = ah
	aZ = ah
	a0 = j
	goto F
ad:
	k = aD
	l = aB
	goto e
L:
	bR = *I(p.Add(a, v(u(b))+220))
	if bR == 0 {
		goto ae
	}
	bS = *I(p.Add(a, v(u(b))+236))
	bT = *I(p.Add(a, v(u(b))+228))
	*I(p.Add(a, v(u(b))+236)) = bS + bT
	bU = Fn1274(m, l0, 9359890, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if 1 <= bU {
		goto f
	}
	goto b
M:
	aC = *I(p.Add(a, v(u(b))+236))
	if n != 33 {
		goto w
	}
	if V != 0 {
		goto w
	}
	W = aC
af:
	bL = *I(p.Add(a, u(l1)))
	aD = Fn4269(m, l0, b+236, an-W, l3+W-bL, am, l5, l6)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	switch aD {
	case 0:
		goto ad
	default:
	case 2:
		goto ag
	}
	X = *I(p.Add(a, v(u(b))+236))
	if u(X) < u(an) {
		W = X
		goto af
	}
	aE = X
ah:
	*I(p.Add(a, v(u(b))+228)) = aE - aA
	goto f
w:
	Y = aC
	aa = V
	E = Y
	Z = aa
ai:
	if u(aA+bG) <= u(E) {
		goto f
	}
	bO = *I(p.Add(a, u(l1)))
	bP = Fn4269(m, l0, b+236, Z, l3+E-bO, am, l5, l6)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(b))+236))
	Y = aF
	aa = Z + E - aF
	E = Y
	Z = aa
	goto ai
ag:
	bN = *I(p.Add(a, v(u(b))+236))
	aE = bN
	goto ah
ae:
	bW = *I(p.Add(a, v(u(b))+224))
	switch bW + -1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	case 3:
		goto al
	case 5:
		goto am
	case 9:
		goto an
	case 11, 17, 18, 19, 21, 22, 23, 25:
		goto ao
	case 29:
		goto c
	}
	if l6 == 0 {
		goto c
	}
	c6 = *I(p.Add(a, v(u(b))+228))
	if c6 < 1 {
		goto c
	}
	c7 = Fn1274(m, l0, 9359890, 1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 < 1 {
		goto b
	}
	c9 = *I(p.Add(a, v(u(b))+236))
	ag = *I(p.Add(a, v(u(b))+228))
	if l6 < ag {
		goto ap
	}
	aN = ag
aq:
	if l6 == -1 {
		goto ar
	}
	aO = aN
as:
	da = Fn1257(m, l0, c9, aO, 6)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da < 1 {
		goto b
	}
	goto l
at:
	dc = Fn1278(m, l0, 747386)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc < 1 {
		goto b
	}
	goto c
n:
	c0 = Fn1278(m, l0, 747441)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 < 1 {
		goto b
	}
	J = 0
au:
	c2 = *I(p.Add(a, v(u(b))+228))
	if c2 <= J {
		goto at
	}
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+d+J)), 0, 1))))
	*I(p.Add(a, u(b))) = c3
	c4 = Fn1302(m, l0, 763970, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 < 1 {
		goto b
	}
	J = J + 1
	goto au
o:
	if af == 0 {
		goto c
	}
	goto n
an:
	*I(p.Add(a, v(u(b))+232)) = f
	cK = *I(p.Add(a, v(u(b))+228))
	j = Fn1153(m, 0, b+232, cK+d)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if j == 0 {
		goto av
	}
	cM = Fn1274(m, l0, 1028868, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM < 1 {
		goto j
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if cO != 266 {
		goto aw
	}
	cP = Fn1274(m, l0, 1409390, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP < 1 {
		goto j
	}
aw:
	H = 0
ax:
	aM = *I(p.Add(a, u(j)))
	if aM <= H {
		goto ay
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(cR+H)), 0, 1))))
	*I(p.Add(a, v(u(b))+64)) = cS
	cT = Fn1302(m, l0, 763970, b+64)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT < 1 {
		goto j
	}
	H = H + 1
	goto ax
ak:
	*I(p.Add(a, v(u(b))+232)) = f
	cu = *I(p.Add(a, v(u(b))+228))
	h = Fn1148(m, 0, b+232, cu+d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if h == 0 {
		goto az
	}
	cw = Fn1274(m, l0, 1028868, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw < 1 {
		goto i
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if cy != 258 {
		goto aA
	}
	cz = Fn1274(m, l0, 1409390, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz < 1 {
		goto i
	}
aA:
	G = 0
aB:
	aL = *I(p.Add(a, u(h)))
	if aL <= G {
		goto aC
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB+G)), 0, 1))))
	*I(p.Add(a, v(u(b))+48)) = cC
	cD = Fn1302(m, l0, 763970, b+48)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD < 1 {
		goto i
	}
	G = G + 1
	goto aB
al:
	*I(p.Add(a, v(u(b))+232)) = f
	cl = *I(p.Add(a, v(u(b))+228))
	c = Fn1143(m, 0, b+232, cl+d)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aJ < 1 {
		goto h
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(b))+232)) = aK
	ab = aJ
	ac = aK
aD:
	if ab == 0 {
		goto aE
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	F = cn & 255
	if 31 < u(F) {
		goto aF
	}
	if 13 < u(F) {
		goto m
	}
	if i(1)<<(uint(F)%32)&9728 != 0 {
		goto x
	}
	goto m
aj:
	cd = *I(p.Add(a, v(u(b))+228))
	if cd == 1 {
		aI = 0
		goto aG
	}
	ce = Fn1278(m, l0, 862572)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce < 1 {
		goto b
	}
	aH = 1
	cg = *I(p.Add(a, v(u(b))+228))
	if cg < aH {
		goto n
	}
	aI = aH
aG:
	ch = *I(p.Add(a, v(u(b))+236))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 1))))
	*I(p.Add(a, v(u(b))+16)) = ci
	cj = Fn1302(m, l0, 50994, b+16)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	af = aI
	goto o
am:
	*I(p.Add(a, v(u(b))+232)) = f
	b3 = *I(p.Add(a, v(u(b))+228))
	b4 = Fn1107(m, b+216, b+232, b3+d)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto aH
	}
	b6 = Fn1274(m, l0, 1028868, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 < 1 {
		goto b
	}
	b8 = *I(p.Add(a, v(u(b))+216))
	b9 = Fn1106(m, l0, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto c
ao:
	bX = Fn1274(m, l0, 1028868, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX < 1 {
		goto b
	}
	aG = *I(p.Add(a, v(u(b))+228))
	if aG < 1 {
		goto c
	}
	bZ = *I(p.Add(a, v(u(b))+236))
	b0 = Fn1274(m, l0, bZ, aG)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, v(u(b))+228))
	if b0 != b2 {
		goto b
	}
	goto c
aH:
	cb = Fn1278(m, l0, 788067)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb < 1 {
		goto b
	}
	goto n
aE:
	co = Fn1274(m, l0, 1028868, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co < 1 {
		goto d
	}
	cq = *I(p.Add(a, v(u(b))+232))
	cr = *I(p.Add(a, u(c)))
	cs = Fn1274(m, l0, cq, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs < 1 {
		goto d
	}
	goto h
x:
	ab = ab + -1
	ac = ac + 1
	goto aD
aF:
	if 126 < u(F) {
		goto m
	}
	goto x
p:
	Fn1151(m, h)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	af = ad
	goto o
az:
	cH = Fn1278(m, l0, 830393)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH < 1 {
		goto b
	}
	ad = 1
	goto p
aC:
	if aL != 0 {
		ad = 0
		goto p
	}
	cF = Fn1274(m, l0, 1081445, 2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF < 1 {
		goto i
	}
	ad = 0
	goto p
q:
	Fn1154(m, j)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	af = ae
	goto o
av:
	cX = Fn1278(m, l0, 977866)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX < 1 {
		goto b
	}
	ae = 1
	goto q
ay:
	if aM != 0 {
		ae = 0
		goto q
	}
	cV = Fn1274(m, l0, 1081445, 2)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV < 1 {
		goto j
	}
	ae = 0
	goto q
ap:
	aN = l6
	goto aq
ar:
	aO = ag
	goto as
Y:
	aQ = l6
	goto Z
aa:
	aR = ai
	goto ab
}
func Fn32584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ao = Fn32590(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aI = Fn32590(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn32590(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aU = Fn32590(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a2 = Fn32590(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	av = Fn32590(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn32590(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn32585(m, a+92, a+56, l5)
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
	az = Fn32585(m, a+92, a+80, l5)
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
	aB = Fn32585(m, a+92, a+68, l5)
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
	aM = Fn32585(m, a+116, a+56, l5)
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
	aO = Fn32585(m, a+104, a+56, l5)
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
	aW = Fn32585(m, a+116, a+80, l5)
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
	a4 = Fn32585(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	am = Fn32589(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aG = Fn32589(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn32589(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aS = Fn32589(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a0 = Fn32589(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	at = Fn32589(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn32589(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn32585(m, a+92, a+56, l5)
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
	ax = Fn32585(m, a+92, a+80, l5)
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
	az = Fn32585(m, a+92, a+68, l5)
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
	aK = Fn32585(m, a+116, a+56, l5)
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
	aM = Fn32585(m, a+104, a+56, l5)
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
	aU = Fn32585(m, a+116, a+80, l5)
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
	a2 = Fn32585(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32584(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32588(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn32898(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn32898(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn32898(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn32898(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn32898(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn32898(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn32898(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn32899(m, a+92, a+56, l5)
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
	as = Fn32899(m, a+92, a+80, l5)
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
	au = Fn32899(m, a+92, a+68, l5)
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
	aG = Fn32899(m, a+116, a+56, l5)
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
	aI = Fn32899(m, a+104, a+56, l5)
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
	aQ = Fn32899(m, a+116, a+80, l5)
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
	aY = Fn32899(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32916(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn32918(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn32918(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn32918(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn32918(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn32918(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn32918(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn32918(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn32899(m, a+92, a+56, l5)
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
	au = Fn32899(m, a+92, a+80, l5)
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
	aw = Fn32899(m, a+92, a+68, l5)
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
	aI = Fn32899(m, a+116, a+56, l5)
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
	aK = Fn32899(m, a+104, a+56, l5)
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
	aS = Fn32899(m, a+116, a+80, l5)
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
	a0 = Fn32899(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32891(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn33090(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn33090(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn33090(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn33090(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn33090(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33090(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn33090(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn33091(m, a+92, a+56, l5)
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
	as = Fn33091(m, a+92, a+80, l5)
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
	au = Fn33091(m, a+92, a+68, l5)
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
	aG = Fn33091(m, a+116, a+56, l5)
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
	aI = Fn33091(m, a+104, a+56, l5)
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
	aQ = Fn33091(m, a+116, a+80, l5)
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
	aY = Fn33091(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33093(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn33094(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn33094(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn33094(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn33094(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn33094(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn33094(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn33094(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn33091(m, a+92, a+56, l5)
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
	au = Fn33091(m, a+92, a+80, l5)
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
	aw = Fn33091(m, a+92, a+68, l5)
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
	aI = Fn33091(m, a+116, a+56, l5)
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
	aK = Fn33091(m, a+104, a+56, l5)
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
	aS = Fn33091(m, a+116, a+80, l5)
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
	a0 = Fn33091(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33088(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn33147(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn33147(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn33147(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn33147(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn33147(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33147(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn33147(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn33148(m, a+92, a+56, l5)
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
	as = Fn33148(m, a+92, a+80, l5)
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
	au = Fn33148(m, a+92, a+68, l5)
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
	aG = Fn33148(m, a+116, a+56, l5)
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
	aI = Fn33148(m, a+104, a+56, l5)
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
	aQ = Fn33148(m, a+116, a+80, l5)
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
	aY = Fn33148(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33150(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn33151(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn33151(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn33151(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn33151(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn33151(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn33151(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn33151(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn33148(m, a+92, a+56, l5)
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
	au = Fn33148(m, a+92, a+80, l5)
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
	aw = Fn33148(m, a+92, a+68, l5)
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
	aI = Fn33148(m, a+116, a+56, l5)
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
	aK = Fn33148(m, a+104, a+56, l5)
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
	aS = Fn33148(m, a+116, a+80, l5)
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
	a0 = Fn33148(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33145(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn33241(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn33241(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn33241(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn33241(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn33241(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn33241(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn33241(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn33235(m, a+92, a+56, l5)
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
	au = Fn33235(m, a+92, a+80, l5)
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
	aw = Fn33235(m, a+92, a+68, l5)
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
	aI = Fn33235(m, a+116, a+56, l5)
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
	aK = Fn33235(m, a+104, a+56, l5)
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
	aS = Fn33235(m, a+116, a+80, l5)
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
	a0 = Fn33235(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn33240(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn33240(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn33240(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn33240(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn33240(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33240(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn33240(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn33235(m, a+92, a+56, l5)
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
	as = Fn33235(m, a+92, a+80, l5)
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
	au = Fn33235(m, a+92, a+68, l5)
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
	aG = Fn33235(m, a+116, a+56, l5)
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
	aI = Fn33235(m, a+104, a+56, l5)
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
	aQ = Fn33235(m, a+116, a+80, l5)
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
	aY = Fn33235(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33234(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33239(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn33286(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn33286(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn33286(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn33286(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn33286(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn33286(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn33286(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn33281(m, a+92, a+56, l5)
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
	au = Fn33281(m, a+92, a+80, l5)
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
	aw = Fn33281(m, a+92, a+68, l5)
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
	aI = Fn33281(m, a+116, a+56, l5)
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
	aK = Fn33281(m, a+104, a+56, l5)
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
	aS = Fn33281(m, a+116, a+80, l5)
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
	a0 = Fn33281(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn33285(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn33285(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn33285(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn33285(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn33285(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33285(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn33285(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn33281(m, a+92, a+56, l5)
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
	as = Fn33281(m, a+92, a+80, l5)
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
	au = Fn33281(m, a+92, a+68, l5)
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
	aG = Fn33281(m, a+116, a+56, l5)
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
	aI = Fn33281(m, a+104, a+56, l5)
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
	aQ = Fn33281(m, a+116, a+80, l5)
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
	aY = Fn33281(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33280(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33284(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn33652(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn33652(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn33652(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn33652(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn33652(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn33652(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn33652(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn33647(m, a+92, a+56, l5)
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
	au = Fn33647(m, a+92, a+80, l5)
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
	aw = Fn33647(m, a+92, a+68, l5)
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
	aI = Fn33647(m, a+116, a+56, l5)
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
	aK = Fn33647(m, a+104, a+56, l5)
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
	aS = Fn33647(m, a+116, a+80, l5)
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
	a0 = Fn33647(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn33651(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn33651(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn33651(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn33651(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn33651(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33651(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn33651(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn33647(m, a+92, a+56, l5)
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
	as = Fn33647(m, a+92, a+80, l5)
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
	au = Fn33647(m, a+92, a+68, l5)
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
	aG = Fn33647(m, a+116, a+56, l5)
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
	aI = Fn33647(m, a+104, a+56, l5)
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
	aQ = Fn33647(m, a+116, a+80, l5)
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
	aY = Fn33647(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33646(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33650(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn33822(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn33822(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	Fn33852(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn33853(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + X
	be = m.G0
	Y = 16
	y = be - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn33826(m, y+12)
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
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + R
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn33826(m, q+12)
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
	aC = Fn33841(m, a+104, a+56, l4, l3)
	b = m.M
	L = aC
l:
	if L == 0 {
		goto m
	}
	Fn33854(m, a+8, a+56, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn33853(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn33853(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn33853(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn33853(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33841(m, a+68, a+92, l4, l3)
	b = m.M
	H = ao
o:
	if H == 0 {
		goto p
	}
	Fn33854(m, a+8, a+92, l6)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn33853(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn33853(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn33843(m, a+92, a+56, l5)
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
	au = Fn33843(m, a+92, a+80, l5)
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
	aw = Fn33843(m, a+92, a+68, l5)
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
	aI = Fn33843(m, a+116, a+56, l5)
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
	aK = Fn33843(m, a+104, a+56, l5)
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
	aS = Fn33843(m, a+116, a+80, l5)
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
	a0 = Fn33843(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn33822(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn33822(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	Fn33848(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn33849(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + R
	a8 = m.G0
	S = 16
	s = a8 - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + S
	a9 = m.G0
	T = 16
	t = a9 - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + T
	ba = m.G0
	U = 16
	w = ba - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + U
	bb = m.G0
	V = 16
	x = bb - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + V
	bc = m.G0
	W = 16
	y = bc - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn33826(m, y+12)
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
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + K
	a2 = m.G0
	L = 16
	k = a2 - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + L
	a3 = m.G0
	N = 16
	l = a3 - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + N
	a4 = m.G0
	O = 16
	n = a4 - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + O
	a5 = m.G0
	P = 16
	o = a5 - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + P
	a6 = m.G0
	Q = 16
	q = a6 - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn33826(m, q+12)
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
	aA = Fn33841(m, a+104, a+56, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn33851(m, a+8, a+56, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn33849(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn33849(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn33849(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn33849(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	am = Fn33841(m, a+68, a+92, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn33851(m, a+8, a+92, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn33849(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn33849(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn33843(m, a+92, a+56, l5)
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
	as = Fn33843(m, a+92, a+80, l5)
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
	au = Fn33843(m, a+92, a+68, l5)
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
	aG = Fn33843(m, a+116, a+56, l5)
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
	aI = Fn33843(m, a+104, a+56, l5)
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
	aQ = Fn33843(m, a+116, a+80, l5)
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
	aY = Fn33843(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33842(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33847(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn33902(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn33902(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn33902(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn33902(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn33902(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33902(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn33902(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn33903(m, a+92, a+56, l5)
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
	as = Fn33903(m, a+92, a+80, l5)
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
	au = Fn33903(m, a+92, a+68, l5)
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
	aG = Fn33903(m, a+116, a+56, l5)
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
	aI = Fn33903(m, a+104, a+56, l5)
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
	aQ = Fn33903(m, a+116, a+80, l5)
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
	aY = Fn33903(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33905(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn33906(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn33906(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn33906(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn33906(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn33906(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn33906(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn33906(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn33903(m, a+92, a+56, l5)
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
	au = Fn33903(m, a+92, a+80, l5)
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
	aw = Fn33903(m, a+92, a+68, l5)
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
	aI = Fn33903(m, a+116, a+56, l5)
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
	aK = Fn33903(m, a+104, a+56, l5)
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
	aS = Fn33903(m, a+116, a+80, l5)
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
	a0 = Fn33903(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33900(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn33924(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn33924(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn33924(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn33924(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn33924(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn33924(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn33924(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn33919(m, a+92, a+56, l5)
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
	au = Fn33919(m, a+92, a+80, l5)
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
	aw = Fn33919(m, a+92, a+68, l5)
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
	aI = Fn33919(m, a+116, a+56, l5)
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
	aK = Fn33919(m, a+104, a+56, l5)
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
	aS = Fn33919(m, a+116, a+80, l5)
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
	a0 = Fn33919(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn33923(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn33923(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn33923(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn33923(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn33923(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33923(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn33923(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn33919(m, a+92, a+56, l5)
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
	as = Fn33919(m, a+92, a+80, l5)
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
	au = Fn33919(m, a+92, a+68, l5)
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
	aG = Fn33919(m, a+116, a+56, l5)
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
	aI = Fn33919(m, a+104, a+56, l5)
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
	aQ = Fn33919(m, a+116, a+80, l5)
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
	aY = Fn33919(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33918(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33922(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn34052(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn34052(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn34052(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn34052(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn34052(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn34052(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn34052(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn34047(m, a+92, a+56, l5)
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
	au = Fn34047(m, a+92, a+80, l5)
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
	aw = Fn34047(m, a+92, a+68, l5)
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
	aI = Fn34047(m, a+116, a+56, l5)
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
	aK = Fn34047(m, a+104, a+56, l5)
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
	aS = Fn34047(m, a+116, a+80, l5)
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
	a0 = Fn34047(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn34051(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn34051(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34051(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn34051(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn34051(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn34051(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34051(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34047(m, a+92, a+56, l5)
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
	as = Fn34047(m, a+92, a+80, l5)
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
	au = Fn34047(m, a+92, a+68, l5)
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
	aG = Fn34047(m, a+116, a+56, l5)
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
	aI = Fn34047(m, a+104, a+56, l5)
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
	aQ = Fn34047(m, a+116, a+80, l5)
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
	aY = Fn34047(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34046(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34050(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn33822(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn33822(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	Fn33852(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn34080(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + X
	be = m.G0
	Y = 16
	y = be - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn33826(m, y+12)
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
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + R
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn33826(m, q+12)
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
	aC = Fn33841(m, a+104, a+56, l4, l3)
	b = m.M
	L = aC
l:
	if L == 0 {
		goto m
	}
	Fn33854(m, a+8, a+56, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn34080(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn34080(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn34080(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn34080(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33841(m, a+68, a+92, l4, l3)
	b = m.M
	H = ao
o:
	if H == 0 {
		goto p
	}
	Fn33854(m, a+8, a+92, l6)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn34080(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn34080(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn34075(m, a+92, a+56, l5)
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
	au = Fn34075(m, a+92, a+80, l5)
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
	aw = Fn34075(m, a+92, a+68, l5)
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
	aI = Fn34075(m, a+116, a+56, l5)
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
	aK = Fn34075(m, a+104, a+56, l5)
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
	aS = Fn34075(m, a+116, a+80, l5)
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
	a0 = Fn34075(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn33822(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn33822(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	Fn33848(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn34079(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + R
	a8 = m.G0
	S = 16
	s = a8 - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + S
	a9 = m.G0
	T = 16
	t = a9 - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + T
	ba = m.G0
	U = 16
	w = ba - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + U
	bb = m.G0
	V = 16
	x = bb - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + V
	bc = m.G0
	W = 16
	y = bc - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn33826(m, y+12)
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
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + K
	a2 = m.G0
	L = 16
	k = a2 - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + L
	a3 = m.G0
	N = 16
	l = a3 - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + N
	a4 = m.G0
	O = 16
	n = a4 - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + O
	a5 = m.G0
	P = 16
	o = a5 - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + P
	a6 = m.G0
	Q = 16
	q = a6 - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn33826(m, q+12)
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
	aA = Fn33841(m, a+104, a+56, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn33851(m, a+8, a+56, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn34079(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34079(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn34079(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn34079(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	am = Fn33841(m, a+68, a+92, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn33851(m, a+8, a+92, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn34079(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34079(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34075(m, a+92, a+56, l5)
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
	as = Fn34075(m, a+92, a+80, l5)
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
	au = Fn34075(m, a+92, a+68, l5)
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
	aG = Fn34075(m, a+116, a+56, l5)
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
	aI = Fn34075(m, a+104, a+56, l5)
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
	aQ = Fn34075(m, a+116, a+80, l5)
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
	aY = Fn34075(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34074(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34078(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn34100(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn34101(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	if u((ad-ae)>>3) < u(l4) {
		goto e
	}
	Fn34102(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn34103(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn34109(m, r+12)
	b = m.M
	m.G0 = r + R
	a8 = m.G0
	S = 16
	s = a8 - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn34109(m, s+12)
	b = m.M
	m.G0 = s + S
	a9 = m.G0
	T = 16
	t = a9 - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn34109(m, t+12)
	b = m.M
	m.G0 = t + T
	ba = m.G0
	U = 16
	w = ba - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn34110(m, w+12)
	b = m.M
	m.G0 = w + U
	bb = m.G0
	V = 16
	x = bb - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn34110(m, x+12)
	b = m.M
	m.G0 = x + V
	bc = m.G0
	W = 16
	y = bc - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn34110(m, y+12)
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
	Fn34109(m, h+12)
	b = m.M
	m.G0 = h + K
	a2 = m.G0
	L = 16
	k = a2 - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn34109(m, k+12)
	b = m.M
	m.G0 = k + L
	a3 = m.G0
	N = 16
	l = a3 - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn34109(m, l+12)
	b = m.M
	m.G0 = l + N
	a4 = m.G0
	O = 16
	n = a4 - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn34110(m, n+12)
	b = m.M
	m.G0 = n + O
	a5 = m.G0
	P = 16
	o = a5 - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn34110(m, o+12)
	b = m.M
	m.G0 = o + P
	a6 = m.G0
	Q = 16
	q = a6 - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn34110(m, q+12)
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
	aA = Fn34137(m, a+104, a+56, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn34108(m, a+8, a+56, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn34103(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34103(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((aM-aN)>>3) < u(l4) {
		goto f
	}
	aO = Fn34103(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((aU-aV)>>3) < u(l4) {
		goto g
	}
	aW = Fn34103(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((ak-al)>>3) < u(l4) {
		F = 0
		goto o
	}
	am = Fn34140(m, a+68, a+92, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn34106(m, a+8, a+92, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn34103(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34103(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34104(m, a+92, a+56, l5)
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
	as = Fn34104(m, a+92, a+80, l5)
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
	au = Fn34104(m, a+92, a+68, l5)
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
	aG = Fn34104(m, a+116, a+56, l5)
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
	aI = Fn34104(m, a+104, a+56, l5)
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
	aQ = Fn34104(m, a+116, a+80, l5)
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
	aY = Fn34104(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34139(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn34100(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn34101(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	if u((af-ag)>>3) < u(l4) {
		goto e
	}
	Fn34151(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn34152(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn34109(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn34109(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn34109(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn34110(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn34110(m, x+12)
	b = m.M
	m.G0 = x + X
	be = m.G0
	Y = 16
	y = be - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn34110(m, y+12)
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
	Fn34109(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn34109(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn34109(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn34110(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn34110(m, o+12)
	b = m.M
	m.G0 = o + R
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn34110(m, q+12)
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
	aC = Fn34137(m, a+104, a+56, l4, l3)
	b = m.M
	L = aC
l:
	if L == 0 {
		goto m
	}
	Fn34154(m, a+8, a+56, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn34152(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn34152(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((aO-aP)>>3) < u(l4) {
		goto f
	}
	aQ = Fn34152(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((aW-aX)>>3) < u(l4) {
		goto g
	}
	aY = Fn34152(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((am-an)>>3) < u(l4) {
		H = 0
		goto o
	}
	ao = Fn34140(m, a+68, a+92, l4, l3)
	b = m.M
	H = ao
o:
	if H == 0 {
		goto p
	}
	Fn34153(m, a+8, a+92, l6)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn34152(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn34152(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn34104(m, a+92, a+56, l5)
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
	au = Fn34104(m, a+92, a+80, l5)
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
	aw = Fn34104(m, a+92, a+68, l5)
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
	aI = Fn34104(m, a+116, a+56, l5)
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
	aK = Fn34104(m, a+104, a+56, l5)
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
	aS = Fn34104(m, a+116, a+80, l5)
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
	a0 = Fn34104(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34090(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn34192(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn34193(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	if u((ad-ae)>>4) < u(l4) {
		goto e
	}
	Fn34194(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn34195(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn34201(m, r+12)
	b = m.M
	m.G0 = r + R
	a8 = m.G0
	S = 16
	s = a8 - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn34201(m, s+12)
	b = m.M
	m.G0 = s + S
	a9 = m.G0
	T = 16
	t = a9 - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn34201(m, t+12)
	b = m.M
	m.G0 = t + T
	ba = m.G0
	U = 16
	w = ba - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn34110(m, w+12)
	b = m.M
	m.G0 = w + U
	bb = m.G0
	V = 16
	x = bb - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn34110(m, x+12)
	b = m.M
	m.G0 = x + V
	bc = m.G0
	W = 16
	y = bc - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn34110(m, y+12)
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
	Fn34201(m, h+12)
	b = m.M
	m.G0 = h + K
	a2 = m.G0
	L = 16
	k = a2 - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn34201(m, k+12)
	b = m.M
	m.G0 = k + L
	a3 = m.G0
	N = 16
	l = a3 - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn34201(m, l+12)
	b = m.M
	m.G0 = l + N
	a4 = m.G0
	O = 16
	n = a4 - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn34110(m, n+12)
	b = m.M
	m.G0 = n + O
	a5 = m.G0
	P = 16
	o = a5 - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn34110(m, o+12)
	b = m.M
	m.G0 = o + P
	a6 = m.G0
	Q = 16
	q = a6 - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn34110(m, q+12)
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
	aA = Fn34214(m, a+104, a+56, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn34200(m, a+8, a+56, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn34195(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34195(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((aM-aN)>>4) < u(l4) {
		goto f
	}
	aO = Fn34195(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((aU-aV)>>4) < u(l4) {
		goto g
	}
	aW = Fn34195(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((ak-al)>>4) < u(l4) {
		F = 0
		goto o
	}
	am = Fn34217(m, a+68, a+92, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn34198(m, a+8, a+92, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn34195(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34195(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34196(m, a+92, a+56, l5)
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
	as = Fn34196(m, a+92, a+80, l5)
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
	au = Fn34196(m, a+92, a+68, l5)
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
	aG = Fn34196(m, a+116, a+56, l5)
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
	aI = Fn34196(m, a+104, a+56, l5)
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
	aQ = Fn34196(m, a+116, a+80, l5)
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
	aY = Fn34196(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34216(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn34192(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn34193(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	if u((af-ag)>>4) < u(l4) {
		goto e
	}
	Fn34219(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn34220(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn34201(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn34201(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn34201(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn34110(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn34110(m, x+12)
	b = m.M
	m.G0 = x + X
	be = m.G0
	Y = 16
	y = be - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn34110(m, y+12)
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
	Fn34201(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn34201(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn34201(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn34110(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn34110(m, o+12)
	b = m.M
	m.G0 = o + R
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn34110(m, q+12)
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
	aC = Fn34214(m, a+104, a+56, l4, l3)
	b = m.M
	L = aC
l:
	if L == 0 {
		goto m
	}
	Fn34222(m, a+8, a+56, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn34220(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn34220(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((aO-aP)>>4) < u(l4) {
		goto f
	}
	aQ = Fn34220(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((aW-aX)>>4) < u(l4) {
		goto g
	}
	aY = Fn34220(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	if u((am-an)>>4) < u(l4) {
		H = 0
		goto o
	}
	ao = Fn34217(m, a+68, a+92, l4, l3)
	b = m.M
	H = ao
o:
	if H == 0 {
		goto p
	}
	Fn34221(m, a+8, a+92, l6)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn34220(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn34220(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn34196(m, a+92, a+56, l5)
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
	au = Fn34196(m, a+92, a+80, l5)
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
	aw = Fn34196(m, a+92, a+68, l5)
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
	aI = Fn34196(m, a+116, a+56, l5)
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
	aK = Fn34196(m, a+104, a+56, l5)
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
	aS = Fn34196(m, a+116, a+80, l5)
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
	a0 = Fn34196(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34184(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn34408(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn34408(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34408(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn34408(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn34408(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn34408(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34408(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34409(m, a+92, a+56, l5)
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
	as = Fn34409(m, a+92, a+80, l5)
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
	au = Fn34409(m, a+92, a+68, l5)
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
	aG = Fn34409(m, a+116, a+56, l5)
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
	aI = Fn34409(m, a+104, a+56, l5)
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
	aQ = Fn34409(m, a+116, a+80, l5)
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
	aY = Fn34409(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34411(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn34412(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn34412(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn34412(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn34412(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn34412(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn34412(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn34412(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn34409(m, a+92, a+56, l5)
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
	au = Fn34409(m, a+92, a+80, l5)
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
	aw = Fn34409(m, a+92, a+68, l5)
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
	aI = Fn34409(m, a+116, a+56, l5)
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
	aK = Fn34409(m, a+104, a+56, l5)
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
	aS = Fn34409(m, a+116, a+80, l5)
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
	a0 = Fn34409(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34406(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn34451(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn34451(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn34451(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn34451(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn34451(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn34451(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn34451(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn34446(m, a+92, a+56, l5)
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
	au = Fn34446(m, a+92, a+80, l5)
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
	aw = Fn34446(m, a+92, a+68, l5)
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
	aI = Fn34446(m, a+116, a+56, l5)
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
	aK = Fn34446(m, a+104, a+56, l5)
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
	aS = Fn34446(m, a+116, a+80, l5)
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
	a0 = Fn34446(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn34450(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn34450(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34450(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn34450(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn34450(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn34450(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34450(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34446(m, a+92, a+56, l5)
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
	as = Fn34446(m, a+92, a+80, l5)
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
	au = Fn34446(m, a+92, a+68, l5)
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
	aG = Fn34446(m, a+116, a+56, l5)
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
	aI = Fn34446(m, a+104, a+56, l5)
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
	aQ = Fn34446(m, a+116, a+80, l5)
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
	aY = Fn34446(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34445(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34449(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn33822(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn33822(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	Fn33852(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn34574(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + X
	be = m.G0
	Y = 16
	y = be - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn33826(m, y+12)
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
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + R
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn33826(m, q+12)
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
	aC = Fn33841(m, a+104, a+56, l4, l3)
	b = m.M
	L = aC
l:
	if L == 0 {
		goto m
	}
	Fn33854(m, a+8, a+56, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn34574(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn34574(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn34574(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn34574(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33841(m, a+68, a+92, l4, l3)
	b = m.M
	H = ao
o:
	if H == 0 {
		goto p
	}
	Fn33854(m, a+8, a+92, l6)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn34574(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn34574(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn34569(m, a+92, a+56, l5)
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
	au = Fn34569(m, a+92, a+80, l5)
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
	aw = Fn34569(m, a+92, a+68, l5)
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
	aI = Fn34569(m, a+116, a+56, l5)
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
	aK = Fn34569(m, a+104, a+56, l5)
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
	aS = Fn34569(m, a+116, a+80, l5)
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
	a0 = Fn34569(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn33822(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn33822(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	Fn33848(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn34573(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + R
	a8 = m.G0
	S = 16
	s = a8 - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + S
	a9 = m.G0
	T = 16
	t = a9 - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + T
	ba = m.G0
	U = 16
	w = ba - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + U
	bb = m.G0
	V = 16
	x = bb - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + V
	bc = m.G0
	W = 16
	y = bc - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn33826(m, y+12)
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
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + K
	a2 = m.G0
	L = 16
	k = a2 - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + L
	a3 = m.G0
	N = 16
	l = a3 - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + N
	a4 = m.G0
	O = 16
	n = a4 - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + O
	a5 = m.G0
	P = 16
	o = a5 - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + P
	a6 = m.G0
	Q = 16
	q = a6 - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn33826(m, q+12)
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
	aA = Fn33841(m, a+104, a+56, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn33851(m, a+8, a+56, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn34573(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34573(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn34573(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn34573(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	am = Fn33841(m, a+68, a+92, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn33851(m, a+8, a+92, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn34573(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34573(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34569(m, a+92, a+56, l5)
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
	as = Fn34569(m, a+92, a+80, l5)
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
	au = Fn34569(m, a+92, a+68, l5)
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
	aG = Fn34569(m, a+116, a+56, l5)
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
	aI = Fn34569(m, a+104, a+56, l5)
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
	aQ = Fn34569(m, a+116, a+80, l5)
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
	aY = Fn34569(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34568(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34572(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ag = Fn34594(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aC = Fn34594(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34594(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn34594(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn34594(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn34594(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34594(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34595(m, a+92, a+56, l5)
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
	as = Fn34595(m, a+92, a+80, l5)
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
	au = Fn34595(m, a+92, a+68, l5)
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
	aG = Fn34595(m, a+116, a+56, l5)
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
	aI = Fn34595(m, a+104, a+56, l5)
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
	aQ = Fn34595(m, a+116, a+80, l5)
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
	aY = Fn34595(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34597(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	ai = Fn34598(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aE = Fn34598(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn34598(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn34598(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn34598(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aq = Fn34598(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn34598(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn34595(m, a+92, a+56, l5)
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
	au = Fn34595(m, a+92, a+80, l5)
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
	aw = Fn34595(m, a+92, a+68, l5)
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
	aI = Fn34595(m, a+116, a+56, l5)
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
	aK = Fn34595(m, a+104, a+56, l5)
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
	aS = Fn34595(m, a+116, a+80, l5)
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
	a0 = Fn34595(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34592(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn33822(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn33822(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	Fn33852(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn34720(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + X
	be = m.G0
	Y = 16
	y = be - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn33826(m, y+12)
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
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + R
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn33826(m, q+12)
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
	aC = Fn33841(m, a+104, a+56, l4, l3)
	b = m.M
	L = aC
l:
	if L == 0 {
		goto m
	}
	Fn33854(m, a+8, a+56, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn34720(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn34720(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aQ = Fn34720(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aY = Fn34720(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ao = Fn33841(m, a+68, a+92, l4, l3)
	b = m.M
	H = ao
o:
	if H == 0 {
		goto p
	}
	Fn33854(m, a+8, a+92, l6)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn34720(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn34720(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ak = Fn34715(m, a+92, a+56, l5)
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
	au = Fn34715(m, a+92, a+80, l5)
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
	aw = Fn34715(m, a+92, a+68, l5)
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
	aI = Fn34715(m, a+116, a+56, l5)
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
	aK = Fn34715(m, a+104, a+56, l5)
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
	aS = Fn34715(m, a+116, a+80, l5)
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
	a0 = Fn34715(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	Fn33822(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn33822(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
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
	Fn33848(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn34719(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + R
	a8 = m.G0
	S = 16
	s = a8 - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + S
	a9 = m.G0
	T = 16
	t = a9 - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + T
	ba = m.G0
	U = 16
	w = ba - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + U
	bb = m.G0
	V = 16
	x = bb - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + V
	bc = m.G0
	W = 16
	y = bc - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn33826(m, y+12)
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
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + K
	a2 = m.G0
	L = 16
	k = a2 - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + L
	a3 = m.G0
	N = 16
	l = a3 - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + N
	a4 = m.G0
	O = 16
	n = a4 - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + O
	a5 = m.G0
	P = 16
	o = a5 - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + P
	a6 = m.G0
	Q = 16
	q = a6 - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn33826(m, q+12)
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
	aA = Fn33841(m, a+104, a+56, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn33851(m, a+8, a+56, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn34719(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34719(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aO = Fn34719(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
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
	aW = Fn34719(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	am = Fn33841(m, a+68, a+92, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn33851(m, a+8, a+92, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn34719(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34719(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34715(m, a+92, a+56, l5)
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
	as = Fn34715(m, a+92, a+80, l5)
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
	au = Fn34715(m, a+92, a+68, l5)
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
	aG = Fn34715(m, a+116, a+56, l5)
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
	aI = Fn34715(m, a+104, a+56, l5)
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
	aQ = Fn34715(m, a+116, a+80, l5)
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
	aY = Fn34715(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34714(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34718(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn52984(m *base.Module, l0 int32) int32 {
	a := m.M
	var bu, c, bv, bw, ah, N, ai, bx, by, bz, O, P, bA, bB, w, bC i
	var bD, aj, Q, ak, bE, bF, bG, R, bH, bI, bJ, n, bK, bL, bM, bN i
	var bO, bP, bQ, bR, bS, x, bT, bU, bV, e, bW, f, bX, bY, bZ, b0 i
	var b1, b2, b3, b4, b5, b6, g, b7, al, b8, b9, ca, cb, cc, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, am, cm, cn, co, cp, cq, cr, cs, ct i
	var cu, cv, an, ao, cw, cx, cy, cz, cA, cB, cC, cD, ap, aq, cE, cF i
	var y, cG, cH, cI, cJ, cK, cL, ar, T, W, X, cM, as, cN, cO, cP i
	var cQ, cR, cS, cT, cU, Y, cV, at, cW, au, cX, cY, cZ, av, c0, aw i
	var c1, c2, ax, c3, c4, c5, c6, ay, c7, c8, c9, az, da, db, Z, dc i
	var aA, aB, h, aC, dd, de, aD, df, dg, dh, di, aE, z, dj, aF, aG i
	var aH, aI, dk, dl, aJ, dm, dn, do, dp, dq, aK, dr, aL, ds, dt, du i
	var A, dv, dw, dx, dy, dz, aM, dA, dB, dC, dD, dE, dF, C, dG, dH i
	var aN, dI, dJ, d, dK, dL, dM, dN, dO, D, dP, dQ, dR, dS, dT, dU i
	var aO, dV, q, dW, dX, dY, aP, dZ, d0, d1, d2, d3, d4, aa, d5, d6 i
	var d7, d8, d9, ea, aQ, eb, ec, ab, ed, aR, aS, l, aT, ac, ee, ef i
	var eg, eh, ei, ej, aU, ek, r, el, em, en, aV, eo, ep, eq, er, aW i
	var E, es, aX, aY, et, eu, s, aZ, ev, ew, a0, ex, ey, ez, eA, eB i
	var eC, ad, eD, eE, eF, ae, eG, eH, eI, a1, eJ, eK, eL, eM, a2, a3 i
	var a4, eN, eO, a5, a6, eP, eQ, eR, eS, eT, a7, eU, eV, a8, eW, eX i
	var a9, F, eY, eZ, ba, G, e0, e1, bb, e2, e3, bc, bd, H, e4, be i
	var e5, e6, e7, e8, t i
	var e9, fa, fb, fc, fd, fe, ff, fg, bf, fh, fi, bg, bh, fj, fk, fl j
	var fm, fn, K, af, bi, o, bj, bk, L, bl, bm, bn, bo, bp, ag, fo j
	var bq, br, bs, bt, fp, fq j
	_, _, _, _, _, _, _, _ = bP, cg, cK, dj, es, e2, e7, fq
	bu = m.G0
	c = bu - 112
	m.G0 = c
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 1))))
	if bv != 1 {
		goto s
	}
	bw = *I(p.Add(a, v(u(l0))+16))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 16, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 32, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 48, 4)))
	if ai == 0 {
		O = N
		goto f
	}
	bx = 0
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ai, i(0), 4)))))
	if by == bx {
		O = N
		goto f
	}
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	O = bz + N
f:
	P = *I(p.Add(a, v(u(l0))+16))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	e9 = *J(p.Add(a, v(u(P))+8))
	w = Fn54287(m, bA, bB, e9)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(l0))+16))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 48, 4)))
	if ak == 0 {
		R = Q
		goto g
	}
	bE = 0
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ak, i(0), 4)))))
	if bF == bE {
		R = Q
		goto g
	}
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	R = bG + Q
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 14930
	*I(p.Add(a, v(u(c))+104)) = 518332
	fa = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+32)) = fa
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, bH, c+32)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 0
	n = *I(p.Add(a, k[0]))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	*I(p.Add(a, v(u(n))+48)) = R - O + bK
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(bJ))
	bL = base.AtomicLoad32_8u(m, n, i(28))
	if bL != 1 {
		goto t
	}
	bM = 0
	base.AtomicStore32_8(m, n, i(28), bM)
	bN = *I(p.Add(a, v(u(n))+4))
	Fn57688(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 0
	bQ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = bQ + 1
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	bR = *I(p.Add(a, v(u(l0))+16))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 36, 4)))
	x = Fn53405(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *I(p.Add(a, v(u(l0))+16))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 48, 1))))
	if bV&64 == 0 {
		goto u
	}
	e = Fn9646(m, c+80, x)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	f = Fn9646(m, c+68, w)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto h
	}
	Fn53460(m, c+92, e, f, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto v
	}
	ci = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < ci {
		goto w
	}
	cj = *I(p.Add(a, v(u(c))+48))
	ck = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
w:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = cl
	fe = *J(p.Add(a, v(u(c))+92))
	*J(p.Add(a, v(u(c))+48)) = fe
	am = 0
	*B(p.Add(a, v(u(c))+92)) = b(am)
	*B(p.Add(a, v(u(c))+103)) = b(am)
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < cm {
		goto x
	}
	cn = *I(p.Add(a, u(f)))
	co = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, cn, co&2147483647)
	a = m.M
x:
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < cp {
		goto i
	}
	cq = *I(p.Add(a, u(e)))
	cr = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
i:
	cs = *I(p.Add(a, v(u(l0))+16))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 36, 4)))
	cu = *I(p.Add(a, v(u(c))+48))
	cv = i(*S(p.Add(a, v(u(c))+59)))
	if cv < 0 {
		goto y
	}
	an = c + 48
z:
	ao = Fn53462(m, ct, x, an, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if ao == 10 {
		goto A
	}
	cx = *I(p.Add(a, v(u(l0))+16))
	W = ao
	X = cx
j:
	Fn9058(m, x)
	a = m.M
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 1))))
	as = Fn52799(m, W, cM, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	cS = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < cS {
		goto B
	}
	cT = *I(p.Add(a, v(u(c))+48))
	cU = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, cT, cU&2147483647)
	a = m.M
B:
	if as != 0 {
		t = as
		goto c
	}
s:
	Y = *I(p.Add(a, v(u(l0))+16))
	bf = 0
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 233, 1))))
	if cV != 1 {
		bg = bf
		bh = bf
		goto C
	}
	fh = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 288, 8)))
	fi = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 304, 8)))
	bg = fh
	bh = fi
C:
	at = 0
	Fn53890(m, Y, at, at)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	au = 0
	*I(p.Add(a, v(u(l0))+16)) = au
	cX = *I(p.Add(a, u(l0)))
	cY = *I(p.Add(a, v(u(l0))+4))
	cZ = *I(p.Add(a, v(u(l0))+8))
	av = Fn52971(m, cX, cY, cZ, au)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if av != 0 {
		t = av
		goto c
	}
	aw = *I(p.Add(a, v(u(l0))+8))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1+-48)), 0, 4)))
	ax = aw + c2
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 16, 4)))
	c5 = m.T0[c4].(func(*base.Module, i) i)(m, ax)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 0 {
		goto k
	}
	ay = *I(p.Add(a, v(u(l0))+8))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 120, 4)))
	m.T0[c8].(func(*base.Module, i, j))(m, ay, -1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+8))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 148, 4)))
	Z = m.T0[db].(func(*base.Module, i) i)(m, az)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if aA == aB {
		goto k
	}
	h = aA
D:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 48, 4)))
	aD = m.T0[de].(func(*base.Module, i) i)(m, aC+4)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 32, 4)))
	m.T0[dh].(func(*base.Module, i))(m, aD)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aE = h + 4
	z = *I(p.Add(a, v(u(Z))+4))
	dj = base.B2i32(h == z)
	if h == z {
		goto E
	}
	aF = aE
F:
	if h == z {
		goto G
	}
	aG = aE
H:
	if aG != aB {
		h = aF
		goto D
	}
k:
	aH = 0
	aI = *I(p.Add(a, v(u(l0))+8))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 40, 4)))
	aJ = m.T0[dl].(func(*base.Module, i) i)(m, aI)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 232, 4)))
	dp = m.T0[do].(func(*base.Module, i) i)(m, aJ)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		C = aH
		goto e
	}
	aK = 0
	dr = *I(p.Add(a, v(u(l0))+48))
	if dr == aK {
		C = aK
		goto e
	}
	aL = *I(p.Add(a, v(u(l0))+8))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 124, 4)))
	fj = m.T0[dt].(func(*base.Module, i) j)(m, aL)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if fj != -1 {
		C = 0
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+8))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 144, 4)))
	dx = m.T0[dw].(func(*base.Module, i) i)(m, A)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 60, 4)))
	fk = m.T0[dB].(func(*base.Module, i) j)(m, aM+4)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *I(p.Add(a, u(A)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 128, 4)))
	m.T0[dE].(func(*base.Module, i, j))(m, A, fk)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	C = 1
e:
	dG = *I(p.Add(a, v(u(l0))+12))
	dH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(dG)), 238, 1))) = b(dH)
	aN = *I(p.Add(a, v(u(l0))+8))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 40, 4)))
	d = m.T0[dJ].(func(*base.Module, i) i)(m, aN)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 132, 4)))
	dN = m.T0[dM].(func(*base.Module, i) i)(m, d)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		ad = aH
		goto l
	}
	D = 0
	dP = *I(p.Add(a, u(d)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 132, 4)))
	dR = m.T0[dQ].(func(*base.Module, i) i)(m, d)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		aa = D
		goto m
	}
	dT = *I(p.Add(a, u(d)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 192, 4)))
	aO = m.T0[dU].(func(*base.Module, i) i)(m, d)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto n
	}
	q = Fn11138(m, c+48, 307376)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto n
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 40, 4)))
	aP = m.T0[dY].(func(*base.Module, i, i) i)(m, aO, q)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto I
	}
	d3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < d3 {
		aa = aP
		goto m
	}
	d4 = *I(p.Add(a, u(q)))
	Fn9058(m, d4)
	a = m.M
	aa = aP
m:
	d5 = *I(p.Add(a, u(d)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 132, 4)))
	d7 = m.T0[d6].(func(*base.Module, i) i)(m, d)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 != 0 {
		s = D
		goto d
	}
	d9 = *I(p.Add(a, u(d)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9+-148)), 0, 4)))
	aQ = d + ea
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 112, 4)))
	ab = m.T0[ec].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if aR == aS {
		s = D
		goto d
	}
	l = aR
J:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ac = aT + 32
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 200, 4)))
	eg = m.T0[ef].(func(*base.Module, i) i)(m, ac)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg != 0 {
		goto K
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 276, 4)))
	aU = m.T0[ej].(func(*base.Module, i) i)(m, ac)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto o
	}
	r = Fn11138(m, c+48, 124234)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto o
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 40, 4)))
	aV = m.T0[en].(func(*base.Module, i, i) i)(m, aU, r)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto L
	}
	et = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < et {
		s = aV
		goto d
	}
	eu = *I(p.Add(a, u(r)))
	Fn9058(m, eu)
	a = m.M
	s = aV
d:
	if aa|s != 1 {
		ad = 0
		goto l
	}
	aZ = *I(p.Add(a, v(u(l0))+8))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ev)), 40, 4)))
	a0 = m.T0[ew].(func(*base.Module, i) i)(m, aZ)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 232, 4)))
	eA = m.T0[ez].(func(*base.Module, i) i)(m, a0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 234, 1))))
	ad = base.B2i32(eA != 0) & (eC ^ 1)
l:
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	eE = *I(p.Add(a, v(u(l0))+236))
	eF = i(*B(p.Add(a, v(u(l0))+232)))
	ae = *I(p.Add(a, v(u(l0))+8))
	eG = *I(p.Add(a, v(u(l0))+20))
	eH = *I(p.Add(a, v(u(l0))+4))
	eI = *I(p.Add(a, u(l0)))
	a1 = 0
	if ad == a1 {
		a2 = a1
		goto M
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 40, 4)))
	eL = m.T0[eK].(func(*base.Module, i) i)(m, ae)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	a2 = eL
M:
	a3 = 1
	a4 = Fn52969(m, eI, eH, eG, l0+24, ae, eF&a3, 0, a3, eE, eD, a2)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *I(p.Add(a, v(u(l0))+12))
	a5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(eO)), 238, 1))) = b(a5)
	if C == a5 {
		goto N
	}
	a6 = *I(p.Add(a, v(u(l0))+8))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 128, 4)))
	m.T0[eQ].(func(*base.Module, i, j))(m, a6, -1)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
N:
	if a4 != 0 {
		t = a4
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 14897
	*I(p.Add(a, v(u(c))+40)) = 518332
	fn = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = fn
	eS = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, eS, c+16)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l0))+4))
	K = Fn52870(m, a7)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *I(p.Add(a, k[0]))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 40, 4)))
	Fn52871(m, c+48, a8+16, c+92)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	bi = 0
	o = 32
	bj = j(v(K) >> (uint(o) % 64))
	bk = j(v(af) >> (uint(o) % 64))
	L = 4294967295
	bl = K & L
	bm = af & L
	bn = bl * bm
	bo = j(v(bn)>>(uint(o)%64)) + bl*bk
	bp = bo&L + bj*bm
	*J(p.Add(a, v(u(c))+8)) = bi*af + bi*K + bj*bk + j(v(bo)>>(uint(o)%64)) + j(v(bp)>>(uint(o)%64))
	*J(p.Add(a, u(c))) = bp<<(uint(o)%64) | bn&L
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 40, 4)))
	ag = *J(p.Add(a, v(u(c))+48))
	fo = *J(p.Add(a, v(u(c))+8))
	bq = K - ag*fo
	if v(bq) < v(ag) {
		goto O
	}
	br = ag
P:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(eX+base.I32_wrap_i64(bq-br)<<2)), 0, 4)))
	if a9 == 0 {
		G = 0
		goto p
	}
	F = a9
Q:
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	eZ = Fn9471(m, eY, a7)
	a = m.M
	if eZ != 0 {
		goto R
	}
	G = F
p:
	*I(p.Add(a, v(u(l0))+16)) = G
	e0 = 0
	e1 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if e1&16 == e0 {
		goto q
	}
	bb = 0
	e2 = 18427480
	bs = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bb, i(18427480), 8)))))
	bt = bs + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bb, i(18427480), 8))), v(bt))
	fp = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if bs < fp {
		goto q
	}
	*J(p.Add(a, k[2])) = bt
q:
	fq = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, G, i(336), 8))), base.Ui64(j(1))))
	e3 = i(*B(p.Add(a, v(u(l0))+233)))
	if e3 != 1 {
		goto S
	}
	bc = *I(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 304, 8))) = bh
	*J(p.Add(a, v(u(bc))+288)) = bg
S:
	bd = 0
	H = *I(p.Add(a, k[0]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4))), u(bd))
	e4 = base.AtomicLoad32_8u(m, H, i(28))
	if e4 != 1 {
		t = bd
		goto c
	}
	be = 0
	base.AtomicStore32_8(m, H, i(28), be)
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	Fn57688(m, e5)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = 0
	e8 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = e8 + 1
	t = be
c:
	m.G0 = c + 112
	return t
a:
	return 0
b:
	cO = i(m.ExcTag)
	fg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < cP {
		goto T
	}
	cQ = *I(p.Add(a, v(u(c))+48))
	cR = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, cQ, cR&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(fg)
		m.ExcPending = 1
	}
	goto a
u:
	g = Fn9646(m, c+92, w)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	al = Fn52979(m, g)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto U
	}
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < cd {
		goto V
	}
	ce = *I(p.Add(a, u(g)))
	cf = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
V:
	cg = Fn7951(m, c+48, al)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	Fn9058(m, al)
	a = m.M
	goto i
h:
	b3 = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < b4 {
		goto W
	}
	b5 = *I(p.Add(a, u(e)))
	b6 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	goto b
v:
	bZ = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < b0 {
		goto X
	}
	b1 = *I(p.Add(a, u(f)))
	b2 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	goto h
U:
	b9 = i(m.ExcTag)
	fd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ca {
		goto Y
	}
	cb = *I(p.Add(a, u(g)))
	cc = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(fd)
		m.ExcPending = 1
	}
	goto b
y:
	an = cu
	goto z
A:
	*I(p.Add(a, v(u(c))+96)) = 14950
	*I(p.Add(a, v(u(c))+92)) = 518332
	cy = *I(p.Add(a, k[0]))
	ff = *J(p.Add(a, v(u(c))+92))
	*J(p.Add(a, v(u(c))+24)) = ff
	Fn52839(m, cy, c+24)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	cA = *I(p.Add(a, v(u(l0))+16))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 36, 4)))
	cC = *I(p.Add(a, v(u(c))+48))
	cD = i(*S(p.Add(a, v(u(c))+59)))
	if cD < 0 {
		goto Z
	}
	ap = c + 48
aa:
	aq = Fn53466(m, cB, x, w, ap)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = 0
	y = *I(p.Add(a, k[0]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(cF))
	cG = base.AtomicLoad32_8u(m, y, i(28))
	if cG != 1 {
		goto ab
	}
	cH = 0
	base.AtomicStore32_8(m, y, i(28), cH)
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn57688(m, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	cK = 0
	cL = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = cL + 1
ab:
	ar = 10
	T = *I(p.Add(a, v(u(l0))+16))
	if aq == ar {
		goto ac
	}
	W = aq
	X = T
	goto j
Z:
	ap = cC
	goto aa
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4))) = w
	W = ar
	X = T
	goto j
E:
	aF = h
	goto F
G:
	aG = z
	goto H
I:
	d0 = i(m.ExcTag)
	fl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < d1 {
		goto ad
	}
	d2 = *I(p.Add(a, u(q)))
	Fn9058(m, d2)
	a = m.M
ad:
	{
		m.ExcTag = u(d0)
		m.ExcVals[0] = v(fl)
		m.ExcPending = 1
	}
	goto a
n:
	goto a
K:
	aW = l + 4
	E = *I(p.Add(a, v(u(ab))+4))
	es = base.B2i32(l == E)
	if l == E {
		goto ae
	}
	aX = aW
af:
	if l == E {
		goto ag
	}
	aY = aW
ah:
	if aY != aS {
		l = aX
		goto J
	}
	s = D
	goto d
L:
	ep = i(m.ExcTag)
	fm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eq = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < eq {
		goto ai
	}
	er = *I(p.Add(a, u(r)))
	Fn9058(m, er)
	a = m.M
ai:
	{
		m.ExcTag = u(ep)
		m.ExcVals[0] = v(fm)
		m.ExcPending = 1
	}
	goto a
o:
	goto a
ae:
	aX = l
	goto af
ag:
	aY = E
	goto ah
O:
	br = 0
	goto P
r:
	G = 0
	goto p
R:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 4)))
	if ba != 0 {
		F = ba
		goto Q
	}
	goto r
	goto r
}
func Fn55758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var by, b, A, C, D, E, F, G, H, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, T, bI, ak, bJ, bK, K, bL, w, al, bM, am, bN, bO, an i
	var f, V, x, W, bP, bQ, bR, bS, bT, ao, bU, bV, bW, bX, bY, bZ i
	var b0, b1, b2, b3, b4, b5, b6, b7, ap, b8, b9, aq, e, L, ar, ca i
	var as, cb, at, l, cc, cd, au, X, ce, cf, cg, ch, ci, cj, ck, av i
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, aw, y, cy i
	var ax, cz, Y, cA, ay, cB, cC, az, cD, h, c, aA, aB, Z, cE, cF i
	var cG, cH, cI, aC, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU i
	var cV, aD, cW, cX, cY, g, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 i
	var c9, aE, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, aF i
	var dn, do, dp, dq, dr, ds, N, dt, du, dv, dw, dx, dy, aG, dz, dA i
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aH, dL, aI, dM, dN, dO i
	var dP, n, dQ, dR, dS, dT, dU, dV, dW i
	var dX, dY, aa, aJ, d, q, aK, aL, O, aM, aN, aO, aP, aQ, ab, dZ j
	var d0, aR, aS, ac, aT, r, aU, aV, P, aW, aX, aY, aZ, a0, ad, d1 j
	var a1, a2, d2, ae, a3, s, a4, a5, Q, a6, a7, a8, a9, ba, af, d3 j
	var bb, bc, ag, bd, t, be, bf, R, bg, bh, bi, bj, bk, ah, d4, bl j
	var bm, d5, d6, bn, ai, bo, z, o, S, bp, bq, br, bs, bt, bu, bv j
	var aj, d7, d8, bw, bx, d9, ea, eb, ec, ed, ee, ef j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bG, bX, b0, b4, b5, co, cr, cv, cw, cM, cP, cT, cU, dd, dg, dk
	_, _, _, _, _, _, _ = dl, dr, dC, dF, dJ, dK, dO
	by = m.G0
	b = by - 224
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = 24
	D = 65280
	E = 8
	F = A<<(uint(C)%32) | A&D<<(uint(E)%32) | (i(u(A)>>(uint(E)%32))&D | i(u(A)>>(uint(C)%32)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 34, 4)))
	H = G<<(uint(C)%32) | G&D<<(uint(E)%32) | (i(u(G)>>(uint(E)%32))&D | i(u(G)>>(uint(C)%32)))
	if l4 != 0 {
		goto m
	}
	bz = 0
	bA = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	dX = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	dY = base.I64_rem_u_s(base.I64_extend_i32_u(H)*1048577+base.I64_extend_i32_u(i(u(F)>>6))^1653893711, dX)
	if l0 != bA+base.I32_wrap_i64(dY)*9120 {
		n = bz
		goto b
	}
m:
	bB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(96), 4))), u(bB))
	bC = base.AtomicLoad32_8u(m, l0, i(124))
	if bC != 1 {
		goto n
	}
	bD = 0
	base.AtomicStore32_8(m, l0, i(124), bD)
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn57688(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = 0
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = bH + 1
n:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	Fn52871(m, b+200, T+16, b+223)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ak = b + 128
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	aJ = 0
	d = base.I64_extend_i32_u(H)*1048577 + base.I64_extend_i32_u(F) ^ 1653893711
	q = 32
	aK = j(v(d) >> (uint(q) % 64))
	aL = j(v(aa) >> (uint(q) % 64))
	O = 4294967295
	aM = d & O
	aN = aa & O
	aO = aM * aN
	aP = j(v(aO)>>(uint(q)%64)) + aM*aL
	aQ = aP&O + aK*aN
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8))) = aJ*aa + aJ*d + aK*aL + j(v(aP)>>(uint(q)%64)) + j(v(aQ)>>(uint(q)%64))
	*J(p.Add(a, u(ak))) = aQ<<(uint(q)%64) | aO&O
	ab = *J(p.Add(a, v(u(b))+200))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	bK = *I(p.Add(a, v(u(T))+44))
	*I(p.Add(a, v(u(b))+204)) = 507
	*I(p.Add(a, v(u(b))+200)) = 503253
	dZ = *J(p.Add(a, v(u(b))+200))
	*J(p.Add(a, v(u(b))+152)) = dZ
	d0 = *J(p.Add(a, v(u(b))+136))
	aR = d - ab*d0
	if v(aR) < v(ab) {
		goto o
	}
	aS = ab
p:
	K = bJ + (bK+-1)&base.I32_wrap_i64(aR-aS)*72
	Fn58611(m, K, 0, b+152)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+252))
	al = w + 16
	Fn52871(m, b+200, al, b+223)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	am = b + 112
	ac = *J(p.Add(a, v(u(b))+208))
	aT = 0
	r = 32
	aU = j(v(d) >> (uint(r) % 64))
	aV = j(v(ac) >> (uint(r) % 64))
	P = 4294967295
	aW = d & P
	aX = ac & P
	aY = aW * aX
	aZ = j(v(aY)>>(uint(r)%64)) + aW*aV
	a0 = aZ&P + aU*aX
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8))) = aT*ac + aT*d + aU*aV + j(v(aZ)>>(uint(r)%64)) + j(v(a0)>>(uint(r)%64))
	*J(p.Add(a, u(am))) = a0<<(uint(r)%64) | aY&P
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	bO = *I(p.Add(a, v(u(w))+44))
	ad = *J(p.Add(a, v(u(b))+200))
	d1 = *J(p.Add(a, v(u(b))+120))
	a1 = d - ad*d1
	if v(a1) < v(ad) {
		goto q
	}
	a2 = ad
r:
	an = bN + (bO+-1)&base.I32_wrap_i64(a1-a2)*72
	if an == K {
		e = K
		goto s
	}
	V = K
	W = an
	f = V
	x = W
t:
	bP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if bP != 0 {
		goto u
	}
	bQ = 0
	base.AtomicStore32_8(m, f, i(5), bQ)
u:
	bR = 0
	bS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if bS == bR {
		goto v
	}
	bT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if bT != -268435456 {
		goto w
	}
v:
	ao = 536870912
	bU = 0
	bV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(ao)))
	if bV+ao <= bU {
		goto x
	}
	bW = base.AtomicLoad32_8u(m, f, i(4))
	if bW != 1 {
		goto c
	}
	bX = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, f, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	Fn57688(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 0
	b1 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = b1 + 1
c:
	*I(p.Add(a, v(u(b))+204)) = 162
	*I(p.Add(a, v(u(b))+200)) = 501319
	d2 = *J(p.Add(a, v(u(b))+200))
	*J(p.Add(a, v(u(b))+104)) = d2
	Fn58611(m, x, 0, b+104)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn52871(m, b+200, al, b+223)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ap = b + 80
	ae = *J(p.Add(a, v(u(b))+208))
	a3 = 0
	s = 32
	a4 = j(v(d) >> (uint(s) % 64))
	a5 = j(v(ae) >> (uint(s) % 64))
	Q = 4294967295
	a6 = d & Q
	a7 = ae & Q
	a8 = a6 * a7
	a9 = j(v(a8)>>(uint(s)%64)) + a6*a5
	ba = a9&Q + a4*a7
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8))) = a3*ae + a3*d + a4*a5 + j(v(a9)>>(uint(s)%64)) + j(v(ba)>>(uint(s)%64))
	*J(p.Add(a, u(ap))) = ba<<(uint(s)%64) | a8&Q
	b8 = *I(p.Add(a, v(u(w))+48))
	b9 = *I(p.Add(a, v(u(w))+44))
	af = *J(p.Add(a, v(u(b))+200))
	d3 = *J(p.Add(a, v(u(b))+88))
	bb = d - af*d3
	if v(bb) < v(af) {
		goto y
	}
	bc = af
z:
	aq = b8 + (b9+-1)&base.I32_wrap_i64(bb-bc)*72
	if aq != x {
		V = x
		W = aq
		f = V
		x = W
		goto t
	}
	e = x
s:
	L = l0 + 96
	ar = *I(p.Add(a, v(u(l0))+252))
	Fn52871(m, b+200, ar+16, b+223)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	as = b + 64
	ag = *J(p.Add(a, v(u(b))+208))
	bd = 0
	t = 32
	be = j(v(d) >> (uint(t) % 64))
	bf = j(v(ag) >> (uint(t) % 64))
	R = 4294967295
	bg = d & R
	bh = ag & R
	bi = bg * bh
	bj = j(v(bi)>>(uint(t)%64)) + bg*bf
	bk = bj&R + be*bh
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 8))) = bd*ag + bd*d + be*bf + j(v(bj)>>(uint(t)%64)) + j(v(bk)>>(uint(t)%64))
	*J(p.Add(a, u(as))) = bk<<(uint(t)%64) | bi&R
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 40, 4)))
	ah = *J(p.Add(a, v(u(b))+200))
	d4 = *J(p.Add(a, v(u(b))+72))
	bl = d - ah*d4
	if v(bl) < v(ah) {
		goto A
	}
	bm = ah
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(cb+base.I32_wrap_i64(bl-bm)<<2)), 0, 4)))
	if at == 0 {
		goto h
	}
	l = at
C:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if cc != H {
		goto D
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if cd == F {
		goto E
	}
D:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if au != 0 {
		l = au
		goto C
	}
h:
	cg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if cg != 0 {
		goto F
	}
	ch = 0
	base.AtomicStore32_8(m, e, i(5), ch)
F:
	ci = 0
	cj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if cj == ci {
		goto G
	}
	ck = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if ck != -268435456 {
		goto H
	}
G:
	av = 536870912
	cl = 0
	cm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(av)))
	if cm+av <= cl {
		goto I
	}
	cn = base.AtomicLoad32_8u(m, e, i(4))
	if cn != 1 {
		goto d
	}
	co = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, e, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	Fn57688(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 0
	cs = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = cs + 1
d:
	if l4 == 0 {
		goto J
	}
	if F|H == 0 {
		goto K
	}
J:
	*I(p.Add(a, v(u(b))+196)) = 523
	*I(p.Add(a, v(u(b))+192)) = 503253
	d5 = *J(p.Add(a, v(u(b))+192))
	*J(p.Add(a, v(u(b))+56)) = d5
	Fn52839(m, L, b+56)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	n = 0
b:
	m.G0 = b + 224
	return n
L:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn58989(m, 498142, 503253, 578)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
o:
	aS = 0
	goto p
q:
	a2 = 0
	goto r
w:
	b2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if b2 == -536870912 {
		goto Q
	}
	b3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if b3 != -805306368 {
		goto R
	}
Q:
	b4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(i(536870912))))
	goto c
R:
	b5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(i(1))))
	goto c
y:
	bc = 0
	goto z
i:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 73, 1))))
	if aA != 0 {
		goto S
	}
	aB = 0
T:
	Z = i(1024) << (uint(l3) % 32)
	if aB == Z {
		goto U
	}
	cE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if cE != 0 {
		goto V
	}
	cF = 0
	base.AtomicStore32_8(m, c, i(5), cF)
V:
	cG = 0
	cH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if cH == cG {
		goto W
	}
	cI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if cI != -268435456 {
		goto X
	}
W:
	aC = 536870912
	cJ = 0
	cK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(aC)))
	if cK+aC <= cJ {
		goto O
	}
	cL = base.AtomicLoad32_8u(m, c, i(4))
	if cL != 1 {
		goto e
	}
	cM = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn57688(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = 0
	cQ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = cQ + 1
e:
	*I(p.Add(a, v(u(b))+180)) = 560
	*I(p.Add(a, v(u(b))+176)) = 503253
	d9 = *J(p.Add(a, v(u(b))+176))
	*J(p.Add(a, v(u(b))+24)) = d9
	Fn52839(m, L, b+24)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	n = 0
	goto b
A:
	bm = 0
	goto B
E:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 21, 1))))
	if u(X+-1) < 2 {
		goto j
	}
	if X == 5 {
		goto j
	}
	if X == 0 {
		goto P
	}
	Fn58989(m, 1434845, 501420, 867)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	if cf == l1 {
		h = l
		c = e
		goto i
	}
	goto h
H:
	ct = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if ct == -536870912 {
		goto Y
	}
	cu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if cu != -805306368 {
		goto Z
	}
Y:
	cv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(536870912))))
	goto d
Z:
	cw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(1))))
	goto d
K:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9008, 4)))
	if aw == 0 {
		goto aa
	}
	y = aw
ab:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 64, 4)))
	if cy == l1 {
		goto ac
	}
	ax = *I(p.Add(a, v(u(y))+60))
	if ax != 0 {
		y = ax
		goto ab
	}
aa:
	*I(p.Add(a, v(u(b))+188)) = 547
	*I(p.Add(a, v(u(b))+184)) = 503253
	d6 = *J(p.Add(a, v(u(b))+184))
	*J(p.Add(a, u(b))) = d6
	Fn52839(m, L, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	n = 0
	goto b
ac:
	bn = *J(p.Add(a, u(y)))
	Y = *I(p.Add(a, v(u(l0))+252))
	Fn52871(m, b+200, Y+16, b+223)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ay = b + 32
	ai = *J(p.Add(a, v(u(b))+208))
	bo = 0
	z = 4294967295
	o = 32
	S = bn&z*1048577 + j(v(bn)>>(uint(o)%64)) ^ 1653893711
	bp = j(v(S) >> (uint(o) % 64))
	bq = j(v(ai) >> (uint(o) % 64))
	br = S & z
	bs = ai & z
	bt = br * bs
	bu = j(v(bt)>>(uint(o)%64)) + br*bq
	bv = bu&z + bp*bs
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8))) = bo*ai + bo*S + bp*bq + j(v(bu)>>(uint(o)%64)) + j(v(bv)>>(uint(o)%64))
	*J(p.Add(a, u(ay))) = bv<<(uint(o)%64) | bt&z
	aj = *J(p.Add(a, v(u(b))+200))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	cC = *I(p.Add(a, v(u(Y))+44))
	*I(p.Add(a, v(u(b))+204)) = 540
	*I(p.Add(a, v(u(b))+200)) = 503253
	d7 = *J(p.Add(a, v(u(b))+200))
	*J(p.Add(a, v(u(b))+48)) = d7
	d8 = *J(p.Add(a, v(u(b))+40))
	bw = S - aj*d8
	if v(bw) < v(aj) {
		goto ad
	}
	bx = aj
ae:
	az = cB + (cC+-1)&base.I32_wrap_i64(bw-bx)*72
	Fn58611(m, az, 0, b+48)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	h = y
	c = az
	goto i
ad:
	bx = 0
	goto ae
U:
	aD = i(*B(p.Add(a, v(u(h))+21)))
	if u(aD+-1) < 2 {
		goto af
	}
	if aD != 0 {
		goto ag
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aB = i(512) << (uint(aA) % 32)
	goto T
X:
	cR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if cR == -536870912 {
		goto ah
	}
	cS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if cS != -805306368 {
		goto ai
	}
ah:
	cT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto e
ai:
	cU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto e
k:
	*I(p.Add(a, v(u(b))+172)) = 570
	*I(p.Add(a, v(u(b))+168)) = 503253
	ea = *J(p.Add(a, v(u(b))+168))
	*J(p.Add(a, v(u(b))+16)) = ea
	Fn53641(m, g, b+16)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+164)) = 572
	*I(p.Add(a, v(u(b))+160)) = 503253
	eb = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, v(u(b))+8)) = eb
	Fn52839(m, L, b+8)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = base.AtomicLoad32_8u(m, h, i(20))
	if c1 != 0 {
		goto l
	}
	c2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(16), 4)))))
	if c2 != 0 {
		goto l
	}
	ec = Fn7923(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *I(p.Add(a, v(u(h))+64))
	if c4 != l1 {
		goto N
	}
	if Z == 0 {
		goto aj
	}
	base.MemoryCopy(m, l2, l1, Z)
aj:
	*I(p.Add(a, v(u(h))+64)) = l2
	c5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if c5 != 0 {
		goto ak
	}
	c6 = 0
	base.AtomicStore32_8(m, c, i(5), c6)
ak:
	c7 = 0
	c8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if c8 == c7 {
		goto al
	}
	c9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if c9 != -268435456 {
		goto am
	}
al:
	aE = 536870912
	da = 0
	db = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(aE)))
	if db+aE <= da {
		goto M
	}
	dc = base.AtomicLoad32_8u(m, c, i(4))
	if dc != 1 {
		goto f
	}
	dd = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn57688(m, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = 0
	dh = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = dh + 1
f:
	dm = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(dm))
	aF = 1
	dn = base.AtomicLoad32_8u(m, g, i(16))
	if dn != aF {
		goto an
	}
	do = 0
	base.AtomicStore32_8(m, g, i(16), do)
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = 0
	ds = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = ds + 1
an:
	N = l0 + l3*24
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 288, 8)))
	*J(p.Add(a, v(u(N))+288)) = ed + 1
	ee = Fn7923(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 296, 8)))
	*J(p.Add(a, v(u(N))+296)) = ee - ec + ef
	n = aF
	goto b
ag:
	g = h + 240
	goto k
af:
	cX = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	cY = i(*B(p.Add(a, v(u(h))+23)))
	g = cX + cY*9120 + 192
	goto k
l:
	du = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if du != 0 {
		goto ao
	}
	dv = 0
	base.AtomicStore32_8(m, c, i(5), dv)
ao:
	dw = 0
	dx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if dx == dw {
		goto ap
	}
	dy = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if dy != -268435456 {
		goto aq
	}
ap:
	aG = 536870912
	dz = 0
	dA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(aG)))
	if dA+aG <= dz {
		goto L
	}
	dB = base.AtomicLoad32_8u(m, c, i(4))
	if dB != 1 {
		goto g
	}
	dC = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn57688(m, dD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = 0
	dG = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = dG + 1
g:
	aH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(aH))
	dL = base.AtomicLoad32_8u(m, g, i(16))
	if dL != 1 {
		n = aH
		goto b
	}
	aI = 0
	base.AtomicStore32_8(m, g, i(16), aI)
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, dM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = 0
	dP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[1])) = dP + 1
	n = aI
	goto b
am:
	di = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if di == -536870912 {
		goto ar
	}
	dj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if dj != -805306368 {
		goto as
	}
ar:
	dk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto f
as:
	dl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto f
aq:
	dH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if dH == -536870912 {
		goto at
	}
	dI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if dI != -805306368 {
		goto au
	}
at:
	dJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto g
au:
	dK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto g
}
