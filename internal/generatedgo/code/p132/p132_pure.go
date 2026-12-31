package p132

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p131"
	"sync/atomic"
	p "unsafe"
)

func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, Z, h, k, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var l, am, an, n, ao, ap, aq, ar, o, as, at, e, au, av, aw, ax i
	var ay, az, aA, aB, aC, q, aD, r, aE, s, aF, aG, t, w, x, y i
	var z, aH, aI, A, C, D, E, F, aJ, aK, G, H, K, L, N, aL i
	var aM, aN, aO, f, aP, g, aQ, aR, aS, aT, aU, aV, aW, aX, O, P i
	var aY, Q, aZ, a0, R, a1, S, a2, a3, a4, a5, a6, T, a7, a8, a9 i
	var V, ba, W, bb, bc, X, bd, Y, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, d, bp, bq, br, bs, bt j
	_ = aw
	c = Fn3731(m, 3776, 531362, 737)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	h = c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = h
	k = 0
	aa = Fn258(m, c, l0, l2, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto i
	}
	Fn3734(m, c, 531362, 745)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	W = k
j:
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 531362, 966, 77222)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 20, 524308, X, X)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Y = W
k:
	Fn263(m, Y)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
f:
	return 0
a:
	return 0
g:
	h = l1
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2312)), 0, 4))) = c
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1984, 8))) = bf
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4)))
	*I(p.Add(a, v(u(c))+976)) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ae != ag {
		goto l
	}
	bg = *J(p.Add(a, v(u(l0))+204))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1996, 8))) = bg
l:
	ah = *I(p.Add(a, v(u(l0))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1992, 4))) = ah
	ai = *I(p.Add(a, v(u(l0))+212))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2004, 4))) = ai
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3708, 8))) = bh
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3720, 4))) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4)))
	*I(p.Add(a, v(u(c))+2288)) = ak
	al = *I(p.Add(a, v(u(l0))+16))
	l = Fn4777(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+992)) = l
	if l == 0 {
		goto m
	}
	an = *I(p.Add(a, v(u(l0))+216))
	n = Fn185(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1768)) = n
	if n == 0 {
		goto c
	}
	ap = *I(p.Add(a, v(u(l0))+224))
	*I(p.Add(a, v(u(c))+2348)) = ap
	bi = *J(p.Add(a, v(u(l0))+228))
	*J(p.Add(a, v(u(c))+928)) = bi
	aq = *I(p.Add(a, v(u(l0))+236))
	*I(p.Add(a, v(u(c))+1936)) = aq
	ar = *I(p.Add(a, v(u(l0))+488))
	*I(p.Add(a, v(u(c))+2308)) = ar
	bj = *J(p.Add(a, v(u(l0))+508))
	*J(p.Add(a, v(u(c))+2384)) = bj
	bk = *J(p.Add(a, v(u(l0))+516))
	*J(p.Add(a, v(u(c))+2392)) = bk
	o = *I(p.Add(a, v(u(l0))+240))
	*I(p.Add(a, v(u(c))+1844)) = o
	if 32 < u(o) {
		goto b
	}
	bl = *J(p.Add(a, v(u(l0))+244))
	*J(p.Add(a, v(u(c))+1848)) = bl
	as = *I(p.Add(a, v(u(l0))+276))
	*I(p.Add(a, v(u(c))+1940)) = as
	at = *I(p.Add(a, v(u(l0))+280))
	*I(p.Add(a, v(u(c))+1896)) = at
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0+268)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1872)), 0, 8))) = bm
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l0+260)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1864)), 0, 8))) = bn
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l0+252)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1856)), 0, 8))) = bo
	e = Fn5521(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+940)) = e
	if e == 0 {
		goto n
	}
	av = *I(p.Add(a, v(u(l0))+284))
	aw = Fn5524(m, e, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, v(u(c))+2060)) = d
	*J(p.Add(a, v(u(c))+2084)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2092)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2100)), 0, 8))) = d
	ay = *I(p.Add(a, v(u(l0))+288))
	*I(p.Add(a, v(u(c))+68)) = ay
	az = i(*B(p.Add(a, v(u(l0))+376)))
	*B(p.Add(a, v(u(c))+2224)) = b(az)
	bp = *J(p.Add(a, v(u(l0))+292))
	*J(p.Add(a, v(u(c))+2016)) = bp
	aA = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(c))+2024)) = aA
	aB = *I(p.Add(a, v(u(l0))+304))
	*I(p.Add(a, v(u(c))+2344)) = aB
	aC = *I(p.Add(a, v(u(l0))+372))
	*I(p.Add(a, v(u(c))+2072)) = aC
	q = 1
	aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(q)))
	if aD < q {
		goto b
	}
	*I(p.Add(a, v(u(c))+2264)) = l0
	r = *I(p.Add(a, v(u(l0))+384))
	if r == 0 {
		goto d
	}
	aE = *I(p.Add(a, v(u(l0))+380))
	s = Fn3750(m, r, aE, 531362, 833)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2116)) = s
	if s != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+2112)) = 0
b:
	Y = c
	goto k
c:
	W = c
	goto j
p:
	*I(p.Add(a, v(u(c))+2152)) = 0
	goto b
q:
	*I(p.Add(a, v(u(c))+2144)) = 0
	goto b
r:
	*I(p.Add(a, v(u(c))+2128)) = 0
	goto b
n:
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 531362, 963, 77222)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 20, 524301, V, V)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
m:
	Fn2571(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn2573(m, 531362, 960, 77222)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 20, 524303, T, T)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
d:
	t = *I(p.Add(a, v(u(l0))+392))
	if t == 0 {
		goto s
	}
	w = *I(p.Add(a, v(u(l0))+388))
	x = 1
	if u(x) < u(w) {
		goto t
	}
	y = x
u:
	z = Fn3750(m, t, y<<1, 531362, 848)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2132)) = z
	if z == 0 {
		goto r
	}
	aI = *I(p.Add(a, v(u(l0))+388))
	*I(p.Add(a, v(u(c))+2128)) = aI
s:
	A = *I(p.Add(a, v(u(l0))+400))
	if A == 0 {
		goto v
	}
	C = *I(p.Add(a, v(u(l0))+396))
	D = 1
	if u(D) < u(C) {
		goto w
	}
	E = D
x:
	F = Fn3750(m, A, E<<1, 531362, 863)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2148)) = F
	if F == 0 {
		goto q
	}
	aK = *I(p.Add(a, v(u(l0))+396))
	*I(p.Add(a, v(u(c))+2144)) = aK
v:
	G = *I(p.Add(a, v(u(l0))+408))
	if G == 0 {
		goto y
	}
	H = *I(p.Add(a, v(u(l0))+404))
	K = 1
	if u(K) < u(H) {
		goto z
	}
	L = K
A:
	N = Fn3750(m, G, L<<2, 531362, 878)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2156)) = N
	if N == 0 {
		goto p
	}
	aM = *I(p.Add(a, v(u(l0))+404))
	*I(p.Add(a, v(u(c))+2152)) = aM
y:
	aN = *I(p.Add(a, v(u(l0))+420))
	if aN == 0 {
		goto e
	}
	aO = *I(p.Add(a, v(u(l0))+424))
	f = Fn3730(m, aO, 531362, 891)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2180)) = f
	if f != 0 {
		goto B
	}
	*I(p.Add(a, v(u(c))+2184)) = 0
	goto b
o:
	aG = *I(p.Add(a, v(u(l0))+380))
	*I(p.Add(a, v(u(c))+2112)) = aG
	goto d
t:
	y = w
	goto u
w:
	E = C
	goto x
z:
	L = H
	goto A
e:
	*J(p.Add(a, v(u(c))+1964)) = 0
	*I(p.Add(a, v(u(c))+2280)) = -1
	bq = *J(p.Add(a, v(u(l0))+124))
	*J(p.Add(a, v(u(c))+3688)) = bq
	br = *J(p.Add(a, v(u(l0))+540))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3736, 8))) = br
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto c
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	*I(p.Add(a, v(u(c))+60)) = base.B2i32(aU != 38)
	aV = *I(p.Add(a, v(u(l2))+24))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto c
	}
	O = 0
	*I(p.Add(a, v(u(c))+3696)) = O
	bs = *J(p.Add(a, v(u(l0))+460))
	*J(p.Add(a, v(u(c))+1956)) = bs
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3744, 8))) = bt
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	if P == O {
		goto C
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 4)))
	Q = Fn3750(m, P, aY, 531362, 938)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3760, 4))) = Q
	if Q == 0 {
		goto c
	}
	a0 = *I(p.Add(a, v(u(l0))+888))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3764, 4))) = a0
C:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 892, 4)))
	if R == 0 {
		goto D
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 4)))
	S = Fn3750(m, R, a1, 531362, 945)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3768, 4))) = S
	if S == 0 {
		goto c
	}
	a3 = *I(p.Add(a, v(u(l0))+896))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3772, 4))) = a3
D:
	a4 = *I(p.Add(a, v(u(l0))+860))
	*I(p.Add(a, v(u(c))+184)) = a4 + 9
	return c
B:
	g = *I(p.Add(a, v(u(l0))+424))
	if g == 0 {
		goto E
	}
	aQ = *I(p.Add(a, v(u(l0))+420))
	base.MemoryCopy(m, f, aQ, g)
E:
	*I(p.Add(a, v(u(c))+2184)) = g
	goto e
}
func Fn9533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var C u
	a := m.M
	var f, a4, d, D, a5, a6, ag, g, a7, ah, o, a8, ai, a9, E, ba i
	var bb, F, bc, bd, G, be, bf, aj, ak, al, am, an, bg, ao, bh, ap i
	var q, aq, bi, bj, ar, as, r, h, l, H, K, bk, at, s, au, bl i
	var av, aw, L, ax, bm, bn, ay, t, N, az, bo, O, P, w, aA, bp i
	var Q, aB, x, R, S, aC, bq, br, T, aD, V, aE, aF, W, X, aG i
	var y, Y, aH, Z, aI, aJ, aK, c, bs, aL, bt, bu, aM, e, aN, aO i
	var bv, bw, bx, aa, ab, aP, n, by, aQ, aR, bz, bA, bB, bC, bD, bE i
	var aS, ac, bF, bG, bH, bI, ad, bJ, aT, aU, bK, bL, bM, bN, aV, bO i
	var ae, aW, bP, bQ, bR, aX, aY, bS, z, bT, aZ, bU, a0, bV, bW, bX i
	var bY, A, a1, bZ, a2, b0, af i
	var a3, b1, b2, b3 j
	_, _, _, _, _, _, _, _, _, _, _, _ = bi, bj, bB, bE, bH, bK, bL, bN, bQ, bU, bV, b0
	f = 0
	a3 = 0
	a4 = m.G0
	d = a4 - 48
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = a3
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = f
	*I(p.Add(a, v(u(d))+40)) = f
	*I(p.Add(a, v(u(d))+36)) = f
	*I(p.Add(a, v(u(d))+32)) = f
	*J(p.Add(a, v(u(d))+8)) = a3
	D = m.G3
	a5 = m.G2
	a6 = m.G1
	ag = a6 + 376
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643456, 1))))
	if a7 != 0 {
		goto n
	}
	Fn9501(m, 17689320)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, 17689324, 0, 4)))
	if ah == 0 {
		goto o
	}
	o = ah
p:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	if -1 < a8 {
		goto q
	}
	*I(p.Add(a, v(u(o))+72)) = 0
q:
	ai = *I(p.Add(a, v(u(o))+52))
	if ai != 0 {
		o = ai
		goto p
	}
o:
	Fn9502(m, 17689320)
	a = m.M
	a9 = 0
	E = *I(p.Add(a, k[0]))
	if E == a9 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	if -1 < ba {
		goto b
	}
	*I(p.Add(a, v(u(E))+72)) = 0
b:
	bb = 0
	F = *I(p.Add(a, k[1]))
	if F == bb {
		goto c
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if -1 < bc {
		goto c
	}
	*I(p.Add(a, v(u(F))+72)) = 0
c:
	bd = 0
	G = *I(p.Add(a, k[2]))
	if G == bd {
		goto d
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	if -1 < be {
		goto d
	}
	*I(p.Add(a, v(u(G))+72)) = 0
d:
	bf = 1
	*B(p.Add(a, k[3])) = b(bf)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4))) = 17691456
n:
	aj = 0
	ak = l1 + 1
	if u(ak) < 2 {
		ap = f
		q = aj
		aq = aj
		goto r
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(d))+44)) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(d))+40)) = am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(d))+36)) = an
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(d))+32)) = bg
	ao = 24
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+ao)), 0, 4))) = bh
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l1+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = b1
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = b2
	ap = am
	q = an
	aq = al
r:
	bi = Fn9558(m, 17691416)
	a = m.M
	if 1 < u(ak) {
		r = ap
		h = aq
		goto s
	}
	bj = 0
	ar = *I(p.Add(a, k[4]))
	*I(p.Add(a, v(u(d))+44)) = ar
	as = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(d))+40)) = as
	r = as
	h = ar
s:
	l = a5 + D
	if q == 0 {
		goto t
	}
	H = q - h
	K = q & -16
	bk = *I(p.Add(a, k[6]))
	at = l + bk
	s = at + 128
	if 2047 < u(s) {
		goto u
	}
	if u(s) < u(i(u(h)>>3)) {
		goto v
	}
u:
	O = H
	P = K
	w = (at + 4223) & -4096
e:
	aA = Fn9055(m, w)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	if aA == 0 {
		goto g
	}
	Q = 0
	aB = O
	x = P
	R = w
	S = aA
w:
	aC = S + Q
	bq = 0
	br = *I(p.Add(a, k[6]))
	T = aC + R - br
	aD = *I(p.Add(a, k[6]))
	if aD == bq {
		goto x
	}
	base.MemoryFill(m, T, i(0), aD)
x:
	V = T + -128
	base.MemoryFill(m, V, i(0), i(128))
	if x != 0 {
		goto y
	}
	aE = aC
z:
	if x != 0 {
		goto A
	}
	aF = V - l
B:
	W = Q
	X = aE
	aG = R
	y = aF
	Y = S
	aH = T
	Z = V
	aI = 0 - l
C:
	aJ = Z + 4
	aK = 3
	c = aJ + (0-aJ&aK)*124
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = W
	*I(p.Add(a, v(u(c))+52)) = y - X
	*I(p.Add(a, v(u(c))+48)) = y
	*I(p.Add(a, v(u(c))+44)) = aG
	*I(p.Add(a, v(u(c))+40)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 17643464
	*I(p.Add(a, v(u(c))+68)) = aH
	*I(p.Add(a, u(c))) = c
	bs = *I(p.Add(a, v(u(d))+32))
	if bs != 0 {
		goto D
	}
	aL = 2
E:
	*I(p.Add(a, v(u(c))+28)) = aL
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = bt
	bu = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, v(u(c))+12)) = bu
	*I(p.Add(a, v(u(c))+72)) = c + 72
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = 0
	*J(p.Add(a, v(u(c))+108)) = b3
	aM = y + -64
	e = aM & -4
	aN = e - X
	*I(p.Add(a, v(u(c))+52)) = aN
	aO = aM & -16
	*I(p.Add(a, v(u(c))+48)) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l3
	*I(p.Add(a, v(u(e))+8)) = l2
	*I(p.Add(a, u(e))) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4))) = W
	*I(p.Add(a, v(u(e))+56)) = aN
	*I(p.Add(a, v(u(e))+16)) = c
	bv = 0
	*I(p.Add(a, v(u(e))+4)) = (Z + aI + D) & (bv - D)
	bw = *I(p.Add(a, k[7]))
	bx = *I(p.Add(a, u(ag)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 20, 4)))
	if bw == aa {
		goto F
	}
	ab = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ab, i(17643168), 4))), base.Ui32(ab), base.Ui32(aa)))
	if aP == ab {
		goto h
	}
	n = aP
G:
	by = 17643168
	aQ = 17691452
	aR = -100
H:
	bz = *I(p.Add(a, base.MemoryEA(m, 17691452, 0, 4)))
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, 17643168, 0, 4)))
	if bA != n {
		goto i
	}
	bB = base.AtomicFence(m)
	bC = *I(p.Add(a, k[8]))
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, k[7]))
	if bD != n {
		goto i
	}
	bE = base.AtomicFence(m)
	aS = aR + 2
	if aS != 0 {
		aR = aS
		goto H
	}
a:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	ac = *I(p.Add(a, k[8]))
	bF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aQ, i(0), 4))), base.Ui32(ac), base.Ui32(ac+1)))
	if ac != bF {
		goto a
	}
	bG = *I(p.Add(a, base.MemoryEA(m, 17643168, 0, 4)))
	if bG != n {
		goto j
	}
I:
	bH = Fn9367(m, by, 0, n, -1)
	a = m.M
	bI = *I(p.Add(a, k[7]))
	if bI == n {
		goto I
	}
j:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	ad = *I(p.Add(a, k[8]))
	bJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aQ, i(0), 4))), base.Ui32(ad), base.Ui32(ad+-1)))
	if ad != bJ {
		goto j
	}
i:
	aT = 0
	aU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aT, i(17643168), 4))), base.Ui32(aT), base.Ui32(aa)))
	if aU != 0 {
		n = aU
		goto G
	}
h:
	bN = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 17643460, 4)))
	*I(p.Add(a, k[9])) = aV + 1
	if aV != 0 {
		goto J
	}
	bO = 1
	*B(p.Add(a, k[10])) = b(bO)
J:
	ae = Fn9525(m, e)
	a = m.M
	if ae < 0 {
		goto K
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(ae))
	*I(p.Add(a, v(u(c))+4)) = g
	aW = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4))) = c
	*I(p.Add(a, v(u(c))+8)) = aW
	bP = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4))) = c
	z = ae
k:
	bT = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	if aZ == bT {
		goto L
	}
	*I(p.Add(a, k[11])) = aZ + -1
l:
	b0 = Fn9562(m, 17691416)
	a = m.M
	if -1 < z {
		goto M
	}
	Fn9058(m, Y)
	a = m.M
	af = 0 - z
m:
	m.G0 = d + 48
	return af
F:
	bL = 0
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	*I(p.Add(a, k[11])) = bM + 1
	goto h
g:
	bK = Fn9562(m, 17691416)
	a = m.M
	af = 6
	goto m
N:
	O = H
	P = L
	w = h
	goto e
t:
	bm = 0
	bn = *I(p.Add(a, k[6]))
	ay = -4096
	t = (r + 4095) & ay
	N = (l+h+bn+4223)&ay + t
	if t != 0 {
		goto O
	}
	O = r
	P = bm
	w = N
	goto e
v:
	au = 0
	bl = *I(p.Add(a, k[6]))
	av = K - bl
	aw = av + -128
	L = aw - l
	if s == au {
		goto P
	}
	base.MemoryFill(m, L, i(0), s)
P:
	if K == 0 {
		goto N
	}
	ax = 0
	W = au
	X = H
	aG = h
	y = L
	Y = ax
	aH = av
	Z = aw
	aI = ax - l
	goto C
O:
	az = Fn9055(m, N+t<<1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto f
	}
	if az == 0 {
		goto g
	}
	Q = t
	aB = r
	x = 0
	R = N
	S = az
	goto w
f:
	return 0
y:
	aE = aB
	goto z
A:
	aF = x
	goto B
D:
	aL = aK
	goto E
K:
	bQ = 0
	bR = *I(p.Add(a, k[9]))
	aX = bR + -1
	*I(p.Add(a, k[9])) = aX
	aY = -6
	if aX != 0 {
		z = aY
		goto k
	}
	bS = 0
	*B(p.Add(a, k[10])) = b(bS)
	z = aY
	goto k
L:
	bU = base.AtomicFence(m)
	a0 = 0
	*I(p.Add(a, k[7])) = a0
	bV = base.AtomicFence(m)
	bW = *I(p.Add(a, base.MemoryEA(m, 0, 17691452, 4)))
	if bW == a0 {
		goto l
	}
	bX = 0
	bY = m.G0
	A = bY - 16
	m.G0 = A
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 15, 1))) = b(bX)
	a1 = 1
Q:
	bZ = Fn9158(m, 17643168, A+15)
	a = m.M
	if bZ != 0 {
		goto R
	}
	a2 = a1 + -1
	if a2 != 0 {
		a1 = a2
		goto Q
	}
R:
	m.G0 = A + 16
	goto l
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	af = 0
	goto m
}
func Fn12243(m *base.Module, l0 int32) int64 {
	a := m.M
	var aM, c, aN, X, aO, aP, aQ, aR, aS, Y, aT, aU, aV, Z, aW, e i
	var aX, aY, aZ, a0, r, a1, s, aa, ab, a2, A, w, ac, ad, ae, a3 i
	var a4, a5, a6, N, a7, g, a8, af, a9, ba, ag, bb, O, ah, ai, bc i
	var bd, be, bf, bg, C, bh, aj, bi, n, bj, l, ak, bk, o, bl, al i
	var am, D, x, bm, P, E, an, bn, Q, R, bo, T, ao, bp, ap, bq i
	var aq, br, ar, as, y, d, bs, at, bt, bu, U, au, av, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, aw, bJ, ax, ay, az i
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, q, bU, t, G, aA, aB i
	var V, bV, aC, K, aD, bW, W, bX, bY, bZ, b0, b1, b2, aE i
	var aF, aG, aH, aI, b3, b4, b5, b6, b7, aJ, z, L j
	var aK, aL f
	_ = bB
	aM = m.G0
	c = aM - 656
	m.G0 = c
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 144, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, X, l0+160)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *I(p.Add(a, v(u(l0))+116))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 132, 4)))
	aF = m.T0[aU].(func(*base.Module, i) j)(m, Y)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	Z = 1
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	aW = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aW+384)), 0, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6321, 1))))
	if aX != Z {
		goto q
	}
	aY = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aY)
	L = 1
e:
	m.G0 = c + 656
	return L
b:
	return 0
q:
	aZ = Fn12244(m, c+448, aQ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		L = 0
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = 0
	base.MemoryFill(m, c+24, i(0), i(413))
	r = c + 44
	a1 = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))) = b(a1)
	s = 0
r:
	aa = r + s
	if s == 192 {
		goto s
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[12]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+7)), 0, 1))) = b(ab)
	if ab != 0 {
		s = s + 1
		goto r
	}
t:
	*H(p.Add(a, v(u(r))+2)) = h(s)
	A = 0
	w = s + 8
u:
	ac = r + w
	if A == 192 {
		goto v
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+448+A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(ad)
	ae = 1
	if ad != 0 {
		A = A + ae
		w = w + ae
		goto u
	}
w:
	a4 = w + -5
	*H(p.Add(a, u(r))) = h(a4)
	a5 = i(*H(p.Add(a, v(u(r))+2)))
	a6 = w - a5 + -8
	*H(p.Add(a, v(u(r))+4)) = h(a6)
	*I(p.Add(a, v(u(c))+444)) = 5503
	*I(p.Add(a, v(u(c))+440)) = 517868
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, v(u(c))+24)) = 8589934602
	aE = e + i(k[13])
	N = e + 4376
	a7 = i(*H(p.Add(a, v(u(c))+44)))
	g = Fn9782(m, c+12, c+50, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	af = Fn12246(m, N, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if af == 0 {
		goto x
	}
	ba = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ba)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	*I(p.Add(a, v(u(ag))+4)) = bb + 1
	z = 1
f:
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < b0 {
		L = z
		goto e
	}
	b1 = *I(p.Add(a, u(g)))
	b2 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
	L = z
	goto e
s:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+7)), 0, 1))) = b(a2)
	goto t
v:
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(a3)
	goto w
x:
	aG = 2147483647
	if v(aF) < v(aG) {
		goto y
	}
	aH = aG
z:
	O = 0
	*B(p.Add(a, v(u(c))+8)) = b(O)
	*I(p.Add(a, u(c))) = 9912496
	*I(p.Add(a, v(u(c))+4)) = O
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6944, 4)))
	if ah == O {
		goto A
	}
	*I(p.Add(a, v(u(c))+4)) = ah
A:
	*I(p.Add(a, v(u(e))+v(k[14]))) = c
	ai = e + 776
	bc = Fn15017(m, ai, c+24, aH)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, v(u(e))+v(k[14])))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 4)))
	*I(p.Add(a, v(u(e))+v(k[14]))) = bf
	if bc == 0 {
		goto B
	}
	aI = 0
	bg = i(*B(p.Add(a, v(u(c))+8)))
	if bg != 0 {
		aJ = aI
		goto h
	}
	z = aI
	goto f
y:
	aH = aF
	goto z
h:
	bZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(bZ)
	z = aJ
	goto f
i:
	aJ = 1
	goto h
c:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aB = aA + G<<2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if V != 0 {
		goto C
	}
	bV = *I(p.Add(a, v(u(e))+v(k[15])))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = bV
	*I(p.Add(a, v(u(e))+v(k[15]))) = d
	*I(p.Add(a, u(aB))) = e + 4388
	aC = *I(p.Add(a, u(d)))
	if aC == 0 {
		goto j
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	aD = t + -1
	if t&aD != 0 {
		goto D
	}
	W = K & aD
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+W<<2)), 0, 4))) = d
j:
	bY = *I(p.Add(a, v(u(e))+v(k[16])))
	*I(p.Add(a, v(u(e))+v(k[16]))) = bY + 1
	goto i
E:
	q = *I(p.Add(a, v(u(e))+v(k[17])))
	if q&(q+-1) != 0 {
		goto F
	}
	t = q
	G = (q + -1) & n
	goto c
a:
	bQ = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bR {
		goto G
	}
	bS = *I(p.Add(a, u(g)))
	bT = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto b
B:
	C = Fn52206(m, 8, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(c))+40))
	if C != 0 {
		goto H
	}
	Fn15025(m, ai, 2, aj)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = 0
	goto f
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 1
	*I(p.Add(a, u(C))) = aj
	n = Fn12247(m, N, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(e))+v(k[17])))
	if l != 0 {
		goto I
	}
	y = 0
d:
	d = Fn52206(m, 24, 1040)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if d != 0 {
		goto J
	}
	at = Fn9036(m, 4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 9706628
	Fn9040(m, at, 9706744, 3542)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ak = base.I32_popcnt(l)
	if 1 < u(ak) {
		goto K
	}
	o = (l + -1) & n
l:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bl+o<<2)), 0, 4)))
	if al == 0 {
		y = o
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if am == 0 {
		y = o
		goto d
	}
	D = am
L:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if x == n {
		goto M
	}
	if 1 < u(ak) {
		goto N
	}
	P = x & (l + -1)
m:
	if P == o {
		goto n
	}
	y = o
	goto d
K:
	if u(n) < u(l) {
		o = n
		goto l
	}
	bk = base.I32_rem_u_s(n, l)
	o = bk
	goto l
O:
	y = o
	goto d
n:
	as = *I(p.Add(a, u(D)))
	if as != 0 {
		D = as
		goto L
	}
	goto O
M:
	E = D + 8
	an = 0
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if Q < an {
		goto P
	}
	R = Q
Q:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if T < 0 {
		goto R
	}
	ao = T
S:
	if R != ao {
		ar = an
		goto T
	}
	bp = *I(p.Add(a, u(E)))
	if Q < 0 {
		goto U
	}
	ap = E
V:
	bq = *I(p.Add(a, u(g)))
	if T < 0 {
		goto W
	}
	aq = g
X:
	br = Fn9463(m, ap, aq, R)
	a = m.M
	ar = base.B2i32(br == 0)
T:
	if ar != 0 {
		goto i
	}
	goto n
N:
	if u(x) < u(l) {
		P = x
		goto m
	}
	bm = base.I32_rem_u_s(x, l)
	P = bm
	goto m
P:
	R = bn
	goto Q
R:
	ao = bo
	goto S
U:
	ap = bp
	goto V
W:
	aq = bq
	goto X
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	U = 0
	*I(p.Add(a, u(d))) = U
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 1))) = b(U)
	*I(p.Add(a, v(u(c))+644)) = d
	*I(p.Add(a, v(u(c))+648)) = e + 4392
	au = d + 8
	av = c + 648
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if bv < U {
		goto Y
	}
	b3 = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = b3
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = bw
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = C
aa:
	aK = *F(p.Add(a, base.MemoryEA(m, v(u(e)), 4400, 4)))
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 1))) = b(aw)
	bJ = *I(p.Add(a, v(u(e))+v(k[16])))
	aL = base.F32_convert_i32_u(bJ + aw)
	if l == 0 {
		goto ab
	}
	if base.F32_lt(base.F32_mul(aK, base.F32_convert_i32_u(l)), aL) == 0 {
		t = l
		G = y
		goto c
	}
ab:
	ax = l<<1 | (base.B2i32(u(l) < 3) | base.B2i32(l&(l+-1) != 0))
	ay = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aL, aK)))
	if u(ay) < u(ax) {
		goto ac
	}
	az = ay
ad:
	Fn12250(m, N, az)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto ae
	}
	goto E
Y:
	bx = *I(p.Add(a, u(g)))
	by = *I(p.Add(a, v(u(g))+4))
	Fn7948(m, au, bx, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto af
	}
	goto Z
g:
	bE = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 0
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 1))))
	if bF != 1 {
		goto o
	}
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < bG {
		goto o
	}
	bH = *I(p.Add(a, v(u(d))+8))
	bI = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
o:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
af:
	bA = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	if bA != 0 {
		m.ExcPending = 1
		goto g
	}
	m.G0 = c
	bB = Fn9042(m, i(b4))
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto g
	}
	Fn9043(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto g
	}
	goto aa
ae:
	bL = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 0
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 1))))
	if bM != 1 {
		goto p
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < bN {
		goto p
	}
	bO = *I(p.Add(a, v(u(d))+8))
	bP = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
p:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
ac:
	az = ax
	goto ad
F:
	if !(u(q) <= u(n)) {
		t = q
		G = n
		goto c
	}
	bU = base.I32_rem_u_s(n, q)
	t = q
	G = bU
	goto c
C:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = bX
	*I(p.Add(a, u(V))) = d
	goto j
D:
	if u(K) < u(t) {
		W = K
		goto k
	}
	bW = base.I32_rem_u_s(K, t)
	W = bW
	goto k
}
func Fn19064(m *base.Module, l0 int32) {
	a := m.M
	var aC, c, N, O, d, n, h, k, e, aD, aE, P, Q, aF, aG, aH i
	var f, R, aI, aJ, aK, o, S, aL, T, aM, q, r, aN, aO, U, aP i
	var s, aQ, aR, aS, aT, aU, V, W, aV, aW, t, X, g, aX, aY, Y i
	var aZ, a0, a1, l, w, a2, a3, a4, Z, a5, a6, a7, a8, aa, a9, ba i
	var bb, bc, ab, bd, be, bf, ac, x, bg, ad, bh, bi, bj, ae, y, bk i
	var bl, bm, af, z, bn, A, bo, bp, bq, br, bs, ag, bt, ah, bu, bv i
	var C, D, ai, aj, E, bw, F, bx, by, bz, bA, bB, ak, bC, al, am i
	var an, G, bD, H, bE, bF, bG, bH, bI, ao, bJ, ap, bK, aq, bL, ar i
	var as, at, bM, au, bN, av, K, bO, bP, bQ, bR, aw, L, bS, ax, bT i
	var bU, bV, ay, bW, bX, az i
	var aA, aB, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb j
	var cc, cd, ce, cf, cg, ch j
	_ = a5
	aC = m.G0
	c = aC - 32
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	if O == 0 {
		ar = N
		goto c
	}
	d = O
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d + 32
	n = c + 12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	aA = 32
	aB = base.I64_extend_i32_u(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.I64_extend_i32_u(k)<<(uint(aA)%64) | aB
	e = *I(p.Add(a, v(u(h))+4))
	*J(p.Add(a, u(n))) = base.I64_extend_i32_u(e)<<(uint(aA)%64) | aB
	if e == k {
		goto d
	}
	aD = *I(p.Add(a, u(h)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	P = 2
	Q = aD + aE<<(uint(P)%32)
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(e)>>6)&67108860)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+e&255<<(uint(P)%32))), 0, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 109, 1))))
	if aH != 1 {
		o = e
		goto b
	}
	f = e + 1
m:
	if k == f {
		goto n
	}
	R = 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(f)>>6)&67108860)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+f&255<<2)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 109, 1))))
	if aK != R {
		goto o
	}
	f = f + R
	goto m
c:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 4)))
	at = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = at
	*I(p.Add(a, v(u(c))+12)) = as
	if as == at {
		goto e
	}
	Fn19066(m, c+12)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	au = Fn19067(m, c+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if av == 0 {
		goto e
	}
	K = av
p:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 40, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, K)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 144, 4)))
	if aw == 0 {
		goto q
	}
	L = aw
r:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 188, 4)))
	ce = m.T0[bU].(func(*base.Module, i) j)(m, ax)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if ce&-4611686018427387905 == 0 {
		goto s
	}
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = cf | 2305843009213693952
s:
	ay = *I(p.Add(a, u(L)))
	if ay != 0 {
		L = ay
		goto r
	}
q:
	bW = Fn19067(m, au)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	if az != 0 {
		K = az
		goto p
	}
e:
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+136)) = cg | ch
	m.G0 = c + 32
	return
f:
	bL = *I(p.Add(a, v(u(l0))+120))
	ar = bL
	goto c
t:
	S = *I(p.Add(a, v(u(c))+16))
	aL = *I(p.Add(a, v(u(c))+28))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	if S == T {
		goto u
	}
	aM = *I(p.Add(a, v(u(c))+12))
	q = S
	r = aM
v:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	U = 2
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aN+aO<<(uint(U)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aP+q&255<<(uint(U)%32))), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 188, 4)))
	bY = m.T0[aR].(func(*base.Module, i) j)(m, s)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if bY&-4611686018427387905 == 0 {
		goto w
	}
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = bZ | 2305843009213693952
w:
	aT = i(*B(p.Add(a, v(u(l0))+105)))
	if aT != 0 {
		V = 1
		goto x
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 105, 1))))
	V = aU
x:
	W = 1
	aV = V & W
	*B(p.Add(a, v(u(l0))+105)) = b(aV)
	aW = *I(p.Add(a, v(u(c))+16))
	t = *I(p.Add(a, v(u(c))+12))
	X = *I(p.Add(a, v(u(c))+24))
	g = aW + W
y:
	if X != g {
		goto z
	}
	l = X
A:
	*I(p.Add(a, v(u(c))+16)) = l
	if l != T {
		q = l
		r = t
		goto v
	}
u:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 568, 4)))
	if w == 0 {
		goto g
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 188, 4)))
	b0 = m.T0[a3].(func(*base.Module, i) j)(m, w)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if b0&-4611686018427387905 == 0 {
		goto g
	}
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = b1 | 2305843009213693952
g:
	Z = *I(p.Add(a, v(u(d))+336))
	if Z == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+24)) = 10116136
	*I(p.Add(a, v(u(c))+20)) = 10749
	*I(p.Add(a, v(u(c))+12)) = l0
	a5 = Fn26553(m, Z, c+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto B
	}
	bc = *I(p.Add(a, v(u(c))+24))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	if ab == 0 {
		goto h
	}
	bd = *I(p.Add(a, v(u(c))+12))
	m.T0[ab].(func(*base.Module, i))(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto C
	}
h:
	ac = *I(p.Add(a, v(u(d))+160))
	if ac == 0 {
		goto D
	}
	x = ac
E:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 188, 4)))
	b3 = m.T0[bi].(func(*base.Module, i) j)(m, ad)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if b3&-4611686018427387905 == 0 {
		goto F
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = b4 | 2305843009213693952
F:
	ae = *I(p.Add(a, u(x)))
	if ae != 0 {
		x = ae
		goto E
	}
D:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 572, 4)))
	if y == 0 {
		goto i
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 188, 4)))
	b5 = m.T0[bl].(func(*base.Module, i) j)(m, y)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if b5&-4611686018427387905 == 0 {
		goto i
	}
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = b6 | 2305843009213693952
i:
	af = *I(p.Add(a, v(u(d))+144))
	if af == 0 {
		goto G
	}
	z = af
H:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 188, 4)))
	b7 = m.T0[bp].(func(*base.Module, i) j)(m, A)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if b7&-4611686018427387905 == 0 {
		goto I
	}
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = b8 | 2305843009213693952
I:
	br = i(*B(p.Add(a, v(u(l0))+105)))
	if br != 0 {
		ag = 1
		goto J
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 105, 1))))
	ag = bs
J:
	bt = ag & 1
	*B(p.Add(a, v(u(l0))+105)) = b(bt)
	ah = *I(p.Add(a, u(z)))
	if ah != 0 {
		z = ah
		goto H
	}
G:
	bu = *I(p.Add(a, v(u(d))+128))
	if bu == 0 {
		goto K
	}
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = b9 | 2305843009213693952
K:
	bv = *I(p.Add(a, v(u(d))+64))
	C = bv
L:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if D == 0 {
		goto M
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if ai == 0 {
		goto j
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	if aj == 0 {
		goto j
	}
	E = aj
N:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 188, 4)))
	ca = m.T0[by].(func(*base.Module, i) j)(m, F)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ca&-4611686018427387905 == 0 {
		goto O
	}
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = cb | 2305843009213693952
O:
	bA = i(*B(p.Add(a, v(u(l0))+105)))
	if bA != 0 {
		ak = 1
		goto P
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 105, 1))))
	ak = bB
P:
	bC = ak & 1
	*B(p.Add(a, v(u(l0))+105)) = b(bC)
	al = *I(p.Add(a, u(E)))
	if al != 0 {
		E = al
		goto N
	}
j:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if am == 0 {
		goto k
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 24, 4)))
	if an == 0 {
		goto k
	}
	G = an
Q:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 188, 4)))
	cc = m.T0[bF].(func(*base.Module, i) j)(m, H)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if cc&-4611686018427387905 == 0 {
		goto R
	}
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = cd | 2305843009213693952
R:
	bH = i(*B(p.Add(a, v(u(l0))+105)))
	if bH != 0 {
		ao = 1
		goto S
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 105, 1))))
	ao = bI
S:
	bJ = ao & 1
	*B(p.Add(a, v(u(l0))+105)) = b(bJ)
	ap = *I(p.Add(a, u(G)))
	if ap != 0 {
		G = ap
		goto Q
	}
k:
	bK = *I(p.Add(a, u(C)))
	C = bK
	goto L
d:
	goto t
b:
	*I(p.Add(a, v(u(n))+4)) = o
	goto d
o:
	o = f + 0
	goto b
n:
	o = k
	goto b
a:
	return
T:
	l = g
	goto A
z:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	Y = 2
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aX+aY<<(uint(Y)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+g&255<<(uint(Y)%32))), 0, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 109, 1))))
	if a1 != 0 {
		g = g + 1
		goto y
	}
	goto T
B:
	a7 = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	if aa == 0 {
		goto U
	}
	a9 = *I(p.Add(a, v(u(c))+12))
	m.T0[aa].(func(*base.Module, i))(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto V
	}
U:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
V:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aq = *I(p.Add(a, v(u(d))+520))
	if aq != 0 {
		d = aq
		goto l
	}
	goto f
	goto f
}
func Fn20856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, r, F, V, W, X, Y, Z, aa, ab, ac, ad, ae, G, j, s i
	var t, w, k, x, H, J, af, ag, ah, ai, aj, ak, al, am, y, z i
	var l, n, an, K, ao, ap, aq, ar, L, as, at, au, av, A, N, O i
	var d, B, P, e, aw, f, ax, C, g, c, b, o, ay, Q, R, S i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, h, D, T, aJ, aK, aL i
	var q, aM, U i
	switch l2 {
	case 0, 1:
		goto b
	case 2:
		goto f
	default:
	}
	if 128 < l2 {
		goto g
	}
	if l0 == l1 {
		goto b
	}
	G = l0 + 4
	if G == l1 {
		goto b
	}
	s = G
	w = 0
	x = l0
	j = s
	t = w
	k = x
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	z = k
	l = t
i:
	n = l0 + l
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4))) = an
	if l != 0 {
		goto j
	}
	A = l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = y
c:
	N = 4
	O = j + N
	if O != l1 {
		s = O
		w = t + N
		x = j
		j = s
		t = w
		k = x
		goto h
	}
b:
	return
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = l1 + -4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(r))) = ad
	goto b
a:
	return
g:
	d = i(u(l2) >> 1)
	B = l2 - d
	P = d << 2
	e = l0 + P
	if l4 < l2 {
		goto k
	}
	Fn21310(m, l0, e, d, l3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = l3 + P
	Fn21310(m, e, l1, B, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = l3 + l2<<2
	g = l0
	c = f
	b = l3
l:
	if c != C {
		goto m
	}
	if b == f {
		goto b
	}
	o = 0
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 4))) = ay
	Q = o + 4
	if b+Q != f {
		o = Q
		goto n
	}
	goto b
o:
	A = n
	goto d
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto o
	}
	L = -4
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		z = z + L
		l = l + L
		goto i
	}
	A = z
	goto d
p:
	if h == C {
		goto b
	}
	q = 0
q:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T+q)), 0, 4))) = aM
	U = q + 4
	if h+U != C {
		q = U
		goto q
	}
	goto b
k:
	Fn20856(m, l0, e, d, l3, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn20856(m, e, l1, B, l3, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn21311(m, l0, e, l1, d, B, l3, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, S)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto e
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto e
	}
	aH = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aH
	h = c + 4
	D = b
r:
	T = g + 4
	if D == f {
		goto p
	}
	g = T
	c = h
	b = D
	goto l
e:
	aI = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aI
	h = c
	D = b + 4
	goto r
}
func Fn21310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, o, y, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af i
	var z, c, d, q, A, B, C, ag, ah, ai, aj, ak, al, am, an, ao i
	var r, s, t, D, E, F, ap, aq, ar, as, at, au, av, aw, G, ax i
	var H, j, ay, az, J, K, k, L, e, aA, N, aB, b, f, g, l i
	var aC, O, P, Q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, w, h i
	var R, aN, n, aO, S i
	switch l2 {
	case 0:
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	if 8 < l2 {
		goto h
	}
	if l0 == l1 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = af
	z = l0 + 4
	if z == l1 {
		goto b
	}
	c = l3
	d = z
	q = 0
i:
	A = c + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto d
	}
	ao = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ao
	if c == l3 {
		j = l3
		goto c
	}
	r = c
	s = q
j:
	t = l3 + s
	D = t + -4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto k
	}
	j = r
c:
	ay = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = ay
l:
	J = 4
	K = d + J
	if K != l1 {
		c = A
		d = K
		q = q + J
		goto i
	}
b:
	return
m:
	if h == l1 {
		goto b
	}
	n = 0
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(h+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R+n)), 0, 4))) = aO
	S = n + 4
	if h+S != l1 {
		n = S
		goto n
	}
	goto b
f:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aN
	goto b
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = l1 + -4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto o
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		ab = *I(p.Add(a, u(o)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ab
		ac = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = ac
		return
	}
o:
	ad = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ad
	ae = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = ae
	return
a:
	return
h:
	k = i(u(l2) >> 1)
	L = k << 2
	e = l0 + L
	Fn20856(m, l0, e, k, l3, k)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = l2 - k
	Fn20856(m, e, l1, N, l3+L, N)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = l0
	f = e
	g = l3
p:
	if f != l1 {
		goto q
	}
	if b == e {
		goto b
	}
	l = 0
r:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+l)), 0, 4))) = aC
	O = l + 4
	if b+O != e {
		l = O
		goto r
	}
	goto b
d:
	az = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = az
	goto l
s:
	j = l3
	goto c
k:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 20, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, E)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		j = t
		goto c
	}
	G = -4
	ax = *I(p.Add(a, u(D)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = ax
	H = s + G
	if H != 0 {
		r = r + G
		s = H
		goto j
	}
	goto s
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto e
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 20, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, P)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto e
	}
	aL = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aL
	w = b
	h = f + 4
t:
	R = g + 4
	if w == e {
		goto m
	}
	b = w
	f = h
	g = R
	goto p
e:
	aM = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aM
	w = b + 4
	h = f
	goto t
}
func Fn22273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, k, n, o, c, X, e, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var d, aL, G, w, x, aM, y, H, q, f, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo i
	var l, bp, bq, br, bs, K, h, g, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 i
	var L, N, z, r, s, t, b7, O, b8, b9, A, C, D, ca, cb, E i
	var P, F, cc i
	var cd, Q, R, ce, T, U, cf, cg, ch, ci j
	V = m.G0
	b = V - 272
	m.G0 = b
	Fn22328(m, b+4, l0, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = k + 16
	o = l0 + 4
	if l1 == o {
		goto b
	}
	c = Fn22292(m, b+80, l1+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = Fn22292(m, b+16, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto i
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	if -1 < am {
		goto j
	}
	an = *I(p.Add(a, v(u(e))+44))
	ao = *I(p.Add(a, v(u(e))+52))
	Fn9018(m, an, ao&2147483647)
	a = m.M
j:
	ap = i(*S(p.Add(a, v(u(e))+43)))
	if -1 < ap {
		goto k
	}
	aq = *I(p.Add(a, v(u(e))+32))
	ar = *I(p.Add(a, v(u(e))+40))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
k:
	as = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < as {
		goto l
	}
	at = *I(p.Add(a, v(u(e))+12))
	au = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, at, au&2147483647)
	a = m.M
l:
	av = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < av {
		goto m
	}
	aw = *I(p.Add(a, u(e)))
	ax = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
m:
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < ay {
		goto n
	}
	az = *I(p.Add(a, v(u(c))+44))
	aA = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, az, aA&2147483647)
	a = m.M
n:
	aB = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aB {
		goto o
	}
	aC = *I(p.Add(a, v(u(c))+32))
	aD = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
o:
	aE = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aE {
		goto p
	}
	aF = *I(p.Add(a, v(u(c))+12))
	aG = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
p:
	aH = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aH {
		goto q
	}
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
	if v(Q) <= v(R) {
		goto b
	}
r:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if K == 0 {
		z = o
		r = o
		goto f
	}
	h = K
g:
	g = Fn22292(m, b+208, h+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn22292(m, b+144, n)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto s
	}
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 8)))
	bJ = i(*S(p.Add(a, v(u(b))+199)))
	if -1 < bJ {
		goto t
	}
	bK = *I(p.Add(a, v(u(b))+188))
	bL = *I(p.Add(a, v(u(b))+196))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
t:
	bM = i(*S(p.Add(a, v(u(b))+187)))
	if -1 < bM {
		goto u
	}
	bN = *I(p.Add(a, v(u(b))+176))
	bO = *I(p.Add(a, v(u(b))+184))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
u:
	bP = i(*S(p.Add(a, v(u(b))+167)))
	if -1 < bP {
		goto v
	}
	bQ = *I(p.Add(a, v(u(b))+156))
	bR = *I(p.Add(a, v(u(b))+164))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
v:
	bS = i(*S(p.Add(a, v(u(b))+155)))
	if -1 < bS {
		goto w
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	bU = *I(p.Add(a, v(u(b))+152))
	Fn9018(m, bT, bU&2147483647)
	a = m.M
w:
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 263, 1))))
	if -1 < bV {
		goto x
	}
	bW = *I(p.Add(a, v(u(b))+252))
	bX = *I(p.Add(a, v(u(b))+260))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
x:
	bY = i(*S(p.Add(a, v(u(b))+251)))
	if -1 < bY {
		goto y
	}
	bZ = *I(p.Add(a, v(u(b))+240))
	b0 = *I(p.Add(a, v(u(b))+248))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
y:
	b1 = i(*S(p.Add(a, v(u(b))+231)))
	if -1 < b1 {
		goto z
	}
	b2 = *I(p.Add(a, v(u(b))+220))
	b3 = *I(p.Add(a, v(u(b))+228))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
z:
	b4 = i(*S(p.Add(a, v(u(b))+219)))
	if -1 < b4 {
		goto A
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b6 = *I(p.Add(a, v(u(b))+216))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
A:
	if v(cg) <= v(ch) {
		goto B
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if L != 0 {
		h = L
		goto g
	}
	z = h + 4
	r = h
f:
	*I(p.Add(a, u(b))) = r
	s = z
	t = r
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = k
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if O == 0 {
		goto C
	}
	*I(p.Add(a, u(l0))) = O
C:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, b8, k)
	a = m.M
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = b9 + 1
	A = 0
	*I(p.Add(a, v(u(b))+4)) = A
	C = b + 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(C))) = A
	if D == A {
		goto D
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 1))))
	if ca != 1 {
		goto E
	}
	Fn9757(m, D+16)
	a = m.M
E:
	Fn9018(m, D, 80)
	a = m.M
D:
	m.G0 = b + 272
	return
e:
	return
a:
	cb = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = b + 4
	P = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = P
	if F == P {
		goto F
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 1))))
	if cc != 1 {
		goto G
	}
	Fn9757(m, F+16)
	a = m.M
G:
	Fn9018(m, F, 80)
	a = m.M
F:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto e
b:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == aK {
		l = l1
		goto d
	}
	d = Fn22292(m, b+208, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if G != 0 {
		goto H
	}
	w = l1
I:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w == aM {
		w = x
		goto I
	}
	q = x
J:
	f = Fn22292(m, b+144, q+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto K
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 55, 1))))
	if -1 < a1 {
		goto L
	}
	a2 = *I(p.Add(a, v(u(f))+44))
	a3 = *I(p.Add(a, v(u(f))+52))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
L:
	a4 = i(*S(p.Add(a, v(u(f))+43)))
	if -1 < a4 {
		goto M
	}
	a5 = *I(p.Add(a, v(u(f))+32))
	a6 = *I(p.Add(a, v(u(f))+40))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
M:
	a7 = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < a7 {
		goto N
	}
	a8 = *I(p.Add(a, v(u(f))+12))
	a9 = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
N:
	ba = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < ba {
		goto O
	}
	bb = *I(p.Add(a, u(f)))
	bc = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
O:
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < bd {
		goto P
	}
	be = *I(p.Add(a, v(u(d))+44))
	bf = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, be, bf&2147483647)
	a = m.M
P:
	bg = i(*S(p.Add(a, v(u(d))+43)))
	if -1 < bg {
		goto Q
	}
	bh = *I(p.Add(a, v(u(d))+32))
	bi = *I(p.Add(a, v(u(d))+40))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
Q:
	bj = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bj {
		goto R
	}
	bk = *I(p.Add(a, v(u(d))+12))
	bl = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
R:
	bm = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bm {
		goto S
	}
	bn = *I(p.Add(a, u(d)))
	bo = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
	if v(T) <= v(U) {
		l = q
		goto d
	}
T:
	bq = Fn22329(m, l0, b, n)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, u(b)))
	s = bq
	t = bs
	goto c
i:
	Z = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < aa {
		goto U
	}
	ab = *I(p.Add(a, v(u(c))+44))
	ac = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
U:
	ad = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ad {
		goto V
	}
	ae = *I(p.Add(a, v(u(c))+32))
	af = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ae, af&2147483647)
	a = m.M
V:
	ag = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ag {
		goto W
	}
	ah = *I(p.Add(a, v(u(c))+12))
	ai = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
W:
	aj = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aj {
		goto X
	}
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
q:
	if v(R) < v(Q) {
		goto r
	}
	goto b
d:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if bp != 0 {
		goto Y
	}
	*I(p.Add(a, u(b))) = l1
	s = l1
	t = l1
	goto c
H:
	y = G
Z:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if H != 0 {
		y = H
		goto Z
	}
	q = y
	goto J
K:
	aO = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < aP {
		goto aa
	}
	aQ = *I(p.Add(a, v(u(d))+44))
	aR = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
aa:
	aS = i(*S(p.Add(a, v(u(d))+43)))
	if -1 < aS {
		goto ab
	}
	aT = *I(p.Add(a, v(u(d))+32))
	aU = *I(p.Add(a, v(u(d))+40))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
ab:
	aV = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < aV {
		goto ac
	}
	aW = *I(p.Add(a, v(u(d))+12))
	aX = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
ac:
	aY = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aY {
		goto ad
	}
	aZ = *I(p.Add(a, u(d)))
	a0 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
S:
	if v(U) < v(T) {
		goto T
	}
	l = q
	goto d
Y:
	*I(p.Add(a, u(b))) = l
	s = l + 4
	t = l
	goto c
h:
	z = h
	r = h
	goto f
s:
	bw = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 55, 1))))
	if -1 < bx {
		goto ae
	}
	by = *I(p.Add(a, v(u(g))+44))
	bz = *I(p.Add(a, v(u(g))+52))
	Fn9018(m, by, bz&2147483647)
	a = m.M
ae:
	bA = i(*S(p.Add(a, v(u(g))+43)))
	if -1 < bA {
		goto af
	}
	bB = *I(p.Add(a, v(u(g))+32))
	bC = *I(p.Add(a, v(u(g))+40))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
af:
	bD = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < bD {
		goto ag
	}
	bE = *I(p.Add(a, v(u(g))+12))
	bF = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
ag:
	bG = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < bG {
		goto ah
	}
	bH = *I(p.Add(a, u(g)))
	bI = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
B:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if N != 0 {
		h = N
		goto g
	}
	goto h
	goto h
}
func Fn22348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, g, f, q, c, r, b, s, d, h, e, j, t, k, w i
	var l, x i
	_ = s
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	if -1 < o {
		goto b
	}
	g = n
c:
	if u(l1) <= u(g) {
		goto a
	}
	f = Fn52206(m, l1<<2, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	g = 100
	goto c
e:
	c = 0
	r = *I(p.Add(a, v(u(l0))+12))
	b = *I(p.Add(a, v(u(l0))+4))
	s = base.B2i32(b < c)
	if b < c {
		goto f
	}
	d = b
g:
	if d == 0 {
		goto h
	}
	h = l0 + 8
	e = c
	j = d
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if b < c {
		goto j
	}
	k = h
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 4))) = w
	l = j + -1
	if l != 0 {
		e = e + 4
		j = l
		goto i
	}
h:
	if -1 < b {
		goto l
	}
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, x)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	goto a
d:
	return 0
f:
	d = r
	goto g
j:
	k = t
	goto k
}
func Fn22499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aP, e, T, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, U, V i
	var A, W, a1, a2, a3, a4, a5, a6, f, a7, a8, X, a9, Y, Z, C i
	var D, E, F, aa, ab, ba, ac, ad, ae, af, G, K, L, N, ag, ah i
	var ai, aj, ak, w, l, o, x, q, g, bb, bc, bd, al, h, y, O i
	var am, be, bf, an, ao, bg, bh, bi, bj, bk, bl, bm, bn, r, bo, bp i
	var s, k, d, ap, bq, br, bs, bt, bu, aq, ar, as, at, au, bv, bw i
	var bx, P, by, bz, bA, bB, bC, bD, av, Q, aw, ax, bE, bF, bG, ay i
	var az, bH, bI, bJ, bK, aA, n, bL, aB, aC, aD, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, aE, aF, bV, bW, bX, aG, bY, bZ, b0, b1, aH, b2 i
	var b3, b4, b5, b6, b7, t, aI, b8, b9, ca, cb, cc, cd, R, aJ, ce i
	var aK, aL, cf, cg, ch, ci, cj, z, ck, cl, aM, S, aN, aO, c i
	var cm j
	_ = ci
	aP = m.G0
	e = aP - 32
	m.G0 = e
	T = 1
	if l4 == 0 {
		c = T
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 188, 4)))
	cm = m.T0[aR].(func(*base.Module, i) j)(m, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if cm&l5 == 0 {
		c = T
		goto a
	}
	aT = *I(p.Add(a, u(l4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 116, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV != 12 {
		goto n
	}
	aX = *I(p.Add(a, u(l4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 672, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 15 {
		goto c
	}
	U = l4 + 164
o:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	W = base.B2i32(A == 0)
	if A == 0 {
		c = W
		goto a
	}
	a1 = Fn22499(m, l0, l1, l2, l3, A, l5, l6, l7, l8)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		U = V
		goto o
	}
	c = W
a:
	m.G0 = e + 32
	return c
b:
	return 0
c:
	c = 0
	goto a
n:
	a3 = *I(p.Add(a, u(l4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 116, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, l4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 != 2 {
		goto c
	}
	f = 0
	a7 = *I(p.Add(a, u(l4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 672, 4)))
	X = m.T0[a8].(func(*base.Module, i) i)(m, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	switch X + -1 {
	case 0, 18:
		goto p
	case 1:
		goto q
	default:
		c = f
		goto a
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		w = 1
		l = f
		o = f
		x = f
		q = f
		g = f
	case 6:
		goto t
	case 10:
		goto u
	case 16:
		goto v
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = 0
	bb = Fn22504(m, l4, e+16, e+15)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if bb == 0 {
		c = f
		goto a
	}
	bd = *I(p.Add(a, v(u(e))+16))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 156, 4)))
	h = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+4)) = h
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	*I(p.Add(a, v(u(e))+8)) = y
	O = 0
w:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e+4+O)), 0, 4)))
	if am == 0 {
		goto x
	}
	be = Fn22558(m, l4, al, 0, X, am)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be == 0 {
		goto c
	}
x:
	an = O + 4
	if an != 8 {
		O = an
		goto w
	}
	if o|q != 0 {
		goto f
	}
	ao = 0
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 244, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, h)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		c = ao
		goto a
	}
	if l == 0 {
		goto f
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 244, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, y)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm != 0 {
		c = ao
		goto a
	}
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	if u(l3) < u(r) {
		goto c
	}
	bo = i(*B(p.Add(a, v(u(e))+15)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = 0
	k = bp
y:
	d = r + s
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 100, 4)))
	bs = m.T0[br].(func(*base.Module, i, i) i)(m, ap, al)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs != 0 {
		goto z
	}
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 2))))
	aq = s + 24
	if u(l3) < u(r+aq) {
		goto c
	}
	s = aq
	k = k + bu
	goto y
g:
	ak = 0
	w = ah
	l = ai
	o = aj
	x = ak
	q = ak
	g = 1
	goto d
e:
	ag = 0
	w = G
	l = K
	o = L
	x = N
	q = ag
	g = ag
	goto d
h:
	G = ad
	K = ae
	L = af
	N = 0
	goto e
v:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 160, 1))))
	if ba != 0 {
		c = f
		goto a
	}
	ac = 1
	ad = ac
	ae = ac
	af = 0
	goto h
t:
	aa = 1
	ab = 0
	G = aa
	K = ab
	L = ab
	N = aa
	goto e
s:
	F = 0
	ad = F
	ae = F
	af = F
	goto h
r:
	E = 0
	G = E
	K = E
	L = E
	N = 1
	goto e
q:
	C = 1
	D = 0
	w = C
	l = D
	o = D
	x = D
	q = C
	g = C
	goto d
p:
	Z = 0
	ah = 1
	ai = Z
	aj = Z
	goto g
u:
	Y = 1
	ah = Y
	ai = 0
	aj = Y
	goto g
z:
	ar = base.B2i32(d != l3)
	if (g^-1)&ar != 0 {
		goto c
	}
	as = l | g
	at = as | (l0 ^ (w ^ (g^1)&bo))
	if at&1 == 0 {
		goto A
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	bv = *I(p.Add(a, v(u(l1))+8))
	bw = *I(p.Add(a, v(u(l1))+16))
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 2))))
	P = k - bw + bx
	if u(P) <= u(bv) {
		goto B
	}
	*I(p.Add(a, v(u(l1))+8)) = P
	by = *I(p.Add(a, v(u(l2))+52))
	bz = base.I32_div_s(r-by+s, i(24))
	*I(p.Add(a, v(u(l1))+4)) = bz + 1
B:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if bA != 0 {
		goto i
	}
	if d+24 != l3 {
		goto i
	}
	*I(p.Add(a, u(l8))) = P
i:
	if g^1|ar != 0 {
		goto C
	}
	bB = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(l8))) = bB
C:
	bC = *I(p.Add(a, v(u(l2))+52))
	bD = base.I32_div_s(r-bC+s, i(24))
	av = i(j(i(1)<<(uint(bD)%32)) | j(au))
	*I(p.Add(a, u(l6))) = av
	if au != av {
		goto j
	}
A:
	if g != 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	aw = base.B2i32(Q != 0)
	if d != l3 {
		c = aw
		goto a
	}
	if Q == 0 {
		c = aw
		goto a
	}
	ax = 1
	if at&ax == 0 {
		ay = Q
		goto D
	}
	bE = Fn22505(m, l0, l4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		goto j
	}
	bG = *I(p.Add(a, u(l7)))
	ay = bG
D:
	if l0 != 0 {
		goto E
	}
	az = -3
F:
	*I(p.Add(a, u(l7))) = ay & az
	c = ax
	goto a
j:
	if o != 0 {
		goto G
	}
	if q == 0 {
		goto k
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 244, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, h)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if bJ == 0 {
		goto k
	}
G:
	aA = 0
	n = *I(p.Add(a, u(d)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if bL == aA {
		c = aA
		goto a
	}
	aB = 0
	aC = *I(p.Add(a, v(u(n))+12))
	if aC == aB {
		goto H
	}
	aD = aC + aB
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	bO = bM | bN
	*B(p.Add(a, u(aD))) = b(bO)
I:
	bU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(bU)
J:
	z = 1
	if d != l3 {
		c = z
		goto a
	}
	if as == 0 {
		goto K
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	*I(p.Add(a, u(l7))) = ck & -16
	c = z
	goto a
E:
	az = -2
	goto F
k:
	if l != 0 {
		goto L
	}
	aE = h
M:
	if l0 != 0 {
		goto N
	}
	aF = h
O:
	bV = *I(p.Add(a, u(d)))
	bW = Fn13079(m, aF, bV, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	switch bW {
	case 0:
		goto l
	default:
		c = 0
		goto a
	case 2:
		goto P
	}
H:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if bP != 1 {
		goto Q
	}
	bQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 17, 1))) = b(bQ)
	bR = m.G1
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR+384)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = bT
Q:
	goto I
l:
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+21)), 0, 1))))
	if b7 == 0 {
		aK = k
		goto R
	}
	t = *I(p.Add(a, u(d)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if aI == 0 {
		goto S
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	R = base.B2i32(b8&b9 != 0)
m:
	aJ = 1
	ce = R & aJ
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(ce)
	aK = k + aJ
R:
	aL = *I(p.Add(a, u(d)))
	cf = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 2))))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 268, 4)))
	ci = m.T0[ch].(func(*base.Module, i, i, i, i) i)(m, aL, aK, cf, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	goto J
P:
	aG = *I(p.Add(a, u(d)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 212, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i) i)(m, aG)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	if b0 == 0 {
		goto c
	}
	aH = *I(p.Add(a, u(d)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 308, 4)))
	b4 = m.T0[b3].(func(*base.Module, i) i)(m, aH)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 116, 4)))
	if b6 != 0 {
		c = 0
		goto a
	}
	goto l
L:
	aE = y
	goto M
N:
	aF = aE
	goto O
S:
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if ca == 1 {
		cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 17, 1))))
		R = cb
		goto m
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 1690, 1))))
	R = cd
	goto m
K:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if l0 != 0 {
		goto T
	}
	aM = -2
U:
	S = cl & aM
	*I(p.Add(a, u(l7))) = S
	if x == 0 {
		goto V
	}
	if l0 != 0 {
		goto W
	}
	aN = 4
X:
	*I(p.Add(a, u(l7))) = S | aN
	c = z
	goto a
T:
	aM = -3
	goto U
V:
	if l0 != 0 {
		goto Y
	}
	aO = -5
Z:
	*I(p.Add(a, u(l7))) = S & aO
	c = z
	goto a
W:
	aN = 8
	goto X
Y:
	aO = -9
	goto Z
}
func Fn22654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, h, ah, ai, N, aK, d, O, P, aL, H, aM, aj, J, t, w i
	var g, ak, aN, al, aO, am, aP, an, K, Q, aQ, ao, R, aR, aS, ap i
	var r, S, T, s, aT, aU, aq, U, c, V, j, n, aV, W, x, aW i
	var ar, as, aX, e, X, at, k, aY, Y, y, aZ, au, av, Z, a0, a1 i
	var o, z, aa, a2, aw, A, a3, ax, ay, a4, ab, C, a5, az, aA, a6 i
	var f, ac, aB, l, a7, aC, ad, a8, a9, ae, D, ba, aD, aE, af, bb i
	var bc, q, E, ag, bd, aF, F, be, aG, aH, aI, L, G i
	aJ = m.G0
	h = aJ - 16
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ah != 1 {
		goto h
	}
	ai = 0
	*I(p.Add(a, u(l0))) = ai
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if N == ai {
		goto i
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	*I(p.Add(a, v(u(N))+8)) = aK + -1
i:
	*I(p.Add(a, v(u(l1))+40)) = 0
	return
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if O == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4))) = d
j:
	if d == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = O
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if P == 0 {
		goto l
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, v(u(P))+8)) = aL + -1
l:
	H = *I(p.Add(a, v(u(l1))+36))
	if H != 0 {
		goto m
	}
	J = l0 + 4
n:
	t = *I(p.Add(a, v(u(l1))+24))
	w = *I(p.Add(a, v(u(l1))+20))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	if w != g {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = t
	ak = *I(p.Add(a, v(u(l1))+36))
	if t == w {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4))) = ak
p:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	r = t
	S = ak
	T = aN
e:
	*I(p.Add(a, v(u(l0))+12)) = ah + -1
	s = *I(p.Add(a, v(u(l0))+4))
	if s == g {
		goto b
	}
	if T != 0 {
		goto b
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	if r == s {
		goto f
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	if aU != 0 {
		goto f
	}
	U = r
	V = S
	aq = U
	c = V
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if aq != j {
		goto r
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if aV != 1 {
		e = n
		goto s
	}
	*I(p.Add(a, v(u(n))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	W = *I(p.Add(a, v(u(n))+20))
	*I(p.Add(a, v(u(c))+24)) = W
	if W == g {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 36, 4))) = c
t:
	x = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(n))+36)) = x
	if x != 0 {
		goto u
	}
	as = h + 12
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = n
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(n))+20)) = c
	aX = *I(p.Add(a, v(u(c))+24))
	e = aX
s:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	k = *I(p.Add(a, v(u(e))+20))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	if aY != 0 {
		goto w
	}
	if at != 0 {
		o = e
		z = k
		aa = X
		goto c
	}
	aC = e
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 44, 4))) = 1
	ad = *I(p.Add(a, v(u(h))+12))
	if c == ad {
		L = c
		G = ad
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if a9 != 0 {
		L = c
		G = ad
		goto a
	}
	U = c
	V = a8
	aq = U
	c = V
	goto q
m:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	if aM == l1 {
		goto y
	}
	aj = H + 24
z:
	J = aj
	goto n
y:
	aj = H + 20
	goto z
o:
	if t == g {
		*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = w
		al = *I(p.Add(a, v(u(l1))+36))
		*I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4))) = al
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
		r = w
		S = al
		T = aO
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	if aP == d {
		goto A
	}
	an = 24
B:
	K = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(am+an)), 0, 4))) = K
	Q = *I(p.Add(a, v(u(d))+36))
	if K == g {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4))) = Q
C:
	aQ = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(d))+36)) = aQ
	ao = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(d))+20)) = ao
	R = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(d))+24)) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 36, 4))) = d
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if R == g {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 36, 4))) = d
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = d
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	*I(p.Add(a, v(u(d))+44)) = aS
	if Q == l1 {
		goto E
	}
	ap = Q
F:
	r = K
	S = ap
	T = aR
	goto e
A:
	an = 20
	goto B
E:
	ap = d
	goto F
b:
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 1))) = b(aT)
	*I(p.Add(a, v(u(l0))+4)) = G
	goto b
f:
	L = r
	G = s
	goto a
g:
	aI = *I(p.Add(a, v(u(h))+12))
	L = aI
	G = aI
	goto a
d:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4))) = bd
	aF = 0
	*I(p.Add(a, v(u(c))+44)) = aF
	*I(p.Add(a, v(u(c))+20)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 44, 4))) = aF
	if E == g {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4))) = c
G:
	F = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(q))+36)) = F
	if F != 0 {
		goto H
	}
	aH = h + 12
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = q
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(q))+24)) = c
	goto g
J:
	if aB != 0 {
		q = f
		E = l
		ag = ac
		goto d
	}
	*I(p.Add(a, v(u(l))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4))) = 1
	ae = *I(p.Add(a, v(u(l))+20))
	*I(p.Add(a, v(u(f))+24)) = ae
	if ae == g {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 36, 4))) = f
K:
	D = *I(p.Add(a, v(u(f))+36))
	*I(p.Add(a, v(u(l))+36)) = D
	if D != 0 {
		goto L
	}
	aE = h + 12
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = l
	*I(p.Add(a, v(u(l))+20)) = f
	*I(p.Add(a, v(u(f))+36)) = l
	af = *I(p.Add(a, v(u(c))+20))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	bc = *I(p.Add(a, v(u(af))+20))
	q = af
	E = bb
	ag = bc
	goto d
r:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	if a4 != 1 {
		f = j
		goto N
	}
	*I(p.Add(a, v(u(j))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	ab = *I(p.Add(a, v(u(j))+24))
	*I(p.Add(a, v(u(c))+20)) = ab
	if ab == g {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 36, 4))) = c
O:
	C = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(j))+36)) = C
	if C != 0 {
		goto P
	}
	aA = h + 12
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = j
	*I(p.Add(a, v(u(c))+36)) = j
	*I(p.Add(a, v(u(j))+24)) = c
	a6 = *I(p.Add(a, v(u(c))+20))
	f = a6
N:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 44, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	if a7 != 0 {
		goto J
	}
	if aB != 0 {
		q = f
		E = l
		ag = ac
		goto d
	}
	aC = f
	goto x
u:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if aW == c {
		goto R
	}
	ar = x + 24
S:
	as = ar
	goto v
R:
	ar = x + 20
	goto S
c:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4))) = a2
	aw = 0
	*I(p.Add(a, v(u(c))+44)) = aw
	*I(p.Add(a, v(u(c))+24)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 44, 4))) = aw
	if z == g {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4))) = c
T:
	A = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(o))+36)) = A
	if A != 0 {
		goto U
	}
	ay = h + 12
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = o
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(o))+20)) = c
	goto g
w:
	if at != 0 {
		o = e
		z = k
		aa = X
		goto c
	}
	*I(p.Add(a, v(u(k))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = 1
	Y = *I(p.Add(a, v(u(k))+24))
	*I(p.Add(a, v(u(e))+20)) = Y
	if Y == g {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 36, 4))) = e
W:
	y = *I(p.Add(a, v(u(e))+36))
	*I(p.Add(a, v(u(k))+36)) = y
	if y != 0 {
		goto X
	}
	av = h + 12
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = k
	*I(p.Add(a, v(u(k))+24)) = e
	*I(p.Add(a, v(u(e))+36)) = k
	Z = *I(p.Add(a, v(u(c))+24))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4)))
	o = Z
	z = a0
	aa = a1
	goto c
X:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	if aZ == e {
		goto Z
	}
	au = y + 24
aa:
	av = au
	goto Y
Z:
	au = y + 20
	goto aa
U:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if a3 == c {
		goto ab
	}
	ax = A + 24
ac:
	ay = ax
	goto V
ab:
	ax = A + 20
	goto ac
P:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if a5 == c {
		goto ad
	}
	az = C + 24
ae:
	aA = az
	goto Q
ad:
	az = C + 20
	goto ae
L:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	if ba == f {
		goto af
	}
	aD = D + 24
ag:
	aE = aD
	goto M
af:
	aD = D + 20
	goto ag
H:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	if be == c {
		goto ah
	}
	aG = F + 24
ai:
	aH = aG
	goto I
ah:
	aG = F + 20
	goto ai
}
func Fn23221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, c, am, an, D, E, ao, F, ap, aq, ar, as, at, r, au, av i
	var n, aw, ax, ay, az, aA, aB, G, aC, aD, aE, aF, aG, f, e, K i
	var aH, d, aI, aJ, L, aK, aL, w, aM, aN, aO, N, aP, g, O, aQ i
	var aR, aS, aT, P, aU, Q, R, o, S, T, aV, aW, aX, q, V, x i
	var W, aY, aZ, a0, s, a1, X, Y, Z, a2, aa, y, ab, z, ac, a3 i
	var a4, a5, a6, a7, a8, ad, ae, a9, af, A, ag, ba, ah, bb, bc, bd i
	var be, bf, ai, bg, t, bh, aj, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, C i
	var bC, bD, bE, l, ak, bF, bG, bH j
	_, _, _, _, _, _ = aA, aY, a5, bd, bj, bk
	al = m.G0
	c = al - 880
	m.G0 = c
	am = Fn16390(m, l1, 160000, c+215)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		C = 1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 193
	*I(p.Add(a, v(u(c))+8)) = c + 16
	D = 0
	*B(p.Add(a, v(u(c))+7)) = b(D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	if E == D {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = E
	ao = *I(p.Add(a, v(u(l0))+252))
	*I(p.Add(a, v(u(c))+216)) = ao
	F = Fn25121(m, l1, c+216, c+8, 0, c+7)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+215)) = b(F)
	if F != 0 {
		C = 1
		goto d
	}
i:
	Fn23258(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	as = *I(p.Add(a, v(u(l0))+332))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 340, 4))) = as
	at = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = at | 32
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1424, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	n = m.T0[av].(func(*base.Module, i, i) i)(m, r, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, u(r)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	m.T0[ay].(func(*base.Module, i, i))(m, r, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	bD = *J(p.Add(a, v(u(l0))+232))
	*J(p.Add(a, v(u(l1))+1432)) = bD
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6184, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 0
	aA = Fn23219(m, l1+24, c+216)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4))) = G
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i) i)(m, 262478, c+872)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+872)) = 0
j:
	aF = Fn23220(m, l0, c+872)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	if aF != 0 {
		z = 1
		goto k
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 1))) = b(e)
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+832)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+840)), 0, 8))) = l
	*J(p.Add(a, v(u(c))+240)) = l
	*J(p.Add(a, v(u(c))+232)) = 8796093024256
	K = 18399584
	*I(p.Add(a, v(u(c))+228)) = K
	*I(p.Add(a, v(u(c))+224)) = K
	*J(p.Add(a, v(u(c))+216)) = l
	*I(p.Add(a, v(u(c))+256)) = e
	*I(p.Add(a, v(u(c))+280)) = e
	*I(p.Add(a, v(u(c))+252)) = 4192
	*J(p.Add(a, v(u(c))+824)) = l
	*I(p.Add(a, v(u(c))+816)) = e
	*I(p.Add(a, v(u(c))+288)) = e
	*B(p.Add(a, v(u(c))+286)) = b(e)
	*H(p.Add(a, v(u(c))+284)) = h(e)
	*I(p.Add(a, v(u(c))+276)) = c + 272
	*I(p.Add(a, v(u(c))+272)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c+856)), 0, 4))) = e
	*I(p.Add(a, v(u(c))+868)) = e
	*J(p.Add(a, v(u(c))+860)) = 1
	*I(p.Add(a, v(u(c))+268)) = e
	*I(p.Add(a, v(u(c))+260)) = e
	*I(p.Add(a, v(u(c))+264)) = c + 268
	*J(p.Add(a, v(u(c))+848)) = l
	*I(p.Add(a, v(u(c))+804)) = e
	*B(p.Add(a, v(u(c))+292)) = b(e)
	Fn25221(m, f, l1, c+216, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	d = c + 216
	*I(p.Add(a, v(u(l1))+v(k[18]))) = d
	aI = *I(p.Add(a, v(u(l1))+1024))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 1096, 4)))
	if aJ != 2 {
		goto l
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 648, 4))) = L
	aK = *I(p.Add(a, v(u(d))+632))
	aL = *I(p.Add(a, v(u(d))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 652, 4))) = L + aK + aL
l:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = w
	*I(p.Add(a, v(u(d))+44)) = w
	*I(p.Add(a, v(u(d))+52)) = w
	*I(p.Add(a, v(u(d))+56)) = 14814388
	*I(p.Add(a, v(u(d))+48)) = c + 268
	*I(p.Add(a, v(u(d))+60)) = c + 272
	Fn52153(m, c+220)
	a = m.M
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+852)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 8))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 644, 4))) = 1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 4)))
	aN = *I(p.Add(a, v(u(c))+872))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 12, 4)))
	N = m.T0[aO].(func(*base.Module, i, i) i)(m, aM, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+v(k[18])))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if N == 0 {
		goto m
	}
	if O != 3 {
		q = g
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if aQ == 3 {
		q = g
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4)))
	aS = *I(p.Add(a, v(u(f))+72))
	if aS == 4 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4))) = aR
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g+592)), 0, 4)))
	*I(p.Add(a, v(u(f))+592)) = aT
	P = 596
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+P)), 0, 1))) = b(aU)
	Q = 0
	*B(p.Add(a, v(u(f))+597)) = b(Q)
	R = f + 76
	o = Q
o:
	S = R + o
	if o == 511 {
		goto p
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+76+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(T)
	if T != 0 {
		o = o + 1
		goto o
	}
q:
	aW = Fn9478(m, R)
	a = m.M
	*I(p.Add(a, v(u(f))+72)) = 3
	*I(p.Add(a, v(u(f))+588)) = aW
n:
	aX = *I(p.Add(a, v(u(l1))+v(k[18])))
	q = aX
c:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	if V == 0 {
		s = q
		goto f
	}
	x = V
r:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 236, 4)))
	aY = Fn25215(m, f, l1, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if W != 0 {
		x = W
		goto r
	}
	a0 = *I(p.Add(a, v(u(l1))+v(k[18])))
	s = a0
f:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(l1))+v(k[18]))) = a1
	X = 0
	*I(p.Add(a, u(s))) = X
	Y = *I(p.Add(a, v(u(c))+220))
	if Y == X {
		goto s
	}
	Z = 0
	*I(p.Add(a, v(u(c))+220)) = Z
	a2 = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+232)) = a2
	*I(p.Add(a, v(u(c))+244)) = Z
	aa = 18399584
	*I(p.Add(a, v(u(c))+228)) = aa
	*I(p.Add(a, v(u(c))+224)) = aa
	y = Y
t:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	if ab != 0 {
		y = ab
		goto t
	}
s:
	z = base.B2i32(N != 0)
k:
	ac = *I(p.Add(a, v(u(c))+872))
	if ac == 0 {
		goto u
	}
	a3 = *I(p.Add(a, v(u(c))+876))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, ac)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto v
	}
u:
	*B(p.Add(a, v(u(c))+215)) = b(z)
	ai = *I(p.Add(a, v(u(l1))+28))
	if ai < 0 {
		goto w
	}
	*I(p.Add(a, v(u(l1))+28)) = ai + -1
x:
	*J(p.Add(a, v(u(l1))+1432)) = bC
	t = l1 + 3128
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if bh&15 != 0 {
		goto y
	}
	aj = 0
	bi = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(aj), base.Ui32(i(10))))
	if bi == aj {
		goto z
	}
y:
	bj = Fn9547(m, t, 0)
	a = m.M
z:
	*J(p.Add(a, v(u(l1))+v(k[19]))) = bE
	bk = Fn9550(m, t)
	a = m.M
	if n == 0 {
		goto A
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	m.T0[bm].(func(*base.Module, i, i))(m, n, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, u(n)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	m.T0[bp].(func(*base.Module, i))(m, n)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
A:
	br = *I(p.Add(a, v(u(l0))+336))
	*I(p.Add(a, base.MemoryEA(m, v(u(br)), 340, 4))) = l0
	bs = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = bs & -33
	if z != 0 {
		goto g
	}
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if bt == 0 {
		goto g
	}
	bu = 1
	*B(p.Add(a, v(u(c))+215)) = b(bu)
g:
	bv = i(*B(p.Add(a, v(u(c))+7)))
	if bv != 1 {
		goto h
	}
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if bw == 1053 {
		goto h
	}
	bH = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+216)) = bH
	bx = Fn25120(m, l1, c+216, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = i(*B(p.Add(a, v(u(c))+215)))
	bA = bx | bz
	*B(p.Add(a, v(u(c))+215)) = b(bA)
h:
	bB = i(*B(p.Add(a, v(u(c))+215)))
	C = bB
d:
	m.G0 = c + 880
	return C & 1
a:
	return 0
e:
	ba = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4)))
	if ah == 0 {
		goto B
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, ah)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto C
	}
B:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
b:
	a8 = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if ad == 0 {
		goto D
	}
	ae = 0
	*I(p.Add(a, v(u(c))+220)) = ae
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4)))
	*I(p.Add(a, v(u(c))+232)) = a9
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4))) = ae
	af = 18399584
	*I(p.Add(a, v(u(c))+228)) = af
	*I(p.Add(a, v(u(c))+224)) = af
	A = ad
E:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	if ag != 0 {
		A = ag
		goto E
	}
D:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto e
m:
	if O == 3 {
		s = g
		goto f
	}
	q = g
	goto c
p:
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(aV)
	goto q
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bg = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l1))+36)) = bg + -1
	goto x
}
func Fn23848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b, as, e, at, au, f, F, av, aw, G, H, g, K, ax, ay i
	var h, az, aA, L, N, k, O, aB, aC, l, aD, aE, P, Q, n, R i
	var aF, aG, o, q, aH, S, T, U, aI, aJ, aK, r, aL, aM, V, W i
	var s, X, aN, aO, t, w, aP, Y, Z, aa, aQ, aR, aS, x, aT, aU i
	var ab, ac, y, ad, aV, aW, z, aX, aY, ae, af, A, ag, aZ, a0, B i
	var a1, a2, ah, ai, a3, a4, a5, aj, a6, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, C, ak, al, d, am, bo i
	var D, bp, bq, br, c, bs, bt, an, ao, ap, E, aq i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG j
	_, _, _, _, _, _ = av, az, aD, aX, a1, a6
	ar = m.G0
	b = ar - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, u(l0))) = l2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*J(p.Add(a, v(u(l0))+4)) = 0
	at = Fn21301(m, l0, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	if at != 0 {
		goto i
	}
	f = as
	F = e << 2
j:
	av = Fn23849(m, l0, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = F + -4
	if G != 0 {
		f = f + 4
		F = G
		goto j
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	*I(p.Add(a, v(u(l0))+16)) = l2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*J(p.Add(a, v(u(l0))+20)) = 0
	K = l0 + 16
	ax = Fn21312(m, K, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if base.B2i32(g == 0)|ax != 0 {
		goto k
	}
	h = H
l:
	az = Fn20939(m, K, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	L = h + 4
	if L != H+g<<2 {
		h = L
		goto l
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
	*I(p.Add(a, v(u(l0))+32)) = l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*J(p.Add(a, v(u(l0))+36)) = 0
	O = l0 + 32
	aB = Fn21308(m, O, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	if base.B2i32(k == 0)|aB != 0 {
		goto m
	}
	l = N
n:
	aD = Fn20767(m, O, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	P = l + 4
	if P != N+k<<2 {
		l = P
		goto n
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = 0
	*I(p.Add(a, v(u(l0))+48)) = l2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*J(p.Add(a, v(u(l0))+52)) = 0
	R = l0 + 48
	aF = Fn23850(m, R, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	if base.B2i32(n == 0)|aF != 0 {
		goto o
	}
	o = Q
p:
	q = *I(p.Add(a, v(u(l0))+56))
	aH = *I(p.Add(a, v(u(l0))+60))
	if q != aH {
		r = q
		goto q
	}
	S = q << 1
	T = 20
	if u(T) < u(S) {
		goto r
	}
	U = T
s:
	aI = Fn23850(m, R, U)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	if aI != 0 {
		goto t
	}
	aK = *I(p.Add(a, v(u(l0))+56))
	r = aK
q:
	*I(p.Add(a, v(u(l0))+56)) = r + 1
	aL = *I(p.Add(a, v(u(l0))+52))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+r<<2)), 0, 4))) = aM
t:
	V = o + 4
	if V != Q+n<<2 {
		o = V
		goto p
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = 0
	*I(p.Add(a, v(u(l0))+64)) = l2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	*J(p.Add(a, v(u(l0))+68)) = 0
	X = l0 + 64
	aN = Fn23851(m, X, s)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	if base.B2i32(s == 0)|aN != 0 {
		goto u
	}
	t = W
v:
	w = *I(p.Add(a, v(u(l0))+72))
	aP = *I(p.Add(a, v(u(l0))+76))
	if w != aP {
		x = w
		goto w
	}
	Y = w << 1
	Z = 20
	if u(Z) < u(Y) {
		goto x
	}
	aa = Z
y:
	aQ = Fn23851(m, X, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
	if aQ != 0 {
		goto z
	}
	aS = *I(p.Add(a, v(u(l0))+72))
	x = aS
w:
	*I(p.Add(a, v(u(l0))+72)) = x + 1
	aT = *I(p.Add(a, v(u(l0))+68))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aT+x<<2)), 0, 4))) = aU
z:
	ab = t + 4
	if ab != W+s<<2 {
		t = ab
		goto v
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = 0
	*I(p.Add(a, v(u(l0))+80)) = l2
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	*J(p.Add(a, v(u(l0))+84)) = 0
	ad = l0 + 80
	aV = Fn23852(m, ad, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto f
	}
	if base.B2i32(y == 0)|aV != 0 {
		goto A
	}
	z = ac
B:
	aX = Fn23853(m, ad, z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto f
	}
	ae = z + 4
	if ae != ac+y<<2 {
		z = ae
		goto B
	}
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 0
	*I(p.Add(a, v(u(l0))+96)) = l2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	*J(p.Add(a, v(u(l0))+100)) = 0
	ag = l0 + 96
	aZ = Fn21302(m, ag, A)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto g
	}
	if base.B2i32(A == 0)|aZ != 0 {
		goto C
	}
	B = af
D:
	a1 = Fn23854(m, ag, B)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto g
	}
	ah = B + 4
	if ah != af+A<<2 {
		B = ah
		goto D
	}
C:
	ai = 112
	a3 = Fn25601(m, l0+ai, l1+ai, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = 0
	*J(p.Add(a, v(u(l0))+124)) = 0
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = bu
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = a5
	aj = 148
	a6 = Fn25601(m, l0+aj, l1+aj, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto E
	}
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = bD
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8))) = bG
	C = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if ak == 0 {
		goto F
	}
	al = C
	d = ak
	am = C + 4
G:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, v(u(l2))+4))
	if u(bo-D) < 136 {
		goto H
	}
	*I(p.Add(a, v(u(l2))+4)) = D + 136
	c = D
I:
	if c == 0 {
		goto J
	}
	base.MemoryCopy(m, c, d, i(48))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bs
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = an
	if an != 0 {
		goto K
	}
	ao = c + 48
L:
	*I(p.Add(a, v(u(c))+52)) = ao
	ap = 60
	base.MemoryCopy(m, c+ap, d+ap, i(73))
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if aq != 0 {
		al = E
		d = aq
		am = E + 4
		goto G
	}
F:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	bm = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if bn == 0 {
		goto M
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
M:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
c:
	bk = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if bl == 0 {
		goto N
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
N:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto b
d:
	bi = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if bj == 0 {
		goto O
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
O:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto c
r:
	U = S
	goto s
e:
	bg = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if bh == 0 {
		goto P
	}
	*I(p.Add(a, v(u(l0))+56)) = 0
P:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto d
x:
	aa = Y
	goto y
f:
	be = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if bf == 0 {
		goto Q
	}
	*I(p.Add(a, v(u(l0))+72)) = 0
Q:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto e
g:
	bc = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if bd == 0 {
		goto R
	}
	*I(p.Add(a, v(u(l0))+88)) = 0
R:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto f
h:
	ba = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if bb == 0 {
		goto S
	}
	*I(p.Add(a, v(u(l0))+104)) = 0
S:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto g
E:
	a8 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 124
	Fn20794(m, b+12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto h
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto h
H:
	bp = Fn52150(m, l2, 136)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		c = bp
		goto I
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ao = bt
	goto L
}
func Fn24833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bi, cJ, c, cK, cL, cM, cN, cO, cP, aJ, aK, l, cQ, cR, cS, bj i
	var bk, cT, am, cU, w, cV, an, cW, ao, cX, ap, bl, cY, aL, x, n i
	var bm, N, aq, bn, cZ, O, bo, P, c0, Q, bp, bq, R, c1, T, br i
	var bs, bt, U, c2, bu, r, d, e, c3, ar, aM, c4, bv, bw, bx, aN i
	var aO, as, D, E, at, by, c5, bz, F, aP, aQ, aR, bA, bB, bC, bD i
	var bE, aS, bF, bG, c6, c7, c8, c9, bH, bI, da, aT, aU, db, bJ, dc i
	var y, dd, au, de, av, df, aw, aV, z, bK, o, V, ax, bL, dg, W i
	var bM, X, dh, Y, bN, bO, Z, di, aa, bP, bQ, bR, ab, dj, bS, s i
	var f, g, dk, ay, aW, dl, bT, bU, bV, aX, aY, az, G, H, aA, bW i
	var dm, bX, ac, aZ, a0, a1, bY, bZ, b0, b1, b2, a2, b3, b4, a3, b5 i
	var b6, b7, dn, do, dp, dq, dr, ds, aB, dt, A, du, aC, dv, aD, dw i
	var aE, a4, dx, a5, C, b8, q, ad, aF, b9, dy, ae, ca, af, dz, ag i
	var cb, cc, ah, dA, ai, cd, ce, cf, aj, dB, cg, t, h, k, dC, aG i
	var a6, dD, ch, ci, cj, a7, a8, aH, K, L, aI, ck, dE, cl, ak, a9 i
	var ba, bb, cm, cn, co, cp, cq, bc, cr, cs, bd, ct, cu, dF, dG, dH i
	var dI, dJ, dK, dL, dM, dN, dO, cv, cw, dP, dQ, dR, dS, al, dT, cx i
	var dU, cy, cz, dV, cA, cB, be, cC, cD, dW, dX, dY, cE, dZ, d0, d1 i
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, cF, eb, cG, cH, cI, ec, ed i
	var ee, bf, bg, bh i
	var ef, eg, eh, ei, ej j
	_, _, _, _, _, _, _, _, _, _ = cU, cW, c6, de, dt, dv, dF, dH, dT, dW
	bi = 0
	cJ = m.G0
	c = cJ - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if cK < 0 {
		goto C
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = cL
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = ef
j:
	cP = *I(p.Add(a, v(u(c))+12))
	aJ = i(*S(p.Add(a, v(u(c))+19)))
	if aJ < 0 {
		goto D
	}
	aK = aJ
E:
	if aK == 0 {
		cE = aJ
		goto F
	}
	l = Fn9646(m, c+48, 1409934)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto d
	}
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < cR {
		goto G
	}
	cS = *I(p.Add(a, v(u(c))+24))
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 1))) = b(bj)
	*I(p.Add(a, v(u(c))+28)) = bj
H:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	cU = base.B2i32(am < 0)
	if am < 0 {
		goto I
	}
	w = am
J:
	if w == 0 {
		goto n
	}
	cV = *I(p.Add(a, v(u(c))+12))
	an = i(*S(p.Add(a, v(u(c))+19)))
	cW = base.B2i32(an < 0)
	if an < 0 {
		goto K
	}
	ao = an
L:
	if ao < w {
		goto h
	}
	cX = *I(p.Add(a, v(u(c))+8))
	if an < 0 {
		goto M
	}
	ap = c + 8
N:
	bl = ap + ao
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if am < 0 {
		goto O
	}
	aL = l
P:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	n = ap
	bm = ao
Q:
	N = bm - w
	aq = N + 1
	bn = 0
	if n&3 == bn {
		goto o
	}
	if aq == 0 {
		goto o
	}
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if cZ != x&255 {
		goto R
	}
	D = n
	E = aq
e:
	at = D
	by = E
S:
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if c5 != x&255 {
		goto T
	}
	F = at
U:
	if F == 0 {
		goto h
	}
	aP = 0
	if w == aP {
		aS = aP
		goto p
	}
	aQ = F
	aR = aL
	bA = w
V:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if bB != bC {
		goto W
	}
	bD = 1
	bE = bA + -1
	if bE != 0 {
		aQ = aQ + bD
		aR = aR + bD
		bA = bE
		goto V
	}
	aS = aP
p:
	if aS == 0 {
		goto X
	}
	bF = F + 1
	bG = bl - bF
	if w <= bG {
		n = bF
		bm = bG
		goto Q
	}
h:
	dH = Fn9696(m, c+24, c+8)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto i
	}
	dN = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < dN {
		goto Y
	}
	dO = *I(p.Add(a, v(u(c))+8))
	cv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 1))) = b(cv)
	*I(p.Add(a, v(u(c))+12)) = cv
q:
	dP = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < dP {
		goto Z
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	dR = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, dQ, dR&2147483647)
	a = m.M
Z:
	dS = *I(p.Add(a, v(u(c))+28))
	al = i(*S(p.Add(a, v(u(c))+35)))
	dT = base.B2i32(al < 0)
	if al < 0 {
		goto aa
	}
	cx = al
ab:
	if cx == 0 {
		cF = al
		goto r
	}
	dU = *I(p.Add(a, v(u(c))+24))
	if al < 0 {
		goto ac
	}
	cy = c + 24
ad:
	cz = Fn52209(m, 0, cy, 16)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+48)) = cz
	if cz != 0 {
		goto ae
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if cA == cB {
		goto af
	}
	be = cA
ag:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	if cC == 0 {
		goto ah
	}
	Fn9058(m, cC)
	a = m.M
ah:
	cD = be + 4
	if cD != cB {
		be = cD
		goto ag
	}
af:
	dW = Fn7950(m, l0+36, 405526, 54)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto d
	}
	dY = i(*B(p.Add(a, v(u(c))+19)))
	cE = dY
F:
	if -1 < base.I32_extend8_s(cE) {
		goto ai
	}
	dZ = *I(p.Add(a, v(u(c))+8))
	d0 = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, dZ, d0&2147483647)
	a = m.M
ai:
	d1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < d1 {
		goto aj
	}
	d2 = *I(p.Add(a, v(u(c))+24))
	d3 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, d2, d3&2147483647)
	a = m.M
aj:
	m.G0 = c + 64
	return base.B2i32(aK == 0)
s:
	ec = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(cI) {
		goto ak
	}
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9018(m, ed, ee&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(ec)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	return 0
C:
	cM = *I(p.Add(a, v(u(l0))+24))
	cN = *I(p.Add(a, v(u(l0))+28))
	Fn7948(m, c+8, cM, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		cI = bi
		goto s
	}
	goto j
r:
	if -1 < base.I32_extend8_s(cF) {
		goto al
	}
	eb = *I(p.Add(a, v(u(c))+24))
	cG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 1))) = b(cG)
	*I(p.Add(a, v(u(c))+28)) = cG
	goto j
am:
	ea = i(*B(p.Add(a, v(u(c))+35)))
	cF = ea
	goto r
d:
	d5 = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < d6 {
		goto an
	}
	d7 = *I(p.Add(a, v(u(c))+8))
	d8 = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, d7, d8&2147483647)
	a = m.M
an:
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	{
		m.ExcTag = u(d5)
		m.ExcVals[0] = v(ei)
		m.ExcPending = 1
	}
	cI = d9
	goto s
ae:
	Fn24838(m, l1, c+48)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto d
	}
	goto am
D:
	aK = cP
	goto E
G:
	bk = 0
	*B(p.Add(a, v(u(c))+35)) = b(bk)
	*B(p.Add(a, v(u(c))+24)) = b(bk)
	goto H
i:
	dJ = i(m.ExcTag)
	eh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < dK {
		goto ao
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	dM = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, dL, dM&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(dJ)
		m.ExcVals[0] = v(eh)
		m.ExcPending = 1
	}
	goto d
n:
	c6 = Fn9696(m, c+24, l)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto i
	}
ap:
	c8 = *I(p.Add(a, v(u(c))+24))
	c9 = i(*S(p.Add(a, v(u(c))+35)))
	if c9 < 0 {
		goto aq
	}
	bH = c + 24
ar:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aT = i(*S(p.Add(a, v(u(c))+59)))
	if aT < 0 {
		goto as
	}
	aU = l
at:
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if bI != db {
		goto q
	}
	bJ = 0
	dc = *I(p.Add(a, v(u(c))+52))
	if aT < bJ {
		goto au
	}
	y = aT
av:
	if y == 0 {
		b6 = bJ
		goto aw
	}
	dd = *I(p.Add(a, v(u(c))+8))
	au = i(*S(p.Add(a, v(u(c))+19)))
	de = base.B2i32(au < 0)
	if au < 0 {
		goto ax
	}
	av = c + 8
ay:
	df = *I(p.Add(a, v(u(c))+12))
	if au < 0 {
		goto az
	}
	aw = au
aA:
	aV = av + aw
	if aw < y {
		goto t
	}
	z = base.I32_extend8_s(bI)
	bK = aw
	o = av
aB:
	V = bK - y
	ax = V + 1
	bL = 0
	if o&3 == bL {
		goto u
	}
	if ax == 0 {
		goto u
	}
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if dg != z&255 {
		goto aC
	}
	G = o
	H = ax
f:
	aA = G
	bW = H
aD:
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if dm != z&255 {
		goto aE
	}
	ac = aA
aF:
	if ac == 0 {
		goto t
	}
	aZ = 0
	if y == aZ {
		a2 = aZ
		goto v
	}
	a0 = ac
	a1 = aU
	bY = y
aG:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	if bZ != b0 {
		goto aH
	}
	b1 = 1
	b2 = bY + -1
	if b2 != 0 {
		a0 = a0 + b1
		a1 = a1 + b1
		bY = b2
		goto aG
	}
	a2 = aZ
v:
	if a2 == 0 {
		a3 = ac
		goto aI
	}
	b3 = ac + 1
	b4 = aV - b3
	if y <= b4 {
		bK = b4
		o = b3
		goto aB
	}
t:
	a3 = aV
aI:
	if a3 == aV {
		goto aJ
	}
	b5 = a3 - av
aK:
	b6 = b5
aw:
	b7 = Fn7955(m, c+36, c+8, 0, b6, c+63)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto i
	}
	do = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < do {
		goto aL
	}
	dp = *I(p.Add(a, v(u(c))+24))
	dq = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, dp, dq&2147483647)
	a = m.M
aL:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(b7+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = dr
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = eg
	ds = *I(p.Add(a, v(u(c))+52))
	aB = i(*S(p.Add(a, v(u(c))+59)))
	dt = base.B2i32(aB < 0)
	if aB < 0 {
		goto aM
	}
	A = aB
aN:
	if A != 0 {
		goto aO
	}
	cu = 1
aP:
	dF = Fn16251(m, c+8, 0, cu)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto i
	}
	goto ap
I:
	w = cT
	goto J
K:
	ao = cV
	goto L
M:
	ap = cX
	goto N
O:
	aL = cY
	goto P
X:
	if F == bl {
		goto h
	}
	if F-ap == -1 {
		goto h
	}
	goto n
k:
	F = 0
	goto U
a:
	if r == 0 {
		goto k
	}
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if c3 == x&255 {
		aO = d
		as = e
		goto w
	}
	if u(e) < 4 {
		aO = d
		as = e
		goto w
	}
	ar = d
	aM = e
aQ:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bv = c4 ^ x&255*16843009
	bw = -2139062144
	if (16843008-bv|bv)&bw != bw {
		D = ar
		E = aM
		goto e
	}
	bx = ar + 4
	aN = aM + -4
	if 3 < u(aN) {
		ar = bx
		aM = aN
		goto aQ
	}
	aO = bx
	as = aN
w:
	if as == 0 {
		goto k
	}
	D = aO
	E = as
	goto e
o:
	r = base.B2i32(aq != bn)
	d = n
	e = aq
	goto a
R:
	bf = 0
	O = N + bf
	bo = base.B2i32(O != bf)
	P = n + 1
	if P&3 == bf {
		r = bo
		d = P
		e = O
		goto a
	}
	if O == 0 {
		r = bo
		d = P
		e = O
		goto a
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if c0 == x&255 {
		D = P
		E = O
		goto e
	}
	Q = N + -1
	bp = 0
	bq = base.B2i32(Q != bp)
	R = n + 2
	if R&3 == bp {
		r = bq
		d = R
		e = Q
		goto a
	}
	if Q == 0 {
		r = bq
		d = R
		e = Q
		goto a
	}
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if c1 == x&255 {
		D = R
		E = Q
		goto e
	}
	T = N + -2
	br = 0
	bs = base.B2i32(T != br)
	bt = 3
	U = n + bt
	if U&bt == br {
		r = bs
		d = U
		e = T
		goto a
	}
	if T == 0 {
		r = bs
		d = U
		e = T
		goto a
	}
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if c2 == x&255 {
		D = U
		E = T
		goto e
	}
	bu = N + -3
	r = base.B2i32(bu != 0)
	d = n + 4
	e = bu
	goto a
T:
	bz = by + -1
	if bz != 0 {
		at = at + 1
		by = bz
		goto S
	}
	goto k
W:
	aS = bB - bC
	goto p
aq:
	bH = c8
	goto ar
as:
	aU = da
	goto at
au:
	y = dc
	goto av
ax:
	av = dd
	goto ay
az:
	aw = df
	goto aA
l:
	ac = 0
	goto aF
b:
	if s == 0 {
		goto l
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if dk == z&255 {
		aY = f
		az = g
		goto x
	}
	if u(g) < 4 {
		aY = f
		az = g
		goto x
	}
	ay = f
	aW = g
aR:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bT = dl ^ z&255*16843009
	bU = -2139062144
	if (16843008-bT|bT)&bU != bU {
		G = ay
		H = aW
		goto f
	}
	bV = ay + 4
	aX = aW + -4
	if 3 < u(aX) {
		ay = bV
		aW = aX
		goto aR
	}
	aY = bV
	az = aX
x:
	if az == 0 {
		goto l
	}
	G = aY
	H = az
	goto f
u:
	s = base.B2i32(ax != bL)
	f = o
	g = ax
	goto b
aC:
	bg = 0
	W = V + bg
	bM = base.B2i32(W != bg)
	X = o + 1
	if X&3 == bg {
		s = bM
		f = X
		g = W
		goto b
	}
	if W == 0 {
		s = bM
		f = X
		g = W
		goto b
	}
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if dh == z&255 {
		G = X
		H = W
		goto f
	}
	Y = V + -1
	bN = 0
	bO = base.B2i32(Y != bN)
	Z = o + 2
	if Z&3 == bN {
		s = bO
		f = Z
		g = Y
		goto b
	}
	if Y == 0 {
		s = bO
		f = Z
		g = Y
		goto b
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if di == z&255 {
		G = Z
		H = Y
		goto f
	}
	aa = V + -2
	bP = 0
	bQ = base.B2i32(aa != bP)
	bR = 3
	ab = o + bR
	if ab&bR == bP {
		s = bQ
		f = ab
		g = aa
		goto b
	}
	if aa == 0 {
		s = bQ
		f = ab
		g = aa
		goto b
	}
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if dj == z&255 {
		G = ab
		H = aa
		goto f
	}
	bS = V + -3
	s = base.B2i32(bS != 0)
	f = o + 4
	g = bS
	goto b
aE:
	bX = bW + -1
	if bX != 0 {
		aA = aA + 1
		bW = bX
		goto aD
	}
	goto l
aH:
	a2 = bZ - b0
	goto v
aJ:
	b5 = -1
	goto aK
aO:
	du = *I(p.Add(a, v(u(c))+8))
	aC = i(*S(p.Add(a, v(u(c))+19)))
	dv = base.B2i32(aC < 0)
	if aC < 0 {
		goto aS
	}
	aD = c + 8
aT:
	dw = *I(p.Add(a, v(u(c))+12))
	if aC < 0 {
		goto aU
	}
	aE = aC
aV:
	a4 = aD + aE
	if aE < A {
		goto y
	}
	dx = *I(p.Add(a, u(l)))
	if aB < 0 {
		goto aW
	}
	a5 = l
aX:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	b8 = aE
	q = aD
aY:
	ad = b8 - A
	aF = ad + 1
	b9 = 0
	if q&3 == b9 {
		goto z
	}
	if aF == 0 {
		goto z
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if dy != C&255 {
		goto aZ
	}
	K = q
	L = aF
g:
	aI = K
	ck = L
a0:
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if dE != C&255 {
		goto a1
	}
	ak = aI
a2:
	if ak == 0 {
		goto y
	}
	a9 = 0
	if A == a9 {
		bc = a9
		goto A
	}
	ba = ak
	bb = a5
	cm = A
a3:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	if cn != co {
		goto a4
	}
	cp = 1
	cq = cm + -1
	if cq != 0 {
		ba = ba + cp
		bb = bb + cp
		cm = cq
		goto a3
	}
	bc = a9
A:
	if bc == 0 {
		bd = ak
		goto a5
	}
	cr = ak + 1
	cs = a4 - cr
	if A <= cs {
		b8 = cs
		q = cr
		goto aY
	}
y:
	bd = a4
a5:
	if bd == a4 {
		goto a6
	}
	ct = bd - aD + 1
a7:
	cu = ct
	goto aP
aM:
	A = ds
	goto aN
aS:
	aD = du
	goto aT
aU:
	aE = dw
	goto aV
aW:
	a5 = dx
	goto aX
m:
	ak = 0
	goto a2
c:
	if t == 0 {
		goto m
	}
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if dC == C&255 {
		a8 = h
		aH = k
		goto B
	}
	if u(k) < 4 {
		a8 = h
		aH = k
		goto B
	}
	aG = h
	a6 = k
a8:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	ch = dD ^ C&255*16843009
	ci = -2139062144
	if (16843008-ch|ch)&ci != ci {
		K = aG
		L = a6
		goto g
	}
	cj = aG + 4
	a7 = a6 + -4
	if 3 < u(a7) {
		aG = cj
		a6 = a7
		goto a8
	}
	a8 = cj
	aH = a7
B:
	if aH == 0 {
		goto m
	}
	K = a8
	L = aH
	goto g
z:
	t = base.B2i32(aF != b9)
	h = q
	k = aF
	goto c
aZ:
	bh = 0
	ae = ad + bh
	ca = base.B2i32(ae != bh)
	af = q + 1
	if af&3 == bh {
		t = ca
		h = af
		k = ae
		goto c
	}
	if ae == 0 {
		t = ca
		h = af
		k = ae
		goto c
	}
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if dz == C&255 {
		K = af
		L = ae
		goto g
	}
	ag = ad + -1
	cb = 0
	cc = base.B2i32(ag != cb)
	ah = q + 2
	if ah&3 == cb {
		t = cc
		h = ah
		k = ag
		goto c
	}
	if ag == 0 {
		t = cc
		h = ah
		k = ag
		goto c
	}
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if dA == C&255 {
		K = ah
		L = ag
		goto g
	}
	ai = ad + -2
	cd = 0
	ce = base.B2i32(ai != cd)
	cf = 3
	aj = q + cf
	if aj&cf == cd {
		t = ce
		h = aj
		k = ai
		goto c
	}
	if ai == 0 {
		t = ce
		h = aj
		k = ai
		goto c
	}
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if dB == C&255 {
		K = aj
		L = ai
		goto g
	}
	cg = ad + -3
	t = base.B2i32(cg != 0)
	h = q + 4
	k = cg
	goto c
a1:
	cl = ck + -1
	if cl != 0 {
		aI = aI + 1
		ck = cl
		goto a0
	}
	goto m
a4:
	bc = cn - co
	goto A
a6:
	ct = 0
	goto a7
Y:
	cw = 0
	*B(p.Add(a, v(u(c))+19)) = b(cw)
	*B(p.Add(a, v(u(c))+8)) = b(cw)
	goto q
aa:
	cx = dS
	goto ab
ac:
	cy = dU
	goto ad
al:
	cH = 0
	*B(p.Add(a, v(u(c))+35)) = b(cH)
	*B(p.Add(a, v(u(c))+24)) = b(cH)
	goto j
}
func Fn25439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, c, s, Q, t, R, T, V, w, W, X, d, Y, Z, aa, e i
	var ab, ac, ad, ae, af, x, ag, ah, ai, aj, ak, al, y, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, n, aO, aP, aQ, f, aR, aS i
	var aT, g, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, z i
	var A, a7, a8, a9, ba, bb, bc, bd, C, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, D, bP i
	var bQ, bR, E, r, F, bS, bT, o, G, q, bU, bV, bW, bX, bY, H i
	var h, bZ, b0, K, L, l, b1, b2 i
	var b3, b4, b5, b6, b7, b8, N, O, b9, ca j
	_, _, _, _, _, _ = bj, bl, bn, bp, bv, bx
	P = m.G0
	c = P - 96
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 156, 1))))
	if Q&1 == 0 {
		goto n
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	*I(p.Add(a, v(u(t))+20)) = R | 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 88
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = 0
h:
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+20)) = O
	*I(p.Add(a, v(u(c))+16)) = l1
	br = *I(p.Add(a, v(u(l0))+244))
	bs = Fn18582(m, l1, br, 0, c+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto o
	}
	bx = Fn18578(m, c+16)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bs != 0 {
		goto e
	}
	bz = Fn25431(m, l0, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto e
	}
	bB = *I(p.Add(a, v(u(l0))+28))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 332, 4)))
	if bD != 0 {
		goto i
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 69, 1))) = b(bF)
	bG = Fn28316(m, l1, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto p
	}
	bI = *I(p.Add(a, v(u(l1))+v(k[18])))
	bJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 69, 1))) = b(bJ)
	o = 1
f:
	G = l0 + 260
q:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if q != 0 {
		goto r
	}
	Fn27008(m, c+84, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	K = o
s:
	L = c + 84
	l = *I(p.Add(a, v(u(c))+88))
	if l == 0 {
		goto t
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn25118(m, L, b1)
	a = m.M
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn25118(m, L, b2)
	a = m.M
	Fn25124(m, l+16)
	a = m.M
	Fn9018(m, l, 48)
	a = m.M
t:
	m.G0 = c + 96
	return K
a:
	bY = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = c + 84
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if h == 0 {
		goto u
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn25118(m, H, bZ)
	a = m.M
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn25118(m, H, b0)
	a = m.M
	Fn25124(m, h+16)
	a = m.M
	Fn9018(m, h, 48)
	a = m.M
u:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	return 0
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if D == 0 {
		goto v
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn23139(m, l1, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, v(u(l0))+272))
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4))) = E
	*I(p.Add(a, v(u(l0))+272)) = E
v:
	r = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	if F == r {
		o = r
		goto f
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 308, 4)))
	m.T0[bS].(func(*base.Module, i))(m, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	o = r
	goto f
p:
	bL = Fn28313(m, l1, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(l1))+v(k[18])))
	bO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 69, 1))) = b(bO)
	if bL != 0 {
		o = 1
		goto f
	}
	goto i
e:
	Fn25440(m, l0, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	K = 1
	goto s
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = 0
	*I(p.Add(a, v(u(c))+84)) = c + 88
	T = *I(p.Add(a, v(u(s))+144))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 193, 1))))
	if V&8 == 0 {
		goto h
	}
	*J(p.Add(a, v(u(c))+76)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	W = *I(p.Add(a, v(u(l0))+244))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	d = Fn11138(m, c+16, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+244))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	e = Fn11138(m, c+64, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto j
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, w, d, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		goto w
	}
	x = *I(p.Add(a, v(u(l0))+244))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	ai = *I(p.Add(a, v(u(l0))+248))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 144, 4)))
	ak = Fn27078(m, l1, ag, ah, aj, 10, c+76)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		goto k
	}
w:
	y = *I(p.Add(a, v(u(l0))+244))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	ap = *I(p.Add(a, v(u(l0))+248))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 144, 4)))
	ar = Fn27085(m, l1, am, an, ao, 10, aq, c+76, c+84)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto k
	}
	at = *I(p.Add(a, v(u(c))+80))
	if at == 0 {
		goto x
	}
	b3 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4))))
	au = Fn15020(m, l1+776, c+76, b3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aK {
		goto y
	}
	aL = *I(p.Add(a, u(e)))
	Fn9058(m, aL)
	a = m.M
y:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aM {
		goto z
	}
	aN = *I(p.Add(a, u(d)))
	Fn9058(m, aN)
	a = m.M
z:
	if au != 0 {
		goto c
	}
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+16)) = n
	base.MemoryFill(m, c+20, i(0), i(40))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	*I(p.Add(a, v(u(c))+60)) = aO
	*I(p.Add(a, v(u(n))+184)) = c + 16
	*I(p.Add(a, v(u(c))+12)) = 0
	aP = *I(p.Add(a, v(u(l0))+244))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	f = Fn11138(m, c+64, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	aS = *I(p.Add(a, v(u(l0))+244))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 16, 4)))
	g = Fn11138(m, c, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto m
	}
	aV = Fn46957(m, n, f, g, c+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto A
	}
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a3 {
		goto B
	}
	a4 = *I(p.Add(a, u(g)))
	Fn9058(m, a4)
	a = m.M
B:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a5 {
		goto C
	}
	a6 = *I(p.Add(a, u(f)))
	Fn9058(m, a6)
	a = m.M
C:
	if aV != 0 {
		goto g
	}
	z = 1
	A = *I(p.Add(a, v(u(l0))+244))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	a9 = *I(p.Add(a, v(u(l0))+248))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 144, 4)))
	bb = *I(p.Add(a, v(u(c))+12))
	bc = Fn27082(m, l1, z, a7, a8, ba, bb, 0, z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto d
	}
	if bc != 0 {
		goto g
	}
	C = *I(p.Add(a, v(u(l0))+244))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	bg = Fn27024(m, l1, be, bf, 1, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	if bg != 0 {
		goto g
	}
	bl = Fn46843(m, c+16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto h
c:
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+20)) = N
	*I(p.Add(a, v(u(c))+16)) = l1
	bp = Fn18578(m, c+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto e
k:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aG {
		goto D
	}
	aH = *I(p.Add(a, u(e)))
	Fn9058(m, aH)
	a = m.M
D:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aI {
		goto c
	}
	aJ = *I(p.Add(a, u(d)))
	Fn9058(m, aJ)
	a = m.M
	goto c
x:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aC {
		goto E
	}
	aD = *I(p.Add(a, u(e)))
	Fn9058(m, aD)
	a = m.M
E:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aE {
		goto l
	}
	aF = *I(p.Add(a, u(d)))
	Fn9058(m, aF)
	a = m.M
	goto l
j:
	az = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aA {
		goto F
	}
	aB = *I(p.Add(a, u(d)))
	Fn9058(m, aB)
	a = m.M
F:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
b:
	aw = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ax {
		goto G
	}
	ay = *I(p.Add(a, u(e)))
	Fn9058(m, ay)
	a = m.M
G:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto j
g:
	bn = Fn46843(m, c+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
d:
	bi = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bj = Fn46843(m, c+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto a
m:
	a0 = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a1 {
		goto H
	}
	a2 = *I(p.Add(a, u(f)))
	Fn9058(m, a2)
	a = m.M
H:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto d
A:
	aX = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aY {
		goto I
	}
	aZ = *I(p.Add(a, u(g)))
	Fn9058(m, aZ)
	a = m.M
I:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto m
o:
	bu = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = Fn18578(m, c+16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto a
r:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	Fn27006(m, c+84, bV, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	G = q + 4
	goto q
}
func Fn27527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, s, as, at, au, av, ab, aw, ax, ay, az, aA, aB, t, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, g, aL, o, aM, aN, w, aO, aP i
	var c, aQ, aR, x, ac, aS, y, ad, e, ae, z, aT, aU, aV, af, h i
	var aW, A, C, aX, aY, D, ag, q, ah, E, ai, F, aZ, G, H, a0 i
	var K, L, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, d i
	var be, bf, N, aj, bg, O, ak, f, al, P, bh, bi, bj, am, l, bk i
	var Q, R, bl, bm, T, an, r, ao, V, ap, W, bn, X, Y, bo, Z i
	var aa, bp, bq, aq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, n i
	var bC, bD, bE, bF, bG, bH j
	_, _, _, _, _, _ = a1, a4, br, bu, bw, by
	ar = m.G0
	b = ar - 48
	m.G0 = b
	s = 1
	if l0 == 0 {
		n = s
		goto b
	}
	if l2 == 0 {
		n = s
		goto b
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4))) = 0
	as = *I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA32(m, u(as), 4, 8)))
	au = m.T0[at].(func(*base.Module, i) i)(m, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		n = s
		goto b
	}
	*I(p.Add(a, base.MemoryEA32(m, u(b), 44, 48))) = 0
	ab = Fn9012(m, 172)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = i(*S(p.Add(a, base.MemoryEA32(m, u(l1), 11, 12))))
	if ax < 0 {
		goto o
	}
	ay = *I(p.Add(a, base.MemoryEA32(m, u(l1+8), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(b+40), 0, 4))) = ay
	bC = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+32)) = bC
p:
	t = Fn27517(m, ab, b+32, l2, 1, b+44)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto q
	}
	aI = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aI {
		goto r
	}
	aJ = *I(p.Add(a, v(u(b))+32))
	aK = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
r:
	g = Fn9012(m, 4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4))) = 0
	o = Fn9012(m, 136)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto s
	}
	w = 0
	*I(p.Add(a, base.MemoryEA32(m, u(o), 132, 136))) = w
	*I(p.Add(a, u(o))) = w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(132), 4))), u(w))
	*I(p.Add(a, u(g))) = o
	aO = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17926725, 17926726))))
	if aO != 1 {
		goto f
	}
	aP = *I(p.Add(a, v(u(b))+44))
	if aP == 0 {
		goto f
	}
	c = Fn9626(m, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	x = 0
	ac = Fn64572(m, aR, 65536, x, x)
	a = m.M
	if ac == x {
		goto t
	}
	*J(p.Add(a, base.MemoryEA32(m, u(ac), 0, 8))) = 1
t:
	aS = *I(p.Add(a, u(c)))
	y = 0
	ad = Fn64572(m, aS, 2, y, y)
	a = m.M
	if ad == y {
		goto u
	}
	*J(p.Add(a, base.MemoryEA32(m, u(ad), 0, 8))) = 15006
u:
	e = 53
v:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[20]))), 0, 1))))
	if ae == 47 {
		goto g
	}
	if ae == 92 {
		goto g
	}
	e = e + -1
	goto v
b:
	m.G0 = b + 48
	return n
a:
	return 0
h:
	aH = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, ab, 172)
	a = m.M
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
o:
	az = *I(p.Add(a, u(l1)))
	aA = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, b+32, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto h
	}
	goto p
q:
	aD = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 43, 44))))
	if -1 < aE {
		goto w
	}
	aF = *I(p.Add(a, v(u(b))+32))
	aG = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto h
s:
	aN = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, g, 4)
	a = m.M
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
x:
	by = Fn9629(m, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn27525(m, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn9018(m, bA, 4)
	a = m.M
	n = 1
	goto b
f:
	a6 = *I(p.Add(a, base.MemoryEA32(m, u(t), 12, 16)))
	if a6 == 0 {
		goto i
	}
	a7 = *I(p.Add(a, u(l2)))
	a8 = *I(p.Add(a, base.MemoryEA32(m, u(a7), 8, 12)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto i
	}
	bb = Fn27525(m, g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn9018(m, bb, 4)
	a = m.M
	n = 1
	goto b
g:
	z = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&37383663779840 == 0 {
		h = z
		goto c
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[21]))), 0, 1))))
	if aT != 112 {
		h = z
		goto c
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[22]))), 0, 1))))
	if aU != 108 {
		h = z
		goto c
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[23]))), 0, 1))))
	if aV == 95 {
		goto y
	}
	af = 0
z:
	h = af
c:
	if h == 0 {
		goto j
	}
	aW = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aW, 512, A, A)
	a = m.M
	if C == A {
		goto j
	}
	*I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4))) = h
	aX = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(C), 4, 8))) = aX
j:
	aY = *I(p.Add(a, u(c)))
	D = 0
	ag = Fn64572(m, aY, 128, D, D)
	a = m.M
	if ag == D {
		goto A
	}
	*J(p.Add(a, base.MemoryEA32(m, u(ag), 0, 8))) = 76
A:
	q = 49
B:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[23]))), 0, 1))))
	if ah == 47 {
		goto k
	}
	if ah == 92 {
		goto k
	}
	E = -1
	ai = q + E
	if ai != E {
		q = ai
		goto B
	}
	F = E
C:
	aZ = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, aZ, 64, G, G)
	a = m.M
	if H == G {
		goto D
	}
	*I(p.Add(a, base.MemoryEA32(m, u(H), 4, 8))) = 48 - F
	*I(p.Add(a, u(H))) = F + 507555
D:
	a0 = *I(p.Add(a, u(c)))
	K = 0
	L = Fn64572(m, a0, 256, K, K)
	a = m.M
	if L == K {
		goto E
	}
	*I(p.Add(a, base.MemoryEA32(m, u(L), 4, 8))) = 14
	*I(p.Add(a, u(L))) = 85714
E:
	a1 = Fn9627(m, c, 15006, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto F
	}
	goto x
y:
	af = 305676
	goto z
F:
	a3 = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn9629(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
k:
	F = q
	goto C
i:
	if l3 != 0 {
		goto d
	}
	bd = *I(p.Add(a, v(u(t))+12))
	if bd == 0 {
		goto d
	}
	d = Fn9626(m, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	N = 0
	aj = Fn64572(m, bf, 65536, N, N)
	a = m.M
	if aj == N {
		goto G
	}
	*J(p.Add(a, base.MemoryEA32(m, u(aj), 0, 8))) = 0
G:
	bg = *I(p.Add(a, u(d)))
	O = 0
	ak = Fn64572(m, bg, 2, O, O)
	a = m.M
	if ak == O {
		goto H
	}
	*J(p.Add(a, base.MemoryEA32(m, u(ak), 0, 8))) = 13602
H:
	f = 53
I:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[20]))), 0, 1))))
	if al == 47 {
		goto l
	}
	if al == 92 {
		goto l
	}
	f = f + -1
	goto I
d:
	*I(p.Add(a, u(l0))) = g
	n = 0
	goto b
l:
	P = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&37383663779840 == 0 {
		l = P
		goto e
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if bh != 112 {
		l = P
		goto e
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[22]))), 0, 1))))
	if bi != 108 {
		l = P
		goto e
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[23]))), 0, 1))))
	if bj == 95 {
		goto J
	}
	am = 0
K:
	l = am
e:
	if l == 0 {
		goto m
	}
	bk = *I(p.Add(a, u(d)))
	Q = 0
	R = Fn64572(m, bk, 512, Q, Q)
	a = m.M
	if R == Q {
		goto m
	}
	*I(p.Add(a, base.MemoryEA32(m, u(R), 0, 4))) = l
	bl = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(R), 4, 8))) = bl
m:
	bm = *I(p.Add(a, u(d)))
	T = 0
	an = Fn64572(m, bm, 128, T, T)
	a = m.M
	if an == T {
		goto L
	}
	*J(p.Add(a, base.MemoryEA32(m, u(an), 0, 8))) = 88
L:
	r = 49
M:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[23]))), 0, 1))))
	if ao == 47 {
		goto n
	}
	if ao == 92 {
		goto n
	}
	V = -1
	ap = r + V
	if ap != V {
		r = ap
		goto M
	}
	W = V
N:
	bn = *I(p.Add(a, u(d)))
	X = 0
	Y = Fn64572(m, bn, 64, X, X)
	a = m.M
	if Y == X {
		goto O
	}
	*I(p.Add(a, base.MemoryEA32(m, u(Y), 4, 8))) = 48 - W
	*I(p.Add(a, u(Y))) = W + 507555
O:
	bo = *I(p.Add(a, u(d)))
	Z = 0
	aa = Fn64572(m, bo, 256, Z, Z)
	a = m.M
	if aa == Z {
		goto P
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aa), 4, 8))) = 14
	*I(p.Add(a, u(aa))) = 85714
P:
	bp = *I(p.Add(a, u(l1)))
	bq = i(*S(p.Add(a, v(u(l1))+11)))
	if bq < 0 {
		goto Q
	}
	aq = l1
R:
	*I(p.Add(a, u(b))) = aq
	br = Fn9627(m, d, 13602, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto S
	}
	bw = Fn9629(m, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
J:
	am = 305676
	goto K
S:
	bt = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bu = Fn9629(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
n:
	W = r
	goto N
Q:
	aq = bp
	goto R
}
func Fn30055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32) int32 {
	a := m.M
	var aw, c, ax, K, e, L, ay, N, az, O, f, P, aA, Q, aB, R i
	var g, S, aC, aD, T, h, U, aE, aF, o, V, W, aG, q, X, aH i
	var r, Y, aI, s, Z, aa, ab, ac, ad, aJ, k, ae, aK, af, t, aL i
	var aM, ag, w, aN, x, aO, ah, y, aP, aQ, ai, z, aR, A, aj, l i
	var ak, aS, al, B, aT, aU, am, C, aV, E, aW, an, F, aX, aY, ao i
	var G, aZ, H, n, ap, aq, ar, b i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf d
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv d
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, as, bJ, bK d
	var bL, bM, bN, bO, at, bP, bQ, bR, bS, bT, bU, bV, bW, au, bX, bY d
	var bZ, b0, b1, b2, b3 d
	var av j
	aw = m.G0
	c = aw - 128
	m.G0 = c
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l22)), 0, 8))) = a0
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l15)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l24)), 0, 8))) = a1
	ax = m.G0
	K = 32
	e = ax - K
	m.G0 = e
	L = e + 16
	Fn29839(m, l0, L)
	a = m.M
	Fn29839(m, l2, e)
	a = m.M
	ay = Fn29840(m, L, e)
	a = m.M
	m.G0 = e + K
	if ay == 0 {
		goto b
	}
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = a3
	av = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = av
	N = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = av
	b = N
a:
	m.G0 = c + 128
	return b
b:
	az = m.G0
	O = 32
	f = az - O
	m.G0 = f
	P = f + 16
	Fn29839(m, l0, P)
	a = m.M
	Fn29839(m, l3, f)
	a = m.M
	aA = Fn29840(m, P, f)
	a = m.M
	m.G0 = f + O
	if aA != 0 {
		a4 = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = a4
		a5 = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = a5
		*J(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = 0
		Q = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = Q
		a6 = *D(p.Add(a, u(l24)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = a6
		b = Q
		goto a
	}
	aB = m.G0
	R = 32
	g = aB - R
	m.G0 = g
	S = g + 16
	Fn29839(m, l1, S)
	a = m.M
	Fn29839(m, l2, g)
	a = m.M
	aC = Fn29840(m, S, g)
	a = m.M
	m.G0 = g + R
	if aC != 0 {
		a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = a7
		a8 = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = a8
		a9 = *D(p.Add(a, u(l22)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = a9
		*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 2
		*J(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = 0
		b = 1
		goto a
	}
	aD = m.G0
	T = 32
	h = aD - T
	m.G0 = h
	U = h + 16
	Fn29839(m, l1, U)
	a = m.M
	Fn29839(m, l3, h)
	a = m.M
	aE = Fn29840(m, U, h)
	a = m.M
	m.G0 = h + T
	if aE != 0 {
		ba = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = ba
		bb = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bb
		bc = *D(p.Add(a, u(l22)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bc
		*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 2
		bd = *D(p.Add(a, u(l24)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bd
		b = 1
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l18)), 0, 4)))
	if aF != 0 {
		goto c
	}
	o = 0
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l16)), 0, 8)))
	bf = *D(p.Add(a, u(l15)))
	if base.F64_le(be, bf) == o {
		b = o
		goto a
	}
	V = 8
	bg = Fn29860(m, l16+V, l15+V)
	a = m.M
	if base.F64_le(base.F64_abs(bg), d(1.5707963267948966)) == 0 {
		b = o
		goto a
	}
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bh
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = 0
	W = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = W
	bj = *D(p.Add(a, u(l16)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bj
	b = W
	goto a
c:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l18)), 4, 4)))
	if aG != 0 {
		goto d
	}
	q = 0
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l17)), 0, 8)))
	bl = *D(p.Add(a, u(l15)))
	if base.F64_le(bk, bl) == q {
		b = q
		goto a
	}
	X = 8
	bm = Fn29860(m, l17+X, l15+X)
	a = m.M
	if base.F64_le(base.F64_abs(bm), d(1.5707963267948966)) == 0 {
		b = q
		goto a
	}
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bn
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bo
	bp = *D(p.Add(a, u(l12)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 2
	bq = *D(p.Add(a, u(l17)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bq
	b = 1
	goto a
d:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l18)), 8, 4)))
	if aH != 0 {
		goto e
	}
	r = 0
	br = *D(p.Add(a, base.MemoryEA(m, v(u(l13)), 0, 8)))
	bs = *D(p.Add(a, u(l12)))
	if base.F64_le(br, bs) == r {
		b = r
		goto a
	}
	Y = 8
	bt = Fn29860(m, l13+Y, l12+Y)
	a = m.M
	if base.F64_le(base.F64_abs(bt), d(1.5707963267948966)) == 0 {
		b = r
		goto a
	}
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bu
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bv
	bw = *D(p.Add(a, u(l13)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bw
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = 0
	b = 1
	goto a
e:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l18)), 12, 4)))
	if aI != 0 {
		goto f
	}
	s = 0
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 8)))
	by = *D(p.Add(a, u(l12)))
	if base.F64_le(bx, by) == s {
		b = s
		goto a
	}
	Z = 8
	bz = Fn29860(m, l14+Z, l12+Z)
	a = m.M
	if base.F64_le(base.F64_abs(bz), d(1.5707963267948966)) == 0 {
		b = s
		goto a
	}
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bA
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bB
	bC = *D(p.Add(a, u(l14)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bC
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 4
	bD = *D(p.Add(a, u(l15)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bD
	b = 1
	goto a
f:
	aa = 0
	ab = 8
	ac = l12 + ab
	ad = l15 + ab
	aJ = Fn30066(m, l4, l5, l6, l7, ac, l8, l9, l10, l11, ad, l20, l21, l19)
	a = m.M
	if aJ == aa {
		b = aa
		goto a
	}
	Fn30048(m, c+88, l4, l5, l20, l21, l19)
	a = m.M
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bE
	bF = Fn29860(m, c+96, ac)
	a = m.M
	if base.F64_le(base.F64_abs(bF), d(1.5707963267948966)) != 0 {
		goto g
	}
	bG = *D(p.Add(a, u(l23)))
	*D(p.Add(a, u(l23))) = base.F64_neg(bG)
g:
	k = c + 48
	bH = *D(p.Add(a, u(l23)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = bH
	bI = *D(p.Add(a, u(l22)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bI
	Fn29578(m, k)
	a = m.M
	as = *D(p.Add(a, u(k)))
	bJ = *D(p.Add(a, v(u(k))+8))
	ae = 0
	aK = m.G0
	af = 16
	t = aK - af
	m.G0 = t
	aL = Fn29441(m, l20, l4, t+15)
	a = m.M
	m.G0 = t + af
	if aL == 0 {
		x = ae
		goto h
	}
	aM = m.G0
	ag = 16
	w = aM - ag
	m.G0 = w
	aN = Fn29441(m, l21, l5, w+15)
	a = m.M
	m.G0 = w + ag
	x = aN
h:
	aO = m.G0
	ah = 16
	y = aO - ah
	m.G0 = y
	aP = Fn29441(m, l20, l6, y+15)
	a = m.M
	m.G0 = y + ah
	if aP == 0 {
		A = ae
		goto i
	}
	aQ = m.G0
	ai = 16
	z = aQ - ai
	m.G0 = z
	aR = Fn29441(m, l21, l7, z+15)
	a = m.M
	m.G0 = z + ai
	A = aR
i:
	if base.F64_ge(as, d(0))&base.F64_le(as, bJ)|x != 0 {
		goto j
	}
	aj = 0
	if A == aj {
		b = aj
		goto a
	}
j:
	Fn30048(m, c+48, l8, l9, l20, l21, l19)
	a = m.M
	bK = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bK
	bL = Fn29860(m, c+56, ad)
	a = m.M
	if base.F64_le(base.F64_abs(bL), d(1.5707963267948966)) != 0 {
		goto k
	}
	bM = *D(p.Add(a, u(l25)))
	*D(p.Add(a, u(l25))) = base.F64_neg(bM)
k:
	l = c + 8
	bN = *D(p.Add(a, u(l25)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bN
	bO = *D(p.Add(a, u(l24)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bO
	Fn29578(m, l)
	a = m.M
	at = *D(p.Add(a, u(l)))
	bP = *D(p.Add(a, v(u(l))+8))
	ak = 0
	aS = m.G0
	al = 16
	B = aS - al
	m.G0 = B
	aT = Fn29441(m, l20, l8, B+15)
	a = m.M
	m.G0 = B + al
	if aT == 0 {
		E = ak
		goto l
	}
	aU = m.G0
	am = 16
	C = aU - am
	m.G0 = C
	aV = Fn29441(m, l21, l9, C+15)
	a = m.M
	m.G0 = C + am
	E = aV
l:
	aW = m.G0
	an = 16
	F = aW - an
	m.G0 = F
	aX = Fn29441(m, l20, l10, F+15)
	a = m.M
	m.G0 = F + an
	if aX == 0 {
		H = ak
		goto m
	}
	aY = m.G0
	ao = 16
	G = aY - ao
	m.G0 = G
	aZ = Fn29441(m, l21, l11, G+15)
	a = m.M
	m.G0 = G + ao
	H = aZ
m:
	n = base.F64_ge(at, d(0))&base.F64_le(at, bP) | E | H
	if n != 1 {
		b = n
		goto a
	}
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = ap
	if E == ap {
		goto n
	}
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bQ
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bR
	Fn30067(m, c+8, l4, l5, l20, l21, l19)
	a = m.M
	bS = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l23))) = bS
	aq = 3
	au = d(0)
o:
	*I(p.Add(a, u(l26))) = aq
	*D(p.Add(a, u(l25))) = au
p:
	if x == 0 {
		goto q
	}
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bX
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bY
	*J(p.Add(a, u(l23))) = 0
	Fn30067(m, c+8, l8, l9, l20, l21, l19)
	a = m.M
	bZ = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l25))) = bZ
	ar = 1
r:
	*I(p.Add(a, u(l26))) = ar
	b = n
	goto a
n:
	if H == 0 {
		goto p
	}
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bT
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bU
	Fn30067(m, c+8, l4, l5, l20, l21, l19)
	a = m.M
	bV = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l23))) = bV
	bW = *D(p.Add(a, u(l15)))
	aq = 4
	au = bW
	goto o
q:
	if A == 0 {
		b = n
		goto a
	}
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = b0
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = b1
	b2 = *D(p.Add(a, u(l12)))
	*D(p.Add(a, u(l23))) = b2
	Fn30067(m, c+8, l8, l9, l20, l21, l19)
	a = m.M
	b3 = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l25))) = b3
	ar = 2
	goto r
}
func Fn34043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aK, c, S, aL, aM, aN, aO, T, aP, aQ, aR, aS, U, V, aT, x i
	var y, z, aU, aV, W, X, aW, A, C, D, Y, Z, aX, aY, E, aa i
	var e, F, ab, ac, ad, g, G, aZ, a0, a1, a2, K, ae, af, a3, a4 i
	var a5, ag, L, a6, ah, a7, o, a8, ai, aj, N, a9, ba, bb, bc, ak i
	var q, bd, be, bf, bg, bh, bi, bj, al, f, O, am, an, ao, bk, bl i
	var k, bm, bn, P, ap, aq, bo, bp, bq, ar, Q, br, as, bs, at, bt i
	var au, bu, bv, bw, bx, by, bz, bA, bB, r, av, bC, s, bD, bE, bF i
	var bG, l, bH, bI, bJ, bK, d, bL, aw, bM, bN, bO, bP, bQ, R, ax i
	var bR, t, bS, ay, az, bT, bU, aA, aB, aC, bV, bW, aD, aE, bX, bY i
	var w, bZ, aF, b0, aG, b1, b2, aH, b3, b4, aI, b5, n i
	var b6, b7, b8, b9, aJ, ca, cb, cc, cd, ce j
	_, _, _ = bL, bP, bS
	aK = m.G0
	c = aK - 416
	m.G0 = c
	S = 1
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aL != S {
		goto f
	}
	aM = *I(p.Add(a, v(u(l2))+80))
	aN = *I(p.Add(a, v(u(l2))+84))
	if u(aM+1) < u(aN) {
		n = S
		goto b
	}
f:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if aO != 1 {
		goto g
	}
	T = 1
	aP = *I(p.Add(a, v(u(l5))+80))
	aQ = *I(p.Add(a, v(u(l5))+84))
	if u(aP+T) < u(aQ) {
		n = T
		goto b
	}
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aS = *I(p.Add(a, v(u(l2))+12))
	U = aR + aS*44
	V = *I(p.Add(a, v(u(l2))+16))
	if -1 < V {
		goto h
	}
	x = U + 4
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = z
	*I(p.Add(a, v(u(c))+408)) = y
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aV = *I(p.Add(a, v(u(l5))+12))
	W = aU + aV*44
	X = *I(p.Add(a, v(u(l5))+16))
	if -1 < X {
		goto j
	}
	A = W + 4
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = D
	*I(p.Add(a, v(u(c))+400)) = C
	Y = *I(p.Add(a, u(l5)))
	Z = *I(p.Add(a, u(l2)))
	aX = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aY
	E = 0
	*I(p.Add(a, v(u(c))+388)) = E
	*I(p.Add(a, v(u(c))+384)) = E
	*I(p.Add(a, v(u(c))+380)) = E
	aa = c + 408
	e = c + 388
	F = c + 384
	ab = c + 380
	ac = c + 396
	ad = c + 392
	g = 24
	G = l5 + g
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aZ + a0*g
	a1 = *I(p.Add(a, u(aa)))
	a2 = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a1 + a2*g + g
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + g
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = K
	ae = K
l:
	af = *I(p.Add(a, u(e)))
	a3 = *I(p.Add(a, u(ab)))
	if af == a3 {
		ag = ae
		goto m
	}
	a4 = Fn32925(m, Z, af, l2+g, G, l9)
	a = m.M
	if a4 != 0 {
		goto n
	}
	a5 = *I(p.Add(a, u(F)))
	ag = a5
m:
	*I(p.Add(a, u(e))) = ag
	o = 1
	*B(p.Add(a, v(u(c))+376)) = b(o)
	*I(p.Add(a, v(u(c))+372)) = z
	*I(p.Add(a, v(u(c))+368)) = y
	a8 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = a8
	Fn30113(m, c+364, o)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = ai
	aj = 24
	*I(p.Add(a, v(u(c))+384)) = ai + aj
	N = l2 + aj
	Fn30113(m, c+364, 1)
	a = m.M
o:
	a9 = *I(p.Add(a, v(u(c))+384))
	ba = *I(p.Add(a, v(u(c))+380))
	if a9 == ba {
		n = o
		goto b
	}
	bb = *I(p.Add(a, v(u(c))+388))
	bc = Fn32925(m, 0-Z, bb, N, G, l9)
	a = m.M
	if bc != 0 {
		n = o
		goto b
	}
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = b6
	ak = l8 + 8
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = b7
	q = 0
	*B(p.Add(a, v(u(c))+328)) = b(q)
	bd = 1
	*B(p.Add(a, v(u(c))+324)) = b(bd)
	*I(p.Add(a, v(u(c))+320)) = z
	*I(p.Add(a, v(u(c))+316)) = y
	be = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = be
	bf = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = bf
	bg = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = bg
	bh = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = bh
	*I(p.Add(a, v(u(c))+296)) = l2
	bi = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+292)) = bi
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+288)) = bj
	*I(p.Add(a, v(u(c))+284)) = q
	*I(p.Add(a, v(u(c))+280)) = q
	*I(p.Add(a, v(u(c))+276)) = q
	al = c + 400
	f = c + 284
	O = c + 280
	am = c + 276
	an = c + 292
	ao = c + 288
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bl = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = bk + bl*k
	bm = *I(p.Add(a, u(al)))
	bn = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = bm + bn*k + k
	P = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = P + k
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	ap = P
p:
	aq = *I(p.Add(a, u(f)))
	bo = *I(p.Add(a, u(am)))
	if aq == bo {
		ar = ap
		goto q
	}
	bp = Fn32925(m, Y, aq, l5+k, N, l9)
	a = m.M
	if bp != 0 {
		goto r
	}
	bq = *I(p.Add(a, u(O)))
	ar = bq
q:
	*I(p.Add(a, u(f))) = ar
	at = 1
	*B(p.Add(a, v(u(c))+272)) = b(at)
	*I(p.Add(a, v(u(c))+268)) = D
	*I(p.Add(a, v(u(c))+264)) = C
	bt = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bt
	Fn30113(m, c+260, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = au
	*I(p.Add(a, v(u(c))+280)) = au + 24
	Fn30113(m, c+260, 1)
	a = m.M
s:
	bu = *I(p.Add(a, v(u(c))+280))
	bv = *I(p.Add(a, v(u(c))+276))
	if bu == bv {
		goto d
	}
	bw = *I(p.Add(a, v(u(c))+284))
	bx = Fn32925(m, 0-Y, bw, G, N, l9)
	a = m.M
	if bx != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	by = *I(p.Add(a, v(u(l2))+12))
	bz = *I(p.Add(a, v(u(l5))+12))
	if by != bz {
		goto a
	}
	bA = *I(p.Add(a, v(u(l2))+16))
	bB = *I(p.Add(a, v(u(l5))+16))
	if bA != bB {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	r = *I(p.Add(a, v(u(c))+292))
	av = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if av < r {
		s = r
		goto e
	}
u:
	if av < r {
		goto a
	}
	w = r
c:
	bZ = *I(p.Add(a, v(u(c))+284))
	aF = 24
	*I(p.Add(a, v(u(c))+284)) = bZ + aF
	b0 = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = b0 + aF
	aG = 1
	*I(p.Add(a, v(u(c))+292)) = w + aG
	Fn30113(m, c+260, aG)
	a = m.M
	b1 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = b1 + 1
	goto s
b:
	m.G0 = c + 416
	return n
h:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	x = aT + V*24
	goto i
j:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	A = aW + X*24
	goto k
n:
	L = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = L + 24
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = a6 + ah
	*I(p.Add(a, u(F))) = L
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a7 + ah
	ae = L
	goto l
v:
	n = 0
	goto b
r:
	Q = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = Q + 24
	br = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	as = 1
	*I(p.Add(a, u(an))) = br + as
	*I(p.Add(a, u(O))) = Q
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(ao))) = bs + as
	ap = Q
	goto p
d:
	b2 = *I(p.Add(a, v(u(c))+388))
	aH = 24
	*I(p.Add(a, v(u(c))+388)) = b2 + aH
	b3 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = b3 + aH
	b4 = *I(p.Add(a, v(u(c))+396))
	aI = 1
	*I(p.Add(a, v(u(c))+396)) = b4 + aI
	Fn30113(m, c+364, aI)
	a = m.M
	b5 = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = b5 + 1
	goto o
a:
	b8 = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = b8
	b9 = *J(p.Add(a, u(ak)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = b9
	l = 0
	*B(p.Add(a, v(u(c))+224)) = b(l)
	*B(p.Add(a, v(u(c))+220)) = b(l)
	*I(p.Add(a, v(u(c))+216)) = D
	*I(p.Add(a, v(u(c))+212)) = C
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bH
	bI = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+204)) = bI
	bJ = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = bJ
	bK = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bK
	*I(p.Add(a, v(u(c))+192)) = l5
	d = c + 40
	aJ = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aJ
	*J(p.Add(a, v(u(d))+8)) = aJ
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841392
	bL = Fn33658(m, c+80)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+100)) = aw
	*I(p.Add(a, v(u(c))+84)) = l0
	*I(p.Add(a, v(u(c))+156)) = aw
	*I(p.Add(a, v(u(c))+140)) = l3
	bM = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+96)) = bM
	ca = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+88)) = ca
	bN = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+152)) = bN
	cb = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+144)) = cb
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bP = Fn33655(m, c+296, c+192, d, l8, l9, l10)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto w
	}
	R = 16
	ax = c + R
	bR = m.G0
	t = bR - R
	m.G0 = t
	Fn33633(m, t+8, l10)
	a = m.M
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = cc
	bS = Fn33670(m, ax, bO)
	a = m.M
	m.G0 = t + R
	ay = c + 8
	az = *I(p.Add(a, v(u(l10))+4))
	bT = *I(p.Add(a, v(u(l10))+16))
	bU = *I(p.Add(a, v(u(l10))+20))
	aA = bT + bU
	aB = base.I32_div_u_s(aA, i(26))
	aC = az + aB<<2
	bV = *I(p.Add(a, v(u(l10))+8))
	if bV != az {
		goto x
	}
	aD = 0
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = aD
	*I(p.Add(a, u(ay))) = aC
	cd = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+24)) = cd
	ce = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+32)) = ce
	aE = Fn33669(m, c+24)
	a = m.M
	if aE == 0 {
		goto z
	}
	bX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bX)
z:
	if aE != 0 {
		goto v
	}
	bY = *I(p.Add(a, v(u(c))+292))
	w = bY
	goto c
e:
	bD = *I(p.Add(a, v(u(c))+288))
	bE = *I(p.Add(a, v(u(c))+392))
	if bD == bE+1 {
		w = s
		goto c
	}
	bF = *I(p.Add(a, v(u(c))+396))
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, v(u(l2))+84))
	if bG+-2 <= s {
		w = s
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bC = *I(p.Add(a, v(u(c))+292))
	s = bC
	goto e
w:
	return 0
x:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = bW + (aA-aB*26)*152
	goto y
}
func Fn36055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aH, c, O, aI, aJ, aK, aL, P, aM, aN, aO, aP, Q, R, aQ, y i
	var z, A, aR, aS, S, T, aT, C, D, E, U, V, aU, aV, g, W i
	var d, F, X, Y, Z, o, G, aW, aX, aY, aZ, aa, ab, ac, a0, a1 i
	var ad, a2, ae, a3, a4, q, a5, af, K, a6, a7, a8, a9, ag, f, ba i
	var bb, bc, bd, r, be, bf, bg, ah, e, L, ai, aj, ak, bh, bi, N i
	var bj, bk, al, am, bl, bm, an, bn, ao, bo, bp, ap, bq, aq, br, bs i
	var bt, bu, bv, bw, bx, by, s, ar, bz, t, bA, bB, bC, bD, k, bE i
	var bF, bG, as, bH, l, bI, at, bJ, bK, bL, bM, bN, au, av, bO, aw i
	var w, bP, ax, bQ, bR, ay, az, aA, bS, bT, aB, aC, bU, bV, x, bW i
	var aD, bX, aE, bY, bZ, aF, b0, b1, aG, b2, n i
	var b3, b4, b5, b6, b7, b8, b9, ca, cb j
	_, _, _ = bI, bM, bP
	aH = m.G0
	c = aH - 400
	m.G0 = c
	O = 1
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != O {
		goto h
	}
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+1) < u(aK) {
		n = O
		goto b
	}
h:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aL != 1 {
		goto i
	}
	P = 1
	aM = *I(p.Add(a, v(u(l5))+64))
	aN = *I(p.Add(a, v(u(l5))+68))
	if u(aM+P) < u(aN) {
		n = P
		goto b
	}
i:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aP = *I(p.Add(a, v(u(l2))+12))
	Q = aO + aP*44
	R = *I(p.Add(a, v(u(l2))+16))
	if -1 < R {
		goto j
	}
	y = Q + 4
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+392)) = A
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aS = *I(p.Add(a, v(u(l5))+12))
	S = aR + aS*44
	T = *I(p.Add(a, v(u(l5))+16))
	if -1 < T {
		goto l
	}
	C = S + 4
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = E
	U = *I(p.Add(a, u(l5)))
	V = *I(p.Add(a, u(l2)))
	aU = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+380)) = aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = aV
	g = 0
	*I(p.Add(a, v(u(c))+372)) = g
	*I(p.Add(a, v(u(c))+368)) = g
	*I(p.Add(a, v(u(c))+364)) = g
	W = c + 392
	d = c + 372
	F = c + 368
	X = c + 364
	Y = c + 380
	Z = c + 376
	o = 24
	G = l5 + o
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aX = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aW + (g-aX)*o
	aY = *I(p.Add(a, u(W)))
	aZ = *I(p.Add(a, v(u(l2))+60))
	aa = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = aY + (g-aZ)*o + aa
	ab = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = ab + aa
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ab
n:
	ac = *I(p.Add(a, u(d)))
	a0 = *I(p.Add(a, u(X)))
	if ac == a0 {
		goto d
	}
	a1 = Fn29994(m, V, ac+-24, l2+o, G, l9)
	a = m.M
	if a1 == 0 {
		goto d
	}
	ad = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = ad + -24
	*I(p.Add(a, u(F))) = ad
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Y))) = a2 + ae
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = a3 + ae
	goto n
b:
	m.G0 = c + 400
	return n
j:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	y = aQ + R*24
	goto k
l:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 28, 4)))
	C = aT + T*24
	goto m
o:
	q = 1
	*B(p.Add(a, v(u(c))+360)) = b(q)
	*I(p.Add(a, v(u(c))+356)) = z
	*I(p.Add(a, v(u(c))+352)) = A
	a5 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = a5
	Fn30283(m, c+348, q)
	a = m.M
	af = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = af
	*I(p.Add(a, v(u(c))+368)) = af + -24
	K = l2 + 24
	Fn30283(m, c+348, 1)
	a = m.M
p:
	a6 = *I(p.Add(a, v(u(c))+368))
	a7 = *I(p.Add(a, v(u(c))+364))
	if a6 == a7 {
		n = q
		goto b
	}
	a8 = *I(p.Add(a, v(u(c))+372))
	a9 = Fn29994(m, 0-V, a8+-24, K, G, l9)
	a = m.M
	if a9 != 0 {
		n = q
		goto b
	}
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = b3
	ag = l8 + 8
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = b4
	f = 0
	*B(p.Add(a, v(u(c))+312)) = b(f)
	ba = 1
	*B(p.Add(a, v(u(c))+308)) = b(ba)
	*I(p.Add(a, v(u(c))+304)) = z
	*I(p.Add(a, v(u(c))+300)) = A
	bb = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bb
	bc = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bc
	*I(p.Add(a, v(u(c))+280)) = l2
	bd = *I(p.Add(a, v(u(c))+368))
	r = -24
	*I(p.Add(a, v(u(c))+292)) = bd + r
	be = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = be + r
	bf = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+276)) = bf
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bg
	*I(p.Add(a, v(u(c))+268)) = f
	*I(p.Add(a, v(u(c))+264)) = f
	*I(p.Add(a, v(u(c))+260)) = f
	ah = c + 384
	e = c + 268
	L = c + 264
	ai = c + 260
	aj = c + 276
	ak = c + 272
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bi = *I(p.Add(a, v(u(l5))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bh + (f-bi)*N
	bj = *I(p.Add(a, u(ah)))
	bk = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = bj + (f-bk)*N + r
	al = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = al + r
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = al
q:
	am = *I(p.Add(a, u(e)))
	bl = *I(p.Add(a, u(ai)))
	if am == bl {
		goto e
	}
	bm = Fn29994(m, U, am+-24, l5+N, K, l9)
	a = m.M
	if bm == 0 {
		goto e
	}
	an = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = an + -24
	*I(p.Add(a, u(L))) = an
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(aj))) = bn + ao
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(ak))) = bo + ao
	goto q
d:
	a4 = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(d))) = a4
	goto o
r:
	n = 0
	goto b
s:
	ap = 1
	*B(p.Add(a, v(u(c))+256)) = b(ap)
	*I(p.Add(a, v(u(c))+252)) = D
	*I(p.Add(a, v(u(c))+248)) = E
	bq = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bq
	Fn30283(m, c+244, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aq
	*I(p.Add(a, v(u(c))+264)) = aq + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	br = *I(p.Add(a, v(u(c))+264))
	bs = *I(p.Add(a, v(u(c))+260))
	if br == bs {
		goto f
	}
	bt = *I(p.Add(a, v(u(c))+268))
	bu = Fn29994(m, 0-U, bt+-24, G, K, l9)
	a = m.M
	if bu != 0 {
		goto f
	}
	if l0 != l3 {
		goto a
	}
	bv = *I(p.Add(a, v(u(l2))+12))
	bw = *I(p.Add(a, v(u(l5))+12))
	if bv != bw {
		goto a
	}
	bx = *I(p.Add(a, v(u(l2))+16))
	by = *I(p.Add(a, v(u(l5))+16))
	if bx != by {
		goto a
	}
	if l6 == 0 {
		goto u
	}
	s = *I(p.Add(a, v(u(c))+276))
	ar = *I(p.Add(a, v(u(c))+380))
	if l7 == 0 {
		goto v
	}
	if ar < s {
		t = s
		goto g
	}
v:
	if ar < s {
		goto a
	}
	x = s
c:
	bW = *I(p.Add(a, v(u(c))+268))
	aD = -24
	*I(p.Add(a, v(u(c))+268)) = bW + aD
	bX = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bX + aD
	aE = 1
	*I(p.Add(a, v(u(c))+276)) = x + aE
	Fn30283(m, c+244, aE)
	a = m.M
	bY = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bY + 1
	goto t
e:
	bp = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(e))) = bp
	goto s
f:
	bZ = *I(p.Add(a, v(u(c))+372))
	aF = -24
	*I(p.Add(a, v(u(c))+372)) = bZ + aF
	b0 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b0 + aF
	b1 = *I(p.Add(a, v(u(c))+380))
	aG = 1
	*I(p.Add(a, v(u(c))+380)) = b1 + aG
	Fn30283(m, c+348, aG)
	a = m.M
	b2 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b2 + 1
	goto p
a:
	b5 = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = b5
	b6 = *J(p.Add(a, u(ag)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = b6
	k = 0
	*B(p.Add(a, v(u(c))+208)) = b(k)
	*B(p.Add(a, v(u(c))+204)) = b(k)
	*I(p.Add(a, v(u(c))+200)) = D
	*I(p.Add(a, v(u(c))+196)) = E
	bE = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bE
	bF = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bF
	bG = *I(p.Add(a, v(u(c))+264))
	as = -24
	*I(p.Add(a, v(u(c))+188)) = bG + as
	bH = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bH + as
	*I(p.Add(a, v(u(c))+176)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bI = Fn30236(m, c+64)
	a = m.M
	at = -1
	*I(p.Add(a, v(u(c))+84)) = at
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+140)) = at
	*I(p.Add(a, v(u(c))+124)) = l3
	bJ = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+80)) = bJ
	b7 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = b7
	bK = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+136)) = bK
	b8 = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+128)) = b8
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bM = Fn35910(m, c+280, c+176, l, l8, l9, l10)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto w
	}
	au = 8
	av = c + au
	bO = m.G0
	aw = 16
	w = bO - aw
	m.G0 = w
	Fn35917(m, w+au, l10)
	a = m.M
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = b9
	bP = Fn35918(m, av, bL)
	a = m.M
	m.G0 = w + aw
	ax = *I(p.Add(a, v(u(l10))+4))
	bQ = *I(p.Add(a, v(u(l10))+16))
	bR = *I(p.Add(a, v(u(l10))+20))
	ay = bQ + bR
	az = base.I32_div_u_s(ay, i(28))
	aA = ax + az<<2
	bS = *I(p.Add(a, v(u(l10))+8))
	if bS != ax {
		goto x
	}
	aB = 0
y:
	*I(p.Add(a, v(u(c))+4)) = aB
	*I(p.Add(a, u(c))) = aA
	ca = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = ca
	cb = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = cb
	aC = Fn35916(m, c+16)
	a = m.M
	if aC == 0 {
		goto z
	}
	bU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bU)
z:
	if aC != 0 {
		goto r
	}
	bV = *I(p.Add(a, v(u(c))+276))
	x = bV
	goto c
g:
	bA = *I(p.Add(a, v(u(c))+272))
	bB = *I(p.Add(a, v(u(c))+376))
	if bA == bB+1 {
		x = t
		goto c
	}
	bC = *I(p.Add(a, v(u(c))+380))
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(l2))+68))
	if bD+-2 <= t {
		x = t
		goto c
	}
	goto a
u:
	if l7 == 0 {
		goto a
	}
	bz = *I(p.Add(a, v(u(c))+276))
	t = bz
	goto g
w:
	return 0
x:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = bT + (ay-az*28)*144
	goto y
}
func Fn38605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var az, c, O, aA, aB, aC, aD, P, aE, aF, aG, aH, Q, R, aI, y i
	var z, A, aJ, aK, S, T, aL, C, D, E, U, V, aM, aN, g, W i
	var d, F, X, Y, Z, q, G, aO, aP, aQ, aR, aa, ab, ac, aS, aT i
	var ad, aU, ae, aV, aW, r, aX, af, K, aY, aZ, a0, a1, ag, f, a2 i
	var a3, a4, a5, s, a6, a7, a8, ah, e, L, ai, aj, ak, a9, ba, N i
	var bb, bc, al, am, bd, be, an, bf, ao, bg, bh, ap, bi, aq, bj, bk i
	var bl, bm, bn, bo, bp, bq, t, ar, br, w, bs, bt, bu, bv, k, bw i
	var bx, by, as, bz, l, bA, at, bB, bC, bD, bE, bF, bG, bH, bI, au i
	var bJ, n, bK, bL, bM, bN, x, bO, av, bP, aw, bQ, bR, ax, bS, bT i
	var ay, bU, o i
	var bV, bW, bX, bY, bZ, b0 j
	_, _ = bA, bF
	az = m.G0
	c = az - 384
	m.G0 = c
	O = 1
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aA != O {
		goto h
	}
	aB = *I(p.Add(a, v(u(l2))+64))
	aC = *I(p.Add(a, v(u(l2))+68))
	if u(aB+1) < u(aC) {
		o = O
		goto b
	}
h:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aD != 1 {
		goto i
	}
	P = 1
	aE = *I(p.Add(a, v(u(l5))+64))
	aF = *I(p.Add(a, v(u(l5))+68))
	if u(aE+P) < u(aF) {
		o = P
		goto b
	}
i:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aH = *I(p.Add(a, v(u(l2))+12))
	Q = aG + aH*44
	R = *I(p.Add(a, v(u(l2))+16))
	if -1 < R {
		goto j
	}
	y = Q + 4
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+376)) = A
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aK = *I(p.Add(a, v(u(l5))+12))
	S = aJ + aK*44
	T = *I(p.Add(a, v(u(l5))+16))
	if -1 < T {
		goto l
	}
	C = S + 4
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+372)) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+368)) = E
	U = *I(p.Add(a, u(l5)))
	V = *I(p.Add(a, u(l2)))
	aM = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+364)) = aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = aN
	g = 0
	*I(p.Add(a, v(u(c))+356)) = g
	*I(p.Add(a, v(u(c))+352)) = g
	*I(p.Add(a, v(u(c))+348)) = g
	W = c + 376
	d = c + 356
	F = c + 352
	X = c + 348
	Y = c + 364
	Z = c + 360
	q = 24
	G = l5 + q
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aP = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aO + (g-aP)*q
	aQ = *I(p.Add(a, u(W)))
	aR = *I(p.Add(a, v(u(l2))+60))
	aa = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = aQ + (g-aR)*q + aa
	ab = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = ab + aa
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ab
n:
	ac = *I(p.Add(a, u(d)))
	aS = *I(p.Add(a, u(X)))
	if ac == aS {
		goto d
	}
	aT = Fn29994(m, V, ac+-24, l2+q, G, l9)
	a = m.M
	if aT == 0 {
		goto d
	}
	ad = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = ad + -24
	*I(p.Add(a, u(F))) = ad
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Y))) = aU + ae
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = aV + ae
	goto n
b:
	m.G0 = c + 384
	return o
j:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	y = aI + R*24
	goto k
l:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 28, 4)))
	C = aL + T*24
	goto m
o:
	r = 1
	*B(p.Add(a, v(u(c))+344)) = b(r)
	*I(p.Add(a, v(u(c))+340)) = z
	*I(p.Add(a, v(u(c))+336)) = A
	aX = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = aX
	Fn30283(m, c+332, r)
	a = m.M
	af = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = af
	*I(p.Add(a, v(u(c))+352)) = af + -24
	K = l2 + 24
	Fn30283(m, c+332, 1)
	a = m.M
p:
	aY = *I(p.Add(a, v(u(c))+352))
	aZ = *I(p.Add(a, v(u(c))+348))
	if aY == aZ {
		o = r
		goto b
	}
	a0 = *I(p.Add(a, v(u(c))+356))
	a1 = Fn29994(m, 0-V, a0+-24, K, G, l9)
	a = m.M
	if a1 != 0 {
		o = r
		goto b
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bV
	ag = l8 + 8
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = bW
	f = 0
	*B(p.Add(a, v(u(c))+296)) = b(f)
	a2 = 1
	*B(p.Add(a, v(u(c))+292)) = b(a2)
	*I(p.Add(a, v(u(c))+288)) = z
	*I(p.Add(a, v(u(c))+284)) = A
	a3 = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = a3
	a4 = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = a4
	*I(p.Add(a, v(u(c))+264)) = l2
	a5 = *I(p.Add(a, v(u(c))+352))
	s = -24
	*I(p.Add(a, v(u(c))+276)) = a5 + s
	a6 = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = a6 + s
	a7 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = a7
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = a8
	*I(p.Add(a, v(u(c))+252)) = f
	*I(p.Add(a, v(u(c))+248)) = f
	*I(p.Add(a, v(u(c))+244)) = f
	ah = c + 368
	e = c + 252
	L = c + 248
	ai = c + 244
	aj = c + 260
	ak = c + 256
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ba = *I(p.Add(a, v(u(l5))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a9 + (f-ba)*N
	bb = *I(p.Add(a, u(ah)))
	bc = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = bb + (f-bc)*N + s
	al = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = al + s
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = al
q:
	am = *I(p.Add(a, u(e)))
	bd = *I(p.Add(a, u(ai)))
	if am == bd {
		goto e
	}
	be = Fn29994(m, U, am+-24, l5+N, K, l9)
	a = m.M
	if be == 0 {
		goto e
	}
	an = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = an + -24
	*I(p.Add(a, u(L))) = an
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(aj))) = bf + ao
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(ak))) = bg + ao
	goto q
d:
	aW = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(d))) = aW
	goto o
r:
	o = 0
	goto b
s:
	ap = 1
	*B(p.Add(a, v(u(c))+240)) = b(ap)
	*I(p.Add(a, v(u(c))+236)) = D
	*I(p.Add(a, v(u(c))+232)) = E
	bi = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bi
	Fn30283(m, c+228, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aq
	*I(p.Add(a, v(u(c))+248)) = aq + -24
	Fn30283(m, c+228, 1)
	a = m.M
t:
	bj = *I(p.Add(a, v(u(c))+248))
	bk = *I(p.Add(a, v(u(c))+244))
	if bj == bk {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+252))
	bm = Fn29994(m, 0-U, bl+-24, G, K, l9)
	a = m.M
	if bm != 0 {
		goto f
	}
	if l0 != l3 {
		goto a
	}
	bn = *I(p.Add(a, v(u(l2))+12))
	bo = *I(p.Add(a, v(u(l5))+12))
	if bn != bo {
		goto a
	}
	bp = *I(p.Add(a, v(u(l2))+16))
	bq = *I(p.Add(a, v(u(l5))+16))
	if bp != bq {
		goto a
	}
	if l6 == 0 {
		goto u
	}
	t = *I(p.Add(a, v(u(c))+260))
	ar = *I(p.Add(a, v(u(c))+364))
	if l7 == 0 {
		goto v
	}
	if ar < t {
		w = t
		goto g
	}
v:
	if ar < t {
		goto a
	}
	x = t
c:
	bO = *I(p.Add(a, v(u(c))+252))
	av = -24
	*I(p.Add(a, v(u(c))+252)) = bO + av
	bP = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bP + av
	aw = 1
	*I(p.Add(a, v(u(c))+260)) = x + aw
	Fn30283(m, c+228, aw)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bQ + 1
	goto t
e:
	bh = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(e))) = bh
	goto s
f:
	bR = *I(p.Add(a, v(u(c))+356))
	ax = -24
	*I(p.Add(a, v(u(c))+356)) = bR + ax
	bS = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bS + ax
	bT = *I(p.Add(a, v(u(c))+364))
	ay = 1
	*I(p.Add(a, v(u(c))+364)) = bT + ay
	Fn30283(m, c+332, ay)
	a = m.M
	bU = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = bU + 1
	goto p
a:
	bX = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = bX
	bY = *J(p.Add(a, u(ag)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = bY
	k = 0
	*B(p.Add(a, v(u(c))+192)) = b(k)
	*B(p.Add(a, v(u(c))+188)) = b(k)
	*I(p.Add(a, v(u(c))+184)) = D
	*I(p.Add(a, v(u(c))+180)) = E
	bw = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bw
	bx = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bx
	by = *I(p.Add(a, v(u(c))+248))
	as = -24
	*I(p.Add(a, v(u(c))+172)) = by + as
	bz = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bz + as
	*I(p.Add(a, v(u(c))+160)) = l5
	l = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bA = Fn30236(m, c+48)
	a = m.M
	at = -1
	*I(p.Add(a, v(u(c))+68)) = at
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+124)) = at
	*I(p.Add(a, v(u(c))+108)) = l3
	bB = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+64)) = bB
	bZ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bZ
	bC = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+120)) = bC
	b0 = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+112)) = b0
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4)))
	bE = *I(p.Add(a, u(l10)))
	bF = Fn30234(m, c+264, c+160, l, l8, l9, l10)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto w
	}
	bH = *I(p.Add(a, v(u(l10))+4))
	*I(p.Add(a, v(u(c))+12)) = bH
	bI = *I(p.Add(a, u(l10)))
	*I(p.Add(a, v(u(c))+8)) = bI + (bD - bE)
	au = c + 8
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	n = bJ
x:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if n != bK {
		goto y
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 9, 1))))
	if bM != 0 {
		goto r
	}
	bN = *I(p.Add(a, v(u(c))+260))
	x = bN
	goto c
g:
	bs = *I(p.Add(a, v(u(c))+256))
	bt = *I(p.Add(a, v(u(c))+360))
	if bs == bt+1 {
		x = w
		goto c
	}
	bu = *I(p.Add(a, v(u(c))+364))
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, v(u(l2))+68))
	if bv+-2 <= w {
		x = w
		goto c
	}
	goto a
u:
	if l7 == 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(c))+260))
	w = br
	goto g
w:
	return 0
y:
	Fn38609(m, l11, n)
	a = m.M
	Fn38610(m, l11, n)
	a = m.M
	n = n + 144
	goto x
}
func Fn39207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, T, e, f, aP, g, U, y, V, n, r, s, z, W, aQ i
	var aR, aS, aT, aU, aV, aW, X, aX, aY, aZ, a0, Y, C, E, Z, a1 i
	var F, G, K, aa, ab, a2, a3, L, ac, k, N, ad, ae, af, a4, a5 i
	var t, a6, a7, O, ag, ah, a8, a9, ba, ai, P, bb, aj, bc, A, bd i
	var ak, be, bf, bg, bh, o, bi, bj, bk, bl, bm, al, bn, bo, am, l i
	var Q, an, ao, ap, bp, bq, R, br, bs, aq, ar, as, bt, bu, at, bv i
	var au, bw, bx, av, by, aw, bz, bA, bB, bC, w, bD, bE, bF, ax, bG i
	var bH, ay, bI, bJ, bK, bL, bM, bN, bO, bP, x, bQ, az, bR, bS, bT i
	var bU, aA, bV, bW, bX, bY, aB, bZ, b0, b1, b2, b3, aC, b4, b5, aD i
	var b6, b7, aE, b8, b9, aF, ca, q i
	var aG, aH, aI, S, aJ, cb, aK, aL, aM, aN, cc, cd, ce, cf d
	var cg, ch, ci, cj, ck, cl j
	_, _ = bH, bM
	aO = m.G0
	c = aO - 384
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(S, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	cb = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(cb, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, S)), d(3.141592653589793)) != 0 {
		goto g
	}
	aN = aM
h:
	if base.F64_lt(aN, aK) != 0 {
		y = 1
		goto d
	}
c:
	U = 1
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(cc, cd) != 0 {
		y = U
		goto d
	}
	ce = *D(p.Add(a, v(u(e))+8))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(ce, cf) != 0 {
		y = U
		goto d
	}
	y = 0
d:
	m.G0 = g + 16
	if y != 0 {
		q = 1
		goto a
	}
	V = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != V {
		goto i
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		q = V
		goto a
	}
i:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto j
	}
	X = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+X) < u(aY) {
		q = X
		goto a
	}
j:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	a0 = *I(p.Add(a, v(u(l1))+12))
	Y = aZ + a0*20
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = E
	*I(p.Add(a, v(u(c))+376)) = C
	Z = *I(p.Add(a, v(u(l2))+16))
	if -1 < Z {
		goto k
	}
	F = W + 4
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(c))+372)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(c))+368)) = K
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a3
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a5 = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a4 + a5*t
	a6 = *I(p.Add(a, u(ac)))
	a7 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a6 + a7*t + t
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + t
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
m:
	ah = *I(p.Add(a, u(k)))
	a8 = *I(p.Add(a, u(ad)))
	if ah == a8 {
		ai = ag
		goto n
	}
	a9 = Fn29994(m, ab, ah, l1+t, f, s)
	a = m.M
	if a9 != 0 {
		goto o
	}
	ba = *I(p.Add(a, u(N)))
	ai = ba
n:
	*I(p.Add(a, u(k))) = ai
	A = 1
	*B(p.Add(a, v(u(c))+344)) = b(A)
	*I(p.Add(a, v(u(c))+340)) = E
	*I(p.Add(a, v(u(c))+336)) = C
	bd = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bd
	Fn30113(m, c+332, A)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
p:
	be = *I(p.Add(a, v(u(c))+352))
	bf = *I(p.Add(a, v(u(c))+348))
	if be == bf {
		q = A
		goto a
	}
	bg = *I(p.Add(a, v(u(c))+356))
	bh = Fn29994(m, 0-ab, bg, e, f, s)
	a = m.M
	if bh != 0 {
		q = A
		goto a
	}
	o = 0
	*B(p.Add(a, v(u(c))+296)) = b(o)
	bi = 1
	*B(p.Add(a, v(u(c))+292)) = b(bi)
	*I(p.Add(a, v(u(c))+288)) = E
	*I(p.Add(a, v(u(c))+284)) = C
	bj = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bj
	bk = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bk
	bl = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bl
	bm = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bm
	*I(p.Add(a, v(u(c))+264)) = l1
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = cg
	al = z + 8
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ch
	bn = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bn
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bo
	*I(p.Add(a, v(u(c))+252)) = o
	*I(p.Add(a, v(u(c))+248)) = o
	*I(p.Add(a, v(u(c))+244)) = o
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bq = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bp + (o-bq)*R
	br = *I(p.Add(a, u(am)))
	bs = *I(p.Add(a, v(u(l2))+60))
	aq = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = br + (o-bs)*R + aq
	ar = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ar + aq
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ar
q:
	as = *I(p.Add(a, u(l)))
	bt = *I(p.Add(a, u(an)))
	if as == bt {
		goto e
	}
	bu = Fn29994(m, aa, as+-24, l2+R, e, s)
	a = m.M
	if bu == 0 {
		goto e
	}
	at = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = at + -24
	*I(p.Add(a, u(Q))) = at
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ao))) = bv + au
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bw + au
	goto q
a:
	m.G0 = c + 384
	return q
g:
	aN = S
	goto h
k:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	F = a1 + Z*24
	goto l
o:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = bb + aj
	*I(p.Add(a, u(N))) = P
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = bc + aj
	ag = P
	goto m
r:
	q = 0
	goto a
s:
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = G
	*I(p.Add(a, v(u(c))+232)) = K
	by = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = by
	Fn30283(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + -24
	Fn30283(m, c+228, 1)
	a = m.M
t:
	bz = *I(p.Add(a, v(u(c))+248))
	bA = *I(p.Add(a, v(u(c))+244))
	if bz == bA {
		goto f
	}
	bB = *I(p.Add(a, v(u(c))+252))
	bC = Fn29994(m, 0-aa, bB+-24, f, e, s)
	a = m.M
	if bC != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = K
	bD = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bD
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bE
	bF = *I(p.Add(a, v(u(c))+248))
	ax = -24
	*I(p.Add(a, v(u(c))+172)) = bF + ax
	bG = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bG + ax
	*I(p.Add(a, v(u(c))+160)) = l2
	ci = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = ci
	cj = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cj
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bH = Fn29995(m, c+32)
	a = m.M
	ay = -1
	*I(p.Add(a, v(u(c))+52)) = ay
	*I(p.Add(a, v(u(c))+36)) = aS
	*I(p.Add(a, v(u(c))+116)) = ay
	*I(p.Add(a, v(u(c))+100)) = aQ
	bI = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bI
	ck = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ck
	bJ = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bJ
	cl = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cl
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bL = *I(p.Add(a, u(r)))
	bM = Fn39051(m, c+264, c+160, c, z, s, r)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto u
	}
	bO = *I(p.Add(a, u(r)))
	bP = *I(p.Add(a, v(u(r))+4))
	x = bO + (bK - bL)
v:
	if x == bP {
		goto w
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bQ + -1 {
	case 0, 2:
		goto x
	case 1:
		goto y
	case 3:
		goto z
	default:
	}
b:
	x = x + 160
	goto v
e:
	bx = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bx
	goto s
f:
	b7 = *I(p.Add(a, v(u(c))+356))
	aE = 24
	*I(p.Add(a, v(u(c))+356)) = b7 + aE
	b8 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b8 + aE
	b9 = *I(p.Add(a, v(u(c))+364))
	aF = 1
	*I(p.Add(a, v(u(c))+364)) = b9 + aF
	Fn30113(m, c+332, aF)
	a = m.M
	ca = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = ca + 1
	goto p
u:
	return 0
w:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 9, 1))))
	if b2 != 0 {
		goto r
	}
	b3 = *I(p.Add(a, v(u(c))+252))
	aC = -24
	*I(p.Add(a, v(u(c))+252)) = b3 + aC
	b4 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = b4 + aC
	b5 = *I(p.Add(a, v(u(c))+260))
	aD = 1
	*I(p.Add(a, v(u(c))+260)) = b5 + aD
	Fn30283(m, c+228, aD)
	a = m.M
	b6 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b6 + 1
	goto t
x:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	if bY != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 3, 1))))
	if 245 < u((bZ+-58)&255) {
		goto b
	}
	b0 = 48
	*B(p.Add(a, v(u(aB))+3)) = b(b0)
	goto b
z:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 3, 1))))
	if 246 < u((bV+-58)&255) {
		goto A
	}
	bW = 49
	*B(p.Add(a, v(u(aA))+3)) = b(bW)
A:
	bX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))) = b(bX)
	goto b
y:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	bS = *I(p.Add(a, v(u(az))+28))
	if bR != bS {
		goto b
	}
	bT = *I(p.Add(a, u(n)))
	bU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 9, 1))) = b(bU)
	goto b
}
func Fn39286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, T, e, f, aP, g, U, x, V, y, q, r, z, W, aQ i
	var X, aR, aS, aT, aU, aV, Y, aW, aX, Z, aY, E, F, G, aa, aZ i
	var K, L, N, ab, ac, a0, a1, s, ad, k, O, ae, af, ag, a2, a3 i
	var P, a4, a5, ah, ai, aj, a6, a7, ak, a8, al, a9, ba, A, bb, am i
	var bc, bd, be, bf, n, bg, bh, bi, bj, C, bk, an, bl, bm, ao, l i
	var Q, ap, aq, ar, bn, bo, R, bp, bq, as, at, br, bs, au, bt, av i
	var bu, bv, aw, bw, ax, bx, by, bz, bA, t, bB, bC, bD, ay, bE, bF i
	var az, bG, bH, bI, bJ, bK, bL, bM, bN, w, bO, aA, bP, bQ, bR, bS i
	var bT, aB, bU, bV, bW, bX, bY, aC, bZ, b0, aD, b1, b2, aE, b3, b4 i
	var aF, b5, o i
	var aG, aH, aI, S, aJ, b6, aK, aL, aM, aN, b7, b8, b9, ca d
	var cb, cc, cd, ce, cf, cg j
	_, _ = bF, bK
	aO = m.G0
	c = aO - 368
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto b
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(S, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto b
	}
	b6 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b6, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto b
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, S)), d(3.141592653589793)) != 0 {
		goto i
	}
	aN = aM
j:
	if base.F64_lt(aN, aK) != 0 {
		x = 1
		goto c
	}
b:
	U = 1
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b7, b8) != 0 {
		x = U
		goto c
	}
	b9 = *D(p.Add(a, v(u(e))+8))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b9, ca) != 0 {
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != V {
		goto k
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = V
		goto a
	}
k:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto l
	}
	Y = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+Y) < u(aX) {
		o = Y
		goto a
	}
l:
	Z = *I(p.Add(a, v(u(l1))+16))
	if -1 < Z {
		goto m
	}
	E = X + 4
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+360)) = G
	aa = *I(p.Add(a, v(u(l2))+16))
	if -1 < aa {
		goto o
	}
	K = W + 4
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(c))+356)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+352)) = N
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = a1
	s = 0
	*I(p.Add(a, v(u(c))+340)) = s
	*I(p.Add(a, v(u(c))+336)) = s
	*I(p.Add(a, v(u(c))+332)) = s
	ad = c + 360
	k = c + 340
	O = c + 336
	ae = c + 332
	af = c + 348
	ag = c + 344
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a2 + (s-a3)*P
	a4 = *I(p.Add(a, u(ad)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a4 + (s-a5)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, u(ae)))
	if aj == a6 {
		goto e
	}
	a7 = Fn29994(m, ac, aj+-24, l1+P, f, r)
	a = m.M
	if a7 == 0 {
		goto e
	}
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ak + -24
	*I(p.Add(a, u(O))) = ak
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = a8 + al
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a9 + al
	goto q
a:
	m.G0 = c + 368
	return o
i:
	aN = S
	goto j
m:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	E = aY + Z*24
	goto n
o:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	K = aZ + aa*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	bb = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = bb
	Fn30283(m, c+316, A)
	a = m.M
	am = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = am
	*I(p.Add(a, v(u(c))+336)) = am + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bc = *I(p.Add(a, v(u(c))+336))
	bd = *I(p.Add(a, v(u(c))+332))
	if bc == bd {
		o = A
		goto a
	}
	be = *I(p.Add(a, v(u(c))+340))
	bf = Fn29994(m, 0-ac, be+-24, e, f, r)
	a = m.M
	if bf != 0 {
		o = A
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+280)) = b(n)
	bg = 1
	*B(p.Add(a, v(u(c))+276)) = b(bg)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bh = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bh
	bi = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bi
	*I(p.Add(a, v(u(c))+248)) = l1
	bj = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = bj + C
	bk = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bk + C
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = cb
	an = z + 8
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = cc
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bm
	*I(p.Add(a, v(u(c))+236)) = n
	*I(p.Add(a, v(u(c))+232)) = n
	*I(p.Add(a, v(u(c))+228)) = n
	ao = c + 352
	l = c + 236
	Q = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bn + (n-bo)*R
	bp = *I(p.Add(a, u(ao)))
	bq = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bp + (n-bq)*R + C
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
t:
	at = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, u(ap)))
	if at == br {
		goto f
	}
	bs = Fn29994(m, ab, at+-24, l2+R, e, r)
	a = m.M
	if bs == 0 {
		goto f
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bt + av
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bu + av
	goto t
e:
	ba = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = ba
	goto r
u:
	o = 0
	goto a
v:
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bw = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bw
	Fn30283(m, c+212, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ax
	*I(p.Add(a, v(u(c))+232)) = ax + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bx = *I(p.Add(a, v(u(c))+232))
	by = *I(p.Add(a, v(u(c))+228))
	if bx == by {
		goto g
	}
	bz = *I(p.Add(a, v(u(c))+236))
	bA = Fn29994(m, 0-ab, bz+-24, f, e, r)
	a = m.M
	if bA != 0 {
		goto g
	}
	t = 0
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*B(p.Add(a, v(u(c))+172)) = b(t)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bB = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bB
	bC = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bC
	bD = *I(p.Add(a, v(u(c))+232))
	ay = -24
	*I(p.Add(a, v(u(c))+156)) = bD + ay
	bE = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bE + ay
	*I(p.Add(a, v(u(c))+144)) = l2
	cd = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cd
	ce = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = ce
	*H(p.Add(a, v(u(c))+28)) = h(t)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = t
	bF = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aQ
	bG = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bG
	cf = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cf
	bH = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bH
	cg = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cg
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bJ = *I(p.Add(a, u(q)))
	bK = Fn30234(m, c+248, c+144, c, z, r, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto x
	}
	bM = *I(p.Add(a, u(q)))
	bN = *I(p.Add(a, v(u(q))+4))
	w = bM + (bI - bJ)
y:
	if w == bN {
		goto z
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(w+32)), 0, 4)))
	switch bO + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
d:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(w+88)), 0, 4)))
	if bT != 4 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 247 < u((bU+-58)&255) {
		goto h
	}
	bV = 50
	*B(p.Add(a, u(aB))) = b(bV)
h:
	w = w + 144
	goto y
f:
	bv = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bv
	goto v
g:
	b2 = *I(p.Add(a, v(u(c))+340))
	aE = -24
	*I(p.Add(a, v(u(c))+340)) = b2 + aE
	b3 = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = b3 + aE
	b4 = *I(p.Add(a, v(u(c))+348))
	aF = 1
	*I(p.Add(a, v(u(c))+348)) = b4 + aF
	Fn30283(m, c+316, aF)
	a = m.M
	b5 = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = b5 + 1
	goto s
x:
	return 0
z:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 9, 1))))
	if bX != 0 {
		goto u
	}
	bY = *I(p.Add(a, v(u(c))+236))
	aC = -24
	*I(p.Add(a, v(u(c))+236)) = bY + aC
	bZ = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bZ + aC
	b0 = *I(p.Add(a, v(u(c))+244))
	aD = 1
	*I(p.Add(a, v(u(c))+244)) = b0 + aD
	Fn30283(m, c+212, aD)
	a = m.M
	b1 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = b1 + 1
	goto w
A:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 9, 1))) = b(bS)
	goto d
B:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bP+-58)&255) {
		goto d
	}
	bQ = 50
	*B(p.Add(a, u(aA))) = b(bQ)
	goto d
}
func Fn40421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var V, c, W, e, X, r, s, t, w, Y, g, h, l, x, Z, aa i
	var ab, y, z, n, ac, ad, A, C, ae, E, F, k, af, G, H, K i
	var L, ag, ah, ai, aj, ak, al, f, am, o, N, an, ao, O, ap, aq i
	var ar, as, at, au, av, aw, ax, P, ay, az, Q, q i
	var aA, aB, aC, aD, aE, aF, aG, R, aH, aI, aJ, aK, aL, aM, aN, aO j
	var aP, aQ, aR, aS j
	var S, T d
	_, _, _, _, _ = aa, ak, au, aw, ay
	V = m.G0
	c = V - 256
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 1 < u(W) {
		goto e
	}
	e = Fn9012(m, 376)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = l7
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	s = e + 8
	t = 24
	w = c + t
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	g = c + 32
	h = r
f:
	if Y*t == h {
		goto g
	}
	l = s + h
	x = l + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 10842776
	Q = 16
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+Q)), 0, 8))) = aA
	q = 24
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(g+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 8))) = aB
	*I(p.Add(a, u(x))) = 10841392
	g = g + q
	h = h + q
	goto f
b:
	m.G0 = c + 256
	return
h:
	aP = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = aQ
	P = 16
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 8))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = aS
	*I(p.Add(a, v(u(c))+16)) = 0
	ay = Fn40976(m, c+P)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
i:
	aL = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aL
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = e
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = aN
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = aO
	*I(p.Add(a, v(u(c))+248)) = 0
	aw = Fn40976(m, c+248)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
e:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	aH = j(v(R) >> 35)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = u(aH)
	*I(p.Add(a, v(u(c))+248)) = i(u(base.I32_wrap_i64(R)) >> 3)
	f = Fn9012(m, 376)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = o
	*I(p.Add(a, u(f))) = 1
	*I(p.Add(a, v(u(c))+28)) = l7
	*I(p.Add(a, v(u(c))+24)) = o
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	if N == o {
		goto j
	}
	Fn9018(m, N, 376)
	a = m.M
j:
	*I(p.Add(a, v(u(c))+20)) = l7
	*I(p.Add(a, v(u(c))+16)) = f
	an = Fn40426(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	O = 8
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l6+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aI
	ap = 0
	*B(p.Add(a, v(u(c))+72)) = b(ap)
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = aJ
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = aq
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = ar
	Fn40977(m, c+12, c+O, l3, l4, l5, c+248, an, c+24, l6, l7)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	goto h
a:
	return
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	aa = Fn40899(m, c+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 0
	*I(p.Add(a, v(u(c))+248)) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 4)))
	if z == y {
		goto l
	}
	Fn9018(m, z, 376)
	a = m.M
l:
	*I(p.Add(a, v(u(c))+252)) = l7
	*I(p.Add(a, v(u(c))+248)) = e
	n = Fn40430(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	C = 8
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l6+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = aD
	ae = 1
	*B(p.Add(a, v(u(c))+72)) = b(ae)
	S = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	T = *D(p.Add(a, v(u(A))+8))
	*D(p.Add(a, v(u(c))+40)) = T
	*D(p.Add(a, v(u(c))+48)) = S
	*D(p.Add(a, v(u(c))+32)) = S
	*D(p.Add(a, v(u(c))+24)) = T
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = 24
	k = n + C + E*F
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10842776
	af = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aE
	H = 16
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(G+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+H)), 0, 8))) = aF
	K = *I(p.Add(a, u(l1)))
	L = K + F
	*I(p.Add(a, u(l1))) = L
	*I(p.Add(a, u(n))) = E + 1
	*I(p.Add(a, u(k))) = 10841392
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if L == ag {
		goto i
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	Fn40419(m, c+24, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	goto m
g:
	Z = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = Z
	goto k
d:
	aj = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn40976(m, c+248)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
c:
	at = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = Fn40976(m, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
}
func Fn40514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aT, cr, c, V, aU, aV, aW, aX, aq, f, e, cs, H, ct, cu, T i
	var aY, aZ, cv, K, cw, cx, U, a0, a1, cy, L, cz, cA, a2, ar, a3 i
	var w, a4, a5, as, C, a6, cB, a7, cC, g, cD, cE, a8, cF, h, cG i
	var cH, a9, x, ba, bb, at, E, bc, cI, bd, cJ, be, o, bf, cK, bg i
	var W, cL, bh, q, bi, cM, bj, X, y, bk, bl, au, F, bm, cN, bn i
	var cO, bo, r, bp, cP, bq, Y, cQ, br, s, bs, cR, bt, Z, z, bu i
	var bv, av, G, bw, cS, bx, aw, cT, by, k, cU, bz, aa, bA, ab, A i
	var bB, bC, bD, bE, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 i
	var N, O, bF, bG, bH, c7, P, c8, c9, bI, bJ, bK, da, Q, db, dc i
	var bL, bM, l, bN, bO, bP, dd, R, de, df, bQ, bR, dg, S, dh, di i
	var bS, bT, n, bU, bV, ax, t, bW, dj i
	var bX, bY, bZ, b0, b1, b2, b3, b4, dk, dl, dm, dn, do, dp, dq, dr d
	var ay, az, aA, aB, aC, aD, aE, aF, ds, dt, du, dv, dw, dx, dy, dz d
	var dA, aG, ac, dB, aH, ad, dC, aI, ae, dD, aJ, af, b5, b6, dE, dF d
	var dG, dH, dI, aK, aL, dJ, aM, aN, dK, dL, dM, dN, dO, b7, b8, b9 d
	var ca, dP, dQ, dR, dS, cb, cc, ag, cd, ce, aO, dT, cf, aP, cg, dU d
	var aQ, dV, ch, dW, ci, aR, cj, dX, aS, dY, ck, dZ, d0, d1, d2, d3 d
	var d4, d5, d6 d
	var ah, cl, ai, aj, cm, ak, al, cn, am, an, co, ao, ap, cp, cq, d7 j
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en j
	var eo, ep, eq, er, es j
	aT = 0
	cr = m.G0
	c = cr - 464
	m.G0 = c
	V = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 4))) = V
	*I(p.Add(a, v(u(c))+232)) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = l0
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 16, 8)))
	*D(p.Add(a, v(u(c))+248)) = bX
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(aV)), 16, 8)))
	*D(p.Add(a, v(u(c))+272)) = bY
	bZ = *D(p.Add(a, v(u(aU))+8))
	*D(p.Add(a, v(u(c))+240)) = bZ
	b0 = *D(p.Add(a, v(u(aV))+8))
	*D(p.Add(a, v(u(c))+264)) = b0
	*I(p.Add(a, v(u(c))+200)) = V
	*I(p.Add(a, v(u(c))+176)) = V
	*I(p.Add(a, v(u(c))+224)) = l1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 16, 8)))
	*D(p.Add(a, v(u(c))+192)) = b1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 8)))
	*D(p.Add(a, v(u(c))+216)) = b2
	b3 = *D(p.Add(a, v(u(aW))+8))
	*D(p.Add(a, v(u(c))+184)) = b3
	b4 = *D(p.Add(a, v(u(aX))+8))
	*D(p.Add(a, v(u(c))+208)) = b4
	aq = c + 232
	f = c + 256
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 4))) = f
	*I(p.Add(a, v(u(c))+380)) = aq
	e = c + 200
	*I(p.Add(a, v(u(c))+376)) = e
	*I(p.Add(a, v(u(c))+372)) = c + 176
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = ah
	*J(p.Add(a, v(u(c))+336)) = ah
	cl = 4607182418800017408
	*J(p.Add(a, v(u(c))+328)) = cl
	*J(p.Add(a, v(u(c))+320)) = ah
	*J(p.Add(a, v(u(c))+360)) = ah
	*J(p.Add(a, v(u(c))+352)) = cl
	*D(p.Add(a, v(u(c))+304)) = base.F64_sub(b4, b3)
	*D(p.Add(a, v(u(c))+288)) = base.F64_sub(b0, bZ)
	*D(p.Add(a, v(u(c))+312)) = base.F64_sub(b2, b1)
	*D(p.Add(a, v(u(c))+296)) = base.F64_sub(bY, bX)
	cs = m.G0
	H = cs - 16
	m.G0 = H
	dk = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = dk
	dl = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(H))) = dl
	ct = Fn29370(m, H+8, H)
	a = m.M
	if ct == aT {
		T = aT
		goto g
	}
	cu = Fn29440(m, aq, f)
	a = m.M
	T = cu
g:
	m.G0 = H + 16
	aY = c + 176
	aZ = 0
	cv = m.G0
	K = cv - 16
	m.G0 = K
	dm = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = dm
	dn = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(K))) = dn
	cw = Fn29370(m, K+8, K)
	a = m.M
	if cw == aZ {
		U = aZ
		goto h
	}
	cx = Fn29440(m, aY, e)
	a = m.M
	U = cx
h:
	m.G0 = K + 16
	if T == 0 {
		goto e
	}
	if U == 0 {
		goto e
	}
	a0 = c + 232
	a1 = 0
	cy = m.G0
	L = cy - 16
	m.G0 = L
	do = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = do
	dp = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, u(L))) = dp
	cz = Fn29370(m, L+8, L)
	a = m.M
	if cz == a1 {
		a2 = a1
		goto i
	}
	cA = Fn29440(m, a0, e)
	a = m.M
	a2 = cA
i:
	m.G0 = L + 16
	if a2 == 0 {
		goto j
	}
	ar = Fn30940(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = 1
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+380)), 0, 4)))
	dq = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 8))) = dq
	dr = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ar)), 24, 8))) = dr
a:
	dj = *I(p.Add(a, v(u(c))+8))
	m.G0 = c + 464
	return base.B2i32(dj == 0)
e:
	cC = m.G0
	g = cC - 32
	m.G0 = g
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(c+232)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = ay
	az = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, v(u(g))+16)) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(c+176)), 8, 8)))
	*D(p.Add(a, v(u(g))+8)) = aA
	aB = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, u(g))) = aB
	if base.F64_gt(ay, az) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(g))+16)) = ay
	*D(p.Add(a, v(u(g))+24)) = az
k:
	if base.F64_gt(aA, aB) == 0 {
		goto l
	}
	*D(p.Add(a, u(g))) = aA
	*D(p.Add(a, v(u(g))+8)) = aB
l:
	cD = Fn29584(m, g+16, g+8)
	a = m.M
	if cD != 0 {
		a8 = 1
		goto m
	}
	cE = Fn29584(m, g, g+24)
	a = m.M
	a8 = cE
m:
	m.G0 = g + 32
	if a8 != 0 {
		goto n
	}
	cF = m.G0
	h = cF - 32
	m.G0 = h
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(c+232)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = aC
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, v(u(h))+16)) = aD
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(c+176)), 16, 8)))
	*D(p.Add(a, v(u(h))+8)) = aE
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, u(h))) = aF
	if base.F64_gt(aC, aD) == 0 {
		goto o
	}
	*D(p.Add(a, v(u(h))+16)) = aC
	*D(p.Add(a, v(u(h))+24)) = aD
o:
	if base.F64_gt(aE, aF) == 0 {
		goto p
	}
	*D(p.Add(a, u(h))) = aE
	*D(p.Add(a, v(u(h))+8)) = aF
p:
	cG = Fn29584(m, h+16, h+8)
	a = m.M
	if cG != 0 {
		a9 = 1
		goto q
	}
	cH = Fn29584(m, h, h+24)
	a = m.M
	a9 = cH
q:
	m.G0 = h + 32
	if a9 == 0 {
		goto r
	}
n:
	x = c + 8
	ba = 0
	ak = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8))) = ak
	*J(p.Add(a, v(u(x))+16)) = ak
	*I(p.Add(a, u(x))) = ba
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8))) = ak
	*J(p.Add(a, v(u(x))+40)) = ak
	bb = 10841320
	*I(p.Add(a, v(u(x))+8)) = bb
	*I(p.Add(a, v(u(x))+32)) = bb
	at = ba
s:
	E = x + at
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E+72)), 0, 8))) = al
	cn = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(E+64)), 0, 8))) = cn
	bc = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(E+bc)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(E+80)), 0, 8))) = al
	cI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+104)), 0, 1))) = b(cI)
	*J(p.Add(a, base.MemoryEA(m, v(u(E+96)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(E+88)), 0, 8))) = cn
	bd = at + bc
	if bd != 112 {
		at = bd
		goto s
	}
	goto a
j:
	w = c + 8
	a4 = 0
	ai = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8))) = ai
	*J(p.Add(a, v(u(w))+16)) = ai
	*I(p.Add(a, u(w))) = a4
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 8))) = ai
	*J(p.Add(a, v(u(w))+40)) = ai
	a5 = 10841320
	*I(p.Add(a, v(u(w))+8)) = a5
	*I(p.Add(a, v(u(w))+32)) = a5
	as = a4
t:
	C = w + as
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C+72)), 0, 8))) = aj
	cm = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(C+64)), 0, 8))) = cm
	a6 = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(C+a6)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(C+80)), 0, 8))) = aj
	cB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C+104)), 0, 1))) = b(cB)
	*J(p.Add(a, base.MemoryEA(m, v(u(C+96)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(C+88)), 0, 8))) = cm
	a7 = as + a6
	if a7 != 112 {
		as = a7
		goto t
	}
	goto a
r:
	cJ = m.G0
	be = 32
	o = cJ - be
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = 4607182418800017408
	bf = o + 24
	ds = Fn29585(m, c+176, e, c+232, bf)
	a = m.M
	*D(p.Add(a, v(u(o))+16)) = ds
	*J(p.Add(a, v(u(o))+8)) = 0
	cK = Fn29574(m, o+16, o+8, bf)
	a = m.M
	dt = *D(p.Add(a, v(u(o))+16))
	m.G0 = o + be
	if base.F64_gt(dt, d(0)) != 0 {
		goto u
	}
	bg = -1
v:
	if cK != 0 {
		goto w
	}
	W = bg
x:
	cL = m.G0
	bh = 32
	q = cL - bh
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	bi = q + 24
	du = Fn29585(m, c+176, e, f, bi)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = du
	*J(p.Add(a, v(u(q))+8)) = 0
	cM = Fn29574(m, q+16, q+8, bi)
	a = m.M
	dv = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + bh
	if base.F64_gt(dv, d(0)) != 0 {
		goto y
	}
	bj = -1
z:
	if cM != 0 {
		goto A
	}
	X = bj
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 452, 4))) = X
	*I(p.Add(a, v(u(c))+448)) = W
	if X*W != 1 {
		goto C
	}
	y = c + 8
	bk = 0
	am = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8))) = am
	*J(p.Add(a, v(u(y))+16)) = am
	*I(p.Add(a, u(y))) = bk
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 8))) = am
	*J(p.Add(a, v(u(y))+40)) = am
	bl = 10841320
	*I(p.Add(a, v(u(y))+8)) = bl
	*I(p.Add(a, v(u(y))+32)) = bl
	au = bk
D:
	F = y + au
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F+72)), 0, 8))) = an
	co = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(F+64)), 0, 8))) = co
	bm = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(F+bm)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(F+80)), 0, 8))) = an
	cN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+104)), 0, 1))) = b(cN)
	*J(p.Add(a, base.MemoryEA(m, v(u(F+96)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(F+88)), 0, 8))) = co
	bn = au + bm
	if bn != 112 {
		au = bn
		goto D
	}
	goto a
u:
	bg = 1
	goto v
w:
	W = 0
	goto x
y:
	bj = 1
	goto z
A:
	X = 0
	goto B
C:
	cO = m.G0
	bo = 32
	r = cO - bo
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	bp = r + 24
	dw = Fn29585(m, c+232, f, c+176, bp)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = dw
	*J(p.Add(a, v(u(r))+8)) = 0
	cP = Fn29574(m, r+16, r+8, bp)
	a = m.M
	dx = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + bo
	if base.F64_gt(dx, d(0)) != 0 {
		goto E
	}
	bq = -1
F:
	if cP != 0 {
		goto G
	}
	Y = bq
H:
	cQ = m.G0
	br = 32
	s = cQ - br
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	bs = s + 24
	dy = Fn29585(m, c+232, f, e, bs)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = dy
	*J(p.Add(a, v(u(s))+8)) = 0
	cR = Fn29574(m, s+16, s+8, bs)
	a = m.M
	dz = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + br
	if base.F64_gt(dz, d(0)) != 0 {
		goto I
	}
	bt = -1
J:
	if cR != 0 {
		goto K
	}
	Z = bt
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = Z
	*I(p.Add(a, v(u(c))+456)) = Y
	if Z*Y != 1 {
		goto M
	}
	z = c + 8
	bu = 0
	ao = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8))) = ao
	*J(p.Add(a, v(u(z))+16)) = ao
	*I(p.Add(a, u(z))) = bu
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 8))) = ao
	*J(p.Add(a, v(u(z))+40)) = ao
	bv = 10841320
	*I(p.Add(a, v(u(z))+8)) = bv
	*I(p.Add(a, v(u(z))+32)) = bv
	av = bu
N:
	G = z + av
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G+72)), 0, 8))) = ap
	cp = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(G+64)), 0, 8))) = cp
	bw = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(G+bw)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(G+80)), 0, 8))) = ap
	cS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G+104)), 0, 1))) = b(cS)
	*J(p.Add(a, base.MemoryEA(m, v(u(G+96)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(G+88)), 0, 8))) = cp
	bx = av + bw
	if bx != 112 {
		av = bx
		goto N
	}
	goto a
E:
	bq = 1
	goto F
G:
	Y = 0
	goto H
I:
	bt = 1
	goto J
K:
	Z = 0
	goto L
M:
	dA = *D(p.Add(a, v(u(c))+264))
	aG = *D(p.Add(a, v(u(c))+240))
	ac = base.F64_sub(dA, aG)
	*D(p.Add(a, v(u(c))+440)) = ac
	dB = *D(p.Add(a, v(u(c))+208))
	aH = *D(p.Add(a, v(u(c))+184))
	ad = base.F64_sub(dB, aH)
	*D(p.Add(a, v(u(c))+432)) = ad
	dC = *D(p.Add(a, v(u(c))+272))
	aI = *D(p.Add(a, v(u(c))+248))
	ae = base.F64_sub(dC, aI)
	*D(p.Add(a, v(u(c))+424)) = ae
	dD = *D(p.Add(a, v(u(c))+216))
	aJ = *D(p.Add(a, v(u(c))+192))
	af = base.F64_sub(dD, aJ)
	*D(p.Add(a, v(u(c))+416)) = af
	if X|W|Y|Z == 0 {
		b7 = ac
		b8 = ad
		b9 = ae
		ca = af
		goto O
	}
	b5 = base.F64_mul(ac, af)
	b6 = base.F64_mul(ad, ae)
	*D(p.Add(a, v(u(c))+8)) = base.F64_sub(b5, b6)
	*D(p.Add(a, v(u(c))+408)) = base.F64_sub(b6, b5)
	aw = c + 400
	cT = m.G0
	by = 48
	k = cT - by
	m.G0 = k
	dE = *D(p.Add(a, base.MemoryEA(m, v(u(c+440)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8))) = base.F64_abs(dE)
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(c+424)), 0, 8)))
	*D(p.Add(a, v(u(k))+32)) = base.F64_abs(dF)
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(c+432)), 0, 8)))
	*D(p.Add(a, v(u(k))+24)) = base.F64_abs(dG)
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(c+416)), 0, 8)))
	*D(p.Add(a, v(u(k))+16)) = base.F64_abs(dH)
	*J(p.Add(a, v(u(k))+8)) = 4607182418800017408
	cU = Fn29586(m, k+40, k+32, k+24, k+16, k+8)
	a = m.M
	dI = *D(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = dI
	m.G0 = k + by
	*J(p.Add(a, v(u(c))+392)) = 0
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(c+392)), 0, 8)))
	if base.F64_eq(aK, aL) != 0 {
		aa = 1
		goto b
	}
	bz = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(aK)&9223372036854775807 {
		aa = bz
		goto b
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(aL)&9223372036854775807 {
		aa = bz
		goto b
	}
	dJ = *D(p.Add(a, u(aw)))
	aa = base.F64_le(base.F64_abs(base.F64_sub(aK, aL)), base.F64_mul(dJ, d(2.220446049250313e-16)))
b:
	if aa != 0 {
		goto P
	}
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 8)))
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(c+392)), 0, 8)))
	if base.F64_eq(aM, aN) != 0 {
		ab = 1
		goto c
	}
	bA = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(aM)&9223372036854775807 {
		ab = bA
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(aN)&9223372036854775807 {
		ab = bA
		goto c
	}
	dK = *D(p.Add(a, u(aw)))
	ab = base.F64_le(base.F64_abs(base.F64_sub(aM, aN)), base.F64_mul(dK, d(2.220446049250313e-16)))
c:
	if ab == 0 {
		goto Q
	}
P:
	cq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+456)), 0, 8))) = cq
	*J(p.Add(a, v(u(c))+448)) = cq
	dL = *D(p.Add(a, v(u(c))+416))
	dM = *D(p.Add(a, v(u(c))+432))
	dN = *D(p.Add(a, v(u(c))+424))
	dO = *D(p.Add(a, v(u(c))+440))
	b7 = dO
	b8 = dM
	b9 = dN
	ca = dL
O:
	*D(p.Add(a, v(u(c))+8)) = base.F64_abs(b7)
	*D(p.Add(a, v(u(c))+408)) = base.F64_abs(b9)
	*D(p.Add(a, v(u(c))+400)) = base.F64_abs(b8)
	*D(p.Add(a, v(u(c))+392)) = base.F64_abs(ca)
	A = c + 390
	bB = c + 8
	bC = c + 408
	bD = c + 400
	bE = c + 392
	if T == 0 {
		goto R
	}
	cV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))) = b(cV)
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8)))
	dQ = *D(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	cW = base.F64_ge(dP, dQ)
	*B(p.Add(a, u(A))) = b(cW)
d:
	c3 = i(*B(p.Add(a, v(u(c))+391)))
	if c3 != 1 {
		goto f
	}
	c4 = i(*B(p.Add(a, v(u(c))+390)))
	if c4 != 1 {
		goto S
	}
	Fn40515(m, c+8, c+380, c+372, c+232, f, c+176, e, T, U)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto T
	}
	goto a
f:
	bF = c + 232
	bG = c + 176
	bH = 0
	c7 = m.G0
	P = c7 - 16
	m.G0 = P
	dZ = *D(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8))) = dZ
	d0 = *D(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 8)))
	*D(p.Add(a, u(P))) = d0
	c8 = Fn29370(m, P+8, P)
	a = m.M
	if c8 == bH {
		bI = bH
		goto U
	}
	c9 = Fn29440(m, bF, bG)
	a = m.M
	bI = c9
U:
	m.G0 = P + 16
	if bI != 0 {
		goto V
	}
	bJ = c + 232
	bK = 0
	da = m.G0
	Q = da - 16
	m.G0 = Q
	d1 = *D(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8))) = d1
	d2 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, u(Q))) = d2
	db = Fn29370(m, Q+8, Q)
	a = m.M
	if db == bK {
		bL = bK
		goto W
	}
	dc = Fn29440(m, bJ, e)
	a = m.M
	bL = dc
W:
	m.G0 = Q + 16
	if bL == 0 {
		goto X
	}
V:
	bM = c + 288
	l = Fn30940(m, c+8)
	a = m.M
	bN = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bN
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 1))) = b(bN)
	d7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 8, 8)))
	*J(p.Add(a, v(u(l))+16)) = d7
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 8))) = d8
	d9 = *J(p.Add(a, base.MemoryEA(m, v(u(bM)), 32, 8)))
	*J(p.Add(a, v(u(l))+56)) = d9
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+64)), 0, 8))) = ea
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+72)), 0, 8))) = eb
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(bM)), 56, 8)))
	*J(p.Add(a, v(u(l))+80)) = ec
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(c+352)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 8))) = ed
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(c+360)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 8))) = ee
	goto a
Q:
	*D(p.Add(a, v(u(c))+320)) = base.F64_sub(base.F64_mul(ad, base.F64_sub(aI, aJ)), base.F64_mul(af, base.F64_sub(aG, aH)))
	dT = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, v(u(c))+328)) = dT
	N = c + 320
	cf = d(0)
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	if base.F64_lt(aP, cf) == 0 {
		aQ = aP
		goto Y
	}
	cg = base.F64_neg(aP)
	*D(p.Add(a, v(u(N))+8)) = cg
	dU = *D(p.Add(a, u(N)))
	*D(p.Add(a, u(N))) = base.F64_neg(dU)
	aQ = cg
Y:
	if base.F64_eq(aQ, d(0)) != 0 {
		ch = cf
		goto Z
	}
	dV = *D(p.Add(a, u(N)))
	ch = base.F64_div(base.F64_mul(dV, d(1e+06)), aQ)
Z:
	*D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8))) = ch
	*D(p.Add(a, v(u(c))+344)) = base.F64_sub(base.F64_mul(ac, base.F64_sub(aJ, aI)), base.F64_mul(ae, base.F64_sub(aH, aG)))
	dW = *D(p.Add(a, v(u(c))+408))
	*D(p.Add(a, v(u(c))+352)) = dW
	O = c + 344
	ci = d(0)
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	if base.F64_lt(aR, ci) == 0 {
		aS = aR
		goto aa
	}
	cj = base.F64_neg(aR)
	*D(p.Add(a, v(u(O))+8)) = cj
	dX = *D(p.Add(a, u(O)))
	*D(p.Add(a, u(O))) = base.F64_neg(dX)
	aS = cj
aa:
	if base.F64_eq(aS, d(0)) != 0 {
		ck = ci
		goto ab
	}
	dY = *D(p.Add(a, u(O)))
	ck = base.F64_div(base.F64_mul(dY, d(1e+06)), aS)
ab:
	*D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8))) = ck
	goto f
R:
	if U != 0 {
		cX = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))) = b(cX)
		dR = *D(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
		dS = *D(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8)))
		cY = base.F64_ge(dR, dS)
		*B(p.Add(a, u(A))) = b(cY)
		goto d
	}
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8)))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
	if base.F64_lt(cb, cc) != 0 {
		goto ac
	}
	ag = cc
ad:
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8)))
	if base.F64_lt(cd, ce) != 0 {
		goto ae
	}
	aO = ce
af:
	if base.F64_ne(ag, aO) == 0 {
		cZ = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(cZ)
		c0 = base.F64_gt(ag, d(0))
		*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))) = b(c0)
		goto d
	}
	c1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))) = b(c1)
	c2 = base.F64_gt(ag, aO)
	*B(p.Add(a, u(A))) = b(c2)
	goto d
ac:
	ag = cb
	goto ad
ae:
	aO = cd
	goto af
S:
	Fn40516(m, c+8, c+380, c+372, c+232, f, c+176, e, T, U)
	a = m.M
	c6 = m.ExcPending
	if c6 == 0 {
		goto a
	}
T:
	return 0
X:
	bO = c + 176
	bP = 0
	dd = m.G0
	R = dd - 16
	m.G0 = R
	d3 = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8))) = d3
	d4 = *D(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 8)))
	*D(p.Add(a, u(R))) = d4
	de = Fn29370(m, R+8, R)
	a = m.M
	if de == bP {
		bQ = bP
		goto ag
	}
	df = Fn29440(m, f, bO)
	a = m.M
	bQ = df
ag:
	m.G0 = R + 16
	if bQ != 0 {
		goto ah
	}
	bR = 0
	dg = m.G0
	S = dg - 16
	m.G0 = S
	d5 = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8))) = d5
	d6 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, u(S))) = d6
	dh = Fn29370(m, S+8, S)
	a = m.M
	if dh == bR {
		bS = bR
		goto ai
	}
	di = Fn29440(m, f, e)
	a = m.M
	bS = di
ai:
	m.G0 = S + 16
	if bS == 0 {
		goto aj
	}
ah:
	bT = c + 288
	n = Fn30940(m, c+8)
	a = m.M
	bU = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bU
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 1))) = b(bU)
	ef = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, v(u(n))+16)) = ef
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 8))) = eg
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 32, 8)))
	*J(p.Add(a, v(u(n))+56)) = eh
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+64)), 0, 8))) = ei
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+72)), 0, 8))) = ej
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 56, 8)))
	*J(p.Add(a, v(u(n))+80)) = ek
	el = *J(p.Add(a, base.MemoryEA(m, v(u(c+352)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 8))) = el
	em = *J(p.Add(a, base.MemoryEA(m, v(u(c+360)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 8))) = em
	goto a
aj:
	bV = 8
	ax = c + 288
	t = Fn30940(m, c+bV)
	a = m.M
	bW = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = bW
	Fn30949(m, ax, t+bV, c+380, c+372)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 104, 1))) = b(bW)
	en = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 8)))
	*J(p.Add(a, v(u(t))+56)) = en
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+64)), 0, 8))) = eo
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+72)), 0, 8))) = ep
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 56, 8)))
	*J(p.Add(a, v(u(t))+80)) = eq
	er = *J(p.Add(a, base.MemoryEA(m, v(u(c+352)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+88)), 0, 8))) = er
	es = *J(p.Add(a, base.MemoryEA(m, v(u(c+360)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+96)), 0, 8))) = es
	goto a
	goto a
}
func Fn40635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cn, b, co, aV, aW, al, t, aX, aY, cp, cq, Q, cr, R, cs, ct i
	var cu, cv, cw, am, an, aZ, cx, a0, cy, a1, h, a2, cz, c, a3, a4 i
	var a5, S, cA, cB, cC, a6, cD, cE, a7, r, a8, w, T, a9, ao, cF i
	var ap, ba, bb, aq, cG, bc, bd, cH, x, be, ar, n, as, bf, bg, at i
	var bh, cI, cJ, bi, au, cK, U, y, k, z, V, A, bj, av, W, cL i
	var bk, cM, bl, cN, o, bm, bn, bo, bp, cO, bq, B, X, q, cP, cQ i
	var cR, br, C, cS, cT, Y, aw, s, bs, ax, bt, bu, bv, Z, bw, ay i
	var bx, cU, E, az, aA, aB, aC, aD, cV, by, bz, bA, aa, bB, aE, bC i
	var aF, bD, aG, ab, bE, bF, bG, aH, bH, bI, bJ, ac, f, cW, aI, bK i
	var cX, bL, ad, bM, bN, aJ, g, F, cY, cZ, c0, c1, aK, aL, ae, aM i
	var bO, bP, bQ, G, bR, bS, bT, c2, c3, e, af, bU, aN, aO, bV, bW i
	var bX, aP, bY, c4, c5, bZ, aQ, c6, ag, H, l, K, ah, L, b0, aR i
	var ai, c7, c8, b1, c9, da, db, aj, ak, b2, b3, b4, dc, dd, b5 i
	var b6, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds j
	var dt, du, dv j
	var dw, dx, dy, dz, dA, b7, b8, b9, ca, dB, dC, N, dD, cb, O, cc d
	var dE, dF, dG, dH, dI, dJ, dK, dL, cd, ce, aS, dM, dN, cf, aT, cg d
	var aU, dO, dP, ch, dQ, ci, dR, dS, dT, dU, dV, dW, cj, ck, cl, P d
	var cm d
	_, _, _, _ = da, db, dc, dd
	cn = m.G0
	b = cn - 96
	m.G0 = b
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if co == 0 {
		goto e
	}
	aV = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = aV
	b6 = 0
	*J(p.Add(a, v(u(b))+32)) = b6
	*I(p.Add(a, v(u(b))+24)) = aV
	*J(p.Add(a, v(u(b))+16)) = b6
	*I(p.Add(a, v(u(b))+4)) = l0
	aW = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+12)) = l1
	al = b + 16
	t = b + 32
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(aX) < u(aW) {
		goto x
	}
	aY = aW
y:
	Fn40462(m, t, aY)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto z
	}
	ct = *I(p.Add(a, v(u(b))+12))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 8, 4)))
	if cu == 0 {
		goto f
	}
	cv = *I(p.Add(a, v(u(l0))+8))
	cw = *I(p.Add(a, v(u(l0))+4))
	am = cv
	an = cw
A:
	if an == 0 {
		goto B
	}
	aZ = Fn40465(m, am)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a0 = aZ + 8
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	a1 = an + -1
	h = a0
C:
	if h == a0+cy*40 {
		goto g
	}
	a2 = *I(p.Add(a, v(u(b))+12))
	cz = m.G0
	c = cz - 112
	m.G0 = c
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	dw = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = dw
	dx = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = dx
	a4 = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = a4
	*I(p.Add(a, v(u(c))+64)) = a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4)))
	dy = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = dy
	dz = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = dz
	S = c + 88
	cA = Fn29294(m, c+64, S)
	a = m.M
	if cA == 0 {
		goto D
	}
	dA = Fn40466(m, c+64, h)
	a = m.M
	N = dA
h:
	m.G0 = c + 112
	cC = *I(p.Add(a, v(u(b))+36))
	a6 = *I(p.Add(a, v(u(b))+32))
	cD = *I(p.Add(a, v(u(b))+12))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 8, 4)))
	if (cC-a6)>>4 != cE {
		goto E
	}
	dD = *D(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8)))
	if base.F64_le(dD, N) != 0 {
		goto b
	}
E:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	r = *I(p.Add(a, v(u(b))+20))
	a8 = *I(p.Add(a, v(u(b))+24))
	if u(a8) <= u(r) {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = a7
	*I(p.Add(a, v(u(r))+8)) = a1
	*D(p.Add(a, u(r))) = N
	n = r + 16
i:
	*I(p.Add(a, v(u(b))+20)) = n
	as = *I(p.Add(a, v(u(b))+16))
	bf = (n - as) >> 4
	if bf < 2 {
		goto b
	}
	bg = i(u(bf+-2) >> 1)
	at = as + bg<<4
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	bh = n + -16
	O = *D(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	if base.F64_gt(cb, O) == 0 {
		goto G
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 4)))
	au = cI
H:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	y = bg
	z = at
	A = bh
	U = y
	k = z
	V = A
j:
	df = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = df
	bj = 8
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(k+bj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V+bj)), 0, 8))) = dg
	if U == 0 {
		goto k
	}
	av = i(u(U+-1) >> 1)
	W = as + av<<4
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	if base.F64_gt(cc, O) != 0 {
		y = av
		z = W
		A = k
		U = y
		k = z
		V = A
		goto j
	}
	if base.F64_ne(cc, O) != 0 {
		goto k
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	if u(au) < u(cL) {
		y = av
		z = W
		A = k
		U = y
		k = z
		V = A
		goto j
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = cK
	*I(p.Add(a, v(u(k))+8)) = au
	*D(p.Add(a, u(k))) = O
b:
	h = h + 40
	goto C
l:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 96
	return
z:
	cq = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if Q == 0 {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = Q
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn9018(m, Q, cr-Q)
	a = m.M
I:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if R == 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4))) = R
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	Fn9018(m, R, cs-R)
	a = m.M
J:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
K:
	return
x:
	aY = aX
	goto y
f:
	dc = Fn40463(m, b+32)
	a = m.M
	dd = Fn40642(m, b+16)
	a = m.M
	goto e
m:
	aj = aJ
	ak = l2 + 8
L:
	if aj == bN {
		goto f
	}
	b2 = 8
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aj+b2)), 0, 4)))
	du = *J(p.Add(a, base.MemoryEA(m, v(u(b3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = du
	b4 = 16
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(b3+b4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ak+b2)), 0, 8))) = dv
	aj = aj + b4
	ak = ak + 24
	goto L
a:
	c9 = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	da = Fn40463(m, b+32)
	a = m.M
	db = Fn40642(m, b+16)
	a = m.M
	{
		m.ExcTag = u(c9)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto K
g:
	bN = *I(p.Add(a, v(u(b))+36))
	aJ = *I(p.Add(a, v(u(b))+32))
	g = *I(p.Add(a, v(u(b))+16))
	F = *I(p.Add(a, v(u(b))+20))
	if g == F {
		goto m
	}
	cY = *I(p.Add(a, v(u(b))+12))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 8, 4)))
	if (bN-aJ)>>4 != cZ {
		goto M
	}
	dV = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	dW = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_le(dV, dW) != 0 {
		goto m
	}
M:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aK = (F - g) >> 4
	if aK < 2 {
		b1 = F
		goto N
	}
	aL = b + 56
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = dh
	di = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = di
	ae = g
	aM = 0
O:
	bO = 1
	bP = aM << (uint(bO) % 32)
	bQ = bP | bO
	G = ae + aM<<4
	bR = G + 16
	bS = bP + 2
	if aK <= bS {
		goto n
	}
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(G+16)), 0, 8)))
	bT = G + 32
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8)))
	if base.F64_gt(cj, ck) != 0 {
		goto P
	}
	if base.F64_ne(cj, ck) != 0 {
		goto n
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(G+24)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(G+40)), 0, 4)))
	if u(c2) <= u(c3) {
		e = bR
		af = bQ
		goto o
	}
P:
	e = bT
	af = bS
o:
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = dj
	bU = 8
	aN = e + bU
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+bU)), 0, 8))) = dk
	if af <= i(u(aK+-2)>>1) {
		ae = e
		aM = af
		goto O
	}
	aO = F + -16
	if e != aO {
		goto Q
	}
	dl = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, u(e))) = dl
	dm = *J(p.Add(a, u(aL)))
	*J(p.Add(a, u(aN))) = dm
R:
	c8 = *I(p.Add(a, v(u(b))+20))
	b1 = c8
N:
	*I(p.Add(a, v(u(b))+20)) = b1 + -16
	am = c1
	an = c0
	goto A
B:
	bk = Fn40469(m, am)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bl = bk + 8
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	o = bl
S:
	if o == bl+cN*24 {
		goto g
	}
	bm = *I(p.Add(a, v(u(b))+12))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	dE = *D(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = dE
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(bn)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = dF
	bo = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = bo
	*I(p.Add(a, v(u(b))+48)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(bp)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = dG
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(bp)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = dH
	cO = m.G0
	bq = 16
	B = cO - bq
	m.G0 = B
	Fn37549(m, B, o, b+48, b+72)
	a = m.M
	dI = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	dL = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	m.G0 = B + bq
	cd = base.F64_sub(dK, dL)
	ce = base.F64_sub(dI, dJ)
	aS = base.F64_add(base.F64_mul(cd, cd), base.F64_add(base.F64_mul(ce, ce), d(0)))
	X = *I(p.Add(a, v(u(b))+36))
	q = *I(p.Add(a, v(u(b))+32))
	cP = *I(p.Add(a, v(u(b))+12))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 8, 4)))
	if u(cQ) <= u((X-q)>>4) {
		goto T
	}
	*I(p.Add(a, v(u(b))+56)) = o
	*D(p.Add(a, v(u(b))+48)) = aS
	Fn40470(m, t, b+48)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(b))+36))
	C = *I(p.Add(a, v(u(b))+32))
	cS = *I(p.Add(a, v(u(b))+12))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 8, 4)))
	if (br-C)>>4 != cT {
		goto c
	}
	Y = (br - C) >> 4
	if Y < 2 {
		goto p
	}
	aw = i(u(Y+-2) >> 1)
	s = aw
U:
	if s < 0 {
		goto p
	}
	if aw < s {
		goto q
	}
	bs = 4
	ax = C + s<<(uint(bs)%32)
	bt = 1
	bu = s << (uint(bt) % 32)
	bv = bu | bt
	Z = C + bv<<(uint(bs)%32)
	bw = bu + 2
	if Y <= bw {
		goto r
	}
	dM = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	dN = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 8)))
	if base.F64_lt(dM, dN) == 0 {
		goto r
	}
	ay = Z + 16
	bx = bw
V:
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	if base.F64_lt(cf, aT) != 0 {
		goto q
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	az = ay
	aB = ax
	aD = bx
	aU = cf
	E = az
	aA = aB
	aC = aD
	cg = aU
W:
	*D(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = cg
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4))) = cV
	if aw < aC {
		goto X
	}
	by = 1
	bz = aC << (uint(by) % 32)
	bA = bz | by
	aa = C + bA<<4
	bB = bz + 2
	if Y <= bB {
		goto s
	}
	dO = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	if base.F64_lt(dO, dP) == 0 {
		goto s
	}
	aE = aa + 16
	bC = bB
Y:
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	if base.F64_lt(ch, aT) == 0 {
		az = aE
		aB = E
		aD = bC
		aU = ch
		E = az
		aA = aB
		aC = aD
		cg = aU
		goto W
	}
X:
	*I(p.Add(a, v(u(E))+8)) = cU
	*D(p.Add(a, u(E))) = aT
q:
	s = s + -1
	goto U
D:
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, v(u(c))+16)) = b7
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = b8
	*D(p.Add(a, v(u(c))+8)) = b8
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, u(c))) = b9
	*D(p.Add(a, v(u(c))+48)) = b7
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*D(p.Add(a, v(u(c))+56)) = ca
	*D(p.Add(a, v(u(c))+40)) = ca
	*D(p.Add(a, v(u(c))+32)) = b9
	cB = Fn29593(m, c+64, S)
	a = m.M
	if cB != 0 {
		dB = Fn40572(m, c+64, S, c+48, c+32, c+16, c)
		a = m.M
		N = dB
		goto h
	}
	dC = Fn40572(m, S, c+64, c+48, c+32, c+16, c)
	a = m.M
	N = dC
	goto h
F:
	w = *I(p.Add(a, v(u(b))+16))
	T = r - w
	a9 = T >> 4
	ao = a9 + 1
	if u(ao) < 268435456 {
		goto Z
	}
	Fn40643(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto l
Z:
	ap = a8 - w
	ba = ap >> 3
	if u(ao) < u(ba) {
		goto aa
	}
	bb = ao
ab:
	if u(ap) < 2147483632 {
		goto ac
	}
	aq = 268435455
ad:
	if u(aq) < 268435456 {
		goto ae
	}
	Fn9770(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto l
ae:
	bc = aq << 4
	bd = Fn9012(m, bc)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	x = bd + T
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = a7
	*I(p.Add(a, v(u(x))+8)) = a1
	*D(p.Add(a, u(x))) = N
	be = x - a9<<4
	if T == 0 {
		goto af
	}
	base.MemoryCopy(m, be, w, T)
af:
	*I(p.Add(a, v(u(b))+24)) = bd + bc
	ar = x + 16
	*I(p.Add(a, v(u(b))+20)) = ar
	*I(p.Add(a, v(u(b))+16)) = be
	if w == 0 {
		n = ar
		goto i
	}
	Fn9018(m, w, ap)
	a = m.M
	n = ar
	goto i
aa:
	bb = ba
	goto ab
ac:
	aq = bb
	goto ad
G:
	if base.F64_ne(cb, O) != 0 {
		goto b
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 4)))
	if u(cJ) <= u(bi) {
		goto b
	}
	au = bi
	goto H
c:
	o = o + 24
	goto S
T:
	dQ = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_lt(aS, dQ) == 0 {
		goto c
	}
	aF = (X - q) >> 4
	if aF < 2 {
		goto t
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	ci = *D(p.Add(a, u(q)))
	aG = 0
	ab = q
ag:
	bE = 1
	bF = aG << (uint(bE) % 32)
	bG = bF | bE
	aH = ab + aG<<4
	bH = aH + 16
	bI = bF + 2
	if bI < aF {
		goto ah
	}
	ac = bG
	f = bH
u:
	dT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = dT
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = cW
	if ac <= i(u(aF+-2)>>1) {
		aG = ac
		ab = f
		goto ag
	}
	aI = X + -16
	if f != aI {
		goto ai
	}
	*I(p.Add(a, v(u(f))+8)) = bD
	*D(p.Add(a, u(f))) = ci
aj:
	ad = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+-8)), 0, 4))) = o
	*D(p.Add(a, base.MemoryEA(m, v(u(ad+-16)), 0, 8))) = aS
	bM = *I(p.Add(a, v(u(b))+32))
	Fn40661(m, bM, ad, (ad-bM)>>4)
	a = m.M
	goto c
p:
	goto c
r:
	ay = Z
	bx = bv
	goto V
s:
	aE = aa
	bC = bA
	goto Y
t:
	goto aj
ah:
	dR = *D(p.Add(a, base.MemoryEA(m, v(u(aH+16)), 0, 8)))
	bJ = aH + 32
	dS = *D(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8)))
	if base.F64_lt(dR, dS) == 0 {
		ac = bG
		f = bH
		goto u
	}
	ac = bI
	f = bJ
	goto u
ai:
	dU = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	*D(p.Add(a, u(f))) = dU
	bK = X + -8
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	*I(p.Add(a, v(u(f))+8)) = cX
	*D(p.Add(a, u(aI))) = ci
	*I(p.Add(a, u(bK))) = bD
	bL = f + 16
	Fn40661(m, q, bL, (bL-q)>>4)
	a = m.M
	goto t
n:
	e = bR
	af = bQ
	goto o
Q:
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	*J(p.Add(a, u(e))) = dn
	bV = F + -8
	do = *J(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 8)))
	*J(p.Add(a, u(aN))) = do
	dp = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, u(aO))) = dp
	dq = *J(p.Add(a, u(aL)))
	*J(p.Add(a, u(bV))) = dq
	bW = (e + 16 - g) >> 4
	if bW < 2 {
		goto d
	}
	bX = i(u(bW+-2) >> 1)
	aP = g + bX<<4
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	b5 = 0
	bY = e + b5
	P = *D(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
	if base.F64_gt(cl, P) == b5 {
		goto ak
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	aQ = c4
al:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	H = bX
	K = aP
	L = bY
	ag = H
	l = K
	ah = L
v:
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = dr
	b0 = 8
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(l+b0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah+b0)), 0, 8))) = ds
	if ag == 0 {
		goto w
	}
	aR = i(u(ag+-1) >> 1)
	ai = g + aR<<4
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	if base.F64_gt(cm, P) != 0 {
		H = aR
		K = ai
		L = l
		ag = H
		l = K
		ah = L
		goto v
	}
	if base.F64_ne(cm, P) != 0 {
		goto w
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	if u(aQ) < u(c7) {
		H = aR
		K = ai
		L = l
		ag = H
		l = K
		ah = L
		goto v
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c6
	*I(p.Add(a, v(u(l))+8)) = aQ
	*D(p.Add(a, u(l))) = P
d:
	goto R
ak:
	if base.F64_ne(cl, P) != 0 {
		goto d
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	if u(c5) <= u(bZ) {
		goto d
	}
	aQ = bZ
	goto al
}
func Fn40771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32) int32 {
	a := m.M
	var aw, c, ax, K, e, L, ay, N, az, O, f, P, aA, Q, aB, R i
	var g, S, aC, aD, T, h, U, aE, aF, o, V, W, aG, q, X, aH i
	var r, Y, aI, s, Z, aa, ab, ac, ad, aJ, k, ae, aK, af, t, aL i
	var aM, ag, w, aN, x, aO, ah, y, aP, aQ, ai, z, aR, A, aj, l i
	var ak, aS, al, B, aT, aU, am, C, aV, E, aW, an, F, aX, aY, ao i
	var G, aZ, H, n, ap, aq, ar, b i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf d
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv d
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, as, bJ, bK d
	var bL, bM, bN, bO, at, bP, bQ, bR, bS, bT, bU, bV, bW, au, bX, bY d
	var bZ, b0, b1, b2, b3 d
	var av j
	aw = m.G0
	c = aw - 128
	m.G0 = c
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l22)), 0, 8))) = a0
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l15)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l24)), 0, 8))) = a1
	ax = m.G0
	K = 32
	e = ax - K
	m.G0 = e
	L = e + 16
	Fn29839(m, l0, L)
	a = m.M
	Fn29839(m, l2, e)
	a = m.M
	ay = Fn29840(m, L, e)
	a = m.M
	m.G0 = e + K
	if ay == 0 {
		goto b
	}
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = a3
	av = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = av
	N = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = av
	b = N
a:
	m.G0 = c + 128
	return b
b:
	az = m.G0
	O = 32
	f = az - O
	m.G0 = f
	P = f + 16
	Fn29839(m, l0, P)
	a = m.M
	Fn29839(m, l3, f)
	a = m.M
	aA = Fn29840(m, P, f)
	a = m.M
	m.G0 = f + O
	if aA != 0 {
		a4 = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = a4
		a5 = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = a5
		*J(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = 0
		Q = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = Q
		a6 = *D(p.Add(a, u(l24)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = a6
		b = Q
		goto a
	}
	aB = m.G0
	R = 32
	g = aB - R
	m.G0 = g
	S = g + 16
	Fn29839(m, l1, S)
	a = m.M
	Fn29839(m, l2, g)
	a = m.M
	aC = Fn29840(m, S, g)
	a = m.M
	m.G0 = g + R
	if aC != 0 {
		a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = a7
		a8 = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = a8
		a9 = *D(p.Add(a, u(l22)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = a9
		*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 2
		*J(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = 0
		b = 1
		goto a
	}
	aD = m.G0
	T = 32
	h = aD - T
	m.G0 = h
	U = h + 16
	Fn29839(m, l1, U)
	a = m.M
	Fn29839(m, l3, h)
	a = m.M
	aE = Fn29840(m, U, h)
	a = m.M
	m.G0 = h + T
	if aE != 0 {
		ba = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = ba
		bb = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bb
		bc = *D(p.Add(a, u(l22)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bc
		*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 2
		bd = *D(p.Add(a, u(l24)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bd
		b = 1
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l18)), 0, 4)))
	if aF != 0 {
		goto c
	}
	o = 0
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l16)), 0, 8)))
	bf = *D(p.Add(a, u(l15)))
	if base.F64_le(be, bf) == o {
		b = o
		goto a
	}
	V = 8
	bg = Fn29860(m, l16+V, l15+V)
	a = m.M
	if base.F64_le(base.F64_abs(bg), d(1.5707963267948966)) == 0 {
		b = o
		goto a
	}
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bh
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = 0
	W = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = W
	bj = *D(p.Add(a, u(l16)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bj
	b = W
	goto a
c:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l18)), 4, 4)))
	if aG != 0 {
		goto d
	}
	q = 0
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l17)), 0, 8)))
	bl = *D(p.Add(a, u(l15)))
	if base.F64_le(bk, bl) == q {
		b = q
		goto a
	}
	X = 8
	bm = Fn29860(m, l17+X, l15+X)
	a = m.M
	if base.F64_le(base.F64_abs(bm), d(1.5707963267948966)) == 0 {
		b = q
		goto a
	}
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bn
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bo
	bp = *D(p.Add(a, u(l12)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 2
	bq = *D(p.Add(a, u(l17)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bq
	b = 1
	goto a
d:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l18)), 8, 4)))
	if aH != 0 {
		goto e
	}
	r = 0
	br = *D(p.Add(a, base.MemoryEA(m, v(u(l13)), 0, 8)))
	bs = *D(p.Add(a, u(l12)))
	if base.F64_le(br, bs) == r {
		b = r
		goto a
	}
	Y = 8
	bt = Fn29860(m, l13+Y, l12+Y)
	a = m.M
	if base.F64_le(base.F64_abs(bt), d(1.5707963267948966)) == 0 {
		b = r
		goto a
	}
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bu
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bv
	bw = *D(p.Add(a, u(l13)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bw
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = 0
	b = 1
	goto a
e:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l18)), 12, 4)))
	if aI != 0 {
		goto f
	}
	s = 0
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 8)))
	by = *D(p.Add(a, u(l12)))
	if base.F64_le(bx, by) == s {
		b = s
		goto a
	}
	Z = 8
	bz = Fn29860(m, l14+Z, l12+Z)
	a = m.M
	if base.F64_le(base.F64_abs(bz), d(1.5707963267948966)) == 0 {
		b = s
		goto a
	}
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bA
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bB
	bC = *D(p.Add(a, u(l14)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bC
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = 4
	bD = *D(p.Add(a, u(l15)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bD
	b = 1
	goto a
f:
	aa = 0
	ab = 8
	ac = l12 + ab
	ad = l15 + ab
	aJ = Fn30066(m, l4, l5, l6, l7, ac, l8, l9, l10, l11, ad, l20, l21, l19)
	a = m.M
	if aJ == aa {
		b = aa
		goto a
	}
	Fn30048(m, c+88, l4, l5, l20, l21, l19)
	a = m.M
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l23)), 0, 8))) = bE
	bF = Fn29860(m, c+96, ac)
	a = m.M
	if base.F64_le(base.F64_abs(bF), d(1.5707963267948966)) != 0 {
		goto g
	}
	bG = *D(p.Add(a, u(l23)))
	*D(p.Add(a, u(l23))) = base.F64_neg(bG)
g:
	k = c + 48
	bH = *D(p.Add(a, u(l23)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = bH
	bI = *D(p.Add(a, u(l22)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bI
	Fn29578(m, k)
	a = m.M
	as = *D(p.Add(a, u(k)))
	bJ = *D(p.Add(a, v(u(k))+8))
	ae = 0
	aK = m.G0
	af = 16
	t = aK - af
	m.G0 = t
	aL = Fn29441(m, l20, l4, t+15)
	a = m.M
	m.G0 = t + af
	if aL == 0 {
		x = ae
		goto h
	}
	aM = m.G0
	ag = 16
	w = aM - ag
	m.G0 = w
	aN = Fn29441(m, l21, l5, w+15)
	a = m.M
	m.G0 = w + ag
	x = aN
h:
	aO = m.G0
	ah = 16
	y = aO - ah
	m.G0 = y
	aP = Fn29441(m, l20, l6, y+15)
	a = m.M
	m.G0 = y + ah
	if aP == 0 {
		A = ae
		goto i
	}
	aQ = m.G0
	ai = 16
	z = aQ - ai
	m.G0 = z
	aR = Fn29441(m, l21, l7, z+15)
	a = m.M
	m.G0 = z + ai
	A = aR
i:
	if base.F64_ge(as, d(0))&base.F64_le(as, bJ)|x != 0 {
		goto j
	}
	aj = 0
	if A == aj {
		b = aj
		goto a
	}
j:
	Fn30048(m, c+48, l8, l9, l20, l21, l19)
	a = m.M
	bK = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, base.MemoryEA(m, v(u(l25)), 0, 8))) = bK
	bL = Fn29860(m, c+56, ad)
	a = m.M
	if base.F64_le(base.F64_abs(bL), d(1.5707963267948966)) != 0 {
		goto k
	}
	bM = *D(p.Add(a, u(l25)))
	*D(p.Add(a, u(l25))) = base.F64_neg(bM)
k:
	l = c + 8
	bN = *D(p.Add(a, u(l25)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bN
	bO = *D(p.Add(a, u(l24)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bO
	Fn29578(m, l)
	a = m.M
	at = *D(p.Add(a, u(l)))
	bP = *D(p.Add(a, v(u(l))+8))
	ak = 0
	aS = m.G0
	al = 16
	B = aS - al
	m.G0 = B
	aT = Fn29441(m, l20, l8, B+15)
	a = m.M
	m.G0 = B + al
	if aT == 0 {
		E = ak
		goto l
	}
	aU = m.G0
	am = 16
	C = aU - am
	m.G0 = C
	aV = Fn29441(m, l21, l9, C+15)
	a = m.M
	m.G0 = C + am
	E = aV
l:
	aW = m.G0
	an = 16
	F = aW - an
	m.G0 = F
	aX = Fn29441(m, l20, l10, F+15)
	a = m.M
	m.G0 = F + an
	if aX == 0 {
		H = ak
		goto m
	}
	aY = m.G0
	ao = 16
	G = aY - ao
	m.G0 = G
	aZ = Fn29441(m, l21, l11, G+15)
	a = m.M
	m.G0 = G + ao
	H = aZ
m:
	n = base.F64_ge(at, d(0))&base.F64_le(at, bP) | E | H
	if n != 1 {
		b = n
		goto a
	}
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l26)), 0, 4))) = ap
	if E == ap {
		goto n
	}
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bQ
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bR
	Fn30067(m, c+8, l4, l5, l20, l21, l19)
	a = m.M
	bS = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l23))) = bS
	aq = 3
	au = d(0)
o:
	*I(p.Add(a, u(l26))) = aq
	*D(p.Add(a, u(l25))) = au
p:
	if x == 0 {
		goto q
	}
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bX
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bY
	*J(p.Add(a, u(l23))) = 0
	Fn30067(m, c+8, l8, l9, l20, l21, l19)
	a = m.M
	bZ = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l25))) = bZ
	ar = 1
r:
	*I(p.Add(a, u(l26))) = ar
	b = n
	goto a
n:
	if H == 0 {
		goto p
	}
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = bT
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = bU
	Fn30067(m, c+8, l4, l5, l20, l21, l19)
	a = m.M
	bV = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l23))) = bV
	bW = *D(p.Add(a, u(l15)))
	aq = 4
	au = bW
	goto o
q:
	if A == 0 {
		b = n
		goto a
	}
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l20)), 0, 8))) = b0
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l21)), 0, 8))) = b1
	b2 = *D(p.Add(a, u(l12)))
	*D(p.Add(a, u(l23))) = b2
	Fn30067(m, c+8, l8, l9, l20, l21, l19)
	a = m.M
	b3 = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l25))) = b3
	ar = 2
	goto r
}
func Fn40890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var V, c, W, e, X, r, s, t, w, Y, g, h, l, x, Z, aa i
	var ab, y, z, n, ac, ad, A, C, ae, E, F, k, af, G, H, K i
	var L, ag, ah, ai, aj, ak, al, f, am, o, N, an, ao, O, ap, aq i
	var ar, as, at, au, av, aw, ax, P, ay, az, Q, q i
	var aA, aB, aC, aD, aE, aF, aG, R, aH, aI, aJ, aK, aL, aM, aN, aO j
	var aP, aQ, aR, aS j
	var S, T d
	_, _, _, _, _ = aa, ak, au, aw, ay
	V = m.G0
	c = V - 256
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 1 < u(W) {
		goto e
	}
	e = Fn9012(m, 376)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = l7
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	s = e + 8
	t = 24
	w = c + t
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	g = c + 32
	h = r
f:
	if Y*t == h {
		goto g
	}
	l = s + h
	x = l + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 10842776
	Q = 16
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+Q)), 0, 8))) = aA
	q = 24
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(g+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 8))) = aB
	*I(p.Add(a, u(x))) = 10841392
	g = g + q
	h = h + q
	goto f
b:
	m.G0 = c + 256
	return
h:
	aP = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = aQ
	P = 16
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 8))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = aS
	*I(p.Add(a, v(u(c))+16)) = 0
	ay = Fn40901(m, c+P)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
i:
	aL = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aL
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = e
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = aN
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = aO
	*I(p.Add(a, v(u(c))+248)) = 0
	aw = Fn40901(m, c+248)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
e:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	aH = j(v(R) >> 35)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = u(aH)
	*I(p.Add(a, v(u(c))+248)) = i(u(base.I32_wrap_i64(R)) >> 3)
	f = Fn9012(m, 376)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = o
	*I(p.Add(a, u(f))) = 1
	*I(p.Add(a, v(u(c))+28)) = l7
	*I(p.Add(a, v(u(c))+24)) = o
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	if N == o {
		goto j
	}
	Fn9018(m, N, 376)
	a = m.M
j:
	*I(p.Add(a, v(u(c))+20)) = l7
	*I(p.Add(a, v(u(c))+16)) = f
	an = Fn40892(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	O = 8
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l6+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aI
	ap = 0
	*B(p.Add(a, v(u(c))+72)) = b(ap)
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = aJ
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = aq
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = ar
	Fn40902(m, c+12, c+O, l3, l4, l5, c+248, an, c+24, l6, l7)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	goto h
a:
	return
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	aa = Fn40899(m, c+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 0
	*I(p.Add(a, v(u(c))+248)) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 4)))
	if z == y {
		goto l
	}
	Fn9018(m, z, 376)
	a = m.M
l:
	*I(p.Add(a, v(u(c))+252)) = l7
	*I(p.Add(a, v(u(c))+248)) = e
	n = Fn40895(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	C = 8
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l6+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = aD
	ae = 1
	*B(p.Add(a, v(u(c))+72)) = b(ae)
	S = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	T = *D(p.Add(a, v(u(A))+8))
	*D(p.Add(a, v(u(c))+40)) = T
	*D(p.Add(a, v(u(c))+48)) = S
	*D(p.Add(a, v(u(c))+32)) = S
	*D(p.Add(a, v(u(c))+24)) = T
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = 24
	k = n + C + E*F
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10842776
	af = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aE
	H = 16
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(G+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+H)), 0, 8))) = aF
	K = *I(p.Add(a, u(l1)))
	L = K + F
	*I(p.Add(a, u(l1))) = L
	*I(p.Add(a, u(n))) = E + 1
	*I(p.Add(a, u(k))) = 10841392
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if L == ag {
		goto i
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	Fn40889(m, c+24, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	goto m
g:
	Z = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = Z
	goto k
d:
	aj = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn40901(m, c+248)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
c:
	at = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = Fn40901(m, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
}
func Fn40902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var A, c, e, C, E, F, n, o, G, H, K, L, N, O, g, q i
	var r, s, h, k, t, w, f, x, y, l, P, z, Q, R, S, T i
	var U, V i
	var W, X, Y, Z, aa j
	var ab, ac, ad, ae d
	_, _ = N, U
	A = m.G0
	c = A - 112
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(e) < u(l3) {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+64)) = E
	Fn40890(m, c+72, c+68, c+64, l2, l3, l5, l8, l9)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = l9
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	o = 40
	base.MemoryCopy(m, l6+n*o+8, c+72, o)
	*I(p.Add(a, u(l6))) = n + 1
	*I(p.Add(a, v(u(c))+32)) = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 48, 1))))
	if G != 0 {
		goto d
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, u(l7))) = W
	H = 1
	*B(p.Add(a, v(u(l7))+48)) = b(H)
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+24)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+16)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 8))) = Z
e:
	U = Fn40901(m, c+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	m.G0 = c + 112
	return
c:
	g = base.I32_div_u_s(l3, e)
	q = l3 - g*e
	if q != 0 {
		goto g
	}
	f = i(u(g)>>1) * e
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = x
	y = 24
	l = x + f*y
	*I(p.Add(a, v(u(c))+24)) = l
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	ad = *D(p.Add(a, v(u(l2))+8))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+20)) = P
	z = c + 72
	Fn40904(m, c+28, c+y, c+20, l2, z, c+32, base.F64_lt(base.F64_sub(ac, ab), base.F64_sub(ae, ad)))
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = l
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+16)) = Q
	Fn40902(m, c+16, c+12, z, f, l4, l5, l6, l7, l8, l9)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = l
	S = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+4)) = S
	Fn40902(m, c+8, c+4, c+32, l3-f, l4, l5, l6, l7, l8, l9)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto f
	}
a:
	return
d:
	Fn29964(m, l7, c+72)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto e
	}
	L = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = Fn40901(m, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if !(u(q) < u(r)) {
		s = 1
		f = i(u(g+s)>>(uint(s)%32)) * e
		goto b
	}
	h = l3 - r
	k = base.I32_div_u_s(h, e)
	t = h - k*e
	if t == 0 {
		w = 1
		f = i(u(k+w)>>(uint(w)%32)) * e
		goto b
	}
	if u(h) < u(e) {
		f = t
		goto b
	}
	f = i(u(k+2)>>1) * e
	goto b
}
func Fn40977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var A, c, e, C, E, F, n, o, G, H, K, L, N, O, g, q i
	var r, s, h, k, t, w, f, x, y, l, P, z, Q, R, S, T i
	var U, V i
	var W, X, Y, Z, aa j
	var ab, ac, ad, ae d
	_, _ = N, U
	A = m.G0
	c = A - 112
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(e) < u(l3) {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+64)) = E
	Fn40421(m, c+72, c+68, c+64, l2, l3, l5, l8, l9)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = l9
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	o = 40
	base.MemoryCopy(m, l6+n*o+8, c+72, o)
	*I(p.Add(a, u(l6))) = n + 1
	*I(p.Add(a, v(u(c))+32)) = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 48, 1))))
	if G != 0 {
		goto d
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, u(l7))) = W
	H = 1
	*B(p.Add(a, v(u(l7))+48)) = b(H)
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+24)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+16)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 8))) = Z
e:
	U = Fn40976(m, c+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	m.G0 = c + 112
	return
c:
	g = base.I32_div_u_s(l3, e)
	q = l3 - g*e
	if q != 0 {
		goto g
	}
	f = i(u(g)>>1) * e
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = x
	y = 24
	l = x + f*y
	*I(p.Add(a, v(u(c))+24)) = l
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	ad = *D(p.Add(a, v(u(l2))+8))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+20)) = P
	z = c + 72
	Fn40904(m, c+28, c+y, c+20, l2, z, c+32, base.F64_lt(base.F64_sub(ac, ab), base.F64_sub(ae, ad)))
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = l
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+16)) = Q
	Fn40977(m, c+16, c+12, z, f, l4, l5, l6, l7, l8, l9)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = l
	S = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+4)) = S
	Fn40977(m, c+8, c+4, c+32, l3-f, l4, l5, l6, l7, l8, l9)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto f
	}
a:
	return
d:
	Fn29964(m, l7, c+72)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto e
	}
	L = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = Fn40976(m, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if !(u(q) < u(r)) {
		s = 1
		f = i(u(g+s)>>(uint(s)%32)) * e
		goto b
	}
	h = l3 - r
	k = base.I32_div_u_s(h, e)
	t = h - k*e
	if t == 0 {
		w = 1
		f = i(u(k+w)>>(uint(w)%32)) * e
		goto b
	}
	if u(h) < u(e) {
		f = t
		goto b
	}
	f = i(u(k+2)>>1) * e
	goto b
}
func Fn43450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, c, o, R, e, f, q, S, r, s, t, aF, T, aG, U, aH i
	var aI, aJ, aK, aL, V, aM, aN, W, aO, C, E, F, X, aP, G, K i
	var L, Y, Z, aQ, aR, w, aa, g, N, ab, ac, ad, aS, aT, O, aU i
	var aV, ae, af, ag, aW, aX, ah, aY, ai, aZ, a0, z, a1, aj, a2, a3 i
	var a4, a5, l, a6, a7, a8, a9, A, ba, bb, bc, ak, k, P, al, am i
	var an, bd, be, Q, bf, bg, ao, ap, bh, bi, aq, bj, ar, bk, bl, as i
	var bm, at, bn, bo, bp, bq, x, br, bs, bt, au, bu, bv, av, bw, bx i
	var by, bz, bA, bB, bC, bD, y, bE, aw, bF, bG, ax, bH, bI, bJ, ay i
	var bK, bL, az, bM, bN, bO, bP, bQ, aA, bR, bS, aB, bT, bU, aC, bV i
	var bW, aD, bX, n i
	var bY, bZ, b0, b1, b2, b3, b4, b5 d
	var b6, b7 j
	_, _ = bv, bA
	aE = m.G0
	c = aE - 304
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bY, bZ) != 0 {
		q = o
		goto b
	}
	b0 = *D(p.Add(a, u(e)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b0, b1) != 0 {
		q = o
		goto b
	}
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b3 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b2, b3) != 0 {
		q = o
		goto b
	}
	b4 = *D(p.Add(a, v(u(e))+8))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b4, b5) != 0 {
		q = o
		goto b
	}
	q = 0
b:
	if q != 0 {
		n = o
		goto a
	}
	S = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aF = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, v(u(l0))+12))
	aG = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, u(l0)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aI != S {
		goto h
	}
	aJ = *I(p.Add(a, v(u(l1))+64))
	aK = *I(p.Add(a, v(u(l1))+68))
	if u(aJ+1) < u(aK) {
		n = S
		goto a
	}
h:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aL != 1 {
		goto i
	}
	V = 1
	aM = *I(p.Add(a, v(u(l2))+64))
	aN = *I(p.Add(a, v(u(l2))+68))
	if u(aM+V) < u(aN) {
		n = V
		goto a
	}
i:
	W = *I(p.Add(a, v(u(l1))+16))
	if -1 < W {
		goto j
	}
	C = U + 4
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = F
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto l
	}
	G = T + 4
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = L
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aQ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = aR
	w = 0
	*I(p.Add(a, v(u(c))+276)) = w
	*I(p.Add(a, v(u(c))+272)) = w
	*I(p.Add(a, v(u(c))+268)) = w
	aa = c + 296
	g = c + 276
	N = c + 272
	ab = c + 268
	ac = c + 284
	ad = c + 280
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aT = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aS + (w-aT)*O
	aU = *I(p.Add(a, u(aa)))
	aV = *I(p.Add(a, v(u(l1))+60))
	ae = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aU + (w-aV)*O + ae
	af = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = af + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = af
n:
	ag = *I(p.Add(a, u(g)))
	aW = *I(p.Add(a, u(ab)))
	if ag == aW {
		goto e
	}
	aX = Fn29510(m, Z, ag+-24, l1+O, f, t)
	a = m.M
	if aX == 0 {
		goto e
	}
	ah = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ah + -24
	*I(p.Add(a, u(N))) = ah
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ac))) = aY + ai
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = aZ + ai
	goto n
a:
	m.G0 = c + 304
	return n
j:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	C = aO + W*24
	goto k
l:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	G = aP + X*24
	goto m
o:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = E
	*I(p.Add(a, v(u(c))+256)) = F
	a1 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = a1
	Fn30981(m, c+252, z)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = aj
	*I(p.Add(a, v(u(c))+272)) = aj + -24
	Fn30981(m, c+252, 1)
	a = m.M
p:
	a2 = *I(p.Add(a, v(u(c))+272))
	a3 = *I(p.Add(a, v(u(c))+268))
	if a2 == a3 {
		n = z
		goto a
	}
	a4 = *I(p.Add(a, v(u(c))+276))
	a5 = Fn29510(m, 0-Z, a4+-24, e, f, t)
	a = m.M
	if a5 != 0 {
		n = z
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+248)) = b(l)
	a6 = 1
	*B(p.Add(a, v(u(c))+244)) = b(a6)
	*I(p.Add(a, v(u(c))+240)) = E
	*I(p.Add(a, v(u(c))+236)) = F
	a7 = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = a7
	a8 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = a8
	*I(p.Add(a, v(u(c))+216)) = l1
	a9 = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = a9 + A
	ba = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = ba + A
	bb = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = bb
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = bc
	*I(p.Add(a, v(u(c))+204)) = l
	*I(p.Add(a, v(u(c))+200)) = l
	*I(p.Add(a, v(u(c))+196)) = l
	ak = c + 288
	k = c + 204
	P = c + 200
	al = c + 196
	am = c + 212
	an = c + 208
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	be = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bd + (l-be)*Q
	bf = *I(p.Add(a, u(ak)))
	bg = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bf + (l-bg)*Q + A
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + A
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
q:
	ap = *I(p.Add(a, u(k)))
	bh = *I(p.Add(a, u(al)))
	if ap == bh {
		goto f
	}
	bi = Fn29510(m, Y, ap+-24, l2+Q, e, t)
	a = m.M
	if bi == 0 {
		goto f
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(am))) = bj + ar
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bk + ar
	goto q
e:
	a0 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(g))) = a0
	goto o
r:
	n = 0
	goto a
s:
	as = 1
	*B(p.Add(a, v(u(c))+192)) = b(as)
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = L
	bm = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = bm
	Fn30981(m, c+180, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = at
	*I(p.Add(a, v(u(c))+200)) = at + -24
	Fn30981(m, c+180, 1)
	a = m.M
t:
	bn = *I(p.Add(a, v(u(c))+200))
	bo = *I(p.Add(a, v(u(c))+196))
	if bn == bo {
		goto g
	}
	bp = *I(p.Add(a, v(u(c))+204))
	bq = Fn29510(m, 0-Y, bp+-24, f, e, t)
	a = m.M
	if bq != 0 {
		goto g
	}
	x = 0
	*B(p.Add(a, v(u(c))+176)) = b(x)
	*B(p.Add(a, v(u(c))+172)) = b(x)
	*I(p.Add(a, v(u(c))+168)) = K
	*I(p.Add(a, v(u(c))+164)) = L
	br = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = br
	bs = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = bs
	bt = *I(p.Add(a, v(u(c))+200))
	au = -24
	*I(p.Add(a, v(u(c))+156)) = bt + au
	bu = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = bu + au
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bv = Fn35543(m, c+32)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+52)) = av
	*I(p.Add(a, v(u(c))+36)) = aH
	*I(p.Add(a, v(u(c))+108)) = av
	*I(p.Add(a, v(u(c))+92)) = aG
	bw = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bw
	b6 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b6
	bx = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = bx
	b7 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = b7
	by = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bz = *I(p.Add(a, u(s)))
	bA = Fn37211(m, c+216, c+144, c, aF, t, s)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto u
	}
	bC = *I(p.Add(a, u(s)))
	bD = *I(p.Add(a, v(u(s))+4))
	y = bC + (by - bz)
v:
	if y == bD {
		goto w
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch bE + -3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
c:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	switch bJ + -3 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
d:
	y = y + 144
	goto v
f:
	bl = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bl
	goto s
g:
	bU = *I(p.Add(a, v(u(c))+276))
	aC = -24
	*I(p.Add(a, v(u(c))+276)) = bU + aC
	bV = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bV + aC
	bW = *I(p.Add(a, v(u(c))+284))
	aD = 1
	*I(p.Add(a, v(u(c))+284)) = bW + aD
	Fn30981(m, c+252, aD)
	a = m.M
	bX = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bX + 1
	goto p
u:
	return 0
w:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 9, 1))))
	if bP != 0 {
		goto r
	}
	bQ = *I(p.Add(a, v(u(c))+204))
	aA = -24
	*I(p.Add(a, v(u(c))+204)) = bQ + aA
	bR = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = bR + aA
	bS = *I(p.Add(a, v(u(c))+212))
	aB = 1
	*I(p.Add(a, v(u(c))+212)) = bS + aB
	Fn30981(m, c+180, aB)
	a = m.M
	bT = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = bT + 1
	goto t
x:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 2, 1))))
	if 247 < u((bH+-58)&255) {
		goto c
	}
	bI = 50
	*B(p.Add(a, v(u(ax))+2)) = b(bI)
	goto c
y:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 247 < u((bF+-58)&255) {
		goto c
	}
	bG = 50
	*B(p.Add(a, u(aw))) = b(bG)
	goto c
z:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 6, 1))))
	if 247 < u((bM+-58)&255) {
		goto d
	}
	bN = 50
	*B(p.Add(a, v(u(az))+6)) = b(bN)
	goto d
A:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if 247 < u((bK+-58)&255) {
		goto d
	}
	bL = 50
	*B(p.Add(a, u(ay))) = b(bL)
	goto d
}
func Fn47113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var an, c, ao, f, ap, aq, K, ar, as, at, L, au, r, N, n, O i
	var av, P, g, Q, aw, s, ax, R, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, d, aI, aJ, aK, aL, aM, aN, aO, aP, T, U, o, V, W i
	var aQ, aR, X, aS, aT, aU, Y, aV, Z, aW, aa, aX, t, aY, aZ, ab i
	var a0, a1, a2, a3, a4, a5, ac, a6, a7, q, w, a8, a9, ba, bb, bc i
	var bd, be, h, l, bf, bg, bh, x, ad, bi, bj, y, bk, bl, bm, ae i
	var bn, bo, af, bp, bq, br, bs, ag, bt, bu, z, bv, ah, bw, bx, by i
	var A, bz, bA, bB, bC, bD, bE, C, bF, bG, ai, bH, bI, bJ, bK, bL i
	var aj, bM, bN, ak, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, b1, b2, b3, D, b4, E, F, al, b5, b6, b7, b8, b9, G, H i
	var ca, cb, e, cc, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, am, cm, cn, co, cp, cq j
	_, _, _, _, _, _, _, _ = aC, aE, a3, bX, bZ, b1, ca, ci
	an = m.G0
	c = an - 144
	m.G0 = c
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	f = Fn46828(m, c+68, ao, l4^1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	Fn49488(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	K = Fn48434(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	L = m.T0[at].(func(*base.Module, i) i)(m, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	r = f + 16
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 4, 4)))
	if N == 0 {
		goto j
	}
	n = N
	O = r
n:
	av = Fn25398(m, n+16, L)
	a = m.M
	P = base.I32_extend8_s(av)
	if P < 0 {
		goto o
	}
	g = n
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(P)>>29)&4)), 0, 4)))
	if Q != 0 {
		n = Q
		O = g
		goto n
	}
	if g == r {
		goto j
	}
	aw = Fn25398(m, L, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(aw) {
		s = g
		goto q
	}
j:
	s = r
q:
	if s != f+16 {
		goto r
	}
	R = 0
s:
	ay = Fn47146(m, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		G = l1
		H = 1
		goto g
	}
	aA = 0
	aB = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385295, 1))))
	if aB < aA {
		goto t
	}
	aC = 0
	aD = *I(p.Add(a, k[24]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = aD
	ck = *J(p.Add(a, k[25]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ck
u:
	d = Fn48437(m, c, l1, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto v
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aM {
		goto w
	}
	aN = *I(p.Add(a, u(c)))
	Fn9058(m, aN)
	a = m.M
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 0
	aO = Fn48002(m, R, d, c+64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		e = d
		goto c
	}
	T = *I(p.Add(a, v(u(c))+64))
	if aO != 0 {
		E = T
		F = 1
		goto k
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	*I(p.Add(a, v(u(c))+60)) = U
	o = U
x:
	V = 0
	W = base.B2i32(o != V)
	if o == V {
		D = W
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 48, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 52, 4)))
	am = m.T0[aT].(func(*base.Module, i) j)(m, X)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		e = d
		goto c
	}
	Y = 0
	*I(p.Add(a, v(u(c))+56)) = Y
	*I(p.Add(a, v(u(c))+52)) = Y
	*I(p.Add(a, u(c))) = l0
	base.MemoryFill(m, c+4, i(0), i(40))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+44)) = aV
	*I(p.Add(a, v(u(l0))+184)) = c
	if l4 == 0 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = am
	*I(p.Add(a, v(u(c))+128)) = 11027292
	Z = 0
	*I(p.Add(a, v(u(c))+124)) = Z
	*B(p.Add(a, v(u(c))+123)) = b(Z)
	Fn46847(m, l0, c+128, c+124, c+123)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = 0
	aX = i(*B(p.Add(a, v(u(c))+123)))
	if aX != 0 {
		h = aa
		goto i
	}
	t = *I(p.Add(a, v(u(c))+124))
	if t == 0 {
		goto z
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 124, 4)))
	ab = m.T0[aZ].(func(*base.Module, i) i)(m, t)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ab == 0 {
		h = aa
		goto i
	}
	a1 = Fn8999(m, ab, 10282704, 10282752, -1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = a1
i:
	*I(p.Add(a, v(u(c))+56)) = h
	l = h
l:
	if l == 0 {
		goto m
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+-48)), 0, 4)))
	*I(p.Add(a, v(u(c))+128)) = l + bg
	Fn46851(m, l0, c+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
m:
	x = *I(p.Add(a, v(u(c))+56))
	if x == 0 {
		goto e
	}
	ad = *I(p.Add(a, k[26]))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 160, 4)))
	y = m.T0[bj].(func(*base.Module, i) i)(m, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if bm < 0 {
		goto A
	}
	ae = y
B:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if bo < 0 {
		goto C
	}
	af = l3
D:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 112, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 32, 4)))
	br = m.T0[bq].(func(*base.Module, i, i, i) i)(m, ad, ae, af)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto e
	}
	ag = *I(p.Add(a, v(u(c))+56))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt+-148)), 0, 4)))
	z = ag + bu
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 48, 4)))
	if l4 == 0 {
		goto E
	}
	cm = m.T0[ah].(func(*base.Module, i) j)(m, z)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn46902(m, l0, cm, c+52)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(c))+52))
	if A == 0 {
		goto e
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz+-48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = A + bA
	Fn46851(m, l0, c+128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
F:
	C = *I(p.Add(a, v(u(c))+52))
	if C == 0 {
		goto e
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+-48)), 0, 4)))
	ai = C + bG
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 20, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, ai)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn25388(m, l5, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(c))+56))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+-48)), 0, 4)))
	ak = aj + bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 20, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, ak)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn25388(m, l6, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
e:
	bT = *I(p.Add(a, v(u(c))+64))
	bU = Fn47997(m, bT, c+60)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b1 = Fn46843(m, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		e = d
		goto c
	}
	if bU != 0 {
		D = W
		goto h
	}
	b3 = *I(p.Add(a, v(u(c))+60))
	o = b3
	goto x
b:
	ch = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = Fn46829(m, f)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto d
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
d:
	return 0
o:
	g = O
	goto p
r:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	R = ax
	goto s
c:
	cc = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn46049(m, c+64, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	if e == 0 {
		goto G
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 12, 4)))
	m.T0[cf].(func(*base.Module, i))(m, e)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto d
	}
G:
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto b
g:
	ca = Fn46829(m, f)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		e = G
		goto c
	}
	m.G0 = c + 144
	return H
t:
	aE = 0
	aF = *I(p.Add(a, k[25]))
	aG = *I(p.Add(a, k[27]))
	Fn16351(m, c, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto u
v:
	aJ = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aK {
		goto H
	}
	aL = *I(p.Add(a, u(c)))
	Fn9058(m, aL)
	a = m.M
H:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto b
k:
	al = 0
	*I(p.Add(a, v(u(c))+64)) = al
	if E == al {
		goto I
	}
	b5 = Fn47998(m, E)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		e = d
		goto c
	}
	Fn9018(m, b5, 12)
	a = m.M
I:
	if d == 0 {
		G = d
		H = F
		goto g
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 12, 4)))
	m.T0[b8].(func(*base.Module, i))(m, d)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	G = d
	H = F
	goto g
h:
	b4 = *I(p.Add(a, v(u(c))+64))
	E = b4
	F = D
	goto k
f:
	bZ = Fn46843(m, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		e = d
		goto c
	}
	D = 1
	goto h
a:
	bW = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = Fn46843(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		e = d
		goto c
	}
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	e = d
	goto c
y:
	bd = Fn46954(m, l0, am, c+56)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto f
	}
	goto m
z:
	*I(p.Add(a, v(u(c))+116)) = 0
	a3 = Fn47833(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, v(u(l0))+132))
	ac = 0
	a6 = Fn47852(m, a5, c+128, ac, ac, c+116)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto f
	}
	q = *I(p.Add(a, v(u(c))+116))
	if q == 0 {
		h = 0
		goto i
	}
	w = Fn8999(m, q, 10282704, 10282752, -1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+56)) = w
	if w != 0 {
		l = w
		goto l
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	m.T0[ba].(func(*base.Module, i))(m, q)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto d
	}
	bc = *I(p.Add(a, v(u(c))+56))
	l = bc
	goto l
A:
	ae = bl
	goto B
C:
	af = bn
	goto D
E:
	cn = m.T0[ah].(func(*base.Module, i) j)(m, z)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn46900(m, l0, cn, c+52)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto f
	}
	goto F
	goto d
}
func Fn49952(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, d, c, O, e, P, n, Q, o, R, k, l, T, U, V, W i
	var X, Y, Z, aa, ab, ac, ad, q, ae, r, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, s, ar, t, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, w, aE, x, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, y, aR, z, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, A, a4, C, a5, a6, f, a7, a8, D, a9, H, ba, K i
	var G, bb, L, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo i
	var bp, bq, br, E, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD i
	var bE, bF, bG, F, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 i
	var g, h, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg j
	var ch, ci j
	_ = a9
	N = m.G0
	d = N - 48
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11074236
	base.MemoryFill(m, l0+4, i(0), i(152))
	c = l0 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = 0
	*I(p.Add(a, u(c))) = 11074352
	base.MemoryFill(m, l0+12, i(0), i(36))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	*I(p.Add(a, v(u(c))+40)) = l0 + 52
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = g
	*I(p.Add(a, v(u(c))+52)) = l0 + 64
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = g
	*I(p.Add(a, v(u(c))+64)) = l0 + 76
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8))) = g
	*I(p.Add(a, v(u(c))+76)) = l0 + 88
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = g
	*I(p.Add(a, v(u(c))+88)) = l0 + 100
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = g
	*I(p.Add(a, v(u(c))+100)) = l0 + 112
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = g
	*I(p.Add(a, v(u(c))+112)) = l0 + 124
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	*I(p.Add(a, v(u(c))+124)) = l0 + 136
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(O)
	e = l0 + 160
	base.MemoryFill(m, e, i(0), i(148))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 8))) = 0
	*I(p.Add(a, u(e))) = 11074352
	base.MemoryFill(m, l0+164, i(0), i(36))
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = h
	*I(p.Add(a, v(u(e))+40)) = l0 + 204
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 8))) = h
	*I(p.Add(a, v(u(e))+52)) = l0 + 216
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = h
	*I(p.Add(a, v(u(e))+64)) = l0 + 228
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 8))) = h
	*I(p.Add(a, v(u(e))+76)) = l0 + 240
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 8))) = h
	*I(p.Add(a, v(u(e))+88)) = l0 + 252
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 8))) = h
	*I(p.Add(a, v(u(e))+100)) = l0 + 264
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8))) = h
	*I(p.Add(a, v(u(e))+112)) = l0 + 276
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4))) = 0
	*I(p.Add(a, v(u(e))+124)) = l0 + 288
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))) = b(P)
	n = Fn11138(m, d+36, 927126)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = Fn11138(m, d+24, 1008258)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	k = l0 + 120
	l = l0 + 132
	Fn46625(m, c, 0, n, o, k, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aa {
		goto k
	}
	ab = *I(p.Add(a, u(o)))
	Fn9058(m, ab)
	a = m.M
k:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ac {
		goto l
	}
	ad = *I(p.Add(a, u(n)))
	Fn9058(m, ad)
	a = m.M
l:
	q = Fn11138(m, d+36, 784995)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = Fn11138(m, d+24, 1057755)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	Fn46625(m, c, 1, q, r, k, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto m
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < an {
		goto n
	}
	ao = *I(p.Add(a, u(r)))
	Fn9058(m, ao)
	a = m.M
n:
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < ap {
		goto o
	}
	aq = *I(p.Add(a, u(q)))
	Fn9058(m, aq)
	a = m.M
o:
	s = Fn11138(m, d+36, 853328)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = Fn11138(m, d+24, 290059)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	Fn46625(m, c, 2, s, t, k, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto p
	}
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aA {
		goto q
	}
	aB = *I(p.Add(a, u(t)))
	Fn9058(m, aB)
	a = m.M
q:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aC {
		goto r
	}
	aD = *I(p.Add(a, u(s)))
	Fn9058(m, aD)
	a = m.M
r:
	w = Fn11138(m, d+36, 788738)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = Fn11138(m, d+24, 1003899)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	Fn46625(m, c, 3, w, x, k, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto s
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < aN {
		goto t
	}
	aO = *I(p.Add(a, u(x)))
	Fn9058(m, aO)
	a = m.M
t:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aP {
		goto u
	}
	aQ = *I(p.Add(a, u(w)))
	Fn9058(m, aQ)
	a = m.M
u:
	y = Fn11138(m, d+36, 775977)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	z = Fn11138(m, d+24, 1077961)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto f
	}
	Fn46625(m, c, 4, y, z, k, l)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto v
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < a0 {
		goto w
	}
	a1 = *I(p.Add(a, u(z)))
	Fn9058(m, a1)
	a = m.M
w:
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < a2 {
		goto x
	}
	a3 = *I(p.Add(a, u(y)))
	Fn9058(m, a3)
	a = m.M
x:
	A = Fn11138(m, d+36, 952999)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	C = Fn11138(m, d+12, 1020120)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto g
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 14840756, 4)))
	f = Fn11138(m, d, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto h
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	a9 = base.B2i32(D < 0)
	if D < 0 {
		goto y
	}
	H = f
z:
	ba = *I(p.Add(a, v(u(f))+4))
	if D < 0 {
		goto A
	}
	K = D
B:
	G = Fn12956(m, C, H, K)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto i
	}
	L = G + 8
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4))) = bc
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = cd
	*J(p.Add(a, u(G))) = 0
	*I(p.Add(a, u(L))) = 0
	Fn46625(m, c, 5, A, d+24, k, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto C
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bV {
		goto D
	}
	bW = *I(p.Add(a, v(u(d))+24))
	Fn9058(m, bW)
	a = m.M
D:
	bX = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < bX {
		goto E
	}
	bY = *I(p.Add(a, u(f)))
	Fn9058(m, bY)
	a = m.M
E:
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bZ {
		goto F
	}
	b0 = *I(p.Add(a, u(C)))
	Fn9058(m, b0)
	a = m.M
F:
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < b1 {
		goto G
	}
	b2 = *I(p.Add(a, u(A)))
	Fn9058(m, b2)
	a = m.M
G:
	m.G0 = d + 48
	return l0
a:
	bq = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	br = m.G0
	E = br - 16
	m.G0 = E
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = l0 + 296
	Fn23093(m, E+12)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	Fn46651(m, l0+284, bs)
	a = m.M
	bt = *I(p.Add(a, v(u(e))+116))
	Fn46652(m, l0+272, bt)
	a = m.M
	bu = *I(p.Add(a, v(u(e))+104))
	Fn46651(m, l0+260, bu)
	a = m.M
	bv = *I(p.Add(a, v(u(e))+92))
	Fn46652(m, l0+248, bv)
	a = m.M
	bw = *I(p.Add(a, v(u(e))+80))
	Fn46651(m, l0+236, bw)
	a = m.M
	bx = *I(p.Add(a, v(u(e))+68))
	Fn46652(m, l0+224, bx)
	a = m.M
	by = *I(p.Add(a, v(u(e))+56))
	Fn46651(m, l0+212, by)
	a = m.M
	bz = *I(p.Add(a, v(u(e))+44))
	Fn46652(m, l0+200, bz)
	a = m.M
	bA = i(*S(p.Add(a, v(u(e))+39)))
	if -1 < bA {
		goto H
	}
	bB = *I(p.Add(a, v(u(e))+28))
	Fn9058(m, bB)
	a = m.M
H:
	bC = i(*S(p.Add(a, v(u(e))+27)))
	if -1 < bC {
		goto I
	}
	bD = *I(p.Add(a, v(u(e))+16))
	Fn9058(m, bD)
	a = m.M
I:
	bE = i(*S(p.Add(a, v(u(e))+15)))
	if -1 < bE {
		goto J
	}
	bF = *I(p.Add(a, v(u(e))+4))
	Fn9058(m, bF)
	a = m.M
J:
	m.G0 = E + 16
	bG = m.G0
	F = bG - 16
	m.G0 = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = l0 + 144
	Fn23093(m, F+12)
	a = m.M
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+132, bH)
	a = m.M
	bI = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+120, bI)
	a = m.M
	bJ = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+108, bJ)
	a = m.M
	bK = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+96, bK)
	a = m.M
	bL = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+84, bL)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+72, bM)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+60, bN)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+48, bO)
	a = m.M
	bP = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bP {
		goto K
	}
	bQ = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bQ)
	a = m.M
K:
	bR = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bR {
		goto L
	}
	bS = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bS)
	a = m.M
L:
	bT = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bT {
		goto M
	}
	bU = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bU)
	a = m.M
M:
	m.G0 = F + 16
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	return 0
b:
	X = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < Y {
		goto N
	}
	Z = *I(p.Add(a, u(n)))
	Fn9058(m, Z)
	a = m.M
N:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
j:
	U = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < V {
		goto O
	}
	W = *I(p.Add(a, u(o)))
	Fn9058(m, W)
	a = m.M
O:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto b
c:
	ak = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < al {
		goto P
	}
	am = *I(p.Add(a, u(q)))
	Fn9058(m, am)
	a = m.M
P:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
m:
	ah = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < ai {
		goto Q
	}
	aj = *I(p.Add(a, u(r)))
	Fn9058(m, aj)
	a = m.M
Q:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto c
d:
	ax = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < ay {
		goto R
	}
	az = *I(p.Add(a, u(s)))
	Fn9058(m, az)
	a = m.M
R:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto a
p:
	au = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < av {
		goto S
	}
	aw = *I(p.Add(a, u(t)))
	Fn9058(m, aw)
	a = m.M
S:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto d
e:
	aK = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aL {
		goto T
	}
	aM = *I(p.Add(a, u(w)))
	Fn9058(m, aM)
	a = m.M
T:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto a
s:
	aH = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < aI {
		goto U
	}
	aJ = *I(p.Add(a, u(x)))
	Fn9058(m, aJ)
	a = m.M
U:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto e
f:
	aX = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < aY {
		goto V
	}
	aZ = *I(p.Add(a, u(y)))
	Fn9058(m, aZ)
	a = m.M
V:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
v:
	aU = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < aV {
		goto W
	}
	aW = *I(p.Add(a, u(z)))
	Fn9058(m, aW)
	a = m.M
W:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto f
g:
	bn = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bo {
		goto X
	}
	bp = *I(p.Add(a, u(A)))
	Fn9058(m, bp)
	a = m.M
X:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
h:
	bk = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bl {
		goto Y
	}
	bm = *I(p.Add(a, u(C)))
	Fn9058(m, bm)
	a = m.M
Y:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto g
i:
	bh = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bi {
		goto Z
	}
	bj = *I(p.Add(a, u(f)))
	Fn9058(m, bj)
	a = m.M
Z:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto h
y:
	H = a8
	goto z
A:
	K = ba
	goto B
C:
	be = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bf {
		goto aa
	}
	bg = *I(p.Add(a, v(u(d))+24))
	Fn9058(m, bg)
	a = m.M
aa:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto i
}
func Fn49964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, c, w, x, y, z, A, B, C, D, E, F, d, G, e i
	var H, J, K, L, N, O, P, f, Q, R, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, g, am, h i
	var an, ao, ap, aq, ar, as, at, k, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, l, aP, n i
	var aQ, aR, aS, aT, aU, aV, aW, o, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, q, bi, r i
	var bj, bk, bl, bm, bn, bo, bp, s, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX j
	_, _, _, _, _ = z, X, aA, a3, bw
	t = m.G0
	b = t - 32
	m.G0 = b
	c = Fn11138(m, b+20, 406314)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, l1, c, l0+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, u(c)))
	Fn9058(m, F)
	a = m.M
g:
	d = Fn11138(m, b+20, 9359917)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = Fn46546(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < N {
		goto i
	}
	O = *I(p.Add(a, u(d)))
	Fn9058(m, O)
	a = m.M
i:
	Fn49960(m, e, l0+40, l0+52)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = Fn11138(m, b+20, 164980)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	m.T0[T].(func(*base.Module, i, i))(m, b+8, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 56, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, l1, f, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < af {
		goto k
	}
	ag = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, ag)
	a = m.M
k:
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ah {
		goto l
	}
	ai = *I(p.Add(a, u(f)))
	Fn9058(m, ai)
	a = m.M
l:
	aj = *I(p.Add(a, u(e)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 64, 4)))
	m.T0[ak].(func(*base.Module, i))(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = Fn11138(m, b+20, 9359917)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = Fn46546(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto m
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ar {
		goto n
	}
	as = *I(p.Add(a, u(g)))
	Fn9058(m, as)
	a = m.M
n:
	Fn49960(m, h, l0+64, l0+76)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = Fn11138(m, b+20, 141830)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 48, 4)))
	m.T0[aw].(func(*base.Module, i, i))(m, b+8, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 56, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i) i)(m, l1, k, b+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto o
	}
	aI = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < aI {
		goto p
	}
	aJ = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, aJ)
	a = m.M
p:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aK {
		goto q
	}
	aL = *I(p.Add(a, u(k)))
	Fn9058(m, aL)
	a = m.M
q:
	aM = *I(p.Add(a, u(h)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 64, 4)))
	m.T0[aN].(func(*base.Module, i))(m, h)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	l = Fn11138(m, b+20, 9359917)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = Fn46546(m, l)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto r
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aU {
		goto s
	}
	aV = *I(p.Add(a, u(l)))
	Fn9058(m, aV)
	a = m.M
s:
	Fn49960(m, n, l0+88, l0+100)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = Fn11138(m, b+20, 100835)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 48, 4)))
	m.T0[aZ].(func(*base.Module, i, i))(m, b+8, n)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 56, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i, i) i)(m, l1, o, b+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto t
	}
	bb = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bb {
		goto u
	}
	bc = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, bc)
	a = m.M
u:
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bd {
		goto v
	}
	be = *I(p.Add(a, u(o)))
	Fn9058(m, be)
	a = m.M
v:
	bf = *I(p.Add(a, u(n)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 64, 4)))
	m.T0[bg].(func(*base.Module, i))(m, n)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	q = Fn11138(m, b+20, 9359917)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	r = Fn46546(m, q)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto w
	}
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bn {
		goto x
	}
	bo = *I(p.Add(a, u(q)))
	Fn9058(m, bo)
	a = m.M
x:
	Fn49960(m, r, l0+112, l0+124)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	s = Fn11138(m, b+20, 125390)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 48, 4)))
	m.T0[bs].(func(*base.Module, i, i))(m, b+8, r)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	bu = *I(p.Add(a, u(l1)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 56, 4)))
	bw = m.T0[bv].(func(*base.Module, i, i, i) i)(m, l1, s, b+8)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto y
	}
	bE = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bE {
		goto z
	}
	bF = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, bF)
	a = m.M
z:
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bG {
		goto A
	}
	bH = *I(p.Add(a, u(s)))
	Fn9058(m, bH)
	a = m.M
A:
	bI = *I(p.Add(a, u(r)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 64, 4)))
	m.T0[bJ].(func(*base.Module, i))(m, r)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.G0 = b + 32
	return
f:
	B = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto B
	}
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
B:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
a:
	return
h:
	J = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto C
	}
	L = *I(p.Add(a, u(d)))
	Fn9058(m, L)
	a = m.M
C:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
b:
	ac = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ad {
		goto D
	}
	ae = *I(p.Add(a, u(f)))
	Fn9058(m, ae)
	a = m.M
D:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
j:
	Z = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < aa {
		goto E
	}
	ab = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, ab)
	a = m.M
E:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto b
m:
	ao = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ap {
		goto F
	}
	aq = *I(p.Add(a, u(g)))
	Fn9058(m, aq)
	a = m.M
F:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
c:
	aF = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto G
	}
	aH = *I(p.Add(a, u(k)))
	Fn9058(m, aH)
	a = m.M
G:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
o:
	aC = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < aD {
		goto H
	}
	aE = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, aE)
	a = m.M
H:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto c
r:
	aR = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aS {
		goto I
	}
	aT = *I(p.Add(a, u(l)))
	Fn9058(m, aT)
	a = m.M
I:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
d:
	a8 = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a9 {
		goto J
	}
	ba = *I(p.Add(a, u(o)))
	Fn9058(m, ba)
	a = m.M
J:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
t:
	a5 = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < a6 {
		goto K
	}
	a7 = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, a7)
	a = m.M
K:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto d
w:
	bk = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bl {
		goto L
	}
	bm = *I(p.Add(a, u(q)))
	Fn9058(m, bm)
	a = m.M
L:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
e:
	bB = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bC {
		goto M
	}
	bD = *I(p.Add(a, u(s)))
	Fn9058(m, bD)
	a = m.M
M:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
y:
	by = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < bz {
		goto N
	}
	bA = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, bA)
	a = m.M
N:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto e
}
func Fn52037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bY, K, L, t, bZ, w, aN, aO, aP, x, y, aQ, aR, ak, b0, k i
	var b1, N, d, l, al, b2, n, b3, O, o, e, P, q, aS, b4, Q i
	var r, aT, b5, aU, aV, am, an, R, ao, b6, aW, aX, z, aY, A, aZ i
	var S, T, U, C, b7, a0, a1, b8, b9, ap, ca, cb, V, W, X, a2 i
	var a3, a4, a5, a6, cc, a7, a8, a9, ba, cd, bb, s, D, j, Y, bc i
	var Z, aa, ab, E, ce, aq, c, f, bd, be, ac, bf, F, bg, bh, bi i
	var bj, bk, bl, ar, g, h, bm, bn, as, bo, bp, bq, at, br, au, bs i
	var bt, bu, av, ad, cf, bv, bw, bx, aw, by, ae, bz, bA, bB, bC, bD i
	var ax, af, cg, bE, bF, ay, bG, bH, bI, bJ, bK, az, aA, aB, aC, bL i
	var bM, bN, bO, aD, aE, aF, ch, aG, ci, ag, bP, bQ, bR, ah, G, bS i
	var H, aH, aI, bT, ai, aj, bU, bV, bW, aJ, aK, cj, aL, bX, aM i
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = 8
	L = 9
	t = base.I32_div_s(bY+K, L)
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = base.I32_div_s(bZ+K, L)
	aN = *I(p.Add(a, u(l1)))
	aO = base.I32_div_s(aN+K, L)
	aP = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aQ = *I(p.Add(a, u(l0)))
	aR = base.I32_div_s(aQ+K, L)
	ak = y + aR<<(uint(aP)%32)
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if b0 != 0 {
		d = y
		l = aR
		goto k
	}
	if aQ < 1 {
		N = y
		goto b
	}
	k = y + 4
l:
	if u(ak) <= u(k) {
		N = k
		goto b
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if b1 == 0 {
		k = k + 4
		goto l
	}
	N = k
b:
	d = N
	l = (ak - N) >> 2
k:
	al = x + aO<<(uint(aP)%32)
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if b2 != 0 {
		o = aO
		e = x
		goto m
	}
	if aN < 1 {
		O = x
		goto c
	}
	n = x + 4
n:
	if u(al) <= u(n) {
		O = n
		goto c
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b3 == 0 {
		n = n + 4
		goto n
	}
	O = n
c:
	o = (al - O) >> 2
	e = O
m:
	if o <= l {
		goto o
	}
	V = 1
	W = w
	X = t
d:
	if l2 == 0 {
		a6 = V
		goto e
	}
	a2 = i(*B(p.Add(a, v(u(l0))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(a2)
	if V != 0 {
		goto p
	}
	a3 = o
	a4 = W
	a5 = X
q:
	a8 = a3
	a9 = a5
	ba = a4
r:
	bb = l0
	s = d
	D = e
	j = l
	Y = a8
	bc = l1
	Z = a9
	aa = ba
s:
	if t < w {
		goto t
	}
	ab = t
u:
	E = *I(p.Add(a, v(u(l2))+8))
	ce = base.B2i32(j+ab <= E)
	if ce == 0 {
		goto v
	}
	aq = 0
	c = ab
	f = j
f:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	*I(p.Add(a, u(l2))) = f * 9
	if bd < be {
		goto w
	}
	ac = bd
x:
	*I(p.Add(a, v(u(l2))+4)) = ac
	bf = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	bg = f << (uint(bf) % 32)
	if j+ab <= E {
		ar = Y
		g = Z
		h = aa
		goto y
	}
	bh = c * 9
	if bh < ac {
		goto z
	}
	bi = ac
A:
	*I(p.Add(a, v(u(l2))+4)) = bi
	if f < Y {
		goto B
	}
	bj = Y
C:
	if c < Z {
		goto D
	}
	bk = Z
E:
	if c < aa {
		goto F
	}
	bl = aa
G:
	ar = bj
	g = bk
	h = bl
y:
	bm = F + bg + c<<(uint(bf)%32)
	bn = s + bg
	as = bn + h<<2
	if h <= g {
		goto H
	}
	bo = 2
	bp = g << (uint(bo) % 32)
	if c <= h {
		au = bm
		goto g
	}
	bq = 2
	at = F + (h+f)<<(uint(bq)%32)
	br = (c - h) << (uint(bq) % 32)
	if br == 0 {
		au = at
		goto g
	}
	base.MemoryFill(m, at, i(0), br)
	au = at
g:
	bs = au
	bt = as
I:
	bu = -4
	av = bs + bu
	ad = bt + bu
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = cf
	if u(bn+bp) < u(ad) {
		bs = av
		bt = ad
		goto I
	}
	bI = av
	bJ = D + ar<<(uint(bo)%32) + bp
	bK = ad
J:
	az = 0
	aA = bI
	aB = bJ
	aC = bK
K:
	if u(aB) <= u(D) {
		bR = az
		ah = aA
		G = aC
		goto L
	}
	bL = az
	bM = aA
	bN = aB
	bO = aC
M:
	aD = -4
	aE = bM + aD
	aF = bO + aD
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aG = bN + aD
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	ag = ch - ci - bL&1
	if ag < 0 {
		goto N
	}
	bP = ag
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = bP
	bQ = i(u(ag) >> 31)
	if u(D) < u(aG) {
		bL = bQ
		bM = aE
		bN = aG
		bO = aF
		goto M
	}
	bR = bQ
	ah = aE
	G = aF
L:
	if bR == 0 {
		ai = ah
		aj = G
		goto h
	}
	if u(G) <= u(s) {
		ai = ah
		aj = G
		goto h
	}
	bS = ah
	H = G + -4
P:
	aH = bS + -4
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if aI < 1 {
		goto Q
	}
	bT = -1
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = bT + aI
	if 0 < aI {
		goto S
	}
	if u(s) < u(H) {
		bS = aH
		H = H + -4
		goto P
	}
S:
	ai = aH
	aj = H + 0
h:
	if u(aj) <= u(s) {
		aL = ai
		goto T
	}
	bU = ai
	bV = aj
U:
	bW = -4
	aJ = bU + bW
	aK = bV + bW
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = cj
	if u(s) < u(aK) {
		bU = aJ
		bV = aK
		goto U
	}
	aL = aJ
T:
	if u(aL) <= u(F) {
		goto V
	}
	bX = aL
W:
	aM = bX + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = 0
	if u(F) < u(aM) {
		bX = aM
		goto W
	}
V:
	return aq
p:
	cd = a2 ^ 1
	*B(p.Add(a, v(u(l2))+12)) = b(cd)
	bb = l1
	s = e
	D = d
	j = o
	Y = l
	bc = l0
	Z = W
	aa = X
	goto s
e:
	cc = i(*B(p.Add(a, v(u(l0))+12)))
	if cc == a6 {
		goto X
	}
	a7 = -1
Y:
	return a7
o:
	if o != l {
		goto Z
	}
	P = w<<2 + -4
aa:
	q = ak + P
	aS = base.B2i32(u(q) < u(d))
	if u(q) < u(d) {
		goto ab
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if b4 == 0 {
		P = P + -4
		goto aa
	}
ab:
	Q = t<<2 + -4
ac:
	r = al + Q
	aT = base.B2i32(u(r) < u(e))
	if u(r) < u(e) {
		goto ad
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if b5 == 0 {
		Q = Q + -4
		goto ac
	}
ad:
	aU = 2
	aV = 1
	am = Q>>(uint(aU)%32) + aV
	an = P>>(uint(aU)%32) + aV
	if u(d) <= u(q) {
		goto ae
	}
	S = d
	T = e
	U = aS
	C = aT
a:
	if U != 0 {
		goto af
	}
	if C != 0 {
		goto ag
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a0 = S
	a1 = b7
ah:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	V = base.B2i32(b8 < a1)
	W = an
	X = am
	goto d
i:
	a6 = 0
	goto e
Z:
	if l2 == 0 {
		goto i
	}
	cb = i(*B(p.Add(a, v(u(l0))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(cb)
	a8 = o
	a9 = t
	ba = w
	goto r
ag:
	if l2 == 0 {
		goto i
	}
	ca = i(*B(p.Add(a, v(u(l0))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(ca)
	a3 = l
	a4 = an
	a5 = am
	goto q
af:
	if C != 0 {
		goto ai
	}
	V = 1
	W = an
	X = am
	goto d
ae:
	if u(r) < u(e) {
		S = d
		T = e
		U = aS
		C = aT
		goto a
	}
	R = d
	ao = e
aj:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if b6 != aW {
		a0 = R
		a1 = aW
		goto ah
	}
	aX = 4
	z = ao + aX
	aY = base.B2i32(u(r) < u(z))
	A = R + aX
	aZ = base.B2i32(u(q) < u(A))
	if u(q) < u(A) {
		S = A
		T = z
		U = aZ
		C = aY
		goto a
	}
	if u(z) <= u(r) {
		R = A
		ao = z
		goto aj
	}
	S = A
	T = z
	U = aZ
	C = aY
	goto a
ai:
	if l2 == 0 {
		return 0
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4))) = ap
	*B(p.Add(a, v(u(l2))+12)) = b(ap)
	*J(p.Add(a, u(l2))) = 1
	return ap
X:
	a7 = 1
	goto Y
v:
	if j <= E {
		goto ak
	}
	aq = 2
	c = 0
	f = E
	goto f
t:
	ab = w
	goto u
ak:
	aq = 1
	c = E - j
	f = j
	goto f
w:
	ac = be
	goto x
z:
	bi = bh
	goto A
B:
	bj = f
	goto C
D:
	bk = c
	goto E
F:
	bl = c
	goto G
H:
	bv = 2
	bw = D + ar<<(uint(bv)%32)
	if c <= g {
		ae = bm
		goto j
	}
	bx = 2
	aw = F + (g+f)<<(uint(bx)%32)
	by = (c - g) << (uint(bx) % 32)
	if by == 0 {
		ae = aw
		goto j
	}
	base.MemoryFill(m, aw, i(0), by)
	ae = aw
j:
	bz = bw + g<<(uint(bv)%32)
	if g <= h {
		bI = ae
		bJ = bz
		bK = as
		goto J
	}
	bA = 0
	bB = ae
	bC = bz
al:
	bD = -4
	ax = bB + bD
	af = bC + bD
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bE = bA&1 + cg
	bF = 0
	ay = bF - bE
	if ay < bF {
		goto am
	}
	bG = ay
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = bG
	bH = i(u(ay) >> 31)
	if u(bw+h<<2) < u(af) {
		bA = bH
		bB = ax
		bC = af
		goto al
	}
	az = bH
	aA = ax
	aB = af
	aC = as
	goto K
am:
	bG = 1000000000 - bE
	goto an
N:
	bP = ag + 1000000000
	goto O
Q:
	bT = 999999999
	goto R
}
func Fn53763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, Y, c, z, A, C, D, f, r, E, F, G, K, L, N, O i
	var Z, aa, d, q, P, l, ab, ac, o, ad, Q, s, ae, af, ag, R i
	var ah, ai, aj, S, ak, al, am, t, an, w, ao, ap, aq, e, ar, x i
	var as, at, au, av, aw, T, ax, V, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, n, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, by i
	var bz, bA, g, bB, bC, bD, bE, bF, bG, bH, bI, y, W, bJ j
	_, _, _, _, _, _, _, _, _, _, _ = X, ab, ae, ah, ak, aS, bc, bj, bq, bs, bu
	X = 0
	Y = m.G0
	c = Y - 1280
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	bz = base.I64_rem_u_s(base.I64_extend_i32_u(A)*1048577+base.I64_extend_i32_u(i(u(C)>>6))^1653893711, base.I64_extend_i32_u(D))
	f = z + base.I32_wrap_i64(bz)*9120
	r = f + 32
	E = c + 652
	F = c + 108
	G = z
	K = A
	L = C
	N = D
j:
	bA = base.I64_rem_u_s(base.I64_extend_i32_u(K)*1048577+base.I64_extend_i32_u(i(u(L)>>6))^1653893711, base.I64_extend_i32_u(N))
	O = 0
	Z = Fn53741(m, G+base.I32_wrap_i64(bA)*9120, l0, O, O)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto e
	}
	d = c + 88
	q = c + 96
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	P = c + 104
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = l
	*I(p.Add(a, u(q))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4))) = l
	*J(p.Add(a, v(u(c))+620)) = g
	*I(p.Add(a, v(u(c))+92)) = F
	ab = 100
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(100), 4)))))
	o = 1
	ad = ac + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(100), 4))), u(ad))
	Q = c + 648
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = l
	s = c + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1172, 4))) = l
	*J(p.Add(a, v(u(c))+1164)) = g
	*I(p.Add(a, v(u(c))+640)) = E
	*I(p.Add(a, v(u(c))+636)) = E
	ae = 644
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(644), 4)))))
	ag = af + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(644), 4))), u(ag))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4))) = l
	*B(p.Add(a, v(u(c))+1178)) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1192, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	*J(p.Add(a, u(s))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = l
	*J(p.Add(a, v(u(d))+1076)) = g
	R = c + 652
	*I(p.Add(a, v(u(d))+548)) = R
	*I(p.Add(a, u(Q))) = l
	*I(p.Add(a, u(s))) = R
	ah = 556
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aj = ai + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aj))
	*J(p.Add(a, u(d))) = g
	*J(p.Add(a, u(q))) = g
	*I(p.Add(a, v(u(d))+540)) = l
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, u(P))) = l
	S = c + 108
	*I(p.Add(a, v(u(d))+4)) = S
	*I(p.Add(a, u(q))) = S
	ak = 12
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	am = al + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(am))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(l)
	*B(p.Add(a, v(u(d))+1090)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4))) = l1
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1264, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 4))) = t
	*B(p.Add(a, v(u(c))+1260)) = b(t)
	*I(p.Add(a, v(u(c))+1252)) = 5464
	*I(p.Add(a, v(u(c))+1248)) = 513838
	*I(p.Add(a, v(u(c))+1244)) = 7
	*J(p.Add(a, v(u(c))+1236)) = 1
	an = *I(p.Add(a, k[28]))
	*I(p.Add(a, v(u(c))+1224)) = l0
	w = *I(p.Add(a, u(l0)))
	ao = base.B2i32(u(w+51200015) < 399999) | base.B2i32(w == an)
	*B(p.Add(a, v(u(c))+1232)) = b(ao)
	ap = *I(p.Add(a, k[29]))
	aq = *I(p.Add(a, v(u(l0))+4))
	bB = j(*U(p.Add(a, k[30])))
	bC = base.I64_rem_u_s(base.I64_extend_i32_u(w)*1048577+base.I64_extend_i32_u(i(u(aq)>>6))^1653893711, bB)
	*I(p.Add(a, v(u(c))+1268)) = ap + base.I32_wrap_i64(bC)*9120
	*I(p.Add(a, v(u(c))+1256)) = c + 88
	e = Fn53752(m, c+1224)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if x != 0 {
		goto k
	}
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = Fn53157(m, c+88)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	bu = 0
	bv = *I(p.Add(a, k[29]))
	bw = *I(p.Add(a, k[30]))
	bx = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, v(u(l0))+4))
	G = bv
	K = bx
	L = by
	N = bw
	goto j
e:
	m.G0 = c + 1280
	return
f:
	bq = Fn53157(m, c+88)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto d
	}
	goto e
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	at = *I(p.Add(a, u(e)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if at == au {
		goto m
	}
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
m:
	aw = base.AtomicLoad32_8u(m, x, i(32))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	ax = *I(p.Add(a, v(u(e))+80))
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ax, i(24), 4)))))
	if T != V {
		goto g
	}
	if aw == 0 {
		goto g
	}
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
g:
	if T == V {
		goto n
	}
	*I(p.Add(a, v(u(c))+84)) = 5467
	*I(p.Add(a, v(u(c))+80)) = 513838
	bD = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+40)) = bD
	Fn52839(m, r, c+40)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn57561(m, c+88)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn53745(m, c, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto f
	}
	aD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4))), u(aD))
	aE = base.AtomicLoad32_8u(m, f, i(60))
	if aE != 1 {
		goto b
	}
	aF = 0
	base.AtomicStore32_8(m, f, i(60), aF)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	Fn57688(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	bj = 0
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = bk + 1
b:
	*J(p.Add(a, v(u(c))+1224)) = 1000000
	bl = m.G0
	n = bl - 16
	m.G0 = n
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c+1224)), 0, 8)))
	if y < 1 {
		goto i
	}
	W = base.I64_div_u_s(y, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = W
	bJ = W*3294967296 + y
	*U(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = u(bJ)
	bm = m.G1
o:
	bn = Fn9094(m, n, n)
	a = m.M
	if bn != -1 {
		goto i
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm+28)), 0, 4)))
	if bo == 27 {
		goto o
	}
i:
	m.G0 = n + 16
	goto l
n:
	bE = *J(p.Add(a, v(u(e))+48))
	if bE != 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+76)) = 5477
	*I(p.Add(a, v(u(c))+72)) = 513838
	bF = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+16)) = bF
	Fn52839(m, r, c+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn57561(m, c+88)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+68)) = 5480
	*I(p.Add(a, v(u(c))+64)) = 513838
	bG = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = bG
	Fn53641(m, e+240, c+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn53646(m, e, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto f
	}
	aN = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4))), u(aN))
	aO = base.AtomicLoad32_8u(m, f, i(60))
	if aO != 1 {
		goto q
	}
	aP = 0
	base.AtomicStore32_8(m, f, i(60), aP)
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	Fn57688(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = aT + 1
q:
	aU = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(240), 4))), u(aU))
	aV = base.AtomicLoad32_8u(m, e, i(256))
	if aV != 1 {
		goto b
	}
	aW = 0
	base.AtomicStore32_8(m, e, i(256), aW)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	Fn57688(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto h
p:
	if l2 != 0 {
		goto r
	}
	Fn58989(m, 316352, 513838, 5488)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
r:
	*I(p.Add(a, v(u(c))+60)) = 5490
	*I(p.Add(a, v(u(c))+56)) = 513838
	bH = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+32)) = bH
	Fn52839(m, r, c+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn57561(m, c+88)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+52)) = 5493
	*I(p.Add(a, v(u(c))+48)) = 513838
	bI = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+24)) = bI
	Fn53641(m, e+240, c+24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn54925(m, e, 2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto s
	}
	a5 = Fn54933(m, f, e, 2, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto b
	}
s:
	a7 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4))), u(a7))
	a8 = base.AtomicLoad32_8u(m, f, i(60))
	if a8 != 1 {
		goto t
	}
	a9 = 0
	base.AtomicStore32_8(m, f, i(60), a9)
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	Fn57688(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 0
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = bd + 1
t:
	be = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(240), 4))), u(be))
	bf = base.AtomicLoad32_8u(m, e, i(256))
	if bf != 1 {
		goto b
	}
	bg = 0
	base.AtomicStore32_8(m, e, i(256), bg)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	Fn57688(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto h
d:
	return
}
func Fn54364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aw, g, ax, e, d, o, c, j, ay, az, aA, N, D, O, P, aB i
	var Q, R, T, aC, aD, aE, aF, V, aG, aH, W, r, aI, X, aJ, aK i
	var aL, aM, f, l, aN, E, aO, aP, aQ, Y, aR, aS, aT, s, aU, aV i
	var aW, Z, aa, ab, aX, ac, ad, ae, aY, t, w, x, y, aZ, af, ag i
	var ah, a0, F, a1, G, a2, a3, a4, a5, J, ai, h, a6, aj, a7, a8 i
	var ak, al, am, an, ao, a9, ba, bb, bc, bd, be, K, ap, bf, bg, bh i
	var bi, aq, bj, bk, bl, L, bm, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var ar, bw, n, bx, z, by, bz, bA, bB, bC, A, bD, bE, bF, bG, bH i
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, as, bR, bS, bT, bU, bV, bW i
	var bX, bY, bZ, b0, b1, b2, b3, at, b4, b5, C, au, av, b6, q i
	_, _, _, _, _, _, _, _, _, _ = aW, aZ, by, bB, bE, bH, bJ, bL, bN, bP
	aw = m.G0
	g = aw - 176
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 0
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 171, 1))) = b(ax)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 2))))
	c = *I(p.Add(a, u(l1)))
	j = Fn54365(m, c, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 16383 < u(j) {
		goto g
	}
	az = i(*B(p.Add(a, v(u(e))+14)))
	if az&2 == 0 {
		goto p
	}
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 2))))
	N = aA << 1
	D = N + 2
	O = N + i(u(D)>>12) + i(u(D)>>14)
	if u(O+15) < u(D) {
		goto q
	}
	P = -121 - O
r:
	aB = *I(p.Add(a, v(u(e))+8))
	Q = P + aB&131071
	R = 0
	if R < Q {
		goto s
	}
	T = R
t:
	if u(T) <= u(j+-2) {
		goto g
	}
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(j) < u(i(u(aC+-132)>>1)) {
		goto u
	}
g:
	W = 34
	r = Fn54516(m, c, 0, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if r == 0 {
		q = W
		goto f
	}
	X = Fn54365(m, c, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = i(*B(p.Add(a, v(u(e))+14)))
	if aK&2 == 0 {
		f = X
		l = r
		goto h
	}
	aL = Fn57752(m, c, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		au = W
		av = r
		goto k
	}
	f = X
	l = r
h:
	if o&65535 == 0 {
		goto v
	}
	aN = i(*B(p.Add(a, v(u(d))+42)))
	t = aN
l:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = base.I32_extend8_s(t)
	aZ = base.B2i32(y < w)
	if y < w {
		goto w
	}
	af = -137
x:
	ag = x + af
	if y < w {
		goto y
	}
	ah = -125
z:
	a0 = i(*B(p.Add(a, v(u(d))+40)))
	F = 8
	a1 = i(*B(p.Add(a, v(u(d))+41)))
	G = a0<<(uint(F)%32) | a1
	a2 = i(*B(p.Add(a, v(u(d))+46)))
	a3 = i(*B(p.Add(a, v(u(d))+47)))
	a4 = i(*B(p.Add(a, v(u(d))+54)))
	a5 = i(*B(p.Add(a, v(u(d))+55)))
	J = a4<<(uint(F)%32) | a5
	ai = ag - (ah + G - (a2<<(uint(F)%32) | a3) + i(u(J<<1+5)>>2))
	if u(ag) < u(ai) {
		goto A
	}
	h = ai
B:
	a6 = i(*H(p.Add(a, v(u(d))+46)))
	if a6 == 0 {
		goto C
	}
	if base.B2i32(u(h) < u(f))|base.B2i32(u(h) < u(i(u(x)>>5))) != 1 {
		goto i
	}
	if u(J) < 2 {
		goto i
	}
	aj = t & 255
	if -1 < y {
		goto D
	}
	a7 = i(*B(p.Add(a, v(u(d))+43)))
	ak = G + i(u(aj<<8&32512|a7)>>1) + -120
	al = -132
E:
	am = al + x
	an = am - ak
	if u(am) < u(an) {
		goto F
	}
	ao = an
G:
	if u(ao) < u(f) {
		goto b
	}
i:
	if o&65535 != 0 {
		goto d
	}
	a9 = i(*B(p.Add(a, v(u(e))+14)))
	if a9&2 != 0 {
		goto d
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if ba&64 == 0 {
		goto d
	}
	if u(J) < 2 {
		goto d
	}
	if u(i(u(x)>>4)+f) <= u(h) {
		goto d
	}
	bb = Fn54474(m, l1, g+172)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto b
	}
	bd = Fn54475(m, l1, g+172)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto b
	}
d:
	K = l1 + 4
	ap = *I(p.Add(a, v(u(l1))+8))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 49, 1))))
	if bg&128 == 0 {
		goto H
	}
	bh = Fn57708(m, ap, c, l4, l8, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = bh
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = L
	if L == 0 {
		goto J
	}
	bm = *I(p.Add(a, v(u(l1))+8))
	as = base.B2i32(ap != bm)
K:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 37, 1))))
	if bR&16 != 0 {
		goto m
	}
	if base.B2i32(o&65535 != 0)|as != 0 {
		goto n
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if bS != 1 {
		goto n
	}
	Fn53849(m, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
m:
	if l0&2 != 0 {
		goto o
	}
	bV = i(*B(p.Add(a, v(u(g))+171)))
	if bV&1 == 0 {
		goto o
	}
	bW = *I(p.Add(a, u(l5)))
	Fn56982(m, e, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
o:
	if o&65535 != 0 {
		goto e
	}
	bY = i(*B(p.Add(a, v(u(c))+32)))
	if bY&64 != 0 {
		goto e
	}
	bZ = *I(p.Add(a, v(u(c))+20))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 49, 1))))
	if b0&1 != 0 {
		goto e
	}
	b1 = i(*B(p.Add(a, v(u(e))+14)))
	if b1&2 == 0 {
		goto L
	}
	Fn56597(m, e, l8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
e:
	*I(p.Add(a, u(l6))) = l
	q = 10
f:
	m.G0 = g + 176
	return q
k:
	Fn54518(m, l4, av)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		q = au
		goto f
	}
a:
	return 0
u:
	aG = Fn57752(m, c, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		f = j
		l = 0
		goto h
	}
	q = 34
	goto f
p:
	aD = 0
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aF = i(*S(p.Add(a, v(u(d))+42)))
	if -1 < aF {
		goto M
	}
	V = -132
N:
	if u(i(u(aE+V)>>1)) <= u(j) {
		goto g
	}
	f = j
	l = aD
	goto h
q:
	P = -105
	goto r
s:
	T = Q
	goto t
M:
	V = -137
	goto N
j:
	if l == 0 {
		q = C
		goto f
	}
	au = C
	av = l
	goto k
b:
	at = 1000
	b4 = i(*H(p.Add(a, v(u(d))+64)))
	if b4 != 0 {
		C = at
		goto j
	}
	Fn54369(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	C = at
	goto j
v:
	E = i(*S(p.Add(a, v(u(d))+42)))
	aO = i(*B(p.Add(a, v(u(e))+14)))
	if aO&2 == 0 {
		t = E
		goto l
	}
	aP = i(*B(p.Add(a, v(u(d))+40)))
	aQ = i(*B(p.Add(a, v(u(d))+41)))
	if E < 0 {
		goto O
	}
	Y = -125
P:
	aR = i(*B(p.Add(a, v(u(d))+46)))
	aS = i(*B(p.Add(a, v(u(d))+47)))
	aT = m.G0
	s = aT - 16
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 14853772, 4)))
	if aU != 0 {
		goto Q
	}
	ae = 14870640
R:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if u(aY) <= u(aP<<8|aQ+f+Y-(aR<<8|aS)) {
		goto b
	}
	t = E
	goto l
O:
	Y = -120
	goto P
Q:
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(452), 4)))))
	aW = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aa = Z - aV
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = aa
	ab = 100
	aX = *I(p.Add(a, k[32]))
	ac = base.I32_div_u_s(Z*(ab-aX), ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = ac
	if u(aa) < u(ac) {
		goto S
	}
	ad = s + 8
T:
	ae = ad
	goto R
S:
	ad = s + 12
	goto T
w:
	af = -132
	goto x
y:
	ah = -120
	goto z
A:
	h = w
	goto B
C:
	if u(h) < u(f) {
		goto b
	}
	goto i
D:
	a8 = i(*B(p.Add(a, v(u(d))+43)))
	ak = G + i(u(a8<<1|aj<<9)>>2) + -125
	al = -137
	goto E
F:
	ao = 0
	goto G
H:
	aq = Fn54366(m, l0, l1, l4, l7, l8, g+171)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aq != 10 {
		C = aq
		goto j
	}
	bk = Fn54367(m, K, l4, c, l2, l3, l8)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	L = bk
	goto I
J:
	bn = i(*B(p.Add(a, v(u(e))+14)))
	if bn&2 == 0 {
		goto U
	}
	if o&65535 != 0 {
		goto b
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if bo&64 != 0 {
		goto b
	}
	Fn56592(m, e, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
U:
	bq = *I(p.Add(a, v(u(c))+20))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 49, 1))))
	if br&128 != 0 {
		goto b
	}
	bs = 0
	bt = *I(p.Add(a, k[33]))
	bu = Fn54463(m, bs, bt, K, c, l8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto b
	}
	ar = Fn54367(m, K, l4, c, l2, l3, l8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, u(l5))) = ar
	if ar != 0 {
		as = 1
		goto K
	}
	n = Fn52838(m, g+8, 1, 11869)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 156, 4))) = 2878
	*I(p.Add(a, v(u(n))+152)) = 507200
	*I(p.Add(a, u(n))) = 11200404
	z = n + 4
	by = Fn9639(m, z, 1522273, 20)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	Fn54515(m, z, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	bB = Fn9639(m, z, 1510530, 11)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	A = Fn54261(m, z, c+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	bE = Fn9639(m, A, 1524434, 10)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	bG = *I(p.Add(a, v(u(c))+20))
	bH = Fn54262(m, A, bG+20)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	bJ = Fn9639(m, A, 1543146, 12)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	bL = Fn8123(m, A, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	bP = Fn59017(m, n)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.ExcPending = 0
	m.G0 = g
	bN = Fn59017(m, n)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn53851(m, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto m
L:
	Fn54368(m, e, h, f+2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn56411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, c, W, X, az, aA, Y, aB, aC, aD, Z, L, aE, aF, aG, aa i
	var aH, aI, aJ, aK, N, aL, ab, f, ac, aM, aN, ad, aO, ae, af, aP i
	var aQ, aR, d, O, l, ag, ah, aS, aT, aU, ai, aj, aV, aW, aX, P i
	var aY, aZ, Q, a0, a1, ak, a2, al, r, am, an, ao, ap, a3, g, aq i
	var t, a4, n, w, x, y, z, A, a5, a6, a7, a8, ar, a9, as, s i
	var at, au, av, aw, C, ba, ax, o, D, E, F, G, K, bb, bc, bd i
	var be, bf, bg, R, bh, bi, bj, T, bk, bl, bm, V, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw i
	var bx, by, q, e, bz, bA, bB, bC, bD j
	_, _, _, _, _, _, _, _, _ = aB, aM, aP, aS, aV, a6, bc, br, bu
	ay = m.G0
	c = ay - 1312
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	az = *I(p.Add(a, v(u(W))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 48, 4)))
	Y = i(u(aA)>>1) & 15
	if Y != 0 {
		goto e
	}
	bx = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1296, 8))) = bx
f:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	aa = 2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF+aG<<(uint(aa)%32))), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ<<(uint(aa)%32))), 0, 4)))
	*I(p.Add(a, v(u(c))+1292)) = aK
	*I(p.Add(a, v(u(c))+1288)) = X
	*I(p.Add(a, v(u(c))+1272)) = 1992
	*I(p.Add(a, v(u(c))+1268)) = 518209
	*I(p.Add(a, v(u(c))+1284)) = aH
	*I(p.Add(a, v(u(c))+1280)) = X
	by = *J(p.Add(a, v(u(c))+1268))
	*J(p.Add(a, v(u(c))+96)) = by
	N = Fn54391(m, c+1276, 2048, c+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	ab = c + 136
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = q
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = f
	ac = c + 148
	*I(p.Add(a, u(ab))) = ac
	*J(p.Add(a, v(u(c))+128)) = q
	*I(p.Add(a, v(u(c))+668)) = f
	*J(p.Add(a, v(u(c))+660)) = q
	*I(p.Add(a, v(u(c))+132)) = ac
	aM = 140
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4)))))
	ad = 1
	aO = aN + ad
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4))), u(aO))
	ae = c + 680
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+688)), 0, 4))) = f
	af = c + 692
	*I(p.Add(a, u(ae))) = af
	*J(p.Add(a, v(u(c))+672)) = q
	*I(p.Add(a, v(u(c))+1212)) = f
	*J(p.Add(a, v(u(c))+1204)) = q
	*I(p.Add(a, v(u(c))+676)) = af
	aP = 684
	aQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(684), 4)))))
	aR = aQ + ad
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(684), 4))), u(aR))
	*I(p.Add(a, v(u(c))+1220)) = f
	*B(p.Add(a, v(u(c))+1218)) = b(f)
	*I(p.Add(a, v(u(c))+1232)) = f
	d = c + 128
	O = 1
	l = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	ag = c + 680
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(O)
	*I(p.Add(a, v(u(d))+1084)) = l
	*J(p.Add(a, v(u(d))+1076)) = e
	ah = c + 692
	*I(p.Add(a, v(u(d))+548)) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(c+688)), 0, 4))) = l
	*I(p.Add(a, u(ag))) = ah
	aS = 556
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aU = aT + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aU))
	*J(p.Add(a, u(d))) = e
	ai = c + 136
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = l
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = l
	aj = c + 148
	*I(p.Add(a, v(u(d))+4)) = aj
	*I(p.Add(a, u(ai))) = aj
	aV = 12
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aX = aW + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aX))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(l)
	*B(p.Add(a, v(u(d))+1090)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1308, 4))) = 1996
	*I(p.Add(a, v(u(c))+1304)) = 518209
	bz = *J(p.Add(a, v(u(c))+1304))
	*J(p.Add(a, v(u(c))+88)) = bz
	P = 0
	aY = Fn53750(m, c+1288, c+1296, 2, P, P, c+88, c+128, P)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1308)) = 1998
	*I(p.Add(a, v(u(c))+1304)) = 518209
	bA = *J(p.Add(a, v(u(c))+1304))
	*J(p.Add(a, v(u(c))+80)) = bA
	Q = 0
	a0 = Fn53750(m, c+1280, c+1296, 2, Q, Q, c+80, c+128, Q)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 184, 4)))
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 42, 1))))
	if a2 < 0 {
		goto g
	}
	al = 101
h:
	r = ak + al
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+-2)), 0, 2))))
	an = 8
	ao = am<<(uint(an)%32) | i(u(am)>>(uint(an)%32))
	ap = ao & 65535
	a3 = 0
	g = *I(p.Add(a, k[34]))
	aq = a3 - g
	t = r & aq
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 42, 1))))
	if -1 < a4 {
		n = ap
		goto c
	}
	if ao&65535 != 0 {
		goto i
	}
	n = 0
c:
	if u(n) < u(g) {
		goto j
	}
	w = *I(p.Add(a, v(u(t))+34))
	x = *I(p.Add(a, v(u(t))+4))
	y = 24
	z = 65280
	A = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = x<<(uint(y)%32) | x&z<<(uint(A)%32) | (i(u(x)>>(uint(A)%32))&z | i(u(x)>>(uint(y)%32)))
	*I(p.Add(a, v(u(c))+48)) = n
	*I(p.Add(a, v(u(c))+56)) = r
	*I(p.Add(a, v(u(c))+52)) = (g + -1) & r
	*I(p.Add(a, v(u(c))+60)) = w<<(uint(y)%32) | w&z<<(uint(A)%32) | (i(u(w)>>(uint(A)%32))&z | i(u(w)>>(uint(y)%32)))
	a5 = *I(p.Add(a, k[35]))
	a6 = Fn9386(m, a5, 1557723, c+48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1296, 4))) = i(512) << (uint(Y) % 32) & 130048
	aB = 0
	aC = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	Z = (aC | aD<<16) & 131071
	if Z != 0 {
		goto l
	}
	L = 147456
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1300, 2))) = h(L)
	aE = i(u(L) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1302, 1))) = b(aE)
	goto f
l:
	L = Z | 131072
	goto m
b:
	return 0
n:
	bu = Fn53157(m, c+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	Fn54065(m, N, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	m.G0 = c + 1312
	return i(u(bn) >> 31)
a:
	bq = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = Fn53157(m, c+128)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	Fn54065(m, N, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto b
g:
	al = 99
	goto h
i:
	n = (g + -1) & (r + ap)
	goto c
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 184, 4)))
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ar)), 42, 1))))
	if a9 < 0 {
		goto o
	}
	as = 101
p:
	s = ar + as
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+-2)), 0, 2))))
	au = 8
	av = at<<(uint(au)%32) | i(u(at)>>(uint(au)%32))
	aw = av & 65535
	C = s & aq
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 42, 1))))
	if ba <= -1 {
		goto q
	}
	o = aw
d:
	if u(o) < u(g) {
		goto r
	}
	D = *I(p.Add(a, v(u(C))+34))
	E = *I(p.Add(a, v(u(C))+4))
	F = 24
	G = 65280
	K = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = E<<(uint(F)%32) | E&G<<(uint(K)%32) | (i(u(E)>>(uint(K)%32))&G | i(u(E)>>(uint(F)%32)))
	*I(p.Add(a, v(u(c))+16)) = o
	*I(p.Add(a, v(u(c))+24)) = s
	*I(p.Add(a, v(u(c))+20)) = (g + -1) & s
	*I(p.Add(a, v(u(c))+28)) = D<<(uint(F)%32) | D&G<<(uint(K)%32) | (i(u(D)>>(uint(K)%32))&G | i(u(D)>>(uint(F)%32)))
	bb = *I(p.Add(a, k[35]))
	bc = Fn9386(m, bb, 1557723, c+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto k
o:
	as = 99
	goto p
q:
	ax = 0
	if av&65535 == ax {
		o = ax
		goto d
	}
	o = (g + -1) & (s + aw)
	goto d
r:
	*I(p.Add(a, v(u(c))+120)) = 2009
	*I(p.Add(a, v(u(c))+116)) = 518209
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, v(u(c))+124)) = bf
	bg = *I(p.Add(a, u(l0)))
	bB = *J(p.Add(a, v(u(c))+116))
	*J(p.Add(a, v(u(c))+8)) = bB
	if o != 0 {
		goto s
	}
	R = 0
t:
	bh = Fn59087(m, R, bg, 0, -1, c+8, c+124)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+112)) = 2011
	*I(p.Add(a, v(u(c))+108)) = 518209
	bj = *I(p.Add(a, u(l0)))
	bC = *J(p.Add(a, v(u(c))+108))
	*J(p.Add(a, u(c))) = bC
	if n != 0 {
		goto u
	}
	T = 0
v:
	bk = Fn59087(m, T, bj, 0, -1, c, c+124)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, u(l0)))
	V = 0
	bn = Fn57928(m, R, T, bh, bk, bm, V, V, c+1304, V)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn57561(m, c+128)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto n
s:
	R = C + o
	goto t
u:
	T = t + n
	goto v
}
func Fn56855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, aK, c, aL, aM, aN, aO, aP, t, l, w, R, S, aQ, aR, T i
	var aS, V, W, aT, aU, aV, d, D, n, X, Y, aW, aX, aY, Z, aa i
	var aZ, a0, a1, ab, ac, ad, ae, af, ag, ah, a2, a3, a4, r, ai, aj i
	var E, a5, a6, a7, a8, a9, ba, F, bb, ak, x, al, am, G, bc, bd i
	var be, an, ao, ap, aq, K, ar, bf, bg, bh, bi, s, y, as, at, au i
	var bj, bk, bl, bm, L, bn, av, z, aw, ax, N, bo, bp, bq, ay, br i
	var az, bs, aA, A, aB, aC, aD, bt, bu, bv, bw, bx, by, bz, e, O i
	var o, aE, aF, bA, bB, bC, aG, aH, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, bN, P, bO, bP, Q i
	var aI, q, f, bQ, aJ, g, bR j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aT, aW, aZ, a2, a6, bk, bt, bx, bA, bD, bG, bM, bO
	C = 0
	aK = m.G0
	c = aK - 1328
	m.G0 = c
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))))
	aM = i(*B(p.Add(a, v(u(l1))+16)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 18, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if aL|aM|aN|aO == C {
		Q = C
		goto c
	}
	aP = i(*B(p.Add(a, v(u(l1))+12)))
	if aP&32 != 0 {
		Q = C
		goto c
	}
	t = *I(p.Add(a, v(u(l1))+8))
	l = 0
	aI = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1320, 8))) = aI
	*J(p.Add(a, v(u(c))+1312)) = aI
	w = *I(p.Add(a, v(u(l1))+4))
	R = c + 184
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = l
	S = c + 196
	*I(p.Add(a, u(R))) = S
	*J(p.Add(a, v(u(c))+176)) = q
	*I(p.Add(a, v(u(c))+716)) = l
	*J(p.Add(a, v(u(c))+708)) = q
	*I(p.Add(a, v(u(c))+180)) = S
	aQ = 188
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4)))))
	T = 1
	aS = aR + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4))), u(aS))
	V = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = l
	W = c + 740
	*I(p.Add(a, u(V))) = W
	*J(p.Add(a, v(u(c))+720)) = q
	*I(p.Add(a, v(u(c))+1260)) = l
	*J(p.Add(a, v(u(c))+1252)) = q
	*I(p.Add(a, v(u(c))+724)) = W
	aT = 732
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4)))))
	aV = aU + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4))), u(aV))
	*I(p.Add(a, v(u(c))+1268)) = l
	*B(p.Add(a, v(u(c))+1266)) = b(l)
	*I(p.Add(a, v(u(c))+1280)) = l
	d = c + 176
	D = 1
	n = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	X = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(D)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = f
	Y = c + 740
	*I(p.Add(a, v(u(d))+548)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = n
	*I(p.Add(a, u(X))) = Y
	aW = 556
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aY = aX + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aY))
	*J(p.Add(a, u(d))) = f
	Z = c + 184
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = n
	aa = c + 196
	*I(p.Add(a, v(u(d))+4)) = aa
	*I(p.Add(a, u(Z))) = aa
	aZ = 12
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	a1 = a0 + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(a1))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, v(u(c))+168)) = -4294967296
	ab = 0
	*I(p.Add(a, v(u(c))+156)) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(c))+164)) = ac
	ad = c + 176
	*I(p.Add(a, v(u(c))+160)) = ad
	*I(p.Add(a, v(u(c))+152)) = ac
	*I(p.Add(a, v(u(c))+144)) = ab
	*I(p.Add(a, v(u(c))+148)) = ad
	ae = 24
	af = 65280
	ag = 8
	ah = w<<(uint(ae)%32) | w&af<<(uint(ag)%32) | (i(u(w)>>(uint(ag)%32))&af | i(u(w)>>(uint(ae)%32)))
	a2 = Fn56690(m, c+144, ah)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(c))+144))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 184, 4)))
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 2))))
	aj = 8
	E = (ai<<(uint(aj)%32) | i(u(ai)>>(uint(aj)%32))) & 65535
	if E == 11 {
		goto j
	}
	if E == 25 {
		goto k
	}
	if E != 19 {
		goto l
	}
j:
	Fn57561(m, c+176)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.MemoryCopy(m, c+24, l0, i(48))
	a6 = Fn56648(m, c+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(c))+96))
	P = a8
d:
	bO = Fn53157(m, c+176)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto e
	}
	Q = P
c:
	m.G0 = c + 1328
	return Q
b:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	P = l3 - K
	goto d
a:
	bL = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = Fn53157(m, c+176)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
e:
	return 0
k:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 1))))
	F = 8
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 97, 1))))
	ak = ba<<(uint(F)%32) | bb
	x = *I(p.Add(a, v(u(r))+92))
	al = 24
	am = 65280
	G = x<<(uint(al)%32) | x&am<<(uint(F)%32) | (i(u(x)>>(uint(F)%32))&am | i(u(x)>>(uint(al)%32)))
	if G == -1 {
		goto f
	}
	if 37 < u(ak) {
		goto f
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
l:
	Fn57561(m, c+176)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = 0
	goto d
f:
	bd = *I(p.Add(a, k[34]))
	if 37 < u((bd+-1)&(r+92)) {
		goto n
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
n:
	an = 24
	ao = 65280
	ap = 8
	aq = t<<(uint(an)%32) | t&ao<<(uint(ap)%32) | (i(u(t)>>(uint(ap)%32))&ao | i(u(t)>>(uint(an)%32)))
	*J(p.Add(a, v(u(c))+1312)) = base.I64_extend_i32_u(ak)<<32 | base.I64_extend_i32_u(G)
	*I(p.Add(a, v(u(c))+20)) = l4
	*I(p.Add(a, v(u(c))+16)) = l3
	K = l3
	ar = G
o:
	if K == 0 {
		goto g
	}
	if ar == -1 {
		goto g
	}
	bf = *I(p.Add(a, v(u(c))+148))
	bg = Fn56794(m, c+144, c+1312, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+156)) = bg
	Fn56795(m, c+24, c+156)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bQ = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+1312)) = bQ
	s = *I(p.Add(a, v(u(c))+156))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 62, 4)))
	as = 24
	at = 65280
	au = 8
	if u(aq) < u(y<<(uint(as)%32)|y&at<<(uint(au)%32)|(i(u(y)>>(uint(au)%32))&at|i(u(y)>>(uint(as)%32)))) {
		goto p
	}
	bj = *I(p.Add(a, v(u(l0))+36))
	bk = Fn56856(m, bj, c+156, 0, c+16, c+20, c+176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
h:
	*I(p.Add(a, v(u(c))+156)) = 0
	Fn57561(m, c+176)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	e = c + 176
	O = 1
	o = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = g
	aE = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(O)
	*I(p.Add(a, v(u(e))+1084)) = o
	*J(p.Add(a, v(u(e))+1076)) = g
	aF = c + 740
	*I(p.Add(a, v(u(e))+548)) = aF
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = o
	*I(p.Add(a, u(aE))) = aF
	bA = 556
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	bC = bB + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(bC))
	*J(p.Add(a, u(e))) = g
	aG = c + 184
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = g
	*I(p.Add(a, v(u(e))+540)) = o
	*J(p.Add(a, v(u(e))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = o
	aH = c + 196
	*I(p.Add(a, v(u(e))+4)) = aH
	*I(p.Add(a, u(aG))) = aH
	bD = 12
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	bF = bE + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(bF))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = g
	*H(p.Add(a, v(u(e))+1088)) = h(o)
	*B(p.Add(a, v(u(e))+1090)) = b(o)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	bG = Fn56690(m, c+144, ah)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, v(u(c))+1312))
	bJ = *I(p.Add(a, v(u(c))+16))
	K = bJ
	ar = bI
	goto o
g:
	Fn57561(m, c+176)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto m
p:
	bm = i(*B(p.Add(a, v(u(s))+20)))
	L = 8
	bn = i(*B(p.Add(a, v(u(s))+21)))
	av = bm<<(uint(L)%32) | bn
	z = *I(p.Add(a, v(u(s))+16))
	aw = 24
	ax = 65280
	N = z<<(uint(aw)%32) | z&ax<<(uint(L)%32) | (i(u(z)>>(uint(L)%32))&ax | i(u(z)>>(uint(aw)%32)))
	if N == -1 {
		goto i
	}
	if 37 < u(av) {
		goto i
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
i:
	bp = *I(p.Add(a, k[34]))
	if 37 < u((bp+-1)&(s+16)) {
		goto q
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
q:
	*J(p.Add(a, v(u(c))+1320)) = base.I64_extend_i32_u(av)<<32 | base.I64_extend_i32_u(N)
	ay = N
r:
	if ay == -1 {
		goto s
	}
	br = *I(p.Add(a, v(u(c))+148))
	az = Fn56794(m, c+144, c+1320, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(c))+32)) = aA
	*I(p.Add(a, v(u(c))+24)) = az
	A = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 62, 4)))
	*I(p.Add(a, v(u(c))+28)) = c + 176
	aB = 24
	aC = 65280
	aD = 8
	if u(aq) < u(A<<(uint(aB)%32)|A&aC<<(uint(aD)%32)|(i(u(A)>>(uint(aD)%32))&aC|i(u(A)>>(uint(aB)%32)))) {
		goto t
	}
	bt = Fn56856(m, aA, c+24, 0, c+16, c+20, c+176)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto h
s:
	bw = *I(p.Add(a, v(u(l0))+36))
	bx = Fn56856(m, bw, c+156, 0, c+16, c+20, c+176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto h
t:
	Fn56795(m, c+8, c+24)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aJ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+1320)) = aJ
	ay = base.I32_wrap_i64(aJ)
	goto r
}
func Fn58058(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, d, aI, g, aJ, aK, c, S, z, T, V, l, D, aL, W, aM i
	var X, aN, Y, aO, E, F, aP, Z, aQ, aR, aS, aa, aT, ab, n, aU i
	var aV, aW, aX, aY, aZ, a0, o, a1, a2, a3, ac, ad, a4, a5, ae, a6 i
	var G, q, a7, A, a8, a9, ba, af, bb, bc, bd, ag, ah, be, K, e i
	var bf, t, bg, bh, bi, bj, bk, bl, bm, bn, C, bo, bp, bq, ai, br i
	var bs, bt, aj, L, bu, bv, ak, N, O, bw, al, bx, P, w, am, by i
	var bz, Q, bA, an, bB, ao, ap, bC, aq, bD, ar, as, at, bE, bF, au i
	var av, r, aw, bG, ax, bH, bI, bJ, ay, az, aA, aB, x, R, aC, bK i
	var bL, aD, bM, bN, aE, aF, y i
	var s, bO, bP, bQ, bR, bS, bT, bU, bV, bW, f, bX, aG, bY, bZ, b0 j
	var b1, b2 j
	_ = aZ
	aH = m.G0
	d = aH - 48
	m.G0 = d
	aI = *I(p.Add(a, base.MemoryEA32(m, u(l0), 44, 48)))
	g = *I(p.Add(a, base.MemoryEA32(m, u(aI), 48, 52)))
	Fn58913(m, g, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA32(m, u(l0), 60, 64)))
	c = *I(p.Add(a, v(u(l0))+56))
	S = *I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8)))
	if aK != S {
		goto k
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 56, 60))) = 1
k:
	z = *I(p.Add(a, base.MemoryEA32(m, u(c), 48, 52)))
	T = *I(p.Add(a, base.MemoryEA32(m, u(c), 96, 100)))
	V = 0
	*I(p.Add(a, base.MemoryEA32(m, u(T), 0, 4))) = V
	*H(p.Add(a, base.MemoryEA32(m, u(T+4), 0, 2))) = h(V)
	l = *I(p.Add(a, v(u(c))+96))
	s = *J(p.Add(a, base.MemoryEA32(m, u(g), 48, 56)))
	*B(p.Add(a, base.MemoryEA32(m, u(l), 5, 6))) = b(s)
	bO = j(v(s) >> 8)
	*B(p.Add(a, v(u(l))+4)) = b(bO)
	bP = j(v(s) >> 16)
	*B(p.Add(a, v(u(l))+3)) = b(bP)
	bQ = j(v(s) >> 24)
	*B(p.Add(a, v(u(l))+2)) = b(bQ)
	bR = j(v(s) >> 32)
	*B(p.Add(a, v(u(l))+1)) = b(bR)
	bS = j(v(s) >> 40)
	*B(p.Add(a, u(l))) = b(bS)
	D = *I(p.Add(a, v(u(c))+56))
	if D != 1 {
		goto l
	}
	*I(p.Add(a, v(u(c))+56)) = 2
	bT = *J(p.Add(a, v(u(g))+48))
	bU = *J(p.Add(a, v(u(c))+88))
	if bT == bU {
		goto m
	}
	aL = *I(p.Add(a, v(u(c))+44))
	W = Fn56988(m, 0, aL, 1, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if W != 10 {
		aF = W
		goto n
	}
	bV = *J(p.Add(a, v(u(g))+48))
	*J(p.Add(a, v(u(c))+88)) = bV
m:
	X = *I(p.Add(a, v(u(c))+36))
	if X == 0 {
		goto o
	}
	aN = *I(p.Add(a, v(u(c))+56))
	E = aN
	F = X
e:
	if E != 2 {
		goto p
	}
	aP = *I(p.Add(a, v(u(c))+44))
	Z = *I(p.Add(a, base.MemoryEA32(m, u(aP), 100, 104)))
	aQ = i(*B(p.Add(a, base.MemoryEA32(m, u(Z), 32, 33))))
	if aQ&128 != 0 {
		ac = Z
		ad = F
		goto q
	}
	*I(p.Add(a, base.MemoryEA32(m, u(d), 24, 28))) = 39
	*I(p.Add(a, v(u(d))+20)) = 500674
	bW = *J(p.Add(a, v(u(d))+20))
	*J(p.Add(a, v(u(d))+8)) = bW
	aR = *I(p.Add(a, base.MemoryEA32(m, 0, 18406900, 18406904)))
	Fn52839(m, aR, d+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = *I(p.Add(a, k[36]))
	f = *J(p.Add(a, base.MemoryEA32(m, u(aa), 32, 40)))
	if f&255 != 0 {
		n = aa
		aG = f
		goto r
	}
	Fn54888(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ab = *I(p.Add(a, k[36]))
	bX = *J(p.Add(a, base.MemoryEA32(m, u(ab), 32, 40)))
	n = ab
	aG = bX
r:
	*J(p.Add(a, base.MemoryEA32(m, u(n), 32, 40))) = aG + 1
	aU = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(aU))
	aV = base.AtomicLoad32_8u(m, n, i(28))
	if aV != 1 {
		goto s
	}
	aW = 0
	base.AtomicStore32_8(m, n, i(28), aW)
	aX = *I(p.Add(a, v(u(n))+4))
	Fn57688(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	a0 = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[31])) = a0 + 1
s:
	o = *I(p.Add(a, v(u(c))+80))
	*B(p.Add(a, base.MemoryEA32(m, u(o), 5, 6))) = b(f)
	bY = j(v(f) >> 8)
	*B(p.Add(a, v(u(o))+4)) = b(bY)
	bZ = j(v(f) >> 16)
	*B(p.Add(a, v(u(o))+3)) = b(bZ)
	b0 = j(v(f) >> 24)
	*B(p.Add(a, v(u(o))+2)) = b(b0)
	b1 = j(v(f) >> 32)
	*B(p.Add(a, v(u(o))+1)) = b(b1)
	b2 = j(v(f) >> 40)
	*B(p.Add(a, u(o))) = b(b2)
	a1 = *I(p.Add(a, v(u(c))+36))
	a2 = *I(p.Add(a, v(u(c))+44))
	a3 = *I(p.Add(a, base.MemoryEA32(m, u(a2), 100, 104)))
	ac = a3
	ad = a1
q:
	*I(p.Add(a, v(u(c))+60)) = ac
	a4 = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(c))+64)) = a4
	switch ad {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
b:
	*I(p.Add(a, v(u(c))+56)) = 3
p:
	L = *I(p.Add(a, v(u(c))+60))
	if L == 0 {
		goto f
	}
	bu = *I(p.Add(a, base.MemoryEA32(m, u(L), 32, 36)))
	bv = *I(p.Add(a, v(u(c))+64))
	ak = bu
	N = L
	O = bv
v:
	if ak&65472 == 2048 {
		ay = N
		az = O
		goto g
	}
	bw = *I(p.Add(a, v(u(c))+40))
	al = Fn58057(m, N, O, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if al != 10 {
		r = al
		goto d
	}
	P = *I(p.Add(a, v(u(c))+64))
	w = *I(p.Add(a, v(u(c))+60))
	am = *I(p.Add(a, base.MemoryEA32(m, u(w), 32, 36)))
	if am&64 == 0 {
		goto w
	}
	by = Fn58052(m, w, P, l0, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	r = by
d:
	if r == 10 {
		goto x
	}
	aw = 19
	if r != aw {
		goto y
	}
	bG = *I(p.Add(a, v(u(l0))+44))
	ax = *I(p.Add(a, base.MemoryEA32(m, u(bG), 48, 52)))
	*I(p.Add(a, base.MemoryEA32(m, u(ax), 296, 300))) = 19
	bH = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, base.MemoryEA32(m, u(ax), 300, 304))) = bH
	aF = aw
n:
	*I(p.Add(a, base.MemoryEA32(m, u(g), 296, 300))) = aF
	y = 0
c:
	m.G0 = d + 48
	return y
a:
	return 0
l:
	Y = *I(p.Add(a, v(u(c))+36))
	if Y != 0 {
		E = D
		F = Y
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA32(m, u(z), 36, 40)))
	if aO == 2 {
		E = D
		F = 0
		goto e
	}
	*I(p.Add(a, v(u(l0))+56)) = S
	y = l0
	goto c
o:
	*I(p.Add(a, v(u(l0))+56)) = z
	*I(p.Add(a, base.MemoryEA32(m, u(z), 36, 40))) = 1
	y = l0
	goto c
u:
	ah = *I(p.Add(a, v(u(c))+52))
	if ah == 0 {
		goto b
	}
	be = *I(p.Add(a, v(u(c))+40))
	K = 0
	e = ah
z:
	bf = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	if bf != 14 {
		goto A
	}
	t = *I(p.Add(a, base.MemoryEA32(m, u(e), 36, 40)))
	if t == 0 {
		goto h
	}
	bg = *I(p.Add(a, base.MemoryEA32(m, u(t), 12, 16)))
	*I(p.Add(a, v(u(e))+12)) = bg
	bh = *I(p.Add(a, base.MemoryEA32(m, u(t), 20, 24)))
	*I(p.Add(a, v(u(e))+20)) = bh
	bi = i(*B(p.Add(a, v(u(t))+16)))
	*B(p.Add(a, v(u(e))+16)) = b(bi)
	bj = i(*B(p.Add(a, v(u(e))+17)))
	bk = i(*B(p.Add(a, v(u(t))+17)))
	bl = bj&252 | bk&3
	*B(p.Add(a, v(u(e))+17)) = b(bl)
h:
	bn = *I(p.Add(a, base.MemoryEA32(m, u(be), 8, 12)))
	C = bn + K
	bo = *I(p.Add(a, base.MemoryEA32(m, u(e), 12, 16)))
	*I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4))) = bo
	bp = *I(p.Add(a, base.MemoryEA32(m, u(e), 20, 24)))
	*I(p.Add(a, base.MemoryEA32(m, u(C+8), 0, 4))) = bp
	bq = i(*B(p.Add(a, v(u(e))+16)))
	*B(p.Add(a, base.MemoryEA32(m, u(C+4), 0, 1))) = b(bq)
	ai = C + 5
	br = i(*B(p.Add(a, base.MemoryEA32(m, u(ai), 0, 1))))
	bs = i(*B(p.Add(a, v(u(e))+17)))
	bt = br&252 | bs&3
	*B(p.Add(a, u(ai))) = b(bt)
	aj = *I(p.Add(a, v(u(e))+8))
	if aj != 0 {
		K = K + 20
		e = aj
		goto z
	}
	goto b
t:
	a5 = *I(p.Add(a, v(u(c))+48))
	ae = *I(p.Add(a, base.MemoryEA32(m, u(a5), 40, 44)))
	if ae == 0 {
		goto b
	}
	a6 = *I(p.Add(a, v(u(c))+40))
	G = 0
	q = ae
B:
	a7 = *I(p.Add(a, base.MemoryEA32(m, u(a6), 8, 12)))
	A = a7 + G
	a8 = *I(p.Add(a, base.MemoryEA32(m, u(q), 12, 16)))
	*I(p.Add(a, base.MemoryEA32(m, u(A), 0, 4))) = a8
	a9 = *I(p.Add(a, base.MemoryEA32(m, u(q), 20, 24)))
	*I(p.Add(a, base.MemoryEA32(m, u(A+8), 0, 4))) = a9
	ba = i(*B(p.Add(a, v(u(q))+16)))
	*B(p.Add(a, base.MemoryEA32(m, u(A+4), 0, 1))) = b(ba)
	af = A + 5
	bb = i(*B(p.Add(a, base.MemoryEA32(m, u(af), 0, 1))))
	bc = i(*B(p.Add(a, v(u(q))+17)))
	bd = bb&252 | bc&3
	*B(p.Add(a, u(af))) = b(bd)
	ag = *I(p.Add(a, v(u(q))+8))
	if ag != 0 {
		G = G + 20
		q = ag
		goto B
	}
	goto b
A:
	Fn57876(m, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto h
y:
	*I(p.Add(a, base.MemoryEA32(m, u(g), 296, 300))) = r
	y = 0
	goto c
f:
	*I(p.Add(a, v(u(c))+56)) = 2
	*I(p.Add(a, base.MemoryEA32(m, u(g), 296, 300))) = 10
	bK = *I(p.Add(a, v(u(l0))+44))
	bL = *I(p.Add(a, base.MemoryEA32(m, u(bK), 48, 52)))
	aD = 0
	*I(p.Add(a, base.MemoryEA32(m, u(bL), 300, 304))) = aD
	bM = *I(p.Add(a, v(u(c))+36))
	if bM == aD {
		aE = z
		goto C
	}
	bN = *I(p.Add(a, v(u(c))+4))
	aE = bN
C:
	*I(p.Add(a, v(u(l0))+56)) = aE
	y = l0
	goto c
g:
	aA = ay
	aB = az
D:
	x = *I(p.Add(a, base.MemoryEA32(m, u(aA), 348, 352)))
	*I(p.Add(a, v(u(c))+60)) = x
	R = *I(p.Add(a, base.MemoryEA32(m, u(aB), 24, 28)))
	*I(p.Add(a, v(u(c))+64)) = R
	if x == 0 {
		goto f
	}
	aC = *I(p.Add(a, base.MemoryEA32(m, u(x), 32, 36)))
	if aC&1024 == 0 {
		ak = aC
		N = x
		O = R
		goto v
	}
	aA = x
	aB = R
	goto D
w:
	if am&32768 == 0 {
		goto E
	}
	Q = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 44, 48))) = Q
	*J(p.Add(a, v(u(d))+36)) = 0
	*I(p.Add(a, v(u(d))+32)) = P
	*B(p.Add(a, v(u(d))+28)) = b(Q)
	*I(p.Add(a, v(u(d))+24)) = w
	*I(p.Add(a, v(u(d))+20)) = 11194492
	bA = *I(p.Add(a, base.MemoryEA32(m, u(c), 104, 108)))
	an = Fn58059(m, d+20, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if an == 0 {
		goto i
	}
	ao = an
F:
	ap = Fn58056(m, w, ao, l0, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ap != 10 {
		goto G
	}
	aq = Fn58060(m, d+20)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aq == 0 {
		goto i
	}
	ao = aq
	goto F
j:
	*I(p.Add(a, v(u(c))+104)) = au
	r = av
	goto d
i:
	au = Q
	av = 10
	goto j
E:
	bE = Fn58056(m, w, P, l0, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	r = bE
	goto d
G:
	ar = *I(p.Add(a, v(u(d))+36))
	as = ar + -1
	if u(ar) < u(as) {
		goto H
	}
	at = as
I:
	au = at
	av = ap
	goto j
H:
	at = 0
	goto I
x:
	bI = *I(p.Add(a, v(u(c))+64))
	bJ = *I(p.Add(a, v(u(c))+60))
	ay = bJ
	az = bI
	goto g
}
func Fn58468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, c, G, H, K, L, l, N, O, P, n, Q, R, T, V i
	var W, X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, o, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, q, g, at, r, au, av, aw i
	var s, ax, ay, az, t, aA, aB, aC, aD, aE, aF, w, x, h, aG, y i
	var aH, aI, aJ, aK, aL, aM, aN, z, d, aO, aP, aQ, aR, A, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, C, a3, a4, a5, a6, a7, a8 i
	var a9, ba, D, bb, bc, bd, be, bf, bg, bh, bi, bj, f i
	var bk, bl, bm, bn, bo, bp j
	_, _, _, _, _, _, _, _ = ad, ap, aU, aX, a1, a2, bg, bi
	E = 0
	F = m.G0
	c = F - 736
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870628, 4)))
	if G == E {
		goto j
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if H != 1 {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 264, 4)))
	Fn52877(m, K, 1, 1836, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 48
c:
	m.G0 = c + 736
	return f
l:
	a8 = i(*S(p.Add(a, v(u(c))+79)))
	if -1 < a8 {
		goto m
	}
	a9 = *I(p.Add(a, v(u(c))+68))
	ba = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
m:
	D = *I(p.Add(a, k[37]))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = D
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(D+-12)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+bb)), 0, 4))) = bc
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 9686584
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if -1 < bd {
		goto n
	}
	be = *I(p.Add(a, v(u(e))+36))
	bf = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, be, bf&2147483647)
	a = m.M
n:
	*I(p.Add(a, v(u(e))+4)) = 9686480
	bg = Fn8423(m, e+8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn8075(m, e+56)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	f = 48
	goto c
o:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 915250, 516241, 1117)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 418209, 500725, 636)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1083177, 516241, 1044)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if l&256 == 0 {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 264, 4)))
	Fn52877(m, N, 1, 3007, 0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		f = 48
		goto c
	}
a:
	return 0
r:
	P = *I(p.Add(a, v(u(l0))+36))
	if P != 0 {
		goto s
	}
	n = *I(p.Add(a, v(u(l0))+20))
	Q = Fn9478(m, n)
	a = m.M
	R = Fn52823(m, c+80, 655, n, Q, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 264, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 80
	Fn52877(m, W, 1, 1809, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = 48
	goto c
s:
	if l&128 == 0 {
		goto t
	}
	e = Fn15420(m, c+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9639(m, e, 1524101, 33)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = Fn54262(m, Z, l0+20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = Fn9639(m, ab, 1303309, 25)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 264, 4)))
	Fn15195(m, c+68, e+4, c+735)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))))
	if ai < 0 {
		goto u
	}
	o = c + 68
v:
	*I(p.Add(a, v(u(c))+48)) = o
	Fn52877(m, af, 1, 1235, c+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto w
	}
	goto l
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 308
	*I(p.Add(a, v(u(c))+80)) = 505635
	bm = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+40)) = bm
	ar = *I(p.Add(a, k[36]))
	Fn52839(m, ar, c+40)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if q == 0 {
		goto e
	}
	g = q
x:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 33, 1))))
	if at&8 != 0 {
		goto y
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 348, 4)))
	if r == 0 {
		goto e
	}
	g = r
	goto x
b:
	ao = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn15421(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
u:
	o = ah
	goto v
w:
	ak = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))))
	if -1 < al {
		goto z
	}
	am = *I(p.Add(a, v(u(c))+68))
	an = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, am, an&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto b
f:
	az = 0
	t = *I(p.Add(a, k[38]))
	if t == az {
		goto g
	}
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4)))))
	if aA&-2 != 2 {
		goto g
	}
	Fn59064(m, 18514548, 4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	aC = Fn58715(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 4 {
		goto A
	}
	Fn58716(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
A:
	*I(p.Add(a, v(u(c))+64)) = 1100
	*I(p.Add(a, v(u(c))+60)) = 516241
	bn = *J(p.Add(a, v(u(c))+60))
	*J(p.Add(a, v(u(c))+24)) = bn
	Fn58108(m, l2, c+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l0 == 0 {
		goto q
	}
	w = *I(p.Add(a, v(u(l0))+100))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 348, 4)))
	if x == 0 {
		goto B
	}
	h = x
C:
	*I(p.Add(a, v(u(c))+84)) = 644
	*I(p.Add(a, v(u(c))+80)) = 500725
	bo = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+16)) = bo
	Fn58611(m, h+472, 0, c+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 348, 4)))
	if y != 0 {
		h = y
		goto C
	}
B:
	*I(p.Add(a, v(u(c))+84)) = 646
	*I(p.Add(a, v(u(c))+80)) = 500725
	bp = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+8)) = bp
	Fn58611(m, w+472, 0, c+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn58715(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 4 {
		goto D
	}
	Fn58717(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
D:
	switch l1 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4))) = l1
	z = *I(p.Add(a, v(u(l0))+100))
	if z == 0 {
		goto G
	}
	d = z
H:
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(472), 4)))))
	if aO != 0 {
		goto I
	}
	aP = 0
	base.AtomicStore32_8(m, d, i(477), aP)
I:
	aQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(472), 4)))))
	if aQ == 0 {
		goto J
	}
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(472), 4)))))
	if aR != -268435456 {
		goto K
	}
J:
	A = 536870912
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(472), 4))), base.Ui32(A)))
	if aS+A <= 0 {
		goto o
	}
	aT = base.AtomicLoad32_8u(m, d, i(476))
	if aT != 1 {
		goto d
	}
	aU = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(476), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 496, 4)))
	Fn57688(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = aY + 1
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 4)))
	if C != 0 {
		d = C
		goto H
	}
G:
	Fn58109(m, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = 10
	goto c
i:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 264, 4)))
	*I(p.Add(a, v(u(c))+32)) = s
	Fn52877(m, ax, 1, 1235, c+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
e:
	Fn53884(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = i(*B(p.Add(a, v(u(l0))+49)))
	if aw&2 == 0 {
		goto f
	}
	s = 1333228
	goto i
y:
	Fn53884(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = 1333139
	goto i
E:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	if aN != 2 {
		goto p
	}
	goto h
F:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	if aL == 1 {
		goto h
	}
	Fn58989(m, 772409, 516241, 1113)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(472), 4)))))
	if aZ == -536870912 {
		goto L
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(472), 4)))))
	if a0 != -805306368 {
		goto M
	}
L:
	a1 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(472), 4))), base.Ui32(i(536870912))))
	goto d
M:
	a2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(472), 4))), base.Ui32(i(1))))
	goto d
}
func Fn58793(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var E, ba, c, aq, ar, bb, bc, as, bd, at, au, be, bf, bg, r, bh i
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, O, F, bs, bt, av, g i
	var bu, bv, bw, aw, bx, by, bz, bA, bB, bC, bD, bE, ax, bF, bG, bH i
	var bI, bJ, Z, bK, aa, ag, ah, ay, az, bL, aA, bM, aB, f, ai, P i
	var aC, aD, bN, bO, bP, aE, aF, bQ, bR, bS, bT, bU, aj, bV, bW, aG i
	var ak, Q, bX, bY, Y, bZ, b0, b1, al, b2, ab, aH, aI, aJ, b3, aK i
	var d, l, b4, b5, b6, b7, b8, b9, ac, aL, aM, aN, ca, cb, cc, cd i
	var ce, cf, s, aO, t, G, n, w, R, cg, ch, ci, cj, ck, cl, ad i
	var aP, aQ, aR, cm, cn, co, cp, cq, cr, x, cs, aS, e, o, ct, cu i
	var cv, cw, cx, cy, ae, aT, aU, aV, cz, cA, cB, cC, cD, cE, y, aW i
	var z, K, q, A, T, cF, cG, cH, cI, cJ, cK, af, aX, aY, aZ, cL i
	var cM, cN, cO, cP, cQ, C, cR, am, a0, a1, a2, cS, cT, cU, cV, cW i
	var cX, cY, cZ, a3, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db i
	var dc, dd, an, de, df i
	var V, dg, dh, di, dj, dk, dl, dm, dn, a4, ao, a5, D, do, W, dp j
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, a6 j
	var L, a7, X, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR j
	var dS, dT, dU, a8, N, ap, a9, dV, dW j
	_, _, _, _, _, _, _, _, _, _, _, _ = bb, be, bq, bB, bH, bN, bQ, cS, cU, c8, dc, de
	E = 0
	V = 0
	ba = m.G0
	c = ba - 1216
	m.G0 = c
	aq = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = E
	ar = c + 84
	*I(p.Add(a, u(aq))) = ar
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4))) = E
	*J(p.Add(a, v(u(c))+596)) = V
	*I(p.Add(a, v(u(c))+68)) = ar
	bb = 76
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4)))))
	as = 1
	bd = bc + as
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(bd))
	at = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = E
	au = c + 628
	*I(p.Add(a, u(at))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = E
	*J(p.Add(a, v(u(c))+1140)) = V
	*I(p.Add(a, v(u(c))+612)) = au
	be = 620
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4)))))
	bg = bf + as
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4))), u(bg))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = E
	*B(p.Add(a, v(u(c))+1154)) = b(E)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 4))) = E
	*I(p.Add(a, v(u(c))+60)) = 940
	*I(p.Add(a, v(u(c))+56)) = 512156
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dg = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+48)) = dg
	Fn52839(m, l0+328, c+48)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4)))
	if bi == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1212, 4))) = 224
	*I(p.Add(a, v(u(c))+1208)) = 338445
	dh = *J(p.Add(a, v(u(c))+1208))
	*J(p.Add(a, v(u(c))+40)) = dh
	Fn52839(m, r+4, c+40)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn58794(m, l0, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), u(bl))
	bm = base.AtomicLoad32_8u(m, r, i(32))
	if bm != 1 {
		goto j
	}
	bn = 0
	base.AtomicStore32_8(m, r, i(32), bn)
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn57688(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 0
	br = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = br + 1
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, v(u(l1))+4))
	if F == 0 {
		goto k
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 208, 4)))
	if bs != 0 {
		goto k
	}
	if O == 0 {
		g = F
		goto h
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 208, 4)))
	if bt != 0 {
		g = F
		goto h
	}
	di = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 224, 8)))
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 224, 8)))
	if v(dj) < v(di) {
		goto q
	}
	av = F
r:
	g = av
h:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 208, 4)))
	if bu != 0 {
		goto l
	}
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 224, 8)))
	if v(l2) <= v(dk) {
		goto s
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1212, 4))) = 224
	*I(p.Add(a, v(u(c))+1208)) = 338445
	dl = *J(p.Add(a, v(u(c))+1208))
	*J(p.Add(a, v(u(c))+8)) = dl
	Fn52839(m, r+4, c+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn58794(m, l0, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), u(aw))
	bx = base.AtomicLoad32_8u(m, r, i(32))
	if bx != 1 {
		goto t
	}
	by = 0
	base.AtomicStore32_8(m, r, i(32), by)
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn57688(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 0
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = bC + 1
t:
	bD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(328), 4))), u(bD))
	bE = base.AtomicLoad32_8u(m, l0, i(356))
	if bE != 1 {
		an = aw
		goto m
	}
	ax = 0
	base.AtomicStore32_8(m, l0, i(356), ax)
	bF = *I(p.Add(a, v(u(l0))+332))
	Fn57688(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = bI + 1
	an = ax
m:
	de = Fn53157(m, c+64)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto n
	}
	m.G0 = c + 1216
	return an
a:
	db = i(m.ExcTag)
	dW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dc = Fn53157(m, c+64)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto n
	}
	{
		m.ExcTag = u(db)
		m.ExcVals[0] = v(dW)
		m.ExcPending = 1
	}
n:
	return 0
s:
	dm = j(*U(p.Add(a, v(u(g))+216)))
	dn = j(*U(p.Add(a, v(u(g))+212)))
	bJ = *I(p.Add(a, v(u(g))+176))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 36, 4)))
	if u(Z+50800016) < 50800000 {
		goto u
	}
	a4 = 0
	bK = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if aa == bK {
		ao = a4
		goto o
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ah = *I(p.Add(a, u(aa)))
	if ag != ah {
		goto v
	}
	aA = 0
w:
	if aA != 0 {
		aB = Z
		goto p
	}
	ao = a4
o:
	if g == F {
		goto x
	}
	a5 = 0
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a5 | ao | dn<<16 | dm
	f = c + 64
	ai = 1
	P = 0
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = D
	aC = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(ai)
	*I(p.Add(a, v(u(f))+1084)) = P
	*J(p.Add(a, v(u(f))+1076)) = D
	aD = c + 628
	*I(p.Add(a, v(u(f))+548)) = aD
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = P
	*I(p.Add(a, u(aC))) = aD
	bN = 556
	bO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	bP = bO + ai
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(bP))
	*J(p.Add(a, u(f))) = D
	aE = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = D
	*I(p.Add(a, v(u(f))+540)) = P
	*J(p.Add(a, v(u(f))+532)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = P
	aF = c + 84
	*I(p.Add(a, v(u(f))+4)) = aF
	*I(p.Add(a, u(aE))) = aF
	bQ = 12
	bR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	bS = bR + ai
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(bS))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = D
	*H(p.Add(a, v(u(f))+1088)) = h(P)
	*B(p.Add(a, v(u(f))+1090)) = b(P)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	bT = *I(p.Add(a, v(u(g))+212))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1204, 4))) = bT
	bU = *I(p.Add(a, v(u(g))+180))
	*I(p.Add(a, v(u(c))+1200)) = bU
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1212, 4))) = 142
	*I(p.Add(a, v(u(c))+1208)) = 501171
	do = *J(p.Add(a, v(u(c))+1208))
	*J(p.Add(a, v(u(c))+32)) = do
	aj = 0
	bV = Fn53750(m, c+1200, g+184, 1, aj, aj, c+32, c+64, aj)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 184, 4)))
	ak = *I(p.Add(a, v(u(g))+216))
	Q = aG + ak
	bX = *I(p.Add(a, v(u(g))+192))
	bY = *I(p.Add(a, v(u(g))+196))
	Y = Fn58951(m, Q, bX, bY, 1, c+64)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if Y != 0 {
		goto z
	}
	*I(p.Add(a, v(u(g))+208)) = 1
A:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 2, 1))))
	if cs&64 != 0 {
		goto B
	}
	aS = 3
C:
	e = Q + aS
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if o == 255 {
		goto D
	}
	if -1 < base.I32_extend8_s(o) {
		y = o
		goto b
	}
	if 191 < u(o) {
		goto E
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	y = o<<8&16128 | ct
b:
	ap = base.I64_extend_i32_u(y)
F:
	cR = *I(p.Add(a, base.MemoryEA(m, 0, 18516588, 4)))
	if l0 != cR {
		goto i
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, 0, 18516592, 8)))
	if v(a9) < 1001 {
		goto i
	}
	dV = base.I64_div_u_s(ap*100, a9)
	am = 100 - base.I32_wrap_i64(dV)
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 18516600, 4)))
	if am == a0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+16)) = am
	a1 = *I(p.Add(a, k[35]))
	if a0 != 0 {
		goto G
	}
	a2 = 49894
H:
	cS = Fn9386(m, a1, a2, c+16)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn9376(m, a1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*I(p.Add(a, k[39])) = am
i:
	*J(p.Add(a, v(u(l0))+360)) = ap
	cW = *I(p.Add(a, v(u(g))+176))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 36, 4)))
	*I(p.Add(a, v(u(l0))+368)) = cX
	cY = i(*B(p.Add(a, u(Q))))
	cZ = i(*B(p.Add(a, v(u(Q))+1)))
	a3 = cY<<8 | cZ
	if u(ak) < u(a3) {
		goto I
	}
	Fn58989(m, 90551, 501768, 93)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if O == 0 {
		goto l
	}
	g = O
	goto h
q:
	av = O
	goto r
p:
	ao = base.I64_extend_i32_u(aB) << 48
	goto o
u:
	bM = base.I32_rem_u_s(-17-Z, i(127))
	aB = bM + 1
	goto p
v:
	ay = Fn9494(m, ah, Z, (ag-ah)>>2)
	a = m.M
	if ay != 0 {
		goto J
	}
	az = ag
K:
	bL = *I(p.Add(a, v(u(aa))+4))
	aA = base.B2i32(az != bL)
	goto w
J:
	az = ay
	goto K
x:
	a5 = 36028797018963968
	goto y
z:
	b0 = 0
	b1 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	al = (b0 - b1) & Y
	if aG == al {
		goto L
	}
	b2 = *I(p.Add(a, v(u(l0))+416))
	*I(p.Add(a, v(u(l0))+416)) = b2 + 1
L:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	*I(p.Add(a, v(u(g))+216)) = Y - al
	aH = 24
	aI = 65280
	aJ = 8
	*I(p.Add(a, v(u(g))+212)) = ab<<(uint(aH)%32) | ab&aI<<(uint(aJ)%32) | (i(u(ab)>>(uint(aJ)%32))&aI | i(u(ab)>>(uint(aH)%32)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 2, 1))))
	if b3&64 != 0 {
		goto M
	}
	aK = 3
N:
	d = Y + aK
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l == 255 {
		goto O
	}
	if -1 < base.I32_extend8_s(l) {
		s = l
		goto c
	}
	if 191 < u(l) {
		goto P
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	s = l<<8&16128 | b4
c:
	a7 = base.I64_extend_i32_u(s)
Q:
	*J(p.Add(a, v(u(g))+224)) = a7
	goto A
O:
	aO = 1
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	W = base.I64_extend_i32_u(t) & 255
	if 0 <= t {
		G = aO
		L = W
		goto f
	}
	if 4294967231 < u(t) {
		goto R
	}
	dp = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	G = 2
	L = W<<8&16128 | dp
f:
	n = d + aO + G
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	R = w & 255
	if -1 < w {
		x = R
		goto d
	}
	if 4294967231 < u(w) {
		goto S
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	x = R<<8&16128 | cg
d:
	a7 = L<<32 | base.I64_extend_i32_u(x)
	goto Q
M:
	aK = 4
	goto N
P:
	if !(223 < u(l)) {
		b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		s = b5<<8 | l<<16&2031616 | b6
		goto c
	}
	if !(239 < u(l)) {
		b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		s = b7<<16 | l<<24&251658240 | b8<<8 | b9
		goto c
	}
	if !(247 < u(l)) {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
		aL = 24
		aM = 65280
		aN = 8
		s = ac<<(uint(aL)%32) | ac&aM<<(uint(aN)%32) | (i(u(ac)>>(uint(aN)%32))&aM | i(u(ac)>>(uint(aL)%32)))
		goto c
	}
	if !(251 < u(l)) {
		ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		s = l<<8 | ca | -1024
		goto c
	}
	if l != 254 {
		cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		s = l<<16 | cb<<8 | cc | -131072
		goto c
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	s = cd<<16 | ce<<8 | cf | -16777216
	goto c
R:
	if !(4294967263 < u(t)) {
		dq = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		dr = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		G = 3
		L = dq<<8 | W<<16&2031616 | dr
		goto f
	}
	if 4294967279 < u(t) {
		goto T
	}
	ds = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	dt = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	du = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	a6 = ds<<16 | W<<24&251658240 | dt<<8 | du
U:
	G = 4
	L = a6
	goto f
T:
	if !(4294967287 < u(t)) {
		dv = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		dw = j(*B(p.Add(a, v(u(d))+2)))
		dx = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
		dy = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
		G = 5
		L = dv<<16 | dw<<24 | dx<<8 | dy
		goto f
	}
	if !(4294967291 < u(t)) {
		dz = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		G = 2
		L = W<<8 | dz | 4294966272
		goto f
	}
	if !(4294967293 < u(t)) {
		dA = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		dB = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		G = 3
		L = W<<16 | dA<<8 | dB | 4294836224
		goto f
	}
	dC = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	dD = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	dE = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	a6 = dC<<16 | dD<<8 | dE | 4278190080
	goto U
S:
	if !(4294967263 < u(w)) {
		ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
		ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
		x = ch<<8 | R<<16&2031616 | ci
		goto d
	}
	if !(4294967279 < u(w)) {
		cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
		ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
		cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
		x = cj<<16 | R<<24&251658240 | ck<<8 | cl
		goto d
	}
	if !(4294967287 < u(w)) {
		ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 4)))
		aP = 24
		aQ = 65280
		aR = 8
		x = ad<<(uint(aP)%32) | ad&aQ<<(uint(aR)%32) | (i(u(ad)>>(uint(aR)%32))&aQ | i(u(ad)>>(uint(aP)%32)))
		goto d
	}
	if !(4294967291 < u(w)) {
		cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
		x = R<<8 | cm | -1024
		goto d
	}
	if !(4294967293 < u(w)) {
		cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
		co = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
		x = R<<16 | cn<<8 | co | -131072
		goto d
	}
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	x = cp<<16 | cq<<8 | cr | -16777216
	goto d
D:
	aW = 1
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	X = base.I64_extend_i32_u(z) & 255
	if 0 <= z {
		K = aW
		N = X
		goto g
	}
	if 4294967231 < u(z) {
		goto V
	}
	dF = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	K = 2
	N = X<<8&16128 | dF
g:
	q = e + aW + K
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	T = A & 255
	if -1 < A {
		C = T
		goto e
	}
	if 4294967231 < u(A) {
		goto W
	}
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	C = T<<8&16128 | cF
e:
	ap = N<<32 | base.I64_extend_i32_u(C)
	goto F
B:
	aS = 4
	goto C
E:
	if !(223 < u(o)) {
		cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		y = cu<<8 | o<<16&2031616 | cv
		goto b
	}
	if !(239 < u(o)) {
		cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		y = cw<<16 | o<<24&251658240 | cx<<8 | cy
		goto b
	}
	if !(247 < u(o)) {
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
		aT = 24
		aU = 65280
		aV = 8
		y = ae<<(uint(aT)%32) | ae&aU<<(uint(aV)%32) | (i(u(ae)>>(uint(aV)%32))&aU | i(u(ae)>>(uint(aT)%32)))
		goto b
	}
	if !(251 < u(o)) {
		cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		y = o<<8 | cz | -1024
		goto b
	}
	if o != 254 {
		cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		y = o<<16 | cA<<8 | cB | -131072
		goto b
	}
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	y = cC<<16 | cD<<8 | cE | -16777216
	goto b
V:
	if !(4294967263 < u(z)) {
		dG = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		dH = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		K = 3
		N = dG<<8 | X<<16&2031616 | dH
		goto g
	}
	if 4294967279 < u(z) {
		goto X
	}
	dI = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	dJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	dK = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	a8 = dI<<16 | X<<24&251658240 | dJ<<8 | dK
Y:
	K = 4
	N = a8
	goto g
X:
	if !(4294967287 < u(z)) {
		dL = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		dM = j(*B(p.Add(a, v(u(e))+2)))
		dN = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
		dO = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
		K = 5
		N = dL<<16 | dM<<24 | dN<<8 | dO
		goto g
	}
	if !(4294967291 < u(z)) {
		dP = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		K = 2
		N = X<<8 | dP | 4294966272
		goto g
	}
	if !(4294967293 < u(z)) {
		dQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		dR = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		K = 3
		N = X<<16 | dQ<<8 | dR | 4294836224
		goto g
	}
	dS = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	dT = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	dU = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	a8 = dS<<16 | dT<<8 | dU | 4278190080
	goto Y
W:
	if !(4294967263 < u(A)) {
		cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
		cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
		C = cG<<8 | T<<16&2031616 | cH
		goto e
	}
	if !(4294967279 < u(A)) {
		cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
		cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
		cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
		C = cI<<16 | T<<24&251658240 | cJ<<8 | cK
		goto e
	}
	if !(4294967287 < u(A)) {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 4)))
		aX = 24
		aY = 65280
		aZ = 8
		C = af<<(uint(aX)%32) | af&aY<<(uint(aZ)%32) | (i(u(af)>>(uint(aZ)%32))&aY | i(u(af)>>(uint(aX)%32)))
		goto e
	}
	if !(4294967291 < u(A)) {
		cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
		C = T<<8 | cL | -1024
		goto e
	}
	if !(4294967293 < u(A)) {
		cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
		cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
		C = T<<16 | cM<<8 | cN | -131072
		goto e
	}
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	C = cO<<16 | cP<<8 | cQ | -16777216
	goto e
G:
	a2 = 50282
	goto H
I:
	c1 = Fn59051(m, l4, Q, a3-ak)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(328), 4))), u(c3))
	c4 = base.AtomicLoad32_8u(m, l0, i(356))
	if c4 != 1 {
		goto Z
	}
	c5 = 0
	base.AtomicStore32_8(m, l0, i(356), c5)
	c6 = *I(p.Add(a, v(u(l0))+332))
	Fn57688(m, c6)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = 0
	c9 = *I(p.Add(a, k[31]))
	*I(p.Add(a, k[31])) = c9 + 1
Z:
	Fn57561(m, c+64)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	an = c1
	goto m
}
func Fn58806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var aY, d, c, aZ, a0, a1, a2, a3, a4, a5, ac, a6, ad, q, ae, D i
	var E, af, ag, a7, ah, F, ai, aj, a8, ak, a9, G, ba, bb, g, r i
	var al, am, an, bc, bd, s, t, w, x, y, ao, be, bf, bg, K, bh i
	var ap, z, aq, ar, L, bi, as, bj, N, bk, bl, bm, O, bn, bo, at i
	var bp, bq, n, au, av, aw, br, P, ax, ay, az, Q, aA, bs, o, bt i
	var aB, R, bu, aC, aD, S, aE, l, T, aF, aG, bv, A, aH, aI, aJ i
	var W, X, e, Y, C, Z, aK, bw, aL, aM, aN, bx, by, bz, bA, aO i
	var aP i
	var aa, bB, bC, bD, f, aQ, aR, aS, aT, aU, aV, aW, aX, bE, bF, bG j
	var bH, bI, bJ, bK, bL, bM, bN, ab, bO, bP, bQ, bR, bS, bT j
	_ = bC
	aY = m.G0
	d = aY - 64
	m.G0 = d
	c = Fn9060(m, 1, 136)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l1
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l2
	a0 = 0
	a1 = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 2))) = h(a1)
	a2 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	a3 = a2 & 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c+50)), 0, 1))) = b(a3)
	a4 = *I(p.Add(a, k[40]))
	*I(p.Add(a, v(u(c))+44)) = a4 & 131071
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(132), 4))), u(a0))
	if u(l1+51200015) < 399999 {
		goto f
	}
	a5 = *I(p.Add(a, k[28]))
	if l1 != a5 {
		goto g
	}
f:
	ac = 0
	*B(p.Add(a, v(u(c))+32)) = b(ac)
	*I(p.Add(a, v(u(c))+28)) = ac
	Fn53123(m, c+4, 60, 513647, 380)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
c:
	base.MemoryFill(m, c+60, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = l2
	*I(p.Add(a, v(u(d))+16)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = 75
	*I(p.Add(a, v(u(d))+40)) = 501370
	bB = *J(p.Add(a, v(u(d))+40))
	*J(p.Add(a, v(u(d))+8)) = bB
	G = 0
	ba = Fn53750(m, d+16, 18514668, 2, G, G, d+8, l5, G)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 184, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 38, 4)))
	al = 24
	am = 65280
	an = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = r<<(uint(al)%32) | r&am<<(uint(an)%32) | (i(u(r)>>(uint(an)%32))&am | i(u(r)>>(uint(al)%32)))
	bc = Fn58975(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 4)))
	t = 24
	w = 65280
	x = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = bc + (s<<(uint(t)%32) | s&w<<(uint(x)%32) | (i(u(s)>>(uint(x)%32))&w | i(u(s)>>(uint(t)%32)))) + 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 46, 4)))
	ao = y<<(uint(t)%32) | y&w<<(uint(x)%32) | (i(u(y)>>(uint(x)%32))&w | i(u(y)>>(uint(t)%32)))
	if ao == 0 {
		goto h
	}
	be = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	bC = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, be, i(112), 8))), base.Ui64(base.I64_extend_i32_u(ao))))
	Fn58805(m, c, l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 1))))
	K = 8
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 61, 1))))
	ap = bg<<(uint(K)%32) | bh
	z = *I(p.Add(a, v(u(g))+56))
	aq = 24
	ar = 65280
	L = z<<(uint(aq)%32) | z&ar<<(uint(K)%32) | (i(u(z)>>(uint(K)%32))&ar | i(u(z)>>(uint(aq)%32)))
	if L == -1 {
		goto i
	}
	if u(ap) <= 37 {
		goto j
	}
i:
	bi = *I(p.Add(a, k[34]))
	if u((bi+-1)&(g+56)) <= 37 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = L
	as = ap + -34
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = as
	*I(p.Add(a, v(u(d))+20)) = L
	bj = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(d))+16)) = bj
	*I(p.Add(a, v(u(d))+44)) = 127
	*I(p.Add(a, v(u(d))+40)) = 501171
	bD = *J(p.Add(a, v(u(d))+40))
	*J(p.Add(a, u(d))) = bD
	N = 0
	bk = Fn53750(m, d+16, c+44, 2, N, N, d, l5, N)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 184, 4)))
	O = bm + as
	f = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	aQ = 56
	aR = 65280
	aS = 40
	aT = 16711680
	aU = 24
	aV = 4278190080
	aW = 8
	aX = f<<(uint(aQ)%64) | f&aR<<(uint(aS)%64) | (f&aT<<(uint(aU)%64) | f&aV<<(uint(aW)%64)) | (j(v(f)>>(uint(aW)%64))&aV | j(v(f)>>(uint(aU)%64))&aT | (j(v(f)>>(uint(aS)%64))&aR | j(v(f)>>(uint(aQ)%64))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = aX
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 17, 1))))
	bo = i(*B(p.Add(a, v(u(O))+16)))
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 1))) = b(base.B2i32(bn|bo != at))
	*J(p.Add(a, v(u(d))+28)) = 0
	*I(p.Add(a, v(u(d))+24)) = at
	*J(p.Add(a, v(u(d))+16)) = aX
	Fn58729(m, d+16, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, v(u(c))+108))
	if bq == -1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if u(au) <= u(n) {
		goto l
	}
	bE = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = bF
	aO = 24
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(d+aO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = bG
	l = n + aO
d:
	*I(p.Add(a, v(u(l4))+4)) = l
	T = *I(p.Add(a, u(l4)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(l4+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = bK
	aF = 24
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l4+aF)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = bL
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	*J(p.Add(a, v(u(d))+40)) = bM
	aG = base.I32_div_s(l-T, aF)
	bv = m.G0
	A = bv - 16
	if aG < 2 {
		goto b
	}
	aH = i(u(aG+-2) >> 1)
	aI = T + aH*24
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	aJ = l + -24
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	if v(bN) <= v(ab) {
		goto b
	}
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 8))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = bP
	X = aH
	Y = aI
	Z = aJ
	W = X
	e = Y
	C = Z
m:
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = bQ
	aK = 16
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(e+aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+aK)), 0, 4))) = bw
	aL = 8
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(e+aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+aL)), 0, 8))) = bR
	if W == 0 {
		goto n
	}
	aM = i(u(W+-1) >> 1)
	aN = T + aM*24
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	if v(ab) < v(bS) {
		X = aM
		Y = aN
		Z = e
		W = X
		e = Y
		C = Z
		goto m
	}
n:
	*J(p.Add(a, u(e))) = ab
	bT = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bT
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = bx
b:
	m.G0 = d + 64
	return c
a:
	return 0
g:
	if 50799999 < u(l1+50800016) {
		goto o
	}
	ad = 0
	*B(p.Add(a, v(u(c))+32)) = b(ad)
	*I(p.Add(a, v(u(c))+28)) = ad
	aj = c + 4
p:
	Fn53123(m, aj, 61, 513647, 382)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto c
e:
	Fn53123(m, ak, 62, 513647, 384)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
o:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if q == 0 {
		ae = 0
		*B(p.Add(a, v(u(c))+32)) = b(ae)
		*I(p.Add(a, v(u(c))+28)) = ae
		ak = c + 4
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	E = *I(p.Add(a, u(q)))
	if D != E {
		goto q
	}
	ah = 0
r:
	F = 0
	*B(p.Add(a, v(u(c))+32)) = b(F)
	*I(p.Add(a, v(u(c))+28)) = F
	aa = 0
	*J(p.Add(a, v(u(c))+4)) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+17)), 0, 8))) = aa
	ai = c + 4
	if ah == F {
		ak = ai
		goto e
	}
	aj = ai
	goto p
q:
	af = Fn9494(m, E, l1, (D-E)>>2)
	a = m.M
	if af != 0 {
		goto s
	}
	ag = D
t:
	a7 = *I(p.Add(a, v(u(q))+4))
	ah = base.B2i32(ag != a7)
	goto r
s:
	ag = af
	goto t
u:
	Fn58733(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = -1
	goto b
l:
	av = *I(p.Add(a, u(l4)))
	aw = n - av
	br = base.I32_div_s(aw, i(24))
	P = br + 1
	if 178956971 <= u(P) {
		goto u
	}
	ax = base.I32_div_s(au-av, i(24))
	ay = ax << 1
	if u(P) < u(ay) {
		goto v
	}
	az = P
w:
	if u(ax) < 89478485 {
		goto x
	}
	Q = 178956970
y:
	aA = Fn58732(m, l4, Q, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	o = aA + aw
	bH = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bH
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8))) = bI
	aP = 24
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(d+aP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = bJ
	bt = *I(p.Add(a, v(u(l4))+4))
	aB = *I(p.Add(a, u(l4)))
	R = bt - aB
	bu = base.I32_div_s(R, i(-24))
	aC = o + bu*aP
	if R == 0 {
		goto z
	}
	base.MemoryCopy(m, aC, aB, R)
z:
	aD = 24
	*I(p.Add(a, v(u(l4))+8)) = aA + Q*aD
	S = o + aD
	*I(p.Add(a, v(u(l4))+4)) = S
	aE = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = aC
	if aE == 0 {
		l = S
		goto d
	}
	Fn9058(m, aE)
	a = m.M
	l = S
	goto d
v:
	az = ay
	goto w
x:
	Q = az
	goto y
}
func Fn62065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var K u
	a := m.M
	var ag, aY, h, aZ, a0, a1, ah, n, L, ai, N, O, P, aj, ak, e i
	var a2, a3, a4, Q, a5, R, al, am, S, T, an, ao, V, r, ap, a6 i
	var aq, ar, a7, W, as, a8, x, s, at, au, a9, av, ba, bb, aw, d i
	var bc, q, y, bd, be, ax, bf, bg, bh, bi, bj, ay, bk, bl, az, bm i
	var t, aA, bn, bo, bp, bq, br, bs, bt, bu, aB, bv, bw, bx, aC, by i
	var f, bz, bA, bB, X, bC, Y, aD, aE, Z, aa, aF, aG, ab, w, aH i
	var bD, aI, aJ, bE, ac, aK, bF, c, aL, bG, aM, ad, bH, g, bI, aN i
	var z, bJ, bK, A, bL, bM, bN, bO, bP, bQ, o, ae, C, bR, bS, bT i
	var bU, bV, bW, bX, aO, bY, bZ, b0, aP, b1, aQ, b2, aR, aS, D, aT i
	var aU, E, F, aV, b3, b4, b5, G i
	var aW, aX, l, b6, af, b7, b8 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a0, bb, bd, be, bf, bg, bi, bm, bt, bx, by, bG, bH, bJ, bK, bL
	_, _, _, _, _, _, _, _ = bM, bO, bR, bS, bT, bU, bW, b0
	ag = 0
	aY = m.G0
	h = aY - 16
	m.G0 = h
	aZ = base.AtomicLoad32_8u(m, ag, i(18536681))
	if aZ != 1 {
		goto q
	}
	a0 = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 18536676, 4)))
	*I(p.Add(a, k[41])) = a1 + 1
	G = ag
a:
	m.G0 = h + 16
	return G
q:
	ah = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah, i(18536752), 4)))))
	if n == ah {
		goto d
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536688), 4)))))
	ai = L + n
	if u(L) < u(ai) {
		O = L
		P = ai
		goto r
	}
	N = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, N, i(18536688), 4))), u(N))
	O = N
	P = n
r:
	if u(P) <= u(O) {
		goto d
	}
	aj = O
s:
	ak = base.I32_rem_u_s(aj, n)
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ak<<2, i(18536824), 4)))))
	if e == 0 {
		goto t
	}
	a2 = 0
	a3 = i(*H(p.Add(a, base.MemoryEA(m, 0, 18540948, 2))))
	a4 = base.AtomicLoad32_8u(m, e, a2)
	if a4 != 0 {
		goto e
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	al = R + Q
	if u(R) < u(al) {
		S = R
		T = al
		goto u
	}
	am = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(am))
	S = am
	T = Q
u:
	if u(T) <= u(S) {
		goto f
	}
	an = S
v:
	K++
	if K&8191 == 0 {
		base.SpinRelax()
	}
	ao = base.I32_rem_u_s(an, Q)
	V = a5 + ao*1984
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	if r&3 != 0 {
		goto g
	}
	ap = r | 1
	a6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(r), base.Ui32(ap)))
	if a6 != r {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = ap
	aW = 16
	aq = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = (base.I64_extend_i32_u(ak&65535)<<(uint(aW)%64)|base.I64_extend_i32_u(a3)<<32|base.I64_extend_i32_u(ao&aq))<<(uint(aW)%64) | base.I64_extend_i32_u(i(u(r)>>2)&aq)
	W = V
w:
	if W != 0 {
		c = W
		aL = e
		goto h
	}
t:
	as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536688), 4))), base.Ui32(i(1))))
	if u(as) < u(P) {
		aj = as
		goto s
	}
d:
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536816), 4)))))
	if u(a8) <= u(n) {
		goto i
	}
	x = n
	s = n<<2 + 18536824
x:
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	if at != 0 {
		f = at
		goto y
	}
	au = 18540924
	a9 = i(*B(p.Add(a, base.MemoryEA(m, 18540924, 0, 1))))
	if a9&15 != 0 {
		goto z
	}
	av = 0
	ba = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, au, i(4), 4))), base.Ui32(av), base.Ui32(i(10))))
	if ba == av {
		goto A
	}
z:
	bb = Fn9547(m, au, 0)
	a = m.M
A:
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	if aw != 0 {
		aC = aw
		goto B
	}
	d = Fn9012(m, 80)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto j
	}
	base.MemoryFill(m, d, i(0), i(80))
	q = 0
	y = 1
	base.AtomicStore32_8(m, q, i(18666816), y)
	bd = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666820), 4))), base.Ui32(y)))
	be = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666840), 4))), base.Ui32(y)))
	ax = 80
	bf = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666828), 4))), base.Ui32(ax)))
	bg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666848), 4))), base.Ui32(ax)))
	bh = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, q, i(18666836), 4))), base.Ui32(y)))
	if bh != 0 {
		goto C
	}
	bi = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
C:
	bj = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(bj) {
		goto D
	}
	ay = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ay, i(18666844), 4))), u(ay))
D:
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536816), 4)))))
	if u(x+1) < u(bk) {
		az = 1024
		goto E
	}
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536820), 4)))))
	az = bl
E:
	bm = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4))), u(az))
	t = 0
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(18540920), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(t))
	bn = 1
	base.AtomicStore32_8(m, d, t, bn)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(t))
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if bo == t {
		goto F
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	br = Fn61769(m, bp, bq, 1984, 32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto j
	}
	bt = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(br))
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	if bu == 0 {
		goto G
	}
	aB = 0
	base.AtomicStore32_8(m, d, aB, aB)
F:
	bv = 18536676
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(76), 4))), u(bv))
	bw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), u(d))
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bw, i(18536752), 4))), base.Ui32(i(1))))
	aC = d
B:
	by = Fn9550(m, 18540924)
	a = m.M
	f = aC
y:
	bz = 0
	bA = i(*H(p.Add(a, base.MemoryEA(m, 0, 18540948, 2))))
	bB = base.AtomicLoad32_8u(m, f, bz)
	if bB != 0 {
		goto k
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	bC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	Y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	aD = Y + X
	if u(Y) < u(aD) {
		Z = Y
		aa = aD
		goto H
	}
	aE = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), u(aE))
	Z = aE
	aa = X
H:
	if u(aa) <= u(Z) {
		goto l
	}
	aF = Z
I:
	K++
	if K&8191 == 0 {
		base.SpinRelax()
	}
	aG = base.I32_rem_u_s(aF, X)
	ab = bC + aG*1984
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(0), 4)))))
	if w&3 != 0 {
		goto m
	}
	aH = w | 1
	bD = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ab, i(0), 4))), base.Ui32(w), base.Ui32(aH)))
	if bD != w {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = aH
	aX = 16
	aI = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = (base.I64_extend_i32_u(x&65535)<<(uint(aX)%64)|base.I64_extend_i32_u(bA)<<32|base.I64_extend_i32_u(aG&aI))<<(uint(aX)%64) | base.I64_extend_i32_u(i(u(w)>>2)&aI)
	ac = ab
J:
	if ac != 0 {
		c = ac
		aL = f
		goto h
	}
	aK = x + 1
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536816), 4)))))
	if u(bF) <= u(aK) {
		goto i
	}
	x = aK
	s = s + 4
	goto x
n:
	*J(p.Add(a, v(u(c))+24)) = base.I64_extend_i32_u(l4)
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 8)))
	*J(p.Add(a, v(u(c))+1256)) = b7
	if l2 == 0 {
		goto K
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	*B(p.Add(a, v(u(c))+1272)) = b(b2)
	aR = c + 1276
	aS = l2 + 16
	if aR == aS {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 208, 4)))
	if 191 < u(D+-1) {
		goto L
	}
	*I(p.Add(a, v(u(c))+1468)) = D
	if D == 0 {
		goto b
	}
	base.MemoryCopy(m, aR, aS, D)
b:
	aT = c + 1472
	aU = l2 + 212
	if aT == aU {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 404, 4)))
	if 191 < u(E+-1) {
		goto M
	}
	*I(p.Add(a, v(u(c))+1664)) = E
	if E == 0 {
		goto c
	}
	base.MemoryCopy(m, aT, aU, E)
c:
	if l3 == 0 {
		goto o
	}
	aV = 32
N:
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+aV)), 0, 8)))
	*J(p.Add(a, v(u(c))+1264)) = b8
o:
	b3 = 0
	*B(p.Add(a, v(u(c))+1736)) = b(b3)
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b5 = b4&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(b5))
	G = c
	goto a
O:
	*I(p.Add(a, v(u(c))+224)) = 0
	goto n
i:
	aP = 0
	b1 = *I(p.Add(a, base.MemoryEA(m, 0, 18536676, 4)))
	aQ = 1
	*I(p.Add(a, k[41])) = b1 + aQ
	base.AtomicStore32_8(m, aP, i(18536681), aQ)
	G = aP
	goto a
G:
	g = *I(p.Add(a, u(aA)))
	bI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	if aN == 0 {
		goto p
	}
	Fn9058(m, aN)
	a = m.M
	z = 1
	base.AtomicStore32_8(m, g, i(192), z)
	bJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(200), 4))), base.Ui32(z)))
	bK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(212), 4))), base.Ui32(z)))
	A = 1984 * bI
	bL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(208), 4))), base.Ui32(A)))
	bM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(220), 4))), base.Ui32(A)))
	bN = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(z)))
	if bN != 0 {
		goto P
	}
	bO = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(i(1))))
P:
	bP = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), base.Ui32(A)))
	if u(A) <= u(bP) {
		goto p
	}
	bQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), u(bQ))
p:
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(o))
	ae = 80
	Fn9018(m, d, ae)
	a = m.M
	C = 1
	base.AtomicStore32_8(m, o, i(18666816), C)
	bR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666824), 4))), base.Ui32(C)))
	bS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666836), 4))), base.Ui32(C)))
	bT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666832), 4))), base.Ui32(ae)))
	bU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666844), 4))), base.Ui32(ae)))
	bV = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(18666840), 4))), base.Ui32(C)))
	if bV != 0 {
		goto Q
	}
	bW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
Q:
	bX = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(bX) {
		goto R
	}
	aO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aO, i(18666848), 4))), u(aO))
R:
	bY = 0
	bZ = *I(p.Add(a, base.MemoryEA(m, 0, 18536676, 4)))
	*I(p.Add(a, k[41])) = bZ + 1
	b0 = Fn9550(m, 18540924)
	a = m.M
	G = bY
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = aL
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1672, 8))) = l
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = b6
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1696, 8))) = l
	af = -1
	*J(p.Add(a, v(u(c))+1688)) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1744, 8))) = l
	*J(p.Add(a, v(u(c))+1728)) = l
	*J(p.Add(a, v(u(c))+1720)) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1760, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1680)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1704)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1712)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1752)), 0, 8))) = l
	base.MemoryFill(m, c+1768, i(0), i(192))
	if l8 != 0 {
		bG = Fn9466(m, c+228, l7, l8)
		a = m.M
	}
	*I(p.Add(a, v(u(c))+1252)) = l8
	if l5 == 0 {
		goto O
	}
	aM = 192
	if u(l6) < u(aM) {
		goto S
	}
	ad = aM
T:
	*I(p.Add(a, v(u(c))+224)) = ad
	bH = Fn9466(m, c+32, l5, ad)
	a = m.M
	goto n
e:
	W = 0
	goto w
f:
	a7 = 1
	base.AtomicStore32_8(m, e, i(0), a7)
	goto e
g:
	ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ar) < u(T) {
		an = ar
		goto v
	}
	goto f
j:
	return 0
k:
	ac = 0
	goto J
l:
	bE = 1
	base.AtomicStore32_8(m, f, i(0), bE)
	goto k
m:
	aJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	if u(aJ) < u(aa) {
		aF = aJ
		goto I
	}
	goto l
S:
	ad = l6
	goto T
K:
	F = 0
	*I(p.Add(a, v(u(c))+1664)) = F
	*I(p.Add(a, v(u(c))+1468)) = F
	*B(p.Add(a, v(u(c))+1272)) = b(F)
	if l3 == F {
		goto o
	}
	aV = 8
	goto N
L:
	*I(p.Add(a, v(u(c))+1468)) = 0
	goto b
M:
	*I(p.Add(a, v(u(c))+1664)) = 0
	goto c
}
func Fn64676(m *base.Module, l0 int32) int32 {
	a := m.M
	var cQ, e, bw, cR, cS, aS, cT, cU, cV, cW, aT, U, V, cX, d, cY i
	var cZ, bx, c0, c1, c2, c3, by, c4, bz, ay, c5, bA, az, c6, bB, bC i
	var aA, c7, W, s, t, c8, aB, aU, c9, bD, bE, bF, aV, aW, aC, H i
	var K, aD, bG, da, bH, aX, g, bI, aY, aZ, w, db, X, bJ, bK, Y i
	var dc, Z, bL, bM, aa, dd, ab, bN, bO, bP, ac, de, bQ, x, h, l i
	var df, aE, a0, dg, bR, bS, bT, a1, a2, aF, L, N, aG, bU, dh, bV i
	var a3, c, y, a4, ad, di, dj, dk, dl, dm, dn, do, ae, dp, bW, bX i
	var a5, O, a6, af, bY, bZ, b0, b1, aH, aI, b2, b3, dq, dr, ds, dt i
	var b4, du, b5, ag, E, z, b6, dv, ah, b7, b8, ai, dw, aj, b9, ca i
	var ak, dx, al, cb, cc, am, dy, cd, A, n, o, dz, aJ, a7, dA, ce i
	var cf, cg, a8, a9, aK, P, Q, aL, ch, dB, ci, ba, aM, dC, bb, cj i
	var ck, cl, bc, f, an, ao, aN, cm, dD, ap, cn, aq, dE, ar, co, cp i
	var as, dF, at, cq, cr, cs, au, dG, ct, C, q, r, dH, aO, bd, dI i
	var cu, cv, cw, be, bf, aP, R, S, aQ, cx, dJ, cy, av, cz, aw, dK i
	var F, dL, dM, bg, cA, dN, bh, cB, G, cC, bi, dO, dP, dQ, cD, T i
	var dR, bj, bk, dS, dT, bl, cE, aR, dU, dV, dW, dX, bm, dY, dZ, d0 i
	var bn, d1, d2, bo, bp, cF, bq, br, d3, cG, bs, bt, cH, d4, d5, d6 i
	var d7, ax, cI, cJ, d8, d9, D, cK, bu i
	var cL, cM, ea, cN, cO, bv, eb, ec, ed, cP j
	_, _, _, _, _, _, _ = ds, dW, dZ, d4, d5, d7, d8
	cQ = m.G0
	e = cQ - 176
	m.G0 = e
	bw = -30
	if l0 == 0 {
		D = bw
		goto f
	}
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if cR == 0 {
		D = bw
		goto f
	}
	cS = Fn9478(m, l0)
	a = m.M
	if u(cS) <= 511 {
		goto I
	}
	D = -31
f:
	m.G0 = e + 176
	return D
I:
	aS = -61
	cT = Fn9211(m, l0, 4)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != 0 {
		D = aS
		goto f
	}
	cV = Fn52202(m, l0, e+8, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		D = aS
		goto f
	}
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 23987968, 4))) = aT
	*I(p.Add(a, base.MemoryEA(m, 0, 23987972, 4))) = aT
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	U = base.I32_wrap_i64(cL)
	if U == aT {
		D = aS
		goto f
	}
	V = Fn52189(m, l0, 67108864, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if V != 0 {
		goto J
	}
	D = -62
	goto f
a:
	return 0
J:
	d = Fn52206(m, 32768, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if d != 0 {
		goto K
	}
	cJ = -11
L:
	d8 = Fn52191(m, V, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	D = cJ
	goto f
K:
	if u(U) < 32769 {
		goto M
	}
	cM = 32
	ea = Fn52193(m, V, (cL<<(uint(cM)%64)+-140737488355328)>>(uint(cM)%64), 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if ea == 0 {
		goto N
	}
	ax = -64
l:
	cI = 0
	*I(p.Add(a, k[42])) = cI
	*I(p.Add(a, k[43])) = cI
	Fn9058(m, d)
	a = m.M
	cJ = ax
	goto L
v:
	ax = -61
	goto l
w:
	aY = 0
	aZ = bI + d
	w = aZ - g
	if g&3 == aY {
		goto x
	}
	if w == 0 {
		goto x
	}
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if db != 10 {
		goto O
	}
	L = g
	N = w
g:
	aG = L
	bU = N
P:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if dh != 10 {
		goto Q
	}
	a3 = aG
R:
	if a3 == 0 {
		aM = aY
		goto m
	}
	c = g
	y = a3
S:
	a4 = y - c
	ad = c + a4
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if di != 10 {
		ag = -32
		goto n
	}
	if u(a4) < 20 {
		goto b
	}
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if dj != 50 {
		goto b
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if dk != 45 {
		goto b
	}
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if dl != 45 {
		goto b
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))))
	if dm != 84 {
		goto b
	}
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))))
	if dn != 58 {
		goto b
	}
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if do != 58 {
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	dp = base.B2i32(ae == 90)
	if u(a4) < 27 {
		goto o
	}
	if base.B2i32(ae == 46)|dp == 0 {
		goto o
	}
	bW = 1553603
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+19)), 0, 1))))
	if bX != 0 {
		goto T
	}
	b2 = bW
	b3 = 0
U:
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 1))))
	if b3-dq != 0 {
		goto o
	}
	cN = Fn64675(m, c, ad)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 23987976, 8))) = cN
	cO = *J(p.Add(a, base.MemoryEA(m, 0, 23987984, 8)))
	if v(cO) < v(cN) {
		goto V
	}
	*J(p.Add(a, k[44])) = cO + 1
V:
	ds = 0
	*I(p.Add(a, k[43])) = ad
	*I(p.Add(a, k[42])) = c
b:
	ec = *J(p.Add(a, base.MemoryEA(m, 0, 23987976, 8)))
	if ec == 0 {
		goto W
	}
	du = 0
	*I(p.Add(a, k[43])) = ad
	ag = du
n:
	E = y + 1
	if u(aZ) <= u(E) {
		aM = ag
		goto m
	}
	z = aZ - E
	b6 = 0
	if E&3 == b6 {
		goto y
	}
	if z == 0 {
		goto y
	}
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if dv != 10 {
		goto X
	}
	P = E
	Q = z
h:
	aL = P
	ch = Q
Y:
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	if dB != 10 {
		goto Z
	}
	ba = aL
aa:
	if ba != 0 {
		c = E
		y = ba
		goto S
	}
	aM = ag
m:
	dC = 0
	bb = *I(p.Add(a, k[42]))
	if bb == dC {
		ax = aM
		goto l
	}
	cj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4))) = cj
	ck = *I(p.Add(a, k[43]))
	if u(bb) < u(ck) {
		goto ab
	}
	cG = 0
	bs = cj
	bt = e + 172
ac:
	if bs == 0 {
		goto z
	}
	if bt == 0 {
		goto z
	}
	cH = 23987860
	d4 = Fn9546(m, cH)
	a = m.M
	d5 = 0
	d6 = *I(p.Add(a, k[45]))
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = d6
	*I(p.Add(a, k[45])) = bs
	d7 = Fn9550(m, cH)
	a = m.M
z:
	ax = cG
	goto l
ad:
	by = 32768
	if d&3 == 0 {
		goto ae
	}
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if c4 != 10 {
		goto af
	}
	H = d
	K = by
i:
	aD = H
	bG = K
ag:
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	if da != 10 {
		goto ah
	}
	aX = aD
ai:
	if aX != 0 {
		g = aX
		bI = bx
		goto w
	}
	ax = -32
	goto l
M:
	c2 = Fn52192(m, V, d, U, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if u(c2) < u(U) {
		goto v
	}
	g = d
	bI = U
	goto w
N:
	bx = 32768
	c0 = Fn52192(m, V, d, bx, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if 32768 <= u(c0) {
		goto ad
	}
	goto v
p:
	aX = 0
	goto ai
j:
	if W == 0 {
		goto p
	}
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if c8 == 10 {
		aW = s
		aC = t
		goto A
	}
	if u(t) < 4 {
		aW = s
		aC = t
		goto A
	}
	aB = s
	aU = t
aj:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bD = c9 ^ 168430090
	bE = -2139062144
	if (16843008-bD|bD)&bE != bE {
		H = aB
		K = aU
		goto i
	}
	bF = aB + 4
	aV = aU + -4
	if 3 < u(aV) {
		aB = bF
		aU = aV
		goto aj
	}
	aW = bF
	aC = aV
A:
	if aC == 0 {
		goto p
	}
	H = aW
	K = aC
	goto i
ae:
	W = 1
	s = d
	t = by
	goto j
af:
	bz = 32767
	ay = d + 1
	if ay&3 == 0 {
		W = 1
		s = ay
		t = bz
		goto j
	}
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if c5 == 10 {
		H = ay
		K = bz
		goto i
	}
	bA = 32766
	az = d + 2
	if az&3 == 0 {
		W = 1
		s = az
		t = bA
		goto j
	}
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if c6 == 10 {
		H = az
		K = bA
		goto i
	}
	bB = 32765
	bC = 3
	aA = d + bC
	if aA&bC == 0 {
		W = 1
		s = aA
		t = bB
		goto j
	}
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if c7 == 10 {
		H = aA
		K = bB
		goto i
	}
	W = 1
	s = d + 4
	t = 32764
	goto j
ah:
	bH = bG + -1
	if bH != 0 {
		aD = aD + 1
		bG = bH
		goto ag
	}
	goto p
q:
	a3 = 0
	goto R
c:
	if x == 0 {
		goto q
	}
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if df == 10 {
		a2 = h
		aF = l
		goto B
	}
	if u(l) < 4 {
		a2 = h
		aF = l
		goto B
	}
	aE = h
	a0 = l
ak:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	bR = dg ^ 168430090
	bS = -2139062144
	if (16843008-bR|bR)&bS != bS {
		L = aE
		N = a0
		goto g
	}
	bT = aE + 4
	a1 = a0 + -4
	if 3 < u(a1) {
		aE = bT
		a0 = a1
		goto ak
	}
	a2 = bT
	aF = a1
B:
	if aF == 0 {
		goto q
	}
	L = a2
	N = aF
	goto g
x:
	x = base.B2i32(w != aY)
	h = g
	l = w
	goto c
O:
	X = w + -1
	bJ = 0
	bK = base.B2i32(X != bJ)
	Y = g + 1
	if Y&3 == bJ {
		x = bK
		h = Y
		l = X
		goto c
	}
	if X == 0 {
		x = bK
		h = Y
		l = X
		goto c
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if dc == 10 {
		L = Y
		N = X
		goto g
	}
	Z = w + -2
	bL = 0
	bM = base.B2i32(Z != bL)
	aa = g + 2
	if aa&3 == bL {
		x = bM
		h = aa
		l = Z
		goto c
	}
	if Z == 0 {
		x = bM
		h = aa
		l = Z
		goto c
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if dd == 10 {
		L = aa
		N = Z
		goto g
	}
	ab = w + -3
	bN = 0
	bO = base.B2i32(ab != bN)
	bP = 3
	ac = g + bP
	if ac&bP == bN {
		x = bO
		h = ac
		l = ab
		goto c
	}
	if ab == 0 {
		x = bO
		h = ac
		l = ab
		goto c
	}
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if de == 10 {
		L = ac
		N = ab
		goto g
	}
	bQ = w + -4
	x = base.B2i32(bQ != 0)
	h = g + 4
	l = bQ
	goto c
Q:
	bV = bU + -1
	if bV != 0 {
		aG = aG + 1
		bU = bV
		goto P
	}
	goto q
o:
	if ae == 90 {
		goto al
	}
	if ae != 46 {
		goto b
	}
al:
	if ae != 46 {
		goto b
	}
	bv = Fn64675(m, c, ad)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 23987984, 8))) = bv
	if bv == 0 {
		goto b
	}
	eb = *J(p.Add(a, k[46]))
	if v(bv) <= v(eb) {
		goto am
	}
	aM = -1
	goto m
T:
	a5 = c + 20
	O = bW
	a6 = 7
	af = bX
an:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if af&255 != bY {
		aH = O
		aI = af
		goto r
	}
	if bY == 0 {
		aH = O
		aI = af
		goto r
	}
	if a6 == 0 {
		aH = O
		aI = af
		goto r
	}
	bZ = 1
	b0 = O + bZ
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	if b1 != 0 {
		a5 = a5 + bZ
		O = b0
		a6 = a6 + -1
		af = b1
		goto an
	}
	aH = b0
	aI = 0
r:
	b2 = aH
	b3 = aI & 255
	goto U
am:
	b4 = 0
	*J(p.Add(a, k[44])) = 0
	*I(p.Add(a, k[42])) = b4
	*I(p.Add(a, k[43])) = b4
	ag = -2
	goto n
W:
	if y == c {
		goto ao
	}
	b5 = -32
ap:
	ag = b5
	goto n
ao:
	b5 = -2
	goto ap
s:
	ba = 0
	goto aa
d:
	if A == 0 {
		goto s
	}
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if dz == 10 {
		a9 = n
		aK = o
		goto C
	}
	if u(o) < 4 {
		a9 = n
		aK = o
		goto C
	}
	aJ = n
	a7 = o
aq:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	ce = dA ^ 168430090
	cf = -2139062144
	if (16843008-ce|ce)&cf != cf {
		P = aJ
		Q = a7
		goto h
	}
	cg = aJ + 4
	a8 = a7 + -4
	if 3 < u(a8) {
		aJ = cg
		a7 = a8
		goto aq
	}
	a9 = cg
	aK = a8
C:
	if aK == 0 {
		goto s
	}
	P = a9
	Q = aK
	goto h
y:
	A = base.B2i32(z != b6)
	n = E
	o = z
	goto d
X:
	ah = z + -1
	b7 = 0
	b8 = base.B2i32(ah != b7)
	ai = y + 2
	if ai&3 == b7 {
		A = b8
		n = ai
		o = ah
		goto d
	}
	if ah == 0 {
		A = b8
		n = ai
		o = ah
		goto d
	}
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if dw == 10 {
		P = ai
		Q = ah
		goto h
	}
	aj = z + -2
	b9 = 0
	ca = base.B2i32(aj != b9)
	cK = 3
	ak = y + cK
	if ak&cK == b9 {
		A = ca
		n = ak
		o = aj
		goto d
	}
	if aj == 0 {
		A = ca
		n = ak
		o = aj
		goto d
	}
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if dx == 10 {
		P = ak
		Q = aj
		goto h
	}
	al = z + -3
	cb = 0
	cc = base.B2i32(al != cb)
	am = y + 4
	if am&3 == cb {
		A = cc
		n = am
		o = al
		goto d
	}
	if al == 0 {
		A = cc
		n = am
		o = al
		goto d
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if dy == 10 {
		P = am
		Q = al
		goto h
	}
	cd = z + -4
	A = base.B2i32(cd != 0)
	n = y + 5
	o = cd
	goto d
Z:
	ci = ch + -1
	if ci != 0 {
		aL = aL + 1
		ch = ci
		goto Y
	}
	goto s
ab:
	cl = 0
	bc = ck
	f = bb
	an = e + 172
ar:
	ao = bc - f
	aN = ao + 1
	cm = 0
	if f&3 == cm {
		goto D
	}
	if aN == 0 {
		goto D
	}
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if dD != 10 {
		goto as
	}
	R = f
	S = aN
k:
	aQ = R
	cx = S
at:
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	if dJ != 10 {
		goto au
	}
	av = aQ
av:
	if av == 0 {
		bq = cl
		br = an
		goto E
	}
	if u(av) <= u(f) {
		bo = bc
		bp = an
		goto F
	}
	cz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))) = b(cz)
	aw = Fn52206(m, 2120, cz)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if aw != 0 {
		goto aw
	}
	bq = -11
	br = an
E:
	d3 = *I(p.Add(a, v(u(e))+172))
	cG = bq
	bs = d3
	bt = br
	goto ac
ax:
	bq = cl
	br = bp
	goto E
t:
	av = 0
	goto av
e:
	if C == 0 {
		goto t
	}
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if dH == 10 {
		bf = q
		aP = r
		goto G
	}
	if u(r) < 4 {
		bf = q
		aP = r
		goto G
	}
	aO = q
	bd = r
ay:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	cu = dI ^ 168430090
	cv = -2139062144
	if (16843008-cu|cu)&cv != cv {
		R = aO
		S = bd
		goto k
	}
	cw = aO + 4
	be = bd + -4
	if 3 < u(be) {
		aO = cw
		bd = be
		goto ay
	}
	bf = cw
	aP = be
G:
	if aP == 0 {
		goto t
	}
	R = bf
	S = aP
	goto k
D:
	C = base.B2i32(aN != cm)
	q = f
	r = aN
	goto e
as:
	bu = 0
	ap = ao + bu
	cn = base.B2i32(ap != bu)
	aq = f + 1
	if aq&3 == bu {
		C = cn
		q = aq
		r = ap
		goto e
	}
	if ap == 0 {
		C = cn
		q = aq
		r = ap
		goto e
	}
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if dE == 10 {
		R = aq
		S = ap
		goto k
	}
	ar = ao + -1
	co = 0
	cp = base.B2i32(ar != co)
	as = f + 2
	if as&3 == co {
		C = cp
		q = as
		r = ar
		goto e
	}
	if ar == 0 {
		C = cp
		q = as
		r = ar
		goto e
	}
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if dF == 10 {
		R = as
		S = ar
		goto k
	}
	at = ao + -2
	cq = 0
	cr = base.B2i32(at != cq)
	cs = 3
	au = f + cs
	if au&cs == cq {
		C = cr
		q = au
		r = at
		goto e
	}
	if at == 0 {
		C = cr
		q = au
		r = at
		goto e
	}
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if dG == 10 {
		R = au
		S = at
		goto k
	}
	ct = ao + -3
	C = base.B2i32(ct != 0)
	q = f + 4
	r = ct
	goto e
au:
	cy = cx + -1
	if cy != 0 {
		aQ = aQ + 1
		cx = cy
		goto at
	}
	goto t
F:
	cF = av + 1
	if u(cF) < u(bo) {
		bc = bo
		f = cF
		an = bp
		goto ar
	}
	goto ax
aw:
	F = Fn9626(m, e+156)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bg = 0
	cA = Fn64572(m, dM, 1, bg, bg)
	a = m.M
	if cA == bg {
		goto az
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 8))) = 1
az:
	dN = *I(p.Add(a, u(F)))
	bh = 0
	cB = Fn64572(m, dN, 2, bh, bh)
	a = m.M
	if cB == bh {
		goto aA
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 8))) = 13951
aA:
	G = 61
aB:
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[47]))), 0, 1))))
	if cC == 47 {
		goto aC
	}
	if cC != 92 {
		G = G + -1
		goto aB
	}
aC:
	bi = 0
	if j(1)<<(uint(base.I64_extend_i32_u(G+-3))%64)&1128098934816768 == 0 {
		T = bi
		goto u
	}
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[48]))), 0, 1))))
	if dO != 112 {
		T = bi
		goto u
	}
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[49]))), 0, 1))))
	if dP != 108 {
		T = bi
		goto u
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[50]))), 0, 1))))
	if dQ == 95 {
		goto aD
	}
	cD = 0
aE:
	T = cD
u:
	if T == 0 {
		goto H
	}
	dR = *I(p.Add(a, u(F)))
	bj = 0
	bk = Fn64572(m, dR, 512, bj, bj)
	a = m.M
	if bk == bj {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = T
	dS = Fn9478(m, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4))) = dS
H:
	dT = *I(p.Add(a, u(F)))
	bl = 0
	cE = Fn64572(m, dT, 65536, bl, bl)
	a = m.M
	if cE == bl {
		goto aF
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8))) = 0
aF:
	*I(p.Add(a, u(e))) = f
	aR = Fn45122(m, F, 202486, e)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto aG
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(aR))) = 0
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 12, 1))))
	if dY != 1 {
		goto aH
	}
	*I(p.Add(a, v(u(aR))+4)) = 0
aH:
	dZ = Fn9629(m, F)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bn = 0
	cP = *J(p.Add(a, base.MemoryEA(m, 0, 23987976, 8)))
	*J(p.Add(a, k[44])) = cP + 1
	d1 = Fn64572(m, bm, 8388608, bn, bn)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 8))) = cP
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 2112, 4))) = bn
	base.MemoryCopy(m, aw, bm, i(2112))
	Fn9058(m, bm)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = aw
	d2 = *I(p.Add(a, k[43]))
	bo = d2
	bp = aw + 2112
	goto F
aD:
	cD = 305676
	goto aE
aG:
	dV = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	dW = Fn9629(m, F)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	{
		m.ExcTag = u(dV)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	goto a
}
func Fn65632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, c, x, bb, o, g, y, bc, aq, ar, z, as, s, bd, be, t i
	var A, at, au, bf, bg, av, B, d, bh, C, D, w, aw, E, ax, F i
	var bi, ay, az, bj, bk, aA, aB, aC, bl, bm, bn, aD, G, H, bo, bp i
	var aE, aF, aG, aH, bq, br, aI, aJ, b, bs, aK, bt, l, aL, h, q i
	var K, aM, bu, L, aN, aO, N, bv, e, bw, O, aP, P, aQ, Q, bx i
	var aR, aS, R, by, aT, S, T, bz, U, bA, aU, bB, bC, k, V, aV i
	var bD, aW, W, X, bE, f, aX, r, Y, bF, Z, aa, ab, aY, ac, n i
	var bG, ad, aZ, ae, a0, af, bH, a1, a2, ag, a3, bI, bJ, a4, ah, ai i
	var bK, aj, ak, al, a5, bL, bM, am, bN, bO, a6, an, ao, bP, bQ, a7 i
	var bR, a8, a9, ap, bS i
	var bT, bU, bV, bW, bX, bY, bZ j
	_ = bc
	ba = m.G0
	c = ba - 48
	m.G0 = c
	x = Fn9055(m, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	y = o - g
	bc = base.B2i32(o == g)
	if o == g {
		goto j
	}
	aq = y<<8 + -1
k:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	z = *I(p.Add(a, v(u(l0))+20))
	as = ar + z
	if aq != as {
		a8 = g
		a9 = ar
		ap = as
		goto l
	}
	s = l0 + 4
	if u(z) < 1024 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+20)) = z + -1024
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = bd
	Fn65633(m, s, c+28)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	bQ = *I(p.Add(a, v(u(l0))+20))
	a7 = *I(p.Add(a, v(u(l0))+24))
	bR = *I(p.Add(a, v(u(l0))+8))
	a8 = bR
	a9 = a7
	ap = bQ + a7
l:
	*I(p.Add(a, v(u(l0))+24)) = a9 + 1
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(a8+i(u(ap)>>8)&16777212)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+ap&1023<<2)), 0, 4))) = x
i:
	m.G0 = c + 48
	return x
a:
	return 0
j:
	aq = 0
	goto k
m:
	t = *I(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, v(u(l0))+4))
	at = t - A
	if u(at) <= u(y) {
		goto n
	}
	au = Fn9012(m, 4096)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if t == o {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = au
	bg = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = bg + 4
	goto b
n:
	aI = 1
	if t == A {
		goto p
	}
	aJ = at >> (uint(aI) % 32)
q:
	b = Fn65634(m, c+8, aJ, y>>2, s)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aK = Fn9012(m, 4096)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if l == aL {
		goto r
	}
	U = l
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = aK
	bA = *I(p.Add(a, v(u(b))+8))
	aU = bA + 4
	*I(p.Add(a, v(u(b))+8)) = aU
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	bC = *I(p.Add(a, v(u(l0))+12))
	k = aU
	V = bC
s:
	aV = *I(p.Add(a, v(u(l0))+8))
	if V != aV {
		goto t
	}
	bV = *J(p.Add(a, u(b)))
	bD = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(b))) = bD
	*I(p.Add(a, v(u(b))+4)) = aV
	*J(p.Add(a, v(u(l0))+4)) = bV
	bW = *J(p.Add(a, v(u(l0))+12))
	bX = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(l0))+12)) = bX
	*J(p.Add(a, v(u(b))+8)) = bW
	aW = *I(p.Add(a, v(u(b))+4))
	W = *I(p.Add(a, v(u(b))+8))
	if aW == W {
		goto u
	}
	*I(p.Add(a, v(u(b))+8)) = W + (aW-W+3)&-4
u:
	X = *I(p.Add(a, u(b)))
	if X == 0 {
		goto v
	}
	bE = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, X, bE-X)
	a = m.M
v:
	goto b
o:
	if g != A {
		aE = g
		goto w
	}
	av = 1
	if o == g {
		goto x
	}
	B = (t - g) >> (uint(av) % 32)
y:
	d = Fn65634(m, c+28, B, i(u(B+3)>>2), s)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	D = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, v(u(l0))+8))
	if D != w {
		goto z
	}
	aA = w
	aB = D
	aC = C
A:
	*I(p.Add(a, v(u(l0))+12)) = aC
	*I(p.Add(a, v(u(d))+8)) = aB
	bT = *J(p.Add(a, u(d)))
	bl = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(d))) = bl
	*I(p.Add(a, v(u(d))+4)) = aA
	*J(p.Add(a, v(u(l0))+4)) = bT
	bm = *I(p.Add(a, v(u(l0))+16))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(l0))+16)) = bn
	*I(p.Add(a, v(u(d))+12)) = bm
	aD = *I(p.Add(a, v(u(d))+4))
	G = *I(p.Add(a, v(u(d))+8))
	if aD == G {
		goto B
	}
	*I(p.Add(a, v(u(d))+8)) = G + (aD-G+3)&-4
B:
	H = *I(p.Add(a, u(d)))
	if H == 0 {
		goto C
	}
	bo = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, H, bo-H)
	a = m.M
C:
	bp = *I(p.Add(a, v(u(l0))+8))
	aE = bp
w:
	aF = -4
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+aF)), 0, 4))) = au
	aG = *I(p.Add(a, v(u(l0))+8))
	aH = aG + aF
	*I(p.Add(a, v(u(l0))+8)) = aH
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = bq
	Fn65633(m, s, c+28)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
x:
	B = av
	goto y
z:
	aw = D - w
	E = w
	ax = aw
	F = C
D:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = bi
	ay = 4
	az = ax + -4
	if az != 0 {
		E = E + ay
		ax = az
		F = F + ay
		goto D
	}
	bj = *I(p.Add(a, v(u(l0))+12))
	bk = *I(p.Add(a, v(u(l0))+8))
	aA = bk
	aB = bj
	aC = C + aw
	goto A
p:
	aJ = aI
	goto q
c:
	bO = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if a6 == an {
		goto E
	}
	*I(p.Add(a, v(u(b))+8)) = an + (a6-an+3)&-4
E:
	ao = *I(p.Add(a, u(b)))
	if ao == 0 {
		goto F
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, ao, bP-ao)
	a = m.M
F:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
e:
	bN = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if am == 0 {
		goto G
	}
	Fn9018(m, am, 4096)
	a = m.M
G:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto c
r:
	h = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, u(b)))
	if u(h) <= u(q) {
		goto H
	}
	K = l - h
	aM = 2
	bu = base.I32_div_s((h-q)>>(uint(aM)%32)+1, i(-2))
	L = h + bu<<(uint(aM)%32)
	if l == h {
		goto f
	}
	if K == 0 {
		goto f
	}
	base.MemoryCopy(m, L, h, K)
f:
	*I(p.Add(a, v(u(b))+4)) = L
	aN = L + K
	*I(p.Add(a, v(u(b))+8)) = aN
	U = aN
	goto d
H:
	aO = 1
	if l == q {
		goto I
	}
	N = (l - q) >> (uint(aO) % 32)
J:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	e = Fn65634(m, c+28, N, i(u(N)>>2), bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		am = aK
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if l == h {
		R = O
		goto K
	}
	aP = l - h
	P = O
	aQ = aP
	Q = h
L:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = bx
	aR = 4
	aS = aQ + -4
	if aS != 0 {
		P = P + aR
		aQ = aS
		Q = Q + aR
		goto L
	}
	R = O + aP
K:
	*I(p.Add(a, v(u(b))+8)) = R
	*I(p.Add(a, v(u(e))+8)) = l
	bU = *J(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = q
	*I(p.Add(a, v(u(e))+4)) = h
	*J(p.Add(a, u(b))) = bU
	by = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = aL
	*I(p.Add(a, v(u(b))+12)) = by
	aT = *I(p.Add(a, v(u(e))+4))
	S = *I(p.Add(a, v(u(e))+8))
	if aT == S {
		goto M
	}
	*I(p.Add(a, v(u(e))+8)) = S + (aT-S+3)&-4
M:
	T = *I(p.Add(a, u(e)))
	if T == 0 {
		goto N
	}
	bz = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, T, bz-T)
	a = m.M
N:
	U = R
	goto d
I:
	N = aO
	goto J
t:
	f = *I(p.Add(a, v(u(b))+4))
	aX = *I(p.Add(a, u(b)))
	if f == aX {
		goto O
	}
	aj = k
	ak = f
g:
	al = -4
	a5 = V + al
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+al)), 0, 4))) = bL
	bM = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = bM + al
	k = aj
	V = a5
	goto s
O:
	r = *I(p.Add(a, v(u(b))+12))
	if u(r) <= u(k) {
		goto P
	}
	Y = 2
	bF = base.I32_div_s((r-k)>>(uint(Y)%32)+1, Y)
	Z = k + bF<<(uint(Y)%32)
	aa = k - f
	ab = Z - aa
	if k == f {
		goto h
	}
	if aa == 0 {
		goto h
	}
	base.MemoryCopy(m, ab, f, aa)
h:
	*I(p.Add(a, v(u(b))+8)) = Z
	*I(p.Add(a, v(u(b))+4)) = ab
	aj = Z
	ak = ab
	goto g
P:
	aY = 1
	if r == f {
		goto Q
	}
	ac = (r - f) >> (uint(aY) % 32)
R:
	n = Fn65634(m, c+28, ac, i(u(ac+3)>>2), bB)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		am = 0
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if k == f {
		ag = ad
		goto S
	}
	aZ = k - f
	ae = ad
	a0 = aZ
	af = f
T:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = bH
	a1 = 4
	a2 = a0 + -4
	if a2 != 0 {
		ae = ae + a1
		a0 = a2
		af = af + a1
		goto T
	}
	ag = ad + aZ
S:
	a3 = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(b))+4)) = a3
	*I(p.Add(a, v(u(b))+8)) = ag
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(b))+12)) = bI
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(b))) = bJ
	*I(p.Add(a, u(n))) = aX
	*I(p.Add(a, v(u(c))+32)) = f
	*I(p.Add(a, v(u(c))+36)) = k
	*I(p.Add(a, v(u(c))+40)) = r
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if a4 == ah {
		goto U
	}
	*I(p.Add(a, v(u(n))+8)) = ah + (a4-ah+3)&-4
U:
	ai = *I(p.Add(a, u(n)))
	if ai == 0 {
		goto V
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	Fn9018(m, ai, bK-ai)
	a = m.M
V:
	aj = ag
	ak = a3
	goto g
Q:
	ac = aY
	goto R
}
func Fn65782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aP, c, z, ad, aQ, aR, aS, O, ae, af, aT, G, aU, aV, aW, d i
	var A, C, r, g, D, E, aX, e, aY, s, ag, ah, P, l, Q, aZ i
	var ai, aj, R, S, ak, T, U, V, K, a0, a1, W, al, a2, am, an i
	var X, a3, ao, a4, ap, aq, a5, a6, n, Y, ar, F, a7, as, t, w i
	var at, au, av, aw, ax, ay, x, y, az, aA, aB, aC, Z, aa, ab, a8 i
	var aD, aE, a9, ac, ba, o, aF, bb, aG, L, f, aH, aI, aJ, aK, bc i
	var bd, be, bf, bg, aL, bh, aM, N, bi, bj, bk, aN, aO, q i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA j
	var bB j
	aP = m.G0
	c = aP - 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2480, 4)))
	if ad == 0 {
		goto j
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	O = aQ
d:
	ae = l4 + l5
	af = *I(p.Add(a, v(u(l0))+2152))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(af+i(k[51]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = aT
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 4584, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bl
	if u(z) < u(l3) {
		goto k
	}
	L = l4
	f = z
l:
	aH = -107
	if f == l3 {
		q = aH
		goto a
	}
	if l6 != 2 {
		goto e
	}
	if f == z {
		goto e
	}
	aI = f + -1
	aJ = z + 2
	if u(aI) < u(aJ) {
		goto m
	}
	aK = l2 + f<<4
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aK+-48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aK+-32)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = bd
f:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2+aI<<4)), 0, 4)))
	*I(p.Add(a, u(c))) = bg
e:
	aL = *I(p.Add(a, v(u(l0))+2156))
	bB = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 4584, 8))) = bB
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+i(k[51]))), 0, 4))) = bh
	aM = l2 + f<<4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	if N == 0 {
		aO = L
		goto n
	}
	if N == 0 {
		goto o
	}
	bi = *I(p.Add(a, v(u(l0))+776))
	base.MemoryCopy(m, bi, L, N)
o:
	bj = *I(p.Add(a, v(u(l0))+776))
	*I(p.Add(a, v(u(l0))+776)) = bj + N
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+4)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = bk + aN
	aO = L + aN
n:
	if aO != ae {
		q = aH
		goto a
	}
	*I(p.Add(a, u(l1))) = f + 1
	q = l5
a:
	return q
j:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2484, 4)))
	if aR == 0 {
		O = 0
		goto d
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2488, 4)))
	O = aS
	goto d
k:
	G = ae + -32
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aV = *I(p.Add(a, v(u(c))+4))
	aW = *I(p.Add(a, u(c)))
	d = l4
	A = z
	C = aU
	r = aV
	g = aW
p:
	D = l2 + A<<4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if E != 0 {
		goto q
	}
	aX = *I(p.Add(a, u(D)))
	if aX == 0 {
		L = d
		f = A
		goto l
	}
q:
	e = *I(p.Add(a, v(u(D))+4))
	if l6 != 2 {
		goto r
	}
	aY = *I(p.Add(a, u(D)))
	T = C
	U = r
	V = g
	K = aY + 3
g:
	a0 = *I(p.Add(a, v(u(l0))+316))
	if a0 == 0 {
		goto s
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	W = e + E + a1
	*I(p.Add(a, v(u(l1))+8)) = W
	al = -107
	a2 = *I(p.Add(a, v(u(l0))+196))
	am = i(1) << (uint(a2) % 32)
	if u(am) < u(W) {
		goto t
	}
	an = W + O
u:
	if u(an+3) < u(K) {
		q = al
		goto a
	}
	X = 3
	a3 = *I(p.Add(a, v(u(l0))+212))
	if a3 == X {
		goto v
	}
	ao = 4
w:
	a4 = *I(p.Add(a, v(u(l0))+364))
	if a4 != 0 {
		goto x
	}
	ap = ao
y:
	if u(E) < u(ap) {
		q = al
		goto a
	}
s:
	aq = -107
	a5 = *I(p.Add(a, u(l1)))
	a6 = *I(p.Add(a, v(u(l0))+792))
	if u(a6) <= u(A-a5) {
		q = aq
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+776))
	Y = d + e
	if u(G) < u(Y) {
		goto z
	}
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	ar = 8
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(d+ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+ar)), 0, 8))) = bn
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bm
	F = *I(p.Add(a, v(u(l0))+776))
	if 16 < u(e) {
		goto A
	}
	*I(p.Add(a, v(u(l0))+776)) = F + e
	a7 = *I(p.Add(a, v(u(l0))+768))
	o = a7
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = K
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 2))) = h(e)
	aF = E + -3
	if u(aF) < 65536 {
		goto B
	}
	*I(p.Add(a, v(u(l0))+800)) = 2
	bb = *I(p.Add(a, v(u(l0))+764))
	*I(p.Add(a, v(u(l0))+804)) = (o - bb) >> 3
B:
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 6, 2))) = h(aF)
	*I(p.Add(a, v(u(l0))+768)) = o + 8
	aG = A + 1
	if aG != l3 {
		d = d + E + e
		A = aG
		C = T
		r = U
		g = V
		goto p
	}
	q = aq
	goto a
r:
	s = *I(p.Add(a, u(D)))
	if e == 0 {
		goto i
	}
	if s != g {
		goto i
	}
	l = 1
b:
	Q = l - base.B2i32(e != 0)
	switch Q {
	case 0:
		T = C
		U = r
		V = g
		K = l
		goto g
	default:
	case 3:
		goto C
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+Q<<2)), 0, 4)))
	ai = aZ
D:
	if Q == 1 {
		goto E
	}
	aj = r
F:
	R = ai
	S = aj
	ak = l
G:
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, v(u(c))+8)) = S
	*I(p.Add(a, u(c))) = R
	T = S
	U = g
	V = R
	K = ak
	goto g
i:
	if s != r {
		goto H
	}
	if e != 0 {
		goto I
	}
	ag = 1
J:
	l = ag
	goto b
H:
	if s != C {
		goto K
	}
	l = base.B2i32(e == 0) ^ 3
	goto b
I:
	ag = 2
	goto J
K:
	if e != 0 {
		goto L
	}
	if s == g+-1 {
		l = 3
		goto b
	}
L:
	ah = 3
	P = s + ah
	if u(P) <= u(ah) {
		l = P
		goto b
	}
	R = s
	S = r
	ak = P
	goto G
C:
	ai = g + -1
	goto D
E:
	aj = C
	goto F
t:
	an = am
	goto u
v:
	ao = X
	goto w
x:
	ap = X
	goto y
c:
	a9 = *I(p.Add(a, v(u(l0))+776))
	*I(p.Add(a, v(u(l0))+776)) = a9 + e
	ac = *I(p.Add(a, v(u(l0))+768))
	if u(e) < 65536 {
		o = ac
		goto h
	}
	*I(p.Add(a, v(u(l0))+800)) = 1
	ba = *I(p.Add(a, v(u(l0))+764))
	*I(p.Add(a, v(u(l0))+804)) = (ac - ba) >> 3
	o = ac
	goto h
z:
	if u(d) <= u(G) {
		goto M
	}
	aC = n
	Z = d
N:
	if u(Y) <= u(Z) {
		goto c
	}
	aa = aC
	ab = Z
O:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(a8)
	aD = 1
	aE = ab + aD
	if aE != Y {
		aa = aa + aD
		ab = aE
		goto O
	}
	goto c
A:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	as = 24
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(d+as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F+as)), 0, 8))) = bp
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8))) = bo
	if e < 33 {
		goto c
	}
	t = F + 32
	w = d + 48
P:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(w+-16)), 0, 8)))
	at = 8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+at)), 0, 8))) = br
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bq
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(w+at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 8))) = bt
	*J(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 8))) = bs
	au = 32
	av = t + au
	if u(av) < u(F+e) {
		t = av
		w = w + au
		goto P
	}
	goto c
M:
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	aw = 8
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(d+aw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+aw)), 0, 8))) = bv
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bu
	ax = G - d
	ay = n + ax
	if ax < 17 {
		goto Q
	}
	x = n + 16
	y = d + 32
R:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(y+-16)), 0, 8)))
	az = 8
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(y+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+az)), 0, 8))) = bx
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = bw
	by = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(y+az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+24)), 0, 8))) = bz
	*J(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 8))) = by
	aA = 32
	aB = x + aA
	if u(aB) < u(ay) {
		x = aB
		y = y + aA
		goto R
	}
Q:
	aC = ay
	Z = G
	goto N
m:
	if f == aJ {
		be = *I(p.Add(a, u(c)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = be
		bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2+f<<4+-32)), 0, 4)))
		*I(p.Add(a, v(u(c))+4)) = bf
		goto f
	}
	bA = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = bA
	goto f
}
func Fn65855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, w, d, c, bk, aj, N, ak, bl, al, am, an, O, x, y, bm i
	var z, l, A, ao, ap, aq, ar, bn, bo, as, P, at, au, av, Q, aw i
	var ax, bp, bq, R, S, e, ay, az, aA, aB, aC, aD, T, br, bs, C i
	var aE, bt, aF, D, U, V, bu, bv, n, aG, aH, aI, bw, bx, aJ, W i
	var aK, aL, aM, X, aN, aO, aP, by, bz, bA, o, aQ, bB, aR, E, F i
	var Y, bC, aS, aT, aU, aV, q, Z, aW, aX, aY, aZ, G, aa, r, a0 i
	var a1, ab, a2, a3, a4, a5, a6, ac, f, ad, ae, bD, bE, a7, a8, K i
	var a9, af, ba, bb, bc, g, s, bF, bG, bd, h, ag, bH, bI, be, k i
	var L, bf, ah i
	var bg, bh, ai, t, bi j
	bj = m.G0
	w = bj - 256
	m.G0 = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aj = i(1) << (uint(bk) % 32)
	N = *I(p.Add(a, v(u(l0))+16))
	if u(aj) < u(c-N) {
		goto g
	}
	ak = N
h:
	bl = *I(p.Add(a, v(u(l0))+24))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	am = 6
	if u(al) < u(am) {
		goto i
	}
	an = am
j:
	bg = *J(p.Add(a, v(u(l0))+80))
	O = *I(p.Add(a, v(u(l0))+36))
	x = *I(p.Add(a, v(u(l0))+40))
	y = *I(p.Add(a, v(u(l0))+92))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if bm != 0 {
		goto k
	}
	z = l0 + 44
	l = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-l) {
		goto l
	}
	D = l
	U = x
	V = y
b:
	if u(c) <= u(D) {
		goto m
	}
	bu = *I(p.Add(a, v(u(l0))+4))
	bv = *I(p.Add(a, v(u(l0))+36))
	n = D
n:
	aG = 2
	aH = z + n&7<<(uint(aG)%32)
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bu+8+n)), 0, 4)))
	bx = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(aH))) = i(u(bw*-1640531535^bx) >> (uint(24-bv) % 32))
	aJ = i(u(aI)>>(uint(aG)%32)) & 1073741760
	W = U + aJ
	aK = 63
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aL&aK == 1 {
		goto o
	}
	aM = 0
p:
	X = aM + (aL+-1)&63
	*B(p.Add(a, u(W))) = b(X)
	*B(p.Add(a, base.MemoryEA(m, v(u(W+X)), 0, 1))) = b(aI)
	aN = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(V+aJ<<(uint(aN)%32)+X<<(uint(aN)%32))), 0, 4))) = n
	aO = n + 1
	if u(aO) < u(c) {
		n = aO
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+28)) = c
	aP = z + c&7<<2
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 4)))
	*I(p.Add(a, u(aP))) = i(u(bz*-1640531535^base.I32_wrap_i64(bg)) >> (uint(24-O) % 32))
	o = by
q:
	if bl != 0 {
		goto r
	}
	aQ = ak
s:
	bB = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = bB + o
	aR = i(u(o)>>2) & 1073741760
	E = x + aR
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Y = 68
	bh = 0
t:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(E+Y+-8)), 0, 4)))
	aS = bC ^ o&255*16843009
	aT = -2139062144
	ai = bh<<4 | base.I64_extend_i32_u(i(u((aS|aT+-16843009|aS)&aT*2113665)>>28))
	aU = Y + -4
	if 7 < u(aU) {
		Y = aU
		bh = ai
		goto t
	}
	aV = y + aR<<2
	if ai == -1 {
		r = 0
		goto a
	}
	t = base.I64_rotr(ai^-1, base.I64_extend_i32_u(F))
	q = 0
	Z = i(1) << (uint(an) % 32)
u:
	aW = base.I32_wrap_i64(t)
	if aW != 0 {
		goto v
	}
	aX = base.I32_ctz(base.I32_wrap_i64(j(v(t)>>32))) ^ 32
w:
	aY = (aX + F) & 63
	if aY == 0 {
		G = q
		aa = Z
		goto x
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aV+aY<<2)), 0, 4)))
	if u(aZ) < u(aQ) {
		r = q
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+q<<2)), 0, 4))) = aZ
	G = q + 1
	aa = Z + -1
x:
	bi = (t + -1) & t
	if bi == 0 {
		r = G
		goto a
	}
	if aa != 0 {
		t = bi
		q = G
		Z = aa
		goto u
	}
	r = G
a:
	a0 = 63
	if F&a0 == 1 {
		goto y
	}
	a1 = 0
z:
	ab = a1 + (F+-1)&63
	*B(p.Add(a, u(E))) = b(ab)
	*B(p.Add(a, base.MemoryEA(m, v(u(E+ab)), 0, 1))) = b(o)
	a2 = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = a2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aV+ab<<2)), 0, 4))) = a2
	if r != 0 {
		goto A
	}
	ah = 3
c:
	m.G0 = w + 256
	return ah
g:
	ak = c - aj
	goto h
i:
	an = al
	goto j
k:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = c
	o = i(u(bA*-1640531535^base.I32_wrap_i64(bg)) >> (uint(24-O) % 32))
	goto q
l:
	if 4294967199 < u(l) {
		R = x
		S = y
		goto B
	}
	A = 0
C:
	ao = l + A
	ap = 2
	aq = z + ao&7<<(uint(ap)%32)
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d+8+l+A)), 0, 4)))
	bo = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(aq))) = i(u(bn*-1640531535^bo) >> (uint(24-O) % 32))
	as = i(u(ar)>>(uint(ap)%32)) & 1073741760
	P = x + as
	at = 63
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if au&at == 1 {
		goto D
	}
	av = 0
E:
	Q = av + (au+-1)&63
	*B(p.Add(a, u(P))) = b(Q)
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(ar)
	aw = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(y+as<<(uint(aw)%32)+Q<<(uint(aw)%32))), 0, 4))) = ao
	ax = A + 1
	if ax != 96 {
		A = ax
		goto C
	}
	bp = *I(p.Add(a, v(u(l0))+40))
	bq = *I(p.Add(a, v(u(l0))+92))
	R = bp
	S = bq
B:
	e = c + -32
	ay = 1
	az = l1 + ay
	aA = d + e
	aB = az - aA + ay
	aC = 8
	if u(aB) < u(aC) {
		goto F
	}
	aD = aC
G:
	if u(az) < u(aA) {
		goto H
	}
	T = aD
I:
	if u(e+T) <= u(e) {
		D = e
		U = R
		V = S
		goto b
	}
	br = *I(p.Add(a, v(u(l0))+36))
	bs = *I(p.Add(a, v(u(l0))+80))
	C = e
	aE = T
J:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+C&7<<2)), 0, 4))) = i(u(bt*-1640531535^bs) >> (uint(24-br) % 32))
	aF = aE + -1
	if aF != 0 {
		C = C + 1
		aE = aF
		goto J
	}
	D = e
	U = R
	V = S
	goto b
D:
	av = at
	goto E
F:
	aD = aB
	goto G
H:
	T = 0
	goto I
o:
	aM = aK
	goto p
r:
	aQ = N
	goto s
v:
	aX = base.I32_ctz(aW)
	goto w
y:
	a1 = a0
	goto z
A:
	a3 = -3
	a4 = 4
	a5 = 3
	a6 = l2 + a3
	ac = 0
	f = a5
K:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w+ac<<2)), 0, 4)))
	ae = d + ad
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ae+f+-3)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1+a3+f)), 0, 4)))
	if bD != bE {
		L = f
		goto d
	}
	if u(l1) < u(a6) {
		goto L
	}
	g = l1
	s = ae
M:
	if u(l2+-1) <= u(g) {
		h = g
		ag = s
		goto e
	}
	bF = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	bG = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if bF != bG {
		h = g
		ag = s
		goto e
	}
	bd = 2
	h = g + bd
	ag = s + bd
e:
	if u(l2) <= u(h) {
		be = h
		goto N
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	be = h + base.B2i32(bH == bI)
N:
	k = be - l1
f:
	if u(k) <= u(f) {
		L = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + a5 - ad
	if l1+k == l2 {
		ah = k
		goto c
	}
	L = k
d:
	bf = ac + 1
	if bf != r {
		ac = bf
		f = L
		goto K
	}
	ah = L
	goto c
L:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a7 != a8 {
		goto O
	}
	K = 0
P:
	a9 = d + a4 + ad + K
	af = l1 + a4 + K
	if u(a6) <= u(af) {
		g = af
		s = a9
		goto M
	}
	ba = K + 4
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bb == bc {
		K = ba
		goto P
	}
	k = i(u(base.I32_ctz(bc^bb))>>3) + ba
	goto f
O:
	k = i(u(base.I32_ctz(a8^a7)) >> 3)
	goto f
}
func Fn65961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var cN, al, am, aE, aa, aF, cO, a4, a5, y, e, aG, cP, a6, a7, cQ i
	var ab, cR, cS, cT, cU, a8, a9, ba, z, h, an, ao, bb, cV, bc, bd i
	var be, bf, bg, c, g, A, k, cW, cX, ac, aH, bh, cY, cZ, bi, bj i
	var bk, bl, ap, bm, aI, bn, bo, bp, c0, aJ, c1, ad, bq, aq, br, bs i
	var bt, C, bu, bv, bw, bx, by, ae, D, c2, c3, bz, aK, E, c4, c5 i
	var bA, q, ar, bB, bC, bD, bE, bF, F, bG, bH, bI, bJ, bK, af, G i
	var c6, c7, bL, aL, J, c8, c9, bM, aM, bN, K, ag, da, db, bO, L i
	var aN, dc, dd, bP, as, ah, bQ, bR, aO, l, n, aP, bS, bT, aQ, aR i
	var aS, bU, bV, aT, bW, aU, bX, bY, bZ, at, N, au, b, aV, av, aw i
	var O, b0, o, d, b1, b2, b3, b4, ax, b5, aW, b6, b7, b8, P, b9 i
	var ay, ca, cb, cc, cd, Q, ce, cf, cg, ch, ci, ai, R, de, df, cj i
	var aX, S, dg, dh, ck, r, az, cl, cm, cn, co, cp, T, cq, cr, cs i
	var ct, cu, aj, U, di, dj, cv, aY, V, dk, dl, cw, aZ, cx, cy, cz i
	var W, ak, dm, dn, cA, X, a0, do, dp, cB, a1, f, cC, cD, aA, a2 i
	var Y, cE, Z, a3, dq, dr, cF, cG, aB, cH, cI, aC, cJ, cK, s, t i
	var w, x, cL, aD, cM i
	cN = m.G0
	al = cN - 16
	m.G0 = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(am+aE) {
		aD = 0
		goto c
	}
	aa = l3 - am
	if u(aE) < u(aa) {
		goto s
	}
	y = am
	e = aa
t:
	*I(p.Add(a, v(u(l1))+28)) = aa
	aG = *I(p.Add(a, v(u(l1))+16))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	a6 = i(1) << (uint(cP) % 32)
	if u(a6) < u(e-aG) {
		goto u
	}
	a7 = aG
v:
	cQ = *I(p.Add(a, v(u(l1))+24))
	if cQ != 0 {
		goto w
	}
	ab = a7
x:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
	cS = *I(p.Add(a, v(u(l1))+92))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	a8 = cS + i(u(cT*-1640531535)>>(uint(32-cU)%32))<<2
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ba = l7 + -1
	z = *I(p.Add(a, v(u(l1))+12))
	h = y + z
	an = *I(p.Add(a, v(u(l1))+8))
	ao = an + z
	bb = *I(p.Add(a, v(u(l1))+100))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	if u(l6) <= 4294967292 {
		goto y
	}
	aP = 0
	bS = ba
z:
	bT = e + 9
	aQ = -1
	aR = i(j(aQ<<(uint(cR+aQ)%32)) ^ j(aQ))
	aS = bb + e&aR<<3
	bU = aS + 4
	*I(p.Add(a, u(a8))) = e
	bV = 1
	if u(bV) < u(ab) {
		goto A
	}
	aT = bV
B:
	if u(a9) < u(aT) {
		s = bU
		t = aP
		w = bT
		x = aS
		goto a
	}
	bW = e - aR
	if u(e) < u(bW) {
		goto C
	}
	aU = bW
D:
	bX = 4
	bY = l4 + -3
	bZ = 0
	at = bZ
	N = bU
	au = aP
	b = a9
	aV = bS
	av = bZ
	aw = bT
	O = aS
	b0 = i(1) << (uint(cV) % 32)
E:
	if u(at) < u(av) {
		goto F
	}
	o = av
G:
	d = l3 + o
	b1 = o + b
	if u(b1) < u(z) {
		goto H
	}
	b2 = y + b + o
	if u(d) < u(bY) {
		goto I
	}
	W = d
	ak = b2
J:
	if u(l4+-1) <= u(W) {
		X = W
		a0 = ak
		goto e
	}
	dm = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	dn = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	if dm != dn {
		X = W
		a0 = ak
		goto e
	}
	cA = 2
	X = W + cA
	a0 = ak + cA
e:
	if u(l4) <= u(X) {
		cB = X
		goto K
	}
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	cB = X + base.B2i32(do == dp)
K:
	a1 = cB - d
f:
	f = a1 + o
	cC = y
L:
	if u(f) <= u(aV) {
		Y = au
		cE = aV
		Z = aw
		goto M
	}
	cD = l0 + au<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4))) = f
	*I(p.Add(a, u(cD))) = e + 3 - b
	if u(aw-b) < u(f) {
		goto N
	}
	aA = aw
O:
	a2 = au + 1
	if 4096 < u(f) {
		s = N
		t = a2
		w = aA
		x = O
		goto a
	}
	if l3+f == l4 {
		s = N
		t = a2
		w = aA
		x = O
		goto a
	}
	Y = a2
	cE = f
	Z = aA
M:
	a3 = bb + b&aR<<3
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC+b+f)), 0, 1))))
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	if u(dr) <= u(dq) {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = b
	if u(aU) < u(b) {
		goto Q
	}
	s = N
	t = Y
	w = Z
	x = al + 12
a:
	cL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = cL
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = cL
	*I(p.Add(a, v(u(l1))+28)) = w + -8
	aD = t
c:
	m.G0 = al + 16
	return aD
s:
	aF = aE
R:
	cO = Fn65935(m, l1, am+aF, l4, aa, 4, 1)
	a = m.M
	a4 = cO + aF
	if u(a4) < u(aa) {
		aF = a4
		goto R
	}
	a5 = *I(p.Add(a, v(u(l1))+4))
	y = a5
	e = l3 - a5
	goto t
u:
	a7 = e - a6
	goto v
w:
	ab = aG
	goto x
y:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	bd = 4095
	if u(bc) < u(bd) {
		goto S
	}
	be = bd
T:
	bf = l3 + 8
	bg = l4 + -3
	c = l3 + 4
	g = 0
	A = l6
	k = ba
U:
	if A != 3 {
		goto V
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ac = cW + -1
W:
	aH = e - ac
	bh = ac + -1
	if u(e-z) <= u(bh) {
		goto X
	}
	if u(aH) < u(ab) {
		l = g
		n = k
		goto b
	}
	cY = *I(p.Add(a, u(l3)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l3-ac)), 0, 4)))
	if cY != cZ {
		l = g
		n = k
		goto b
	}
	bi = 0 - ac
	bj = c + bi
	if u(c) < u(bg) {
		goto Y
	}
	K = c
	ag = bj
Z:
	if u(l4+-1) <= u(K) {
		L = K
		aN = ag
		goto g
	}
	da = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))))
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	if da != db {
		L = K
		aN = ag
		goto g
	}
	bO = 2
	L = K + bO
	aN = ag + bO
g:
	if u(l4) <= u(L) {
		bP = L
		goto aa
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	bP = L + base.B2i32(dc == dd)
aa:
	as = bP - c
d:
	ah = as + 4
	if u(ah) <= u(k) {
		l = g
		n = k
		goto b
	}
	bQ = l0 + g<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 4, 4))) = ah
	bR = 1
	*I(p.Add(a, u(bQ))) = A - l6 + bR
	aO = g + bR
	if u(be) < u(ah) {
		aD = aO
		goto c
	}
	if l3+ah == l4 {
		aD = aO
		goto c
	}
	l = aO
	n = ah
b:
	if A != l6+2 {
		g = l
		A = A + 1
		k = n
		goto U
	}
	aP = l
	bS = n
	goto z
S:
	be = bc
	goto T
V:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l5+A<<2)), 0, 4)))
	ac = cX
	goto W
ab:
	as = i(u(base.I32_ctz(bl^bk)) >> 3)
	goto d
X:
	if u(e-ab) <= u(bh) {
		l = g
		n = k
		goto b
	}
	if 4294967292 < u(aH-z) {
		l = g
		n = k
		goto b
	}
	c0 = *I(p.Add(a, u(l3)))
	aJ = an + aH
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if c0 != c1 {
		l = g
		n = k
		goto b
	}
	ad = aJ + 4
	bq = c + (ao - ad)
	if u(bq) < u(l4) {
		goto ac
	}
	aq = l4
ad:
	br = aq + -3
	if u(br) <= u(c) {
		ae = ad
		D = c
		goto h
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bs != bt {
		goto ae
	}
	cM = 8
	C = 0
af:
	bu = l3 + cM + C
	if u(br) <= u(bu) {
		goto ag
	}
	bv = C + 4
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+cM+C)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if bw == bx {
		C = bv
		goto af
	}
	q = i(u(base.I32_ctz(bx^bw))>>3) + bv
i:
	if ad+q != ao {
		bN = q
		goto ah
	}
	ar = c + q
	bB = l4 + -3
	if u(ar) < u(bB) {
		goto ai
	}
	af = h
	G = ar
aj:
	if u(l4+-1) <= u(G) {
		aL = af
		J = G
		goto j
	}
	c6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))))
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if c6 != c7 {
		aL = af
		J = G
		goto j
	}
	bL = 2
	aL = af + bL
	J = G + bL
j:
	if u(l4) <= u(J) {
		bM = J
		goto ak
	}
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	bM = J + base.B2i32(c8 == c9)
ak:
	aM = bM - ar
k:
	bN = aM + q
ah:
	as = bN
	goto d
Y:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bk != bl {
		goto ab
	}
	ap = 0
al:
	bm = bf + bi + ap
	aI = bf + ap
	if u(bg) <= u(aI) {
		K = aI
		ag = bm
		goto Z
	}
	bn = ap + 4
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if bo == bp {
		ap = bn
		goto al
	}
	as = i(u(base.I32_ctz(bp^bo))>>3) + bn
	goto d
ae:
	q = i(u(base.I32_ctz(bt^bs)) >> 3)
	goto i
h:
	if u(aq+-1) <= u(D) {
		aK = ae
		E = D
		goto l
	}
	c2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	c3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	if c2 != c3 {
		aK = ae
		E = D
		goto l
	}
	bz = 2
	aK = ae + bz
	E = D + bz
l:
	if u(aq) <= u(E) {
		bA = E
		goto am
	}
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	bA = E + base.B2i32(c4 == c5)
am:
	q = bA - c
	goto i
ac:
	aq = bq
	goto ad
ag:
	by = 4
	ae = ad + C + by
	D = c + C + by
	goto h
an:
	aM = i(u(base.I32_ctz(bD^bC)) >> 3)
	goto k
ai:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if bC != bD {
		goto an
	}
	bE = 4
	bF = c + q
	F = 0
ao:
	bG = bF + bE + F
	if u(bB) <= u(bG) {
		goto ap
	}
	bH = F + 4
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(h+bE+F)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	if bI == bJ {
		F = bH
		goto ao
	}
	aM = i(u(base.I32_ctz(bJ^bI))>>3) + bH
	goto k
ap:
	bK = 4
	af = h + F + bK
	G = bF + F + bK
	goto aj
A:
	aT = ab
	goto B
C:
	aU = 0
	goto D
aq:
	s = aB
	t = Y
	w = Z
	x = aC
	goto a
F:
	o = at
	goto G
ar:
	a1 = i(u(base.I32_ctz(b4^b3)) >> 3)
	goto f
H:
	P = an + b + o
	b9 = d + (ao - P)
	if u(b9) < u(l4) {
		goto as
	}
	ay = l4
at:
	ca = ay + -3
	if u(ca) <= u(d) {
		ai = P
		R = d
		goto m
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if cb != cc {
		goto au
	}
	cd = 4
	Q = 0
av:
	ce = d + cd + Q
	if u(ca) <= u(ce) {
		goto aw
	}
	cf = Q + 4
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(P+cd+Q)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	if cg == ch {
		Q = cf
		goto av
	}
	r = i(u(base.I32_ctz(ch^cg))>>3) + cf
n:
	if P+r != ao {
		cx = r
		goto ax
	}
	az = d + r
	cl = l4 + -3
	if u(az) < u(cl) {
		goto ay
	}
	aj = h
	U = az
az:
	if u(l4+-1) <= u(U) {
		aY = aj
		V = U
		goto o
	}
	di = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	dj = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	if di != dj {
		aY = aj
		V = U
		goto o
	}
	cv = 2
	aY = aj + cv
	V = U + cv
o:
	if u(l4) <= u(V) {
		cw = V
		goto aA
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	cw = V + base.B2i32(dk == dl)
aA:
	aZ = cw - az
p:
	cx = aZ + r
ax:
	cy = cx + o
	if u(cy+b) < u(z) {
		goto aB
	}
	cz = y
aC:
	f = cy
	cC = cz
	goto L
I:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b3 != b4 {
		goto ar
	}
	ax = 0
aD:
	b5 = y + bX + b1 + ax
	aW = l3 + bX + o + ax
	if u(bY) <= u(aW) {
		W = aW
		ak = b5
		goto J
	}
	b6 = ax + 4
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if b7 == b8 {
		ax = b6
		goto aD
	}
	a1 = i(u(base.I32_ctz(b8^b7))>>3) + b6
	goto f
au:
	r = i(u(base.I32_ctz(cc^cb)) >> 3)
	goto n
m:
	if u(ay+-1) <= u(R) {
		aX = ai
		S = R
		goto q
	}
	de = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	df = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if de != df {
		aX = ai
		S = R
		goto q
	}
	cj = 2
	aX = ai + cj
	S = R + cj
q:
	if u(ay) <= u(S) {
		ck = S
		goto aE
	}
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	ck = S + base.B2i32(dg == dh)
aE:
	r = ck - d
	goto n
as:
	ay = b9
	goto at
aw:
	ci = 4
	ai = P + Q + ci
	R = d + Q + ci
	goto m
aF:
	aZ = i(u(base.I32_ctz(cn^cm)) >> 3)
	goto p
ay:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if cm != cn {
		goto aF
	}
	co = 4
	cp = d + r
	T = 0
aG:
	cq = cp + co + T
	if u(cl) <= u(cq) {
		goto aH
	}
	cr = T + 4
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(h+co+T)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 4)))
	if cs == ct {
		T = cr
		goto aG
	}
	aZ = i(u(base.I32_ctz(ct^cs))>>3) + cr
	goto p
aH:
	cu = 4
	aj = h + T + cu
	U = cp + T + cu
	goto az
aB:
	cz = an
	goto aC
N:
	aA = f + b
	goto O
r:
	cJ = b0 + -1
	if cJ == 0 {
		s = aB
		t = Y
		w = Z
		x = aC
		goto a
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	if u(aT) <= u(cK) {
		at = cG
		N = aB
		au = Y
		b = cK
		aV = cE
		av = cI
		aw = Z
		O = aC
		b0 = cJ
		goto E
	}
	goto aq
Q:
	cF = a3 + 4
	cG = f
	aB = N
	cH = cF
	cI = av
	aC = cF
	goto r
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = b
	if !(u(b) <= u(aU)) {
		cG = at
		aB = a3
		cH = a3
		cI = f
		aC = O
		goto r
	}
	s = al + 12
	t = Y
	w = Z
	x = O
	goto a
}
func Fn66482(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, P, c, Q, R, S, s, l, t, w, T, V, W, x, y, X i
	var e, Y, Z, n, aa, ab, f, ac, ad, d, ae, af, ag, ah, ai, aj i
	var ak, al, am, z, A, an, C, h, D, ao, ap, aq, ar, as, o, at i
	var au, av, aw, ax, E, ay, az, aA, aB, F, G, aC, H, J, g, aD i
	var aE, aF, aG, q, K, L, aH, aI, N, aJ, aK, aL, aM, O i
	var aN j
	_, _, _, _ = ar, aw, ay, aL
	r = 0
	P = m.G0
	c = P - 304
	m.G0 = c
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(23992784), 4)))))
	if Q == 221 {
		goto h
	}
	Fn66483(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
h:
	if l0 == 0 {
		O = r
		goto d
	}
	S = 23992616
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = S
	s = 0
	*B(p.Add(a, v(u(c))+296)) = b(s)
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(23992616), 4)))))
	if l&1 != 0 {
		goto i
	}
	t = 0
	w = 1
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(23992616), 4))), base.Ui32(l), base.Ui32(l|w)))
	if T&w == t {
		goto j
	}
i:
	Fn66496(m, 23992616)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
j:
	if u(l0) < 4294967280 {
		goto k
	}
	*I(p.Add(a, v(u(c))+4)) = 41282
	*I(p.Add(a, u(c))) = 544480
	Fn66502(m, 3, 517768, 437, 195844, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
d:
	m.G0 = c + 304
	return O
l:
	O = d + 16
	goto d
a:
	aK = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn66478(m, c+296)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto c
k:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 23992772, 4)))
	y = l0 + x + 15
	if u(l0+16) <= u(y) {
		goto m
	}
	*I(p.Add(a, v(u(c))+20)) = 41282
	*I(p.Add(a, v(u(c))+16)) = 544480
	Fn66502(m, 3, 517768, 437, 195844, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	e = y & (0 - x)
e:
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 23992776, 4)))
	n = Fn66479(m, e, Z, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, k[52]))
	if ab < n {
		goto f
	}
	f = 23992620
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if n <= ac {
		goto o
	}
	*I(p.Add(a, v(u(c))+68)) = 1465544
	*I(p.Add(a, v(u(c))+64)) = 135990
	Fn66502(m, 3, 517768, 453, 195844, c+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	E = 0
	ay = 23992616
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(23992616), 4)))))
	aA = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, E, i(23992616), 4))), base.Ui32(az&2)))
	if !(u(aA) < 8) {
		Fn66506(m, 23992616, 0)
		a = m.M
	}
	aB = *I(p.Add(a, k[53]))
	F = aB << 4
	G = e + -1 + F
	if u(e) <= u(G) {
		goto p
	}
	*I(p.Add(a, v(u(c))+36)) = 41282
	*I(p.Add(a, v(u(c))+32)) = 544480
	Fn66502(m, 3, 517768, 437, 195844, c+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
q:
	Fn66484(m, 23992620, d, c+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = *I(p.Add(a, k[54]))
	A = z + e
	if u(z) <= u(A) {
		goto r
	}
	*I(p.Add(a, v(u(c))+84)) = 41282
	*I(p.Add(a, v(u(c))+80)) = 544480
	Fn66502(m, 3, 517768, 437, 195844, c+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
o:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f+(n+-1)<<2)), 20, 4)))
	if d == 0 {
		goto f
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ae^d == -1283669654 {
		goto s
	}
	*I(p.Add(a, v(u(c))+164)) = 1465597
	*I(p.Add(a, v(u(c))+160)) = 1426030
	Fn66502(m, 3, 517768, 458, 195844, c+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if ag == 23992616 {
		goto t
	}
	*I(p.Add(a, v(u(c))+148)) = 1465569
	*I(p.Add(a, v(u(c))+144)) = 540280
	Fn66502(m, 3, 517768, 459, 195844, c+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
t:
	if f == 23992620 {
		goto g
	}
	if u(f) < u(d) {
		goto u
	}
	*I(p.Add(a, v(u(c))+132)) = 62742
	*I(p.Add(a, v(u(c))+128)) = 56644
	Fn66502(m, 3, 517768, 461, 195844, c+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
g:
	al = *I(p.Add(a, u(d)))
	if u(al) < u(e) {
		f = d
		goto n
	}
	goto q
u:
	aj = *I(p.Add(a, u(f)))
	if u(f+aj) < u(d) {
		goto g
	}
	*I(p.Add(a, v(u(c))+116)) = 62761
	*I(p.Add(a, v(u(c))+112)) = 1414570
	Fn66502(m, 3, 517768, 464, 195844, c+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
r:
	C = *I(p.Add(a, u(d)))
	if u(C) < u(A) {
		goto v
	}
	h = d + e
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = C - e
	D = 23992616
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = D
	*I(p.Add(a, v(u(h))+4)) = h ^ 1283669653
	*I(p.Add(a, u(d))) = e
	Fn66477(m, h+16, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
v:
	*I(p.Add(a, v(u(d))+4)) = d ^ 1283669653
	ap = *I(p.Add(a, v(u(d))+8))
	if ap == 23992616 {
		goto w
	}
	*I(p.Add(a, v(u(c))+100)) = 9359917
	*I(p.Add(a, v(u(c))+96)) = 540308
	Fn66502(m, 3, 517768, 607, 195844, c+96)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
w:
	ar = 0
	as = *I(p.Add(a, k[55]))
	*I(p.Add(a, k[55])) = as + 1
	o = *I(p.Add(a, v(u(c))+300))
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	au = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(at&2)))
	if !(u(au) < 8) {
		Fn66506(m, o, 0)
		a = m.M
	}
	av = 1
	*B(p.Add(a, v(u(c))+296)) = b(av)
	aw = Fn66478(m, c+296)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto l
p:
	H = 0
	J = G & (H - F)
	g = Fn7882(m, H, J, 3, 34, -1, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if g != -1 {
		goto x
	}
	aE = m.G4
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	*I(p.Add(a, v(u(c))+48)) = aF
	Fn66502(m, 3, 517768, 569, 496093, c+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
x:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992616), 4)))))
	if q&1 != 0 {
		goto y
	}
	K = 0
	L = 1
	aH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(23992616), 4))), base.Ui32(q), base.Ui32(q|L)))
	if aH&L == K {
		goto z
	}
y:
	Fn66496(m, 23992616)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
z:
	N = 23992616
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = N
	*I(p.Add(a, u(g))) = J
	*I(p.Add(a, v(u(g))+4)) = g ^ 1283669653
	Fn66477(m, g+16, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
	goto e
}
