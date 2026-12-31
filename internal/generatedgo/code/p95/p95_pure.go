package p95

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p94"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn5187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, c, C, aV, aW, aX, aY, D, aZ, a0, a1, a2, a3, aa, a4, ab i
	var a5, a6, a7, ac, a8, a9, ba, bb, bc, bd, be, bf, bg, E, bh, bi i
	var bj, bk, bl, bm, bn, bo, bp, F, bq, br, bs, bt, bu, q, bv, e i
	var G, H, bw, J, ad, ae, K, g, L, k, af, ag, ah, ai, r, s i
	var aj, ak, bx, t, by, bz, bA, bB, bC, al, bD, bE, bF, N, bG, bH i
	var bI, bJ, bK, am, an, bL, bM, bN, bO, ao, ap, bP, O, bQ, bR, aq i
	var bS, bT, bU, ar, as, P, h, Q, l, at, au, av, aw, w, x, ax i
	var ay, bV, n, bW, az, f, bX, bY, bZ, b0, b1, aA, b2, b3, b4, b5 i
	var b6, aB, b7, b8, R, b9, S, ca, cb, aC, aD, cc, cd, ce, cf, cg i
	var ch, T, ci, aE, aF, cj, aG, aH, U, j, V, o, aI, aJ, aK, aL i
	var y, z, aM, aN, ck, cl, A, cm, W, cn, X, co, cp, Y, cq, aO i
	var cr, cs, ct, cu, aP, aQ, cv, cw, cx, cy, cz, cA, aR, cB, cC, cD i
	var cE, cF, cG, cH, cI, cJ, cK, cL, Z, cM, cN, cO, cP, cQ, cR, cS i
	var aS, cT, cU, cV, cW, cX, cY, cZ, aT, d i
	aU = m.G0
	c = aU - 2480
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aV = Fn9471(m, C, 425262)
	a = m.M
	if aV != 0 {
		goto i
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if aW == 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 527081, 100, 369812)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 34, 155, D, D)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = a2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = a1
	*I(p.Add(a, v(u(c))+40)) = 1027778
	*I(p.Add(a, v(u(c))+36)) = a0
	*I(p.Add(a, v(u(c))+32)) = 1027565
	Fn2568(m, 6, c+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d = D
b:
	m.G0 = c + 2480
	return d
g:
	d = 1
	goto b
i:
	bd = Fn9471(m, C, 294348)
	a = m.M
	if bd != 0 {
		goto k
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if be == 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 527081, 112, 369812)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 34, 157, E, E)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, u(l0)))
	bj = *I(p.Add(a, v(u(l0))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 4))) = bk
	*I(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = bj
	*I(p.Add(a, v(u(c))+104)) = 1027778
	*I(p.Add(a, v(u(c))+100)) = bi
	*I(p.Add(a, v(u(c))+96)) = 1027565
	Fn2568(m, 6, c+96)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = E
	goto b
j:
	aa = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ab = Fn4142(m, a4, aa)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = ab
	if ab != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn2573(m, 527081, 105, 369812)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ac = 0
	Fn2574(m, 34, 110, ac, ac)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, v(u(l0))+4))
	bb = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = bb
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ba
	*I(p.Add(a, v(u(c))+8)) = 1027778
	*I(p.Add(a, v(u(c))+4)) = a9
	*I(p.Add(a, u(c))) = 1027565
	Fn2568(m, 6, c)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		d = aa
		goto b
	}
a:
	return 0
k:
	q = 1
	bv = Fn9471(m, C, 31554)
	a = m.M
	if bv != 0 {
		d = q
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if G != 0 {
		J = G
		goto m
	}
	H = Fn1145(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = H
	if H == 0 {
		goto n
	}
	J = H
m:
	ad = 1026661
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ae != 0 {
		goto o
	}
	aj = ad
	ak = 0
p:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if ak-bx != 0 {
		goto q
	}
	t = Fn3758(m, e+4, c+2476)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if t != 0 {
		goto r
	}
	bz = *I(p.Add(a, u(l0)))
	bA = *I(p.Add(a, v(u(l0))+4))
	bB = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 4))) = bB
	*I(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = bA
	*I(p.Add(a, v(u(c))+168)) = 1027778
	*I(p.Add(a, v(u(c))+164)) = bz
	*I(p.Add(a, v(u(c))+160)) = 1027565
	Fn2568(m, 6, c+160)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
c:
	if G == 0 {
		goto s
	}
	d = 0
	goto b
l:
	bm = Fn5302(m, l0, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2573(m, 527081, 117, 369812)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 34, 156, F, F)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, u(l0)))
	bs = *I(p.Add(a, v(u(l0))+4))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = bt
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = bs
	*I(p.Add(a, v(u(c))+72)) = 1027778
	*I(p.Add(a, v(u(c))+68)) = br
	*I(p.Add(a, v(u(c))+64)) = 1027565
	Fn2568(m, 6, c+64)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = F
	goto b
t:
	Fn2571(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn2573(m, 527081, 169, 369812)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aS = 0
	Fn2574(m, 34, 524320, aS, aS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *I(p.Add(a, u(l0)))
	cV = *I(p.Add(a, v(u(l0))+4))
	cW = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 4))) = cW
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = cV
	*I(p.Add(a, v(u(c))+232)) = 1027778
	*I(p.Add(a, v(u(c))+228)) = cU
	*I(p.Add(a, v(u(c))+224)) = 1027565
	Fn2568(m, 6, c+224)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
n:
	Fn2571(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn2573(m, 527081, 129, 369812)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 34, 524301, Z, Z)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *I(p.Add(a, u(l0)))
	cO = *I(p.Add(a, v(u(l0))+4))
	cP = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+148)), 0, 4))) = cP
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = cO
	*I(p.Add(a, v(u(c))+136)) = 1027778
	*I(p.Add(a, v(u(c))+132)) = cN
	*I(p.Add(a, v(u(c))+128)) = 1027565
	Fn2568(m, 6, c+128)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	d = Z
	goto b
q:
	ar = 1027874
	as = i(*B(p.Add(a, u(e))))
	if as != 0 {
		goto u
	}
	ax = ar
	ay = 0
v:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if ay-bV != 0 {
		goto w
	}
	n = Fn1313(m, e+5, 238545)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if n == 0 {
		goto t
	}
	az = 1
h:
	f = Fn1271(m, n, c+416, 2048)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if 0 < f {
		goto x
	}
	if f != 0 {
		goto y
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if bY&8 != 0 {
		goto h
	}
y:
	Fn1288(m, n)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if -1 < f {
		goto z
	}
	Fn2571(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn2573(m, 527081, 198, 369812)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aA = 0
	Fn2574(m, 34, 524320, aA, aA)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, u(l0)))
	b4 = *I(p.Add(a, v(u(l0))+4))
	b5 = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+308)), 0, 4))) = b5
	*I(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = b4
	*I(p.Add(a, v(u(c))+296)) = 1027778
	*I(p.Add(a, v(u(c))+292)) = b3
	*I(p.Add(a, v(u(c))+288)) = 1027565
	Fn2568(m, 6, c+288)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
o:
	K = e + 1
	g = ad
	L = 3
	k = ae
A:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if k&255 != af {
		r = g
		s = k
		goto d
	}
	if af == 0 {
		r = g
		s = k
		goto d
	}
	if L == 0 {
		r = g
		s = k
		goto d
	}
	ag = 1
	ah = g + ag
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ai != 0 {
		K = K + ag
		g = ah
		L = L + -1
		k = ai
		goto A
	}
	r = ah
	s = 0
d:
	aj = r
	ak = s & 255
	goto p
r:
	al = *I(p.Add(a, u(l3)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	bE = *I(p.Add(a, u(al)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2476, 4)))
	N = Fn3733(m, bD, bE+bF+1, 527081, 144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if N != 0 {
		goto B
	}
	Fn3734(m, t, 527081, 152)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, u(l3)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	Fn3734(m, bJ, 527081, 157)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	am = *I(p.Add(a, u(l3)))
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4))) = an
	*I(p.Add(a, u(am))) = an
	bL = *I(p.Add(a, u(l0)))
	bM = *I(p.Add(a, v(u(l0))+4))
	bN = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+212)), 0, 4))) = bN
	*I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4))) = 1027729
	*I(p.Add(a, v(u(c))+204)) = bM
	*I(p.Add(a, v(u(c))+200)) = 1027778
	*I(p.Add(a, v(u(c))+196)) = bL
	*I(p.Add(a, v(u(c))+192)) = 1027565
	Fn2568(m, 6, c+192)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
B:
	ao = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4))) = N
	ap = *I(p.Add(a, v(u(c))+2476))
	if ap == 0 {
		goto C
	}
	bP = *I(p.Add(a, u(ao)))
	base.MemoryCopy(m, N+bP, t, ap)
C:
	O = *I(p.Add(a, u(l3)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bR = *I(p.Add(a, v(u(c))+2476))
	aq = bQ + bR
	*I(p.Add(a, u(O))) = aq
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	bT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bS+aq)), 0, 1))) = b(bT)
	Fn3734(m, t, 527081, 163)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d = q
	goto b
z:
	if az&1 == 0 {
		d = q
		goto b
	}
	cG = *I(p.Add(a, u(l0)))
	cH = *I(p.Add(a, v(u(l0))+4))
	cI = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+340)), 0, 4))) = cI
	*I(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = cH
	*I(p.Add(a, v(u(c))+328)) = 1027778
	*I(p.Add(a, v(u(c))+324)) = cG
	*I(p.Add(a, v(u(c))+320)) = 1027565
	Fn2568(m, 6, c+320)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto c
w:
	aG = 1026772
	aH = i(*B(p.Add(a, u(e))))
	if aH != 0 {
		goto D
	}
	aM = aG
	aN = 0
E:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if aN-ck != 0 {
		goto F
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	A = Fn9478(m, e+5)
	a = m.M
	cm = *I(p.Add(a, u(J)))
	W = Fn3733(m, cl, A+cm+1, 527081, 205)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	X = *I(p.Add(a, u(l3)))
	if W == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = W
	if A == 0 {
		goto H
	}
	co = *I(p.Add(a, u(X)))
	cp = *I(p.Add(a, v(u(l0))+8))
	base.MemoryCopy(m, W+co, cp+5, A)
H:
	Y = *I(p.Add(a, u(l3)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aO = cq + A
	*I(p.Add(a, u(Y))) = aO
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	cs = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cr+aO)), 0, 1))) = b(cs)
	d = q
	goto b
u:
	P = e + 1
	h = ar
	Q = 4
	l = as
I:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if l&255 != at {
		w = h
		x = l
		goto e
	}
	if at == 0 {
		w = h
		x = l
		goto e
	}
	if Q == 0 {
		w = h
		x = l
		goto e
	}
	au = 1
	av = h + au
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if aw != 0 {
		P = P + au
		h = av
		Q = Q + -1
		l = aw
		goto I
	}
	w = av
	x = 0
e:
	ax = w
	ay = x & 255
	goto v
x:
	aB = *I(p.Add(a, u(l3)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	b8 = *I(p.Add(a, u(aB)))
	R = Fn3733(m, b7, f+b8+1, 527081, 179)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l3)))
	if R != 0 {
		goto J
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	Fn3734(m, ca, 527081, 182)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aC = *I(p.Add(a, u(l3)))
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4))) = aD
	*I(p.Add(a, u(aC))) = aD
	cc = *I(p.Add(a, u(l0)))
	cd = *I(p.Add(a, v(u(l0))+4))
	ce = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+276)), 0, 4))) = ce
	*I(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4))) = cd
	*I(p.Add(a, v(u(c))+264)) = 1027778
	*I(p.Add(a, v(u(c))+260)) = cc
	*I(p.Add(a, v(u(c))+256)) = 1027565
	Fn2568(m, 6, c+256)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn1288(m, n)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto c
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4))) = R
	if f == 0 {
		goto K
	}
	ch = *I(p.Add(a, u(S)))
	base.MemoryCopy(m, R+ch, c+416, f)
K:
	T = *I(p.Add(a, u(l3)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aE = ci + f
	*I(p.Add(a, u(T))) = aE
	aF = 0
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(cj+aE)), 0, 1))) = b(aF)
	az = aF
	goto h
F:
	Fn2571(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn2573(m, 527081, 224, 369812)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aR = 0
	Fn2574(m, 34, 152, aR, aR)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *I(p.Add(a, u(l0)))
	cD = *I(p.Add(a, v(u(l0))+4))
	cE = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+404)), 0, 4))) = cE
	*I(p.Add(a, base.MemoryEA(m, v(u(c+400)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = cD
	*I(p.Add(a, v(u(c))+392)) = 1027778
	*I(p.Add(a, v(u(c))+388)) = cC
	*I(p.Add(a, v(u(c))+384)) = 1027565
	Fn2568(m, 6, c+384)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
D:
	U = e + 1
	j = aG
	V = 4
	o = aH
L:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if o&255 != aI {
		y = j
		z = o
		goto f
	}
	if aI == 0 {
		y = j
		z = o
		goto f
	}
	if V == 0 {
		y = j
		z = o
		goto f
	}
	aJ = 1
	aK = j + aJ
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aL != 0 {
		U = U + aJ
		j = aK
		V = V + -1
		o = aL
		goto L
	}
	y = aK
	z = 0
f:
	aM = y
	aN = z & 255
	goto E
G:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Fn3734(m, ct, 527081, 217)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aP = *I(p.Add(a, u(l3)))
	aQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4))) = aQ
	*I(p.Add(a, u(aP))) = aQ
	cv = *I(p.Add(a, u(l0)))
	cw = *I(p.Add(a, v(u(l0))+4))
	cx = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+372)), 0, 4))) = cx
	*I(p.Add(a, base.MemoryEA(m, v(u(c+368)), 0, 4))) = 1027729
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = cw
	*I(p.Add(a, v(u(c))+360)) = 1027778
	*I(p.Add(a, v(u(c))+356)) = cv
	*I(p.Add(a, v(u(c))+352)) = 1027565
	Fn2568(m, 6, c+352)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto c
s:
	cY = *I(p.Add(a, u(l3)))
	Fn1146(m, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aT = 0
	*I(p.Add(a, u(l3))) = aT
	d = aT
	goto b
}
func Fn15167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, c, V, W, X, E, aO, Y, Z, aP, aQ, aR, aS, aT, aU, aa i
	var aV, ab, aW, aX, aY, aZ, o, q, r, s, F, ac, a0, a1, a2, a3 i
	var ad, a4, ae, l, a5, h, a6, a7, a8, a9, t, ba, bb, bc, bd, be i
	var af, ag, e, ah, ai, bf, aj, bg, bh, bi, bj, bk, bl, bm, ak, al i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, G, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, f, bG, am, bH, bI, bJ, bK, bL, bM, bN, bO, bP i
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, d, ca, cb, cc, an, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz i
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, g i
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 i
	var c5, c6, c7, c8, c9, da, db, dc, dd, z, de, df, A, w, ao, H i
	var dg, ap, dh, K, aq, di, dj, dk, dl, dm, dn, do, ar, as, dp, dq i
	var dr, ds, dt, du, dv, dw, dx, C, x, at, L, dy, au, dz, N, av i
	var dA, dB, D, y, aw, O, dC, ax, dD, P, ay, dE, dF, dG, dH, dI i
	var dJ, dK, dL, Q, dM, az, aA, dN, dO, dP, dQ, dR, dS, dT, dU, aB i
	var aC, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 i
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, aD, aE, aF, el, em i
	var en, eo, n, ep, aG, eq, R, er, es, T, aH, aI, aJ, aK i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, aL, eE, eF, eG, eH j
	var aM, eI j
	_ = aO
	aN = m.G0
	c = aN - 12192
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	W = 1
	*I(p.Add(a, v(u(l0))+v(k[0]))) = W
	X = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = W
	E = 0
n:
	aO = Fn12388(m, c+112+E)
	a = m.M
	Y = E + 1200
	if Y != 12000 {
		E = Y
		goto n
	}
	Z = Fn16234(m, l0, c+112, c+111)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if Z == 0 {
		goto o
	}
	T = base.B2i32(Z != 1)
h:
	*I(p.Add(a, v(u(l0))+1640)) = X
	if V != 2 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+v(k[0]))) = 2
p:
	m.G0 = c + 12192
	return T
b:
	es = i(m.ExcTag)
	eI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = X
	if V != 2 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
q:
	{
		m.ExcTag = u(es)
		m.ExcVals[0] = v(eI)
		m.ExcPending = 1
	}
	return 0
o:
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(aQ)
	*I(p.Add(a, v(u(c))+100)) = 2
	*I(p.Add(a, v(u(c))+96)) = l0
	aR = Fn15792(m, c+96, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto r
	}
	Fn16220(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
s:
	aD = 1
	aE = 0
t:
	aF = 1
	el = i(*B(p.Add(a, v(u(c))+104)))
	if el != aF {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12120, 4))) = 9969724
	em = *I(p.Add(a, v(u(c))+96))
	Fn15035(m, em+776, c+12120)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto v
	}
u:
	if aD|aE != 0 {
		T = aF
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if u(ep+-3) < 2 {
		goto w
	}
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 608, 8))) = aM
	aG = 0
	*I(p.Add(a, v(u(n))+588)) = aG
	*B(p.Add(a, v(u(n))+76)) = b(aG)
	*I(p.Add(a, v(u(n))+72)) = 1
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 628, 4)))
	*I(p.Add(a, v(u(n))+624)) = eq
	*J(p.Add(a, base.MemoryEA(m, v(u(n+616)), 0, 8))) = aM
w:
	R = 0
	Fn16222(m, l0, 34, l1, R, R)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto b
	}
	T = R
	goto h
a:
	eg = i(m.ExcTag)
	eH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	if eh != 1 {
		goto x
	}
	*I(p.Add(a, v(u(c))+72)) = 9969724
	ei = *I(p.Add(a, v(u(c))+96))
	Fn15035(m, ei+776, c+72)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto y
	}
x:
	{
		m.ExcTag = u(eg)
		m.ExcVals[0] = v(eH)
		m.ExcPending = 1
	}
	goto b
r:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+84)) = aU
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+92)) = aa
	aV = *I(p.Add(a, v(u(l1))+4))
	if aa != 0 {
		goto z
	}
	ab = c + 84
A:
	*I(p.Add(a, v(u(c))+88)) = ab
	aW = Fn15059(m, l0, c+84)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto B
	}
	Fn16220(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto s
z:
	ab = aV
	goto A
B:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 7412, 4)))
	o = l1
	q = 0
c:
	if q&1 != 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if F != 0 {
		goto C
	}
	ac = Fn26123(m, l0, s)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = a1
	l = ac
D:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	h = Fn15790(m, a5, ae, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if h != 0 {
		goto E
	}
	a7 = *I(p.Add(a, u(l)))
	a8 = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, v(u(c))+4)) = a8
	*I(p.Add(a, u(c))) = a7
	Fn52178(m, 3523, 0, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	t = 0
	ba = i(*B(p.Add(a, v(u(c))+111)))
	bb = Fn16223(m, l0, ba, t, t, t, 1, t)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 17821820, 4)))
	Fn15835(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aD = t
	aE = bb
	goto t
E:
	af = l2
F:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = 0
	ai = base.B2i32(e != ah)
	if e == ah {
		o = r
		q = ai
		goto c
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if bf == 0 {
		goto G
	}
	aj = *I(p.Add(a, u(e)))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if bg != 0 {
		goto H
	}
G:
	Fn15072(m, c+12120, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn15093(m, c+12160, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto i
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12160, 4)))
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12171, 1))))
	bl = *I(p.Add(a, v(u(c))+v(k[1])))
	bm = i(*S(p.Add(a, v(u(c))+v(k[2]))))
	if bm < 0 {
		goto I
	}
	ak = c + 12120
J:
	*I(p.Add(a, v(u(c))+20)) = ak
	if bk < 0 {
		goto K
	}
	al = c + 12160
L:
	*I(p.Add(a, v(u(c))+16)) = al
	Fn52178(m, 3524, 0, c+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto M
	}
	ea = i(*S(p.Add(a, v(u(c))+v(k[3]))))
	if -1 < ea {
		goto N
	}
	eb = *I(p.Add(a, v(u(c))+v(k[4])))
	ec = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, eb, ec&2147483647)
	a = m.M
N:
	ed = i(*S(p.Add(a, v(u(c))+v(k[2]))))
	if -1 < ed {
		goto f
	}
	ee = *I(p.Add(a, v(u(c))+v(k[1])))
	ef = *I(p.Add(a, v(u(c))+v(k[6])))
	Fn9018(m, ee, ef&2147483647)
	a = m.M
f:
	o = r
	q = 1
	goto c
C:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if a2 == 0 {
		goto O
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if a3 != 0 {
		ae = F
		l = s
		goto D
	}
O:
	ad = 0
	Fn52178(m, 3876, ad, ad)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
P:
	Fn15072(m, c+12180, h)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn15093(m, c+72, e)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto j
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12180, 4)))
	dS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12191, 1))))
	dT = *I(p.Add(a, v(u(c))+72))
	dU = i(*S(p.Add(a, v(u(c))+83)))
	if dU < 0 {
		goto Q
	}
	aB = c + 72
R:
	*I(p.Add(a, v(u(c))+52)) = aB
	if dS < 0 {
		goto S
	}
	aC = c + 12180
T:
	*I(p.Add(a, v(u(c))+48)) = aC
	Fn52178(m, 3524, 0, c+48)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto U
	}
	d4 = i(*S(p.Add(a, v(u(c))+83)))
	if -1 < d4 {
		goto V
	}
	d5 = *I(p.Add(a, v(u(c))+72))
	d6 = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, d5, d6&2147483647)
	a = m.M
V:
	d7 = i(*S(p.Add(a, v(u(c))+v(k[7]))))
	if -1 < d7 {
		goto f
	}
	d8 = *I(p.Add(a, v(u(c))+v(k[8])))
	d9 = *I(p.Add(a, v(u(c))+v(k[9])))
	Fn9018(m, d8, d9&2147483647)
	a = m.M
	goto f
H:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	G = Fn15790(m, bw, aj, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if G != 0 {
		goto W
	}
	by = *I(p.Add(a, u(e)))
	bz = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(c))+36)) = bz
	*I(p.Add(a, v(u(c))+32)) = by
	Fn52178(m, 3523, 0, c+32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	o = r
	q = 1
	goto c
i:
	bs = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12131, 1))))
	if -1 < bt {
		goto X
	}
	bu = *I(p.Add(a, v(u(c))+v(k[1])))
	bv = *I(p.Add(a, v(u(c))+v(k[6])))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto a
I:
	ak = bl
	goto J
K:
	al = bj
	goto L
M:
	bo = i(m.ExcTag)
	et = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12171, 1))))
	if -1 < bp {
		goto Y
	}
	bq = *I(p.Add(a, v(u(c))+v(k[4])))
	br = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, bq, br&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(et)
		m.ExcPending = 1
	}
	goto i
W:
	bB = *I(p.Add(a, v(u(l0))+v(k[10])))
	bC = *I(p.Add(a, u(e)))
	bD = *I(p.Add(a, v(u(e))+4))
	bE = *I(p.Add(a, v(u(e))+8))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	f = Fn15509(m, c+12120, bC, bD, bE, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	am = 1
	bH = Fn15662(m, bB, f, 17821784, 0, am, am)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto Z
	}
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < bT {
		goto aa
	}
	bU = *I(p.Add(a, v(u(f))+24))
	bV = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
aa:
	bW = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < bW {
		goto ab
	}
	bX = *I(p.Add(a, v(u(f))+12))
	bY = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, bX, bY&2147483647)
	a = m.M
ab:
	bZ = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < bZ {
		goto ac
	}
	b0 = *I(p.Add(a, u(f)))
	b1 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
ac:
	if bH != 0 {
		o = r
		q = ai
		goto c
	}
	if h == G {
		goto g
	}
	b2 = *I(p.Add(a, v(u(e))+12))
	b3 = *I(p.Add(a, v(u(e))+8))
	b4 = *I(p.Add(a, v(u(e))+4))
	b5 = *I(p.Add(a, u(e)))
	b6 = *I(p.Add(a, u(l)))
	b7 = *I(p.Add(a, v(u(l))+4))
	b8 = *I(p.Add(a, v(u(l))+8))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	d = Fn15509(m, c+12120, b6, b7, b8, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12168, 4))) = c + 12179
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	Fn15515(m, c+12180, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto k
	}
	an = Fn15069(m, cb, c+12180)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto ad
	}
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12191, 1))))
	if -1 < cs {
		goto ae
	}
	ct = *I(p.Add(a, v(u(c))+v(k[8])))
	cu = *I(p.Add(a, v(u(c))+v(k[9])))
	Fn9018(m, ct, cu&2147483647)
	a = m.M
ae:
	if an != 0 {
		goto af
	}
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < cv {
		goto ag
	}
	cw = *I(p.Add(a, v(u(d))+24))
	cx = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, cw, cx&2147483647)
	a = m.M
ag:
	cy = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < cy {
		goto ah
	}
	cz = *I(p.Add(a, v(u(d))+12))
	cA = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, cz, cA&2147483647)
	a = m.M
ah:
	cB = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cB {
		goto d
	}
	cC = *I(p.Add(a, u(d)))
	cD = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
d:
	Fn15097(m, G, h, l3)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	eC = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, v(u(c))+v(k[6]))) = eC
	eD = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+v(k[1]))) = eD
	aK = c + i(k[4])
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	if Q != 0 {
		goto ai
	}
	aL = 0
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = aL | base.I64_extend_i32_u(Q)
	eE = j(*U(p.Add(a, v(u(h))+4)))
	az = *I(p.Add(a, u(h)))
	if az != 0 {
		goto ak
	}
	aA = 9359917
al:
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 8))) = eE<<32 | base.I64_extend_i32_u(aA)
	dN = Fn16262(m, l0, aZ, c+12120, c+12160, l3, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		af = ag
		goto F
	}
	goto P
Z:
	bJ = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < bK {
		goto am
	}
	bL = *I(p.Add(a, v(u(f))+24))
	bM = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
am:
	bN = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < bN {
		goto an
	}
	bO = *I(p.Add(a, v(u(f))+12))
	bP = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
an:
	bQ = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < bQ {
		goto ao
	}
	bR = *I(p.Add(a, u(f)))
	bS = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto a
ap:
	dF = i(*S(p.Add(a, v(u(c))+v(k[3]))))
	if -1 < dF {
		goto aq
	}
	dG = *I(p.Add(a, v(u(c))+v(k[4])))
	dH = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, dG, dH&2147483647)
	a = m.M
aq:
	dI = i(*S(p.Add(a, v(u(c))+v(k[2]))))
	if -1 < dI {
		goto d
	}
	dJ = *I(p.Add(a, v(u(c))+v(k[1])))
	dK = *I(p.Add(a, v(u(c))+v(k[6])))
	Fn9018(m, dJ, dK&2147483647)
	a = m.M
	goto d
l:
	dB = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12180, 4))) = c + 12120
	aH = c + i(k[8])
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if y == 0 {
		goto ar
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if y == aw {
		P = y
		ay = D
		goto as
	}
	O = aw + -36
at:
	dC = Fn15513(m, O)
	a = m.M
	if y != dC {
		O = O + -36
		goto at
	}
	ax = *I(p.Add(a, u(aH)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	P = dD
	ay = ax
as:
	*I(p.Add(a, v(u(D))+4)) = y
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	Fn9018(m, P, dE-P)
	a = m.M
ar:
	{
		m.ExcTag = u(dB)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto a
au:
	*I(p.Add(a, v(u(c))+v(k[8]))) = c + 12120
	aI = c + i(k[8])
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if x == 0 {
		goto av
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if x == at {
		N = x
		av = C
		goto aw
	}
	L = at + -36
ax:
	dy = Fn15513(m, L)
	a = m.M
	if x != dy {
		L = L + -36
		goto ax
	}
	au = *I(p.Add(a, u(aI)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	N = dz
	av = au
aw:
	*I(p.Add(a, v(u(C))+4)) = x
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	Fn9018(m, N, dA-N)
	a = m.M
av:
	goto d
g:
	Fn15072(m, c+12120, h)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn15093(m, c+12160, e)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto m
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12120, 4)))
	dm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12131, 1))))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12160, 4)))
	do = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12171, 1))))
	if do < 0 {
		goto ay
	}
	ar = c + 12160
az:
	*I(p.Add(a, v(u(c))+68)) = ar
	if dm < 0 {
		goto aA
	}
	as = c + 12120
aB:
	*I(p.Add(a, v(u(c))+64)) = as
	Fn52178(m, 4027, 0, c+64)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto aC
	}
	goto ap
k:
	ci = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < cj {
		goto aD
	}
	ck = *I(p.Add(a, v(u(d))+24))
	cl = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
aD:
	cm = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < cm {
		goto aE
	}
	cn = *I(p.Add(a, v(u(d))+12))
	co = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, cn, co&2147483647)
	a = m.M
aE:
	cp = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cp {
		goto aF
	}
	cq = *I(p.Add(a, u(d)))
	cr = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
aF:
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	goto a
ad:
	ce = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12191, 1))))
	if -1 < cf {
		goto aG
	}
	cg = *I(p.Add(a, v(u(c))+v(k[8])))
	ch = *I(p.Add(a, v(u(c))+v(k[9])))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
aG:
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto k
af:
	cE = 1
	*B(p.Add(a, v(u(c))+v(k[11]))) = b(cE)
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4)))
	*I(p.Add(a, v(u(c))+v(k[12]))) = cF
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < cG {
		goto aH
	}
	cH = *I(p.Add(a, v(u(d))+24))
	cI = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
aH:
	cJ = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < cJ {
		goto aI
	}
	cK = *I(p.Add(a, v(u(d))+12))
	cL = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, cK, cL&2147483647)
	a = m.M
aI:
	cM = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cM {
		goto aJ
	}
	cN = *I(p.Add(a, u(d)))
	cO = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cN, cO&2147483647)
	a = m.M
aJ:
	g = Fn15509(m, c+12120, b5, b4, b3, b2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn15168(m, c+12160, g)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto aK
	}
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < c2 {
		goto aL
	}
	c3 = *I(p.Add(a, v(u(g))+24))
	c4 = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, c3, c4&2147483647)
	a = m.M
aL:
	c5 = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < c5 {
		goto aM
	}
	c6 = *I(p.Add(a, v(u(g))+12))
	c7 = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, c6, c7&2147483647)
	a = m.M
aM:
	c8 = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < c8 {
		goto aN
	}
	c9 = *I(p.Add(a, u(g)))
	da = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, c9, da&2147483647)
	a = m.M
aN:
	if cQ != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+v(k[6]))) = 0
	*J(p.Add(a, v(u(c))+v(k[1]))) = 0
	Fn15062(m, c+12120)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto l
	}
	dc = *I(p.Add(a, v(u(c))+v(k[13])))
	dd = *I(p.Add(a, v(u(c))+v(k[1])))
	z = dd
aO:
	if z == dc {
		goto au
	}
	de = Fn15168(m, c+12160, z)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto l
	}
	if de == 0 {
		z = z + 36
		goto aO
	}
	*I(p.Add(a, v(u(c))+v(k[8]))) = c + 12120
	aJ = c + i(k[8])
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if w == 0 {
		goto aP
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if w == ao {
		K = w
		aq = A
		goto aQ
	}
	H = ao + -36
aR:
	dg = Fn15513(m, H)
	a = m.M
	if w != dg {
		H = H + -36
		goto aR
	}
	ap = *I(p.Add(a, u(aJ)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	K = dh
	aq = ap
aQ:
	*I(p.Add(a, v(u(A))+4)) = w
	di = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	Fn9018(m, K, di-K)
	a = m.M
aP:
	goto g
aK:
	cS = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < cT {
		goto aS
	}
	cU = *I(p.Add(a, v(u(g))+24))
	cV = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
aS:
	cW = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < cW {
		goto aT
	}
	cX = *I(p.Add(a, v(u(g))+12))
	cY = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, cX, cY&2147483647)
	a = m.M
aT:
	cZ = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < cZ {
		goto aU
	}
	c0 = *I(p.Add(a, u(g)))
	c1 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, c0, c1&2147483647)
	a = m.M
aU:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(ey)
		m.ExcPending = 1
	}
	goto a
m:
	du = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12131, 1))))
	if -1 < dv {
		goto aV
	}
	dw = *I(p.Add(a, v(u(c))+v(k[1])))
	dx = *I(p.Add(a, v(u(c))+v(k[6])))
	Fn9018(m, dw, dx&2147483647)
	a = m.M
aV:
	{
		m.ExcTag = u(du)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto a
ay:
	ar = dn
	goto az
aA:
	as = dl
	goto aB
aC:
	dq = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dr = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12171, 1))))
	if -1 < dr {
		goto aW
	}
	ds = *I(p.Add(a, v(u(c))+v(k[4])))
	dt = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, ds, dt&2147483647)
	a = m.M
aW:
	{
		m.ExcTag = u(dq)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto m
ai:
	dM = Fn9478(m, Q)
	a = m.M
	aL = base.I64_extend_i32_u(dM) << 32
	goto aj
ak:
	aA = az
	goto al
j:
	d0 = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12191, 1))))
	if -1 < d1 {
		goto aX
	}
	d2 = *I(p.Add(a, v(u(c))+v(k[8])))
	d3 = *I(p.Add(a, v(u(c))+v(k[9])))
	Fn9018(m, d2, d3&2147483647)
	a = m.M
aX:
	{
		m.ExcTag = u(d0)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	goto a
Q:
	aB = dT
	goto R
S:
	aC = dR
	goto T
U:
	dW = i(m.ExcTag)
	eF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dX = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))))
	if -1 < dX {
		goto aY
	}
	dY = *I(p.Add(a, v(u(c))+72))
	dZ = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, dY, dZ&2147483647)
	a = m.M
aY:
	{
		m.ExcTag = u(dW)
		m.ExcVals[0] = v(eF)
		m.ExcPending = 1
	}
	goto j
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bd, c, U, be, al, am, an, ao, bf, ap, bg, y, bh, bi, bj i
	var bk, bl, bm, bn, aq, bo, ar, bp, bq, g, h, l, as, d, br, at i
	var bs, bt, bu, bv, au, av, bw, bx, by, bz, bA, bB, bC, bD, bE, z i
	var V, A, aw, W, bF, ax, bG, ay, az, bH, q, bI, bJ, bK, bL, bM i
	var aA, aB, n, bN, bO, bP, bQ, bR, bS, bT, bU, aC, aD, o, C, bV i
	var bW, bX, bY, bZ, b0, aE, b1, b2, b3, b4, b5, b6, aF, b7, b8, b9 i
	var ca, cb, cc, cd, e, ce, cf, cg, f, ch, ci, D, r, aG, X, cj i
	var aH, ck, Y, aI, cl, E, cm, F, s, aJ, Z, cn, aK, co, aa, aL i
	var cp, cq, G, cr, aM, cs, aN, ct, H, cu, aO, cv, aP, ab, aQ, t i
	var cw, cx, ac, ad, cy, cz, cA, K, w, aR, ae, cB, aS, cC, af, aT i
	var cD, cE, L, cF, aU, cG, aV, cH, N, cI, aW, cJ, aX, cK, cL, O i
	var cM, cN, P, x, aY, ag, cO, aZ, cP, ah, a0, cQ, cR, cS, cT, cU i
	var cV, cW, a1, a2, a3, cX, cY, cZ, a4, a5, c0, c1, c2, c3, c4, c5 i
	var c6, a6, a7, a8, c7, c8, c9, da, ai, db, dc, dd, Q, de, R, T i
	var df, a9, ba, bb, bc i
	var aj, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du j
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG j
	_, _, _, _, _ = be, cr, cu, cF, cI
	ak = 0
	aj = 0
	bd = m.G0
	c = bd - 12336
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12256, 4))) = ak
	*J(p.Add(a, v(u(c))+v(k[14]))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[15]))), 0, 8))) = aj
	*J(p.Add(a, v(u(c))+v(k[16]))) = aj
	U = ak
q:
	be = Fn12388(m, c+224+U)
	a = m.M
	al = U + 1200
	if al != 12000 {
		U = al
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4)))
	an = 1
	*I(p.Add(a, v(u(l0))+1640)) = an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	*I(p.Add(a, v(u(l0))+v(k[0]))) = an
	bf = 0
	*B(p.Add(a, v(u(c))+223)) = b(bf)
	ap = Fn16234(m, l0, c+224, c+223)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if ap == 0 {
		goto r
	}
	R = base.B2i32(ap != 1)
e:
	*I(p.Add(a, v(u(l0))+1640)) = am
	if ao != 2 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+v(k[0]))) = 2
s:
	T = *I(p.Add(a, v(u(c))+v(k[14])))
	if T == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+v(k[17]))) = T
	df = *I(p.Add(a, v(u(c))+v(k[18])))
	Fn9018(m, T, df-T)
	a = m.M
t:
	m.G0 = c + 12336
	return R
u:
	dd = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12248, 4)))
	if Q == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12252, 4))) = Q
	de = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12256, 4)))
	Fn9018(m, Q, de-Q)
	a = m.M
v:
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
	return 0
w:
	R = ai
	goto e
b:
	dc = i(m.ExcTag)
	dF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = am
	if ao != 2 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
x:
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(dF)
		m.ExcPending = 1
	}
	goto u
r:
	y = *I(p.Add(a, v(u(c))+v(k[19])))
	if y != 0 {
		goto y
	}
	Fn52178(m, 3525, 16, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	Fn16220(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	R = 1
	goto e
y:
	bj = 0
	*B(p.Add(a, v(u(c))+216)) = b(bj)
	*I(p.Add(a, v(u(c))+212)) = 2
	*I(p.Add(a, v(u(c))+208)) = l0
	bk = Fn15792(m, c+208, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto z
	}
	Fn16220(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
A:
	a6 = 0
	a7 = 1
B:
	a8 = 1
	c7 = i(*B(p.Add(a, v(u(c))+216)))
	if c7 != a8 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12272, 4))) = 9969724
	c8 = *I(p.Add(a, v(u(c))+208))
	Fn15035(m, c8+776, c+12272)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto D
	}
C:
	if a7|a6 != 0 {
		R = a8
		goto e
	}
	ai = 0
	Fn16222(m, l0, 134, l2, ai, ai)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	goto w
a:
	c2 = i(m.ExcTag)
	dE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))))
	if c3 != 1 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12304, 4))) = 9969724
	c4 = *I(p.Add(a, v(u(c))+208))
	Fn15035(m, c4+776, c+12304)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto F
	}
E:
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(dE)
		m.ExcPending = 1
	}
	goto b
z:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+196)) = bn
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(c))+204)) = aq
	bo = *I(p.Add(a, v(u(l2))+4))
	if aq != 0 {
		goto G
	}
	ar = c + 196
H:
	*I(p.Add(a, v(u(c))+200)) = ar
	bp = Fn15059(m, l0, c+196)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto I
	}
	g = 0
	h = l2
c:
	if g&1 != 0 {
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if as == 0 {
		goto h
	}
	d = Fn26123(m, l0, as)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+v(k[10])))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bt = Fn9471(m, at+100, bs)
	a = m.M
	if bt != 0 {
		goto J
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bv = Fn9471(m, at+564, bu)
	a = m.M
	if bv == 0 {
		goto K
	}
J:
	au = 0
	av = 1
	bw = Fn15060(m, l0, 4, 9968156, au, au, av, av)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto i
	}
	by = Fn15245(m, l0, 33554432)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto i
	}
	bA = *I(p.Add(a, u(d)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bC = *I(p.Add(a, v(u(l0))+1756))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 52, 4)))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6322, 1))))
	if bE != 0 {
		goto L
	}
	z = 1002
M:
	V = 0
	A = -40
N:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[20]))), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[21]))), 0, 4)))
	if z < W {
		goto j
	}
	if aw+W <= z {
		goto j
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	ax = 2
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+(z-W)<<(uint(ax)%32)+V<<(uint(ax)%32))), 0, 4)))
	az = bG
O:
	*I(p.Add(a, v(u(c))+72)) = az
	*I(p.Add(a, v(u(c))+68)) = bB
	*I(p.Add(a, v(u(c))+64)) = bA
	Fn52178(m, 1045, 0, c+64)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
h:
	q = 0
	bI = i(*B(p.Add(a, v(u(c))+223)))
	bJ = Fn16223(m, l0, bI, q, q, q, 1, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, 0, 17821820, 4)))
	Fn15835(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	a6 = bJ
	a7 = q
	goto B
G:
	ar = bo
	goto H
I:
	Fn16220(m, l0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto A
d:
	switch l1 {
	case 0:
		goto P
	default:
		g = 0
		h = l
		goto c
	case 2:
		goto Q
	case 3:
		goto R
	}
K:
	if l3 == 0 {
		goto d
	}
	aC = l3
S:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	if o == 0 {
		goto d
	}
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, v(u(c))+136)) = dq
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, v(u(c))+128)) = dr
	C = *I(p.Add(a, v(u(l0))+v(k[10])))
	*I(p.Add(a, v(u(c))+152)) = C + 100
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 196, 4)))
	*I(p.Add(a, v(u(c))+156)) = bV
	*I(p.Add(a, v(u(c))+144)) = C + 564
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 820, 4)))
	*I(p.Add(a, v(u(c))+148)) = bW
	ds = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, v(u(c))+56)) = ds
	dt = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, v(u(c))+48)) = dt
	du = *J(p.Add(a, v(u(c))+136))
	*J(p.Add(a, v(u(c))+40)) = du
	dv = *J(p.Add(a, v(u(c))+128))
	*J(p.Add(a, v(u(c))+32)) = dv
	bX = Fn15261(m, c+56, c+48, c+40, c+32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto T
	}
	bZ = *I(p.Add(a, u(o)))
	b0 = *I(p.Add(a, v(u(o))+8))
	aE = *I(p.Add(a, v(u(l0))+v(k[10])))
	*I(p.Add(a, v(u(c))+28)) = aE + 564
	*I(p.Add(a, v(u(c))+24)) = aE + 100
	*I(p.Add(a, v(u(c))+20)) = b0
	*I(p.Add(a, v(u(c))+16)) = bZ
	Fn52178(m, 3530, 0, c+16)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	g = 1
	h = l
	goto c
i:
	if l3 == 0 {
		goto d
	}
	aA = l3
U:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	if n == 0 {
		goto d
	}
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(c))+184)) = dg
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(c))+176)) = dh
	di = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, v(u(c))+168)) = di
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, v(u(c))+160)) = dj
	dk = *J(p.Add(a, v(u(c))+184))
	*J(p.Add(a, v(u(c))+120)) = dk
	dl = *J(p.Add(a, v(u(c))+176))
	*J(p.Add(a, v(u(c))+112)) = dl
	dm = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+104)) = dm
	dn = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, v(u(c))+96)) = dn
	bN = Fn15261(m, c+120, c+112, c+104, c+96)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto V
	}
	bP = *I(p.Add(a, u(n)))
	bQ = *I(p.Add(a, v(u(n))+8))
	bR = *I(p.Add(a, u(d)))
	bS = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(c))+92)) = bS
	*I(p.Add(a, v(u(c))+88)) = bR
	*I(p.Add(a, v(u(c))+84)) = bQ
	*I(p.Add(a, v(u(c))+80)) = bP
	Fn52178(m, 3530, 0, c+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	g = 1
	h = l
	goto c
L:
	z = 1003
	goto M
W:
	az = 433701
	goto O
j:
	ay = A + 4
	if ay != 0 {
		V = aw + V
		A = ay
		goto N
	}
	goto W
V:
	do = *J(p.Add(a, u(n)))
	dp = *J(p.Add(a, v(u(n))+8))
	*J(p.Add(a, v(u(c))+v(k[15]))) = dp
	*J(p.Add(a, v(u(c))+v(k[16]))) = do
	Fn15101(m, c+12248, c+12232)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = aB
	goto U
T:
	dw = *J(p.Add(a, u(o)))
	dx = *J(p.Add(a, v(u(o))+8))
	*J(p.Add(a, v(u(c))+v(k[15]))) = dx
	*J(p.Add(a, v(u(c))+v(k[16]))) = dw
	Fn15101(m, c+12248, c+12232)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aC = aD
	goto S
k:
	a5 = 0
	Fn52178(m, 3526, a5, a5)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	g = 1
	h = l
	goto c
l:
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12327, 1))))
	if -1 < cX {
		goto X
	}
	cY = *I(p.Add(a, v(u(c))+v(k[22])))
	cZ = *I(p.Add(a, v(u(c))+v(k[23])))
	Fn9018(m, cY, cZ&2147483647)
	a = m.M
X:
	a4 = 0
	if a3 == a4 {
		g = a4
		h = l
		goto c
	}
	goto k
m:
	a2 = 0
	if a1 == a2 {
		g = a2
		h = l
		goto c
	}
	goto k
R:
	cV = Fn15100(m, l0, y, d, c+12248)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a1 = cV
	goto m
Q:
	Fn15093(m, c+12316, d)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	aF = Fn15069(m, b6, c+12316)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto f
	}
	if aF != 0 {
		goto Y
	}
	b8 = *I(p.Add(a, u(d)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(c))+4)) = b9
	*I(p.Add(a, u(c))) = b8
	Fn52178(m, 3523, 16, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto f
	}
	a3 = 1
	goto l
P:
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(c))+v(k[15]))) = dz
	*J(p.Add(a, v(u(c))+v(k[16]))) = dy
	b3 = Fn15086(m, l0, y, c+12232, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a1 = b3
	goto m
f:
	cR = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12327, 1))))
	if -1 < cS {
		goto Z
	}
	cT = *I(p.Add(a, v(u(c))+v(k[22])))
	cU = *I(p.Add(a, v(u(c))+v(k[23])))
	Fn9018(m, cT, cU&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto a
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12312, 4))) = 0
	*J(p.Add(a, v(u(c))+v(k[24]))) = 0
	Fn15094(m, aF+20, c+12304)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+v(k[25]))) = 0
	*J(p.Add(a, v(u(c))+v(k[26]))) = 0
	cc = *I(p.Add(a, v(u(c))+v(k[27])))
	cd = *I(p.Add(a, v(u(c))+v(k[24])))
	e = cd
aa:
	if e != cc {
		goto ab
	}
	*I(p.Add(a, v(u(c))+v(k[28]))) = 0
	*J(p.Add(a, v(u(c))+v(k[29]))) = 0
	Fn15062(m, c+12260)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto g
	}
	cf = *I(p.Add(a, v(u(c))+v(k[30])))
	cg = *I(p.Add(a, v(u(c))+v(k[29])))
	f = cg
ac:
	if f != cf {
		goto ad
	}
	ch = Fn15100(m, l0, y, d, c+12292)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+v(k[31]))) = c + 12260
	bb = c + i(k[31])
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if r == 0 {
		goto ae
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if r == aG {
		Y = r
		aI = D
		goto af
	}
	X = aG + -36
ag:
	cj = Fn15513(m, X)
	a = m.M
	if r != cj {
		X = X + -36
		goto ag
	}
	aH = *I(p.Add(a, u(bb)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	Y = ck
	aI = aH
af:
	*I(p.Add(a, v(u(D))+4)) = r
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	Fn9018(m, Y, cl-Y)
	a = m.M
ae:
	E = *I(p.Add(a, v(u(c))+v(k[26])))
	if E == 0 {
		goto ah
	}
	*I(p.Add(a, v(u(c))+v(k[32]))) = E
	cm = *I(p.Add(a, v(u(c))+v(k[25])))
	Fn9018(m, E, cm-E)
	a = m.M
ah:
	*I(p.Add(a, v(u(c))+v(k[31]))) = c + 12304
	bc = c + i(k[31])
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if s == 0 {
		goto ai
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if s == aJ {
		aa = s
		aL = F
		goto aj
	}
	Z = aJ + -40
ak:
	cn = Fn15513(m, Z)
	a = m.M
	if s != cn {
		Z = Z + -40
		goto ak
	}
	aK = *I(p.Add(a, u(bc)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aa = co
	aL = aK
aj:
	*I(p.Add(a, v(u(F))+4)) = s
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	Fn9018(m, aa, cp-aa)
	a = m.M
ai:
	a3 = ch
	goto l
n:
	cN = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12292, 4))) = c + 12304
	a9 = c + i(k[26])
	P = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if x == 0 {
		goto al
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if x == aY {
		ah = x
		a0 = P
		goto am
	}
	ag = aY + -40
an:
	cO = Fn15513(m, ag)
	a = m.M
	if x != cO {
		ag = ag + -40
		goto an
	}
	aZ = *I(p.Add(a, u(a9)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	ah = cP
	a0 = aZ
am:
	*I(p.Add(a, v(u(P))+4)) = x
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	Fn9018(m, ah, cQ-ah)
	a = m.M
al:
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	goto f
ao:
	e = e + 40
	goto aa
o:
	cL = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12292, 4)))
	if O == 0 {
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12296, 4))) = O
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12300, 4)))
	Fn9018(m, O, cM-O)
	a = m.M
ap:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	goto n
ab:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	cF = base.B2i32(L < 0)
	if L < 0 {
		goto aq
	}
	aU = L
ar:
	cG = *I(p.Add(a, v(u(e))+12))
	if L < 0 {
		goto as
	}
	aV = e + 12
at:
	*J(p.Add(a, v(u(c))+v(k[33]))) = base.I64_extend_i32_u(aU)<<32 | base.I64_extend_i32_u(aV)
	cH = *I(p.Add(a, v(u(e))+4))
	N = i(*S(p.Add(a, v(u(e))+11)))
	cI = base.B2i32(N < 0)
	if N < 0 {
		goto au
	}
	aW = N
av:
	cJ = *I(p.Add(a, u(e)))
	if N < 0 {
		goto aw
	}
	aX = e
ax:
	*J(p.Add(a, v(u(c))+v(k[31]))) = base.I64_extend_i32_u(aW)<<32 | base.I64_extend_i32_u(aX)
	Fn15101(m, c+12292, c+12272)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto o
	}
	goto ao
g:
	cA = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12332, 4))) = c + 12260
	ba = c + i(k[34])
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if w == 0 {
		goto ay
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if w == aR {
		af = w
		aT = K
		goto az
	}
	ae = aR + -36
aA:
	cB = Fn15513(m, ae)
	a = m.M
	if w != cB {
		ae = ae + -36
		goto aA
	}
	aS = *I(p.Add(a, u(ba)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	af = cC
	aT = aS
az:
	*I(p.Add(a, v(u(K))+4)) = w
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	Fn9018(m, af, cD-af)
	a = m.M
ay:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	goto o
ad:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	cr = base.B2i32(G < 0)
	if G < 0 {
		goto aB
	}
	aM = G
aC:
	cs = *I(p.Add(a, v(u(f))+12))
	if G < 0 {
		goto aD
	}
	aN = f + 12
aE:
	*J(p.Add(a, v(u(c))+v(k[33]))) = base.I64_extend_i32_u(aM)<<32 | base.I64_extend_i32_u(aN)
	ct = *I(p.Add(a, v(u(f))+4))
	H = i(*S(p.Add(a, v(u(f))+11)))
	cu = base.B2i32(H < 0)
	if H < 0 {
		goto aF
	}
	aO = H
aG:
	cv = *I(p.Add(a, u(f)))
	if H < 0 {
		goto aH
	}
	aP = f
aI:
	*J(p.Add(a, v(u(c))+v(k[31]))) = base.I64_extend_i32_u(aO)<<32 | base.I64_extend_i32_u(aP)
	ab = *I(p.Add(a, v(u(c))+v(k[26])))
	aQ = *I(p.Add(a, v(u(c))+v(k[32])))
	if ab == aQ {
		ad = ab
		goto p
	}
	t = ab
aJ:
	cw = Fn15295(m, t, c+12272)
	a = m.M
	if cw == 0 {
		goto aK
	}
	cx = Fn15295(m, t+8, c+12280)
	a = m.M
	if cx != 0 {
		ad = t
		goto p
	}
aK:
	ac = t + 16
	if ac != aQ {
		t = ac
		goto aJ
	}
	ad = ac
p:
	cy = *I(p.Add(a, v(u(c))+v(k[32])))
	if ad != cy {
		goto aL
	}
	Fn15101(m, c+12292, c+12272)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto g
	}
aL:
	f = f + 36
	goto ac
aB:
	aM = cq
	goto aC
aD:
	aN = cs
	goto aE
aF:
	aO = ct
	goto aG
aH:
	aP = cv
	goto aI
aq:
	aU = cE
	goto ar
as:
	aV = cG
	goto at
au:
	aW = cH
	goto av
aw:
	aX = cJ
	goto ax
F:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b2, c, P, ar, b3, as, b4, b5, b6, b7, b8, b9, at, ca, cb, au i
	var Q, cc, cd, ce, cf, cg, av, ch, ci, cj, ck, cl, cm, cn, co, aw i
	var cp, cq, cr, cs, ct, cu, cv, ax, cw, cx, cy, cz, cA, cB, cC, cD i
	var ay, cE, cF, cG, cH, az, D, cI, cJ, cK, cL, cM, aA, aB, cN, cO i
	var cP, cQ, aC, cR, cS, cT, cU, cV, cW, cX, cY, aD, cZ, c0, c1, c2 i
	var c3, c4, c5, aE, c6, c7, c8, c9, da, db, dc, dd, aF, de, df, aG i
	var aH, dg, aI, R, aJ, aK, S, dh, aL, di, dj, dk, dl, dm, T, aM i
	var aN, dn, r, do, aO, s, aP, aQ, dp, U, dq, dr, ds, V, dt, aR i
	var du, dv, dw, dx, dy, dz, dA, aS, aT, aU, dB, dC, dD, dE, aV, dF i
	var l, f, dG, aW, dH, E, W, X, aX, aY, dI, dJ, dK, dL, t, aZ i
	var dM, a0, dN, dO, dP, dQ, dR, dS, dT, dU, a1, dV, dW, a2, Y, dX i
	var dY, dZ, d0, d1, a3, d2, d3, d4, d5, d6, d7, d8, d9, a4, ea, eb i
	var ec, ed, ee, ef, eg, a5, eh, ei, ej, ek, el, em, en, eo, a6, ep i
	var eq, er, es, a7, F, et, a8, a9, ba, eu, ev, ew, ex, bb, ey, ez i
	var eA, eB, eC, eD, eE, eF, bc, eG, eH, eI, eJ, eK, eL, eM, bd, eN i
	var eO, eP, eQ, eR, eS, eT, eU, be, eV, eW, eX, eY, G, Z, bf, d i
	var H, bg, eZ, e0, e1, e2, e3, e4, e5, bh, bi, bj, e6, w, bk, e7 i
	var aa, bl, bm, ab, e8, bn, e9, fa, fb, fc, fd, ac, bo, bp, fe, x i
	var ff, bq, y, br, bs, fg, ad, fh, fi, fj, ae, fk, bt, fl, fm, fn i
	var fo, fp, fq, fr, bu, bv, bw, fs, ft, fu, fv, bx, fw, n, g, fx i
	var by, fy, J, af, ag, bz, bA, fz, fA, fB, fC, z, bB, fD, bC, fE i
	var fF, fG, fH, fI, bD, bE, bF, fJ, fK, fL, fM, bG, bH, bI, fN, bJ i
	var fO, ah, A, fP, K, fQ, bK, fR, ai, aj, h, bL, bM, fS, fT, bN i
	var bO, fU, bP, fV, fW, fX, fY, fZ, o, ak, f0, L, f1, al, f2, bQ i
	var f3, f4, f5, bR, bS, bT, f6, bU, f7, am, C, f8, N, f9, bV, ga i
	var an, ao, j, bW, bX, gb, gc, bY, bZ, gd, b0, ge, gf, gg, gh, gi i
	var q, ap, gj, O, gk, aq, gl, b1, e i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cm, ct, cB, cW, c3, db, dk, dJ, d7, ee, em, eD, eK, eS, fb, fA
	_, _, _, _ = fQ, f1, f9, gk
	b2 = m.G0
	c = b2 - 3664
	m.G0 = c
	if l5 != 0 {
		goto C
	}
	P = 89
D:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(P)
	ar = 1
	*I(p.Add(a, v(u(c))+40)) = ar
	*I(p.Add(a, v(u(c))+36)) = l0
	*B(p.Add(a, v(u(c))+32)) = b(ar)
	*I(p.Add(a, v(u(c))+28)) = 9969820
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 4)))
	if 80299 < u(b3) {
		goto E
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3151, 1))) = b(P)
	as = 1
	*I(p.Add(a, v(u(c))+60)) = as
	*I(p.Add(a, v(u(c))+56)) = l0
	*B(p.Add(a, v(u(c))+52)) = b(as)
	*I(p.Add(a, v(u(c))+48)) = 9969820
	b4 = Fn28112(m, c+48, l0, l1, 9975096)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		e = -1
		goto b
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	b7 = *I(p.Add(a, u(l3)))
	b8 = Fn15790(m, b6, b7, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto F
	}
	at = 0
	Fn52178(m, 1133, at, at)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 3664
	return e
C:
	P = 78
	goto D
c:
	e = 0
	goto b
i:
	f3 = 17821836
	f4 = *I(p.Add(a, base.MemoryEA(m, 17821836, 20, 4)))
	if f4 == 0 {
		goto G
	}
	f5 = *I(p.Add(a, k[35]))
	Fn15744(m, f3, f5)
	a = m.M
	bR = 0
	*I(p.Add(a, k[35])) = bR
	bS = *I(p.Add(a, k[36]))
	if bS == bR {
		goto l
	}
	bT = bS << 2
	if bT == 0 {
		goto l
	}
	f6 = *I(p.Add(a, k[37]))
	base.MemoryFill(m, f6, i(0), bT)
l:
	*I(p.Add(a, k[38])) = 0
G:
	bU = *I(p.Add(a, u(l3)))
	f7 = *I(p.Add(a, v(u(l3))+8))
	am = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17822328, 4)))
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	N = *I(p.Add(a, v(u(C))+4))
	f9 = base.B2i32(N < am)
	if N < am {
		goto H
	}
	bV = N
I:
	if bV == 0 {
		goto J
	}
	ga = *I(p.Add(a, v(u(C))+8))
	if N < am {
		goto K
	}
	an = C + 8
L:
	ao = C
	j = an
	bW = an
M:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	if bX != 0 {
		goto N
	}
	gb = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 1))))
	if gb == 0 {
		goto m
	}
d:
	q = ao
	ap = j + 36
O:
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	O = *I(p.Add(a, v(u(q))+4))
	gk = base.B2i32(O < 0)
	if O < 0 {
		goto P
	}
	aq = q + 8
Q:
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if O < 0 {
		goto R
	}
	b1 = O
S:
	if u(ap) < u(aq+b1*36) {
		ao = q
		j = ap
		bW = aq
		goto M
	}
J:
	goto c
j:
	fK = 17821836
	fL = *I(p.Add(a, base.MemoryEA(m, 17821836, 20, 4)))
	if fL == 0 {
		goto T
	}
	fM = *I(p.Add(a, k[35]))
	Fn15744(m, fK, fM)
	a = m.M
	bG = 0
	*I(p.Add(a, k[35])) = bG
	bH = *I(p.Add(a, k[36]))
	if bH == bG {
		goto n
	}
	bI = bH << 2
	if bI == 0 {
		goto n
	}
	fN = *I(p.Add(a, k[37]))
	base.MemoryFill(m, fN, i(0), bI)
n:
	*I(p.Add(a, k[38])) = 0
T:
	bJ = *I(p.Add(a, u(l3)))
	fO = *I(p.Add(a, v(u(l3))+8))
	ah = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17822328, 4)))
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	K = *I(p.Add(a, v(u(A))+4))
	fQ = base.B2i32(K < ah)
	if K < ah {
		goto U
	}
	bK = K
V:
	if bK == 0 {
		goto W
	}
	fR = *I(p.Add(a, v(u(A))+8))
	if K < ah {
		goto X
	}
	ai = A + 8
Y:
	aj = A
	h = ai
	bL = ai
Z:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	if bM != 0 {
		goto aa
	}
	fS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	if fS == 0 {
		goto o
	}
e:
	o = aj
	ak = h + 36
ab:
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	L = *I(p.Add(a, v(u(o))+4))
	f1 = base.B2i32(L < 0)
	if L < 0 {
		goto ac
	}
	al = o + 8
ad:
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if L < 0 {
		goto ae
	}
	bQ = L
af:
	if u(ak) < u(al+bQ*36) {
		aj = o
		h = ak
		bL = al
		goto Z
	}
W:
	goto c
ag:
	fG = 17821836
	fH = *I(p.Add(a, base.MemoryEA(m, 17821836, 20, 4)))
	if fH == 0 {
		goto ah
	}
	fI = *I(p.Add(a, k[35]))
	Fn15744(m, fG, fI)
	a = m.M
	bD = 0
	*I(p.Add(a, k[35])) = bD
	bE = *I(p.Add(a, k[36]))
	if bE == bD {
		goto p
	}
	bF = bE << 2
	if bF == 0 {
		goto p
	}
	fJ = *I(p.Add(a, k[37]))
	base.MemoryFill(m, fJ, i(0), bF)
p:
	*I(p.Add(a, k[38])) = 0
ah:
	goto c
k:
	e = -1
	goto b
g:
	g = c + 3152
	fx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(fx)
	by = n + -120
	if 89 < u(by) {
		goto ai
	}
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(by<<2)), 11141184, 4)))
	J = g
	af = fy
	ag = 511
aj:
	if ag == 0 {
		goto ak
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(bz)
	bA = 1
	if bz != 0 {
		J = J + bA
		af = af + bA
		ag = ag + -1
		goto aj
	}
q:
	fB = i(*B(p.Add(a, u(g))))
	if fB == 0 {
		goto al
	}
	fC = Fn9471(m, g, 276951)
	a = m.M
	if fC != 0 {
		goto r
	}
al:
	z = 0
am:
	bB = g + z
	if 511 == z {
		goto an
	}
	fD = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[39]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))) = b(fD)
	bC = z + 1
	if bC != 14 {
		z = bC
		goto am
	}
r:
	*I(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, v(u(c))+16)) = n
	Fn52178(m, 3501, 0, c+16)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto k
f:
	bk = *I(p.Add(a, u(l1)))
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 364, 4)))
	if u(e7) < 4 {
		goto ao
	}
	aa = 1
	bl = 3
	bm = bk
	ab = 12
ap:
	if aa&w == 0 {
		ac = bm
		goto aq
	}
	e8 = *I(p.Add(a, v(u(l1))+48))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(e8+ab)), 0, 4)))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(e9)), 24, 4)))
	fb = m.T0[fa].(func(*base.Module, i, i, i, i) i)(m, bn, c+47, 1, 15078284)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *I(p.Add(a, u(l1)))
	ac = fd
aq:
	bo = 1
	bp = bl + bo
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 364, 4)))
	if u(bp) < u(fe) {
		aa = aa << (uint(bo) % 32)
		bl = bp
		bm = ac
		ab = ab + 4
		goto ap
	}
ao:
	x = Fn16221(m, l1, 3, 0)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bq = x << 9
	y = x<<4&15360 | x&63 | x<<6&196608 | bq&31457280 | x<<2&262144 | bq&201326592
	if G == 0 {
		goto ar
	}
	br = *I(p.Add(a, v(u(l1))+60))
	bs = *I(p.Add(a, v(u(l1))+4))
	if y == 0 {
		goto as
	}
	fg = *I(p.Add(a, v(u(l1))+56))
	ad = Fn14821(m, bs, br, fg)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if ad == 0 {
		goto j
	}
	if ad != 169 {
		n = ad
		goto g
	}
	goto j
at:
	e3 = 17821836
	e4 = *I(p.Add(a, base.MemoryEA(m, 17821836, 20, 4)))
	if e4 == 0 {
		goto au
	}
	e5 = *I(p.Add(a, k[35]))
	Fn15744(m, e3, e5)
	a = m.M
	bh = 0
	*I(p.Add(a, k[35])) = bh
	bi = *I(p.Add(a, k[36]))
	if bi == bh {
		goto s
	}
	bj = bi << 2
	if bj == 0 {
		goto s
	}
	e6 = *I(p.Add(a, k[37]))
	base.MemoryFill(m, e6, i(0), bj)
s:
	*I(p.Add(a, k[38])) = 0
au:
	goto c
E:
	dP = Fn28112(m, c+28, l0, l1, 9975096)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto k
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	dS = *I(p.Add(a, u(l3)))
	dT = Fn15790(m, dR, dS, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		goto av
	}
	a1 = 0
	Fn52178(m, 1133, a1, a1)
	a = m.M
	dV = m.ExcPending
	if dV == 0 {
		e = 1
		goto b
	}
a:
	return 0
F:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	au = cb + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4))) = au
	*I(p.Add(a, v(u(l1))+340)) = au
	Q = *I(p.Add(a, v(u(l1))+4))
	if Q == 0 {
		goto t
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1706, 1))))
	if cc&1 == 0 {
		goto t
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 152, 4)))
	m.T0[ce].(func(*base.Module, i))(m, Q)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
t:
	cg = *I(p.Add(a, v(u(l1))+48))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	ch = *I(p.Add(a, v(u(l3))+8))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 24, 4)))
	cm = m.T0[cl].(func(*base.Module, i, i, i, i) i)(m, av, ch, ci, cj)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, v(u(l1))+48))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 4, 4)))
	cp = Fn9478(m, l2)
	a = m.M
	cq = *I(p.Add(a, k[40]))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 24, 4)))
	ct = m.T0[cs].(func(*base.Module, i, i, i, i) i)(m, aw, l2, cp, cq)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *I(p.Add(a, v(u(l1))+48))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 8, 4)))
	cw = *I(p.Add(a, u(l3)))
	cx = *I(p.Add(a, v(u(l3))+4))
	cy = *I(p.Add(a, k[40]))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 24, 4)))
	cB = m.T0[cA].(func(*base.Module, i, i, i, i) i)(m, ax, cw, cx, cy)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, v(u(l1))+56))
	ay = *I(p.Add(a, v(u(l1))+160))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	Fn16211(m, c+64, cD, ay, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *I(p.Add(a, v(u(l1))+4))
	cH = *I(p.Add(a, v(u(l1))+56))
	az = 0
	D = Fn14721(m, cG, cH, az, c+64, -1, az)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if D == 0 {
		goto aw
	}
	if D == 137 {
		goto ax
	}
	if D != 120 {
		l = D
		goto h
	}
ax:
	if l5 == 0 {
		goto ay
	}
	cJ = *I(p.Add(a, u(l3)))
	cK = *I(p.Add(a, v(u(l3))+8))
	cL = Fn15156(m, l0, 1, cJ, cK, 0, 1141)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	e = cL
	goto b
h:
	f = c + 3152
	dG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(dG)
	aW = l + -120
	if 89 < u(aW) {
		goto az
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(aW<<2)), 11141184, 4)))
	E = f
	W = dH
	X = 511
aA:
	if X == 0 {
		goto aB
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aX)
	aY = 1
	if aX != 0 {
		E = E + aY
		W = W + aY
		X = X + -1
		goto aA
	}
u:
	dK = i(*B(p.Add(a, u(f))))
	if dK == 0 {
		goto aC
	}
	dL = Fn9471(m, f, 276951)
	a = m.M
	if dL != 0 {
		goto v
	}
aC:
	t = 0
aD:
	aZ = f + t
	if 511 == t {
		goto aE
	}
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[39]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))) = b(dM)
	a0 = t + 1
	if a0 != 14 {
		t = a0
		goto aD
	}
v:
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = l
	Fn52178(m, 3501, 0, c)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto k
w:
	aH = *I(p.Add(a, u(l1)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 364, 4)))
	if u(dg) < 4 {
		goto aF
	}
	aI = i(u(l4) >> 9)
	R = 1
	aJ = 3
	aK = aH
	S = 12
aG:
	if R&(i(u(l4)>>4)&960|l4&63|i(u(l4)>>6)&3072|aI&61440|i(u(l4)>>2)&65536|aI&393216) == 0 {
		T = aK
		goto aH
	}
	dh = *I(p.Add(a, v(u(l1))+48))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(dh+S)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 24, 4)))
	dk = m.T0[dj].(func(*base.Module, i, i, i, i) i)(m, aL, c+3151, 1, 15078284)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *I(p.Add(a, u(l1)))
	T = dm
aH:
	aM = 1
	aN = aJ + aM
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 364, 4)))
	if u(aN) < u(dn) {
		R = R << (uint(aM) % 32)
		aJ = aN
		aK = T
		S = S + 4
		goto aG
	}
aF:
	r = Fn16221(m, l1, 3, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aO = r << 9
	s = r<<4&15360 | r&63 | r<<6&196608 | aO&31457280 | r<<2&262144 | aO&201326592
	if aG == 0 {
		goto aI
	}
	aP = *I(p.Add(a, v(u(l1))+60))
	aQ = *I(p.Add(a, v(u(l1))+4))
	if s == 0 {
		goto aJ
	}
	dp = *I(p.Add(a, v(u(l1))+56))
	U = Fn14821(m, aQ, aP, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if U == 0 {
		goto i
	}
	if U != 169 {
		l = U
		goto h
	}
	goto i
aw:
	dd = *I(p.Add(a, u(l1)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 304, 4)))
	if aF == 0 {
		goto aK
	}
	de = *I(p.Add(a, v(u(l1))+60))
	df = *I(p.Add(a, v(u(l1))+56))
	base.MemoryCopy(m, de, df, aF)
aK:
	aG = 1
	goto w
ay:
	aA = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 304, 4)))
	if aB == 0 {
		goto aL
	}
	cN = *I(p.Add(a, v(u(l1))+56))
	cO = *I(p.Add(a, v(u(aA))+128))
	base.MemoryCopy(m, cN, cO, aB)
aL:
	cP = 0
	cQ = *I(p.Add(a, v(u(l1))+48))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	cR = *I(p.Add(a, v(u(l3))+8))
	cS = *I(p.Add(a, v(u(l3))+12))
	cT = *I(p.Add(a, k[40]))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 24, 4)))
	cW = m.T0[cV].(func(*base.Module, i, i, i, i) i)(m, aC, cR, cS, cT)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *I(p.Add(a, v(u(l1))+48))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 4, 4)))
	cZ = Fn9478(m, l2)
	a = m.M
	c0 = *I(p.Add(a, k[40]))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 24, 4)))
	c3 = m.T0[c2].(func(*base.Module, i, i, i, i) i)(m, aD, l2, cZ, c0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *I(p.Add(a, v(u(l1))+48))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 8, 4)))
	c6 = *I(p.Add(a, u(l3)))
	c7 = *I(p.Add(a, v(u(l3))+4))
	c8 = *I(p.Add(a, k[40]))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 24, 4)))
	db = m.T0[da].(func(*base.Module, i, i, i, i) i)(m, aE, c6, c7, c8)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aG = cP
	goto w
aJ:
	aV = Fn14822(m, aQ, aP)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if aV == 0 {
		goto i
	}
	l = aV
	goto h
aI:
	if s == 0 {
		goto at
	}
	dr = *I(p.Add(a, v(u(l1))+4))
	ds = *I(p.Add(a, v(u(l1))+56))
	V = Fn14820(m, dr, ds)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if V == 0 {
		goto aM
	}
	aR = *I(p.Add(a, v(u(l1))+4))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 116, 4)))
	dw = m.T0[dv].(func(*base.Module, i, i) i)(m, aR, V)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		l = V
		goto h
	}
aM:
	dy = 17821836
	dz = *I(p.Add(a, base.MemoryEA(m, 17821836, 20, 4)))
	if dz == 0 {
		goto aN
	}
	dA = *I(p.Add(a, k[35]))
	Fn15744(m, dy, dA)
	a = m.M
	aS = 0
	*I(p.Add(a, k[35])) = aS
	aT = *I(p.Add(a, k[36]))
	if aT == aS {
		goto x
	}
	aU = aT << 2
	if aU == 0 {
		goto x
	}
	dB = *I(p.Add(a, k[37]))
	base.MemoryFill(m, dB, i(0), aU)
x:
	*I(p.Add(a, k[38])) = 0
aN:
	dC = *I(p.Add(a, u(l3)))
	dD = *I(p.Add(a, v(u(l3))+8))
	Fn15870(m, dC, dD, l2, s)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto c
az:
	dJ = Fn9475(m, l, f, 512)
	a = m.M
	goto u
aB:
	dI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(dI)
	goto u
aE:
	dN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))) = b(dN)
	goto v
av:
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a2 = dW + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4))) = a2
	*I(p.Add(a, v(u(l1))+340)) = a2
	Y = *I(p.Add(a, v(u(l1))+4))
	if Y == 0 {
		goto y
	}
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1706, 1))))
	if dX&1 == 0 {
		goto y
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 152, 4)))
	m.T0[dZ].(func(*base.Module, i))(m, Y)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
y:
	d1 = *I(p.Add(a, v(u(l1))+48))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 4)))
	d2 = *I(p.Add(a, v(u(l3))+8))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 24, 4)))
	d7 = m.T0[d6].(func(*base.Module, i, i, i, i) i)(m, a3, d2, d3, d4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *I(p.Add(a, v(u(l1))+48))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 4, 4)))
	ea = Fn9478(m, l2)
	a = m.M
	eb = *I(p.Add(a, k[40]))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 24, 4)))
	ee = m.T0[ed].(func(*base.Module, i, i, i, i) i)(m, a4, l2, ea, eb)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *I(p.Add(a, v(u(l1))+48))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 8, 4)))
	eh = *I(p.Add(a, u(l3)))
	ei = *I(p.Add(a, v(u(l3))+4))
	ej = *I(p.Add(a, k[40]))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 24, 4)))
	em = m.T0[el].(func(*base.Module, i, i, i, i) i)(m, a5, eh, ei, ej)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *I(p.Add(a, v(u(l1))+56))
	a6 = *I(p.Add(a, v(u(l1))+160))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	Fn16211(m, c+64, eo, a6, ep)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *I(p.Add(a, v(u(l1))+4))
	es = *I(p.Add(a, v(u(l1))+56))
	a7 = 0
	F = Fn14721(m, er, es, a7, c+64, -1, a7)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if F == 0 {
		goto aO
	}
	if F == 137 {
		goto aP
	}
	if F != 120 {
		n = F
		goto g
	}
aP:
	a8 = 0
	if l5 != 0 {
		G = a8
		Z = a8
		goto z
	}
	a9 = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 304, 4)))
	if ba == 0 {
		goto aQ
	}
	eu = *I(p.Add(a, v(u(l1))+56))
	ev = *I(p.Add(a, v(u(a9))+128))
	base.MemoryCopy(m, eu, ev, ba)
aQ:
	ew = 0
	ex = *I(p.Add(a, v(u(l1))+48))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 0, 4)))
	ey = *I(p.Add(a, v(u(l3))+8))
	ez = *I(p.Add(a, v(u(l3))+12))
	eA = *I(p.Add(a, k[40]))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(eB)), 24, 4)))
	eD = m.T0[eC].(func(*base.Module, i, i, i, i) i)(m, bb, ey, ez, eA)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *I(p.Add(a, v(u(l1))+48))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 4, 4)))
	eG = Fn9478(m, l2)
	a = m.M
	eH = *I(p.Add(a, k[40]))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(eI)), 24, 4)))
	eK = m.T0[eJ].(func(*base.Module, i, i, i, i) i)(m, bc, l2, eG, eH)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *I(p.Add(a, v(u(l1))+48))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(eM)), 8, 4)))
	eN = *I(p.Add(a, u(l3)))
	eO = *I(p.Add(a, v(u(l3))+4))
	eP = *I(p.Add(a, k[40]))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 24, 4)))
	eS = m.T0[eR].(func(*base.Module, i, i, i, i) i)(m, bd, eN, eO, eP)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	G = 0
	Z = ew
z:
	bf = i(u(l4) >> 9)
	d = i(u(l4)>>4)&960 | l4&63 | i(u(l4)>>6)&3072 | bf&61440 | i(u(l4)>>2)&65536 | bf&393216
	H = G & d
	if l5 == 0 {
		goto aR
	}
	if l6 == 0 {
		goto aS
	}
	if Z == 0 {
		goto A
	}
	w = d
	goto f
aO:
	eU = *I(p.Add(a, u(l1)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(eU)), 304, 4)))
	if be == 0 {
		goto aT
	}
	eV = *I(p.Add(a, v(u(l1))+60))
	eW = *I(p.Add(a, v(u(l1))+56))
	base.MemoryCopy(m, eV, eW, be)
aT:
	eX = Fn16221(m, l1, 3, 0)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	G = eX
	Z = 1
	goto z
aR:
	if d == 0 {
		w = d
		goto f
	}
	if d != H {
		w = d
		goto f
	}
	goto c
A:
	bg = 1
	eZ = *I(p.Add(a, u(l3)))
	e0 = *I(p.Add(a, v(u(l3))+8))
	e1 = Fn15156(m, l0, bg, eZ, e0, 0, 1141)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 != 0 {
		e = bg
		goto b
	}
	if H != 0 {
		w = H
		goto f
	}
	e = 0
	goto b
aS:
	if d == H {
		w = d
		goto f
	}
	goto A
as:
	bx = Fn14822(m, bs, br)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if bx == 0 {
		goto j
	}
	n = bx
	goto g
ar:
	if y == 0 {
		goto ag
	}
	fi = *I(p.Add(a, v(u(l1))+4))
	fj = *I(p.Add(a, v(u(l1))+56))
	ae = Fn14820(m, fi, fj)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if ae == 0 {
		goto aU
	}
	bt = *I(p.Add(a, v(u(l1))+4))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 116, 4)))
	fn = m.T0[fm].(func(*base.Module, i, i) i)(m, bt, ae)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn == 0 {
		n = ae
		goto g
	}
aU:
	fp = 17821836
	fq = *I(p.Add(a, base.MemoryEA(m, 17821836, 20, 4)))
	if fq == 0 {
		goto aV
	}
	fr = *I(p.Add(a, k[35]))
	Fn15744(m, fp, fr)
	a = m.M
	bu = 0
	*I(p.Add(a, k[35])) = bu
	bv = *I(p.Add(a, k[36]))
	if bv == bu {
		goto B
	}
	bw = bv << 2
	if bw == 0 {
		goto B
	}
	fs = *I(p.Add(a, k[37]))
	base.MemoryFill(m, fs, i(0), bw)
B:
	*I(p.Add(a, k[38])) = 0
aV:
	ft = *I(p.Add(a, u(l3)))
	fu = *I(p.Add(a, v(u(l3))+8))
	Fn15870(m, ft, fu, l2, y)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto c
ai:
	fA = Fn9475(m, n, g, 512)
	a = m.M
	goto q
ak:
	fz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(fz)
	goto q
an:
	fE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))) = b(fE)
	goto r
U:
	bK = fP
	goto V
X:
	ai = fR
	goto Y
o:
	bN = *I(p.Add(a, u(h)))
	if bN != 0 {
		goto aW
	}
	bO = 9359917
aX:
	fU = Fn9471(m, fO, bO)
	a = m.M
	if fU != 0 {
		goto e
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if bP != 0 {
		goto aY
	}
	fV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if fV != 0 {
		goto e
	}
aZ:
	if y == 0 {
		goto a0
	}
	*I(p.Add(a, v(u(h))+24)) = y
	goto e
aa:
	fT = Fn9471(m, bJ, bM)
	a = m.M
	if fT != 0 {
		goto e
	}
	goto o
aW:
	bO = bN
	goto aX
aY:
	fW = Fn9471(m, l2, bP)
	a = m.M
	if fW != 0 {
		goto e
	}
	goto aZ
a0:
	fX = base.I32_div_s(h-bL, i(36))
	fY = Fn15869(m, aj, fX)
	a = m.M
	fZ = *I(p.Add(a, k[41]))
	o = fZ
	ak = fY
	goto ab
ac:
	al = f0
	goto ad
ae:
	bQ = f2
	goto af
H:
	bV = f8
	goto I
K:
	an = ga
	goto L
m:
	bY = *I(p.Add(a, u(j)))
	if bY != 0 {
		goto a1
	}
	bZ = 9359917
a2:
	gd = Fn9471(m, f7, bZ)
	a = m.M
	if gd != 0 {
		goto d
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	if b0 != 0 {
		goto a3
	}
	ge = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if ge != 0 {
		goto d
	}
a4:
	if s == 0 {
		goto a5
	}
	*I(p.Add(a, v(u(j))+24)) = s
	goto d
N:
	gc = Fn9471(m, bU, bX)
	a = m.M
	if gc != 0 {
		goto d
	}
	goto m
a1:
	bZ = bY
	goto a2
a3:
	gf = Fn9471(m, l2, b0)
	a = m.M
	if gf != 0 {
		goto d
	}
	goto a4
a5:
	gg = base.I32_div_s(j-bW, i(36))
	gh = Fn15869(m, ao, gg)
	a = m.M
	gi = *I(p.Add(a, k[41]))
	q = gi
	ap = gh
	goto O
P:
	aq = gj
	goto Q
R:
	b1 = gl
	goto S
}
func Fn16690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, bq, c, br, bs, bt, am, bu, bv, bw, bx, an, by, bz, bA, bB i
	var ao, bC, bD, bE, bF, bG, ap, bH, aq, d, bI, bJ, bK, bL, bM, r i
	var bN, ar, bO, bP, S, bQ, T, U, as, bR, bS, bT, bU, bV, bW, at i
	var bX, bY, bZ, au, b0, b1, b2, b3, b4, av, aw, V, ax, b5, ay, b6 i
	var az, b7, b8, aA, aB, F, b9, ca, aC, cb, G, cc, cd, ce, cf, aD i
	var cg, ch, ci, cj, aE, ck, aF, aG, aH, W, cl, aI, cm, cn, co, cp i
	var K, cq, cr, z, aJ, cs, ct, cu, cv, aK, cw, X, Y, aL, cx, cy i
	var aM, cz, aN, cA, cB, cC, A, aO, cD, Z, C, s, cE, cF, aa, cG i
	var cH, cI, cJ, cK, cL, aP, cM, cN, cO, cP, aQ, cQ, aR, cR, cS, aS i
	var cT, cU, aT, ab, ac, aU, cV, cW, aV, cX, cY, aW, aX, ad, ae, cZ i
	var aY, c0, c1, c2, c3, aZ, g, c4, a0, c5, c6, L, a1, c7, c8, c9 i
	var f, da, db, dc, dd, de, df, dg, N, dh, di, dj, dk, a2, dl, a3 i
	var a4, af, dm, a5, a6, a7, ag, a8, a9, ba, dn, do, bb, l, ah, n i
	var o, ai, dp, O, P, Q, R, t, w, x, aj, D, dq, dr, ak, ds i
	var bc, dt, du, dv, y, dw, dx, dy, dz, dA, dB, dC, bd, dD, dE, dF i
	var e i
	var al, q, dG, dH, be, bf, bg, bh, bi, dI, bj, bk, bl, bm, bn, bo j
	var bp j
	_, _, _, _ = bV, co, dB, dE
	E = 0
	bq = m.G0
	c = bq - 160
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(E)
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if br != 0 {
		e = E
		goto b
	}
	bs = *I(p.Add(a, v(u(l0))+12))
	if bs != 0 {
		e = E
		goto b
	}
	bt = *I(p.Add(a, v(u(l0))+20))
	if bt != 0 {
		e = E
		goto b
	}
	am = *I(p.Add(a, v(u(l0))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 784, 4)))
	bw = m.T0[bv].(func(*base.Module, i, i) i)(m, am, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		e = 1
		goto b
	}
	an = *I(p.Add(a, v(u(l0))+4))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 732, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, an)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto q
	}
	ao = *I(p.Add(a, v(u(l0))+4))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 732, 4)))
	bE = m.T0[bD].(func(*base.Module, i) i)(m, ao)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 1 {
		goto r
	}
q:
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = al
	bG = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 2))) = h(bG)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = al
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = ap
	bH = *I(p.Add(a, v(u(l0))+4))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 192, 4)))
	d = Fn9898(m, 104, ap, 9685386)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if d != 0 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	e = 1
b:
	m.G0 = c + 160
	return e
a:
	return 0
d:
	e = 0
	goto b
r:
	aZ = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = aZ
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = g
	*I(p.Add(a, v(u(c))+152)) = c + 148
	bh = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+93)), 0, 8))) = bh
	*I(p.Add(a, v(u(c))+64)) = g
	*B(p.Add(a, v(u(c))+48)) = b(g)
	*I(p.Add(a, v(u(c))+44)) = g
	*I(p.Add(a, v(u(c))+20)) = g
	*B(p.Add(a, v(u(c))+116)) = b(g)
	*B(p.Add(a, v(u(c))+112)) = b(g)
	*B(p.Add(a, v(u(c))+108)) = b(g)
	*I(p.Add(a, v(u(c))+104)) = g
	*I(p.Add(a, v(u(c))+76)) = g
	*B(p.Add(a, v(u(c))+72)) = b(g)
	*I(p.Add(a, v(u(c))+60)) = c + 56
	*I(p.Add(a, v(u(c))+56)) = aZ
	*J(p.Add(a, v(u(c))+88)) = bh
	*B(p.Add(a, v(u(c))+140)) = b(g)
	*I(p.Add(a, v(u(c))+136)) = g
	bi = *J(p.Add(a, base.MemoryEA(m, 0, 10009584, 8)))
	*J(p.Add(a, v(u(c))+128)) = bi
	*J(p.Add(a, v(u(c))+120)) = bi
	c4 = *I(p.Add(a, v(u(l0))+24))
	if c4 != 0 {
		e = g
		goto b
	}
	a0 = 1
	c5 = Fn16693(m, c+148, c+8)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		e = a0
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+4))
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 198, 1))) = b(a1)
	c7 = 257
	*H(p.Add(a, v(u(L))+105)) = h(c7)
	c8 = *I(p.Add(a, u(L)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 676, 4)))
	f = m.T0[c9].(func(*base.Module, i, i) i)(m, L, a1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 188, 4)))
	dI = m.T0[dc].(func(*base.Module, i) j)(m, f)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dI != 0 {
		goto h
	}
	de = Fn13317(m, f)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		e = a0
		goto b
	}
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	if dg != 1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 1
	goto d
s:
	bJ = m.G1
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+380)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 8))) = q
	bM = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(d+84)), 0, 2))) = h(bM)
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 86, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(d+89)), 0, 4))) = r
	*J(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+72)) = b(r)
	*I(p.Add(a, v(u(d))+68)) = r
	bN = 1
	*B(p.Add(a, v(u(d))+64)) = b(bN)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = r
	*I(p.Add(a, u(d))) = bL
	*I(p.Add(a, v(u(l0))+20)) = d
	ar = *I(p.Add(a, v(u(l0))+4))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 668, 4)))
	S = m.T0[bP].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if S == 0 {
		goto i
	}
	T = 0
	U = r
t:
	as = *I(p.Add(a, v(u(l0))+4))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 676, 4)))
	bT = m.T0[bS].(func(*base.Module, i, i) i)(m, as, T)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = bT
	bV = Fn12335(m, c+8, c+148)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(c))+148))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 188, 4)))
	dG = m.T0[bY].(func(*base.Module, i) j)(m, at)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if dG != 0 {
		V = U
		goto j
	}
	au = *I(p.Add(a, v(u(c))+148))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 244, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, au)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 72, 4)))
	aw = base.B2i32(av == 3)
	if av == 3 {
		e = aw
		goto b
	}
	if b2 == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 1
	e = aw
	goto b
v:
	b5 = *I(p.Add(a, v(u(l0))+20))
	ay = 0
	Fn26736(m, aq, b5, c+8, ay, ay)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+20))
	b7 = *I(p.Add(a, v(u(l0))+4))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 169, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 82, 1))) = b(b8)
	aA = *I(p.Add(a, v(u(c))+12))
	aB = *I(p.Add(a, v(u(c))+16))
	if aA == aB {
		aF = az
		goto w
	}
	F = aA
x:
	b9 = *I(p.Add(a, v(u(c))+8))
	ca = *I(p.Add(a, v(u(c))+28))
	aC = 2
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(b9+ca<<(uint(aC)%32)+i(u(F)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(cb+F&255<<(uint(aC)%32))), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 116, 4)))
	ce = m.T0[cd].(func(*base.Module, i) i)(m, G)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 1 {
		goto k
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 156, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 168, 4)))
	ci = m.T0[ch].(func(*base.Module, i) i)(m, aD)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 16 {
		goto k
	}
	*I(p.Add(a, v(u(G))+84)) = 4
k:
	aE = F + 1
	if aB != aE {
		F = aE
		goto x
	}
	ck = *I(p.Add(a, v(u(l0))+20))
	aF = ck
w:
	aG = 1
	aH = 0
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 552, 8)))
	W = Fn27307(m, l1, aF, c+8, aH, aG, aH, dH, -1, 9359917)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = W
	if W == 0 {
		e = aG
		goto b
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 260, 4)))
	co = m.T0[cn].(func(*base.Module, i, i) i)(m, aI, 23)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+12))
	cq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 1696, 1))) = b(cq)
	cr = *I(p.Add(a, v(u(K))+184))
	if cr == 0 {
		X = K
		goto y
	}
	z = *I(p.Add(a, v(u(K))+4))
	aJ = 0
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 468, 4)))
	cu = m.T0[ct].(func(*base.Module, i, i, i) i)(m, z, aJ, aJ)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 288, 4))) = 1
z:
	aK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 260, 4))) = aK
	*B(p.Add(a, v(u(z))+177)) = b(aK)
	cw = *I(p.Add(a, v(u(l0))+12))
	X = cw
y:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 320, 4)))
	if aL != 0 {
		goto A
	}
	cx = 0
	cy = *I(p.Add(a, base.MemoryEA(m, 0, 17706020, 4)))
	if cy != 0 {
		aN = cx
		goto l
	}
m:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 400, 4)))
	if cC != 0 {
		e = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	A = l0 + 28
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 4)))
	cD = *I(p.Add(a, v(u(Y))+364))
	Z = aO + cD<<2
	C = aO
n:
	if u(C) < u(Z) {
		goto B
	}
	ad = A
	ae = 9221
o:
	cZ = *I(p.Add(a, v(u(l1))+12))
	aY = Fn9898(m, 1472, cZ, 9685386)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if aY != 0 {
		goto C
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
	e = 1
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 2
	goto d
D:
	if S != V {
		goto v
	}
	goto i
j:
	ax = T + 1
	if S != ax {
		T = ax
		U = V
		goto t
	}
	goto D
u:
	V = U + 1
	goto j
l:
	cA = 0
	cB = *I(p.Add(a, k[42]))
	if aN != cB {
		e = cA
		goto b
	}
	goto m
A:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 24, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, 0, 17706020, 4)))
	if aM == cz {
		goto m
	}
	aN = aM
	goto l
E:
	aQ = *I(p.Add(a, v(u(l0))+12))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 364, 4)))
	if aR != 1 {
		goto F
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 48, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	ad = cS
	ae = 9222
	goto o
B:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 168, 4)))
	aa = m.T0[cF].(func(*base.Module, i) i)(m, s)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *I(p.Add(a, u(s)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 108, 4)))
	cJ = m.T0[cI].(func(*base.Module, i) i)(m, s)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = cJ + cL
	if 15 < u(aa) {
		goto G
	}
	if i(1)<<(uint(aa)%32)&32816 != 0 {
		goto H
	}
G:
	aP = C + 4
	cM = *I(p.Add(a, u(s)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 152, 4)))
	cO = m.T0[cN].(func(*base.Module, i) i)(m, s)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if u(aa+-255) < 4294967294 {
		C = aP
		goto n
	}
	if cO != 0 {
		C = aP
		goto n
	}
H:
	goto E
F:
	aS = Fn13858(m, l1+4, aR<<2)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
	*I(p.Add(a, v(u(l0))+16)) = aS
	cU = *I(p.Add(a, v(u(l0))+12))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 48, 4)))
	if u(Z) <= u(aT) {
		goto I
	}
	ab = aS
	ac = aT
J:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 108, 4)))
	aV = m.T0[cW].(func(*base.Module, i) i)(m, aU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aV
	cY = *I(p.Add(a, u(A)))
	*I(p.Add(a, u(A))) = aV + cY
	aW = 4
	aX = ac + aW
	if u(aX) < u(Z) {
		ab = ab + aW
		ac = aX
		goto J
	}
I:
	ad = l0
	ae = 9223
	goto o
C:
	c1 = *I(p.Add(a, v(u(l0))+28))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1360, 8)))
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1368, 8)))
	if v(be) < v(bf) {
		goto K
	}
	bg = bf
L:
	c2 = Fn28402(m, aY, ae, ad, c1, bg)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = c2
	goto d
K:
	bg = be
	goto L
h:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))))
	dh = *I(p.Add(a, u(f)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 84, 4)))
	dj = m.T0[di].(func(*base.Module, i) i)(m, f)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	switch dj {
	case 0, 1:
		goto M
	case 2:
		af = 8
		goto e
	default:
	case 4:
		goto N
	}
	a5 = *I(p.Add(a, v(u(f))+80))
	if N != 246 {
		bb = a5
		l = N
		goto p
	}
	a6 = a5
O:
	*I(p.Add(a, v(u(c))+136)) = a6
	a7 = 246
	*I(p.Add(a, v(u(c))+36)) = a7
	*I(p.Add(a, v(u(c))+12)) = 9359917
	ag = 0
	*I(p.Add(a, v(u(c))+76)) = ag
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*I(p.Add(a, v(u(c))+52)) = ag
	*B(p.Add(a, v(u(c))+48)) = b(ag)
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 1))))
	a9 = 30
	if u(a8) < u(a9) {
		goto P
	}
	ba = a9
Q:
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 107, 1))))
	do = i(*B(p.Add(a, v(u(f))+105)))
	O = ba
	P = dn
	Q = a7
	R = do
f:
	*I(p.Add(a, v(u(c))+40)) = O & 255
	t = P
	w = Q
	x = R
c:
	aj = 0
	*I(p.Add(a, v(u(c))+104)) = aj
	D = 1
	*B(p.Add(a, v(u(c))+100)) = b(D)
	bj = 0
	*J(p.Add(a, v(u(c))+92)) = bj
	*B(p.Add(a, v(u(c))+89)) = b(aj)
	dq = t & D
	*B(p.Add(a, v(u(c))+90)) = b(dq)
	dr = x & D
	*B(p.Add(a, v(u(c))+88)) = b(dr)
	ak = Fn27327(m, l1, c+148, D, bj, aj)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = ak
	if ak == 0 {
		e = D
		goto b
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 304, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 356, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = dt - du
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	y = Fn9898(m, 1472, dv, 9685386)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if w&254 != 4 {
		goto R
	}
	if y == 0 {
		goto g
	}
	dx = *I(p.Add(a, v(u(l0))+12))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 48, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 0, 4)))
	dA = *I(p.Add(a, v(u(l0))+28))
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1360, 8)))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1368, 8)))
	if v(bk) < v(bl) {
		goto S
	}
	bm = bl
T:
	dB = Fn28402(m, y, 9222, dz, dA, bm)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(l0))+24)) = y
	e = base.B2i32(y == 0)
	goto b
p:
	*I(p.Add(a, v(u(c))+136)) = bb
	*I(p.Add(a, v(u(c))+12)) = 9359917
	ah = 0
	*I(p.Add(a, v(u(c))+76)) = ah
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*I(p.Add(a, v(u(c))+52)) = ah
	*B(p.Add(a, v(u(c))+48)) = b(ah)
	*I(p.Add(a, v(u(c))+36)) = l
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 107, 1))))
	o = i(*B(p.Add(a, v(u(f))+105)))
	ai = i(*B(p.Add(a, v(u(f))+104)))
	if 15 < l {
		goto U
	}
	switch l + -4 {
	case 0, 1:
		O = ai
		P = n
		Q = l
		R = o
		goto f
	case 2, 3, 4, 5:
		t = n
		w = l
		x = o
		goto c
	case 6:
		goto V
	default:
	}
	if l != 0 {
		t = n
		w = l
		x = o
		goto c
	}
	O = ai
	P = n
	Q = l
	R = o
	goto f
e:
	dm = *I(p.Add(a, v(u(f))+80))
	bb = dm
	l = af
	goto p
M:
	a3 = 4
	if N == a3 {
		goto W
	}
	a4 = 5
X:
	af = a4
	goto e
N:
	a2 = 8
	if N == a2 {
		af = a2
		goto e
	}
	dl = *I(p.Add(a, v(u(f))+80))
	a6 = dl
	goto O
W:
	a4 = a3
	goto X
P:
	ba = a8
	goto Q
V:
	*I(p.Add(a, v(u(c))+36)) = 14
	t = n
	w = 10
	x = o
	goto c
U:
	if l == 246 {
		O = ai
		P = n
		Q = l
		R = o
		goto f
	}
	if l != 16 {
		t = n
		w = l
		x = o
		goto c
	}
	dp = 1
	*B(p.Add(a, v(u(c))+91)) = b(dp)
	t = n
	w = 16
	x = o
	goto c
R:
	if y == 0 {
		goto g
	}
	bd = l0 + 28
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1360, 8)))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1368, 8)))
	if v(bn) < v(bo) {
		goto Y
	}
	bp = bo
Z:
	dE = Fn28402(m, y, 9221, bd, dD, bp)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto g
S:
	bm = bk
	goto T
Y:
	bp = bn
	goto Z
}
func Fn17332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ax, c, t, ay, az, aA, K, aB, k, h, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, L, o, aL, aM, N, aN, aO, aP, aQ, q, O, r, aR i
	var aS, w, P, aT, aU, aV, Q, aW, aX, aY, aZ, a0, a1, a2, R, S i
	var x, T, U, a3, y, V, W, X, Y, Z, aa, ab, ac, ad, a4, a5 i
	var a6, a7, g, ae, e, a8, a9, af, ag, ba, bb, bc, bd, be, bf, bg i
	var ah, bh, bi, bj, bk, bl, bm, bn, bo, bp, ai, bq, br, bs, bt, bu i
	var bv, bw, bx, by, bz, bA, bB, z, bC, bD, bE, bF, aj, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, l, bR, bS, bT, bU, bV, bW, ak i
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, al, b9, ca, cb i
	var am, cc, cd, ce, cf, an, cg, ch, ci, A, cj, ao, ck, cl, cm, C i
	var cn, co, cp, cq, ap, cr, cs, ct, cu, aq, cv, cw, cx, cy, ar, as i
	var cz, cA, cB, cC, E, cD, cE, cF, F, cG, cH, cI, cJ, s, at, cK i
	var cL, cM, cN, cO, cP, G, cQ, cR, cS, f i
	var au, H, av, aw, n, cT, cU j
	var cV d
	_, _, _, _ = aP, a6, cz, cM
	ax = m.G0
	c = ax - 96
	m.G0 = c
	t = Fn17286(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = t
	if t != 245 {
		k = t
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 100, 4)))
	K = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+92)) = K
	k = K
t:
	h = 0
	*I(p.Add(a, v(u(c))+88)) = h
	switch k {
	case 0:
		goto u
	case 1, 2, 3, 8, 9, 13:
		goto v
	case 4, 5:
		goto w
	case 6:
		f = h
		goto b
	case 7, 10, 11, 12:
		goto x
	case 14:
		goto y
	case 15:
		goto i
	case 16:
		goto j
	default:
	}
	switch k + -246 {
	case 0:
		goto z
	case 1, 2, 7, 8:
		goto i
	case 3, 4, 5, 6:
		goto j
	case 9:
		goto A
	default:
	}
y:
	ao = 0
	Fn52178(m, 3147, ao, ao)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
d:
	f = 1
b:
	m.G0 = c + 96
	return f
c:
	return 0
f:
	cM = Fn28887(m, l4, c+32)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	cO = i(*B(p.Add(a, v(u(c))+56)))
	if cO != 1 {
		f = h
		goto b
	}
	cP = i(*B(p.Add(a, v(u(c))+36)))
	if cP&1 != 0 {
		f = h
		goto b
	}
	G = *I(p.Add(a, v(u(c))+32))
	if G == 0 {
		f = h
		goto b
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 4, 4)))
	m.T0[cR].(func(*base.Module, i))(m, G)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	f = h
	goto b
k:
	cL = 1
	*B(p.Add(a, v(u(c))+36)) = b(cL)
	goto f
g:
	at = 0
	*I(p.Add(a, v(u(c))+88)) = at
	cK = 1
	*B(p.Add(a, v(u(c))+56)) = b(cK)
	*B(p.Add(a, v(u(c))+36)) = b(at)
	*I(p.Add(a, v(u(c))+32)) = s
	if s != 0 {
		goto f
	}
	goto k
B:
	cJ = *I(p.Add(a, v(u(c))+88))
	s = cJ
	goto g
l:
	as = 1
	*B(p.Add(a, v(u(c))+56)) = b(as)
	*B(p.Add(a, v(u(c))+36)) = b(as)
	*I(p.Add(a, v(u(c))+32)) = ar
	cz = Fn28887(m, l4, c+32)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	cB = i(*B(p.Add(a, v(u(c))+56)))
	if cB != 1 {
		goto h
	}
	cC = i(*B(p.Add(a, v(u(c))+36)))
	if cC&1 != 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(c))+32))
	if E == 0 {
		goto h
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	m.T0[cE].(func(*base.Module, i))(m, E)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
h:
	F = *I(p.Add(a, v(u(c))+88))
	if F == 0 {
		f = h
		goto b
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 4, 4)))
	m.T0[cH].(func(*base.Module, i))(m, F)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	f = h
	goto b
m:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 64, 4)))
	ar = cy
	goto l
e:
	if l5 == 0 {
		goto B
	}
	goto m
C:
	*I(p.Add(a, v(u(c))+88)) = al
	cq = *I(p.Add(a, v(u(c))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 4, 4)))
	if ap == 0 {
		goto D
	}
	cr = *I(p.Add(a, v(u(c))+8))
	m.T0[ap].(func(*base.Module, i))(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto E
	}
D:
	cu = *I(p.Add(a, v(u(c))+44))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 4, 4)))
	if aq == 0 {
		goto F
	}
	cv = *I(p.Add(a, v(u(c))+32))
	m.T0[aq].(func(*base.Module, i))(m, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto G
	}
F:
	if al == 0 {
		goto d
	}
	goto e
a:
	cm = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if C == 0 {
		goto H
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 4, 4)))
	m.T0[co].(func(*base.Module, i))(m, C)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
H:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto c
u:
	*I(p.Add(a, u(c))) = 391362
	Fn52178(m, 1235, 0, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
n:
	A = 0
	*I(p.Add(a, v(u(c))+88)) = A
	cj = 1
	*B(p.Add(a, v(u(c))+56)) = b(cj)
	*B(p.Add(a, v(u(c))+36)) = b(A)
	*I(p.Add(a, v(u(c))+32)) = A
	goto k
o:
	f = bh
	goto b
p:
	f = bq
	goto b
i:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 144, 4)))
	l = m.T0[bQ].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = m.G1
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS+384)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 8964, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 72, 4)))
	if bV == 3 {
		goto d
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bW != 0 {
		f = h
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if ak == 15060140 {
		goto I
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 84, 4)))
	if 1 < u(bX) {
		goto q
	}
	bY = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(c))+28)) = bY
	bZ = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, v(u(c))+24)) = bZ
	b0 = Fn17267(m, l, l3, c+28, c+24, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto d
	}
	if l6 == 0 {
		goto J
	}
	Fn17336(m, l5, c+88, c+28, c+24)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto e
j:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 144, 4)))
	aj = m.T0[bF].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = m.G1
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH+384)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8964, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 72, 4)))
	if bK == 3 {
		goto d
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bL != 0 {
		f = h
		goto b
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = bM
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	*I(p.Add(a, v(u(c))+8)) = bN
	Fn17335(m, l5, c+88, c+92, c+32, c+8)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto e
A:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 144, 4)))
	bv = m.T0[bu].(func(*base.Module, i, i) i)(m, l0, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = m.G1
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx+384)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 8964, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 72, 4)))
	if bA == 3 {
		goto d
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bB == 0 {
		goto K
	}
	f = 0
	goto b
w:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 128, 4)))
	cV = m.T0[bl].(func(*base.Module, i) d)(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+32)) = cV
	bn = m.G1
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+384)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8964, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 72, 4)))
	bq = base.B2i32(ai == 3)
	if ai == 3 {
		goto p
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if br != 0 {
		goto p
	}
	Fn17334(m, l5, c+88, c+32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto e
z:
	ag = 0
	*I(p.Add(a, v(u(c))+52)) = ag
	*I(p.Add(a, v(u(c))+40)) = 9
	*B(p.Add(a, v(u(c))+44)) = b(ag)
	*J(p.Add(a, v(u(c))+32)) = 1
	*I(p.Add(a, v(u(c))+48)) = c + 52
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 152, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i) i)(m, l0, c+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = m.G1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+384)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 8964, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 72, 4)))
	bh = base.B2i32(ah == 3)
	if ah == 3 {
		goto o
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bi != 0 {
		goto o
	}
	Fn17333(m, l5, c+88, bc)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
x:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if aV == 11 {
		goto L
	}
	Q = 136
M:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU+Q)), 0, 4)))
	H = m.T0[aW].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = m.G1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+384)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8964, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 72, 4)))
	if a1 == 3 {
		goto d
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if a2 != 0 {
		f = h
		goto b
	}
	av = 63
	aw = H >> (uint(av) % 64)
	n = H ^ aw - aw
	R = base.I32_wrap_i64(j(v(n) >> 46))
	S = 13
	x = base.I32_div_u_s(R, S)
	T = base.I32_wrap_i64(j(v(n) >> 24))
	U = k + -7
	if 5 < u(U) {
		y = -2
		goto N
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10036408, 4)))
	y = a3
N:
	V = R - x*S
	W = base.I32_wrap_i64(n) & 16777215
	X = 31
	Y = base.I32_wrap_i64(j(v(n)>>36)) & X
	Z = 63
	aa = T & Z
	ab = base.I32_wrap_i64(j(v(n)>>41)) & X
	ac = i(u(T)>>6) & Z
	ad = base.I32_wrap_i64(j(v(H) >> (uint(av) % 64)))
	if l5 == 0 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 64, 4))) = l5
	a4 = *I(p.Add(a, u(l5)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, l5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l5))+64))
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4))) = k
	*I(p.Add(a, v(u(g))+44)) = ae
	*I(p.Add(a, v(u(g))+40)) = y
	*B(p.Add(a, v(u(g))+36)) = b(ad)
	*I(p.Add(a, v(u(g))+32)) = W
	*I(p.Add(a, v(u(g))+28)) = aa
	*I(p.Add(a, v(u(g))+24)) = ac
	*I(p.Add(a, v(u(g))+20)) = Y
	*I(p.Add(a, v(u(g))+16)) = ab
	*I(p.Add(a, v(u(g))+12)) = V
	*I(p.Add(a, v(u(g))+8)) = x
	*I(p.Add(a, u(g))) = 10838068
	goto m
v:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 132, 4)))
	au = m.T0[aD].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = m.G1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+384)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8964, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 72, 4)))
	if aI == 3 {
		goto d
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if aJ != 0 {
		f = h
		goto b
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	if aK != 1 {
		goto P
	}
	if l5 == 0 {
		goto Q
	}
	N = 9823668
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 64, 4))) = l5
	aN = *I(p.Add(a, u(l5)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, l5)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto S
	}
	q = *I(p.Add(a, v(u(l5))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = au
	*I(p.Add(a, u(q))) = N
	ar = q
	goto l
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = au
	P = 0
	*I(p.Add(a, v(u(c))+88)) = P
	aT = 1
	*B(p.Add(a, v(u(c))+56)) = b(aT)
	*B(p.Add(a, v(u(c))+36)) = b(P)
	*I(p.Add(a, v(u(c))+32)) = w
	goto f
T:
	O = 16
	r = Fn52206(m, O, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto U
	}
	if r == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 9971128
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 0
	w = r
	goto r
P:
	if l5 == 0 {
		goto T
	}
	N = 9971128
	goto R
Q:
	L = 16
	o = Fn52206(m, L, L)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto V
	}
	if o == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9823668
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 0
	w = o
	goto r
V:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	goto c
U:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Q = 140
	goto M
O:
	e = Fn52206(m, 52, 16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto W
	}
	if e == 0 {
		s = e
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = k
	af = 0
	*I(p.Add(a, v(u(e))+44)) = af
	*I(p.Add(a, v(u(e))+40)) = y
	*B(p.Add(a, v(u(e))+36)) = b(ad)
	*I(p.Add(a, v(u(e))+32)) = W
	*I(p.Add(a, v(u(e))+28)) = aa
	*I(p.Add(a, v(u(e))+24)) = ac
	*I(p.Add(a, v(u(e))+20)) = Y
	*I(p.Add(a, v(u(e))+16)) = ab
	*I(p.Add(a, v(u(e))+12)) = V
	*I(p.Add(a, v(u(e))+8)) = x
	*I(p.Add(a, u(e))) = 10838068
	*I(p.Add(a, v(u(e))+4)) = af
	s = e
	goto g
W:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	z = 0
	bC = Fn36676(m, l4, bv, l1, 2147483647, z, z, z, c+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	f = bC
	goto b
J:
	b7 = *I(p.Add(a, v(u(c))+24))
	b8 = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+44)) = 10035532
	*I(p.Add(a, v(u(c))+40)) = 9771
	*J(p.Add(a, v(u(c))+32)) = base.I64_extend_i32_u(l1)
	*I(p.Add(a, v(u(c))+20)) = 9780912
	*I(p.Add(a, v(u(c))+16)) = 5069
	*I(p.Add(a, v(u(c))+8)) = 5070
	al = Fn28847(m, b8, b7, c+32, c+8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto X
	}
	goto C
s:
	b4 = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(c))+32)) = b4
	b5 = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, v(u(c))+8)) = b5
	Fn17335(m, l5, c+88, c+92, c+32, c+8)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto e
q:
	*I(p.Add(a, v(u(c))+92)) = 253
	goto s
I:
	b3 = *I(p.Add(a, base.MemoryEA(m, 84, 15060140, 4)))
	if u(b3) < 2 {
		goto s
	}
	goto q
X:
	ca = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	if am == 0 {
		goto Y
	}
	cc = *I(p.Add(a, v(u(c))+8))
	m.T0[am].(func(*base.Module, i))(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto Z
	}
Y:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	if an == 0 {
		goto aa
	}
	cg = *I(p.Add(a, v(u(c))+32))
	m.T0[an].(func(*base.Module, i))(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto ab
	}
aa:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
Z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25858(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var bS, c, bT, T, av, bU, bV, aw, ax, bW, bX, bY, bZ, b0, b1, b2 i
	var ay, b3, b4, az, aA, C, E, b5, b6, b7, b8, b9, aB, V, ca, cb i
	var cc, aC, cd, W, aD, X, ce, cf, cg, Y, ch, aE, ci, k, aF, aG i
	var Z, aH, aI, cj, aa, l, aJ, e, ck, cl, cm, aK, cn, co, aL, aM i
	var cp, cq, aN, ab, ac, aO, aP, w, aQ, cr, ad, n, aR, f, cs, ct i
	var cu, aS, cv, cw, aT, aU, cx, cy, aV, aW, cz, aX, cA, aY, cB, cC i
	var cD, cE, cF, cG, cH, cI, aZ, cJ, ae, cK, a0, cL, cM, cN, F, cO i
	var a1, cP, a2, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, a3, a4, x i
	var a5, c0, c1, af, c2, c3, c4, c5, c6, c7, c8, ag, c9, ah, da, db i
	var a6, a7, a8, a9, G, dc, dd, de, ba, bb, bc, bd, df, be, ai, aj i
	var bf, bg, bh, bi i
	var bj, ak, bk, bl, bm, dg, bn, dh, y, o, al, di, bo, am, dj, bp j
	var dk, bq, an, dl, K, br, dm, ao, dn, do, L, dp, bs, dq, dr, ap j
	var bt, ds, dt j
	var bu, bv, bw, bx, N, g, aq, du, dv, dw, by, dx, dy, dz, bz, dA d
	var dB, ar, dC, dD, dE, dF, bA, dG, O, P, as, bB, bC, q, at, dH d
	var dI, dJ, bD, dK, dL, dM, bE, dN, dO, au, dP, dQ, dR, dS, bF, bG d
	var dT, bH, Q, R, dU, z, A, r, s, bI, dV, bJ, bK, dW, dX, bL d
	var bM, dY, t, dZ, bN, d0, d1, d2, d3, bO, bP, bQ, bR d
	_, _ = cO, cQ
	bS = m.G0
	c = bS - 352
	m.G0 = c
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
	if bT&2 == 0 {
		goto b
	}
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 8)))
	if bj&l2 != 0 {
		goto b
	}
	T = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+324)), 0, 2))) = h(T)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4))) = T
	ak = -4436860832214679552
	*J(p.Add(a, v(u(c))+304)) = ak
	bk = 0
	*J(p.Add(a, v(u(c))+296)) = bk
	*J(p.Add(a, v(u(c))+288)) = ak
	*J(p.Add(a, v(u(c))+280)) = ak
	bl = -4616189618054758400
	*J(p.Add(a, v(u(c))+272)) = bl
	*I(p.Add(a, v(u(c))+264)) = T
	bm = 1
	*J(p.Add(a, v(u(c))+248)) = bm
	*J(p.Add(a, v(u(c))+240)) = bm
	*J(p.Add(a, v(u(c))+232)) = bl
	*J(p.Add(a, v(u(c))+220)) = bk
	*I(p.Add(a, v(u(c))+216)) = -16777191
	*I(p.Add(a, v(u(c))+316)) = l4
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 8)))
	bn = l2 | l1
	*J(p.Add(a, v(u(c))+256)) = (dg | bj) & (bn ^ -1)
	*I(p.Add(a, v(u(c))+312)) = l3
	av = 2
	bU = i(*B(p.Add(a, v(u(l3))+2)))
	if bU&av != 0 {
		aw = av
		goto m
	}
	bV = i(*B(p.Add(a, v(u(l4))+2)))
	aw = bV & 2
m:
	*B(p.Add(a, v(u(c))+218)) = b(aw)
	if l6 == 0 {
		goto n
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 44, 4)))
	if ax == 0 {
		goto o
	}
	bW = *I(p.Add(a, v(u(l0))+48))
	bX = *I(p.Add(a, v(u(l3))+4))
	bY = Fn25818(m, bW, bX, ax)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto b
	}
o:
	*I(p.Add(a, v(u(c))+320)) = 0
	b0 = *I(p.Add(a, u(l0)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 48, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 52, 4)))
	ay = Fn25860(m, b0, l3, b1, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+312)) = ay
	b4 = *I(p.Add(a, u(l5)))
	C = b4
	E = ay
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 4))) = l5
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 8))) = 1
	b5 = i(*B(p.Add(a, v(u(l3))+3)))
	*B(p.Add(a, v(u(c))+219)) = b(b5)
	bu = d(0)
	bv = d(1)
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 120, 1))))
	if b6 != 0 {
		Q = bu
		R = bv
		goto i
	}
	b7 = *I(p.Add(a, v(u(C))+80))
	if b7 != 0 {
		goto q
	}
	b8 = *I(p.Add(a, v(u(C))+64))
	if b8 == 0 {
		Q = bu
		R = bv
		goto i
	}
q:
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 8)))
	bx = Fn25861(m, l0, l5, l3, l4, l1, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if base.F64_lt(bx, d(0)) != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+208)) = 1
	aB = *I(p.Add(a, u(l5)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 80, 4)))
	if u(V) < 64 {
		W = aB
		aD = V
		goto r
	}
	ca = *I(p.Add(a, u(l0)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	Fn19048(m, c+208, cb, V)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aC = *I(p.Add(a, u(l5)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 80, 4)))
	W = aC
	aD = cd
r:
	if aD != 0 {
		goto s
	}
	ac = W
	as = d(0)
	bB = bw
t:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 96, 4)))
	if aO == 0 {
		bH = as
		goto u
	}
	aP = *I(p.Add(a, v(u(ac))+92))
	bC = as
	q = bB
	w = aP
v:
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ao
	at = base.F64_mul(q, d(0.1))
	*D(p.Add(a, v(u(c))+64)) = at
	*D(p.Add(a, v(u(c))+80)) = at
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if aQ == 0 {
		bF = at
		goto w
	}
	cr = *I(p.Add(a, v(u(w))+4))
	ad = *I(p.Add(a, u(l0)))
	n = cr
	aR = aQ * 12
x:
	f = c + 64
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	switch cs {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
e:
	aV = aR + -12
	if aV != 0 {
		n = n + 12
		aR = aV
		goto x
	}
	dS = *D(p.Add(a, v(u(c))+64))
	bF = dS
w:
	bG = base.F64_add(bC, bF)
	dT = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	aW = w + 32
	if aW != aP+aO<<5 {
		bC = bG
		q = base.F64_mul(q, dT)
		w = aW
		goto v
	}
	bH = bG
u:
	do = *J(p.Add(a, v(u(c))+208))
	*J(p.Add(a, v(u(c))+336)) = do
	Q = bH
	R = bx
i:
	dU = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 8)))
	z = base.F64_div(dU, R)
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 8)))
	if l6 == 0 {
		r = z
		s = A
		goto f
	}
	if base.F64_lt(R, d(1)) == 0 {
		r = A
		s = z
		goto f
	}
	if v(base.I64_popcnt(l2)) < 2 {
		r = A
		s = z
		goto f
	}
	cz = 1
	*B(p.Add(a, v(u(l0))+45)) = b(cz)
	r = A
	s = z
f:
	aX = *I(p.Add(a, u(l0)))
	cA = *I(p.Add(a, u(l5)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	switch aY {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
	if aY != 101 {
		t = d(0)
		goto c
	}
B:
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	t = base.F64_mul(base.F64_mul(A, z), dY)
c:
	*D(p.Add(a, v(u(c))+272)) = t
	*D(p.Add(a, v(u(c))+232)) = t
	cD = *I(p.Add(a, v(u(l0))+48))
	cE = *I(p.Add(a, v(u(l3))+4))
	dZ = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 64, 8)))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 64, 8)))
	d0 = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 8)))
	d1 = *D(p.Add(a, v(u(E))+56))
	d2 = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 8)))
	d3 = *D(p.Add(a, v(u(l4))+72))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = L
	*J(p.Add(a, v(u(c))+200)) = L
	*D(p.Add(a, v(u(c))+288)) = base.F64_add(d2, d3)
	bO = base.F64_add(d1, d(-1))
	bP = d(0)
	if base.F64_gt(bO, bP) != 0 {
		goto F
	}
	bQ = bP
G:
	bR = base.F64_add(base.F64_add(dZ, base.F64_add(Q, bN)), base.F64_mul(base.F64_add(Q, base.F64_sub(bN, d0)), bQ))
	*D(p.Add(a, v(u(c))+304)) = bR
	*D(p.Add(a, v(u(c))+280)) = bR
	cF = Fn26021(m, cD, cE, c+32)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+220)) = cF
	cH = i(*B(p.Add(a, v(u(l4))+1)))
	if cH != 0 {
		aZ = 2
		goto H
	}
	cI = i(*B(p.Add(a, v(u(l3))+1)))
	aZ = cI
H:
	*B(p.Add(a, v(u(c))+217)) = b(aZ)
	cJ = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 6936, 4)))
	if ae == 0 {
		goto d
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if cK == 0 {
		goto d
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 244, 4)))
	if a0 == 0 {
		goto d
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 1))))
	if cL != 0 {
		goto d
	}
	Fn25863(m, c+64, l0, l5, c+216, l1, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *I(p.Add(a, v(u(c))+64))
	F = i(*S(p.Add(a, v(u(c))+75)))
	cO = base.B2i32(F < 0)
	if F < 0 {
		goto I
	}
	a1 = c + 64
J:
	cP = *I(p.Add(a, v(u(c))+68))
	if F < 0 {
		goto K
	}
	a2 = F
L:
	cQ = Fn9639(m, a0+56, a1, a2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto M
	}
	cW = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < cW {
		goto N
	}
	cX = *I(p.Add(a, v(u(c))+64))
	cY = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, cX, cY&2147483647)
	a = m.M
N:
	cZ = 1
	*B(p.Add(a, u(l9))) = b(cZ)
d:
	a3 = base.I32_wrap_i64(j(v(L) >> 32))
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	a4 = base.I32_wrap_i64(L)
	x = 0
j:
	base.MemoryCopy(m, c+64, c+216, i(136))
	*J(p.Add(a, v(u(c))+208)) = 0
	a5 = *I(p.Add(a, u(l5)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 136, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 140, 4)))
	af = x & 1
	Fn25864(m, l0, l1, l2, l3, l4, c0, c1, af, c+64, c+208)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+56)) = c3 | a4
	c4 = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+60)) = c4 | a3
	c5 = *I(p.Add(a, v(u(l0))+48))
	dq = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = dq
	c6 = *I(p.Add(a, v(u(c))+68))
	c7 = Fn26021(m, c5, c6, c+24)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+68)) = c7
	ag = 9359917
	c9 = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 6936, 4)))
	if ah == 0 {
		G = ag
		goto g
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if da == 0 {
		G = ag
		goto g
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 244, 4)))
	if db == 0 {
		G = ag
		goto g
	}
	if af != 0 {
		goto O
	}
	a6 = 248983
P:
	if l6 != 0 {
		goto Q
	}
	a7 = 248983
R:
	if af != 0 {
		goto S
	}
	a8 = 9359917
T:
	if l6 != 0 {
		goto U
	}
	a9 = a8
V:
	G = a9
g:
	dc = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+48)) = dc | a4
	dd = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+52)) = dd | a3
	*J(p.Add(a, v(u(c))+40)) = bs
	*J(p.Add(a, v(u(c))+8)) = bs
	dr = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = dr
	Fn25808(m, l0, bn, c+16, c+8, c+64, G)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ap = *J(p.Add(a, v(u(c))+88))
	if ap == 1 {
		goto b
	}
	ba = *I(p.Add(a, v(u(l0))+40))
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 336, 8)))
	if bt == 1 {
		goto b
	}
	if ap&1 == 0 {
		goto W
	}
	bb = 1
	if (x|base.B2i32(bt&ap == 1))&bb == 0 {
		x = bb
		goto j
	}
b:
	m.G0 = c + 352
	return
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if aA == 101 {
		goto X
	}
	*I(p.Add(a, v(u(c))+320)) = aA
X:
	C = az
	E = l3
	goto p
a:
	return
s:
	dh = *J(p.Add(a, v(u(c))+208))
	y = 0
	X = W
	N = d(0)
	g = bw
	o = dh
Y:
	ce = *I(p.Add(a, v(u(l0))+40))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 108, 4)))
	cg = *I(p.Add(a, v(u(X))+76))
	Y = base.I32_wrap_i64(y)
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg+Y<<2)), 0, 4)))
	*I(p.Add(a, v(u(c))+64)) = ch
	aE = Fn25770(m, ce+360, c+64)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aE == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	if k == -1 {
		goto k
	}
	al = *J(p.Add(a, v(u(l3))+32))
	if al&1 == 0 {
		goto Z
	}
	bo = al
	aF = k + 1
aa:
	if base.I32_wrap_i64(j(v(bo)>>(uint(base.I64_extend_i32_u(aF))%64)))&1 != 0 {
		O = N
		P = g
		K = o
		goto l
	}
	am = *J(p.Add(a, v(u(l4))+32))
	if am&1 == 0 {
		goto ab
	}
	bp = am
	aG = k + 1
ac:
	if base.I32_wrap_i64(j(v(bp)>>(uint(base.I64_extend_i32_u(aG))%64)))&1 != 0 {
		O = N
		P = g
		K = o
		goto l
	}
k:
	Z = cf + Y<<5
	if o&1 == 0 {
		goto ad
	}
	bq = o | j(2)<<(uint(y)%64)
ae:
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	aq = base.F64_mul(g, d(0.1))
	*D(p.Add(a, v(u(c))+64)) = aq
	*D(p.Add(a, v(u(c))+80)) = aq
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	if aI == 0 {
		bA = aq
		goto af
	}
	cj = *I(p.Add(a, v(u(Z))+4))
	aa = *I(p.Add(a, u(l0)))
	l = cj
	aJ = aI * 12
ag:
	e = c + 64
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	switch ck {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
h:
	aN = aJ + -12
	if aN != 0 {
		l = l + 12
		aJ = aN
		goto ag
	}
	dF = *D(p.Add(a, v(u(c))+64))
	bA = dF
af:
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 8)))
	O = base.F64_add(N, bA)
	P = base.F64_mul(g, dG)
	K = bq
l:
	br = y + 1
	ab = *I(p.Add(a, u(l5)))
	dm = j(*U(p.Add(a, base.MemoryEA(m, v(u(ab)), 80, 4))))
	if v(br) < v(dm) {
		y = br
		X = ab
		N = O
		g = P
		o = K
		goto Y
	}
	*J(p.Add(a, v(u(c))+208)) = K
	ac = ab
	as = O
	bB = P
	goto t
Z:
	di = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(al)+i(u(k)>>3)&536870904)), 8, 8)))
	bo = di
	aF = k & 63
	goto aa
ab:
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(am)+i(u(k)>>3)&536870904)), 8, 8)))
	bp = dj
	aG = k & 63
	goto ac
ad:
	aH = base.I32_wrap_i64(o) + i(u(Y)>>3)&536870904
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 8)))
	*J(p.Add(a, v(u(aH))+8)) = dk | j(1)<<(uint(y)%64)
	bq = o
	goto ae
aj:
	cq = *I(p.Add(a, u(l)))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(cq)), 64, 8)))
	dC = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = base.F64_add(ar, dC)
	dD = *D(p.Add(a, u(e)))
	*D(p.Add(a, u(e))) = base.F64_add(ar, dD)
	dE = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, v(u(e))+8)) = base.F64_add(ar, dE)
	goto h
ai:
	cp = *I(p.Add(a, u(l)))
	dz = *D(p.Add(a, base.MemoryEA(m, v(u(cp)), 64, 8)))
	bz = base.F64_mul(g, dz)
	dA = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(e))) = base.F64_add(bz, dA)
	dB = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = base.F64_add(bz, dB)
	goto h
ah:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 1024, 4)))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 97, 1))))
	if cm != 0 {
		goto ak
	}
	aK = 8988
al:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aa+aK)), 8, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 1360, 8)))
	if base.F64_lt(base.F64_mul(g, base.F64_convert_i32_s(co)), base.F64_convert_i64_u(dl)) != 0 {
		goto am
	}
	aL = 40
an:
	du = *D(p.Add(a, base.MemoryEA(m, v(u(cn+aL)), 0, 8)))
	dv = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	aM = *I(p.Add(a, u(l)))
	dw = *D(p.Add(a, base.MemoryEA(m, v(u(aM)), 56, 8)))
	by = *D(p.Add(a, base.MemoryEA(m, v(u(aM)), 64, 8)))
	*D(p.Add(a, v(u(e))+24)) = base.F64_add(dv, base.F64_add(base.F64_mul(dw, d(0.1)), by))
	dx = *D(p.Add(a, u(e)))
	*D(p.Add(a, u(e))) = base.F64_add(base.F64_mul(g, by), dx)
	dy = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, v(u(e))+16)) = base.F64_add(dy, base.F64_mul(du, base.F64_add(g, d(0))))
	goto h
ak:
	aK = 9000
	goto al
am:
	aL = 24
	goto an
A:
	cy = *I(p.Add(a, u(n)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(cy)), 64, 8)))
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, v(u(f))+16)) = base.F64_add(au, dP)
	dQ = *D(p.Add(a, u(f)))
	*D(p.Add(a, u(f))) = base.F64_add(au, dQ)
	dR = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, v(u(f))+8)) = base.F64_add(au, dR)
	goto e
z:
	cx = *I(p.Add(a, u(n)))
	dM = *D(p.Add(a, base.MemoryEA(m, v(u(cx)), 64, 8)))
	bE = base.F64_mul(q, dM)
	dN = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(f))) = base.F64_add(bE, dN)
	dO = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, v(u(f))+16)) = base.F64_add(bE, dO)
	goto e
y:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 1024, 4)))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 97, 1))))
	if cu != 0 {
		goto ao
	}
	aS = 8988
ap:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aS)), 8, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 1360, 8)))
	if base.F64_lt(base.F64_mul(q, base.F64_convert_i32_s(cw)), base.F64_convert_i64_u(dn)) != 0 {
		goto aq
	}
	aT = 40
ar:
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(cv+aT)), 0, 8)))
	dI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	aU = *I(p.Add(a, u(n)))
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 56, 8)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 64, 8)))
	*D(p.Add(a, v(u(f))+24)) = base.F64_add(dI, base.F64_add(base.F64_mul(dJ, d(0.1)), bD))
	dK = *D(p.Add(a, u(f)))
	*D(p.Add(a, u(f))) = base.F64_add(base.F64_mul(q, bD), dK)
	dL = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, v(u(f))+16)) = base.F64_add(dL, base.F64_mul(dH, base.F64_add(q, d(0))))
	goto e
ao:
	aS = 9000
	goto ap
aq:
	aT = 24
	goto ar
D:
	dX = Fn18673(m, aX, r, l5)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bL = base.F64_sub(d(1), dX)
	if base.F64_lt(bL, d(0.1)) != 0 {
		goto as
	}
	bM = bL
at:
	t = base.F64_mul(s, bM)
	goto c
E:
	dW = Fn18673(m, aX, r, l5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = base.F64_mul(s, dW)
	goto c
C:
	bI = d(1)
	dV = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	bJ = base.F64_mul(r, dV)
	if base.F64_lt(bJ, bI) != 0 {
		goto au
	}
	bK = bJ
av:
	t = base.F64_mul(s, bK)
	goto c
au:
	bK = bI
	goto av
as:
	bM = d(0.1)
	goto at
F:
	bQ = bO
	goto G
M:
	cS = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < cT {
		goto aw
	}
	cU = *I(p.Add(a, v(u(c))+64))
	cV = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
aw:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(dp)
		m.ExcPending = 1
	}
	goto a
I:
	a1 = cN
	goto J
K:
	a2 = cP
	goto L
O:
	a6 = 238878
	goto P
Q:
	a7 = a6
	goto R
S:
	a8 = 238906
	goto T
U:
	a9 = a7
	goto V
W:
	bc = *I(p.Add(a, v(u(c))+88))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	if bd == 0 {
		goto b
	}
	df = *I(p.Add(a, v(u(ba))+336))
	be = 8
	ai = df + be
	aj = bc + be
	bf = bd
ax:
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	if base.B2i32(ds&dt == 0) == 0 {
		goto ay
	}
	bg = 8
	bh = bf + -1
	if bh == 0 {
		goto b
	}
	ai = ai + bg
	aj = aj + bg
	bf = bh
	goto ax
ay:
	bi = 1
	if x&bi == 0 {
		x = bi
		goto j
	}
	goto b
	goto b
}
func Fn28649(m *base.Module, l0 int32) int32 {
	a := m.M
	var aR, d, c, aS, aT, aU, T, U, z, aV, g, aW, V, W, aX, X i
	var Y, aY, aZ, Z, a0, A, a1, a2, a3, a4, a5, a6, a7, a8, aa, a9 i
	var ba, bb, ab, bc, ac, ad, ae, bd, af, be, l, bf, ag, C, bg, bh i
	var bi, bj, bk, bl, bm, bn, e, ah, ai, bo, bp, bq, D, br, bs, aj i
	var ak, bt, bu, bv, bw, bx, by, bz, bA, al, am, q, w, bB, bC, bD i
	var bE, an, ao, ap, aq, bF, bG, bH, bI, bJ, bK, ar, E, bL, bM, bN i
	var bO, bP, as, bQ, bR, r, bS, bT, bU, at, bV, au, F, bW, bX, av i
	var G, bY, aw, ax, bZ, b0, b1, ay, b2, b3, b4, b5, b6, b7, b8, b9 i
	var ca, cb, cc, cd, ce, az, K, x, cf, cg, ch, ci, cj, ck, cl, cm i
	var aA, o, L, aB, N, aC, f, aD, aE, cn, co, cp, O, cq, cr, aF i
	var cs, ct, cu, cv, cw, cx, cy, cz, aG, s, y, cA, cB, cC, cD, aH i
	var aI, aJ, aK, cE, cF, cG, cH, cI, cJ, aL, P, cK, cL, cM, cN, cO i
	var cP, cQ, t, cR, cS, cT, aM, aN, cU, aO, cV, cW, Q, cX, aP, aQ i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, n i
	var R, S j
	_, _, _ = a4, a5, b4
	aR = m.G0
	d = aR - 784
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	if aS != 8103 {
		goto g
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 740, 4)))
	aU = *I(p.Add(a, v(u(l0))+28))
	T = aT | aU
	if T&65536 != 0 {
		goto o
	}
	U = 431530501
p:
	z = U | T
	aV = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 844, 4)))
	if g == 0 {
		W = z
		goto q
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if aW == 1 {
		goto r
	}
	V = z | 2048
s:
	W = V
q:
	aX = *I(p.Add(a, v(u(c))+696))
	if aV != 0 {
		goto t
	}
	X = 0
u:
	Y = (aX | -33557025) & (W&-9 | X)
	*I(p.Add(a, v(u(c))+692)) = Y
	if g == 0 {
		goto j
	}
	aY = *I(p.Add(a, v(u(c))+736))
	if aY != 2 {
		goto j
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if 2 < u(aZ) {
		goto j
	}
	*I(p.Add(a, v(u(g))+40)) = 1
	*I(p.Add(a, v(u(c))+692)) = Y & -2049
j:
	if g == 0 {
		goto k
	}
	Z = *I(p.Add(a, v(u(l0))+432))
	if Z == 0 {
		goto k
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if a0 == 1 {
		goto k
	}
	A = Fn52206(m, Z, 16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+444)) = A
	if A != 0 {
		goto v
	}
	*I(p.Add(a, v(u(c))+80)) = 2008
	a2 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
	a4 = Fn9465(m, c+85, a3)
	a = m.M
	a5 = 0
	a6 = i(*H(p.Add(a, k[43])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+601)), 0, 2))) = h(a6)
	a7 = *I(p.Add(a, k[44]))
	*I(p.Add(a, v(u(c))+597)) = a7
	n = a2
c:
	m.G0 = d + 784
	return n
g:
	bb = i(*B(p.Add(a, v(u(l0))+32)))
	if bb != 1 {
		goto w
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4)))
	if ab != 0 {
		goto x
	}
	ac = 0
y:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 896, 4)))
	if ad != 0 {
		af = ad
		goto z
	}
	ae = Fn28607(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+896)) = ae
	af = ae
z:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 56, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 464, 4)))
	switch bf + -8100 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 3:
		goto A
	}
e:
	*I(p.Add(a, v(u(l))+464)) = 8102
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = 16001
	n = 1
	goto c
o:
	U = 431661573
	goto p
r:
	V = z
	goto s
t:
	X = 8
	goto u
k:
	ba = *I(p.Add(a, v(u(l0))+436))
	*I(p.Add(a, v(u(l0))+444)) = ba
	goto g
a:
	return 0
v:
	a8 = 1
	*B(p.Add(a, v(u(l0))+448)) = b(a8)
	aa = *I(p.Add(a, v(u(l0))+432))
	if aa == 0 {
		goto g
	}
	a9 = *I(p.Add(a, v(u(l0))+436))
	base.MemoryCopy(m, A, a9, aa)
	goto g
d:
	n = 0
	goto c
w:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 844, 4)))
	if az == 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 40, 4)))
	if u(K) < 3 {
		goto B
	}
	x = *I(p.Add(a, v(u(c))+696))
	if x&2048 != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4))) = 88593
	cf = 0
	cg = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	Fn28603(m, c, 2026, 1081172, cg, d+112)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	n = cf
	goto c
x:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = bc
	goto y
b:
	*I(p.Add(a, v(u(l))+464)) = 8102
	goto d
m:
	bA = *I(p.Add(a, v(u(c))+692))
	al = bA & 1073741824
	am = *I(p.Add(a, v(u(c))+608))
	if am != 0 {
		as = am
		goto n
	}
	q = *I(p.Add(a, v(u(c))+844))
	if q != 0 {
		goto D
	}
	w = 0
	an = w
	ao = w
	ap = w
	aq = w
E:
	bF = *I(p.Add(a, v(u(c))+800))
	bG = *I(p.Add(a, v(u(c))+796))
	bH = *I(p.Add(a, v(u(c))+792))
	bI = *I(p.Add(a, v(u(c))+788))
	bJ = *I(p.Add(a, v(u(c))+784))
	if al == 0 {
		ar = 0
		goto F
	}
	bK = *I(p.Add(a, v(u(c))+612))
	ar = bK
F:
	E = Fn65204(m, bJ, bI, bH, bG, bF, ap, d+736, ao, aq, an, ar)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if E != 0 {
		goto G
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 736, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM<<2)), 11582224, 4)))
	*I(p.Add(a, v(u(d))+32)) = bN
	bO = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	Fn28603(m, c, 2026, 1081172, bO, d+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
l:
	e = d + 224
	ah = *I(p.Add(a, v(u(c))+692))
	ai = ah | 128
	if ah&512 == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ai
	bo = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = bo
	bp = *I(p.Add(a, v(u(c))+644))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 8))) = R
	*B(p.Add(a, v(u(e))+8)) = b(bq)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+241)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(d+248)), 0, 8))) = R
	aj = 32
I:
	ak = 0
	bt = Fn28738(m, c, 34, e, e+aj-(d+224), ak, ak, d+736)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto J
	}
	n = 2
	goto c
A:
	ag = *I(p.Add(a, v(u(c))+844))
	if ag == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4)))
	if u(C) < 3 {
		goto K
	}
	bg = i(*B(p.Add(a, v(u(c))+697)))
	if bg&8 != 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 88593
	bh = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	Fn28603(m, c, 2026, 1081172, bh, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
h:
	*I(p.Add(a, v(u(l))+464)) = 8100
	goto l
K:
	if C == 1 {
		goto e
	}
	bn = i(*B(p.Add(a, v(u(c))+697)))
	if bn&8 == 0 {
		goto e
	}
	goto h
L:
	if C == 3 {
		goto h
	}
	bj = *I(p.Add(a, v(u(c))+792))
	if bj != 0 {
		goto h
	}
	bk = *I(p.Add(a, v(u(c))+796))
	if bk != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = 748983
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	Fn28603(m, c, 2026, 1081172, bl, d+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
J:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 736, 1))))
	if bv != 1 {
		goto M
	}
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 14842044, 4)))
	*I(p.Add(a, v(u(d))+16)) = 223811
	bx = m.G4
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	*I(p.Add(a, v(u(d))+20)) = by
	Fn28603(m, c, 2013, 1081172, bw, d+16)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
H:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(ai)
	D = *I(p.Add(a, v(u(c))+44))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(D)
	br = i(u(D) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(br)
	bs = i(u(D) >> 8)
	*B(p.Add(a, v(u(e))+3)) = b(bs)
	aj = 5
	goto I
M:
	*I(p.Add(a, v(u(l))+464)) = 8101
	goto m
n:
	bQ = *I(p.Add(a, v(u(c))+844))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 100, 4)))
	r = Fn28641(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, v(u(c))+720))
	bU = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, v(u(c))+844))
	if at != 0 {
		goto N
	}
	au = 0
O:
	F = Fn65200(m, as, bU, bT, r, 16000, d+776, l+468, au)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if F == 0 {
		goto P
	}
	if r == 0 {
		goto Q
	}
	Fn456(m, r)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
Q:
	av = 2
	if u(F+3) < u(av) {
		goto R
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 776, 4)))
	Fn2562(m, G, d+224, 512)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aw = 0
	*B(p.Add(a, v(u(d))+735)) = b(aw)
	if G < aw {
		goto S
	}
	ax = 8388607
T:
	if G&ax != 1112 {
		goto U
	}
	*I(p.Add(a, v(u(d))+64)) = d + 224
	bZ = *I(p.Add(a, base.MemoryEA(m, 0, 14842124, 4)))
	Fn28603(m, c, 2075, 1081172, bZ, d+64)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
D:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	bC = *I(p.Add(a, v(u(q))+8))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	bE = *I(p.Add(a, v(u(q))+36))
	an = bE
	ao = bC
	ap = bD
	aq = bB
	goto E
G:
	*I(p.Add(a, v(u(c))+608)) = E
	as = E
	goto n
N:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 104, 4)))
	au = bV
	goto O
U:
	cd = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	*I(p.Add(a, v(u(d))+80)) = d + 224
	Fn28603(m, c, 2026, 1081172, cd, d+80)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = F ^ -1
	n = av
	goto c
P:
	if r == 0 {
		goto V
	}
	Fn456(m, r)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
V:
	ay = *I(p.Add(a, u(c)))
	b2 = i(*B(p.Add(a, v(u(l))+32)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 328, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, i) i)(m, ay, (b2^-1)&1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if al == 0 {
		goto e
	}
	b6 = *I(p.Add(a, u(c)))
	b7 = *I(p.Add(a, v(u(c))+612))
	b8 = Fn28651(m, b6, b7, d+780)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto e
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 780, 4)))
	*I(p.Add(a, v(u(d))+48)) = ca
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	Fn28603(m, c, 2026, 1081172, cb, d+48)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
S:
	ax = 2147483647
	goto T
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 780, 4))) = 0
	L = *I(p.Add(a, v(u(c))+692))
	aB = 67108896
	if o&aB == aB {
		goto W
	}
	if o&67108864 != 0 {
		goto X
	}
	N = L & -67108865
Y:
	if o&32 != 0 {
		goto Z
	}
	aC = N & -33
aa:
	*I(p.Add(a, v(u(c))+692)) = aC
W:
	f = d + 736
	aD = *I(p.Add(a, v(u(c))+692))
	aE = aD | 128
	if aD&512 == 0 {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aE
	cn = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = cn
	co = *I(p.Add(a, v(u(c))+644))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 8))) = S
	*B(p.Add(a, v(u(f))+8)) = b(cp)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+753)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(d+760)), 0, 8))) = S
	aF = 32
ac:
	cs = Fn28736(m, c, f, f+aF-(d+736))
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto ad
	}
	cu = Fn28733(m, c)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto ae
	}
ad:
	cw = *I(p.Add(a, base.MemoryEA(m, 0, 14842044, 4)))
	*I(p.Add(a, v(u(d))+128)) = 223811
	cx = m.G4
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	*I(p.Add(a, v(u(d))+132)) = cy
	Fn28603(m, c, 2013, 1081172, cw, d+128)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto d
B:
	if K == 1 {
		goto f
	}
	aA = *I(p.Add(a, v(u(c))+696))
	if aA&2048 == 0 {
		goto f
	}
	o = aA
	goto i
C:
	if K == 3 {
		o = x
		goto i
	}
	ci = *I(p.Add(a, v(u(c))+792))
	if ci != 0 {
		o = x
		goto i
	}
	cj = *I(p.Add(a, v(u(c))+796))
	if cj != 0 {
		o = x
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 4))) = 748983
	ck = 0
	cl = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	Fn28603(m, c, 2026, 1081172, cl, d+208)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	n = ck
	goto c
X:
	N = L
	goto Y
Z:
	aC = N
	goto aa
ae:
	aG = L & 1073741824
	s = *I(p.Add(a, v(u(c))+844))
	if s != 0 {
		goto af
	}
	y = 0
	aH = y
	aI = y
	aJ = y
	aK = y
ag:
	cE = *I(p.Add(a, v(u(c))+800))
	cF = *I(p.Add(a, v(u(c))+796))
	cG = *I(p.Add(a, v(u(c))+792))
	cH = *I(p.Add(a, v(u(c))+788))
	cI = *I(p.Add(a, v(u(c))+784))
	if aG == 0 {
		aL = 0
		goto ah
	}
	cJ = *I(p.Add(a, v(u(c))+612))
	aL = cJ
ah:
	P = Fn65204(m, cI, cH, cG, cF, cE, aH, d+780, aJ, aI, aK, aL)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if P != 0 {
		goto ai
	}
	cL = *I(p.Add(a, v(u(d))+780))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL<<2)), 11582224, 4)))
	*I(p.Add(a, v(u(d))+144)) = cM
	cN = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	Fn28603(m, c, 2026, 1081172, cN, d+144)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto d
ab:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(aE)
	O = *I(p.Add(a, v(u(c))+44))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(O)
	cq = i(u(O) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(cq)
	cr = i(u(O) >> 8)
	*B(p.Add(a, v(u(f))+3)) = b(cr)
	aF = 5
	goto ac
af:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	cB = *I(p.Add(a, v(u(s))+12))
	cC = *I(p.Add(a, v(u(s))+8))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	aH = cD
	aI = cB
	aJ = cC
	aK = cA
	goto ag
ai:
	*I(p.Add(a, v(u(c))+608)) = P
	cP = *I(p.Add(a, v(u(c))+844))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 100, 4)))
	t = Fn28641(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *I(p.Add(a, v(u(c))+720))
	cT = *I(p.Add(a, u(c)))
	aM = 0
	aN = *I(p.Add(a, v(u(c))+844))
	if aN == aM {
		aO = aM
		goto aj
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 104, 4)))
	aO = cU
aj:
	cV = Fn65200(m, P, cT, cS, t, 16000, d+772, 0, aO)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto ak
	}
	Q = *I(p.Add(a, v(u(d))+772))
	Fn2562(m, Q, d+224, 512)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aP = 0
	*B(p.Add(a, v(u(d))+735)) = b(aP)
	if Q < aP {
		goto al
	}
	aQ = 8388607
am:
	if Q&aQ != 1112 {
		goto an
	}
	*I(p.Add(a, v(u(d))+176)) = d + 224
	cY = *I(p.Add(a, base.MemoryEA(m, 0, 14842124, 4)))
	Fn28603(m, c, 2075, 1081172, cY, d+176)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
ao:
	if t == 0 {
		goto d
	}
	Fn456(m, t)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto d
ak:
	if t == 0 {
		goto ap
	}
	Fn456(m, t)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
ap:
	if aG == 0 {
		goto f
	}
	c4 = *I(p.Add(a, u(c)))
	c5 = *I(p.Add(a, v(u(c))+612))
	c6 = Fn28651(m, c4, c5, d+776)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto f
	}
	c8 = *I(p.Add(a, v(u(d))+776))
	*I(p.Add(a, v(u(d))+160)) = c8
	c9 = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	Fn28603(m, c, 2026, 1081172, c9, d+160)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto d
an:
	c0 = *I(p.Add(a, base.MemoryEA(m, 0, 14841928, 4)))
	*I(p.Add(a, v(u(d))+192)) = d + 224
	Fn28603(m, c, 2026, 1081172, c0, d+192)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ao
al:
	aQ = 2147483647
	goto am
}
func Fn36153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, b, aM, aN, aO, aP, c, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var f, aZ, a0, a1, a2, a3, a4, a5, z, a6, a7, Z, a8, a9, ba, bb i
	var aa, bc, bd, be, bf, ab, ac, bg, bh, bi, bj, ad, bk, bl, bm, bn i
	var ae, af, bo, bp, bq, br, ag, bs, bt, bu, bv, ah, ai, A, bw, bx i
	var by, aj, bz, bA, q, ak, bB, bC, r, al, bD, bE, h, bF, bG, bH i
	var B, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, C, bR, bS, bT, bU, bV i
	var bW, bX, bY, bZ, b0, E, am, b1, b2, b3, F, an, b4, b5, b6, G i
	var ao, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, H, ci, cj, ck i
	var cl, cm, e, cn, co, cp, cq, cr, cs, ct, cu, cv, g, cw, cx, cy i
	var cz, cA, cB, cC, K, cD, cE, ap, cF, cG, cH, cI, aq, cJ, cK, cL i
	var cM, ar, as, cN, cO, cP, cQ, at, cR, cS, cT, cU, au, av, cV, cW i
	var cX, cY, aw, cZ, c0, c1, c2, ax, ay, L, c3, c4, c5, az, c6, c7 i
	var s, aA, c8, c9, t, aB, da, db, k, dc, dd, de, N, df, dg, dh i
	var di, dj, dk, dl, dm, dn, O, do, dp, dq, dr, ds, dt, du, dv, dw i
	var dx, P, aC, dy, dz, dA, Q, aD, dB, dC, dD, R, aE, dE, dF, dG i
	var dH, dI, dJ, dK, dL, dM, dN, dO, l, S, aF, dP, dQ, dR, w, T i
	var aG, dS, dT, dU, U, aH, dV, dW, dX, n, V, aI, dY, dZ, d0, x i
	var W, aJ, d1, d2, d3, X, aK, d4, d5, d6, y, o, d7, d8, d9, Y i
	var ea, eb, ec, ed d
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es j
	_, _, _, _, _, _, _, _ = bN, bP, bW, bY, dk, dm, dt, dv
	aL = m.G0
	b = aL - 64
	m.G0 = b
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	switch aO {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	H = Fn9036(m, 20)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn30681(m, H, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto z
	}
	Fn9040(m, H, 10755152, 16196)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 64
	return Y
d:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 4, 4)))
	m.T0[d8].(func(*base.Module, i))(m, o)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Y = y
	goto i
j:
	W = *I(p.Add(a, v(u(b))+56))
	aJ = 0
	*I(p.Add(a, v(u(b))+56)) = aJ
	if W == aJ {
		goto A
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 4, 4)))
	m.T0[d2].(func(*base.Module, i))(m, W)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
A:
	X = *I(p.Add(a, v(u(b))+60))
	aK = 0
	*I(p.Add(a, v(u(b))+60)) = aK
	if X == aK {
		y = x
		o = f
		goto d
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 4, 4)))
	m.T0[d5].(func(*base.Module, i))(m, X)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	y = x
	o = f
	goto d
e:
	V = *I(p.Add(a, v(u(b))+52))
	aI = 0
	*I(p.Add(a, v(u(b))+52)) = aI
	if V == aI {
		x = n
		goto j
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 4, 4)))
	m.T0[dZ].(func(*base.Module, i))(m, V)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	x = n
	goto j
y:
	e = Fn30682(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, u(l1)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 24, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto f
	}
	if cq == 0 {
		goto p
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 24, 4)))
	cu = m.T0[ct].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto f
	}
	if cu == 0 {
		goto p
	}
	Y = e
	goto i
x:
	c = Fn30678(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 24, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	if aT == 0 {
		goto q
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 24, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
	if aX == 0 {
		goto q
	}
	Y = c
	goto i
a:
	return 0
g:
	ce = i(m.ExcTag)
	ek = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto B
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	m.T0[cg].(func(*base.Module, i))(m, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
B:
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(ek)
		m.ExcPending = 1
	}
	goto a
q:
	f = Fn30678(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto g
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 28, 4)))
	m.T0[a1].(func(*base.Module, i, i))(m, f, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto k
	}
	a3 = *I(p.Add(a, u(f)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 28, 4)))
	m.T0[a4].(func(*base.Module, i, i))(m, f, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto k
	}
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = z
	*I(p.Add(a, v(u(b))+56)) = z
	*I(p.Add(a, v(u(b))+52)) = z
	Fn30428(m, f, b+60, b+56, b+52)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	ea = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	eb = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, ea, eb, b+60, b+56, b+52)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(b))+60))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 24, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 0 {
		goto r
	}
	aa = *I(p.Add(a, v(u(b))+56))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 24, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be == 0 {
		goto r
	}
	ab = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, v(u(b))+52)) = 0
	if c != 0 {
		A = ab
		goto l
	}
	x = ab
	goto j
k:
	ca = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	m.T0[cc].(func(*base.Module, i))(m, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	goto g
b:
	b0 = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	am = 0
	*I(p.Add(a, v(u(b))+52)) = am
	if E == am {
		goto C
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 4, 4)))
	m.T0[b2].(func(*base.Module, i))(m, E)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
C:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	an = 0
	*I(p.Add(a, v(u(b))+56)) = an
	if F == an {
		goto D
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 4, 4)))
	m.T0[b5].(func(*base.Module, i))(m, F)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
D:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	ao = 0
	*I(p.Add(a, v(u(b))+60)) = ao
	if G == ao {
		goto E
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 4, 4)))
	m.T0[b8].(func(*base.Module, i))(m, G)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
E:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(ei)
		m.ExcPending = 1
	}
	goto k
s:
	aj = *I(p.Add(a, v(u(b))+52))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	bA = *I(p.Add(a, v(u(aj))+4))
	q = bA
F:
	if q != bz {
		goto G
	}
	ak = *I(p.Add(a, v(u(b))+56))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	bC = *I(p.Add(a, v(u(ak))+4))
	r = bC
H:
	if r != bB {
		goto I
	}
	al = *I(p.Add(a, v(u(b))+60))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	bE = *I(p.Add(a, v(u(al))+4))
	h = bE
J:
	if h != bD {
		goto K
	}
	n = c
	goto e
l:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	m.T0[bx].(func(*base.Module, i))(m, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	n = A
	goto e
r:
	ac = *I(p.Add(a, v(u(b))+52))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 24, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, ac)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi == 0 {
		goto t
	}
	ad = *I(p.Add(a, v(u(b))+60))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 24, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm == 0 {
		goto t
	}
	ae = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, v(u(b))+56)) = 0
	if c != 0 {
		A = ae
		goto l
	}
	n = ae
	goto e
t:
	af = *I(p.Add(a, v(u(b))+52))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 24, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, af)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if bq == 0 {
		goto s
	}
	ag = *I(p.Add(a, v(u(b))+56))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 24, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, ag)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu == 0 {
		goto s
	}
	ah = *I(p.Add(a, v(u(b))+60))
	ai = 0
	*I(p.Add(a, v(u(b))+60)) = ai
	if c == ai {
		n = ah
		goto e
	}
	A = ah
	goto l
G:
	C = Fn30455(m, b+8, q)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 28, 4)))
	m.T0[bT].(func(*base.Module, i, i))(m, c, C)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto L
	}
	bY = Fn30680(m, C)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	q = q + 44
	goto F
I:
	B = Fn30459(m, b+8, r)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 28, 4)))
	m.T0[bK].(func(*base.Module, i, i))(m, c, B)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto M
	}
	bP = Fn30458(m, B)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	r = r + 20
	goto H
K:
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ee
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = ef
	*I(p.Add(a, v(u(b))+8)) = 10841320
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 28, 4)))
	m.T0[bG].(func(*base.Module, i, i))(m, c, b+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	h = h + 24
	goto J
M:
	bM = i(m.ExcTag)
	eg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bN = Fn30458(m, B)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(eg)
		m.ExcPending = 1
	}
	goto b
L:
	bV = i(m.ExcTag)
	eh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bW = Fn30680(m, C)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(eh)
		m.ExcPending = 1
	}
	goto b
z:
	ck = i(m.ExcTag)
	el = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, H)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(el)
		m.ExcPending = 1
	}
	goto a
m:
	T = *I(p.Add(a, v(u(b))+56))
	aG = 0
	*I(p.Add(a, v(u(b))+56)) = aG
	if T == aG {
		goto N
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 4, 4)))
	m.T0[dT].(func(*base.Module, i))(m, T)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
N:
	U = *I(p.Add(a, v(u(b))+60))
	aH = 0
	*I(p.Add(a, v(u(b))+60)) = aH
	if U == aH {
		y = w
		o = g
		goto d
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 4, 4)))
	m.T0[dW].(func(*base.Module, i))(m, U)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	y = w
	o = g
	goto d
h:
	S = *I(p.Add(a, v(u(b))+52))
	aF = 0
	*I(p.Add(a, v(u(b))+52)) = aF
	if S == aF {
		w = l
		goto m
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 4, 4)))
	m.T0[dQ].(func(*base.Module, i))(m, S)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	w = l
	goto m
f:
	dL = i(m.ExcTag)
	es = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if e == 0 {
		goto O
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 4, 4)))
	m.T0[dN].(func(*base.Module, i))(m, e)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
O:
	{
		m.ExcTag = u(dL)
		m.ExcVals[0] = v(es)
		m.ExcPending = 1
	}
	goto a
p:
	g = Fn30682(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto f
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 28, 4)))
	m.T0[cy].(func(*base.Module, i, i))(m, g, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto n
	}
	cA = *I(p.Add(a, u(g)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 28, 4)))
	m.T0[cB].(func(*base.Module, i, i))(m, g, l2)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto n
	}
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = K
	*I(p.Add(a, v(u(b))+56)) = K
	*I(p.Add(a, v(u(b))+52)) = K
	Fn30428(m, g, b+60, b+56, b+52)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	ec = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	ed = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, ec, ed, b+60, b+56, b+52)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	ap = *I(p.Add(a, v(u(b))+60))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 24, 4)))
	cH = m.T0[cG].(func(*base.Module, i) i)(m, ap)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	if cH == 0 {
		goto u
	}
	aq = *I(p.Add(a, v(u(b))+56))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 24, 4)))
	cL = m.T0[cK].(func(*base.Module, i) i)(m, aq)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	if cL == 0 {
		goto u
	}
	ar = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, v(u(b))+52)) = 0
	if e != 0 {
		L = ar
		goto o
	}
	w = ar
	goto m
n:
	dH = i(m.ExcTag)
	er = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 4, 4)))
	m.T0[dJ].(func(*base.Module, i))(m, g)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	{
		m.ExcTag = u(dH)
		m.ExcVals[0] = v(er)
		m.ExcPending = 1
	}
	goto f
c:
	dx = i(m.ExcTag)
	eq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	aC = 0
	*I(p.Add(a, v(u(b))+52)) = aC
	if P == aC {
		goto P
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 4, 4)))
	m.T0[dz].(func(*base.Module, i))(m, P)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
P:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	aD = 0
	*I(p.Add(a, v(u(b))+56)) = aD
	if Q == aD {
		goto Q
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 4, 4)))
	m.T0[dC].(func(*base.Module, i))(m, Q)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
Q:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	aE = 0
	*I(p.Add(a, v(u(b))+60)) = aE
	if R == aE {
		goto R
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 4, 4)))
	m.T0[dF].(func(*base.Module, i))(m, R)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
R:
	{
		m.ExcTag = u(dx)
		m.ExcVals[0] = v(eq)
		m.ExcPending = 1
	}
	goto n
v:
	az = *I(p.Add(a, v(u(b))+52))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	c7 = *I(p.Add(a, v(u(az))+4))
	s = c7
S:
	if s != c6 {
		goto T
	}
	aA = *I(p.Add(a, v(u(b))+56))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	c9 = *I(p.Add(a, v(u(aA))+4))
	t = c9
U:
	if t != c8 {
		goto V
	}
	aB = *I(p.Add(a, v(u(b))+60))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	db = *I(p.Add(a, v(u(aB))+4))
	k = db
W:
	if k != da {
		goto X
	}
	l = e
	goto h
o:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 4, 4)))
	m.T0[c4].(func(*base.Module, i))(m, e)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	l = L
	goto h
u:
	as = *I(p.Add(a, v(u(b))+52))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 24, 4)))
	cP = m.T0[cO].(func(*base.Module, i) i)(m, as)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto c
	}
	if cP == 0 {
		goto w
	}
	at = *I(p.Add(a, v(u(b))+60))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 24, 4)))
	cT = m.T0[cS].(func(*base.Module, i) i)(m, at)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto c
	}
	if cT == 0 {
		goto w
	}
	au = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, v(u(b))+56)) = 0
	if e != 0 {
		L = au
		goto o
	}
	l = au
	goto h
w:
	av = *I(p.Add(a, v(u(b))+52))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 24, 4)))
	cX = m.T0[cW].(func(*base.Module, i) i)(m, av)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto c
	}
	if cX == 0 {
		goto v
	}
	aw = *I(p.Add(a, v(u(b))+56))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 24, 4)))
	c1 = m.T0[c0].(func(*base.Module, i) i)(m, aw)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto c
	}
	if c1 == 0 {
		goto v
	}
	ax = *I(p.Add(a, v(u(b))+60))
	ay = 0
	*I(p.Add(a, v(u(b))+60)) = ay
	if e == ay {
		l = ax
		goto h
	}
	L = ax
	goto o
T:
	O = Fn30508(m, b+8, s)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto c
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 28, 4)))
	m.T0[dq].(func(*base.Module, i, i))(m, e, O)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto Y
	}
	dv = Fn30684(m, O)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	s = s + 44
	goto S
V:
	N = Fn30512(m, b+8, t)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto c
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 28, 4)))
	m.T0[dh].(func(*base.Module, i, i))(m, e, N)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto Z
	}
	dm = Fn30511(m, N)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto c
	}
	t = t + 20
	goto U
X:
	em = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = em
	en = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = en
	*I(p.Add(a, v(u(b))+8)) = 10841392
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 28, 4)))
	m.T0[dd].(func(*base.Module, i, i))(m, e, b+8)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	k = k + 24
	goto W
Z:
	dj = i(m.ExcTag)
	eo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dk = Fn30511(m, N)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	{
		m.ExcTag = u(dj)
		m.ExcVals[0] = v(eo)
		m.ExcPending = 1
	}
	goto c
Y:
	ds = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dt = Fn30684(m, O)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(ep)
		m.ExcPending = 1
	}
	goto c
	goto a
}
func Fn36830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, G, as, at, au, av, H, aw, ax, ay, az, J, aA, aB, aC i
	var aD, K, aE, aF, aG, aH, L, aI, aJ, aK, aL, N, aM, aN, aO, aP i
	var O, aQ, P, aR, Q, aS, aT, aU, aV, R, aW, aX, aY, aZ, n, a0 i
	var a1, a2, a3, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, o, bd, q i
	var be, bf, bg, bh, z, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, r, bw, bx, by, bz, g, bA, x, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, S, bN, bO, bP, s, bQ, bR, bS, bT i
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 i
	var ca, cb, cc, d, cd, ce, cf, cg, T, ch, ci, cj, U, ck, V, cl i
	var cm, cn, co, k, cp, cq, cr, W, cs, ct, cu, X, cv, cw, cx, cy i
	var cz, Y, cA, cB, cC, Z, cD, aa, cE, cF, ab, cG, cH, cI, t, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, ac, cY i
	var cZ, c0, c1, c2, c3, c4, A, c5, c6, c7, B, c8, c9, da, c, db i
	var dc, dd, de, l, df, dg, dh, ad, di, dj, dk, ae, dl, dm, dn, do i
	var dp, af, dq, dr, ds, ag, dt, ah, du, dv, dw, dx, h, dy, dz, dA i
	var ai, dB, dC, dD, aj, dE, dF, dG, dH, dI, dJ, dK, ak, dL, dM, dN i
	var al, dO, dP, dQ, am, dR, dS, dT, w, dU, dV, dW, dX, dY, dZ, an i
	var d0, d1, d2, ao, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee i
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu i
	var ev, ew, ex, ey, ap, C, ez, eA, eB, aq, eC, eD, eE, eF, y, D i
	var eG, eH, eI, E, F, eJ, eK, eL, f i
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX j
	ar = m.G0
	b = ar - 64
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 2 {
		goto h
	}
	H = *I(p.Add(a, u(l2)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, H)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 3 {
		goto h
	}
	J = *I(p.Add(a, u(l2)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, J)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 5 {
		goto h
	}
	K = *I(p.Add(a, u(l2)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, K)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 6 {
		goto h
	}
	L = *I(p.Add(a, u(l2)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, L)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 7 {
		goto h
	}
	N = *I(p.Add(a, u(l2)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 899271
	O = aO + -1
	if 6 < u(O) {
		P = 842672
		goto p
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(O<<2)), 10844992, 4)))
	P = aQ
p:
	*I(p.Add(a, v(u(b))+48)) = P
	Fn52178(m, 4032, 0, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = 1
c:
	m.G0 = b + 64
	return f
h:
	Q = *I(p.Add(a, u(l2)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	switch aU + -2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		f = 1
		goto c
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	}
a:
	return 0
v:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = n
	F = 0
	if E == F {
		f = F
		goto c
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 4, 4)))
	m.T0[eK].(func(*base.Module, i))(m, E)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	f = F
	goto c
s:
	eF = *I(p.Add(a, u(l2)))
	y = 0
	*I(p.Add(a, u(l2))) = y
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = eF
	if D == y {
		f = y
		goto c
	}
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(eG)), 4, 4)))
	m.T0[eH].(func(*base.Module, i))(m, D)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	f = y
	goto c
t:
	c = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 16, 4)))
	dd = m.T0[dc].(func(*base.Module, i) i)(m, c)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto k
	}
	l = Fn34805(m, dd)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto k
	}
w:
	dg = *I(p.Add(a, u(c)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 40, 4)))
	ad = m.T0[dh].(func(*base.Module, i) i)(m, c)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto d
	}
	if ad != 0 {
		goto x
	}
	dj = *I(p.Add(a, u(c)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 56, 4)))
	ae = m.T0[dk].(func(*base.Module, i) i)(m, c)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto d
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 40, 4)))
	do = m.T0[dn].(func(*base.Module, i) i)(m, ae)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto d
	}
	af = *I(p.Add(a, u(c)))
	if do == 1 {
		goto y
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	dr = m.T0[dq].(func(*base.Module, i) i)(m, c)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 899271
	ag = dr + -1
	if 6 < u(ag) {
		ah = 842672
		goto z
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ag<<2)), 10844992, 4)))
	ah = dt
z:
	*I(p.Add(a, u(b))) = ah
	Fn52178(m, 4032, 0, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto d
	}
	C = l
A:
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ez)), 4, 4)))
	m.T0[eA].(func(*base.Module, i))(m, C)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aq = ad ^ 1
B:
	eC = *I(p.Add(a, u(c)))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 4, 4)))
	m.T0[eD].(func(*base.Module, i))(m, c)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	f = aq
	goto c
u:
	d = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 24, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto f
	}
	T = *I(p.Add(a, u(d)))
	if cf == 0 {
		goto C
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ci = m.T0[ch].(func(*base.Module, i) i)(m, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 899271
	U = ci + -1
	if 6 < u(U) {
		V = 842672
		goto D
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10844992, 4)))
	V = ck
D:
	*I(p.Add(a, v(u(b))+16)) = V
	Fn52178(m, 4032, 0, b+16)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto f
	}
	B = 1
m:
	c8 = *I(p.Add(a, u(d)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 4, 4)))
	m.T0[c9].(func(*base.Module, i))(m, d)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	f = B
	goto c
r:
	e = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 16, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto l
	}
	o = Fn34805(m, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto l
	}
	q = 0
E:
	be = *I(p.Add(a, u(e)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 40, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto g
	}
	if u(q) < u(bg) {
		goto F
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = o
	if z == 0 {
		goto G
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	m.T0[bj].(func(*base.Module, i))(m, z)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
G:
	bl = *I(p.Add(a, u(e)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	m.T0[bm].(func(*base.Module, i))(m, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	f = 0
	goto c
q:
	R = *I(p.Add(a, u(l2)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 16, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, R)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto n
	}
	n = Fn34805(m, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto n
	}
	a1 = *I(p.Add(a, u(l2)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 28, 4)))
	m.T0[a3].(func(*base.Module, i, i))(m, n, a1)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		goto v
	}
	a5 = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	m.T0[a7].(func(*base.Module, i))(m, n)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto a
n:
	goto a
l:
	b9 = i(m.ExcTag)
	eQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	m.T0[cb].(func(*base.Module, i))(m, e)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(eQ)
		m.ExcPending = 1
	}
	goto a
g:
	b5 = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 4, 4)))
	m.T0[b7].(func(*base.Module, i))(m, o)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto l
F:
	if q != 0 {
		goto H
	}
	bo = *I(p.Add(a, u(e)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 44, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto g
	}
	r = bq
I:
	bw = *I(p.Add(a, u(e)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 16, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, e)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto g
	}
	g = Fn34723(m, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto g
	}
	x = 0
J:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 44, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, r)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto i
	}
	if u(x) < u(bD) {
		goto K
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 28, 4)))
	m.T0[bG].(func(*base.Module, i, i))(m, o, g)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto i
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	m.T0[bJ].(func(*base.Module, i))(m, g)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	q = q + 1
	goto E
H:
	bs = *I(p.Add(a, u(e)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 48, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i) i)(m, e, q+-1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto g
	}
	r = bu
	goto I
L:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	m.T0[b3].(func(*base.Module, i))(m, s)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	x = x + 1
	goto J
i:
	bY = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	m.T0[b0].(func(*base.Module, i))(m, g)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto g
K:
	bL = *I(p.Add(a, u(r)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 68, 4)))
	S = m.T0[bM].(func(*base.Module, i, i) i)(m, r, x)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto i
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	s = m.T0[bP].(func(*base.Module, i) i)(m, S)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto i
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 28, 4)))
	m.T0[bS].(func(*base.Module, i, i))(m, g, s)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		goto L
	}
	bU = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 4, 4)))
	m.T0[bW].(func(*base.Module, i))(m, s)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	goto i
o:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 4, 4)))
	m.T0[c6].(func(*base.Module, i))(m, A)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	B = W ^ 1
	goto m
f:
	c1 = i(m.ExcTag)
	eT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 4, 4)))
	m.T0[c3].(func(*base.Module, i))(m, d)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c1)
		m.ExcVals[0] = v(eT)
		m.ExcPending = 1
	}
	goto a
C:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	cn = m.T0[cm].(func(*base.Module, i) i)(m, d)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto f
	}
	k = Fn34805(m, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto f
	}
M:
	cq = *I(p.Add(a, u(d)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 40, 4)))
	W = m.T0[cr].(func(*base.Module, i) i)(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto e
	}
	if W != 0 {
		goto N
	}
	ct = *I(p.Add(a, u(d)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 56, 4)))
	X = m.T0[cu].(func(*base.Module, i) i)(m, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto e
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 12, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, X)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto e
	}
	Y = *I(p.Add(a, u(d)))
	if cy == 2 {
		goto O
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	cB = m.T0[cA].(func(*base.Module, i) i)(m, d)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 899271
	Z = cB + -1
	if 6 < u(Z) {
		aa = 842672
		goto P
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(Z<<2)), 10844992, 4)))
	aa = cD
P:
	*I(p.Add(a, v(u(b))+32)) = aa
	Fn52178(m, 4032, 0, b+32)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto e
	}
	A = k
	goto o
Q:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 4, 4)))
	m.T0[cZ].(func(*base.Module, i))(m, t)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto M
N:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = k
	if ac != 0 {
		A = ac
		goto o
	}
	B = 0
	goto m
e:
	cU = i(m.ExcTag)
	eS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 4, 4)))
	m.T0[cW].(func(*base.Module, i))(m, k)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(eS)
		m.ExcPending = 1
	}
	goto f
O:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 4)))
	ab = m.T0[cF].(func(*base.Module, i) i)(m, d)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto e
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 8, 4)))
	t = m.T0[cI].(func(*base.Module, i) i)(m, ab)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto e
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 28, 4)))
	m.T0[cL].(func(*base.Module, i, i))(m, k, t)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto R
	}
	cN = *I(p.Add(a, u(d)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 36, 4)))
	m.T0[cO].(func(*base.Module, i))(m, d)
	a = m.M
	cP = m.ExcPending
	if cP == 0 {
		goto Q
	}
R:
	cQ = i(m.ExcTag)
	eR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 4, 4)))
	m.T0[cS].(func(*base.Module, i))(m, t)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(eR)
		m.ExcPending = 1
	}
	goto e
x:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = l
	if ap != 0 {
		C = ap
		goto A
	}
	aq = 0
	goto B
k:
	ev = i(m.ExcTag)
	eX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 4, 4)))
	m.T0[ex].(func(*base.Module, i))(m, c)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	{
		m.ExcTag = u(ev)
		m.ExcVals[0] = v(eX)
		m.ExcPending = 1
	}
	goto a
d:
	er = i(m.ExcTag)
	eW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	es = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 4, 4)))
	m.T0[et].(func(*base.Module, i))(m, l)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	{
		m.ExcTag = u(er)
		m.ExcVals[0] = v(eW)
		m.ExcPending = 1
	}
	goto k
y:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	dw = m.T0[dv].(func(*base.Module, i) i)(m, c)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto d
	}
	h = Fn34723(m, dw)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto d
	}
S:
	dz = *I(p.Add(a, u(c)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 56, 4)))
	ai = m.T0[dA].(func(*base.Module, i) i)(m, c)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 44, 4)))
	aj = m.T0[dD].(func(*base.Module, i) i)(m, ai)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 40, 4)))
	dH = m.T0[dG].(func(*base.Module, i) i)(m, aj)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	if dH != 0 {
		goto T
	}
	dJ = *I(p.Add(a, u(c)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 56, 4)))
	ak = m.T0[dK].(func(*base.Module, i) i)(m, c)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 44, 4)))
	al = m.T0[dN].(func(*base.Module, i) i)(m, ak)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 60, 4)))
	am = m.T0[dQ].(func(*base.Module, i) i)(m, al)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 8, 4)))
	w = m.T0[dT].(func(*base.Module, i) i)(m, am)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 28, 4)))
	m.T0[dW].(func(*base.Module, i, i))(m, h, w)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto j
	}
	dY = *I(p.Add(a, u(c)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 56, 4)))
	an = m.T0[dZ].(func(*base.Module, i) i)(m, c)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto j
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 44, 4)))
	ao = m.T0[d2].(func(*base.Module, i) i)(m, an)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto j
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 36, 4)))
	m.T0[d5].(func(*base.Module, i))(m, ao)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto j
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 4, 4)))
	m.T0[ep].(func(*base.Module, i))(m, w)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto S
U:
	el = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 4, 4)))
	m.T0[em].(func(*base.Module, i))(m, h)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto w
b:
	eh = i(m.ExcTag)
	eV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 4, 4)))
	m.T0[ej].(func(*base.Module, i))(m, h)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	{
		m.ExcTag = u(eh)
		m.ExcVals[0] = v(eV)
		m.ExcPending = 1
	}
	goto d
T:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 28, 4)))
	m.T0[ec].(func(*base.Module, i, i))(m, l, h)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	ee = *I(p.Add(a, u(c)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 36, 4)))
	m.T0[ef].(func(*base.Module, i))(m, c)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto b
	}
	goto U
j:
	d7 = i(m.ExcTag)
	eU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(d8)), 4, 4)))
	m.T0[d9].(func(*base.Module, i))(m, w)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	{
		m.ExcTag = u(d7)
		m.ExcVals[0] = v(eU)
		m.ExcPending = 1
	}
	goto b
	goto a
}
func Fn41449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var cC, c, as, a2, cD, a3, a4, cE, a5, o, O, a6, a7, a8, a9, ba i
	var at, au, cF, bb, cG, bc, cH, cI, cJ, cK, cL, bd, cM, be, bf, bg i
	var cN, bh, cO, cP, bi, cQ, cR, cS, cT, bj, bk, bl, bm, bn, av, aw i
	var e, ax, bo, cU, cV, bp, cW, cX, bq, q, cY, cZ, br, r, c0, c1 i
	var c2, s, t, ay, az, P, c3, aA, c4, c5, c6, Q, R, g, bs, bt i
	var c7, S, bu, c8, c9, T, da, bv, U, db, dc, dd, de, df, dg, bw i
	var V, dh, bx, W, di, by, dj, dk, bz, dl, dm, bA, dn, bB, do, aB i
	var dp, dq, dr, ds, aC, bC, X, w, bD, dt, du, bE, dv, dw, bF, Y i
	var aD, dx, dy, bG, dz, aE, dA, bH, bI, bJ, l, dB, bK, dC, aF, bL i
	var bM, bN, bO, dD, dE, aG, x, Z, aa, dF, dG, dH, bP, bQ, bR, aH i
	var bS, bT, aI, bU, dI, aJ, aK, dJ, dK, ab, dL, bV, y, dM, bW, dN i
	var dO, bX, dP, dQ, dR, f, dS, dT, dU, dV, aL, n, aM, aN, z, dW i
	var bY, dX, bZ, b0, dY, dZ, b1, b2, b3, b4, ac, b5, A, d0, d1, d2 i
	var C, E, aO, aP, ad, d3, aQ, d4, d5, d6, ae, af, k, b6, b7, d7 i
	var ag, b8, d8, d9, ah, ea, eb, ec, b9, ai, ca, ed, ee, aR, cb, ef i
	var aS, eg, F, eh, ei, ej, cc, ek, aT, aU, el, cd, em, en, eo, ce i
	var aj, ep, eq, cf, ak, cg, ch, ci, er, es, et, cj, eu, al, ev, ck i
	var ew, am, ex, ey, ez, eA, eB, an, cl, eC, cm, cn, eD, aV, co, eE i
	var aW, aX, eF, eG, aY, eH, G, cp, eI, eJ, eK, cq, eL, ao, cr, eM i
	var aZ, a0, eN, cs, ct, cu, eO, eP, eQ, eR, cv, ap, K, a1 i
	var eS, eT, eU, cw, cx, eV, eW, eX, cy, eY, cz, eZ j
	var L, cA, aq, e0, e1, N, cB, ar d
	_, _, _, _ = ea, eb, em, en
	cC = m.G0
	c = cC - 128
	m.G0 = c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	a4 = cD + a3
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(a2+i(u(a4)>>2)&1073741820)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	o = cE + a4&15*248 + a5*104
	O = o + 40
	a6 = -1
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if a6 < a7 {
		at = a7
		au = a6
		goto r
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 56, 4)))
	if a8 < 0 {
		goto H
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 60, 4)))
	if -1 < a9 {
		at = a9
		au = a8
		goto r
	}
H:
	if l6 != 0 {
		goto I
	}
	ba = 2
J:
	a1 = ba
s:
	m.G0 = c + 128
	return a1
r:
	*I(p.Add(a, u(l3))) = at
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(o+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eS
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(o+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = cF
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = eT
	if au < 0 {
		be = as
		bf = a2
		bg = at
		goto K
	}
	bb = o + 44
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if cG != 0 {
		goto L
	}
	bc = 48
M:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l0+bc)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33562(m, cH, bb, au, cI, cJ, l5)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = *I(p.Add(a, u(l3)))
	bd = *I(p.Add(a, v(u(l0))+56))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	be = bd
	bf = cM
	bg = cL
K:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 4)))
	bh = cN + bg
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bf+i(u(bh)>>2)&1073741820)), 0, 4)))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO+bh&15*248)), 36, 1))))
	if cP != 1 {
		goto N
	}
	if l6 != 0 {
		goto O
	}
	bi = 4
P:
	a1 = bi
	goto s
I:
	ba = 1
	goto J
L:
	bc = 52
	goto M
b:
	return 0
N:
	if l6 == 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 96, 4))) = 1
Q:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 44, 4)))
	cS = m.T0[cR].(func(*base.Module, i) i)(m, l5)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	bj = *I(p.Add(a, v(u(l0))+8))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 16, 4)))
	bm = *I(p.Add(a, u(l3)))
	bn = bl + bm
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bk+i(u(bn)>>2)&1073741820)), 0, 4)))
	aw = bn & 15
	e = av + aw*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if u(cS) < 2 {
		goto t
	}
	if 1 <= ax {
		goto R
	}
	bp = 0
S:
	if bm == l1 {
		goto T
	}
	if bp == 0 {
		goto t
	}
T:
	*I(p.Add(a, u(l4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	ch = 5
	ci = *I(p.Add(a, v(u(l0))+56))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 16, 4)))
	et = *I(p.Add(a, u(l3)))
	cj = es + et
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(er+i(u(cj)>>2)&1073741820)), 0, 4)))
	al = eu + cj&15*248
	ev = *I(p.Add(a, u(l4)))
	ck = al + ev*104
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 141, 1))))
	if ew != 0 {
		K = ch
		goto c
	}
	am = ck + 40
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 96, 4)))
	if ex == 2 {
		K = ch
		goto c
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l5, al, ey, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	eB = *I(p.Add(a, u(am)))
	if eB != 4 {
		goto U
	}
	an = 0
V:
	if an == 208 {
		goto u
	}
	cl = al + 136 + an
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4)))
	if eC != 0 {
		goto W
	}
	*I(p.Add(a, u(cl))) = 2
W:
	an = an + 104
	goto V
O:
	bi = 3
	goto P
c:
	a1 = K
	goto s
k:
	eQ = i(m.ExcTag)
	eZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eR = m.G0
	cv = 16
	ap = eR - cv
	m.G0 = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4))) = c + 64
	Fn33451(m, ap+12)
	a = m.M
	m.G0 = ap + cv
	{
		m.ExcTag = u(eQ)
		m.ExcVals[0] = v(eZ)
		m.ExcPending = 1
	}
	goto b
t:
	if 0 < ax {
		bS = aw
		bT = av
		goto v
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if cW != 2 {
		goto l
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if cX != 2 {
		goto l
	}
	eU = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = eU
	cw = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = cw
	*J(p.Add(a, v(u(c))+88)) = cw
	bq = 0
	*I(p.Add(a, v(u(c))+72)) = bq
	cx = 0
	*J(p.Add(a, v(u(c))+64)) = cx
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = cx
	*I(p.Add(a, v(u(c))+80)) = 10841392
	eV = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = eV
	q = bq
X:
	if u(q) < 2 {
		goto Y
	}
	cY = *I(p.Add(a, v(u(c))+104))
	if cY == 0 {
		goto Z
	}
	Fn41021(m, c+64, e)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto w
	}
	br = c + 64
	r = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	c0 = Fn41455(m, l0, r)
	a = m.M
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 88, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	s = base.I32_div_s(c2-r, i(80))
	t = r
	ay = s
aa:
	az = 0
	if ay == az {
		T = az
		goto f
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 4)))
	if P == 0 {
		goto m
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(t+40)), 0, 4)))
	if c3 == 0 {
		goto m
	}
	aA = Fn41455(m, l0, t)
	a = m.M
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	switch c4 + -2 {
	case 0, 2:
		goto ab
	default:
	}
m:
	t = t + 80
	ay = ay + -1
	goto aa
R:
	bo = bl + l1
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bk+i(u(bo)>>2)&1073741820)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU+bo&15*248)), 32, 4)))
	bp = base.B2i32(cV == ax)
	goto S
d:
	if l6 != 0 {
		goto ac
	}
	cg = 2
ad:
	K = cg
	goto c
v:
	aI = *I(p.Add(a, v(u(l0))+12))
	bU = bT + bS*248 + 32
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	aJ = aI + 4
	aK = Fn31453(m, aI, bU, dI, aJ)
	a = m.M
	if aK == aJ {
		goto ae
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 16, 4)))
	if dK <= dJ {
		ab = aK
		goto af
	}
ae:
	ab = aJ
af:
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = eX
	cy = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = cy
	eY = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = eY
	cz = 9221120237041090560
	*J(p.Add(a, v(u(c))+96)) = cz
	*J(p.Add(a, v(u(c))+88)) = cz
	*I(p.Add(a, v(u(c))+72)) = 0
	*J(p.Add(a, v(u(c))+64)) = cy
	*I(p.Add(a, v(u(c))+80)) = 10841392
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	bV = *I(p.Add(a, u(l3)))
	y = dL
ag:
	if y != ab+24 {
		goto ah
	}
	dM = *I(p.Add(a, v(u(c))+104))
	if dM == 0 {
		goto ai
	}
	bW = *I(p.Add(a, v(u(l0))+8))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 16, 4)))
	bX = dO + bV
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dN+i(u(bX)>>2)&1073741820)), 0, 4)))
	Fn41021(m, c+64, dP+bX&15*248)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto k
	}
	dR = *I(p.Add(a, v(u(l0))+8))
	f = Fn41452(m, c+32, dR, ab+20, c+64)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto k
	}
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if dT != 1 {
		ac = 0
		goto g
	}
	dU = *I(p.Add(a, v(u(f))+8))
	dV = *I(p.Add(a, v(u(f))+4))
	aL = -1
	n = dV
	aM = aL
	aN = aL
	z = aL
aj:
	if n == dU {
		goto ak
	}
	dW = *I(p.Add(a, u(f)))
	bY = n + 8
	dX = Fn31572(m, dW, bY)
	a = m.M
	if dX != 0 {
		b1 = aM
		b2 = aN
		b3 = z
		goto al
	}
	bZ = 0
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	if z < bZ {
		goto am
	}
	if aM != b0 {
		ac = bZ
		goto g
	}
am:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	b1 = b0
	b2 = dY
	b3 = dZ
al:
	n = n + 16
	aM = b1
	aN = b2
	z = b3
	goto aj
l:
	bA = 1
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if dn == bA {
		goto an
	}
	bB = -1
ao:
	do = *I(p.Add(a, v(u(e))+136))
	if do == 1 {
		goto ap
	}
	aB = bB
aq:
	*I(p.Add(a, u(l4))) = aB
	if aB != -1 {
		goto a
	}
	dp = *I(p.Add(a, v(u(e))+136))
	if dp != 3 {
		goto ar
	}
	dq = *I(p.Add(a, v(u(e))+240))
	if dq == 3 {
		goto d
	}
ar:
	*I(p.Add(a, u(l4))) = -1
	dr = *I(p.Add(a, v(u(e))+40))
	if dr != 4 {
		goto x
	}
	ds = *I(p.Add(a, v(u(e))+144))
	if ds != 4 {
		goto x
	}
	aC = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 2))) = h(aC)
	*H(p.Add(a, v(u(c))+32)) = h(aC)
	bC = *I(p.Add(a, v(u(l0))+8))
	X = aw*248 + av + 100
	w = aC
as:
	if w != 2 {
		goto at
	}
	bD = i(*B(p.Add(a, v(u(c))+32)))
	dt = i(*B(p.Add(a, v(u(c))+33)))
	if bD != dt {
		goto au
	}
	du = i(*B(p.Add(a, v(u(c))+64)))
	if du == 0 {
		goto av
	}
	*I(p.Add(a, u(l4))) = 0
	bE = 1
	dv = i(*B(p.Add(a, v(u(c))+65)))
	if dv != bE {
		goto a
	}
	e0 = *D(p.Add(a, v(u(e))+192))
	e1 = *D(p.Add(a, v(u(e))+88))
	if base.F64_lt(e0, e1) != 0 {
		aF = bE
		goto n
	}
	goto a
aw:
	q = q + 1
	goto X
y:
	di = *I(p.Add(a, v(u(e))+32))
	if di < 1 {
		goto l
	}
	by = *I(p.Add(a, v(u(l0))+8))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 16, 4)))
	dk = *I(p.Add(a, u(l3)))
	bz = dj + dk
	dl = *I(p.Add(a, v(u(by))+4))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl+i(u(bz)>>2)&1073741820)), 0, 4)))
	bS = bz & 15
	bT = dm
	goto v
Z:
	dh = m.G0
	bx = 16
	W = dh - bx
	m.G0 = W
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = c + 64
	Fn33451(m, W+12)
	a = m.M
	m.G0 = W + bx
	goto y
w:
	df = i(m.ExcTag)
	eW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dg = m.G0
	bw = 16
	V = dg - bw
	m.G0 = V
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = c + 64
	Fn33451(m, V+12)
	a = m.M
	m.G0 = V + bw
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(eW)
		m.ExcPending = 1
	}
	goto b
Y:
	db = *I(p.Add(a, u(l3)))
	dc = *I(p.Add(a, u(l0)))
	dd = *I(p.Add(a, v(u(l0))+4))
	Fn41451(m, c+64, e, e+40+q*104, db, q, c+8, dc, dd, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto w
	}
	goto aw
ax:
	da = m.G0
	bv = 16
	U = da - bv
	m.G0 = U
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4))) = c + 64
	Fn33451(m, U+12)
	a = m.M
	m.G0 = U + bv
	if T == 0 {
		goto y
	}
	goto a
f:
	goto ax
ay:
	if P < 1 {
		T = az
		goto f
	}
	Q = r
	R = 0
	g = s
	L = d(0)
az:
	if s == R {
		goto z
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(Q+24)), 0, 4)))
	if P < bs {
		goto z
	}
	if bs != P {
		S = g
		aq = L
		goto o
	}
	bt = Fn41455(m, l0, Q)
	a = m.M
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 101, 1))))
	if c7 != 0 {
		S = g
		aq = L
		goto o
	}
	cA = *D(p.Add(a, v(u(bt))+48))
	if g == s {
		goto aA
	}
	if base.F64_lt(cA, L) == 0 {
		S = g
		aq = L
		goto o
	}
aA:
	S = R
	aq = cA
o:
	Q = Q + 80
	R = R + 1
	g = S
	L = aq
	goto az
A:
	goto ay
ab:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 88, 4)))
	if c1 == c5 {
		goto A
	}
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 92, 1))))
	if c6 != 1 {
		goto A
	}
	goto m
z:
	if g == s {
		T = 0
		goto f
	}
	bu = r + g*80
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 32, 4)))
	*I(p.Add(a, u(l3))) = c8
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 36, 4)))
	*I(p.Add(a, u(l4))) = c9
	T = 1
	goto f
an:
	bB = bA
	goto ao
ap:
	aB = 0
	goto aq
x:
	bL = 0
	bM = *I(p.Add(a, v(u(c))+12))
	bN = *I(p.Add(a, v(u(c))+8))
	bO = *I(p.Add(a, v(u(e))+128))
	dD = *I(p.Add(a, v(u(e))+44))
	dE = *I(p.Add(a, v(u(e))+148))
	aG = bL
	x = bL
	Z = -208
aB:
	if Z == 0 {
		goto aC
	}
	aa = e + Z
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aa+248)), 0, 4)))
	if dF != 2 {
		aH = x
		goto B
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aa+344)), 0, 4)))
	if dG&-2 == 2 {
		aH = x
		goto B
	}
	if x&1 == 0 {
		goto e
	}
	dH = *I(p.Add(a, v(u(e))+232))
	bP = base.B2i32(bO != -1) & base.B2i32(bO == dH)
	if dD != dE {
		goto aD
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aa+256)), 0, 4)))
	if bP == 0 {
		goto aE
	}
	if bQ != bM {
		goto e
	}
h:
	aH = 1
B:
	aG = aG + 1
	x = aH
	Z = Z + 104
	goto aB
n:
	*I(p.Add(a, u(l4))) = aF
	goto a
av:
	bK = 1
	dC = i(*B(p.Add(a, v(u(c))+65)))
	if dC != bK {
		goto d
	}
	aF = bK
	goto n
au:
	aF = bD ^ 1
	goto n
at:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(X+4)), 0, 4)))
	if bF == -1 {
		goto aF
	}
	Y = bF
aG:
	if Y != -1 {
		goto aH
	}
	l = 0
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64+w)), 0, 1))) = b(l)
	dB = base.B2i32(Y == l1) & l
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32+w)), 0, 1))) = b(dB)
	X = X + 104
	w = w + 1
	goto as
aH:
	aD = 1
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 16, 4)))
	bG = dy + Y
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dx+i(u(bG)>>2)&1073741820)), 0, 4)))
	aE = dz + bG&15*248
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 32, 4)))
	if 0 < dA {
		l = aD
		goto i
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 40, 4)))
	if bH == 2 {
		l = aD
		goto i
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 144, 4)))
	if bI == 2 {
		l = aD
		goto i
	}
	bJ = 4
	l = base.B2i32(bH == bJ) | base.B2i32(bI == bJ)
	goto i
aF:
	Y = dw
	goto aG
aC:
	if x&1 == 0 {
		goto d
	}
	goto a
e:
	*I(p.Add(a, u(l4))) = aG
	goto h
aD:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aa+252)), 0, 4)))
	if bP == 0 {
		goto aI
	}
	if bR != bN {
		goto e
	}
	goto h
aE:
	if bQ == bM {
		goto e
	}
	goto h
aI:
	if bR != bN {
		goto h
	}
	goto e
ai:
	eq = m.G0
	cf = 16
	ak = eq - cf
	m.G0 = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4))) = c + 64
	Fn33451(m, ak+12)
	a = m.M
	m.G0 = ak + cf
	goto d
C:
	if l6 == 0 {
		goto a
	}
	ep = *I(p.Add(a, u(l3)))
	if ep != a3 {
		goto a
	}
	*I(p.Add(a, u(l4))) = a5
	goto a
aJ:
	em = Fn41457(m, f+16)
	a = m.M
	en = Fn41457(m, f+4)
	a = m.M
	eo = m.G0
	ce = 16
	aj = eo - ce
	m.G0 = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4))) = c + 64
	Fn33451(m, aj+12)
	a = m.M
	m.G0 = aj + ce
	goto C
ah:
	ca = *I(p.Add(a, v(u(l0))+8))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 16, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	cb = ee + aR
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ed+i(u(cb)>>2)&1073741820)), 0, 4)))
	aS = ef + cb&15*248
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 36, 1))))
	if eg != 0 {
		goto D
	}
	F = 0
aK:
	if F == 2 {
		goto D
	}
	eh = *I(p.Add(a, u(l0)))
	ei = *I(p.Add(a, v(u(l0))+4))
	Fn41451(m, c+64, aS, aS+40+F*104, aR, F, c+8, eh, ei, base.B2i32(aR == bV))
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto k
	}
	F = F + 1
	goto aK
aL:
	if ac != 0 {
		goto aJ
	}
	b5 = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	d0 = Fn41455(m, l0, A)
	a = m.M
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 88, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 4, 4)))
	C = base.I32_div_s(d2-A, i(80))
	E = A
	aO = C
aM:
	aP = 0
	if aO == aP {
		ah = aP
		goto j
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E+24)), 0, 4)))
	if ad == 0 {
		goto p
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(E+40)), 0, 4)))
	if d3 == 0 {
		goto p
	}
	aQ = Fn41455(m, l0, E)
	a = m.M
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	switch d4 + -2 {
	case 0, 2:
		goto aN
	default:
	}
p:
	E = E + 80
	aO = aO + -1
	goto aM
g:
	goto aL
ak:
	b4 = 0
	if z < b4 {
		ac = b4
		goto g
	}
	*I(p.Add(a, u(l4))) = aN
	*I(p.Add(a, u(l3))) = z
	ac = 1
	goto g
aO:
	ea = Fn41457(m, f+16)
	a = m.M
	eb = Fn41457(m, f+4)
	a = m.M
	ec = m.G0
	b9 = 16
	ai = ec - b9
	m.G0 = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4))) = c + 64
	Fn33451(m, ai+12)
	a = m.M
	m.G0 = ai + b9
	if ah != 0 {
		goto C
	}
	goto d
j:
	goto aO
aP:
	if ad < 1 {
		ah = aP
		goto j
	}
	ae = A
	af = 0
	k = C
	N = d(0)
aQ:
	if C == af {
		goto E
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae+24)), 0, 4)))
	if ad < b6 {
		goto E
	}
	if b6 != ad {
		ag = k
		ar = N
		goto q
	}
	b7 = Fn41455(m, l0, ae)
	a = m.M
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 101, 1))))
	if d7 != 0 {
		ag = k
		ar = N
		goto q
	}
	cB = *D(p.Add(a, v(u(b7))+48))
	if k == C {
		goto aR
	}
	if base.F64_lt(cB, N) == 0 {
		ag = k
		ar = N
		goto q
	}
aR:
	ag = af
	ar = cB
q:
	ae = ae + 80
	af = af + 1
	k = ag
	N = ar
	goto aQ
F:
	goto aP
aN:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 88, 4)))
	if d1 == d5 {
		goto F
	}
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 92, 1))))
	if d6 != 1 {
		goto F
	}
	goto p
E:
	if k == C {
		ah = 0
		goto j
	}
	b8 = A + k*80
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 32, 4)))
	*I(p.Add(a, u(l3))) = d8
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 36, 4)))
	*I(p.Add(a, u(l4))) = d9
	ah = 1
	goto j
D:
	cc = *I(p.Add(a, v(u(y))+4))
	if cc == 0 {
		goto aS
	}
	ek = Fn31424(m, cc)
	a = m.M
	cd = ek
aT:
	y = cd
	goto ag
aS:
	aT = y
aU:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if aT != el {
		aT = aU
		goto aU
	}
	cd = aU
	goto aT
ac:
	cg = 1
	goto ad
u:
	cm = 0
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	if cn < 1 {
		K = cm
		goto c
	}
	eD = *I(p.Add(a, v(u(am))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = cn
	aV = *I(p.Add(a, v(u(l0))+12))
	co = c + 64
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	aW = aV + 4
	aX = Fn31453(m, aV, co, eE, aW)
	a = m.M
	if aX == aW {
		goto aV
	}
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 4)))
	if eG <= eF {
		aY = aX
		goto aW
	}
aV:
	aY = aW
aW:
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 20, 4)))
	G = eH
aX:
	if G == aY+24 {
		K = cm
		goto c
	}
	cp = *I(p.Add(a, v(u(l0))+8))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 4, 4)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 16, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	cq = eJ + eK
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(eI+i(u(cq)>>2)&1073741820)), 0, 4)))
	ao = 0
aY:
	if ao != 208 {
		goto aZ
	}
	cr = *I(p.Add(a, v(u(G))+4))
	if cr == 0 {
		goto a0
	}
	eM = Fn31424(m, cr)
	a = m.M
	cs = eM
a1:
	G = cs
	goto aX
U:
	*I(p.Add(a, v(u(am))+96)) = 2
	goto u
aZ:
	ct = eL + cq&15*248 + ao
	cu = ct + 136
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	if eO != 0 {
		goto G
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(ct+120)), 0, 4)))
	if eP != eD {
		goto G
	}
	*I(p.Add(a, u(cu))) = 2
G:
	ao = ao + 104
	goto aY
a0:
	aZ = G
a2:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if aZ != eN {
		aZ = a0
		goto a2
	}
	cs = a0
	goto a1
}
func Fn41511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var cz, c, a1, cA, cB, a2, a3, cC, a4, o, O, a5, a6, a7, a8, a9 i
	var ba, P, cD, bb, bc, at, cE, cF, cG, cH, cI, bd, cJ, cK, cL, be i
	var cM, cN, bf, cO, cP, cQ, cR, bg, bh, bi, bj, bk, au, av, e, aw i
	var bl, cS, cT, bm, cU, cV, bn, q, cW, cX, bo, r, cY, cZ, c0, s i
	var t, ax, ay, Q, c1, az, c2, c3, c4, R, S, g, bp, bq, c5, T i
	var br, c6, c7, U, c8, bs, V, c9, da, db, dc, dd, de, bt, W, df i
	var bu, X, dg, bv, dh, di, bw, dj, dk, bx, dl, by, dm, aA, dn, do i
	var dp, dq, aB, bz, w, Y, bA, dr, ds, bB, dt, du, bC, Z, aC, dv i
	var dw, bD, dx, aD, dy, bE, bF, bG, l, dz, bH, dA, aE, bI, bJ, bK i
	var bL, dB, dC, x, aa, aF, ab, dD, dE, dF, bM, bN, bO, aG, bP, bQ i
	var aH, bR, dG, aI, aJ, dH, dI, ac, dJ, bS, y, dK, bT, dL, dM, bU i
	var dN, dO, dP, f, dQ, dR, dS, dT, aK, n, aL, aM, z, dU, bV, dV i
	var bW, bX, dW, dX, bY, bZ, b0, b1, ad, b2, A, dY, dZ, d0, C, E i
	var aN, aO, ae, d1, aP, d2, d3, d4, af, ag, k, b3, b4, d5, ah, b5 i
	var d6, d7, ai, d8, d9, ea, b6, aj, b7, eb, ec, aQ, b8, ed, aR, ee i
	var F, ef, eg, eh, b9, ei, aS, aT, ej, ca, ek, el, em, cb, ak, en i
	var eo, cc, al, cd, ce, cf, ep, eq, er, cg, es, am, et, ch, eu, an i
	var ev, ew, ex, ey, ez, ao, ci, eA, cj, ck, eB, aU, cl, eC, aV, aW i
	var eD, eE, aX, eF, G, cm, eG, eH, eI, cn, eJ, ap, co, eK, aY, aZ i
	var eL, cp, cq, cr, eM, eN, eO, eP, cs, aq, K, a0 i
	var eQ, eR, eS, ct, cu, eT, eU, eV, cv, eW, cw, eX j
	var L, cx, ar, eY, eZ, N, cy, as d
	_, _, _, _ = d8, d9, ek, el
	cz = m.G0
	c = cz - 128
	m.G0 = c
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 16, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	a3 = cB + a2
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cA+i(u(a3)>>2)&1073741820)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	o = cC + a3&15*248 + a4*104
	O = o + 40
	a5 = -1
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if a5 < a6 {
		ba = a6
		P = a5
		goto r
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 56, 4)))
	if a7 < 0 {
		goto I
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 60, 4)))
	if -1 < a8 {
		ba = a8
		P = a7
		goto r
	}
I:
	if l6 != 0 {
		goto J
	}
	a9 = 2
K:
	a0 = a9
s:
	m.G0 = c + 128
	return a0
r:
	*I(p.Add(a, u(l3))) = ba
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(o+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eQ
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(o+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = cD
	eR = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = eR
	if P < 0 {
		goto t
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	bc = *I(p.Add(a, v(u(l0))+68))
	at = o + 44
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if cE != 0 {
		goto L
	}
	cF = *I(p.Add(a, v(u(l0))+48))
	Fn33562(m, cF, at, P, bc, bb, l5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
t:
	bd = *I(p.Add(a, v(u(l0))+56))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 16, 4)))
	cL = *I(p.Add(a, u(l3)))
	be = cK + cL
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+i(u(be)>>2)&1073741820)), 0, 4)))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(cM+be&15*248)), 36, 1))))
	if cN != 1 {
		goto M
	}
	if l6 != 0 {
		goto N
	}
	bf = 4
O:
	a0 = bf
	goto s
J:
	a9 = 1
	goto K
L:
	cH = *I(p.Add(a, v(u(l0))+52))
	Fn34544(m, cH, at, P, bc, bb, l5)
	a = m.M
	cI = m.ExcPending
	if cI == 0 {
		goto t
	}
b:
	return 0
M:
	if l6 == 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 96, 4))) = 1
P:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 44, 4)))
	cQ = m.T0[cP].(func(*base.Module, i) i)(m, l5)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	bg = *I(p.Add(a, v(u(l0))+8))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bj = *I(p.Add(a, u(l3)))
	bk = bi + bj
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>2)&1073741820)), 0, 4)))
	av = bk & 15
	e = au + av*248
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if u(cQ) < 2 {
		goto u
	}
	if 1 <= aw {
		goto Q
	}
	bm = 0
R:
	if bj == l1 {
		goto S
	}
	if bm == 0 {
		goto u
	}
S:
	*I(p.Add(a, u(l4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	ce = 5
	cf = *I(p.Add(a, v(u(l0))+56))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 16, 4)))
	er = *I(p.Add(a, u(l3)))
	cg = eq + er
	es = *I(p.Add(a, base.MemoryEA(m, v(u(ep+i(u(cg)>>2)&1073741820)), 0, 4)))
	am = es + cg&15*248
	et = *I(p.Add(a, u(l4)))
	ch = am + et*104
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ch)), 141, 1))))
	if eu != 0 {
		K = ce
		goto c
	}
	an = ch + 40
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 96, 4)))
	if ev == 2 {
		K = ce
		goto c
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l5, am, ew, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto b
	}
	ez = *I(p.Add(a, u(an)))
	if ez != 4 {
		goto T
	}
	ao = 0
U:
	if ao == 208 {
		goto v
	}
	ci = am + 136 + ao
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	if eA != 0 {
		goto V
	}
	*I(p.Add(a, u(ci))) = 2
V:
	ao = ao + 104
	goto U
N:
	bf = 3
	goto O
c:
	a0 = K
	goto s
k:
	eO = i(m.ExcTag)
	eX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eP = m.G0
	cs = 16
	aq = eP - cs
	m.G0 = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4))) = c + 64
	Fn33451(m, aq+12)
	a = m.M
	m.G0 = aq + cs
	{
		m.ExcTag = u(eO)
		m.ExcVals[0] = v(eX)
		m.ExcPending = 1
	}
	goto b
u:
	if 0 < aw {
		bP = av
		bQ = au
		goto w
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if cU != 2 {
		goto l
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if cV != 2 {
		goto l
	}
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = eS
	ct = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = ct
	*J(p.Add(a, v(u(c))+88)) = ct
	bn = 0
	*I(p.Add(a, v(u(c))+72)) = bn
	cu = 0
	*J(p.Add(a, v(u(c))+64)) = cu
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = cu
	*I(p.Add(a, v(u(c))+80)) = 10841392
	eT = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = eT
	q = bn
W:
	if u(q) < 2 {
		goto X
	}
	cW = *I(p.Add(a, v(u(c))+104))
	if cW == 0 {
		goto Y
	}
	Fn41021(m, c+64, e)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto x
	}
	bo = c + 64
	r = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	cY = Fn41514(m, l0, r)
	a = m.M
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 88, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	s = base.I32_div_s(c0-r, i(80))
	t = r
	ax = s
Z:
	ay = 0
	if ax == ay {
		U = ay
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 4)))
	if Q == 0 {
		goto m
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(t+40)), 0, 4)))
	if c1 == 0 {
		goto m
	}
	az = Fn41514(m, l0, t)
	a = m.M
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	switch c2 + -2 {
	case 0, 2:
		goto aa
	default:
	}
m:
	t = t + 80
	ax = ax + -1
	goto Z
Q:
	bl = bi + l1
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bl)>>2)&1073741820)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS+bl&15*248)), 32, 4)))
	bm = base.B2i32(cT == aw)
	goto R
d:
	if l6 != 0 {
		goto ab
	}
	cd = 2
ac:
	K = cd
	goto c
w:
	aH = *I(p.Add(a, v(u(l0))+12))
	bR = bQ + bP*248 + 32
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	aI = aH + 4
	aJ = Fn31453(m, aH, bR, dG, aI)
	a = m.M
	if aJ == aI {
		goto ad
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	if dI <= dH {
		ac = aJ
		goto ae
	}
ad:
	ac = aI
ae:
	eV = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = eV
	cv = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = cv
	eW = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = eW
	cw = 9221120237041090560
	*J(p.Add(a, v(u(c))+96)) = cw
	*J(p.Add(a, v(u(c))+88)) = cw
	*I(p.Add(a, v(u(c))+72)) = 0
	*J(p.Add(a, v(u(c))+64)) = cv
	*I(p.Add(a, v(u(c))+80)) = 10841392
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	bS = *I(p.Add(a, u(l3)))
	y = dJ
af:
	if y != ac+24 {
		goto ag
	}
	dK = *I(p.Add(a, v(u(c))+104))
	if dK == 0 {
		goto ah
	}
	bT = *I(p.Add(a, v(u(l0))+8))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 16, 4)))
	bU = dM + bS
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dL+i(u(bU)>>2)&1073741820)), 0, 4)))
	Fn41021(m, c+64, dN+bU&15*248)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto k
	}
	dP = *I(p.Add(a, v(u(l0))+8))
	f = Fn41452(m, c+32, dP, ac+20, c+64)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto k
	}
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if dR != 1 {
		ad = 0
		goto g
	}
	dS = *I(p.Add(a, v(u(f))+8))
	dT = *I(p.Add(a, v(u(f))+4))
	aK = -1
	n = dT
	aL = aK
	aM = aK
	z = aK
ai:
	if n == dS {
		goto aj
	}
	dU = *I(p.Add(a, u(f)))
	bV = n + 8
	dV = Fn31572(m, dU, bV)
	a = m.M
	if dV != 0 {
		bY = aL
		bZ = aM
		b0 = z
		goto ak
	}
	bW = 0
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	if z < bW {
		goto al
	}
	if aL != bX {
		ad = bW
		goto g
	}
al:
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bY = bX
	bZ = dW
	b0 = dX
ak:
	n = n + 16
	aL = bY
	aM = bZ
	z = b0
	goto ai
l:
	bx = 1
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if dl == bx {
		goto am
	}
	by = -1
an:
	dm = *I(p.Add(a, v(u(e))+136))
	if dm == 1 {
		goto ao
	}
	aA = by
ap:
	*I(p.Add(a, u(l4))) = aA
	if aA != -1 {
		goto a
	}
	dn = *I(p.Add(a, v(u(e))+136))
	if dn != 3 {
		goto aq
	}
	do = *I(p.Add(a, v(u(e))+240))
	if do == 3 {
		goto d
	}
aq:
	*I(p.Add(a, u(l4))) = -1
	dp = *I(p.Add(a, v(u(e))+40))
	if dp != 4 {
		goto y
	}
	dq = *I(p.Add(a, v(u(e))+144))
	if dq != 4 {
		goto y
	}
	aB = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 2))) = h(aB)
	*H(p.Add(a, v(u(c))+32)) = h(aB)
	bz = *I(p.Add(a, v(u(l0))+8))
	w = aB
	Y = av*248 + au + 100
ar:
	if w != 2 {
		goto as
	}
	bA = i(*B(p.Add(a, v(u(c))+32)))
	dr = i(*B(p.Add(a, v(u(c))+33)))
	if bA != dr {
		goto at
	}
	ds = i(*B(p.Add(a, v(u(c))+64)))
	if ds == 0 {
		goto au
	}
	*I(p.Add(a, u(l4))) = 0
	bB = 1
	dt = i(*B(p.Add(a, v(u(c))+65)))
	if dt != bB {
		goto a
	}
	eY = *D(p.Add(a, v(u(e))+192))
	eZ = *D(p.Add(a, v(u(e))+88))
	if base.F64_lt(eY, eZ) != 0 {
		aE = bB
		goto n
	}
	goto a
av:
	q = q + 1
	goto W
z:
	dg = *I(p.Add(a, v(u(e))+32))
	if dg < 1 {
		goto l
	}
	bv = *I(p.Add(a, v(u(l0))+8))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 16, 4)))
	di = *I(p.Add(a, u(l3)))
	bw = dh + di
	dj = *I(p.Add(a, v(u(bv))+4))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj+i(u(bw)>>2)&1073741820)), 0, 4)))
	bP = bw & 15
	bQ = dk
	goto w
Y:
	df = m.G0
	bu = 16
	X = df - bu
	m.G0 = X
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4))) = c + 64
	Fn33451(m, X+12)
	a = m.M
	m.G0 = X + bu
	goto z
x:
	dd = i(m.ExcTag)
	eU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	de = m.G0
	bt = 16
	W = de - bt
	m.G0 = W
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = c + 64
	Fn33451(m, W+12)
	a = m.M
	m.G0 = W + bt
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(eU)
		m.ExcPending = 1
	}
	goto b
X:
	c9 = *I(p.Add(a, u(l3)))
	da = *I(p.Add(a, u(l0)))
	db = *I(p.Add(a, v(u(l0))+4))
	Fn41513(m, c+64, e, e+40+q*104, c9, q, c+8, da, db, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto x
	}
	goto av
aw:
	c8 = m.G0
	bs = 16
	V = c8 - bs
	m.G0 = V
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = c + 64
	Fn33451(m, V+12)
	a = m.M
	m.G0 = V + bs
	if U == 0 {
		goto z
	}
	goto a
f:
	goto aw
ax:
	if Q < 1 {
		U = ay
		goto f
	}
	R = r
	S = 0
	g = s
	L = d(0)
ay:
	if s == S {
		goto A
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(R+24)), 0, 4)))
	if Q < bp {
		goto A
	}
	if bp != Q {
		T = g
		ar = L
		goto o
	}
	bq = Fn41514(m, l0, R)
	a = m.M
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 101, 1))))
	if c5 != 0 {
		T = g
		ar = L
		goto o
	}
	cx = *D(p.Add(a, v(u(bq))+48))
	if g == s {
		goto az
	}
	if base.F64_lt(cx, L) == 0 {
		T = g
		ar = L
		goto o
	}
az:
	T = S
	ar = cx
o:
	R = R + 80
	S = S + 1
	g = T
	L = ar
	goto ay
B:
	goto ax
aa:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 88, 4)))
	if cZ == c3 {
		goto B
	}
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 92, 1))))
	if c4 != 1 {
		goto B
	}
	goto m
A:
	if g == s {
		U = 0
		goto f
	}
	br = r + g*80
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 32, 4)))
	*I(p.Add(a, u(l3))) = c6
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 36, 4)))
	*I(p.Add(a, u(l4))) = c7
	U = 1
	goto f
am:
	by = bx
	goto an
ao:
	aA = 0
	goto ap
y:
	bI = 0
	bJ = *I(p.Add(a, v(u(c))+12))
	bK = *I(p.Add(a, v(u(c))+8))
	bL = *I(p.Add(a, v(u(e))+128))
	dB = *I(p.Add(a, v(u(e))+44))
	dC = *I(p.Add(a, v(u(e))+148))
	x = bI
	aa = -208
	aF = bI
aA:
	if aa == 0 {
		goto aB
	}
	ab = e + aa
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(ab+248)), 0, 4)))
	if dD != 2 {
		aG = x
		goto C
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(ab+344)), 0, 4)))
	if dE&-2 == 2 {
		aG = x
		goto C
	}
	if x&1 == 0 {
		goto e
	}
	dF = *I(p.Add(a, v(u(e))+232))
	bM = base.B2i32(bL != -1) & base.B2i32(bL == dF)
	if dB != dC {
		goto aC
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ab+256)), 0, 4)))
	if bM == 0 {
		goto aD
	}
	if bN != bJ {
		goto e
	}
h:
	aG = 1
C:
	x = aG
	aa = aa + 104
	aF = aF + 1
	goto aA
n:
	*I(p.Add(a, u(l4))) = aE
	goto a
au:
	bH = 1
	dA = i(*B(p.Add(a, v(u(c))+65)))
	if dA != bH {
		goto d
	}
	aE = bH
	goto n
at:
	aE = bA ^ 1
	goto n
as:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(Y+4)), 0, 4)))
	if bC == -1 {
		goto aE
	}
	Z = bC
aF:
	if Z != -1 {
		goto aG
	}
	l = 0
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64+w)), 0, 1))) = b(l)
	dz = base.B2i32(Z == l1) & l
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32+w)), 0, 1))) = b(dz)
	w = w + 1
	Y = Y + 104
	goto ar
aG:
	aC = 1
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 16, 4)))
	bD = dw + Z
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dv+i(u(bD)>>2)&1073741820)), 0, 4)))
	aD = dx + bD&15*248
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	if 0 < dy {
		l = aC
		goto i
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 40, 4)))
	if bE == 2 {
		l = aC
		goto i
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 144, 4)))
	if bF == 2 {
		l = aC
		goto i
	}
	bG = 4
	l = base.B2i32(bE == bG) | base.B2i32(bF == bG)
	goto i
aE:
	Z = du
	goto aF
aB:
	if x&1 == 0 {
		goto d
	}
	goto a
e:
	*I(p.Add(a, u(l4))) = aF
	goto h
aC:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ab+252)), 0, 4)))
	if bM == 0 {
		goto aH
	}
	if bO != bK {
		goto e
	}
	goto h
aD:
	if bN == bJ {
		goto e
	}
	goto h
aH:
	if bO != bK {
		goto h
	}
	goto e
ah:
	eo = m.G0
	cc = 16
	al = eo - cc
	m.G0 = al
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4))) = c + 64
	Fn33451(m, al+12)
	a = m.M
	m.G0 = al + cc
	goto d
D:
	if l6 == 0 {
		goto a
	}
	en = *I(p.Add(a, u(l3)))
	if en != a2 {
		goto a
	}
	*I(p.Add(a, u(l4))) = a4
	goto a
aI:
	ek = Fn41457(m, f+16)
	a = m.M
	el = Fn41457(m, f+4)
	a = m.M
	em = m.G0
	cb = 16
	ak = em - cb
	m.G0 = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4))) = c + 64
	Fn33451(m, ak+12)
	a = m.M
	m.G0 = ak + cb
	goto D
ag:
	b7 = *I(p.Add(a, v(u(l0))+8))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 4, 4)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 16, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	b8 = ec + aQ
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(eb+i(u(b8)>>2)&1073741820)), 0, 4)))
	aR = ed + b8&15*248
	ee = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 36, 1))))
	if ee != 0 {
		goto E
	}
	F = 0
aJ:
	if F == 2 {
		goto E
	}
	ef = *I(p.Add(a, u(l0)))
	eg = *I(p.Add(a, v(u(l0))+4))
	Fn41513(m, c+64, aR, aR+40+F*104, aQ, F, c+8, ef, eg, base.B2i32(aQ == bS))
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto k
	}
	F = F + 1
	goto aJ
aK:
	if ad != 0 {
		goto aI
	}
	b2 = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	dY = Fn41514(m, l0, A)
	a = m.M
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 88, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	C = base.I32_div_s(d0-A, i(80))
	E = A
	aN = C
aL:
	aO = 0
	if aN == aO {
		ai = aO
		goto j
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E+24)), 0, 4)))
	if ae == 0 {
		goto p
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(E+40)), 0, 4)))
	if d1 == 0 {
		goto p
	}
	aP = Fn41514(m, l0, E)
	a = m.M
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	switch d2 + -2 {
	case 0, 2:
		goto aM
	default:
	}
p:
	E = E + 80
	aN = aN + -1
	goto aL
g:
	goto aK
aj:
	b1 = 0
	if z < b1 {
		ad = b1
		goto g
	}
	*I(p.Add(a, u(l4))) = aM
	*I(p.Add(a, u(l3))) = z
	ad = 1
	goto g
aN:
	d8 = Fn41457(m, f+16)
	a = m.M
	d9 = Fn41457(m, f+4)
	a = m.M
	ea = m.G0
	b6 = 16
	aj = ea - b6
	m.G0 = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4))) = c + 64
	Fn33451(m, aj+12)
	a = m.M
	m.G0 = aj + b6
	if ai != 0 {
		goto D
	}
	goto d
j:
	goto aN
aO:
	if ae < 1 {
		ai = aO
		goto j
	}
	af = A
	ag = 0
	k = C
	N = d(0)
aP:
	if C == ag {
		goto F
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(af+24)), 0, 4)))
	if ae < b3 {
		goto F
	}
	if b3 != ae {
		ah = k
		as = N
		goto q
	}
	b4 = Fn41514(m, l0, af)
	a = m.M
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 101, 1))))
	if d5 != 0 {
		ah = k
		as = N
		goto q
	}
	cy = *D(p.Add(a, v(u(b4))+48))
	if k == C {
		goto aQ
	}
	if base.F64_lt(cy, N) == 0 {
		ah = k
		as = N
		goto q
	}
aQ:
	ah = ag
	as = cy
q:
	af = af + 80
	ag = ag + 1
	k = ah
	N = as
	goto aP
G:
	goto aO
aM:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 88, 4)))
	if dZ == d3 {
		goto G
	}
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 92, 1))))
	if d4 != 1 {
		goto G
	}
	goto p
F:
	if k == C {
		ai = 0
		goto j
	}
	b5 = A + k*80
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 32, 4)))
	*I(p.Add(a, u(l3))) = d6
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 36, 4)))
	*I(p.Add(a, u(l4))) = d7
	ai = 1
	goto j
E:
	b9 = *I(p.Add(a, v(u(y))+4))
	if b9 == 0 {
		goto aR
	}
	ei = Fn31424(m, b9)
	a = m.M
	ca = ei
aS:
	y = ca
	goto af
aR:
	aS = y
aT:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if aS != ej {
		aS = aT
		goto aT
	}
	ca = aT
	goto aS
ab:
	cd = 1
	goto ac
v:
	cj = 0
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	if ck < 1 {
		K = cj
		goto c
	}
	eB = *I(p.Add(a, v(u(an))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = ck
	aU = *I(p.Add(a, v(u(l0))+12))
	cl = c + 64
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	aV = aU + 4
	aW = Fn31453(m, aU, cl, eC, aV)
	a = m.M
	if aW == aV {
		goto aU
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 16, 4)))
	if eE <= eD {
		aX = aW
		goto aV
	}
aU:
	aX = aV
aV:
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 20, 4)))
	G = eF
aW:
	if G == aX+24 {
		K = cj
		goto c
	}
	cm = *I(p.Add(a, v(u(l0))+8))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 4, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 16, 4)))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	cn = eH + eI
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(eG+i(u(cn)>>2)&1073741820)), 0, 4)))
	ap = 0
aX:
	if ap != 208 {
		goto aY
	}
	co = *I(p.Add(a, v(u(G))+4))
	if co == 0 {
		goto aZ
	}
	eK = Fn31424(m, co)
	a = m.M
	cp = eK
a0:
	G = cp
	goto aW
T:
	*I(p.Add(a, v(u(an))+96)) = 2
	goto v
aY:
	cq = eJ + cn&15*248 + ap
	cr = cq + 136
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 4)))
	if eM != 0 {
		goto H
	}
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(cq+120)), 0, 4)))
	if eN != eB {
		goto H
	}
	*I(p.Add(a, u(cr))) = 2
H:
	ap = ap + 104
	goto aX
aZ:
	aY = G
a1:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	if aY != eL {
		aY = aZ
		goto a1
	}
	cp = aZ
	goto a0
}
func Fn41556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var cC, c, as, a2, cD, a3, a4, cE, a5, o, O, a6, a7, a8, a9, ba i
	var at, au, cF, bb, cG, bc, cH, cI, cJ, cK, cL, bd, cM, be, bf, bg i
	var cN, bh, cO, cP, bi, cQ, cR, cS, cT, bj, bk, bl, bm, bn, av, aw i
	var e, ax, bo, cU, cV, bp, cW, cX, bq, q, cY, cZ, br, r, c0, c1 i
	var c2, s, t, ay, az, P, c3, aA, c4, c5, c6, Q, R, g, bs, bt i
	var c7, S, bu, c8, c9, T, da, bv, U, db, dc, dd, de, df, dg, bw i
	var V, dh, bx, W, di, by, dj, dk, bz, dl, dm, bA, dn, bB, do, aB i
	var dp, dq, dr, ds, aC, bC, X, w, bD, dt, du, bE, dv, dw, bF, Y i
	var aD, dx, dy, bG, dz, aE, dA, bH, bI, bJ, l, dB, bK, dC, aF, bL i
	var bM, bN, bO, dD, dE, aG, x, Z, aa, dF, dG, dH, bP, bQ, bR, aH i
	var bS, bT, aI, bU, dI, aJ, aK, dJ, dK, ab, dL, bV, y, dM, bW, dN i
	var dO, bX, dP, dQ, dR, f, dS, dT, dU, dV, aL, n, aM, aN, z, dW i
	var bY, dX, bZ, b0, dY, dZ, b1, b2, b3, b4, ac, b5, A, d0, d1, d2 i
	var C, E, aO, aP, ad, d3, aQ, d4, d5, d6, ae, af, k, b6, b7, d7 i
	var ag, b8, d8, d9, ah, ea, eb, ec, b9, ai, ca, ed, ee, aR, cb, ef i
	var aS, eg, F, eh, ei, ej, cc, ek, aT, aU, el, cd, em, en, eo, ce i
	var aj, ep, eq, cf, ak, cg, ch, ci, er, es, et, cj, eu, al, ev, ck i
	var ew, am, ex, ey, ez, eA, eB, an, cl, eC, cm, cn, eD, aV, co, eE i
	var aW, aX, eF, eG, aY, eH, G, cp, eI, eJ, eK, cq, eL, ao, cr, eM i
	var aZ, a0, eN, cs, ct, cu, eO, eP, eQ, eR, cv, ap, K, a1 i
	var eS, eT, eU, cw, cx, eV, eW, eX, cy, eY, cz, eZ j
	var L, cA, aq, e0, e1, N, cB, ar d
	_, _, _, _ = ea, eb, em, en
	cC = m.G0
	c = cC - 128
	m.G0 = c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	a4 = cD + a3
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(a2+i(u(a4)>>2)&1073741820)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	o = cE + a4&15*248 + a5*104
	O = o + 40
	a6 = -1
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if a6 < a7 {
		at = a7
		au = a6
		goto r
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 56, 4)))
	if a8 < 0 {
		goto H
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 60, 4)))
	if -1 < a9 {
		at = a9
		au = a8
		goto r
	}
H:
	if l6 != 0 {
		goto I
	}
	ba = 2
J:
	a1 = ba
s:
	m.G0 = c + 128
	return a1
r:
	*I(p.Add(a, u(l3))) = at
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(o+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = eS
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(o+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = cF
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = eT
	if au < 0 {
		be = as
		bf = a2
		bg = at
		goto K
	}
	bb = o + 44
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if cG != 0 {
		goto L
	}
	bc = 48
M:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l0+bc)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn34544(m, cH, bb, au, cI, cJ, l5)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = *I(p.Add(a, u(l3)))
	bd = *I(p.Add(a, v(u(l0))+56))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	be = bd
	bf = cM
	bg = cL
K:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 4)))
	bh = cN + bg
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bf+i(u(bh)>>2)&1073741820)), 0, 4)))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO+bh&15*248)), 36, 1))))
	if cP != 1 {
		goto N
	}
	if l6 != 0 {
		goto O
	}
	bi = 4
P:
	a1 = bi
	goto s
I:
	ba = 1
	goto J
L:
	bc = 52
	goto M
b:
	return 0
N:
	if l6 == 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 96, 4))) = 1
Q:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 44, 4)))
	cS = m.T0[cR].(func(*base.Module, i) i)(m, l5)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	bj = *I(p.Add(a, v(u(l0))+8))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 16, 4)))
	bm = *I(p.Add(a, u(l3)))
	bn = bl + bm
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bk+i(u(bn)>>2)&1073741820)), 0, 4)))
	aw = bn & 15
	e = av + aw*248
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if u(cS) < 2 {
		goto t
	}
	if 1 <= ax {
		goto R
	}
	bp = 0
S:
	if bm == l1 {
		goto T
	}
	if bp == 0 {
		goto t
	}
T:
	*I(p.Add(a, u(l4))) = l2
	*I(p.Add(a, u(l3))) = l1
a:
	ch = 5
	ci = *I(p.Add(a, v(u(l0))+56))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 16, 4)))
	et = *I(p.Add(a, u(l3)))
	cj = es + et
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(er+i(u(cj)>>2)&1073741820)), 0, 4)))
	al = eu + cj&15*248
	ev = *I(p.Add(a, u(l4)))
	ck = al + ev*104
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 141, 1))))
	if ew != 0 {
		K = ch
		goto c
	}
	am = ck + 40
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 96, 4)))
	if ex == 2 {
		K = ch
		goto c
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l5, al, ey, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	eB = *I(p.Add(a, u(am)))
	if eB != 4 {
		goto U
	}
	an = 0
V:
	if an == 208 {
		goto u
	}
	cl = al + 136 + an
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4)))
	if eC != 0 {
		goto W
	}
	*I(p.Add(a, u(cl))) = 2
W:
	an = an + 104
	goto V
O:
	bi = 3
	goto P
c:
	a1 = K
	goto s
k:
	eQ = i(m.ExcTag)
	eZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eR = m.G0
	cv = 16
	ap = eR - cv
	m.G0 = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4))) = c + 64
	Fn33451(m, ap+12)
	a = m.M
	m.G0 = ap + cv
	{
		m.ExcTag = u(eQ)
		m.ExcVals[0] = v(eZ)
		m.ExcPending = 1
	}
	goto b
t:
	if 0 < ax {
		bS = aw
		bT = av
		goto v
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if cW != 2 {
		goto l
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if cX != 2 {
		goto l
	}
	eU = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = eU
	cw = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = cw
	*J(p.Add(a, v(u(c))+88)) = cw
	bq = 0
	*I(p.Add(a, v(u(c))+72)) = bq
	cx = 0
	*J(p.Add(a, v(u(c))+64)) = cx
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = cx
	*I(p.Add(a, v(u(c))+80)) = 10841392
	eV = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = eV
	q = bq
X:
	if u(q) < 2 {
		goto Y
	}
	cY = *I(p.Add(a, v(u(c))+104))
	if cY == 0 {
		goto Z
	}
	Fn41021(m, c+64, e)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto w
	}
	br = c + 64
	r = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	c0 = Fn41559(m, l0, r)
	a = m.M
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 88, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	s = base.I32_div_s(c2-r, i(80))
	t = r
	ay = s
aa:
	az = 0
	if ay == az {
		T = az
		goto f
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 4)))
	if P == 0 {
		goto m
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(t+40)), 0, 4)))
	if c3 == 0 {
		goto m
	}
	aA = Fn41559(m, l0, t)
	a = m.M
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	switch c4 + -2 {
	case 0, 2:
		goto ab
	default:
	}
m:
	t = t + 80
	ay = ay + -1
	goto aa
R:
	bo = bl + l1
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bk+i(u(bo)>>2)&1073741820)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU+bo&15*248)), 32, 4)))
	bp = base.B2i32(cV == ax)
	goto S
d:
	if l6 != 0 {
		goto ac
	}
	cg = 2
ad:
	K = cg
	goto c
v:
	aI = *I(p.Add(a, v(u(l0))+12))
	bU = bT + bS*248 + 32
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	aJ = aI + 4
	aK = Fn31453(m, aI, bU, dI, aJ)
	a = m.M
	if aK == aJ {
		goto ae
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 16, 4)))
	if dK <= dJ {
		ab = aK
		goto af
	}
ae:
	ab = aJ
af:
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = eX
	cy = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = cy
	eY = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = eY
	cz = 9221120237041090560
	*J(p.Add(a, v(u(c))+96)) = cz
	*J(p.Add(a, v(u(c))+88)) = cz
	*I(p.Add(a, v(u(c))+72)) = 0
	*J(p.Add(a, v(u(c))+64)) = cy
	*I(p.Add(a, v(u(c))+80)) = 10841392
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	bV = *I(p.Add(a, u(l3)))
	y = dL
ag:
	if y != ab+24 {
		goto ah
	}
	dM = *I(p.Add(a, v(u(c))+104))
	if dM == 0 {
		goto ai
	}
	bW = *I(p.Add(a, v(u(l0))+8))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 16, 4)))
	bX = dO + bV
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dN+i(u(bX)>>2)&1073741820)), 0, 4)))
	Fn41021(m, c+64, dP+bX&15*248)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto k
	}
	dR = *I(p.Add(a, v(u(l0))+8))
	f = Fn41452(m, c+32, dR, ab+20, c+64)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto k
	}
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if dT != 1 {
		ac = 0
		goto g
	}
	dU = *I(p.Add(a, v(u(f))+8))
	dV = *I(p.Add(a, v(u(f))+4))
	aL = -1
	n = dV
	aM = aL
	aN = aL
	z = aL
aj:
	if n == dU {
		goto ak
	}
	dW = *I(p.Add(a, u(f)))
	bY = n + 8
	dX = Fn31572(m, dW, bY)
	a = m.M
	if dX != 0 {
		b1 = aM
		b2 = aN
		b3 = z
		goto al
	}
	bZ = 0
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	if z < bZ {
		goto am
	}
	if aM != b0 {
		ac = bZ
		goto g
	}
am:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	b1 = b0
	b2 = dY
	b3 = dZ
al:
	n = n + 16
	aM = b1
	aN = b2
	z = b3
	goto aj
l:
	bA = 1
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if dn == bA {
		goto an
	}
	bB = -1
ao:
	do = *I(p.Add(a, v(u(e))+136))
	if do == 1 {
		goto ap
	}
	aB = bB
aq:
	*I(p.Add(a, u(l4))) = aB
	if aB != -1 {
		goto a
	}
	dp = *I(p.Add(a, v(u(e))+136))
	if dp != 3 {
		goto ar
	}
	dq = *I(p.Add(a, v(u(e))+240))
	if dq == 3 {
		goto d
	}
ar:
	*I(p.Add(a, u(l4))) = -1
	dr = *I(p.Add(a, v(u(e))+40))
	if dr != 4 {
		goto x
	}
	ds = *I(p.Add(a, v(u(e))+144))
	if ds != 4 {
		goto x
	}
	aC = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 2))) = h(aC)
	*H(p.Add(a, v(u(c))+32)) = h(aC)
	bC = *I(p.Add(a, v(u(l0))+8))
	X = aw*248 + av + 100
	w = aC
as:
	if w != 2 {
		goto at
	}
	bD = i(*B(p.Add(a, v(u(c))+32)))
	dt = i(*B(p.Add(a, v(u(c))+33)))
	if bD != dt {
		goto au
	}
	du = i(*B(p.Add(a, v(u(c))+64)))
	if du == 0 {
		goto av
	}
	*I(p.Add(a, u(l4))) = 0
	bE = 1
	dv = i(*B(p.Add(a, v(u(c))+65)))
	if dv != bE {
		goto a
	}
	e0 = *D(p.Add(a, v(u(e))+192))
	e1 = *D(p.Add(a, v(u(e))+88))
	if base.F64_lt(e0, e1) != 0 {
		aF = bE
		goto n
	}
	goto a
aw:
	q = q + 1
	goto X
y:
	di = *I(p.Add(a, v(u(e))+32))
	if di < 1 {
		goto l
	}
	by = *I(p.Add(a, v(u(l0))+8))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 16, 4)))
	dk = *I(p.Add(a, u(l3)))
	bz = dj + dk
	dl = *I(p.Add(a, v(u(by))+4))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl+i(u(bz)>>2)&1073741820)), 0, 4)))
	bS = bz & 15
	bT = dm
	goto v
Z:
	dh = m.G0
	bx = 16
	W = dh - bx
	m.G0 = W
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = c + 64
	Fn33451(m, W+12)
	a = m.M
	m.G0 = W + bx
	goto y
w:
	df = i(m.ExcTag)
	eW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dg = m.G0
	bw = 16
	V = dg - bw
	m.G0 = V
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = c + 64
	Fn33451(m, V+12)
	a = m.M
	m.G0 = V + bw
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(eW)
		m.ExcPending = 1
	}
	goto b
Y:
	db = *I(p.Add(a, u(l3)))
	dc = *I(p.Add(a, u(l0)))
	dd = *I(p.Add(a, v(u(l0))+4))
	Fn41558(m, c+64, e, e+40+q*104, db, q, c+8, dc, dd, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto w
	}
	goto aw
ax:
	da = m.G0
	bv = 16
	U = da - bv
	m.G0 = U
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4))) = c + 64
	Fn33451(m, U+12)
	a = m.M
	m.G0 = U + bv
	if T == 0 {
		goto y
	}
	goto a
f:
	goto ax
ay:
	if P < 1 {
		T = az
		goto f
	}
	Q = r
	R = 0
	g = s
	L = d(0)
az:
	if s == R {
		goto z
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(Q+24)), 0, 4)))
	if P < bs {
		goto z
	}
	if bs != P {
		S = g
		aq = L
		goto o
	}
	bt = Fn41559(m, l0, Q)
	a = m.M
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 101, 1))))
	if c7 != 0 {
		S = g
		aq = L
		goto o
	}
	cA = *D(p.Add(a, v(u(bt))+48))
	if g == s {
		goto aA
	}
	if base.F64_lt(cA, L) == 0 {
		S = g
		aq = L
		goto o
	}
aA:
	S = R
	aq = cA
o:
	Q = Q + 80
	R = R + 1
	g = S
	L = aq
	goto az
A:
	goto ay
ab:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 88, 4)))
	if c1 == c5 {
		goto A
	}
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 92, 1))))
	if c6 != 1 {
		goto A
	}
	goto m
z:
	if g == s {
		T = 0
		goto f
	}
	bu = r + g*80
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 32, 4)))
	*I(p.Add(a, u(l3))) = c8
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 36, 4)))
	*I(p.Add(a, u(l4))) = c9
	T = 1
	goto f
an:
	bB = bA
	goto ao
ap:
	aB = 0
	goto aq
x:
	bL = 0
	bM = *I(p.Add(a, v(u(c))+12))
	bN = *I(p.Add(a, v(u(c))+8))
	bO = *I(p.Add(a, v(u(e))+128))
	dD = *I(p.Add(a, v(u(e))+44))
	dE = *I(p.Add(a, v(u(e))+148))
	aG = bL
	x = bL
	Z = -208
aB:
	if Z == 0 {
		goto aC
	}
	aa = e + Z
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aa+248)), 0, 4)))
	if dF != 2 {
		aH = x
		goto B
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aa+344)), 0, 4)))
	if dG&-2 == 2 {
		aH = x
		goto B
	}
	if x&1 == 0 {
		goto e
	}
	dH = *I(p.Add(a, v(u(e))+232))
	bP = base.B2i32(bO != -1) & base.B2i32(bO == dH)
	if dD != dE {
		goto aD
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aa+256)), 0, 4)))
	if bP == 0 {
		goto aE
	}
	if bQ != bM {
		goto e
	}
h:
	aH = 1
B:
	aG = aG + 1
	x = aH
	Z = Z + 104
	goto aB
n:
	*I(p.Add(a, u(l4))) = aF
	goto a
av:
	bK = 1
	dC = i(*B(p.Add(a, v(u(c))+65)))
	if dC != bK {
		goto d
	}
	aF = bK
	goto n
au:
	aF = bD ^ 1
	goto n
at:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(X+4)), 0, 4)))
	if bF == -1 {
		goto aF
	}
	Y = bF
aG:
	if Y != -1 {
		goto aH
	}
	l = 0
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64+w)), 0, 1))) = b(l)
	dB = base.B2i32(Y == l1) & l
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32+w)), 0, 1))) = b(dB)
	X = X + 104
	w = w + 1
	goto as
aH:
	aD = 1
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 16, 4)))
	bG = dy + Y
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dx+i(u(bG)>>2)&1073741820)), 0, 4)))
	aE = dz + bG&15*248
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 32, 4)))
	if 0 < dA {
		l = aD
		goto i
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 40, 4)))
	if bH == 2 {
		l = aD
		goto i
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 144, 4)))
	if bI == 2 {
		l = aD
		goto i
	}
	bJ = 4
	l = base.B2i32(bH == bJ) | base.B2i32(bI == bJ)
	goto i
aF:
	Y = dw
	goto aG
aC:
	if x&1 == 0 {
		goto d
	}
	goto a
e:
	*I(p.Add(a, u(l4))) = aG
	goto h
aD:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aa+252)), 0, 4)))
	if bP == 0 {
		goto aI
	}
	if bR != bN {
		goto e
	}
	goto h
aE:
	if bQ == bM {
		goto e
	}
	goto h
aI:
	if bR != bN {
		goto h
	}
	goto e
ai:
	eq = m.G0
	cf = 16
	ak = eq - cf
	m.G0 = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4))) = c + 64
	Fn33451(m, ak+12)
	a = m.M
	m.G0 = ak + cf
	goto d
C:
	if l6 == 0 {
		goto a
	}
	ep = *I(p.Add(a, u(l3)))
	if ep != a3 {
		goto a
	}
	*I(p.Add(a, u(l4))) = a5
	goto a
aJ:
	em = Fn41457(m, f+16)
	a = m.M
	en = Fn41457(m, f+4)
	a = m.M
	eo = m.G0
	ce = 16
	aj = eo - ce
	m.G0 = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4))) = c + 64
	Fn33451(m, aj+12)
	a = m.M
	m.G0 = aj + ce
	goto C
ah:
	ca = *I(p.Add(a, v(u(l0))+8))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 16, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	cb = ee + aR
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ed+i(u(cb)>>2)&1073741820)), 0, 4)))
	aS = ef + cb&15*248
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 36, 1))))
	if eg != 0 {
		goto D
	}
	F = 0
aK:
	if F == 2 {
		goto D
	}
	eh = *I(p.Add(a, u(l0)))
	ei = *I(p.Add(a, v(u(l0))+4))
	Fn41558(m, c+64, aS, aS+40+F*104, aR, F, c+8, eh, ei, base.B2i32(aR == bV))
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto k
	}
	F = F + 1
	goto aK
aL:
	if ac != 0 {
		goto aJ
	}
	b5 = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	d0 = Fn41559(m, l0, A)
	a = m.M
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 88, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 4, 4)))
	C = base.I32_div_s(d2-A, i(80))
	E = A
	aO = C
aM:
	aP = 0
	if aO == aP {
		ah = aP
		goto j
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E+24)), 0, 4)))
	if ad == 0 {
		goto p
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(E+40)), 0, 4)))
	if d3 == 0 {
		goto p
	}
	aQ = Fn41559(m, l0, E)
	a = m.M
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	switch d4 + -2 {
	case 0, 2:
		goto aN
	default:
	}
p:
	E = E + 80
	aO = aO + -1
	goto aM
g:
	goto aL
ak:
	b4 = 0
	if z < b4 {
		ac = b4
		goto g
	}
	*I(p.Add(a, u(l4))) = aN
	*I(p.Add(a, u(l3))) = z
	ac = 1
	goto g
aO:
	ea = Fn41457(m, f+16)
	a = m.M
	eb = Fn41457(m, f+4)
	a = m.M
	ec = m.G0
	b9 = 16
	ai = ec - b9
	m.G0 = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4))) = c + 64
	Fn33451(m, ai+12)
	a = m.M
	m.G0 = ai + b9
	if ah != 0 {
		goto C
	}
	goto d
j:
	goto aO
aP:
	if ad < 1 {
		ah = aP
		goto j
	}
	ae = A
	af = 0
	k = C
	N = d(0)
aQ:
	if C == af {
		goto E
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae+24)), 0, 4)))
	if ad < b6 {
		goto E
	}
	if b6 != ad {
		ag = k
		ar = N
		goto q
	}
	b7 = Fn41559(m, l0, ae)
	a = m.M
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 101, 1))))
	if d7 != 0 {
		ag = k
		ar = N
		goto q
	}
	cB = *D(p.Add(a, v(u(b7))+48))
	if k == C {
		goto aR
	}
	if base.F64_lt(cB, N) == 0 {
		ag = k
		ar = N
		goto q
	}
aR:
	ag = af
	ar = cB
q:
	ae = ae + 80
	af = af + 1
	k = ag
	N = ar
	goto aQ
F:
	goto aP
aN:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 88, 4)))
	if d1 == d5 {
		goto F
	}
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 92, 1))))
	if d6 != 1 {
		goto F
	}
	goto p
E:
	if k == C {
		ah = 0
		goto j
	}
	b8 = A + k*80
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 32, 4)))
	*I(p.Add(a, u(l3))) = d8
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 36, 4)))
	*I(p.Add(a, u(l4))) = d9
	ah = 1
	goto j
D:
	cc = *I(p.Add(a, v(u(y))+4))
	if cc == 0 {
		goto aS
	}
	ek = Fn31424(m, cc)
	a = m.M
	cd = ek
aT:
	y = cd
	goto ag
aS:
	aT = y
aU:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if aT != el {
		aT = aU
		goto aU
	}
	cd = aU
	goto aT
ac:
	cg = 1
	goto ad
u:
	cm = 0
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	if cn < 1 {
		K = cm
		goto c
	}
	eD = *I(p.Add(a, v(u(am))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = cn
	aV = *I(p.Add(a, v(u(l0))+12))
	co = c + 64
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	aW = aV + 4
	aX = Fn31453(m, aV, co, eE, aW)
	a = m.M
	if aX == aW {
		goto aV
	}
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 4)))
	if eG <= eF {
		aY = aX
		goto aW
	}
aV:
	aY = aW
aW:
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 20, 4)))
	G = eH
aX:
	if G == aY+24 {
		K = cm
		goto c
	}
	cp = *I(p.Add(a, v(u(l0))+8))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 4, 4)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 16, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	cq = eJ + eK
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(eI+i(u(cq)>>2)&1073741820)), 0, 4)))
	ao = 0
aY:
	if ao != 208 {
		goto aZ
	}
	cr = *I(p.Add(a, v(u(G))+4))
	if cr == 0 {
		goto a0
	}
	eM = Fn31424(m, cr)
	a = m.M
	cs = eM
a1:
	G = cs
	goto aX
U:
	*I(p.Add(a, v(u(am))+96)) = 2
	goto u
aZ:
	ct = eL + cq&15*248 + ao
	cu = ct + 136
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	if eO != 0 {
		goto G
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(ct+120)), 0, 4)))
	if eP != eD {
		goto G
	}
	*I(p.Add(a, u(cu))) = 2
G:
	ao = ao + 104
	goto aY
a0:
	aZ = G
a2:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if aZ != eN {
		aZ = a0
		goto a2
	}
	cs = a0
	goto a1
}
func Fn44816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, dh, c, aF, aG, P, aH, di, dj, dk, dl, dm, Q, dn, aI, do i
	var dp, aJ, F, aK, dq, dr, ds, aL, aM, R, dt, aN, aO, aP, aQ, d i
	var du, dv, dw, dx, dy, dz, aR, aS, n, aT, aU, dA, aV, aW, dB, dC i
	var S, T, dD, dE, aX, aY, o, aZ, a0, dF, a1, a2, dG, dH, U, V i
	var dI, a3, a4, W, a5, X, a6, dJ, dK, dL, dM, dN, Y, dO, Z, dP i
	var dQ, a7, G, a8, dR, dS, dT, a9, ba, aa, dU, bb, bc, bd, be, e i
	var dV, dW, dX, dY, dZ, d0, bf, bg, q, bh, bi, d1, bj, bk, d2, d3 i
	var ab, ac, d4, d5, bl, bm, r, bn, bo, d6, bp, bq, d7, d8, ad, ae i
	var d9, br, bs, ea, eb, ec, bt, H, bu, ed, ee, ef, bv, bw, af, eg i
	var bx, by, bz, bA, f, eh, ei, ej, ek, el, em, bB, bC, s, bD, bE i
	var en, bF, bG, eo, ep, ag, ah, eq, er, bH, bI, t, bJ, bK, es, bL i
	var bM, et, eu, ai, aj, ev, bN, bO, ew, ex, ey, bP, K, bQ, ez, eA i
	var eB, bR, bS, ak, eC, bT, bU, bV, bW, g, eD, eE, eF, eG, eH, eI i
	var bX, bY, w, bZ, b0, eJ, b1, b2, eK, eL, al, am, eM, eN, b3, b4 i
	var x, b5, b6, eO, b7, b8, eP, eQ, an, ao, eR, b9, ca, eS, eT, cb i
	var L, cc, eU, eV, eW, cd, ce, ap, eX, cf, cg, ch, ci, h, eY, eZ i
	var e0, e1, e2, e3, cj, ck, y, cl, cm, e4, cn, co, e5, e6, aq, ar i
	var e7, e8, cp, cq, z, cr, cs, e9, ct, cu, fa, fb, as, at, fc, cv i
	var cw, fd, fe, cx, N, cy, ff, fg, fh, cz, cA, au, fi, cB, cC, cD i
	var cE, k, fj, fk, fl, fm, fn, fo, cF, cG, A, cH, cI, fp, cJ, cK i
	var fq, fr, av, aw, fs, ft, cL, cM, C, cN, cO, fu, cP, cQ, fv, fw i
	var ax, ay, fx, cR, cS, fy, cT, O, cU, fz, fA, fB, cV, cW, az, fC i
	var cX, cY, cZ, c0, l, fD, fE, fF, fG, fH, fI, c1, c2, D, c3, c4 i
	var fJ, c5, c6, fK, fL, aA, aB, fM, fN, fO, c7, fP, fQ, c8, c9, E i
	var da, db, fR, dc, dd, fS, fT, aC, aD, fU, de, df, fV, dg, fW i
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc j
	var gd, ge, gf, gg, gh, gi j
	_, _, _, _ = dj, dl, dK, dM
	aE = 0
	dh = m.G0
	c = dh - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(aE)
	*I(p.Add(a, v(u(c))+20)) = aE
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	if fX == 0 {
		goto j
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 4)))
	aG = l0 + 492
	if aF == aG {
		goto k
	}
	P = aF
l:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	di = Fn9478(m, aH)
	a = m.M
	dj = Fn28764(m, c+8, aH, di)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn9813(m, c+8, 44)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(P))+4))
	if Q == aG {
		goto m
	}
	if Q != 0 {
		P = Q
		goto l
	}
m:
	dn = *I(p.Add(a, v(u(c))+12))
	aI = dn + -1
	*I(p.Add(a, v(u(c))+12)) = aI
	do = *I(p.Add(a, v(u(c))+8))
	dp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(do+aI)), 0, 1))) = b(dp)
k:
	aJ = l0 + 104
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(aK) <= u(F) {
		goto n
	}
	dq = Fn44758(m, F, l2, 1007819, c+8, aJ)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto o
	}
	a3 = dq + 32
	*I(p.Add(a, v(u(l1))+4)) = a3
	a4 = a3
p:
	*I(p.Add(a, v(u(l1))+4)) = a4
j:
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	if f0 == 0 {
		goto q
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	a5 = l0 + 504
	if W == a5 {
		goto r
	}
	if W != 0 {
		goto s
	}
	Z = -1
t:
	*I(p.Add(a, v(u(c))+12)) = Z
	dP = *I(p.Add(a, v(u(c))+8))
	dQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dP+Z)), 0, 1))) = b(dQ)
r:
	a7 = l0 + 128
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(a8) <= u(G) {
		goto u
	}
	dR = Fn44758(m, G, l2, 1008167, c+8, a7)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto v
	}
	br = dR + 32
	*I(p.Add(a, v(u(l1))+4)) = br
	bs = br
w:
	*I(p.Add(a, v(u(l1))+4)) = bs
q:
	f3 = *J(p.Add(a, v(u(l0))+16))
	if f3 == 0 {
		goto x
	}
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 1))))
	Fn44808(m, c, c+8, ea, eb)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bt = l0 + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(bu) <= u(H) {
		goto y
	}
	ed = Fn44758(m, H, l2, 938058, c+8, bt)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto z
	}
	bN = ed + 32
	*I(p.Add(a, v(u(l1))+4)) = bN
	bO = bN
A:
	*I(p.Add(a, v(u(l1))+4)) = bO
x:
	f6 = *J(p.Add(a, v(u(l0))+40))
	if f6 == 0 {
		goto B
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 481, 1))))
	Fn44808(m, c, c+8, ew, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bP = l0 + 32
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(bQ) <= u(K) {
		goto C
	}
	ez = Fn44758(m, K, l2, 939643, c+8, bP)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto D
	}
	b9 = ez + 32
	*I(p.Add(a, v(u(l1))+4)) = b9
	ca = b9
E:
	*I(p.Add(a, v(u(l1))+4)) = ca
B:
	f9 = *J(p.Add(a, v(u(l0))+64))
	if f9 == 0 {
		goto F
	}
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 1))))
	Fn44813(m, c, c+8, l0+336, eS)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cb = l0 + 56
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(cc) <= u(L) {
		goto G
	}
	eU = Fn44758(m, L, l2, 938077, c+8, cb)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto H
	}
	cv = eU + 32
	*I(p.Add(a, v(u(l1))+4)) = cv
	cw = cv
I:
	*I(p.Add(a, v(u(l1))+4)) = cw
F:
	gc = *J(p.Add(a, v(u(l0))+88))
	if gc == 0 {
		goto J
	}
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 485, 1))))
	Fn44813(m, c, c+8, l0+408, fd)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cx = l0 + 80
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(cy) <= u(N) {
		goto K
	}
	ff = Fn44758(m, N, l2, 939666, c+8, cx)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto L
	}
	cR = ff + 32
	*I(p.Add(a, v(u(l1))+4)) = cR
	cS = cR
M:
	*I(p.Add(a, v(u(l1))+4)) = cS
J:
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	if gf == 0 {
		goto N
	}
	Fn44814(m, l0, c+8)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cT = l0 + 152
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(cU) <= u(O) {
		goto O
	}
	fz = Fn44758(m, O, l2, 1008128, c+8, cT)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto P
	}
	de = fz + 32
	*I(p.Add(a, v(u(l1))+4)) = de
	df = de
Q:
	*I(p.Add(a, v(u(l1))+4)) = df
N:
	fV = i(*B(p.Add(a, v(u(c))+24)))
	if fV != 1 {
		goto R
	}
	dg = 0
	*I(p.Add(a, v(u(c))+20)) = dg
	*B(p.Add(a, v(u(c))+24)) = b(dg)
	fW = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, fW)
	a = m.M
R:
	m.G0 = c + 48
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	fQ = *I(p.Add(a, v(u(l1))+4))
	c8 = *I(p.Add(a, v(u(l))+4))
	c9 = *I(p.Add(a, v(u(l))+8))
	if c8 == c9 {
		goto T
	}
	E = c9
U:
	da = E + -32
	*I(p.Add(a, v(u(l))+8)) = da
	db = E + -4
	fR = i(*B(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 1))))
	if fR != 1 {
		aC = da
		goto V
	}
	dc = 0
	*B(p.Add(a, u(db))) = b(dc)
	*I(p.Add(a, base.MemoryEA(m, v(u(E+-8)), 0, 4))) = dc
	dd = E + -20
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 4)))
	Fn9058(m, fS)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 8))) = 0
	fT = *I(p.Add(a, v(u(l))+8))
	aC = fT
V:
	if c8 != aC {
		E = aC
		goto U
	}
T:
	aD = *I(p.Add(a, u(l)))
	if aD == 0 {
		goto W
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn9018(m, aD, fU-aD)
	a = m.M
W:
	df = fQ
	goto Q
a:
	fN = i(m.ExcTag)
	gi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if fO != 1 {
		goto X
	}
	c7 = 0
	*I(p.Add(a, v(u(c))+20)) = c7
	*B(p.Add(a, v(u(c))+24)) = b(c7)
	fP = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, fP)
	a = m.M
X:
	{
		m.ExcTag = u(fN)
		m.ExcVals[0] = v(gi)
		m.ExcPending = 1
	}
	return
n:
	aL = *I(p.Add(a, u(l1)))
	aM = (F - aL) >> 5
	R = aM + 1
	if u(R) < 134217728 {
		goto Y
	}
	Fn44817(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
o:
	ds = i(m.ExcTag)
	fY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = F
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(fY)
		m.ExcPending = 1
	}
	goto a
Y:
	aN = aK - aL
	aO = aN >> 4
	if u(R) < u(aO) {
		goto Z
	}
	aP = R
aa:
	if u(aN) < 2147483616 {
		goto ab
	}
	aQ = 134217727
ac:
	d = Fn44818(m, c+28, aQ, aM, l1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	dw = Fn44758(m, dv, l2, 1007819, c+8, aJ)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	*I(p.Add(a, v(u(d))+8)) = dw + 32
	Fn44819(m, l1, d)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto c
	}
	dE = *I(p.Add(a, v(u(l1))+4))
	aX = *I(p.Add(a, v(u(d))+4))
	aY = *I(p.Add(a, v(u(d))+8))
	if aX == aY {
		goto ad
	}
	o = aY
ae:
	aZ = o + -32
	*I(p.Add(a, v(u(d))+8)) = aZ
	a0 = o + -4
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	if dF != 1 {
		U = aZ
		goto af
	}
	a1 = 0
	*B(p.Add(a, u(a0))) = b(a1)
	*I(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 4))) = a1
	a2 = o + -20
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	Fn9058(m, dG)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = 0
	dH = *I(p.Add(a, v(u(d))+8))
	U = dH
af:
	if aX != U {
		o = U
		goto ae
	}
ad:
	V = *I(p.Add(a, u(d)))
	if V == 0 {
		goto ag
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9018(m, V, dI-V)
	a = m.M
ag:
	a4 = dE
	goto p
Z:
	aP = aO
	goto aa
ab:
	aQ = aP
	goto ac
c:
	dz = i(m.ExcTag)
	fZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if aR == aS {
		goto ah
	}
	n = aS
ai:
	aT = n + -32
	*I(p.Add(a, v(u(d))+8)) = aT
	aU = n + -4
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if dA != 1 {
		S = aT
		goto aj
	}
	aV = 0
	*B(p.Add(a, u(aU))) = b(aV)
	*I(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 4))) = aV
	aW = n + -20
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	Fn9058(m, dB)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 0
	dC = *I(p.Add(a, v(u(d))+8))
	S = dC
aj:
	if aR != S {
		n = S
		goto ai
	}
ah:
	T = *I(p.Add(a, u(d)))
	if T == 0 {
		goto ak
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9018(m, T, dD-T)
	a = m.M
ak:
	{
		m.ExcTag = u(dz)
		m.ExcVals[0] = v(fZ)
		m.ExcPending = 1
	}
	goto a
s:
	X = W
al:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	dJ = Fn9478(m, a6)
	a = m.M
	dK = Fn28764(m, c+8, a6, dJ)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = Fn9813(m, c+8, 44)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(X))+4))
	if Y == a5 {
		goto am
	}
	if Y != 0 {
		X = Y
		goto al
	}
am:
	dO = *I(p.Add(a, v(u(c))+12))
	Z = dO + -1
	goto t
u:
	a9 = *I(p.Add(a, u(l1)))
	ba = (G - a9) >> 5
	aa = ba + 1
	if u(aa) < 134217728 {
		goto an
	}
	Fn44817(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto b
v:
	dT = i(m.ExcTag)
	f1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = G
	{
		m.ExcTag = u(dT)
		m.ExcVals[0] = v(f1)
		m.ExcPending = 1
	}
	goto a
an:
	bb = a8 - a9
	bc = bb >> 4
	if u(aa) < u(bc) {
		goto ao
	}
	bd = aa
ap:
	if u(bb) < 2147483616 {
		goto aq
	}
	be = 134217727
ar:
	e = Fn44818(m, c+28, be, ba, l1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	dX = Fn44758(m, dW, l2, 1008167, c+8, a7)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto d
	}
	*I(p.Add(a, v(u(e))+8)) = dX + 32
	Fn44819(m, l1, e)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto d
	}
	d5 = *I(p.Add(a, v(u(l1))+4))
	bl = *I(p.Add(a, v(u(e))+4))
	bm = *I(p.Add(a, v(u(e))+8))
	if bl == bm {
		goto as
	}
	r = bm
at:
	bn = r + -32
	*I(p.Add(a, v(u(e))+8)) = bn
	bo = r + -4
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	if d6 != 1 {
		ad = bn
		goto au
	}
	bp = 0
	*B(p.Add(a, u(bo))) = b(bp)
	*I(p.Add(a, base.MemoryEA(m, v(u(r+-8)), 0, 4))) = bp
	bq = r + -20
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	Fn9058(m, d7)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 8))) = 0
	d8 = *I(p.Add(a, v(u(e))+8))
	ad = d8
au:
	if bl != ad {
		r = ad
		goto at
	}
as:
	ae = *I(p.Add(a, u(e)))
	if ae == 0 {
		goto av
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn9018(m, ae, d9-ae)
	a = m.M
av:
	bs = d5
	goto w
ao:
	bd = bc
	goto ap
aq:
	be = bd
	goto ar
d:
	d0 = i(m.ExcTag)
	f2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if bf == bg {
		goto aw
	}
	q = bg
ax:
	bh = q + -32
	*I(p.Add(a, v(u(e))+8)) = bh
	bi = q + -4
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	if d1 != 1 {
		ab = bh
		goto ay
	}
	bj = 0
	*B(p.Add(a, u(bi))) = b(bj)
	*I(p.Add(a, base.MemoryEA(m, v(u(q+-8)), 0, 4))) = bj
	bk = q + -20
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	Fn9058(m, d2)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = 0
	d3 = *I(p.Add(a, v(u(e))+8))
	ab = d3
ay:
	if bf != ab {
		q = ab
		goto ax
	}
aw:
	ac = *I(p.Add(a, u(e)))
	if ac == 0 {
		goto az
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn9018(m, ac, d4-ac)
	a = m.M
az:
	{
		m.ExcTag = u(d0)
		m.ExcVals[0] = v(f2)
		m.ExcPending = 1
	}
	goto a
y:
	bv = *I(p.Add(a, u(l1)))
	bw = (H - bv) >> 5
	af = bw + 1
	if u(af) < 134217728 {
		goto aA
	}
	Fn44817(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
z:
	ef = i(m.ExcTag)
	f4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = H
	{
		m.ExcTag = u(ef)
		m.ExcVals[0] = v(f4)
		m.ExcPending = 1
	}
	goto a
aA:
	bx = bu - bv
	by = bx >> 4
	if u(af) < u(by) {
		goto aB
	}
	bz = af
aC:
	if u(bx) < 2147483616 {
		goto aD
	}
	bA = 134217727
aE:
	f = Fn44818(m, c+28, bA, bw, l1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ej = Fn44758(m, ei, l2, 938058, c+8, bt)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto e
	}
	*I(p.Add(a, v(u(f))+8)) = ej + 32
	Fn44819(m, l1, f)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto e
	}
	er = *I(p.Add(a, v(u(l1))+4))
	bH = *I(p.Add(a, v(u(f))+4))
	bI = *I(p.Add(a, v(u(f))+8))
	if bH == bI {
		goto aF
	}
	t = bI
aG:
	bJ = t + -32
	*I(p.Add(a, v(u(f))+8)) = bJ
	bK = t + -4
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))))
	if es != 1 {
		ai = bJ
		goto aH
	}
	bL = 0
	*B(p.Add(a, u(bK))) = b(bL)
	*I(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 4))) = bL
	bM = t + -20
	et = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	Fn9058(m, et)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8))) = 0
	eu = *I(p.Add(a, v(u(f))+8))
	ai = eu
aH:
	if bH != ai {
		t = ai
		goto aG
	}
aF:
	aj = *I(p.Add(a, u(f)))
	if aj == 0 {
		goto aI
	}
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Fn9018(m, aj, ev-aj)
	a = m.M
aI:
	bO = er
	goto A
aB:
	bz = by
	goto aC
aD:
	bA = bz
	goto aE
e:
	em = i(m.ExcTag)
	f5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bB == bC {
		goto aJ
	}
	s = bC
aK:
	bD = s + -32
	*I(p.Add(a, v(u(f))+8)) = bD
	bE = s + -4
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))))
	if en != 1 {
		ag = bD
		goto aL
	}
	bF = 0
	*B(p.Add(a, u(bE))) = b(bF)
	*I(p.Add(a, base.MemoryEA(m, v(u(s+-8)), 0, 4))) = bF
	bG = s + -20
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	Fn9058(m, eo)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8))) = 0
	ep = *I(p.Add(a, v(u(f))+8))
	ag = ep
aL:
	if bB != ag {
		s = ag
		goto aK
	}
aJ:
	ah = *I(p.Add(a, u(f)))
	if ah == 0 {
		goto aM
	}
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Fn9018(m, ah, eq-ah)
	a = m.M
aM:
	{
		m.ExcTag = u(em)
		m.ExcVals[0] = v(f5)
		m.ExcPending = 1
	}
	goto a
C:
	bR = *I(p.Add(a, u(l1)))
	bS = (K - bR) >> 5
	ak = bS + 1
	if u(ak) < 134217728 {
		goto aN
	}
	Fn44817(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto b
D:
	eB = i(m.ExcTag)
	f7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = K
	{
		m.ExcTag = u(eB)
		m.ExcVals[0] = v(f7)
		m.ExcPending = 1
	}
	goto a
aN:
	bT = bQ - bR
	bU = bT >> 4
	if u(ak) < u(bU) {
		goto aO
	}
	bV = ak
aP:
	if u(bT) < 2147483616 {
		goto aQ
	}
	bW = 134217727
aR:
	g = Fn44818(m, c+28, bW, bS, l1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	eF = Fn44758(m, eE, l2, 939643, c+8, bP)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto f
	}
	*I(p.Add(a, v(u(g))+8)) = eF + 32
	Fn44819(m, l1, g)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto f
	}
	eN = *I(p.Add(a, v(u(l1))+4))
	b3 = *I(p.Add(a, v(u(g))+4))
	b4 = *I(p.Add(a, v(u(g))+8))
	if b3 == b4 {
		goto aS
	}
	x = b4
aT:
	b5 = x + -32
	*I(p.Add(a, v(u(g))+8)) = b5
	b6 = x + -4
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))))
	if eO != 1 {
		an = b5
		goto aU
	}
	b7 = 0
	*B(p.Add(a, u(b6))) = b(b7)
	*I(p.Add(a, base.MemoryEA(m, v(u(x+-8)), 0, 4))) = b7
	b8 = x + -20
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	Fn9058(m, eP)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8))) = 0
	eQ = *I(p.Add(a, v(u(g))+8))
	an = eQ
aU:
	if b3 != an {
		x = an
		goto aT
	}
aS:
	ao = *I(p.Add(a, u(g)))
	if ao == 0 {
		goto aV
	}
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn9018(m, ao, eR-ao)
	a = m.M
aV:
	ca = eN
	goto E
aO:
	bV = bU
	goto aP
aQ:
	bW = bV
	goto aR
f:
	eI = i(m.ExcTag)
	f8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if bX == bY {
		goto aW
	}
	w = bY
aX:
	bZ = w + -32
	*I(p.Add(a, v(u(g))+8)) = bZ
	b0 = w + -4
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 1))))
	if eJ != 1 {
		al = bZ
		goto aY
	}
	b1 = 0
	*B(p.Add(a, u(b0))) = b(b1)
	*I(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 4))) = b1
	b2 = w + -20
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	Fn9058(m, eK)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 8))) = 0
	eL = *I(p.Add(a, v(u(g))+8))
	al = eL
aY:
	if bX != al {
		w = al
		goto aX
	}
aW:
	am = *I(p.Add(a, u(g)))
	if am == 0 {
		goto aZ
	}
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn9018(m, am, eM-am)
	a = m.M
aZ:
	{
		m.ExcTag = u(eI)
		m.ExcVals[0] = v(f8)
		m.ExcPending = 1
	}
	goto a
G:
	cd = *I(p.Add(a, u(l1)))
	ce = (L - cd) >> 5
	ap = ce + 1
	if u(ap) < 134217728 {
		goto a0
	}
	Fn44817(m)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto b
H:
	eW = i(m.ExcTag)
	ga = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = L
	{
		m.ExcTag = u(eW)
		m.ExcVals[0] = v(ga)
		m.ExcPending = 1
	}
	goto a
a0:
	cf = cc - cd
	cg = cf >> 4
	if u(ap) < u(cg) {
		goto a1
	}
	ch = ap
a2:
	if u(cf) < 2147483616 {
		goto a3
	}
	ci = 134217727
a4:
	h = Fn44818(m, c+28, ci, ce, l1)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	e0 = Fn44758(m, eZ, l2, 938077, c+8, cb)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto g
	}
	*I(p.Add(a, v(u(h))+8)) = e0 + 32
	Fn44819(m, l1, h)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto g
	}
	e8 = *I(p.Add(a, v(u(l1))+4))
	cp = *I(p.Add(a, v(u(h))+4))
	cq = *I(p.Add(a, v(u(h))+8))
	if cp == cq {
		goto a5
	}
	z = cq
a6:
	cr = z + -32
	*I(p.Add(a, v(u(h))+8)) = cr
	cs = z + -4
	e9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 1))))
	if e9 != 1 {
		as = cr
		goto a7
	}
	ct = 0
	*B(p.Add(a, u(cs))) = b(ct)
	*I(p.Add(a, base.MemoryEA(m, v(u(z+-8)), 0, 4))) = ct
	cu = z + -20
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	Fn9058(m, fa)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8))) = 0
	fb = *I(p.Add(a, v(u(h))+8))
	as = fb
a7:
	if cp != as {
		z = as
		goto a6
	}
a5:
	at = *I(p.Add(a, u(h)))
	if at == 0 {
		goto a8
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn9018(m, at, fc-at)
	a = m.M
a8:
	cw = e8
	goto I
a1:
	ch = cg
	goto a2
a3:
	ci = ch
	goto a4
g:
	e3 = i(m.ExcTag)
	gb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if cj == ck {
		goto a9
	}
	y = ck
ba:
	cl = y + -32
	*I(p.Add(a, v(u(h))+8)) = cl
	cm = y + -4
	e4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 1))))
	if e4 != 1 {
		aq = cl
		goto bb
	}
	cn = 0
	*B(p.Add(a, u(cm))) = b(cn)
	*I(p.Add(a, base.MemoryEA(m, v(u(y+-8)), 0, 4))) = cn
	co = y + -20
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	Fn9058(m, e5)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8))) = 0
	e6 = *I(p.Add(a, v(u(h))+8))
	aq = e6
bb:
	if cj != aq {
		y = aq
		goto ba
	}
a9:
	ar = *I(p.Add(a, u(h)))
	if ar == 0 {
		goto bc
	}
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn9018(m, ar, e7-ar)
	a = m.M
bc:
	{
		m.ExcTag = u(e3)
		m.ExcVals[0] = v(gb)
		m.ExcPending = 1
	}
	goto a
K:
	cz = *I(p.Add(a, u(l1)))
	cA = (N - cz) >> 5
	au = cA + 1
	if u(au) < 134217728 {
		goto bd
	}
	Fn44817(m)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto b
L:
	fh = i(m.ExcTag)
	gd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = N
	{
		m.ExcTag = u(fh)
		m.ExcVals[0] = v(gd)
		m.ExcPending = 1
	}
	goto a
bd:
	cB = cy - cz
	cC = cB >> 4
	if u(au) < u(cC) {
		goto be
	}
	cD = au
bf:
	if u(cB) < 2147483616 {
		goto bg
	}
	cE = 134217727
bh:
	k = Fn44818(m, c+28, cE, cA, l1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	fl = Fn44758(m, fk, l2, 939666, c+8, cx)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto h
	}
	*I(p.Add(a, v(u(k))+8)) = fl + 32
	Fn44819(m, l1, k)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto h
	}
	ft = *I(p.Add(a, v(u(l1))+4))
	cL = *I(p.Add(a, v(u(k))+4))
	cM = *I(p.Add(a, v(u(k))+8))
	if cL == cM {
		goto bi
	}
	C = cM
bj:
	cN = C + -32
	*I(p.Add(a, v(u(k))+8)) = cN
	cO = C + -4
	fu = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 1))))
	if fu != 1 {
		ax = cN
		goto bk
	}
	cP = 0
	*B(p.Add(a, u(cO))) = b(cP)
	*I(p.Add(a, base.MemoryEA(m, v(u(C+-8)), 0, 4))) = cP
	cQ = C + -20
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	Fn9058(m, fv)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 8))) = 0
	fw = *I(p.Add(a, v(u(k))+8))
	ax = fw
bk:
	if cL != ax {
		C = ax
		goto bj
	}
bi:
	ay = *I(p.Add(a, u(k)))
	if ay == 0 {
		goto bl
	}
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	Fn9018(m, ay, fx-ay)
	a = m.M
bl:
	cS = ft
	goto M
be:
	cD = cC
	goto bf
bg:
	cE = cD
	goto bh
h:
	fo = i(m.ExcTag)
	ge = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if cF == cG {
		goto bm
	}
	A = cG
bn:
	cH = A + -32
	*I(p.Add(a, v(u(k))+8)) = cH
	cI = A + -4
	fp = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 1))))
	if fp != 1 {
		av = cH
		goto bo
	}
	cJ = 0
	*B(p.Add(a, u(cI))) = b(cJ)
	*I(p.Add(a, base.MemoryEA(m, v(u(A+-8)), 0, 4))) = cJ
	cK = A + -20
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 4)))
	Fn9058(m, fq)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 8))) = 0
	fr = *I(p.Add(a, v(u(k))+8))
	av = fr
bo:
	if cF != av {
		A = av
		goto bn
	}
bm:
	aw = *I(p.Add(a, u(k)))
	if aw == 0 {
		goto bp
	}
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	Fn9018(m, aw, fs-aw)
	a = m.M
bp:
	{
		m.ExcTag = u(fo)
		m.ExcVals[0] = v(ge)
		m.ExcPending = 1
	}
	goto a
O:
	cV = *I(p.Add(a, u(l1)))
	cW = (O - cV) >> 5
	az = cW + 1
	if u(az) < 134217728 {
		goto bq
	}
	Fn44817(m)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto b
P:
	fB = i(m.ExcTag)
	gg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = O
	{
		m.ExcTag = u(fB)
		m.ExcVals[0] = v(gg)
		m.ExcPending = 1
	}
	goto a
bq:
	cX = cU - cV
	cY = cX >> 4
	if u(az) < u(cY) {
		goto br
	}
	cZ = az
bs:
	if u(cX) < 2147483616 {
		goto bt
	}
	c0 = 134217727
bu:
	l = Fn44818(m, c+28, c0, cW, l1)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	fF = Fn44758(m, fE, l2, 1008128, c+8, cT)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l))+8)) = fF + 32
	Fn44819(m, l1, l)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto i
	}
	goto S
br:
	cZ = cY
	goto bs
bt:
	c0 = cZ
	goto bu
i:
	fI = i(m.ExcTag)
	gh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if c1 == c2 {
		goto bv
	}
	D = c2
bw:
	c3 = D + -32
	*I(p.Add(a, v(u(l))+8)) = c3
	c4 = D + -4
	fJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 1))))
	if fJ != 1 {
		aA = c3
		goto bx
	}
	c5 = 0
	*B(p.Add(a, u(c4))) = b(c5)
	*I(p.Add(a, base.MemoryEA(m, v(u(D+-8)), 0, 4))) = c5
	c6 = D + -20
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 4)))
	Fn9058(m, fK)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 8))) = 0
	fL = *I(p.Add(a, v(u(l))+8))
	aA = fL
bx:
	if c1 != aA {
		D = aA
		goto bw
	}
bv:
	aB = *I(p.Add(a, u(l)))
	if aB == 0 {
		goto by
	}
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn9018(m, aB, fM-aB)
	a = m.M
by:
	{
		m.ExcTag = u(fI)
		m.ExcVals[0] = v(gh)
		m.ExcPending = 1
	}
	goto a
}
func Fn44952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cS, c, bf, bg, bh, H, P, cT, cU, av, cV, cW, cX, cY, cZ, c0 i
	var c1, r, h, bi, c2, A, c3, bj, bk, K, Q, c4, aw, c5, c6, bl i
	var bm, R, e, c7, bn, c8, c9, ax, bo, da, db, bp, dc, bq, br, bs i
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, ay, C, dn, D, ab, bt i
	var bu, az, do, bv, ac, bw, dp, aA, dq, bx, dr, by, bz, ds, dt, du i
	var bA, ad, bB, bC, s, bD, bE, aB, bF, dv, dw, bG, bH, bI, bJ, ae i
	var aC, dx, dy, dz, af, aD, dA, ag, aE, aF, aG, aH, dB, bK, bL, dC i
	var aI, dD, dE, dF, dG, dH, bM, aJ, bN, bO, aK, bP, ah, dI, dJ, dK i
	var bQ, dL, dM, dN, aL, bR, ai, T, o, U, bS, bT, bU, dO, aM, bV i
	var bW, dP, aN, bX, bY, dQ, aj, ak, t, dR, bZ, dS, dT, dU, dV, dW i
	var dX, b0, dY, b1, b2, dZ, b3, d0, d1, b4, d2, b5, d3, b6, d4, d5 i
	var d6, d7, d8, d9, ea, aO, eb, ec, ed, ee, b7, b8, aP, ef, eg, eh i
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, b9, ca, V, cb i
	var cc, cd, eu, al, d, ce, cf, cg, ch, ev, aQ, ci, aR, aS, ew, aT i
	var cj, ck, ex, ey, aU, cl, cm, aV, cn, W, co, ez, aW, aX, cp, l i
	var X, Y, cq, cr, eA, Z, aY, eB, am, eC, cs, aZ, eD, ct, a0, E i
	var q, cu, g, G, eE, cv, L, a1, an, eF, cw, cx, eG, a2, k, w i
	var eH, a3, eI, eJ, ao, eK, eL, a4, eM, cy, eN, cz, a5, ap, eO, cA i
	var a6, y, eP, cB, N, a7, aq, eQ, eR, cC, a8, ar, eS, cD, cE, eT i
	var a9, n, aa, eU, x, eV, eW, as, eX, eY, eZ, e0, cF, ba, at, e1 i
	var cG, bb, cH, e2, cI, e3, e4, cJ, bc, z, e5, cK, O, bd, au, e6 i
	var e7, e8, e9, cL, fa, be, cM, cN i
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, cO j
	var cP j
	var cQ, cR f
	_, _ = ef, ei
	cS = m.G0
	c = cS - 48
	m.G0 = c
	bf = 8
	fb = *J(p.Add(a, base.MemoryEA(m, v(u(l2+bf)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bf)), 0, 8))) = fb
	fc = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = fc
	bg = 16
	bh = l2 + bg
	H = l0 + 20
	P = c + bg
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 27, 1))))
	if cT < 0 {
		goto J
	}
	fd = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = fd
	cM = 24
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l2+cM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+cM)), 0, 4))) = cU
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	cY = Fn43595(m, c+44, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto d
	}
	c0 = Fn12247(m, c+32, P)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto d
	}
	r = c0 ^ cY
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if h != 0 {
		goto L
	}
	R = 0
e:
	e = Fn52206(m, 40, 1040)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto d
	}
	if e != 0 {
		goto M
	}
	bn = Fn9036(m, 4)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4))) = 9706628
	Fn9040(m, bn, 9706744, 3542)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto d
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = c + 48
	return be
b:
	cL = 0
	Fn52178(m, 1041, cL, cL)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	be = 2
	goto h
i:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if b9 == 0 {
		goto b
	}
	ca = l0 + 52
	V = b9
	cb = ca
N:
	cc = 16
	cd = Fn9463(m, V+cc, l2, cc)
	a = m.M
	if cd < 0 {
		al = 1
		goto m
	}
	if cd != 0 {
		al = 0
		goto m
	}
	eu = Fn65741(m, V+32, l2+16)
	a = m.M
	al = eu
m:
	if al != 0 {
		goto O
	}
	d = V
P:
	if al != 0 {
		goto Q
	}
	ce = 0
R:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(V+ce)), 0, 4)))
	if cf != 0 {
		V = cf
		cb = d
		goto N
	}
	if d == ca {
		goto b
	}
	cg = 16
	ch = Fn9463(m, l2, d+cg, cg)
	a = m.M
	if ch < 0 {
		aQ = 1
		goto n
	}
	if ch != 0 {
		aQ = 0
		goto n
	}
	ev = Fn65741(m, l2+16, d+32)
	a = m.M
	aQ = ev
n:
	if aQ != 0 {
		goto b
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ci != 0 {
		goto S
	}
	aR = d
T:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if aR != ew {
		aR = aS
		goto T
	}
	ck = aS
U:
	ex = *I(p.Add(a, v(u(l0))+48))
	if ex != d {
		goto V
	}
	*I(p.Add(a, v(u(l0))+48)) = ck
V:
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l0))+60)) = ey + -1
	aU = *I(p.Add(a, v(u(l0))+52))
	cl = *I(p.Add(a, u(d)))
	if cl == 0 {
		W = d
		goto W
	}
	cm = *I(p.Add(a, v(u(d))+4))
	if cm == 0 {
		aW = d
		aX = cl
		goto o
	}
	aV = cm
X:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if cn != 0 {
		aV = cn
		goto X
	}
	W = aV
W:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if co != 0 {
		aW = W
		aX = co
		goto o
	}
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	l = W
	X = 0
	Y = ez
	cq = 1
Y:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if l != cr {
		goto Z
	}
	*I(p.Add(a, u(Y))) = X
	if l != aU {
		goto aa
	}
	Z = X
	aY = 0
p:
	eB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if l == d {
		a0 = Z
		goto ab
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(l))+8)) = am
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if d != eC {
		goto ac
	}
	*I(p.Add(a, u(am))) = l
ad:
	cs = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cs)), 8, 4))) = l
	*I(p.Add(a, u(l))) = cs
	aZ = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(l))+4)) = aZ
	if aZ == 0 {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4))) = l
ae:
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	*B(p.Add(a, v(u(l))+12)) = b(eD)
	if Z == d {
		goto af
	}
	ct = Z
ag:
	a0 = ct
ab:
	if a0 == 0 {
		goto j
	}
	if eB&1 == 0 {
		goto j
	}
	if cq == 0 {
		goto ah
	}
	E = a0
	q = aY
ai:
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	g = *I(p.Add(a, v(u(q))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q == G {
		goto aj
	}
	if cu&1 != 0 {
		a2 = E
		k = q
		goto ak
	}
	eE = 1
	*B(p.Add(a, v(u(q))+12)) = b(eE)
	cv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(cv)
	L = *I(p.Add(a, v(u(g))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, v(u(g))+4)) = a1
	if a1 == cv {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4))) = g
al:
	an = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4))) = an
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if g != eF {
		goto am
	}
	*I(p.Add(a, u(an))) = L
an:
	*I(p.Add(a, u(L))) = g
	*I(p.Add(a, v(u(g))+8)) = L
	cw = *I(p.Add(a, u(q)))
	if E == cw {
		goto ao
	}
	cx = E
ap:
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 4, 4)))
	a2 = cx
	k = eG
ak:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if w == 0 {
		goto aq
	}
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))))
	if eH != 1 {
		goto ar
	}
aq:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if a3 == 0 {
		goto as
	}
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 12, 1))))
	if eI != 1 {
		cy = a3
		goto q
	}
as:
	eJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(eJ)
	ao = *I(p.Add(a, v(u(k))+8))
	if ao == a2 {
		goto at
	}
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 1))))
	if eK != 0 {
		cG = a2
		bb = ao
		goto r
	}
at:
	eL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 1))) = b(eL)
f:
	e7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 43, 1))))
	if -1 < e7 {
		goto au
	}
	e8 = *I(p.Add(a, v(u(d))+32))
	e9 = *I(p.Add(a, v(u(d))+40))
	Fn9018(m, e8, e9&2147483647)
	a = m.M
au:
	Fn9058(m, d)
	a = m.M
	goto b
av:
	if ed == 0 {
		be = eb
		goto h
	}
	Fn44955(m, H, l2)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = et + -4
	goto i
c:
	b7 = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	if b7 == 0 {
		goto aw
	}
	m.ExcPending = 1
a:
	return 0
J:
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 45, 1))) = b(av)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(av)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(av)
	cV = *I(p.Add(a, v(u(l2))+16))
	cW = *I(p.Add(a, v(u(l2))+20))
	Fn7948(m, P, cV, cW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	goto K
s:
	ds = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ds {
		goto ax
	}
	dt = *I(p.Add(a, v(u(c))+16))
	du = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, dt, du&2147483647)
	a = m.M
ax:
	if bz == 0 {
		goto b
	}
	bA = by + 8
	ad = *I(p.Add(a, v(u(l0))+8))
	bB = *I(p.Add(a, v(u(l0))+12))
	if u(bB) <= u(ad) {
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = bA
	bC = ad + 4
	*I(p.Add(a, v(u(l0))+8)) = bC
	aK = bC
t:
	*I(p.Add(a, v(u(l0))+8)) = aK
	bP = 8
	fj = *J(p.Add(a, base.MemoryEA(m, v(u(l2+bP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bP)), 0, 8))) = fj
	fk = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(c))) = fk
	ah = c + 16
	dI = i(*S(p.Add(a, v(u(l2))+27)))
	if dI < 0 {
		goto az
	}
	fl = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = fl
	cN = 24
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2+cN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+cN)), 0, 4))) = dJ
aA:
	*I(p.Add(a, v(u(c))+28)) = l1
	aL = l0 + 52
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if bR != 0 {
		goto aB
	}
	aj = aL
	ak = aL
k:
	t = Fn52206(m, 48, 1040)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto u
	}
	if t != 0 {
		goto aC
	}
	bZ = Fn9036(m, 4)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4))) = 9706628
	Fn9040(m, bZ, 9706744, 3542)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto u
	}
	goto l
g:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bu = bt + ab<<2
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if az != 0 {
		goto aD
	}
	do = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, u(e))) = do
	*I(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, u(bu))) = l0 + 32
	bv = *I(p.Add(a, u(e)))
	if bv == 0 {
		goto v
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	bw = D + -1
	if D&bw != 0 {
		goto aE
	}
	aA = ac & bw
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(bt+aA<<2)), 0, 4))) = e
v:
	bx = 1
	dr = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = dr + bx
	by = e
	bz = bx
	goto s
aF:
	C = *I(p.Add(a, v(u(l0))+24))
	if C&(C+-1) != 0 {
		goto aG
	}
	D = C
	ab = (C + -1) & r
	goto g
d:
	dj = i(m.ExcTag)
	fi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dk = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < dk {
		goto aH
	}
	dl = *I(p.Add(a, v(u(c))+16))
	dm = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, dl, dm&2147483647)
	a = m.M
aH:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(ay)
	*B(p.Add(a, v(u(c))+45)) = b(ay)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(ay)
	{
		m.ExcTag = u(dj)
		m.ExcVals[0] = v(fi)
		m.ExcPending = 1
	}
	goto c
L:
	bi = base.I32_popcnt(h)
	if 1 < u(bi) {
		goto aI
	}
	A = (h + -1) & r
x:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c3+A<<2)), 0, 4)))
	if bj == 0 {
		R = A
		goto e
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if bk == 0 {
		R = A
		goto e
	}
	K = bk
aJ:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if Q == r {
		goto aK
	}
	if 1 < u(bi) {
		goto aL
	}
	aw = Q & (h + -1)
y:
	if aw != A {
		R = A
		goto e
	}
aM:
	bm = *I(p.Add(a, u(K)))
	if bm != 0 {
		K = bm
		goto aJ
	}
	R = A
	goto e
aI:
	if u(r) < u(h) {
		A = r
		goto x
	}
	c2 = base.I32_rem_u_s(r, h)
	A = c2
	goto x
aK:
	c5 = Fn9463(m, K+8, c, 16)
	a = m.M
	if c5 != 0 {
		bl = 0
		goto aN
	}
	c6 = Fn65735(m, K+24, c+16)
	a = m.M
	bl = c6
aN:
	if bl == 0 {
		goto aM
	}
	by = K
	bz = 0
	goto s
aL:
	if u(Q) < u(h) {
		aw = Q
		goto y
	}
	c4 = base.I32_rem_u_s(Q, h)
	aw = c4
	goto y
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = r
	ax = 0
	*I(p.Add(a, u(e))) = ax
	fe = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = fe
	ff = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ff
	fg = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = fg
	bo = c + 24
	da = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4))) = da
	*J(p.Add(a, u(P))) = 0
	*I(p.Add(a, u(bo))) = ax
	db = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = db
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l0 + 36
	cQ = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	bp = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(bp)
	dc = *I(p.Add(a, v(u(l0))+40))
	cR = base.F32_convert_i32_u(dc + bp)
	if h == ax {
		goto aO
	}
	if base.F32_lt(base.F32_mul(cQ, base.F32_convert_i32_u(h)), cR) == 0 {
		D = h
		ab = R
		goto g
	}
aO:
	bq = h<<1 | (base.B2i32(u(h) < 3) | base.B2i32(h&(h+-1) != 0))
	br = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(cR, cQ)))
	if u(br) < u(bq) {
		goto aP
	}
	bs = br
aQ:
	Fn44953(m, H, bs)
	a = m.M
	dd = m.ExcPending
	if dd == 0 {
		goto aF
	}
	de = i(m.ExcTag)
	fh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 0
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 4, 1))))
	if df != 1 {
		goto z
	}
	dg = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < dg {
		goto z
	}
	dh = *I(p.Add(a, v(u(e))+24))
	di = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, dh, di&2147483647)
	a = m.M
z:
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(de)
		m.ExcVals[0] = v(fh)
		m.ExcPending = 1
	}
	goto d
aP:
	bs = bq
	goto aQ
aG:
	if !(u(C) <= u(r)) {
		D = C
		ab = r
		goto g
	}
	dn = base.I32_rem_u_s(r, C)
	D = C
	ab = dn
	goto g
aD:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(e))) = dq
	*I(p.Add(a, u(az))) = e
	goto v
aE:
	if u(ac) < u(D) {
		aA = ac
		goto w
	}
	dp = base.I32_rem_u_s(ac, D)
	aA = dp
	goto w
ay:
	s = l0 + 4
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bE = ad - bD
	aB = bE>>2 + 1
	if u(aB) < 1073741824 {
		goto aR
	}
	bF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(bF)
	*B(p.Add(a, v(u(c))+45)) = b(bF)
	dv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(dv)
	Fn44946(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	goto l
aR:
	bG = l0 + 16
	*I(p.Add(a, v(u(c))+16)) = bG
	bH = bB - bD
	bI = bH >> 1
	if u(aB) < u(bI) {
		goto aS
	}
	bJ = aB
aT:
	if u(bH) < 2147483644 {
		goto aU
	}
	ae = 1073741823
aV:
	if ae != 0 {
		goto aW
	}
	af = 0
aX:
	*I(p.Add(a, u(c))) = af
	*I(p.Add(a, v(u(c))+12)) = af + ae<<2
	aD = af + bE
	*I(p.Add(a, v(u(c))+4)) = aD
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = bA
	*I(p.Add(a, v(u(c))+8)) = aD + 4
	dA = *I(p.Add(a, v(u(c))+4))
	ag = *I(p.Add(a, u(s)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aF = dA + (ag - aE)
	if ag == aE {
		aI = ag
		goto aY
	}
	aG = ag
	aH = aF
aZ:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = dB
	bK = 4
	bL = aG + bK
	if bL != aE {
		aG = bL
		aH = aH + bK
		goto aZ
	}
	dC = *I(p.Add(a, u(s)))
	aI = dC
aY:
	*I(p.Add(a, v(u(c))+4)) = aF
	*I(p.Add(a, v(u(s))+4)) = aI
	*I(p.Add(a, u(s))) = aF
	*I(p.Add(a, v(u(c))+4)) = aI
	dD = *I(p.Add(a, v(u(s))+4))
	dE = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(s))+4)) = dE
	*I(p.Add(a, v(u(c))+8)) = dD
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	dG = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(s))+8)) = dG
	*I(p.Add(a, v(u(c))+12)) = dF
	dH = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = dH
	bM = *I(p.Add(a, v(u(c))+4))
	aJ = *I(p.Add(a, v(u(c))+8))
	if bM == aJ {
		goto a0
	}
	*I(p.Add(a, v(u(c))+8)) = aJ + (bM-aJ+3)&-4
a0:
	bN = *I(p.Add(a, v(u(l0))+8))
	bO = *I(p.Add(a, u(c)))
	if bO == 0 {
		aK = bN
		goto t
	}
	Fn9058(m, bO)
	a = m.M
	aK = bN
	goto t
aW:
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(aC)
	*B(p.Add(a, v(u(c))+45)) = b(aC)
	dx = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(dx)
	dy = Fn44944(m, bG, ae, aC)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto c
	}
	af = dy
	goto aX
aS:
	bJ = bI
	goto aT
aU:
	ae = bJ
	goto aV
az:
	dK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 45, 1))) = b(dK)
	bQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(bQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(bQ)
	dL = *I(p.Add(a, v(u(l2))+16))
	dM = *I(p.Add(a, v(u(l2))+20))
	Fn7948(m, ah, dL, dM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto c
	}
	goto aA
A:
	d4 = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < d4 {
		goto a1
	}
	d5 = *I(p.Add(a, v(u(c))+16))
	d6 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, d5, d6&2147483647)
	a = m.M
a1:
	if b6 != 0 {
		goto a2
	}
	Fn44955(m, H, l2)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = d8 + -4
	goto b
aB:
	T = aL
	U = bR
	ai = T
	o = U
B:
	bS = 16
	bT = o + bS
	bU = Fn9463(m, c, bT, bS)
	a = m.M
	if bU < 0 {
		aM = 1
		goto C
	}
	if bU != 0 {
		aM = 0
		goto C
	}
	dO = Fn65741(m, c+16, o+32)
	a = m.M
	aM = dO
C:
	if aM == 0 {
		goto a3
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bV != 0 {
		T = o
		U = bV
		ai = T
		o = U
		goto B
	}
	aj = o
	ak = o
	goto k
a4:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if dQ != 0 {
		b6 = 0
		goto A
	}
	aj = o
	ak = ai
	goto k
a3:
	bW = Fn9463(m, bT, c, 16)
	a = m.M
	if bW < 0 {
		aN = 1
		goto D
	}
	if bW != 0 {
		aN = 0
		goto D
	}
	dP = Fn65741(m, o+32, c+16)
	a = m.M
	aN = dP
D:
	if aN == 0 {
		goto a4
	}
	bX = o + 4
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bY != 0 {
		T = bX
		U = bY
		ai = T
		o = U
		goto B
	}
	aj = o
	ak = bX
	goto k
aC:
	fn = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8))) = fn
	b1 = 24
	fo = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+b1)), 0, 8))) = fo
	fp = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	cO = 0
	*J(p.Add(a, u(ah))) = cO
	b2 = c + b1
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	b3 = 0
	*I(p.Add(a, u(b2))) = b3
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 8))) = fp
	*I(p.Add(a, base.MemoryEA(m, v(u(t+40)), 0, 4))) = dZ
	*J(p.Add(a, u(t))) = cO
	*I(p.Add(a, v(u(t))+8)) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = t
	d0 = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4))) = d0
	d1 = *I(p.Add(a, v(u(l0))+48))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 4)))
	if b4 == b3 {
		goto a5
	}
	*I(p.Add(a, v(u(l0))+48)) = b4
a5:
	d2 = *I(p.Add(a, v(u(l0))+52))
	Fn13373(m, d2, t)
	a = m.M
	b5 = 1
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l0))+60)) = d3 + b5
	b6 = b5
	goto A
u:
	dU = i(m.ExcTag)
	fm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < dV {
		goto a6
	}
	dW = *I(p.Add(a, v(u(c))+16))
	dX = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, dW, dX&2147483647)
	a = m.M
a6:
	b0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(b0)
	dY = 0
	*B(p.Add(a, v(u(c))+45)) = b(dY)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(b0)
	{
		m.ExcTag = u(dU)
		m.ExcVals[0] = v(fm)
		m.ExcPending = 1
	}
	goto c
a2:
	d9 = 0
	ea = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	if l0 != ea {
		be = d9
		goto h
	}
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 45, 1))) = b(aO)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(aO)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(aO)
	eb = 0
	ec = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	ed = Fn44987(m, ec)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto c
	}
	goto av
aw:
	b8 = i(cP)
	m.G0 = c
	aP = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4))) = 11013356
	*I(p.Add(a, u(aP))) = 0
	ef = Fn9026(m, b8)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	if eh != 1 {
		goto a7
	}
	ei = Fn9042(m, b8)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if el == 0 {
		goto a8
	}
	Fn44955(m, H, l2)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = i(*B(p.Add(a, v(u(c))+46)))
	if en != 0 {
		goto E
	}
a9:
	er = i(*B(p.Add(a, v(u(c))+45)))
	if er != 0 {
		goto i
	}
	goto b
a7:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto a
E:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = ep + -4
	eq = i(*B(p.Add(a, v(u(c))+45)))
	if eq == 0 {
		goto b
	}
	goto i
a8:
	eo = i(*B(p.Add(a, v(u(c))+46)))
	if eo == 0 {
		goto a9
	}
	goto E
O:
	d = cb
	goto P
Q:
	ce = 4
	goto R
S:
	aT = ci
ba:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if cj != 0 {
		aT = cj
		goto ba
	}
	ck = aT
	goto U
o:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4))) = cp
	l = aW
	X = aX
	Y = cp
	cq = 0
	goto Y
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = X
	Z = aU
	aY = cr
	goto p
aa:
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	Z = aU
	aY = eA
	goto p
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = l
	goto ad
af:
	ct = l
	goto ag
F:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 4)))
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 1))) = b(e5)
	cK = 1
	*B(p.Add(a, v(u(z))+12)) = b(cK)
	O = *I(p.Add(a, u(z)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, u(z))) = bd
	*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 12, 1))) = b(cK)
	if bd == 0 {
		goto bb
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4))) = z
bb:
	au = *I(p.Add(a, v(u(z))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4))) = au
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if z != e6 {
		goto bc
	}
	*I(p.Add(a, u(au))) = O
bd:
	*I(p.Add(a, v(u(z))+8)) = O
	*I(p.Add(a, v(u(O))+4)) = z
	goto f
G:
	cJ = aa
	bc = n
	goto F
j:
	goto f
ah:
	e4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 1))) = b(e4)
	goto j
r:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	if bb == e2 {
		goto be
	}
	cI = 0
bf:
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(cH+cI)), 0, 4)))
	E = cG
	q = e3
	goto ai
aj:
	if cu&1 != 0 {
		a9 = E
		n = q
		goto bg
	}
	eR = 1
	*B(p.Add(a, v(u(q))+12)) = b(eR)
	cC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(cC)
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, u(g))) = a8
	if a8 == cC {
		goto bh
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4))) = g
bh:
	ar = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4))) = ar
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if g != eS {
		goto bi
	}
	*I(p.Add(a, u(ar))) = G
bj:
	*I(p.Add(a, v(u(G))+4)) = g
	*I(p.Add(a, v(u(g))+8)) = G
	cD = *I(p.Add(a, v(u(q))+4))
	if E == cD {
		goto bk
	}
	cE = E
bl:
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	a9 = cE
	n = eT
bg:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aa == 0 {
		goto bm
	}
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if eU != 1 {
		goto G
	}
bm:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if x == 0 {
		goto bn
	}
	eV = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))))
	if eV != 1 {
		goto bo
	}
bn:
	eW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))) = b(eW)
	as = *I(p.Add(a, v(u(n))+8))
	eX = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 1))))
	if eX != 1 {
		goto bp
	}
	if as != a9 {
		cG = a9
		bb = as
		goto r
	}
bp:
	eY = 1
	*B(p.Add(a, v(u(as))+12)) = b(eY)
	goto f
am:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = L
	goto an
ao:
	cx = q
	goto ap
H:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 12, 1))) = b(eP)
	cB = 1
	*B(p.Add(a, v(u(y))+12)) = b(cB)
	N = *I(p.Add(a, v(u(y))+4))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, v(u(y))+4)) = a7
	*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 12, 1))) = b(cB)
	if a7 == 0 {
		goto bq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 4))) = y
bq:
	aq = *I(p.Add(a, v(u(y))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4))) = aq
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if y != eQ {
		goto br
	}
	*I(p.Add(a, u(aq))) = N
bs:
	*I(p.Add(a, v(u(y))+8)) = N
	*I(p.Add(a, u(N))) = y
	goto f
I:
	eN = 1
	*B(p.Add(a, v(u(w))+12)) = b(eN)
	cz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(cz)
	a5 = *I(p.Add(a, v(u(w))+4))
	*I(p.Add(a, u(k))) = a5
	if a5 == cz {
		goto bt
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 4))) = k
bt:
	ap = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, v(u(w))+8)) = ap
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if k != eO {
		goto bu
	}
	*I(p.Add(a, u(ap))) = w
bv:
	*I(p.Add(a, v(u(k))+8)) = w
	*I(p.Add(a, v(u(w))+4)) = k
	cA = k
	a6 = w
	goto H
q:
	cA = cy
	a6 = k
	goto H
ar:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if a4 == 0 {
		goto I
	}
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 1))))
	if eM == 1 {
		goto I
	}
	cy = a4
	goto q
bu:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = w
	goto bv
br:
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = N
	goto bs
bi:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = G
	goto bj
bk:
	cE = q
	goto bl
bo:
	if aa == 0 {
		goto bw
	}
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if eZ != 1 {
		goto G
	}
bw:
	e0 = 1
	*B(p.Add(a, v(u(x))+12)) = b(e0)
	cF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))) = b(cF)
	ba = *I(p.Add(a, u(x)))
	*I(p.Add(a, v(u(n))+4)) = ba
	if ba == cF {
		goto bx
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4))) = n
bx:
	at = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, v(u(x))+8)) = at
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if n != e1 {
		goto by
	}
	*I(p.Add(a, u(at))) = x
bz:
	*I(p.Add(a, v(u(n))+8)) = x
	*I(p.Add(a, u(x))) = n
	cJ = n
	bc = x
	goto F
by:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = x
	goto bz
be:
	cI = 4
	goto bf
bc:
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = O
	goto bd
}
func Fn45146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, R, x, S, T, V, W, h, y, f, z, A, X i
	var Y, Z, aa, C, ab, ac, d, ad, ae, l, D, af, n, E, c, F i
	var o, ag, ah, ai, G, e, aj, q, r, ak, al, s, t, am, an, ao i
	var ap, aq, ar, as, H, at, au, av, K, aw, ax, ay, g, az, w, aA i
	var L, aB, aC, aD, aE, aF i
	var N, aG, aH j
	_, _, _, _, _ = ao, ar, au, aw, az
	O = m.G0
	b = O - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = l2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(b))+72)) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, v(u(b))+32)) = N
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Q != 1 {
		goto i
	}
	Fn45112(m, l0, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	x = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < T {
		h = 1
		goto d
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if V != 1 {
		h = 0
		goto d
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(W == 0)
d:
	y = x
	f = S
j:
	if f == 0 {
		K = 0
		goto e
	}
	z = f + 8
	if h != 0 {
		goto k
	}
	A = Fn26320(m, 0, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	if C == 0 {
		goto b
	}
	ab = m.T0[C].(func(*base.Module, i) i)(m, b+72)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, ae, 65536, l, l)
	a = m.M
	if D == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
m:
	af = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, af, 2, n, n)
	a = m.M
	if E == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
n:
	c = 31
o:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[45]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto o
g:
	if -1 < g {
		goto p
	}
	aF = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aF)
	a = m.M
p:
	m.G0 = b + 80
	return K
a:
	aC = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aD {
		goto q
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aE)
	a = m.M
q:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	return 0
e:
	aw = Fn45111(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(b))+44))
	g = *I(p.Add(a, v(u(b))+36))
	az = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	w = g
s:
	if w == 0 {
		goto g
	}
	aA = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto t
	}
	L = b + 40
u:
	Fn26329(m, 0, L, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
v:
	au = Fn9629(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = 1
	goto e
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	y = H
	f = at
	goto j
k:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Z == 0 {
		goto b
	}
	goto l
f:
	o = 0
	if c == 26 {
		goto w
	}
	if c != 16 {
		e = o
		goto c
	}
w:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[46]))), 0, 1))))
	if ag != 112 {
		e = o
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[47]))), 0, 1))))
	if ah != 108 {
		e = o
		goto c
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[48]))), 0, 1))))
	if ai == 95 {
		goto x
	}
	G = 0
y:
	e = G
c:
	if e == 0 {
		goto h
	}
	aj = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, aj, 512, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	ak = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ak
h:
	al = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, al, 256, s, s)
	a = m.M
	if t == s {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 18
	*I(p.Add(a, u(t))) = 226091
z:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(b))) = an
	ao = Fn45122(m, d, 479740, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto A
	}
	goto v
x:
	G = 305676
	goto y
A:
	aq = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn9629(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
r:
	w = ay
	goto s
t:
	L = aA
	goto u
}
func Fn46780(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, a5, b, a6, s, a7, a8, a9, ba, bb, bc, bd, az, be, bf, bg i
	var bh, bi, c, bj, bk, E, aA, bl, F, aB, g, aC, G, bm, bn, bo i
	var aD, n, bp, H, K, bq, br, L, aE, x, aF, N, aG, O, bs, P i
	var Q, bt, R, T, bu, bv, bw, bx, by, bz, aH, bA, U, aI, y, bB i
	var bC, V, W, aJ, f, t, bD, bE, bF, bG, bH, bI, aK, bJ, bK, bL i
	var bM, bN, bO, bP, aL, bQ, bR, bS, d, bT, bU, X, aM, bV, Y, aN i
	var h, aO, Z, bW, bX, bY, aP, o, bZ, aa, ab, b0, b1, ac, aQ, z i
	var aR, ad, aS, ae, b2, af, ag, b3, ah, ai, b4, aT, b5, b6, aj, b7 i
	var b8, b9, aU, ca, cb, cc, cd, ce, cf, w, cg, ch, ci, cj, ck, cl i
	var cm, cn, co, cp, cq, e, cr, cs, ak, aV, ct, al, aW, l, aX, am i
	var cu, cv, cw, aY, q, cx, an, ao, cy, cz, ap, aZ, A, a0, aq, a1 i
	var ar, cA, as, at, cB, au, av, cC, cD, cE, cF, cG, cH, cI, cJ, cK i
	var cL, cM, cN, cO, cP, cQ, aw, cR, cS, cT, cU, cV, cW, cX, cY, cZ i
	var ax, c0, c1, C, c2, c3, a2, r, c4, c5, c6, c7, c8, c9, da, db i
	var dc, D, dd, de i
	var df, a3, dg, a4, dh, di, dj, dk, dl, dm, dn j
	_, _, _, _, _, _, _, _, _, _, _, _ = a9, bv, by, bO, ca, cd, ch, cD, cG, cK, cT, c6
	ay = 0
	a5 = m.G0
	b = a5 - 144
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 4))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = 0
	*I(p.Add(a, v(u(b))+104)) = 11027476
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	s = Fn11138(m, b+64, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+120)) = 1
	*J(p.Add(a, v(u(b))+108)) = 8589934593
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	a9 = Fn12400(m, b+128, s)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto w
	}
	if a8 != 0 {
		goto x
	}
	az = 16044116
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = az
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < be {
		goto z
	}
	bf = *I(p.Add(a, u(s)))
	Fn9058(m, bf)
	a = m.M
z:
	bg = Fn47844(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	a3 = Fn47850(m, bg, b+104)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if a3 != -1 {
		goto A
	}
	c = Fn9626(m, b+64)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = 0
	aA = Fn64572(m, bk, 65536, E, E)
	a = m.M
	if aA == E {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 1
B:
	bl = *I(p.Add(a, u(c)))
	F = 0
	aB = Fn64572(m, bl, 2, F, F)
	a = m.M
	if aB == F {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 10332
C:
	g = 54
D:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[49]))), 0, 1))))
	if aC == 47 {
		goto i
	}
	if aC == 92 {
		goto i
	}
	g = g + -1
	goto D
d:
	*I(p.Add(a, v(u(b))+104)) = 11027476
	dd = i(*S(p.Add(a, v(u(b))+139)))
	if -1 < dd {
		goto E
	}
	de = *I(p.Add(a, v(u(b))+128))
	Fn9058(m, de)
	a = m.M
E:
	m.G0 = b + 144
	return D & 1
a:
	da = i(m.ExcTag)
	dn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 11027476
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 139, 1))))
	if -1 < db {
		goto F
	}
	dc = *I(p.Add(a, v(u(b))+128))
	Fn9058(m, dc)
	a = m.M
F:
	{
		m.ExcTag = u(da)
		m.ExcVals[0] = v(dn)
		m.ExcPending = 1
	}
	return 0
w:
	bb = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bc {
		goto G
	}
	bd = *I(p.Add(a, u(s)))
	Fn9058(m, bd)
	a = m.M
G:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
x:
	az = 16043996
	goto y
H:
	c6 = Fn9629(m, c)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = Fn46675(m, l0, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	D = c8
	goto d
A:
	aH = Fn46585(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if U == aI {
		W = U
		goto j
	}
	y = U
I:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 28, 4)))
	if bC == 1 {
		W = y
		goto j
	}
	V = y + 4
	if V != aI {
		y = V
		goto I
	}
	W = V
j:
	aJ = b + 88
	f = W
	t = ay
e:
	bD = Fn46585(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	if f == bF {
		goto J
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 24, 4)))
	if bH == 0 {
		C = t
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = 0
	*I(p.Add(a, v(u(b))+64)) = 11027476
	bI = *I(p.Add(a, u(f)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 24, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	bL = m.T0[bK].(func(*base.Module, i) i)(m, aK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+80)) = a3
	*J(p.Add(a, v(u(b))+68)) = 8589934593
	bN = *I(p.Add(a, k[50]))
	bO = Fn12400(m, aJ, bL)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if bN != 0 {
		goto K
	}
	aL = 16044116
L:
	*I(p.Add(a, v(u(b))+100)) = aL
	bQ = Fn47844(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	a4 = Fn47849(m, bQ, b+64)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if a4 != -1 {
		ax = t
		goto l
	}
	d = Fn9626(m, b+48)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = 0
	aM = Fn64572(m, bU, 65536, X, X)
	a = m.M
	if aM == X {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 1
M:
	bV = *I(p.Add(a, u(d)))
	Y = 0
	aN = Fn64572(m, bV, 2, Y, Y)
	a = m.M
	if aN == Y {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 10333
N:
	h = 54
O:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[49]))), 0, 1))))
	if aO == 47 {
		goto m
	}
	if aO == 92 {
		goto m
	}
	h = h + -1
	goto O
i:
	G = 0
	if j(1)<<(uint(base.I64_extend_i32_u(g+-3))%64)&72569914916864 == 0 {
		n = G
		goto f
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[51]))), 0, 1))))
	if bm != 112 {
		n = G
		goto f
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[52]))), 0, 1))))
	if bn != 108 {
		n = G
		goto f
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[53]))), 0, 1))))
	if bo == 95 {
		goto P
	}
	aD = 0
Q:
	n = aD
f:
	if n == 0 {
		goto n
	}
	bp = *I(p.Add(a, u(c)))
	H = 0
	K = Fn64572(m, bp, 512, H, H)
	a = m.M
	if K == H {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = n
	bq = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = bq
n:
	br = *I(p.Add(a, u(c)))
	L = 0
	aE = Fn64572(m, br, 128, L, L)
	a = m.M
	if aE == L {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 683
R:
	x = 50
S:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[53]))), 0, 1))))
	if aF == 47 {
		goto o
	}
	if aF == 92 {
		goto o
	}
	N = -1
	aG = x + N
	if aG != N {
		x = aG
		goto S
	}
	O = N
T:
	bs = *I(p.Add(a, u(c)))
	P = 0
	Q = Fn64572(m, bs, 64, P, P)
	a = m.M
	if Q == P {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 49 - O
	*I(p.Add(a, u(Q))) = O + 508394
U:
	bt = *I(p.Add(a, u(c)))
	R = 0
	T = Fn64572(m, bt, 256, R, R)
	a = m.M
	if T == R {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 15
	*I(p.Add(a, u(T))) = 110218
V:
	bu = *I(p.Add(a, k[54]))
	*I(p.Add(a, u(b))) = bu
	bv = Fn9627(m, c, 10332, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto W
	}
	goto H
P:
	aD = 305676
	goto Q
W:
	bx = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = Fn9629(m, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
o:
	O = x
	goto T
k:
	c2 = Fn46585(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 4, 4)))
	if f == a2 {
		t = C
		goto e
	}
	r = f + 4
X:
	if r == a2 {
		f = r
		t = C
		goto e
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 28, 4)))
	if c5 == 1 {
		f = r
		t = C
		goto e
	}
	r = r + 4
	goto X
l:
	*I(p.Add(a, v(u(b))+64)) = 11027476
	c0 = i(*S(p.Add(a, v(u(b))+99)))
	if -1 < c0 {
		goto Y
	}
	c1 = *I(p.Add(a, v(u(b))+88))
	Fn9058(m, c1)
	a = m.M
Y:
	if a4 == -1 {
		D = ax
		goto d
	}
	C = ax
	goto k
b:
	cX = i(m.ExcTag)
	dm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 11027476
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 99, 1))))
	if -1 < cY {
		goto Z
	}
	cZ = *I(p.Add(a, v(u(b))+88))
	Fn9058(m, cZ)
	a = m.M
Z:
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(dm)
		m.ExcPending = 1
	}
	goto a
aa:
	cT = Fn9629(m, d)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	cV = Fn46675(m, l0, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	ax = cV
	goto l
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+72)) = 0
	*I(p.Add(a, v(u(b))+64)) = 11027416
	cf = *I(p.Add(a, k[55]))
	w = Fn11138(m, b+48, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+68)) = 1
	ch = Fn12400(m, b+72, w)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto ab
	}
	*I(p.Add(a, v(u(b))+84)) = 16044116
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < cm {
		goto ac
	}
	cn = *I(p.Add(a, u(w)))
	Fn9058(m, cn)
	a = m.M
ac:
	co = Fn47844(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	dj = Fn47851(m, co, b+64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	if dj != -1 {
		goto ad
	}
	e = Fn9626(m, b+48)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto c
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = 0
	aV = Fn64572(m, cs, 65536, ak, ak)
	a = m.M
	if aV == ak {
		goto ae
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = 1
ae:
	ct = *I(p.Add(a, u(e)))
	al = 0
	aW = Fn64572(m, ct, 2, al, al)
	a = m.M
	if aW == al {
		goto af
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 10193
af:
	l = 54
ag:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[49]))), 0, 1))))
	if aX == 47 {
		goto p
	}
	if aX == 92 {
		goto p
	}
	l = l + -1
	goto ag
K:
	aL = 16043996
	goto L
m:
	Z = 0
	if j(1)<<(uint(base.I64_extend_i32_u(h+-3))%64)&72569914916864 == 0 {
		o = Z
		goto g
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[51]))), 0, 1))))
	if bW != 112 {
		o = Z
		goto g
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[52]))), 0, 1))))
	if bX != 108 {
		o = Z
		goto g
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[53]))), 0, 1))))
	if bY == 95 {
		goto ah
	}
	aP = 0
ai:
	o = aP
g:
	if o == 0 {
		goto q
	}
	bZ = *I(p.Add(a, u(d)))
	aa = 0
	ab = Fn64572(m, bZ, 512, aa, aa)
	a = m.M
	if ab == aa {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = o
	b0 = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = b0
q:
	b1 = *I(p.Add(a, u(d)))
	ac = 0
	aQ = Fn64572(m, b1, 128, ac, ac)
	a = m.M
	if aQ == ac {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = 711
aj:
	z = 50
ak:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[53]))), 0, 1))))
	if aR == 47 {
		goto r
	}
	if aR == 92 {
		goto r
	}
	ad = -1
	aS = z + ad
	if aS != ad {
		z = aS
		goto ak
	}
	ae = ad
al:
	b2 = *I(p.Add(a, u(d)))
	af = 0
	ag = Fn64572(m, b2, 64, af, af)
	a = m.M
	if ag == af {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = 49 - ae
	*I(p.Add(a, u(ag))) = ae + 508394
am:
	b3 = *I(p.Add(a, u(d)))
	ah = 0
	ai = Fn64572(m, b3, 256, ah, ah)
	a = m.M
	if ai == ah {
		goto an
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = 15
	*I(p.Add(a, u(ai))) = 110218
an:
	b4 = *I(p.Add(a, u(f)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 24, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	aj = m.T0[b6].(func(*base.Module, i) i)(m, aT)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto s
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 11, 1))))
	if b9 < 0 {
		goto ao
	}
	aU = aj
ap:
	*I(p.Add(a, v(u(b))+32)) = aU
	ca = Fn9627(m, d, 10333, b+32)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto s
	}
	goto aa
ah:
	aP = 305676
	goto ai
s:
	cc = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cd = Fn9629(m, d)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto b
r:
	ae = z
	goto al
ao:
	aU = b8
	goto ap
t:
	*I(p.Add(a, v(u(b))+64)) = 11027416
	cR = i(*S(p.Add(a, v(u(b))+83)))
	if -1 < cR {
		D = aw
		goto d
	}
	cS = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, cS)
	a = m.M
	D = aw
	goto d
c:
	cO = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 11027416
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < cP {
		goto aq
	}
	cQ = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, cQ)
	a = m.M
aq:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
	goto a
ab:
	cj = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < ck {
		goto ar
	}
	cl = *I(p.Add(a, u(w)))
	Fn9058(m, cl)
	a = m.M
ar:
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto c
as:
	cK = Fn9629(m, e)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	cM = Fn46675(m, l0, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	aw = cM
	goto t
ad:
	cI = Fn46675(m, l0, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	aw = cI
	goto t
p:
	am = 0
	if j(1)<<(uint(base.I64_extend_i32_u(l+-3))%64)&72569914916864 == 0 {
		q = am
		goto h
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[51]))), 0, 1))))
	if cu != 112 {
		q = am
		goto h
	}
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[52]))), 0, 1))))
	if cv != 108 {
		q = am
		goto h
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[53]))), 0, 1))))
	if cw == 95 {
		goto at
	}
	aY = 0
au:
	q = aY
h:
	if q == 0 {
		goto u
	}
	cx = *I(p.Add(a, u(e)))
	an = 0
	ao = Fn64572(m, cx, 512, an, an)
	a = m.M
	if ao == an {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = q
	cy = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = cy
u:
	cz = *I(p.Add(a, u(e)))
	ap = 0
	aZ = Fn64572(m, cz, 128, ap, ap)
	a = m.M
	if aZ == ap {
		goto av
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = 726
av:
	A = 50
aw:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[53]))), 0, 1))))
	if a0 == 47 {
		goto v
	}
	if a0 == 92 {
		goto v
	}
	aq = -1
	a1 = A + aq
	if a1 != aq {
		A = a1
		goto aw
	}
	ar = aq
ax:
	cA = *I(p.Add(a, u(e)))
	as = 0
	at = Fn64572(m, cA, 64, as, as)
	a = m.M
	if at == as {
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = 49 - ar
	*I(p.Add(a, u(at))) = ar + 508394
ay:
	cB = *I(p.Add(a, u(e)))
	au = 0
	av = Fn64572(m, cB, 256, au, au)
	a = m.M
	if av == au {
		goto az
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = 15
	*I(p.Add(a, u(av))) = 110218
az:
	cC = *I(p.Add(a, k[55]))
	*I(p.Add(a, v(u(b))+16)) = cC
	cD = Fn9627(m, e, 10193, b+16)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto aA
	}
	goto as
at:
	aY = 305676
	goto au
aA:
	cF = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cG = Fn9629(m, e)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto c
v:
	ar = A
	goto ax
}
func Fn52738(m *base.Module, l0 int32) {
	a := m.M
	var aU, c, aV, E, aW, F, l, G, H, K, aX, L, N, o, O, aY i
	var aZ, a0, P, a1, a2, Q, R, a3, a4, T, V, a5, a6, a7, a8, W i
	var a9, ba, bb, bc, bd, be, X, bf, bg, Y, bh, bi, bj, e, bk, Z i
	var bl, bm, bn, aa, bo, x, ab, ac, ad, bp, ae, bq, af, ag, br, bs i
	var bt, ah, bu, bv, bw, bx, by, bz, bA, bB, ai, bC, bD, bE, bF, aj i
	var bG, bH, bI, bJ, bK, bL, f, ak, bM, bN, r, bO, al, y, bP, bQ i
	var s, t, g, bR, bS, am, bT, bU, z, bV, an, bW, bX, ao, ap, aq i
	var bY, bZ, b0, A, b1, b2, ar, b3, h, b4, b5, b6, b7, b8, b9, ca i
	var cb, cc, cd, ce, cf, as, cg, ch, ci, cj, ck, cl, cm, cn, co, at i
	var au, C, cp, cq, cr, cs, ct, k, cu, cv, cw, cx, cy, cz, cA, cB i
	var cC, cD, cE, cF, cG, cH, av, q, cI, cJ, cK, cL, cM, cN, aw, cO i
	var cP, cQ, cR, cS, cT, ax, cU, cV, cW, cX, ay, cY, cZ, c0, n, c1 i
	var c2, c3, az, c4, c5, c6, aA, aB, w, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, c7, aL, aM, c8, c9, aN, aO, aP, da, db, dc, dd, de, df j
	var dg, dh, di, aQ, dj, dk j
	var aR, aS, aT d
	_, _, _, _, _, _, _, _ = bd, bw, bz, b6, cn, cp, cs, cv
	aU = m.G0
	c = aU - 112
	m.G0 = c
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if aV != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+88))
	if E == 0 {
		goto m
	}
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(4), 4)))))
	if aW == 0 {
		goto f
	}
m:
	aJ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aJ
	F = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = F
	l = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l
	G = base.I32_wrap_i64(aJ)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if H == 0 {
		L = G
		goto n
	}
	K = m.T0[H].(func(*base.Module, i) i)(m, G)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = K
	L = K
n:
	aK = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aK
	N = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = N
	o = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = o
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if O == 0 {
		goto o
	}
	aY = m.T0[O].(func(*base.Module, i) i)(m, base.I32_wrap_i64(aK))
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+32)) = aY
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = F
	aL = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+48)) = aL
	Q = base.I32_wrap_i64(aL)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l
	R = *I(p.Add(a, u(l)))
	if R == 0 {
		goto q
	}
	a3 = m.T0[R].(func(*base.Module, i) i)(m, Q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+48)) = a3
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = N
	aM = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+64)) = aM
	T = base.I32_wrap_i64(aM)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = o
	V = *I(p.Add(a, u(o)))
	if V == 0 {
		goto r
	}
	a5 = m.T0[V].(func(*base.Module, i) i)(m, T)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto s
	}
	*I(p.Add(a, v(u(c))+64)) = a5
r:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if X == 0 {
		goto t
	}
	m.T0[X].(func(*base.Module, i))(m, T)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto u
	}
t:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if Y == 0 {
		goto v
	}
	m.T0[Y].(func(*base.Module, i))(m, Q)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto w
	}
v:
	bj = *I(p.Add(a, v(u(c))+56))
	e = m.T0[bj].(func(*base.Module, i, i) i)(m, c+48, 104)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if e != 0 {
		goto x
	}
	Z = Fn9036(m, 4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 9706628
	Fn9040(m, Z, 9706744, 3542)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 112
	return
f:
	n = *I(p.Add(a, v(u(l0))+84))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = c1
	c2 = *I(p.Add(a, v(u(n))+12))
	*I(p.Add(a, v(u(n))+12)) = 0
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	*I(p.Add(a, v(u(n))+24)) = c2 + c3
	az = *I(p.Add(a, v(u(l0))+92))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 24, 4)))
	m.T0[c5].(func(*base.Module, i, i))(m, c+80, az)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+60))
	aR = *D(p.Add(a, v(u(l0))+64))
	aB = *I(p.Add(a, v(u(l0))+72))
	w = *I(p.Add(a, v(u(l0))+84))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	aD = *I(p.Add(a, v(u(l0))+76))
	if u(aD) < u(aC) {
		goto y
	}
	aE = aD
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4))) = aE
	aF = *I(p.Add(a, v(u(c))+96))
	if u(aB) < u(aF) {
		goto A
	}
	aG = aB
B:
	*I(p.Add(a, v(u(w))+48)) = aG
	aS = *D(p.Add(a, v(u(c))+88))
	if base.F64_lt(aS, aR) != 0 {
		goto C
	}
	aT = aS
D:
	*D(p.Add(a, v(u(w))+40)) = aT
	aH = *I(p.Add(a, v(u(c))+84))
	if u(aA) < u(aH) {
		goto E
	}
	aI = aH
F:
	*I(p.Add(a, v(u(w))+36)) = aI
	goto e
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = 11148376
	*I(p.Add(a, v(u(h))+24)) = 22724
	av = 0
	*I(p.Add(a, v(u(h))+20)) = av
	*I(p.Add(a, v(u(h))+16)) = ar
	*I(p.Add(a, v(u(h))+12)) = e
	*I(p.Add(a, u(h))) = 11148520
	*I(p.Add(a, v(u(l0))+84)) = e
	q = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = h
	*I(p.Add(a, v(u(c))+88)) = 22725
	*I(p.Add(a, v(u(c))+92)) = 9916788
	if q == av {
		goto j
	}
	cI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(i(-1))))
	if cI != 0 {
		goto j
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 8, 4)))
	m.T0[cK].(func(*base.Module, i))(m, q)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	Fn7929(m, q)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
j:
	cN = *I(p.Add(a, v(u(c))+92))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 4, 4)))
	if aw == 0 {
		goto H
	}
	cO = *I(p.Add(a, v(u(c))+80))
	m.T0[aw].(func(*base.Module, i))(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto I
	}
H:
	Fn52741(m, g)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto J
	}
	cT = *I(p.Add(a, v(u(c))+76))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 4, 4)))
	if ax == 0 {
		goto K
	}
	cU = *I(p.Add(a, v(u(c))+64))
	m.T0[ax].(func(*base.Module, i))(m, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto L
	}
K:
	cX = *I(p.Add(a, v(u(c))+60))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 4, 4)))
	if ay == 0 {
		goto f
	}
	cY = *I(p.Add(a, v(u(c))+48))
	m.T0[ay].(func(*base.Module, i))(m, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto M
	}
	goto f
c:
	at = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	if at == 0 {
		goto N
	}
	m.ExcPending = 1
b:
	return
p:
	a0 = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if P == 0 {
		goto O
	}
	m.T0[P].(func(*base.Module, i))(m, L)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto P
	}
O:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto c
P:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = Fn43692(m, c+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto c
s:
	a7 = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	if W == 0 {
		goto Q
	}
	a9 = *I(p.Add(a, v(u(c))+48))
	m.T0[W].(func(*base.Module, i))(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto R
	}
Q:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto g
R:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	goto G
a:
	cm = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cn = Fn52742(m, c+48)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto c
	}
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto c
x:
	bn = *I(p.Add(a, v(u(l0))+80))
	aN = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = aN
	aa = 10283884
	*I(p.Add(a, v(u(e))+16)) = aa
	*J(p.Add(a, v(u(e))+8)) = aN
	*I(p.Add(a, v(u(e))+4)) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4398046512128
	*J(p.Add(a, v(u(e))+40)) = 4611686018427387904
	*I(p.Add(a, v(u(e))+36)) = 1073741824
	*I(p.Add(a, v(u(e))+32)) = 11015168
	*I(p.Add(a, u(e))) = 11148228
	aO = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = aO
	bo = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = bo
	x = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = x
	ab = base.I32_wrap_i64(aO)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ac == 0 {
		ae = ab
		goto T
	}
	ad = m.T0[ac].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+80)) = ad
	ae = ad
T:
	aP = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = aP
	bq = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = bq
	af = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ag == 0 {
		goto U
	}
	br = m.T0[ag].(func(*base.Module, i) i)(m, base.I32_wrap_i64(aP))
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto V
	}
	*I(p.Add(a, v(u(c))+96)) = br
U:
	bw = Fn45215(m, e+56, c+80)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto W
	}
	bB = *I(p.Add(a, v(u(c))+108))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	if ai == 0 {
		goto X
	}
	bC = *I(p.Add(a, v(u(c))+96))
	m.T0[ai].(func(*base.Module, i))(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto Y
	}
X:
	bF = *I(p.Add(a, v(u(c))+92))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	if aj == 0 {
		goto Z
	}
	bG = *I(p.Add(a, v(u(c))+80))
	m.T0[aj].(func(*base.Module, i))(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto aa
	}
Z:
	bJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 1))) = b(bJ)
	*I(p.Add(a, v(u(e))+92)) = bn
	*I(p.Add(a, v(u(e))+88)) = 0
	bK = *I(p.Add(a, v(u(c))+72))
	bL = *I(p.Add(a, v(u(c))+68))
	f = *I(p.Add(a, v(u(c))+76))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ak != 0 {
		goto ab
	}
	bM = *I(p.Add(a, v(u(c))+64))
	y = bM
ac:
	s = y
	t = y
ad:
	g = Fn9012(m, 16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = bK
	*I(p.Add(a, v(u(g))+4)) = bL
	*I(p.Add(a, u(g))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = f
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ao != 0 {
		goto af
	}
	ap = f
ag:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if aq == 0 {
		A = ao
		goto ah
	}
	m.T0[aq].(func(*base.Module, i))(m, t)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto ai
	}
	b0 = *I(p.Add(a, v(u(f))+4))
	A = b0
ah:
	if A == 0 {
		goto aj
	}
	m.T0[A].(func(*base.Module, i))(m, s)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto ak
	}
aj:
	*I(p.Add(a, v(u(c))+92)) = 11148376
	*I(p.Add(a, v(u(c))+88)) = 22724
	*J(p.Add(a, v(u(c))+80)) = base.I64_extend_i32_u(g)
	ar = Fn52740(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+80)) = ar
	h = Fn9012(m, 32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto al
	}
	goto S
V:
	bt = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if ah == 0 {
		goto am
	}
	m.T0[ah].(func(*base.Module, i))(m, ae)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto an
	}
am:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto a
an:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	by = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = Fn43692(m, c+80)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto a
Y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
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
i:
	bV = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if an == 0 {
		goto ao
	}
	m.T0[an].(func(*base.Module, i))(m, z)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto ap
	}
ao:
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto a
aq:
	bP = m.T0[al].(func(*base.Module, i) i)(m, r)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		z = r
		goto i
	}
	s = r
	t = bP
	goto ad
ab:
	bN = *I(p.Add(a, v(u(c))+64))
	r = m.T0[ak].(func(*base.Module, i) i)(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	al = *I(p.Add(a, u(f)))
	if al != 0 {
		goto aq
	}
	y = r
	goto ac
ae:
	bS = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if am == 0 {
		goto ar
	}
	m.T0[am].(func(*base.Module, i))(m, t)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto as
	}
ar:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	z = s
	goto i
as:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		z = s
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ap = 9916788
	goto ag
ai:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cj = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52741(m, g)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto at
	}
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto a
d:
	ce = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	if as == 0 {
		goto au
	}
	cg = *I(p.Add(a, v(u(c))+80))
	m.T0[as].(func(*base.Module, i))(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto av
	}
au:
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto h
al:
	b5 = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	if b5 != 0 {
		m.ExcPending = 1
		goto d
	}
	m.G0 = c
	b6 = Fn9042(m, i(de))
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	m.T0[b8].(func(*base.Module, i, i))(m, c+80, e)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto k
	}
	Fn9045(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cb = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	cc = m.ExcPending
	if cc == 0 {
		{
			m.ExcTag = u(cb)
			m.ExcVals[0] = v(df)
			m.ExcPending = 1
		}
		goto d
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	au = i(aQ)
	m.G0 = c
	C = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 11148200
	*I(p.Add(a, u(C))) = 0
	cp = Fn9026(m, au)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if cr != 2 {
		goto aw
	}
	cs = Fn9042(m, au)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	k = Fn9646(m, c+4, 1121275)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto l
	}
	cv = Fn9696(m, l0+100, k)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto ax
	}
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < cE {
		goto ay
	}
	cF = *I(p.Add(a, u(k)))
	cG = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, cF, cG&2147483647)
	a = m.M
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 1
	Fn9043(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	goto e
aw:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto b
l:
	cB = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto az
	}
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto b
ax:
	cx = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < cy {
		goto aA
	}
	cz = *I(p.Add(a, u(k)))
	cA = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, cz, cA&2147483647)
	a = m.M
aA:
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto l
az:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aE = aC
	goto z
A:
	aG = aF
	goto B
C:
	aT = aR
	goto D
E:
	aI = aA
	goto F
}
func Fn53386(m *base.Module, l0 int32, l1 int32) int32 {
	var O u
	a := m.M
	var bq, c, br, bs, f, bt, as, bu, P, Q, bv, at, bw, s, au, bx i
	var by, bz, av, g, bA, R, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, bN, bO, bP, A, bQ, C, aw, ax, ay, bR, bS, T, D, az i
	var W, aA, aB, aC, bT, aD, X, bU, bV, bW, aE, aF, bX, bY, bZ, b0 i
	var b1, b2, b3, Y, aG, aH, aI, E, Z, aa, F, b4, b5, b6, b7, b8 i
	var b9, ca, ab, cb, cc, cd, ce, cf, cg, ch, aJ, ci, cj, ck, cl, n i
	var cm, cn, co, l, cp, cq, t, aK, G, ac, cr, cs, ct, cu, cv, cw i
	var cx, ad, cy, cz, cA, cB, cC, H, cD, K, aL, aM, aN, cE, cF, ae i
	var L, aO, af, aP, aQ, aR, cG, aS, ag, cH, cI, aT, aU, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, cR, aV, aW, cS, cT, cU, cV, cW, cX, cY, cZ i
	var c0, ah, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, ai, aX, dc i
	var dd, de, df, dg, dh, aY, di, dj, dk, dl, dm, aZ, aj, dn, do, dp i
	var dq, dr, a0, a1, ds, dt, du, dv, dw, dx, dy, w, a2, a3, dz, a4 i
	var a5, dA, dB, dC, dD, dE, dF, o, dG, dH, dI, dJ, dK, dL, dM, dN i
	var ak, a6, a7, al, dO, dP, a8, dQ, a9, ba, dR, dS, dT, dU, q, dV i
	var dW, dX, dY, dZ, d0, x, bb, bc, d1, bd, be, d2, d3, d4, d5, d6 i
	var d7, e, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, r, ei, ej, ek i
	var N, y, el, em, en, eo, bf, bg, ep, eq, h i
	var z, er, es, am, et, bh, eu, ev, ew, ex, bi, bj, bk, ey, ez, an j
	var eA, bl, eB, ao, bm, eC, eD, eE, ap, eF, bn, eG, eH, eI, eJ, eK j
	var eL, aq, bo, eM, eN, eO, ar, bp, eP j
	var eQ d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bC, bJ, bM, bY, b9, cd, cj, cw, cK, cS, cU, dc, df, do, ds, du
	_, _, _, _, _, _, _, _, _ = dz, dA, dH, dM, d1, d2, d9, ee, eq
	bq = m.G0
	c = bq - 8704
	m.G0 = c
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if br == 1 {
		goto t
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if bs != 0 {
		goto u
	}
	f = *I(p.Add(a, u(l1)))
	z = Fn7923(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l1)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 73, 1))))
	switch bu + -1 {
	case 0, 1:
		s = 1
		goto f
	default:
	case 3:
		goto v
	}
	s = 0
f:
	au = s
w:
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bx, i(16), 4)))))
	bz = i(*B(p.Add(a, v(u(l1))+8)))
	if bz != 0 {
		h = 1
		goto c
	}
	av = by
x:
	g = 0
y:
	bA = base.AtomicLoad32_8u(m, f, i(32))
	if bA != 1 {
		goto z
	}
	R = 0
	if g&1 == R {
		h = R
		goto c
	}
	bB = *I(p.Add(a, k[56]))
	bC = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, bB, i(104), 4))), base.Ui32(i(1))))
	h = R
c:
	m.G0 = c + 8704
	return h & 1
A:
	bf = 1
	if y&bf == 0 {
		h = bf
		goto c
	}
	bg = 1
	ep = *I(p.Add(a, k[56]))
	eq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ep, i(104), 4))), base.Ui32(bg)))
	h = bg
	goto c
t:
	Fn58989(m, 293589, 512239, 2701)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 1085099, 512239, 2702)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
v:
	P = 0
	Q = *I(p.Add(a, v(u(as))+20))
	if Q == P {
		s = P
		goto f
	}
	if u(Q+50800016) < 50800000 {
		s = P
		goto f
	}
	bv = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if at == bv {
		s = 1
		goto f
	}
	bw = Fn53277(m, at, Q)
	a = m.M
	au = bw ^ 1
	goto w
z:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 1))))
	if bD != 1 {
		goto B
	}
	bE = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(bE))
	bF = base.AtomicLoad32_8u(m, l0, i(116))
	if bF != 1 {
		goto C
	}
	bG = 0
	base.AtomicStore32_8(m, l0, i(116), bG)
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 0
	bK = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = bK + 1
C:
	if g&1 == 0 {
		goto D
	}
	bL = *I(p.Add(a, k[56]))
	bM = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, bL, i(104), 4))), base.Ui32(i(1))))
D:
	er = Fn7923(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		e = g
		goto b
	}
	if er-z < 10000000000 {
		goto g
	}
	es = Fn7923(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		e = g
		goto b
	}
	am = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(56), 8)))))
	et = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	bh = base.I64_div_u_s(es, j(1000000000))
	if v(bh) <= v(am+et) {
		goto g
	}
	eu = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, f, i(56), 8))), base.Ui64(am), base.Ui64(bh)))
	if eu != am {
		goto g
	}
	ev = Fn7923(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		e = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = 11200428
	A = Fn15420(m, c+348)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 488, 8))) = 8589946695
	C = 12103
	aw = 0
	ax = *I(p.Add(a, k[58]))
	if ax == aw {
		goto k
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 52, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if bR == 0 {
		goto k
	}
	bS = Fn11504(m, ay, C)
	a = m.M
	X = bS
l:
	bU = *I(p.Add(a, v(u(f))+16))
	ew = base.I64_div_s(ev-z, j(1000000000))
	*J(p.Add(a, v(u(c))+8)) = ew
	*I(p.Add(a, u(c))) = bU
	bV = Fn9423(m, c+512, 8192, X, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		e = A
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+40)) = 0
	if u(bV+-1) <= 8190 {
		goto E
	}
	aE = 0
	x = aE
	bb = 0
	bc = aE
F:
	d1 = base.B2i32(base.I32_extend8_s(x) < 0)
	if base.I32_extend8_s(x) < 0 {
		goto G
	}
	bd = c + 40
H:
	if base.I32_extend8_s(x) < 0 {
		goto I
	}
	be = x & 255
J:
	d2 = Fn9639(m, A, bd, be)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto K
	}
	eb = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < eb {
		goto L
	}
	ec = *I(p.Add(a, v(u(c))+40))
	ed = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, ec, ed&2147483647)
	a = m.M
L:
	*I(p.Add(a, v(u(c))+344)) = 11150336
	ee = Fn59015(m, c+344)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
g:
	Fn57643(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 8))) = 1000000
	eh = m.G0
	r = eh - 16
	m.G0 = r
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8)))
	if ar < 1 {
		goto m
	}
	bp = base.I64_div_u_s(ar, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = bp
	eP = bp*3294967296 + ar
	*U(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = u(eP)
	ei = m.G1
M:
	ej = Fn9094(m, r, r)
	a = m.M
	if ej != -1 {
		goto m
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(ei+28)), 0, 4)))
	if ek == 27 {
		goto M
	}
m:
	m.G0 = r + 16
	N = 2867
	y = 0
h:
	Fn53366(m, l0, N)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = i(*B(p.Add(a, v(u(l1))+8)))
	if em != 0 {
		goto A
	}
	g = y
	goto y
b:
	d8 = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d9 = Fn15421(m, e)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	{
		m.ExcTag = u(d8)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto a
N:
	dY = *I(p.Add(a, v(u(c))+44))
	dZ = *I(p.Add(a, v(u(c))+40))
	d0 = i(*B(p.Add(a, v(u(c))+51)))
	x = d0
	bb = dY
	bc = dZ
	goto F
B:
	if (au|g)&1 != 0 {
		l = g
		goto n
	}
	Y = *I(p.Add(a, k[56]))
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(16), 4)))))
	eQ = Fn16126(m, base.F64_mul(base.F64_convert_i32_u(aG), d(0.1)))
	a = m.M
	bi = base.I64_trunc_sat_f64_s(eQ)
	bj = 2
	if bj < bi {
		goto O
	}
	bk = bj
P:
	aH = aG - base.I32_wrap_i64(bk)
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(104), 4)))))
	if u(aH) <= u(aI) {
		F = g
		goto Q
	}
	E = aI
R:
	O++
	if O&16383 == 0 {
		base.SpinRelax()
	}
	Z = 1
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, Y, i(104), 4))), base.Ui32(E), base.Ui32(E+Z)))
	if aa == E {
		l = Z
		goto n
	}
	if u(aa) < u(aH) {
		E = aa
		goto R
	}
	F = Z
Q:
	b4 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(b4))
	b5 = base.AtomicLoad32_8u(m, l0, i(116))
	if b5 != 1 {
		goto S
	}
	b6 = 0
	base.AtomicStore32_8(m, l0, i(116), b6)
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = 0
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = ca + 1
S:
	ab = *I(p.Add(a, k[56]))
	ey = Fn7923(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		e = F
		goto b
	}
	if ey-z < 10000000000 {
		goto i
	}
	ez = Fn7923(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		e = F
		goto b
	}
	an = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ab, i(112), 8)))))
	eA = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 120, 8)))
	bl = base.I64_div_u_s(ez, j(1000000000))
	if v(bl) <= v(an+eA) {
		goto i
	}
	eB = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, ab, i(112), 8))), base.Ui64(an), base.Ui64(bl)))
	if eB != an {
		goto i
	}
	cd = 0
	ce = *I(p.Add(a, k[56]))
	cf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ce, i(104), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 4))) = cf
	cg = *I(p.Add(a, k[56]))
	ch = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cg, i(16), 4)))))
	*I(p.Add(a, v(u(c))+40)) = ch
	aJ = Fn53387(m, c+192, 2, 13830, c+512, c+40)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = 11150336
	cj = Fn59015(m, aJ)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		e = F
		goto b
	}
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 8))) = 1000000
	cl = m.G0
	n = cl - 16
	m.G0 = n
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8)))
	if ao < 1 {
		goto o
	}
	bm = base.I64_div_u_s(ao, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bm
	eC = bm*3294967296 + ao
	*U(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = u(eC)
	cm = m.G1
T:
	cn = Fn9094(m, n, n)
	a = m.M
	if cn != -1 {
		goto o
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cm+28)), 0, 4)))
	if co == 27 {
		goto T
	}
o:
	m.G0 = n + 16
	N = 2887
	y = 0
	goto h
k:
	T = aw
	D = -40
U:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[20]))), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[21]))), 0, 4)))
	if C < W {
		goto V
	}
	if C < az+W {
		goto W
	}
V:
	aA = D + 4
	if aA != 0 {
		T = az + T
		D = aA
		goto U
	}
	X = 0
	goto l
W:
	aB = 0
	aC = T + C - W
	if aC < aB {
		aD = aB
		goto X
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aC*24+i(k[59]))), 0, 4)))
	aD = bT
X:
	X = aD
	goto l
E:
	aF = c + 512
	bX = Fn9478(m, aF)
	a = m.M
	bY = Fn7953(m, c+40, aF, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		goto N
	}
	b0 = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < b1 {
		goto Y
	}
	b2 = *I(p.Add(a, v(u(c))+40))
	b3 = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	e = A
	goto b
n:
	cp = 0
	cq = *I(p.Add(a, k[56]))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cq, i(16), 4)))))
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cp, i(18405944), 4)))))
	if u(t) <= u(aK) {
		goto Z
	}
	G = aK
aa:
	O++
	if O&16383 == 0 {
		base.SpinRelax()
	}
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18405944), 4))), base.Ui32(G), base.Ui32(G+1)))
	if ac == G {
		goto ab
	}
	if u(ac) < u(t) {
		G = ac
		goto aa
	}
Z:
	cr = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(cr))
	cs = base.AtomicLoad32_8u(m, l0, i(116))
	if cs != 1 {
		goto ac
	}
	ct = 0
	base.AtomicStore32_8(m, l0, i(116), ct)
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 0
	cx = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = cx + 1
ac:
	ad = *I(p.Add(a, k[56]))
	eD = Fn7923(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		o = t
		goto d
	}
	if eD-z < 10000000000 {
		goto j
	}
	eE = Fn7923(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		o = t
		goto d
	}
	ap = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ad, i(128), 8)))))
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 136, 8)))
	bn = base.I64_div_u_s(eE, j(1000000000))
	if v(bn) <= v(ap+eF) {
		goto j
	}
	eG = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, ad, i(128), 8))), base.Ui64(ap), base.Ui64(bn)))
	if eG != ap {
		goto j
	}
	eH = Fn7923(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		o = t
		goto d
	}
	cB = *I(p.Add(a, k[56]))
	cC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cB, i(16), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 11200428
	H = Fn15420(m, c+44)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 8589948423
	K = 13831
	aL = 0
	aM = *I(p.Add(a, k[58]))
	if aM == aL {
		goto p
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 52, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if cE == 0 {
		goto p
	}
	cF = Fn11504(m, aN, K)
	a = m.M
	ag = cF
q:
	eI = base.I64_div_s(eH-z, j(1000000000))
	*J(p.Add(a, v(u(c))+16)) = eI
	*I(p.Add(a, v(u(c))+24)) = cC
	cH = Fn9423(m, c+512, 8192, ag, c+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		o = H
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 8))) = 0
	if u(cH+-1) <= 8190 {
		goto ad
	}
	aT = 0
	w = aT
	a2 = 0
	a3 = aT
ae:
	dz = base.B2i32(base.I32_extend8_s(w) < 0)
	if base.I32_extend8_s(w) < 0 {
		goto af
	}
	a4 = c + 496
ag:
	if base.I32_extend8_s(w) < 0 {
		goto ah
	}
	a5 = w & 255
ai:
	dA = Fn9639(m, H, a4, a5)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto aj
	}
	dJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 507, 1))))
	if -1 < dJ {
		goto ak
	}
	dK = *I(p.Add(a, v(u(c))+496))
	dL = *I(p.Add(a, v(u(c))+504))
	Fn9018(m, dK, dL&2147483647)
	a = m.M
ak:
	*I(p.Add(a, v(u(c))+40)) = 11150336
	dM = Fn59015(m, c+40)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		e = l
		goto b
	}
j:
	ak = *I(p.Add(a, k[56]))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if a6 == a7 {
		a9 = ak
		goto al
	}
	al = a6
am:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	Fn53388(m, dO)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	a8 = al + 4
	if a8 != a7 {
		al = a8
		goto am
	}
	dQ = *I(p.Add(a, k[56]))
	a9 = dQ
al:
	ba = 2917
	dR = Fn53389(m, a9)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		N = ba
		y = l
		goto h
	}
	Fn57643(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 8))) = 1000000
	dU = m.G0
	q = dU - 16
	m.G0 = q
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8)))
	if aq < 1 {
		goto r
	}
	bo = base.I64_div_u_s(aq, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bo
	eM = bo*3294967296 + aq
	*U(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = u(eM)
	dV = m.G1
an:
	dW = Fn9094(m, q, q)
	a = m.M
	if dW != -1 {
		goto r
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(dV+28)), 0, 4)))
	if dX == 27 {
		goto an
	}
r:
	m.G0 = q + 16
	N = ba
	y = l
	goto h
O:
	bk = bi
	goto P
d:
	dG = i(m.ExcTag)
	eL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dH = Fn15421(m, o)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		e = l
		goto b
	}
	{
		m.ExcTag = u(dG)
		m.ExcVals[0] = v(eL)
		m.ExcPending = 1
	}
	goto a
ao:
	dw = *I(p.Add(a, v(u(c))+500))
	dx = *I(p.Add(a, v(u(c))+496))
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 507, 1))))
	w = dy
	a2 = dw
	a3 = dx
	goto ae
ab:
	cQ = *I(p.Add(a, k[56]))
	cR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cQ, i(16), 4)))))
	if av == cR {
		goto ap
	}
	aV = 0
	aW = 1
	cS = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aV, i(18405944), 4))), base.Ui32(aW)))
	if l&aW == aV {
		goto aq
	}
	cT = *I(p.Add(a, k[56]))
	cU = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, cT, i(104), 4))), base.Ui32(i(1))))
aq:
	cV = 0
	cW = *I(p.Add(a, k[56]))
	cX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cW, i(16), 4)))))
	cY = i(*B(p.Add(a, v(u(l1))+8)))
	if cY == cV {
		av = cX
		goto x
	}
	h = 1
	goto c
p:
	ae = aL
	L = -40
ar:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[20]))), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[21]))), 0, 4)))
	if K < af {
		goto as
	}
	if K < aO+af {
		goto at
	}
as:
	aP = L + 4
	if aP != 0 {
		ae = aO + ae
		L = aP
		goto ar
	}
	ag = 0
	goto q
at:
	aQ = 0
	aR = ae + K - af
	if aR < aQ {
		aS = aQ
		goto au
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aR*24+i(k[59]))), 0, 4)))
	aS = cG
au:
	ag = aS
	goto q
ad:
	aU = c + 512
	cJ = Fn9478(m, aU)
	a = m.M
	cK = Fn7953(m, c+496, aU, cJ)
	a = m.M
	cL = m.ExcPending
	if cL == 0 {
		goto ao
	}
	cM = i(m.ExcTag)
	eJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 507, 1))))
	if -1 < cN {
		goto av
	}
	cO = *I(p.Add(a, v(u(c))+496))
	cP = *I(p.Add(a, v(u(c))+504))
	Fn9018(m, cO, cP&2147483647)
	a = m.M
av:
	{
		m.ExcTag = u(cM)
		m.ExcVals[0] = v(eJ)
		m.ExcPending = 1
	}
	o = H
	goto d
ap:
	cZ = 0
	c0 = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	ah = *I(p.Add(a, v(u(f))+20))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	c2 = *I(p.Add(a, v(u(l1))+24))
	if c2 == cZ {
		goto aw
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	if c3 != 0 {
		goto e
	}
	c4 = i(*B(p.Add(a, v(u(f))+73)))
	if c4 != 4 {
		goto e
	}
	c5 = *I(p.Add(a, v(u(f))+76))
	if l1 != c5 {
		goto e
	}
	c6 = Fn58706(m, ah, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto e
	}
	c8 = 0
	c9 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514984, 1))))
	if c9&1 == c8 {
		goto e
	}
aw:
	da = Fn53380(m, l1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 10 {
		goto e
	}
	ai = 0
	aX = 1
	dc = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ai, i(18405944), 4))), base.Ui32(aX)))
	if l&aX == ai {
		h = ai
		goto c
	}
	dd = 0
	de = *I(p.Add(a, k[56]))
	df = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, de, i(104), 4))), base.Ui32(i(1))))
	h = dd
	goto c
e:
	dg = *I(p.Add(a, v(u(l1))+4))
	dh = i(*B(p.Add(a, v(u(l1))+20)))
	if dh != 0 {
		goto ax
	}
	aY = 51
ay:
	di = Fn57598(m, dg, aY, 100, base.B2i32(u(ah+50800016) < 4294567297)&base.B2i32(ah != c0)&c1, c+512)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+12)) = di
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 1))))
	if dk != 1 {
		goto az
	}
	dl = *I(p.Add(a, u(l1)))
	dm = Fn53362(m, dl)
	a = m.M
	if dm == 0 {
		goto aA
	}
	aZ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4))) = aZ
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4))) = aj
	if aj == aZ {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 72, 4))) = l1
aB:
	*I(p.Add(a, v(u(l0))+56)) = l1
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if dn != 0 {
		goto aC
	}
	*I(p.Add(a, v(u(l0))+60)) = l1
aC:
	do = 64
	dp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	dq = dp + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(dq))
aA:
	dr = 1
	*B(p.Add(a, v(u(l1))+8)) = b(dr)
s:
	dv = i(*B(p.Add(a, v(u(c))+512)))
	h = dv
	goto c
ax:
	aY = 53
	goto ay
az:
	a0 = 0
	a1 = 1
	ds = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, a0, i(18405944), 4))), base.Ui32(a1)))
	if l&a1 == a0 {
		goto s
	}
	dt = *I(p.Add(a, k[56]))
	du = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, dt, i(104), 4))), base.Ui32(i(1))))
	goto s
aj:
	dC = i(m.ExcTag)
	eK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 507, 1))))
	if -1 < dD {
		goto aD
	}
	dE = *I(p.Add(a, v(u(c))+496))
	dF = *I(p.Add(a, v(u(c))+504))
	Fn9018(m, dE, dF&2147483647)
	a = m.M
aD:
	{
		m.ExcTag = u(dC)
		m.ExcVals[0] = v(eK)
		m.ExcPending = 1
	}
	o = H
	goto d
af:
	a4 = a3
	goto ag
ah:
	a5 = a2
	goto ai
K:
	d4 = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < d5 {
		goto aE
	}
	d6 = *I(p.Add(a, v(u(c))+40))
	d7 = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, d6, d7&2147483647)
	a = m.M
aE:
	{
		m.ExcTag = u(d4)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	e = A
	goto b
G:
	bd = bc
	goto H
I:
	be = bb
	goto J
}
func Fn53640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, av, c, aw, z, ax, d, ay, az, w, aA, L, aB, N, g, A i
	var aC, h, O, P, Q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, C, aZ, a0, R, a1 i
	var S, a2, a3, a4, a5, a6, a7, a8, a9, n, ba, bb, bc, bd, be, bf i
	var bg, T, D, bh, bi, V, bj, W, bk, bl, bm, bn, bo, bp, bq, br i
	var x, X, bs, Y, f, s, E, bt, Z, bu, bv, F, bw, aa, bx, by i
	var e, bz, ab, bA, bB, bC, l, bD, bE, bF, bG, bH, bI, bJ, bK, bL i
	var bM, bN, bO, bP, bQ, bR, bS, ac, bT, bU, bV, ad, bW, bX, bY, bZ i
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf i
	var cg, ch, ci, ae, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu i
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK i
	var cL, o, cM, cN, cO, cP, cQ, cR, cS, cT, r, cU, cV, cW, cX, af i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, ag, da, ah, db i
	var dc i
	var dd, de, df, dg, ai, G, aj, t, q, y, ak, al, am, an, ao, ap j
	var aq, H, dh, di, ar, as, dj, dk, K, at, dl, dm j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aP, aX, a8, bf, bp, bM, bW, bZ, b3, b4, cc, cm, cp, ct, cu, cA
	_, _ = cR, c3
	au = 0
	av = m.G0
	c = av - 128
	m.G0 = c
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if aw == au {
		goto i
	}
	if l1 == 0 {
		goto t
	}
	z = 0
u:
	ax = *I(p.Add(a, k[60]))
	d = ax + z*9120
	if l1 != 1 {
		goto f
	}
	Fn53413(m, c+104, l0, c+95)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	if az != 1 {
		goto f
	}
	w = Fn9055(m, 4096)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 268
	*I(p.Add(a, v(u(c))+96)) = 504031
	dd = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+64)) = dd
	L = d + 32
	Fn52839(m, L, c+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9012, 4)))
	if N == 0 {
		goto j
	}
	g = N
	A = 0
k:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 21, 1))))
	h = A
	O = aC
v:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	Q = O & 255
	if Q == 5 {
		goto w
	}
	switch Q {
	case 0:
		goto x
	case 1, 2:
		n = h
		goto b
	default:
	}
	Fn58989(m, 1434845, 504031, 275)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 0, 504031, 1001)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = c + 128
	return
f:
	if l2 != 0 {
		goto y
	}
	x = 0
z:
	switch l1 + -1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
c:
	ah = z + 1
	db = *I(p.Add(a, k[61]))
	if u(ah) < u(db) {
		z = ah
		goto u
	}
	goto i
a:
	return
e:
	Fn9058(m, w)
	a = m.M
	goto f
j:
	bk = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(bk))
	bl = base.AtomicLoad32_8u(m, d, i(60))
	if bl != 1 {
		goto e
	}
	bm = 0
	base.AtomicStore32_8(m, d, i(60), bm)
	bn = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 0
	bq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = bq + 1
	goto e
D:
	W = *I(p.Add(a, v(u(d))+v(k[62])))
	if W != 0 {
		g = W
		A = 0
		goto k
	}
	goto j
E:
	Fn58989(m, 908796, 504031, 308)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if P != 0 {
		g = P
		A = n
		goto k
	}
	ba = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(ba))
	bb = base.AtomicLoad32_8u(m, d, i(60))
	if bb != 1 {
		goto F
	}
	bc = 0
	base.AtomicStore32_8(m, d, i(60), bc)
	bd = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = bg + 1
F:
	if n == 0 {
		goto e
	}
	T = n
	D = w
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = l0
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = bh
	Fn53841(m, c+112, c+104)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	V = T + -1
	if V != 0 {
		T = V
		D = D + 4
		goto G
	}
	goto e
H:
	n = h + 1
	goto b
I:
	a3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(240), 4))), u(a3))
	a4 = base.AtomicLoad32_8u(m, g, i(256))
	if a4 != 1 {
		n = h
		goto b
	}
	a5 = 0
	base.AtomicStore32_8(m, g, i(256), a5)
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	Fn57688(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = a9 + 1
	n = h
	goto b
w:
	aF = *I(p.Add(a, u(g)))
	if aF != l0 {
		n = h
		goto b
	}
	aG = base.AtomicLoad32_8u(m, g, i(20))
	if aG != 0 {
		n = h
		goto b
	}
	*I(p.Add(a, v(u(c))+88)) = 289
	*I(p.Add(a, v(u(c))+84)) = 504031
	de = *J(p.Add(a, v(u(c))+84))
	*J(p.Add(a, v(u(c))+56)) = de
	Fn53641(m, g+240, c+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(16), 4)))))
	if aI != 0 {
		goto J
	}
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4)))))
	aK = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(240), 4))), u(aK))
	aL = base.AtomicLoad32_8u(m, g, i(256))
	if aL != 1 {
		goto K
	}
	aM = 0
	base.AtomicStore32_8(m, g, i(256), aM)
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	Fn57688(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = aQ + 1
K:
	if aJ == 0 {
		n = h
		goto b
	}
	aR = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+h<<2)), 0, 4))) = aR
	if 1024 <= u(h) {
		goto E
	}
	if h != 1023 {
		goto H
	}
	aS = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(aS))
	aT = base.AtomicLoad32_8u(m, d, i(60))
	if aT != 1 {
		goto L
	}
	aU = 0
	base.AtomicStore32_8(m, d, i(60), aU)
	aV = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = aY + 1
L:
	C = 0
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = l0
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(w+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = aZ
	Fn53841(m, c+112, c+104)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	R = C + 4
	if R != 4096 {
		C = R
		goto M
	}
	*I(p.Add(a, v(u(c))+80)) = 323
	*I(p.Add(a, v(u(c))+76)) = 504031
	df = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, v(u(c))+48)) = df
	Fn52839(m, L, c+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	S = 5
	a2 = i(*B(p.Add(a, v(u(g))+21)))
	if a2 != S {
		goto D
	}
	h = 0
	O = S
	goto v
x:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto I
y:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 496, 4)))
	x = br
	goto z
B:
	ag = 0
	Fn53644(m, d, l0, x, ag, ag)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
C:
	Fn53644(m, d, l0, x, 1, l2)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	c6 = *I(p.Add(a, k[63]))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 64, 4)))
	Fn57679(m, c7, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn53490(m, l0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto c
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 814
	*I(p.Add(a, v(u(c))+104)) = 504031
	dg = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+40)) = dg
	X = d + 32
	Fn52839(m, X, c+40)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9012, 4)))
	if Y == 0 {
		goto l
	}
	f = Y
	s = 1
m:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 21, 1))))
	if u(E+-1) < 2 {
		goto n
	}
	if E == 5 {
		goto n
	}
	if E == 0 {
		goto N
	}
	Fn58989(m, 1434845, 504031, 824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cY = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(cY))
	cZ = base.AtomicLoad32_8u(m, d, i(60))
	if cZ != 1 {
		goto c
	}
	c0 = 0
	base.AtomicStore32_8(m, d, i(60), c0)
	c1 = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	c4 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = c4 + 1
	goto c
o:
	*I(p.Add(a, v(u(c))+108)) = 814
	*I(p.Add(a, v(u(c))+104)) = 504031
	dm = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = dm
	Fn52839(m, X, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(d))+v(k[62])))
	if af != 0 {
		f = af
		s = 1
		goto m
	}
	goto l
d:
	if Z != 0 {
		f = Z
		s = o
		goto m
	}
	cM = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(cM))
	cN = base.AtomicLoad32_8u(m, d, i(60))
	if cN != 1 {
		goto O
	}
	cO = 0
	base.AtomicStore32_8(m, d, i(60), cO)
	cP = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = 0
	cS = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = cS + 1
O:
	if o&1 != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 20000000
	cT = m.G0
	r = cT - 16
	m.G0 = r
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	if K < 1 {
		goto p
	}
	at = base.I64_div_u_s(K, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = at
	dl = at*3294967296 + K
	*U(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = u(dl)
	cU = m.G1
P:
	cV = Fn9094(m, r, r)
	a = m.M
	if cV != -1 {
		goto p
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cU+28)), 0, 4)))
	if cW == 27 {
		goto P
	}
p:
	m.G0 = r + 16
	goto o
g:
	o = 0
	goto d
N:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	bu = *I(p.Add(a, u(f)))
	if bu != l0 {
		o = s
		goto d
	}
	bv = base.AtomicLoad32_8u(m, f, i(20))
	if bv != 0 {
		goto g
	}
	ai = *J(p.Add(a, u(f)))
	F = *I(p.Add(a, v(u(d))+252))
	Fn52871(m, c+112, F+16, c+84)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aa = c + 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	aj = 0
	t = 4294967295
	q = 32
	y = ai&t*1048577 + j(v(ai)>>(uint(q)%64)) ^ 1653893711
	ak = j(v(y) >> (uint(q) % 64))
	al = j(v(G) >> (uint(q) % 64))
	am = y & t
	an = G & t
	ao = am * an
	ap = j(v(ao)>>(uint(q)%64)) + am*al
	aq = ap&t + ak*an
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8))) = aj*G + aj*y + ak*al + j(v(ap)>>(uint(q)%64)) + j(v(aq)>>(uint(q)%64))
	*J(p.Add(a, u(aa))) = aq<<(uint(q)%64) | ao&t
	H = *J(p.Add(a, v(u(c))+112))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	by = *I(p.Add(a, v(u(F))+44))
	*I(p.Add(a, v(u(c))+116)) = 847
	*I(p.Add(a, v(u(c))+112)) = 504031
	dh = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+32)) = dh
	di = *J(p.Add(a, v(u(c))+24))
	ar = y - H*di
	if v(ar) < v(H) {
		goto Q
	}
	as = H
R:
	e = bx + (by+-1)&base.I32_wrap_i64(ar-as)*72
	Fn58611(m, e, 0, c+32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ab = i(*B(p.Add(a, v(u(f))+21)))
	if u(ab+-1) < 2 {
		goto S
	}
	if ab != 0 {
		goto T
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	as = 0
	goto R
q:
	*I(p.Add(a, v(u(c))+100)) = 851
	*I(p.Add(a, v(u(c))+96)) = 504031
	dj = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+8)) = dj
	Fn53641(m, l, c+8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, u(f)))
	if bE != l0 {
		goto r
	}
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(16), 4)))))
	if bF != 0 {
		goto r
	}
	bG = base.AtomicLoad32_8u(m, f, i(20))
	if bG == 0 {
		goto U
	}
r:
	bH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(bH))
	bI = base.AtomicLoad32_8u(m, l, i(16))
	if bI != 1 {
		goto V
	}
	bJ = 0
	base.AtomicStore32_8(m, l, i(16), bJ)
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = 0
	bN = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = bN + 1
V:
	bO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if bO != 0 {
		goto W
	}
	bP = 0
	base.AtomicStore32_8(m, e, i(5), bP)
W:
	bQ = 0
	bR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if bR == bQ {
		goto X
	}
	bS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if bS != -268435456 {
		goto Y
	}
X:
	ac = 536870912
	bT = 0
	bU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(ac)))
	if bU+ac <= bT {
		goto Z
	}
	bV = base.AtomicLoad32_8u(m, e, i(4))
	if bV != 1 {
		o = 0
		goto d
	}
	ad = 0
	bW = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, e, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(ad)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	Fn57688(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 0
	b0 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = b0 + 1
	o = ad
	goto d
T:
	l = f + 240
	goto q
S:
	bB = *I(p.Add(a, k[60]))
	bC = i(*B(p.Add(a, v(u(f))+23)))
	l = bB + bC*9120 + 192
	goto q
Z:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b5 = i(*B(p.Add(a, v(u(f))+21)))
	if b5 != 5 {
		goto s
	}
	b6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4)))))
	if b6 == 0 {
		goto s
	}
	b7 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(b7))
	b8 = base.AtomicLoad32_8u(m, d, i(60))
	if b8 != 1 {
		goto aa
	}
	b9 = 0
	base.AtomicStore32_8(m, d, i(60), b9)
	ca = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = 0
	cd = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = cd + 1
aa:
	ce = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if ce != 0 {
		goto ab
	}
	cf = 0
	base.AtomicStore32_8(m, e, i(5), cf)
ab:
	cg = 0
	ch = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if ch == cg {
		goto ac
	}
	ci = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if ci != -268435456 {
		goto ad
	}
ac:
	ae = 536870912
	cj = 0
	ck = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(ae)))
	if ck+ae <= cj {
		goto ae
	}
	cl = base.AtomicLoad32_8u(m, e, i(4))
	if cl != 1 {
		goto h
	}
	cm = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, e, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	Fn57688(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 0
	cq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = cq + 1
h:
	cv = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(cv))
	cw = base.AtomicLoad32_8u(m, l, i(16))
	if cw != 1 {
		goto af
	}
	cx = 0
	base.AtomicStore32_8(m, l, i(16), cx)
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = 0
	cB = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = cB + 1
af:
	Fn53841(m, f, f+8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto o
Y:
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if b1 == -536870912 {
		goto ag
	}
	b2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if b2 != -805306368 {
		goto ah
	}
ag:
	b3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(536870912))))
	goto g
ah:
	b4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(1))))
	goto g
ae:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dk = *J(p.Add(a, v(u(f))+48))
	if dk == 0 {
		goto ai
	}
	Fn54926(m, f)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
ai:
	cE = Fn53642(m, f, 1, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		o = s
		goto d
	}
	cG = 6
	*B(p.Add(a, v(u(f))+21)) = b(cG)
	Fn53643(m, f)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto aj
	}
	o = s
	goto d
ad:
	cr = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if cr == -536870912 {
		goto ak
	}
	cs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if cs != -805306368 {
		goto al
	}
ak:
	ct = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(536870912))))
	goto h
al:
	cu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(1))))
	goto h
aj:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bQ, c, bR, ak, d, bS, bT, al, am, K, o, an, ao, L, bU, ap i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, N, b6, aq, b7, b8 i
	var b9, ca, cb, cc, cd, ce, cf, cg, aQ, ch, k, aR, aS, ar, q, as i
	var w, aT, aU, aV, aW, O, P, aX, aY, ci, cj, at, aZ, a0, au, r i
	var av, x, a1, a2, a3, a4, Q, R, a5, a6, ck, cl, cm, cn, aw, a7 i
	var S, co, ax, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, f i
	var ay, cB, cC, a8, cD, l, az, cE, cF, T, cG, aA, cH, cI, cJ, cK i
	var cL, cM, cN, cO, cP, cQ, a9, cR, U, ba, bb, bc, cS, V, cT, aB i
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, W, y, aC, X, z i
	var aD, aE, c5, c6, c7, c8, c9, A, bd, be, aF, s, aG, C, bf, bg i
	var bh, bi, Y, Z, bj, bk, da, db, bl, bm, bn, aH, t, aI, D, bo i
	var bp, bq, br, aa, ab, bs, bt, dc, dd, de, df, dg, aJ, bu, dh, ac i
	var ad, bv, di, dj, dk, bw, bx, dl, aK, dm, by, bz, bA, ae, dn, do i
	var af, aL, bB, dp, bC, bD, bE, dq, bF, dr, ds, dt, du, dv, dw, dx i
	var bG, aM, dy, dz, dA, dB, bH, bI, dC, dD, dE, dF, dG, g, bJ, bK i
	var dH, dI, bL, dJ, aN, n, dK, dL, dM, dN, bM, bN, dO, ag, aO, bO i
	var dP, dQ, E, F, bP, dR, dS, dT, dU, ah, dV, ai, dW, G, dX, dY i
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, aj i
	var ee, aP, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es i
	var et, eu, e i
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bV, bY, b0, b3, b7, ca, cc, cf, cp, cs, cu, cx, cz, cH, cK, cM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cP, cU, cX, cZ, c2, dt, dA, dR, dT, dX, d0, d2, d5, d7, ea, ec
	_, _, _, _, _, _, _ = ef, ei, ek, en, ep, er, et
	bQ = m.G0
	c = bQ - 256
	m.G0 = c
	bR = Fn9478(m, l1)
	a = m.M
	ak = bR + 1
	d = Fn9055(m, ak)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if ak == 0 {
		goto B
	}
	base.MemoryCopy(m, d, l1, ak)
B:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if bT == 0 {
		goto u
	}
	al = -1
	am = d
C:
	K = 0
D:
	o = am + K
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if an == 58 {
		goto E
	}
	if an != 0 {
		goto g
	}
E:
	if K == 0 {
		goto h
	}
	if an != 58 {
		goto h
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+1)), 0, 1))))
	if ao == 47 {
		goto g
	}
	if ao == 92 {
		goto g
	}
	if ao != 58 {
		goto h
	}
g:
	K = K + 1
	goto D
a:
	return 0
b:
	Fn9058(m, d)
	a = m.M
	m.G0 = c + 256
	return e
F:
	et = Fn59015(m, L)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	e = 0
	goto b
G:
	er = Fn59015(m, N)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	e = 0
	goto b
v:
	aj = Fn52838(m, c+8, 1, 12258)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 11150416
	aP = aj + 4
	ef = Fn9639(m, aP, 1498766, 34)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto i
	}
	eh = Fn9478(m, l1)
	a = m.M
	ei = Fn9639(m, aP, l1, eh)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto i
	}
	ek = Fn9639(m, aP, 1332831, 38)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto i
	}
	ep = Fn59015(m, aj)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	e = 0
	goto b
e:
	dV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(dV)
	ai = Fn52838(m, c+8, 1, 12261)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = 11150416
	G = ai + 4
	dX = Fn9639(m, G, 1498774, 26)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto c
	}
	dZ = Fn9478(m, l1)
	a = m.M
	d0 = Fn9639(m, G, l1, dZ)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto c
	}
	d2 = Fn9639(m, G, 1496015, 37)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto c
	}
	d4 = Fn9478(m, d)
	a = m.M
	d5 = Fn9639(m, G, d, d4)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto c
	}
	d7 = Fn9639(m, G, 1498852, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto c
	}
	ec = Fn59015(m, ai)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	e = 0
	goto b
w:
	ah = l
	goto e
H:
	dT = Fn59015(m, T)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	e = 0
	goto b
I:
	dR = Fn59015(m, V)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	e = 0
	goto b
J:
	*I(p.Add(a, v(u(c))+232)) = d
	c4 = i(*B(p.Add(a, u(d))))
	if c4 != 0 {
		goto K
	}
	e = 1
	goto b
u:
	V = Fn52838(m, c+8, 1, 12262)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = 11150416
	aB = V + 4
	cU = Fn9639(m, aB, 1498774, 26)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto j
	}
	cW = Fn9478(m, l1)
	a = m.M
	cX = Fn9639(m, aB, l1, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto j
	}
	cZ = Fn9639(m, aB, 266391, 48)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto j
	}
	goto I
L:
	if al != 0 {
		goto J
	}
	goto u
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = o
	if o != am {
		goto N
	}
	L = Fn52838(m, c+8, 1, 12256)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 11150416
	ap = L + 4
	bV = Fn9639(m, ap, 1496272, 25)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto k
	}
	bX = Fn9478(m, l1)
	a = m.M
	bY = Fn9639(m, ap, l1, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto k
	}
	b0 = Fn9639(m, ap, 1278676, 25)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto k
	}
	goto F
h:
	goto M
N:
	b5 = i(*B(p.Add(a, u(o))))
	if b5 != 0 {
		goto O
	}
	N = Fn52838(m, c+8, 1, 12257)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 11150416
	aq = N + 4
	b7 = Fn9639(m, aq, 1496272, 25)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto l
	}
	b9 = Fn9478(m, l1)
	a = m.M
	ca = Fn9639(m, aq, l1, b9)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto l
	}
	cc = Fn9639(m, aq, 1258441, 25)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto l
	}
	goto G
k:
	b2 = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = Fn59015(m, L)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto a
O:
	*I(p.Add(a, v(u(c))+232)) = o + 1
	aQ = Fn54834(m, c+232)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aQ == 0 {
		goto v
	}
	k = *I(p.Add(a, v(u(c))+232))
	aR = 446654
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if aS != 0 {
		goto P
	}
	aX = aR
	aY = 0
Q:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	if aY-ci == 0 {
		goto R
	}
	cj = i(*B(p.Add(a, u(k))))
	f = k
	ay = cj
S:
	if ay&255 == 110 {
		goto T
	}
	l = f
	az = ay
U:
	if az&255 == 114 {
		goto V
	}
	U = l
	ba = az
W:
	bb = ba & 255
	if bb == 59 {
		goto X
	}
	if bb == 0 {
		goto x
	}
	ah = U
	goto e
l:
	ce = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cf = Fn59015(m, N)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto a
R:
	at = k + 11
	*I(p.Add(a, v(u(c))+232)) = at
	aZ = 1026738
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if a0 != 0 {
		goto Y
	}
	a5 = aZ
	a6 = 0
Z:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	if a6-ck != 0 {
		aw = at
		goto aa
	}
	*I(p.Add(a, v(u(c))+232)) = k + 16
	cl = Fn54834(m, c+232)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if u(cl) < u(aQ) {
		goto v
	}
	cn = *I(p.Add(a, v(u(c))+232))
	aw = cn
aa:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if a7 != 59 {
		f = aw
		ay = a7
		goto S
	}
	S = Fn52838(m, c+8, 1, 12259)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 11150416
	ax = S + 4
	cp = Fn9639(m, ax, 1498766, 34)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto m
	}
	cr = Fn9478(m, l1)
	a = m.M
	cs = Fn9639(m, ax, l1, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto m
	}
	cu = Fn9639(m, ax, 1405724, 50)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto m
	}
	cz = Fn59015(m, S)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	e = 0
	goto b
P:
	ar = k + 1
	q = aR
	as = 10
	w = aS
ab:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if w&255 != aT {
		O = q
		P = w
		goto n
	}
	if aT == 0 {
		O = q
		P = w
		goto n
	}
	if as == 0 {
		O = q
		P = w
		goto n
	}
	aU = 1
	aV = q + aU
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if aW != 0 {
		ar = ar + aU
		q = aV
		as = as + -1
		w = aW
		goto ab
	}
	O = aV
	P = 0
n:
	aX = O
	aY = P & 255
	goto Q
Y:
	au = k + 12
	r = aZ
	av = 4
	x = a0
ac:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if x&255 != a1 {
		Q = r
		R = x
		goto o
	}
	if a1 == 0 {
		Q = r
		R = x
		goto o
	}
	if av == 0 {
		Q = r
		R = x
		goto o
	}
	a2 = 1
	a3 = r + a2
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if a4 != 0 {
		au = au + a2
		r = a3
		av = av + -1
		x = a4
		goto ac
	}
	Q = a3
	R = 0
o:
	a5 = Q
	a6 = R & 255
	goto Z
m:
	cw = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cx = Fn59015(m, S)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	goto a
T:
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if cB != 101 {
		ah = f
		goto e
	}
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	if cC != 119 {
		ah = f
		goto e
	}
	a8 = f + 3
	*I(p.Add(a, v(u(c))+232)) = a8
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	l = a8
	az = cD
	goto U
V:
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if cE != 97 {
		goto w
	}
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	if cF != 119 {
		goto w
	}
	if l2 != 0 {
		goto ad
	}
	T = Fn52838(m, c+8, 1, 12260)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 11150416
	aA = T + 4
	cH = Fn9639(m, aA, 1498766, 34)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto p
	}
	cJ = Fn9478(m, l1)
	a = m.M
	cK = Fn9639(m, aA, l1, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto p
	}
	cM = Fn9639(m, aA, 161778, 40)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto p
	}
	goto H
ad:
	a9 = l + 3
	*I(p.Add(a, v(u(c))+232)) = a9
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	U = a9
	ba = cR
	goto W
p:
	cO = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = Fn59015(m, T)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(ey)
		m.ExcPending = 1
	}
	goto a
x:
	goto L
X:
	bc = U + 1
	*I(p.Add(a, v(u(c))+232)) = bc
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 1, 1))))
	if cS != 0 {
		al = al + -1
		am = bc
		goto C
	}
	goto x
j:
	c1 = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c2 = Fn59015(m, V)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c1)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto a
K:
	W = l0 + 4
	y = d
	aC = 0
ae:
	X = 0
af:
	z = y + X
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aD == 58 {
		goto ag
	}
	if aD != 0 {
		goto q
	}
ag:
	if X == 0 {
		goto r
	}
	if aD != 58 {
		goto r
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+1)), 0, 1))))
	if aE == 47 {
		goto q
	}
	if aE == 92 {
		goto q
	}
	if aE != 58 {
		goto r
	}
q:
	X = X + 1
	goto af
ah:
	*I(p.Add(a, v(u(c))+232)) = z
	c5 = i(*B(p.Add(a, u(z))))
	if c5 != 58 {
		goto ai
	}
	c6 = 0
	*B(p.Add(a, u(z))) = b(c6)
	c7 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = c7 + 1
ai:
	c8 = Fn54834(m, c+232)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(c))+232))
	bd = 446654
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if be != 0 {
		goto aj
	}
	bj = bd
	bk = 0
ak:
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	if bk-da != 0 {
		goto y
	}
	db = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 41, 1))) = b(db)
	bl = A + 11
	*I(p.Add(a, v(u(c))+232)) = bl
	bm = 1026738
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	if bn != 0 {
		goto al
	}
	bs = bm
	bt = 0
am:
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	if bt-dc != 0 {
		goto y
	}
	*I(p.Add(a, v(u(c))+232)) = A + 16
	dd = Fn54834(m, c+232)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = dd
y:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	dg = Fn9478(m, y)
	a = m.M
	aJ = dg + 1
	bu = Fn9055(m, aJ)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if aJ == 0 {
		goto an
	}
	base.MemoryCopy(m, bu, y, aJ)
an:
	ac = 0
	*B(p.Add(a, v(u(c))+60)) = b(ac)
	*I(p.Add(a, v(u(c))+56)) = ac
	*H(p.Add(a, v(u(c))+52)) = h(ac)
	*I(p.Add(a, v(u(c))+48)) = df
	*J(p.Add(a, v(u(c))+32)) = -4294967296
	*I(p.Add(a, v(u(c))+28)) = aC
	*I(p.Add(a, v(u(c))+24)) = c8
	*I(p.Add(a, v(u(c))+20)) = 51
	*I(p.Add(a, v(u(c))+12)) = ac
	*I(p.Add(a, v(u(c))+8)) = bu
	base.MemoryFill(m, c+64, i(0), i(160))
	*I(p.Add(a, v(u(c))+16)) = -1
	*J(p.Add(a, v(u(c))+224)) = 2
	ad = *I(p.Add(a, v(u(l0))+8))
	bv = *I(p.Add(a, v(u(l0))+12))
	if u(bv) <= u(ad) {
		goto ao
	}
	di = Fn54836(m, ad, c+8)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto ap
	}
	bH = di + 224
	*I(p.Add(a, v(u(l0))+8)) = bH
	bI = bH
aq:
	*I(p.Add(a, v(u(l0))+8)) = bI
	Fn54857(m, c+8)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto ar
	}
	dE = *I(p.Add(a, v(u(l0))+8))
	dF = *I(p.Add(a, v(u(l0))+24))
	Fn54862(m, dE+-224, dF, y, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+232))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bJ == 110 {
		goto as
	}
	aN = bJ
	n = g
at:
	if aN&255 == 114 {
		goto au
	}
	ag = n
	aO = aN
av:
	if aO&255 == 59 {
		goto aw
	}
	E = ag
	F = aO
f:
	bP = 1
	if F&255 != 0 {
		y = E
		aC = aC + bP
		goto ae
	}
	e = bP
	goto b
r:
	goto ah
aj:
	aF = A + 1
	s = bd
	aG = 10
	C = be
ax:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if C&255 != bf {
		Y = s
		Z = C
		goto s
	}
	if bf == 0 {
		Y = s
		Z = C
		goto s
	}
	if aG == 0 {
		Y = s
		Z = C
		goto s
	}
	bg = 1
	bh = s + bg
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if bi != 0 {
		aF = aF + bg
		s = bh
		aG = aG + -1
		C = bi
		goto ax
	}
	Y = bh
	Z = 0
s:
	bj = Y
	bk = Z & 255
	goto ak
al:
	aH = A + 12
	t = bm
	aI = 4
	D = bn
ay:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if D&255 != bo {
		aa = t
		ab = D
		goto t
	}
	if bo == 0 {
		aa = t
		ab = D
		goto t
	}
	if aI == 0 {
		aa = t
		ab = D
		goto t
	}
	bp = 1
	bq = t + bp
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if br != 0 {
		aH = aH + bp
		t = bq
		aI = aI + -1
		D = br
		goto ay
	}
	aa = bq
	ab = 0
t:
	bs = aa
	bt = ab & 255
	goto am
az:
	bG = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(l0))+8)) = bG
	aM = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = bF
	dy = *I(p.Add(a, v(u(l0))+12))
	dz = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(l0))+12)) = dz
	*I(p.Add(a, v(u(c))+240)) = aM
	*I(p.Add(a, v(u(c))+244)) = aM
	*I(p.Add(a, v(u(c))+248)) = dy
	*I(p.Add(a, v(u(c))+236)) = aM
	dA = Fn54840(m, c+236)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bI = bG
	goto aq
d:
	dv = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn54857(m, c+8)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto aA
	}
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(eC)
		m.ExcPending = 1
	}
	goto a
ao:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bx = ad - bw
	dl = base.I32_div_s(bx, i(224))
	aK = dl + 1
	if u(aK) < 19173962 {
		goto aB
	}
	Fn54837(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dk = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = ad
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto d
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = W
	by = base.I32_div_s(bv-bw, i(224))
	bz = by << 1
	if u(aK) < u(bz) {
		goto aC
	}
	bA = aK
aD:
	if u(by) < 9586980 {
		goto aE
	}
	ae = 19173961
aF:
	if ae != 0 {
		goto aG
	}
	af = 0
aH:
	*I(p.Add(a, v(u(c))+236)) = af
	aL = af + bx
	*I(p.Add(a, v(u(c))+244)) = aL
	*I(p.Add(a, v(u(c))+248)) = af + ae*224
	*I(p.Add(a, v(u(c))+240)) = aL
	bB = Fn54836(m, aL, c+8)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto z
	}
	bC = 224
	*I(p.Add(a, v(u(c))+244)) = bB + bC
	bD = *I(p.Add(a, v(u(l0))+4))
	bE = *I(p.Add(a, v(u(l0))+8))
	dq = base.I32_div_s(bE-bD, i(-224))
	bF = bB + dq*bC
	Fn54839(m, W, bD, bE, bF)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto z
	}
	goto az
aG:
	dn = Fn54838(m, W, ae, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto d
	}
	af = dn
	goto aH
aC:
	bA = bz
	goto aD
aE:
	ae = bA
	goto aF
z:
	ds = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dt = Fn54840(m, c+236)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto d
	}
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto d
aA:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	bK = 114
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if dH != 101 {
		E = g
		F = bK
		goto f
	}
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if dI != 119 {
		E = g
		F = bK
		goto f
	}
	bL = g + 3
	*I(p.Add(a, v(u(c))+232)) = bL
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	aN = dJ
	n = bL
	goto at
A:
	E = n
	F = 114
	goto f
aI:
	Fn58989(m, 42227, 516667, 290)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	if dK != 97 {
		goto A
	}
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if dL != 119 {
		goto A
	}
	if l2 == 0 {
		goto aI
	}
	dM = *I(p.Add(a, v(u(l0))+8))
	dN = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if dN != 0 {
		goto aJ
	}
	bM = 2
aK:
	*I(p.Add(a, base.MemoryEA(m, v(u(dM+-200)), 0, 4))) = bM
	bN = n + 3
	*I(p.Add(a, v(u(c))+232)) = bN
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	ag = bN
	aO = dO
	goto av
aJ:
	bM = 1
	goto aK
aw:
	bO = ag + 1
	*I(p.Add(a, v(u(c))+232)) = bO
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 1, 1))))
	E = bO
	F = dP
	goto f
c:
	d9 = i(m.ExcTag)
	eD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ea = Fn59015(m, ai)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	{
		m.ExcTag = u(d9)
		m.ExcVals[0] = v(eD)
		m.ExcPending = 1
	}
	goto a
i:
	em = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	en = Fn59015(m, aj)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	{
		m.ExcTag = u(em)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto a
}
func Fn55623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ao, bx, T, ap, aq, ar, W, as, f, by, bz, at, z, au, bA, X j
	var o, av, aw, ax, ay, az, aA, aB, F, bB, Y, aC, aD, aE, Z, aa j
	var q, aF, aG, aH, aI, aJ, aK, aL, ab, bC, bD, bE, aM, ac, aN, bF j
	var ad, bG, aO, bH, bI, bJ, bK, bL, bM, bN, bO, bP, aP j
	var bQ, c, s, bR, bS, aQ, aR, bT, aS, aT, ae, aU, bU, w, G, bV i
	var af, aV, bW, aW, aX, bX, aY, t, K, bY, aZ, a0, bZ, x, e, L i
	var a1, g, N, b0, b1, A, b2, O, a2, P, b3, b4, b5, d, b6, b7 i
	var b8, b9, ca, cb, cc, a3, l, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm, ag, cn, a4, a5, a6, C, a7, co, cp, a8, a9, ba, cq, cr, cs i
	var ct, cu, ah, bb, bc, bd, cv, cw, cx, be, y, bf, cy, cz, cA, cB i
	var cC, cD, bg, bh, bi, cE, D, ai, cF, Q, R, cG, cH, cI, cJ, cK i
	var cL, cM, cN, cO, bj, cP, bk, cQ, cR, cS, cT, cU, cV, cW, bl, cX i
	var aj, cY, bm, ak, r, cZ, bn, c0, al, bo, bp, c1, am, c2, bq, c3 i
	var c4, c5, c6, c7, c8, br, E, an, bs, c9, bt, da, db, bu, bv, dc i
	var dd, bw, de, df, dg, dh, di, dj, dk, S, n i
	_, _, _, _, _, _, _, _ = b0, b3, b6, b9, ck, cs, dh, dj
	ao = 0
	bQ = m.G0
	c = bQ - 1328
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8))) = ao
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch bR + -3 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 4)))
	bm = cY
	ac = ao
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	aN = base.I64_extend_i32_u(l1-bm) << (uint(base.I64_extend_i32_u(ak)) % 64)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 68, 4)))
	if l1 != cZ {
		goto q
	}
	if 13 <= u(r) {
		goto r
	}
	bn = i(1) << (uint(r) % 32)
	bF = *J(p.Add(a, v(u(s))+24))
	c0 = 0
	ad = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870640, 4))))
	bG = base.I64_div_u_s((bF+(ac^-1)+ad)&(0-ad), ad)
	al = i(u((i(j(bn)+j(base.I32_wrap_i64(bG-aN)))+-1)&(c0-bn)) >> (uint(r) % 32))
s:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if bo == al {
		goto d
	}
	if 13 <= u(r) {
		goto t
	}
	bp = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = bp << (uint(r) % 32)
	c1 = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = c1 + bp
	am = 0
	c2 = *I(p.Add(a, u(l6)))
	bq = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*I(p.Add(a, u(l6))) = c2 * bq
	aO = (base.I64_extend_i32_u(bo)<<(uint(base.I64_extend_i32_u(r))%64)+aN)*base.I64_extend_i32_u(bq) + ac
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aO
	c3 = *I(p.Add(a, v(u(s))+68))
	if l1 != c3 {
		n = am
		goto b
	}
	c4 = *I(p.Add(a, u(l2)))
	if c4 != al {
		n = am
		goto b
	}
	bH = *J(p.Add(a, v(u(s))+24))
	bI = bH - aO
	*U(p.Add(a, u(l6))) = u(bI)
	n = am
b:
	m.G0 = c + 1328
	return n
u:
	dj = Fn53157(m, c+80)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	if ae != 0 {
		n = D
		goto b
	}
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	S = *I(p.Add(a, u(l5)))
	bL = j(*B(p.Add(a, base.MemoryEA(m, v(u(S+47)), 0, 1))))
	bM = j(*B(p.Add(a, base.MemoryEA(m, v(u(S+46)), 0, 1))))
	bN = j(*B(p.Add(a, base.MemoryEA(m, v(u(S+48)), 0, 1))))
	bO = j(*B(p.Add(a, base.MemoryEA(m, v(u(S+49)), 0, 1))))
	bP = j(*U(p.Add(a, v(u(c))+32)))
	aP = (bL<<16 | bM<<24 | bN<<8 | bO) * (bP & 131071)
	if v(aP) <= v(bK) {
		n = D
		goto b
	}
	*J(p.Add(a, u(l7))) = aP
	n = D
	goto b
a:
	dg = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dh = Fn53157(m, c+80)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto c
	}
	{
		m.ExcTag = u(dg)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
c:
	return 0
i:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if bs == 0 {
		goto h
	}
	c9 = i(*B(p.Add(a, v(u(e))+41)))
	bt = 0
	da = *I(p.Add(a, v(u(c))+28))
	if ai|(base.B2i32(c9&32 == bt)|base.B2i32(da == bt)) != 0 {
		goto h
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 4)))
	*I(p.Add(a, v(u(c))+60)) = e + 124
	*I(p.Add(a, v(u(c))+56)) = db
	*I(p.Add(a, v(u(c))+52)) = e + 88
	*I(p.Add(a, v(u(c))+48)) = bs
	*I(p.Add(a, v(u(c))+44)) = an
	bu = *I(p.Add(a, u(l6)))
	if bu == 0 {
		goto v
	}
	base.MemoryFill(m, E, i(0), bu)
v:
	bv = *I(p.Add(a, u(l5)))
	dc = Fn57672(m, c+48, bv, an, E, c+44)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto w
	}
	bw = bv
x:
	de = *I(p.Add(a, u(l5)))
	if bw == de {
		goto h
	}
	*I(p.Add(a, u(l5))) = E
h:
	Fn57561(m, c+80)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto u
f:
	E = R
	an = Q
	goto i
d:
	br = 0
	*I(p.Add(a, u(l2))) = br
	n = br
	goto b
t:
	Fn58989(m, 1063271, 338043, 900)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn58989(m, 1061959, 338043, 909)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 1063271, 338043, 900)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn58989(m, 1469056, 504916, 679)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if l1 != bk+-1 {
		goto A
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if cQ != 0 {
		goto d
	}
	*I(p.Add(a, u(l2))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = cR
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = cS
	n = 0
	goto b
n:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aR = i(j((l1+-1)<<(uint(bS)%32)) + j(aQ))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	aS = *I(p.Add(a, v(u(l0))+268))
	if u((bT-aS)>>3) <= u(aR) {
		goto z
	}
	aT = aS + aR<<3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	aU = *I(p.Add(a, u(aT)))
	*I(p.Add(a, u(l2))) = aQ + 1
	Fn53413(m, c+32, aU, c+43)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	bx = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
	T = bx & 131071 * base.I64_extend_i32_u(ae)
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = T
	w = *I(p.Add(a, u(l3)))
	G = w + 24
	bV = *I(p.Add(a, v(u(l0))+100))
	af = *I(p.Add(a, v(u(l0))+96))
	aV = (bV - af) >> 2
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 60, 4)))
	aW = bW + 1
	if u(aV) <= u(aW) {
		x = G
		e = w
		goto e
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(af+aW<<2)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 56, 4)))
	aY = *I(p.Add(a, v(u(w))+56))
	if bX != aY {
		x = G
		e = w
		goto e
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	if v(T) < v(ap) {
		x = G
		e = w
		goto e
	}
	t = aX
	aq = T
	ar = ap
B:
	*I(p.Add(a, u(l3))) = t
	W = aq - ar
	*J(p.Add(a, u(l4))) = W
	K = t + 24
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 60, 4)))
	aZ = bY + 1
	if u(aV) <= u(aZ) {
		x = K
		e = t
		goto e
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(af+aZ<<2)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 56, 4)))
	if bZ != aY {
		x = K
		e = t
		goto e
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	if v(as) <= v(W) {
		t = a0
		aq = W
		ar = as
		goto B
	}
	x = K
	e = t
e:
	*I(p.Add(a, v(u(c))+28)) = ae
	*I(p.Add(a, v(u(c))+24)) = aU
	L = c + 88
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = f
	a1 = c + 96
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4))) = g
	N = c + 100
	*I(p.Add(a, u(L))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = g
	*J(p.Add(a, v(u(c))+612)) = f
	*I(p.Add(a, v(u(c))+84)) = N
	b0 = 92
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(92), 4)))))
	A = 1
	b2 = b1 + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(92), 4))), u(b2))
	O = c + 632
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = f
	a2 = c + 640
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))) = g
	P = c + 644
	*I(p.Add(a, u(O))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = g
	*J(p.Add(a, v(u(c))+1156)) = f
	*I(p.Add(a, v(u(c))+628)) = P
	b3 = 636
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(636), 4)))))
	b5 = b4 + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(636), 4))), u(b5))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1172, 4))) = g
	*B(p.Add(a, v(u(c))+1170)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1184, 4))) = g
	d = c + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	*J(p.Add(a, u(O))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(A)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = f
	*I(p.Add(a, v(u(d))+548)) = P
	*I(p.Add(a, u(a2))) = g
	*I(p.Add(a, u(O))) = P
	b6 = 556
	b7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	b8 = b7 + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(b8))
	*J(p.Add(a, u(d))) = f
	*J(p.Add(a, u(L))) = f
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, u(a1))) = g
	*I(p.Add(a, v(u(d))+4)) = N
	*I(p.Add(a, u(L))) = N
	b9 = 12
	ca = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	cb = ca + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(cb))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	cc = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = cc & 131071
	*I(p.Add(a, v(u(c))+76)) = 863
	*I(p.Add(a, v(u(c))+72)) = 504916
	by = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+16)) = by
	a3 = 0
	l = Fn53750(m, c+24, c+32, 4, a3, 6, c+16, c+80, a3)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+68)) = 866
	*I(p.Add(a, v(u(c))+64)) = 504916
	bz = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = bz
	Fn53641(m, l+240, c+8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	cf = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(240), 4))), u(cf))
	cg = base.AtomicLoad32_8u(m, l, i(256))
	if cg != 1 {
		goto C
	}
	ch = 0
	base.AtomicStore32_8(m, l, i(256), ch)
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 244, 4)))
	Fn57688(m, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 0
	cl = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = cl + 1
C:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	if cm == 0 {
		goto D
	}
	ag = l + 64
	if z == 0 {
		C = ag
		goto g
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cn)), 24, 2))))
	a5 = 8
	a6 = (a4<<(uint(a5)%32) | i(u(a4)>>(uint(a5)%32))) & 65535
	if 29 < u(a6) {
		C = ag
		goto g
	}
	if i(1)<<(uint(a6)%32)&1040188201 == 0 {
		C = ag
		goto g
	}
	C = l + 184
g:
	a7 = *I(p.Add(a, u(l6)))
	if a7 == 0 {
		goto E
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	base.MemoryCopy(m, co, cp, a7)
E:
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	au = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, a8, i(64), 8)))))
	if -1 < au {
		X = au
		goto F
	}
	bA = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, a8, i(72), 8)))))
	X = bA
F:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(a9)), 16, 8)))
	av = 56
	aw = 65280
	ax = 40
	ay = 16711680
	az = 24
	aA = 4278190080
	aB = 8
	F = o<<(uint(av)%64) | o&aw<<(uint(ax)%64) | (o&ay<<(uint(az)%64) | o&aA<<(uint(aB)%64)) | (j(v(o)>>(uint(aB)%64))&aA | j(v(o)>>(uint(az)%64))&ay | (j(v(o)>>(uint(ax)%64))&aw | j(v(o)>>(uint(av)%64))))
	ba = e + 84
	bB = base.I64_div_u_s(X, j(496))
	Y = X + bB<<4 + 12
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	if cq == 0 {
		goto j
	}
	cr = *I(p.Add(a, v(u(c))+28))
	if cr != 0 {
		goto j
	}
	cs = Fn57668(m, ba, 0, c+1216)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, v(u(c))+32))
	ah = *I(p.Add(a, k[64]))
	if u(ah) < 32769 {
		goto G
	}
	bb = 4194304
H:
	if u(ah) < 16385 {
		goto I
	}
	bc = bb
J:
	bd = base.I32_div_u_s(bc, ah)
	cv = base.I32_div_u_s(cu&131071, bd)
	cw = *I(p.Add(a, u(l5)))
	base.MemoryCopy(m, cw+(i(u(bd<<1+7)>>3)+24)*cv+150, c+1216, i(111))
	if z != 0 {
		goto K
	}
	aC = F
L:
	if F|z == 0 {
		goto M
	}
	aD = aC
N:
	aa = aD
k:
	Fn55624(m, c, c+32, aa, l5)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	be = *I(p.Add(a, u(l5)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 8)))
	aF = 56
	aG = 65280
	aH = 40
	aI = 16711680
	aJ = 24
	aK = 4278190080
	aL = 8
	y = be
	ab = q<<(uint(aF)%64) | q&aG<<(uint(aH)%64) | (q&aI<<(uint(aJ)%64) | q&aK<<(uint(aL)%64)) | (j(v(q)>>(uint(aL)%64))&aK | j(v(q)>>(uint(aJ)%64))&aI | (j(v(q)>>(uint(aH)%64))&aG | j(v(q)>>(uint(aF)%64))))
O:
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1232, 1))) = b(bf)
	*B(p.Add(a, v(u(c))+1220)) = b(bf)
	*I(p.Add(a, v(u(c))+1216)) = 11152092
	*I(p.Add(a, v(u(c))+1228)) = c + 32
	*I(p.Add(a, v(u(c))+1224)) = y
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 3, 1))))
	cz = i(*B(p.Add(a, v(u(y))+2)))
	cA = i(*B(p.Add(a, v(u(y))+1)))
	cB = i(*B(p.Add(a, u(y))))
	cC = Fn59031(m, c+1216)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if base.B2i32(v(Y) < v(ab))|cC != 0 {
		goto l
	}
	bg = 0
	if ab == 0 {
		goto P
	}
	D = 0
	ai = bg
m:
	cF = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l6)))
	R = cF + Q
	cG = *I(p.Add(a, v(u(c))+28))
	if cG == 0 {
		goto f
	}
	cH = i(*B(p.Add(a, v(u(e))+45)))
	if cH != 1 {
		goto f
	}
	cI = i(*B(p.Add(a, v(u(e))+44)))
	if cI == 0 {
		goto f
	}
	if Q == 0 {
		goto Q
	}
	base.MemoryFill(m, R, i(0), Q)
Q:
	cJ = i(*B(p.Add(a, v(u(e))+44)))
	*I(p.Add(a, v(u(c))+48)) = 0
	cK = *I(p.Add(a, v(u(e))+52))
	cL = *I(p.Add(a, u(l5)))
	cM = *I(p.Add(a, u(l6)))
	cN = Fn57582(m, cJ, cK, cL, cM, R, c+48)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bj = *I(p.Add(a, u(l5)))
	if cN == bj {
		goto f
	}
	*I(p.Add(a, u(l5))) = R
	cP = *I(p.Add(a, v(u(c))+48))
	E = bj
	an = cP
	goto i
D:
	C = l + 184
	goto g
j:
	aE = F | z
	if aE == 0 {
		goto R
	}
	Z = at
S:
	if z != 0 {
		aa = Z
		goto k
	}
	if aE != 0 {
		y = a9
		ab = F
		goto O
	}
	aa = Z
	goto k
G:
	bb = 2097152
	goto H
I:
	bc = 1048576
	goto J
K:
	aC = at
	goto L
M:
	aD = Y
	goto N
R:
	Z = Y
	goto S
l:
	bi = 1815
	*I(p.Add(a, u(c))) = 427124
	Fn52178(m, bi, 0, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	D = bi
	ai = 1
	goto m
P:
	bh = 0
	if (cA|cB|cz|cy)&255 == bh {
		D = bh
		ai = bg
		goto m
	}
	goto l
A:
	if l1 != bk {
		goto T
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if cT != 0 {
		goto d
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	if cU == 0 {
		goto d
	}
	*I(p.Add(a, u(l2))) = 1
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bC
	cV = *I(p.Add(a, v(u(l0))+344))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = cV
	cW = *I(p.Add(a, v(u(l0))+348))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = cW
	n = 0
	goto b
T:
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if bD == 0 {
		goto U
	}
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 4)))
	if bl == 1 {
		goto V
	}
	aM = 0
W:
	bm = bl
	ac = aM
	goto p
U:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if cX != 0 {
		goto d
	}
	*I(p.Add(a, u(l2))) = 1
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = aj
	n = aj
	goto b
V:
	aM = bE
	goto W
q:
	if u(ak) < u(r) {
		goto y
	}
	al = i(1) << (uint(ak-r) % 32)
	goto s
w:
	bw = E
	goto x
}
func Fn57164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a6, cu, L, cv, q, c, cw, a7, N, cx, cy, cz, cA, w, cB, cC i
	var cD, O, a8, P, a9, ba, Q, bb, bc, cE, cF, R, S, d, x, bd i
	var cG, T, W, be, cH, e, bf, cI, cJ, X, bg, cK, bh, cL, cM, bi i
	var cN, bj, cO, bk, Y, bl, Z, cP, cQ, aa, ab, y, cR, bm, s, bn i
	var cS, bo, cT, bp, cU, ac, bq, cV, br, cW, bs, cX, ad, cY, bt, ae i
	var bu, af, cZ, c0, ag, ah, f, c1, c2, c3, ai, c4, c5, bv, c6, bw i
	var c7, aj, c8, t, bx, ak, by, al, c9, da, am, an, l, bz, bA, db i
	var dc, dd, de, ao, df, bB, ap, bC, aq, dg, dh, ar, as, n, z, bD i
	var bE, di, dj, dk, dl, at, bF, au, bG, av, dm, dn, aw, ax, ay, A i
	var bH, bI, bJ, bK, az, do, dp, bL, aA, bM, aB, dq, dr, aC, aD, aE i
	var C, bN, bO, bP, bQ, aF, ds, bR, dt, bS, aG, bT, aH, du, dv, aI i
	var aJ, aK, D, bU, bV, bW, bX, aL, dw, bY, dx, bZ, aM, b0, aN, dy i
	var dz, aO, aP, o, E, b1, b2, dA, dB, dC, b3, aQ, b4, b5, aR, b6 i
	var aS, dD, dE, aT, aU, aV, b7, aW, dF, F, aX, aY, dG, dH, aZ, a0 i
	var dI, dJ, b8, dK, b9, dL, ca, dM, dN, cb, dO, dP, dQ, dR, dS, G i
	var cc, dT, dU, dV, cd, dW, a1, ce, dX, dY, cf, a2, dZ, cg, d0, ch i
	var d1, d2, d3, ci, d4, d5, d6, d7, d8, d9, a3, cj, ea, a4, ck, eb i
	var K i
	var cl, ec, cm, ed, a5, ee, ef, eg, eh, ei, r, ej, ek, el, em, en j
	var eo, ep, eq, er, es, et, eu, ev, g, cn, co, cp, cq, cr, cs, ct j
	var ew, ex j
	_ = dU
	a6 = 0
	cu = m.G0
	L = cu - 160
	m.G0 = L
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 100, 4)))
	c = Fn59055(m, a6, 100, a6)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	a7 = c + 16
	cl = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = cl
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = cl
	N = c + 24
	cx = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = cx
	*I(p.Add(a, u(a7))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	cy = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4)))))
	cz = cy + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4))), u(cz))
l:
	ec = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(18411648), 8))), base.Ui64(j(1))))
	if ec&63 != 0 {
		goto b
	}
	cA = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if cA != 0 {
		goto b
	}
	w = *I(p.Add(a, k[65]))
	cm = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(64), 8)))))
	if -1 < cm {
		a5 = cm
		goto m
	}
	ed = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(72), 8)))))
	a5 = ed
m:
	ee = base.I64_div_u_s(a5, j(496))
	ef = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(2752), 8)))))
	if v(a5+ee<<4+12) <= v(ef) {
		goto b
	}
	Fn57126(m, w)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
b:
	cC = *I(p.Add(a, u(l0)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 52, 4)))
	O = i(u(cD)>>10) & 1023
	a8 = O * 20
	P = a8 + 28
	a9 = (a8 + 35) & 65528
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 20, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	eg = j(*U(p.Add(a, v(u(Q))+28)))
	if v(base.I64_extend_i32_u(a9)+base.I64_extend_i32_u(bb)) <= v(eg) {
		R = bb
		S = Q
		goto n
	}
	bc = Fn59052(m, ba, P)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 40, 4)))
	R = cF
	S = bc
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 40, 4))) = R + a9
	d = S + R
	if P == 0 {
		goto o
	}
	base.MemoryFill(m, d, i(0), P)
o:
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(x)
	*H(p.Add(a, v(u(d))+2)) = h(O)
	*H(p.Add(a, u(d))) = h(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = x
	*I(p.Add(a, v(u(d))+8)) = d + 28
	*H(p.Add(a, v(u(d))+4)) = h(O)
	*I(p.Add(a, v(u(l0))+4)) = d
	bd = *I(p.Add(a, u(l0)))
	cG = i(*H(p.Add(a, v(u(d))+2)))
	if cG == x {
		goto p
	}
	T = 16
	W = 4
	be = 0
q:
	cH = *I(p.Add(a, v(u(d))+8))
	e = cH + T
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = -1
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 1))) = b(bf)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4))) = bf
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 64, 4)))
	X = cJ + W
	bg = X + 4
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	bh = cI&-256 | cK
	*I(p.Add(a, u(e))) = bh
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4))) = cL
	cM = i(*H(p.Add(a, base.MemoryEA(m, v(u(X+5)), 0, 2))))
	bi = cM<<8 | bh&-16776961
	*I(p.Add(a, u(e))) = bi
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	*I(p.Add(a, u(e))) = bi&-520093697 | cN&520093696
	bj = be + 1
	cO = i(*H(p.Add(a, v(u(d))+2)))
	if u(bj) < u(cO) {
		T = T + 20
		W = W + 24
		be = bj
		goto q
	}
p:
	Fn53947(m, d, bd)
	a = m.M
	bk = *I(p.Add(a, v(u(l0))+16))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 20, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	eh = j(*U(p.Add(a, v(u(Y))+28)))
	if v(base.I64_extend_i32_u(bl)+8) <= v(eh) {
		aa = bl
		ab = Y
		goto d
	}
	Z = Fn59052(m, bk, 8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if Z != 0 {
		goto r
	}
	y = 0
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = -1
	cR = *I(p.Add(a, v(u(l0))+4))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 8, 4)))
	s = *I(p.Add(a, u(l0)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 4)))
	cS = *I(p.Add(a, v(u(s))+48))
	if cS&32768 != 0 {
		goto t
	}
	bo = -72
u:
	cT = *I(p.Add(a, v(u(s))+52))
	bp = 1023
	cU = i(*H(p.Add(a, base.MemoryEA(m, v(u(bn+bo+i(u(cT)>>10)&bp*24+12)), 0, 2))))
	ac = bm + cU&bp*20
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = 6
	*I(p.Add(a, u(ac))) = y
	bq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+4)), 0, 1))) = b(bq)
	cV = *I(p.Add(a, v(u(s))+48))
	if cV&32768 != 0 {
		goto v
	}
	br = -72
w:
	cW = *I(p.Add(a, v(u(s))+52))
	bs = 1023
	cX = i(*H(p.Add(a, base.MemoryEA(m, v(u(bn+br+i(u(cW)>>10)&bs*24+60)), 0, 2))))
	ad = bm + cX&bs*20
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = 7
	cY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+4)), 0, 1))) = b(cY)
	bt = *I(p.Add(a, v(u(l0))+16))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 20, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	ei = j(*U(p.Add(a, v(u(ae))+28)))
	if v(base.I64_extend_i32_u(bu)+8) <= v(ei) {
		ag = ae
		ah = bu
		goto x
	}
	af = Fn59052(m, bt, 6)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if af == 0 {
		f = bq
		goto y
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 4)))
	ag = af
	ah = c0
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4))) = ah + 8
	f = ag + ah
y:
	c1 = *I(p.Add(a, v(u(l0))+8))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c1)), 48, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))) = b(r)
	ej = j(v(r) >> 8)
	*B(p.Add(a, v(u(f))+4)) = b(ej)
	ek = j(v(r) >> 16)
	*B(p.Add(a, v(u(f))+3)) = b(ek)
	el = j(v(r) >> 24)
	*B(p.Add(a, v(u(f))+2)) = b(el)
	em = j(v(r) >> 32)
	*B(p.Add(a, v(u(f))+1)) = b(em)
	en = j(v(r) >> 40)
	*B(p.Add(a, u(f))) = b(en)
	c2 = *I(p.Add(a, v(u(l0))+4))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 8, 4)))
	ai = *I(p.Add(a, u(l0)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 64, 4)))
	c5 = *I(p.Add(a, v(u(ai))+48))
	if c5&32768 != 0 {
		goto z
	}
	bv = -72
A:
	c6 = *I(p.Add(a, v(u(ai))+52))
	bw = 1023
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c4+bv+i(u(c6)>>10)&bw*24+36)), 0, 2))))
	aj = c3 + c7&bw*20
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = 6
	*I(p.Add(a, u(aj))) = f
	c8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aj+4)), 0, 1))) = b(c8)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t == -1 {
		goto B
	}
	bx = *I(p.Add(a, v(u(l0))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 20, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	eo = j(*U(p.Add(a, v(u(ak))+28)))
	if v(base.I64_extend_i32_u(by)+8) <= v(eo) {
		am = ak
		an = by
		goto e
	}
	al = Fn59052(m, bx, 8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if al != 0 {
		goto C
	}
	l = 0
D:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))) = b(t)
	bz = 0
	*I(p.Add(a, u(l))) = bz
	bA = 8
	db = i(u(t) >> (uint(bA) % 32))
	*B(p.Add(a, v(u(l))+6)) = b(db)
	dc = i(u(t) >> 16)
	*B(p.Add(a, v(u(l))+5)) = b(dc)
	dd = i(u(t) >> 24)
	*B(p.Add(a, v(u(l))+4)) = b(dd)
	de = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4))) = bA
	*B(p.Add(a, v(u(ao))+4)) = b(bz)
	*I(p.Add(a, u(ao))) = l
B:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if df == -1 {
		goto E
	}
	bB = *I(p.Add(a, v(u(l0))+16))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 20, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 4)))
	ep = j(*U(p.Add(a, v(u(ap))+28)))
	if v(base.I64_extend_i32_u(bC)+8) <= v(ep) {
		ar = bC
		as = ap
		goto f
	}
	aq = Fn59052(m, bB, 8)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if aq != 0 {
		goto F
	}
	n = 0
G:
	z = *I(p.Add(a, v(u(l1))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 7, 1))) = b(z)
	bD = 0
	*I(p.Add(a, u(n))) = bD
	bE = 8
	di = i(u(z) >> (uint(bE) % 32))
	*B(p.Add(a, v(u(n))+6)) = b(di)
	dj = i(u(z) >> 16)
	*B(p.Add(a, v(u(n))+5)) = b(dj)
	dk = i(u(z) >> 24)
	*B(p.Add(a, v(u(n))+4)) = b(dk)
	dl = *I(p.Add(a, v(u(l0))+4))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 28, 4))) = bE
	*B(p.Add(a, v(u(at))+24)) = b(bD)
	*I(p.Add(a, v(u(at))+20)) = n
E:
	bF = *I(p.Add(a, v(u(l0))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 20, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	eq = j(*U(p.Add(a, v(u(au))+28)))
	if v(base.I64_extend_i32_u(bG)+8) <= v(eq) {
		aw = bG
		ax = au
		goto g
	}
	av = Fn59052(m, bF, 4)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if av != 0 {
		goto H
	}
	ay = 0
I:
	A = *I(p.Add(a, v(u(l1))+4))
	bH = 24
	bI = 65280
	bJ = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = A<<(uint(bH)%32) | A&bI<<(uint(bJ)%32) | (i(u(A)>>(uint(bJ)%32))&bI | i(u(A)>>(uint(bH)%32)))
	bK = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 48, 4))) = 4
	do = 0
	*B(p.Add(a, v(u(az))+44)) = b(do)
	*I(p.Add(a, v(u(az))+40)) = ay
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if dp == -1 {
		bR = bK
		goto J
	}
	bL = *I(p.Add(a, v(u(l0))+16))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 20, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 40, 4)))
	er = j(*U(p.Add(a, v(u(aA))+28)))
	if v(base.I64_extend_i32_u(bM)+8) <= v(er) {
		aC = bM
		aD = aA
		goto h
	}
	aB = Fn59052(m, bL, 4)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if aB != 0 {
		goto K
	}
	aE = 0
L:
	C = *I(p.Add(a, v(u(l1))+12))
	bN = 24
	bO = 65280
	bP = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = C<<(uint(bN)%32) | C&bO<<(uint(bP)%32) | (i(u(C)>>(uint(bP)%32))&bO | i(u(C)>>(uint(bN)%32)))
	bQ = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 68, 4))) = 4
	ds = 0
	*B(p.Add(a, v(u(aF))+64)) = b(ds)
	*I(p.Add(a, v(u(aF))+60)) = aE
	bR = bQ
J:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if dt == -1 {
		bY = bR
		goto M
	}
	bS = *I(p.Add(a, v(u(l0))+16))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 20, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 40, 4)))
	es = j(*U(p.Add(a, v(u(aG))+28)))
	if v(base.I64_extend_i32_u(bT)+8) <= v(es) {
		aI = bT
		aJ = aG
		goto i
	}
	aH = Fn59052(m, bS, 4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if aH != 0 {
		goto N
	}
	aK = 0
O:
	D = *I(p.Add(a, v(u(l1))+16))
	bU = 24
	bV = 65280
	bW = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = D<<(uint(bU)%32) | D&bV<<(uint(bW)%32) | (i(u(D)>>(uint(bW)%32))&bV | i(u(D)>>(uint(bU)%32)))
	bX = *I(p.Add(a, v(u(l0))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 88, 4))) = 4
	dw = 0
	*B(p.Add(a, v(u(aL))+84)) = b(dw)
	*I(p.Add(a, v(u(aL))+80)) = aK
	bY = bX
M:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if dx == -1 {
		b4 = bY
		goto P
	}
	bZ = *I(p.Add(a, v(u(l0))+16))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 20, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 40, 4)))
	et = j(*U(p.Add(a, v(u(aM))+28)))
	if v(base.I64_extend_i32_u(b0)+8) <= v(et) {
		aO = b0
		aP = aM
		goto j
	}
	aN = Fn59052(m, bZ, 8)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if aN != 0 {
		goto Q
	}
	o = 0
R:
	E = *I(p.Add(a, v(u(l1))+20))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 7, 1))) = b(E)
	b1 = 0
	*I(p.Add(a, u(o))) = b1
	b2 = 8
	dA = i(u(E) >> (uint(b2) % 32))
	*B(p.Add(a, v(u(o))+6)) = b(dA)
	dB = i(u(E) >> 16)
	*B(p.Add(a, v(u(o))+5)) = b(dB)
	dC = i(u(E) >> 24)
	*B(p.Add(a, v(u(o))+4)) = b(dC)
	b3 = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 108, 4))) = b2
	*B(p.Add(a, v(u(aQ))+104)) = b(b1)
	*I(p.Add(a, v(u(aQ))+100)) = o
	b4 = b3
P:
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if eu == 4294967295 {
		F = b4
		goto S
	}
	b5 = *I(p.Add(a, v(u(l0))+16))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 20, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 4)))
	ev = j(*U(p.Add(a, v(u(aR))+28)))
	if v(base.I64_extend_i32_u(b6)+8) <= v(ev) {
		aT = b6
		aU = aR
		goto k
	}
	aS = Fn59052(m, b5, 8)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if aS != 0 {
		goto T
	}
	aV = 0
U:
	g = *J(p.Add(a, v(u(l1))+24))
	cn = 56
	co = 65280
	cp = 40
	cq = 16711680
	cr = 24
	cs = 4278190080
	ct = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = g<<(uint(cn)%64) | g&co<<(uint(cp)%64) | (g&cq<<(uint(cr)%64) | g&cs<<(uint(ct)%64)) | (j(v(g)>>(uint(ct)%64))&cs | j(v(g)>>(uint(cr)%64))&cq | (j(v(g)>>(uint(cp)%64))&co | j(v(g)>>(uint(cn)%64))))
	b7 = *I(p.Add(a, v(u(l0))+4))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 128, 4))) = 8
	dF = 0
	*B(p.Add(a, v(u(aW))+124)) = b(dF)
	*I(p.Add(a, v(u(aW))+120)) = aV
	F = b7
S:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if aX == 0 {
		goto V
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	dG = Fn9478(m, aX)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 148, 4))) = dG + 1
	dH = 0
	*B(p.Add(a, v(u(aY))+144)) = b(dH)
	*I(p.Add(a, v(u(aY))+140)) = aX
V:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if aZ == 0 {
		goto W
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	dI = Fn9478(m, aZ)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 168, 4))) = dI + 1
	dJ = 0
	*B(p.Add(a, v(u(a0))+164)) = b(dJ)
	*I(p.Add(a, v(u(a0))+160)) = aZ
W:
	b8 = 0
	dK = *I(p.Add(a, v(u(l0))+16))
	b9 = Fn58294(m, F, b8, q, dK, b8)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	ca = 2
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	dN = *I(p.Add(a, v(u(l0))+12))
	cb = Fn58047(m, ca, ca, q, i(u(dM)>>13)&1023, b9, dN, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if cb != 1000 {
		G = cb
		goto X
	}
	dP = *I(p.Add(a, v(u(q))+36))
	dQ = *I(p.Add(a, v(u(l0))+12))
	dR = Fn58047(m, 2, 33, q, i(u(dP)>>13)&1023, b9, dQ, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	G = dR
X:
	if G == 10 {
		goto Y
	}
	cc = Fn52838(m, L+8, 1, 13613)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4))) = 11150416
	dU = Fn59015(m, cc)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if cd == 0 {
		K = G
		goto c
	}
	a1 = cd
Z:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	Fn59057(m, c, a1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if ce != 0 {
		a1 = ce
		goto Z
	}
	K = G
c:
	m.G0 = L + 160
	return K
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4))) = aa + 8
	y = ab + aa
	goto s
r:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	aa = cQ
	ab = Z
	goto d
t:
	bo = -48
	goto u
v:
	br = -48
	goto w
z:
	bv = -48
	goto A
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 4))) = an + 8
	l = am + an
	goto D
C:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 40, 4)))
	am = al
	an = da
	goto e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 40, 4))) = ar + 8
	n = as + ar
	goto G
F:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 40, 4)))
	ar = dh
	as = aq
	goto f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 40, 4))) = aw + 8
	ay = ax + aw
	goto I
H:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 4)))
	aw = dn
	ax = av
	goto g
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 40, 4))) = aC + 8
	aE = aD + aC
	goto L
K:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 40, 4)))
	aC = dr
	aD = aB
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 40, 4))) = aI + 8
	aK = aJ + aI
	goto O
N:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4)))
	aI = dv
	aJ = aH
	goto i
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 40, 4))) = aO + 8
	o = aP + aO
	goto R
Q:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 4)))
	aO = dz
	aP = aN
	goto j
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4))) = aT + 8
	aV = aU + aT
	goto U
T:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 4)))
	aT = dE
	aU = aS
	goto k
Y:
	dY = *I(p.Add(a, v(u(l0))+4))
	cf = 0
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 348, 4)))
	dZ = *I(p.Add(a, v(u(l0))+16))
	cg = Fn58294(m, dY, cf, a2, dZ, cf)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ch = 2
	d1 = *I(p.Add(a, v(u(l0))+16))
	d2 = *I(p.Add(a, v(u(l0))+8))
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(d2)), 48, 8)))
	d3 = *I(p.Add(a, v(u(l0))+12))
	ci = Fn58050(m, ch, ch, a2, c, d1, cg, ew, d3, 0)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if ci != 1000 {
		a3 = ci
		goto aa
	}
	d5 = *I(p.Add(a, v(u(l0))+16))
	d6 = *I(p.Add(a, v(u(l0))+8))
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(d6)), 48, 8)))
	d7 = *I(p.Add(a, v(u(l0))+12))
	d8 = Fn58050(m, 2, 33, a2, c, d5, cg, ex, d7, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	a3 = d8
aa:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if cj == 0 {
		K = a3
		goto c
	}
	a4 = cj
ab:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4)))
	Fn59057(m, c, a4)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ck != 0 {
		a4 = ck
		goto ab
	}
	K = a3
	goto c
}
func Fn58454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var bc u
	a := m.M
	var s, bd, c, at, au, be, bf, av, bg, aw, ax, bh, bi, bj, bk, bl i
	var bm, bn, e, aa, bo, ab, O, F, bp, bq, ay, ac, az, ad, ae, br i
	var af, ag, G, aA, l, bs, aB, ah, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, bG, bH, bI, aC, bJ, bK, K, bL, bM, bN, P i
	var bO, f, ai, z, aD, aE, bP, bQ, bR, aF, aG, bS, bT, bU, aH, aI i
	var aJ, aK, bV, bW, bX, L, bY, aL, bZ, aM, aN, aO, aP, aQ, b0, b1 i
	var aj, b2, aR, Q, ak, b3, b4, b5, b6, b7, aS, b8, b9, ca, cb, t i
	var cc, R, al, aT, w, cd, aU, ce, n, cf, aV, cg, ch, ci, cj, ck i
	var cl, aW, cm, cn, co, cp, aX, cq, cr, aY, cs, S, ct, cu, cv, T i
	var am, cw, cx, cy, cz, cA, W, cB, aZ, cC, cD, A, cE, cF, cG, cH i
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, a0 i
	var cX, cY, cZ, c0, c1, c2, c3, c4, a1, c5, c6, X, Y, c7, o, c8 i
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do i
	var dp, dq, dr, ds, dt, du, g, dv, a2, a3, dw, C, dx, dy, x, dz i
	var Z, an, a4, y, dA, a5, dB, q, dC, a6, dD, dE, dF, dG, dH, dI i
	var a7, dJ, dK, dL, dM, N, ao, a8, dN, ap, a9, dO, aq, dP, dQ, dR i
	var dS, dT i
	var E, ar, ba, bb, dU, as, dV, dW, r, dX, dY, dZ, d0, d1, d2, d3 j
	var d4, d5, d6, d7 j
	var d8, d9, ea, eb d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bh, bP, bS, b2, b7, cC, cF, cI, cK, cN, cP, cS, c3, c8, da
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dc, de, dg, di, dk, dm, do, dr, dt, dP, dS, dX, dY, dZ, d0, d1
	s = 0
	E = 0
	bd = m.G0
	c = bd - 1488
	m.G0 = c
	at = c + 208
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4))) = s
	au = c + 220
	*I(p.Add(a, u(at))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 740, 4))) = s
	*J(p.Add(a, v(u(c))+732)) = E
	*I(p.Add(a, v(u(c))+204)) = au
	be = 212
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4)))))
	av = 1
	bg = bf + av
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), u(bg))
	aw = c + 752
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+760)), 0, 4))) = s
	ax = c + 764
	*I(p.Add(a, u(aw))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 744, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1284, 4))) = s
	*J(p.Add(a, v(u(c))+1276)) = E
	*I(p.Add(a, v(u(c))+748)) = ax
	bh = 756
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(756), 4)))))
	bj = bi + av
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(756), 4))), u(bj))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1292, 4))) = s
	*B(p.Add(a, v(u(c))+1290)) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1304, 4))) = s
	base.MemoryFill(m, c+40, i(0), i(63))
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = ar
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+132)), 0, 1))) = b(bk)
	*J(p.Add(a, v(u(c))+104)) = ar
	*J(p.Add(a, v(u(c))+124)) = ar
	bl = 1
	*B(p.Add(a, v(u(c))+120)) = b(bl)
	base.MemoryFill(m, c+136, i(0), i(60))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 196, 4)))
	if bo != 0 {
		goto v
	}
	G = 0
w:
	aA = 0
	l = Fn59055(m, aA, 1024, aA)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if l == 0 {
		goto x
	}
	aB = l + 16
	ba = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = ba
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = ba
	ah = l + 24
	bt = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = bt
	*I(p.Add(a, u(aB))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = l
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4)))))
	bv = bu + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), u(bv))
x:
	*I(p.Add(a, v(u(c))+36)) = l
	bw = i(*B(p.Add(a, v(u(l0))+36)))
	if bw != 0 {
		goto g
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if bx&16 == 0 {
		goto g
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 1))))
	if by != 1 {
		goto g
	}
	bz = *I(p.Add(a, v(u(e))+48))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(bD)), 12, 2))))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bB+bE&1023*20)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	if bz != bG {
		aq = 64
		goto h
	}
g:
	if l1 != 0 {
		K = l1
		goto o
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	aC = Fn58294(m, bH, bI, e, l, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aC != 0 {
		K = aC
		goto o
	}
	Fn58989(m, 13881, 516888, 2200)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ab = *I(p.Add(a, v(u(aa))+188))
	O = aa + 192
	if ab == O {
		ag = ab
		goto p
	}
	F = ab
y:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 48, 4)))
	if bq == e {
		ag = F
		goto p
	}
	ay = *I(p.Add(a, v(u(F))+4))
	if ay == 0 {
		goto z
	}
	ac = ay
A:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if az != 0 {
		ac = az
		goto A
	}
	af = ac
B:
	if af != O {
		F = af
		goto y
	}
	ag = O
p:
	G = base.B2i32(ag != O)
	goto w
z:
	ad = F
C:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if ad != br {
		ad = ae
		goto C
	}
	af = ae
	goto B
a:
	dR = i(m.ExcTag)
	d7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dS = Fn53157(m, c+200)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto D
	}
	{
		m.ExcTag = u(dR)
		m.ExcVals[0] = v(d7)
		m.ExcPending = 1
	}
D:
	return 0
h:
	dP = Fn53157(m, c+200)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.G0 = c + 1488
	return aq
o:
	bL = *I(p.Add(a, v(u(e))+20))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 49, 1))))
	if bM&128 != 0 {
		goto j
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if bN != 0 {
		goto j
	}
	P = *I(p.Add(a, k[65]))
	bb = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, P, i(64), 8)))))
	if -1 < bb {
		as = bb
		goto E
	}
	dU = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, P, i(72), 8)))))
	as = dU
E:
	dV = base.I64_div_u_s(as, j(496))
	dW = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, P, i(2752), 8)))))
	if v(as+dV<<4+12) <= v(dW) {
		goto j
	}
	Fn57126(m, P)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
j:
	f = c + 200
	ai = 1
	z = 0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = r
	aD = c + 752
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(ai)
	*I(p.Add(a, v(u(f))+1084)) = z
	*J(p.Add(a, v(u(f))+1076)) = r
	aE = c + 764
	*I(p.Add(a, v(u(f))+548)) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(c+760)), 0, 4))) = z
	*I(p.Add(a, u(aD))) = aE
	bP = 556
	bQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	bR = bQ + ai
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(bR))
	*J(p.Add(a, u(f))) = r
	aF = c + 208
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = r
	*I(p.Add(a, v(u(f))+540)) = z
	*J(p.Add(a, v(u(f))+532)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4))) = z
	aG = c + 220
	*I(p.Add(a, v(u(f))+4)) = aG
	*I(p.Add(a, u(aF))) = aG
	bS = 12
	bT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	bU = bT + ai
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(bU))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = r
	*H(p.Add(a, v(u(f))+1088)) = h(z)
	*B(p.Add(a, v(u(f))+1090)) = b(z)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	aH = 0
	aI = *I(p.Add(a, v(u(e))+20))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 4)))
	if aJ&256 == aH {
		aP = aJ
		aQ = aH
		goto F
	}
	aK = *I(p.Add(a, v(u(c))+1300))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK<<2)), 14862258, 1))))
	if bV != 1 {
		goto G
	}
	*I(p.Add(a, v(u(c))+1300)) = 2
G:
	if aK != 2 {
		aM = aI
		goto H
	}
	bW = i(*B(p.Add(a, v(u(c))+1290)))
	if bW != 1 {
		goto I
	}
	bX = *I(p.Add(a, v(u(c))+1292))
	L = bX<<6&8128 + 18416584
	bY = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch bY + -1 {
	case 0, 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	default:
	}
	dX = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
e:
	aL = 0
	*I(p.Add(a, v(u(c))+1292)) = aL
	*B(p.Add(a, v(u(c))+1290)) = b(aL)
I:
	*I(p.Add(a, v(u(c))+1300)) = 2
	bZ = *I(p.Add(a, v(u(e))+20))
	aM = bZ
H:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 4)))
	if aN&32768 != 0 {
		goto N
	}
	aO = 2
O:
	aP = aN
	aQ = aO
F:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if b0&1 == 0 {
		goto P
	}
	b1 = 472
	aj = e + b1
	b2 = base.AtomicFence(m)
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(472), 4)))))
	if aR < 1 {
		goto Q
	}
	Q = aR
R:
	bc++
	if bc&16383 == 0 {
		base.SpinRelax()
	}
	ak = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aj, i(0), 4))), base.Ui32(Q), base.Ui32(Q+-1)))
	if ak == Q {
		goto S
	}
	if 0 < ak {
		Q = ak
		goto R
	}
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1336, 8))) = base.I64_extend_i32_u(i(516888)) | 9577777070080
	d2 = *J(p.Add(a, v(u(c))+1336))
	*J(p.Add(a, v(u(c))+8)) = d2
	Fn58609(m, aj, 0, c+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
T:
	aS = Fn53755(m, c+200, 8)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = 64
	b9 = *I(p.Add(a, v(u(e))+44))
	switch i(u(b9)>>22) & 3 {
	default:
	case 1:
		goto U
	case 2, 3:
		goto k
	}
	aX = 16386
	if G != 0 {
		S = aX
		goto l
	}
	cq = *I(p.Add(a, v(u(e))+20))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 49, 1))))
	if cr&1 != 0 {
		S = aX
		goto l
	}
	aY = 20482
V:
	cs = *I(p.Add(a, v(u(e))+32))
	S = cs&4096 ^ aY
l:
	*I(p.Add(a, v(u(c))+68)) = l2
	ct = *I(p.Add(a, v(u(e))+32))
	cu = Fn58305(m, e, K, ct<<7&524288|S, c+40, c+200)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	T = 10
	am = *I(p.Add(a, v(u(c))+48))
	switch cu {
	default:
	case 1:
		goto W
	case 2:
		g = T
		goto d
	case 3:
		goto X
	}
	cU = *I(p.Add(a, v(u(e))+20))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 48, 4)))
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+cV&1+-6)), 0, 1))))
	if cW&32 != 0 {
		goto Y
	}
	a0 = Fn54386(m, aQ, c+40, 1, l2, c+200)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if G&base.B2i32(a0 == 10) != 0 {
		goto q
	}
	g = a0
d:
	dv = *I(p.Add(a, v(u(c))+180))
	Fn9058(m, dv)
	a = m.M
	a2 = 0
	*I(p.Add(a, v(u(c))+180)) = a2
	a3 = *I(p.Add(a, v(u(c))+116))
	if a3 == a2 {
		goto Z
	}
	Fn54401(m, a3, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+116)) = 0
Z:
	C = 0
	*I(p.Add(a, v(u(c))+136)) = C
	*I(p.Add(a, v(u(c))+56)) = C
	*I(p.Add(a, v(u(c))+48)) = C
	*B(p.Add(a, v(u(c))+132)) = b(C)
	*I(p.Add(a, v(u(c))+176)) = C
	*I(p.Add(a, v(u(c))+168)) = C
	*I(p.Add(a, v(u(c))+128)) = 8
	Fn57561(m, c+200)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if g != 10 {
		N = g
		goto f
	}
	dy = i(*B(p.Add(a, v(u(l0))+36)))
	if dy&1 != 0 {
		N = g
		goto f
	}
	x = *I(p.Add(a, v(u(c))+36))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	Z = x + dz
	an = 0
	a4 = *I(p.Add(a, v(u(x))+20))
	if a4 == an {
		q = an
		goto r
	}
	y = a4
aa:
	if u(Z) < u(y) {
		goto s
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	if u(y+dA) < u(Z) {
		goto s
	}
	q = y
r:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if Z == q+dC {
		goto m
	}
	a6 = Z - q
	*I(p.Add(a, v(u(q))+40)) = a6
	if x == q {
		goto m
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	if a6 != dD {
		goto m
	}
	Fn59057(m, x, q)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
m:
	Fn59059(m, x)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	dI = *I(p.Add(a, v(u(c))+36))
	a7 = Fn58294(m, dG, dH, e, dI, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if a7 != 0 {
		goto ab
	}
	Fn58989(m, 13881, 516888, 2377)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto i
M:
	d1 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
	goto e
L:
	d0 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
	goto e
K:
	dZ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
	goto e
J:
	dY = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
	goto e
N:
	aO = 3
	goto O
f:
	ao = *I(p.Add(a, v(u(c))+36))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	Fn59059(m, ao)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if a8 == 0 {
		aq = N
		goto h
	}
	ap = a8
ac:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	Fn59057(m, ao, ap)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if a9 != 0 {
		ap = a9
		goto ac
	}
	aq = N
	goto h
S:
	b4 = 2230
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 522, 2))) = h(b4)
	*I(p.Add(a, v(u(e))+512)) = 516888
	b5 = m.G1
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5+376)), 0, 4)))
	b7 = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, e, i(492), 4))), base.Ui32(b6)))
	goto T
P:
	if G|i(u(aP&256)>>8) != 0 {
		S = 2
		goto l
	}
	aY = 4098
	goto V
k:
	Fn57561(m, c+200)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	N = 10
	goto f
U:
	Fn58145(m, e, K, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = i(*B(p.Add(a, v(u(l0))+36)))
	if cb != 0 {
		goto k
	}
	t = *I(p.Add(a, v(u(c))+36))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	R = t + cc
	al = 0
	aT = *I(p.Add(a, v(u(t))+20))
	if aT == al {
		n = al
		goto t
	}
	w = aT
ad:
	if u(R) < u(w) {
		goto u
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	if u(w+cd) < u(R) {
		goto u
	}
	n = w
t:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if R == n+cf {
		goto n
	}
	aV = R - n
	*I(p.Add(a, v(u(n))+40)) = aV
	if t == n {
		goto n
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if aV != cg {
		goto n
	}
	Fn59057(m, t, n)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
n:
	Fn59059(m, t)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	cl = *I(p.Add(a, v(u(c))+36))
	aW = Fn58294(m, cj, ck, e, cl, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aW != 0 {
		goto ae
	}
	Fn58989(m, 13881, 516888, 2245)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto i
af:
	n = al
	goto t
u:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Fn59057(m, t, w)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aU != 0 {
		w = aU
		goto ad
	}
	goto af
ae:
	d3 = *J(p.Add(a, base.MemoryEA(m, v(u(bn)), 48, 8)))
	Fn58145(m, e, aW, d3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto k
ag:
	c3 = Fn59015(m, W)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a1 = 10
	c5 = i(*B(p.Add(a, v(u(e))+33)))
	if c5&16 == 0 {
		g = a1
		goto d
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 4)))
	d8 = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 8)))
	d9 = *D(p.Add(a, v(u(X))+16))
	ea = *D(p.Add(a, v(u(X))+8))
	eb = *D(p.Add(a, u(X)))
	Y = Fn52838(m, c+1336, 3, 12868)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 11150376
	o = Y + 4
	c8 = Fn9639(m, o, 1547242, 14)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	da = Fn8130(m, o, eb)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	dc = Fn9639(m, o, 1527349, 5)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	de = Fn8130(m, o, ea)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	dg = Fn9639(m, o, 1553880, 2)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	di = Fn8130(m, o, d9)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	dk = Fn9639(m, o, 1553880, 2)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	dm = Fn8130(m, o, d8)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	do = Fn9639(m, o, 9359890, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	dt = Fn59015(m, Y)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	g = a1
	goto d
W:
	cx = i(*B(p.Add(a, v(u(e))+47)))
	if cx&1 != 0 {
		g = T
		goto d
	}
	cy = i(*B(p.Add(a, v(u(e))+33)))
	if cy&16 == 0 {
		goto ah
	}
	cz = *I(p.Add(a, v(u(c))+116))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(cz)), 924, 1))))
	if cA != 0 {
		g = T
		goto d
	}
ah:
	W = Fn52838(m, c+1336, 1, 12869)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 11150416
	aZ = W + 4
	cC = Fn9639(m, aZ, 1510634, 16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	A = Fn54261(m, aZ, e+12)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	cF = Fn9639(m, A, 1524434, 10)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	cH = *I(p.Add(a, v(u(e))+20))
	cI = Fn54262(m, A, cH+20)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	cK = Fn9639(m, A, 1543889, 26)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	Fn54515(m, A, K)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	cN = Fn9639(m, A, 1537977, 5)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+32)) = e
	*I(p.Add(a, v(u(c))+28)) = am
	cP = Fn57951(m, A, c+28)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto c
	}
	goto ag
X:
	Fn58989(m, 0, 516888, 2296)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto i
c:
	cR = i(m.ExcTag)
	d4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cS = Fn59015(m, W)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(d4)
		m.ExcPending = 1
	}
	goto a
q:
	*I(p.Add(a, v(u(c))+24)) = 2356
	*I(p.Add(a, v(u(c))+20)) = 516888
	d5 = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, u(c))) = d5
	cY = Fn59087(m, am, e, 0, -1, c, c+36)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *I(p.Add(a, v(u(e))+20))
	c1 = Fn58449(m, l0, c+40, c0, e, cY, l2, c+200)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	g = c1
	goto d
Y:
	if G == 0 {
		g = T
		goto d
	}
	goto q
b:
	dq = i(m.ExcTag)
	d6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dr = Fn59015(m, Y)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	{
		m.ExcTag = u(dq)
		m.ExcVals[0] = v(d6)
		m.ExcPending = 1
	}
	goto a
ai:
	q = an
	goto r
s:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn59057(m, x, y)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if a5 != 0 {
		y = a5
		goto aa
	}
	goto ai
ab:
	dL = Fn58056(m, e, a7, l2, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	N = dL
	goto f
}
func Fn59079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bJ, au, c, bK, bL, x, f, W, av, d, n, bM, bN, bO, bP, aw i
	var bQ, bR, bS, bT, ax, bU, bV, X, e, bW, y, bX, bY, ay, az, o i
	var z, bZ, b0, aA, b1, aB, b2, aC, q, aD, b3, Y, A, C, Z, b4 i
	var b5, b6, b7, b8, b9, aE, ca, cb, cc, aF, cd, aG, ce, aH, aa, cf i
	var cg, ch, ci, aI, cj, aJ, ck, aK, D, cl, ab, E, F, cm, cn, co i
	var aL, cp, ac, aM, cq, aN, aO, cr, cs, aP, ct, aQ, cu, aR, G, cv i
	var ad, aS, ae, cw, cx, cy, aT, cz, cA, cB, af, aU, cC, cD, cE, cF i
	var aV, cG, aW, cH, aX, aY, aZ, cI, cJ, a0, cK, a1, cL, cM, K, ag i
	var cN, cO, ah, a2, ai, aj, cP, cQ, a3, cR, cS, ak, cT, r, a4, cU i
	var cV, cW, cX, cY, a5, a6, a7, L, a8, a9, ba, al, am, N, O, an i
	var s, cZ, c0, bb, c1, c2, bc, c3, c4, bd, be, bf, bg, P, c5, c6 i
	var bh, bi, bj, ao, g, c7, c8, c9, bk, da, bl, db, bm, ap, dc, bn i
	var bo, bp, dd, de, bq, br, Q, R, l, df, dg, bs, dh, bt, di, bu i
	var aq, dj, dk, dl, dm, bv, dn, bw, do, bx, S, dp, ar, T, by, U i
	var t, bz, as, dq, dr, ds, dt, du, V, bA, dv, at, bB, bC, dw, dx i
	var dy, w, bD, bE i
	var dz, bF, dA, bG, bH, dB, dC, dD, dE, dF, dG, bI j
	_ = dx
	bJ = m.G0
	au = 64
	c = bJ - au
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l7
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 1))))
	if bK&au == 0 {
		goto n
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l1))+4)) = bL + l3*-15
	if l3 != 0 {
		goto o
	}
	aX = l6
	aY = 16
p:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 40, 1))))
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 41, 1))))
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a1 = cI<<8 | cJ - (a0+-1)&cK
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = a1
	if u(a0+-128) < u(a1) {
		goto a
	}
	cL = Fn66532(m, l1, 4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	if cL != 1 {
		goto a
	}
	K = aX
	ag = aY
h:
	cN = Fn66533(m, l1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	if cN != 0 {
		goto q
	}
	ah = 0
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ai = *I(p.Add(a, v(u(l1))+12))
	aj = (ah - a2) & ai
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 38, 1))))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 39, 1))))
	a3 = aj + a2 - (cP<<9 | cQ<<1) - ai + -8
	if a3 == ah {
		goto r
	}
	base.MemoryFill(m, ai, i(0), a3)
r:
	cR = *I(p.Add(a, u(l1)))
	cS = *I(p.Add(a, v(u(l1))+4))
	ak = Fn59081(m, cR, cS+1, l2, l3, l5, ag, l4, K)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	if ak == 0 {
		w = ah
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a4 = ak - r
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(a4)
	cU = *I(p.Add(a, u(l1)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(base.B2i32(ak != cU))
	cV = i(*H(p.Add(a, v(u(l0))+6)))
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 43, 1))))
	cX = i(*B(p.Add(a, v(u(r))+42)))
	cY = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 64, 2))))
	if cY != 0 {
		goto s
	}
	a5 = 15
t:
	a6 = cV*20 + a4&65535 + (cW|cX<<8&32512+-2)*a5
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if a7 != 0 {
		goto u
	}
	L = 0
v:
	a8 = base.B2i32(u(a6) < u(L))
	if l3 == 0 {
		w = a8
		goto c
	}
	if u(L) <= u(a6) {
		w = a8
		goto c
	}
	a9 = r + (L - l3<<1)
	ba = K
	al = a9
	am = 0
	N = a9 + l3*-13
w:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2+am<<2)), 0, 4)))
	an = 1
	s = *I(p.Add(a, u(l0)))
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 42, 1))))
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 43, 1))))
	bb = 4 - (cZ<<8&32512|c0)<<(uint(an)%32)
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 54, 1))))
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 55, 1))))
	bc = c1<<9 | c2<<(uint(an)%32)
	if 0-bc <= bb {
		ao = an
		goto i
	}
	c3 = 0
	c4 = *I(p.Add(a, k[64]))
	bd = (c4 + -1) & O
	be = i(*B(p.Add(a, v(u(l0))+9)))
	if be != 0 {
		goto x
	}
	bf = c3
y:
	bg = s + bf
	P = bg + bb
z:
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+1)), 0, 1))))
	bh = c5<<8&16128 | c6
	bi = base.B2i32(bd != bh)
	if bd == bh {
		ao = bi
		goto i
	}
	bj = P + 2
	if u(bj) < u(bg-bc) {
		P = bj
		goto z
	}
	ao = bi
i:
	*I(p.Add(a, v(u(c))+36)) = 1341
	*I(p.Add(a, v(u(c))+32)) = 506145
	dB = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = dB
	g = Fn59087(m, O, l4, ba, -1, c+8, c+48)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 47, 1))))
	if c8&4 == 0 {
		ap = l5
		goto A
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	bk = c9 + l5*12
	da = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 16, 4)))
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 2))))
	if db&4095 != 0 {
		goto B
	}
	bm = bl & 32767
C:
	ap = bm
A:
	if ap != 0 {
		goto D
	}
	bn = 0
E:
	bo = O + bn
	bp = al + -13
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 8))) = dC
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(al+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bo+5)), 0, 8))) = dD
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if dd&64 == 0 {
		at = N
		goto j
	}
	de = *I(p.Add(a, v(u(g))+4))
	if de == 0 {
		at = N
		goto j
	}
	bq = g + 12
	br = 0
	Q = br
	R = br
	l = N
F:
	df = i(*B(p.Add(a, v(u(l4))+47)))
	if df&4 == 0 {
		aq = Q
		goto G
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	bs = dg + R
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 16, 4)))
	di = i(*H(p.Add(a, base.MemoryEA(m, v(u(bs+8)), 0, 2))))
	if di&4095 != 0 {
		goto H
	}
	bu = bt & 32767
I:
	aq = bu
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 156
	*I(p.Add(a, v(u(c))+56)) = 340804
	dE = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(c))) = dE
	Fn57954(m, l4, g, aq, c)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(bq+aq<<2)), 0, 4)))
	if dk&1073741824 == 0 {
		V = l
		goto k
	}
	dl = i(*B(p.Add(a, v(u(l4))+47)))
	if dl&4 == 0 {
		S = Q
		goto J
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	bv = dm + R
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 16, 4)))
	do = i(*H(p.Add(a, base.MemoryEA(m, v(u(bv+8)), 0, 2))))
	if do&4095 != 0 {
		goto K
	}
	bx = bw & 32767
L:
	S = bx
J:
	if S != 0 {
		goto M
	}
	ar = 0
N:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bq+S<<2)), 0, 4)))
	if 0 <= T {
		goto O
	}
	U = -1
d:
	t = O + ar + U
	bz = t + -20
	if ao == 0 {
		goto P
	}
	as = l + -20
	dq = *I(p.Add(a, u(l0)))
	dr = i(*H(p.Add(a, v(u(l0))+4)))
	if u(as) < u(dq+dr) {
		goto e
	}
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = dF
	bD = -4
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(l+bD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+bD)), 0, 4))) = ds
	bE = -12
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(l+bE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+bE)), 0, 8))) = dG
	dt = i(*H(p.Add(a, v(u(l0))+6)))
	du = dt + 1
	*H(p.Add(a, v(u(l0))+6)) = h(du)
	V = as
k:
	bA = Q + 1
	dv = *I(p.Add(a, v(u(g))+4))
	if u(bA) < u(dv) {
		Q = bA
		R = R + 12
		l = V
		goto F
	}
	at = V
j:
	bB = 1
	bC = am + bB
	if bC != l3 {
		ba = g
		al = bp
		am = bC
		N = at
		goto w
	}
	w = bB
c:
	m.G0 = c + 64
	return w
e:
	w = 0
	goto c
a:
	dx = Fn66533(m, l1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	goto e
n:
	Fn58989(m, 1471016, 506145, 1147)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	x = l6
	f = 16
	W = 0
Q:
	av = 2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2+W<<(uint(av)%32))), 0, 4)))
	n = d + -5
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = n - bM
	bN = Fn66532(m, l1, av)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	switch bN + 5 {
	case 0, 5:
	default:
		goto a
	case 6:
		goto R
	}
	bS = *I(p.Add(a, v(u(l1))+16))
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, v(u(l1))+12))
	if bT != n {
		X = f
		goto S
	}
	*I(p.Add(a, v(u(l1))+12)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-3)), 0, 1))) = b(f)
	ax = 8
	bU = i(u(f) >> (uint(ax) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))) = b(bU)
	bV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(bV)
	X = f + ax
S:
	*I(p.Add(a, v(u(c))+44)) = 1186
	*I(p.Add(a, v(u(c))+40)) = 506145
	dz = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = dz
	e = Fn59087(m, d, l4, x, -1, c+24, c+48)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	y = e + 8
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if bX&64 == 0 {
		goto T
	}
	bY = *I(p.Add(a, v(u(e))+4))
	if bY != 0 {
		goto U
	}
	af = 0
l:
	aU = 2
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(y+af<<(uint(aU)%32))), 0, 4)))
	cD = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+16)) = d + cC&268435455 - cD
	cE = Fn66532(m, l1, aU)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	aV = cE + 5
	if 6 < u(aV) {
		goto a
	}
	if i(1)<<(uint(aV)%32)&97 == 0 {
		goto a
	}
	cG = *I(p.Add(a, v(u(l1))+16))
	if cG != 0 {
		goto a
	}
	aW = W + 1
	if aW == l3 {
		aX = e
		aY = X
		goto p
	}
	x = e
	f = X
	W = aW
	goto Q
R:
	bP = *I(p.Add(a, v(u(l1))+12))
	if bP != n {
		K = x
		ag = f
		goto h
	}
	*I(p.Add(a, v(u(l1))+12)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-3)), 0, 1))) = b(f)
	aw = 8
	bQ = i(u(f) >> (uint(aw) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))) = b(bQ)
	bR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(bR)
	K = x
	ag = f + aw
	goto h
b:
	return 0
T:
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 47, 1))))
	if cr&4 == 0 {
		G = l5
		goto V
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	aP = cs + l5*12
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 16, 4)))
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 2))))
	if cu&4095 != 0 {
		goto W
	}
	aR = aQ & 32767
X:
	G = aR
V:
	if G != 0 {
		goto Y
	}
	ad = 0
Z:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(y+G<<2+4)), 0, 4)))
	if aS&-1342177280 != 0 {
		goto aa
	}
	if u(aS&268435455-ad) < 13 {
		goto a
	}
aa:
	ae = d + ad
	cw = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+16)) = ae - cw
	cx = Fn66532(m, l1, 2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	aT = cx + 5
	if 6 < u(aT) {
		goto a
	}
	if i(1)<<(uint(aT)%32)&97 == 0 {
		goto a
	}
	cz = *I(p.Add(a, v(u(l1))+16))
	if cz != 0 {
		goto a
	}
	bH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = bH
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+5)), 0, 8))) = bH
	cA = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = cA + 13
	cB = *I(p.Add(a, v(u(e))+4))
	af = cB
	goto l
U:
	ay = e + 12
	az = 0
	o = az
	z = az
ab:
	if l5 != o {
		goto ac
	}
	if l4 == 0 {
		q = l5
		goto m
	}
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 47, 1))))
	if bZ&4 == 0 {
		q = l5
		goto m
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	aA = b0 + l5*12
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 16, 4)))
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 2))))
	if b2&4095 != 0 {
		goto ad
	}
	aC = aB & 32767
ae:
	q = aC
m:
	aD = 0
	if q == aD {
		Y = aD
		goto af
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(e+q<<2)), 8, 4)))
	Y = b3 & 268435455
af:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+q<<2+12)), 0, 4)))
	if 0 <= A {
		goto ag
	}
	C = -1
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = C
	Z = d + Y
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(b4) < 13 {
		goto a
	}
	b5 = Fn59083(m, l4, e, l5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if b5 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+16)) = Z - b7
	b8 = Fn66532(m, l1, 2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	aE = b8 + 5
	if 6 < u(aE) {
		goto a
	}
	if i(1)<<(uint(aE)%32)&97 == 0 {
		goto a
	}
	ca = *I(p.Add(a, v(u(l1))+16))
	if ca != 0 {
		goto a
	}
	bF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = bF
	*J(p.Add(a, base.MemoryEA(m, v(u(Z+5)), 0, 8))) = bF
	aM = 13
ah:
	cq = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = cq + aM
ai:
	aN = o + 1
	aO = *I(p.Add(a, v(u(e))+4))
	if u(aN) < u(aO) {
		o = aN
		z = z + 12
		goto ab
	}
	af = aO
	goto l
ac:
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 47, 1))))
	if cb&4 == 0 {
		aa = o
		goto aj
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	aF = cc + z
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 16, 4)))
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF+8)), 0, 2))))
	if ce&4095 != 0 {
		goto ak
	}
	aH = aG & 32767
al:
	aa = aH
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 156
	*I(p.Add(a, v(u(c))+56)) = 340804
	dA = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = dA
	Fn57954(m, l4, e, aa, c+16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ay+aa<<2)), 0, 4)))
	if cg&1073741824 == 0 {
		goto ai
	}
	ch = i(*B(p.Add(a, v(u(l4))+47)))
	if ch&4 == 0 {
		D = o
		goto am
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	aI = ci + z
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 16, 4)))
	ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI+8)), 0, 2))))
	if ck&4095 != 0 {
		goto an
	}
	aK = aJ & 32767
ao:
	D = aK
am:
	if D != 0 {
		goto ap
	}
	ab = 0
aq:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ay+D<<2)), 0, 4)))
	if 0 <= E {
		goto ar
	}
	F = -1
g:
	cm = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+16)) = d + ab + F - cm + -20
	cn = Fn66532(m, l1, 2)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	aL = cn + 5
	if 6 < u(aL) {
		goto a
	}
	if i(1)<<(uint(aL)%32)&97 == 0 {
		goto a
	}
	cp = *I(p.Add(a, v(u(l1))+16))
	if cp != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l1))+12))
	bG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = bG
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ac+8)), 0, 8))) = bG
	aM = 20
	goto ah
ad:
	aC = i(u(aB) >> 16)
	goto ae
ag:
	if A&536870912 != 0 {
		C = -2
		goto f
	}
	if A&268435456 != 0 {
		C = -5
		goto f
	}
	C = A&268435455 - Y
	goto f
ak:
	aH = i(u(aG) >> 16)
	goto al
an:
	aK = i(u(aJ) >> 16)
	goto ao
ap:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(y+D<<2)), 0, 4)))
	ab = cl & 268435455
	goto aq
ar:
	if E&536870912 != 0 {
		F = -2
		goto g
	}
	if E&268435456 != 0 {
		F = -5
		goto g
	}
	F = E&268435455 - ab
	goto g
W:
	aR = i(u(aQ) >> 16)
	goto X
Y:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(y+G<<2)), 0, 4)))
	ad = cv & 268435455
	goto Z
q:
	Fn58989(m, 0, 506145, 1289)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a5 = 6
	goto t
u:
	L = i(512) << (uint(a7) % 32)
	goto v
x:
	bf = i(512) << (uint(be) % 32)
	goto y
B:
	bm = i(u(bl) >> 16)
	goto C
D:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(g+ap<<2)), 8, 4)))
	bn = dc & 268435455
	goto E
H:
	bu = i(u(bt) >> 16)
	goto I
K:
	bx = i(u(bw) >> 16)
	goto L
M:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(g+8+S<<2)), 0, 4)))
	ar = dp & 268435455
	goto N
O:
	if T&536870912 != 0 {
		U = -2
		goto d
	}
	if T&268435456 != 0 {
		U = -5
		goto d
	}
	by = T&268435455 - ar
	if u(by) < 20 {
		goto e
	}
	U = by
	goto d
P:
	bI = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = bI
	*I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 8))) = bI
	V = l
	goto k
}
func Fn59568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bf, b, bg, bh, bi, bj, aa, P, Q, bk, bl, bm, ab, bn, bo, bp i
	var bq, br, bs, bt, bu, r, bv, bw, bx, by, s, bz, bA, bB, bC, bD i
	var bE, ac, ad, bF, bG, bH, bI, ae, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var t, bR, bS, bT, bU, w, bV, bW, bX, bY, bZ, b0, af, ag, b1, b2 i
	var b3, b4, ah, b5, b6, b7, b8, b9, x, ai, aj, ca, ak, cb, al, cc i
	var cd, ce, cf, cg, y, am, an, ch, ao, ap, aq, ci, cj, ck, cl, cm i
	var ar, R, S, cn, co, cp, z, as, cq, at, T, cr, au, cs, ct, cu i
	var av, cv, A, aw, ax, cw, ay, cx, az, cy, cz, cA, cB, cC, cD, cE i
	var cF, cG, B, cH, cI, cJ, aA, cK, cL, cM, cN, aB, aC, aD, aE, cO i
	var cP, cQ, cR, q, cS, cT, cU, cV, cW, aF, cX, cY, cZ, c0, aG, U i
	var c1, aH, c2, c3, c4, V, c5, aI, c6, c7, c8, W, c9, aJ, da, db i
	var dc, dd, aK, X, Y, de, df, dg, C, aL, dh, di, dj, dk, dl, dm i
	var E, dn, do, dp, aM, dq, dr, ds, dt, aN, aO, Z, du, aP, dv, dw i
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM i
	var dN, dO, dP, dQ, dR, dS, dT, dU, g, dV, dW, aQ, G, dX, h, dY f
	var dZ, aR, H, aS, c, aT, d0, aU, aV, n, aW, d1, l, d2, d3, aX f
	var K, d4, d5, d6, d7, d8, aY, e, aZ, d9, a0, a1, o, a2, ea, eb f
	var ec, ed, a3, a4, a5, L, ee, ef, eg, eh, a6, a7, a8, N, ei, ej d
	var ek, el, a9, ba, bb, O, em, en d
	var bc, eo, bd, ep, be, eq, er, es, et j
	_, _, _ = ca, ch, cw
	bf = m.G0
	b = bf - 48
	m.G0 = b
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, l7)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi < 1 {
		goto u
	}
	aa = 0
	P = aa
	Q = aa
v:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 12, 4)))
	dN = m.T0[bl].(func(*base.Module, i, i) f)(m, l3, Q)
	a = m.M
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(bm+P)), 0, 4))) = dN
	ab = Q + 1
	bn = *I(p.Add(a, u(l7)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, l7)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ab < bp {
		P = P + 4
		Q = ab
		goto v
	}
u:
	br = *I(p.Add(a, u(l7)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, l7)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt < 1 {
		goto w
	}
	r = 0
x:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 4)))
	bx = m.T0[bw].(func(*base.Module, i) i)(m, l4)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx < 1 {
		goto y
	}
	s = 0
z:
	bz = *I(p.Add(a, u(l4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 12, 4)))
	dO = m.T0[bA].(func(*base.Module, i, i) f)(m, l4, s)
	a = m.M
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 16, 4)))
	dP = m.T0[bC].(func(*base.Module, i, i, i) f)(m, l1, s, r)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	ac = bE + r<<2
	dQ = *F(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*F(p.Add(a, u(ac))) = base.F32_add(base.F32_mul(dO, dP), dQ)
	ad = s + 1
	bF = *I(p.Add(a, u(l4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 4)))
	bH = m.T0[bG].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ad < bH {
		s = ad
		goto z
	}
y:
	ae = r + 1
	bJ = *I(p.Add(a, u(l7)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 4)))
	bL = m.T0[bK].(func(*base.Module, i) i)(m, l7)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ae < bL {
		r = ae
		goto x
	}
w:
	bN = *I(p.Add(a, u(l7)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 8, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, l7)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP < 1 {
		goto A
	}
	t = 0
B:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 8, 4)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, l5)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT < 1 {
		goto C
	}
	w = 0
D:
	bV = *I(p.Add(a, u(l5)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 12, 4)))
	dR = m.T0[bW].(func(*base.Module, i, i) f)(m, l5, w)
	a = m.M
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 16, 4)))
	dS = m.T0[bY].(func(*base.Module, i, i, i) f)(m, l2, w, t)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	af = b0 + t<<2
	dT = *F(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*F(p.Add(a, u(af))) = base.F32_add(base.F32_mul(dR, dS), dT)
	ag = w + 1
	b1 = *I(p.Add(a, u(l5)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 4)))
	b3 = m.T0[b2].(func(*base.Module, i) i)(m, l5)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if ag < b3 {
		w = ag
		goto D
	}
C:
	ah = t + 1
	b5 = *I(p.Add(a, u(l7)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, l7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if ah < b7 {
		t = ah
		goto B
	}
A:
	if l0 < 1 {
		goto E
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	x = b9
	ai = l0
F:
	dU = *F(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	g = base.F32_neg(dU)
	aj = i(u(base.I32_reinterpret_f32(g))>>20) & 2047
	if u(aj) < 1067 {
		goto j
	}
	if base.F32_eq(g, math.Float32frombits(u(0xff800000))) != 0 {
		aQ = f(0)
		goto k
	}
	if u(aj) < 2040 {
		goto G
	}
	G = base.F32_add(g, g)
f:
	*F(p.Add(a, u(x))) = base.F32_div(f(1), base.F32_add(G, f(1)))
	ak = ai + -1
	if ak != 0 {
		x = x + 4
		ai = ak
		goto F
	}
E:
	cb = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if al == cb {
		goto H
	}
	cc = 0
	cd = *I(p.Add(a, k[66]))
	m.T0[al].(func(*base.Module, i, i))(m, cd, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto I
	}
H:
	if l0 < 1 {
		goto J
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	y = cg + l0<<2
	am = l0
K:
	dX = *F(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	h = base.F32_neg(dX)
	an = i(u(base.I32_reinterpret_f32(h))>>20) & 2047
	if u(an) < 1067 {
		goto l
	}
	if base.F32_eq(h, math.Float32frombits(u(0xff800000))) != 0 {
		aR = f(0)
		goto m
	}
	if u(an) < 2040 {
		goto L
	}
	H = base.F32_add(h, h)
g:
	*F(p.Add(a, u(y))) = base.F32_div(f(1), base.F32_add(H, f(1)))
	ao = am + -1
	if ao != 0 {
		y = y + 4
		am = ao
		goto K
	}
J:
	ap = 0
	aq = *I(p.Add(a, k[67]))
	if aq == ap {
		goto M
	}
	ci = 0
	cj = *I(p.Add(a, k[66]))
	m.T0[aq].(func(*base.Module, i, i))(m, cj, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto N
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = 11255472
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l0
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	*I(p.Add(a, v(u(b))+40)) = cm + l0<<3
	if l0 < 1 {
		T = ap
		goto O
	}
	ar = 0
	R = ar
	S = ar
P:
	cn = *I(p.Add(a, v(u(b))+32))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 12, 4)))
	aS = m.T0[co].(func(*base.Module, i, i) f)(m, b+32, R)
	a = m.M
	cp = *I(p.Add(a, v(u(b))+40))
	c = base.F32_abs(aS)
	z = base.I32_reinterpret_f32(c)
	if u(z) < 1057791829 {
		goto Q
	}
	if u(z) < 1092616193 {
		goto R
	}
	n = base.F32_add(base.F32_div(f(0), c), f(1))
d:
	if base.I32_reinterpret_f32(aS) < 0 {
		goto S
	}
	aW = n
T:
	*F(p.Add(a, base.MemoryEA(m, v(u(cp+S)), 0, 4))) = aW
	as = R + 1
	cq = *I(p.Add(a, v(u(b))+44))
	if as < cq {
		R = as
		S = S + 4
		goto P
	}
	*I(p.Add(a, v(u(b))+32)) = 11255472
	at = *I(p.Add(a, v(u(b))+36))
	if at == 11206224 {
		goto n
	}
	T = at
O:
	cr = 0
	au = *I(p.Add(a, k[67]))
	if au == cr {
		goto U
	}
	cs = *I(p.Add(a, k[66]))
	m.T0[au].(func(*base.Module, i, i))(m, cs, T)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto V
	}
n:
	av = l0 * 3
	if l0 < 1 {
		goto W
	}
	cv = *I(p.Add(a, v(u(l7))+8))
	A = cv + av<<2
	aw = l0
X:
	d1 = *F(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	l = base.F32_neg(d1)
	ax = i(u(base.I32_reinterpret_f32(l))>>20) & 2047
	if u(ax) < 1067 {
		goto o
	}
	if base.F32_eq(l, math.Float32frombits(u(0xff800000))) != 0 {
		aX = f(0)
		goto p
	}
	if u(ax) < 2040 {
		goto Y
	}
	K = base.F32_add(l, l)
h:
	*F(p.Add(a, u(A))) = base.F32_div(f(1), base.F32_add(K, f(1)))
	ay = aw + -1
	if ay != 0 {
		A = A + 4
		aw = ay
		goto X
	}
W:
	cx = 0
	az = *I(p.Add(a, k[67]))
	if az == cx {
		goto Z
	}
	cy = 0
	cz = *I(p.Add(a, k[66]))
	m.T0[az].(func(*base.Module, i, i))(m, cz, cy)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto aa
	}
Z:
	*I(p.Add(a, v(u(b))+44)) = l0
	cC = *I(p.Add(a, v(u(l7))+8))
	*I(p.Add(a, v(u(b))+40)) = cC + l0<<2
	*I(p.Add(a, v(u(b))+36)) = 0
	*I(p.Add(a, v(u(b))+32)) = 11255472
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 8, 4)))
	cF = m.T0[cE].(func(*base.Module, i) i)(m, l6)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	if cF < 1 {
		goto ab
	}
	B = 0
ac:
	cH = *I(p.Add(a, v(u(b))+32))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 12, 4)))
	d4 = m.T0[cI].(func(*base.Module, i, i) f)(m, b+32, B)
	a = m.M
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4)))
	aA = cJ + B<<2
	d5 = *F(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	*F(p.Add(a, u(aA))) = base.F32_mul(d4, d5)
	cK = *I(p.Add(a, u(l6)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 8, 4)))
	cM = m.T0[cL].(func(*base.Module, i) i)(m, l6)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	aB = B + 1
	if aB < cM {
		B = aB
		goto ac
	}
ab:
	*I(p.Add(a, v(u(b))+28)) = l0
	aC = 0
	*I(p.Add(a, v(u(b))+20)) = aC
	aD = 11255472
	*I(p.Add(a, v(u(b))+16)) = aD
	aE = *I(p.Add(a, v(u(l7))+8))
	*I(p.Add(a, v(u(b))+24)) = aE
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+8)) = aE + l0<<1<<2
	*I(p.Add(a, v(u(b))+4)) = aC
	*I(p.Add(a, u(b))) = aD
	cO = *I(p.Add(a, u(l6)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 8, 4)))
	cQ = m.T0[cP].(func(*base.Module, i) i)(m, l6)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	if cQ < 1 {
		goto ad
	}
	q = 0
ae:
	cS = *I(p.Add(a, v(u(b))+16))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 12, 4)))
	d6 = m.T0[cT].(func(*base.Module, i, i) f)(m, b+16, q)
	a = m.M
	cU = *I(p.Add(a, u(b)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 12, 4)))
	d7 = m.T0[cV].(func(*base.Module, i, i) f)(m, b, q)
	a = m.M
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4)))
	aF = cW + q<<2
	d8 = *F(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*F(p.Add(a, u(aF))) = base.F32_add(base.F32_mul(d6, d7), d8)
	cX = *I(p.Add(a, u(l6)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 8, 4)))
	cZ = m.T0[cY].(func(*base.Module, i) i)(m, l6)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	aG = q + 1
	if aG < cZ {
		q = aG
		goto ae
	}
ad:
	*I(p.Add(a, u(b))) = 11255472
	U = *I(p.Add(a, v(u(b))+4))
	if U == 11206224 {
		goto q
	}
	c1 = 0
	aH = *I(p.Add(a, k[67]))
	if aH == c1 {
		goto af
	}
	c2 = *I(p.Add(a, k[66]))
	m.T0[aH].(func(*base.Module, i, i))(m, c2, U)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto ag
	}
q:
	*I(p.Add(a, v(u(b))+16)) = 11255472
	V = *I(p.Add(a, v(u(b))+20))
	if V == 11206224 {
		goto r
	}
	c5 = 0
	aI = *I(p.Add(a, k[67]))
	if aI == c5 {
		goto ah
	}
	c6 = *I(p.Add(a, k[66]))
	m.T0[aI].(func(*base.Module, i, i))(m, c6, V)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto ai
	}
r:
	*I(p.Add(a, v(u(b))+32)) = 11255472
	W = *I(p.Add(a, v(u(b))+36))
	if W == 11206224 {
		goto s
	}
	c9 = 0
	aJ = *I(p.Add(a, k[67]))
	if aJ == c9 {
		goto aj
	}
	da = *I(p.Add(a, k[66]))
	m.T0[aJ].(func(*base.Module, i, i))(m, da, W)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto ak
	}
s:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	if dd < 1 {
		goto al
	}
	aK = 0
	X = aK
	Y = aK
am:
	de = *I(p.Add(a, u(l6)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 12, 4)))
	aY = m.T0[df].(func(*base.Module, i, i) f)(m, l6, Y)
	a = m.M
	dg = *I(p.Add(a, v(u(l5))+8))
	e = base.F32_abs(aY)
	C = base.I32_reinterpret_f32(e)
	if u(C) < 1057791829 {
		goto an
	}
	if u(C) < 1092616193 {
		goto ao
	}
	o = base.F32_add(base.F32_div(f(0), e), f(1))
e:
	if base.I32_reinterpret_f32(aY) < 0 {
		goto ap
	}
	a2 = o
aq:
	*F(p.Add(a, base.MemoryEA(m, v(u(dg+X)), 0, 4))) = a2
	aL = Y + 1
	dh = *I(p.Add(a, v(u(l5))+12))
	if aL < dh {
		X = X + 4
		Y = aL
		goto am
	}
al:
	*I(p.Add(a, v(u(b))+44)) = l0
	di = *I(p.Add(a, v(u(l7))+8))
	*I(p.Add(a, v(u(b))+40)) = di + av<<2
	*I(p.Add(a, v(u(b))+36)) = 0
	*I(p.Add(a, v(u(b))+32)) = 11255472
	dj = *I(p.Add(a, u(l5)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 8, 4)))
	dl = m.T0[dk].(func(*base.Module, i) i)(m, l5)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto i
	}
	if 0 < dl {
		goto ar
	}
	*I(p.Add(a, v(u(b))+32)) = 11255472
	Z = 0
as:
	du = 0
	aP = *I(p.Add(a, k[67]))
	if aP == du {
		goto at
	}
	dv = *I(p.Add(a, k[66]))
	m.T0[aP].(func(*base.Module, i, i))(m, dv, Z)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto au
	}
t:
	m.G0 = b + 48
	return
a:
	return
k:
	G = aQ
	goto f
j:
	ca = 0
	ec = *D(p.Add(a, base.MemoryEA(m, 0, 11255440, 8)))
	ed = *D(p.Add(a, k[68]))
	a3 = base.F64_mul(ed, base.F64_promote_f32(g))
	a4 = *D(p.Add(a, k[69]))
	a5 = base.F64_add(a3, a4)
	L = base.F64_sub(a3, base.F64_sub(a5, a4))
	ee = *D(p.Add(a, base.MemoryEA(m, 0, 11255448, 8)))
	ef = *D(p.Add(a, base.MemoryEA(m, 0, 11255456, 8)))
	bc = base.I64_reinterpret_f64(a5)
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bc)&31<<3)), 11255136, 8)))
	aQ = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(ec, L), ee), base.F64_mul(L, L)), base.F64_add(base.F64_mul(ef, L), d(1))), base.F64_reinterpret_i64(bc<<47+eo)))
	goto k
G:
	if base.F32_gt(g, f(88.72283)) != 0 {
		dV = Fn59549(m, 0)
		a = m.M
		G = dV
		goto f
	}
	if base.F32_lt(g, f(-103.97208)) == 0 {
		goto j
	}
	dW = Fn59550(m, 0)
	a = m.M
	G = dW
	goto f
I:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	H = aR
	goto g
l:
	ch = 0
	eg = *D(p.Add(a, k[70]))
	eh = *D(p.Add(a, k[68]))
	a6 = base.F64_mul(eh, base.F64_promote_f32(h))
	a7 = *D(p.Add(a, k[69]))
	a8 = base.F64_add(a6, a7)
	N = base.F64_sub(a6, base.F64_sub(a8, a7))
	ei = *D(p.Add(a, k[71]))
	ej = *D(p.Add(a, k[72]))
	bd = base.I64_reinterpret_f64(a8)
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bd)&31<<3)), 11255136, 8)))
	aR = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eg, N), ei), base.F64_mul(N, N)), base.F64_add(base.F64_mul(ej, N), d(1))), base.F64_reinterpret_i64(bd<<47+ep)))
	goto m
L:
	if base.F32_gt(h, f(88.72283)) != 0 {
		dY = Fn59549(m, 0)
		a = m.M
		H = dY
		goto g
	}
	if base.F32_lt(h, f(-103.97208)) == 0 {
		goto l
	}
	dZ = Fn59550(m, 0)
	a = m.M
	H = dZ
	goto g
N:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if u(z) < 1048757625 {
		goto av
	}
	aU = Fn59552(m, base.F32_add(c, c))
	a = m.M
	n = base.F32_div(aU, base.F32_add(aU, f(2)))
	goto d
R:
	aT = f(2)
	d0 = Fn59552(m, base.F32_add(c, c))
	a = m.M
	n = base.F32_sub(f(1), base.F32_div(aT, base.F32_add(d0, aT)))
	goto d
av:
	if u(z) < 8388608 {
		n = c
		goto d
	}
	aV = Fn59552(m, base.F32_mul(c, f(-2)))
	a = m.M
	n = base.F32_div(base.F32_neg(aV), base.F32_add(aV, f(2)))
	goto d
S:
	aW = base.F32_neg(n)
	goto T
U:
	Fn9058(m, T)
	a = m.M
	goto n
V:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = aX
	goto h
o:
	cw = 0
	ek = *D(p.Add(a, k[70]))
	el = *D(p.Add(a, k[68]))
	a9 = base.F64_mul(el, base.F64_promote_f32(l))
	ba = *D(p.Add(a, k[69]))
	bb = base.F64_add(a9, ba)
	O = base.F64_sub(a9, base.F64_sub(bb, ba))
	em = *D(p.Add(a, k[71]))
	en = *D(p.Add(a, k[72]))
	be = base.I64_reinterpret_f64(bb)
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(be)&31<<3)), 11255136, 8)))
	aX = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(ek, O), em), base.F64_mul(O, O)), base.F64_add(base.F64_mul(en, O), d(1))), base.F64_reinterpret_i64(be<<47+eq)))
	goto p
Y:
	if base.F32_gt(l, f(88.72283)) != 0 {
		d2 = Fn59549(m, 0)
		a = m.M
		K = d2
		goto h
	}
	if base.F32_lt(l, f(-103.97208)) == 0 {
		goto o
	}
	d3 = Fn59550(m, 0)
	a = m.M
	K = d3
	goto h
aa:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dJ = i(m.ExcTag)
	et = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 11255472
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	Fn59310(m, dK)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto aw
	}
	{
		m.ExcTag = u(dJ)
		m.ExcVals[0] = v(et)
		m.ExcPending = 1
	}
	goto a
b:
	dC = i(m.ExcTag)
	es = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11255472
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn59310(m, dD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto ax
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11255472
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59310(m, dG)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto ay
	}
	{
		m.ExcTag = u(dC)
		m.ExcVals[0] = v(es)
		m.ExcPending = 1
	}
	goto c
af:
	Fn9058(m, U)
	a = m.M
	goto q
ag:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn9058(m, V)
	a = m.M
	goto r
ai:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn9058(m, W)
	a = m.M
	goto s
ak:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if u(C) < 1048757625 {
		goto az
	}
	a0 = Fn59552(m, base.F32_add(e, e))
	a = m.M
	o = base.F32_div(a0, base.F32_add(a0, f(2)))
	goto e
ao:
	aZ = f(2)
	d9 = Fn59552(m, base.F32_add(e, e))
	a = m.M
	o = base.F32_sub(f(1), base.F32_div(aZ, base.F32_add(d9, aZ)))
	goto e
az:
	if u(C) < 8388608 {
		o = e
		goto e
	}
	a1 = Fn59552(m, base.F32_mul(e, f(-2)))
	a = m.M
	o = base.F32_div(base.F32_neg(a1), base.F32_add(a1, f(2)))
	goto e
ap:
	a2 = base.F32_neg(o)
	goto aq
i:
	dy = i(m.ExcTag)
	er = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 11255472
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	Fn59310(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto aA
	}
	{
		m.ExcTag = u(dy)
		m.ExcVals[0] = v(er)
		m.ExcPending = 1
	}
	goto a
ar:
	E = 0
aB:
	dn = *I(p.Add(a, v(u(b))+32))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 12, 4)))
	ea = m.T0[do].(func(*base.Module, i, i) f)(m, b+32, E)
	a = m.M
	dp = *I(p.Add(a, v(u(l5))+8))
	aM = dp + E<<2
	eb = *F(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	*F(p.Add(a, u(aM))) = base.F32_mul(ea, eb)
	dq = *I(p.Add(a, u(l5)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 8, 4)))
	ds = m.T0[dr].(func(*base.Module, i) i)(m, l5)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto i
	}
	aN = E + 1
	if aN < ds {
		E = aN
		goto aB
	}
	*I(p.Add(a, v(u(b))+32)) = 11255472
	aO = *I(p.Add(a, v(u(b))+36))
	if aO == 11206224 {
		goto t
	}
	Z = aO
	goto as
at:
	Fn9058(m, Z)
	a = m.M
	goto t
au:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
