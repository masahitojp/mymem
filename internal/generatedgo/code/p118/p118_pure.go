package p118

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p117"
	"sync/atomic"
	p "unsafe"
)

func Fn13273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, L, N, O, P, Q, R, S, f, T, A, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, C, av, aw, ax, l, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, D, aK, aL, aM, aN, aO, n i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, o, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, q, bc, bd, be, bf, bg, bh, bi i
	var bj, bk, E, bl, bm, bn, bo, bp, bq, br, r, bs, bt, bu, bv, bw i
	var bx, by, bz, bA, bB, s, bC, bD, bE, F, bF, bG, bH, bI, bJ, t i
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, w, bX, bY i
	var bZ, b0, b1, b2, b3, b4, b5, h, b6, G, b7, b8, x, b9, ca, cb i
	var cc, cd, ce, cf, y, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq i
	var cr, H, cs, ct, cu, cv, cw, cx, cy, g, cz, cA, z, cB, cC, cD i
	var e i
	var cE, cF, cG j
	var cH, cI d
	K = m.G0
	c = K - 768
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 84, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto s
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if Q != 245 {
		goto g
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 168, 4)))
	f = m.T0[S].(func(*base.Module, i) i)(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 14 < u(f) {
		goto h
	}
	A = i(1) << (uint(f) % 32)
	if A&782 != 0 {
		goto t
	}
	if A&23680 == 0 {
		goto h
	}
	if 14 < u(f) {
		goto d
	}
	if i(1)<<(uint(f)%32)&21632 != 0 {
		goto u
	}
	if f != 11 {
		goto d
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 236, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
v:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if q == 0 {
		goto w
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	be = bc & (bd ^ -1)
	*B(p.Add(a, u(q))) = b(be)
i:
	bh = *I(p.Add(a, u(l1)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 44, 4)))
	bj = m.T0[bi].(func(*base.Module, i, i, i) i)(m, l1, c, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = bj
b:
	m.G0 = c + 768
	return e
e:
	cz = i(*B(p.Add(a, v(u(c))+24)))
	if cz != 1 {
		e = g
		goto b
	}
	cA = i(*B(p.Add(a, v(u(c))+4)))
	if cA&1 != 0 {
		e = g
		goto b
	}
	z = *I(p.Add(a, u(c)))
	if z == 0 {
		e = g
		goto b
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 4, 4)))
	m.T0[cC].(func(*base.Module, i))(m, z)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e = g
	goto b
c:
	cx = Fn13798(m, l1, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e = cx
	goto b
g:
	h = *I(p.Add(a, v(u(l0))+44))
	b6 = i(*B(p.Add(a, v(u(l0))+40)))
	if b6 != 0 {
		goto x
	}
	G = 766
	*I(p.Add(a, v(u(l0))+36)) = G
	*I(p.Add(a, v(u(l0))+28)) = G
	*I(p.Add(a, v(u(l0))+24)) = c
x:
	*I(p.Add(a, v(u(l0))+32)) = h
	b7 = *I(p.Add(a, u(l0)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 144, 4)))
	x = m.T0[b8].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = m.G1
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca+384)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 8964, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 72, 4)))
	if cd == 3 {
		e = 7
		goto b
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if ce != 1 {
		goto y
	}
	cf = i(*B(p.Add(a, v(u(l0))+40)))
	if cf != 0 {
		goto z
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
	*J(p.Add(a, v(u(l0))+24)) = 0
z:
	*I(p.Add(a, v(u(l0))+32)) = h
	goto c
h:
	switch f + -245 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	if f&-2 != 4 {
		goto g
	}
	bT = *I(p.Add(a, u(l0)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 128, 4)))
	cI = m.T0[bU].(func(*base.Module, i) d)(m, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bW == 1 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if w == 0 {
		goto C
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	bZ = bX & (bY ^ -1)
	*B(p.Add(a, u(w))) = b(bZ)
j:
	b2 = *I(p.Add(a, u(l1)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 28, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, d) i)(m, l1, cI)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	e = b4
	goto b
s:
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 84, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	if at != 1 {
		goto D
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 128, 4)))
	cH = m.T0[av].(func(*base.Module, i) d)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if ax == 1 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l == 0 {
		goto E
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	aA = ay & (az ^ -1)
	*B(p.Add(a, u(l))) = b(aA)
k:
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 28, 4)))
	aF = m.T0[aE].(func(*base.Module, i, d) i)(m, l1, cH)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		e = aF
		goto b
	}
a:
	return 0
t:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 132, 4)))
	cE = m.T0[ae].(func(*base.Module, i) j)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if ag == 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if k == 0 {
		goto F
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	aj = ah & (ai ^ -1)
	*B(p.Add(a, u(k))) = b(aj)
l:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, j, i) i)(m, l1, cE, am)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = ap
	goto b
d:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(ac)
	goto c
u:
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 232, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, l0, c, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto v
	}
	goto d
F:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if ak != 1 {
		goto l
	}
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(al)
	goto l
D:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 84, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 4 {
		goto G
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = D
	*I(p.Add(a, v(u(c))+8)) = 9
	*B(p.Add(a, v(u(c))+12)) = b(D)
	*J(p.Add(a, u(c))) = 1
	*I(p.Add(a, v(u(c))+16)) = c + 20
	aK = *I(p.Add(a, u(l0)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 152, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if aO == 1 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if n == 0 {
		goto H
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	aR = aP & (aQ ^ -1)
	*B(p.Add(a, u(n))) = b(aR)
m:
	aU = *I(p.Add(a, u(l1)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i) i)(m, l1, aM)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = aW
	goto b
E:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aB != 1 {
		goto k
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(aC)
	goto k
G:
	aY = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 132, 4)))
	cF = m.T0[aZ].(func(*base.Module, i) j)(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if a1 == 1 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if o == 0 {
		goto I
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	a4 = a2 & (a3 ^ -1)
	*B(p.Add(a, u(o))) = b(a4)
n:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	a8 = *I(p.Add(a, u(l1)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 32, 4)))
	ba = m.T0[a9].(func(*base.Module, i, j, i) i)(m, l1, cF, a7)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = ba
	goto b
H:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aS != 1 {
		goto m
	}
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(aT)
	goto m
I:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if a5 != 1 {
		goto n
	}
	a6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(a6)
	goto n
w:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if bf != 1 {
		goto i
	}
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(bg)
	goto i
B:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = F
	*I(p.Add(a, v(u(c))+8)) = 9
	*B(p.Add(a, v(u(c))+12)) = b(F)
	*J(p.Add(a, u(c))) = 1
	*I(p.Add(a, v(u(c))+16)) = c + 20
	bF = *I(p.Add(a, u(l0)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 152, 4)))
	bH = m.T0[bG].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bJ == 1 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if t == 0 {
		goto J
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	bM = bK & (bL ^ -1)
	*B(p.Add(a, u(t))) = b(bM)
o:
	bP = *I(p.Add(a, u(l1)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 40, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i) i)(m, l1, bH)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = bR
	goto b
A:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(E)
	*B(p.Add(a, v(u(c))+4)) = b(E)
	*I(p.Add(a, u(c))) = 0
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 160, 4)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto p
	}
	if bn != 0 {
		g = 7
		goto e
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bp != 1 {
		goto K
	}
	bq = Fn13797(m, l1)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		g = bq
		goto e
	}
p:
	bz = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if bA != 1 {
		goto f
	}
	bB = i(*B(p.Add(a, v(u(c))+4)))
	if bB&1 != 0 {
		goto f
	}
	s = *I(p.Add(a, u(c)))
	if s == 0 {
		goto f
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	m.T0[bD].(func(*base.Module, i))(m, s)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
f:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto a
K:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if r == 0 {
		goto L
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	bu = bs & (bt ^ -1)
	*B(p.Add(a, u(r))) = b(bu)
q:
	bx = Fn11014(m, l1, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto p
	}
	g = bx
	goto e
L:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if bv != 1 {
		goto q
	}
	bw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(bw)
	goto q
J:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if bN != 1 {
		goto o
	}
	bO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(bO)
	goto o
C:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if b0 != 1 {
		goto j
	}
	b1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(b1)
	goto j
y:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if y == 0 {
		goto M
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	ci = cg & (ch ^ -1)
	*B(p.Add(a, u(y))) = b(ci)
r:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	cm = *I(p.Add(a, u(x)))
	cn = *I(p.Add(a, u(l1)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 168, 4)))
	cp = m.T0[co].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 245 {
		H = h
		goto N
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	H = cr
N:
	cs = *I(p.Add(a, u(l1)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 24, 4)))
	cu = m.T0[ct].(func(*base.Module, i, i, i, i) i)(m, l1, cm, cl, H)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = i(*B(p.Add(a, v(u(l0))+40)))
	if cw != 0 {
		goto O
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
	*J(p.Add(a, v(u(l0))+24)) = 0
O:
	*I(p.Add(a, v(u(l0))+32)) = h
	e = cu
	goto b
M:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if cj != 1 {
		goto r
	}
	ck = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(ck)
	goto r
}
func Fn15287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, c, ab, s, r, ac, l, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, ad, ae, aO, aP, aQ, aR, aS, t, d, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, af, ag, ah, bn, e, bo, bp, y i
	var ai, bq, z, aj, g, ak, A, br, bs, bt, al, n, bu, C, D, bv i
	var bw, E, am, w, an, F, ao, G, bx, H, K, by, L, N, bz, bA i
	var bB, bC, bD, bE, bF, ap, aq, ar, bG, bH, bI, bJ, bK, f, bL, bM i
	var O, as, bN, P, at, h, au, Q, bO, bP, bQ, av, o, bR, R, T i
	var bS, bT, U, aw, x, ax, V, ay, W, bU, X, Y, bV, Z, aa, bW i
	var bX, bY, bZ, b0, b1, b2, az, aA, aB, b3, b4, b5, b6, b7, b8, q i
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, aC, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, cr, cs, ct i
	var cu, cv, cw, cx, cy, cz j
	_, _, _, _, _, _ = bG, bJ, b3, b6, cg, ci
	aD = m.G0
	c = aD - 128
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*J(p.Add(a, u(l1))) = 0
	ac = l1 + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = 0
	if l < 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = l
	*I(p.Add(a, v(u(c))+96)) = ab
	*I(p.Add(a, v(u(c))+92)) = s
n:
	Fn15199(m, c+104, c+92)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto o
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 103, 1))))
	if -1 < aK {
		goto p
	}
	aL = *I(p.Add(a, v(u(c))+92))
	aM = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
p:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 115, 1))))
	if ad < 0 {
		goto q
	}
	ae = ad
r:
	if ae != 0 {
		goto s
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))) = b(aP)
b:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 1))))
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))))
	if -1 < co {
		goto t
	}
	cp = *I(p.Add(a, v(u(c))+116))
	cq = *I(p.Add(a, v(u(c))+124))
	Fn9018(m, cp, cq&2147483647)
	a = m.M
t:
	cr = i(*S(p.Add(a, v(u(c))+115)))
	if -1 < cr {
		goto u
	}
	cs = *I(p.Add(a, v(u(c))+104))
	ct = *I(p.Add(a, v(u(c))+112))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
u:
	if -1 < l {
		goto v
	}
	Fn9018(m, s, l&2147483647)
	a = m.M
v:
	m.G0 = c + 128
	return cn & 1
w:
	ci = Fn9629(m, e)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto f
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	cl = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 1))) = b(cl)
	goto b
x:
	cg = Fn9629(m, f)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto f
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4))) = 0
	*I(p.Add(a, u(aC))) = 17903322
	goto b
c:
	cf = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < l {
		goto y
	}
	Fn9018(m, s, l&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
f:
	return 0
m:
	Fn7948(m, c+92, s, ab)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	goto n
o:
	aG = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 103, 1))))
	if -1 < aH {
		goto z
	}
	aI = *I(p.Add(a, v(u(c))+92))
	aJ = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto c
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4260, 4)))
	t = c + 116
	d = Fn15510(m, c+52, c+104, t)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15660(m, c+90, aS, d, 17821784, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto A
	}
	a5 = i(*B(p.Add(a, v(u(c))+90)))
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < a6 {
		goto B
	}
	a7 = *I(p.Add(a, v(u(d))+24))
	a8 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
B:
	a9 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < a9 {
		goto C
	}
	ba = *I(p.Add(a, v(u(d))+12))
	bb = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
C:
	bc = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bc {
		goto D
	}
	bd = *I(p.Add(a, u(d)))
	be = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bd, be&2147483647)
	a = m.M
D:
	if a5 != 1 {
		goto b
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818920, 1))))
	if bf != 1 {
		goto E
	}
	bg = 0
	bh = *I(p.Add(a, base.MemoryEA(m, 0, 17821784, 4)))
	bi = i(*S(p.Add(a, base.MemoryEA(m, 0, 17821795, 1))))
	bj = *I(p.Add(a, v(u(c))+104))
	bk = i(*S(p.Add(a, v(u(c))+115)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))))
	if bm < bg {
		goto F
	}
	af = t
G:
	*I(p.Add(a, v(u(c))+20)) = af
	if bk < 0 {
		goto H
	}
	ag = c + 104
I:
	*I(p.Add(a, v(u(c))+16)) = ag
	if bi < 0 {
		goto J
	}
	ah = 17821784
K:
	*I(p.Add(a, v(u(c))+24)) = ah
	Fn52178(m, 3880, 0, c+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	e = Fn9626(m, c+52)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = 0
	ai = Fn64572(m, bp, 65536, y, y)
	a = m.M
	if ai == y {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1
L:
	bq = *I(p.Add(a, u(e)))
	z = 0
	aj = Fn64572(m, bq, 2, z, z)
	a = m.M
	if aj == z {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 13361
M:
	g = 0
N:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[0]))), 0, 1))))
	if ak == 47 {
		goto g
	}
	if ak == 92 {
		goto g
	}
	g = g + -1
	goto N
q:
	ae = aN
	goto r
a:
	b8 = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = c + 104
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 23, 1))))
	if -1 < b9 {
		goto O
	}
	ca = *I(p.Add(a, v(u(q))+12))
	cb = *I(p.Add(a, v(u(q))+20))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
O:
	cc = i(*S(p.Add(a, v(u(q))+11)))
	if -1 < cc {
		goto P
	}
	cd = *I(p.Add(a, u(q)))
	ce = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto c
A:
	aV = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < aW {
		goto Q
	}
	aX = *I(p.Add(a, v(u(d))+24))
	aY = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
Q:
	aZ = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < aZ {
		goto R
	}
	a0 = *I(p.Add(a, v(u(d))+12))
	a1 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
R:
	a2 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < a2 {
		goto S
	}
	a3 = *I(p.Add(a, u(d)))
	a4 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
E:
	f = Fn9626(m, c+52)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = 0
	as = Fn64572(m, bM, 65536, O, O)
	a = m.M
	if as == O {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 2
T:
	bN = *I(p.Add(a, u(f)))
	P = 0
	at = Fn64572(m, bN, 2, P, P)
	a = m.M
	if at == P {
		goto U
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 13502
U:
	h = 0
V:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[0]))), 0, 1))))
	if au == 47 {
		goto h
	}
	if au == 92 {
		goto h
	}
	h = h + -1
	goto V
F:
	af = bl
	goto G
H:
	ag = bj
	goto I
J:
	ah = bh
	goto K
g:
	A = 0
	if g != -12 {
		n = A
		goto d
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 1))))
	if br != 112 {
		n = A
		goto d
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[2]))), 0, 1))))
	if bs != 108 {
		n = A
		goto d
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 1))))
	if bt == 95 {
		goto W
	}
	al = 0
X:
	n = al
d:
	if n == 0 {
		goto i
	}
	bu = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, bu, 512, C, C)
	a = m.M
	if D == C {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = n
	bv = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = bv
i:
	bw = *I(p.Add(a, u(e)))
	E = 0
	am = Fn64572(m, bw, 128, E, E)
	a = m.M
	if am == E {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 7281
Y:
	w = 42
Z:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[4]))), 0, 1))))
	if an == 47 {
		goto j
	}
	if an == 92 {
		goto j
	}
	F = -1
	ao = w + F
	if ao != F {
		w = ao
		goto Z
	}
	G = F
aa:
	bx = *I(p.Add(a, u(e)))
	H = 0
	K = Fn64572(m, bx, 64, H, H)
	a = m.M
	if K == H {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 41 - G
	*I(p.Add(a, u(K))) = G + 510793
ab:
	by = *I(p.Add(a, u(e)))
	L = 0
	N = Fn64572(m, by, 256, L, L)
	a = m.M
	if N == L {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 10
	*I(p.Add(a, u(N))) = 1466707
ac:
	bz = 0
	bA = *I(p.Add(a, k[5]))
	bB = i(*S(p.Add(a, k[6])))
	bC = *I(p.Add(a, v(u(c))+104))
	bD = i(*S(p.Add(a, v(u(c))+115)))
	bE = *I(p.Add(a, v(u(c))+116))
	bF = i(*S(p.Add(a, v(u(c))+127)))
	if bF < bz {
		goto ad
	}
	ap = t
ae:
	*I(p.Add(a, v(u(c))+4)) = ap
	if bD < 0 {
		goto af
	}
	aq = c + 104
ag:
	*I(p.Add(a, u(c))) = aq
	if bB < 0 {
		goto ah
	}
	ar = 17821784
ai:
	*I(p.Add(a, v(u(c))+8)) = ar
	bG = Fn9627(m, e, 13361, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto aj
	}
	goto w
W:
	al = 305676
	goto X
aj:
	bI = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn9629(m, e)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
j:
	G = w
	goto aa
ad:
	ap = bE
	goto ae
af:
	aq = bC
	goto ag
ah:
	ar = bA
	goto ai
h:
	Q = 0
	if h != -12 {
		o = Q
		goto e
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[1]))), 0, 1))))
	if bO != 112 {
		o = Q
		goto e
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 1))))
	if bP != 108 {
		o = Q
		goto e
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[3]))), 0, 1))))
	if bQ == 95 {
		goto ak
	}
	av = 0
al:
	o = av
e:
	if o == 0 {
		goto k
	}
	bR = *I(p.Add(a, u(f)))
	R = 0
	T = Fn64572(m, bR, 512, R, R)
	a = m.M
	if T == R {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = o
	bS = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = bS
k:
	bT = *I(p.Add(a, u(f)))
	U = 0
	aw = Fn64572(m, bT, 128, U, U)
	a = m.M
	if aw == U {
		goto am
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 7287
am:
	x = 42
an:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[4]))), 0, 1))))
	if ax == 47 {
		goto l
	}
	if ax == 92 {
		goto l
	}
	V = -1
	ay = x + V
	if ay != V {
		x = ay
		goto an
	}
	W = V
ao:
	bU = *I(p.Add(a, u(f)))
	X = 0
	Y = Fn64572(m, bU, 64, X, X)
	a = m.M
	if Y == X {
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 41 - W
	*I(p.Add(a, u(Y))) = W + 510793
ap:
	bV = *I(p.Add(a, u(f)))
	Z = 0
	aa = Fn64572(m, bV, 256, Z, Z)
	a = m.M
	if aa == Z {
		goto aq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 10
	*I(p.Add(a, u(aa))) = 1466707
aq:
	bW = 0
	bX = *I(p.Add(a, base.MemoryEA(m, 0, 17821784, 4)))
	bY = i(*S(p.Add(a, base.MemoryEA(m, 0, 17821795, 1))))
	bZ = *I(p.Add(a, v(u(c))+104))
	b0 = i(*S(p.Add(a, v(u(c))+115)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))))
	if b2 < bW {
		goto ar
	}
	az = t
as:
	*I(p.Add(a, v(u(c))+36)) = az
	if b0 < 0 {
		goto at
	}
	aA = c + 104
au:
	*I(p.Add(a, v(u(c))+32)) = aA
	if bY < 0 {
		goto av
	}
	aB = 17821784
aw:
	*I(p.Add(a, v(u(c))+40)) = aB
	b3 = Fn9627(m, f, 13502, c+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto ax
	}
	goto x
ak:
	av = 305676
	goto al
ax:
	b5 = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = Fn9629(m, f)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
l:
	W = x
	goto ao
ar:
	az = b1
	goto as
at:
	aA = bZ
	goto au
av:
	aB = bX
	goto aw
}
func Fn16142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, aM, c, E, aN, W, X, aO, aP, aQ, aR, aS, Y, Z, aa, aT i
	var ab, aU, aV, aW, aX, aY, aZ, a0, l, a1, ac, a2, a3, a4, f, a5 i
	var F, a6, a7, ad, ae, a8, af, G, ag, a9, ah, ai, ba, aj, K, ak i
	var bb, al, am, bc, an, ao, bd, be, g, bf, ap, r, e, s, d, bg i
	var bh, bi, t, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var w, bw, bx, by, o, bz, aq, bA, bB, L, ar, as, at, au, bC, av i
	var bD, N, aw, bE, bF, ax, bG, ay, bH, q, az, bI, aA, bJ, bK, bL i
	var bM, bN, bO, bP, bQ, aB, aC, bR, bS, bT, bU, O, aD, bV, aE, x i
	var aF, bW, P, aG, bX, aH, y, aI, bY, bZ, z, b0, Q, b1, b2, b3 i
	var n, b4, b5, b6, aJ, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aK i
	var A, ch, ci, C, cj, ck, cl, cm, R, cn, co, cp, aL, D, cq, cr i
	var T, cs, ct, cu, U, cv, cw, cx, cy j
	_, _, _, _ = aN, bn, bt, bR
	V = l4
	aM = m.G0
	c = aM - 12080
	m.G0 = c
	E = 0
l:
	aN = Fn12388(m, c+64+E)
	a = m.M
	W = E + 1200
	if W != 12000 {
		E = W
		goto l
	}
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = X
	*I(p.Add(a, v(u(c))+48)) = c + 52
	T = 0
	*J(p.Add(a, v(u(c))+52)) = T
	*J(p.Add(a, v(u(c))+40)) = T
	aO = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = X
	*J(p.Add(a, v(u(c))+24)) = T
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aQ = *I(p.Add(a, u(l1)))
	aR = Fn16128(m, l0, aP, aQ, V)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	if aR != 0 {
		R = 1
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4)))
	Z = 1
	*I(p.Add(a, v(u(l0))+1640)) = Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	*I(p.Add(a, v(u(l0))+v(k[7]))) = Z
	aT = 0
	*B(p.Add(a, v(u(c))+20)) = b(aT)
	*I(p.Add(a, v(u(c))+16)) = 2
	*I(p.Add(a, v(u(c))+12)) = l0
	ab = Fn16234(m, l0, c+64, c+39)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ab == 0 {
		goto m
	}
	C = base.B2i32(ab != 1)
f:
	*I(p.Add(a, v(u(l0))+1640)) = Y
	if aa != 2 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+v(k[7]))) = 2
n:
	cj = i(*B(p.Add(a, v(u(c))+20)))
	if cj != 1 {
		R = C
		goto e
	}
	*I(p.Add(a, u(c))) = 9969724
	ck = *I(p.Add(a, v(u(c))+12))
	Fn15035(m, ck+776, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto o
	}
	R = C
e:
	cn = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < cn {
		goto p
	}
	co = *I(p.Add(a, v(u(c))+24))
	cp = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, co, cp&2147483647)
	a = m.M
p:
	aL = c + 48
	D = *I(p.Add(a, v(u(c))+52))
	if D == 0 {
		goto q
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn15163(m, aL, cq)
	a = m.M
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn15163(m, aL, cr)
	a = m.M
	Fn9018(m, D, 20)
	a = m.M
q:
	m.G0 = c + 12080
	return R
c:
	C = 1
	goto f
d:
	cd = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ce {
		goto r
	}
	cf = *I(p.Add(a, v(u(c))+24))
	cg = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
r:
	aK = c + 48
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if A == 0 {
		goto s
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn15163(m, aK, ch)
	a = m.M
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	Fn15163(m, aK, ci)
	a = m.M
	Fn9018(m, A, 20)
	a = m.M
s:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
t:
	return 0
a:
	b8 = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = Y
	if aa != 2 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
u:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if b9 != 1 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12076, 4))) = 9969724
	ca = *I(p.Add(a, v(u(c))+12))
	Fn15035(m, ca+776, c+12076)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto w
	}
v:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto d
m:
	aV = Fn15792(m, c+12, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto x
	}
	Fn16220(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
x:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aZ = *I(p.Add(a, v(u(l1))+8))
	a0 = *I(p.Add(a, u(l1)))
	l = Fn15790(m, aZ, a0, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if l != 0 {
		goto y
	}
	ac = 0
	Fn52178(m, 1133, ac, ac)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn16220(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
y:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 126, 1))))
	f = Fn28187(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = f
	if f == 0 {
		goto c
	}
	F = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	ct = *J(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = ct
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = a6
	cu = *J(p.Add(a, v(u(l))+68))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8))) = cu
	a7 = *I(p.Add(a, v(u(l0))+12))
	ad = Fn9478(m, F)
	a = m.M
	ae = Fn52155(m, a7, F, ad)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, u(f))) = ae
	if ae != 0 {
		goto z
	}
	af = 0
A:
	*I(p.Add(a, v(u(f))+4)) = af
	G = *I(p.Add(a, v(u(c))+60))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	a9 = *I(p.Add(a, v(u(l0))+12))
	ah = Fn9478(m, ag)
	a = m.M
	ai = Fn52155(m, a9, ag, ah)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, v(u(G))+8)) = ai
	if ai != 0 {
		goto B
	}
	aj = 0
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4))) = aj
	K = *I(p.Add(a, v(u(c))+60))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	bb = *I(p.Add(a, v(u(l0))+12))
	al = Fn9478(m, ak)
	a = m.M
	am = Fn52155(m, bb, ak, al)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, v(u(K))+72)) = am
	an = 0
	if am != 0 {
		goto D
	}
	ao = an
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 76, 4))) = ao
	bd = *I(p.Add(a, v(u(c))+60))
	Fn15942(m, bd+72)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 84, 4))) = aO
	*I(p.Add(a, v(u(g))+80)) = l2
	*I(p.Add(a, v(u(g))+16)) = l3
	if l3 == 0 {
		ap = an
		goto F
	}
	bf = Fn9478(m, l3)
	a = m.M
	ap = bf
F:
	*I(p.Add(a, v(u(g))+20)) = ap
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4))) = r
	e = 0
	*B(p.Add(a, v(u(g))+26)) = b(e)
	*B(p.Add(a, v(u(g))+25)) = b(V)
	*B(p.Add(a, v(u(g))+24)) = b(base.B2i32(l3 != e))
	s = *I(p.Add(a, v(u(l0))+1024))
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 884, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(s+892)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(s+900)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 968, 4))) = -1
	d = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 180, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4))) = e
	*B(p.Add(a, v(u(d))+184)) = b(e)
	*I(p.Add(a, v(u(d))+172)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 1))) = b(e)
	*B(p.Add(a, v(u(d))+158)) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = e
	*H(p.Add(a, v(u(d))+176)) = h(r)
	*H(p.Add(a, v(u(d))+168)) = h(r)
	*H(p.Add(a, v(u(d))+156)) = h(e)
	*J(p.Add(a, v(u(d))+160)) = U
	bg = Fn15244(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	*I(p.Add(a, v(u(c))+4)) = c
	*I(p.Add(a, u(c))) = c
	bi = *I(p.Add(a, v(u(c))+60))
	t = 0
	bj = Fn16136(m, l0, bi, c+40, bg, t, c+10864, t, 954854, c, t, t)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if bj == 0 {
		goto G
	}
	bl = *I(p.Add(a, v(u(c))+60))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 72, 4)))
	bn = Fn7951(m, c+24, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
H:
	q = 1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12068, 4))) = 9971248
	az = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12072, 4))) = az
	bI = i(*B(p.Add(a, v(u(c))+39)))
	aA = 0
	bJ = Fn16223(m, l0, bI, az, c+12068, aA, q^1, aA)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 72, 4)))
	bN = *I(p.Add(a, u(l1)))
	bO = *I(p.Add(a, v(u(l1))+8))
	bP = *I(p.Add(a, v(u(c))+24))
	bQ = i(*S(p.Add(a, v(u(c))+35)))
	if bQ < 0 {
		goto I
	}
	aB = c + 24
J:
	aC = 0
	bR = Fn29149(m, l0, 4, 945361, q|base.B2i32(bM == 3), bN, bO, aB, a4&1, aC, aC)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	bW = *I(p.Add(a, v(u(c))+8))
	if bW == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	P = *I(p.Add(a, v(u(c))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bX = *I(p.Add(a, u(c)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = aG
	if P == c {
		goto h
	}
	y = P
K:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn15339(m, y+8)
	a = m.M
	Fn9018(m, y, 48)
	a = m.M
	if aI != c {
		y = aI
		goto K
	}
h:
	if q|bJ != 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = 14814388
	*I(p.Add(a, v(u(c))+8)) = 0
	*I(p.Add(a, v(u(c))+4)) = c
	bY = m.G1
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY+380)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Q = *I(p.Add(a, v(u(z))+4))
	if u(b0-Q) < 8 {
		goto L
	}
	*I(p.Add(a, v(u(z))+4)) = Q + 8
	n = Q
M:
	if n != 0 {
		goto N
	}
	b4 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4))) = 0
O:
	aJ = 0
	Fn16222(m, l0, 138, c, c+48, aJ)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	C = aJ
	goto f
z:
	af = ad
	goto A
B:
	aj = ah
	goto C
D:
	ao = al
	goto E
b:
	bT = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if bU == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	O = *I(p.Add(a, v(u(c))+4))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bV = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = aD
	if O == c {
		goto i
	}
	x = O
P:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Fn15339(m, x+8)
	a = m.M
	Fn9018(m, x, 48)
	a = m.M
	if aF != c {
		x = aF
		goto P
	}
i:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
G:
	bp = *I(p.Add(a, v(u(l0))+1024))
	bq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 1094, 1))) = b(bq)
	br = *I(p.Add(a, v(u(c))+60))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 72, 4)))
	bt = Fn7951(m, c+24, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	cv = *J(p.Add(a, v(u(l0))+1432))
	*J(p.Add(a, v(u(l0))+1432)) = cv & -2147483649
	bv = *I(p.Add(a, v(u(c))+60))
	w = 0
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 228, 4)))
	bx = Fn16192(m, l0, aY, bv, w, w, w, c+40, w, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+1432)) = cs
	if bx != 0 {
		goto H
	}
	o = *I(p.Add(a, v(u(l0))+v(k[8])))
	bz = 0
	aq = *I(p.Add(a, v(u(l))+48))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 200, 1))))
	if bA != 0 {
		goto Q
	}
	L = o + 100
R:
	ar = *I(p.Add(a, u(l)))
	as = 0
	if aq != 0 {
		goto S
	}
	at = 9359917
T:
	if L != 0 {
		goto U
	}
	au = 9359917
V:
	bC = Fn9471(m, at, au)
	a = m.M
	if bC != 0 {
		N = as
		goto j
	}
	if ar != 0 {
		goto W
	}
	av = 9359917
X:
	bD = Fn9471(m, av, o+564)
	a = m.M
	if bD != 0 {
		N = as
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 832, 1))) = b(bz)
	N = 1
j:
	if N != 0 {
		goto k
	}
	aw = 1
	bE = *I(p.Add(a, v(u(l0))+v(k[8])))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 832, 1))))
	if bF != aw {
		goto k
	}
	ax = 0
	Fn52178(m, 1820, ax, ax)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	q = aw
	goto g
Q:
	bB = *I(p.Add(a, u(o)))
	L = bB
	goto R
S:
	at = aq
	goto T
U:
	au = L
	goto V
W:
	av = ar
	goto X
k:
	ay = c + 60
	Fn15158(m, c+12068, c+48, ay, ay)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	q = 0
	goto g
I:
	aB = bP
	goto J
L:
	b1 = Fn52150(m, z, 8)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		n = b1
		goto M
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = l1
	b5 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4))) = n
	*I(p.Add(a, v(u(c))+4)) = n
	b6 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = b6 + 1
	goto O
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16460(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, a0, cO, cP, a1, cQ, cR, o, cS, cT, C, cU, cV, e, cW, D i
	var cX, af, cY, a2, ag, a3, cZ, a4, c0, E, c1, ah, c2, a5, ai, a6 i
	var c3, a7, c4, c5, a8, t, a9, ba, F, c6, c7, bb, c8, r, c9, da i
	var db, dc, dd, de, df, dg, dh, di, dj, bc, dk, bd, be, bf, G, d i
	var dl, aj, dm, ak, dn, do, dp, al, dq, dr, ds, am, dt, bg, du, bh i
	var bi, an, ao, dv, dw, dx, bj, bk, H, ap, dy, bl, bm, bn, dz, dA i
	var dB, aq, ar, dC, dD, dE, dF, dG, dH, dI, dJ, K, dK, dL, f, dM i
	var L, dN, as, dO, bo, at, bp, dP, bq, dQ, N, dR, au, dS, br, av i
	var bs, dT, bt, bu, dU, dV, dW, w, dX, dY, bv, dZ, bw, bx, O, aw i
	var d0, d1, d2, d3, by, d4, d5, d6, bz, d7, d8, d9, ea, bA, bB, eb i
	var ec, bC, ed, ee, ef, eg, eh, ei, ej, ek, s, el, x, em, en, g i
	var eo, P, ep, ax, eq, bD, ay, bE, er, bF, es, Q, et, az, eu, bG i
	var aA, bH, ev, bI, aB, bJ, bK, ew, bL, aC, aD, bM, bN, ex, ey, ez i
	var eA, y, bO, bP, eB, bQ, bR, bS, aE, z, bT, eC, eD, bU, aF, bV i
	var eE, eF, bW, eG, eH, eI, eJ, bX, eK, bY, eL, eM, eN, eO, bZ, eP i
	var R, eQ, eR, h, eS, S, eT, aG, eU, b0, aH, b1, eV, b2, eW, T i
	var eX, aI, eY, b3, aJ, b4, eZ, b5, e0, e1, e2, b6, b7, U, aK, e3 i
	var b8, b9, ca, e4, e5, cb, V, q, e6, e7, aL, e8, e9, fa, fb, fc i
	var cc, W, fd, fe, k, ff, X, fg, aM, fh, cd, aN, ce, fi, cf, fj i
	var Y, fk, aO, fl, cg, aP, ch, fm, ci, fn, fo, l, fp, Z, fq, aQ i
	var fr, cj, aR, ck, fs, cl, ft, aa, fu, aS, fv, cm, aT, cn, fw, co i
	var fx, fy, fz, fA, fB, cp, fC, cq, fD, A, fE, fF, n, fG, ab, fH i
	var aU, fI, cr, aV, cs, fJ, ct, fK, ac, fL, aW, fM, cu, aX, cv, fN i
	var cw, cx, cy, cz, ad, aY, fO, cA, cB, cC, fP, cD, cE, ae, aZ, fQ i
	var cF, cG, cH, fR, c i
	var fS, fT, cI, fU, fV, fW, cJ, cK, fX, cL, cM j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cX, c1, dE, dH, dN, dR, dX, ef, ei, ep, et, eT, eX, fg, fk, fq
	_, _, _, _, _ = fu, fx, fA, fH, fL
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch cN {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto y
	case 3:
		goto z
	default:
		c = 1
	}
b:
	return c
c:
	return 1
p:
	*I(p.Add(a, v(u(l0))+8)) = cD
	cE = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
	if ae == -1 {
		c = cE
		goto b
	}
	aZ = *I(p.Add(a, v(u(l0))+16))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 560, 4)))
	if fQ == ae {
		c = cE
		goto b
	}
	cF = *I(p.Add(a, v(u(aZ))+556))
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(cF+ae<<3)), 0, 8)))
	cG = base.I32_wrap_i64(cM)
	if cG == 0 {
		goto q
	}
	cH = base.I32_wrap_i64(j(v(cM)>>30)) & -4
	if cH == 0 {
		goto q
	}
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4)))
	base.MemoryCopy(m, fR, cG, cH)
q:
	*I(p.Add(a, v(u(aZ))+560)) = ae
	return 0
A:
	fx = Fn20685(m, w, bv)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, v(u(l0))+400))
	fA = Fn20686(m, w, fz)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cp = 1
	fC = i(*B(p.Add(a, v(u(l0))+32)))
	if fC != cp {
		goto B
	}
	cq = 1
	*I(p.Add(a, v(u(l0))+36)) = y + cq
	fD = *I(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(fD)), 84, 4)))
	fE = i(*B(p.Add(a, v(u(l0))+32)))
	if fE != cq {
		goto d
	}
	fF = *I(p.Add(a, v(u(l0))+40))
	if fF == A {
		goto d
	}
	*I(p.Add(a, v(u(l0))+40)) = A
	n = *I(p.Add(a, v(u(l0))+16))
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 476, 4)))
	ab = *I(p.Add(a, v(u(n))+468))
	fH = base.B2i32(ab < 0)
	if ab < 0 {
		goto C
	}
	aU = ab
D:
	if aU == 0 {
		goto E
	}
	fI = *I(p.Add(a, v(u(n))+472))
	if ab < 0 {
		goto F
	}
	cr = n + 472
G:
	aV = cr
	cs = aU << 2
H:
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fJ)), 164, 4))) = A
	ct = cs + -4
	if ct != 0 {
		aV = aV + 4
		cs = ct
		goto H
	}
E:
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 500, 4)))
	ac = *I(p.Add(a, v(u(n))+492))
	fL = base.B2i32(ac < 0)
	if ac < 0 {
		goto I
	}
	aW = ac
J:
	if aW == 0 {
		goto d
	}
	fM = *I(p.Add(a, v(u(n))+496))
	if ac < 0 {
		goto K
	}
	cu = n + 496
L:
	aX = cu
	cv = aW << 2
M:
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fN)), 216, 4))) = A
	cw = cv + -4
	if cw != 0 {
		aX = aX + 4
		cv = cw
		goto M
	}
d:
	if u(y) < u(A+-1) {
		goto N
	}
	cx = 1
O:
	cy = cx
P:
	*I(p.Add(a, v(u(l0))+8)) = cy
	cz = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
	if ad == -1 {
		c = cz
		goto b
	}
	aY = *I(p.Add(a, v(u(l0))+16))
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 560, 4)))
	if fO == ad {
		c = cz
		goto b
	}
	cA = *I(p.Add(a, v(u(aY))+556))
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(cA+ad<<3)), 0, 8)))
	cB = base.I32_wrap_i64(cL)
	if cB == 0 {
		goto r
	}
	cC = base.I32_wrap_i64(j(v(cL)>>30)) & -4
	if cC == 0 {
		goto r
	}
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	base.MemoryCopy(m, fP, cB, cC)
r:
	*I(p.Add(a, v(u(aY))+560)) = ad
	return 0
Q:
	fn = i(*B(p.Add(a, v(u(l0))+32)))
	if fn != 1 {
		goto e
	}
	fo = *I(p.Add(a, v(u(l0))+40))
	if fo == s {
		goto e
	}
	*I(p.Add(a, v(u(l0))+40)) = s
	l = *I(p.Add(a, v(u(l0))+16))
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 476, 4)))
	Z = *I(p.Add(a, v(u(l))+468))
	fq = base.B2i32(Z < 0)
	if Z < 0 {
		goto R
	}
	aQ = Z
S:
	if aQ == 0 {
		goto T
	}
	fr = *I(p.Add(a, v(u(l))+472))
	if Z < 0 {
		goto U
	}
	cj = l + 472
V:
	aR = cj
	ck = aQ << 2
W:
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fs)), 164, 4))) = s
	cl = ck + -4
	if cl != 0 {
		aR = aR + 4
		ck = cl
		goto W
	}
T:
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 500, 4)))
	aa = *I(p.Add(a, v(u(l))+492))
	fu = base.B2i32(aa < 0)
	if aa < 0 {
		goto X
	}
	aS = aa
Y:
	if aS == 0 {
		goto e
	}
	fv = *I(p.Add(a, v(u(l))+496))
	if aa < 0 {
		goto Z
	}
	cm = l + 496
aa:
	aT = cm
	cn = aS << 2
ab:
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fw)), 216, 4))) = s
	co = cn + -4
	if co != 0 {
		aT = aT + 4
		cn = co
		goto ab
	}
e:
	*I(p.Add(a, v(u(l0))+36)) = 0
	cD = 2
	goto p
s:
	c = -1
	goto b
z:
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if cK == 0 {
		goto ac
	}
	e5 = *I(p.Add(a, v(u(l0))+16))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(e5)), 544, 4)))
	if cb == 0 {
		goto ad
	}
	V = cb
ae:
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 8)))
	if fX&cK == 0 {
		goto af
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 100, 4)))
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1695, 1))))
	if e6 != 1 {
		goto f
	}
	e7 = *I(p.Add(a, u(q)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e7)), 356, 4)))
	if aL == 0 {
		goto f
	}
	if aL == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(q))+236))
	e9 = *I(p.Add(a, v(u(q))+240))
	base.MemoryCopy(m, e8, e9, aL)
f:
	fa = 0
	*B(p.Add(a, v(u(q))+1690)) = b(fa)
	fb = i(*B(p.Add(a, v(u(q))+1689)))
	fc = fb & 223
	*B(p.Add(a, v(u(q))+1689)) = b(fc)
af:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 212, 4)))
	if cc != 0 {
		V = cc
		goto ae
	}
ad:
	*J(p.Add(a, v(u(l0))+24)) = 0
ac:
	W = 2147483647
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if fd != 1 {
		goto g
	}
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if fe == W {
		goto g
	}
	*I(p.Add(a, v(u(l0))+40)) = W
	k = *I(p.Add(a, v(u(l0))+16))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 476, 4)))
	X = *I(p.Add(a, v(u(k))+468))
	fg = base.B2i32(X < 0)
	if X < 0 {
		goto ag
	}
	aM = X
ah:
	if aM == 0 {
		goto ai
	}
	fh = *I(p.Add(a, v(u(k))+472))
	if X < 0 {
		goto aj
	}
	cd = k + 472
ak:
	aN = cd
	ce = aM << 2
al:
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fi)), 164, 4))) = W
	cf = ce + -4
	if cf != 0 {
		aN = aN + 4
		ce = cf
		goto al
	}
ai:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 500, 4)))
	Y = *I(p.Add(a, v(u(k))+492))
	fk = base.B2i32(Y < 0)
	if Y < 0 {
		goto am
	}
	aO = Y
an:
	if aO == 0 {
		goto g
	}
	fl = *I(p.Add(a, v(u(k))+496))
	if Y < 0 {
		goto ao
	}
	cg = k + 496
ap:
	aP = cg
	ch = aO << 2
aq:
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fm)), 216, 4))) = W
	ci = ch + -4
	if ci != 0 {
		aP = aP + 4
		ch = ci
		goto aq
	}
g:
	goto s
y:
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	R = eP + -1
	eQ = i(*B(p.Add(a, v(u(l0))+32)))
	if eQ != 1 {
		goto h
	}
	eR = *I(p.Add(a, v(u(l0))+40))
	if eR == R {
		goto h
	}
	*I(p.Add(a, v(u(l0))+40)) = R
	h = *I(p.Add(a, v(u(l0))+16))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 476, 4)))
	S = *I(p.Add(a, v(u(h))+468))
	eT = base.B2i32(S < 0)
	if S < 0 {
		goto ar
	}
	aG = S
as:
	if aG == 0 {
		goto at
	}
	eU = *I(p.Add(a, v(u(h))+472))
	if S < 0 {
		goto au
	}
	b0 = h + 472
av:
	aH = b0
	b1 = aG << 2
aw:
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(eV)), 164, 4))) = R
	b2 = b1 + -4
	if b2 != 0 {
		aH = aH + 4
		b1 = b2
		goto aw
	}
at:
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 500, 4)))
	T = *I(p.Add(a, v(u(h))+492))
	eX = base.B2i32(T < 0)
	if T < 0 {
		goto ax
	}
	aI = T
ay:
	if aI == 0 {
		goto h
	}
	eY = *I(p.Add(a, v(u(h))+496))
	if T < 0 {
		goto az
	}
	b3 = h + 496
aA:
	aJ = b3
	b4 = aI << 2
aB:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 216, 4))) = R
	b5 = b4 + -4
	if b5 != 0 {
		aJ = aJ + 4
		b4 = b5
		goto aB
	}
h:
	e0 = *I(p.Add(a, v(u(l0))+40))
	e1 = *I(p.Add(a, v(u(l0))+36))
	if e1 < e0 {
		goto aC
	}
	e2 = i(*B(p.Add(a, v(u(l0))+20)))
	if e2 != 0 {
		goto aD
	}
	b6 = 1
aE:
	*I(p.Add(a, v(u(l0))+8)) = b6
aC:
	b7 = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
	if U == -1 {
		c = b7
		goto b
	}
	aK = *I(p.Add(a, v(u(l0))+16))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 560, 4)))
	if e3 == U {
		c = b7
		goto b
	}
	b8 = *I(p.Add(a, v(u(aK))+556))
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(b8+U<<3)), 0, 8)))
	b9 = base.I32_wrap_i64(cJ)
	if b9 == 0 {
		goto t
	}
	ca = base.I32_wrap_i64(j(v(cJ)>>30)) & -4
	if ca == 0 {
		goto t
	}
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	base.MemoryCopy(m, e4, b9, ca)
t:
	*I(p.Add(a, v(u(aK))+560)) = U
	return 0
o:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 84, 4)))
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if dK != 1 {
		goto i
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if dL == K {
		goto i
	}
	*I(p.Add(a, v(u(l0))+40)) = K
	f = *I(p.Add(a, v(u(l0))+16))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 476, 4)))
	L = *I(p.Add(a, v(u(f))+468))
	dN = base.B2i32(L < 0)
	if L < 0 {
		goto aF
	}
	as = L
aG:
	if as == 0 {
		goto aH
	}
	dO = *I(p.Add(a, v(u(f))+472))
	if L < 0 {
		goto aI
	}
	bo = f + 472
aJ:
	at = bo
	bp = as << 2
aK:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dP)), 164, 4))) = K
	bq = bp + -4
	if bq != 0 {
		at = at + 4
		bp = bq
		goto aK
	}
aH:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 500, 4)))
	N = *I(p.Add(a, v(u(f))+492))
	dR = base.B2i32(N < 0)
	if N < 0 {
		goto aL
	}
	au = N
aM:
	if au == 0 {
		goto i
	}
	dS = *I(p.Add(a, v(u(f))+496))
	if N < 0 {
		goto aN
	}
	br = f + 496
aO:
	av = br
	bs = au << 2
aP:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dT)), 216, 4))) = K
	bt = bs + -4
	if bt != 0 {
		av = av + 4
		bs = bt
		goto aP
	}
i:
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4)))
	*I(p.Add(a, v(u(l0))+400)) = bu
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8)))
	*J(p.Add(a, v(u(l0))+420)) = fU
	fW = *J(p.Add(a, v(u(l0))+408))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	*I(p.Add(a, v(u(l0))+412)) = dU
	*J(p.Add(a, v(u(l0))+428)) = fW
	dV = i(*B(p.Add(a, v(u(l0))+416)))
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 1))))
	*B(p.Add(a, v(u(l0))+416)) = b(dW)
	*B(p.Add(a, v(u(l0))+436)) = b(dV)
	*J(p.Add(a, v(u(l0))+404)) = fV
	w = l0 + 48
	dX = Fn20686(m, w, bu)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bv = l0 + 420
	dZ = *I(p.Add(a, v(u(l0))+16))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 264, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if bx == 0 {
		goto j
	}
	O = bx
	aw = bw + 4
aQ:
	d0 = i(*B(p.Add(a, v(u(l0))+32)))
	if d0 != 1 {
		goto aR
	}
	d1 = *I(p.Add(a, v(u(l0))+36))
	d2 = Fn16992(m, O, d1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		goto c
	}
aS:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if bA != 0 {
		O = bA
		aw = aw + 4
		goto aQ
	}
j:
	bB = *I(p.Add(a, v(u(l0))+12))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 12, 4)))
	bC = m.T0[ec].(func(*base.Module, i) i)(m, bB)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	switch bC + 1 {
	case 0:
		goto aT
	default:
	case 2:
		c = bC
		goto b
	}
	aB = *I(p.Add(a, v(u(l0))+16))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 228, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 4, 4)))
	if bK == 0 {
		bQ = aB
		goto aU
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 236, 4)))
	bL = -1
	aC = bK
	aD = ew + bL
	bM = bL
	bN = bJ
aV:
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 8, 4)))
	ez = m.T0[ey].(func(*base.Module, i) i)(m, aC)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez != 0 {
		goto aW
	}
	y = bM
aX:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 4, 4)))
	if bP != 0 {
		aC = bP
		aD = aD + -1
		bM = y
		bN = bO
		goto aV
	}
	if -1 < y {
		goto A
	}
	eB = *I(p.Add(a, v(u(l0))+16))
	bQ = eB
aU:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 264, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	if bS == 0 {
		goto j
	}
	aE = bR
	z = bS
aY:
	bT = 1
	eC = i(*B(p.Add(a, v(u(l0))+32)))
	if eC != bT {
		goto aZ
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 212, 4)))
	if eD < 1 {
		goto k
	}
	bU = 0
	aF = bU
	bV = bU
a0:
	eE = *I(p.Add(a, v(u(z))+116))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE+aF)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 160, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(eG)), 20, 4)))
	eI = m.T0[eH].(func(*base.Module, i) i)(m, bW)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		goto c
	}
	bX = bV + 1
	eK = *I(p.Add(a, v(u(z))+212))
	if eK <= bX {
		goto k
	}
	aF = aF + 4
	bV = bX
	goto a0
x:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 12, 4)))
	a1 = m.T0[cP].(func(*base.Module, i) i)(m, a0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	switch a1 + 1 {
	case 0:
		goto a1
	case 1:
	default:
		c = a1
		goto b
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 228, 4)))
	aq = dB
a2:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if ar == 0 {
		goto a3
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 8, 4)))
	dE = m.T0[dD].(func(*base.Module, i) i)(m, ar)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *I(p.Add(a, u(aq)))
	aq = dG
	goto a2
a1:
	*I(p.Add(a, v(u(l0))+8)) = 3
	cR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(cR)
	o = *I(p.Add(a, v(u(l0))+16))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 89, 1))))
	if cS != 0 {
		goto a4
	}
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 386, 1))))
	if cT != 1 {
		goto a5
	}
a4:
	C = *I(p.Add(a, v(u(o))+84))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if cU != 1 {
		goto l
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if cV == C {
		goto l
	}
	*I(p.Add(a, v(u(l0))+40)) = C
	e = *I(p.Add(a, v(u(l0))+16))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 476, 4)))
	D = *I(p.Add(a, v(u(e))+468))
	cX = base.B2i32(D < 0)
	if D < 0 {
		goto a6
	}
	af = D
a7:
	if af == 0 {
		goto a8
	}
	cY = *I(p.Add(a, v(u(e))+472))
	if D < 0 {
		goto a9
	}
	a2 = e + 472
ba:
	ag = a2
	a3 = af << 2
bb:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 164, 4))) = C
	a4 = a3 + -4
	if a4 != 0 {
		ag = ag + 4
		a3 = a4
		goto bb
	}
a8:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 500, 4)))
	E = *I(p.Add(a, v(u(e))+492))
	c1 = base.B2i32(E < 0)
	if E < 0 {
		goto bc
	}
	ah = E
bd:
	if ah == 0 {
		goto l
	}
	c2 = *I(p.Add(a, v(u(e))+496))
	if E < 0 {
		goto be
	}
	a5 = e + 496
bf:
	ai = a5
	a6 = ah << 2
bg:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c3)), 216, 4))) = C
	a7 = a6 + -4
	if a7 != 0 {
		ai = ai + 4
		a6 = a7
		goto bg
	}
l:
	goto s
a:
	return 0
a5:
	c4 = *I(p.Add(a, v(u(o))+224))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 416, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 560, 4)))
	if a8 == 3 {
		goto bh
	}
	t = c5 + a8<<5
bi:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if a9 == ba {
		bd = o
		goto bj
	}
	F = a9
bk:
	c6 = *I(p.Add(a, u(t)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	bb = 2
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c6+c7<<(uint(bb)%32)+i(u(F)>>6)&67108860)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c8+F&255<<(uint(bb)%32))), 0, 4)))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 109, 1))))
	if c9 != 1 {
		goto bl
	}
	da = *I(p.Add(a, u(r)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 116, 4)))
	dc = m.T0[db].(func(*base.Module, i) i)(m, r)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 3 {
		goto u
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 192, 4)))
	df = *I(p.Add(a, v(u(l0))+16))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 4)))
	if de != dg {
		goto u
	}
bl:
	dh = *I(p.Add(a, u(r)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 268, 4)))
	m.T0[di].(func(*base.Module, i))(m, r)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
u:
	bc = F + 1
	if ba != bc {
		F = bc
		goto bk
	}
	dk = *I(p.Add(a, v(u(l0))+16))
	bd = dk
bj:
	be = l0 + 24
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 544, 4)))
	if bf == 0 {
		goto bm
	}
	G = bf
bn:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 100, 4)))
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1690, 1))))
	if dl != 0 {
		goto m
	}
	fS = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	fT = *J(p.Add(a, v(u(G))+48))
	*J(p.Add(a, u(be))) = fS | fT
	aj = *I(p.Add(a, u(d)))
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1695, 1))))
	if dm != 1 {
		al = aj
		goto v
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 356, 4)))
	if ak == 0 {
		al = aj
		goto v
	}
	if ak == 0 {
		goto bo
	}
	dn = *I(p.Add(a, v(u(d))+240))
	do = *I(p.Add(a, v(u(d))+236))
	base.MemoryCopy(m, dn, do, ak)
bo:
	dp = *I(p.Add(a, u(d)))
	al = dp
v:
	dq = 1
	*B(p.Add(a, v(u(d))+1690)) = b(dq)
	dr = i(*B(p.Add(a, v(u(d))+1689)))
	ds = dr | 32
	*B(p.Add(a, v(u(d))+1689)) = b(ds)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 356, 4)))
	if am == 0 {
		goto m
	}
	if am == 0 {
		goto m
	}
	dt = *I(p.Add(a, v(u(d))+236))
	base.MemoryFill(m, dt, i(255), am)
m:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 212, 4)))
	if bg != 0 {
		G = bg
		goto bn
	}
bm:
	du = *I(p.Add(a, v(u(l0))+16))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 264, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if bi == 0 {
		goto bp
	}
	an = bi
	ao = bh + 4
bq:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 776, 4)))
	m.T0[dw].(func(*base.Module, i))(m, an)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if bj != 0 {
		an = bj
		ao = ao + 4
		goto bq
	}
bp:
	bk = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
	if H == -1 {
		c = bk
		goto b
	}
	ap = *I(p.Add(a, v(u(l0))+16))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 560, 4)))
	if dy == H {
		c = bk
		goto b
	}
	bl = *I(p.Add(a, v(u(ap))+556))
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(bl+H<<3)), 0, 8)))
	bm = base.I32_wrap_i64(cI)
	if bm == 0 {
		goto w
	}
	bn = base.I32_wrap_i64(j(v(cI)>>30)) & -4
	if bn == 0 {
		goto w
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	base.MemoryCopy(m, dz, bm, bn)
w:
	*I(p.Add(a, v(u(ap))+560)) = H
	return 0
a6:
	af = cW
	goto a7
a9:
	a2 = cY
	goto ba
bc:
	ah = c0
	goto bd
be:
	a5 = c2
	goto bf
bh:
	t = c4
	goto bi
a3:
	dH = Fn20685(m, l0+48, l0+420)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 0
	goto o
aF:
	as = dM
	goto aG
aI:
	bo = dO
	goto aJ
aL:
	au = dQ
	goto aM
aN:
	br = dS
	goto aO
aR:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 160, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 16, 4)))
	m.T0[d5].(func(*base.Module, i))(m, by)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bz = *I(p.Add(a, v(u(O))+160))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 20, 4)))
	d9 = m.T0[d8].(func(*base.Module, i) i)(m, bz)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 != 0 {
		goto c
	}
	goto aS
aT:
	ee = 1
	*B(p.Add(a, v(u(l0))+20)) = b(ee)
	ef = Fn20685(m, w, bv)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *I(p.Add(a, v(u(l0))+400))
	ei = Fn20686(m, w, eh)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 84, 4)))
	el = i(*B(p.Add(a, v(u(l0))+32)))
	if el != 1 {
		x = s
		goto br
	}
	if s != 0 {
		goto Q
	}
	x = 0
br:
	em = i(*B(p.Add(a, v(u(l0))+32)))
	if em != 1 {
		goto n
	}
	en = *I(p.Add(a, v(u(l0))+40))
	if en == x {
		goto n
	}
	*I(p.Add(a, v(u(l0))+40)) = x
	g = *I(p.Add(a, v(u(l0))+16))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 476, 4)))
	P = *I(p.Add(a, v(u(g))+468))
	ep = base.B2i32(P < 0)
	if P < 0 {
		goto bs
	}
	ax = P
bt:
	if ax == 0 {
		goto bu
	}
	eq = *I(p.Add(a, v(u(g))+472))
	if P < 0 {
		goto bv
	}
	bD = g + 472
bw:
	ay = bD
	bE = ax << 2
bx:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(er)), 164, 4))) = x
	bF = bE + -4
	if bF != 0 {
		ay = ay + 4
		bE = bF
		goto bx
	}
bu:
	es = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 500, 4)))
	Q = *I(p.Add(a, v(u(g))+492))
	et = base.B2i32(Q < 0)
	if Q < 0 {
		goto by
	}
	az = Q
bz:
	if az == 0 {
		goto n
	}
	eu = *I(p.Add(a, v(u(g))+496))
	if Q < 0 {
		goto bA
	}
	bG = g + 496
bB:
	aA = bG
	bH = az << 2
bC:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ev)), 216, 4))) = x
	bI = bH + -4
	if bI != 0 {
		aA = aA + 4
		bH = bI
		goto bC
	}
n:
	cD = 3
	goto p
bs:
	ax = eo
	goto bt
bv:
	bD = eq
	goto bw
by:
	az = es
	goto bz
bA:
	bG = eu
	goto bB
aW:
	y = aD
	goto aX
k:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	if bZ == 0 {
		goto j
	}
	aE = aE + 4
	z = bZ
	goto aY
aZ:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 20, 4)))
	eN = m.T0[eM].(func(*base.Module, i) i)(m, bY)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		c = bT
		goto b
	}
	goto k
ar:
	aG = eS
	goto as
au:
	b0 = eU
	goto av
ax:
	aI = eW
	goto ay
az:
	b3 = eY
	goto aA
aD:
	b6 = 3
	goto aE
ag:
	aM = ff
	goto ah
aj:
	cd = fh
	goto ak
am:
	aO = fj
	goto an
ao:
	cg = fl
	goto ap
R:
	aQ = fp
	goto S
U:
	cj = fr
	goto V
X:
	aS = ft
	goto Y
Z:
	cm = fv
	goto aa
B:
	*I(p.Add(a, v(u(l0))+36)) = 0
	cy = cp
	goto P
C:
	aU = fG
	goto D
F:
	cr = fI
	goto G
I:
	aW = fK
	goto J
K:
	cu = fM
	goto L
N:
	cx = 2
	goto O
}
func Fn21519(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, c, d, au, y, av, aw, ax, ay, az, aA, aB, e, aC, z, aD i
	var K, aE, D, aF, L, aG, N, aH, O, aI, aJ, aK, P, aL, aM, aN i
	var aO, aP, aQ, aR, aS, Q, E, R, S, T, V, W, aT, aU, aV, X i
	var Y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var Z, bb, A, l, bc, aa, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var ab, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, ac, bF, bG, ad, bH, bI, bJ, bK, ae, bL, af, ag, x i
	var bM, ah, bN, bO, bP, bQ, C, bR, bS, ai, bT, bU, aj, bV, bW, bX i
	var bY, bZ, b0, b1, F, b2, ak, b3, al, am, an, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, ao, ce, cf, cg, ch, ap, ci, aq, cj, ar, ck i
	var cl, cm, cn, co, cp, g, q, s, cq, f, k, r, t, cr i
	var G, cs, w, as, ct, cu, cv, n, o j
	_, _, _, _ = aA, aJ, a7, bJ
	at = m.G0
	c = at - 128
	m.G0 = c
	d = l0 + 32
	au = m.G1
	y = au + 384
	av = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = G
	ax = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 2))) = h(ax)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = aw
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if ay != 1 {
		goto k
	}
	az = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(c))+4)) = az
	aA = Fn12334(m, c+88, c+4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
l:
	P = 0
	*B(p.Add(a, v(u(c))+20)) = b(P)
	*I(p.Add(a, v(u(c))+16)) = 32
	*I(p.Add(a, v(u(c))+12)) = 15060140
	*I(p.Add(a, v(u(c))+8)) = P
	*I(p.Add(a, v(u(c))+4)) = c + 21
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 1))))
	if aL != 1 {
		goto m
	}
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aN = Fn28767(m, c+4, 1529698, 10, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	if aN == 0 {
		goto f
	}
n:
	A = 1
g:
	l = 1
	bc = i(*B(p.Add(a, v(u(c))+20)))
	if bc != l {
		goto o
	}
	aa = 0
	*I(p.Add(a, v(u(c))+16)) = aa
	*B(p.Add(a, v(u(c))+20)) = b(aa)
	bd = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bd)
	a = m.M
o:
	if A != 0 {
		f = l
		goto b
	}
	be = *I(p.Add(a, v(u(l0))+28))
	bf = Fn21520(m, c+88, l0+52, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		f = l
		goto b
	}
	bh = *I(p.Add(a, v(u(l0))+28))
	bi = Fn21521(m, c+88, l0+64, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		f = l
		goto b
	}
	bk = *I(p.Add(a, v(u(l0))+28))
	bl = Fn21520(m, c+88, l0+76, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		f = l
		goto b
	}
	ab = 88
	bn = *I(p.Add(a, v(u(l0))+28))
	bo = Fn21521(m, c+ab, l0+ab, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		f = l
		goto b
	}
	bq = *I(p.Add(a, v(u(l0))+28))
	br = Fn21520(m, c+88, l0+100, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		f = l
		goto b
	}
	bt = *I(p.Add(a, v(u(l0))+28))
	bu = Fn21520(m, c+88, l0+112, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		f = l
		goto b
	}
	bw = *I(p.Add(a, v(u(l0))+28))
	bx = Fn21521(m, c+88, l0+124, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		f = l
		goto b
	}
	bz = *I(p.Add(a, v(u(l0))+28))
	bA = Fn21522(m, c+88, l0+184, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		f = l
		goto b
	}
	bC = *I(p.Add(a, v(u(l0))+28))
	bD = Fn21523(m, c+88, l0+136, bC)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		f = l
		goto b
	}
	ac = l0 + 156
	bF = Fn21515(m, ac)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+144))
	bH = base.B2i32(ad == 14814388)
	if bF&bH != 1 {
		goto p
	}
	bI = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(c))+4)) = bI
	bJ = Fn12334(m, c+88, c+4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
h:
	ar = *I(p.Add(a, v(u(l0))+4))
	ck = *I(p.Add(a, u(y)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 40, 4)))
	cn = m.T0[cm].(func(*base.Module, i, i, i) i)(m, ar, ck, c+88)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	f = cn
b:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = k
	*I(p.Add(a, v(u(d))+28)) = k
	o = 0
	*J(p.Add(a, v(u(d))+20)) = o
	r = 1
	*B(p.Add(a, v(u(d))+4)) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = k
	*I(p.Add(a, v(u(d))+52)) = k
	*J(p.Add(a, v(u(d))+44)) = o
	t = 14814388
	*I(p.Add(a, v(u(d))+32)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4))) = k
	*I(p.Add(a, v(u(d))+56)) = t
	*J(p.Add(a, v(u(d))+68)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4))) = k
	*B(p.Add(a, v(u(d))+104)) = b(r)
	*I(p.Add(a, v(u(d))+92)) = t
	*I(p.Add(a, v(u(d))+36)) = l0 + 64
	*I(p.Add(a, v(u(d))+60)) = l0 + 88
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 8))) = o
	*I(p.Add(a, v(u(d))+96)) = l0 + 124
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 292, 4))) = k
	*I(p.Add(a, v(u(d))+116)) = l0 + 144
	*I(p.Add(a, v(u(d))+112)) = t
	*J(p.Add(a, v(u(d))+124)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = o
	*I(p.Add(a, v(u(d))+284)) = t
	*I(p.Add(a, v(u(d))+288)) = l0 + 316
	*I(p.Add(a, v(u(d))+240)) = k
	*I(p.Add(a, v(u(d))+268)) = k
	*I(p.Add(a, v(u(d))+280)) = k
	*J(p.Add(a, v(u(d))+232)) = o
	*B(p.Add(a, v(u(d))+216)) = b(r)
	*B(p.Add(a, v(u(d))+200)) = b(r)
	*B(p.Add(a, v(u(d))+184)) = b(r)
	*B(p.Add(a, v(u(d))+168)) = b(r)
	*B(p.Add(a, v(u(d))+152)) = b(r)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 1))) = b(k)
	*B(p.Add(a, v(u(d))+298)) = b(k)
	cr = 256
	*H(p.Add(a, v(u(d))+296)) = h(cr)
	*I(p.Add(a, v(u(d))+300)) = k
	*I(p.Add(a, v(u(d))+276)) = l0 + 304
	*I(p.Add(a, v(u(d))+272)) = t
	m.G0 = c + 128
	return f
a:
	cp = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = g
	*I(p.Add(a, v(u(d))+28)) = g
	n = 0
	*J(p.Add(a, v(u(d))+20)) = n
	q = 1
	*B(p.Add(a, v(u(d))+4)) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = g
	*I(p.Add(a, v(u(d))+52)) = g
	*J(p.Add(a, v(u(d))+44)) = n
	s = 14814388
	*I(p.Add(a, v(u(d))+32)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4))) = g
	*I(p.Add(a, v(u(d))+56)) = s
	*J(p.Add(a, v(u(d))+68)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4))) = g
	*B(p.Add(a, v(u(d))+104)) = b(q)
	*I(p.Add(a, v(u(d))+92)) = s
	*I(p.Add(a, v(u(d))+36)) = l0 + 64
	*I(p.Add(a, v(u(d))+60)) = l0 + 88
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 8))) = n
	*I(p.Add(a, v(u(d))+96)) = l0 + 124
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 292, 4))) = g
	*I(p.Add(a, v(u(d))+116)) = l0 + 144
	*I(p.Add(a, v(u(d))+112)) = s
	*J(p.Add(a, v(u(d))+124)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = n
	*I(p.Add(a, v(u(d))+284)) = s
	*I(p.Add(a, v(u(d))+288)) = l0 + 316
	*I(p.Add(a, v(u(d))+240)) = g
	*I(p.Add(a, v(u(d))+268)) = g
	*I(p.Add(a, v(u(d))+280)) = g
	*J(p.Add(a, v(u(d))+232)) = n
	*B(p.Add(a, v(u(d))+216)) = b(q)
	*B(p.Add(a, v(u(d))+200)) = b(q)
	*B(p.Add(a, v(u(d))+184)) = b(q)
	*B(p.Add(a, v(u(d))+168)) = b(q)
	*B(p.Add(a, v(u(d))+152)) = b(q)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 1))) = b(g)
	*B(p.Add(a, v(u(d))+298)) = b(g)
	cq = 256
	*H(p.Add(a, v(u(d))+296)) = h(cq)
	*I(p.Add(a, v(u(d))+300)) = g
	*I(p.Add(a, v(u(d))+276)) = l0 + 304
	*I(p.Add(a, v(u(d))+272)) = s
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	return 0
k:
	e = Fn9798(m, 128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if e == 0 {
		f = 1
		goto b
	}
	cs = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))))
	z = 0
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = w
	aD = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aD)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 4
	K = 15060140
	*I(p.Add(a, v(u(e))+44)) = K
	*B(p.Add(a, v(u(e))+40)) = b(z)
	*I(p.Add(a, v(u(e))+36)) = z
	*I(p.Add(a, v(u(e))+32)) = K
	*I(p.Add(a, v(u(e))+28)) = z
	*J(p.Add(a, v(u(e))+20)) = w
	*I(p.Add(a, u(e))) = 9948048
	aE = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(aE)
	*H(p.Add(a, v(u(e))+96)) = h(z)
	*J(p.Add(a, v(u(e))+88)) = 4294967295
	*J(p.Add(a, v(u(e))+80)) = w
	D = 1
	*B(p.Add(a, v(u(e))+76)) = b(D)
	*J(p.Add(a, v(u(e))+68)) = w
	*B(p.Add(a, v(u(e))+64)) = b(D)
	*J(p.Add(a, v(u(e))+56)) = w
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto q
	}
	L = 3
r:
	*I(p.Add(a, v(u(e))+52)) = L
	as = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = as
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 99, 8))) = as
	aG = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aG+384)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	*I(p.Add(a, v(u(e))+20)) = aH
	*I(p.Add(a, v(u(N))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = cs
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, v(u(e))+112)) = 0
	O = 1
	*B(p.Add(a, v(u(e))+107)) = b(O)
	aI = 8
	*B(p.Add(a, v(u(e))+98)) = b(aI)
	*B(p.Add(a, v(u(e))+103)) = b(O)
	*I(p.Add(a, v(u(e))+80)) = 10
	*I(p.Add(a, u(e))) = 9928940
	*I(p.Add(a, v(u(c))+4)) = e
	aJ = Fn12334(m, c+88, c+4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto l
q:
	L = D
	goto r
s:
	A = 0
	goto g
d:
	a9 = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if ba != 1 {
		goto t
	}
	Z = 0
	*I(p.Add(a, v(u(c))+16)) = Z
	*B(p.Add(a, v(u(c))+20)) = b(Z)
	bb = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bb)
	a = m.M
t:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	E = 2
	R = *I(p.Add(a, v(u(l0))+48))
	S = R<<(uint(E)%32) + 14814336
	if u(R+-1) < u(E) {
		goto u
	}
	T = S
v:
	if Q != 0 {
		goto w
	}
	V = S
x:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aT = Fn9478(m, W)
	a = m.M
	aU = Fn28764(m, c+4, W, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	X = 1
	if aU != 0 {
		A = X
		goto g
	}
	Y = Fn9798(m, 128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	if Y == 0 {
		A = X
		goto g
	}
	aX = *I(p.Add(a, u(y)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 12, 4)))
	aZ = *I(p.Add(a, v(u(c))+4))
	a0 = *I(p.Add(a, v(u(c))+8))
	a1 = Fn52155(m, aY, aZ, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	a3 = *I(p.Add(a, v(u(c))+8))
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a5 = Fn11994(m, Y, a1, a3, a4, 4, 3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = a5
	a7 = Fn12334(m, c+88, c+124)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	goto s
m:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 329, 1))))
	if aP != 0 {
		goto f
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aR = Fn28767(m, c+4, 1534974, 12, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	if aR != 0 {
		goto n
	}
	goto f
u:
	T = Q<<(uint(E)%32) + 10230960
	goto v
w:
	V = T
	goto x
p:
	if ad == 14814388 {
		goto y
	}
	ae = 0
	*B(p.Add(a, v(u(c))+20)) = b(ae)
	*I(p.Add(a, v(u(c))+16)) = 64
	*I(p.Add(a, v(u(c))+8)) = ae
	bL = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+12)) = bL
	*I(p.Add(a, v(u(c))+4)) = c + 21
	af = l0 + 144
z:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if x == 0 {
		goto A
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(bM<<2)), 10230992, 4)))
	bN = Fn9478(m, ah)
	a = m.M
	bO = Fn28764(m, c+4, ah, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	if bO != 0 {
		goto e
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if bQ == 0 {
		goto i
	}
	C = *I(p.Add(a, u(x)))
	if C == 18 {
		goto j
	}
	if C == 27 {
		goto j
	}
	bR = Fn28764(m, c+4, 1555618, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	if bR != 0 {
		goto e
	}
j:
	ai = base.B2i32(u(C) < 35) & base.I32_wrap_i64(j(base.Ui64(j(17188524064))>>(uint(base.I64_extend_i32_u(C))%64)))
	if ai == 0 {
		goto B
	}
	bT = Fn28764(m, c+4, 1476967, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	if bT != 0 {
		goto e
	}
B:
	aj = *I(p.Add(a, v(u(x))+4))
	bV = Fn9478(m, aj)
	a = m.M
	bW = Fn28764(m, c+4, aj, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	if bW != 0 {
		goto e
	}
	if ai == 0 {
		goto i
	}
	bY = Fn28764(m, c+4, 1475708, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	if bY != 0 {
		goto e
	}
i:
	b0 = Fn28764(m, c+4, 1536772, 2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	if b0 == 0 {
		af = ag
		goto z
	}
e:
	F = 1
	b2 = i(*B(p.Add(a, v(u(c))+20)))
	if b2 != F {
		f = F
		goto b
	}
	ak = 0
	*I(p.Add(a, v(u(c))+16)) = ak
	*B(p.Add(a, v(u(c))+20)) = b(ak)
	b3 = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, b3)
	a = m.M
	f = F
	goto b
C:
	ap = 1
	ci = i(*B(p.Add(a, v(u(c))+20)))
	if ci != ap {
		goto D
	}
	aq = 0
	*I(p.Add(a, v(u(c))+16)) = aq
	*B(p.Add(a, v(u(c))+20)) = b(aq)
	cj = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, cj)
	a = m.M
D:
	if ca != 0 {
		f = ap
		goto b
	}
	goto h
y:
	cf = *I(p.Add(a, v(u(l0))+28))
	cg = Fn21520(m, c+88, ac, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		f = 1
		goto b
	}
	goto h
c:
	cc = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if cd != 1 {
		goto E
	}
	ao = 0
	*I(p.Add(a, v(u(c))+16)) = ao
	*B(p.Add(a, v(u(c))+20)) = b(ao)
	ce = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, ce)
	a = m.M
	*J(p.Add(a, v(u(c))+4)) = 0
E:
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
A:
	al = *I(p.Add(a, v(u(c))+8))
	if al != 0 {
		goto F
	}
	an = 0
G:
	b4 = *I(p.Add(a, u(y)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 12, 4)))
	b6 = *I(p.Add(a, v(u(c))+4))
	b7 = Fn52155(m, b5, b6, an)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	b9 = *I(p.Add(a, v(u(c))+8))
	ca = Fn21524(m, c+88, b7, b9)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	goto C
F:
	am = al + -2
	*I(p.Add(a, v(u(c))+8)) = am
	an = am
	goto G
}
func Fn21911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, Z, c, r, aa, ab, ac, ad, ae, af, f, g, d, s, t, ag i
	var ah, h, ai, aj, ak, al, am, w, an, ao, ap, aq, ar, as, x, at i
	var au, av, aw, ax, ay, az, aA, y, aB, aC, aD, aE, z, aF, aG, aH i
	var aI, A, aJ, C, D, aK, aL, E, e, F, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, G, aY, aZ, a0, H, a1, a2, a3, a4, K i
	var a5, L, a6, a7, a8, a9, ba, N, bb, bc, bd, be, bf, bg, bh, bi i
	var O, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, P, bt, bu, bv, k i
	var bw, bx, by, bz, bA, Q, bB, bC, bD, l, bE, bF, bG, R, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, T, bQ, bR, bS, bT, n, U, bU, bV i
	var V, W, o, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, ce, cf, X, cg, ch, ci, cj, ck, cl, cm, cn i
	var Y, co, cp, cq i
	var cr, cs, ct, cu, cv j
	_, _, _, _, _, _, _, _, _, _ = an, au, aw, aS, a2, bJ, b0, b3, b6, b9
	q = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == q {
		goto j
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aa == 0 {
		goto j
	}
	Fn20658(m, c+64, l1, 0, 10242747, 128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
j:
	ac = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-16)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0+ae)), 312, 4)))
	f = af
k:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if d == 0 {
		goto u
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = s
	*J(p.Add(a, v(u(c))+48)) = 0
	t = *I(p.Add(a, u(l1)))
	if t == s {
		goto l
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if ag == 0 {
		goto l
	}
	Fn20658(m, c+48, l1, 1, 0, 128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
l:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if h != 0 {
		goto v
	}
	w = 1016807
w:
	an = Fn21535(m, c+48, 10242755, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+-16)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0+312+aq)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	if u(as) < 2 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if x == 0 {
		goto x
	}
	at = i(*B(p.Add(a, v(u(c))+48)))
	if at&1 == 0 {
		goto m
	}
	au = Fn20667(m, c+48, 10242768, base.I64_extend_i32_u(x))
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
m:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 42, 1))))
	if ay != 1 {
		goto e
	}
	az = i(*B(p.Add(a, v(u(c))+48)))
	if az&1 == 0 {
		goto e
	}
	aA = *I(p.Add(a, v(u(c))+52))
	y = 0
	Fn20661(m, aA, 10242800, 369366, 4, y, y)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 1))))
	if aC != 0 {
		goto n
	}
	aD = i(*B(p.Add(a, v(u(c))+48)))
	if aD&1 == 0 {
		goto n
	}
	aE = *I(p.Add(a, v(u(c))+52))
	z = 0
	Fn20661(m, aE, 10242896, 369366, 4, z, z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
n:
	aG = *I(p.Add(a, v(u(d))+12))
	if aG == 0 {
		goto o
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aH != 1 {
		goto y
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	A = 0
	Fn20661(m, aI, 10242918, 369366, 4, A, A)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
y:
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = C
	*J(p.Add(a, v(u(c))+32)) = 0
	D = *I(p.Add(a, u(l1)))
	if D == C {
		goto p
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if aK == 0 {
		goto p
	}
	Fn20658(m, c+32, l1, 0, 10242821, 128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
p:
	E = *I(p.Add(a, v(u(d))+12))
	if E == 0 {
		goto z
	}
	e = E
A:
	F = 0
	*B(p.Add(a, v(u(c))+24)) = b(F)
	*I(p.Add(a, v(u(c))+20)) = F
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	Fn13029(m, aN, aO, c+8, 384, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto f
	}
	aR = *I(p.Add(a, v(u(e))+20))
	if aR != 3 {
		goto B
	}
	aS = Fn28764(m, c+8, 498066, 5)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
B:
	aU = i(*B(p.Add(a, v(u(c))+32)))
	if aU&1 == 0 {
		goto C
	}
	aV = *I(p.Add(a, v(u(c))+36))
	aW = *I(p.Add(a, v(u(c))+8))
	aX = *I(p.Add(a, v(u(c))+12))
	G = 1
	Fn20661(m, aV, 0, aW, aX, G, G)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto f
	}
C:
	a4 = i(*B(p.Add(a, v(u(c))+24)))
	if a4 != 1 {
		goto D
	}
	K = 0
	*I(p.Add(a, v(u(c))+20)) = K
	*B(p.Add(a, v(u(c))+24)) = b(K)
	a5 = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, a5)
	a = m.M
D:
	L = *I(p.Add(a, u(e)))
	if L != 0 {
		e = L
		goto A
	}
z:
	a6 = i(*B(p.Add(a, v(u(c))+32)))
	if a6&1 == 0 {
		goto o
	}
	a7 = *I(p.Add(a, v(u(c))+36))
	a8 = *I(p.Add(a, v(u(c))+40))
	a9 = i(*B(p.Add(a, v(u(c))+34)))
	ba = i(*B(p.Add(a, v(u(c))+33)))
	if ba != 0 {
		goto E
	}
	N = 2
F:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 10214465, 1))))
	Fn20663(m, a7, a8, a9, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto G
	}
o:
	k = *I(p.Add(a, u(l1)))
	bw = i(*B(p.Add(a, v(u(d))+33)))
	if bw != 1 {
		n = k
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	if k == 0 {
		goto g
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bx == 0 {
		goto g
	}
	Fn20658(m, c+8, l1, 1, 10242834, 128)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = i(*B(p.Add(a, v(u(c))+8)))
	if bz&1 == 0 {
		goto g
	}
	bA = *I(p.Add(a, v(u(c))+12))
	Q = 0
	Fn20661(m, bA, 10242896, 369366, 4, Q, Q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto q
	}
g:
	bC = i(*B(p.Add(a, v(u(d))+38)))
	if bC != 1 {
		goto I
	}
	bD = i(*B(p.Add(a, v(u(c))+8)))
	if bD&1 != 0 {
		goto h
	}
c:
	bT = *I(p.Add(a, u(l1)))
	n = bT
H:
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = U
	*J(p.Add(a, v(u(c))+8)) = 0
	if n == U {
		goto r
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bU == 0 {
		goto r
	}
	Fn20658(m, c+8, l1, 0, 10242875, 128)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
r:
	V = d + 80
J:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if o == 0 {
		goto K
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 664, 4)))
	bY = m.T0[bX].(func(*base.Module, i) i)(m, o)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto s
	}
	b0 = Fn17265(m, c+8, bY)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto s
	}
	V = W
	goto J
d:
	return 0
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cb = i(*B(p.Add(a, v(u(c))+8)))
	if cb&1 == 0 {
		goto L
	}
	cc = *I(p.Add(a, v(u(c))+12))
	cd = *I(p.Add(a, v(u(c))+16))
	ce = i(*B(p.Add(a, v(u(c))+10)))
	cf = i(*B(p.Add(a, v(u(c))+9)))
	if cf != 0 {
		goto M
	}
	X = 2
N:
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 10214465, 1))))
	Fn20663(m, cc, cd, ce, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto O
	}
L:
	cj = i(*B(p.Add(a, v(u(c))+48)))
	if cj&1 == 0 {
		f = g
		goto k
	}
	ck = *I(p.Add(a, v(u(c))+52))
	cl = *I(p.Add(a, v(u(c))+56))
	cm = i(*B(p.Add(a, v(u(c))+50)))
	cn = i(*B(p.Add(a, v(u(c))+49)))
	if cn != 0 {
		goto P
	}
	Y = 2
Q:
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 10214465, 1))))
	Fn20663(m, ck, cl, cm, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto i
	}
	f = g
	goto k
b:
	b8 = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = Fn10058(m, c+64)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto i
	}
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto d
a:
	b5 = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = Fn10058(m, c+48)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto b
u:
	be = i(*B(p.Add(a, v(u(c))+64)))
	if be&1 == 0 {
		goto R
	}
	bf = *I(p.Add(a, v(u(c))+68))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	bh = i(*B(p.Add(a, v(u(c))+66)))
	bi = i(*B(p.Add(a, v(u(c))+65)))
	if bi != 0 {
		goto S
	}
	O = 2
T:
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 10214465, 1))))
	Fn20663(m, bf, bg, bh, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = 0
	*B(p.Add(a, v(u(c))+64)) = b(bl)
R:
	bm = Fn21544(m, l0, l1, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = i(*B(p.Add(a, v(u(c))+64)))
	if bo&1 == 0 {
		goto U
	}
	bp = *I(p.Add(a, v(u(c))+68))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	br = i(*B(p.Add(a, v(u(c))+66)))
	bs = i(*B(p.Add(a, v(u(c))+65)))
	if bs != 0 {
		goto V
	}
	P = 2
W:
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 10214465, 1))))
	Fn20663(m, bp, bq, br, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto X
	}
U:
	m.G0 = c + 80
	return bm
v:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 144, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, h, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	w = am
	goto w
x:
	aw = Fn14572(m, c+48, 10242768, 41510)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto m
f:
	aZ = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if a0 != 1 {
		goto Y
	}
	H = 0
	*I(p.Add(a, v(u(c))+20)) = H
	*B(p.Add(a, v(u(c))+24)) = b(H)
	a1 = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, a1)
	a = m.M
Y:
	a2 = Fn10058(m, c+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	N = 3
	goto F
S:
	O = 3
	goto T
X:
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
V:
	P = 3
	goto W
t:
	bM = *I(p.Add(a, v(u(c))+12))
	bN = *I(p.Add(a, v(u(c))+16))
	bO = i(*B(p.Add(a, v(u(c))+10)))
	bP = i(*B(p.Add(a, v(u(c))+9)))
	if bP != 0 {
		goto Z
	}
	T = 2
aa:
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 10214465, 1))))
	Fn20663(m, bM, bN, bO, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto ab
	}
	goto c
ac:
	bL = i(*B(p.Add(a, v(u(c))+8)))
	if bL&1 == 0 {
		goto c
	}
	goto t
q:
	bI = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn10058(m, c+8)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto a
h:
	bG = *I(p.Add(a, v(u(c))+12))
	R = 0
	Fn20661(m, bG, 10242848, 369366, 4, R, R)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto q
	}
	goto ac
I:
	l = i(*B(p.Add(a, v(u(c))+8)))
	bE = i(*B(p.Add(a, v(u(d))+37)))
	if bE != 0 {
		goto ad
	}
	bF = i(*B(p.Add(a, v(u(d))+39)))
	if bF != 1 {
		goto ae
	}
	if l&1 != 0 {
		goto h
	}
ae:
	if l&1 != 0 {
		goto t
	}
	goto c
ad:
	if l&1 == 0 {
		goto c
	}
	goto h
ab:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	T = 3
	goto aa
s:
	b2 = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = Fn10058(m, c+8)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
O:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	X = 3
	goto N
P:
	Y = 3
	goto Q
}
func Fn22041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, ah, c, e, d, ai, aj, D, ak, al, am, k, an, ao, ap, aq i
	var ar, E, as, at, au, av, aw, ax, F, r, ay, az, aA, aB, aC, aD i
	var aE, G, aF, H, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, s, K i
	var t, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, L, w, a2 i
	var a3, a4, a5, a6, a7, N, x, a8, a9, ba, bb, bc, bd, be, O, y i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, P, bo, bp, bq, br, bs, bt i
	var bu, bv, Q, z, bw, bx, by, bz, bA, bB, bC, bD, bE, A, R, T i
	var h, f, g, U, bF, bG, V, bH, bI, bJ, bK, bL, l, bM, W, bN i
	var X, bO, bP, bQ, bR, bS, n, bT, Y, bU, Z, bV, bW, bX, bY, aa i
	var ab, bZ, b0, ac, ad, ae, b1, o, b2, b3, af, b4, q, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj i
	var ag, ck, cl j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ai, al, ao, aq, at, av, az, aB, aD, aH, aK, aM, aO, aR, aT, aV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aX, aZ, a3, a5, a9, bc, bg, bi, bl, bp, br, bt, bx, bz, bB, bF
	_, _, _, _, _, _, _ = bH, bJ, bM, bO, bQ, bT, bV
	C = 0
	ah = m.G0
	c = ah - 320
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 4))) = C
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 4))) = C
	*J(p.Add(a, v(u(c))+288)) = ag
	if l1 == 0 {
		goto d
	}
	e = l0
	d = l1
l:
	*I(p.Add(a, v(u(c))+16)) = d
	ai = Fn9423(m, c+32, 256, 1515674, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = c + 32
	ak = Fn9478(m, D)
	a = m.M
	al = Fn7953(m, c+288, D, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = 0
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	switch an {
	case 0:
		goto m
	default:
		h = d
		f = k
		g = k
	case 2:
		goto n
	case 11:
		goto o
	case 19:
		goto p
	case 20:
		goto q
	case 21:
		goto r
	case 23:
		goto s
	case 25:
		goto t
	case 28:
		goto u
	case 29:
		goto v
	case 30:
		goto w
	case 31:
		goto x
	case 32:
		goto y
	case 33:
		goto z
	case 34:
		goto A
	case 35:
		goto B
	case 37:
		goto C
	case 38:
		goto D
	case 39:
		goto E
	}
e:
	if e < 1 {
		goto F
	}
	U = 0
G:
	bF = Fn9639(m, l2, 1555544, 2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	V = U + 1
	if V != e {
		U = V
		goto G
	}
F:
	bH = Fn7960(m, c+304, e<<1, 32)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn7953(m, c+304, 1535892, 3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, v(u(c))+288))
	l = i(*S(p.Add(a, v(u(c))+299)))
	bM = base.B2i32(l < 0)
	if l < 0 {
		goto H
	}
	W = c + 288
I:
	bN = *I(p.Add(a, v(u(c))+292))
	if l < 0 {
		goto J
	}
	X = l
K:
	bO = Fn7953(m, c+304, W, X)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn7953(m, c+304, 9359890, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, v(u(c))+304))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 315, 1))))
	bT = base.B2i32(n < 0)
	if n < 0 {
		goto L
	}
	Y = c + 304
M:
	bU = *I(p.Add(a, v(u(c))+308))
	if n < 0 {
		goto N
	}
	Z = n
O:
	bV = Fn9639(m, l2, Y, Z)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = i(*S(p.Add(a, v(u(c))+315)))
	if -1 < bX {
		goto P
	}
	bY = *I(p.Add(a, v(u(c))+304))
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 1))) = b(aa)
	*I(p.Add(a, v(u(c))+308)) = aa
Q:
	bZ = i(*S(p.Add(a, v(u(c))+299)))
	if -1 < bZ {
		goto R
	}
	b0 = *I(p.Add(a, v(u(c))+288))
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 1))) = b(ac)
	*I(p.Add(a, v(u(c))+292)) = ac
S:
	if g == 0 {
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	o = ae
T:
	if o == ae+b1*36 {
		goto g
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn22041(m, e+2, b2, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		o = o + 36
		goto T
	}
a:
	cd = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 299, 1))))
	if -1 < ce {
		goto U
	}
	cf = *I(p.Add(a, v(u(c))+288))
	cg = *I(p.Add(a, v(u(c))+296))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
U:
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 315, 1))))
	if -1 < ch {
		goto V
	}
	ci = *I(p.Add(a, v(u(c))+304))
	cj = *I(p.Add(a, v(u(c))+312))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	return
d:
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 315, 1))))
	if -1 < ca {
		goto W
	}
	cb = *I(p.Add(a, v(u(c))+304))
	cc = *I(p.Add(a, v(u(c))+312))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
W:
	m.G0 = c + 320
	return
h:
	b7 = i(*S(p.Add(a, v(u(c))+299)))
	if -1 < b7 {
		goto d
	}
	b8 = *I(p.Add(a, v(u(c))+288))
	b9 = *I(p.Add(a, v(u(c))+296))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
	goto d
i:
	T = 0
	h = T
	f = R
	g = T
	goto e
c:
	R = 0
	goto i
f:
	h = A
	f = k
	g = 0
	goto e
j:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	A = bE
	goto f
b:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	A = bD
	goto f
r:
	bB = Fn7953(m, c+288, 102583, 20)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
E:
	bz = Fn7953(m, c+288, 1529573, 20)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
D:
	bt = Fn7953(m, c+288, 1529478, 19)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 232, 4)))
	if Q != 0 {
		goto X
	}
	z = 1017136
Y:
	bw = Fn9478(m, z)
	a = m.M
	bx = Fn7953(m, c+288, z, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
A:
	br = Fn7953(m, c+288, 1532012, 19)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
y:
	bl = Fn7953(m, c+288, 1534298, 32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 232, 4)))
	bo = Fn9478(m, P)
	a = m.M
	bp = Fn7953(m, c+288, P, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
C:
	bi = Fn7953(m, c+288, 1535109, 19)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	R = bk
	goto i
n:
	bc = Fn7953(m, c+288, 1531875, 23)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 232, 4)))
	if O != 0 {
		goto Z
	}
	y = 1017136
aa:
	bf = Fn9478(m, y)
	a = m.M
	bg = Fn7953(m, c+288, y, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
s:
	a5 = Fn7953(m, c+288, 1531736, 40)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 232, 4)))
	if N != 0 {
		goto ab
	}
	x = 1017136
ac:
	a8 = Fn9478(m, x)
	a = m.M
	a9 = Fn7953(m, c+288, x, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	A = bb
	goto f
o:
	aZ = Fn7953(m, c+288, 1533382, 24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 232, 4)))
	if L != 0 {
		goto ad
	}
	w = 1017136
ae:
	a2 = Fn9478(m, w)
	a = m.M
	a3 = Fn7953(m, c+288, w, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
t:
	aX = Fn7953(m, c+288, 1539728, 42)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto j
u:
	aV = Fn7953(m, c+288, 1539771, 40)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto j
v:
	aT = Fn7953(m, c+288, 1378071, 22)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
x:
	aO = Fn7953(m, c+288, 1534331, 22)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if s == 0 {
		goto b
	}
	if s == 2 {
		goto af
	}
	K = 983370
ag:
	if s == 1 {
		goto ah
	}
	t = K
ai:
	aQ = Fn9478(m, t)
	a = m.M
	aR = Fn7953(m, c+288, t, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
p:
	aM = Fn7953(m, c+288, 1529944, 36)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
q:
	aK = Fn7953(m, c+288, 1529434, 28)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
B:
	aD = Fn7953(m, c+288, 1533605, 24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 232, 4)))
	aG = Fn9478(m, H)
	a = m.M
	aH = Fn7953(m, c+288, H, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(d))+96))
	h = aJ
	f = k
	g = G
	goto e
w:
	aB = Fn7953(m, c+288, 770432, 16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
m:
	av = Fn7953(m, c+288, 1538948, 30)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 232, 4)))
	if F != 0 {
		goto aj
	}
	r = 1017136
ak:
	ay = Fn9478(m, r)
	a = m.M
	az = Fn7953(m, c+288, r, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
z:
	ao = Fn7953(m, c+288, 1529747, 25)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
	*J(p.Add(a, u(c))) = ck
	aq = Fn9423(m, c+32, 256, 47650, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = c + 32
	as = Fn9478(m, E)
	a = m.M
	at = Fn7953(m, c+288, E, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
aj:
	r = F
	goto ak
af:
	K = 953393
	goto ag
ah:
	t = 834236
	goto ai
ad:
	w = L
	goto ae
ab:
	x = N
	goto ac
Z:
	y = O
	goto aa
X:
	z = Q
	goto Y
H:
	W = bL
	goto I
J:
	X = bN
	goto K
L:
	Y = bS
	goto M
N:
	Z = bU
	goto O
P:
	ab = 0
	*B(p.Add(a, v(u(c))+315)) = b(ab)
	*B(p.Add(a, v(u(c))+304)) = b(ab)
	goto Q
R:
	ad = 0
	*B(p.Add(a, v(u(c))+299)) = b(ad)
	*B(p.Add(a, v(u(c))+288)) = b(ad)
	goto S
g:
	if f == 0 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	q = af
al:
	if q == af+b4<<3 {
		goto k
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn22041(m, e+2, b5, l2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	q = q + 8
	goto al
k:
	if h != 0 {
		e = e + 1
		d = h
		goto l
	}
	goto h
	goto h
}
func Fn22467(m *base.Module, l0 int32) int32 {
	a := m.M
	var a8, c, a9, O, ad, ae, ba, bb, af, bc, D, h, bd, be, ag, ah i
	var s, ai, aj, bf, bg, bh, ak, bi, E, al, bj, bk, am, an, ao, bl i
	var bm, bn, bo, P, ap, bp, bq, d, br, bs, aq, ar, as, at, F, au i
	var av, aw, ax, bt, bu, ay, az, t, bv, bw, bx, by, aA, aB, bz, bA i
	var bB, bC, bD, aC, bE, bF, bG, bH, bI, bJ, bK, aD, bL, G, bM, bN i
	var bO, bP, bQ, bR, bS, k, bT, bU, bV, bW, Q, bX, aE, aF, bY, R i
	var aG, bZ, aH, b0, b1, b2, aI, aJ, aK, b3, S, aL, b4, aM, b5, b6 i
	var b7, aN, aO, b8, b9, aP, J, e, ca, cb, aQ, cc, cd, ce, aR, K i
	var aS, T, aT, cf, cg, ch, ci, V, aU, cj, ck, aV, W, L, aW, aX i
	var X, cl, aY, aZ, cm, cn, Y, Z, a0, a1, a2, a3, aa, co, a4, cp i
	var cq, cr, cs, ct, cu, cv, cw, cx, l, cy, cz, cA, cB, n, cC, cD i
	var cE, cF, o, cG, cH, cI, cJ, q, cK, cL, r, cM, a5, cN, cO, cP i
	var a6, cQ, f, cR, w, cS, cT, x, y, cU, cV, z, cW, cX, N, ab i
	var cY, A, g, cZ, c0, ac, a7, c1, c2, C i
	_ = bw
	a8 = m.G0
	c = a8 - 32
	m.G0 = c
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 165, 1))))
	if a9 != 0 {
		goto w
	}
	O = l0 + 60
	ad = 0
x:
	ae = i(*B(p.Add(a, v(u(l0))+37)))
	ba = *I(p.Add(a, v(u(l0))+128))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4)))
	if bb == 0 {
		goto y
	}
	af = -1
	bc = *I(p.Add(a, v(u(l0))+28))
	D = i(j(af<<(uint(bc)%32)) ^ j(af))
	h = *I(p.Add(a, v(u(l0))+24))
	bd = *I(p.Add(a, v(u(l0))+136))
	if bd == 0 {
		goto o
	}
	be = *I(p.Add(a, v(u(l0))+20))
	if ae&1 != 0 {
		goto z
	}
	ag = 0
A:
	ah = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 260, 4))) = ai
	aj = *I(p.Add(a, v(u(s))+220))
	if aj == ai {
		goto B
	}
	bf = 1
	*B(p.Add(a, v(u(s))+257)) = b(bf)
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 1))) = b(bg)
B:
	*I(p.Add(a, v(u(s))+240)) = 0
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 56, 4)))
	ak = Fn14719(m, s, bh, ag, D, 3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ak != 0 {
		k = ak
		goto h
	}
	E = *I(p.Add(a, v(u(l0))+136))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	if al == 0 {
		goto i
	}
	bj = *I(p.Add(a, v(u(E))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = bj
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = al & D
	bk = i(*H(p.Add(a, v(u(E))+12)))
	if bk&8 != 0 {
		goto C
	}
	am = 3
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = am
	an = i(*H(p.Add(a, v(u(E))+10)))
	if u(h) < u(an) {
		goto E
	}
	ao = an
F:
	*I(p.Add(a, v(u(c))+20)) = ao
	bl = *I(p.Add(a, v(u(l0))+8))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	bn = Fn14803(m, bm, c+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn < 1 {
		goto i
	}
o:
	P = *I(p.Add(a, v(u(l0))+132))
	ap = *I(p.Add(a, v(u(l0))+128))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	if P != bp {
		goto G
	}
	*I(p.Add(a, v(u(l0))+136)) = 0
	ac = 137
p:
	a7 = Fn18612(m, l0, ac)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if a7 != -1 {
		C = a7
		goto d
	}
	c2 = 1
	*B(p.Add(a, v(u(l0))+165)) = b(c2)
w:
	C = -1
d:
	m.G0 = c + 32
	return C
q:
	C = 0
	goto d
H:
	if g == 0 {
		goto q
	}
	ac = g
	goto p
e:
	cZ = *I(p.Add(a, v(u(l0))+4))
	c0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cZ, i(6288), 4)))))
	if c0 != 0 {
		goto r
	}
	if base.B2i32(g != 137)&base.B2i32(g != 120) != 0 {
		goto r
	}
	if A != 0 {
		ad = A
		goto x
	}
r:
	goto H
s:
	bT = *I(p.Add(a, v(u(l0))+16))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 52, 4)))
	bV = *I(p.Add(a, v(u(l0))+32))
	bW = *I(p.Add(a, v(u(l0))+24))
	Q = Fn16217(m, bU, bV, bW, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.MemoryFill(m, O, i(0), i(65))
	aE = *I(p.Add(a, v(u(l0))+156))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	if aF == 0 {
		goto I
	}
	bY = *I(p.Add(a, v(u(aE))+4))
	R = bY
	aG = aF << 2
J:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 160, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 16, 4)))
	m.T0[b1].(func(*base.Module, i))(m, aH)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aI = aG + -4
	if aI != 0 {
		R = R + 4
		aG = aI
		goto J
	}
I:
	aJ = *I(p.Add(a, v(u(l0))+160))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 4)))
	if aK == 0 {
		goto K
	}
	b3 = *I(p.Add(a, v(u(aJ))+4))
	S = b3
	aL = aK << 2
L:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 160, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 16, 4)))
	m.T0[b6].(func(*base.Module, i))(m, aM)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aN = aL + -4
	if aN != 0 {
		S = S + 4
		aL = aN
		goto L
	}
K:
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(aO)
	*B(p.Add(a, u(c))) = b(aO)
	b8 = *I(p.Add(a, v(u(l0))+4))
	b9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b8, i(6288), 4)))))
	if b9 != 0 {
		goto M
	}
	aP = 0
	J = aP
	e = aP
t:
	ca = i(*B(p.Add(a, v(u(l0))+124)))
	if ca != 0 {
		N = J
		ab = e
		goto j
	}
	cb = *I(p.Add(a, v(u(l0))+52))
	if cb == 0 {
		goto u
	}
	aQ = *I(p.Add(a, v(u(l0))+144))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	if cc == 0 {
		goto b
	}
	cd = *I(p.Add(a, v(u(l0))+20))
	ce = *I(p.Add(a, v(u(l0))+24))
	aR = 0
	K = aR
	aS = aR
	T = cd + ce
	aT = aQ
N:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf+K)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(O+K)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(ch+ci<<2)), 0, 4)))
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 2))))
	if aU == 0 {
		goto O
	}
	cj = *I(p.Add(a, u(V)))
	base.MemoryCopy(m, T, cj, aU)
O:
	ck = i(*H(p.Add(a, v(u(V))+8)))
	aV = aS + 1
	W = *I(p.Add(a, v(u(l0))+144))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	if u(aV) < u(L) {
		K = K + 4
		aS = aV
		T = T + ck
		aT = W
		goto N
	}
	aW = L + -1
	if aW < 0 {
		goto b
	}
	aX = aW << 2
	X = O + aX
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aY = cl + 1
	*I(p.Add(a, u(X))) = aY
	aZ = *I(p.Add(a, v(u(W))+4))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+aX)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 8, 4)))
	if aY != cn {
		goto b
	}
	Y = X
	Z = aZ + L<<2 + -8
	a0 = L
P:
	a1 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = a1
	a2 = a0 + -1
	if a2 == a1 {
		goto u
	}
	a3 = -4
	aa = Y + a3
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a4 = co + 1
	*I(p.Add(a, u(aa))) = a4
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 8, 4)))
	if a4 != cq {
		goto b
	}
	Y = aa
	Z = Z + a3
	a0 = a2
	goto P
h:
	if k == 120 {
		A = ad
		g = k
		goto e
	}
	if k != 0 {
		ac = k
		goto p
	}
	goto s
v:
	bN = *I(p.Add(a, v(u(l0))+20))
	bO = *I(p.Add(a, v(u(l0))+8))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 56, 4)))
	bQ = *I(p.Add(a, v(u(l0))+16))
	bR = *I(p.Add(a, v(u(l0))+24))
	Fn16211(m, bN, bP, bQ, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto s
i:
	bM = 1
	*B(p.Add(a, v(u(l0))+37)) = b(bM)
	goto v
k:
	if G != 0 {
		k = G
		goto h
	}
	goto i
y:
	if ae&1 != 0 {
		goto Q
	}
	aB = *I(p.Add(a, v(u(l0))+8))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 56, 4)))
	bB = Fn14716(m, bz, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	G = bB
	goto k
z:
	ag = be
	goto A
a:
	return 0
C:
	am = 4
	goto D
E:
	ao = h
	goto F
G:
	*I(p.Add(a, v(u(l0))+132)) = P + 1
	bq = *I(p.Add(a, v(u(ap))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(bq+P<<2)), 0, 4)))
	*I(p.Add(a, v(u(l0))+136)) = d
	br = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = br
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, u(c))) = bs
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aq & D
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, v(u(c))+8)) = ar & D
	as = i(*H(p.Add(a, v(u(d))+8)))
	if u(h) < u(as) {
		goto R
	}
	at = as
S:
	*I(p.Add(a, v(u(c))+20)) = at
	F = i(*H(p.Add(a, v(u(d))+12)))
	if F&8 != 0 {
		goto T
	}
	au = 3
U:
	*I(p.Add(a, v(u(c))+12)) = au
	av = i(*H(p.Add(a, v(u(d))+10)))
	if u(h) < u(av) {
		goto V
	}
	aw = av
W:
	*I(p.Add(a, v(u(c))+4)) = aw
	if F&4 != 0 {
		goto X
	}
	ax = i(u(F^-1)>>5) & 1
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = ax
	bt = *I(p.Add(a, v(u(l0))+8))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	if aq != 0 {
		goto Z
	}
	ay = 0
aa:
	if ar != 0 {
		goto ab
	}
	az = 0
ac:
	t = Fn14804(m, bu, ay, az, i(u(F&32)>>5), 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = base.B2i32(t == 137)
	if t == 137 {
		goto ad
	}
	bx = *I(p.Add(a, v(u(l0))+136))
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(bx)), 12, 2))))
	aA = 48
	if by&aA != aA {
		G = t
		goto k
	}
ad:
	*I(p.Add(a, v(u(l0))+136)) = 0
	if t == 137 {
		goto o
	}
	G = t
	goto k
R:
	at = h
	goto S
T:
	au = 4
	goto U
V:
	aw = h
	goto W
X:
	ax = 3
	goto Y
Z:
	ay = c + 16
	goto aa
ab:
	az = c
	goto ac
Q:
	bD = i(*B(p.Add(a, v(u(l0))+164)))
	aC = *I(p.Add(a, v(u(l0))+8))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	bF = *I(p.Add(a, v(u(l0))+16))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 52, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 56, 4)))
	bI = *I(p.Add(a, v(u(l0))+20))
	bJ = *I(p.Add(a, v(u(l0))+24))
	bK = *I(p.Add(a, v(u(l0))+28))
	aD = Fn22559(m, bD, bE, bG, bH, bI, bJ, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aD == 0 {
		goto v
	}
	k = aD
	goto h
M:
	A = Q
	g = 0
	goto e
j:
	cY = i(*B(p.Add(a, v(u(l0))+124)))
	if cY != 1 {
		A = Q
		g = N
		goto e
	}
	if ab&1 == 0 {
		A = Q
		g = N
		goto e
	}
	goto q
ae:
	N = z
	ab = e
	goto j
b:
	cs = *I(p.Add(a, v(u(l0))+156))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 8, 4)))
	if ct != 0 {
		goto af
	}
	cu = *I(p.Add(a, v(u(l0))+160))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 8, 4)))
	if cv == 0 {
		goto ag
	}
	cw = i(*B(p.Add(a, v(u(l0))+48)))
	if cw != 0 {
		goto l
	}
ah:
	o = Fn22470(m, l0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if o == 120 {
		z = o
		goto f
	}
	if o == 137 {
		z = o
		goto f
	}
	if o != 0 {
		w = o
		goto c
	}
	Fn22471(m, l0, c)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, v(u(l0))+156))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 8, 4)))
	if cJ == 0 {
		goto m
	}
ai:
	q = Fn22468(m, l0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if q == 137 {
		r = q
		goto g
	}
	if q == 120 {
		r = q
		goto g
	}
	if q != 0 {
		w = q
		goto c
	}
	Fn22469(m, l0, c+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
m:
	r = 0
g:
	x = r
	y = base.B2i32(r == 0) | e
n:
	cU = *I(p.Add(a, v(u(l0))+4))
	cV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cU, i(6288), 4)))))
	if cV == 0 {
		J = x
		e = y
		goto t
	}
	N = x
	ab = y
	goto j
u:
	cr = 1
	*B(p.Add(a, v(u(l0))+124)) = b(cr)
	goto b
f:
	cW = *I(p.Add(a, v(u(l0))+4))
	cX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cW, i(6288), 4)))))
	if cX == 0 {
		J = z
		goto t
	}
	goto ae
c:
	cS = Fn18612(m, l0, w)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	C = cS
	goto d
ag:
	cM = *I(p.Add(a, v(u(l0))+52))
	if cM == 0 {
		x = J
		y = e
		goto n
	}
	a5 = *I(p.Add(a, v(u(l0))+8))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 56, 4)))
	cP = *I(p.Add(a, v(u(l0))+20))
	a6 = -1
	cQ = *I(p.Add(a, v(u(l0))+152))
	f = Fn14719(m, cN, cO, cP, i(j(a6<<(uint(cQ)%32))^j(a6)), 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if f == 120 {
		x = f
		y = e
		goto n
	}
	if f == 137 {
		x = f
		y = e
		goto n
	}
	if f == 0 {
		C = f
		goto d
	}
	w = f
	goto c
aj:
	cE = *I(p.Add(a, v(u(l0))+160))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 8, 4)))
	if cF == 0 {
		goto ai
	}
	goto ah
l:
	n = Fn22470(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if n == 137 {
		r = n
		goto g
	}
	if n == 120 {
		r = n
		goto g
	}
	if n != 0 {
		w = n
		goto c
	}
	Fn22471(m, l0, c)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto m
af:
	cx = i(*B(p.Add(a, v(u(l0))+48)))
	if cx != 1 {
		goto aj
	}
	l = Fn22468(m, l0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if l == 120 {
		z = l
		goto f
	}
	if l == 137 {
		z = l
		goto f
	}
	if l != 0 {
		w = l
		goto c
	}
	Fn22469(m, l0, c+16)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, v(u(l0))+160))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 8, 4)))
	if cB == 0 {
		goto m
	}
	goto l
	goto l
}
func Fn24873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b7, w, e, b8, O, c, ar, b9, P, Q, a6, a7, as, x, R, y i
	var a8, a9, ba, bb, bc, bd, at, au, z, T, A, be, bf, bg, bh, av i
	var aw, bi, ax, ay, az, U, V, W, C, aA, bj, aB, aC, X, Y, E i
	var aD, bk, aE, aF, bl, bm, bn, bo, Z, aa, ab, bp, bq, br, bs, bt i
	var aG, aH, bu, aI, aJ, aK, aL, aM, ac, h, F, G, k, f, aN, bv i
	var H, aO, aP, ad, bw, bx, aQ, ae, aR, by, b, bz, aS, l, bA, af i
	var ca, aT, bB, bC, cb, bD, bE, aU, bF, ag, bG, aV, cc, aW, bH, aX i
	var aY, cd, ce, cf, cg, ch, ci, cj, ck, ah, bI, bJ, aZ, ai, bK, bL i
	var bM, aj, n, ak, o, cl, cm, J, cn, K, q, bN, bO, bP, al, am i
	var an, bQ i
	var bR, bS, bT, bU, bV, a0, L, bW, ao, a1, ap, a2, a3, r, co, cp d
	var cq, aq, a4, bX d
	var bY, bZ, b0, s, b1, t, b2, b3, N, b4, a5, g, b5, b6, cr j
	b7 = m.G0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if e == 45 {
		goto r
	}
	O = e
	c = w
s:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if O&255 != 48 {
		goto t
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	P = 0
	ac = P
	h = c + 1
	F = b9
	L = d(0)
	g = 0
	G = P
	k = P
	f = P
d:
	if F&255 == 46 {
		goto u
	}
	b = h
	bz = F
	a2 = L
	aS = G
	l = 0
v:
	bA = bz & 255
	if bA == 101 {
		goto h
	}
	if bA == 69 {
		goto h
	}
	if aS == 0 {
		goto w
	}
	aj = 0
	n = b
	r = a2
	ak = l
e:
	o = ak + aj
	if -309 < o {
		goto x
	}
	if u(o) < 4294966680 {
		a4 = d(0)
		goto y
	}
	co = *D(p.Add(a, base.MemoryEA(m, v(u((-308-o)<<3)), 10042048, 8)))
	aq = base.F64_div(base.F64_div(r, d(1e+308)), co)
i:
	if base.F64_gt(aq, d(1.7976931348623157e+308)) != 0 {
		bN = n
		goto j
	}
	a4 = aq
y:
	if e == 45 {
		goto z
	}
	bX = a4
A:
	cl = Fn17624(m, l2, bX)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		J = n
		goto a
	}
	K = cl
	q = n
b:
	if K != 0 {
		bQ = q
		goto B
	}
	bO = 16
	bP = q
C:
	al = bO
	am = w
	an = bP
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = am - ar
	bQ = an
B:
	*I(p.Add(a, v(u(l1))+4)) = ar
	*I(p.Add(a, u(l1))) = bQ
	return
r:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	O = b8
	c = w + 1
	goto s
t:
	if 8 < u((O+-49)&255) {
		goto D
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	a6 = -48
	a7 = Q + a6
	as = O&255 + a6
	if e == 45 {
		goto E
	}
	bR = d(0)
	bY = 0
	if u(a7&255) <= 9 {
		goto F
	}
	bV = bR
	b4 = bY
G:
	bu = 0
	aI = bu
	aJ = c + 1
	aK = Q
	a0 = bV
	a5 = b4
	aL = bu
	aM = as
k:
	ac = aI
	h = aJ
	F = aK
	L = a0
	g = a5
	G = aL
	k = 0
	f = aM
	goto d
l:
	b0 = base.I64_extend_i32_u(U)
	if e == 45 {
		goto H
	}
	V = ax
	W = ay
	C = az
	s = b0
I:
	if v(s) < 1844674407370955161 {
		goto J
	}
	if s != 1844674407370955161 {
		Z = V
		aa = W
		ab = C
		N = s
		goto c
	}
	if 53 < u(C&255) {
		Z = V
		aa = W
		ab = C
		N = s
		goto c
	}
J:
	b1 = s*10 + base.I64_extend_i32_u(C)&15
	aA = 1
	bj = V + aA
	aB = W + aA
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if u((aC+-48)&255) < 10 {
		V = bj
		W = aB
		C = aC
		s = b1
		goto I
	}
	bl = bj
	bm = aB
	bn = aC
	b3 = b1
	bo = aA
K:
	ac = bl
	h = bm
	F = bn
	L = d(0)
	g = b3
	G = 0
	k = bo
	f = U
	goto d
F:
	z = 0
	T = Q
	A = as
L:
	if u(A) < 429496729 {
		goto m
	}
	if A == 429496729 {
		goto M
	}
	bi = A
N:
	ax = z
	ay = c + z + 1
	az = T
	U = bi
	goto l
D:
	al = 3
	am = c
	an = c
	goto f
E:
	bS = d(0)
	bZ = 0
	if 9 < u(a7&255) {
		bV = bS
		b4 = bZ
		goto G
	}
	x = 0
	R = Q
	y = as
O:
	if u(y) < 214748364 {
		goto n
	}
	if y == 214748364 {
		goto P
	}
	a8 = R
	a9 = y
Q:
	ax = x
	ay = c + x + 1
	az = a8
	U = a9
	goto l
R:
	aI = at
	aJ = c + at + 1
	aK = au
	a0 = bS
	a5 = bZ
	aL = 0
	aM = bd
	goto k
n:
	ba = 255
	bb = 10
	bc = -48
	bd = R&ba + y*bb + bc
	at = x + 1
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+x+2)), 0, 1))))
	if u((au+bc)&ba) < u(bb) {
		x = at
		R = au
		y = bd
		goto O
	}
	goto R
P:
	if u(R&255) <= 56 {
		goto n
	}
	a8 = 57
	a9 = 214748364
	goto Q
S:
	aI = av
	aJ = c + av + 1
	aK = aw
	a0 = bR
	a5 = bY
	aL = 0
	aM = bh
	goto k
m:
	be = 255
	bf = 10
	bg = -48
	bh = T&be + A*bf + bg
	av = z + 1
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+z+2)), 0, 1))))
	if u((aw+bg)&be) < u(bf) {
		z = av
		T = aw
		A = bh
		goto L
	}
	goto S
M:
	if 53 < u(T&255) {
		bi = 429496729
		goto N
	}
	goto m
c:
	bp = aa
	bq = ab
	bT = base.F64_convert_i64_u(N)
T:
	br = 255
	bs = -48
	bU = base.F64_add(base.F64_mul(bT, d(10)), base.F64_convert_i32_u(bq&br+bs))
	bt = 1
	aG = bp + bt
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if u((aH+bs)&br) < 10 {
		bp = aG
		bq = aH
		bT = bU
		goto T
	}
	ac = Z
	h = aG
	F = aH
	L = bU
	g = N
	G = bt
	k = 1
	f = U
	goto d
H:
	X = ax
	Y = ay
	E = az
	t = b0
U:
	if v(t) < 922337203685477580 {
		goto V
	}
	if t != 922337203685477580 {
		Z = X
		aa = Y
		ab = E
		N = t
		goto c
	}
	if 56 < u(E&255) {
		Z = X
		aa = Y
		ab = E
		N = t
		goto c
	}
V:
	b2 = t*10 + base.I64_extend_i32_u(E)&15
	aD = 1
	bk = X + aD
	aE = Y + aD
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if u((aF+-48)&255) < 10 {
		X = bk
		Y = aE
		E = aF
		t = b2
		goto U
	}
	bl = bk
	bm = aE
	bn = aF
	b3 = b2
	bo = aD
	goto K
j:
	bO = 13
	bP = bN
	goto C
a:
	cn = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b7
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = ar
	*I(p.Add(a, u(l1))) = J
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	return
u:
	aN = h + 1
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	if !(245 < u((bv+-58)&255)) {
		al = 14
		am = aN
		an = aN
		goto f
	}
	if k != 0 {
		goto W
	}
	b5 = base.I64_extend_i32_u(f)
X:
	if G != 0 {
		goto Y
	}
	bW = base.F64_convert_i64_u(b5)
Z:
	H = ac
	aO = aN
	aP = bv
	ao = bW
	ad = 0
aa:
	bw = aP & 255
	if u(bw) <= 57 {
		goto ab
	}
	b = aO
	bz = aP
	a2 = ao
	aS = 1
	l = ad
	goto v
W:
	b5 = g
	goto X
Y:
	bW = L
	goto Z
ac:
	aj = 0
	n = aR
	r = ap
	ak = ae
	goto e
ab:
	if 16 < H {
		aQ = H
		ap = ao
		ae = ad
		goto o
	}
	bx = ad + -1
	a1 = base.F64_add(base.F64_mul(ao, d(10)), base.F64_convert_i32_u(bw+-48))
	if base.F64_gt(a1, d(0)) == 0 {
		aQ = H
		ap = a1
		ae = bx
		goto o
	}
	aQ = H + 1
	ap = a1
	ae = bx
o:
	aR = aO + 1
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if 47 < by {
		H = aQ
		aO = aR
		aP = by
		ao = ap
		ad = ae
		goto aa
	}
	goto ac
p:
	aZ = bI&255 + -48
	ai = b + bJ
ad:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if 9 < u((bK+-48)&255) {
		aj = aZ
		n = ai
		r = a3
		ak = l
		goto e
	}
	bL = ai + 1
	bM = aZ*10 + bK + -48
	if bM <= 308-l {
		aZ = bM
		ai = bL
		goto ad
	}
	bN = bL
	goto j
ae:
	bI = af
	bJ = 2
	goto p
g:
	al = 15
	am = ah
	an = ah
	goto f
af:
	ah = b + 2
	goto g
w:
	if k == 0 {
		goto ag
	}
	if e != 45 {
		goto ah
	}
	cd = Fn17620(m, l2, 0-g)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		J = b
		goto a
	}
	K = cd
	q = b
	goto b
h:
	if k != 0 {
		goto ai
	}
	b6 = base.I64_extend_i32_u(f)
aj:
	if aS != 0 {
		goto ak
	}
	a3 = base.F64_convert_i64_u(b6)
al:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if af == 43 {
		goto am
	}
	if af != 45 {
		goto an
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aT = ca + -48
	if u(aT&255) < 10 {
		goto ao
	}
	ah = b + 2
	goto g
ai:
	b6 = g
	goto aj
ak:
	a3 = a2
	goto al
ao:
	bC = b + 3
	cb = base.I32_div_s(l+2147483639, i(10))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if u((bD+-48)&255) <= 9 {
		goto ap
	}
	aX = aT
	aY = bC
q:
	aj = 0 - aX
	n = aY
	r = a3
	ak = l
	goto e
an:
	if u((af+-48)&255) < 10 {
		goto ae
	}
	ah = b + 1
	goto g
am:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if 10 <= u((bB+-48)&255) {
		goto af
	}
	bI = bB
	bJ = 3
	goto p
ap:
	bE = aT
	aU = bC
	bF = bD
aq:
	ag = bF&255 + bE*10 + -48
	if ag <= cb {
		goto ar
	}
	bG = aU
as:
	aV = bG + 1
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if u((cc+-48)&255) < 10 {
		bG = aV
		goto as
	}
	aX = ag
	aY = aV
	goto q
at:
	aX = ag
	aY = aW
	goto q
ar:
	aW = aU + 1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	if u((bH+-48)&255) < 10 {
		bE = ag
		aU = aW
		bF = bH
		goto aq
	}
	goto at
ag:
	if e != 45 {
		goto au
	}
	ch = Fn17622(m, l2, 0-f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		J = b
		goto a
	}
	K = ch
	q = b
	goto b
ah:
	cf = Fn17621(m, l2, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		J = b
		goto a
	}
	K = cf
	q = b
	goto b
au:
	cj = Fn17623(m, l2, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		J = b
		goto a
	}
	K = cj
	q = b
	goto b
x:
	if !(o < 0) {
		cp = *D(p.Add(a, base.MemoryEA(m, v(u(o<<3)), 10042048, 8)))
		aq = base.F64_mul(r, cp)
		goto i
	}
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(10042048-o<<3)), 0, 8)))
	aq = base.F64_div(r, cq)
	goto i
z:
	bX = base.F64_neg(a4)
	goto A
}
func Fn27215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aY, c, aZ, a0, l, a1, a2, A, aj, a3, ak, a4, d, a5, a6, a7 i
	var al, a8, n, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, am i
	var bl, o, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, an, bx, by i
	var bz, f, bA, C, bB, ao, bC, ap, bD, bE, bF, aq, ar, D, q, bG i
	var bH, E, bI, bJ, F, bK, T, bL, bM, bN, as, e, at, au, V, bO i
	var bP, bQ, bR, bS, W, bT, bU, av, bV, bW, aw, r, ax, s, G, ay i
	var X, bX, Y, az, aA, t, bY, bZ, b0, Z, K, aB, aa, ab, aC, aD i
	var ac, b1, aE, b2, b3, b4, aF, aG, b5, L, aH, b6, b7, ad, N, aI i
	var ae, b8, aJ, b9, aK, aL, ca, cb, aM, cc, cd, O, aN, ce, cf, aO i
	var cg, ch, ci, cj, af, ck, cl, cm, cn, co, cp, cq, cr, P, cs, ag i
	var ct, cu, cv, aP, Q, w, aQ, x, cw, cx, aR, cy, ah, aS, cz, cA i
	var cB, cC, aT, aU, R, y, aV, z, cD, cE, aW, cF, ai, aX, cG, g i
	var cH, cI i
	var cJ, cK, cL, cM, cN, cO j
	_, _, _, _ = bp, bB, ca, cl
	aY = m.G0
	c = aY - 48
	m.G0 = c
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	l = Fn18321(m, c+32, aZ, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto g
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if A < 0 {
		goto p
	}
	aj = A
q:
	switch aj {
	case 0:
		d = 0
		goto h
	case 1:
		goto r
	default:
	}
	d = 1
h:
	if -1 < A {
		goto s
	}
	a5 = *I(p.Add(a, u(l)))
	Fn9058(m, a5)
	a = m.M
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 60, 4)))
	al = m.T0[a7].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	n = Fn11138(m, c+20, 263085)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 40, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i) i)(m, al, n)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto t
	}
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bh {
		goto u
	}
	bi = *I(p.Add(a, u(n)))
	Fn9058(m, bi)
	a = m.M
u:
	if bc == 0 {
		goto v
	}
	bj = *I(p.Add(a, u(l1)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 60, 4)))
	am = m.T0[bk].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	o = Fn11138(m, c+20, 263085)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 52, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i) i)(m, am, o, c+32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto w
	}
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < by {
		goto i
	}
	bz = *I(p.Add(a, u(o)))
	Fn9058(m, bz)
	a = m.M
i:
	f = 0
	bA = *I(p.Add(a, v(u(c))+36))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	bB = base.B2i32(C < f)
	if C < f {
		goto x
	}
	ao = C
y:
	switch ao {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if d == 0 {
		goto e
	}
	g = f
c:
	cH = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < cH {
		goto B
	}
	cI = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, cI)
	a = m.M
B:
	m.G0 = c + 48
	return g
r:
	a3 = *I(p.Add(a, u(l)))
	if A < 0 {
		goto C
	}
	ak = l
D:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	d = base.B2i32(a4&223 != 78)
	goto h
g:
	return 0
p:
	aj = a2
	goto q
C:
	ak = a3
	goto D
j:
	*I(p.Add(a, v(u(c))+8)) = c + 20
	aU = c + 8
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if y == 0 {
		goto E
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if y == aV {
		ai = y
		aX = R
		goto F
	}
	z = aV + -12
G:
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(z+11)), 0, 1))))
	if -1 < cD {
		goto H
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, cE)
	a = m.M
H:
	if z != y {
		z = z + -12
		goto G
	}
	aW = *I(p.Add(a, u(aU)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	ai = cF
	aX = aW
F:
	*I(p.Add(a, v(u(R))+4)) = y
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	Fn9018(m, ai, cG-ai)
	a = m.M
E:
	g = aT
	goto c
f:
	aT = 1
	goto j
b:
	cA = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < cB {
		goto I
	}
	cC = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, cC)
	a = m.M
I:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto g
t:
	be = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bf {
		goto J
	}
	bg = *I(p.Add(a, u(n)))
	Fn9058(m, bg)
	a = m.M
J:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto b
v:
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bu {
		goto K
	}
	*I(p.Add(a, v(u(c))+36)) = 1
	bv = *I(p.Add(a, v(u(c))+32))
	an = bv
L:
	bx = 78
	*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))) = h(bx)
	goto i
w:
	br = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bs {
		goto M
	}
	bt = *I(p.Add(a, u(o)))
	Fn9058(m, bt)
	a = m.M
M:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto b
K:
	bw = 1
	*B(p.Add(a, v(u(c))+43)) = b(bw)
	an = c + 32
	goto L
e:
	bE = Fn51563(m, l0, l1, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		g = 1
		goto c
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if aq == ar {
		g = 0
		goto c
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	D = l5 + 4
	q = aq
N:
	if q != ar {
		goto O
	}
	bG = *I(p.Add(a, v(u(c))+24))
	bH = *I(p.Add(a, v(u(c))+20))
	E = bH
P:
	if E != bG {
		goto Q
	}
	cL = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	bI = Fn15020(m, l0+776, l5, cL)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto R
	}
	goto f
A:
	bC = *I(p.Add(a, v(u(c))+32))
	if C < f {
		goto S
	}
	ap = c + 32
T:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if d == base.B2i32(bD&223 != 78) {
		g = f
		goto c
	}
	goto e
z:
	if d != 0 {
		goto e
	}
	g = f
	goto c
x:
	ao = bA
	goto y
S:
	ap = bC
	goto T
U:
	q = q + 48
	goto N
a:
	cv = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = c + 20
	aP = c + 44
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if w == 0 {
		goto V
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if w == aQ {
		ah = w
		aS = Q
		goto W
	}
	x = aQ + -12
X:
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(x+11)), 0, 1))))
	if -1 < cw {
		goto Y
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, cx)
	a = m.M
Y:
	if x != w {
		x = x + -12
		goto X
	}
	aR = *I(p.Add(a, u(aP)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	ah = cy
	aS = aR
W:
	*I(p.Add(a, v(u(Q))+4)) = w
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	Fn9018(m, ah, cz-ah)
	a = m.M
V:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto b
O:
	P = Fn51576(m, l0, q, 6)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4))) = ag
	if ag == 0 {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4))) = P + 8
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4))) = P
	ct = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = ct + 1
	Fn25388(m, c+20, q+32)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto U
R:
	bM = *I(p.Add(a, v(u(l2))+4))
	bN = *I(p.Add(a, u(l2)))
	as = *I(p.Add(a, v(u(l0))+1028))
	e = bN
aa:
	if e == bM {
		goto ab
	}
	*J(p.Add(a, v(u(c))+8)) = 0
	at = e + 32
	au = 8
	V = e + au
	bO = Fn46957(m, as, at, V, c+au)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, v(u(c))+8))
	if bO|base.B2i32(bQ == 0) != 0 {
		goto k
	}
	bR = Fn46958(m, as, at, V, c+8|4)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto k
	}
	W = *I(p.Add(a, v(u(c))+8))
	if W != 0 {
		goto ac
	}
k:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if bU < 0 {
		goto ad
	}
	av = V
ae:
	*I(p.Add(a, u(c))) = av
	Fn52178(m, 1109, 0, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = bW
	goto f
Q:
	F = Fn51577(m, l0, E)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4))) = T
	if T == 0 {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4))) = F + 8
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4))) = F
	bL = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = bL + 1
	E = E + 12
	goto P
l:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aC = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, v(u(l2))+4))
	if aC == aD {
		goto d
	}
	ac = aC
ag:
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+44)), 0, 1))))
	if b1 != d {
		goto ah
	}
	aE = ac + 48
	if aE == aD {
		goto d
	}
	ac = aE
	goto ag
ac:
	aw = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if u(ax) <= u(r) {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aw
	*I(p.Add(a, u(r))) = W
	ab = r + 8
m:
	*I(p.Add(a, v(u(l3))+4)) = ab
	e = e + 48
	goto aa
ad:
	av = bT
	goto ae
ai:
	s = *I(p.Add(a, u(l3)))
	G = r - s
	ay = G >> 3
	X = ay + 1
	if u(X) < 536870912 {
		goto aj
	}
	Fn27219(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto l
aj:
	Y = ax - s
	az = Y >> 2
	if u(X) < u(az) {
		goto ak
	}
	aA = X
al:
	if u(Y) < 2147483640 {
		goto am
	}
	t = 536870911
an:
	if t != 0 {
		goto ao
	}
	Z = 0
ap:
	K = Z + G
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = aw
	*I(p.Add(a, u(K))) = W
	aB = K - ay<<3
	if G == 0 {
		goto aq
	}
	base.MemoryCopy(m, aB, s, G)
aq:
	*I(p.Add(a, v(u(l3))+8)) = Z + t<<3
	aa = K + 8
	*I(p.Add(a, v(u(l3))+4)) = aa
	*I(p.Add(a, u(l3))) = aB
	if s == 0 {
		ab = aa
		goto m
	}
	Fn9018(m, s, Y)
	a = m.M
	ab = aa
	goto m
ao:
	if u(t) < 536870912 {
		goto ar
	}
	Fn9770(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto l
ak:
	aA = az
	goto al
am:
	t = aA
	goto an
ar:
	bZ = Fn9012(m, t<<3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Z = bZ
	goto ap
d:
	if d != 0 {
		goto as
	}
	aM = 862720
at:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	cd = *I(p.Add(a, u(l3)))
	O = cd
au:
	if O != cc {
		goto av
	}
	aT = 0
	goto j
ah:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818752, 1))))
	if b2 != 1 {
		goto n
	}
	b3 = Fn15151(m, l0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto n
	}
	if d != 0 {
		goto aw
	}
	aF = 3830
ax:
	aG = 0
	Fn52178(m, aF, aG, aG)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto f
n:
	if d != 0 {
		goto d
	}
	L = 3824
	aH = 0
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 52, 4)))
	ad = aH
	N = -40
ay:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(k[9]))), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(k[10]))), 0, 4)))
	if L < ae {
		goto o
	}
	if aI+ae <= L {
		goto o
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 4, 4)))
	aJ = 2
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8+(L-ae)<<(uint(aJ)%32)+ad<<(uint(aJ)%32))), 0, 4)))
	aL = b9
az:
	ca = Fn24115(m, l0, L, aH, 1, aL, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto d
aw:
	aF = 3829
	goto ax
aA:
	aL = 433701
	goto az
o:
	aK = N + 4
	if aK != 0 {
		ad = aI + ad
		N = aK
		goto ay
	}
	goto aA
as:
	aM = 758812
	goto at
av:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce+-148)), 0, 4)))
	aO = aN + cf
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 64, 4)))
	ci = m.T0[ch].(func(*base.Module, i) i)(m, aO)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	af = Fn11138(m, c+8, 389184)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn27220(m, ci, af, aM)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto aB
	}
	cq = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < cq {
		goto aC
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn9058(m, cr)
	a = m.M
aC:
	O = O + 8
	goto au
aB:
	cn = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < co {
		goto aD
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn9058(m, cp)
	a = m.M
aD:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto a
}
func Fn27565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, cQ, c, cR, d, cS, cT, cU, cV, cW, E, cX, ak, cY, aP, cZ i
	var aQ, bD, bE, bF, q, R, e, c0, c1, c2, al, c3, c4, am, bG, T i
	var bH, c5, bI, F, bJ, aR, an, bK, c6, aS, bL, ao, c7, ap, c8, aT i
	var c9, bM, da, db, dc, aq, dd, aU, r, de, A, df, ar, dg, as, dh i
	var at, bN, bO, n, U, au, bP, di, V, bQ, W, dj, X, bR, bS, Y i
	var dk, Z, bT, bU, bV, aa, dl, bW, s, f, g, dm, av, aV, dn, bX i
	var bY, bZ, aW, aX, aw, G, H, ax, b0, do, b1, K, aY, aZ, a0, b2 i
	var b3, b4, b5, b6, a1, b7, b8, t, dp, dq, a2, b9, dr, a3, ca, ds i
	var a4, cb, ay, cc, a5, cd, a6, dt, a7, a8, du, a9, ba, dv, dw, ce i
	var dx, dy, dz, dA, dB, dC, dD, az, dE, dF, aA, cf, ab, cg, dG, ch i
	var L, ci, bb, aB, cj, dH, bc, ck, aC, dI, aD, dJ, bd, dK, cl, dL i
	var dM, C, dN, be, bf, w, dO, D, dP, dQ, aE, dR, aF, cm, cn, o i
	var ac, aG, co, dS, ad, cp, ae, dT, af, cq, cr, ag, dU, ah, cs, ct i
	var cu, ai, dV, cv, x, h, l, dW, aH, bg, dX, cw, cx, cy, bh, bi i
	var aI, N, O, aJ, cz, dY, cA, P, bj, bk, bl, cB, cC, cD, cE, cF i
	var bm, cG, cH, y, dZ, d0, bn, cI, d1, bo, cJ, d2, bp, cK, aK, cL i
	var bq, cM, br, d3, bs, bt, d4, bu, bv, d5, bw, cN, d6, d7, d8, d9 i
	var ea, eb, ec, ed, aL, aM, ee, ef, eg, eh, ei, ej, ek, aj, el, em i
	var z, en, eo, ep, eq, Q, er, aN, es, bx, et, by, cO, cP, bz, eu i
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, bA, bB, bC i
	var eE, eF, eG, eH j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cT, cV, cY, c4, c8, da, dd, dg, dx, dA, dF, dJ, dL, dQ, d6, d9
	_, _, _, _ = eb, ej, el, es
	aO = 0
	cQ = m.G0
	c = cQ - 80
	m.G0 = c
	if l1 == aO {
		bA = aO
		goto i
	}
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if cR == 0 {
		bA = aO
		goto i
	}
	d = Fn9646(m, c+68, l1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
o:
	E = 0
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	cY = base.B2i32(ak < E)
	if ak < E {
		goto D
	}
	aP = ak
E:
	if u(aP) <= u(E) {
		bF = -1
		goto F
	}
	cZ = *I(p.Add(a, u(d)))
	if ak < E {
		goto G
	}
	aQ = d
H:
	bD = Fn9462(m, aQ+E, 58, aP-E)
	a = m.M
	if bD != 0 {
		goto I
	}
	bE = -1
J:
	bF = bE
F:
	q = 0
	R = bF
p:
	if R == -1 {
		goto K
	}
	e = Fn7955(m, c+44, d, 0, R, c+28)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto d
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c2 = *I(p.Add(a, v(u(c))+48))
	al = i(*S(p.Add(a, v(u(c))+55)))
	c3 = 32
	*B(p.Add(a, v(u(c))+28)) = b(c3)
	c4 = base.B2i32(al < 0)
	if al < 0 {
		goto L
	}
	am = e
M:
	if al < 0 {
		goto N
	}
	bG = al
O:
	T = am + bG
	bH = c + 28
	c5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	bI = Fn9462(m, am, c5, T-am)
	a = m.M
	if bI != 0 {
		goto P
	}
	F = T
Q:
	if F == T {
		ao = F
		goto q
	}
	bJ = F + 1
	if bJ == T {
		ao = F
		goto q
	}
	aR = bJ
	an = F
R:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	c6 = i(*B(p.Add(a, u(bH))))
	if bK == c6 {
		aS = an
		goto S
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(bK)
	aS = an + 1
S:
	bL = aR + 1
	if bL != T {
		aR = bL
		an = aS
		goto R
	}
	ao = aS
q:
	c7 = *I(p.Add(a, u(e)))
	ap = i(*S(p.Add(a, v(u(c))+55)))
	c8 = base.B2i32(ap < 0)
	if ap < 0 {
		goto T
	}
	aT = e
U:
	c9 = *I(p.Add(a, v(u(c))+48))
	if ap < 0 {
		goto V
	}
	bM = ap
W:
	da = Fn16251(m, e, ao-aT, aT+bM-ao)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		z = e
		goto a
	}
	dc = *I(p.Add(a, u(e)))
	aq = i(*S(p.Add(a, v(u(c))+55)))
	dd = base.B2i32(aq < 0)
	if aq < 0 {
		goto X
	}
	aU = e
Y:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if r == 33 {
		aj = q
		goto j
	}
	de = *I(p.Add(a, v(u(c))+48))
	if aq < 0 {
		goto Z
	}
	A = aq
aa:
	if A == 0 {
		aj = q
		goto j
	}
	df = *I(p.Add(a, v(u(c))+60))
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	dg = base.B2i32(ar < 0)
	if ar < 0 {
		goto ab
	}
	as = ar
ac:
	if as < A {
		goto g
	}
	dh = *I(p.Add(a, v(u(c))+56))
	if ar < 0 {
		goto ad
	}
	at = c + 56
ae:
	bN = at + as
	bO = as
	n = at
af:
	U = bO - A
	au = U + 1
	bP = 0
	if n&3 == bP {
		goto r
	}
	if au == 0 {
		goto r
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if di != r&255 {
		goto ag
	}
	G = n
	H = au
e:
	ax = G
	b0 = H
ah:
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if do != r&255 {
		goto ai
	}
	K = ax
aj:
	if K == 0 {
		goto g
	}
	aY = 0
	if A == aY {
		a1 = aY
		goto s
	}
	aZ = K
	a0 = aU
	b2 = A
ak:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	if b3 != b4 {
		goto al
	}
	b5 = 1
	b6 = b2 + -1
	if b6 != 0 {
		aZ = aZ + b5
		a0 = a0 + b5
		b2 = b6
		goto ak
	}
	a1 = aY
s:
	if a1 == 0 {
		goto am
	}
	b7 = K + 1
	b8 = bN - b7
	if A <= b8 {
		bO = b8
		n = b7
		goto af
	}
g:
	t = Fn9626(m, c+28)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		z = e
		goto a
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a2 = 0
	b9 = Fn64572(m, dq, 65536, a2, a2)
	a = m.M
	if b9 == a2 {
		goto an
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 8))) = 1
an:
	dr = *I(p.Add(a, u(t)))
	a3 = 0
	ca = Fn64572(m, dr, 2, a3, a3)
	a = m.M
	if ca == a3 {
		goto ao
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 8))) = 15104
ao:
	ds = *I(p.Add(a, u(t)))
	a4 = 0
	cb = Fn64572(m, ds, 128, a4, a4)
	a = m.M
	if cb == a4 {
		goto ap
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 8))) = 123
ap:
	ay = 37
aq:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+i(k[11]))), 0, 1))))
	if cc == 47 {
		goto t
	}
	if cc == 92 {
		goto t
	}
	a5 = -1
	cd = ay + a5
	if cd != a5 {
		ay = cd
		goto aq
	}
	a6 = a5
ar:
	dt = *I(p.Add(a, u(t)))
	a7 = 0
	a8 = Fn64572(m, dt, 64, a7, a7)
	a = m.M
	if a8 == a7 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4))) = 36 - a6
	*I(p.Add(a, u(a8))) = a6 + 512910
as:
	du = *I(p.Add(a, u(t)))
	a9 = 0
	ba = Fn64572(m, du, 256, a9, a9)
	a = m.M
	if ba == a9 {
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4))) = 16
	*I(p.Add(a, u(ba))) = 121516
at:
	dv = *I(p.Add(a, u(e)))
	dw = i(*S(p.Add(a, v(u(c))+55)))
	if dw < 0 {
		goto au
	}
	ce = e
av:
	*I(p.Add(a, v(u(c))+20)) = ce
	*I(p.Add(a, v(u(c))+16)) = l0
	dx = Fn9627(m, t, 15104, c+16)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto aw
	}
	ej = Fn9629(m, t)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		z = e
		goto a
	}
	aj = 1
j:
	el = Fn16251(m, d, 0, R+1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		z = e
		goto a
	}
	Q = 0
	er = *I(p.Add(a, v(u(d))+4))
	aN = i(*S(p.Add(a, v(u(d))+11)))
	es = base.B2i32(aN < Q)
	if aN < Q {
		goto ax
	}
	bx = aN
ay:
	if u(bx) <= u(Q) {
		bz = -1
		goto az
	}
	et = *I(p.Add(a, u(d)))
	if aN < Q {
		goto aA
	}
	by = d
aB:
	cO = Fn9462(m, by+Q, 58, bx-Q)
	a = m.M
	if cO != 0 {
		goto aC
	}
	cP = -1
aD:
	bz = cP
az:
	eu = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < eu {
		q = aj
		R = bz
		goto p
	}
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ev, ew&2147483647)
	a = m.M
	q = aj
	R = bz
	goto p
i:
	m.G0 = c + 80
	return bA & 1
n:
	return 0
u:
	bA = aL
	goto i
d:
	ex = i(m.ExcTag)
	eH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ey = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < ey {
		goto aE
	}
	ez = *I(p.Add(a, v(u(c))+56))
	eA = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, ez, eA&2147483647)
	a = m.M
aE:
	eB = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < eB {
		goto aF
	}
	eC = *I(p.Add(a, u(d)))
	eD = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, eC, eD&2147483647)
	a = m.M
aF:
	{
		m.ExcTag = u(ex)
		m.ExcVals[0] = v(eH)
		m.ExcPending = 1
	}
	goto n
C:
	cV = Fn7950(m, c+56, 10821952, 97)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto d
	}
	goto o
B:
	cT = Fn7950(m, c+56, 10821616, 335)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto d
	}
	goto o
D:
	aP = cX
	goto E
G:
	aQ = cZ
	goto H
I:
	bE = bD - aQ
	goto J
a:
	en = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eo = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < eo {
		goto aG
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	eq = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ep, eq&2147483647)
	a = m.M
aG:
	{
		m.ExcTag = u(en)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	goto d
K:
	dC = *I(p.Add(a, u(d)))
	dD = *I(p.Add(a, v(u(d))+4))
	az = i(*S(p.Add(a, v(u(d))+11)))
	dE = 32
	*B(p.Add(a, v(u(c))+28)) = b(dE)
	dF = base.B2i32(az < 0)
	if az < 0 {
		goto aH
	}
	aA = d
aI:
	if az < 0 {
		goto aJ
	}
	cf = az
aK:
	ab = aA + cf
	cg = c + 28
	dG = i(*S(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))))
	ch = Fn9462(m, aA, dG, ab-aA)
	a = m.M
	if ch != 0 {
		goto aL
	}
	L = ab
aM:
	if L == ab {
		aC = L
		goto v
	}
	ci = L + 1
	if ci == ab {
		aC = L
		goto v
	}
	bb = ci
	aB = L
aN:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	dH = i(*B(p.Add(a, u(cg))))
	if cj == dH {
		bc = aB
		goto aO
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(cj)
	bc = aB + 1
aO:
	ck = bb + 1
	if ck != ab {
		bb = ck
		aB = bc
		goto aN
	}
	aC = bc
v:
	dI = *I(p.Add(a, u(d)))
	aD = i(*S(p.Add(a, v(u(d))+11)))
	dJ = base.B2i32(aD < 0)
	if aD < 0 {
		goto aP
	}
	bd = d
aQ:
	dK = *I(p.Add(a, v(u(d))+4))
	if aD < 0 {
		goto aR
	}
	cl = aD
aS:
	dL = Fn16251(m, d, aC-bd, bd+cl-aC)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto d
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	dN = *I(p.Add(a, u(d)))
	be = i(*S(p.Add(a, v(u(d))+11)))
	if be < 0 {
		goto aT
	}
	bf = d
aU:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	if w == 33 {
		aL = q
		aM = C
		goto k
	}
	dO = *I(p.Add(a, v(u(d))+4))
	if be < 0 {
		goto aV
	}
	D = be
aW:
	if D == 0 {
		aL = q
		aM = C
		goto k
	}
	dP = *I(p.Add(a, v(u(c))+60))
	dQ = base.B2i32(C < 0)
	if C < 0 {
		goto aX
	}
	aE = C
aY:
	if aE < D {
		goto h
	}
	dR = *I(p.Add(a, v(u(c))+56))
	if C < 0 {
		goto aZ
	}
	aF = c + 56
a0:
	cm = aF + aE
	cn = aE
	o = aF
a1:
	ac = cn - D
	aG = ac + 1
	co = 0
	if o&3 == co {
		goto w
	}
	if aG == 0 {
		goto w
	}
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if dS != w&255 {
		goto a2
	}
	N = o
	O = aG
f:
	aJ = N
	cz = O
a3:
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if dY != w&255 {
		goto a4
	}
	P = aJ
a5:
	if P == 0 {
		goto h
	}
	bj = 0
	if D == bj {
		bm = bj
		goto x
	}
	bk = P
	bl = bf
	cB = D
a6:
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	if cC != cD {
		goto a7
	}
	cE = 1
	cF = cB + -1
	if cF != 0 {
		bk = bk + cE
		bl = bl + cE
		cB = cF
		goto a6
	}
	bm = bj
x:
	if bm == 0 {
		goto a8
	}
	cG = P + 1
	cH = cm - cG
	if D <= cH {
		cn = cH
		o = cG
		goto a1
	}
h:
	y = Fn9626(m, c+28)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto d
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bn = 0
	cI = Fn64572(m, d0, 65536, bn, bn)
	a = m.M
	if cI == bn {
		goto a9
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 8))) = 1
a9:
	d1 = *I(p.Add(a, u(y)))
	bo = 0
	cJ = Fn64572(m, d1, 2, bo, bo)
	a = m.M
	if cJ == bo {
		goto ba
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 8))) = 15104
ba:
	d2 = *I(p.Add(a, u(y)))
	bp = 0
	cK = Fn64572(m, d2, 128, bp, bp)
	a = m.M
	if cK == bp {
		goto bb
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 8))) = 132
bb:
	aK = 37
bc:
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+i(k[11]))), 0, 1))))
	if cL == 47 {
		goto y
	}
	if cL == 92 {
		goto y
	}
	bq = -1
	cM = aK + bq
	if cM != bq {
		aK = cM
		goto bc
	}
	br = bq
bd:
	d3 = *I(p.Add(a, u(y)))
	bs = 0
	bt = Fn64572(m, d3, 64, bs, bs)
	a = m.M
	if bt == bs {
		goto be
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4))) = 36 - br
	*I(p.Add(a, u(bt))) = br + 512910
be:
	d4 = *I(p.Add(a, u(y)))
	bu = 0
	bv = Fn64572(m, d4, 256, bu, bu)
	a = m.M
	if bv == bu {
		goto bf
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4))) = 16
	*I(p.Add(a, u(bv))) = 121516
bf:
	d5 = *I(p.Add(a, u(d)))
	bw = i(*S(p.Add(a, v(u(d))+11)))
	*I(p.Add(a, u(c))) = l0
	if bw < 0 {
		goto bg
	}
	cN = d
bh:
	*I(p.Add(a, v(u(c))+4)) = cN
	d6 = Fn9627(m, y, 15104, c)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto bi
	}
	eb = Fn9629(m, y)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		z = bw
		goto a
	}
	ed = i(*B(p.Add(a, v(u(c))+67)))
	aL = 1
	aM = ed
k:
	if -1 < base.I32_extend8_s(aM) {
		goto bj
	}
	ee = *I(p.Add(a, v(u(c))+56))
	ef = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, ee, ef&2147483647)
	a = m.M
bj:
	eg = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < eg {
		goto u
	}
	eh = *I(p.Add(a, u(d)))
	ei = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, eh, ei&2147483647)
	a = m.M
	goto u
L:
	am = c1
	goto M
N:
	bG = c2
	goto O
P:
	F = bI
	goto Q
T:
	aT = c7
	goto U
V:
	bM = c9
	goto W
X:
	aU = dc
	goto Y
Z:
	A = de
	goto aa
ab:
	as = df
	goto ac
ad:
	at = dh
	goto ae
am:
	if K == bN {
		goto g
	}
	if K-at != -1 {
		aj = q
		goto j
	}
	goto g
l:
	K = 0
	goto aj
b:
	if s == 0 {
		goto l
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if dm == r&255 {
		aX = f
		aw = g
		goto z
	}
	if u(g) < 4 {
		aX = f
		aw = g
		goto z
	}
	av = f
	aV = g
bk:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bX = dn ^ r&255*16843009
	bY = -2139062144
	if (16843008-bX|bX)&bY != bY {
		G = av
		H = aV
		goto e
	}
	bZ = av + 4
	aW = aV + -4
	if 3 < u(aW) {
		av = bZ
		aV = aW
		goto bk
	}
	aX = bZ
	aw = aW
z:
	if aw == 0 {
		goto l
	}
	G = aX
	H = aw
	goto e
r:
	s = base.B2i32(au != bP)
	f = n
	g = au
	goto b
ag:
	bB = 0
	V = U + bB
	bQ = base.B2i32(V != bB)
	W = n + 1
	if W&3 == bB {
		s = bQ
		f = W
		g = V
		goto b
	}
	if V == 0 {
		s = bQ
		f = W
		g = V
		goto b
	}
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if dj == r&255 {
		G = W
		H = V
		goto e
	}
	X = U + -1
	bR = 0
	bS = base.B2i32(X != bR)
	Y = n + 2
	if Y&3 == bR {
		s = bS
		f = Y
		g = X
		goto b
	}
	if X == 0 {
		s = bS
		f = Y
		g = X
		goto b
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if dk == r&255 {
		G = Y
		H = X
		goto e
	}
	Z = U + -2
	bT = 0
	bU = base.B2i32(Z != bT)
	bV = 3
	aa = n + bV
	if aa&bV == bT {
		s = bU
		f = aa
		g = Z
		goto b
	}
	if Z == 0 {
		s = bU
		f = aa
		g = Z
		goto b
	}
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if dl == r&255 {
		G = aa
		H = Z
		goto e
	}
	bW = U + -3
	s = base.B2i32(bW != 0)
	f = n + 4
	g = bW
	goto b
ai:
	b1 = b0 + -1
	if b1 != 0 {
		ax = ax + 1
		b0 = b1
		goto ah
	}
	goto l
al:
	a1 = b3 - b4
	goto s
t:
	a6 = ay
	goto ar
au:
	ce = dv
	goto av
aw:
	dz = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dA = Fn9629(m, t)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		z = e
		goto a
	}
	{
		m.ExcTag = u(dz)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	z = e
	goto a
aH:
	aA = dC
	goto aI
aJ:
	cf = dD
	goto aK
aL:
	L = ch
	goto aM
aP:
	bd = dI
	goto aQ
aR:
	cl = dK
	goto aS
aT:
	bf = dN
	goto aU
aV:
	D = dO
	goto aW
aX:
	aE = dP
	goto aY
aZ:
	aF = dR
	goto a0
a8:
	if P == cm {
		goto h
	}
	if P-aF != -1 {
		aL = q
		aM = C
		goto k
	}
	goto h
m:
	P = 0
	goto a5
c:
	if x == 0 {
		goto m
	}
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if dW == w&255 {
		bi = h
		aI = l
		goto A
	}
	if u(l) < 4 {
		bi = h
		aI = l
		goto A
	}
	aH = h
	bg = l
bl:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	cw = dX ^ w&255*16843009
	cx = -2139062144
	if (16843008-cw|cw)&cx != cx {
		N = aH
		O = bg
		goto f
	}
	cy = aH + 4
	bh = bg + -4
	if 3 < u(bh) {
		aH = cy
		bg = bh
		goto bl
	}
	bi = cy
	aI = bh
A:
	if aI == 0 {
		goto m
	}
	N = bi
	O = aI
	goto f
w:
	x = base.B2i32(aG != co)
	h = o
	l = aG
	goto c
a2:
	bC = 0
	ad = ac + bC
	cp = base.B2i32(ad != bC)
	ae = o + 1
	if ae&3 == bC {
		x = cp
		h = ae
		l = ad
		goto c
	}
	if ad == 0 {
		x = cp
		h = ae
		l = ad
		goto c
	}
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if dT == w&255 {
		N = ae
		O = ad
		goto f
	}
	af = ac + -1
	cq = 0
	cr = base.B2i32(af != cq)
	ag = o + 2
	if ag&3 == cq {
		x = cr
		h = ag
		l = af
		goto c
	}
	if af == 0 {
		x = cr
		h = ag
		l = af
		goto c
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if dU == w&255 {
		N = ag
		O = af
		goto f
	}
	ah = ac + -2
	cs = 0
	ct = base.B2i32(ah != cs)
	cu = 3
	ai = o + cu
	if ai&cu == cs {
		x = ct
		h = ai
		l = ah
		goto c
	}
	if ah == 0 {
		x = ct
		h = ai
		l = ah
		goto c
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if dV == w&255 {
		N = ai
		O = ah
		goto f
	}
	cv = ac + -3
	x = base.B2i32(cv != 0)
	h = o + 4
	l = cv
	goto c
a4:
	cA = cz + -1
	if cA != 0 {
		aJ = aJ + 1
		cz = cA
		goto a3
	}
	goto m
a7:
	bm = cC - cD
	goto x
y:
	br = aK
	goto bd
bg:
	cN = d5
	goto bh
bi:
	d8 = i(m.ExcTag)
	eF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d9 = Fn9629(m, y)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		z = bw
		goto a
	}
	{
		m.ExcTag = u(d8)
		m.ExcVals[0] = v(eF)
		m.ExcPending = 1
	}
	goto d
ax:
	bx = er
	goto ay
aA:
	by = et
	goto aB
aC:
	cP = cO - by
	goto aD
}
func Fn39570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, c, Y, f, g, aY, k, Z, y, aa, e, r, s, z, aZ, a0 i
	var a1, a2, a3, a4, a5, a6, ab, a7, a8, a9, ba, ac, ad, bb, E, F i
	var G, bc, bd, ae, af, be, K, L, N, ag, ah, bf, bg, t, ai, l i
	var O, aj, ak, al, bh, bi, P, bj, bk, am, an, ao, bl, bm, ap, bn i
	var aq, bo, bp, A, bq, ar, br, bs, bt, bu, o, bv, bw, bx, by, C i
	var bz, as, bA, bB, at, n, Q, au, av, aw, bC, bD, R, bE, bF, ax i
	var ay, bG, bH, az, bI, aA, bJ, bK, aB, bL, aC, bM, bN, bO, bP, w i
	var bQ, bR, bS, aD, bT, bU, aE, bV, bW, bX, bY, bZ, b0, b1, b2, x i
	var b3, aF, b4, b5, aG, b6, b7, S, b8, b9, ca, T, cb, cc, U, cd i
	var ce, cf, aH, cg, ch, aI, ci, cj, aJ, ck, cl, V, cm, cn, co, W i
	var cp, cq, aK, cr, cs, ct, cu, cv, aL, cw, cx, aM, cy, cz, aN, cA i
	var cB, aO, cC, q i
	var aP, aQ, aR, X, aS, cD, aT, aU, aV, aW, cE, cF, cG, cH d
	var cI, cJ, cK, cL, cM, cN j
	_, _ = bU, bZ
	aX = m.G0
	c = aX - 368
	m.G0 = c
	Y = 24
	f = l1 + Y
	g = l2 + Y
	aY = m.G0
	k = aY - 16
	m.G0 = k
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aP
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, u(k))) = aR
	if base.F64_lt(base.F64_sub(aQ, aP), d(6.283185307179586)) == 0 {
		goto d
	}
	X = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	aS = base.F64_sub(X, aR)
	if base.F64_lt(aS, d(6.283185307179586)) == 0 {
		goto d
	}
	cD = Fn29993(m, k+8, k)
	a = m.M
	aT = *D(p.Add(a, v(u(k))+8))
	aU = base.F64_add(cD, aT)
	if base.F64_gt(aU, aQ) == 0 {
		goto d
	}
	aV = base.F64_add(aS, base.F64_add(aU, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aV, X)), d(3.141592653589793)) != 0 {
		goto i
	}
	aW = aV
j:
	if base.F64_lt(aW, aT) != 0 {
		y = 1
		goto e
	}
d:
	Z = 1
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(cE, cF) != 0 {
		y = Z
		goto e
	}
	cG = *D(p.Add(a, v(u(f))+8))
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(cG, cH) != 0 {
		y = Z
		goto e
	}
	y = 0
e:
	m.G0 = k + 16
	if y != 0 {
		q = 1
		goto c
	}
	aa = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	aZ = *I(p.Add(a, v(u(l0))+12))
	a0 = *I(p.Add(a, v(u(l0))+8))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l0)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if a3 != aa {
		goto k
	}
	a4 = *I(p.Add(a, v(u(l1))+64))
	a5 = *I(p.Add(a, v(u(l1))+68))
	if u(a4+1) < u(a5) {
		q = aa
		goto c
	}
k:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if a6 != 1 {
		goto l
	}
	ab = 1
	a7 = *I(p.Add(a, v(u(l2))+64))
	a8 = *I(p.Add(a, v(u(l2))+68))
	if u(a7+ab) < u(a8) {
		q = ab
		goto c
	}
l:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	ba = *I(p.Add(a, v(u(l1))+12))
	ac = a9 + ba*44
	ad = *I(p.Add(a, v(u(l1))+16))
	if -1 < ad {
		goto m
	}
	E = ac + 4
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+360)) = G
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	bd = *I(p.Add(a, v(u(l2))+12))
	ae = bc + bd*44
	af = *I(p.Add(a, v(u(l2))+16))
	if -1 < af {
		goto o
	}
	K = ae + 4
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(c))+356)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+352)) = N
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, u(l1)))
	bf = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = bf
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = bg
	t = 0
	*I(p.Add(a, v(u(c))+340)) = t
	*I(p.Add(a, v(u(c))+336)) = t
	*I(p.Add(a, v(u(c))+332)) = t
	ai = c + 360
	l = c + 340
	O = c + 336
	aj = c + 332
	ak = c + 348
	al = c + 344
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bi = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bh + (t-bi)*P
	bj = *I(p.Add(a, u(ai)))
	bk = *I(p.Add(a, v(u(l1))+60))
	am = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bj + (t-bk)*P + am
	an = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = an + am
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = an
q:
	ao = *I(p.Add(a, u(l)))
	bl = *I(p.Add(a, u(aj)))
	if ao == bl {
		goto f
	}
	bm = Fn29994(m, ah, ao+-24, l1+P, g, s)
	a = m.M
	if bm == 0 {
		goto f
	}
	ap = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ap + -24
	*I(p.Add(a, u(O))) = ap
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(ak))) = bn + aq
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bo + aq
	goto q
c:
	m.G0 = c + 368
	return q
i:
	aW = X
	goto j
m:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 28, 4)))
	E = bb + ad*24
	goto n
o:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 28, 4)))
	K = be + af*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	bq = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = bq
	Fn30283(m, c+316, A)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = ar
	*I(p.Add(a, v(u(c))+336)) = ar + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	br = *I(p.Add(a, v(u(c))+336))
	bs = *I(p.Add(a, v(u(c))+332))
	if br == bs {
		q = A
		goto c
	}
	bt = *I(p.Add(a, v(u(c))+340))
	bu = Fn29994(m, 0-ah, bt+-24, f, g, s)
	a = m.M
	if bu != 0 {
		q = A
		goto c
	}
	o = 0
	*B(p.Add(a, v(u(c))+280)) = b(o)
	bv = 1
	*B(p.Add(a, v(u(c))+276)) = b(bv)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bw = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bw
	bx = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bx
	*I(p.Add(a, v(u(c))+248)) = l1
	by = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = by + C
	bz = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bz + C
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = cI
	as = z + 8
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = cJ
	bA = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bA
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bB
	*I(p.Add(a, v(u(c))+236)) = o
	*I(p.Add(a, v(u(c))+232)) = o
	*I(p.Add(a, v(u(c))+228)) = o
	at = c + 352
	n = c + 236
	Q = c + 232
	au = c + 228
	av = c + 244
	aw = c + 240
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bD = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bC + (o-bD)*R
	bE = *I(p.Add(a, u(at)))
	bF = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = bE + (o-bF)*R + C
	ax = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = ax + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ax
t:
	ay = *I(p.Add(a, u(n)))
	bG = *I(p.Add(a, u(au)))
	if ay == bG {
		goto g
	}
	bH = Fn29994(m, ag, ay+-24, l2+R, f, s)
	a = m.M
	if bH == 0 {
		goto g
	}
	az = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = az + -24
	*I(p.Add(a, u(Q))) = az
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aA = 1
	*I(p.Add(a, u(av))) = bI + aA
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	*I(p.Add(a, u(aw))) = bJ + aA
	goto t
f:
	bp = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(l))) = bp
	goto r
u:
	q = 0
	goto c
v:
	aB = 1
	*B(p.Add(a, v(u(c))+224)) = b(aB)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bL = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bL
	Fn30283(m, c+212, aB)
	a = m.M
	aC = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aC
	*I(p.Add(a, v(u(c))+232)) = aC + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bM = *I(p.Add(a, v(u(c))+232))
	bN = *I(p.Add(a, v(u(c))+228))
	if bM == bN {
		goto h
	}
	bO = *I(p.Add(a, v(u(c))+236))
	bP = Fn29994(m, 0-ag, bO+-24, g, f, s)
	a = m.M
	if bP != 0 {
		goto h
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bQ = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bQ
	bR = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bR
	bS = *I(p.Add(a, v(u(c))+232))
	aD = -24
	*I(p.Add(a, v(u(c))+156)) = bS + aD
	bT = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bT + aD
	*I(p.Add(a, v(u(c))+144)) = l2
	cK = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cK
	cL = *J(p.Add(a, u(as)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cL
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bU = Fn30236(m, c+32)
	a = m.M
	aE = -1
	*I(p.Add(a, v(u(c))+52)) = aE
	*I(p.Add(a, v(u(c))+36)) = a2
	*I(p.Add(a, v(u(c))+108)) = aE
	*I(p.Add(a, v(u(c))+92)) = a0
	bV = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bV
	cM = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cM
	bW = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bW
	cN = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cN
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bY = *I(p.Add(a, u(r)))
	bZ = Fn30234(m, c+248, c+144, c, z, s, r)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto x
	}
	b1 = *I(p.Add(a, u(r)))
	b2 = *I(p.Add(a, v(u(r))+4))
	x = b1 + (bX - bY)
y:
	if x == b2 {
		goto z
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch b3 + -1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
b:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	switch ch + -1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
a:
	x = x + 144
	goto y
g:
	bK = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(n))) = bK
	goto v
h:
	cz = *I(p.Add(a, v(u(c))+340))
	aN = -24
	*I(p.Add(a, v(u(c))+340)) = cz + aN
	cA = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = cA + aN
	cB = *I(p.Add(a, v(u(c))+348))
	aO = 1
	*I(p.Add(a, v(u(c))+348)) = cB + aO
	Fn30283(m, c+316, aO)
	a = m.M
	cC = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = cC + 1
	goto s
x:
	return 0
z:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 9, 1))))
	if cu != 0 {
		goto u
	}
	cv = *I(p.Add(a, v(u(c))+236))
	aL = -24
	*I(p.Add(a, v(u(c))+236)) = cv + aL
	cw = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = cw + aL
	cx = *I(p.Add(a, v(u(c))+244))
	aM = 1
	*I(p.Add(a, v(u(c))+244)) = cx + aM
	Fn30283(m, c+212, aM)
	a = m.M
	cy = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = cy + 1
	goto w
C:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 1))))
	if 246 < u((cd+-58)&255) {
		aH = U
		goto I
	}
	ce = 49
	*B(p.Add(a, v(u(U))+4)) = b(ce)
	cf = *I(p.Add(a, u(e)))
	aH = cf
I:
	cg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 9, 1))) = b(cg)
	goto b
D:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 1))))
	if 246 < u((b8+-58)&255) {
		T = S
		goto J
	}
	b9 = 49
	*B(p.Add(a, v(u(S))+4)) = b(b9)
	ca = *I(p.Add(a, u(e)))
	T = ca
J:
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if 247 < u((cb+-58)&255) {
		goto b
	}
	cc = 50
	*B(p.Add(a, u(T))) = b(cc)
	goto b
B:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 1))))
	if 245 < u((b6+-58)&255) {
		goto b
	}
	b7 = 48
	*B(p.Add(a, v(u(aG))+4)) = b(b7)
	goto b
A:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 1))))
	if 245 < u((b4+-58)&255) {
		goto b
	}
	b5 = 48
	*B(p.Add(a, v(u(aF))+4)) = b(b5)
	goto b
G:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 1))))
	if 246 < u((cr+-58)&255) {
		goto a
	}
	cs = 49
	*B(p.Add(a, v(u(aK))+4)) = b(cs)
	goto a
H:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 1))))
	if 246 < u((cm+-58)&255) {
		W = V
		goto K
	}
	cn = 49
	*B(p.Add(a, v(u(V))+4)) = b(cn)
	co = *I(p.Add(a, u(e)))
	W = co
K:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if 247 < u((cp+-58)&255) {
		goto a
	}
	cq = 50
	*B(p.Add(a, u(W))) = b(cq)
	goto a
F:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 1))))
	if 245 < u((ck+-58)&255) {
		goto a
	}
	cl = 48
	*B(p.Add(a, v(u(aJ))+4)) = b(cl)
	goto a
E:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 1))))
	if 245 < u((ci+-58)&255) {
		goto a
	}
	cj = 48
	*B(p.Add(a, v(u(aI))+4)) = b(cj)
	goto a
}
func Fn40121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, U, at, E, au, av, aw, ax, ay, az, aA, F, aB, aC, aD i
	var aE, V, W, X, Y, Z, aa, aF, aG, G, aH, ab, ac, aI, aJ, s i
	var aK, aL, ad, aM, aN, H, ae, aO, aP, aQ, aR, af, aS, n, ag, t i
	var K, L, aT, h, aU, aV, aW, aX, w, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, x, bh, bi, bj i
	var bk, bl, N, bm, e, y, ah, O, P, bn, bo, Q, ai, bp, R, f i
	var bq, br, bs, bt, bu, o, bv, aj, ak, bw, S, g, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, bG, al, bH, bI, bJ, z, A, T, bK, bL, bM i
	var bN, bO, bP, bQ, bR, bS, q, bT, bU, bV, bW, bX, bY, bZ, b0, b1 i
	var b2, b3, am, an, ao, ap, b4, b5, C, aq, r, l, b6, b7, b8, b9 i
	var ca, cb, ar, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, cr, cs, ct, cu, cv j
	var cw, cx d
	_, _, _, _, _, _, _ = aY, bz, bC, bZ, b2, cj, cm
	as = m.G0
	c = as - 64
	m.G0 = c
	U = l1 + l3*112
	at = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 136, 4)))
	if at != 0 {
		goto b
	}
	E = U + 40
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 68, 1))))
	if au != 1 {
		goto b
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 100, 1))))
	if av != 0 {
		goto b
	}
	aw = *I(p.Add(a, u(E)))
	switch aw + -1 {
	case 0, 3:
		goto o
	default:
	}
b:
	m.G0 = c + 64
	return
a:
	cl = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cm = Fn30511(m, c+4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto h
	}
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
h:
	return
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 10843528
	*I(p.Add(a, v(u(c))+4)) = 10843444
	ax = 0
	*I(p.Add(a, v(u(c))+16)) = ax
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(c))+20)) = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	F = aA + l2*280
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn40246(m, c+4, F, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l2
	*I(p.Add(a, v(u(c))+28)) = l3
	aD = Fn40247(m, l0, l2, l3, c+40, c+28, c+4, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto d
	}
	V = F + l3*112 + 40
	W = *I(p.Add(a, v(u(c))+40))
	if W == l2 {
		H = V
		goto i
	}
	X = *I(p.Add(a, v(u(l0))+56))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	if Z < 1 {
		goto e
	}
	aa = Y + W*280
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	if aF != Z {
		goto e
	}
	aG = *I(p.Add(a, v(u(c))+28))
	G = aa + aG*112
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 100, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 4)))
	if ab == -1 {
		goto p
	}
	ac = ab
q:
	if ac != l2 {
		goto e
	}
	H = G + 40
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 4))) = 3
	ae = *I(p.Add(a, v(u(l0))+68))
	aO = *I(p.Add(a, v(u(c))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 44, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, c+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if u(aQ) < 4 {
		goto j
	}
	af = 8
r:
	aS = *I(p.Add(a, v(u(c))+12))
	n = *I(p.Add(a, v(u(c))+8))
	ag = c + 40
	co = *J(p.Add(a, base.MemoryEA(m, v(u(ae+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = co
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = cp
	t = aS + -48
	K = n + 24
	L = 0
	aT = m.G0
	h = aT - 16
	m.G0 = h
	aU = Fn29296(m, K, t)
	a = m.M
	if aU != 0 {
		w = L
		goto f
	}
	aV = Fn29296(m, K, n)
	a = m.M
	if aV != 0 {
		w = L
		goto f
	}
	aW = Fn29296(m, t, n)
	a = m.M
	if aW != 0 {
		w = L
		goto f
	}
	cw = Fn30095(m, t, K, ag)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = cw
	cx = Fn30095(m, t, n, ag)
	a = m.M
	*D(p.Add(a, u(h))) = cx
	aX = Fn30049(m, h+8, h)
	a = m.M
	w = aX
f:
	m.G0 = h + 16
	if w != 0 {
		goto j
	}
	aY = Fn33555(m, c+4, n)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(c))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 44, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, c+4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn33556(m, c+af, a2+-1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, v(u(c))+8))
	a6 = *I(p.Add(a, v(u(c))+4))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 28, 4)))
	m.T0[a7].(func(*base.Module, i, i))(m, c+4, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(c))+4))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 44, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, c+4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if 3 < u(bb) {
		goto r
	}
j:
	bd = *I(p.Add(a, v(u(c))+4))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 44, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, c+4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if u(bf) < 4 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if u(bh) <= u(x) {
		goto s
	}
	bi = Fn30509(m, x, c+4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto t
	}
	am = bi + 24
	*I(p.Add(a, v(u(l4))+4)) = am
	an = am
u:
	*I(p.Add(a, v(u(l4))+4)) = an
	ao = *I(p.Add(a, v(u(l0))+60))
	ap = *I(p.Add(a, v(u(l0))+8))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	b5 = *I(p.Add(a, u(ap)))
	C = b5
v:
	if C == b4 {
		goto w
	}
	aq = C + 40
	r = 0
x:
	if r != 2 {
		goto y
	}
	C = C + 280
	goto v
g:
	cj = Fn30511(m, c+4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
s:
	bM = *I(p.Add(a, u(l4)))
	bN = base.I32_div_s(x-bM, i(24))
	bO = Fn40248(m, l4, bN+1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, v(u(l4))+4))
	bR = *I(p.Add(a, u(l4)))
	bS = base.I32_div_s(bQ-bR, i(24))
	q = Fn40249(m, c+40, bO, bS, l4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	bV = Fn30509(m, bU, c+4)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto k
	}
	*I(p.Add(a, v(u(q))+8)) = bV + 24
	Fn40250(m, l4, q)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto k
	}
	b1 = *I(p.Add(a, v(u(l4))+4))
	b2 = Fn40251(m, q)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	an = b1
	goto u
d:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(bl)
	N = *I(p.Add(a, v(u(l0))+56))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ah = *I(p.Add(a, u(l4)))
	O = y - ah
	P = base.I32_div_s(O, i(24))
	if u(e) <= u(P) {
		goto z
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	bo = base.I32_div_s(bn-y, i(24))
	Q = e - P
	if u(bo) < u(Q) {
		goto A
	}
	ai = 24
	bp = *I(p.Add(a, k[12]))
	R = e*ai - O
	f = y
B:
	if R == 0 {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = 10843528
	*I(p.Add(a, u(f))) = 10843444
	*I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4))) = 0
	R = R + -24
	f = f + 24
	goto B
e:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	aJ = base.I32_div_s(aI-Y, i(280))
	s = 0
l:
	if s == aJ<<1+3 {
		goto d
	}
	aK = Fn40247(m, l0, l2, l3, c+40, c+28, c+4, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto d
	}
	ad = s + 1
	aM = *I(p.Add(a, v(u(c))+40))
	if aM != l2 {
		s = ad
		goto l
	}
	aN = *I(p.Add(a, v(u(c))+28))
	if aN != l3 {
		s = ad
		goto l
	}
	H = V
	goto i
p:
	ac = aH
	goto q
t:
	bk = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = x
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto a
c:
	bE = *I(p.Add(a, v(u(c))+4))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 48, 4)))
	m.T0[bF].(func(*base.Module, i))(m, c+4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto h
	}
	al = bm + l2*280 + l3*112 + 40
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 100, 1))) = b(bH)
	*I(p.Add(a, v(u(al))+96)) = 4
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	bJ = *I(p.Add(a, u(N)))
	z = bJ
D:
	if z == bI {
		goto g
	}
	A = 0
E:
	if A != 224 {
		goto F
	}
	z = z + 280
	goto D
G:
	bC = Fn40251(m, o)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto c
z:
	if u(P) <= u(e) {
		goto c
	}
	Fn40132(m, l4, ah+e*24)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
A:
	bq = Fn40248(m, l4, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l4))+4))
	bt = *I(p.Add(a, u(l4)))
	bu = base.I32_div_s(bs-bt, i(24))
	o = Fn40249(m, c+40, bq, bu, l4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aj = 24
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	bw = *I(p.Add(a, k[12]))
	S = e*aj - O
	g = ak
H:
	if S == 0 {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = bw
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = 10843528
	*I(p.Add(a, u(g))) = 10843444
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = 0
	S = S + -24
	g = g + 24
	goto H
C:
	*I(p.Add(a, v(u(l4))+4)) = y + Q*ai
	goto c
I:
	*I(p.Add(a, v(u(o))+8)) = ak + Q*aj
	Fn40250(m, l4, o)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		goto G
	}
	by = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = Fn40251(m, o)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
F:
	T = z + A
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+140)), 0, 1))))
	if bK != 0 {
		goto m
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+141)), 0, 1))))
	if bL&1 != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T+136)), 0, 4))) = 0
m:
	A = A + 112
	goto E
k:
	bY = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = Fn40251(m, q)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto a
w:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = ci + 1
	goto g
y:
	l = aq + r*112
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 2 < u(b6+-1) {
		goto n
	}
	b7 = *I(p.Add(a, v(u(l))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = b7
	ct = *J(p.Add(a, v(u(l))+4))
	*J(p.Add(a, v(u(c))+40)) = ct
	b8 = Fn31085(m, ao, c+40)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 1))) = b(ca)
	cb = *I(p.Add(a, u(l)))
	if cb != 4 {
		goto J
	}
	ar = aq + (1-r)*112
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	*I(p.Add(a, v(u(c))+36)) = cc
	cu = *J(p.Add(a, v(u(ar))+4))
	*J(p.Add(a, v(u(c))+28)) = cu
	cd = Fn31085(m, ao, c+28)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 1))) = b(cf)
J:
	cg = *I(p.Add(a, v(u(l))+96))
	if 2 < u(cg+-1) {
		goto n
	}
	ch = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 101, 1))) = b(ch)
n:
	r = r + 1
	goto x
}
func Fn40376(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var a2, c, a3, a4, a5, a6, a7, a8, a9, ba, x, bb, bc, bd, be, bf i
	var bg, W, bh, X, Y, bi, Z, y, aa, ab, bj, bk, ac, bl, ad, bm i
	var ae, bn, bo, af, bp, bq, br, l, bs, bt, bu, bv, ag, z, A, e i
	var g, ah, n, C, E, F, bw, bx, ai, aj, by, ak, G, bz, bA, o i
	var al, am, an, ao, ap, aq, h, bB, bC, ar, bD, bE, as, at, bF, bG i
	var au, av, k, aw, bH, q, ax, H, K, L, N, bI, ay, bJ, az, bK i
	var aA, bL, aB, bM, O, P, bN, bO, aC, aD, bP, aE, Q, bQ, aF, aG i
	var aH, aI, bR, bS, r, aJ, aK, aL, aM, aN, s, aO, aP, R, aQ, bT i
	var S, aR, T, aS, aT, t, aU, aV, bU i
	var bV, bW, bX, aW, bY, bZ, aX, b0, b1, b2, f d
	var b3, aY, b4, aZ, b5, b6, b7, U, b8, b9, ca, V, cb, cc, w, a0 j
	var a1, cd j
	a2 = m.G0
	c = a2 - 224
	m.G0 = c
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 44, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 1 {
		goto i
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bV = Fn40370(m, a7, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	f = bV
b:
	m.G0 = c + 224
	return f
i:
	a9 = Fn40456(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 1 {
		goto j
	}
	x = c + 128
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = 0
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, u(x))) = b3
	Fn40665(m, x)
	a = m.M
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	bW = Fn40366(m, bb, l0)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		f = bW
		goto b
	}
a:
	return d(0)
j:
	bd = Fn40458(m, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 44, 4)))
	W = m.T0[bg].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	X = W + -1
	if u(W) < u(X) {
		goto k
	}
	Y = X
l:
	if u(Y) <= u(bd) {
		goto m
	}
	Fn32263(m, c+96, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	y = c + 176
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aa
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aY
	ab = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = aY
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 1))) = b(aa)
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = b4
	*I(p.Add(a, v(u(c))+172)) = Z
	*I(p.Add(a, v(u(c))+168)) = Z
	aZ = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+56)) = aZ
	*J(p.Add(a, v(u(c))+112)) = aZ
	b5 = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+40)) = b5
	bj = Fn40662(m, c+56, c+40)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto n
	}
	ac = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, v(u(c))+128)) = ac
	bl = i(*B(p.Add(a, v(u(c))+124)))
	if bl != 0 {
		goto o
	}
	ad = 24
p:
	*I(p.Add(a, v(u(c))+132)) = ac + ad
	bX = Fn40503(m, c+128, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = bX
	goto b
d:
	t = c + 196
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if aU == 0 {
		goto q
	}
	Fn40531(m, aU, t)
	a = m.M
	*I(p.Add(a, v(u(t))+8)) = 0
q:
	*J(p.Add(a, u(t))) = 0
	*I(p.Add(a, v(u(c))+132)) = aT
	*I(p.Add(a, v(u(c))+128)) = aS
	*J(p.Add(a, v(u(c))+136)) = base.I64_extend_i32_u(T)&255<<32 | base.I64_extend_i32_u(aR)
	*I(p.Add(a, v(u(c))+196)) = S
	if T&255 != 0 {
		goto r
	}
	aV = 24
s:
	*I(p.Add(a, v(u(c))+200)) = S + aV
	b2 = Fn40506(m, c+128, c+196)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	f = b2
	goto b
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bB = *I(p.Add(a, u(l0)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 44, 4)))
	ar = m.T0[bC].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn32197(m, c+88, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	as = base.I32_wrap_i64(V)
	if h == as {
		goto e
	}
	if h+24 != as {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = h
	if 1 < u(ar) {
		goto t
	}
	at = 0
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = h + at
	bZ = Fn40664(m, c+128, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = bZ
	goto b
k:
	Y = 0
	goto l
n:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bn = *I(p.Add(a, u(l0)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 44, 4)))
	af = m.T0[bo].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn32197(m, c+152, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b6 = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = b6
	b7 = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = b7
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = U
	br = *I(p.Add(a, v(u(c))+152))
	*J(p.Add(a, v(u(c))+184)) = U
	l = 0
	*I(p.Add(a, v(u(c))+204)) = l
	*J(p.Add(a, v(u(c))+196)) = U
	*I(p.Add(a, v(u(c))+128)) = l
	b8 = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+24)) = b8
	b9 = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+8)) = b9
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = l
	bs = Fn40663(m, c+24, c+8, c+128, c+216, c+196)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+204)) = bs
	bu = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+196)) = bu
	bv = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+200)) = bv
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = 0
	ag = base.B2i32(u(af) < 2)
	if u(af) < 2 {
		goto v
	}
	z = 24
w:
	A = 0
	e = ae
	g = ae
	ah = 1
	n = A
	C = l
	E = A
	F = A
x:
	if e != br {
		goto y
	}
	S = n
	aR = n
	T = C
	aS = E
	aT = F
	goto d
o:
	ad = 0
	goto p
v:
	z = 0
	goto w
y:
	*I(p.Add(a, v(u(c))+136)) = 1
	*I(p.Add(a, v(u(c))+128)) = g
	*I(p.Add(a, v(u(c))+132)) = z + g
	Fn40505(m, c+196, c+128, c+216)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+132)) = e + z
	*I(p.Add(a, v(u(c))+128)) = e
	aW = Fn40506(m, c+216, c+128)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto f
	}
	bY = *D(p.Add(a, v(u(c))+208))
	if (ah|base.F64_lt(aW, bY))&1 == 0 {
		am = n
		an = C
		ao = E
		ap = F
		goto g
	}
	*D(p.Add(a, v(u(c))+208)) = aW
	ai = *I(p.Add(a, v(u(c))+220))
	aj = *I(p.Add(a, v(u(c))+216))
	by = m.G0
	ak = 16
	G = by - ak
	m.G0 = G
	bz = Fn29441(m, c+208, c+184, G+15)
	a = m.M
	m.G0 = G + ak
	if bz == 0 {
		goto z
	}
	S = e
	aR = g
	T = ag
	aS = aj
	aT = ai
	goto d
g:
	aq = 24
	e = e + aq
	g = g + aq
	ah = 0
	n = am
	C = an
	E = ao
	F = ap
	goto x
f:
	bA = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 196
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if al == 0 {
		goto A
	}
	Fn40531(m, al, o)
	a = m.M
	*I(p.Add(a, v(u(o))+8)) = 0
A:
	*J(p.Add(a, u(o))) = 0
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto a
z:
	am = e
	an = ag
	ao = aj
	ap = ai
	goto g
e:
	Fn32263(m, c+112, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	av = c + 164
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 1))) = b(k)
	*I(p.Add(a, v(u(c))+176)) = k
	*I(p.Add(a, v(u(c))+172)) = au
	*I(p.Add(a, v(u(c))+168)) = au
	aw = c + 136
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = cb
	cc = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+128)) = cc
	w = 0
	*J(p.Add(a, v(u(c))+152)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = w
	*I(p.Add(a, v(u(c))+204)) = k
	*J(p.Add(a, v(u(c))+196)) = w
	if 1 < u(ar) {
		goto B
	}
	a0 = 4294967296
C:
	a1 = a0 | base.I64_extend_i32_u(h)
	*J(p.Add(a, v(u(c))+184)) = a1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = V
	*J(p.Add(a, v(u(c))+80)) = a1
	*J(p.Add(a, v(u(c))+72)) = V
	Fn40504(m, c+196, c+80, c+72)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+216)) = 0
	q = 0
	ax = 1
	H = q
	K = q
	L = q
	N = q
D:
	bI = Fn32243(m, c+128, c+168)
	a = m.M
	if bI^1 == 0 {
		aK = H
		aL = K
		aM = L
		aN = N
		goto h
	}
	*I(p.Add(a, v(u(c))+192)) = 1
	ay = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+184)) = ay
	bJ = i(*B(p.Add(a, v(u(c))+140)))
	if bJ != 0 {
		goto E
	}
	az = 24
F:
	*I(p.Add(a, v(u(c))+188)) = ay + az
	Fn40505(m, c+196, c+184, c+216)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	aA = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+184)) = aA
	bL = i(*B(p.Add(a, v(u(c))+140)))
	if bL != 0 {
		goto G
	}
	aB = 24
H:
	*I(p.Add(a, v(u(c))+188)) = aA + aB
	aX = Fn40506(m, c+216, c+184)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	b0 = *D(p.Add(a, v(u(c))+152))
	if (ax|base.F64_lt(aX, b0))&1 == 0 {
		aF = H
		aG = K
		aH = L
		aI = N
		goto I
	}
	*D(p.Add(a, v(u(c))+152)) = aX
	O = *I(p.Add(a, v(u(c))+128))
	P = *I(p.Add(a, v(u(c))+132))
	if O == P {
		goto J
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 1))))
	*B(p.Add(a, u(av))) = b(bN)
	bO = *I(p.Add(a, u(aw)))
	*I(p.Add(a, v(u(c))+160)) = bO
J:
	aC = *I(p.Add(a, v(u(c))+220))
	aD = *I(p.Add(a, v(u(c))+216))
	bP = m.G0
	aE = 16
	Q = bP - aE
	m.G0 = Q
	bQ = Fn29441(m, c+152, c+208, Q+15)
	a = m.M
	m.G0 = Q + aE
	if bQ != 0 {
		aK = P
		aL = O
		aM = aD
		aN = aC
		goto h
	}
	aF = P
	aG = O
	aH = aD
	aI = aC
I:
	Fn32230(m, c+128)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	ax = 0
	H = aF
	K = aG
	L = aH
	N = aI
	goto D
t:
	at = 24
	goto u
B:
	a0 = w
	goto C
h:
	s = c + 196
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if aO == 0 {
		goto K
	}
	Fn40531(m, aO, s)
	a = m.M
	*I(p.Add(a, v(u(s))+8)) = 0
K:
	*J(p.Add(a, u(s))) = 0
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+148)), 0, 1))) = b(aP)
	*I(p.Add(a, v(u(c))+140)) = aK
	*I(p.Add(a, v(u(c))+136)) = aL
	*I(p.Add(a, v(u(c))+132)) = aN
	*I(p.Add(a, v(u(c))+128)) = aM
	R = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(c))+144)) = R
	if aP&1 != 0 {
		goto L
	}
	aQ = 24
M:
	*I(p.Add(a, v(u(c))+172)) = R + aQ
	*I(p.Add(a, v(u(c))+168)) = R
	b1 = Fn40506(m, c+128, c+168)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = b1
	goto b
c:
	bS = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = c + 196
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if aJ == 0 {
		goto N
	}
	Fn40531(m, aJ, r)
	a = m.M
	*I(p.Add(a, v(u(r))+8)) = 0
N:
	*J(p.Add(a, u(r))) = 0
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
E:
	az = 0
	goto F
G:
	aB = 0
	goto H
L:
	aQ = 0
	goto M
r:
	aV = 0
	goto s
}
func Fn44043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bs, c, ap, g, bt, bu, bv, bw, bx, by, bz, bA, R, aq, bB, bC i
	var bD, bE, bF, S, x, bG, bH, bI, bJ, T, y, ar, z, bK, bL, as i
	var at, bM, U, V, q, au, bN, bO, bP, W, bQ, bR, bS, bT, bU, av i
	var bV, X, Y, r, bW, bX, aw, bY, ax, bZ, b0, ay, b1, az, Z, A i
	var aA, C, b2, b3, aB, aC, b4, aa, ab, D, b5, b6, aD, b7, b8, aE i
	var b9, ac, ad, E, ca, cb, aF, cc, cd, aG, ce, aH, aI, F, aJ, cf i
	var s, d, cg, ch, aK, ci, cj, G, ck, aL, aM, aN, aO, t, aP, aQ i
	var O, cl, aR, aS, aT, aU, aV, aW, n, cm, cn, co, aX, ae, aY, aZ i
	var cp, a0, a1, af, ag, cq, cr, a2, a3, a4, cs, e, ah, ct, cu, cv i
	var K, ai, a5, cw, a6, cx, aj, ak, cy, cz, a7, cA, a8, a9, ba, L i
	var cB, cC, cD, cE, f, bb, bc, bd, cF, cG, be, cH, bf, bg, N, cI i
	var cJ, cK, cL, w, al, cM, cN, cO, cP, cQ, am, o, cR, cS, cT, cU i
	var P, bh, bi, cV, bj, cW, cX, Q, cY, cZ, c0, c1, c2, bk, c3, c4 i
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, bl, df, dg, bm, bn, bo i
	var dh, di, dj, dk, dl, bp, dm, dn, do, dp, dq, dr, l i
	var ds, dt, du, dv, dw, dx, dy, dz, dA, an, dB, bq, br, ao, dC, dD j
	var dE, dF j
	_, _ = cq, dz
	bs = m.G0
	c = bs - 3984
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = ap + -12
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0+bt)), 92, 4)))
	if bu != 0 {
		goto l
	}
	l = 1
b:
	m.G0 = c + 3984
	return l
l:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bv
	bw = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = bw
	bx = *I(p.Add(a, u(g)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0+bx)), 136, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(by)
	bz = *I(p.Add(a, u(g)))
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+bz)), 140, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 2))) = h(bA)
	R = c | 13
	aq = *I(p.Add(a, u(g)))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+aq)), 148, 1))))
	if bB != 1 {
		S = aq
		x = R
		goto m
	}
	bC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(bC)
	bD = *I(p.Add(a, u(g)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0+bD)), 152, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 4))) = bE
	bF = *I(p.Add(a, u(g)))
	S = bF
	x = c + 18
m:
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+S)), 149, 1))))
	if bG != 1 {
		T = S
		y = x
		goto n
	}
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(bH)
	bI = *I(p.Add(a, u(g)))
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(l0+bI)), 160, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 8))) = ds
	bJ = *I(p.Add(a, u(g)))
	T = bJ
	y = x + 9
n:
	ar = l0 + T
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 184, 4)))
	if z == 0 {
		U = ap
		V = T
		q = y
		goto o
	}
	bK = *I(p.Add(a, v(u(ar))+100))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))) = b(z)
	bL = 6
	*B(p.Add(a, u(y))) = b(bL)
	as = y + 2
	if z == 0 {
		goto p
	}
	base.MemoryCopy(m, as, bK, z)
p:
	at = *I(p.Add(a, u(l0)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(at+-12)), 0, 4)))
	U = at
	V = bM
	q = as + z
o:
	au = l0 + V
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 168, 2))))
	if bN != 1 {
		goto q
	}
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 170, 2))))
	if bO == 1 {
		X = U
		Y = V
		r = q
		goto r
	}
q:
	bP = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(bP)
	W = -12
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(U+W)), 0, 4)))
	bR = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+bQ)), 168, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 2))) = h(bR)
	bS = *I(p.Add(a, u(l0)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS+W)), 0, 4)))
	bU = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+bT)), 170, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 2))) = h(bU)
	av = *I(p.Add(a, u(l0)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(av+W)), 0, 4)))
	X = av
	Y = bV
	r = q + 5
r:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+Y)), 150, 1))))
	if bW != 1 {
		az = X
		Z = Y
		A = r
		goto s
	}
	bX = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(bX)
	aw = -12
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(X+aw)), 0, 4)))
	ax = l0 + bY
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 172, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 4))) = bZ
	b0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax+176)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(r+5)), 0, 2))) = h(b0)
	ay = *I(p.Add(a, u(l0)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(ay+aw)), 0, 4)))
	az = ay
	Z = b1
	A = r + 7
s:
	aA = l0 + Z
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 180, 4)))
	if C == 0 {
		aa = az
		ab = Z
		D = A
		goto t
	}
	b2 = *I(p.Add(a, v(u(aA))+104))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))) = b(C)
	b3 = 5
	*B(p.Add(a, u(A))) = b(b3)
	aB = A + 2
	if C == 0 {
		goto u
	}
	base.MemoryCopy(m, aB, b2, C)
u:
	aC = *I(p.Add(a, u(l0)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aC+-12)), 0, 4)))
	aa = aC
	ab = b4
	D = aB + C
t:
	b5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+ab)), 188, 2))))
	if b5 == 0 {
		ac = aa
		ad = ab
		E = D
		goto v
	}
	b6 = 7
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(b6)
	aD = -12
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aa+aD)), 0, 4)))
	b8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+b7)), 188, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 2))) = h(b8)
	aE = *I(p.Add(a, u(l0)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE+aD)), 0, 4)))
	ac = aE
	ad = b9
	E = D + 3
v:
	ca = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+ad)), 190, 2))))
	if ca == 0 {
		aH = ac
		aI = ad
		F = E
		goto w
	}
	cb = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(cb)
	aF = -12
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aF)), 0, 4)))
	cd = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+cc)), 190, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(E)), 1, 2))) = h(cd)
	aG = *I(p.Add(a, u(l0)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aG+aF)), 0, 4)))
	aH = aG
	aI = ce
	F = E + 3
w:
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(l0+aI)), 192, 8)))
	if dt == 0 {
		s = F
		goto x
	}
	aJ = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aJ)
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-12)), 0, 4)))
	du = *J(p.Add(a, base.MemoryEA(m, v(u(l0+cf)), 192, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 1, 8))) = du
	s = F + aJ
x:
	d = *I(p.Add(a, v(u(l0))+64))
	if d == 0 {
		f = s
		goto c
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8968, 1))))
	if cg != 1 {
		aW = d
		n = s
		goto y
	}
	ch = i(*B(p.Add(a, v(u(d))+v(k[13]))))
	if ch != 1 {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8972, 4)))
	if aK == 0 {
		goto e
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8980, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8984, 4)))
	aO = d + 8976
	t = cj
	aP = aK
	aQ = ci
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))) = b(O)
	cl = 11
	*B(p.Add(a, u(s))) = b(cl)
	aR = s + 2
	if O == 0 {
		goto A
	}
	base.MemoryCopy(m, aR, aP, O)
A:
	aS = aR + O
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(t)
	aT = aS + 1
	if t == 0 {
		goto f
	}
	if t == 0 {
		goto f
	}
	base.MemoryCopy(m, aT, aQ, t)
f:
	aU = aT + t
	aV = *I(p.Add(a, v(u(l0))+64))
	if aV == 0 {
		f = aU
		goto c
	}
	aW = aV
	n = aU
y:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 5192, 4)))
	if cm == 0 {
		e = n
		goto g
	}
	cn = 12
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(cn)
	co = *I(p.Add(a, v(u(l0))+64))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 5192, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	if 16 < u(ae) {
		goto h
	}
	aY = *I(p.Add(a, u(aX)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	if ae != 1 {
		a0 = ae
		goto B
	}
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	if cp == 0 {
		goto h
	}
	a0 = 1
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(a0)
	a1 = aY
	af = aZ
	ag = n + 2
C:
	cq = Fn9465(m, ag, af)
	a = m.M
	cr = Fn9478(m, af)
	a = m.M
	a2 = ag + cr + 1
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	if a4 != 0 {
		a1 = a3
		af = a4
		ag = a2
		goto C
	}
	e = a2
g:
	ah = *I(p.Add(a, v(u(l0))+64))
	if ah == 0 {
		f = e
		goto c
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 6326, 1))))
	if ct != 1 {
		ba = ah
		L = e
		goto D
	}
	cu = 13
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(cu)
	cv = m.G0
	K = cv - 16
	m.G0 = K
	ai = *I(p.Add(a, v(u(l0))+40))
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	if dv != 0 {
		goto d
	}
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	if dw != 0 {
		goto d
	}
	a5 = *I(p.Add(a, v(u(l0))+64))
	if a5 != 0 {
		aj = ai
		ak = a5
		goto E
	}
	cw = m.G1
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(cw+384)), 0, 4)))
	if a6 == 0 {
		goto i
	}
	cx = *I(p.Add(a, v(u(l0))+40))
	aj = cx
	ak = a6
E:
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 4528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = dx
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(ak+i(k[14]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj+8)), 0, 8))) = dy
	cy = *I(p.Add(a, v(u(l0))+40))
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8)))
d:
	m.G0 = K + 16
	cA = *I(p.Add(a, v(u(l0))+40))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(cA)), 8, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(ao)
	dC = j(v(ao) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(dC)
	dD = j(v(ao) >> 8)
	*B(p.Add(a, v(u(e))+2)) = b(dD)
	a8 = e + 4
	a9 = *I(p.Add(a, v(u(l0))+64))
	if a9 == 0 {
		f = a8
		goto c
	}
	ba = a9
	L = a8
D:
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 6276, 1))))
	if cB != 1 {
		f = L
		goto c
	}
	cC = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(cC)
	cD = *I(p.Add(a, v(u(l0))+64))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(cD)), 1768, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1, 1))) = b(cE)
	f = L + 2
c:
	bb = *I(p.Add(a, u(l0)))
	bc = bb + -12
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(l0+bd)), 3280, 8)))
	if dE == -1 {
		bf = bb
		bg = bd
		N = f
		goto F
	}
	cF = 17
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(cF)
	cG = *I(p.Add(a, u(bc)))
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(l0+cG)), 3280, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8))) = dF
	be = *I(p.Add(a, u(l0)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(be+-12)), 0, 4)))
	bf = be
	bg = cH
	N = f + 9
F:
	cI = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+bg)), 3288, 2))))
	if cI == 0 {
		w = N
		goto G
	}
	cJ = 18
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(cJ)
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(bf+-12)), 0, 4)))
	cL = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+cK)), 3288, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 2))) = h(cL)
	w = N + 3
G:
	al = *I(p.Add(a, v(u(l0))+64))
	if al == 0 {
		am = al
		o = w
		goto j
	}
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 143, 1))))
	if cM&1 == 0 {
		am = al
		o = w
		goto j
	}
	cN = 19
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(cN)
	cO = *I(p.Add(a, v(u(l0))+64))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO)), 1932, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(cP)
	cQ = *I(p.Add(a, v(u(l0))+64))
	am = cQ
	o = w + 2
j:
	if am == 0 {
		P = o
		goto k
	}
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if cR&1 == 0 {
		P = o
		goto k
	}
	cS = 20
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(cS)
	cT = *I(p.Add(a, v(u(l0))+64))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(cT)), 1944, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))) = b(cU)
	P = o + 2
k:
	bh = *I(p.Add(a, u(l0)))
	bi = bh + -12
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	bj = P - R
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+cV)), 142, 2))) = h(bj)
	cW = *I(p.Add(a, u(bi)))
	cX = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+cW)), 142, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 2))) = h(cX)
	Q = 1
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 88, 4)))
	cZ = m.T0[cY].(func(*base.Module, i) i)(m, l0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *I(p.Add(a, u(l0)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1+-12)), 0, 4)))
	bk = l0 + c2
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 136, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 144, 4)))
	c5 = Fn44033(m, l0, l1, P-c+cZ+c3+c4+1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		l = Q
		goto b
	}
	c7 = Fn44031(m, l0, l1, c, 13)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		l = Q
		goto b
	}
	c9 = *I(p.Add(a, u(l0)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 84, 4)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		l = Q
		goto b
	}
	dd = Fn44031(m, l0, l1, R, bj)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 0 {
		l = Q
		goto b
	}
	bl = 1
	df = *I(p.Add(a, u(l0)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df+-12)), 0, 4)))
	bm = l0 + dg
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 96, 4)))
	if bn != 0 {
		goto H
	}
	bo = 9359917
I:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 136, 4)))
	di = Fn44031(m, l0, l1, bo, dh+1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		l = bl
		goto b
	}
	dk = *I(p.Add(a, u(l0)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk+-12)), 0, 4)))
	bp = l0 + dl
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 92, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 144, 4)))
	do = Fn44031(m, l0, l1, dm, dn)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do != 0 {
		l = bl
		goto b
	}
	dq = Fn44032(m, l0, l1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	l = dq
	goto b
e:
	G = *I(p.Add(a, v(u(d))+v(k[8])))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 820, 4)))
	aL = i(*B(p.Add(a, v(u(G))+564)))
	if aL != 0 {
		goto J
	}
	aM = 0
K:
	if aL != 0 {
		goto L
	}
	aN = 0
M:
	aO = G + 196
	t = aM
	aP = G + 100
	aQ = aN
	goto z
J:
	aM = ck
	goto K
L:
	aN = G + 564
	goto M
h:
	cs = 254
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(cs)
	e = n + 2
	goto g
i:
	cz = Fn9091(m, K, 0)
	a = m.M
	if cz != 0 {
		goto i
	}
	a7 = *I(p.Add(a, v(u(l0))+40))
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	an = 1000000
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	bq = dA*an + dB
	br = base.I64_div_u_s(bq, an)
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = base.I64_extend32_s(br)
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 8))) = bq - br*an
	goto d
a:
	return 0
H:
	bo = bn
	goto I
}
func Fn45346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, c, at, s, au, Q, av, aw, t, ax, f, ay, az, aA, aB, aC i
	var w, x, R, aD, aE, aF, T, y, z, U, aG, aH, aI, V, aJ, aK i
	var aL, aM, aN, W, aO, aP, aQ, aR, aS, aT, aU, aV, aW, X, aX, aY i
	var aZ, a0, d, a1, a2, A, Y, a3, C, Z, e, aa, D, a4, a5, a6 i
	var ab, g, a7, E, F, a8, a9, G, ac, l, ad, H, ae, K, ba, L i
	var N, bb, O, P, bc, bd, be, bf, af, ag, bg, bh, bi, bj, bk, bl i
	var bm, bn, ah, bo, bp, bq, br, n, bs, bt, bu, bv, bw, bx, h, by i
	var bz, bA, bB, bC, bD, bE, ai, aj, ak, al, am, bF, bG, o, bH, bI i
	var bJ, bK, bL, bM, q, bN, bO, bP, bQ, bR, bS, bT, an, ao, ap, aq i
	var ar, bU, r, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 j
	_, _, _, _ = av, bg, bj, bl
	as = m.G0
	c = as - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 0
	*J(p.Add(a, v(u(c))+116)) = 0
	*J(p.Add(a, v(u(c))+80)) = 4294967296
	Fn45329(m, c+116, c+80, c+88, 2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	s = Fn9646(m, c+80, 311452)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		t = c + 80
		goto g
	}
	Q = s + 12
	av = Fn9646(m, Q, 404775)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		t = Q
		goto g
	}
	*I(p.Add(a, v(u(c))+112)) = 0
	*J(p.Add(a, v(u(c))+104)) = 0
	Fn16335(m, c+104, s, s+24, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto l
	}
	y = 24
m:
	z = c + 80 + y
	U = -1
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(z+U)), 0, 1))))
	if U < aG {
		goto n
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z+-12)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z+-4)), 0, 4)))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
n:
	V = y + -12
	if V != 0 {
		y = V
		goto m
	}
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if aJ < 0 {
		goto o
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = aK
	bY = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+80)) = bY
p:
	W = c + 92
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if aO < 0 {
		goto q
	}
	bZ = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = bZ
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4))) = aP
r:
	*I(p.Add(a, v(u(c))+76)) = 11015852
	*I(p.Add(a, v(u(c))+72)) = 18884
	*I(p.Add(a, v(u(c))+64)) = 18888
	X = l1 + 8
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	aY = *I(p.Add(a, v(u(l1))+4))
	Fn45347(m, l0, X, l1+36, aX, aY, c+116, c+104, c+80, c+64, 0, -1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if a0 != 0 {
		goto b
	}
	d = Fn9626(m, c+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = 0
	Y = Fn64572(m, a2, 65536, A, A)
	a = m.M
	if Y == A {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 0
s:
	a3 = *I(p.Add(a, u(d)))
	C = 0
	Z = Fn64572(m, a3, 2, C, C)
	a = m.M
	if Z == C {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 13686
t:
	e = 64
u:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[15]))), 0, 1))))
	if aa == 47 {
		goto i
	}
	if aa == 92 {
		goto i
	}
	e = e + -1
	goto u
f:
	return
b:
	bO = i(*S(p.Add(a, v(u(c))+103)))
	if -1 < bO {
		goto v
	}
	bP = *I(p.Add(a, v(u(c))+92))
	bQ = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
v:
	bR = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < bR {
		goto w
	}
	bS = *I(p.Add(a, v(u(c))+80))
	bT = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
w:
	*I(p.Add(a, v(u(c))+80)) = c + 104
	an = c + 80
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if ap == 0 {
		goto x
	}
	Fn14958(m, ao, ap)
	a = m.M
	aq = *I(p.Add(a, u(an)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	Fn9018(m, ar, bU-ar)
	a = m.M
x:
	r = *I(p.Add(a, v(u(c))+116))
	if r == 0 {
		goto y
	}
	*I(p.Add(a, v(u(c))+120)) = r
	bV = *I(p.Add(a, v(u(c))+124))
	Fn9018(m, r, bV-r)
	a = m.M
y:
	m.G0 = c + 128
	return
z:
	bI = i(*B(p.Add(a, v(u(c))+48)))
	*B(p.Add(a, u(l0))) = b(bI)
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if -1 < bJ {
		goto A
	}
	bK = *I(p.Add(a, v(u(l0))+4))
	bL = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
A:
	b7 = *J(p.Add(a, v(u(c))+52))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 8))) = b7
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 4))) = bM
	q = *I(p.Add(a, v(u(c))+36))
	if q == 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+40)) = q
	bN = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, q, bN-q)
	a = m.M
	goto b
c:
	bG = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if o == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = o
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	Fn9018(m, o, bH-o)
	a = m.M
B:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto f
g:
	ax = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if c+80 == t {
		goto C
	}
	f = t + -12
D:
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
	if -1 < ay {
		goto E
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	Fn9018(m, az, aA&2147483647)
	a = m.M
E:
	if f != c+80 {
		f = f + -12
		goto D
	}
C:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto c
l:
	aC = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = 24
F:
	x = c + 80 + w
	R = -1
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(x+R)), 0, 1))))
	if R < aD {
		goto G
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 4)))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
G:
	T = w + -12
	if T != 0 {
		w = T
		goto F
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto c
d:
	bE = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = c + 104
	ai = c + 80
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if ak == 0 {
		goto H
	}
	Fn14958(m, aj, ak)
	a = m.M
	al = *I(p.Add(a, u(ai)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	Fn9018(m, am, bF-am)
	a = m.M
H:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto c
o:
	aL = *I(p.Add(a, u(l2)))
	aM = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+80, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	goto p
q:
	aQ = *I(p.Add(a, u(l3)))
	aR = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, W, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		goto r
	}
	aT = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < aU {
		goto I
	}
	aV = *I(p.Add(a, v(u(c))+80))
	aW = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto d
h:
	bx = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 80
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 23, 1))))
	if -1 < by {
		goto J
	}
	bz = *I(p.Add(a, v(u(h))+12))
	bA = *I(p.Add(a, v(u(h))+20))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
J:
	bB = i(*S(p.Add(a, v(u(h))+11)))
	if -1 < bB {
		goto K
	}
	bC = *I(p.Add(a, u(h)))
	bD = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto d
a:
	bt = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if -1 < bu {
		goto L
	}
	bv = *I(p.Add(a, v(u(l0))+4))
	bw = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto h
i:
	D = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&1126449662787584 == 0 {
		g = D
		goto e
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[16]))), 0, 1))))
	if a4 != 112 {
		g = D
		goto e
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[17]))), 0, 1))))
	if a5 != 108 {
		g = D
		goto e
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[18]))), 0, 1))))
	if a6 == 95 {
		goto M
	}
	ab = 0
N:
	g = ab
e:
	if g == 0 {
		goto j
	}
	a7 = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, a7, 512, E, E)
	a = m.M
	if F == E {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = g
	a8 = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = a8
j:
	a9 = *I(p.Add(a, u(d)))
	G = 0
	ac = Fn64572(m, a9, 128, G, G)
	a = m.M
	if ac == G {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 235
O:
	l = 60
P:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[18]))), 0, 1))))
	if ad == 47 {
		goto k
	}
	if ad == 92 {
		goto k
	}
	H = -1
	ae = l + H
	if ae != H {
		l = ae
		goto P
	}
	K = H
Q:
	ba = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, ba, 64, L, L)
	a = m.M
	if N == L {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 59 - K
	*I(p.Add(a, u(N))) = K + 506466
R:
	bb = *I(p.Add(a, u(d)))
	O = 0
	P = Fn64572(m, bb, 256, O, O)
	a = m.M
	if P == O {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 14
	*I(p.Add(a, u(P))) = 484388
S:
	bc = *I(p.Add(a, u(l3)))
	bd = i(*S(p.Add(a, v(u(l3))+11)))
	be = *I(p.Add(a, u(l2)))
	bf = i(*S(p.Add(a, v(u(l2))+11)))
	if bf < 0 {
		goto T
	}
	af = l2
U:
	*I(p.Add(a, v(u(c))+4)) = af
	if bd < 0 {
		goto V
	}
	ag = l3
W:
	*I(p.Add(a, u(c))) = ag
	bg = Fn9627(m, d, 13686, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto X
	}
	bl = Fn9629(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = 0
	*J(p.Add(a, v(u(c))+36)) = 0
	*J(p.Add(a, v(u(c))+48)) = 21474836480
	Fn45329(m, c+36, c+48, c+56, 2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 11015852
	*I(p.Add(a, v(u(c))+28)) = 18884
	*I(p.Add(a, v(u(c))+20)) = 18888
	ah = 20
	bo = *I(p.Add(a, v(u(l1))+32))
	bp = *I(p.Add(a, v(u(l1))+4))
	Fn45347(m, c+48, X, l1+ah, bo, bp, c+36, c+104, c+80, c+ah, 1, 3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto Y
	}
	goto z
M:
	ab = 305676
	goto N
X:
	bi = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bj = Fn9629(m, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
k:
	K = l
	goto Q
T:
	af = be
	goto U
V:
	ag = bc
	goto W
Y:
	br = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if n == 0 {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = n
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	Fn9018(m, n, bs-n)
	a = m.M
Z:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
}
func Fn45761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aZ, b, a0, a1, a2, a3, F, aj, a4, a5, a6, G, a7, a8, a9, ba i
	var bb, ak, bc, bd, be, bf, al, bg, bh, bi, e, d, bj, bk, bl, bm i
	var bn, am, an, bo, bp, bq, br, H, ao, bs, bt, bu, x, ap, aq, K i
	var l, L, r, ar, as, at, au, y, z, av, aw, bv, ax, ay, N, n i
	var O, s, az, aA, aB, aC, A, C, aD, aE, bw, bx, by, bz, bA, bB i
	var bC, t, aF, aG, bD, D, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN i
	var bO, aH, P, c, bP, bQ, Q, aI, bR, R, aJ, f, aK, T, bS, bT i
	var bU, aL, o, bV, V, W, bW, bX, X, aM, E, aN, Y, aO, Z, bY i
	var aa, ab, bZ, ac, ad, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca i
	var aP, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aQ i
	var ae, q, cp, cq, aR, aS, af, aT, ag, ah, cr, ai, cs, aU, ct, cu i
	var cv, cw, cx, cy, w, cz, cA, cB, cC, cD, cE, cF, aV, g, cG, cH i
	var cI, cJ, cK, cL, aW, h, cM, cN, cO, cP, cQ, aX, aY i
	var cR, cS, cT, cU, cV, cW, cX j
	_, _, _, _, _, _, _, _ = a9, bA, cb, ci, cl, cn, cx, cE
	aZ = m.G0
	b = aZ - 320
	m.G0 = b
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 20, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	if a2 != 40 {
		goto j
	}
	base.MemoryFill(m, b+244, i(0), i(68))
	F = b + 236
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 8))) = 0
	aj = Fn8999(m, l2, 11011604, 11011572, 128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14176, 4)))
	Fn43886(m, b+20, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	G = Fn43892(m, b+96, aj, a5, b+20)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto q
	}
	bb = *I(p.Add(a, v(u(b))+48))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	if ak == 0 {
		goto r
	}
	bc = *I(p.Add(a, v(u(b))+36))
	m.T0[ak].(func(*base.Module, i))(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto s
	}
r:
	bf = *I(p.Add(a, v(u(b))+32))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	if al == 0 {
		goto t
	}
	bg = *I(p.Add(a, v(u(b))+20))
	m.T0[al].(func(*base.Module, i))(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto u
	}
t:
	*J(p.Add(a, v(u(b))+88)) = 0
	e = 0
d:
	d = Fn43904(m, G, b+88)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 1))))
	if bk != 0 {
		goto v
	}
	base.MemoryFill(m, b+20, i(0), i(68))
	if e&1 != 0 {
		goto e
	}
	bl = *I(p.Add(a, v(u(b))+88))
	bm = Fn44034(m, bl, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	am = 0
	if bm == am {
		e = am
		goto d
	}
	an = *I(p.Add(a, v(u(b))+88))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 20, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, an)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(b))+88))
	if bq != 2 {
		goto w
	}
	ao = Fn8999(m, H, 11011604, 11003628, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt+-12)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ao+bu)), 92, 4)))
	ap = 781865
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aq != 0 {
		goto x
	}
	av = ap
	aw = 0
y:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if aw-bv == 0 {
		goto e
	}
	ax = 886418
	ay = i(*B(p.Add(a, u(x))))
	if ay != 0 {
		goto z
	}
	aD = ax
	aE = 0
A:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	if aE-bw == 0 {
		goto e
	}
w:
	bx = *I(p.Add(a, v(u(l1))+1712))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 52, 4)))
	bA = m.T0[bz].(func(*base.Module, i, i, i) i)(m, H, b+20, bx)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	bC = *I(p.Add(a, v(u(b))+84))
	if bC == 254 {
		e = 1
		goto d
	}
	t = 0
B:
	aF = *I(p.Add(a, v(u(b))+84))
	aG = base.B2i32(t < aF)
	if aF <= t {
		e = aG
		goto d
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(b+20+t<<2)), 0, 4)))
	D = Fn9646(m, b+8, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	Fn45762(m, b+312, b+232, D, D)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto C
	}
	bK = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bK {
		goto D
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bM = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
D:
	bN = *I(p.Add(a, v(u(b))+240))
	if bN == 16 {
		e = aG
		goto d
	}
	t = t + 1
	goto B
k:
	m.G0 = b + 320
	return aX
j:
	aX = 0
	goto k
c:
	return 0
a:
	cL = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = b + 232
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4)))
	if h == 0 {
		goto E
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn15219(m, aW, cM)
	a = m.M
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn15219(m, aW, cN)
	a = m.M
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 27, 1))))
	if -1 < cO {
		goto F
	}
	cP = *I(p.Add(a, v(u(h))+16))
	cQ = *I(p.Add(a, v(u(h))+24))
	Fn9018(m, cP, cQ&2147483647)
	a = m.M
F:
	Fn9018(m, h, 28)
	a = m.M
E:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto c
q:
	a8 = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = Fn43692(m, b+20)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto a
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 1
	goto d
l:
	w = *I(p.Add(a, v(u(b))+92))
	if w == 0 {
		goto m
	}
	cz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(4), 4))), base.Ui32(i(-1))))
	if cz != 0 {
		goto m
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 8, 4)))
	m.T0[cB].(func(*base.Module, i))(m, w)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	Fn7929(m, w)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
m:
	cE = Fn43694(m, d)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aV = b + 232
	g = *I(p.Add(a, v(u(b))+236))
	if g == 0 {
		goto G
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn15219(m, aV, cG)
	a = m.M
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn15219(m, aV, cH)
	a = m.M
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))))
	if -1 < cI {
		goto H
	}
	cJ = *I(p.Add(a, v(u(g))+16))
	cK = *I(p.Add(a, v(u(g))+24))
	Fn9018(m, cJ, cK&2147483647)
	a = m.M
H:
	Fn9018(m, g, 28)
	a = m.M
G:
	if P != 0 {
		aX = 1
		goto k
	}
	goto j
I:
	cu = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < cu {
		goto J
	}
	cv = *I(p.Add(a, v(u(b))+8))
	cw = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, cv, cw&2147483647)
	a = m.M
J:
	cx = Fn9629(m, c)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto l
K:
	if e&1 == 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4))) = 11017936
	aU = 254
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4))) = aU
	Fn44412(m, aj, b+244)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto l
b:
	ck = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cl = Fn43693(m, b+88)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn43694(m, G)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
v:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if aH < 0 {
		goto N
	}
	P = aH
O:
	if P == 0 {
		goto K
	}
	c = Fn9626(m, b+20)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Q = 0
	aI = Fn64572(m, bQ, 65536, Q, Q)
	a = m.M
	if aI == Q {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 1
P:
	bR = *I(p.Add(a, u(c)))
	R = 0
	aJ = Fn64572(m, bR, 2, R, R)
	a = m.M
	if aJ == R {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 10596
Q:
	f = 19
R:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 1))))
	if aK == 47 {
		goto n
	}
	if aK == 92 {
		goto n
	}
	f = f + -1
	goto R
x:
	K = x + 1
	l = ap
	L = 8
	r = aq
S:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if r&255 != ar {
		y = l
		z = r
		goto f
	}
	if ar == 0 {
		y = l
		z = r
		goto f
	}
	if L == 0 {
		y = l
		z = r
		goto f
	}
	as = 1
	at = l + as
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if au != 0 {
		K = K + as
		l = at
		L = L + -1
		r = au
		goto S
	}
	y = at
	z = 0
f:
	av = y
	aw = z & 255
	goto y
z:
	N = x + 1
	n = ax
	O = 10
	s = ay
T:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if s&255 != az {
		A = n
		C = s
		goto g
	}
	if az == 0 {
		A = n
		C = s
		goto g
	}
	if O == 0 {
		A = n
		C = s
		goto g
	}
	aA = 1
	aB = n + aA
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if aC != 0 {
		N = N + aA
		n = aB
		O = O + -1
		s = aC
		goto T
	}
	A = aB
	C = 0
g:
	aD = A
	aE = C & 255
	goto A
C:
	bG = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < bH {
		goto U
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bJ = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto b
N:
	P = bO
	goto O
n:
	T = 0
	if f != 0 {
		o = T
		goto h
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[20]))), 0, 1))))
	if bS != 112 {
		o = T
		goto h
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if bT != 108 {
		o = T
		goto h
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[22]))), 0, 1))))
	if bU == 95 {
		goto V
	}
	aL = 0
W:
	o = aL
h:
	if o == 0 {
		goto o
	}
	bV = *I(p.Add(a, u(c)))
	V = 0
	W = Fn64572(m, bV, 512, V, V)
	a = m.M
	if W == V {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = o
	bW = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = bW
o:
	bX = *I(p.Add(a, u(c)))
	X = 0
	aM = Fn64572(m, bX, 128, X, X)
	a = m.M
	if aM == X {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 245
X:
	E = 35
Y:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(k[23]))), 0, 1))))
	if aN == 47 {
		goto p
	}
	if aN == 92 {
		goto p
	}
	Y = -1
	aO = E + Y
	if aO != Y {
		E = aO
		goto Y
	}
	Z = Y
Z:
	bY = *I(p.Add(a, u(c)))
	aa = 0
	ab = Fn64572(m, bY, 64, aa, aa)
	a = m.M
	if ab == aa {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 34 - Z
	*I(p.Add(a, u(ab))) = Z + 516155
aa:
	bZ = *I(p.Add(a, u(c)))
	ac = 0
	ad = Fn64572(m, bZ, 256, ac, ac)
	a = m.M
	if ad == ac {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = 34
	*I(p.Add(a, u(ad))) = 54112
ab:
	b0 = *I(p.Add(a, u(l1)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 8, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, i) i)(m, l1, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto i
	}
	b4 = i(*S(p.Add(a, v(u(d))+19)))
	if b4 < 0 {
		goto ac
	}
	aY = 16
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aY)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aY)), 0, 4))) = b5
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = cT
ad:
	b9 = *I(p.Add(a, v(u(b))+8))
	ca = i(*S(p.Add(a, v(u(b))+19)))
	*I(p.Add(a, u(b))) = b2
	if ca < 0 {
		goto ae
	}
	aP = b + 8
af:
	*I(p.Add(a, v(u(b))+4)) = aP
	cb = Fn9627(m, c, 10596, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto ag
	}
	goto I
V:
	aL = 305676
	goto W
i:
	ch = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ci = Fn9629(m, c)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto b
p:
	Z = E
	goto Z
ac:
	b6 = *I(p.Add(a, v(u(d))+8))
	b7 = *I(p.Add(a, v(u(d))+12))
	Fn7948(m, b+8, b6, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto i
	}
	goto ad
ae:
	aP = b9
	goto af
ag:
	cd = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < ce {
		goto ah
	}
	cf = *I(p.Add(a, v(u(b))+8))
	cg = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto i
L:
	aQ = *I(p.Add(a, v(u(b))+232))
	if aQ == F {
		goto ai
	}
	ae = 0
	q = aQ
aj:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 27, 1))))
	if cq < 0 {
		goto ak
	}
	aR = q + 16
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+244+ae<<2)), 0, 4))) = aR
	aS = *I(p.Add(a, v(u(q))+4))
	if aS == 0 {
		goto am
	}
	af = aS
an:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aT != 0 {
		af = aT
		goto an
	}
	ai = af
ao:
	if ai != F {
		ae = ae + 1
		q = ai
		goto aj
	}
ai:
	cs = *I(p.Add(a, v(u(b))+240))
	aU = cs
	goto M
ak:
	aR = cp
	goto al
am:
	ag = q
ap:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ag != cr {
		ag = ah
		goto ap
	}
	ai = ah
	goto ao
	goto c
}
func Fn45840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var aU, c, Z, aV, aW, aX, aY, F, G, o, aa, H, aZ, ab, a0, ac i
	var ad, a1, a2, ae, a3, a4, g, a5, af, a6, a7, ag, ah, K, a8, q i
	var ai, a9, aj, d, ba, bb, r, bc, ak, bd, s, be, al, bf, h, bg i
	var t, L, N, O, P, am, an, ao, ap, aq, Q, e, bh, bi, bj, bk i
	var w, bl, ar, bm, as, bn, bo, bp, bq, br, x, bs, at, bt, au, bu i
	var bv, bw, bx, av, by, bz, bA, bB, R, T, y, aw, V, bC, ax, bD i
	var ay, az, bE, bF, bG, bH, bI, aA, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var z, f, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, A, b6, aB, b7, aC, b8, b9, ca, cb, aD, cc, cd, ce, cf, W i
	var X, C, aE, Y, cg, aF, ch, aG, aH, ci, cj, ck, cl, cm, aI, cn i
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, D, aJ i
	var cC, aK, cD, cE, cF, cG, aL, cH, cI, cJ, cK, cL, cM, cN, cO, cP i
	var cQ, cR, cS, cT, aM, cU, cV, cW, cX, cY, cZ, c0, c1, c2, l, n i
	var c3, c4, c5, c6, aN, aO, c7, c8, c9, aP, E i
	var da, aQ, aR, aS, db, dc, dd, de, df, dg, dh, aT, di, dj, dk, dl j
	var dm j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a7, bc, be, bl, bs, bw, bP, b6, ca, ct, cA, cM, cO, cZ, c1, c6
	aU = m.G0
	c = aU - 224
	m.G0 = c
	if l0 != 0 {
		goto m
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aV = m.G1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+384)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 1756, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 52, 4)))
	F = 13118
	G = 0
	o = -40
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[9]))), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[10]))), 0, 4)))
	if F < H {
		goto g
	}
	if aa+H <= F {
		goto g
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	ab = 2
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+(F-H)<<(uint(ab)%32)+G<<(uint(ab)%32))), 0, 4)))
	ad = a0
o:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 466308
	ae = 1
	m.T0[a2].(func(*base.Module, i, i, i, i, i))(m, Z, ae, 13118, ad, c+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	E = ae
f:
	m.G0 = c + 224
	return E
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 7517
	*I(p.Add(a, v(u(c))+212)) = 519066
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = a4 + 1140
	*I(p.Add(a, v(u(c))+208)) = g
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if a5&15 != 0 {
		goto p
	}
	af = 0
	a6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(af), base.Ui32(i(10))))
	if a6 == af {
		goto q
	}
p:
	a7 = Fn9547(m, g, 0)
	a = m.M
q:
	ag = *I(p.Add(a, u(l1)))
	da = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8008, 8)))
	*J(p.Add(a, v(u(ag))+v(k[24]))) = da + 1
	ah = 0
	K = c + 56
	a8 = m.G0
	q = a8 - 16
	m.G0 = q
	ai = Fn9115(m, ah, 1, q+8)
	a = m.M
	if ai == ah {
		goto r
	}
	a9 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+28)), 0, 4))) = ai
s:
	m.G0 = q + 16
	aj = *I(p.Add(a, u(l1)))
	dc = j(*I(p.Add(a, v(u(c))+64)))
	dd = base.I64_div_u_s(dc, j(100))
	de = *J(p.Add(a, v(u(c))+56))
	df = base.I64_div_u_s(dd+de*10000000, j(10))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 8016, 8))) = df
	d = Fn9646(m, c+196, aj+9146)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	bc = base.B2i32(r < 0)
	if r < 0 {
		goto t
	}
	ak = d
u:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	be = base.B2i32(s < 0)
	if s < 0 {
		goto v
	}
	al = l2
w:
	bf = *I(p.Add(a, v(u(l2))+4))
	if s < 0 {
		goto x
	}
	h = s
y:
	bg = *I(p.Add(a, v(u(d))+4))
	if r < 0 {
		goto z
	}
	t = r
A:
	if u(h) < u(t) {
		goto B
	}
	L = t
C:
	N = 0
	if L == N {
		Q = N
		goto i
	}
	O = ak
	P = al
	am = L
D:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if an != ao {
		goto E
	}
	ap = 1
	aq = am + -1
	if aq != 0 {
		O = O + ap
		P = P + ap
		am = aq
		goto D
	}
	Q = N
i:
	if t != h {
		goto F
	}
	if Q == 0 {
		goto G
	}
F:
	e = Fn15420(m, c+56)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	bi = Fn9639(m, e, 1497072, 52)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	bk = *I(p.Add(a, u(l2)))
	w = i(*S(p.Add(a, v(u(l2))+11)))
	bl = base.B2i32(w < 0)
	if w < 0 {
		goto H
	}
	ar = l2
I:
	bm = *I(p.Add(a, v(u(l2))+4))
	if w < 0 {
		goto J
	}
	as = w
K:
	bn = Fn9639(m, bi, ar, as)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	bp = Fn9639(m, bn, 1496559, 27)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	br = *I(p.Add(a, u(d)))
	x = i(*S(p.Add(a, v(u(d))+11)))
	bs = base.B2i32(x < 0)
	if x < 0 {
		goto L
	}
	at = d
M:
	bt = *I(p.Add(a, v(u(d))+4))
	if x < 0 {
		goto N
	}
	au = x
O:
	bu = Fn9639(m, bp, at, au)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	bw = Fn9639(m, bu, 1141950, 46)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	av = *I(p.Add(a, u(l1)))
	by = m.G1
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by+384)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 1756, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 52, 4)))
	R = 13118
	T = 0
	y = -40
P:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[9]))), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[10]))), 0, 4)))
	if R < V {
		goto j
	}
	if aw+V <= R {
		goto j
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	ax = 2
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC+(R-V)<<(uint(ax)%32)+T<<(uint(ax)%32))), 0, 4)))
	az = bD
Q:
	Fn15195(m, c+44, e+4, c+223)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	bH = *I(p.Add(a, v(u(c))+44))
	bI = i(*S(p.Add(a, v(u(c))+55)))
	if bI < 0 {
		goto R
	}
	aA = c + 44
S:
	*I(p.Add(a, v(u(c))+16)) = aA
	m.T0[bG].(func(*base.Module, i, i, i, i, i))(m, av, 1, 13118, az, c+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto T
	}
	cQ = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < cQ {
		goto U
	}
	cR = *I(p.Add(a, v(u(c))+44))
	cS = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, cR, cS&2147483647)
	a = m.M
U:
	cT = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aM
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aM+-12)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+cU)), 0, 4))) = cV
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 9686584
	cW = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if -1 < cW {
		goto V
	}
	cX = *I(p.Add(a, v(u(e))+36))
	cY = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, cX, cY&2147483647)
	a = m.M
V:
	*I(p.Add(a, v(u(e))+4)) = 9686480
	cZ = Fn8423(m, e+8)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c1 = Fn8075(m, e+56)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	l = 1
	n = cT
e:
	c3 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < c3 {
		goto W
	}
	c4 = *I(p.Add(a, u(d)))
	c5 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
W:
	c6 = Fn9550(m, g)
	a = m.M
	if n == 0 {
		E = l
		goto f
	}
	aN = 0
	aO = *I(p.Add(a, u(l1)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 1492, 4)))
	c8 = Fn45841(m, c7, aO, aN)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	if c8 != 0 {
		E = aN
		goto f
	}
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(aP)
	E = aP
	goto f
X:
	ad = 433701
	goto o
g:
	ac = o + 4
	if ac != 0 {
		G = aa + G
		o = ac
		goto n
	}
	goto X
b:
	return 0
Y:
	cD = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < cD {
		goto Z
	}
	cE = *I(p.Add(a, v(u(c))+44))
	cF = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, cE, cF&2147483647)
	a = m.M
Z:
	cG = 0
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aL
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aL+-12)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+cH)), 0, 4))) = cI
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 9686584
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 47, 1))))
	if -1 < cJ {
		goto aa
	}
	cK = *I(p.Add(a, v(u(f))+36))
	cL = *I(p.Add(a, v(u(f))+44))
	Fn9018(m, cK, cL&2147483647)
	a = m.M
aa:
	*I(p.Add(a, v(u(f))+4)) = 9686480
	cM = Fn8423(m, f+8)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	cO = Fn8075(m, f+56)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	l = 1
	n = cG
	goto e
ab:
	D = 0
	if h == D {
		goto k
	}
	if v(l3) <= v(aT) {
		goto k
	}
	aJ = 0
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9676, 1))))
	if cC&1 == aJ {
		l = D
		n = aJ
		goto e
	}
	*J(p.Add(a, v(u(z))+v(k[25]))) = l3
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 10273, 1))) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aK
	l = D
	n = 1
	goto e
h:
	cz = i(m.ExcTag)
	dm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cA = Fn12971(m, c+208)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(dm)
		m.ExcPending = 1
	}
	goto b
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = 0
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	aR = 1000000000
	aS = base.I64_div_u_s(aQ, aR)
	*J(p.Add(a, u(K))) = aS
	db = aQ - aS*aR
	*U(p.Add(a, v(u(K))+8)) = u(db)
	goto s
t:
	ak = bb
	goto u
v:
	al = bd
	goto w
x:
	h = bf
	goto y
z:
	t = bg
	goto A
B:
	L = h
	goto C
E:
	Q = an - ao
	goto i
d:
	cv = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < cw {
		goto ac
	}
	cx = *I(p.Add(a, u(d)))
	cy = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
	goto h
G:
	z = *I(p.Add(a, u(l1)))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 9664, 8)))
	if v(aT) <= v(l3) {
		goto ab
	}
	f = Fn15420(m, c+56)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	bS = Fn9639(m, f, 1516361, 51)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn8127(m, bS, l3)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn9639(m, bU, 1516324, 36)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, u(l1)))
	di = *J(p.Add(a, base.MemoryEA(m, v(u(bY)), 9664, 8)))
	bZ = Fn8127(m, bW, di)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn9639(m, bZ, 1552161, 63)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn9639(m, b1, 1495788, 17)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, u(d)))
	A = i(*S(p.Add(a, v(u(d))+11)))
	b6 = base.B2i32(A < 0)
	if A < 0 {
		goto ad
	}
	aB = d
ae:
	b7 = *I(p.Add(a, v(u(d))+4))
	if A < 0 {
		goto af
	}
	aC = A
ag:
	b8 = Fn9639(m, b3, aB, aC)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn9639(m, b8, 1407478, 2)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aD = *I(p.Add(a, u(l1)))
	cc = m.G1
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc+384)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 1756, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 52, 4)))
	W = 13118
	X = 0
	C = -40
ah:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[9]))), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[10]))), 0, 4)))
	if W < Y {
		goto l
	}
	if aE+Y <= W {
		goto l
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	aF = 2
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg+(W-Y)<<(uint(aF)%32)+X<<(uint(aF)%32))), 0, 4)))
	aH = ch
ai:
	Fn15195(m, c+44, f+4, c+223)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	cl = *I(p.Add(a, v(u(c))+44))
	cm = i(*S(p.Add(a, v(u(c))+55)))
	if cm < 0 {
		goto aj
	}
	aI = c + 44
ak:
	*I(p.Add(a, u(c))) = aI
	m.T0[ck].(func(*base.Module, i, i, i, i, i))(m, aD, 1, 13118, aH, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto al
	}
	goto Y
c:
	bO = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = Fn15421(m, e)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto d
	}
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto d
H:
	ar = bk
	goto I
J:
	as = bm
	goto K
L:
	at = br
	goto M
N:
	au = bt
	goto O
am:
	az = 433701
	goto Q
j:
	ay = y + 4
	if ay != 0 {
		T = aw + T
		y = ay
		goto P
	}
	goto am
R:
	aA = bH
	goto S
T:
	bK = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < bL {
		goto an
	}
	bM = *I(p.Add(a, v(u(c))+44))
	bN = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
an:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto c
a:
	cs = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = Fn15421(m, f)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto d
	}
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto d
ad:
	aB = b5
	goto ae
af:
	aC = b7
	goto ag
ao:
	aH = 433701
	goto ai
l:
	aG = C + 4
	if aG != 0 {
		X = aE + X
		C = aG
		goto ah
	}
	goto ao
aj:
	aI = cl
	goto ak
al:
	co = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < cp {
		goto ap
	}
	cq = *I(p.Add(a, v(u(c))+44))
	cr = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
ap:
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto a
k:
	l = D
	n = 0
	goto e
}
func Fn46750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aK, b, aL, aM, aN, aO, aP, aQ, aR, c, aS, aT, R, aU, o, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, T, a5, a6, U, a7, a8, E i
	var a9, ba, bb, V, bc, bd, be, bf, bg, W, X, d, bh, bi, bj, Y i
	var bk, bl, bm, bn, bo, bp, bq, br, Z, q, bs, bt, bu, F, bv, aa i
	var ab, e, ac, bw, bx, by, bz, bA, bB, bC, f, bD, bE, ad, bF, G i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ae, bQ, bR, af, bS, bT i
	var H, bU, bV, bW, ag, bX, bY, bZ, b0, b1, ah, ai, g, b2, b3, b4 i
	var aj, b5, b6, b7, b8, b9, ca, cb, cc, r, ak, cd, al, t, ce, am i
	var an, cf, cg, K, ch, ao, ap, h, ci, s, L, cj, ck, cl, N, cm i
	var aq, ar, k, cn, co, cp, as, w, cq, at, au, cr, cs, O, ct, av i
	var aw, l, cu, P, cv, cw, cx, cy, Q, cz, ax, ay, n, cA, cB, cC i
	var az, x, cD, aA, aB, aC, y, cE, aD, aE, aF, z, cF, aG, aH, cG i
	var A, cH, cI, C, cJ, D i
	var aI, cK, cL, cM, aJ, cN, cO, cP, cQ, cR j
	_, _, _, _, _ = ce, cq, cD, cE, cF
	aK = m.G0
	b = aK - 48
	m.G0 = b
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 148, 4)))
	aI = m.T0[aM].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aI == -1 {
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	Fn46747(m, b+40, aP, aI)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 1))))
	if aR != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(b))+40))
	if c == 0 {
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 72, 4)))
	R = m.T0[aT].(func(*base.Module, i) i)(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto h
	}
	o = Fn11138(m, b+28, 484980)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 40, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, R, o)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto q
	}
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a3 {
		goto r
	}
	a4 = *I(p.Add(a, u(o)))
	Fn9058(m, a4)
	a = m.M
r:
	if aY == 0 {
		goto s
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+-48)), 0, 4)))
	U = T + a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 20, 4)))
	E = m.T0[a8].(func(*base.Module, i) i)(m, U)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto i
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if bb < 0 {
		goto t
	}
	V = E
u:
	*I(p.Add(a, v(u(b))+16)) = V
	Fn52178(m, 1814, 0, b+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto i
	}
b:
	D = 1
d:
	m.G0 = b + 48
	return D
e:
	cI = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if C == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = C
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	Fn9018(m, C, cJ-C)
	a = m.M
v:
	{
		m.ExcTag = u(cI)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
a:
	return 0
c:
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 304, 4)))
	F = m.T0[bu].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if aa == ab {
		goto j
	}
	e = aa
w:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 100, 4)))
	aJ = m.T0[bx].(func(*base.Module, i) j)(m, ac+32)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aJ == -1 {
		goto f
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	Fn46747(m, b+40, bA, aJ)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 1))))
	if bC != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(b))+40))
	if f == 0 {
		goto f
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 72, 4)))
	ad = m.T0[bE].(func(*base.Module, i) i)(m, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto k
	}
	G = Fn11138(m, b+28, 484980)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto k
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 40, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i) i)(m, ad, G)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto x
	}
	bO = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < bO {
		goto y
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, bP)
	a = m.M
y:
	if bJ == 0 {
		goto z
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+-48)), 0, 4)))
	af = ae + bR
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 20, 4)))
	H = m.T0[bT].(func(*base.Module, i) i)(m, af)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto l
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if bW < 0 {
		goto A
	}
	ag = H
B:
	*I(p.Add(a, u(b))) = ag
	Fn52178(m, 1814, 0, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto l
	}
	goto b
q:
	a0 = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a1 {
		goto C
	}
	a2 = *I(p.Add(a, u(o)))
	Fn9058(m, a2)
	a = m.M
C:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
s:
	*I(p.Add(a, v(u(b))+36)) = 0
	*J(p.Add(a, v(u(b))+28)) = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 236, 4)))
	bf = m.T0[be].(func(*base.Module, i, i) i)(m, c, b+28)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto e
	}
	W = *I(p.Add(a, v(u(b))+28))
	if bf != 0 {
		Z = 1
		q = W
		goto m
	}
	X = *I(p.Add(a, v(u(b))+32))
	d = W
D:
	if d == X {
		goto n
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bh != 2 {
		goto E
	}
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	bi = *I(p.Add(a, u(c)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+-48)), 0, 4)))
	Y = c + bj
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 12, 4)))
	cM = m.T0[bl].(func(*base.Module, i) j)(m, Y)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto e
	}
	if cL == cM {
		goto F
	}
E:
	bn = *I(p.Add(a, v(u(l1))+8))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 248, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i) i)(m, c, 0, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto e
	}
	if bp != 0 {
		goto n
	}
F:
	d = d + 16
	goto D
i:
	goto a
t:
	V = ba
	goto u
m:
	if q == 0 {
		goto G
	}
	*I(p.Add(a, v(u(b))+32)) = q
	bs = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, q, bs-q)
	a = m.M
G:
	if Z != 0 {
		goto b
	}
	goto c
n:
	br = *I(p.Add(a, v(u(b))+28))
	Z = base.B2i32(d != X)
	q = br
	goto m
g:
	cG = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if A == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = A
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	Fn9018(m, A, cH-A)
	a = m.M
H:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
j:
	cf = *I(p.Add(a, u(l0)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 336, 4)))
	K = m.T0[cg].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if ao != ap {
		goto I
	}
	D = 0
	goto d
f:
	al = e + 4
	t = *I(p.Add(a, v(u(F))+4))
	ce = base.B2i32(e == t)
	if e == t {
		goto J
	}
	am = al
K:
	if e == t {
		goto L
	}
	an = al
M:
	if an != ab {
		e = am
		goto w
	}
	goto j
x:
	bL = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < bM {
		goto N
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, bN)
	a = m.M
N:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto a
k:
	goto a
z:
	*I(p.Add(a, v(u(b))+36)) = 0
	*J(p.Add(a, v(u(b))+28)) = 0
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 236, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i, i) i)(m, f, b+28)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto g
	}
	ah = *I(p.Add(a, v(u(b))+28))
	if b0 != 0 {
		r = ah
		ak = 1
		goto o
	}
	ai = *I(p.Add(a, v(u(b))+32))
	g = ah
O:
	if g == ai {
		goto p
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if b2 != 2 {
		goto P
	}
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	b3 = *I(p.Add(a, u(f)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+-48)), 0, 4)))
	aj = f + b4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 12, 4)))
	cP = m.T0[b6].(func(*base.Module, i) j)(m, aj)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto g
	}
	if cO == cP {
		goto Q
	}
P:
	b8 = *I(p.Add(a, v(u(l1))+8))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 248, 4)))
	ca = m.T0[b9].(func(*base.Module, i, i, i) i)(m, f, 0, g)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto g
	}
	if ca != 0 {
		goto p
	}
Q:
	g = g + 16
	goto O
l:
	goto a
A:
	ag = bV
	goto B
o:
	if r == 0 {
		goto R
	}
	*I(p.Add(a, v(u(b))+32)) = r
	cd = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, r, cd-r)
	a = m.M
R:
	if ak != 0 {
		goto b
	}
	goto f
p:
	cc = *I(p.Add(a, v(u(b))+28))
	r = cc
	ak = base.B2i32(g != ai)
	goto o
J:
	am = e
	goto K
L:
	an = t
	goto M
I:
	h = ao
S:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = ci + 32
	L = Fn46754(m, l1, s)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if L != 0 {
		D = L
		goto d
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 144, 4)))
	N = m.T0[cl].(func(*base.Module, i) i)(m, s)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if aq == ar {
		goto T
	}
	k = aq
U:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	co = Fn46755(m, l1, cn+4)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto b
	}
	as = k + 4
	w = *I(p.Add(a, v(u(N))+4))
	cq = base.B2i32(k == w)
	if k == w {
		goto V
	}
	at = as
W:
	if k == w {
		goto X
	}
	au = as
Y:
	if au != ar {
		k = at
		goto U
	}
T:
	cr = *I(p.Add(a, u(s)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 156, 4)))
	O = m.T0[cs].(func(*base.Module, i) i)(m, s)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if av == aw {
		goto Z
	}
	l = av
aa:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = cu + 32
	cv = Fn46754(m, l1, P)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto b
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 144, 4)))
	Q = m.T0[cy].(func(*base.Module, i) i)(m, P)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if ax == ay {
		goto ab
	}
	n = ax
ac:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	cB = Fn46755(m, l1, cA+4)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto b
	}
	az = n + 4
	x = *I(p.Add(a, v(u(Q))+4))
	cD = base.B2i32(n == x)
	if n == x {
		goto ad
	}
	aA = az
ae:
	if n == x {
		goto af
	}
	aB = az
ag:
	if aB != ay {
		n = aA
		goto ac
	}
ab:
	aC = l + 4
	y = *I(p.Add(a, v(u(O))+4))
	cE = base.B2i32(l == y)
	if l == y {
		goto ah
	}
	aD = aC
ai:
	if l == y {
		goto aj
	}
	aE = aC
ak:
	if aE != aw {
		l = aD
		goto aa
	}
Z:
	aF = h + 4
	z = *I(p.Add(a, v(u(K))+4))
	cF = base.B2i32(h == z)
	if h == z {
		goto al
	}
	aG = aF
am:
	if h == z {
		goto an
	}
	aH = aF
ao:
	if aH != ap {
		h = aG
		goto S
	}
	D = L
	goto d
V:
	at = k
	goto W
X:
	au = w
	goto Y
ad:
	aA = n
	goto ae
af:
	aB = x
	goto ag
ah:
	aD = l
	goto ai
aj:
	aE = y
	goto ak
al:
	aG = h
	goto am
an:
	aH = z
	goto ao
}
func Fn48120(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, b, d, c, H, K, L, f, N, O, E, g, P, Q, F, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, h i
	var ai, k, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, l, av i
	var n, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, o, aI, q i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX i
	var aY, aZ, a0, a1, s, a2, a3, a4, a5, a6, a7, a8, t, a9, ba, bb i
	var bc, bd, be, bf, w, bg, bh, bi, bj, bk, bl, bm, x, bn, bo, bp i
	var bq, br, bs, bt, y, bu, C, bv, bw, bx, by, bz, bA, z, bB, bC i
	var bD, bE, bF, bG, bH, A, bI, bJ, bK, bL, bM, bN, bO, B, bP, bQ i
	var bR, bS, bT, bU, bV, e, bW, bX, bY, bZ, b0, b1, b2, b3 i
	var D, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci j
	var cj, ck, cl, cm j
	_ = K
	G = m.G0
	b = G - 48
	m.G0 = b
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = D
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	d = l0 + 44
	base.MemoryFill(m, d, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11030796
	c = l0 + 4
	Fn48121(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn12400(m, l0+8, 18388788)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = Fn11138(m, b+36, 970926)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if O != 0 {
		goto g
	}
	E = 9359917
h:
	g = Fn11138(m, b+12, E)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn48047(m, b+24, 1433214, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	F = 0
	Fn48023(m, c, F, f, b+24, F)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ac {
		goto j
	}
	ad = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ad)
	a = m.M
j:
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ae {
		goto k
	}
	af = *I(p.Add(a, u(g)))
	Fn9058(m, af)
	a = m.M
k:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ag {
		goto l
	}
	ah = *I(p.Add(a, u(f)))
	Fn9058(m, ah)
	a = m.M
l:
	h = Fn11138(m, b+36, 929435)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = Fn11138(m, b+24, 405223)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	Fn48023(m, c, 1, h, k, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto m
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ar {
		goto n
	}
	as = *I(p.Add(a, u(k)))
	Fn9058(m, as)
	a = m.M
n:
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < at {
		goto o
	}
	au = *I(p.Add(a, u(h)))
	Fn9058(m, au)
	a = m.M
o:
	l = Fn11138(m, b+36, 929448)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = Fn11138(m, b+24, 403907)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	Fn48023(m, c, 2, l, n, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto p
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aE {
		goto q
	}
	aF = *I(p.Add(a, u(n)))
	Fn9058(m, aF)
	a = m.M
q:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aG {
		goto r
	}
	aH = *I(p.Add(a, u(l)))
	Fn9058(m, aH)
	a = m.M
r:
	o = Fn11138(m, b+36, 797564)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = Fn11138(m, b+24, 265278)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	Fn48023(m, c, 3, o, q, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto s
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aR {
		goto t
	}
	aS = *I(p.Add(a, u(q)))
	Fn9058(m, aS)
	a = m.M
t:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aT {
		goto u
	}
	aU = *I(p.Add(a, u(o)))
	Fn9058(m, aU)
	a = m.M
u:
	r = Fn11138(m, b+36, 307403)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn25388(m, d, r)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto v
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a0 {
		goto w
	}
	a1 = *I(p.Add(a, u(r)))
	Fn9058(m, a1)
	a = m.M
w:
	s = Fn11138(m, b+36, 453893)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn25388(m, d, s)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto x
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a7 {
		goto y
	}
	a8 = *I(p.Add(a, u(s)))
	Fn9058(m, a8)
	a = m.M
y:
	t = Fn11138(m, b+36, 458664)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn25388(m, d, t)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto z
	}
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < be {
		goto A
	}
	bf = *I(p.Add(a, u(t)))
	Fn9058(m, bf)
	a = m.M
A:
	w = Fn11138(m, b+36, 459004)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn25388(m, d, w)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto B
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bl {
		goto C
	}
	bm = *I(p.Add(a, u(w)))
	Fn9058(m, bm)
	a = m.M
C:
	x = Fn11138(m, b+36, 458163)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn25388(m, d, x)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto D
	}
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bs {
		goto E
	}
	bt = *I(p.Add(a, u(x)))
	Fn9058(m, bt)
	a = m.M
E:
	y = Fn11138(m, b+36, 1493308)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	C = l0 + 56
	Fn25388(m, C, y)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto F
	}
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bz {
		goto G
	}
	bA = *I(p.Add(a, u(y)))
	Fn9058(m, bA)
	a = m.M
G:
	z = Fn11138(m, b+36, 1492415)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn25388(m, C, z)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto H
	}
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bG {
		goto I
	}
	bH = *I(p.Add(a, u(z)))
	Fn9058(m, bH)
	a = m.M
I:
	A = Fn11138(m, b+36, 870831)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn25388(m, C, A)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto J
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bN {
		goto K
	}
	bO = *I(p.Add(a, u(A)))
	Fn9058(m, bO)
	a = m.M
K:
	B = Fn11138(m, b+36, 1493767)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn25388(m, C, B)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto L
	}
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < b2 {
		goto M
	}
	b3 = *I(p.Add(a, u(B)))
	Fn9058(m, b3)
	a = m.M
M:
	m.G0 = b + 48
	return l0
a:
	bU = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11030844
	bV = m.G0
	e = bV - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bW {
		goto N
	}
	bX = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bX)
	a = m.M
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0 + 56
	Fn23093(m, e+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 44
	Fn23093(m, e+12)
	a = m.M
	bY = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, bY)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, bZ)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	b0 = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < b0 {
		goto O
	}
	b1 = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, b1)
	a = m.M
O:
	m.G0 = e + 16
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	return 0
b:
	Z = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto P
	}
	ab = *I(p.Add(a, u(f)))
	Fn9058(m, ab)
	a = m.M
P:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
g:
	E = 323968
	goto h
c:
	W = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < X {
		goto Q
	}
	Y = *I(p.Add(a, u(g)))
	Fn9058(m, Y)
	a = m.M
Q:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto b
i:
	T = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < U {
		goto R
	}
	V = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, V)
	a = m.M
R:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto c
d:
	ao = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ap {
		goto S
	}
	aq = *I(p.Add(a, u(h)))
	Fn9058(m, aq)
	a = m.M
S:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto a
m:
	al = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < am {
		goto T
	}
	an = *I(p.Add(a, u(k)))
	Fn9058(m, an)
	a = m.M
T:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto d
e:
	aB = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aC {
		goto U
	}
	aD = *I(p.Add(a, u(l)))
	Fn9058(m, aD)
	a = m.M
U:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto a
p:
	ay = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < az {
		goto V
	}
	aA = *I(p.Add(a, u(n)))
	Fn9058(m, aA)
	a = m.M
V:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto e
f:
	aO = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aP {
		goto W
	}
	aQ = *I(p.Add(a, u(o)))
	Fn9058(m, aQ)
	a = m.M
W:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
s:
	aL = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aM {
		goto X
	}
	aN = *I(p.Add(a, u(q)))
	Fn9058(m, aN)
	a = m.M
X:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto f
v:
	aX = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aY {
		goto Y
	}
	aZ = *I(p.Add(a, u(r)))
	Fn9058(m, aZ)
	a = m.M
Y:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
x:
	a4 = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a5 {
		goto Z
	}
	a6 = *I(p.Add(a, u(s)))
	Fn9058(m, a6)
	a = m.M
Z:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
z:
	bb = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bc {
		goto aa
	}
	bd = *I(p.Add(a, u(t)))
	Fn9058(m, bd)
	a = m.M
aa:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
B:
	bi = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bj {
		goto ab
	}
	bk = *I(p.Add(a, u(w)))
	Fn9058(m, bk)
	a = m.M
ab:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto a
D:
	bp = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bq {
		goto ac
	}
	br = *I(p.Add(a, u(x)))
	Fn9058(m, br)
	a = m.M
ac:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
F:
	bw = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bx {
		goto ad
	}
	by = *I(p.Add(a, u(y)))
	Fn9058(m, by)
	a = m.M
ad:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto a
H:
	bD = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bE {
		goto ae
	}
	bF = *I(p.Add(a, u(z)))
	Fn9058(m, bF)
	a = m.M
ae:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto a
J:
	bK = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bL {
		goto af
	}
	bM = *I(p.Add(a, u(A)))
	Fn9058(m, bM)
	a = m.M
af:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
L:
	bR = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bS {
		goto ag
	}
	bT = *I(p.Add(a, u(B)))
	Fn9058(m, bT)
	a = m.M
ag:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
}
func Fn48543(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, c, D, e, E, F, G, H, J, K, L, N, f, O, g i
	var P, d, h, k, Q, R, T, U, V, W, X, Y, Z, aa, ab, l i
	var ac, n, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, o, ap i
	var q, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, r, aC, s i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, t, aP, w, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, x, a2, y, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, z, bf, A, bg, bh, bi i
	var bj, bk, bl, bm, bn, bo, bp, B, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN j
	_, _, _, _ = F, bp, bs, bt
	C = m.G0
	b = C - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0, 11055196)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11055136
	e = Fn11138(m, b+84, 142015)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn12400(m, c+24, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto k
	}
	N = *I(p.Add(a, u(e)))
	Fn9058(m, N)
	a = m.M
k:
	f = Fn11138(m, b+84, 965452)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = Fn11138(m, b+72, 872121)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	d = c + 8
	h = c + 48
	k = c + 60
	Fn46625(m, d, 0, f, g, h, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto l
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Y {
		goto m
	}
	Z = *I(p.Add(a, u(g)))
	Fn9058(m, Z)
	a = m.M
m:
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto n
	}
	ab = *I(p.Add(a, u(f)))
	Fn9058(m, ab)
	a = m.M
n:
	l = Fn11138(m, b+84, 863006)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = Fn11138(m, b+60, 871701)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	Fn46625(m, d, 1, l, n, h, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto o
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < al {
		goto p
	}
	am = *I(p.Add(a, u(n)))
	Fn9058(m, am)
	a = m.M
p:
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < an {
		goto q
	}
	ao = *I(p.Add(a, u(l)))
	Fn9058(m, ao)
	a = m.M
q:
	o = Fn11138(m, b+84, 863096)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = Fn11138(m, b+48, 871630)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	Fn46625(m, d, 2, o, q, h, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto r
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < ay {
		goto s
	}
	az = *I(p.Add(a, u(q)))
	Fn9058(m, az)
	a = m.M
s:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aA {
		goto t
	}
	aB = *I(p.Add(a, u(o)))
	Fn9058(m, aB)
	a = m.M
t:
	r = Fn11138(m, b+84, 1032889)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = Fn11138(m, b+36, 870370)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
	Fn46625(m, d, 3, r, s, h, k)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto u
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aL {
		goto v
	}
	aM = *I(p.Add(a, u(s)))
	Fn9058(m, aM)
	a = m.M
v:
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aN {
		goto w
	}
	aO = *I(p.Add(a, u(r)))
	Fn9058(m, aO)
	a = m.M
w:
	t = Fn11138(m, b+84, 912361)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	w = Fn11138(m, b+24, 871471)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	Fn46625(m, d, 4, t, w, h, k)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto x
	}
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aY {
		goto y
	}
	aZ = *I(p.Add(a, u(w)))
	Fn9058(m, aZ)
	a = m.M
y:
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a0 {
		goto z
	}
	a1 = *I(p.Add(a, u(t)))
	Fn9058(m, a1)
	a = m.M
z:
	x = Fn11138(m, b+84, 863054)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	y = Fn11138(m, b+12, 1428665)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto h
	}
	Fn46625(m, d, 0, x, y, c+72, c+84)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto A
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bb {
		goto B
	}
	bc = *I(p.Add(a, u(y)))
	Fn9058(m, bc)
	a = m.M
B:
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bd {
		goto C
	}
	be = *I(p.Add(a, u(x)))
	Fn9058(m, be)
	a = m.M
C:
	z = Fn11138(m, b+84, 965430)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	A = Fn11138(m, b+12, 1438179)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto i
	}
	Fn46625(m, d, 0, z, A, c+96, c+108)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto D
	}
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bu {
		goto E
	}
	bv = *I(p.Add(a, u(A)))
	Fn9058(m, bv)
	a = m.M
E:
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bw {
		goto F
	}
	bx = *I(p.Add(a, u(z)))
	Fn9058(m, bx)
	a = m.M
F:
	m.G0 = b + 96
	return c
b:
	return 0
a:
	bo = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = 11055196
	B = *I(p.Add(a, base.MemoryEA(m, 11055196, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = B
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(B+-60)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, 11055196, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bq)), 0, 4))) = br
	bs = Fn46627(m, c+160)
	a = m.M
	bt = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto b
j:
	H = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < J {
		goto G
	}
	K = *I(p.Add(a, u(e)))
	Fn9058(m, K)
	a = m.M
G:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
c:
	V = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < W {
		goto H
	}
	X = *I(p.Add(a, u(f)))
	Fn9058(m, X)
	a = m.M
H:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
l:
	R = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < T {
		goto I
	}
	U = *I(p.Add(a, u(g)))
	Fn9058(m, U)
	a = m.M
I:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto c
d:
	ai = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aj {
		goto J
	}
	ak = *I(p.Add(a, u(l)))
	Fn9058(m, ak)
	a = m.M
J:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
o:
	af = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ag {
		goto K
	}
	ah = *I(p.Add(a, u(n)))
	Fn9058(m, ah)
	a = m.M
K:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto d
e:
	av = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aw {
		goto L
	}
	ax = *I(p.Add(a, u(o)))
	Fn9058(m, ax)
	a = m.M
L:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
r:
	as = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < at {
		goto M
	}
	au = *I(p.Add(a, u(q)))
	Fn9058(m, au)
	a = m.M
M:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto e
f:
	aI = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aJ {
		goto N
	}
	aK = *I(p.Add(a, u(r)))
	Fn9058(m, aK)
	a = m.M
N:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
u:
	aF = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aG {
		goto O
	}
	aH = *I(p.Add(a, u(s)))
	Fn9058(m, aH)
	a = m.M
O:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto f
g:
	aV = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aW {
		goto P
	}
	aX = *I(p.Add(a, u(t)))
	Fn9058(m, aX)
	a = m.M
P:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
x:
	aS = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aT {
		goto Q
	}
	aU = *I(p.Add(a, u(w)))
	Fn9058(m, aU)
	a = m.M
Q:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto g
h:
	a8 = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < a9 {
		goto R
	}
	ba = *I(p.Add(a, u(x)))
	Fn9058(m, ba)
	a = m.M
R:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
A:
	a5 = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < a6 {
		goto S
	}
	a7 = *I(p.Add(a, u(y)))
	Fn9058(m, a7)
	a = m.M
S:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto h
i:
	bl = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bm {
		goto T
	}
	bn = *I(p.Add(a, u(z)))
	Fn9058(m, bn)
	a = m.M
T:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
D:
	bi = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bj {
		goto U
	}
	bk = *I(p.Add(a, u(A)))
	Fn9058(m, bk)
	a = m.M
U:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto i
}
func Fn51270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, b, s, F, aE, aF, aG, G, aH, t, H, n, K, aI, L, f i
	var N, aJ, w, aK, x, aL, aM, aN, aO, aP, y, O, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, c, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, P, be, bf, bg, Q, bh, z, R, o, T, bi i
	var V, g, W, bj, X, bk, bl, bm, Y, Z, d, bn, bo, aa, bp, bq i
	var br, ab, bs, bt, bu, ac, bv, A, ad, q, ae, bw, af, h, ag, bx i
	var ah, by, bz, bA, B, ai, r, aj, bB, bC, bD, ak, bE, bF, al, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, am, bS, bT, an, bU i
	var bV, bW, ao, ap, bX, bY, bZ, b0, b1, aq, b2, b3, l, b4, b5, b6 i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm i
	var cn, co, cp, cq, cr, cs, ct, cu, ar, cv, cw, cx, cy, cz, as, cA i
	var cB, cC, cD, cE, cF, cG, cH, e, at, au, av, aw, cI, cJ, ax, cK i
	var cL, C, ay, az, cM, cN, cO, cP, cQ, cR, cS, cT, cU, D, E, cV i
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aA, aB, c6, c7, aC i
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn j
	_, _, _, _, _ = aS, aU, b6, ce, cm
	aD = m.G0
	b = aD - 128
	m.G0 = b
	s = l1 + 12
	F = Fn48507(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	G = m.T0[aG].(func(*base.Module, i) i)(m, F)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	t = l1 + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if H == 0 {
		goto g
	}
	n = H
	K = t
m:
	aI = Fn25398(m, n+16, G)
	a = m.M
	L = base.I32_extend8_s(aI)
	if L < 0 {
		goto n
	}
	f = n
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(L)>>29)&4)), 0, 4)))
	if N != 0 {
		n = N
		K = f
		goto m
	}
	if f == t {
		goto g
	}
	aJ = Fn25398(m, G, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aJ) {
		w = f
		goto p
	}
g:
	w = t
p:
	if w == l1+16 {
		x = 0
		goto q
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	x = aK
q:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 84, 4)))
	c8 = m.T0[aM].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = c8
	*I(p.Add(a, v(u(b))+112)) = 11027292
	*I(p.Add(a, v(u(b))+108)) = 0
	aO = Fn48002(m, x, b+112, b+108)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(b))+108))
	if aO != 0 {
		D = y
		E = 1
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if O != 0 {
		goto r
	}
	*I(p.Add(a, v(u(b))+108)) = 0
	aA = y
	aB = 1
s:
	c6 = Fn47998(m, aA)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto c
	}
	Fn9018(m, c6, 12)
	a = m.M
	aC = aB
t:
	m.G0 = b + 128
	return aC
c:
	return 0
n:
	f = K
	goto o
e:
	c4 = i(m.ExcTag)
	dn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+108, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	{
		m.ExcTag = u(c4)
		m.ExcVals[0] = v(dn)
		m.ExcPending = 1
	}
	goto c
f:
	cX = i(m.ExcTag)
	dm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11027980
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < cY {
		goto u
	}
	cZ = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, cZ)
	a = m.M
u:
	c0 = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < c0 {
		goto v
	}
	c1 = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, c1)
	a = m.M
v:
	c2 = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < c2 {
		goto w
	}
	c3 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, c3)
	a = m.M
w:
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(dm)
		m.ExcPending = 1
	}
	goto e
b:
	cV = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+36, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto f
	}
	{
		m.ExcTag = u(cV)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
	goto f
h:
	*I(p.Add(a, v(u(b))+108)) = 0
	if D != 0 {
		aA = D
		aB = E
		goto s
	}
	aC = E
	goto t
r:
	aQ = 0
	aR = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385295, 1))))
	if aR < aQ {
		goto x
	}
	aS = 0
	aT = *I(p.Add(a, k[26]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aT
	c9 = *J(p.Add(a, k[27]))
	*J(p.Add(a, v(u(b))+16)) = c9
y:
	Fn47992(m, b+40, O, 2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto i
	}
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 68, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto j
	}
	c = Fn48438(m, b+52, 3, 8, b+16, 9, b+40, 10, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto j
	}
	ba = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < ba {
		goto z
	}
	bb = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, bb)
	a = m.M
z:
	bc = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < bc {
		goto A
	}
	bd = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, bd)
	a = m.M
A:
	P = Fn48434(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto f
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	Q = m.T0[bg].(func(*base.Module, i) i)(m, P)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto f
	}
	z = l1 + 16
	R = *I(p.Add(a, v(u(s))+4))
	if R == 0 {
		goto k
	}
	o = R
	T = z
B:
	bi = Fn25398(m, o+16, Q)
	a = m.M
	V = base.I32_extend8_s(bi)
	if V < 0 {
		goto C
	}
	g = o
D:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(V)>>29)&4)), 0, 4)))
	if W != 0 {
		o = W
		T = g
		goto B
	}
	if g == z {
		goto k
	}
	bj = Fn25398(m, Q, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(bj) {
		X = g
		goto E
	}
k:
	X = z
E:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	*I(p.Add(a, v(u(b))+36)) = 0
	bl = Fn48002(m, bk, c, b+36)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(b))+36))
	if bl != 0 {
		C = Y
		ay = 1
		goto F
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, v(u(b))+32)) = Z
	d = Z
G:
	if d == 0 {
		goto H
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 48, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 52, 4)))
	dc = m.T0[bq].(func(*base.Module, i) j)(m, aa)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+24)) = dc
	*I(p.Add(a, v(u(b))+16)) = 11027292
	ab = Fn48549(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	ac = m.T0[bu].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	A = l1 + 16
	ad = *I(p.Add(a, v(u(s))+4))
	if ad == 0 {
		goto l
	}
	q = ad
	ae = A
I:
	bw = Fn25398(m, q+16, ac)
	a = m.M
	af = base.I32_extend8_s(bw)
	if af < 0 {
		goto J
	}
	h = q
K:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(af)>>29)&4)), 0, 4)))
	if ag != 0 {
		q = ag
		ae = h
		goto I
	}
	if h == A {
		goto l
	}
	bx = Fn25398(m, ac, h+16)
	a = m.M
	if -1 < base.I32_extend8_s(bx) {
		ah = h
		goto L
	}
l:
	ah = A
L:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 28, 4)))
	*I(p.Add(a, v(u(b))+12)) = 0
	bz = Fn48002(m, by, b+16, b+12)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	B = 1
	if bz != 0 {
		e = B
		goto d
	}
	ai = *I(p.Add(a, v(u(b))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	if r != 0 {
		goto M
	}
	*I(p.Add(a, v(u(b))+12)) = 0
	av = ai
	aw = 1
N:
	cI = Fn47998(m, av)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	Fn9018(m, cI, 12)
	a = m.M
	ax = aw
O:
	switch ax {
	case 0, 2:
		goto P
	default:
	}
H:
	cL = *I(p.Add(a, v(u(b))+36))
	C = cL
	ay = base.B2i32(d != 0)
F:
	az = 0
	*I(p.Add(a, v(u(b))+36)) = az
	if C == az {
		goto Q
	}
	cM = Fn47998(m, C)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	Fn9018(m, cM, 12)
	a = m.M
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11027980
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < cO {
		goto R
	}
	cP = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, cP)
	a = m.M
R:
	cQ = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < cQ {
		goto S
	}
	cR = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, cR)
	a = m.M
S:
	cS = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < cS {
		goto T
	}
	cT = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cT)
	a = m.M
T:
	cU = *I(p.Add(a, v(u(b))+108))
	D = cU
	E = ay
	goto h
x:
	aU = 0
	aV = *I(p.Add(a, k[27]))
	aW = *I(p.Add(a, k[28]))
	Fn16351(m, b+16, aV, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	goto y
i:
	a7 = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < a8 {
		goto U
	}
	a9 = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, a9)
	a = m.M
U:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto e
j:
	a4 = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < a5 {
		goto V
	}
	a6 = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, a6)
	a = m.M
V:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto i
C:
	g = T
	goto D
J:
	h = ae
	goto K
d:
	at = *I(p.Add(a, v(u(b))+12))
	au = 0
	*I(p.Add(a, v(u(b))+12)) = au
	if at == au {
		ax = e
		goto O
	}
	av = at
	aw = e
	goto N
a:
	cG = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto b
M:
	aj = *I(p.Add(a, k[29]))
	Fn47992(m, b+40, r, 4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, v(u(b))+40))
	bD = i(*S(p.Add(a, v(u(b))+51)))
	if bD < 0 {
		goto W
	}
	ak = b + 40
X:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))))
	if bF < 0 {
		goto Y
	}
	al = l0 + 136
Z:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 112, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 32, 4)))
	bI = m.T0[bH].(func(*base.Module, i, i, i) i)(m, aj, ak, al)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto aa
	}
	bN = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < bN {
		goto ab
	}
	bO = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, bO)
	a = m.M
ab:
	if bI == 0 {
		goto ac
	}
	bP = *I(p.Add(a, v(u(b))+36))
	bQ = Fn47997(m, bP, b+32)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto ad
	}
	am = 2
ae:
	e = am
	goto d
aa:
	bK = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < bL {
		goto af
	}
	bM = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, bM)
	a = m.M
af:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto a
W:
	ak = bC
	goto X
Y:
	al = bE
	goto Z
ac:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 48, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 52, 4)))
	de = m.T0[bV].(func(*base.Module, i) j)(m, an)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+120)) = de
	ao = *I(p.Add(a, v(u(b))+108))
	ap = 0
	*I(p.Add(a, v(u(b))+108)) = ap
	if ao == ap {
		goto ag
	}
	bX = Fn47998(m, ao)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn9018(m, bX, 12)
	a = m.M
ag:
	bZ = Fn48002(m, x, b+112, b+108)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		e = B
		goto d
	}
	b1 = *I(p.Add(a, v(u(b))+108))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 4)))
	if aq == 0 {
		e = B
		goto d
	}
	b2 = *I(p.Add(a, u(l0)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 360, 4)))
	l = m.T0[b3].(func(*base.Module, i) i)(m, l0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn47992(m, b+40, aq, 2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn12400(m, l, b+40)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto ah
	}
	cb = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < cb {
		goto ai
	}
	cc = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, cc)
	a = m.M
ai:
	Fn47992(m, b+40, r, 2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn12400(m, l+12, b+40)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto aj
	}
	cj = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < cj {
		goto ak
	}
	ck = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, ck)
	a = m.M
ak:
	Fn47992(m, b+40, d, 3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn12400(m, l+24, b+40)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto al
	}
	cr = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < cr {
		goto am
	}
	cs = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, cs)
	a = m.M
am:
	ct = *I(p.Add(a, u(d)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 48, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 24, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 52, 4)))
	di = m.T0[cw].(func(*base.Module, i) j)(m, ar)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4))) = u(di)
	cy = *I(p.Add(a, u(d)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 48, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 28, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 52, 4)))
	dj = m.T0[cB].(func(*base.Module, i) j)(m, as)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = u(dj)
	cD = *I(p.Add(a, v(u(b))+36))
	cE = Fn47997(m, cD, b+32)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	e = cE
	goto d
ad:
	am = 1
	goto ae
ah:
	b8 = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < b9 {
		goto an
	}
	ca = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, ca)
	a = m.M
an:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
aj:
	cg = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < ch {
		goto ao
	}
	ci = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, ci)
	a = m.M
ao:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
al:
	co = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < cp {
		goto ap
	}
	cq = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, cq)
	a = m.M
ap:
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto a
P:
	cK = *I(p.Add(a, v(u(b))+32))
	d = cK
	goto G
}
func Fn51992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ag, c, g, ah, ai, l, E, F, aj, t, q, G, K, L, ak, al i
	var am, an, N, w, O, A, P, ao, f, ap, aq, x, ar, Q, as, R i
	var T, at, au, av, aw, ax, ay, az, aA, C, aB, aC, aD, aE, aF, V i
	var aG, aH, aI, aJ, W, X, r, aK, s, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, y, D, bk, bl i
	var Y, bm, bn, e, bo, n, bp, Z, bq, br, aa, bs, bt, ab, bu, bv i
	var ac, bw, bx, ad, by, bz, bA, bB, bC, d, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var bZ i
	var z, o, b0, b1, b2, b3, b4, b5, b6, ae, af, b7, b8 j
	_, _, _, _, _, _, _ = ar, a5, a7, a9, bb, bd, bm
	ag = m.G0
	c = ag - 656
	m.G0 = c
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 8))) = -1
	base.MemoryFill(m, c+536, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 592, 8))) = o
	*J(p.Add(a, v(u(c))+584)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = o
	*J(p.Add(a, v(u(c))+488)) = o
	base.MemoryFill(m, c+72, i(0), i(413))
	g = c + 92
	ah = 2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))) = b(ah)
	l = 0
e:
	E = g + l
	if l == 192 {
		goto f
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[30]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E+7)), 0, 1))) = b(F)
	if F != 0 {
		l = l + 1
		goto e
	}
g:
	*H(p.Add(a, v(u(g))+2)) = h(l)
	t = 0
	q = l + 8
h:
	G = g + q
	if t == 192 {
		goto i
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(K)
	L = 1
	if K != 0 {
		t = t + L
		q = q + L
		goto h
	}
j:
	al = q + -5
	*H(p.Add(a, u(g))) = h(al)
	am = i(*H(p.Add(a, v(u(g))+2)))
	an = q - am + -8
	*H(p.Add(a, v(u(g))+4)) = h(an)
	*I(p.Add(a, v(u(c))+492)) = 208
	*I(p.Add(a, v(u(c))+488)) = 506044
	N = 0
	*I(p.Add(a, v(u(c))+88)) = N
	*J(p.Add(a, v(u(c))+72)) = 8589934593
	*I(p.Add(a, v(u(c))+40)) = 9975844
	*I(p.Add(a, v(u(c))+44)) = N
	w = 860
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 4)))
	if O != 0 {
		goto l
	}
	if w != 876 {
		w = w + 8
		goto k
	}
l:
	*I(p.Add(a, v(u(c))+64)) = 1
	*I(p.Add(a, v(u(c))+60)) = l2
	A = 0
	*B(p.Add(a, v(u(c))+68)) = b(A)
	*B(p.Add(a, v(u(c))+48)) = b(base.B2i32(O != A))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if P == A {
		goto m
	}
	*I(p.Add(a, v(u(c))+44)) = P
m:
	*I(p.Add(a, v(u(l1))+v(k[31]))) = c + 40
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	f = Fn11138(m, c+644, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	ar = base.B2i32(x < 0)
	if x < 0 {
		goto n
	}
	Q = f
o:
	*I(p.Add(a, v(u(c))+32)) = Q
	as = *I(p.Add(a, v(u(f))+4))
	if x < 0 {
		goto p
	}
	R = x
q:
	*I(p.Add(a, v(u(c))+36)) = R
	T = Fn26321(m, l1, c+32, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto r
	}
	ax = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < ax {
		goto s
	}
	ay = *I(p.Add(a, u(f)))
	Fn9058(m, ay)
	a = m.M
s:
	if T != 0 {
		goto t
	}
	az = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(c))) = az
	Fn52178(m, 1286, 0, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
u:
	aE = *I(p.Add(a, v(u(l1))+v(k[31])))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[31]))) = aF
	y = 1
b:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 72, 4)))
	if bk != 3 {
		goto v
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 600, 4)))
	Y = 0
	bm = Fn24115(m, l1, bl, Y, 1, D+76, Y)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+v(k[32])))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if bo != 3 {
		goto w
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 600, 4))) = n
	*I(p.Add(a, v(u(e))+588)) = n
	*B(p.Add(a, v(u(e))+76)) = b(n)
	*H(p.Add(a, v(u(e))+68)) = h(n)
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = ae
	*I(p.Add(a, v(u(e))+72)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = n
w:
	bp = 0
	*B(p.Add(a, v(u(l1))+v(k[33]))) = b(bp)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	Z = l0 + 24
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < bq {
		goto x
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	Fn9058(m, br)
	a = m.M
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = 0
	aa = l0 + 36
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < bs {
		goto y
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, bt)
	a = m.M
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4))) = 0
	base.MemoryFill(m, l0+56, i(0), i(48))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = -1
	ab = l0 + 112
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 123, 1))))
	if -1 < bu {
		goto z
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	Fn9058(m, bv)
	a = m.M
z:
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 4))) = 0
	ac = l0 + 136
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))))
	if -1 < bw {
		goto A
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	Fn9058(m, bx)
	a = m.M
A:
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 4))) = 0
	ad = l0 + 148
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 159, 1))))
	if -1 < by {
		goto B
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	Fn9058(m, bz)
	a = m.M
B:
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 0
	bA = 1
	*B(p.Add(a, v(u(l0))+12)) = b(bA)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 4))) = 0
	Fn51993(m, c+644, l0, l2, l3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bN = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < bN {
		goto C
	}
	bO = *I(p.Add(a, u(l0)))
	Fn9058(m, bO)
	a = m.M
C:
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 8)))
	*J(p.Add(a, u(l0))) = b8
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c+652)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = bP
v:
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 639, 1))))
	if -1 < bQ {
		goto D
	}
	bR = *I(p.Add(a, v(u(c))+628))
	Fn9058(m, bR)
	a = m.M
D:
	bS = i(*S(p.Add(a, v(u(c))+627)))
	if -1 < bS {
		goto E
	}
	bT = *I(p.Add(a, v(u(c))+616))
	Fn9058(m, bT)
	a = m.M
E:
	bU = i(*S(p.Add(a, v(u(c))+603)))
	if -1 < bU {
		goto F
	}
	bV = *I(p.Add(a, v(u(c))+592))
	Fn9058(m, bV)
	a = m.M
F:
	bW = i(*S(p.Add(a, v(u(c))+527)))
	if -1 < bW {
		goto G
	}
	bX = *I(p.Add(a, v(u(c))+516))
	Fn9058(m, bX)
	a = m.M
G:
	bY = i(*S(p.Add(a, v(u(c))+515)))
	if -1 < bY {
		goto H
	}
	bZ = *I(p.Add(a, v(u(c))+504))
	Fn9058(m, bZ)
	a = m.M
H:
	m.G0 = c + 656
	return y
a:
	bC = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 496
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 143, 1))))
	if -1 < bD {
		goto I
	}
	bE = *I(p.Add(a, v(u(d))+132))
	Fn9058(m, bE)
	a = m.M
I:
	bF = i(*S(p.Add(a, v(u(d))+131)))
	if -1 < bF {
		goto J
	}
	bG = *I(p.Add(a, v(u(d))+120))
	Fn9058(m, bG)
	a = m.M
J:
	bH = i(*S(p.Add(a, v(u(d))+107)))
	if -1 < bH {
		goto K
	}
	bI = *I(p.Add(a, v(u(d))+96))
	Fn9058(m, bI)
	a = m.M
K:
	bJ = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < bJ {
		goto L
	}
	bK = *I(p.Add(a, v(u(d))+20))
	Fn9058(m, bK)
	a = m.M
L:
	bL = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < bL {
		goto M
	}
	bM = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, bM)
	a = m.M
M:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
c:
	return 0
f:
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+7)), 0, 1))) = b(aj)
	goto g
i:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ak)
	goto j
n:
	Q = aq
	goto o
p:
	R = as
	goto q
r:
	au = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < av {
		goto N
	}
	aw = *I(p.Add(a, u(f)))
	Fn9058(m, aw)
	a = m.M
N:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
O:
	V = l1 + 776
	b1 = j(*U(p.Add(a, v(u(l1))+1500)))
	aG = Fn15017(m, V, c+72, b1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(l1))+v(k[31])))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[31]))) = aJ
	W = 1
	if aG != 0 {
		y = W
		goto b
	}
	if l5 != 0 {
		goto P
	}
	X = 9359917
Q:
	r = Fn11138(m, c+644, X)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = Fn46546(m, r)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto R
	}
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aP {
		goto S
	}
	aQ = *I(p.Add(a, u(r)))
	Fn9058(m, aQ)
	a = m.M
S:
	aR = *I(p.Add(a, u(l2)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aT = *I(p.Add(a, v(u(C))+304))
	aU = m.T0[aT].(func(*base.Module, i, i, i, i) i)(m, aR, aS, s, c+496)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	aW = *I(p.Add(a, v(u(c))+88))
	Fn15025(m, V, 2, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 64, 4)))
	m.T0[a3].(func(*base.Module, i))(m, s)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	if aU != 0 {
		y = W
		goto b
	}
	b4 = *J(p.Add(a, v(u(c))+496))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b4
	a5 = Fn12400(m, l0+24, c+504)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn12400(m, l0+36, c+516)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.MemoryCopy(m, l0+48, c+528, i(64))
	a9 = Fn12400(m, l0+112, c+592)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b5 = *J(p.Add(a, v(u(c))+608))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = b5
	bb = Fn12400(m, l0+136, c+616)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn12400(m, l0+148, c+628)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	*B(p.Add(a, v(u(l0))+12)) = b(bf)
	Fn51993(m, c+644, l0, l2, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < bh {
		goto T
	}
	bi = *I(p.Add(a, u(l0)))
	Fn9058(m, bi)
	a = m.M
T:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 8)))
	*J(p.Add(a, u(l0))) = b6
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c+652)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = bj
	y = 0
	goto b
t:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if C == 0 {
		goto U
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 304, 4)))
	if aB != 0 {
		goto O
	}
U:
	aC = *I(p.Add(a, u(l4)))
	*I(p.Add(a, v(u(c))+16)) = aC
	Fn52178(m, 11269, 0, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto u
P:
	X = l5
	goto Q
R:
	aM = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aN {
		goto V
	}
	aO = *I(p.Add(a, u(r)))
	Fn9058(m, aO)
	a = m.M
V:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
d:
	aY = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 64, 4)))
	m.T0[a0].(func(*base.Module, i))(m, s)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
	goto c
}
func Fn53431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, bg, c, bh, bi, aq, o, e, q, ar, bj, L, bk, as, at, z i
	var A, bl, Z, bm, au, h, bn, N, bo, bp, bq, br, bs, bt, bu, bv i
	var O, aa, bw, bx, r, f, s, av, by, P, bz, aw, ax, C, D, bA i
	var ab, bB, ay, l, bC, E, ac, az, aA, bD, Q, aB, aC, aD, bE, bF i
	var ad, R, aE, ae, aF, aG, aH, bG, aI, af, bH, bI, bJ, aJ, aK, bK i
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, F, aL, aM, bU, aN, aO, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, T, b9, ca i
	var cb, cc, cd, ce, cf, cg, t, ch, ci, cj, aP, V, ck, cl, w, g i
	var x, aQ, cm, W, cn, aR, aS, G, H, co, ag, cp, aT, n, cq, d i
	var cr, aU, cs, ct, cu, cv, cw, cx, cy, ah, cz, aV, aW, aX, cA, X i
	var aY, aZ, a0, cB, cC, ai, Y, a1, aj, a2, a3, a4, cD, a5, ak, cE i
	var cF, cG, a6, a7, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS i
	var a8, K, a9, cT, ba, bb, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 i
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, y, dg, dh, di i
	var bc, dj, al, bd, dk, dl, dm, dn, do, dp, dq, dr, am i
	var ds, dt, du, an, be, dv, dw, dx, dy, ao, bf, dz j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bu, bL, bU, bV, b2, b7, ce, cw, cI, cT, cU, c1, c6, dd, dq
	ap = 0
	bg = m.G0
	c = bg - 8384
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ap
	Fn53366(m, l0, 4117)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if l1 != 0 {
		goto y
	}
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	N = bi
f:
	if N == 0 {
		goto z
	}
	bo = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 1))) = b(bo)
z:
	bp = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(bp))
	bq = base.AtomicLoad32_8u(m, l0, i(116))
	if bq != 1 {
		goto A
	}
	br = 0
	base.AtomicStore32_8(m, l0, i(116), br)
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 0
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = bv + 1
A:
	O = l0 + 4
	aa = 0
B:
	Fn53366(m, l0, 4132)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if l1 != 0 {
		goto C
	}
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	E = bx
g:
	ac = 0
	if E == ac {
		T = ac
		goto h
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 124, 4)))
	if az == 0 {
		T = ac
		goto h
	}
	if u(aa) < 5001 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 11200428
	aA = Fn15420(m, c+28)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 8589946704
	Q = 12112
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if aC == aB {
		goto i
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 52, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	if bE == 0 {
		goto i
	}
	bF = Fn11504(m, aD, Q)
	a = m.M
	af = bF
j:
	bH = *I(p.Add(a, v(u(E))+16))
	*I(p.Add(a, v(u(c))+20)) = az
	*I(p.Add(a, v(u(c))+16)) = bH
	bI = Fn9423(m, c+192, 8192, af, c+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = 0
	if u(bI+-1) <= 8190 {
		goto E
	}
	aJ = 0
	F = aJ
	aL = 0
	aM = aJ
F:
	bU = base.B2i32(base.I32_extend8_s(F) < 0)
	if base.I32_extend8_s(F) < 0 {
		goto G
	}
	aN = c + 176
H:
	if base.I32_extend8_s(F) < 0 {
		goto I
	}
	aO = F & 255
J:
	bV = Fn9639(m, aA, aN, aO)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto K
	}
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < b4 {
		goto L
	}
	b5 = *I(p.Add(a, v(u(c))+176))
	b6 = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
L:
	*I(p.Add(a, v(u(c))+24)) = 11150336
	b7 = Fn59015(m, c+24)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
D:
	T = aa + 1
h:
	b9 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(b9))
	ca = base.AtomicLoad32_8u(m, l0, i(116))
	if ca != 1 {
		goto M
	}
	cb = 0
	base.AtomicStore32_8(m, l0, i(116), cb)
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 0
	cf = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = cf + 1
M:
	if T == 0 {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 20000000
	cg = m.G0
	t = cg - 16
	m.G0 = t
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8)))
	if an < 1 {
		goto k
	}
	be = base.I64_div_u_s(an, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = be
	dv = be*3294967296 + an
	*U(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = u(dv)
	ch = m.G1
O:
	ci = Fn9094(m, t, t)
	a = m.M
	if ci != -1 {
		goto k
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ch+28)), 0, 4)))
	if cj == 27 {
		goto O
	}
k:
	m.G0 = t + 16
	aa = T
	goto B
a:
	return 0
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = l1
	aq = l0 + 4
	o = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if e == o {
		h = o
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4)))
	ar = base.I32_popcnt(e)
	if 1 < u(ar) {
		goto P
	}
	L = (e + -1) & q
l:
	bk = *I(p.Add(a, u(aq)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bk+L<<2)), 0, 4)))
	if as == 0 {
		h = o
		goto b
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if at == 0 {
		h = o
		goto b
	}
	z = at
Q:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if q == A {
		goto R
	}
	if 1 < u(ar) {
		goto S
	}
	Z = A & (e + -1)
m:
	if Z != L {
		h = o
		goto b
	}
T:
	au = *I(p.Add(a, u(z)))
	if au != 0 {
		z = au
		goto Q
	}
	h = o
b:
	if h == 0 {
		N = ap
		goto f
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	N = bn
	goto f
P:
	if u(q) < u(e) {
		L = q
		goto l
	}
	bj = base.I32_rem_u_s(q, e)
	L = bj
	goto l
R:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if bm != q {
		goto T
	}
	h = z
	goto b
S:
	if u(A) < u(e) {
		Z = A
		goto m
	}
	bl = base.I32_rem_u_s(A, e)
	Z = bl
	goto m
N:
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aP
	V = aP
U:
	Fn53366(m, l0, 4151)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if l1 != 0 {
		goto V
	}
	cl = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	d = cl
n:
	if d != 0 {
		goto W
	}
	cr = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(cr))
	aU = 44
	cs = base.AtomicLoad32_8u(m, l0, i(116))
	if cs != 1 {
		am = aU
		goto o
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
	*I(p.Add(a, k[34])) = cx + 1
	am = aU
o:
	m.G0 = c + 8384
	return am
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = l1
	r = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if f == r {
		l = r
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4)))
	av = base.I32_popcnt(f)
	if 1 < u(av) {
		goto X
	}
	P = (f + -1) & s
p:
	bz = *I(p.Add(a, u(O)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bz+P<<2)), 0, 4)))
	if aw == 0 {
		l = r
		goto c
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if ax == 0 {
		l = r
		goto c
	}
	C = ax
Y:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if s == D {
		goto Z
	}
	if 1 < u(av) {
		goto aa
	}
	ab = D & (f + -1)
q:
	if ab != P {
		l = r
		goto c
	}
ab:
	ay = *I(p.Add(a, u(C)))
	if ay != 0 {
		C = ay
		goto Y
	}
	l = r
c:
	if l == 0 {
		E = 0
		goto g
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	E = bC
	goto g
X:
	if u(s) < u(f) {
		P = s
		goto p
	}
	by = base.I32_rem_u_s(s, f)
	P = by
	goto p
Z:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if bB != s {
		goto ab
	}
	l = C
	goto c
aa:
	if u(D) < u(f) {
		ab = D
		goto q
	}
	bA = base.I32_rem_u_s(D, f)
	ab = bA
	goto q
i:
	ad = aB
	R = -40
ac:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(k[9]))), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(k[10]))), 0, 4)))
	if Q < ae {
		goto ad
	}
	if Q < aE+ae {
		goto ae
	}
ad:
	aF = R + 4
	if aF != 0 {
		ad = aE + ad
		R = aF
		goto ac
	}
	af = 0
	goto j
ae:
	aG = 0
	aH = ad + Q - ae
	if aH < aG {
		aI = aG
		goto af
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aH*24+i(k[35]))), 0, 4)))
	aI = bG
af:
	af = aI
	goto j
r:
	b1 = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b2 = Fn15421(m, aA)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto a
E:
	aK = c + 192
	bK = Fn9478(m, aK)
	a = m.M
	bL = Fn7953(m, c+176, aK, bK)
	a = m.M
	bM = m.ExcPending
	if bM == 0 {
		bR = *I(p.Add(a, v(u(c))+180))
		bS = *I(p.Add(a, v(u(c))+176))
		bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
		F = bT
		aL = bR
		aM = bS
		goto F
	}
	bN = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < bO {
		goto ag
	}
	bP = *I(p.Add(a, v(u(c))+176))
	bQ = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto r
K:
	bX = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < bY {
		goto ah
	}
	bZ = *I(p.Add(a, v(u(c))+176))
	b0 = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto r
G:
	aN = aM
	goto H
I:
	aO = aL
	goto J
ai:
	bc = *I(p.Add(a, v(u(ah))+4))
	dj = Fn9478(m, bc)
	a = m.M
	al = dj + 1
	bd = Fn9055(m, al)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if al == 0 {
		goto aj
	}
	base.MemoryCopy(m, bd, bc, al)
aj:
	*I(p.Add(a, u(l3))) = bd
	dl = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(dl))
	dm = base.AtomicLoad32_8u(m, l0, i(116))
	if dm != 1 {
		goto ak
	}
	dn = 0
	base.AtomicStore32_8(m, l0, i(116), dn)
	do = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, do)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = 0
	dr = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = dr + 1
ak:
	*I(p.Add(a, u(l2))) = d
	am = 10
	goto o
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = l1
	w = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if g == w {
		n = w
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4)))
	aQ = base.I32_popcnt(g)
	if 1 < u(aQ) {
		goto al
	}
	W = (g + -1) & x
s:
	cn = *I(p.Add(a, u(O)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(cn+W<<2)), 0, 4)))
	if aR == 0 {
		n = w
		goto d
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if aS == 0 {
		n = w
		goto d
	}
	G = aS
am:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if x == H {
		goto an
	}
	if 1 < u(aQ) {
		goto ao
	}
	ag = H & (g + -1)
t:
	if ag != W {
		n = w
		goto d
	}
ap:
	aT = *I(p.Add(a, u(G)))
	if aT != 0 {
		G = aT
		goto am
	}
	n = w
d:
	if n == 0 {
		d = 0
		goto n
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	d = cq
	goto n
al:
	if u(x) < u(g) {
		W = x
		goto s
	}
	cm = base.I32_rem_u_s(x, g)
	W = cm
	goto s
an:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if cp != x {
		goto ap
	}
	n = G
	goto d
ao:
	if u(H) < u(g) {
		ag = H
		goto t
	}
	co = base.I32_rem_u_s(H, g)
	ag = co
	goto t
W:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	ah = *I(p.Add(a, v(u(d))+76))
	if cy-ah != 96 {
		goto aq
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4)))
	if cz != 0 {
		goto ar
	}
	aV = *I(p.Add(a, v(u(d))+120))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	if aV|aW == 0 {
		goto u
	}
	if u(V) <= 1000 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 11200428
	aX = Fn15420(m, c+28)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto at
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 8589946705
	X = 12113
	aY = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if aZ == aY {
		goto v
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 52, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	if cB == 0 {
		goto v
	}
	cC = Fn11504(m, a0, X)
	a = m.M
	ak = cC
w:
	cE = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(c))+8)) = aW
	*I(p.Add(a, v(u(c))+4)) = aV
	*I(p.Add(a, u(c))) = cE
	cF = Fn9423(m, c+192, 8192, ak, c)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = 0
	if u(cF+-1) <= 8190 {
		goto au
	}
	a6 = 0
	a8 = a6
	K = a6
	a9 = 0
av:
	cT = base.B2i32(base.I32_extend8_s(K) < 0)
	if base.I32_extend8_s(K) < 0 {
		goto aw
	}
	ba = c + 176
ax:
	if base.I32_extend8_s(K) < 0 {
		goto ay
	}
	bb = K & 255
az:
	cU = Fn9639(m, aX, ba, bb)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto aA
	}
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < c3 {
		goto aB
	}
	c4 = *I(p.Add(a, v(u(c))+176))
	c5 = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
aB:
	*I(p.Add(a, v(u(c))+24)) = 11150336
	c6 = Fn59015(m, c+24)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if V == -1 {
		goto u
	}
as:
	c8 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(c8))
	c9 = base.AtomicLoad32_8u(m, l0, i(116))
	if c9 != 1 {
		goto aC
	}
	da = 0
	base.AtomicStore32_8(m, l0, i(116), da)
	db = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, db)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = 0
	de = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = de + 1
aC:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 20000000
	df = m.G0
	y = df - 16
	m.G0 = y
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8)))
	if ao < 1 {
		goto x
	}
	bf = base.I64_div_u_s(ao, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = bf
	dz = bf*3294967296 + ao
	*U(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = u(dz)
	dg = m.G1
aD:
	dh = Fn9094(m, y, y)
	a = m.M
	if dh != -1 {
		goto x
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dg+28)), 0, 4)))
	if di == 27 {
		goto aD
	}
x:
	m.G0 = y + 16
	V = V + 1
	goto U
u:
	goto ai
e:
	c0 = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c1 = Fn15421(m, aX)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto a
aE:
	cQ = *I(p.Add(a, v(u(c))+180))
	cR = *I(p.Add(a, v(u(c))+176))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	a8 = cR
	K = cS
	a9 = cQ
	goto av
ar:
	Fn58989(m, 1085052, 512239, 4092)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn58989(m, 1076720, 512239, 4161)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	goto a
v:
	ai = aY
	Y = -40
aF:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Y+i(k[9]))), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(Y+i(k[10]))), 0, 4)))
	if X < aj {
		goto aG
	}
	if X < a1+aj {
		goto aH
	}
aG:
	a2 = Y + 4
	if a2 != 0 {
		ai = a1 + ai
		Y = a2
		goto aF
	}
	ak = 0
	goto w
aH:
	a3 = 0
	a4 = ai + X - aj
	if a4 < a3 {
		a5 = a3
		goto aI
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(a4*24+i(k[35]))), 0, 4)))
	a5 = cD
aI:
	ak = a5
	goto w
au:
	a7 = c + 192
	cH = Fn9478(m, a7)
	a = m.M
	cI = Fn7953(m, c+176, a7, cH)
	a = m.M
	cJ = m.ExcPending
	if cJ == 0 {
		goto aE
	}
	cK = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < cL {
		goto aJ
	}
	cM = *I(p.Add(a, v(u(c))+176))
	cN = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, cM, cN&2147483647)
	a = m.M
aJ:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	goto e
aA:
	cW = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < cX {
		goto aK
	}
	cY = *I(p.Add(a, v(u(c))+176))
	cZ = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, cY, cZ&2147483647)
	a = m.M
aK:
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	goto e
aw:
	ba = a8
	goto ax
ay:
	bb = a9
	goto az
}
func Fn54210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aa, aD, c, aE, ab, aF, ac, aG, aH, aI, f, k, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, ad, aR, ae, aS, aT, aU, l, aV, aW, aX, aY, aZ i
	var a0, a1, a2, t, af, a3, ag, a4, a5, a6, n, a7, a8, a9, ba, bb i
	var bc, bd, be, ah, bf, ai, bg, bh, w, o, bi, bj, bk, bl, bm, bn i
	var bo, bp, aj, z, bq, A, x, e, br, bs, ak, al, am, C, an, ao i
	var D, bt, bu, E, F, y, ap, q, bv, d, bw, r, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, s, bL, bM, bN, bO, bP i
	var bQ, bR, bS, bT, G, bU, aq, h, bV, K, ar, as, at, L, bW, N i
	var bX, O, P, bY, au, Q, bZ, av, g, aw, b0, b1, b2, b3, b4, b5 i
	var ax, b6, ay, b7, b8, R, az, T, V, b9, ca, aA, cb, cc, W, aB i
	var cd, aC, ce, X, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, Y, cp i
	var cq, cr, Z i
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB j
	aa = 0
	aD = m.G0
	c = aD - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 5842
	*I(p.Add(a, v(u(c))+36)) = 517148
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 100, 4)))
	cs = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, u(c))) = cs
	ab = Fn59087(m, l1, aE, aa, -1, c, c+44)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = Fn48384(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-60)), 0, 4)))
	f = ac + aI
	k = Fn11138(m, c+24, 882339)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 28, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i) i)(m, f, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto k
	}
	ad = aM + 2
	if ad == 0 {
		ae = aa
		goto l
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ad<<2)), 8, 4)))
	ae = aR & 268435455
l:
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aS {
		goto m
	}
	aT = *I(p.Add(a, u(k)))
	Fn9058(m, aT)
	a = m.M
m:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+ae)), 0, 1))))
	if aU&1 == 0 {
		goto c
	}
	l = Fn11138(m, c+24, 862112)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, u(f)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 28, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, f, l)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto n
	}
	t = ab + 8
	af = aY + 2
	if af != 0 {
		goto o
	}
	ag = 0
p:
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a4 {
		goto q
	}
	a5 = *I(p.Add(a, u(l)))
	Fn9058(m, a5)
	a = m.M
q:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+ag)), 0, 1))))
	if a6 == 2 {
		goto c
	}
	n = Fn11138(m, c+24, 848135)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, u(f)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 28, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i) i)(m, f, n)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto r
	}
	ah = ba + 2
	if ah != 0 {
		goto s
	}
	ai = 0
t:
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bg {
		goto u
	}
	bh = *I(p.Add(a, u(n)))
	Fn9058(m, bh)
	a = m.M
u:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1+ai)), 0, 4)))
	o = Fn11138(m, c+24, 1009460)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, u(f)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 28, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i) i)(m, f, o)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto v
	}
	aj = 0
	z = bl + 2
	if z == aj {
		A = aj
		goto w
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(t+z<<2)), 0, 4)))
	A = bq & 268435455
w:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+z<<2+4)), 0, 4)))
	if x < 0 {
		e = -1
		goto d
	}
	if x&536870912 == 0 {
		goto x
	}
	e = -2
d:
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < br {
		goto y
	}
	bs = *I(p.Add(a, u(o)))
	Fn9058(m, bs)
	a = m.M
y:
	ak = 1
	al = e + ak
	if u(al) <= u(ak) {
		goto c
	}
	am = *I(p.Add(a, v(u(c))+44))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	ao = e&-8 + 8
	cx = j(*U(p.Add(a, v(u(C))+28)))
	if v(base.I64_extend_i32_u(an)+base.I64_extend_i32_u(ao)) <= v(cx) {
		E = C
		F = an
		goto f
	}
	D = Fn59052(m, am, al)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if D != 0 {
		goto z
	}
	y = 0
A:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y+e)), 0, 1))) = b(ap)
	if e == ap {
		goto g
	}
	if e == 0 {
		goto g
	}
	base.MemoryCopy(m, y, l1+A, e)
g:
	q = Fn11138(m, c+24, y)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = Fn46546(m, q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if d == 0 {
		goto B
	}
	r = Fn11138(m, c+12, 456402)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 40, 4)))
	bA = m.T0[bz].(func(*base.Module, i, i) i)(m, d, r)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto C
	}
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bF {
		goto D
	}
	bG = *I(p.Add(a, u(r)))
	Fn9058(m, bG)
	a = m.M
D:
	if bA != 0 {
		goto E
	}
	bH = *I(p.Add(a, u(d)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 64, 4)))
	m.T0[bI].(func(*base.Module, i))(m, d)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
B:
	Fn57561(m, l7)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
F:
	Y = 0
G:
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < cp {
		Z = Y
		goto h
	}
	cq = *I(p.Add(a, u(q)))
	Fn9058(m, cq)
	a = m.M
	Z = Y
h:
	m.G0 = c + 48
	return Z
a:
	return 0
k:
	aO = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aP {
		goto H
	}
	aQ = *I(p.Add(a, u(k)))
	Fn9058(m, aQ)
	a = m.M
H:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
c:
	Fn57561(m, l7)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Z = 0
	goto h
n:
	a0 = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a1 {
		goto I
	}
	a2 = *I(p.Add(a, u(l)))
	Fn9058(m, a2)
	a = m.M
I:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
o:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(t+af<<2)), 0, 4)))
	ag = a3 & 268435455
	goto p
r:
	bc = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bd {
		goto J
	}
	be = *I(p.Add(a, u(n)))
	Fn9058(m, be)
	a = m.M
J:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
s:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(t+ah<<2)), 0, 4)))
	ai = bf & 268435455
	goto t
v:
	bn = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bo {
		goto K
	}
	bp = *I(p.Add(a, u(o)))
	Fn9058(m, bp)
	a = m.M
K:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
x:
	if x&268435456 != 0 {
		e = -5
		goto d
	}
	e = x&268435455 - A
	goto d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4))) = F + ao
	y = E + F
	goto A
z:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	E = D
	F = bu
	goto f
b:
	cm = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < cn {
		goto L
	}
	co = *I(p.Add(a, u(q)))
	Fn9058(m, co)
	a = m.M
L:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto a
E:
	s = Fn11138(m, c+12, 456402)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = Fn46407(m, d, s, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto M
	}
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bR {
		goto N
	}
	bS = *I(p.Add(a, u(s)))
	Fn9058(m, bS)
	a = m.M
N:
	if bM != 0 {
		goto O
	}
	bT = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(bT+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = 0
	Fn57561(m, l7)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aq = 1
	h = Fn54112(m, cA, G, c+12, aq, aq)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	K = 0
	if h == K {
		X = K
		goto i
	}
	ar = 24
	as = 65280
	at = 8
	L = 0
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	N = i(u(bW)>>20) & 1023
	if N == L {
		Q = L
		goto j
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	O = 0
	P = bX + 12
P:
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	if w<<(uint(ar)%32)|w&as<<(uint(at)%32)|(i(u(w)>>(uint(at)%32))&as|i(u(w)>>(uint(ar)%32)))+-1 == bY&1023 {
		Q = O
		goto j
	}
	au = O + 1
	if N != au {
		O = au
		P = P + 40
		goto P
	}
	g = 0
Q:
	if g == 0 {
		goto R
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if aw != 0 {
		goto S
	}
R:
	Fn54131(m, h, G, c+12, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	X = K
i:
	cf = *I(p.Add(a, u(d)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 64, 4)))
	m.T0[cg].(func(*base.Module, i))(m, d)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Y = X
	goto G
C:
	bC = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bD {
		goto T
	}
	bE = *I(p.Add(a, u(r)))
	Fn9058(m, bE)
	a = m.M
T:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto b
M:
	bO = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bP {
		goto U
	}
	bQ = *I(p.Add(a, u(s)))
	Fn9058(m, bQ)
	a = m.M
U:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto b
O:
	ci = *I(p.Add(a, u(d)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 64, 4)))
	m.T0[cj].(func(*base.Module, i))(m, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn57561(m, l7)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto F
S:
	b1 = *I(p.Add(a, v(u(c))+44))
	b2 = Fn54182(m, b1, aw<<2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b2
	b4 = *I(p.Add(a, v(u(c))+44))
	b5 = *I(p.Add(a, v(u(g))+28))
	ax = Fn54182(m, b4, b5<<2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ax
	ay = *I(p.Add(a, v(u(g))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = ay
	if ay == 0 {
		goto V
	}
	b7 = *I(p.Add(a, v(u(g))+24))
	b8 = *I(p.Add(a, u(l3)))
	R = ax
	az = 0
	T = b8
	V = b7
W:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	ca = i(*H(p.Add(a, v(u(g))+12)))
	aA = 1023
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = b9<<16 | ca&aA + 65536
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	cc = i(*H(p.Add(a, base.MemoryEA(m, v(u(cb)), 12, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = cc & aA
	W = 4
	aB = az + 1
	cd = *I(p.Add(a, u(l5)))
	if u(aB) < u(cd) {
		R = R + W
		az = aB
		T = T + W
		V = V + W
		goto W
	}
V:
	aC = 1
	Fn54131(m, h, G, c+12, aC)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	X = aC
	goto i
j:
	if Q == N {
		av = L
		goto X
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	av = bZ + Q*40
X:
	g = av
	goto Q
	goto a
}
func Fn54345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var aK u
	a := m.M
	var aa, aL, b, ab, aM, aN, aO, d, c, ac, aP, ad, ae, L, N, aQ i
	var aR, aS, aT, e, af, ag, ah, ai, aj, aU, aV, O, f, aW, ak, al i
	var aX, am, an, aY, g, aZ, P, Q, a0, a1, ao, ap, a2, l, n, o i
	var q, r, aq, a3, a4, a5, s, ar, as, at, au, av, a6, a7, R, S i
	var a8, a9, aw, ba, t, w, x, y, z, ax, ay, bb, bc, az, bd, aA i
	var A, T, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, aB, bq i
	var aC, C, br, aD, aE, aF, aG, bs, bt, bu, bv, bw, V, bx, by, W i
	var X, bz, bA, aH, bB, D, E, F, G, K, bC, Y, aI, bD, bE, bF i
	var bG, bH, bI, bJ i
	var Z, bK, bL, bM, bN, aJ, bO, bP j
	_, _, _, _ = bd, bq, br, bv
	aa = 0
	Z = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = Z
	ab = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ab)), 0, 8))) = Z
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 33, 1))))
	if aN&ab == aa {
		d = aa
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	d = base.B2i32(aO != 0)
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	switch l4 + -33 {
	case 0:
		goto f
	case 1:
		goto b
	case 2, 3:
		goto g
	case 4:
		goto h
	default:
	}
	if 2 <= u(l4+-1) {
		goto i
	}
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 4)))
	if d == 0 {
		goto j
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 856, 4))) = ac
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 211
	*I(p.Add(a, v(u(b))+72)) = 507200
	bK = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+8)) = bK
	ad = 2
	if l4 == ad {
		goto k
	}
	ae = 1
l:
	L = 0
	N = Fn53750(m, l2, l3, ae, L, L, b+8, l6, L)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = N
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 184, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 42, 1))))
	if base.I32_extend8_s(aR^aT) <= -1 {
		goto m
	}
	if d == 0 {
		goto b
	}
	ax = 444
	ay = N
n:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bb+ax)), 0, 4))) = ay
b:
	m.G0 = b + 80
	return
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	br = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l1, i(132), 4))), base.Ui32(aC)))
	aD = 24
	aE = 65280
	aF = 8
	aG = C<<(uint(aD)%32) | C&aE<<(uint(aF)%32) | (i(u(C)>>(uint(aF)%32))&aE | i(u(C)>>(uint(aD)%32)))
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(1))))
	if bs|268435456 != -1 {
		goto o
	}
	bt = *I(p.Add(a, v(u(l1))+140))
	Fn57688(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 0
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = bw + 1
o:
	if l4 == 35 {
		goto p
	}
	V = 2
q:
	if aG == -1 {
		goto r
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = bx
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = aG
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+64)) = by
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 308
	*I(p.Add(a, v(u(b))+72)) = 507200
	bO = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+48)) = bO
	W = 0
	X = Fn53750(m, b+64, l3, V, W, W, b+48, l6, W)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 4))) = X
	*I(p.Add(a, u(l0))) = X
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 184, 4)))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 42, 1))))
	if base.I32_extend8_s(bA^bB) <= -1 {
		goto s
	}
	D = *I(p.Add(a, v(u(aH))+12))
	E = 24
	F = 65280
	G = 8
	K = *I(p.Add(a, v(u(c))+4))
	if D<<(uint(E)%32)|D&F<<(uint(G)%32)|(i(u(D)>>(uint(G)%32))&F|i(u(D)>>(uint(E)%32))) != K<<(uint(E)%32)|K&F<<(uint(G)%32)|(i(u(K)>>(uint(G)%32))&F|i(u(K)>>(uint(E)%32))) {
		goto t
	}
r:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = bC
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 319
	*I(p.Add(a, v(u(b))+72)) = 507200
	bP = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+40)) = bP
	Y = 0
	aI = Fn53750(m, l2, l3, V, Y, Y, b+40, l6, Y)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aI
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 184, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 42, 1))))
	if -1 < base.I32_extend8_s(bE^bG) {
		goto b
	}
	Fn58989(m, 1435101, 507200, 323)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bo = 300
	*H(p.Add(a, v(u(l1))+162)) = h(bo)
	*I(p.Add(a, v(u(l1))+152)) = 507200
	bp = m.G1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(bp+376)), 0, 4)))
	bq = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l1, i(132), 4))), base.Ui32(aB)))
	aC = aB
	goto c
v:
	Fn58989(m, 1435529, 507200, 287)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn58989(m, 1435101, 507200, 285)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn58989(m, 1435101, 507200, 265)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn58989(m, 1435663, 507200, 263)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn58989(m, 1435154, 507200, 261)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1435101, 507200, 215)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 0, 507200, 331)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = 112
	az = l1 + bc
	bd = base.AtomicFence(m)
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if aA < 1 {
		goto A
	}
	A = aA
B:
	aK++
	if aK&16383 == 0 {
		base.SpinRelax()
	}
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, az, i(0), 4))), base.Ui32(A), base.Ui32(A+-1)))
	if T == A {
		goto u
	}
	if 0 < T {
		A = T
		goto B
	}
A:
	aJ = base.I64_extend_i32_u(i(507200)) | 1288490188800
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = aJ
	Fn58609(m, az, 0, b+56)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = m.G1
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+376)), 0, 4)))
	aC = bg
	goto c
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	af = 24
	ag = 65280
	ah = 8
	ai = e<<(uint(af)%32) | e&ag<<(uint(ah)%32) | (i(u(e)>>(uint(ah)%32))&ag | i(u(e)>>(uint(af)%32)))
	if ai == -1 {
		goto C
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 4)))
	if d == 0 {
		goto D
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 856, 4))) = aj
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = ai
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+64)) = aV
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 240
	*I(p.Add(a, v(u(b))+72)) = 507200
	bL = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+32)) = bL
	O = 0
	f = Fn53750(m, b+64, l3, 2, O, O, b+32, l6, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = f
	if d == 0 {
		g = f
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 444, 4))) = f
	am = ak
	an = f
E:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 860, 4))) = aY
	g = an
d:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 255
	*I(p.Add(a, v(u(b))+72)) = 507200
	bM = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+24)) = bM
	P = 0
	Q = Fn53750(m, l2, l3, 2, P, P, b+24, l6, P)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = Q
	if g != 0 {
		goto F
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	aq = a1
G:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 184, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 42, 1))))
	if base.I32_extend8_s(a4^aq) <= -1 {
		goto x
	}
	if d == 0 {
		goto H
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 448, 4))) = Q
H:
	s = *I(p.Add(a, v(u(c))+12))
	ar = 24
	as = 65280
	at = 8
	au = s<<(uint(ar)%32) | s&as<<(uint(at)%32) | (i(u(s)>>(uint(at)%32))&as | i(u(s)>>(uint(ar)%32)))
	if au == -1 {
		goto b
	}
	av = *I(p.Add(a, v(u(l6))+16))
	if d == 0 {
		goto I
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 864, 4))) = av
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = av
	*I(p.Add(a, v(u(b))+68)) = au
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+64)) = a7
	*I(p.Add(a, v(u(b))+76)) = 282
	*I(p.Add(a, v(u(b))+72)) = 507200
	bN = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+16)) = bN
	R = 0
	S = Fn53750(m, b+64, l3, 2, R, R, b+16, l6, R)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = S
	a9 = i(*B(p.Add(a, v(u(c))+42)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 184, 4)))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 42, 1))))
	if base.I32_extend8_s(a9^ba) <= -1 {
		goto w
	}
	t = *I(p.Add(a, v(u(aw))+8))
	w = 24
	x = 65280
	y = 8
	z = *I(p.Add(a, v(u(c))+4))
	if t<<(uint(w)%32)|t&x<<(uint(y)%32)|(i(u(t)>>(uint(y)%32))&x|i(u(t)>>(uint(w)%32))) != z<<(uint(w)%32)|z&x<<(uint(y)%32)|(i(u(z)>>(uint(y)%32))&x|i(u(z)>>(uint(w)%32))) {
		goto v
	}
	if d == 0 {
		goto b
	}
	ax = 452
	ay = S
	goto n
k:
	ae = ad
	goto l
a:
	return
C:
	al = 0
	if d == al {
		g = al
		goto d
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	am = aX
	an = 0
	goto E
F:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 42, 1))))
	if base.I32_extend8_s(ao^a2) <= -1 {
		goto z
	}
	l = *I(p.Add(a, v(u(ap))+12))
	n = 24
	o = 65280
	q = 8
	r = *I(p.Add(a, v(u(c))+4))
	if l<<(uint(n)%32)|l&o<<(uint(q)%32)|(i(u(l)>>(uint(q)%32))&o|i(u(l)>>(uint(n)%32))) != r<<(uint(n)%32)|r&o<<(uint(q)%32)|(i(u(r)>>(uint(q)%32))&o|i(u(r)>>(uint(n)%32))) {
		goto y
	}
	aq = ao
	goto G
p:
	V = 1
	goto q
t:
	Fn58989(m, 1435596, 507200, 314)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 1435101, 507200, 312)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, c, ak, al, aT, aU, am, aV, aW, aX, an, X, aY, aZ, a0, a1 i
	var a2, Y, a3, ao, f, ap, a4, a5, aq, a6, ar, as, a7, a8, a9, d i
	var Z, n, at, au, ba, bb, bc, av, aw, bd, be, bf, aa, bg, bh, ab i
	var bi, bj, ax, bk, ay, t, az, aA, aB, aC, bl, x, aD, y, bm, o i
	var z, A, C, D, E, bn, bo, bp, bq, aE, br, aF, q, aG, bs, bt i
	var aH, aI, r, aJ, aK, ac, bu, bv, F, bw, aL, g, ad, aM, aN, aO i
	var w, G, K, L, N, O, bx, by, bz, bA, ae, bB, l, af, bC, bD i
	var P, ag, Q, R, T, V, W, bE, bF, bG, bH, ah, bI, bJ, bK, bL i
	var bM, ai, bN, bO, bP, aj, aP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var aQ, aR i
	var bZ, b0, s, e, b1, b2, b3, b4, b5 j
	_, _, _, _, _, _, _, _, _, _ = aV, a4, a7, ba, bd, bo, by, bF, bT, bW
	aS = m.G0
	c = aS - 1344
	m.G0 = c
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 24, 4)))
	aT = *I(p.Add(a, v(u(ak))+20))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 48, 4)))
	am = i(u(aU)>>1) & 15
	if am != 0 {
		goto g
	}
	bZ = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1328, 8))) = bZ
h:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	*I(p.Add(a, v(u(c))+1324)) = a2
	*I(p.Add(a, v(u(c))+1320)) = al
	*I(p.Add(a, v(u(c))+1304)) = 3127
	*I(p.Add(a, v(u(c))+1300)) = 518209
	*I(p.Add(a, v(u(c))+1316)) = a0
	*I(p.Add(a, v(u(c))+1312)) = al
	b0 = *J(p.Add(a, v(u(c))+1300))
	*J(p.Add(a, v(u(c))+128)) = b0
	Y = Fn54391(m, c+1308, 2048, c+128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	ao = c + 168
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = s
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 4))) = f
	ap = c + 180
	*I(p.Add(a, u(ao))) = ap
	*J(p.Add(a, v(u(c))+160)) = s
	*I(p.Add(a, v(u(c))+700)) = f
	*J(p.Add(a, v(u(c))+692)) = s
	*I(p.Add(a, v(u(c))+164)) = ap
	a4 = 172
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(172), 4)))))
	aq = 1
	a6 = a5 + aq
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(172), 4))), u(a6))
	ar = c + 712
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+720)), 0, 4))) = f
	as = c + 724
	*I(p.Add(a, u(ar))) = as
	*J(p.Add(a, v(u(c))+704)) = s
	*I(p.Add(a, v(u(c))+1244)) = f
	*J(p.Add(a, v(u(c))+1236)) = s
	*I(p.Add(a, v(u(c))+708)) = as
	a7 = 716
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(716), 4)))))
	a9 = a8 + aq
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(716), 4))), u(a9))
	*I(p.Add(a, v(u(c))+1252)) = f
	*B(p.Add(a, v(u(c))+1250)) = b(f)
	*I(p.Add(a, v(u(c))+1264)) = f
	d = c + 160
	Z = 1
	n = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	at = c + 712
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(Z)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = e
	au = c + 724
	*I(p.Add(a, v(u(d))+548)) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(c+720)), 0, 4))) = n
	*I(p.Add(a, u(at))) = au
	ba = 556
	bb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bc = bb + Z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bc))
	*J(p.Add(a, u(d))) = e
	av = c + 168
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 4))) = n
	aw = c + 180
	*I(p.Add(a, v(u(d))+4)) = aw
	*I(p.Add(a, u(av))) = aw
	bd = 12
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bf = be + Z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bf))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1340, 4))) = 3131
	*I(p.Add(a, v(u(c))+1336)) = 518209
	b1 = *J(p.Add(a, v(u(c))+1336))
	*J(p.Add(a, v(u(c))+120)) = b1
	aa = 0
	bg = Fn53750(m, c+1320, c+1328, 1, aa, aa, c+120, c+160, aa)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1340)) = 3133
	*I(p.Add(a, v(u(c))+1336)) = 518209
	b2 = *J(p.Add(a, v(u(c))+1336))
	*J(p.Add(a, v(u(c))+112)) = b2
	ab = 0
	bi = Fn53750(m, c+1312, c+1328, 1, ab, ab, c+112, c+160, ab)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 184, 4)))
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(ax)), 42, 1))))
	if bk < 0 {
		goto i
	}
	ay = 101
j:
	t = ax + ay
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+-2)), 0, 2))))
	aA = 8
	aB = az<<(uint(aA)%32) | i(u(az)>>(uint(aA)%32))
	aC = aB & 65535
	bl = 0
	x = *I(p.Add(a, k[36]))
	aD = bl - x
	y = t & aD
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 42, 1))))
	if -1 < bm {
		o = aC
		goto d
	}
	if aB&65535 != 0 {
		goto k
	}
	o = 0
d:
	if u(o) < u(x) {
		goto l
	}
	z = *I(p.Add(a, v(u(y))+34))
	A = *I(p.Add(a, v(u(y))+4))
	C = 24
	D = 65280
	E = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = A<<(uint(C)%32) | A&D<<(uint(E)%32) | (i(u(A)>>(uint(E)%32))&D | i(u(A)>>(uint(C)%32)))
	*I(p.Add(a, v(u(c))+80)) = o
	*I(p.Add(a, v(u(c))+88)) = t
	*I(p.Add(a, v(u(c))+84)) = (x + -1) & t
	*I(p.Add(a, v(u(c))+92)) = z<<(uint(C)%32) | z&D<<(uint(E)%32) | (i(u(z)>>(uint(E)%32))&D | i(u(z)>>(uint(C)%32)))
	bn = *I(p.Add(a, k[37]))
	bo = Fn9386(m, bn, 1557723, c+80)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1328, 4))) = i(512) << (uint(am) % 32) & 130048
	aV = 0
	aW = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	an = (aW | aX<<16) & 131071
	if an != 0 {
		goto m
	}
	X = 147456
n:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1332, 2))) = h(X)
	aY = i(u(X) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1334, 1))) = b(aY)
	goto h
m:
	X = an | 131072
	goto n
b:
	return 0
o:
	bW = Fn53157(m, c+160)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	Fn54065(m, Y, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	m.G0 = c + 1344
	if aP != 0 {
		goto p
	}
	aQ = 19
q:
	if aP < 0 {
		goto r
	}
	aR = aQ
s:
	return aR
a:
	bS = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = Fn53157(m, c+160)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	Fn54065(m, Y, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto b
i:
	ay = 99
	goto j
k:
	o = (x + -1) & (t + aC)
	goto d
l:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 184, 4)))
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(aE)), 42, 1))))
	if br < 0 {
		goto t
	}
	aF = 116
u:
	q = aE + aF
	aG = Fn57716(m, q)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aG != 0 {
		goto v
	}
	Fn58989(m, 1088700, 501520, 746)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
t:
	aF = 112
	goto u
v:
	aH = q & aD
	aI = 0
	r = *I(p.Add(a, k[36]))
	aJ = aH + (r - aG<<1)
	aK = aJ + -8
	ac = aI - r
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+-7)), 0, 1))))
	F = aK&ac + bu<<8 + bv
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(aH)), 42, 1))))
	if bw < aI {
		goto w
	}
	if q == F {
		goto e
	}
	l = F
x:
	af = l & ac
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-2)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-1)), 0, 1))))
	P = bC<<8 | bD
	if u(r) <= u(P) {
		goto y
	}
	if P != 0 {
		goto z
	}
	ag = 0
A:
	if q == ag {
		ah = l
		goto f
	}
	l = ag
	goto x
f:
	*I(p.Add(a, v(u(c))+152)) = 3144
	*I(p.Add(a, v(u(c))+148)) = 518209
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, v(u(c))+156)) = bI
	bJ = *I(p.Add(a, v(u(l0))+80))
	b3 = *J(p.Add(a, v(u(c))+148))
	*J(p.Add(a, v(u(c))+8)) = b3
	bK = Fn59087(m, ah, bJ, 0, -1, c+8, c+156)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+144)) = 3146
	*I(p.Add(a, v(u(c))+140)) = 518209
	bM = *I(p.Add(a, v(u(l0))+80))
	b4 = *J(p.Add(a, v(u(c))+140))
	*J(p.Add(a, u(c))) = b4
	if o != 0 {
		goto B
	}
	ai = 0
C:
	bN = Fn59087(m, ai, bM, 0, -1, c, c+156)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *I(p.Add(a, v(u(l0))+80))
	aj = 0
	aP = Fn57928(m, ah, ai, bK, bN, bP, aj, aj, c+1336, aj)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn57561(m, c+160)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto o
e:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
w:
	if q == F {
		goto e
	}
	aL = r + -1
	g = F
D:
	ad = g & ac
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-2)), 0, 2))))
	aN = 8
	aO = (aM<<(uint(aN)%32) | i(u(aM)>>(uint(aN)%32))) & 65535
	if aO != 0 {
		goto E
	}
	w = 0
F:
	if u(w) < u(r) {
		goto G
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 34, 4)))
	K = *I(p.Add(a, v(u(ad))+4))
	L = 24
	N = 65280
	O = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = K<<(uint(L)%32) | K&N<<(uint(O)%32) | (i(u(K)>>(uint(O)%32))&N | i(u(K)>>(uint(L)%32)))
	*I(p.Add(a, v(u(c))+16)) = w
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+20)) = aL & g
	*I(p.Add(a, v(u(c))+28)) = G<<(uint(L)%32) | G&N<<(uint(O)%32) | (i(u(G)>>(uint(O)%32))&N | i(u(G)>>(uint(L)%32)))
	bx = *I(p.Add(a, k[37]))
	by = Fn9386(m, bx, 1557723, c+16)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
G:
	if w != 0 {
		goto H
	}
	ae = 0
I:
	if q != ae {
		g = ae
		goto D
	}
	ah = g
	goto f
E:
	w = aL & (g + aO)
	goto F
H:
	ae = ad + w
	goto I
y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 34, 4)))
	R = *I(p.Add(a, v(u(af))+4))
	T = 24
	V = 65280
	W = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = R<<(uint(T)%32) | R&V<<(uint(W)%32) | (i(u(R)>>(uint(W)%32))&V | i(u(R)>>(uint(T)%32)))
	*I(p.Add(a, v(u(c))+48)) = P
	*I(p.Add(a, v(u(c))+56)) = l
	*I(p.Add(a, v(u(c))+52)) = (r + -1) & l
	*I(p.Add(a, v(u(c))+60)) = Q<<(uint(T)%32) | Q&V<<(uint(W)%32) | (i(u(Q)>>(uint(W)%32))&V | i(u(Q)>>(uint(T)%32)))
	bE = *I(p.Add(a, k[37]))
	bF = Fn9386(m, bE, 1557723, c+48)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto c
z:
	ag = af + P
	goto A
B:
	ai = y + o
	goto C
p:
	aQ = 125
	goto q
r:
	aR = 10
	goto s
}
func Fn56619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, a9, b, ad, ba, ae, bb, bc, bd, be, bf, af, bg, n, ag, ah i
	var bh, ai, aj, bi, w, x, bj, bk, bl, ak, f, bm, al, y, z, bn i
	var bo, am, g, an, A, ao, ap, aq, ar, C, o, bp, bq, d, br, bs i
	var as, bt, at, bu, bv, D, bw, bx, by, E, q, au, av, aw, ax, h i
	var e, ay, bz, F, bA, bB, bC, G, H, bD, K, az, r, s, aA, aB i
	var L, N, aC, aD, aE, aF, bE, aG, c, bF, aH, O, bG, bH, bI, bJ i
	var bK, P, bL, bM, bN, bO, bP, aI, bQ, Q, aJ, bR, l, bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, aK, R, aL, b4, aM, aN, T j
	var aO, b5, aP, aQ, aR, aS, V, b6, aT, aU, b7, b8, b9, ca, cb, cc j
	var cd, ce, cf, aV, aW, W, cg, aX, aY, X, ch, Y, ci, cj, Z, ck j
	var aZ, a0, a1, aa, cl, a2, a3, a4, a5, ab, cm, a6, a7, t, a8 j
	_, _, _, _, _ = bc, bn, br, bz, bD
	ac = 0
	a9 = m.G0
	b = a9 - 16
	m.G0 = b
	ad = l0 + -3
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	ae = l0 + -4
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	bc = Fn57956(m, ac, l0, 1, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if be != 1 {
		goto i
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-6)), 0, 1))))
	if bf&32 != 0 {
		l = ac
		goto b
	}
	af = Fn57956(m, 0, l0, 3, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	n = l0 + af
	ag = *I(p.Add(a, u(b)))
	ah = base.I32_rem_u_s(ag, i(6))
	if ah == 4 {
		goto j
	}
	switch ah {
	case 0:
		goto k
	case 1:
		goto e
	default:
	}
	Fn58989(m, 0, 513745, 2558)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
l:
	Fn58989(m, 0, 513745, 2612)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1076434, 513745, 2543)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return l
e:
	aG = 0
	c = Fn59055(m, aG, 500, aG)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	aH = c + 16
	a8 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = a8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = a8
	O = c + 24
	bG = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = bG
	*I(p.Add(a, u(aH))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4)))))
	bI = bH + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), u(bI))
m:
	bJ = Fn56624(m, l0, c, b+12)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	bL = Fn56615(m, P, bJ)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	Fn54284(m, P)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn59042(m, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aI == 0 {
		goto n
	}
	Q = aI
o:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	Fn59057(m, c, Q)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if aJ != 0 {
		Q = aJ
		goto o
	}
n:
	l = bL + 1
	goto b
j:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if u(w) < 2 {
		goto p
	}
	if w != 2 {
		goto l
	}
	x = 0
	if l2 == x {
		l = x
		goto b
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = bj + -1
	l = x
	goto b
k:
	ai = i(u(bb<<8|ba)>>1)&1023 + -4
	aj = Fn56638(m, l0, n, ai)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	l = i(j(aj)+j(ai<<(uint(base.B2i32(127 < u(aj)))%32))) + 7
	goto b
p:
	if l2 == 0 {
		goto g
	}
	bk = i(*B(p.Add(a, u(ae))))
	bl = i(*B(p.Add(a, u(ad))))
	ak = i(u(bk<<8|bl)>>1) & 1023
	if ak != 4 {
		goto q
	}
	t = -6002749292947317447
d:
	aC = base.I32_wrap_i64(t)
	aD = i(1) << (uint(aC) % 32)
	aE = l1 + i(u(aC)>>3)&124
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if aD&aF != 0 {
		goto g
	}
	*I(p.Add(a, u(aE))) = i(j(aD) | j(aF))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = bE + 1
g:
	if w == 1 {
		l = 0
		goto b
	}
	goto e
q:
	f = n + ag
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	al = 0
	y = 4
	z = af
r:
	bn = Fn57956(m, 0, l0, y, b+4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if am != -1 {
		h = am
		goto c
	}
	g = l0 + z
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+5)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 1))))
	if base.I32_extend8_s(A) < 0 {
		goto s
	}
	ao = an
t:
	ap = 8
	aq = ao | A&64<<(uint(ap)%32)
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+ap)), 0, 1))))
	if ar < 0 {
		goto u
	}
	C = aq
v:
	o = 6
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 1))))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+7)), 0, 1))))
	d = A & 63
	br = base.B2i32(u(d) < u(o))
	if u(d) < u(o) {
		goto w
	}
	if 1 < u(d+-12) {
		D = C
		goto x
	}
w:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+9)), 0, 1))))
	as = ar<<8&32512 | bs
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 18407348, 4)))
	if as != 0 {
		goto y
	}
	at = bt
z:
	bu = Fn54297(m, C, at)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	D = bu
x:
	if u(d) < u(o) {
		goto h
	}
	if u(d+-12) <= 1 {
		goto h
	}
	E = 0
A:
	if 16 < u(d) {
		goto f
	}
	q = bp<<8 | bq
	au = i(1) << (uint(d) % 32)
	if au&34636 != 0 {
		h = q
		goto c
	}
	if au&88114 != 0 {
		goto B
	}
	if d != 13 {
		goto f
	}
	if bm&1 == 0 {
		h = q
		goto c
	}
	if D&1024 != 0 {
		h = q
		goto c
	}
	av = 255
	aw = 5
	ax = base.I32_div_u_s(E&av, aw)
	if (E-ax*aw)&av == ax {
		h = q
		goto c
	}
B:
	h = 0
c:
	e = h + al
	ay = y + 1
	if ak != ay {
		al = e
		y = ay
		z = z + 6
		goto r
	}
	if u(e) < 15 {
		goto C
	}
	bz = 0
	bV = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bX = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	bY = *J(p.Add(a, k[38]))
	bZ = *J(p.Add(a, k[39]))
	b0 = *J(p.Add(a, k[40]))
	b1 = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	b2 = *J(p.Add(a, k[41]))
	b3 = *J(p.Add(a, k[42]))
	aK = 0
	F = 14870720
	R = aK
	aL = aK
D:
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(F+base.I32_wrap_i64(j(v(bV^bW^bX^bY^bZ^b0^b1^b2^b3)>>(uint(R)%64)))&255<<6)), 0, 8)))
	aM = b4 ^ aL
	aN = R + 8
	if aN != 64 {
		F = F + 8
		R = aN
		aL = aM
		goto D
	}
	bA = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	bB = m.T0[bA].(func(*base.Module, i, i) i)(m, f+8, e+-8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	G = 14870720
	T = 0
	aO = 0
E:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(G+base.I32_wrap_i64(j(v(aM)>>(uint(T)%64)))&255<<6)), 0, 8)))
	aP = b5 ^ aO
	aQ = T + 8
	if aQ != 64 {
		G = G + 8
		T = aQ
		aO = aP
		goto E
	}
	aR = 0
	H = 14870720
	aS = aR
	V = aR
F:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(H+base.I32_wrap_i64(j(v(aP^base.I64_extend_i32_u(bB))>>(uint(V)%64)))&255<<6)), 0, 8)))
	aT = b6 ^ aS
	aU = V + 8
	if aU != 64 {
		H = H + 8
		aS = aT
		V = aU
		goto F
	}
	t = aT
	goto d
s:
	ao = an | 1024
	goto t
u:
	C = aq | 256
	goto v
y:
	at = as
	goto z
h:
	Fn52803(m, i(u(D)>>16), b+12, b+8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	E = (bx*5 + by) & 31
	goto A
C:
	if 8 <= u(e) {
		goto G
	}
	r = 0
	X = -6002749292947317447
H:
	if e&7 == 0 {
		t = X
		goto d
	}
	if e&4 != 0 {
		goto I
	}
	s = r
	Y = 0
J:
	if e&2 == 0 {
		aB = s
		Z = Y
		goto K
	}
	aA = f + s
	ci = j(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	cj = j(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 1, 1))))
	aB = s + 2
	Z = ci<<8 | cj<<16 | Y
K:
	if e&1 == 0 {
		aZ = Z
		goto L
	}
	ck = j(*B(p.Add(a, base.MemoryEA(m, v(u(f+aB)), 0, 1))))
	aZ = Z | ck
L:
	a0 = 0
	L = 14870720
	a1 = a0
	aa = a0
M:
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(L+base.I32_wrap_i64(j(v(X)>>(uint(aa)%64)))&255<<6)), 0, 8)))
	a2 = cl ^ a1
	a3 = aa + 8
	if a3 != 64 {
		L = L + 8
		a1 = a2
		aa = a3
		goto M
	}
	a4 = 0
	N = 14870720
	a5 = a4
	ab = a4
N:
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(N+base.I32_wrap_i64(j(v(a2^aZ)>>(uint(ab)%64)))&255<<6)), 0, 8)))
	a6 = cm ^ a5
	a7 = ab + 8
	if a7 != 64 {
		N = N + 8
		a5 = a6
		ab = a7
		goto N
	}
	t = a6
	goto d
G:
	bD = 0
	b7 = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	b9 = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	ca = *J(p.Add(a, k[38]))
	cb = *J(p.Add(a, k[39]))
	cc = *J(p.Add(a, k[40]))
	cd = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	ce = *J(p.Add(a, k[41]))
	cf = *J(p.Add(a, k[42]))
	aV = 0
	K = 14870720
	aW = aV
	W = aV
O:
	az = 8
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(K+base.I32_wrap_i64(j(v(b7^b8^b9^ca^cb^cc^cd^ce^cf)>>(uint(W)%64)))&255<<6)), 0, 8)))
	aX = cg ^ aW
	aY = W + 8
	if aY != 64 {
		K = K + az
		aW = aX
		W = aY
		goto O
	}
	r = az
	X = aX
	goto H
I:
	ch = j(*U(p.Add(a, base.MemoryEA(m, v(u(f+r)), 0, 4))))
	s = r | 4
	Y = ch << 24
	goto J
}
func Fn57123(m *base.Module, l0 int32) {
	a := m.M
	var ag, b, E, F, ah, G, w, e, h, ai, aj, ak, al, H, o, am i
	var c, an, ao, ap, aq, ar, as, at, au, av, aw, K, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, q, r, aN, x i
	var L, s, N, aO, O, l, P, aP, y, Q, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, R, bo, bp, bq i
	var br, T, bs, bt, bu, bv, bw, bx, W, by, d, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, bI, n, bJ, bK, X, bL, bM, Y, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, b1, Z, b2, b3, b4, aa, b5, ab, b6, b7, b8, b9, t, z, ca j
	var ac, f, cb, cc, cd, ce, ad, ae, cf, cg, g, ch, ci, cj, ck, A j
	var af, cl, C, cm, D j
	_, _, _, _, _, _ = at, aI, a7, bl, by, bE
	ag = m.G0
	b = ag - 64
	m.G0 = b
	if l0 == 0 {
		goto j
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	if F == E {
		G = E
		goto k
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 168, 4)))
	G = ah
k:
	w = l0 + 2820
	e = G
	h = 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 928
	*I(p.Add(a, v(u(b))+36)) = 510257
	b0 = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, v(u(b))+24)) = b0
	Fn52839(m, w, b+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2816, 4)))
	b1 = Fn57690(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Z = *J(p.Add(a, v(u(l0))+2728))
	if h != 1 {
		c = e
		goto d
	}
	al = 0
	H = *I(p.Add(a, k[43]))
	if H == al {
		c = e
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 168, 4)))
	if o == e {
		c = e
		goto d
	}
	b2 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if v(Z) <= v(b2) {
		goto l
	}
	c = o
d:
	aa = Fn57122(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if aa == 0 {
		goto m
	}
	ao = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2820), 4))), u(ao))
	ap = base.AtomicLoad32_8u(m, l0, i(2848))
	if ap != 1 {
		goto n
	}
	aq = 0
	base.AtomicStore32_8(m, l0, i(2848), aq)
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2824, 4)))
	Fn57688(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = au + 1
n:
	av = *I(p.Add(a, k[44]))
	if av != 0 {
		goto e
	}
	if aa == 9223372036854775807 {
		goto f
	}
	aw = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18514596, 4)))
	if K == aw {
		goto f
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4)))))
	if ax&-2 != 2 {
		goto f
	}
	ay = 0
	az = i(*B(p.Add(a, base.MemoryEA(m, 0, 18515084, 1))))
	if az&1 == ay {
		goto o
	}
f:
	Fn54954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 772
	*I(p.Add(a, v(u(b))+44)) = 510257
	b6 = *J(p.Add(a, v(u(b))+44))
	*J(p.Add(a, v(u(b))+16)) = b6
	Fn52839(m, w, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn57118(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
m:
	aM = 0
	q = *I(p.Add(a, k[44]))
	if q == aM {
		goto g
	}
	r = Fn9646(m, b+44, 76026)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	x = q + 100
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q+96)), 4, 4)))
	if L == 0 {
		goto h
	}
	s = L
	N = x
p:
	aO = Fn15126(m, s+16, r)
	a = m.M
	O = base.I32_extend8_s(aO)
	if O < 0 {
		goto q
	}
	l = s
r:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(O)>>29)&4)), 0, 4)))
	if P != 0 {
		s = P
		N = l
		goto p
	}
	if l == x {
		goto h
	}
	aP = Fn15126(m, r, l+16)
	a = m.M
	if -1 < base.I32_extend8_s(aP) {
		y = l
		goto s
	}
h:
	y = x
s:
	if y == q+100 {
		goto t
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	m.T0[aR].(func(*base.Module, i))(m, Q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto u
	}
t:
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < aX {
		goto g
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aZ = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
g:
	a0 = Fn57124(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		d = c
		goto b
	}
	a2 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2820), 4))), u(a2))
	a3 = base.AtomicLoad32_8u(m, l0, i(2848))
	if a3 != 1 {
		goto v
	}
	a4 = 0
	base.AtomicStore32_8(m, l0, i(2848), a4)
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2824, 4)))
	Fn57688(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = a8 + 1
v:
	a9 = *I(p.Add(a, k[44]))
	if a9 != 0 {
		goto w
	}
	Fn53979(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 899
	*I(p.Add(a, v(u(b))+56)) = 510257
	b8 = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+8)) = b8
	Fn52839(m, w, b+8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn57124(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		d = c
		goto b
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if be == 1 {
		goto x
	}
	*I(p.Add(a, v(u(b))+48)) = 319
	*I(p.Add(a, v(u(b))+44)) = 510257
	b9 = *J(p.Add(a, v(u(b))+44))
	*J(p.Add(a, u(b))) = b9
	Fn52839(m, l0+2688, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = *J(p.Add(a, v(u(l0))+2736))
	z = *J(p.Add(a, v(u(l0))+2720))
	bg = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(bg))
	bh = base.AtomicLoad32_8u(m, l0, i(2716))
	if bh != 1 {
		goto y
	}
	bi = 0
	base.AtomicStore32_8(m, l0, i(2716), bi)
	bj = *I(p.Add(a, v(u(l0))+2692))
	Fn57688(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 0
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = bm + 1
y:
	if t == 0 {
		f = z
		goto z
	}
	ca = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if v(t) < v(ca) {
		goto A
	}
	if v(t) < v(z) {
		goto B
	}
	ac = z
C:
	f = ac
z:
	bn = 0
	R = *I(p.Add(a, k[45]))
	if R == bn {
		goto D
	}
	Fn55031(m, R, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
D:
	Fn57109(m, 332886)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn54953(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = 0
	T = *I(p.Add(a, k[44]))
	if T == br {
		goto E
	}
	Fn57503(m, T)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
E:
	cb = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if v(f) < v(cb) {
		goto F
	}
	cc = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	if v(cc) < v(f) {
		goto G
	}
	cd = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if v(cd) < v(f) {
		goto H
	}
	ce = Fn7923(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2872, 8))) = ce
	bu = Fn57106(m, l0, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 10 {
		d = c
		goto b
	}
	bw = 0
	bx = i(*B(p.Add(a, k[46])))
	if bx&1 == bw {
		d = c
		goto b
	}
	W = 0
	by = 18447064
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, W, i(18447064), 8)))))
	ae = ad + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, W, i(18447064), 8))), v(ae))
	cf = *J(p.Add(a, k[47]))
	if ad < cf {
		d = c
		goto b
	}
	*J(p.Add(a, k[47])) = ae
	d = c
b:
	bz = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2820), 4))), u(bz))
	bA = base.AtomicLoad32_8u(m, l0, i(2848))
	if bA != 1 {
		goto I
	}
	bB = 0
	base.AtomicStore32_8(m, l0, i(2848), bB)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2824, 4)))
	Fn57688(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 0
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = bF + 1
I:
	cg = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if v(cg) < v(Z) {
		n = 0
		goto J
	}
	bG = *I(p.Add(a, v(u(l0))+2816))
	bH = Fn57683(m, bG, 1000000, b1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = bH
J:
	bJ = base.AtomicLoad32_8u(m, l0, i(2560))
	if bJ != 1 {
		e = d
		h = n
		goto c
	}
	bK = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18514432, 4)))
	if X == bK {
		goto K
	}
	bL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(0), 4)))))
	if bL&-2 == 2 {
		e = d
		h = n
		goto c
	}
K:
	bM = 0
	Y = *I(p.Add(a, k[48]))
	if Y == bM {
		goto L
	}
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(0), 4)))))
	if bN&-2 == 2 {
		e = d
		h = n
		goto c
	}
L:
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(g) < 8192 {
		goto i
	}
	if u(base.I32_wrap_i64(g)&508+-508) <= 4294966799 {
		goto i
	}
	ch = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if g != ch {
		goto M
	}
	ci = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	if g != ci {
		goto N
	}
	cj = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	if v(g) < v(cj) {
		goto O
	}
	ck = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	if ck != g {
		e = d
		h = n
		goto c
	}
	A = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	af = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < af {
		C = af
		goto P
	}
	cl = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	C = cl
P:
	cm = base.I64_div_u_s(C, j(496))
	D = C + cm<<4 + 12
	if v(D) <= v(A) {
		goto Q
	}
	Fn57102(m, l0+192, A, D)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn57102(m, l0+384, A, D)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
Q:
	m.G0 = b + 64
	return
j:
	Fn58989(m, 205644, 510257, 916)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn58989(m, 1429662, 510257, 976)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn58989(m, 1429779, 510257, 974)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn58989(m, 1471414, 510257, 973)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1427027, 510257, 972)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn58989(m, 259998, 510257, 483)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn58989(m, 1429717, 510257, 472)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn58989(m, 1471305, 510257, 470)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn58989(m, 1471354, 510257, 327)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn58989(m, 427958, 510257, 445)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	b3 = Fn7923(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2872, 8)))
	if v(b3-b4) < 7000000000 {
		d = o
		goto b
	}
	c = o
	goto d
o:
	aB = i(*B(p.Add(a, k[49])))
	if aB != 1 {
		goto e
	}
	aC = *I(p.Add(a, k[50]))
	b5 = Fn57690(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, k[51]))
	Fn57688(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, k[50]))
	aH = i(*B(p.Add(a, v(u(l0))+1208)))
	if aH != 0 {
		goto R
	}
	ab = 1000000
S:
	aI = Fn57683(m, aG, ab, b5)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
R:
	ab = 1000
	goto S
u:
	aT = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < aU {
		goto T
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aW = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
q:
	l = N
	goto r
B:
	ac = t
	goto C
}
func Fn57713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bq, br, d, P, n, x, e, c, bs, bt, bu, ah, ai, aj, ak, bv i
	var o, al, bw, g, am, bx, an, Q, ao, ap, q, aq, by, R, bz, bA i
	var ar, bB, bC, bD, bE, bF, as, at, bG, T, bH, bI, au, bJ, av, aw i
	var bK, bL, ax, bM, ay, az, bN, aA, bO, aB, f, aC, aD, y, bP, bQ i
	var aE, aF, l, aG, aH, aI, aJ, z, bR, r, U, t, w, aK, aL, aM i
	var aN, A, bS, s, V, aO, W, bT, aP, X, aQ, Y, bU, bV, aR, aS i
	var bW, aT, aU, C, bX, bY, bZ, Z, aV, aW, aX, aa, D, b0, aY, b1 i
	var b2, b3, b4, aZ, b5, b6, b7, ab, b8, b9, a0, ac, ad, ca, a1, ae i
	var af, cb, a2, cc, cd, ce, a3, cf, E, cg, ch, ci, cj, ck, a4, cl i
	var cm, cn, a5, co, cp, cq, ag, cr, a6, cs, a7, ct, F, a8, a9, ba i
	var G, bb, bc, bd, cu, cv, cw, cx, K, be, bf, bg, L, bh, bi, bj i
	var cy, cz, cA, cB, N, bk, bl, bm, O, bn, bo, bp, cC, cD, cE, cF i
	var cG j
	_, _, _ = cv, cz, cD
	bq = 0
	br = m.G0
	d = br - 96
	m.G0 = d
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 64, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	c = (bq - x) & e
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if bs<<8|bt != 1 {
		goto c
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if bu != 0 {
		goto c
	}
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	ai = 8
	aj = ah<<(uint(ai)%32) | i(u(ah)>>(uint(ai)%32))
	ak = aj & 65535
	bv = i(*S(p.Add(a, v(u(c))+42)))
	if -1 < bv {
		o = ak
		goto d
	}
	if aj&65535 != 0 {
		goto i
	}
	o = 0
d:
	if u(x) <= u(o) {
		goto j
	}
	if o != 0 {
		goto k
	}
	al = 0
l:
	*I(p.Add(a, v(u(l0))+4)) = al
	Fn57723(m, P, l1, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
e:
	m.G0 = d + 96
	return
m:
	N = *I(p.Add(a, v(u(A))+34))
	bk = 24
	bl = 65280
	bm = 8
	O = *I(p.Add(a, v(u(A))+4))
	bn = 24
	bo = 65280
	bp = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = O<<(uint(bn)%32) | O&bo<<(uint(bp)%32) | (i(u(O)>>(uint(bp)%32))&bo | i(u(O)>>(uint(bn)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = N<<(uint(bk)%32) | N&bl<<(uint(bm)%32) | (i(u(N)>>(uint(bm)%32))&bl | i(u(N)>>(uint(bk)%32)))
	*I(p.Add(a, u(d))) = s
	*I(p.Add(a, v(u(d))+8)) = w
	*I(p.Add(a, v(u(d))+4)) = (f + -1) & w
	cC = *I(p.Add(a, k[37]))
	cD = Fn9386(m, cC, 1557723, d)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = *I(p.Add(a, v(u(z))+34))
	be = 24
	bf = 65280
	bg = 8
	L = *I(p.Add(a, v(u(z))+4))
	bh = 24
	bi = 65280
	bj = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = L<<(uint(bh)%32) | L&bi<<(uint(bj)%32) | (i(u(L)>>(uint(bj)%32))&bi | i(u(L)>>(uint(bh)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = K<<(uint(be)%32) | K&bf<<(uint(bg)%32) | (i(u(K)>>(uint(bg)%32))&bf | i(u(K)>>(uint(be)%32)))
	*I(p.Add(a, v(u(d))+32)) = r
	*I(p.Add(a, v(u(d))+40)) = l
	*I(p.Add(a, v(u(d))+36)) = aF & l
	cy = *I(p.Add(a, k[37]))
	cz = Fn9386(m, cy, 1557723, d+32)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = *I(p.Add(a, v(u(c))+34))
	a8 = 24
	a9 = 65280
	ba = 8
	G = *I(p.Add(a, v(u(c))+4))
	bb = 24
	bc = 65280
	bd = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 4))) = G<<(uint(bb)%32) | G&bc<<(uint(bd)%32) | (i(u(G)>>(uint(bd)%32))&bc | i(u(G)>>(uint(bb)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = F<<(uint(a8)%32) | F&a9<<(uint(ba)%32) | (i(u(F)>>(uint(ba)%32))&a9 | i(u(F)>>(uint(a8)%32)))
	*I(p.Add(a, v(u(d))+64)) = o
	*I(p.Add(a, v(u(d))+72)) = e
	*I(p.Add(a, v(u(d))+68)) = (x + -1) & e
	cu = *I(p.Add(a, k[37]))
	cv = Fn9386(m, cu, 1557723, d+64)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = P + 64
	am = Fn57716(m, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	an = 0
	Q = *I(p.Add(a, k[36]))
	ao = am << 1
	ap = c + (Q - ao)
	q = ap + -10
	aq = q & (an - Q)
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	R = ap + -9
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 42, 1))))
	if bA < an {
		goto o
	}
	ar = -6
p:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+by<<8+bz+ar)), 0, 1))))
	if l3 == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4))) = 0
	bC = Fn57547(m, l3, e, l1, 69, 2, d+92)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto r
	}
	bE = *I(p.Add(a, v(u(d))+92))
	bF = *I(p.Add(a, k[36]))
	as = (bF + -1) & e
	at = 8
	bG = as<<(uint(at)%32) | i(u(as&65280)>>(uint(at)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 2))) = h(bG)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 552, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 520, 4)))
	bI = *I(p.Add(a, v(u(d))+92))
	au = bI - T + 2
	*I(p.Add(a, v(u(T))+520)) = au
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 560, 4)))
	av = -16777217
	*I(p.Add(a, v(u(l3))+560)) = bJ - bH&av + au&av
r:
	aw = 0
	*H(p.Add(a, v(u(c))+48)) = h(aw)
	if n == aw {
		goto s
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bL = *I(p.Add(a, k[36]))
	ax = c + 48
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bK+(bL+-1)&ax)), 0, 2))) = h(bM)
s:
	ay = *I(p.Add(a, v(u(l0))+12))
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 232, 8)))
	*J(p.Add(a, v(u(ay))+232)) = cG + 1
f:
	aB = 0
	f = *I(p.Add(a, k[36]))
	aC = c + (f - ao)
	aD = aC + -8
	y = aB - f
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC+-7)), 0, 1))))
	aE = aD&y + bP<<8 + bQ
	if e == aE {
		t = aB
		goto t
	}
	aF = f + -1
	l = aE
u:
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-2)), 0, 2))))
	aH = 8
	aI = aG<<(uint(aH)%32) | i(u(aG)>>(uint(aH)%32))
	aJ = aI & 65535
	z = l & y
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if -1 < bR {
		r = aJ
		goto g
	}
	if aI&65535 != 0 {
		goto v
	}
	r = 0
g:
	if u(f) <= u(r) {
		goto n
	}
	if r != 0 {
		goto w
	}
	U = 0
x:
	if e != U {
		l = U
		goto u
	}
	t = l
t:
	w = *I(p.Add(a, v(u(l0))+4))
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+-2)), 0, 2))))
	aL = 8
	aM = aK<<(uint(aL)%32) | i(u(aK)>>(uint(aL)%32))
	aN = aM & 65535
	A = w & y
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 42, 1))))
	if -1 < bS {
		s = aN
		goto h
	}
	if aM&65535 != 0 {
		goto y
	}
	s = 0
h:
	if u(f) <= u(s) {
		goto m
	}
	if s != 0 {
		goto z
	}
	V = 0
A:
	*I(p.Add(a, v(u(l0))+4)) = V
	aO = -1
	W = (f + aO) & V
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(t&y)), 42, 1))))
	if aO < bT {
		X = W
		goto B
	}
	if W != 0 {
		goto C
	}
	aP = 0
D:
	X = aP
B:
	aQ = bB & 15
	Y = 8
	bU = X<<(uint(Y)%32) | i(u(X&65280)>>(uint(Y)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(t+-2)), 0, 2))) = h(bU)
	bV = 0
	aR = *I(p.Add(a, k[36]))
	aS = (bV - aR) & q
	bW = i(*B(p.Add(a, u(q))))
	aT = bW << (uint(Y) % 32)
	aU = i(*B(p.Add(a, u(R))))
	if e != aS+aT+aU {
		Z = aS
		aV = aT
		aW = aU
		goto E
	}
	C = (aR + -1) & t
	*B(p.Add(a, u(R))) = b(C)
	bX = i(u(C) >> 8)
	*B(p.Add(a, u(q))) = b(bX)
	bY = 0
	bZ = *I(p.Add(a, k[36]))
	Z = (bY - bZ) & q
	aV = C & 65280
	aW = C & 255
E:
	aX = -1
	aa = aQ + aX
	D = Z + aV + aW
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 42, 1))))
	if aX < b0 {
		goto F
	}
	aY = D + -5
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	b2 = b1&240 | aa
	*B(p.Add(a, u(aY))) = b(b2)
	if n == 0 {
		goto b
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+-3)), 0, 1))))
	if b3&7 == 3 {
		goto b
	}
	Fn57769(m, g, D, aa)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
b:
	b7 = 0
	ab = *I(p.Add(a, k[36]))
	b8 = i(*B(p.Add(a, v(u(c))+44)))
	b9 = i(*B(p.Add(a, v(u(c))+45)))
	a0 = b8<<8 | b9
	if a0 != 0 {
		goto G
	}
	ac = b7
H:
	ad = (ab + -1) & ac
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u((0-ab)&e)), 42, 1))))
	if -1 < ca {
		ae = ad
		goto I
	}
	if ad != 0 {
		goto J
	}
	a1 = 0
K:
	ae = a1
I:
	af = 8
	cb = ae<<(uint(af)%32) | i(u(ae&65280)>>(uint(af)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))) = h(cb)
	a2 = e - c
	*B(p.Add(a, v(u(c))+45)) = b(a2)
	cc = i(u(a2) >> (uint(af) % 32))
	*B(p.Add(a, v(u(c))+44)) = b(cc)
	if n == 0 {
		goto L
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ce = *I(p.Add(a, k[36]))
	a3 = c + 44
	cf = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cd+(ce+-1)&a3)), 0, 2))) = h(cf)
L:
	E = 8
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l2+E+cg<<2)), 0, 4)))
	ci = i(*B(p.Add(a, v(u(c))+46)))
	cj = i(*B(p.Add(a, v(u(c))+47)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	a4 = ch + (ci<<(uint(E)%32) | cj) + ck
	cl = a4<<(uint(E)%32) | i(u(a4&65280)>>(uint(E)%32))
	*H(p.Add(a, v(u(c))+46)) = h(cl)
	if n == 0 {
		goto M
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cn = *I(p.Add(a, k[36]))
	a5 = c + 46
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cm+(cn+-1)&a5)), 0, 2))) = h(co)
	Fn57771(m, g, e, l1, l2, ac)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
N:
	if 4 < u(aQ) {
		goto e
	}
	if n != 0 {
		goto O
	}
	a7 = 0
P:
	Fn57738(m, c, a7, am)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto e
i:
	o = (x + -1) & (e + ak)
	goto d
k:
	al = c + o
	goto l
a:
	return
o:
	ar = -5
	goto p
q:
	az = 0
	*H(p.Add(a, v(u(c))+48)) = h(az)
	if n == az {
		goto f
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aA = c + 48
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bN+(Q+-1)&aA)), 0, 2))) = h(bO)
	goto f
v:
	r = aF & (l + aJ)
	goto g
w:
	U = z + r
	goto x
y:
	s = (f + -1) & (w + aN)
	goto h
z:
	V = A + s
	goto A
C:
	aP = W - (f+65535)&t
	goto D
F:
	aZ = D + -6
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	b6 = b5&240 | aa
	*B(p.Add(a, u(aZ))) = b(b6)
	goto b
G:
	ac = c + a0
	goto H
J:
	a1 = ad - (ab+65535)&e
	goto K
M:
	cq = i(*B(p.Add(a, v(u(c))+54)))
	ag = 8
	cr = i(*B(p.Add(a, v(u(c))+55)))
	a6 = cq<<(uint(ag)%32) | cr + -1
	cs = a6<<(uint(ag)%32) | i(u(a6&65280)>>(uint(ag)%32))
	*H(p.Add(a, v(u(c))+54)) = h(cs)
	goto N
O:
	a7 = g
	goto P
}
func Fn58331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a0 u
	a := m.M
	var a1, c, ab, a2, a3, a4, ac, ad, a5, ae, K, L, N, a6, a7, z i
	var a8, a9, ba, af, ag, ah, bb, bc, bd, A, O, ai, P, aj, be, bf i
	var C, bg, bh, bi, bj, bk, bl, bm, d, bn, ak, al, bo, bp, e, bq i
	var am, an, br, D, bs, ao, ap, aq, ar, y, bt, as, bu, bv, E, bw i
	var bx, at, by, bz, bA, bB, bC, bD, q, Q, au, av, bE, bF, bG, aw i
	var ax, bH, bI, bJ, bK, bL, ay, bM, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, F, b4, az, aA, aB, b5, b6 i
	var aC, b7, b8, b9, aD, R, ca, aE, cb, S, aF, cc, cd, ce, T, s i
	var aG, aH, cf, cg, ch, aI, aJ, ci, cj, ck, aK, cl, V, cm, cn, co i
	var cp, cq, cr, cs, W, t, aL, aM, ct, cu, cv, aN, aO, cw, cx, cy i
	var X, cz, cA, cB, cC, cD, Y, w, aP, aQ, cE, cF, cG, aR, aS, cH i
	var cI, cJ, Z, x, aT, aU, cK, cL, cM, aV, aW, cN, cO, cP, cQ, cR i
	var cS, cT, cU, cV, cW, aX, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 i
	var c7, c8, G, aY, c9, aa, aZ, da, db, dc, dd, de, r i
	var df, dg, dh, f, di, dj, dk, g, l, dl, n, o j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, bb, bh, bk, bE, bH, bT, b0, b7, cf, ci, co, ct, cw, cE, cH
	_, _, _, _, _, _, _ = cK, cN, c0, c3, c7, c8, dd
	a1 = m.G0
	c = a1 - 496
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 44, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 48, 4)))
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a3, i(184), 4)))))
	if u(a4) < 10001 {
		goto k
	}
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if ad == ac {
		P = ac
		goto e
	}
	a5 = *I(p.Add(a, k[52]))
	ae = ad
	K = a5
	L = 9016
	N = 1
l:
	a0++
	if a0&4095 == 0 {
		base.SpinRelax()
	}
	a6 = 0
	a7 = i(*B(p.Add(a, k[53])))
	if a7 == a6 {
		goto m
	}
	A = 0
	O = ae
	ai = K
n:
	if u(O) <= u(N) {
		P = A
		goto e
	}
	if A == 0 {
		ae = O
		K = ai
		L = L + 9120
		N = N + 1
		goto l
	}
	P = A
e:
	if P != 0 {
		r = 45
		goto c
	}
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if aj&64 == 0 {
		goto o
	}
	be = Fn57012(m, 0, ab, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	r = be
c:
	m.G0 = c + 496
	return r
m:
	z = K + L
	a8 = 0
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z+-64, i(0), 4)))))
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4)))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[54]))), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[55]))), 0, 4)))
	if u(af) < u(ag) {
		goto p
	}
	ah = ag
q:
	bb = 0
	bc = *I(p.Add(a, k[56]))
	bd = *I(p.Add(a, k[52]))
	A = base.B2i32(u(a9+ba) < u(i(u(ah)>>2)))
	O = bc
	ai = bd
	goto n
p:
	ah = af
	goto q
o:
	if aj&4096 == 0 {
		goto r
	}
	if l6&1535 != 0 {
		goto s
	}
	C = Fn52838(m, c+80, 1, 12851)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 11150416
	bh = Fn9639(m, C+4, 427629, 37)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto t
	}
	dd = Fn59015(m, C)
	a = m.M
	de = m.ExcPending
	if de == 0 {
		r = 10
		goto c
	}
a:
	return 0
b:
	cS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if cS != 0 {
		goto u
	}
	cT = 0
	base.AtomicStore32_8(m, d, i(131197), cT)
u:
	cU = 0
	cV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if cV == cU {
		goto v
	}
	cW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if cW != -268435456 {
		goto w
	}
v:
	aX = 536870912
	cX = 0
	cY = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(aX)))
	if cY+aX <= cX {
		goto x
	}
	cZ = base.AtomicLoad32_8u(m, d, i(131196))
	if cZ != 1 {
		goto d
	}
	c0 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(131196), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	c1 = *I(p.Add(a, v(u(d))+v(k[57])))
	Fn57688(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	c4 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = c4 + 1
d:
	G = *I(p.Add(a, v(u(c))+484))
	if G == 0 {
		goto f
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	Fn59059(m, G)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if aY == 0 {
		goto f
	}
	aa = aY
y:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	Fn59057(m, G, aa)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if aZ != 0 {
		aa = aZ
		goto y
	}
f:
	db = *I(p.Add(a, v(u(c))+480))
	r = db
	goto c
r:
	cQ = Fn57011(m, 0, ab, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	r = cQ
	goto c
s:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 484, 4))) = 0
	*I(p.Add(a, v(u(c))+480)) = 10
	bn = *I(p.Add(a, v(u(l7))+44))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 48, 4)))
	*I(p.Add(a, v(u(c))+80)) = 100
	al = 9
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 131385, 1))))
	if bo != 0 {
		r = al
		goto c
	}
	bp = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if l1&(bp+-1)&-5 == 112 {
		r = al
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 492, 4))) = 987
	*I(p.Add(a, v(u(c))+488)) = 512284
	dg = *J(p.Add(a, v(u(c))+488))
	*J(p.Add(a, v(u(c))+32)) = dg
	e = d + 131192
	Fn58611(m, e, 0, c+32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	am = l1
	an = l3
z:
	br = *I(p.Add(a, v(u(l0))+16))
	D = Fn57011(m, 0, br, am, l2, an, l4, l5, l6, l7)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+480)) = D
	if u(D+-9) < 2 {
		goto g
	}
	if D == 21 {
		goto g
	}
	if D != 16 {
		goto b
	}
A:
	Fn57561(m, l8)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(c))+480))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 296, 4))) = bA
	Fn57889(m, l7)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 68, 4))) = 1
	bC = Fn58085(m, c+480, ak, l7, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto B
	}
	q = 0
	*I(p.Add(a, v(u(l7))+68)) = q
	Q = 1
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l8)), 544, 8))) = f
	au = l8 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l8)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 1128, 1))) = b(Q)
	*I(p.Add(a, v(u(l8))+1084)) = q
	*J(p.Add(a, v(u(l8))+1076)) = f
	av = l8 + 564
	*I(p.Add(a, v(u(l8))+548)) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+560)), 0, 4))) = q
	*I(p.Add(a, u(au))) = av
	bE = 556
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4)))))
	bG = bF + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4))), u(bG))
	*J(p.Add(a, u(l8))) = f
	aw = l8 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = f
	*I(p.Add(a, v(u(l8))+540)) = q
	*J(p.Add(a, v(u(l8))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+16)), 0, 4))) = q
	ax = l8 + 20
	*I(p.Add(a, v(u(l8))+4)) = ax
	*I(p.Add(a, u(aw))) = ax
	bH = 12
	bI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4)))))
	bJ = bI + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4))), u(bJ))
	*J(p.Add(a, v(u(l8))+1104)) = 12231
	*J(p.Add(a, v(u(l8))+1096)) = f
	*H(p.Add(a, v(u(l8))+1088)) = h(q)
	*B(p.Add(a, v(u(l8))+1090)) = b(q)
	*I(p.Add(a, v(u(l8))+1112)) = l8
	Fn57559(m, l8)
	a = m.M
	*I(p.Add(a, v(u(c))+492)) = 1014
	*I(p.Add(a, v(u(c))+488)) = 512284
	di = *J(p.Add(a, v(u(c))+488))
	*J(p.Add(a, v(u(c))+16)) = di
	Fn52839(m, d+131352, c+16)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = i(*B(p.Add(a, v(u(d))+v(k[58]))))
	if bL != 0 {
		goto h
	}
	ay = *I(p.Add(a, v(u(d))+v(k[59])))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if bM != bN {
		goto h
	}
	bO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(131352), 4))), u(bO))
	bP = base.AtomicLoad32_8u(m, d, i(131380))
	if bP != 1 {
		goto C
	}
	bQ = 0
	base.AtomicStore32_8(m, d, i(131380), bQ)
	bR = *I(p.Add(a, v(u(d))+v(k[60])))
	Fn57688(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	bU = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = bU + 1
C:
	*I(p.Add(a, v(u(c))+480)) = 1500
	goto b
t:
	bj = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = Fn59015(m, C)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
B:
	Z = 1
	x = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l8)), 544, 8))) = o
	aT = l8 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l8)), 1120, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 1128, 1))) = b(Z)
	*I(p.Add(a, v(u(l8))+1084)) = x
	*J(p.Add(a, v(u(l8))+1076)) = o
	aU = l8 + 564
	*I(p.Add(a, v(u(l8))+548)) = aU
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+560)), 0, 4))) = x
	*I(p.Add(a, u(aT))) = aU
	cK = 556
	cL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4)))))
	cM = cL + Z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4))), u(cM))
	*J(p.Add(a, u(l8))) = o
	aV = l8 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = o
	*I(p.Add(a, v(u(l8))+540)) = x
	*J(p.Add(a, v(u(l8))+532)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+16)), 0, 4))) = x
	aW = l8 + 20
	*I(p.Add(a, v(u(l8))+4)) = aW
	*I(p.Add(a, u(aV))) = aW
	cN = 12
	cO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4)))))
	cP = cO + Z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4))), u(cP))
	*J(p.Add(a, v(u(l8))+1104)) = 12231
	*J(p.Add(a, v(u(l8))+1096)) = o
	*H(p.Add(a, v(u(l8))+1088)) = h(x)
	*B(p.Add(a, v(u(l8))+1090)) = b(x)
	*I(p.Add(a, v(u(l8))+1112)) = l8
	Fn57559(m, l8)
	a = m.M
	goto b
D:
	Fn57561(m, l8)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Y = 1
	w = 0
	n = 0
	*J(p.Add(a, v(u(l8))+544)) = n
	aP = l8 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = n
	*J(p.Add(a, v(u(l8))+1120)) = n
	*B(p.Add(a, v(u(l8))+1128)) = b(Y)
	*I(p.Add(a, v(u(l8))+1084)) = w
	*J(p.Add(a, v(u(l8))+1076)) = n
	aQ = l8 + 564
	*I(p.Add(a, v(u(l8))+548)) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+560)), 0, 4))) = w
	*I(p.Add(a, u(aP))) = aQ
	cE = 556
	cF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4)))))
	cG = cF + Y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4))), u(cG))
	*J(p.Add(a, u(l8))) = n
	aR = l8 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = n
	*I(p.Add(a, v(u(l8))+540)) = w
	*J(p.Add(a, v(u(l8))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+16)), 0, 4))) = w
	aS = l8 + 20
	*I(p.Add(a, v(u(l8))+4)) = aS
	*I(p.Add(a, u(aR))) = aS
	cH = 12
	cI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4)))))
	cJ = cI + Y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4))), u(cJ))
	*J(p.Add(a, v(u(l8))+1104)) = 12231
	*J(p.Add(a, v(u(l8))+1096)) = n
	*H(p.Add(a, v(u(l8))+1088)) = h(w)
	*B(p.Add(a, v(u(l8))+1090)) = b(w)
	*I(p.Add(a, v(u(l8))+1112)) = l8
	Fn57559(m, l8)
	a = m.M
	*I(p.Add(a, v(u(c))+480)) = 1500
	goto b
g:
	ao = *I(p.Add(a, v(u(d))+v(k[59])))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if ap == aq {
		goto i
	}
	ar = c + 80
	y = ap
E:
	*I(p.Add(a, v(u(c))+44)) = 1088
	*I(p.Add(a, v(u(c))+40)) = 512284
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	dh = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = dh
	as = Fn59087(m, bt, l2, ar, -1, c+24, c+484)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, u(y)))
	E = Fn57011(m, 0, d+131080, bv, l2, as, l4, l5, l6, l7)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+480)) = E
	if u(E+-9) < 2 {
		goto F
	}
	if E == 21 {
		goto j
	}
	if E == 16 {
		goto A
	}
	goto b
i:
	by = 1
	*B(p.Add(a, v(u(d))+v(k[61]))) = b(by)
	goto b
j:
	at = y + 8
	if at != aq {
		ar = as
		y = at
		goto E
	}
	goto i
F:
	bx = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 1))) = b(bx)
	goto j
h:
	bV = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(131352), 4))), u(bV))
	bW = base.AtomicLoad32_8u(m, d, i(131380))
	if bW != 1 {
		goto G
	}
	bX = 0
	base.AtomicStore32_8(m, d, i(131380), bX)
	bY = *I(p.Add(a, v(u(d))+v(k[60])))
	Fn57688(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 0
	b1 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[34])) = b1 + 1
G:
	b2 = *I(p.Add(a, v(u(l0))+16))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 184, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	b4 = *I(p.Add(a, v(u(l2))+24))
	*I(p.Add(a, v(u(c))+72)) = b4
	az = 24
	aA = 65280
	aB = 8
	*I(p.Add(a, v(u(c))+76)) = F<<(uint(az)%32) | F&aA<<(uint(aB)%32) | (i(u(F)>>(uint(aB)%32))&aA | i(u(F)>>(uint(az)%32)))
	b5 = *I(p.Add(a, v(u(l2))+20))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 48, 4)))
	aC = i(u(b6)>>1) & 15
	if aC != 0 {
		goto H
	}
	dj = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+64)) = dj
I:
	*I(p.Add(a, v(u(c))+60)) = 1027
	*I(p.Add(a, v(u(c))+56)) = 512284
	dk = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = dk
	S = 0
	aF = Fn53750(m, c+72, c+64, 2, S, S, c+8, l8, S)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = i(*B(p.Add(a, v(u(d))+v(k[58]))))
	if cd != 0 {
		goto J
	}
	Fn57561(m, l8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	T = 1
	s = 0
	g = 0
	*J(p.Add(a, v(u(l8))+544)) = g
	aG = l8 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = g
	*J(p.Add(a, v(u(l8))+1120)) = g
	*B(p.Add(a, v(u(l8))+1128)) = b(T)
	*I(p.Add(a, v(u(l8))+1084)) = s
	*J(p.Add(a, v(u(l8))+1076)) = g
	aH = l8 + 564
	*I(p.Add(a, v(u(l8))+548)) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+560)), 0, 4))) = s
	*I(p.Add(a, u(aG))) = aH
	cf = 556
	cg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4)))))
	ch = cg + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4))), u(ch))
	*J(p.Add(a, u(l8))) = g
	aI = l8 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = g
	*I(p.Add(a, v(u(l8))+540)) = s
	*J(p.Add(a, v(u(l8))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+16)), 0, 4))) = s
	aJ = l8 + 20
	*I(p.Add(a, v(u(l8))+4)) = aJ
	*I(p.Add(a, u(aI))) = aJ
	ci = 12
	cj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4)))))
	ck = cj + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4))), u(ck))
	*J(p.Add(a, v(u(l8))+1104)) = 12231
	*J(p.Add(a, v(u(l8))+1096)) = g
	*H(p.Add(a, v(u(l8))+1088)) = h(s)
	*B(p.Add(a, v(u(l8))+1090)) = b(s)
	*I(p.Add(a, v(u(l8))+1112)) = l8
	Fn57559(m, l8)
	a = m.M
	*I(p.Add(a, v(u(c))+480)) = 1500
	goto b
H:
	*I(p.Add(a, v(u(c))+64)) = i(512) << (uint(aC) % 32) & 130048
	b7 = 0
	b8 = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aD = (b8 | b9<<16) & 131071
	if aD != 0 {
		goto K
	}
	R = 147456
L:
	*H(p.Add(a, v(u(c))+68)) = h(R)
	ca = i(*B(p.Add(a, v(u(c))+70)))
	aE = 16
	cb = i(u(ca<<(uint(aE)%32)&16515072|R) >> (uint(aE) % 32))
	*B(p.Add(a, v(u(c))+70)) = b(cb)
	goto I
K:
	R = aD | 131072
	goto L
J:
	aK = *I(p.Add(a, v(u(d))+v(k[59])))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4))) = cl
	V = *I(p.Add(a, v(u(l0))+76))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 928, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 932, 4)))
	co = Fn54403(m, aF, l2, cm, cn, l0+4, V)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 184, 4)))
	cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(cq)), 64, 2))))
	if cr == 0 {
		goto M
	}
	Fn57561(m, l8)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	W = 1
	t = 0
	l = 0
	*J(p.Add(a, v(u(l8))+544)) = l
	aL = l8 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = l
	*J(p.Add(a, v(u(l8))+1120)) = l
	*B(p.Add(a, v(u(l8))+1128)) = b(W)
	*I(p.Add(a, v(u(l8))+1084)) = t
	*J(p.Add(a, v(u(l8))+1076)) = l
	aM = l8 + 564
	*I(p.Add(a, v(u(l8))+548)) = aM
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+560)), 0, 4))) = t
	*I(p.Add(a, u(aL))) = aM
	ct = 556
	cu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4)))))
	cv = cu + W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(556), 4))), u(cv))
	*J(p.Add(a, u(l8))) = l
	aN = l8 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = l
	*I(p.Add(a, v(u(l8))+540)) = t
	*J(p.Add(a, v(u(l8))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+16)), 0, 4))) = t
	aO = l8 + 20
	*I(p.Add(a, v(u(l8))+4)) = aO
	*I(p.Add(a, u(aN))) = aO
	cw = 12
	cx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4)))))
	cy = cx + W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l8, i(12), 4))), u(cy))
	*J(p.Add(a, v(u(l8))+1104)) = 12231
	*J(p.Add(a, v(u(l8))+1096)) = l
	*H(p.Add(a, v(u(l8))+1088)) = h(t)
	*B(p.Add(a, v(u(l8))+1090)) = b(t)
	*I(p.Add(a, v(u(l8))+1112)) = l8
	Fn57559(m, l8)
	a = m.M
	*I(p.Add(a, v(u(c))+480)) = 1500
	goto b
M:
	*I(p.Add(a, v(u(c))+52)) = 1063
	*I(p.Add(a, v(u(c))+48)) = 512284
	X = *I(p.Add(a, v(u(l0))+8))
	dl = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, u(c))) = dl
	cz = Fn59087(m, X, l2, c+80, -1, c, c+484)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *I(p.Add(a, k[36]))
	if X&(cB+-1)&-5 == 112 {
		goto N
	}
	cC = i(*B(p.Add(a, v(u(d))+v(k[58]))))
	if cC != 0 {
		am = X
		an = cz
		goto z
	}
N:
	goto D
x:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	c5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if c5 == -536870912 {
		goto O
	}
	c6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if c6 != -805306368 {
		goto P
	}
O:
	c7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(536870912))))
	goto d
P:
	c8 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(1))))
	goto d
}
func Fn59530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, a1, b, a2, B, S, d, a3, c, aj, ak, a4, a5, al, g, T i
	var am, a6, an, a7, a8, q, a9, C, U, ao, ba, V, D, ap, bb, r i
	var bc, aq, W, bd, k, be, ar, as, E, bf, bg, bh, bi, bj, bk, bl i
	var bm, X, bn, bo, at, F, Y, Z, l, bp, bq, br, au, av, bs, bt i
	var aw, s, bu, bv, bw, bx, ax, by, bz, G, ay, bA, J, bB, aa, az i
	var bC, bD, bE, bF, bG, bH, bI, aA, t, K, bJ, bK, bL, aB, aC, bM i
	var bN, aD, w, bO, bP, bQ, bR, bS, aE, bT, bU, bV, bW, bX, bY, aF i
	var n, L, bZ, b0, b1, aG, aH, b2, b3, aI, x, b4, b5, b6, b7, b8 i
	var aJ, b9, ca, o, y, aK, ab, aL, aM, aN, ac, cb, N, O, ad, aO i
	var e, aP, aQ, aR, aS, aT, aU, P, z, ae, aV, af, aW, aX, ag, cc i
	var ah, ai, Q, A, aY, aZ, a0, f, cd i
	var ce j
	R = 0
	a1 = m.G0
	b = a1 - 16
	m.G0 = b
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if R < a2 {
		f = R
		goto b
	}
	B = l0 + 24
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(B+S<<2)), 0, 4)))
	if d == 0 {
		f = R
		goto b
	}
	a3 = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 148, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if d <= aj {
		goto i
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if d <= ak {
		goto j
	}
i:
	*I(p.Add(a, v(u(c))+24)) = -1
k:
	W = d
l:
	if 31 <= W {
		goto m
	}
	ar = 0
n:
	at = ar
	F = 0
	Y = 0
o:
	if d <= F {
		W = at
		goto l
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 796, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = Y
	l = l0 + 792
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 800, 4)))
	if Z < bp {
		av = Z
		goto p
	}
	bq = Fn60648(m, l, 1, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+796))
	if bq == 0 {
		s = au
		goto q
	}
	av = au
p:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+av<<2)), 0, 4))) = F
	bt = *I(p.Add(a, v(u(l0))+796))
	aw = bt + 1
	*I(p.Add(a, v(u(l0))+796)) = aw
	s = aw
q:
	if s < -1 {
		goto r
	}
	bu = *I(p.Add(a, v(u(l0))+800))
	if s < bu {
		ax = s
		goto s
	}
r:
	bv = Fn60648(m, l, s+1, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto t
	}
	bx = *I(p.Add(a, v(u(l0))+796))
	ax = bx
s:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(by+ax<<2)), 0, 4))) = Y
	bz = *I(p.Add(a, v(u(l0))+796))
	*I(p.Add(a, v(u(l0))+796)) = bz + 1
t:
	G = F
u:
	ay = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 136, 4))) = G
	bA = *I(p.Add(a, v(u(b))+8))
	J = Fn59511(m, ay)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = J
	aa = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 140, 4)))
	*I(p.Add(a, v(u(b))+8)) = az
	if J == -1 {
		goto v
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4)))
	if bC != 0 {
		goto w
	}
	n = J
x:
	if d <= n {
		o = n
		goto c
	}
	L = *I(p.Add(a, v(u(l0))+796))
	if L < -1 {
		goto y
	}
	bZ = *I(p.Add(a, v(u(l0))+800))
	if L < bZ {
		aH = L
		goto z
	}
y:
	b0 = Fn60648(m, l, L+1, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l0))+796))
	if b0 == 0 {
		x = aG
		goto A
	}
	aH = aG
z:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b2+aH<<2)), 0, 4))) = n
	b3 = *I(p.Add(a, v(u(l0))+796))
	aI = b3 + 1
	*I(p.Add(a, v(u(l0))+796)) = aI
	x = aI
A:
	b4 = *I(p.Add(a, v(u(b))+8))
	if x < -1 {
		goto B
	}
	b5 = *I(p.Add(a, v(u(l0))+800))
	if x < b5 {
		aJ = x
		goto C
	}
B:
	b6 = Fn60648(m, l, x+1, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		o = n
		goto c
	}
	b8 = *I(p.Add(a, v(u(l0))+796))
	aJ = b8
C:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b9+aJ<<2)), 0, 4))) = b4
	ca = *I(p.Add(a, v(u(l0))+796))
	*I(p.Add(a, v(u(l0))+796)) = ca + 1
	o = n
c:
	if o < d {
		G = o
		goto u
	}
v:
	y = *I(p.Add(a, v(u(l0))+796))
	if y != 0 {
		goto D
	}
	f = 0
b:
	m.G0 = b + 16
	return f
E:
	Fn9185(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if d == ak {
		goto F
	}
	a4 = *I(p.Add(a, v(u(c))+24))
	g = a4
G:
	if g < 1 {
		goto H
	}
	T = *I(p.Add(a, v(u(c))+8))
	if T <= g {
		q = T
		goto d
	}
	am = *I(p.Add(a, v(u(c))+20))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(am+g<<2)), 0, 4)))
	if a6 != d {
		q = T
		goto d
	}
	an = g + -1
	*I(p.Add(a, v(u(c))+24)) = an
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(am+an<<2)), 0, 4)))
	D = a7
I:
	if D == aj {
		goto J
	}
	ap = 40
K:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 4)))
	r = (S + -1) & 127
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r != bc {
		goto L
	}
	*I(p.Add(a, v(u(l0))+12)) = (S + 126) & 127
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = r
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l0))+16)) = D
	aq = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+r<<(uint(aq)%32))), 536, 2))) = h(bb)
	*I(p.Add(a, base.MemoryEA(m, v(u(B+r<<2)), 0, 4))) = D
	f = aq
	goto b
F:
	a5 = *I(p.Add(a, v(u(c))+8))
	al = a5 + -1
	*I(p.Add(a, v(u(c))+24)) = al
	g = al
	goto G
M:
	*I(p.Add(a, v(u(c))+24)) = -1
	goto k
d:
	a9 = *I(p.Add(a, v(u(c))+20))
	C = q
	U = q<<2 + a9 + -4
N:
	ao = C + -1
	*I(p.Add(a, v(u(c))+24)) = ao
	if C < 1 {
		goto E
	}
	if q < C {
		V = 0
		goto O
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = ba
O:
	if d <= V {
		C = ao
		U = U + -4
		goto N
	}
	D = V
	goto I
H:
	if g == 0 {
		goto M
	}
	a8 = *I(p.Add(a, v(u(c))+8))
	q = a8
	goto d
J:
	ap = 36
	goto K
P:
	as = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 136, 4))) = k
	E = Fn59511(m, as)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if k+4 < E {
		X = E
		goto e
	}
	bg = *I(p.Add(a, v(u(l0))+4))
	Fn60583(m, bg+16, base.I64_extend_i32_s(E))
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(l0))+4))
	ce = Fn60584(m, bi+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ce != base.I64_extend_i32_s(k) {
		X = E
		goto e
	}
	bk = *I(p.Add(a, v(u(l0))+4))
	bl = Fn59511(m, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	X = bl
e:
	bn = *I(p.Add(a, v(u(l0))+4))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 140, 4)))
	at = k
	F = X
	Y = bo
	goto o
m:
	bd = *I(p.Add(a, v(u(l0))+4))
	k = Fn59512(m, bd, W+-30)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if 2 <= u(k+1) {
		goto P
	}
	ar = k
	goto n
a:
	return 0
w:
	bD = *I(p.Add(a, v(u(aa))+148))
	Fn59522(m, bD, G, J, bA, az)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(l0))+4))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 148, 4)))
	bH = Fn59521(m, bG, G, b+12, b+8)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(b))+12))
	if bH == 0 {
		n = aA
		goto x
	}
	t = aA
Q:
	if d <= t {
		o = t
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+796))
	if K < -1 {
		goto R
	}
	bJ = *I(p.Add(a, v(u(l0))+800))
	if K < bJ {
		aC = K
		goto S
	}
R:
	bK = Fn60648(m, l, K+1, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+796))
	if bK == 0 {
		w = aB
		goto T
	}
	aC = aB
S:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bM+aC<<2)), 0, 4))) = t
	bN = *I(p.Add(a, v(u(l0))+796))
	aD = bN + 1
	*I(p.Add(a, v(u(l0))+796)) = aD
	w = aD
T:
	bO = *I(p.Add(a, v(u(b))+8))
	if w < -1 {
		goto U
	}
	bP = *I(p.Add(a, v(u(l0))+800))
	if w < bP {
		aE = w
		goto V
	}
U:
	bQ = Fn60648(m, l, w+1, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto W
	}
	bS = *I(p.Add(a, v(u(l0))+796))
	aE = bS
V:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bT+aE<<2)), 0, 4))) = bO
	bU = *I(p.Add(a, v(u(l0))+796))
	*I(p.Add(a, v(u(l0))+796)) = bU + 1
W:
	bV = *I(p.Add(a, v(u(l0))+4))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 148, 4)))
	bX = Fn59521(m, bW, t, b+12, b+8)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(b))+12))
	if bX != 0 {
		t = aF
		goto Q
	}
	o = aF
	goto c
D:
	if 1 <= y {
		goto X
	}
	aK = 0
	N = aK
	O = y
	ad = aK
f:
	aO = *I(p.Add(a, v(u(l0))+8))
	e = (aO + -1) & 127
	aP = *I(p.Add(a, v(u(l0))+12))
	if e != aP {
		aR = aP
		goto Y
	}
	aQ = (aO + 126) & 127
	*I(p.Add(a, v(u(l0))+12)) = aQ
	aR = aQ
Y:
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+16)) = N
	aS = 1
	aT = l0 + 536
	*H(p.Add(a, base.MemoryEA(m, v(u(aT+e<<(uint(aS)%32))), 0, 2))) = h(ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(B+e<<2)), 0, 4))) = N
	if O == 0 {
		f = aS
		goto b
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 4)))
	P = aR
	z = O
	ae = e
Z:
	if 1 <= z {
		goto aa
	}
	aV = 0
	ah = aV
	ai = aV
	Q = z
g:
	A = (ae + -1) & 127
	if A != P {
		aZ = P
		goto h
	}
	if e != P {
		goto ab
	}
	f = 1
	goto b
X:
	ab = y + -1
	*I(p.Add(a, v(u(l0))+796)) = ab
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+ab<<2)), 0, 4)))
	if ab == 0 {
		aN = 0
		N = aN
		O = aN
		ad = aM
		goto f
	}
	ac = y + -2
	*I(p.Add(a, v(u(l0))+796)) = ac
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aL+ac<<2)), 0, 4)))
	N = cb
	O = ac
	ad = aM
	goto f
ac:
	f = a0
	goto b
aa:
	af = z + -1
	*I(p.Add(a, v(u(l0))+796)) = af
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU+af<<2)), 0, 4)))
	if af == 0 {
		aX = 0
		ah = aW
		ai = aX
		Q = aX
		goto g
	}
	ag = z + -2
	*I(p.Add(a, v(u(l0))+796)) = ag
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aU+ag<<2)), 0, 4)))
	ah = aW
	ai = cc
	Q = ag
	goto g
h:
	*I(p.Add(a, v(u(l0))+8)) = A
	a0 = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(aT+A<<(uint(a0)%32))), 0, 2))) = h(ah)
	*I(p.Add(a, base.MemoryEA(m, v(u(B+A<<2)), 0, 4))) = ai
	if Q != 0 {
		P = aZ
		z = Q
		ae = A
		goto Z
	}
	goto ac
ab:
	aY = (ae + 126) & 127
	*I(p.Add(a, v(u(l0))+12)) = aY
	aZ = aY
	goto h
}
func Fn60779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, l, az, R, bE, aA, bF, aB, bG, bH, bI, aC, S, aD, bJ i
	var bK, aE, t, bL, bM, bN, aF, T, V, d, aG, aH, aI, w, W, bO i
	var aJ, g, C, aK, aL, X, aM, bP, aN, aO, aP, bQ, aQ, D, q, Y i
	var bR, aR, bS, bT, bU, aS, bV, aT, bW, aU, bX, bY, bZ, aV, b0, aW i
	var x, aX, aY, Z, aZ, a0, a1, a2, aa, a3, y, ab, a4, a5, a6, a7 i
	var c, b1, a8, a9, ac, ad, ae, ba, bb, af, ag, b2, bc, b3, ah, E i
	var ai, b4, aj, bd, F, be, n, b5, o, bf, bg, b6, b7, bh, b8, bi i
	var bj, bk, b9, bl, ca, bm, G, K, ak, e, al, bn, cb, bo, cc, cd i
	var L, ce, am, bp, cf, an, ao, ap, bq, br, aq, ar, cg, bs, ch, as i
	var N, at, ci, au, bt, bu, bv, bw, cj, ck, bx, by, cl, z, cm, cn i
	var co, bz, cp, cq, cr, cs, f, bA, ct, cu, O, av, cv, A, cw, P i
	var aw, cx, cy, Q, cz, cA, cB, cC, bB i
	var ax, cD, cE, bC, cF, ay, cG, cH, bD, cI, cJ j
	_, _, _, _, _, _, _, _ = bH, b6, cm, cr, ct, cu, cv, cC
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	R = *I(p.Add(a, u(l1)))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 49, 1))))
	if bE != 0 {
		goto b
	}
	aA = 18400760
	bF = i(*B(p.Add(a, base.MemoryEA(m, 18400760, 0, 1))))
	if bF&15 != 0 {
		goto n
	}
	aB = 0
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aA, i(4), 4))), base.Ui32(aB), base.Ui32(i(10))))
	if bG == aB {
		goto o
	}
n:
	bH = Fn9547(m, aA, 0)
	a = m.M
o:
	bI = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18527560, 4)))
	if aC == bI {
		goto e
	}
	S = aC
p:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 164, 4)))
	bK = Fn9471(m, l0, bJ)
	a = m.M
	if bK == 0 {
		goto q
	}
	aE = *I(p.Add(a, v(u(S))+4))
	if aE == 0 {
		goto e
	}
	S = aE
	goto p
f:
	return bB
g:
	cz = i(*B(p.Add(a, v(u(l1))+49)))
	if cz != 0 {
		goto r
	}
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
	if cA != 1 {
		goto s
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 156, 4)))
	*I(p.Add(a, v(u(Q))+156)) = cB + 1
s:
	cC = Fn9550(m, 18400760)
	a = m.M
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Q
	bB = 0
	goto f
t:
	cy = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(cy)
	Q = t
	goto g
b:
	bN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bN)
	if l != 0 {
		goto u
	}
	aF = 0
	a5 = aF
	a6 = aF
v:
	a7 = l * 480
	c = Fn52206(m, a7+a5+312, 32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = 1
	a8 = c + 312
	*I(p.Add(a, v(u(c))+80)) = a8
	a9 = 4
	if u(a9) < u(az) {
		goto x
	}
	ac = a9
y:
	if u(r) < u(s) {
		goto z
	}
	ad = r
A:
	ae = 10
	ba = base.I32_div_u_s(ad, ae)
	if u(ae) < u(ba) {
		goto B
	}
	bb = ae
C:
	if ad != 0 {
		goto D
	}
	af = 100
E:
	ag = (ac + 4) & -4
	b2 = *I(p.Add(a, base.MemoryEA(m, 0, 14844656, 4)))
	bc = b2 + -2048
	if v(base.I64_extend_i32_u(af)*base.I64_extend_i32_u(ag)) <= v(base.I64_extend_i32_u(bc)) {
		ah = af
		goto F
	}
	b3 = base.I32_div_u_s(bc, ag)
	ah = b3 + 1
F:
	*I(p.Add(a, v(u(c))+76)) = 0
	*I(p.Add(a, v(u(c))+72)) = ag
	*I(p.Add(a, v(u(c))+68)) = ah
	E = c + 8
	ai = 0
G:
	switch ai {
	case 0:
		aj = 1
		goto h
	case 1:
		goto H
	default:
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(E+-12)), 0, 4)))
	aj = b4 << 7
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = aj
	bd = ai + 1
	if bd != 5 {
		E = E + 12
		ai = bd
		goto G
	}
	if l == 0 {
		goto I
	}
	F = 0
	be = l
J:
	n = R + F
	b5 = *I(p.Add(a, v(u(c))+80))
	o = b5 + F
	base.MemoryCopy(m, o, n, i(112))
	bf = 112
	base.MemoryCopy(m, o+bf, n+bf, i(300))
	bg = 412
	b6 = Fn15824(m, o+bg, n+bg)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	bh = 460
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(n+bh)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+bh)), 0, 4))) = b8
	bi = 452
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(n+bi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+bi)), 0, 8))) = cD
	bj = 464
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(n+bj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+bj)), 0, 8))) = cE
	bk = 472
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(n+bk)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+bk)), 0, 4))) = b9
	bl = be + -1
	if bl != 0 {
		F = F + 480
		be = bl
		goto J
	}
	ca = *I(p.Add(a, v(u(c))+80))
	bm = 0
	G = a8 + a7
	K = bm
	ak = bm
K:
	e = ca + K
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = G
	al = R + K
	bn = al + 4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	bo = cb * 28
	if bo == 0 {
		goto L
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(al+16)), 0, 4)))
	base.MemoryCopy(m, G, cc, bo)
L:
	cd = *I(p.Add(a, u(bn)))
	L = G + cd*28
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(al+12)), 0, 1))))
	if ce != 1 {
		goto M
	}
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 2))) = h(am)
	*I(p.Add(a, v(u(L))+14)) = 262144
	*I(p.Add(a, base.MemoryEA(m, v(u(e+404)), 0, 4))) = 25134
	bp = e + 116
	*I(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 4))) = bp
	*J(p.Add(a, base.MemoryEA(m, v(u(e+392)), 0, 8))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(e+400)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(e+408)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(e+124)), 0, 4))) = -2147483648
	bC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+456)), 0, 8))) = bC
	*J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8))) = bC
	cf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e+452)), 0, 1))) = b(cf)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 8))) = 12
	bu = L + 28
	bv = 25136
	bw = 25135
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+464)), 0, 4))) = bw
	*I(p.Add(a, base.MemoryEA(m, v(u(e+468)), 0, 4))) = bv
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if cj&16 == 0 {
		goto i
	}
	ck = i(*B(p.Add(a, v(u(l1))+48)))
	if ck != 1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = ak + 1
i:
	bx = ak + 1
	if l != bx {
		G = bu
		K = K + 480
		ak = bx
		goto K
	}
I:
	*I(p.Add(a, v(u(c))+88)) = r
	*I(p.Add(a, v(u(c))+84)) = s
	cF = *J(p.Add(a, v(u(l1))+32))
	ay = 0
	*J(p.Add(a, v(u(c))+96)) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ay
	*J(p.Add(a, v(u(c))+112)) = cF
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = a6
	*I(p.Add(a, v(u(c))+144)) = l
	*I(p.Add(a, v(u(c))+128)) = 1
	by = 0
	*I(p.Add(a, v(u(c))+140)) = by
	cG = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 8))) = cG
	cH = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = cH
	cl = m.G0
	z = cl - 16
	m.G0 = z
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = ay
	bD = 1000000000
	cm = Fn9115(m, by, bD, z+8)
	a = m.M
	cI = *J(p.Add(a, v(u(z))+8))
	cJ = base.I64_div_u_s(cI, bD)
	m.G0 = z + 16
	*J(p.Add(a, v(u(c))+168)) = base.I64_extend32_s(cJ)
	cn = 0
	co = *I(p.Add(a, base.MemoryEA(m, 0, 18527564, 4)))
	bz = Fn52209(m, co, l0, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+164)) = bz
	if bz != 0 {
		goto O
	}
	Fn9058(m, c)
	a = m.M
w:
	cq = i(*B(p.Add(a, v(u(l1))+49)))
	if cq != 0 {
		bB = 1
		goto f
	}
	cr = Fn9550(m, 18400760)
	a = m.M
	return 1
j:
	if t == 0 {
		goto b
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 156, 4)))
	if bL != 0 {
		goto t
	}
	Fn60780(m, t)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
e:
	t = 0
	goto j
q:
	t = aD
	goto j
a:
	return 0
u:
	T = 0
	V = T
	d = R
	aG = T
	aH = T
P:
	base.MemoryFill(m, d+20, i(0), i(80))
	base.MemoryFill(m, d+112, i(0), i(344))
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 432, 8))) = ax
	*J(p.Add(a, v(u(d))+424)) = 2199023256064
	aI = 18399584
	*I(p.Add(a, v(u(d))+420)) = aI
	*I(p.Add(a, v(u(d))+416)) = aI
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+440)), 0, 1))) = b(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 8))) = ax
	*J(p.Add(a, v(u(d))+444)) = ax
	*B(p.Add(a, base.MemoryEA(m, v(u(d+452)), 0, 1))) = b(w)
	W = *I(p.Add(a, v(u(d))+4))
	if W == w {
		aY = w
		Z = w
		goto Q
	}
	bO = *I(p.Add(a, v(u(d))+16))
	aJ = 0
	g = bO + 22
	C = aJ
	aK = aJ
	aL = W
R:
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-6)), 0, 2))))
	aM = aK + X
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-1)), 0, 1))))
	if bP == 0 {
		D = C
		q = aM
		goto k
	}
	aN = *I(p.Add(a, u(d)))
	if aN&2048 != 0 {
		goto S
	}
	*I(p.Add(a, u(d))) = aN | 64
S:
	aO = 1
	aP = aM + aO
	bQ = i(*B(p.Add(a, v(u(d))+12)))
	if bQ != aO {
		D = C
		q = aP
		goto k
	}
	aQ = C + 1
	*I(p.Add(a, v(u(d))+392)) = aQ
	D = aQ
	q = aP
k:
	Y = g + -2
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	switch bR + -3 {
	case 0, 1, 2, 3, 5, 6, 7, 8, 9, 10, 11:
		goto T
	default:
		x = q
	case 12:
		goto l
	case 13:
		goto U
	case 14, 15:
		goto V
	}
c:
	aX = aL + -1
	if aX != 0 {
		g = g + 28
		C = D
		aK = x
		aL = aX
		goto R
	}
	aY = D
	Z = x
Q:
	*I(p.Add(a, v(u(d))+8)) = Z
	aZ = i(*B(p.Add(a, v(u(d))+12)))
	if aZ == 1 {
		goto W
	}
	a0 = 0
X:
	a1 = Z + aY + a0
	a2 = W + aH
	if aZ != 1 {
		y = a2
		goto d
	}
	aa = a2 + 1
	a3 = *I(p.Add(a, u(d)))
	if a3&8 == 0 {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 4))) = 25131
	y = aa
d:
	if u(V) < u(a1) {
		goto Z
	}
	ab = V
aa:
	a4 = aG + 1
	if a4 != l {
		V = ab
		d = d + 480
		aG = a4
		aH = y
		goto P
	}
	a5 = y * 28
	a6 = ab
	goto v
V:
	bX = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(bX)
	bY = 15
	*B(p.Add(a, u(Y))) = b(bY)
	bZ = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = bZ | 8
	if u(X) < 255 {
		goto ab
	}
	aV = 3
ac:
	b0 = i(*B(p.Add(a, v(u(d))+12)))
	if b0 == 1 {
		goto ad
	}
	aW = 2
ae:
	x = aW + q
	goto c
l:
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(aS)
	bV = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = bV | 8
	if u(X) < 255 {
		goto af
	}
	aT = 3
ag:
	bW = i(*B(p.Add(a, v(u(d))+12)))
	if bW == 1 {
		goto ah
	}
	aU = 2
ai:
	x = aU + q
	goto c
U:
	bU = 15
	*B(p.Add(a, u(Y))) = b(bU)
	goto l
T:
	aR = g + -8
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 2))))
	bT = bS | 64
	*H(p.Add(a, u(aR))) = h(bT)
	x = q
	goto c
af:
	aT = aS
	goto ag
ah:
	aU = aT
	goto ai
ab:
	aV = 1
	goto ac
ad:
	aW = aV
	goto ae
W:
	a0 = 4
	goto X
Y:
	if a3&64 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 4))) = 25132
		y = aa
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 4))) = 25133
	y = aa
	goto d
Z:
	ab = a1
	goto aa
O:
	cs = i(*B(p.Add(a, v(u(l1))+49)))
	if cs != 0 {
		goto aj
	}
	f = c + 176
	base.MemoryFill(m, f, i(0), i(100))
	bA = 0
	ct = Fn9545(m, c+188, bA)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4))) = c + 240
	*I(p.Add(a, v(u(f))+60)) = c + 232
	*I(p.Add(a, v(u(f))+44)) = c + 216
	*I(p.Add(a, v(u(f))+52)) = c + 224
	cu = Fn9546(m, 18400844)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = f
	O = *I(p.Add(a, k[62]))
	if O == bA {
		goto ak
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if av == 0 {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = f
al:
	*I(p.Add(a, u(f))) = av
	*I(p.Add(a, u(O))) = f
am:
	*I(p.Add(a, k[62])) = f
	*I(p.Add(a, v(u(f))+4)) = O
	cv = Fn9550(m, 18400844)
	a = m.M
	*I(p.Add(a, v(u(c))+288)) = c
	A = c + 280
	cw = 0
	P = *I(p.Add(a, k[63]))
	if P == cw {
		goto an
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aw == 0 {
		goto ao
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = A
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = aw
	*I(p.Add(a, u(P))) = A
ap:
	*I(p.Add(a, k[63])) = A
	*I(p.Add(a, v(u(c))+284)) = P
aj:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 50, 1))))
	*B(p.Add(a, v(u(c))+276)) = b(cx)
	Q = c
	goto g
x:
	ac = az
	goto y
z:
	ad = s
	goto A
B:
	bb = ba
	goto C
D:
	af = bb
	goto E
H:
	aj = ah
	goto h
M:
	an = e + 20
	if u(r) < u(s) {
		goto aq
	}
	ao = r
ar:
	ap = 10
	bq = base.I32_div_u_s(ao, ap)
	if u(ap) < u(bq) {
		goto as
	}
	br = ap
at:
	if ao != 0 {
		goto au
	}
	aq = 100
av:
	ar = 12
	cg = *I(p.Add(a, k[64]))
	bs = cg + -2048
	if v(base.I64_extend_i32_u(aq)*base.I64_extend_i32_u(ar)) <= v(base.I64_extend_i32_u(bs)) {
		as = aq
		goto aw
	}
	ch = base.I32_div_u_s(bs, ar)
	as = ch + 1
aw:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 76, 4))) = 0
	*I(p.Add(a, v(u(an))+72)) = ar
	*I(p.Add(a, v(u(an))+68)) = as
	N = e + 28
	at = 0
ax:
	switch at {
	case 0:
		au = 1
		goto m
	case 1:
		goto ay
	default:
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(N+-12)), 0, 4)))
	au = ci << 7
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = au
	bt = at + 1
	if bt != 5 {
		N = N + 12
		at = bt
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = 0
	bu = L
	bv = 25138
	bw = 25137
	goto N
aq:
	ao = s
	goto ar
as:
	br = bq
	goto at
au:
	aq = br
	goto av
ay:
	au = as
	goto m
ak:
	*I(p.Add(a, u(f))) = 0
	goto am
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 0
	goto ap
}
func Fn60918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aq, c, F, G, l, H, K, n, ar, L, N, as, at, au, O, av i
	var aw, P, ax, ay, az, Q, d, aA, f, R, q, S, T, U, aB, aC i
	var aD, V, aE, aF, aG, aH, s, W, aI, aJ, aK, aL, r, t, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, e, a1, a2 i
	var a3, o, a4, a5, a6, a7, X, w, Y, h, a8, a9, ba, Z, aa, bb i
	var ab, x, ac, ad, ae, bc, af, y, ag, z, ah, ai, bd, aj, A, ak i
	var al, am, be, an, C, ao i
	var D, E, bf, g, ap, bg, bh j
	_, _ = aK, a5
	aq = m.G0
	c = aq - 768
	m.G0 = c
	base.MemoryFill(m, c+416, i(0), i(304))
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 1))) = b(F)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+756)), 0, 1))) = b(F)
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 8))) = D
	*J(p.Add(a, v(u(c))+728)) = 2199023256064
	G = 18399584
	*I(p.Add(a, v(u(c))+724)) = G
	*I(p.Add(a, v(u(c))+720)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 760, 8))) = D
	*J(p.Add(a, v(u(c))+748)) = D
	l = c + 64
	base.MemoryFill(m, l, i(0), i(304))
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+392)), 0, 1))) = b(H)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+404)), 0, 1))) = b(H)
	E = 0
	*J(p.Add(a, v(u(c))+384)) = E
	*J(p.Add(a, v(u(c))+376)) = 2199023256064
	K = 18399584
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = K
	*J(p.Add(a, v(u(c))+408)) = E
	*J(p.Add(a, v(u(c))+396)) = E
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	n = Fn61150(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = 0
	if n < L {
		z = L
		goto d
	}
	N = 0
	as = Fn61077(m, l0, N, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		z = N
		goto d
	}
	*I(p.Add(a, v(u(c))+52)) = n
	*I(p.Add(a, v(u(c))+48)) = l0
	au = *I(p.Add(a, v(u(l0))+168))
	O = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 324, 4)))
	*I(p.Add(a, v(u(c))+60)) = au + av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 412, 4)))
	P = aw + n*68
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	*I(p.Add(a, v(u(c))+56)) = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	Q = 0
	d = Fn60914(m, l0, n, Q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if d == 0 {
		h = Q
		goto b
	}
	base.MemoryFill(m, c+432, i(0), i(328))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 8))) = g
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+392)), 0, 1))) = b(f)
	*I(p.Add(a, v(u(c))+356)) = 25229
	*I(p.Add(a, v(u(c))+64)) = c + 68
	*I(p.Add(a, v(u(c))+352)) = f
	R = -2147483648
	*I(p.Add(a, v(u(c))+76)) = R
	*J(p.Add(a, v(u(c))+408)) = g
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+404)) = b(f)
	*J(p.Add(a, v(u(c))+344)) = 36
	*J(p.Add(a, v(u(c))+336)) = g
	*I(p.Add(a, v(u(c))+396)) = f
	ap = 35184372097024
	*J(p.Add(a, v(u(c))+376)) = ap
	q = 18399584
	*I(p.Add(a, v(u(c))+372)) = q
	*I(p.Add(a, v(u(c))+368)) = q
	*J(p.Add(a, v(u(c))+360)) = g
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18399624, 4)))
	*I(p.Add(a, v(u(c))+400)) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 1))) = b(f)
	*J(p.Add(a, v(u(c))+728)) = ap
	*J(p.Add(a, v(u(c))+760)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = f
	*I(p.Add(a, v(u(c))+416)) = c + 420
	*I(p.Add(a, v(u(c))+708)) = 25217
	*I(p.Add(a, v(u(c))+428)) = R
	*J(p.Add(a, v(u(c))+420)) = g
	*J(p.Add(a, v(u(c))+692)) = 85899345920
	*I(p.Add(a, v(u(c))+716)) = f
	*I(p.Add(a, v(u(c))+720)) = q
	*I(p.Add(a, v(u(c))+724)) = q
	*I(p.Add(a, v(u(c))+752)) = S
	T = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+712)) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = f
	*I(p.Add(a, v(u(d))+24)) = l3
	*I(p.Add(a, v(u(d))+20)) = l2
	*I(p.Add(a, v(u(d))+16)) = T
	*I(p.Add(a, v(u(d))+4)) = 25230
	*I(p.Add(a, u(d))) = 25231
	U = c + 716
	*I(p.Add(a, v(u(c))+16)) = U
	*I(p.Add(a, v(u(d))+12)) = c + 12
	*I(p.Add(a, v(u(c))+12)) = c + 416
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	V = 0
	if aC != 0 {
		h = V
		goto b
	}
	aE = *I(p.Add(a, v(u(c))+416))
	aF = Fn52318(m, c+416, aE, 25232, c+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		h = V
		goto b
	}
	if l4&4 == 0 {
		goto c
	}
	aH = 0
	s = *I(p.Add(a, k[65]))
	if s == aH {
		goto c
	}
	W = Fn52206(m, s<<2+4, 16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = W
	if W == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+36)) = 25233
	*J(p.Add(a, v(u(c))+16)) = 0
	*J(p.Add(a, v(u(c))+28)) = 4294967296
	*I(p.Add(a, v(u(c))+24)) = s
g:
	aJ = *I(p.Add(a, v(u(c))+64))
	aK = Fn52318(m, l, aJ, 25234, c+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	r = *I(p.Add(a, v(u(c))+12))
	t = *I(p.Add(a, v(u(c))+20))
	if t == 0 {
		goto h
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(r+t<<2)), 0, 4)))
	*I(p.Add(a, v(u(r))+4)) = aN
	*I(p.Add(a, v(u(c))+20)) = t + -1
	Fn60935(m, c+12, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	aP = *I(p.Add(a, v(u(l0))+204))
	aQ = m.T0[aP].(func(*base.Module, i, j, i) i)(m, l0, bg, l5)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto e
	}
	*I(p.Add(a, v(u(d))+28)) = 1
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	*I(p.Add(a, v(u(l0))+300)) = aS | 2
	aT = Fn60963(m, c+416, l0, n, l5, d, U)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto e
	}
	aV = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aV)
	a = m.M
f:
	h = 0
b:
	Fn52310(m, l, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn52310(m, c+416, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+224)) = bf
	z = h
d:
	ah = *I(p.Add(a, v(u(c))+364))
	if ah == 0 {
		goto i
	}
	ai = 0
	*I(p.Add(a, v(u(c))+364)) = ai
	bd = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+376)) = bd
	*I(p.Add(a, v(u(c))+388)) = ai
	aj = 18399584
	*I(p.Add(a, v(u(c))+372)) = aj
	*I(p.Add(a, v(u(c))+368)) = aj
	A = ah
j:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	if ak != 0 {
		A = ak
		goto j
	}
i:
	al = *I(p.Add(a, v(u(c))+716))
	if al == 0 {
		goto k
	}
	am = 0
	*I(p.Add(a, v(u(c))+716)) = am
	be = *I(p.Add(a, v(u(c))+732))
	*I(p.Add(a, v(u(c))+728)) = be
	*I(p.Add(a, v(u(c))+740)) = am
	an = 18399584
	*I(p.Add(a, v(u(c))+724)) = an
	*I(p.Add(a, v(u(c))+720)) = an
	C = al
l:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, C)
	a = m.M
	if ao != 0 {
		C = ao
		goto l
	}
k:
	m.G0 = c + 768
	return z
a:
	ba = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4)))
	if Z == 0 {
		goto m
	}
	aa = 0
	*I(p.Add(a, v(u(c))+364)) = aa
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4)))
	*I(p.Add(a, v(u(c))+376)) = bb
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = aa
	ab = 18399584
	*I(p.Add(a, v(u(c))+372)) = ab
	*I(p.Add(a, v(u(c))+368)) = ab
	x = Z
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	if ac != 0 {
		x = ac
		goto n
	}
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4)))
	if ad == 0 {
		goto o
	}
	ae = 0
	*I(p.Add(a, v(u(c))+716)) = ae
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	*I(p.Add(a, v(u(c))+728)) = bc
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 740, 4))) = ae
	af = 18399584
	*I(p.Add(a, v(u(c))+724)) = af
	*I(p.Add(a, v(u(c))+720)) = af
	y = ad
p:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	if ag != 0 {
		y = ag
		goto p
	}
o:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
c:
	a0 = *I(p.Add(a, v(u(c))+340))
	e = Fn52206(m, a0<<4+16, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11537896
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = -1
	a2 = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(e))+8)) = a2
	a3 = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(e))+4)) = a3
	o = e + 16
	*I(p.Add(a, v(u(c))+44)) = o
	a4 = *I(p.Add(a, v(u(c))+64))
	a5 = Fn52318(m, l, a4, 25235, c+44)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if l4&2 == 0 {
		h = e
		goto b
	}
	a7 = *I(p.Add(a, v(u(e))+8))
	X = 4
	w = o + a7<<(uint(X)%32)
	if w == o {
		goto q
	}
	Y = 62 - base.I32_clz((w-o)>>(uint(X)%32))<<1
r:
	Fn60925(m, o, w, Y, 1)
	a = m.M
	h = e
	goto b
h:
	Fn9058(m, r)
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = 0
	Fn52310(m, l, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(c))+416))
	aY = Fn52318(m, c+416, aX, 25232, c+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto f
	}
	goto c
q:
	Y = 0
	goto r
}
func Fn61172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, N, bH, bI, ah, bJ, A, O, aG, bK, aH, t, aI, bL, bM, aJ i
	var aK, bN, P, aL, bO, aM, aN, bP, aO, bQ, aP, aQ, bR, bS, d, ai i
	var Q, bT, f, C, bU, aj, bV, aR, aS, aT, aU, aV, bW, aW, aX, aY i
	var aZ, a0, w, g, D, E, j, R, bX, bY, bZ, e, c, S, n, a1 i
	var b0, b1, x, F, a2, b2, o, a3, ak, T, b3, b4, b5, b6, a4, a5 i
	var al, U, b7, b8, a6, a7, l, a8, a9, b9, ba, bb, am, y, bc, an i
	var ao, ap, bd, be, aq, k, bf, bg, bh, ca, q, h, bi, bj, bk, cb i
	var cc, ar, as, V, at, bl, cd, ce, cf, cg, bm, bn, W, au, bo, ch i
	var ci, bp, bq, X, r, Y, br, Z, bs, bt, G, aa, cj, ck, cl, ab i
	var bu, ac, bv, ad, av, bw, aw, s, bx, K, ae, ax, cm, cn, co, cp i
	var by, ay, af, az, cq, cr, bz, aA, aB, bA, aC, aD, bB, aE, ag, bC i
	var bD, bE, bF, aF, L, bG i
	_, _, _ = bT, bX, cj
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8))) = 0
	*I(p.Add(a, u(l6))) = z
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	bH = i(*B(p.Add(a, v(u(l0))+6)))
	if bH&40 != 0 {
		goto q
	}
	bI = i(*H(p.Add(a, v(u(l0))+14)))
	aO = bI
r:
	bQ = i(*B(p.Add(a, v(u(l0))+6)))
	if bQ&128 == 0 {
		d = z
		goto a
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 1))))
	switch aP + -15 {
	case 0, 2:
		goto s
	case 1:
		d = z
		goto a
	default:
	}
	if aP != 1 {
		d = z
		goto a
	}
s:
	aQ = *I(p.Add(a, u(N)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 1))))
	if bR&64 != 0 {
		d = z
		goto a
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 48, 4)))
	d = bS
a:
	ai = aO + l1
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 2))))
	bT = base.B2i32(126 < u(Q))
	if 126 < u(Q) {
		goto t
	}
	f = 128
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 28, 4))) = f
	if 126 < u(Q) {
		goto v
	}
	C = 1
w:
	bU = i(*B(p.Add(a, v(u(N))+14)))
	if bU&16 == 0 {
		goto x
	}
	aj = l5 + 1
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if bV != 0 {
		goto y
	}
	aR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 40, 4))) = aR
	*I(p.Add(a, v(u(l6))+4)) = aR
	*I(p.Add(a, v(u(l6))+32)) = aj
	aS = ai + C + -1
	*I(p.Add(a, v(u(l6))+16)) = aS
	return aS
q:
	ah = *I(p.Add(a, v(u(l0))+32))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 1))))
	if bJ != 0 {
		goto z
	}
	aM = ah
	aN = l5
A:
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 2))))
	aO = aN - l5 + bP
	goto r
z:
	A = ah
	O = l5
B:
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+14)), 0, 2))))
	if aG&16 != 0 {
		goto C
	}
	t = O
D:
	if aG&41 == 0 {
		goto E
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aI == 255 {
		goto F
	}
	aJ = aI
	aK = 1
G:
	P = t + aK + aJ
g:
	aL = A + 28
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+48)), 0, 1))))
	if bO != 0 {
		A = aL
		O = P
		goto B
	}
	aM = aL
	aN = P
	goto A
C:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	aH = O + 1
	if bK == 0 {
		P = aH
		goto g
	}
	t = aH
	goto D
E:
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+16)), 0, 2))))
	P = t + bN
	goto g
F:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	aJ = bL<<8 | bM
	aK = 3
	goto G
t:
	f = 32768
	goto u
v:
	C = 2
	goto w
c:
	*I(p.Add(a, v(u(l6))+36)) = g
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+E)), 0, 1))))
	bX = base.B2i32(R == 255)
	if R == 255 {
		goto H
	}
	e = R
	c = w + 1
I:
	if R == 255 {
		goto J
	}
	S = -1
K:
	n = c + e
	if j != 0 {
		goto L
	}
	*I(p.Add(a, v(u(l6))+4)) = e
	*I(p.Add(a, v(u(l6))+32)) = c
	bb = e
	am = c
	y = n
	bc = l6 + 4
	an = 0
	ao = g
M:
	if c == am {
		goto N
	}
	ap = am - c
	bd = ap + f
	*I(p.Add(a, u(l6))) = bd
	if 254 < u(e-ap) {
		goto O
	}
	be = 1
P:
	aq = bd
	k = D + C + S - ap + be
Q:
	*I(p.Add(a, v(u(l6))+40)) = l2
	bf = 0
	*I(p.Add(a, v(u(l6))+24)) = bf
	*I(p.Add(a, v(u(l6))+16)) = k
	if l2 == bf {
		aF = k
		goto h
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	bh = base.I32_extend8_s(bg)
	if u(Q) < 127 {
		goto R
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	q = l2 + 2
	h = bg<<8&32512 | ca
S:
	bi = 0
	if bh < bi {
		goto T
	}
	bj = h - E
	if bj != 0 {
		ad = bj
		av = q
		bw = bi
		aw = 0
		goto i
	}
	aF = k
h:
	return aF
U:
	a0 = 0
	w = aj
	g = a0
	D = aU
	E = aT
	j = a0
	goto c
x:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 44, 1))) = b(aZ)
	w = l5
	g = l3
	D = ai
	E = aZ
	j = l4
	goto c
y:
	aT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 44, 1))) = b(aT)
	aU = ai + -1
	aV = 0
	if l4 == aV {
		aW = aV
		goto V
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if bW == 0 {
		goto U
	}
	aW = l4 + 1
V:
	aX = 1
	if l3 != 0 {
		goto W
	}
	aY = 0
X:
	w = aj
	g = aY
	D = aU
	E = aX
	j = aW
	goto c
W:
	aY = l3 + aX
	goto X
H:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	e = bY<<8 | bZ
	c = w + 3
	goto I
J:
	S = -3
	goto K
L:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if a1 == 255 {
		goto Y
	}
	x = a1
	F = j + 1
Z:
	*I(p.Add(a, v(u(l6))+36)) = F
	if u(x) < u(e) {
		goto aa
	}
	a2 = n
ab:
	b2 = base.B2i32(e == x)
	if e == x {
		goto ac
	}
	o = a2
ad:
	a3 = 0
	if d == a3 {
		goto ae
	}
	if u(o) <= u(c) {
		l = c
		goto b
	}
	ak = F
	T = c
af:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+b3)), 0, 1))))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+b5)), 0, 1))))
	if b4 != b6 {
		l = T
		goto b
	}
	a4 = 1
	a5 = T + a4
	if a5 != o {
		ak = ak + a4
		T = a5
		goto af
	}
ag:
	l = o
b:
	*I(p.Add(a, v(u(l6))+32)) = l
	a8 = n - l
	*I(p.Add(a, v(u(l6))+4)) = a8
	if base.B2i32(e != a3)&b2&base.B2i32(n == l) == 1 {
		goto ah
	}
	bb = a8
	am = l
	y = o
	bc = l6 + 4
	an = x
	ao = F
	goto M
Y:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))))
	x = b0<<8 | b1
	F = j + 3
	goto Z
aa:
	a2 = c + x
	goto ab
ac:
	o = n
	goto ad
ae:
	if u(o) <= u(c) {
		l = c
		goto b
	}
	al = F
	U = c
ai:
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if b7 != b8 {
		l = U
		goto b
	}
	a6 = 1
	a7 = U + a6
	if a7 != o {
		al = al + a6
		U = a7
		goto ai
	}
	goto ag
ah:
	*I(p.Add(a, u(l6))) = f
	a9 = D + C + S - e
	if l2 == 0 {
		goto aj
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*I(p.Add(a, v(u(l6))+12)) = b9
aj:
	ba = 0
	*I(p.Add(a, v(u(l6))+40)) = ba
	*I(p.Add(a, v(u(l6))+24)) = ba
	*I(p.Add(a, v(u(l6))+16)) = a9
	return a9
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4))) = bb + E
	aq = 0
	k = D + C + S
	goto Q
O:
	be = 3
	goto P
j:
	return bG + k
k:
	*I(p.Add(a, v(u(l6))+24)) = L
	*I(p.Add(a, v(u(l6))+20)) = 0
	*I(p.Add(a, v(u(l6))+12)) = L
	*I(p.Add(a, v(u(l6))+8)) = L
	bG = L
	goto j
R:
	q = l2 + 1
	h = bh & 127
	goto S
d:
	ag = aE - s
	bC = bw + k - ag
	bD = ag + aw
	if ad != ag {
		goto l
	}
	if bD != e {
		goto l
	}
	*I(p.Add(a, v(u(l6))+8)) = f
	return bC
ak:
	*I(p.Add(a, v(u(l6))+20)) = G
	bA = G - f
	aC = h - bA
	*I(p.Add(a, v(u(l6))+24)) = aC
	*I(p.Add(a, v(u(l6))+36)) = ao + bA
	aD = ab + aC
	*I(p.Add(a, v(u(l6))+12)) = aD
	*I(p.Add(a, v(u(l6))+8)) = aD
	if 254 < u(aD) {
		goto al
	}
	bB = 1
am:
	return aC + k + ac + bB
i:
	s = c + aw
	bx = s + ad
	if u(bx) < u(n) {
		goto an
	}
	K = n
ao:
	if d == 0 {
		goto ap
	}
	if u(K) <= u(s) {
		goto e
	}
	ae = s
	ax = av
aq:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+cm)), 0, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+co)), 0, 1))))
	if cn != cp {
		aB = ae
		goto m
	}
	by = 1
	ay = ae + by
	if u(ay) < u(K) {
		ae = ay
		ax = ax + by
		goto aq
	}
	aE = ay
	goto d
T:
	if j != 0 {
		r = aq
		Y = an
		goto n
	}
	if g == 0 {
		r = aq
		Y = an
		goto n
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bk == 255 {
		goto ar
	}
	ar = g + 1
	as = bk
as:
	if d == 0 {
		goto at
	}
	if u(y) <= u(c) {
		goto f
	}
	V = c
	at = ar
	bl = y - c
au:
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+cd)), 0, 1))))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+cf)), 0, 1))))
	if ce != cg {
		X = V
		goto o
	}
	bm = 1
	bn = bl + -1
	if bn != 0 {
		V = V + bm
		at = at + bm
		bl = bn
		goto au
	}
av:
	X = y
o:
	if X == c {
		goto f
	}
	r = f - c + X
	Y = as
n:
	if h != 0 {
		G = r
		goto p
	}
	if r == 0 {
		L = Y
		goto k
	}
	*I(p.Add(a, v(u(l6))+20)) = r
	*I(p.Add(a, v(u(l6))+8)) = r
	br = r - f
	Z = Y - br
	*I(p.Add(a, v(u(l6))+24)) = Z
	*I(p.Add(a, v(u(l6))+36)) = ao + br
	*I(p.Add(a, v(u(l6))+12)) = Z
	if 254 < u(Z) {
		goto aw
	}
	bs = 1
ax:
	bG = bs + Z
	goto j
p:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	cj = base.B2i32(aa == 255)
	if aa == 255 {
		goto ay
	}
	ab = aa
	bu = q + 1
az:
	if aa == 255 {
		goto aA
	}
	ac = -1
aB:
	if G != 0 {
		goto aC
	}
	*I(p.Add(a, v(u(l6))+24)) = h
	*I(p.Add(a, v(u(l6))+20)) = 0
	bv = ab + h
	*I(p.Add(a, v(u(l6))+12)) = bv
	*I(p.Add(a, v(u(l6))+8)) = bv
	return h + k + ac
f:
	bt = 0
	if h == bt {
		L = as
		goto k
	}
	G = bt
	goto p
ar:
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	ar = g + 3
	as = cb<<8 | cc
	goto as
at:
	if u(y) <= u(c) {
		goto f
	}
	W = c
	au = ar
	bo = y - c
aD:
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if ch != ci {
		X = W
		goto o
	}
	bp = 1
	bq = bo + -1
	if bq != 0 {
		W = W + bp
		au = au + bp
		bo = bq
		goto aD
	}
	goto av
aw:
	bs = 3
	goto ax
ay:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	ab = ck<<8 | cl
	bu = q + 3
	goto az
aA:
	ac = -3
	goto aB
aC:
	if u(G) < u(h+f) {
		goto ak
	}
	ad = ab
	av = bu
	bw = ac
	aw = h
	goto i
an:
	K = bx
	goto ao
e:
	*I(p.Add(a, v(u(l6))+40)) = 0
	return k
m:
	if aB != s {
		aE = aB
		goto d
	}
	goto e
ap:
	if u(K) <= u(s) {
		goto e
	}
	af = s
	az = av
aE:
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if cq != cr {
		aB = af
		goto m
	}
	bz = 1
	aA = af + bz
	if u(K) <= u(aA) {
		aE = aA
		goto d
	}
	af = aA
	az = az + bz
	goto aE
al:
	bB = 3
	goto am
l:
	bE = ad - ag
	*I(p.Add(a, v(u(l6))+12)) = bE
	*I(p.Add(a, v(u(l6))+8)) = bD | f
	if 254 < u(bE) {
		goto aF
	}
	bF = 1
aG:
	aF = bF + bC
	goto h
aF:
	bF = 3
	goto aG
}
func Fn65965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var dp, ap, aq, aW, W, aX, dq, bB, bC, X, b, dr, ds, dt, bD, bE i
	var bF, du, s, Y, dv, aY, dw, bG, bH, dx, Z, aa, aZ, ar, as, bI i
	var a0, k, dy, dz, bJ, bK, bL, bM, bN, c, g, y, l, dA, dB, ab i
	var a1, bO, dC, dD, bP, bQ, bR, bS, at, bT, a2, bU, bV, bW, dE, a3 i
	var dF, ac, bX, au, bY, bZ, b0, z, b1, b2, b3, b4, b5, ad, A, dG i
	var dH, b6, a4, C, dI, dJ, b7, t, av, b8, b9, ca, cb, cc, D, cd i
	var ce, cf, cg, ch, ae, E, dK, dL, ci, a5, F, dM, dN, cj, a6, ck i
	var G, af, dO, dP, cl, K, a7, dQ, dR, cm, aw, ag, cn, co, a8, n i
	var o, a9, ba, cp, bb, bc, bd, be, cq, bf, cr, bg, bh, cs, ct, ax i
	var e, bi, ah, ai, ay, az, aA, aB, cu, L, cv, aC, cw, cx, aD, cy i
	var bj, cz, cA, cB, aj, N, dS, dT, cC, bk, O, dU, dV, cD, bl, f i
	var cE, bm, cF, aE, bn, aF, bo, dW, dX, cG, cH, aG, aH, cI, cJ, aI i
	var cK, aJ, aK, ak, bp, bq, cL, cM, br, dY, dZ, cN, bs, bt, cO, d0 i
	var cP, aL, aM, w, aN, bu, bv, aO, aP, h, cQ, P, cR, aQ, cS, cT i
	var cU, cV, Q, cW, cX, cY, cZ, c0, al, R, d1, d2, c1, bw, S, d3 i
	var d4, c2, x, aR, c3, c4, c5, c6, c7, T, c8, c9, da, db, dc, am i
	var U, d5, d6, dd, bx, V, d7, d8, de, by, df, d, dg, bz, aS, bA i
	var an, dh, ao, di, aT, aU, d9, dj, dk, dl, dm, dn, q, r, aV, do i
	_ = d9
	dp = m.G0
	ap = dp - 16
	m.G0 = ap
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(aq+aW) {
		aV = 0
		goto c
	}
	W = l3 - aq
	if u(aW) < u(W) {
		goto u
	}
	X = aq
	b = W
v:
	*I(p.Add(a, v(u(l1))+28)) = W
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	bD = dr + i(u(ds*-1640531535)>>(uint(32-dt)%32))<<2
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bF = *I(p.Add(a, v(u(l1))+100))
	du = *I(p.Add(a, v(u(l1))+188))
	s = *I(p.Add(a, v(u(l1))+180))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	aY = *I(p.Add(a, v(u(l1))+16))
	dw = *I(p.Add(a, v(u(l1))+184))
	bG = i(1) << (uint(dw) % 32)
	if u(bG) < u(b-aY) {
		goto w
	}
	bH = aY
x:
	dx = *I(p.Add(a, v(u(l1))+24))
	if dx != 0 {
		goto y
	}
	Z = bH
z:
	aa = *I(p.Add(a, u(s)))
	aZ = *I(p.Add(a, v(u(s))+4))
	ar = aa - aZ
	as = Z - ar
	bI = l7 + -1
	a0 = *I(p.Add(a, v(u(l1))+12))
	k = X + a0
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 192, 4)))
	if u(l6) <= 4294967292 {
		goto A
	}
	a9 = 0
	ba = bI
B:
	cp = b + 9
	bb = -1
	bc = i(j(bb<<(uint(du+bb)%32)) ^ j(bb))
	bd = bF + b&bc<<3
	be = 1
	cq = be << (uint(dy) % 32)
	*I(p.Add(a, u(bD))) = b
	if u(be) < u(Z) {
		goto C
	}
	bf = be
D:
	if u(bf) <= u(bE) {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = 0
	bq = a9
	cL = ba
	cM = cq
	br = cp
F:
	dY = *I(p.Add(a, v(u(s))+92))
	dZ = *I(p.Add(a, u(l3)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(dY+i(u(dZ*-1640531535)>>(uint(32-dz)%32))<<2)), 0, 4)))
	if u(cN) <= u(Y) {
		q = bq
		r = br
		goto a
	}
	bs = -1
	bt = i(j(bs<<(uint(dv+bs)%32)) ^ j(bs))
	if u(bt) < u(ar-Y) {
		goto G
	}
	cO = Y
H:
	d0 = *I(p.Add(a, v(u(s))+100))
	cP = 0
	aL = cP
	aM = bq
	w = cN
	aN = cP
	bu = cL
	bv = cM + -1
	aO = br
I:
	if u(aL) < u(aN) {
		goto J
	}
	aP = aN
K:
	h = l3 + aP
	cQ = aZ + w
	P = cQ + aP
	cR = h + (aa - P)
	if u(cR) < u(l4) {
		goto L
	}
	aQ = l4
M:
	cS = aQ + -3
	if u(cS) <= u(h) {
		al = P
		R = h
		goto f
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if cT != cU {
		goto N
	}
	cV = 4
	Q = 0
O:
	cW = h + cV + Q
	if u(cS) <= u(cW) {
		goto P
	}
	cX = Q + 4
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(P+cV+Q)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	if cY == cZ {
		Q = cX
		goto O
	}
	x = i(u(base.I32_ctz(cZ^cY))>>3) + cX
g:
	if P+x != aa {
		df = x
		goto Q
	}
	aR = h + x
	c3 = l4 + -3
	if u(aR) < u(c3) {
		goto R
	}
	am = k
	U = aR
S:
	if u(l4+-1) <= u(U) {
		bx = am
		V = U
		goto h
	}
	d5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	d6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	if d5 != d6 {
		bx = am
		V = U
		goto h
	}
	dd = 2
	bx = am + dd
	V = U + dd
h:
	if u(l4) <= u(V) {
		de = V
		goto T
	}
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	de = V + base.B2i32(d7 == d8)
T:
	by = de - aR
i:
	df = by + x
Q:
	d = df + aP
	if u(d) <= u(bu) {
		an = aM
		dh = bu
		ao = aO
		goto U
	}
	dg = l0 + aM<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(dg)), 4, 4))) = d
	bz = w + as
	*I(p.Add(a, u(dg))) = b + 3 - bz
	if u(aO-bz) < u(d) {
		goto V
	}
	aS = aO
W:
	bA = aM + 1
	if 4096 < u(d) {
		q = bA
		r = aS
		goto a
	}
	if l3+d == l4 {
		q = bA
		r = aS
		goto a
	}
	an = bA
	dh = d
	ao = aS
U:
	if u(w) <= u(cO) {
		q = an
		r = ao
		goto a
	}
	if bv == 0 {
		q = an
		r = ao
		goto a
	}
	if u(d+w) < u(ar) {
		goto X
	}
	di = X + as + w
Y:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(di+d)), 0, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	d9 = base.B2i32(u(aT) < u(aU))
	if u(aT) < u(aU) {
		goto Z
	}
	dj = aL
aa:
	if u(aT) < u(aU) {
		goto ab
	}
	dk = d
ac:
	if u(aT) < u(aU) {
		goto ad
	}
	dl = 0
ae:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(d0+w&bt<<3+dl)), 0, 4)))
	if u(Y) < u(dm) {
		aL = dj
		aM = an
		w = dm
		aN = dk
		bu = dh
		bv = bv + -1
		aO = ao
		goto I
	}
	q = an
	r = ao
a:
	*I(p.Add(a, v(u(l1))+28)) = r + -8
	aV = q
c:
	m.G0 = ap + 16
	return aV
u:
	aX = aW
af:
	dq = Fn65935(m, l1, aq+aX, l4, W, 4, 0)
	a = m.M
	bB = dq + aX
	if u(bB) < u(W) {
		aX = bB
		goto af
	}
	bC = *I(p.Add(a, v(u(l1))+4))
	X = bC
	b = l3 - bC
	goto v
w:
	bH = b - bG
	goto x
y:
	Z = aY
	goto z
A:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	bK = 4095
	if u(bJ) < u(bK) {
		goto ag
	}
	bL = bK
ah:
	bM = l3 + 8
	bN = l4 + -3
	c = l3 + 4
	g = 0
	y = l6
	l = bI
ai:
	if y != 3 {
		goto aj
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ab = dA + -1
ak:
	a1 = b - ab
	bO = ab + -1
	if u(b-a0) <= u(bO) {
		goto al
	}
	if u(a1) < u(Z) {
		n = g
		o = l
		goto b
	}
	dC = *I(p.Add(a, u(l3)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(l3-ab)), 0, 4)))
	if dC != dD {
		n = g
		o = l
		goto b
	}
	bP = 0 - ab
	bQ = c + bP
	if u(c) < u(bN) {
		goto am
	}
	G = c
	af = bQ
an:
	if u(l4+-1) <= u(G) {
		K = G
		a7 = af
		goto j
	}
	dO = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))))
	dP = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if dO != dP {
		K = G
		a7 = af
		goto j
	}
	cl = 2
	K = G + cl
	a7 = af + cl
j:
	if u(l4) <= u(K) {
		cm = K
		goto ao
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	cm = K + base.B2i32(dQ == dR)
ao:
	aw = cm - c
d:
	ag = aw + 4
	if u(ag) <= u(l) {
		n = g
		o = l
		goto b
	}
	cn = l0 + g<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(cn)), 4, 4))) = ag
	co = 1
	*I(p.Add(a, u(cn))) = y - l6 + co
	a8 = g + co
	if u(bL) < u(ag) {
		aV = a8
		goto c
	}
	if l3+ag == l4 {
		aV = a8
		goto c
	}
	n = a8
	o = ag
b:
	if y != l6+2 {
		g = n
		y = y + 1
		l = o
		goto ai
	}
	a9 = n
	ba = o
	goto B
ag:
	bL = bJ
	goto ah
aj:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l5+y<<2)), 0, 4)))
	ab = dB
	goto ak
ap:
	aw = i(u(base.I32_ctz(bS^bR)) >> 3)
	goto d
al:
	if u(b-(Y+as)) <= u(bO) {
		n = g
		o = l
		goto b
	}
	if 4294967292 < u(a1-a0) {
		n = g
		o = l
		goto b
	}
	dE = *I(p.Add(a, u(l3)))
	a3 = aZ - as + a1
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if dE != dF {
		n = g
		o = l
		goto b
	}
	ac = a3 + 4
	bX = c + (aa - ac)
	if u(bX) < u(l4) {
		goto aq
	}
	au = l4
ar:
	bY = au + -3
	if u(bY) <= u(c) {
		ad = ac
		A = c
		goto k
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bZ != b0 {
		goto as
	}
	do = 8
	z = 0
at:
	b1 = l3 + do + z
	if u(bY) <= u(b1) {
		goto au
	}
	b2 = z + 4
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+do+z)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	if b3 == b4 {
		z = b2
		goto at
	}
	t = i(u(base.I32_ctz(b4^b3))>>3) + b2
l:
	if ac+t != aa {
		ck = t
		goto av
	}
	av = c + t
	b8 = l4 + -3
	if u(av) < u(b8) {
		goto aw
	}
	ae = k
	E = av
ax:
	if u(l4+-1) <= u(E) {
		a5 = ae
		F = E
		goto m
	}
	dK = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	dL = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if dK != dL {
		a5 = ae
		F = E
		goto m
	}
	ci = 2
	a5 = ae + ci
	F = E + ci
m:
	if u(l4) <= u(F) {
		cj = F
		goto ay
	}
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	cj = F + base.B2i32(dM == dN)
ay:
	a6 = cj - av
n:
	ck = a6 + t
av:
	aw = ck
	goto d
am:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bR != bS {
		goto ap
	}
	at = 0
az:
	bT = bM + bP + at
	a2 = bM + at
	if u(bN) <= u(a2) {
		G = a2
		af = bT
		goto an
	}
	bU = at + 4
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if bV == bW {
		at = bU
		goto az
	}
	aw = i(u(base.I32_ctz(bW^bV))>>3) + bU
	goto d
as:
	t = i(u(base.I32_ctz(b0^bZ)) >> 3)
	goto l
k:
	if u(au+-1) <= u(A) {
		a4 = ad
		C = A
		goto o
	}
	dG = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	dH = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if dG != dH {
		a4 = ad
		C = A
		goto o
	}
	b6 = 2
	a4 = ad + b6
	C = A + b6
o:
	if u(au) <= u(C) {
		b7 = C
		goto aA
	}
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	b7 = C + base.B2i32(dI == dJ)
aA:
	t = b7 - c
	goto l
aq:
	au = bX
	goto ar
au:
	b5 = 4
	ad = ac + z + b5
	A = c + z + b5
	goto k
aB:
	a6 = i(u(base.I32_ctz(ca^b9)) >> 3)
	goto n
aw:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if b9 != ca {
		goto aB
	}
	cb = 4
	cc = c + t
	D = 0
aC:
	cd = cc + cb + D
	if u(b8) <= u(cd) {
		goto aD
	}
	ce = D + 4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(k+cb+D)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if cf == cg {
		D = ce
		goto aC
	}
	a6 = i(u(base.I32_ctz(cg^cf))>>3) + ce
	goto n
aD:
	ch = 4
	ae = k + D + ch
	E = cc + D + ch
	goto ax
p:
	dn = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = dn
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = dn
	q = cF
	r = bm
	goto a
E:
	cr = b - bc
	if u(b) < u(cr) {
		goto aE
	}
	bg = cr
aF:
	bh = 4
	cs = l4 + -3
	ct = 0
	ax = a9
	e = bE
	bi = ba
	ah = bd
	ai = bd + bh
	ay = ct
	az = ct
	aA = cq
	aB = cp
aG:
	cu = X + e
	if u(az) < u(ay) {
		goto aH
	}
	L = ay
aI:
	cv = cu + L
	aC = l3 + L
	if u(aC) < u(cs) {
		goto aJ
	}
	aj = cv
	N = aC
aK:
	if u(l4+-1) <= u(N) {
		bk = aj
		O = N
		goto q
	}
	dS = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if dS != dT {
		bk = aj
		O = N
		goto q
	}
	cC = 2
	bk = aj + cC
	O = N + cC
q:
	if u(l4) <= u(O) {
		cD = O
		goto aL
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	cD = O + base.B2i32(dU == dV)
aL:
	bl = cD - aC
r:
	f = bl + L
	if u(f) <= u(bi) {
		aE = ax
		bn = bi
		aF = aB
		goto aM
	}
	cE = l0 + ax<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(cE)), 4, 4))) = f
	*I(p.Add(a, u(cE))) = b + 3 - e
	if u(aB-e) < u(f) {
		goto aN
	}
	bm = aB
aO:
	cF = ax + 1
	if 4096 < u(f) {
		goto p
	}
	if l3+f == l4 {
		goto p
	}
	aE = cF
	bn = f
	aF = bm
aM:
	bo = bF + e&bc<<3
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(cu+f)), 0, 1))))
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	if u(dX) <= u(dW) {
		goto aP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = e
	if u(bg) < u(e) {
		goto aQ
	}
	aJ = ap + 12
	aK = ai
	ak = aA
e:
	bp = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = bp
	if ak == bp {
		q = aE
		r = aF
		goto a
	}
	bq = aE
	cL = bn
	cM = ak
	br = aF
	goto F
C:
	bf = Z
	goto D
aE:
	bg = 0
	goto aF
aH:
	L = az
	goto aI
aJ:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if cw != cx {
		goto aR
	}
	aD = 0
aS:
	cy = X + bh + (e + L) + aD
	bj = l3 + bh + L + aD
	if u(cs) <= u(bj) {
		aj = cy
		N = bj
		goto aK
	}
	cz = aD + 4
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if cA == cB {
		aD = cz
		goto aS
	}
	bl = i(u(base.I32_ctz(cB^cA))>>3) + cz
	goto r
aR:
	bl = i(u(base.I32_ctz(cx^cw)) >> 3)
	goto r
aN:
	bm = f + e
	goto aO
s:
	aI = aA + -1
	if aI == 0 {
		aJ = aG
		aK = aH
		ak = aI
		goto e
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	if u(bf) <= u(cK) {
		ax = aE
		e = cK
		bi = bn
		ah = aG
		ai = aH
		ay = cI
		az = cJ
		aA = aI
		aB = aF
		goto aG
	}
	aJ = aG
	aK = aH
	ak = aI
	goto e
aQ:
	cG = bo + 4
	cH = cG
	aG = cG
	aH = ai
	cI = ay
	cJ = f
	goto s
aP:
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = e
	if !(u(e) <= u(bg)) {
		cH = bo
		aG = ah
		aH = bo
		cI = f
		cJ = az
		goto s
	}
	aJ = ah
	aK = ap + 12
	ak = aA
	goto e
G:
	cO = ar - bt
	goto H
J:
	aP = aL
	goto K
N:
	x = i(u(base.I32_ctz(cU^cT)) >> 3)
	goto g
f:
	if u(aQ+-1) <= u(R) {
		bw = al
		S = R
		goto t
	}
	d1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	d2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if d1 != d2 {
		bw = al
		S = R
		goto t
	}
	c1 = 2
	bw = al + c1
	S = R + c1
t:
	if u(aQ) <= u(S) {
		c2 = S
		goto aT
	}
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	c2 = S + base.B2i32(d3 == d4)
aT:
	x = c2 - h
	goto g
L:
	aQ = cR
	goto M
P:
	c0 = 4
	al = P + Q + c0
	R = h + Q + c0
	goto f
aU:
	by = i(u(base.I32_ctz(c5^c4)) >> 3)
	goto i
R:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if c4 != c5 {
		goto aU
	}
	c6 = 4
	c7 = h + x
	T = 0
aV:
	c8 = c7 + c6 + T
	if u(c3) <= u(c8) {
		goto aW
	}
	c9 = T + 4
	da = *I(p.Add(a, base.MemoryEA(m, v(u(k+c6+T)), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	if da == db {
		T = c9
		goto aV
	}
	by = i(u(base.I32_ctz(db^da))>>3) + c9
	goto i
aW:
	dc = 4
	am = k + T + dc
	U = c7 + T + dc
	goto S
V:
	aS = d + bz
	goto W
X:
	di = cQ
	goto Y
Z:
	dj = d
	goto aa
ab:
	dk = aN
	goto ac
ad:
	dl = 4
	goto ae
}
