package p75

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p74"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a3, c, ac, ad, a4, a5, ae, A, a6, a7, af, a8, C, D, a9, ba i
	var bb, ag, bc, bd, be, bf, bg, E, bh, bi, bj, ah, bk, bl, bm, ai i
	var bn, bo, aj, bp, bq, br, bs, bt, bu, ak, bv, al, bw, w, bx, by i
	var am, bz, F, an, bA, bB, bC, bD, bE, ao, bF, x, ap, bG, bH, aq i
	var bI, bJ, ar, bK, as, bL, bM, bN, bO, bP, bQ, G, bR, at, bS, bT i
	var au, bU, bV, bW, bX, av, bY, bZ, b0, b1, b2, b3, b4, H, b5, b6 i
	var o, s, aw, ax, b7, t, b8, b9, ca, ay, cb, f, cc, cd, ce, K i
	var cf, d, cg, ch, ci, L, cj, az, e, ck, cl, cm, N, cn, co, cp i
	var cq, cr, cs, O, ct, aA, cu, cv, q, cw, cx, cy, aB, cz, y, cA i
	var cB, cC, P, cD, cE, cF, cG, cH, cI, Q, cJ, cK, cL, aC, aD, cM i
	var cN, cO, cP, cQ, r, cR, cS, cT, z, cU, cV, cW, cX, cY, cZ, c0 i
	var c1, c2, c3, c4, c5, aE, c6, c7, c8, c9, da, R, aF, db, dc, aG i
	var dd, de, df, dg, dh, di, S, dj, dk, dl, T, dm, aH, dn, do, dp i
	var U, dq, aI, dr, ds, V, aJ, dt, aK, du, dv, dw, dx, aL, dy, dz i
	var dA, dB, dC, dD, dE, dF, aM, dG, dH, dI, dJ, dK, dL, dM, dN, aN i
	var dO, dP, aO, dQ, aP, dR, dS, aQ, dT, dU, dV, dW, dX, dY, dZ, d0 i
	var aR, d1, d2, d3, d4, d5, d6, W, d7, d8, d9, ea, eb, X, ec, ed i
	var ee, ef, aS, Y, g, h, k, l, eg, eh, ei, ej, aT, aU, Z, aV i
	var ek, el, aW, aa, em, en, eo, aX, aY, ep, n i
	var eq, ab, er, aZ, es, a0, a1, a2, et, eu, ev, ew j
	a3 = m.G0
	c = a3 - 112
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	ad = *I(p.Add(a, v(u(l0))+12))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 116, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 40, 1))))
	if a5&8 != 0 {
		goto f
	}
	ae = *I(p.Add(a, u(ad)))
	if ae < 772 {
		goto f
	}
	if ae == 65536 {
		goto f
	}
	A = 0
	a6 = *I(p.Add(a, v(u(l0))+4))
	a7 = Fn167(m, l0)
	a = m.M
	af = a7 & 255
	if 13 < u(af) {
		C = A
		goto p
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+af<<2)), 716, 4)))
	C = a8
p:
	D = Fn2821(m, C)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 < D {
		goto q
	}
	Fn2571(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn2573(m, 523954, 4274, 93945)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ag = 0
	Fn863(m, l0, 80, 786691, ag, ag)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	n = A
d:
	m.G0 = c + 112
	return n
g:
	n = 0
	goto d
f:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 524, 4)))
	if as == 0 {
		goto k
	}
	bL = *I(p.Add(a, v(u(l0))+32))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 532, 4)))
	bN = m.T0[as].(func(*base.Module, i, i) i)(m, bL, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn2573(m, 523954, 4342, 93945)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 80, 786691, G, G)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	n = G
	goto d
q:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3724, 4)))
	if bd != 0 {
		goto l
	}
	be = *I(p.Add(a, v(u(l0))+936))
	if be != 0 {
		goto l
	}
	bf = *I(p.Add(a, v(u(l0))+1880))
	ai = bf
r:
	bn = Fn458(m, l0, ai)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		n = A
		goto d
	}
	aj = 0
	bp = *I(p.Add(a, v(u(l0))+4))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	br = Fn4483(m, bq, c+12, 4, aj)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if 0 < br {
		goto s
	}
	Fn2571(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn2573(m, 523954, 4303, 93945)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ak = 0
	Fn863(m, l0, 80, 786691, ak, ak)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		n = aj
		goto d
	}
a:
	return 0
l:
	bg = *I(p.Add(a, v(u(l0))+1880))
	E = Fn457(m, bg, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if E != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn2573(m, 523954, 4288, 93945)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ah = 0
	Fn863(m, l0, 80, 524308, ah, ah)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto g
t:
	bl = *I(p.Add(a, v(u(l0))+1880))
	Fn456(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1880)) = E
	ai = E
	goto r
s:
	al = *I(p.Add(a, v(u(l0))+1880))
	bw = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 744, 4))) = bw
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 3728, 8)))
	w = 7
	ab = eq
u:
	if w != -1 {
		*B(p.Add(a, base.MemoryEA(m, v(u(c+16+w)), 0, 1))) = b(ab)
		w = w + -1
		ab = j(v(ab) >> 8)
		goto u
	}
	bx = Fn571(m, l0, C, l0+1192, 9375369, 10, c+16, 8, al+72, D, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto g
	}
	am = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = D
	er = Fn4041(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 688, 8))) = er
	F = *I(p.Add(a, v(u(l0))+1880))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 688, 8)))
	es = *J(p.Add(a, v(u(F))+680))
	a0 = aZ + es
	if v(a0) < v(aZ) {
		goto v
	}
	a1 = a0
w:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 696, 8))) = a1
	an = *I(p.Add(a, v(u(l0))+1880))
	bA = *I(p.Add(a, v(u(l0))+892))
	if bA == 0 {
		ar = an
		goto m
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 752, 4)))
	Fn3734(m, bB, 523954, 4329)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(l0))+892))
	bE = *I(p.Add(a, v(u(l0))+896))
	ao = Fn3750(m, bD, bE, 523954, 4330)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 752, 4))) = ao
	if ao != 0 {
		goto x
	}
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 756, 4))) = ap
	Fn2571(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn2573(m, 523954, 4333, 93945)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aq = 0
	Fn863(m, l0, 80, 524303, aq, aq)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = ap
	goto d
v:
	a1 = -1
	goto w
m:
	bK = *I(p.Add(a, v(u(l0))+3708))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 748, 4))) = bK
	goto f
x:
	bJ = *I(p.Add(a, v(u(l0))+896))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 756, 4))) = bJ
	ar = x
	goto m
k:
	at = *I(p.Add(a, v(u(l0))+12))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 116, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 40, 1))))
	if bT&8 != 0 {
		goto e
	}
	au = *I(p.Add(a, u(at)))
	if au < 772 {
		goto e
	}
	if au == 65536 {
		goto e
	}
	a2 = *J(p.Add(a, v(u(l0))+1984))
	if a2&16384 != 0 {
		goto y
	}
	if a2&16777216 != 0 {
		goto e
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4)))
	if bU == 0 {
		goto e
	}
y:
	bV = *I(p.Add(a, v(u(c))+12))
	bW = Fn989(m, l0, l1, bV, c+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto g
	}
	av = *I(p.Add(a, v(u(l0))+1880))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 584, 4)))
	bZ = Fn3792(m, l1, av+588, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto z
	}
	b1 = Fn3775(m, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto h
	}
z:
	Fn2571(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn2573(m, 523954, 4230, 94137)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	H = 0
	Fn863(m, l0, 80, 786691, H, H)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	n = H
	goto d
h:
	Z = 1
	aV = *I(p.Add(a, v(u(l0))+12))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 116, 4)))
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(ek)), 40, 1))))
	if el&8 != 0 {
		n = Z
		goto d
	}
	aW = *I(p.Add(a, u(aV)))
	if aW < 772 {
		n = Z
		goto d
	}
	if aW == 65536 {
		n = Z
		goto d
	}
	aa = 0
	em = Fn719(m, l0, l1, 8192, aa, aa)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		n = aa
		goto d
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3724, 4)))
	aX = 1
	*I(p.Add(a, v(u(l0))+3724)) = eo + aX
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 3728, 8)))
	*J(p.Add(a, v(u(l0))+3728)) = ew + 1
	aY = *I(p.Add(a, v(u(l0))+2108))
	if aY < aX {
		goto A
	}
	*I(p.Add(a, v(u(l0))+2108)) = aY + -1
A:
	Fn336(m, l0, 2)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	n = 1
	goto d
e:
	b6 = *I(p.Add(a, v(u(c))+12))
	o = *I(p.Add(a, v(u(l0))+2264))
	s = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, v(u(l0))+32))
	ax = 0
	b7 = *I(p.Add(a, v(u(l0))+1880))
	t = Fn447(m, b7, ax)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if t == 0 {
		goto B
	}
	if t < 65281 {
		goto C
	}
B:
	Fn2571(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn2573(m, 523954, 4039, 93908)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ay = 0
	Fn863(m, l0, 80, 786691, ay, ay)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aS = ax
D:
	Y = 0
	g = Y
	h = aS
	k = Y
	l = Y
c:
	Fn3734(m, g, 523954, 4212)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn2714(m, l)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Fn543(m, h)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	switch k + -1 {
	case 0:
		goto h
	case 1:
		goto E
	default:
		n = 0
		goto d
	}
C:
	f = Fn3730(m, t, 523954, 4042)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if f != 0 {
		goto F
	}
	Fn2571(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn2573(m, 523954, 4044, 93908)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	K = 0
	Fn863(m, l0, 80, 524303, K, K)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aS = K
	goto D
F:
	d = Fn2713(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if d != 0 {
		goto G
	}
	Fn2571(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn2573(m, 523954, 4050, 93908)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	L = 0
	Fn863(m, l0, 80, 524294, L, L)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	az = 0
	g = f
	h = L
	k = az
	l = az
	goto c
G:
	e = Fn538(m, o)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if e != 0 {
		goto H
	}
	Fn2571(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn2573(m, 523954, 4055, 93908)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	N = 0
	Fn863(m, l0, 80, 524308, N, N)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	V = N
n:
	g = f
	h = V
	k = 0
	l = d
	goto c
I:
	Fn3734(m, f, 523954, 4130)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn2714(m, d)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn543(m, e)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto h
J:
	aJ = c + 28
	if aJ != 0 {
		goto K
	}
	aK = 0
L:
	if aK == 0 {
		goto b
	}
	du = Fn3792(m, l1, c+32, 16)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du == 0 {
		goto b
	}
	dw = Fn3792(m, l1, c+48, aI)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto b
	}
	aL = y + 32
	dy = Fn3771(m, l1, aL, c+104)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		goto b
	}
	dA = *I(p.Add(a, v(u(c))+104))
	dB = Fn2725(m, d, dA, c+84, f, y)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == 0 {
		goto b
	}
	dD = *I(p.Add(a, v(u(c))+84))
	dE = Fn3770(m, l1, dD, c+100)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE == 0 {
		goto b
	}
	aM = *I(p.Add(a, v(u(c))+104))
	dG = *I(p.Add(a, v(u(c))+100))
	if aM != dG {
		goto b
	}
	dH = *I(p.Add(a, v(u(c))+84))
	dI = Fn2732(m, d, aM+dH, c+80)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		goto b
	}
	dK = *I(p.Add(a, v(u(c))+80))
	dL = Fn3770(m, l1, dK, c+100)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		goto b
	}
	dN = *I(p.Add(a, v(u(c))+104))
	aN = *I(p.Add(a, v(u(c))+84))
	dO = *I(p.Add(a, v(u(c))+100))
	if dN+aN != dO {
		goto b
	}
	dP = *I(p.Add(a, v(u(c))+80))
	if aL < dP+aN {
		goto b
	}
	aO = c + 24
	if aO != 0 {
		goto M
	}
	aP = 0
N:
	if aP == 0 {
		goto b
	}
	dR = *I(p.Add(a, v(u(l0))+168))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 4, 4)))
	aQ = *I(p.Add(a, v(u(c))+28))
	dT = *I(p.Add(a, v(u(c))+24))
	dU = Fn541(m, e, dS+aQ, dT-aQ)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		goto b
	}
	dW = Fn3771(m, l1, 64, c+96)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		goto b
	}
	dY = *I(p.Add(a, v(u(c))+96))
	dZ = Fn542(m, e, dY, c+76, 64)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(c))+76))
	if 64 < u(aR) {
		goto b
	}
	d1 = Fn3770(m, l1, aR, c+92)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		goto b
	}
	d3 = *I(p.Add(a, v(u(c))+96))
	d4 = *I(p.Add(a, v(u(c))+92))
	if d3 == d4 {
		goto O
	}
b:
	Fn2571(m)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn2573(m, 523954, 4200, 93908)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	W = 0
	Fn863(m, l0, 80, 786691, W, W)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	g = f
	h = e
	k = W
	l = d
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = f
	co = *I(p.Add(a, v(u(l0))+1880))
	cp = Fn447(m, co, c+108)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto P
	}
	Fn2571(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn2573(m, 523954, 4061, 93908)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	O = 0
	Fn863(m, l0, 80, 786691, O, O)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	g = f
	h = e
	k = O
	l = d
	goto c
P:
	*I(p.Add(a, v(u(c))+88)) = f
	aA = 0
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 560, 4)))
	q = Fn449(m, aA, c+88, t, cu, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if q != 0 {
		goto Q
	}
	Fn2571(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn2573(m, 523954, 4072, 93908)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aB = 0
	Fn863(m, l0, 80, 786691, aB, aB)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	g = f
	h = e
	k = aA
	l = d
	goto c
Q:
	y = Fn447(m, q, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if y == 0 {
		goto R
	}
	if y <= t {
		goto S
	}
R:
	Fn2571(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn2573(m, 523954, 4079, 93908)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 80, 786691, P, P)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn456(m, q)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	g = f
	h = e
	k = P
	l = d
	goto c
S:
	*I(p.Add(a, v(u(c))+108)) = f
	cF = Fn447(m, q, c+108)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto T
	}
	Fn2571(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn2573(m, 523954, 4085, 93908)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Q = 0
	Fn863(m, l0, 80, 786691, Q, Q)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn456(m, q)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	g = f
	h = e
	k = Q
	l = d
	goto c
T:
	Fn456(m, q)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 360, 4)))
	if aC != 0 {
		goto U
	}
	aD = *I(p.Add(a, v(u(o))+356))
	if aD == 0 {
		goto V
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	cN = m.T0[aD].(func(*base.Module, i, i, i, i, i, i) i)(m, aw, c+32, c+48, d, cM, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	R = cN
W:
	if R != 0 {
		goto X
	}
	aF = *I(p.Add(a, v(u(l0))+12))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 116, 4)))
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(db)), 40, 1))))
	if dc&8 != 0 {
		goto i
	}
	aG = *I(p.Add(a, u(aF)))
	if aG < 772 {
		goto i
	}
	if aG == 65536 {
		goto i
	}
	g = f
	h = e
	k = 2
	l = d
	goto c
o:
	dr = Fn989(m, l0, l1, b6, c+16)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 0 {
		goto J
	}
	V = e
	goto n
U:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c9 = m.T0[aC].(func(*base.Module, i, i, i, i, i, i) i)(m, aw, c+32, c+48, d, c8, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	R = c9
	goto W
V:
	cP = *I(p.Add(a, u(s)))
	cQ = *I(p.Add(a, v(u(s))+560))
	r = Fn2718(m, cP, 1004676, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if r != 0 {
		goto Y
	}
	Fn862(m, l0, 80)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	V = e
	goto n
Y:
	if r != 0 {
		goto Z
	}
	z = 0
aa:
	if z < 0 {
		goto j
	}
	cU = *I(p.Add(a, u(s)))
	cV = Fn4483(m, cU, c+48, z, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV < 1 {
		goto j
	}
	cX = *I(p.Add(a, v(u(o))+352))
	cY = Fn2735(m, d, r, 0, cX+32, c+48)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto j
	}
	c0 = *I(p.Add(a, v(u(o))+352))
	c1 = Fn539(m, e, c0, 32, 1044931)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 0 {
		goto ab
	}
j:
	Fn2711(m, r)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn2573(m, 523954, 4163, 93908)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aE = 0
	Fn863(m, l0, 80, 786691, aE, aE)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	g = f
	h = e
	k = 0
	l = d
	goto c
ab:
	Fn2711(m, r)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	et = *J(p.Add(a, base.MemoryEA(m, v(u(o+344)), 0, 8)))
	*J(p.Add(a, v(u(c))+40)) = et
	eu = *J(p.Add(a, v(u(o))+336))
	*J(p.Add(a, v(u(c))+32)) = eu
	aI = z
	goto o
Z:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	z = cT
	goto aa
X:
	if -1 < R {
		goto ac
	}
	Fn2571(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn2573(m, 523954, 4136, 93908)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	T = 0
	Fn863(m, l0, 80, 234, T, T)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g = f
	h = e
	k = T
	l = d
	goto c
i:
	dd = Fn3788(m, l1, 0, 4)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		goto ad
	}
	df = Fn3788(m, l1, 0, 2)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df != 0 {
		goto I
	}
ad:
	Fn2571(m)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn2573(m, 523954, 4127, 93908)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	S = 0
	Fn863(m, l0, 80, 786691, S, S)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	g = f
	h = e
	k = S
	l = d
	goto c
ac:
	aH = Fn2793(m, d)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if -1 < aH {
		aI = aH
		goto o
	}
	Fn2571(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn2573(m, 523954, 4141, 93908)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	U = 0
	Fn863(m, l0, 80, 786691, U, U)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g = f
	h = e
	k = U
	l = d
	goto c
O:
	d8 = Fn3775(m, l1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto ae
	}
	g = f
	h = e
	k = 1
	l = d
	goto c
K:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = dt
	aK = 1
	goto L
M:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = dQ
	aP = 1
	goto N
ae:
	Fn2571(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn2573(m, 523954, 4206, 93908)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	X = 0
	Fn863(m, l0, 80, 786691, X, X)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	g = f
	h = e
	k = X
	l = d
	goto c
E:
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3724, 4)))
	aT = 1
	*I(p.Add(a, v(u(l0))+3724)) = ej + aT
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 3728, 8)))
	*J(p.Add(a, v(u(l0))+3728)) = ev + 1
	aU = *I(p.Add(a, v(u(l0))+2108))
	if aU < aT {
		goto af
	}
	*I(p.Add(a, v(u(l0))+2108)) = aU + -1
af:
	n = 2
	goto d
}
func Fn11673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var sL, d, s, e9, jZ, j0, W, bt, fa, fb, aM, j1, cx, h, t, l i
	var f, n, o, q, g, r, sM, sN, cy, sO, cz, c, fc, fd, e, bM i
	var sP, j2, sQ, sR, sS, j3, sT, sU, sV, j4, sW, sX, j5, j6, j7, bN i
	var cA, sY, j8, bO, cB, fe, cC, ff, j9, X, bP, aN, G, ka, kb, kc i
	var fg, kd, ke, kf, sZ, fh, cD, kg, fi, cE, fj, cF, s0, kh, fk, fl i
	var cG, fm, fn, cH, s1, ki, kj, fo, Y, az, kk, fp, kl, fq, fr, km i
	var s2, kn, aO, cI, cJ, fs, ko, s3, ft, kp, fu, s4, kq, fv, s5, kr i
	var bu, ks, kt, fw, ku, fx, kv, kw, kx, ky, kz, kA, bQ, cK, s6, kB i
	var bR, cL, fy, cM, fz, kC, Z, bS, aP, H, kD, kE, kF, fA, kG, kH i
	var kI, s7, fB, cN, kJ, fC, cO, fD, cP, s8, kK, fE, fF, cQ, fG, fH i
	var cR, s9, kL, kM, fI, aa, aA, kN, fJ, kO, fK, fL, kP, ta, kQ, aQ i
	var cS, cT, fM, kR, tb, fN, kS, fO, tc, kT, fP, td, kU, bv, kV, kW i
	var fQ, kX, kY, kZ, k0, te, k1, k2, k3, bT, cU, tf, k4, bU, cV, fR i
	var cW, fS, k5, ab, bV, aR, J, k6, k7, k8, fT, k9, la, lb, tg, fU i
	var cX, lc, fV, cY, fW, cZ, th, ld, fX, fY, c0, fZ, f0, c1, ti, le i
	var lf, f1, ac, aB, lg, f2, lh, f3, f4, li, tj, lj, aS, c2, c3, f5 i
	var lk, tk, f6, ll, f7, tl, lm, f8, tm, ln, bw, lo, lp, f9, lq, tn i
	var to, tp, c4, tq, tr, lr, c5, ls, ga, ts, tt, c6, tu, tv, lt, c7 i
	var lu, gb, lv, lw, lx, bW, c8, tw, ly, bX, c9, gc, da, gd, lz, ad i
	var bY, aT, K, lA, lB, lC, ge, lD, lE, lF, tx, gf, db, lG, gg, dc i
	var gh, dd, ty, lH, gi, gj, de, gk, gl, df, tz, lI, lJ, gm, ae, aC i
	var lK, gn, lL, gp, gq, lM, tA, lN, aU, dg, dh, gr, lO, tB, gs, lP i
	var gt, tC, lQ, gu, tD, lR, bx, lS, lT, gv, lU, tE, lV, lW, lX, bZ i
	var di, tF, lY, b0, dj, gw, dk, gx, lZ, af, b1, aV, L, l9, ma, mb i
	var gy, mc, md, me, tG, gz, dl, mf, gA, dm, gB, dn, tH, mg, gC, gD i
	var do, gE, gF, dp, tI, mh, mi, gG, ag, aD, mj, gH, mk, gI, gJ, ml i
	var tJ, mm, aW, dq, dr, gK, mn, tK, gL, mo, gM, tL, mp, gN, tM, mq i
	var by, mr, ms, gO, mt, mu, mv, mw, mx, my, mz, mA, mB, b2, ds, tN i
	var mC, b3, dt, gP, du, gQ, mD, ah, b4, aX, N, mE, mF, mG, gR, mH i
	var mI, mJ, tO, gS, dv, mK, gT, dw, gU, dx, tP, mL, gV, gW, dy, gX i
	var gY, dz, tQ, mM, mN, gZ, ai, aE, mO, g0, mP, g1, g2, mQ, tR, mR i
	var aY, dA, dB, g3, mS, tS, g4, mT, g5, tT, mU, g6, tU, mV, bz, mW i
	var mX, g7, mY, tV, mZ, m0, m1, b5, dC, tW, m2, b6, dD, g8, dE, g9 i
	var m3, aj, b7, aZ, O, m4, m5, m6, ha, m7, m8, m9, tX, hb, dF, na i
	var hc, dG, hd, dH, tY, nb, he, hf, dI, hg, hh, dJ, tZ, nc, nd, hi i
	var ak, aF, ne, hj, nf, hk, hl, ng, t0, nh, a0, dK, dL, hm, ni, t1 i
	var hn, nj, ho, t2, nk, hp, t3, nl, bA, nm, nn, hq, no, t4, np, nq i
	var nr, b8, dM, t5, ns, b9, dN, hr, dO, hs, nt, al, ca, a1, P, nu i
	var nv, nw, ht, nx, ny, nz, t6, hu, dP, nA, hv, dQ, hw, dR, t7, nB i
	var hx, hy, dS, hz, hA, dT, t8, nC, nD, hB, am, aG, nE, hC, nF, hD i
	var hE, nG, t9, nH, a2, dU, dV, hF, nI, ua, hG, nJ, hH, ub, nK, hI i
	var uc, nL, bB, nM, nN, hJ, nO, ud, nP, nQ, nR, cb, dW, ue, nS, cc i
	var dX, hK, dY, hL, nT, an, cd, a3, Q, nU, nV, nW, hM, nX, nY, nZ i
	var uf, hN, dZ, n0, hO, d0, hP, d1, ug, n1, hQ, hR, d2, hS, hT, d3 i
	var uh, n2, n3, hU, ao, aH, n4, hV, n5, hW, hX, n6, ui, n7, a4, d4 i
	var d5, hY, n8, uj, hZ, n9, h0, uk, oa, h1, ul, ob, bC, oc, od, h2 i
	var oe, of, og, oh, um, oi, oj, un, uo, up, uq, ok, ur, us, ut, uu i
	var ol, uv, uw, d6, ux, uy, om, d7, on, h3, uz, uA, d8, uB, uC, oo i
	var d9, op, h4, oq, ce, ea, uD, or, cf, eb, h5, ec, h6, os, ap, cg i
	var a5, R, ot, ou, ov, h7, ow, ox, oy, uE, h8, ed, oz, h9, ee, ia i
	var ef, uF, oA, ib, ic, eg, id, ie, eh, uG, oB, oC, ig, aq, aI, oD i
	var ih, oE, ii, ij, oF, uH, oG, a6, ei, ej, ik, oH, uI, il, oI, im i
	var uJ, oJ, in, uK, oK, bD, oL, oM, io, oN, ip, uL, oO, oP, oQ, oR i
	var ch, ek, uM, oS, ci, el, iq, em, ir, oT, ar, cj, a7, S, oU, oV i
	var oW, is, oX, oY, oZ, uN, it, en, o0, iu, eo, iv, ep, uO, o1, iw i
	var ix, eq, iy, iz, er, uP, o2, o3, iA, as, aJ, o4, iB, o5, iC, iD i
	var o6, uQ, o7, a8, es, et, iE, o8, uR, iF, o9, iG, uS, pa, iH, uT i
	var pb, bE, pc, pd, iI, pe, uU, pf, pg, ph, ck, eu, uV, pi, cl, ev i
	var iJ, ew, iK, pj, at, cm, a9, T, pk, pl, pm, iL, pn, po, pp, uW i
	var iM, ex, pq, iN, ey, iO, ez, uX, pr, iP, iQ, eA, iR, iS, eB, uY i
	var ps, pt, iT, au, aK, pu, iU, pv, iV, iW, pw, uZ, px, ba, eC, eD i
	var iX, py, u0, iY, pz, iZ, u1, pA, i0, u2, pB, bF, pC, pD, i1, pE i
	var eE, pF, u3, pG, pH, pI, cn, eF, u4, pJ, co, eG, i2, eH, i3, pK i
	var av, cp, bb, V, pL, pM, pN, i4, pO, pP, pQ, u5, i5, eI, pR, i6 i
	var eJ, i7, eK, u6, pS, i8, i9, eL, ja, jb, eM, u7, pT, pU, jc, aw i
	var aL, pV, jd, pW, je, jf, pX, u8, pY, bc, eN, eO, jg, pZ, u9, jh i
	var p0, ji, va, p1, jj, vb, p2, bG, p3, p4, jk, p5, vc, vd, ve, p6 i
	var jl, jm, vf, vg, p7, jn, jo, vh, vi, p8, jp, jq, vj, vk, bd, vl i
	var vm, vn, vo, vp, p9, qa, w, x, y, z, A, C, D, E, F, vq i
	var vr, cq, qb, eP, eQ, eR, eS, eT, eU, eV, eW, eX, qc, bH, eY, cr i
	var eZ, jr, js, jt, e0, ju, cs, e1, qd, jv, qe, qf, vs, vt, qg, vu i
	var qh, jw, qi, jx, qj, qk, vv, ql, ax, bI, vw, vx, qm, qn, ct, qo i
	var qp, qq, e2, jy, qr, qs, qt, jz, qu, qv, vy, jA, qw, qx, qy, vz i
	var vA, qz, vB, qA, qB, jB, qC, vC, qD, qE, qF, qG, qH, jC, qI, jD i
	var qJ, qK, vD, qL, ay, bJ, vE, vF, qM, qN, cu, qO, qP, qQ, e3, jE i
	var qR, qS, qT, jF, qU, qV, be, qW, vG, vH, vI, e4, vJ, vK, qX, qY i
	var vL, vM, e5, jG, qZ, vN, cv, e6, vO, q0, vP, q1, q2, bf, bK, q3 i
	var vQ, q4, vR, vS, e7, vT, vU, vV, vW, vX, q5, vY, q6, vZ, q7, v0 i
	var v1, q8, q9, cw, ra, rb, v2, v3, rc, v4, v5, jH, jI, e8, rd, jJ i
	var v6, re, v7, rf, rg, rh, v8, bL i
	var v9, ri, rj, rk, rl, jK, rm, rn, ro, bg, wa, rp, rq, rr, rs, jL j
	var rt, ru, rv, bh, wb, rw, rx, ry, rz, jM, rA, rB, rC, bi, wc, rD j
	var rE, rF, rG, jN, rH, rI, rJ, bj, wd, rK, rL, rM, rN, jO, rO, rP j
	var rQ, bk, we, rR, rS, rT, rU, jP, rV, rW, rX, bl, wf, rY, rZ, r0 j
	var r1, jQ, r2, r3, r4, bm, wg, r5, r6, r7, r8, jR, r9, sa, sb, bn j
	var wh, sc, sd, se, sf, jS, sg, sh, si, bo, wi, sj, sk, sl, sm, jT j
	var sn, so, sp, bp, wj, sq, sr, ss, st, jU, su, sv, sw, bq, wk, sx j
	var sy, sz, sA, jV, sB, sC, sD, br, wl, sE, sF, sG, sH, jW, sI, sJ j
	var sK, bs, jX, jY j
	sL = m.G0
	d = sL - 560
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 552, 4))) = l1
	*I(p.Add(a, v(u(d))+548)) = 0
	s = l1 + l2
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	jZ = *I(p.Add(a, v(u(l0))+8))
	if l5 != 0 {
		goto b3
	}
	base.MemoryFill(m, l3, i(0), i(40))
	if e9 == 0 {
		be = l1
		goto U
	}
	if l2 != 0 {
		goto Y
	}
	be = l1
U:
	qW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if 12 < u(qW) {
		goto a
	}
	vG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if 23 < u(vG) {
		goto a
	}
	vH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if 59 < u(vH) {
		goto a
	}
	vI = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if 59 < u(vI) {
		goto a
	}
	if l7 == 11 {
		goto b4
	}
	e4 = l8
b5:
	vJ = *I(p.Add(a, u(l3)))
	if vJ|qW != 0 {
		qX = 1
		goto b6
	}
	vK = *I(p.Add(a, v(u(l3))+8))
	qX = base.B2i32(vK != 0)
b6:
	if qX == 0 {
		goto b7
	}
	if e4&17 == 1 {
		goto b8
	}
	qY = 32
	vL = *I(p.Add(a, v(u(l3))+4))
	if vL == 0 {
		bf = qY
		goto d
	}
	vM = *I(p.Add(a, v(u(l3))+8))
	if vM == 0 {
		bf = qY
		goto d
	}
b8:
	e5 = 0
	if e4&64 != 0 {
		bK = e5
		goto S
	}
	jG = *I(p.Add(a, v(u(l3))+4))
	if jG == 0 {
		bK = e5
		goto S
	}
	qZ = *I(p.Add(a, v(u(l3))+8))
	vN = i(*B(p.Add(a, base.MemoryEA(m, v(u(jG+i(k[0]))), 0, 1))))
	if u(qZ) <= u(vN) {
		bK = e5
		goto S
	}
	cv = 2
	if jG != cv {
		bf = cv
		goto d
	}
	e6 = *I(p.Add(a, u(l3)))
	if e6&3 != 0 {
		bf = cv
		goto d
	}
	vO = base.I32_rem_u_s(e6, i(100))
	if vO != 0 {
		q1 = 1
		goto b9
	}
	q0 = 0
	vP = base.I32_rem_u_s(e6, i(400))
	q1 = base.B2i32(e6 != q0) & base.B2i32(vP == q0)
b9:
	if qZ != 29 {
		bf = cv
		goto d
	}
	if q1 == 0 {
		bf = cv
		goto d
	}
	bK = e5
S:
	if bK != 0 {
		goto a
	}
	q3 = 0
	if be == s {
		bL = q3
		goto T
	}
	vQ = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	q4 = vQ + 1
	vR = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	vS = i(*B(p.Add(a, base.MemoryEA(m, v(u(q4+vR)), 0, 1))))
	if vS&8 == 0 {
		goto ca
	}
	e7 = be + 1
cb:
	if e7 == s {
		bL = q3
		goto T
	}
	vT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e7)), 0, 1))))
	vU = i(*B(p.Add(a, base.MemoryEA(m, v(u(q4+vT)), 0, 1))))
	if vU&8 != 0 {
		e7 = e7 + 1
		goto cb
	}
ca:
	vV = m.G1
	vW = *I(p.Add(a, base.MemoryEA(m, v(u(vV+384)), 0, 4)))
	vX = 0
	q5 = d + 16
	vY = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	q6 = Fn65624(m, q5, 511, vY, l1, l2, 15078284, d+556)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto c
	}
	q7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q5+q6)), 0, 1))) = b(q7)
	*I(p.Add(a, v(u(d))+528)) = q6
	v0 = Fn27278(m, vW, 1, d+16, l4, q7)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto c
	}
	if v0 == 0 {
		bL = vX
		goto T
	}
a:
	q8 = 127
	if u(l2) < u(q8) {
		goto cc
	}
	q9 = q8
cd:
	cw = 0
ce:
	ra = d + 16 + cw
	if q9 == cw {
		goto cf
	}
	rb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+cw)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ra)), 0, 1))) = b(rb)
	if rb != 0 {
		cw = cw + 1
		goto ce
	}
cg:
	v3 = m.G1
	rc = *I(p.Add(a, base.MemoryEA(m, v(u(v3+384)), 0, 4)))
	v4 = *I(p.Add(a, base.MemoryEA(m, v(u(rc)), 1756, 4)))
	v5 = *I(p.Add(a, base.MemoryEA(m, v(u(v4)), 52, 4)))
	jH = 1411
	jI = 0
	e8 = -40
ch:
	rd = *I(p.Add(a, base.MemoryEA(m, v(u(e8+i(k[1]))), 0, 4)))
	jJ = *I(p.Add(a, base.MemoryEA(m, v(u(e8+i(k[2]))), 0, 4)))
	if jH < jJ {
		goto Z
	}
	if rd+jJ <= jH {
		goto Z
	}
	v6 = *I(p.Add(a, base.MemoryEA(m, v(u(v5)), 4, 4)))
	re = 2
	v7 = *I(p.Add(a, base.MemoryEA(m, v(u(v6+(jH-jJ)<<(uint(re)%32)+jI<<(uint(re)%32))), 0, 4)))
	rg = v7
ci:
	*I(p.Add(a, v(u(d))+8)) = 378099
	*I(p.Add(a, u(d))) = l6
	*I(p.Add(a, v(u(d))+4)) = d + 16
	rh = 1
	Fn25222(m, rc, rh, 1411, rg, d)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto c
	}
	bL = rh
T:
	m.G0 = d + 560
	return bL
cj:
	if eZ < 1 {
		goto aa
	}
	qe = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	qf = qe + -1
	vs = base.I32_div_s(qf, i(4))
	vt = base.I32_div_s(qf, i(100))
	qg = 3
	vu = base.I32_div_s(vt*qg+qg, i(-4))
	qh = eZ + qe*365 + vs + vu
	if u(qh+-3652425) < 4291314872 {
		goto a
	}
	jX = base.I64_extend_i32_u(qh + 0)
	if 18446744073705899481 < v(jX+-3652500) {
		goto ck
	}
	jw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = jw
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = jw
	*I(p.Add(a, u(l3))) = jw
aa:
	if eY < 0 {
		be = bH
		goto U
	}
	if cr == 0 {
		be = bH
		goto U
	}
	if jt&1 == 0 {
		goto cl
	}
	if cs < 0 {
		goto a
	}
	if (e0^js)&1 == 0 {
		jA = cs
		goto ab
	}
	goto a
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = jv
	bL = 0
	goto T
Y:
	j0 = jZ + e9
	W = l3 + 4
	bt = l3 + 8
	fa = -1
	fb = s + fa
	aM = 0
	j1 = l1
	cx = jZ
	h = fa
	t = aM
	l = aM
	f = aM
	n = aM
	o = aM
	q = aM
	g = aM
	r = fa
cm:
	sM = *I(p.Add(a, base.MemoryEA(m, 108, 15060140, 4)))
	sN = *I(p.Add(a, base.MemoryEA(m, v(u(sM)), 104, 4)))
	cy = m.T0[sN].(func(*base.Module, i, i, i, i) i)(m, 15060140, j1, s, 2)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto c
	}
	cz = *I(p.Add(a, v(u(d))+552))
	c = cy + cz
	*I(p.Add(a, v(u(d))+552)) = c
	if u(s) <= u(c) {
		bH = c
		eY = h
		cr = t
		eZ = l
		jr = f
		js = n
		jt = o
		e0 = q
		ju = g
		cs = r
		goto W
	}
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))))
	if fc != 37 {
		goto ac
	}
	fd = cx + 1
	if fd == j0 {
		goto ac
	}
	*I(p.Add(a, v(u(d))+548)) = 0
	e = s - c
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(fd)), 0, 1))))
	switch bM + -46 {
	case 0:
		goto cn
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 23, 24, 25, 28, 29, 30, 32, 33, 34, 35, 36, 44, 45, 46, 47, 48, 49, 50, 57, 64, 65, 67, 70:
		goto a
	case 18:
		goto co
	case 22:
		goto cp
	case 26, 61:
		my = g
		goto ad
	case 27, 58, 62:
		goto cq
	case 31:
		goto cr
	case 37, 69:
		goto cs
	case 38:
		goto ct
	case 39, 40, 71, 72:
		goto cu
	case 41:
		goto cv
	case 42, 74:
		goto cw
	case 43:
		goto cx
	case 51:
		goto cy
	case 52:
		goto cz
	case 53, 63:
		goto cA
	case 54, 55:
		goto cB
	case 56:
		goto cC
	case 59:
		goto cD
	case 60:
		goto cE
	case 66:
		goto cF
	case 68:
		goto cG
	case 73:
		goto cH
	case 75:
		goto cI
	default:
	}
	if bM != 35 {
		goto a
	}
	sP = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	j2 = sP + 1
	sQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	sR = i(*B(p.Add(a, base.MemoryEA(m, v(u(j2+sQ)), 0, 1))))
	if sR&4 == 0 {
		bd = c
		goto e
	}
	p8 = c
	jp = fb - cy - cz
cJ:
	if jp == 0 {
		goto X
	}
	jq = p8 + 1
	vj = i(*B(p.Add(a, base.MemoryEA(m, v(u(jq)), 0, 1))))
	vk = i(*B(p.Add(a, base.MemoryEA(m, v(u(j2+vj)), 0, 1))))
	if vk&4 == 0 {
		bd = jq
		goto e
	}
	p8 = jq
	jp = jp + -1
	goto cJ
b3:
	if e9 == 0 {
		jv = l1
		goto V
	}
	if l2 == 0 {
		jv = l1
		goto V
	}
	goto Y
W:
	if ju&1 == 0 {
		goto cK
	}
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if u(e1+-13) < 4294967284 {
		goto a
	}
	if u(e1) < 12 {
		goto cL
	}
	qd = e1 + -12
cM:
	*I(p.Add(a, v(u(l3))+12)) = qd + jr
cK:
	if l5 == 0 {
		goto cj
	}
	jv = bH
	goto V
cN:
	bH = cq
	eY = eP
	cr = eQ
	eZ = eR
	jr = eS
	js = eT
	jt = eU
	e0 = eV
	ju = eW
	cs = eX
	goto W
c:
	return 0
ae:
	qc = qb + 1
	if qc == j0 {
		bH = cq
		eY = eP
		cr = eQ
		eZ = eR
		jr = eS
		js = eT
		jt = eU
		e0 = eV
		ju = eW
		cs = eX
		goto W
	}
	if cq != s {
		j1 = cq
		cx = qc
		h = eP
		t = eQ
		l = eR
		f = eS
		n = eT
		o = eU
		q = eV
		g = eW
		r = eX
		goto cm
	}
	goto cN
b:
	vq = *I(p.Add(a, v(u(d))+548))
	if vq != 0 {
		goto a
	}
	vr = *I(p.Add(a, v(u(d))+552))
	cq = vr
	qb = fd
	eP = w
	eQ = x
	eR = y
	eS = z
	eT = A
	eU = C
	eV = D
	eW = E
	eX = F
	goto ae
ac:
	vn = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	vo = i(*B(p.Add(a, base.MemoryEA(m, v(u(vn+fc)), 1, 1))))
	if vo&8 != 0 {
		qa = c
		goto cO
	}
	vp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if vp != fc {
		goto a
	}
	p9 = c + 1
	*I(p.Add(a, v(u(d))+552)) = p9
	qa = p9
cO:
	cq = qa
	qb = cx
	eP = h
	eQ = t
	eR = l
	eS = f
	eT = n
	eU = o
	eV = q
	eW = g
	eX = r
	goto ae
af:
	bL = 1
	goto T
cG:
	vl = Fn11673(m, 9820604, c, e, l3, l4, d+552, 397532, l7, l8)
	a = m.M
	vm = m.ExcPending
	if vm != 0 {
		goto c
	}
	if vl == 0 {
		w = h
		x = t
		y = l
		z = f
		A = n
		C = o
		D = q
		E = g
		F = r
		goto b
	}
	goto af
e:
	*I(p.Add(a, v(u(d))+552)) = bd
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
X:
	bd = s
	goto e
cP:
	p7 = c
	jn = fb - cy - cz
cQ:
	if jn == 0 {
		goto X
	}
	jo = p7 + 1
	vh = i(*B(p.Add(a, base.MemoryEA(m, v(u(jo)), 0, 1))))
	vi = i(*B(p.Add(a, base.MemoryEA(m, v(u(j3+vh)), 0, 1))))
	if vi&3 == 0 {
		bd = jo
		goto e
	}
	p7 = jo
	jn = jn + -1
	goto cQ
cR:
	p6 = c
	jl = fb - cy - cz
cS:
	if jl == 0 {
		goto X
	}
	jm = p6 + 1
	vf = i(*B(p.Add(a, base.MemoryEA(m, v(u(jm)), 0, 1))))
	vg = i(*B(p.Add(a, base.MemoryEA(m, v(u(j4+vf)), 0, 1))))
	if vg&16 == 0 {
		bd = jm
		goto e
	}
	p6 = jm
	jl = jl + -1
	goto cS
ct:
	vd = Fn11673(m, 9820620, c, e, l3, l4, d+552, 397532, l7, l8)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto c
	}
	if vd == 0 {
		w = h
		x = t
		y = l
		z = f
		A = n
		C = o
		D = q
		E = g
		F = r
		goto b
	}
	goto af
cw:
	pG = 4
	if e < pG {
		goto cT
	}
	pH = pG
cU:
	*I(p.Add(a, v(u(d))+16)) = c + pH
	pI = 16
	cn = d + pI
	eF = d + 548
	u4 = m.G0
	pJ = u4 - pI
	if cn != 0 {
		goto cV
	}
	co = c
cW:
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 1))))
	if eG == 9 {
		goto ag
	}
	if eG == 32 {
		goto ag
	}
	if eG == 0 {
		goto cX
	}
	av = pJ + 12
	cp = co
	bb = eG
	V = co + 65535
cY:
	if bb != 45 {
		goto cZ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 4))) = -1
	pL = cp + 1
	if pL == V {
		bG = av
		goto f
	}
	i4 = pL
	pO = 8
	pP = 368547758
	pQ = 92233720
c0:
	u5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i4)), 0, 1))))
	i5 = u5
	eI = i4
	pR = pO
	i6 = pP
	eJ = pQ
c1:
	if i5&255 != 48 {
		goto c2
	}
	i7 = eI
c3:
	eK = i7 + 1
	if eK != V {
		goto c4
	}
	jk = 0
	p5 = V
c5:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = p5
	if bb == 45 {
		goto c6
	}
	sK = base.I64_extend_i32_u(jk)
c7:
	bs = sK
g:
	vc = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = vc
	w = h
	x = t
	y = l
	z = f
	A = base.B2i32(bM == 88)
	C = o
	D = q
	E = g
	F = base.I32_wrap_i64(bs)
	goto b
cu:
	pf = 2
	if e < pf {
		goto c8
	}
	pg = pf
c9:
	*I(p.Add(a, v(u(d))+16)) = c + pg
	ph = 16
	ck = d + ph
	eu = d + 548
	uV = m.G0
	pi = uV - ph
	if ck != 0 {
		goto da
	}
	cl = c
db:
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 1))))
	if ev == 9 {
		goto ah
	}
	if ev == 32 {
		goto ah
	}
	if ev == 0 {
		goto dc
	}
	at = pi + 12
	cm = cl
	a9 = ev
	T = cl + 65535
dd:
	if a9 != 45 {
		goto de
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(eu)), 0, 4))) = -1
	pk = cm + 1
	if pk == T {
		bF = at
		goto h
	}
	iL = pk
	pn = 8
	po = 368547758
	pp = 92233720
df:
	uW = i(*B(p.Add(a, base.MemoryEA(m, v(u(iL)), 0, 1))))
	iM = uW
	ex = iL
	pq = pn
	iN = po
	ey = pp
dg:
	if iM&255 != 48 {
		goto dh
	}
	iO = ex
di:
	ez = iO + 1
	if ez != T {
		goto dj
	}
	i1 = 0
	pE = T
dk:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = pE
	if a9 == 45 {
		goto dl
	}
	sD = base.I64_extend_i32_u(i1)
dm:
	br = sD
i:
	eE = base.I32_wrap_i64(br)
	if eE < 0 {
		goto a
	}
	if 53 < u(eE) {
		goto a
	}
	pF = bM & 223
	if base.B2i32(pF == 86)&base.B2i32(eE == 0) != 0 {
		goto a
	}
	u3 = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = u3
	w = eE
	x = t
	y = l
	z = f
	A = n
	C = base.B2i32(pF == 86)
	D = base.B2i32(u((bM+-85)&255) < 2)
	E = g
	F = r
	goto b
cE:
	oP = 3
	if e < oP {
		goto dn
	}
	oQ = oP
do:
	*I(p.Add(a, v(u(d))+16)) = c + oQ
	oR = 16
	ch = d + oR
	ek = d + 548
	uM = m.G0
	oS = uM - oR
	if ch != 0 {
		goto dp
	}
	ci = c
dq:
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))))
	if el == 9 {
		goto ai
	}
	if el == 32 {
		goto ai
	}
	if el == 0 {
		goto dr
	}
	ar = oS + 12
	cj = ci
	a7 = el
	S = ci + 65535
ds:
	if a7 != 45 {
		goto dt
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4))) = -1
	oU = cj + 1
	if oU == S {
		bE = ar
		goto j
	}
	is = oU
	oX = 8
	oY = 368547758
	oZ = 92233720
du:
	uN = i(*B(p.Add(a, base.MemoryEA(m, v(u(is)), 0, 1))))
	it = uN
	en = is
	o0 = oX
	iu = oY
	eo = oZ
dv:
	if it&255 != 48 {
		goto dw
	}
	iv = en
dx:
	ep = iv + 1
	if ep != S {
		goto dy
	}
	iI = 0
	pe = S
dz:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = pe
	if a7 == 45 {
		goto dA
	}
	sw = base.I64_extend_i32_u(iI)
dB:
	bq = sw
k:
	uU = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = uU
	w = h
	x = t
	y = base.I32_wrap_i64(bq)
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
cH:
	*I(p.Add(a, v(u(d))+16)) = c + 1
	oq = 16
	ce = d + oq
	ea = d + 548
	uD = m.G0
	or = uD - oq
	if ce != 0 {
		goto dC
	}
	cf = c
dD:
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 1))))
	if eb == 9 {
		goto aj
	}
	if eb == 32 {
		goto aj
	}
	if eb == 0 {
		goto dE
	}
	ap = or + 12
	cg = cf
	a5 = eb
	R = cf + 65535
dF:
	if a5 != 45 {
		goto dG
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ea)), 0, 4))) = -1
	ot = cg + 1
	if ot == R {
		bD = ap
		goto l
	}
	h7 = ot
	ow = 8
	ox = 368547758
	oy = 92233720
dH:
	uE = i(*B(p.Add(a, base.MemoryEA(m, v(u(h7)), 0, 1))))
	h8 = uE
	ed = h7
	oz = ow
	h9 = ox
	ee = oy
dI:
	if h8&255 != 48 {
		goto dJ
	}
	ia = ed
dK:
	ef = ia + 1
	if ef != R {
		goto dL
	}
	io = 0
	oN = R
dM:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = oN
	if a5 == 45 {
		goto dN
	}
	sp = base.I64_extend_i32_u(io)
dO:
	bp = sp
m:
	ip = base.I32_wrap_i64(bp)
	if 6 < u(ip) {
		goto a
	}
	uL = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = uL
	if ip != 0 {
		goto dP
	}
	oO = 7
dQ:
	w = h
	x = oO
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
cy:
	uz = *I(p.Add(a, base.MemoryEA(m, 0, 14816060, 4)))
	if u(s) <= u(c) {
		d9 = c
		goto ak
	}
	uA = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	d8 = c
dR:
	uB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 1))))
	uC = i(*B(p.Add(a, base.MemoryEA(m, v(u(uA+1+uB)), 0, 1))))
	if uC&3 == 0 {
		d9 = d8
		goto ak
	}
	oo = d8 + 1
	if oo != s {
		d8 = oo
		goto dR
	}
	d9 = s
ak:
	op = 1
	h4 = Fn27603(m, uz, c, d9-c, op)
	a = m.M
	if h4 < op {
		goto dS
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+552)), 0, 4))) = d9
dS:
	if 1 <= h4 {
		w = h
		x = h4
		y = l
		z = f
		A = n
		C = o
		D = q
		E = g
		F = r
		goto b
	}
	goto a
cv:
	uv = *I(p.Add(a, base.MemoryEA(m, 0, 14816056, 4)))
	if u(s) <= u(c) {
		d7 = c
		goto al
	}
	uw = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	d6 = c
dT:
	ux = i(*B(p.Add(a, base.MemoryEA(m, v(u(d6)), 0, 1))))
	uy = i(*B(p.Add(a, base.MemoryEA(m, v(u(uw+1+ux)), 0, 1))))
	if uy&3 == 0 {
		d7 = d6
		goto al
	}
	om = d6 + 1
	if om != s {
		d6 = om
		goto dT
	}
	d7 = s
al:
	on = 1
	h3 = Fn27603(m, uv, c, d7-c, on)
	a = m.M
	if h3 < on {
		goto dU
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+552)), 0, 4))) = d7
dU:
	if 1 <= h3 {
		w = h
		x = h3
		y = l
		z = f
		A = n
		C = o
		D = q
		E = g
		F = r
		goto b
	}
	goto a
cF:
	oi = 1
	if base.B2i32(oi < e)&g != oi {
		goto a
	}
	oj = 2
	un = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	uo = *I(p.Add(a, base.MemoryEA(m, v(u(un)), 8, 4)))
	up = m.T0[uo].(func(*base.Module, i, i, i, i, i, i) i)(m, 15078284, c, oj, 863610, oj, 0)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto c
	}
	if up != 0 {
		goto dV
	}
	ol = 12
dW:
	*I(p.Add(a, v(u(d))+552)) = c + 2
	w = h
	x = t
	y = l
	z = ol
	A = n
	C = o
	D = q
	E = 1
	F = r
	goto b
cC:
	nP = 6
	if nP < e {
		goto dX
	}
	nQ = s
dY:
	*I(p.Add(a, v(u(d))+16)) = nQ
	nR = 16
	cb = d + nR
	dW = d + 548
	ue = m.G0
	nS = ue - nR
	if cb != 0 {
		goto dZ
	}
	cc = c
d0:
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 1))))
	if dX == 9 {
		goto am
	}
	if dX == 32 {
		goto am
	}
	if dX == 0 {
		goto d1
	}
	an = nS + 12
	cd = cc
	a3 = dX
	Q = cc + 65535
d2:
	if a3 != 45 {
		goto d3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dW)), 0, 4))) = -1
	nU = cd + 1
	if nU == Q {
		bC = an
		goto n
	}
	hM = nU
	nX = 8
	nY = 368547758
	nZ = 92233720
d4:
	uf = i(*B(p.Add(a, base.MemoryEA(m, v(u(hM)), 0, 1))))
	hN = uf
	dZ = hM
	n0 = nX
	hO = nY
	d0 = nZ
d5:
	if hN&255 != 48 {
		goto d6
	}
	hP = dZ
d7:
	d1 = hP + 1
	if d1 != Q {
		goto d8
	}
	h2 = 0
	oe = Q
d9:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = oe
	if a3 == 45 {
		goto ea
	}
	si = base.I64_extend_i32_u(h2)
eb:
	bo = si
o:
	of = base.I32_wrap_i64(bo)
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4))) = of
	og = *I(p.Add(a, v(u(d))+16))
	oh = c - og + 6
	if oh < 1 {
		goto ec
	}
	um = *I(p.Add(a, base.MemoryEA(m, v(u(oh<<3)), 14720976, 4)))
	*I(p.Add(a, v(u(l3))+24)) = um * of
ec:
	*I(p.Add(a, v(u(d))+552)) = og
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
cs:
	np = 2
	if e < np {
		goto ed
	}
	nq = np
ee:
	*I(p.Add(a, v(u(d))+16)) = c + nq
	nr = 16
	b8 = d + nr
	dM = d + 548
	t5 = m.G0
	ns = t5 - nr
	if b8 != 0 {
		goto ef
	}
	b9 = c
eg:
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 1))))
	if dN == 9 {
		goto an
	}
	if dN == 32 {
		goto an
	}
	if dN == 0 {
		goto eh
	}
	al = ns + 12
	ca = b9
	a1 = dN
	P = b9 + 65535
ei:
	if a1 != 45 {
		goto ej
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4))) = -1
	nu = ca + 1
	if nu == P {
		bB = al
		goto p
	}
	ht = nu
	nx = 8
	ny = 368547758
	nz = 92233720
ek:
	t6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ht)), 0, 1))))
	hu = t6
	dP = ht
	nA = nx
	hv = ny
	dQ = nz
el:
	if hu&255 != 48 {
		goto em
	}
	hw = dP
en:
	dR = hw + 1
	if dR != P {
		goto eo
	}
	hJ = 0
	nO = P
ep:
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = nO
	if a1 == 45 {
		goto eq
	}
	sb = base.I64_extend_i32_u(hJ)
er:
	bn = sb
q:
	*U(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4))) = u(bn)
	ud = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = ud
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
cD:
	mZ = 2
	if e < mZ {
		goto es
	}
	m0 = mZ
et:
	*I(p.Add(a, v(u(d))+16)) = c + m0
	m1 = 16
	b5 = d + m1
	dC = d + 548
	tW = m.G0
	m2 = tW - m1
	if b5 != 0 {
		goto eu
	}
	b6 = c
ev:
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))))
	if dD == 9 {
		goto ao
	}
	if dD == 32 {
		goto ao
	}
	if dD == 0 {
		goto ew
	}
	aj = m2 + 12
	b7 = b6
	aZ = dD
	O = b6 + 65535
ex:
	if aZ != 45 {
		goto ey
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4))) = -1
	m4 = b7 + 1
	if m4 == O {
		bA = aj
		goto r
	}
	ha = m4
	m7 = 8
	m8 = 368547758
	m9 = 92233720
ez:
	tX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ha)), 0, 1))))
	hb = tX
	dF = ha
	na = m7
	hc = m8
	dG = m9
eA:
	if hb&255 != 48 {
		goto eB
	}
	hd = dF
eC:
	dH = hd + 1
	if dH != O {
		goto eD
	}
	hq = 0
	no = O
eE:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = no
	if aZ == 45 {
		goto eF
	}
	r4 = base.I64_extend_i32_u(hq)
eG:
	bm = r4
s:
	*U(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4))) = u(bm)
	t4 = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = t4
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
ad:
	mz = 2
	if e < mz {
		goto eH
	}
	mA = mz
eI:
	*I(p.Add(a, v(u(d))+16)) = c + mA
	mB = 16
	b2 = d + mB
	ds = d + 548
	tN = m.G0
	mC = tN - mB
	if b2 != 0 {
		goto eJ
	}
	b3 = c
eK:
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 1))))
	if dt == 9 {
		goto ap
	}
	if dt == 32 {
		goto ap
	}
	if dt == 0 {
		goto eL
	}
	ah = mC + 12
	b4 = b3
	aX = dt
	N = b3 + 65535
eM:
	if aX != 45 {
		goto eN
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 4))) = -1
	mE = b4 + 1
	if mE == N {
		bz = ah
		goto t
	}
	gR = mE
	mH = 8
	mI = 368547758
	mJ = 92233720
eO:
	tO = i(*B(p.Add(a, base.MemoryEA(m, v(u(gR)), 0, 1))))
	gS = tO
	dv = gR
	mK = mH
	gT = mI
	dw = mJ
eP:
	if gS&255 != 48 {
		goto eQ
	}
	gU = dv
eR:
	dx = gU + 1
	if dx != N {
		goto eS
	}
	g7 = 0
	mY = N
eT:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = mY
	if aX == 45 {
		goto eU
	}
	rX = base.I64_extend_i32_u(g7)
eV:
	bl = rX
u:
	*U(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4))) = u(bl)
	tV = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = tV
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = my
	F = r
	goto b
cq:
	my = 1
	goto ad
cp:
	lV = 2
	if e < lV {
		goto eW
	}
	lW = lV
eX:
	*I(p.Add(a, v(u(d))+16)) = c + lW
	lX = 16
	bZ = d + lX
	di = d + 548
	tF = m.G0
	lY = tF - lX
	if bZ != 0 {
		goto eY
	}
	b0 = c
eZ:
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 1))))
	if dj == 9 {
		goto aq
	}
	if dj == 32 {
		goto aq
	}
	if dj == 0 {
		goto e0
	}
	af = lY + 12
	b1 = b0
	aV = dj
	L = b0 + 65535
e1:
	if aV != 45 {
		goto e2
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 4))) = -1
	l9 = b1 + 1
	if l9 == L {
		by = af
		goto v
	}
	gy = l9
	mc = 8
	md = 368547758
	me = 92233720
e3:
	tG = i(*B(p.Add(a, base.MemoryEA(m, v(u(gy)), 0, 1))))
	gz = tG
	dl = gy
	mf = mc
	gA = md
	dm = me
e4:
	if gz&255 != 48 {
		goto e5
	}
	gB = dl
e6:
	dn = gB + 1
	if dn != L {
		goto e7
	}
	gO = 0
	mt = L
e8:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = mt
	if aV == 45 {
		goto e9
	}
	rQ = base.I64_extend_i32_u(gO)
fa:
	bk = rQ
w:
	*U(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = u(bk)
	mu = *I(p.Add(a, v(u(d))+16))
	mv = s - mu
	mw = 2
	if mv < mw {
		goto fb
	}
	mx = mw
fc:
	*I(p.Add(a, v(u(d))+552)) = mu + mx
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
cB:
	lv = 2
	if e < lv {
		goto fd
	}
	lw = lv
fe:
	*I(p.Add(a, v(u(d))+16)) = c + lw
	lx = 16
	bW = d + lx
	c8 = d + 548
	tw = m.G0
	ly = tw - lx
	if bW != 0 {
		goto ff
	}
	bX = c
fg:
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 1))))
	if c9 == 9 {
		goto ar
	}
	if c9 == 32 {
		goto ar
	}
	if c9 == 0 {
		goto fh
	}
	ad = ly + 12
	bY = bX
	aT = c9
	K = bX + 65535
fi:
	if aT != 45 {
		goto fj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4))) = -1
	lA = bY + 1
	if lA == K {
		bx = ad
		goto x
	}
	ge = lA
	lD = 8
	lE = 368547758
	lF = 92233720
fk:
	tx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ge)), 0, 1))))
	gf = tx
	db = ge
	lG = lD
	gg = lE
	dc = lF
fl:
	if gf&255 != 48 {
		goto fm
	}
	gh = db
fn:
	dd = gh + 1
	if dd != K {
		goto fo
	}
	gv = 0
	lU = K
fp:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = lU
	if aT == 45 {
		goto fq
	}
	rJ = base.I64_extend_i32_u(gv)
fr:
	bj = rJ
y:
	*U(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = u(bj)
	tE = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = tE
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
cz:
	ts = *I(p.Add(a, base.MemoryEA(m, 0, 14816052, 4)))
	if u(s) <= u(c) {
		c7 = c
		goto as
	}
	tt = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	c6 = c
fs:
	tu = i(*B(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 1))))
	tv = i(*B(p.Add(a, base.MemoryEA(m, v(u(tt+1+tu)), 0, 1))))
	if tv&3 == 0 {
		c7 = c6
		goto as
	}
	lt = c6 + 1
	if lt != s {
		c6 = lt
		goto fs
	}
	c7 = s
as:
	lu = 1
	gb = Fn27603(m, ts, c, c7-c, lu)
	a = m.M
	if gb < lu {
		goto ft
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+552)), 0, 4))) = c7
ft:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = gb
	if gb != 0 {
		w = h
		x = t
		y = l
		z = f
		A = n
		C = o
		D = q
		E = g
		F = r
		goto b
	}
	goto a
cr:
	to = *I(p.Add(a, base.MemoryEA(m, 0, 14816048, 4)))
	if u(s) <= u(c) {
		c5 = c
		goto at
	}
	tp = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	c4 = c
fu:
	tq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 1))))
	tr = i(*B(p.Add(a, base.MemoryEA(m, v(u(tp+1+tq)), 0, 1))))
	if tr&3 == 0 {
		c5 = c4
		goto at
	}
	lr = c4 + 1
	if lr != s {
		c4 = lr
		goto fu
	}
	c5 = s
at:
	ls = 1
	ga = Fn27603(m, to, c, c5-c, ls)
	a = m.M
	if ga < ls {
		goto fv
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+552)), 0, 4))) = c5
fv:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = ga
	if ga != 0 {
		w = h
		x = t
		y = l
		z = f
		A = n
		C = o
		D = q
		E = g
		F = r
		goto b
	}
	goto a
cA:
	k1 = 2
	if e < k1 {
		goto fw
	}
	k2 = k1
fx:
	*I(p.Add(a, v(u(d))+16)) = c + k2
	k3 = 16
	bT = d + k3
	cU = d + 548
	tf = m.G0
	k4 = tf - k3
	if bT != 0 {
		goto fy
	}
	bU = c
fz:
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 1))))
	if cV == 9 {
		goto au
	}
	if cV == 32 {
		goto au
	}
	if cV == 0 {
		goto fA
	}
	ab = k4 + 12
	bV = bU
	aR = cV
	J = bU + 65535
fB:
	if aR != 45 {
		goto fC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4))) = -1
	k6 = bV + 1
	if k6 == J {
		bw = ab
		goto z
	}
	fT = k6
	k9 = 8
	la = 368547758
	lb = 92233720
fD:
	tg = i(*B(p.Add(a, base.MemoryEA(m, v(u(fT)), 0, 1))))
	fU = tg
	cX = fT
	lc = k9
	fV = la
	cY = lb
fE:
	if fU&255 != 48 {
		goto fF
	}
	fW = cX
fG:
	cZ = fW + 1
	if cZ != J {
		goto fH
	}
	f9 = 0
	lq = J
fI:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = lq
	if aR == 45 {
		goto fJ
	}
	rC = base.I64_extend_i32_u(f9)
fK:
	bi = rC
A:
	*U(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = u(bi)
	tn = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = tn
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
cI:
	ky = 2
	if e < ky {
		goto fL
	}
	kz = ky
fM:
	*I(p.Add(a, v(u(d))+16)) = c + kz
	kA = 16
	bQ = d + kA
	cK = d + 548
	s6 = m.G0
	kB = s6 - kA
	if bQ != 0 {
		goto fN
	}
	bR = c
fO:
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 1))))
	if cL == 9 {
		goto av
	}
	if cL == 32 {
		goto av
	}
	if cL == 0 {
		goto fP
	}
	Z = kB + 12
	bS = bR
	aP = cL
	H = bR + 65535
fQ:
	if aP != 45 {
		goto fR
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 4))) = -1
	kD = bS + 1
	if kD == H {
		bv = Z
		goto B
	}
	fA = kD
	kG = 8
	kH = 368547758
	kI = 92233720
fS:
	s7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(fA)), 0, 1))))
	fB = s7
	cN = fA
	kJ = kG
	fC = kH
	cO = kI
fT:
	if fB&255 != 48 {
		goto fU
	}
	fD = cN
fV:
	cP = fD + 1
	if cP != H {
		goto fW
	}
	fQ = 0
	kX = H
fX:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = kX
	if aP == 45 {
		goto fY
	}
	rv = base.I64_extend_i32_u(fQ)
fZ:
	bh = rv
C:
	kY = base.I32_wrap_i64(bh)
	kZ = kY + 1900
	if u(kZ) < 1970 {
		goto f0
	}
	k0 = kZ
f1:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k0
	te = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+552)) = te
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
cx:
	j5 = 4
	if e < j5 {
		goto f2
	}
	j6 = j5
f3:
	*I(p.Add(a, v(u(d))+16)) = c + j6
	j7 = 16
	bN = d + j7
	cA = d + 548
	sY = m.G0
	j8 = sY - j7
	if bN != 0 {
		goto f4
	}
	bO = c
f5:
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 1))))
	if cB == 9 {
		goto aw
	}
	if cB == 32 {
		goto aw
	}
	if cB == 0 {
		goto f6
	}
	X = j8 + 12
	bP = bO
	aN = cB
	G = bO + 65535
f7:
	if aN != 45 {
		goto f8
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4))) = -1
	ka = bP + 1
	if ka == G {
		bu = X
		goto D
	}
	fg = ka
	kd = 8
	ke = 368547758
	kf = 92233720
f9:
	sZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(fg)), 0, 1))))
	fh = sZ
	cD = fg
	kg = kd
	fi = ke
	cE = kf
ga:
	if fh&255 != 48 {
		goto gb
	}
	fj = cD
gc:
	cF = fj + 1
	if cF != G {
		goto gd
	}
	fw = 0
	ku = G
ge:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = ku
	if aN == 45 {
		goto gf
	}
	ro = base.I64_extend_i32_u(fw)
gg:
	bg = ro
E:
	fx = base.I32_wrap_i64(bg)
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = fx
	kv = *I(p.Add(a, v(u(d))+16))
	if 2 < kv-c {
		goto gh
	}
	kw = fx + 1900
	if u(kw) < 1970 {
		goto gi
	}
	kx = kw
gj:
	*I(p.Add(a, u(l3))) = kx
gh:
	*I(p.Add(a, v(u(d))+552)) = kv
	w = h
	x = t
	y = l
	z = f
	A = n
	C = o
	D = q
	E = g
	F = r
	goto b
cn:
	sV = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	j4 = sV + 1
	sW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	sX = i(*B(p.Add(a, base.MemoryEA(m, v(u(j4+sW)), 0, 1))))
	if sX&16 == 0 {
		bd = c
		goto e
	}
	goto cR
co:
	sS = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	j3 = sS + 1
	sT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	sU = i(*B(p.Add(a, base.MemoryEA(m, v(u(j3+sT)), 0, 1))))
	if sU&3 == 0 {
		bd = c
		goto e
	}
	goto cP
f2:
	j6 = e
	goto f3
ax:
	fw = ks
	ku = kt
	goto ge
F:
	*I(p.Add(a, u(cA))) = 34
	if aN == 45 {
		goto gk
	}
	rn = -1
gl:
	bg = rn
	goto E
ay:
	bg = rm
	goto E
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4))) = 33
	rm = 0
	goto ay
f4:
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	if c == fe {
		bu = bN
		goto D
	}
	cC = c
gm:
	ff = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 1))))
	if ff == 32 {
		goto gn
	}
	if ff != 9 {
		X = bN
		bP = cC
		aN = ff
		G = fe
		goto f7
	}
gn:
	j9 = cC + 1
	if j9 != fe {
		cC = j9
		goto gm
	}
	bu = bN
	goto D
f6:
	bu = j8 + 12
	goto D
aw:
	bO = bO + 1
	goto f5
f8:
	*I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4))) = 0
	kb = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 1))))
	if kb != 43 {
		fh = kb
		cD = bP
		kg = 15
		fi = 737095516
		cE = 184467440
		goto ga
	}
	kc = bP + 1
	if kc == G {
		bu = X
		goto D
	}
	fg = kc
	kd = 15
	ke = 737095516
	kf = 184467440
	goto f9
az:
	if u(G) < u(fl) {
		goto gp
	}
	fm = fl
gq:
	if cG == fm {
		Y = fk
		az = cG
		goto gr
	}
	fn = fk
	cH = cG
gs:
	s1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 1))))
	ki = (s1 + -48) & 255
	if 9 < u(ki) {
		ks = fn
		kt = cH
		goto ax
	}
	kj = fn*10 + ki
	fo = cH + 1
	if fo != fm {
		fn = kj
		cH = fo
		goto gs
	}
	Y = kj
	az = fo
gr:
	if az == G {
		ks = Y
		kt = az
		goto ax
	}
	kk = az + 9
	if u(G) < u(kk) {
		goto gt
	}
	fp = kk
gu:
	kl = 0
	fq = kl
	fr = kl
gv:
	km = az + fq
	s2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(km)), 0, 1))))
	kn = (s2 + -48) & 255
	if 9 < u(kn) {
		fs = km
		ko = fr
		goto gw
	}
	aO = fr*10 + kn
	cI = fq + 1
	cJ = az + cI
	if cJ != fp {
		fq = cI
		fr = aO
		goto gv
	}
	if fp != G {
		goto gx
	}
	if cI == 9 {
		goto aA
	}
	fs = cJ
	ko = aO
gw:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = fs
	v9 = j(*U(p.Add(a, base.MemoryEA(m, v(u((fs-az)<<2)), 14720672, 4))))
	ri = v9*base.I64_extend_i32_u(Y) + base.I64_extend_i32_u(ko)
	if aN == 45 {
		goto gy
	}
	rj = ri
gz:
	bg = rj
	goto E
gb:
	kh = fh + -48
	if 9 < u(kh&255) {
		bu = X
		goto D
	}
	fk = kh & 255
	fl = cD + 9
	cG = cD + 1
	goto az
gA:
	fk = 0
	fl = fj + 10
	cG = cF
	goto az
gd:
	s0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 1))))
	if s0 == 48 {
		fj = cF
		goto gc
	}
	goto gA
gp:
	fm = G
	goto gq
gt:
	fp = G
	goto gu
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = fu
	jK = base.I64_extend_i32_u(aO)*10 + base.I64_extend_i32_u(Y)*10000000000 + base.I64_extend_i32_u(ft)&255
	if aN != 45 {
		rm = jK
		goto ay
	}
	if 9223372036854775808 < v(jK) {
		goto F
	}
	bg = 0 - jK
	goto E
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = cJ
	rk = base.I64_extend_i32_u(Y)*1000000000 + base.I64_extend_i32_u(aO)
	if aN == 45 {
		goto gB
	}
	rl = rk
gC:
	bg = rl
	goto E
gx:
	s3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 1))))
	ft = s3 + -48
	if 9 < u(ft&255) {
		goto aA
	}
	kp = az + cI
	fu = kp + 1
	if fu == G {
		goto aB
	}
	s4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(fu)), 0, 1))))
	kq = s4 + -48
	if 9 < u(kq&255) {
		goto aB
	}
	fv = kp + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = fv
	if fv == G {
		goto gD
	}
	s5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(fv)), 0, 1))))
	if u((s5+-48)&255) < 10 {
		goto F
	}
	if u(Y) <= u(cE) {
		goto aC
	}
	goto F
gy:
	rj = 0 - ri
	goto gz
aC:
	kr = kq + ft*10
	if Y != cE {
		goto aD
	}
	if u(fi) < u(aO) {
		goto F
	}
	if aO != fi {
		goto aD
	}
	if u(kg) < u(kr&255) {
		goto F
	}
aD:
	bg = base.I64_extend_i32_u(aO)*100 + base.I64_extend_i32_u(Y)*100000000000 + base.I64_extend_i32_u(kr)&255
	goto E
gD:
	if u(cE) < u(Y) {
		goto F
	}
	goto aC
gB:
	rl = 0 - rk
	goto gC
gk:
	rn = j(-9223372036854775807 - 1)
	goto gl
gf:
	ro = base.I64_extend_i32_s(0 - fw)
	goto gg
gi:
	kx = fx + 2000
	goto gj
fL:
	kz = e
	goto fM
aE:
	fQ = kV
	kX = kW
	goto fX
G:
	*I(p.Add(a, u(cK))) = 34
	if aP == 45 {
		goto gE
	}
	ru = -1
gF:
	bh = ru
	goto C
aF:
	bh = rt
	goto C
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 4))) = 33
	rt = 0
	goto aF
fN:
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	if c == fy {
		bv = bQ
		goto B
	}
	cM = c
gG:
	fz = i(*B(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 1))))
	if fz == 32 {
		goto gH
	}
	if fz != 9 {
		Z = bQ
		bS = cM
		aP = fz
		H = fy
		goto fQ
	}
gH:
	kC = cM + 1
	if kC != fy {
		cM = kC
		goto gG
	}
	bv = bQ
	goto B
fP:
	bv = kB + 12
	goto B
av:
	bR = bR + 1
	goto fO
fR:
	*I(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 4))) = 0
	kE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 1))))
	if kE != 43 {
		fB = kE
		cN = bS
		kJ = 15
		fC = 737095516
		cO = 184467440
		goto fT
	}
	kF = bS + 1
	if kF == H {
		bv = Z
		goto B
	}
	fA = kF
	kG = 15
	kH = 737095516
	kI = 184467440
	goto fS
aG:
	if u(H) < u(fF) {
		goto gI
	}
	fG = fF
gJ:
	if cQ == fG {
		aa = fE
		aA = cQ
		goto gK
	}
	fH = fE
	cR = cQ
gL:
	s9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 1))))
	kL = (s9 + -48) & 255
	if 9 < u(kL) {
		kV = fH
		kW = cR
		goto aE
	}
	kM = fH*10 + kL
	fI = cR + 1
	if fI != fG {
		fH = kM
		cR = fI
		goto gL
	}
	aa = kM
	aA = fI
gK:
	if aA == H {
		kV = aa
		kW = aA
		goto aE
	}
	kN = aA + 9
	if u(H) < u(kN) {
		goto gM
	}
	fJ = kN
gN:
	kO = 0
	fK = kO
	fL = kO
gO:
	kP = aA + fK
	ta = i(*B(p.Add(a, base.MemoryEA(m, v(u(kP)), 0, 1))))
	kQ = (ta + -48) & 255
	if 9 < u(kQ) {
		fM = kP
		kR = fL
		goto gP
	}
	aQ = fL*10 + kQ
	cS = fK + 1
	cT = aA + cS
	if cT != fJ {
		fK = cS
		fL = aQ
		goto gO
	}
	if fJ != H {
		goto gQ
	}
	if cS == 9 {
		goto aH
	}
	fM = cT
	kR = aQ
gP:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = fM
	wa = j(*U(p.Add(a, base.MemoryEA(m, v(u((fM-aA)<<2)), 14720672, 4))))
	rp = wa*base.I64_extend_i32_u(aa) + base.I64_extend_i32_u(kR)
	if aP == 45 {
		goto gR
	}
	rq = rp
gS:
	bh = rq
	goto C
fU:
	kK = fB + -48
	if 9 < u(kK&255) {
		bv = Z
		goto B
	}
	fE = kK & 255
	fF = cN + 9
	cQ = cN + 1
	goto aG
gT:
	fE = 0
	fF = fD + 10
	cQ = cP
	goto aG
fW:
	s8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 1))))
	if s8 == 48 {
		fD = cP
		goto fV
	}
	goto gT
gI:
	fG = H
	goto gJ
gM:
	fJ = H
	goto gN
aI:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = fO
	jL = base.I64_extend_i32_u(aQ)*10 + base.I64_extend_i32_u(aa)*10000000000 + base.I64_extend_i32_u(fN)&255
	if aP != 45 {
		rt = jL
		goto aF
	}
	if 9223372036854775808 < v(jL) {
		goto G
	}
	bh = 0 - jL
	goto C
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = cT
	rr = base.I64_extend_i32_u(aa)*1000000000 + base.I64_extend_i32_u(aQ)
	if aP == 45 {
		goto gU
	}
	rs = rr
gV:
	bh = rs
	goto C
gQ:
	tb = i(*B(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 1))))
	fN = tb + -48
	if 9 < u(fN&255) {
		goto aH
	}
	kS = aA + cS
	fO = kS + 1
	if fO == H {
		goto aI
	}
	tc = i(*B(p.Add(a, base.MemoryEA(m, v(u(fO)), 0, 1))))
	kT = tc + -48
	if 9 < u(kT&255) {
		goto aI
	}
	fP = kS + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = fP
	if fP == H {
		goto gW
	}
	td = i(*B(p.Add(a, base.MemoryEA(m, v(u(fP)), 0, 1))))
	if u((td+-48)&255) < 10 {
		goto G
	}
	if u(aa) <= u(cO) {
		goto aJ
	}
	goto G
gR:
	rq = 0 - rp
	goto gS
aJ:
	kU = kT + fN*10
	if aa != cO {
		goto aK
	}
	if u(fC) < u(aQ) {
		goto G
	}
	if aQ != fC {
		goto aK
	}
	if u(kJ) < u(kU&255) {
		goto G
	}
aK:
	bh = base.I64_extend_i32_u(aQ)*100 + base.I64_extend_i32_u(aa)*100000000000 + base.I64_extend_i32_u(kU)&255
	goto C
gW:
	if u(cO) < u(aa) {
		goto G
	}
	goto aJ
gU:
	rs = 0 - rr
	goto gV
gE:
	ru = j(-9223372036854775807 - 1)
	goto gF
fY:
	rv = base.I64_extend_i32_s(0 - fQ)
	goto fZ
f0:
	k0 = kY + 2000
	goto f1
fw:
	k2 = e
	goto fx
aL:
	f9 = lo
	lq = lp
	goto fI
H:
	*I(p.Add(a, u(cU))) = 34
	if aR == 45 {
		goto gX
	}
	rB = -1
gY:
	bi = rB
	goto A
aM:
	bi = rA
	goto A
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4))) = 33
	rA = 0
	goto aM
fy:
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	if c == fR {
		bw = bT
		goto z
	}
	cW = c
gZ:
	fS = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 1))))
	if fS == 32 {
		goto g0
	}
	if fS != 9 {
		ab = bT
		bV = cW
		aR = fS
		J = fR
		goto fB
	}
g0:
	k5 = cW + 1
	if k5 != fR {
		cW = k5
		goto gZ
	}
	bw = bT
	goto z
fA:
	bw = k4 + 12
	goto z
au:
	bU = bU + 1
	goto fz
fC:
	*I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4))) = 0
	k7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))))
	if k7 != 43 {
		fU = k7
		cX = bV
		lc = 15
		fV = 737095516
		cY = 184467440
		goto fE
	}
	k8 = bV + 1
	if k8 == J {
		bw = ab
		goto z
	}
	fT = k8
	k9 = 15
	la = 737095516
	lb = 184467440
	goto fD
aN:
	if u(J) < u(fY) {
		goto g1
	}
	fZ = fY
g2:
	if c0 == fZ {
		ac = fX
		aB = c0
		goto g3
	}
	f0 = fX
	c1 = c0
g4:
	ti = i(*B(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 1))))
	le = (ti + -48) & 255
	if 9 < u(le) {
		lo = f0
		lp = c1
		goto aL
	}
	lf = f0*10 + le
	f1 = c1 + 1
	if f1 != fZ {
		f0 = lf
		c1 = f1
		goto g4
	}
	ac = lf
	aB = f1
g3:
	if aB == J {
		lo = ac
		lp = aB
		goto aL
	}
	lg = aB + 9
	if u(J) < u(lg) {
		goto g5
	}
	f2 = lg
g6:
	lh = 0
	f3 = lh
	f4 = lh
g7:
	li = aB + f3
	tj = i(*B(p.Add(a, base.MemoryEA(m, v(u(li)), 0, 1))))
	lj = (tj + -48) & 255
	if 9 < u(lj) {
		f5 = li
		lk = f4
		goto g8
	}
	aS = f4*10 + lj
	c2 = f3 + 1
	c3 = aB + c2
	if c3 != f2 {
		f3 = c2
		f4 = aS
		goto g7
	}
	if f2 != J {
		goto g9
	}
	if c2 == 9 {
		goto aO
	}
	f5 = c3
	lk = aS
g8:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = f5
	wb = j(*U(p.Add(a, base.MemoryEA(m, v(u((f5-aB)<<2)), 14720672, 4))))
	rw = wb*base.I64_extend_i32_u(ac) + base.I64_extend_i32_u(lk)
	if aR == 45 {
		goto ha
	}
	rx = rw
hb:
	bi = rx
	goto A
fF:
	ld = fU + -48
	if 9 < u(ld&255) {
		bw = ab
		goto z
	}
	fX = ld & 255
	fY = cX + 9
	c0 = cX + 1
	goto aN
hc:
	fX = 0
	fY = fW + 10
	c0 = cZ
	goto aN
fH:
	th = i(*B(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 1))))
	if th == 48 {
		fW = cZ
		goto fG
	}
	goto hc
g1:
	fZ = J
	goto g2
g5:
	f2 = J
	goto g6
aP:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = f7
	jM = base.I64_extend_i32_u(aS)*10 + base.I64_extend_i32_u(ac)*10000000000 + base.I64_extend_i32_u(f6)&255
	if aR != 45 {
		rA = jM
		goto aM
	}
	if 9223372036854775808 < v(jM) {
		goto H
	}
	bi = 0 - jM
	goto A
aO:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = c3
	ry = base.I64_extend_i32_u(ac)*1000000000 + base.I64_extend_i32_u(aS)
	if aR == 45 {
		goto hd
	}
	rz = ry
he:
	bi = rz
	goto A
g9:
	tk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 1))))
	f6 = tk + -48
	if 9 < u(f6&255) {
		goto aO
	}
	ll = aB + c2
	f7 = ll + 1
	if f7 == J {
		goto aP
	}
	tl = i(*B(p.Add(a, base.MemoryEA(m, v(u(f7)), 0, 1))))
	lm = tl + -48
	if 9 < u(lm&255) {
		goto aP
	}
	f8 = ll + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = f8
	if f8 == J {
		goto hf
	}
	tm = i(*B(p.Add(a, base.MemoryEA(m, v(u(f8)), 0, 1))))
	if u((tm+-48)&255) < 10 {
		goto H
	}
	if u(ac) <= u(cY) {
		goto aQ
	}
	goto H
ha:
	rx = 0 - rw
	goto hb
aQ:
	ln = lm + f6*10
	if ac != cY {
		goto aR
	}
	if u(fV) < u(aS) {
		goto H
	}
	if aS != fV {
		goto aR
	}
	if u(lc) < u(ln&255) {
		goto H
	}
aR:
	bi = base.I64_extend_i32_u(aS)*100 + base.I64_extend_i32_u(ac)*100000000000 + base.I64_extend_i32_u(ln)&255
	goto A
hf:
	if u(cY) < u(ac) {
		goto H
	}
	goto aQ
hd:
	rz = 0 - ry
	goto he
gX:
	rB = j(-9223372036854775807 - 1)
	goto gY
fJ:
	rC = base.I64_extend_i32_s(0 - f9)
	goto fK
fd:
	lw = e
	goto fe
aS:
	gv = lS
	lU = lT
	goto fp
I:
	*I(p.Add(a, u(c8))) = 34
	if aT == 45 {
		goto hg
	}
	rI = -1
hh:
	bj = rI
	goto y
aT:
	bj = rH
	goto y
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4))) = 33
	rH = 0
	goto aT
ff:
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	if c == gc {
		bx = bW
		goto x
	}
	da = c
hi:
	gd = i(*B(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 1))))
	if gd == 32 {
		goto hj
	}
	if gd != 9 {
		ad = bW
		bY = da
		aT = gd
		K = gc
		goto fi
	}
hj:
	lz = da + 1
	if lz != gc {
		da = lz
		goto hi
	}
	bx = bW
	goto x
fh:
	bx = ly + 12
	goto x
ar:
	bX = bX + 1
	goto fg
fj:
	*I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4))) = 0
	lB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 1))))
	if lB != 43 {
		gf = lB
		db = bY
		lG = 15
		gg = 737095516
		dc = 184467440
		goto fl
	}
	lC = bY + 1
	if lC == K {
		bx = ad
		goto x
	}
	ge = lC
	lD = 15
	lE = 737095516
	lF = 184467440
	goto fk
aU:
	if u(K) < u(gj) {
		goto hk
	}
	gk = gj
hl:
	if de == gk {
		ae = gi
		aC = de
		goto hm
	}
	gl = gi
	df = de
hn:
	tz = i(*B(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 1))))
	lI = (tz + -48) & 255
	if 9 < u(lI) {
		lS = gl
		lT = df
		goto aS
	}
	lJ = gl*10 + lI
	gm = df + 1
	if gm != gk {
		gl = lJ
		df = gm
		goto hn
	}
	ae = lJ
	aC = gm
hm:
	if aC == K {
		lS = ae
		lT = aC
		goto aS
	}
	lK = aC + 9
	if u(K) < u(lK) {
		goto ho
	}
	gn = lK
hp:
	lL = 0
	gp = lL
	gq = lL
hq:
	lM = aC + gp
	tA = i(*B(p.Add(a, base.MemoryEA(m, v(u(lM)), 0, 1))))
	lN = (tA + -48) & 255
	if 9 < u(lN) {
		gr = lM
		lO = gq
		goto hr
	}
	aU = gq*10 + lN
	dg = gp + 1
	dh = aC + dg
	if dh != gn {
		gp = dg
		gq = aU
		goto hq
	}
	if gn != K {
		goto hs
	}
	if dg == 9 {
		goto aV
	}
	gr = dh
	lO = aU
hr:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = gr
	wc = j(*U(p.Add(a, base.MemoryEA(m, v(u((gr-aC)<<2)), 14720672, 4))))
	rD = wc*base.I64_extend_i32_u(ae) + base.I64_extend_i32_u(lO)
	if aT == 45 {
		goto ht
	}
	rE = rD
hu:
	bj = rE
	goto y
fm:
	lH = gf + -48
	if 9 < u(lH&255) {
		bx = ad
		goto x
	}
	gi = lH & 255
	gj = db + 9
	de = db + 1
	goto aU
hv:
	gi = 0
	gj = gh + 10
	de = dd
	goto aU
fo:
	ty = i(*B(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 1))))
	if ty == 48 {
		gh = dd
		goto fn
	}
	goto hv
hk:
	gk = K
	goto hl
ho:
	gn = K
	goto hp
aW:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = gt
	jN = base.I64_extend_i32_u(aU)*10 + base.I64_extend_i32_u(ae)*10000000000 + base.I64_extend_i32_u(gs)&255
	if aT != 45 {
		rH = jN
		goto aT
	}
	if 9223372036854775808 < v(jN) {
		goto I
	}
	bj = 0 - jN
	goto y
aV:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = dh
	rF = base.I64_extend_i32_u(ae)*1000000000 + base.I64_extend_i32_u(aU)
	if aT == 45 {
		goto hw
	}
	rG = rF
hx:
	bj = rG
	goto y
hs:
	tB = i(*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 0, 1))))
	gs = tB + -48
	if 9 < u(gs&255) {
		goto aV
	}
	lP = aC + dg
	gt = lP + 1
	if gt == K {
		goto aW
	}
	tC = i(*B(p.Add(a, base.MemoryEA(m, v(u(gt)), 0, 1))))
	lQ = tC + -48
	if 9 < u(lQ&255) {
		goto aW
	}
	gu = lP + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = gu
	if gu == K {
		goto hy
	}
	tD = i(*B(p.Add(a, base.MemoryEA(m, v(u(gu)), 0, 1))))
	if u((tD+-48)&255) < 10 {
		goto I
	}
	if u(ae) <= u(dc) {
		goto aX
	}
	goto I
ht:
	rE = 0 - rD
	goto hu
aX:
	lR = lQ + gs*10
	if ae != dc {
		goto aY
	}
	if u(gg) < u(aU) {
		goto I
	}
	if aU != gg {
		goto aY
	}
	if u(lG) < u(lR&255) {
		goto I
	}
aY:
	bj = base.I64_extend_i32_u(aU)*100 + base.I64_extend_i32_u(ae)*100000000000 + base.I64_extend_i32_u(lR)&255
	goto y
hy:
	if u(dc) < u(ae) {
		goto I
	}
	goto aX
hw:
	rG = 0 - rF
	goto hx
hg:
	rI = j(-9223372036854775807 - 1)
	goto hh
fq:
	rJ = base.I64_extend_i32_s(0 - gv)
	goto fr
eW:
	lW = e
	goto eX
aZ:
	gO = mr
	mt = ms
	goto e8
J:
	*I(p.Add(a, u(di))) = 34
	if aV == 45 {
		goto hz
	}
	rP = -1
hA:
	bk = rP
	goto w
a0:
	bk = rO
	goto w
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 4))) = 33
	rO = 0
	goto a0
eY:
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	if c == gw {
		by = bZ
		goto v
	}
	dk = c
hB:
	gx = i(*B(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 1))))
	if gx == 32 {
		goto hC
	}
	if gx != 9 {
		af = bZ
		b1 = dk
		aV = gx
		L = gw
		goto e1
	}
hC:
	lZ = dk + 1
	if lZ != gw {
		dk = lZ
		goto hB
	}
	by = bZ
	goto v
e0:
	by = lY + 12
	goto v
aq:
	b0 = b0 + 1
	goto eZ
e2:
	*I(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 4))) = 0
	ma = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))))
	if ma != 43 {
		gz = ma
		dl = b1
		mf = 15
		gA = 737095516
		dm = 184467440
		goto e4
	}
	mb = b1 + 1
	if mb == L {
		by = af
		goto v
	}
	gy = mb
	mc = 15
	md = 737095516
	me = 184467440
	goto e3
a1:
	if u(L) < u(gD) {
		goto hD
	}
	gE = gD
hE:
	if do == gE {
		ag = gC
		aD = do
		goto hF
	}
	gF = gC
	dp = do
hG:
	tI = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 1))))
	mh = (tI + -48) & 255
	if 9 < u(mh) {
		mr = gF
		ms = dp
		goto aZ
	}
	mi = gF*10 + mh
	gG = dp + 1
	if gG != gE {
		gF = mi
		dp = gG
		goto hG
	}
	ag = mi
	aD = gG
hF:
	if aD == L {
		mr = ag
		ms = aD
		goto aZ
	}
	mj = aD + 9
	if u(L) < u(mj) {
		goto hH
	}
	gH = mj
hI:
	mk = 0
	gI = mk
	gJ = mk
hJ:
	ml = aD + gI
	tJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ml)), 0, 1))))
	mm = (tJ + -48) & 255
	if 9 < u(mm) {
		gK = ml
		mn = gJ
		goto hK
	}
	aW = gJ*10 + mm
	dq = gI + 1
	dr = aD + dq
	if dr != gH {
		gI = dq
		gJ = aW
		goto hJ
	}
	if gH != L {
		goto hL
	}
	if dq == 9 {
		goto a2
	}
	gK = dr
	mn = aW
hK:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = gK
	wd = j(*U(p.Add(a, base.MemoryEA(m, v(u((gK-aD)<<2)), 14720672, 4))))
	rK = wd*base.I64_extend_i32_u(ag) + base.I64_extend_i32_u(mn)
	if aV == 45 {
		goto hM
	}
	rL = rK
hN:
	bk = rL
	goto w
e5:
	mg = gz + -48
	if 9 < u(mg&255) {
		by = af
		goto v
	}
	gC = mg & 255
	gD = dl + 9
	do = dl + 1
	goto a1
hO:
	gC = 0
	gD = gB + 10
	do = dn
	goto a1
e7:
	tH = i(*B(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 1))))
	if tH == 48 {
		gB = dn
		goto e6
	}
	goto hO
hD:
	gE = L
	goto hE
hH:
	gH = L
	goto hI
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = gM
	jO = base.I64_extend_i32_u(aW)*10 + base.I64_extend_i32_u(ag)*10000000000 + base.I64_extend_i32_u(gL)&255
	if aV != 45 {
		rO = jO
		goto a0
	}
	if 9223372036854775808 < v(jO) {
		goto J
	}
	bk = 0 - jO
	goto w
a2:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = dr
	rM = base.I64_extend_i32_u(ag)*1000000000 + base.I64_extend_i32_u(aW)
	if aV == 45 {
		goto hP
	}
	rN = rM
hQ:
	bk = rN
	goto w
hL:
	tK = i(*B(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 1))))
	gL = tK + -48
	if 9 < u(gL&255) {
		goto a2
	}
	mo = aD + dq
	gM = mo + 1
	if gM == L {
		goto a3
	}
	tL = i(*B(p.Add(a, base.MemoryEA(m, v(u(gM)), 0, 1))))
	mp = tL + -48
	if 9 < u(mp&255) {
		goto a3
	}
	gN = mo + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = gN
	if gN == L {
		goto hR
	}
	tM = i(*B(p.Add(a, base.MemoryEA(m, v(u(gN)), 0, 1))))
	if u((tM+-48)&255) < 10 {
		goto J
	}
	if u(ag) <= u(dm) {
		goto a4
	}
	goto J
hM:
	rL = 0 - rK
	goto hN
a4:
	mq = mp + gL*10
	if ag != dm {
		goto a5
	}
	if u(gA) < u(aW) {
		goto J
	}
	if aW != gA {
		goto a5
	}
	if u(mf) < u(mq&255) {
		goto J
	}
a5:
	bk = base.I64_extend_i32_u(aW)*100 + base.I64_extend_i32_u(ag)*100000000000 + base.I64_extend_i32_u(mq)&255
	goto w
hR:
	if u(dm) < u(ag) {
		goto J
	}
	goto a4
hP:
	rN = 0 - rM
	goto hQ
hz:
	rP = j(-9223372036854775807 - 1)
	goto hA
e9:
	rQ = base.I64_extend_i32_s(0 - gO)
	goto fa
fb:
	mx = mv
	goto fc
eH:
	mA = e
	goto eI
a6:
	g7 = mW
	mY = mX
	goto eT
K:
	*I(p.Add(a, u(ds))) = 34
	if aX == 45 {
		goto hS
	}
	rW = -1
hT:
	bl = rW
	goto u
a7:
	bl = rV
	goto u
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 4))) = 33
	rV = 0
	goto a7
eJ:
	gP = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	if c == gP {
		bz = b2
		goto t
	}
	du = c
hU:
	gQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 1))))
	if gQ == 32 {
		goto hV
	}
	if gQ != 9 {
		ah = b2
		b4 = du
		aX = gQ
		N = gP
		goto eM
	}
hV:
	mD = du + 1
	if mD != gP {
		du = mD
		goto hU
	}
	bz = b2
	goto t
eL:
	bz = mC + 12
	goto t
ap:
	b3 = b3 + 1
	goto eK
eN:
	*I(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 4))) = 0
	mF = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 1))))
	if mF != 43 {
		gS = mF
		dv = b4
		mK = 15
		gT = 737095516
		dw = 184467440
		goto eP
	}
	mG = b4 + 1
	if mG == N {
		bz = ah
		goto t
	}
	gR = mG
	mH = 15
	mI = 737095516
	mJ = 184467440
	goto eO
a8:
	if u(N) < u(gW) {
		goto hW
	}
	gX = gW
hX:
	if dy == gX {
		ai = gV
		aE = dy
		goto hY
	}
	gY = gV
	dz = dy
hZ:
	tQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 1))))
	mM = (tQ + -48) & 255
	if 9 < u(mM) {
		mW = gY
		mX = dz
		goto a6
	}
	mN = gY*10 + mM
	gZ = dz + 1
	if gZ != gX {
		gY = mN
		dz = gZ
		goto hZ
	}
	ai = mN
	aE = gZ
hY:
	if aE == N {
		mW = ai
		mX = aE
		goto a6
	}
	mO = aE + 9
	if u(N) < u(mO) {
		goto h0
	}
	g0 = mO
h1:
	mP = 0
	g1 = mP
	g2 = mP
h2:
	mQ = aE + g1
	tR = i(*B(p.Add(a, base.MemoryEA(m, v(u(mQ)), 0, 1))))
	mR = (tR + -48) & 255
	if 9 < u(mR) {
		g3 = mQ
		mS = g2
		goto h3
	}
	aY = g2*10 + mR
	dA = g1 + 1
	dB = aE + dA
	if dB != g0 {
		g1 = dA
		g2 = aY
		goto h2
	}
	if g0 != N {
		goto h4
	}
	if dA == 9 {
		goto a9
	}
	g3 = dB
	mS = aY
h3:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = g3
	we = j(*U(p.Add(a, base.MemoryEA(m, v(u((g3-aE)<<2)), 14720672, 4))))
	rR = we*base.I64_extend_i32_u(ai) + base.I64_extend_i32_u(mS)
	if aX == 45 {
		goto h5
	}
	rS = rR
h6:
	bl = rS
	goto u
eQ:
	mL = gS + -48
	if 9 < u(mL&255) {
		bz = ah
		goto t
	}
	gV = mL & 255
	gW = dv + 9
	dy = dv + 1
	goto a8
h7:
	gV = 0
	gW = gU + 10
	dy = dx
	goto a8
eS:
	tP = i(*B(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 1))))
	if tP == 48 {
		gU = dx
		goto eR
	}
	goto h7
hW:
	gX = N
	goto hX
h0:
	g0 = N
	goto h1
ba:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = g5
	jP = base.I64_extend_i32_u(aY)*10 + base.I64_extend_i32_u(ai)*10000000000 + base.I64_extend_i32_u(g4)&255
	if aX != 45 {
		rV = jP
		goto a7
	}
	if 9223372036854775808 < v(jP) {
		goto K
	}
	bl = 0 - jP
	goto u
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = dB
	rT = base.I64_extend_i32_u(ai)*1000000000 + base.I64_extend_i32_u(aY)
	if aX == 45 {
		goto h8
	}
	rU = rT
h9:
	bl = rU
	goto u
h4:
	tS = i(*B(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 1))))
	g4 = tS + -48
	if 9 < u(g4&255) {
		goto a9
	}
	mT = aE + dA
	g5 = mT + 1
	if g5 == N {
		goto ba
	}
	tT = i(*B(p.Add(a, base.MemoryEA(m, v(u(g5)), 0, 1))))
	mU = tT + -48
	if 9 < u(mU&255) {
		goto ba
	}
	g6 = mT + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = g6
	if g6 == N {
		goto ia
	}
	tU = i(*B(p.Add(a, base.MemoryEA(m, v(u(g6)), 0, 1))))
	if u((tU+-48)&255) < 10 {
		goto K
	}
	if u(ai) <= u(dw) {
		goto bb
	}
	goto K
h5:
	rS = 0 - rR
	goto h6
bb:
	mV = mU + g4*10
	if ai != dw {
		goto bc
	}
	if u(gT) < u(aY) {
		goto K
	}
	if aY != gT {
		goto bc
	}
	if u(mK) < u(mV&255) {
		goto K
	}
bc:
	bl = base.I64_extend_i32_u(aY)*100 + base.I64_extend_i32_u(ai)*100000000000 + base.I64_extend_i32_u(mV)&255
	goto u
ia:
	if u(dw) < u(ai) {
		goto K
	}
	goto bb
h8:
	rU = 0 - rT
	goto h9
hS:
	rW = j(-9223372036854775807 - 1)
	goto hT
eU:
	rX = base.I64_extend_i32_s(0 - g7)
	goto eV
es:
	m0 = e
	goto et
bd:
	hq = nm
	no = nn
	goto eE
L:
	*I(p.Add(a, u(dC))) = 34
	if aZ == 45 {
		goto ib
	}
	r3 = -1
ic:
	bm = r3
	goto s
be:
	bm = r2
	goto s
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4))) = 33
	r2 = 0
	goto be
eu:
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	if c == g8 {
		bA = b5
		goto r
	}
	dE = c
id:
	g9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 1))))
	if g9 == 32 {
		goto ie
	}
	if g9 != 9 {
		aj = b5
		b7 = dE
		aZ = g9
		O = g8
		goto ex
	}
ie:
	m3 = dE + 1
	if m3 != g8 {
		dE = m3
		goto id
	}
	bA = b5
	goto r
ew:
	bA = m2 + 12
	goto r
ao:
	b6 = b6 + 1
	goto ev
ey:
	*I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4))) = 0
	m5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	if m5 != 43 {
		hb = m5
		dF = b7
		na = 15
		hc = 737095516
		dG = 184467440
		goto eA
	}
	m6 = b7 + 1
	if m6 == O {
		bA = aj
		goto r
	}
	ha = m6
	m7 = 15
	m8 = 737095516
	m9 = 184467440
	goto ez
bf:
	if u(O) < u(hf) {
		goto ig
	}
	hg = hf
ih:
	if dI == hg {
		ak = he
		aF = dI
		goto ii
	}
	hh = he
	dJ = dI
ij:
	tZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 1))))
	nc = (tZ + -48) & 255
	if 9 < u(nc) {
		nm = hh
		nn = dJ
		goto bd
	}
	nd = hh*10 + nc
	hi = dJ + 1
	if hi != hg {
		hh = nd
		dJ = hi
		goto ij
	}
	ak = nd
	aF = hi
ii:
	if aF == O {
		nm = ak
		nn = aF
		goto bd
	}
	ne = aF + 9
	if u(O) < u(ne) {
		goto ik
	}
	hj = ne
il:
	nf = 0
	hk = nf
	hl = nf
im:
	ng = aF + hk
	t0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ng)), 0, 1))))
	nh = (t0 + -48) & 255
	if 9 < u(nh) {
		hm = ng
		ni = hl
		goto in
	}
	a0 = hl*10 + nh
	dK = hk + 1
	dL = aF + dK
	if dL != hj {
		hk = dK
		hl = a0
		goto im
	}
	if hj != O {
		goto io
	}
	if dK == 9 {
		goto bg
	}
	hm = dL
	ni = a0
in:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = hm
	wf = j(*U(p.Add(a, base.MemoryEA(m, v(u((hm-aF)<<2)), 14720672, 4))))
	rY = wf*base.I64_extend_i32_u(ak) + base.I64_extend_i32_u(ni)
	if aZ == 45 {
		goto ip
	}
	rZ = rY
iq:
	bm = rZ
	goto s
eB:
	nb = hb + -48
	if 9 < u(nb&255) {
		bA = aj
		goto r
	}
	he = nb & 255
	hf = dF + 9
	dI = dF + 1
	goto bf
ir:
	he = 0
	hf = hd + 10
	dI = dH
	goto bf
eD:
	tY = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 1))))
	if tY == 48 {
		hd = dH
		goto eC
	}
	goto ir
ig:
	hg = O
	goto ih
ik:
	hj = O
	goto il
bh:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = ho
	jQ = base.I64_extend_i32_u(a0)*10 + base.I64_extend_i32_u(ak)*10000000000 + base.I64_extend_i32_u(hn)&255
	if aZ != 45 {
		r2 = jQ
		goto be
	}
	if 9223372036854775808 < v(jQ) {
		goto L
	}
	bm = 0 - jQ
	goto s
bg:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = dL
	r0 = base.I64_extend_i32_u(ak)*1000000000 + base.I64_extend_i32_u(a0)
	if aZ == 45 {
		goto is
	}
	r1 = r0
it:
	bm = r1
	goto s
io:
	t1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 1))))
	hn = t1 + -48
	if 9 < u(hn&255) {
		goto bg
	}
	nj = aF + dK
	ho = nj + 1
	if ho == O {
		goto bh
	}
	t2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ho)), 0, 1))))
	nk = t2 + -48
	if 9 < u(nk&255) {
		goto bh
	}
	hp = nj + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = hp
	if hp == O {
		goto iu
	}
	t3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(hp)), 0, 1))))
	if u((t3+-48)&255) < 10 {
		goto L
	}
	if u(ak) <= u(dG) {
		goto bi
	}
	goto L
ip:
	rZ = 0 - rY
	goto iq
bi:
	nl = nk + hn*10
	if ak != dG {
		goto bj
	}
	if u(hc) < u(a0) {
		goto L
	}
	if a0 != hc {
		goto bj
	}
	if u(na) < u(nl&255) {
		goto L
	}
bj:
	bm = base.I64_extend_i32_u(a0)*100 + base.I64_extend_i32_u(ak)*100000000000 + base.I64_extend_i32_u(nl)&255
	goto s
iu:
	if u(dG) < u(ak) {
		goto L
	}
	goto bi
is:
	r1 = 0 - r0
	goto it
ib:
	r3 = j(-9223372036854775807 - 1)
	goto ic
eF:
	r4 = base.I64_extend_i32_s(0 - hq)
	goto eG
ed:
	nq = e
	goto ee
bk:
	hJ = nM
	nO = nN
	goto ep
M:
	*I(p.Add(a, u(dM))) = 34
	if a1 == 45 {
		goto iv
	}
	sa = -1
iw:
	bn = sa
	goto q
bl:
	bn = r9
	goto q
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4))) = 33
	r9 = 0
	goto bl
ef:
	hr = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	if c == hr {
		bB = b8
		goto p
	}
	dO = c
ix:
	hs = i(*B(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 1))))
	if hs == 32 {
		goto iy
	}
	if hs != 9 {
		al = b8
		ca = dO
		a1 = hs
		P = hr
		goto ei
	}
iy:
	nt = dO + 1
	if nt != hr {
		dO = nt
		goto ix
	}
	bB = b8
	goto p
eh:
	bB = ns + 12
	goto p
an:
	b9 = b9 + 1
	goto eg
ej:
	*I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4))) = 0
	nv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 1))))
	if nv != 43 {
		hu = nv
		dP = ca
		nA = 15
		hv = 737095516
		dQ = 184467440
		goto el
	}
	nw = ca + 1
	if nw == P {
		bB = al
		goto p
	}
	ht = nw
	nx = 15
	ny = 737095516
	nz = 184467440
	goto ek
bm:
	if u(P) < u(hy) {
		goto iz
	}
	hz = hy
iA:
	if dS == hz {
		am = hx
		aG = dS
		goto iB
	}
	hA = hx
	dT = dS
iC:
	t8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 1))))
	nC = (t8 + -48) & 255
	if 9 < u(nC) {
		nM = hA
		nN = dT
		goto bk
	}
	nD = hA*10 + nC
	hB = dT + 1
	if hB != hz {
		hA = nD
		dT = hB
		goto iC
	}
	am = nD
	aG = hB
iB:
	if aG == P {
		nM = am
		nN = aG
		goto bk
	}
	nE = aG + 9
	if u(P) < u(nE) {
		goto iD
	}
	hC = nE
iE:
	nF = 0
	hD = nF
	hE = nF
iF:
	nG = aG + hD
	t9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(nG)), 0, 1))))
	nH = (t9 + -48) & 255
	if 9 < u(nH) {
		hF = nG
		nI = hE
		goto iG
	}
	a2 = hE*10 + nH
	dU = hD + 1
	dV = aG + dU
	if dV != hC {
		hD = dU
		hE = a2
		goto iF
	}
	if hC != P {
		goto iH
	}
	if dU == 9 {
		goto bn
	}
	hF = dV
	nI = a2
iG:
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = hF
	wg = j(*U(p.Add(a, base.MemoryEA(m, v(u((hF-aG)<<2)), 14720672, 4))))
	r5 = wg*base.I64_extend_i32_u(am) + base.I64_extend_i32_u(nI)
	if a1 == 45 {
		goto iI
	}
	r6 = r5
iJ:
	bn = r6
	goto q
em:
	nB = hu + -48
	if 9 < u(nB&255) {
		bB = al
		goto p
	}
	hx = nB & 255
	hy = dP + 9
	dS = dP + 1
	goto bm
iK:
	hx = 0
	hy = hw + 10
	dS = dR
	goto bm
eo:
	t7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 1))))
	if t7 == 48 {
		hw = dR
		goto en
	}
	goto iK
iz:
	hz = P
	goto iA
iD:
	hC = P
	goto iE
bo:
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = hH
	jR = base.I64_extend_i32_u(a2)*10 + base.I64_extend_i32_u(am)*10000000000 + base.I64_extend_i32_u(hG)&255
	if a1 != 45 {
		r9 = jR
		goto bl
	}
	if 9223372036854775808 < v(jR) {
		goto M
	}
	bn = 0 - jR
	goto q
bn:
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = dV
	r7 = base.I64_extend_i32_u(am)*1000000000 + base.I64_extend_i32_u(a2)
	if a1 == 45 {
		goto iL
	}
	r8 = r7
iM:
	bn = r8
	goto q
iH:
	ua = i(*B(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 1))))
	hG = ua + -48
	if 9 < u(hG&255) {
		goto bn
	}
	nJ = aG + dU
	hH = nJ + 1
	if hH == P {
		goto bo
	}
	ub = i(*B(p.Add(a, base.MemoryEA(m, v(u(hH)), 0, 1))))
	nK = ub + -48
	if 9 < u(nK&255) {
		goto bo
	}
	hI = nJ + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = hI
	if hI == P {
		goto iN
	}
	uc = i(*B(p.Add(a, base.MemoryEA(m, v(u(hI)), 0, 1))))
	if u((uc+-48)&255) < 10 {
		goto M
	}
	if u(am) <= u(dQ) {
		goto bp
	}
	goto M
iI:
	r6 = 0 - r5
	goto iJ
bp:
	nL = nK + hG*10
	if am != dQ {
		goto bq
	}
	if u(hv) < u(a2) {
		goto M
	}
	if a2 != hv {
		goto bq
	}
	if u(nA) < u(nL&255) {
		goto M
	}
bq:
	bn = base.I64_extend_i32_u(a2)*100 + base.I64_extend_i32_u(am)*100000000000 + base.I64_extend_i32_u(nL)&255
	goto q
iN:
	if u(dQ) < u(am) {
		goto M
	}
	goto bp
iL:
	r8 = 0 - r7
	goto iM
iv:
	sa = j(-9223372036854775807 - 1)
	goto iw
eq:
	sb = base.I64_extend_i32_s(0 - hJ)
	goto er
dX:
	nQ = c + nP
	goto dY
br:
	h2 = oc
	oe = od
	goto d9
N:
	*I(p.Add(a, u(dW))) = 34
	if a3 == 45 {
		goto iO
	}
	sh = -1
iP:
	bo = sh
	goto o
bs:
	bo = sg
	goto o
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(dW)), 0, 4))) = 33
	sg = 0
	goto bs
dZ:
	hK = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	if c == hK {
		bC = cb
		goto n
	}
	dY = c
iQ:
	hL = i(*B(p.Add(a, base.MemoryEA(m, v(u(dY)), 0, 1))))
	if hL == 32 {
		goto iR
	}
	if hL != 9 {
		an = cb
		cd = dY
		a3 = hL
		Q = hK
		goto d2
	}
iR:
	nT = dY + 1
	if nT != hK {
		dY = nT
		goto iQ
	}
	bC = cb
	goto n
d1:
	bC = nS + 12
	goto n
am:
	cc = cc + 1
	goto d0
d3:
	*I(p.Add(a, base.MemoryEA(m, v(u(dW)), 0, 4))) = 0
	nV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 1))))
	if nV != 43 {
		hN = nV
		dZ = cd
		n0 = 15
		hO = 737095516
		d0 = 184467440
		goto d5
	}
	nW = cd + 1
	if nW == Q {
		bC = an
		goto n
	}
	hM = nW
	nX = 15
	nY = 737095516
	nZ = 184467440
	goto d4
bt:
	if u(Q) < u(hR) {
		goto iS
	}
	hS = hR
iT:
	if d2 == hS {
		ao = hQ
		aH = d2
		goto iU
	}
	hT = hQ
	d3 = d2
iV:
	uh = i(*B(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 1))))
	n2 = (uh + -48) & 255
	if 9 < u(n2) {
		oc = hT
		od = d3
		goto br
	}
	n3 = hT*10 + n2
	hU = d3 + 1
	if hU != hS {
		hT = n3
		d3 = hU
		goto iV
	}
	ao = n3
	aH = hU
iU:
	if aH == Q {
		oc = ao
		od = aH
		goto br
	}
	n4 = aH + 9
	if u(Q) < u(n4) {
		goto iW
	}
	hV = n4
iX:
	n5 = 0
	hW = n5
	hX = n5
iY:
	n6 = aH + hW
	ui = i(*B(p.Add(a, base.MemoryEA(m, v(u(n6)), 0, 1))))
	n7 = (ui + -48) & 255
	if 9 < u(n7) {
		hY = n6
		n8 = hX
		goto iZ
	}
	a4 = hX*10 + n7
	d4 = hW + 1
	d5 = aH + d4
	if d5 != hV {
		hW = d4
		hX = a4
		goto iY
	}
	if hV != Q {
		goto i0
	}
	if d4 == 9 {
		goto bu
	}
	hY = d5
	n8 = a4
iZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = hY
	wh = j(*U(p.Add(a, base.MemoryEA(m, v(u((hY-aH)<<2)), 14720672, 4))))
	sc = wh*base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(n8)
	if a3 == 45 {
		goto i1
	}
	sd = sc
i2:
	bo = sd
	goto o
d6:
	n1 = hN + -48
	if 9 < u(n1&255) {
		bC = an
		goto n
	}
	hQ = n1 & 255
	hR = dZ + 9
	d2 = dZ + 1
	goto bt
i3:
	hQ = 0
	hR = hP + 10
	d2 = d1
	goto bt
d8:
	ug = i(*B(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 1))))
	if ug == 48 {
		hP = d1
		goto d7
	}
	goto i3
iS:
	hS = Q
	goto iT
iW:
	hV = Q
	goto iX
bv:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = h0
	jS = base.I64_extend_i32_u(a4)*10 + base.I64_extend_i32_u(ao)*10000000000 + base.I64_extend_i32_u(hZ)&255
	if a3 != 45 {
		sg = jS
		goto bs
	}
	if 9223372036854775808 < v(jS) {
		goto N
	}
	bo = 0 - jS
	goto o
bu:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = d5
	se = base.I64_extend_i32_u(ao)*1000000000 + base.I64_extend_i32_u(a4)
	if a3 == 45 {
		goto i4
	}
	sf = se
i5:
	bo = sf
	goto o
i0:
	uj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 1))))
	hZ = uj + -48
	if 9 < u(hZ&255) {
		goto bu
	}
	n9 = aH + d4
	h0 = n9 + 1
	if h0 == Q {
		goto bv
	}
	uk = i(*B(p.Add(a, base.MemoryEA(m, v(u(h0)), 0, 1))))
	oa = uk + -48
	if 9 < u(oa&255) {
		goto bv
	}
	h1 = n9 + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = h1
	if h1 == Q {
		goto i6
	}
	ul = i(*B(p.Add(a, base.MemoryEA(m, v(u(h1)), 0, 1))))
	if u((ul+-48)&255) < 10 {
		goto N
	}
	if u(ao) <= u(d0) {
		goto bw
	}
	goto N
i1:
	sd = 0 - sc
	goto i2
bw:
	ob = oa + hZ*10
	if ao != d0 {
		goto bx
	}
	if u(hO) < u(a4) {
		goto N
	}
	if a4 != hO {
		goto bx
	}
	if u(n0) < u(ob&255) {
		goto N
	}
bx:
	bo = base.I64_extend_i32_u(a4)*100 + base.I64_extend_i32_u(ao)*100000000000 + base.I64_extend_i32_u(ob)&255
	goto o
i6:
	if u(d0) < u(ao) {
		goto N
	}
	goto bw
i4:
	sf = 0 - se
	goto i5
iO:
	sh = j(-9223372036854775807 - 1)
	goto iP
ea:
	si = base.I64_extend_i32_s(0 - h2)
	goto eb
dV:
	ok = 2
	ur = *I(p.Add(a, k[3]))
	us = *I(p.Add(a, base.MemoryEA(m, v(u(ur)), 8, 4)))
	ut = m.T0[us].(func(*base.Module, i, i, i, i, i, i) i)(m, 15078284, c, ok, 867307, ok, 0)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto c
	}
	if ut != 0 {
		goto a
	}
	ol = f
	goto dW
by:
	io = oL
	oN = oM
	goto dM
O:
	*I(p.Add(a, u(ea))) = 34
	if a5 == 45 {
		goto i7
	}
	so = -1
i8:
	bp = so
	goto m
bz:
	bp = sn
	goto m
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(ea)), 0, 4))) = 33
	sn = 0
	goto bz
dC:
	h5 = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	if c == h5 {
		bD = ce
		goto l
	}
	ec = c
i9:
	h6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 1))))
	if h6 == 32 {
		goto ja
	}
	if h6 != 9 {
		ap = ce
		cg = ec
		a5 = h6
		R = h5
		goto dF
	}
ja:
	os = ec + 1
	if os != h5 {
		ec = os
		goto i9
	}
	bD = ce
	goto l
dE:
	bD = or + 12
	goto l
aj:
	cf = cf + 1
	goto dD
dG:
	*I(p.Add(a, base.MemoryEA(m, v(u(ea)), 0, 4))) = 0
	ou = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))))
	if ou != 43 {
		h8 = ou
		ed = cg
		oz = 15
		h9 = 737095516
		ee = 184467440
		goto dI
	}
	ov = cg + 1
	if ov == R {
		bD = ap
		goto l
	}
	h7 = ov
	ow = 15
	ox = 737095516
	oy = 184467440
	goto dH
bA:
	if u(R) < u(ic) {
		goto jb
	}
	id = ic
jc:
	if eg == id {
		aq = ib
		aI = eg
		goto jd
	}
	ie = ib
	eh = eg
je:
	uG = i(*B(p.Add(a, base.MemoryEA(m, v(u(eh)), 0, 1))))
	oB = (uG + -48) & 255
	if 9 < u(oB) {
		oL = ie
		oM = eh
		goto by
	}
	oC = ie*10 + oB
	ig = eh + 1
	if ig != id {
		ie = oC
		eh = ig
		goto je
	}
	aq = oC
	aI = ig
jd:
	if aI == R {
		oL = aq
		oM = aI
		goto by
	}
	oD = aI + 9
	if u(R) < u(oD) {
		goto jf
	}
	ih = oD
jg:
	oE = 0
	ii = oE
	ij = oE
jh:
	oF = aI + ii
	uH = i(*B(p.Add(a, base.MemoryEA(m, v(u(oF)), 0, 1))))
	oG = (uH + -48) & 255
	if 9 < u(oG) {
		ik = oF
		oH = ij
		goto ji
	}
	a6 = ij*10 + oG
	ei = ii + 1
	ej = aI + ei
	if ej != ih {
		ii = ei
		ij = a6
		goto jh
	}
	if ih != R {
		goto jj
	}
	if ei == 9 {
		goto bB
	}
	ik = ej
	oH = a6
ji:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = ik
	wi = j(*U(p.Add(a, base.MemoryEA(m, v(u((ik-aI)<<2)), 14720672, 4))))
	sj = wi*base.I64_extend_i32_u(aq) + base.I64_extend_i32_u(oH)
	if a5 == 45 {
		goto jk
	}
	sk = sj
jl:
	bp = sk
	goto m
dJ:
	oA = h8 + -48
	if 9 < u(oA&255) {
		bD = ap
		goto l
	}
	ib = oA & 255
	ic = ed + 9
	eg = ed + 1
	goto bA
jm:
	ib = 0
	ic = ia + 10
	eg = ef
	goto bA
dL:
	uF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 1))))
	if uF == 48 {
		ia = ef
		goto dK
	}
	goto jm
jb:
	id = R
	goto jc
jf:
	ih = R
	goto jg
bC:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = im
	jT = base.I64_extend_i32_u(a6)*10 + base.I64_extend_i32_u(aq)*10000000000 + base.I64_extend_i32_u(il)&255
	if a5 != 45 {
		sn = jT
		goto bz
	}
	if 9223372036854775808 < v(jT) {
		goto O
	}
	bp = 0 - jT
	goto m
bB:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = ej
	sl = base.I64_extend_i32_u(aq)*1000000000 + base.I64_extend_i32_u(a6)
	if a5 == 45 {
		goto jn
	}
	sm = sl
jo:
	bp = sm
	goto m
jj:
	uI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 1))))
	il = uI + -48
	if 9 < u(il&255) {
		goto bB
	}
	oI = aI + ei
	im = oI + 1
	if im == R {
		goto bC
	}
	uJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(im)), 0, 1))))
	oJ = uJ + -48
	if 9 < u(oJ&255) {
		goto bC
	}
	in = oI + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = in
	if in == R {
		goto jp
	}
	uK = i(*B(p.Add(a, base.MemoryEA(m, v(u(in)), 0, 1))))
	if u((uK+-48)&255) < 10 {
		goto O
	}
	if u(aq) <= u(ee) {
		goto bD
	}
	goto O
jk:
	sk = 0 - sj
	goto jl
bD:
	oK = oJ + il*10
	if aq != ee {
		goto bE
	}
	if u(h9) < u(a6) {
		goto O
	}
	if a6 != h9 {
		goto bE
	}
	if u(oz) < u(oK&255) {
		goto O
	}
bE:
	bp = base.I64_extend_i32_u(a6)*100 + base.I64_extend_i32_u(aq)*100000000000 + base.I64_extend_i32_u(oK)&255
	goto m
jp:
	if u(ee) < u(aq) {
		goto O
	}
	goto bD
jn:
	sm = 0 - sl
	goto jo
i7:
	so = j(-9223372036854775807 - 1)
	goto i8
dN:
	sp = base.I64_extend_i32_s(0 - io)
	goto dO
dP:
	oO = ip
	goto dQ
dn:
	oQ = e
	goto do
bF:
	iI = pc
	pe = pd
	goto dz
P:
	*I(p.Add(a, u(ek))) = 34
	if a7 == 45 {
		goto jq
	}
	sv = -1
jr:
	bq = sv
	goto k
bG:
	bq = su
	goto k
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4))) = 33
	su = 0
	goto bG
dp:
	iq = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	if c == iq {
		bE = ch
		goto j
	}
	em = c
js:
	ir = i(*B(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 1))))
	if ir == 32 {
		goto jt
	}
	if ir != 9 {
		ar = ch
		cj = em
		a7 = ir
		S = iq
		goto ds
	}
jt:
	oT = em + 1
	if oT != iq {
		em = oT
		goto js
	}
	bE = ch
	goto j
dr:
	bE = oS + 12
	goto j
ai:
	ci = ci + 1
	goto dq
dt:
	*I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4))) = 0
	oV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 1))))
	if oV != 43 {
		it = oV
		en = cj
		o0 = 15
		iu = 737095516
		eo = 184467440
		goto dv
	}
	oW = cj + 1
	if oW == S {
		bE = ar
		goto j
	}
	is = oW
	oX = 15
	oY = 737095516
	oZ = 184467440
	goto du
bH:
	if u(S) < u(ix) {
		goto ju
	}
	iy = ix
jv:
	if eq == iy {
		as = iw
		aJ = eq
		goto jw
	}
	iz = iw
	er = eq
jx:
	uP = i(*B(p.Add(a, base.MemoryEA(m, v(u(er)), 0, 1))))
	o2 = (uP + -48) & 255
	if 9 < u(o2) {
		pc = iz
		pd = er
		goto bF
	}
	o3 = iz*10 + o2
	iA = er + 1
	if iA != iy {
		iz = o3
		er = iA
		goto jx
	}
	as = o3
	aJ = iA
jw:
	if aJ == S {
		pc = as
		pd = aJ
		goto bF
	}
	o4 = aJ + 9
	if u(S) < u(o4) {
		goto jy
	}
	iB = o4
jz:
	o5 = 0
	iC = o5
	iD = o5
jA:
	o6 = aJ + iC
	uQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o6)), 0, 1))))
	o7 = (uQ + -48) & 255
	if 9 < u(o7) {
		iE = o6
		o8 = iD
		goto jB
	}
	a8 = iD*10 + o7
	es = iC + 1
	et = aJ + es
	if et != iB {
		iC = es
		iD = a8
		goto jA
	}
	if iB != S {
		goto jC
	}
	if es == 9 {
		goto bI
	}
	iE = et
	o8 = a8
jB:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = iE
	wj = j(*U(p.Add(a, base.MemoryEA(m, v(u((iE-aJ)<<2)), 14720672, 4))))
	sq = wj*base.I64_extend_i32_u(as) + base.I64_extend_i32_u(o8)
	if a7 == 45 {
		goto jD
	}
	sr = sq
jE:
	bq = sr
	goto k
dw:
	o1 = it + -48
	if 9 < u(o1&255) {
		bE = ar
		goto j
	}
	iw = o1 & 255
	ix = en + 9
	eq = en + 1
	goto bH
jF:
	iw = 0
	ix = iv + 10
	eq = ep
	goto bH
dy:
	uO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ep)), 0, 1))))
	if uO == 48 {
		iv = ep
		goto dx
	}
	goto jF
ju:
	iy = S
	goto jv
jy:
	iB = S
	goto jz
bJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = iG
	jU = base.I64_extend_i32_u(a8)*10 + base.I64_extend_i32_u(as)*10000000000 + base.I64_extend_i32_u(iF)&255
	if a7 != 45 {
		su = jU
		goto bG
	}
	if 9223372036854775808 < v(jU) {
		goto P
	}
	bq = 0 - jU
	goto k
bI:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = et
	ss = base.I64_extend_i32_u(as)*1000000000 + base.I64_extend_i32_u(a8)
	if a7 == 45 {
		goto jG
	}
	st = ss
jH:
	bq = st
	goto k
jC:
	uR = i(*B(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 1))))
	iF = uR + -48
	if 9 < u(iF&255) {
		goto bI
	}
	o9 = aJ + es
	iG = o9 + 1
	if iG == S {
		goto bJ
	}
	uS = i(*B(p.Add(a, base.MemoryEA(m, v(u(iG)), 0, 1))))
	pa = uS + -48
	if 9 < u(pa&255) {
		goto bJ
	}
	iH = o9 + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = iH
	if iH == S {
		goto jI
	}
	uT = i(*B(p.Add(a, base.MemoryEA(m, v(u(iH)), 0, 1))))
	if u((uT+-48)&255) < 10 {
		goto P
	}
	if u(as) <= u(eo) {
		goto bK
	}
	goto P
jD:
	sr = 0 - sq
	goto jE
bK:
	pb = pa + iF*10
	if as != eo {
		goto bL
	}
	if u(iu) < u(a8) {
		goto P
	}
	if a8 != iu {
		goto bL
	}
	if u(o0) < u(pb&255) {
		goto P
	}
bL:
	bq = base.I64_extend_i32_u(a8)*100 + base.I64_extend_i32_u(as)*100000000000 + base.I64_extend_i32_u(pb)&255
	goto k
jI:
	if u(eo) < u(as) {
		goto P
	}
	goto bK
jG:
	st = 0 - ss
	goto jH
jq:
	sv = j(-9223372036854775807 - 1)
	goto jr
dA:
	sw = base.I64_extend_i32_s(0 - iI)
	goto dB
c8:
	pg = e
	goto c9
bM:
	i1 = pC
	pE = pD
	goto dk
Q:
	*I(p.Add(a, u(eu))) = 34
	if a9 == 45 {
		goto jJ
	}
	sC = -1
jK:
	br = sC
	goto i
bN:
	br = sB
	goto i
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(eu)), 0, 4))) = 33
	sB = 0
	goto bN
da:
	iJ = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	if c == iJ {
		bF = ck
		goto h
	}
	ew = c
jL:
	iK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ew)), 0, 1))))
	if iK == 32 {
		goto jM
	}
	if iK != 9 {
		at = ck
		cm = ew
		a9 = iK
		T = iJ
		goto dd
	}
jM:
	pj = ew + 1
	if pj != iJ {
		ew = pj
		goto jL
	}
	bF = ck
	goto h
dc:
	bF = pi + 12
	goto h
ah:
	cl = cl + 1
	goto db
de:
	*I(p.Add(a, base.MemoryEA(m, v(u(eu)), 0, 4))) = 0
	pl = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 1))))
	if pl != 43 {
		iM = pl
		ex = cm
		pq = 15
		iN = 737095516
		ey = 184467440
		goto dg
	}
	pm = cm + 1
	if pm == T {
		bF = at
		goto h
	}
	iL = pm
	pn = 15
	po = 737095516
	pp = 184467440
	goto df
bO:
	if u(T) < u(iQ) {
		goto jN
	}
	iR = iQ
jO:
	if eA == iR {
		au = iP
		aK = eA
		goto jP
	}
	iS = iP
	eB = eA
jQ:
	uY = i(*B(p.Add(a, base.MemoryEA(m, v(u(eB)), 0, 1))))
	ps = (uY + -48) & 255
	if 9 < u(ps) {
		pC = iS
		pD = eB
		goto bM
	}
	pt = iS*10 + ps
	iT = eB + 1
	if iT != iR {
		iS = pt
		eB = iT
		goto jQ
	}
	au = pt
	aK = iT
jP:
	if aK == T {
		pC = au
		pD = aK
		goto bM
	}
	pu = aK + 9
	if u(T) < u(pu) {
		goto jR
	}
	iU = pu
jS:
	pv = 0
	iV = pv
	iW = pv
jT:
	pw = aK + iV
	uZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(pw)), 0, 1))))
	px = (uZ + -48) & 255
	if 9 < u(px) {
		iX = pw
		py = iW
		goto jU
	}
	ba = iW*10 + px
	eC = iV + 1
	eD = aK + eC
	if eD != iU {
		iV = eC
		iW = ba
		goto jT
	}
	if iU != T {
		goto jV
	}
	if eC == 9 {
		goto bP
	}
	iX = eD
	py = ba
jU:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = iX
	wk = j(*U(p.Add(a, base.MemoryEA(m, v(u((iX-aK)<<2)), 14720672, 4))))
	sx = wk*base.I64_extend_i32_u(au) + base.I64_extend_i32_u(py)
	if a9 == 45 {
		goto jW
	}
	sy = sx
jX:
	br = sy
	goto i
dh:
	pr = iM + -48
	if 9 < u(pr&255) {
		bF = at
		goto h
	}
	iP = pr & 255
	iQ = ex + 9
	eA = ex + 1
	goto bO
jY:
	iP = 0
	iQ = iO + 10
	eA = ez
	goto bO
dj:
	uX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ez)), 0, 1))))
	if uX == 48 {
		iO = ez
		goto di
	}
	goto jY
jN:
	iR = T
	goto jO
jR:
	iU = T
	goto jS
bQ:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = iZ
	jV = base.I64_extend_i32_u(ba)*10 + base.I64_extend_i32_u(au)*10000000000 + base.I64_extend_i32_u(iY)&255
	if a9 != 45 {
		sB = jV
		goto bN
	}
	if 9223372036854775808 < v(jV) {
		goto Q
	}
	br = 0 - jV
	goto i
bP:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = eD
	sz = base.I64_extend_i32_u(au)*1000000000 + base.I64_extend_i32_u(ba)
	if a9 == 45 {
		goto jZ
	}
	sA = sz
j0:
	br = sA
	goto i
jV:
	u0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(eD)), 0, 1))))
	iY = u0 + -48
	if 9 < u(iY&255) {
		goto bP
	}
	pz = aK + eC
	iZ = pz + 1
	if iZ == T {
		goto bQ
	}
	u1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(iZ)), 0, 1))))
	pA = u1 + -48
	if 9 < u(pA&255) {
		goto bQ
	}
	i0 = pz + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = i0
	if i0 == T {
		goto j1
	}
	u2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i0)), 0, 1))))
	if u((u2+-48)&255) < 10 {
		goto Q
	}
	if u(au) <= u(ey) {
		goto bR
	}
	goto Q
jW:
	sy = 0 - sx
	goto jX
bR:
	pB = pA + iY*10
	if au != ey {
		goto bS
	}
	if u(iN) < u(ba) {
		goto Q
	}
	if ba != iN {
		goto bS
	}
	if u(pq) < u(pB&255) {
		goto Q
	}
bS:
	br = base.I64_extend_i32_u(ba)*100 + base.I64_extend_i32_u(au)*100000000000 + base.I64_extend_i32_u(pB)&255
	goto i
j1:
	if u(ey) < u(au) {
		goto Q
	}
	goto bR
jZ:
	sA = 0 - sz
	goto j0
jJ:
	sC = j(-9223372036854775807 - 1)
	goto jK
dl:
	sD = base.I64_extend_i32_s(0 - i1)
	goto dm
cT:
	pH = e
	goto cU
bT:
	jk = p3
	p5 = p4
	goto c5
R:
	*I(p.Add(a, u(eF))) = 34
	if bb == 45 {
		goto j2
	}
	sJ = -1
j3:
	bs = sJ
	goto g
bU:
	bs = sI
	goto g
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 4))) = 33
	sI = 0
	goto bU
cV:
	i2 = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if c == i2 {
		bG = cn
		goto f
	}
	eH = c
j4:
	i3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(eH)), 0, 1))))
	if i3 == 32 {
		goto j5
	}
	if i3 != 9 {
		av = cn
		cp = eH
		bb = i3
		V = i2
		goto cY
	}
j5:
	pK = eH + 1
	if pK != i2 {
		eH = pK
		goto j4
	}
	bG = cn
	goto f
cX:
	bG = pJ + 12
	goto f
ag:
	co = co + 1
	goto cW
cZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 4))) = 0
	pM = i(*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 1))))
	if pM != 43 {
		i5 = pM
		eI = cp
		pR = 15
		i6 = 737095516
		eJ = 184467440
		goto c1
	}
	pN = cp + 1
	if pN == V {
		bG = av
		goto f
	}
	i4 = pN
	pO = 15
	pP = 737095516
	pQ = 184467440
	goto c0
bV:
	if u(V) < u(i9) {
		goto j6
	}
	ja = i9
j7:
	if eL == ja {
		aw = i8
		aL = eL
		goto j8
	}
	jb = i8
	eM = eL
j9:
	u7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(eM)), 0, 1))))
	pT = (u7 + -48) & 255
	if 9 < u(pT) {
		p3 = jb
		p4 = eM
		goto bT
	}
	pU = jb*10 + pT
	jc = eM + 1
	if jc != ja {
		jb = pU
		eM = jc
		goto j9
	}
	aw = pU
	aL = jc
j8:
	if aL == V {
		p3 = aw
		p4 = aL
		goto bT
	}
	pV = aL + 9
	if u(V) < u(pV) {
		goto ka
	}
	jd = pV
kb:
	pW = 0
	je = pW
	jf = pW
kc:
	pX = aL + je
	u8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(pX)), 0, 1))))
	pY = (u8 + -48) & 255
	if 9 < u(pY) {
		jg = pX
		pZ = jf
		goto kd
	}
	bc = jf*10 + pY
	eN = je + 1
	eO = aL + eN
	if eO != jd {
		je = eN
		jf = bc
		goto kc
	}
	if jd != V {
		goto ke
	}
	if eN == 9 {
		goto bW
	}
	jg = eO
	pZ = bc
kd:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = jg
	wl = j(*U(p.Add(a, base.MemoryEA(m, v(u((jg-aL)<<2)), 14720672, 4))))
	sE = wl*base.I64_extend_i32_u(aw) + base.I64_extend_i32_u(pZ)
	if bb == 45 {
		goto kf
	}
	sF = sE
kg:
	bs = sF
	goto g
c2:
	pS = i5 + -48
	if 9 < u(pS&255) {
		bG = av
		goto f
	}
	i8 = pS & 255
	i9 = eI + 9
	eL = eI + 1
	goto bV
kh:
	i8 = 0
	i9 = i7 + 10
	eL = eK
	goto bV
c4:
	u6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(eK)), 0, 1))))
	if u6 == 48 {
		i7 = eK
		goto c3
	}
	goto kh
j6:
	ja = V
	goto j7
ka:
	jd = V
	goto kb
bX:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = ji
	jW = base.I64_extend_i32_u(bc)*10 + base.I64_extend_i32_u(aw)*10000000000 + base.I64_extend_i32_u(jh)&255
	if bb != 45 {
		sI = jW
		goto bU
	}
	if 9223372036854775808 < v(jW) {
		goto R
	}
	bs = 0 - jW
	goto g
bW:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = eO
	sG = base.I64_extend_i32_u(aw)*1000000000 + base.I64_extend_i32_u(bc)
	if bb == 45 {
		goto ki
	}
	sH = sG
kj:
	bs = sH
	goto g
ke:
	u9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(eO)), 0, 1))))
	jh = u9 + -48
	if 9 < u(jh&255) {
		goto bW
	}
	p0 = aL + eN
	ji = p0 + 1
	if ji == V {
		goto bX
	}
	va = i(*B(p.Add(a, base.MemoryEA(m, v(u(ji)), 0, 1))))
	p1 = va + -48
	if 9 < u(p1&255) {
		goto bX
	}
	jj = p0 + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = jj
	if jj == V {
		goto kk
	}
	vb = i(*B(p.Add(a, base.MemoryEA(m, v(u(jj)), 0, 1))))
	if u((vb+-48)&255) < 10 {
		goto R
	}
	if u(aw) <= u(eJ) {
		goto bY
	}
	goto R
kf:
	sF = 0 - sE
	goto kg
bY:
	p2 = p1 + jh*10
	if aw != eJ {
		goto bZ
	}
	if u(i6) < u(bc) {
		goto R
	}
	if bc != i6 {
		goto bZ
	}
	if u(pR) < u(p2&255) {
		goto R
	}
bZ:
	bs = base.I64_extend_i32_u(bc)*100 + base.I64_extend_i32_u(aw)*100000000000 + base.I64_extend_i32_u(p2)&255
	goto g
kk:
	if u(eJ) < u(aw) {
		goto R
	}
	goto bY
ki:
	sH = 0 - sG
	goto kj
j2:
	sJ = j(-9223372036854775807 - 1)
	goto j3
c6:
	sK = base.I64_extend_i32_s(0 - jk)
	goto c7
cL:
	qd = e1
	goto cM
ck:
	qi = 100
	jx = base.I32_div_u_s(base.I32_wrap_i64(jX)*qi, i(36525))
	qj = jx + -1
	qk = 2
	vv = base.I32_div_u_s(qj&65535, qi)
	ql = 3
	ax = jx
	bI = base.I32_wrap_i64(base.I64_extend_i32_u(jx)*4294966931+jX) - i(u(qj)>>(uint(qk)%32)) + i(u(vv*ql+ql)>>(uint(qk)%32))
kl:
	vw = base.I32_div_u_s(ax, i(100))
	vx = base.I32_div_u_s(ax, i(400))
	if ax&3 != 0 {
		ct = 365
		goto b0
	}
	if vw*100 != ax {
		ct = 366
		goto b0
	}
	if vx*400 == ax {
		goto km
	}
	qm = 365
kn:
	if ax != 0 {
		goto ko
	}
	qn = 365
kp:
	ct = qn
b0:
	if !(u(bI) <= u(ct)) {
		ax = ax + 1
		bI = bI - ct
		goto kl
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 1
	qo = 59
	qp = base.B2i32(ct == 366) & base.B2i32(u(qo) < u(bI))
	qq = bI + -1
	if qp != 0 {
		goto kq
	}
	e2 = bI
kr:
	if u(e2) < 32 {
		qv = e2
		goto ks
	}
	jy = 1
	qr = e2
	qs = 31
kt:
	qt = jy + 1
	*I(p.Add(a, u(W))) = qt
	jz = qr - qs
	qu = i(*B(p.Add(a, base.MemoryEA(m, v(u(jy+i(k[4]))), 0, 1))))
	if u(qu) < u(jz) {
		jy = qt
		qr = jz
		qs = qu
		goto kt
	}
	qv = jz
ks:
	*I(p.Add(a, u(l3))) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = qv + qp&base.B2i32(qq == qo)
	goto aa
km:
	qm = 366
	goto kn
ko:
	qn = qm
	goto kp
kq:
	e2 = qq
	goto kr
ab:
	qw = e0 & 1
	if qw != 0 {
		goto ku
	}
	qx = 5
kv:
	qy = jA + -1
	vz = base.I32_div_s(qy, i(4))
	vA = base.I32_div_s(qy, i(100))
	qz = 3
	vB = base.I32_div_s(vA*qz+qz, i(-4))
	qA = jA*365 + vz + vB + 1
	qB = 7
	jB = base.I32_rem_s(qx+qA, qB)
	if qw == 0 {
		goto kw
	}
	if jB != 0 {
		goto kx
	}
	qC = 0
ky:
	vC = base.I32_rem_u_s(cr, i(7))
	qE = qC
	qF = vC
	qG = -7
kz:
	qH = qA + eY*qB - jB + qG + qF + qE
	if u(qH+-3652425) < 4291314872 {
		goto a
	}
	jY = base.I64_extend_i32_u(qH)
	if 18446744073705899481 < v(jY+-3652500) {
		goto kA
	}
	jC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = jC
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = jC
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = jC
kB:
	be = bH
	goto U
cl:
	if -1 < cs {
		goto a
	}
	vy = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	jA = vy
	goto ab
ku:
	qx = 6
	goto kv
kw:
	if u(jB) < 4 {
		goto kC
	}
	qD = 7
kD:
	qE = qD
	qF = cr
	qG = -8
	goto kz
kx:
	qC = 7
	goto ky
kC:
	qD = 0
	goto kD
kA:
	qI = 100
	jD = base.I32_div_u_s(base.I32_wrap_i64(jY)*qI, i(36525))
	qJ = jD + -1
	qK = 2
	vD = base.I32_div_u_s(qJ&65535, qI)
	qL = 3
	ay = jD
	bJ = base.I32_wrap_i64(base.I64_extend_i32_u(jD)*4294966931+jY) - i(u(qJ)>>(uint(qK)%32)) + i(u(vD*qL+qL)>>(uint(qK)%32))
kE:
	vE = base.I32_div_u_s(ay, i(100))
	vF = base.I32_div_u_s(ay, i(400))
	if ay&3 != 0 {
		cu = 365
		goto b1
	}
	if vE*100 != ay {
		cu = 366
		goto b1
	}
	if vF*400 == ay {
		goto kF
	}
	qM = 365
kG:
	if ay != 0 {
		goto kH
	}
	qN = 365
kI:
	cu = qN
b1:
	if !(u(bJ) <= u(cu)) {
		ay = ay + 1
		bJ = bJ - cu
		goto kE
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 1
	qO = 59
	qP = base.B2i32(cu == 366) & base.B2i32(u(qO) < u(bJ))
	qQ = bJ + -1
	if qP != 0 {
		goto kJ
	}
	e3 = bJ
kK:
	if u(e3) < 32 {
		qV = e3
		goto kL
	}
	jE = 1
	qR = e3
	qS = 31
kM:
	qT = jE + 1
	*I(p.Add(a, u(W))) = qT
	jF = qR - qS
	qU = i(*B(p.Add(a, base.MemoryEA(m, v(u(jE+i(k[4]))), 0, 1))))
	if u(qU) < u(jF) {
		jE = qT
		qR = jF
		qS = qU
		goto kM
	}
	qV = jF
kL:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = qV + qP&base.B2i32(qQ == qO)
	goto kB
kF:
	qM = 366
	goto kG
kH:
	qN = qM
	goto kI
kJ:
	e3 = qQ
	goto kK
b4:
	e4 = l8 & -33
	goto b5
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+544)), 0, 4))) = bf
	bK = 1
	goto S
b7:
	q2 = 0
	if e4&32 == q2 {
		bK = q2
		goto S
	}
	bf = 8
	goto d
cc:
	q9 = l2
	goto cd
cf:
	v2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ra)), 0, 1))) = b(v2)
	goto cg
b2:
	rg = 433701
	goto ci
Z:
	rf = e8 + 4
	if rf != 0 {
		jI = rd + jI
		e8 = rf
		goto ch
	}
	goto b2
	goto b2
}
func Fn15097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, c, G, H, K, s, L, h, N, O, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var f, al, t, am, l, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, o, aB, aC, aD, aE, aF, aG, aH, aI, aJ, g, aK, aL i
	var aM, aN, aO, aP, aQ, aR, e, aS, aT, q, r, aU, w, aV, aW, aX i
	var x, d, aY, y, aZ, z, a0, a1, a2, A, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, C, D, bd, be, E, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br j
	_, _ = aM, aQ
	F = m.G0
	c = F - 48
	m.G0 = c
	Fn15072(m, c+28, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn15072(m, c+16, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	s = Fn15069(m, K, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	O = *I(p.Add(a, v(u(h))+12))
	P = base.I32_div_s(N-O, i(272))
	Fn15079(m, h+12, P+1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(h))+16))
	T = *I(p.Add(a, v(u(h))+12))
	U = base.I32_div_s(R-T, i(272))
	V = 0
	W = *I(p.Add(a, k[5]))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if X < V {
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = Y
	bm = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = bm
h:
	n = U + -1
	*I(p.Add(a, v(u(c))+12)) = n
	Fn15080(m, c+40, W, c, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
	ai = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ai {
		f = n
		goto d
	}
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
	f = n
d:
	al = *I(p.Add(a, k[5]))
	t = Fn15069(m, al, c+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if t != 0 {
		goto j
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ao = *I(p.Add(a, v(u(l))+12))
	ap = base.I32_div_s(an-ao, i(272))
	Fn15079(m, l+12, ap+1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l))+16))
	as = *I(p.Add(a, v(u(l))+12))
	at = base.I32_div_s(ar-as, i(272))
	au = 0
	av = *I(p.Add(a, k[5]))
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if aw < au {
		goto k
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = ax
	bo = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, u(c))) = bo
l:
	o = at + -1
	*I(p.Add(a, v(u(c))+12)) = o
	Fn15080(m, c+40, av, c, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto m
	}
	aH = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aH {
		g = o
		goto e
	}
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
	g = o
e:
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	aM = Fn9696(m, aL+f*272+256, c+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, k[6]))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn9696(m, aP+g*272+256, c+28)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = *I(p.Add(a, k[6]))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	base.MemoryCopy(m, aS+f*272+24, l1, i(232))
	aT = *I(p.Add(a, v(u(e))+12))
	base.MemoryCopy(m, aT+g*272+24, l0, i(232))
	q = e + 12
	if u(g) < u(f) {
		goto n
	}
	r = g
o:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = *I(p.Add(a, v(u(e))+12))
	aV = base.I32_div_s(aU-w, i(272))
	if u(r) < u(aV) {
		x = w
		goto p
	}
	Fn15079(m, q, r+1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	x = aX
p:
	d = Fn9012(m, 24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	*I(p.Add(a, v(u(d))+12)) = g
	*I(p.Add(a, v(u(d))+8)) = f
	*I(p.Add(a, v(u(d))+4)) = e
	y = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(d))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = d
	*I(p.Add(a, u(e))) = d
	aZ = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = aZ + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = g
	z = c + 40
	Fn15098(m, c, x+f*272, z, z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(*B(p.Add(a, v(u(c))+4)))
	if a1 != 1 {
		goto q
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+44)) = d
	*I(p.Add(a, v(u(c))+40)) = f
	A = c + 40
	Fn15098(m, c, a2+g*272+12, A, A)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	E = d + 16
r:
	bf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 1))) = b(bf)
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = l2
	bg = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bg {
		goto s
	}
	bh = *I(p.Add(a, v(u(c))+16))
	bi = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
s:
	bj = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bj {
		goto t
	}
	bk = *I(p.Add(a, v(u(c))+28))
	bl = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
t:
	m.G0 = c + 48
	return
b:
	return
q:
	bc = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = C
	bd = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = bd + -1
	Fn9018(m, d, 24)
	a = m.M
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 20, 4)))
	E = be + 16
	goto r
c:
	a8 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < a9 {
		goto u
	}
	ba = *I(p.Add(a, v(u(c))+28))
	bb = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto b
a:
	a4 = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < a5 {
		goto v
	}
	a6 = *I(p.Add(a, v(u(c))+16))
	a7 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto c
f:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	f = ah
	goto d
g:
	Z = *I(p.Add(a, v(u(c))+16))
	aa = *I(p.Add(a, v(u(c))+20))
	Fn7948(m, c, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
i:
	ad = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ae {
		goto w
	}
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto a
j:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	g = aG
	goto e
k:
	ay = *I(p.Add(a, v(u(c))+28))
	az = *I(p.Add(a, v(u(c))+32))
	Fn7948(m, c, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto l
m:
	aC = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aD {
		goto x
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
n:
	r = f
	goto o
}
func Fn23926(m *base.Module, l0 int32) int32 {
	a := m.M
	var c2, c, c3, c4, bf, c5, bg, bh, V, bi, c6, c7, bj, c8, bk, aw i
	var ax, c9, bl, da, bm, db, dc, dd, de, df, dg, dh, W, X, bn, ay i
	var bo, az, f, Y, bp, aA, bq, br, bs, aB, r, aC, E, bt, bu, bv i
	var bw, Z, aa, bx, by, di, ab, F, aD, bz, bA, bB, aE, s, aF, G i
	var bC, bD, bE, bF, ac, ad, bG, bH, dj, dk, dl, dm, bI, dn, do, dp i
	var bJ, ae, K, aG, bK, bL, bM, aH, t, aI, L, bN, bO, bP, bQ, af i
	var ag, bR, bS, dq, dr, ds, dt, du, bT, aJ, dv, bU, aK, N, ah, bV i
	var bW, bX, ai, w, dw, dx, dy, bY, bZ, dz, aL, x, b0, l, O, aj i
	var b1, b2, b3, aM, y, aN, P, b4, b5, b6, b7, ak, al, b8, b9, dA i
	var dB, dC, dD, dE, dF, dG, ca, cb, dH, dI, dJ, cc, cd, aO, q, am i
	var Q, R, z, A, ce, cf, aP, C, aQ, S, cg, ch, ci, cj, an, ao i
	var ck, cl, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, cm i
	var dX, dY, dZ, d0, cn, d1, d2, d3, ap, aq, co, d4, d5, cp, d6, g i
	var d7, D, d8, cq, d9, ea, eb, ar, d, ec, ed, cr, ee, ef, eg, eh i
	var ei, ej, ek, el, em, en, aR, n, eo, ep, aS, cs, eq, aT, ct, er i
	var aU, cu, as, cv, aV, cw, aW, es, aX, aY, et, aZ, a0, eu, ev, ew i
	var ex, ey, ez, eA, cx, eB, eC, cy, cz, eD, eE, eF, cA, eG, eH, eI i
	var eJ, eK, eL, cB, eM, eN, cC, eO, eP, eQ, eR, cD, eS, eT, eU, cE i
	var eV, cF, eW, cG, eX, eY, cH, cI, eZ, a1, e0, e1, at, e, e2, e3 i
	var cJ, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, a2, o, fe, ff, a3 i
	var cK, fg, a4, cL, fh, a5, cM, au, cN, a6, cO, a7, fi, a8, a9, fj i
	var ba, bb, fk, fl, fm, fn, fo, fp, fq, cP, fr, fs, cQ, cR, ft, fu i
	var fv, fw, fx, fy, cS, fz, fA, cT, fB, fC, fD, cU, fE, cV, fF, cW i
	var fG, fH, cX, cY, fI, bc, fJ, cZ, fK, bd, av, be, T i
	var c0, c1, fL, fM, fN, fO, fP, fQ, fR j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = da, df, dI, dY, d2, eu, ex, eA, eF, eK, eT, eW, fk, fn, fq, fC
	_ = fF
	c2 = m.G0
	c = c2 - 4048
	m.G0 = c
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if c3 != 0 {
		goto z
	}
	T = 0
f:
	m.G0 = c + 4048
	return T & 1
z:
	Fn25366(m, l0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	bf = 0
	c5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bf, i(18379848), 4)))))
	if c5 != 1 {
		goto A
	}
	bg = *I(p.Add(a, v(u(l0))+52))
	if bg == 0 {
		aw = bf
		goto B
	}
	bh = 0
	V = bg
C:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn23142(m, l0, c6, V)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	bj = 1
	Fn23927(m, l0, V, bj, bj)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	bk = bh + 1
	if bi != 0 {
		bh = bk
		V = bi
		goto C
	}
	aw = bk
B:
	ax = 0
	*I(p.Add(a, v(u(l0))+52)) = ax
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if c9 == ax {
		T = ax
		goto f
	}
	bl = 0
	da = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, bl, i(17704320), 4))), base.Ui32(aw)))
	bm = *I(p.Add(a, v(u(l0))+1184))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 48, 4)))
	dd = m.T0[dc].(func(*base.Module, i) i)(m, bm)
	a = m.M
	de = m.ExcPending
	if de == 0 {
		df = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, dd, i(5252), 4))), base.Ui32(aw)))
		T = bl
		goto f
	}
b:
	return 0
A:
	dg = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	Fn44975(m, dg, l0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1816, 1))) = b(W)
	*I(p.Add(a, v(u(l0))+1792)) = W
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3532, 1))) = b(W)
	X = 256
	*I(p.Add(a, v(u(c))+3528)) = X
	bn = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+3524)) = bn
	*I(p.Add(a, v(u(c))+3520)) = X
	*I(p.Add(a, v(u(c))+3516)) = c + 3792
	*B(p.Add(a, v(u(c))+3512)) = b(W)
	*I(p.Add(a, v(u(c))+3508)) = X
	*I(p.Add(a, v(u(c))+3504)) = bn
	*I(p.Add(a, v(u(c))+3500)) = X
	*I(p.Add(a, v(u(c))+3496)) = c + 3536
	base.MemoryCopy(m, c+3792, i(10282016), i(43))
	base.MemoryCopy(m, c+3536, i(10282016), i(43))
	ay = *I(p.Add(a, v(u(l0))+52))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	if bo == 0 {
		ai = 1
		goto h
	}
	az = ay
	f = bo
	Y = ay + 8
	bp = 0
D:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 204, 4)))
	br = 305589
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 1))))
	if bs != 0 {
		goto E
	}
	bx = br
	by = 0
F:
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	if by-di == 0 {
		aK = bp
		goto i
	}
	ab = 1
	F = *I(p.Add(a, v(u(l0))+52))
	if F == f {
		aK = ab
		goto i
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 204, 4)))
	bA = 305589
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 1))))
	if bB != 0 {
		goto G
	}
	bG = bA
	bH = 0
H:
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))))
	if bH-dj != 0 {
		goto I
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = dk
	*I(p.Add(a, v(u(f))+8)) = F
J:
	*I(p.Add(a, v(u(l0))+52)) = f
	N = az
	ah = ab
q:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if bV != 0 {
		az = N
		f = bV
		Y = N + 8
		bp = ah
		goto D
	}
	bW = 1
	if ah&bW == 0 {
		ai = bW
		goto h
	}
	c0 = *J(p.Add(a, v(u(l0))+1440))
	bX = base.I32_wrap_i64(j(v(c0&2048) >> 11))
	if bX != 0 {
		ai = bX
		goto h
	}
	*J(p.Add(a, v(u(l0))+1440)) = c0 | 2048
	ai = 0
h:
	w = *I(p.Add(a, v(u(l0))+1024))
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1026, 1))))
	dx = 1
	*B(p.Add(a, v(u(w))+1026)) = b(dx)
	dy = *I(p.Add(a, v(u(w))+4))
	*I(p.Add(a, v(u(w))+4)) = 9
	bY = c + 160
	bZ = c + 120
	dz = *I(p.Add(a, v(u(l0))+52))
	aL = 0
	x = aL
	b0 = aL
	l = dz
	O = aL
K:
	if l == 0 {
		goto L
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 204, 4)))
	b2 = 305589
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))))
	if b3 != 0 {
		goto M
	}
	b8 = b2
	b9 = 0
N:
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 1))))
	if b9-dA == 0 {
		goto r
	}
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1832, 1))))
	if dB != 1 {
		goto r
	}
	dC = *I(p.Add(a, v(u(l0))+1712))
	dD = *I(p.Add(a, v(u(aj))+188))
	dE = *I(p.Add(a, v(u(aj))+192))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dD+dE+-4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+1712)) = dF
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6331, 1))))
	ca = 0
	*B(p.Add(a, v(u(c))+3492)) = b(ca)
	*I(p.Add(a, v(u(c))+3488)) = ca
	*I(p.Add(a, v(u(c))+3484)) = 15060140
	*J(p.Add(a, v(u(c))+3476)) = 0
	cb = *I(p.Add(a, v(u(aj))+196))
	dH = Fn9478(m, cb)
	a = m.M
	dI = Fn28764(m, c+3476, cb, dH)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	cc = 43
	*I(p.Add(a, v(u(c))+3500)) = cc
	*I(p.Add(a, v(u(c))+3520)) = cc
	cd = 0
	aO = b0
	q = l
	am = O
	Q = cd
	R = cd
O:
	if q == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 204, 4)))
	ce = 305589
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if cf != 0 {
		goto P
	}
	ck = ce
	cl = 0
Q:
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 1))))
	if cl-dK == 0 {
		goto c
	}
	dL = *I(p.Add(a, v(u(z))+188))
	dM = *I(p.Add(a, v(u(z))+192))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dL+dM+-4)), 0, 4)))
	dO = *I(p.Add(a, v(u(l0))+1712))
	if dN != dO {
		goto c
	}
	dP = *I(p.Add(a, v(u(z))+200))
	dQ = *I(p.Add(a, v(u(c))+3480))
	if dP != dQ {
		goto c
	}
	dR = *I(p.Add(a, v(u(z))+196))
	dS = *I(p.Add(a, v(u(c))+3476))
	dT = Fn9471(m, dR, dS)
	a = m.M
	if dT != 0 {
		goto c
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1832, 1))))
	if dU != 1 {
		ap = Q
		aq = R
		goto j
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 332, 4)))
	switch dV + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		ap = Q
		aq = R
	}
j:
	co = *I(p.Add(a, v(u(q))+8))
	d4 = *I(p.Add(a, v(u(l0))+56))
	Fn23142(m, l0, d4, q)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cp = 1
	Fn23927(m, l0, q, cp, cp)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aO = co
	q = co
	am = am + 1
	Q = ap
	R = aq
	goto O
i:
	N = f
	ah = aK
	goto q
E:
	aB = bq + 1
	r = br
	aC = 3
	E = bs
T:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if E&255 != bt {
		Z = r
		aa = E
		goto k
	}
	if bt == 0 {
		Z = r
		aa = E
		goto k
	}
	if aC == 0 {
		Z = r
		aa = E
		goto k
	}
	bu = 1
	bv = r + bu
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if bw != 0 {
		aB = aB + bu
		r = bv
		aC = aC + -1
		E = bw
		goto T
	}
	Z = bv
	aa = 0
k:
	bx = Z
	by = aa & 255
	goto F
I:
	dl = *I(p.Add(a, v(u(aD))+188))
	dm = *I(p.Add(a, v(u(aD))+192))
	bI = -4
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dl+dm+bI)), 0, 4)))
	do = *I(p.Add(a, v(u(aA))+188))
	dp = *I(p.Add(a, v(u(aA))+192))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(do+dp+bI)), 0, 4)))
	if u(bJ) < u(dn) {
		bT = F
		aJ = 0
		goto s
	}
	ae = F
U:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	if K == f {
		aK = ab
		goto i
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 204, 4)))
	bL = 305589
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))))
	if bM != 0 {
		goto V
	}
	bR = bL
	bS = 0
W:
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 1))))
	if bS-dq != 0 {
		goto X
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = dr
	*I(p.Add(a, v(u(f))+8)) = K
	bU = ae
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 8, 4))) = f
	N = az
	ah = ab
	goto q
G:
	aE = bz + 1
	s = bA
	aF = 3
	G = bB
Z:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if G&255 != bC {
		ac = s
		ad = G
		goto l
	}
	if bC == 0 {
		ac = s
		ad = G
		goto l
	}
	if aF == 0 {
		ac = s
		ad = G
		goto l
	}
	bD = 1
	bE = s + bD
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if bF != 0 {
		aE = aE + bD
		s = bE
		aF = aF + -1
		G = bF
		goto Z
	}
	ac = bE
	ad = 0
l:
	bG = ac
	bH = ad & 255
	goto H
s:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = dv
	*I(p.Add(a, v(u(f))+8)) = bT
	if aJ == 0 {
		goto J
	}
	bU = aJ
	goto Y
aa:
	bT = K
	aJ = ae
	goto s
X:
	ds = *I(p.Add(a, v(u(aG))+188))
	dt = *I(p.Add(a, v(u(aG))+192))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(ds+dt+-4)), 0, 4)))
	if u(du) <= u(bJ) {
		ae = K
		goto U
	}
	goto aa
V:
	aH = bK + 1
	t = bL
	aI = 3
	L = bM
ab:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if L&255 != bN {
		af = t
		ag = L
		goto m
	}
	if bN == 0 {
		af = t
		ag = L
		goto m
	}
	if aI == 0 {
		af = t
		ag = L
		goto m
	}
	bO = 1
	bP = t + bO
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if bQ != 0 {
		aH = aH + bO
		t = bP
		aI = aI + -1
		L = bQ
		goto ab
	}
	af = bP
	ag = 0
m:
	bR = af
	bS = ag & 255
	goto W
n:
	x = bd
	b0 = av
	l = av
	O = be
	goto K
t:
	*B(p.Add(a, v(u(l0))+v(k[7]))) = b(dG)
	*I(p.Add(a, v(u(l0))+1712)) = dC
	fJ = i(*B(p.Add(a, v(u(c))+3492)))
	if fJ != 1 {
		bd = bc
		av = aO
		be = am
		goto n
	}
	cZ = 0
	*I(p.Add(a, v(u(c))+3488)) = cZ
	*B(p.Add(a, v(u(c))+3492)) = b(cZ)
	fK = *I(p.Add(a, v(u(c))+3476))
	Fn9058(m, fK)
	a = m.M
	bd = bc
	av = aO
	be = am
	goto n
u:
	fE = *I(p.Add(a, v(u(l0))+v(k[8])))
	cV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(fE)), 69, 1))) = b(cV)
	fF = 11010312
	cW = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, u(e))) = cW
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(cW+-12)), 0, 4)))
	fH = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+fG)), 0, 4))) = fH
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	if cX == cV {
		goto ac
	}
	Fn9058(m, cX)
	a = m.M
ac:
	*I(p.Add(a, u(e))) = 11011844
	cY = *I(p.Add(a, v(u(e))+4))
	if cY == 0 {
		goto ad
	}
	fI = i(*B(p.Add(a, v(u(e))+8)))
	if fI != 1 {
		goto ae
	}
	Fn9058(m, cY)
	a = m.M
ae:
	*I(p.Add(a, v(u(e))+4)) = 0
ad:
	bc = cU
	goto t
af:
	fC = Fn9629(m, o)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto b
	}
	cU = 1
	goto u
g:
	fx = i(m.ExcTag)
	fR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fy = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3512, 1))))
	if fy != 1 {
		goto ag
	}
	cS = 0
	*I(p.Add(a, v(u(c))+3508)) = cS
	*B(p.Add(a, v(u(c))+3512)) = b(cS)
	fz = *I(p.Add(a, v(u(c))+3496))
	Fn9058(m, fz)
	a = m.M
ag:
	fA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3532, 1))))
	if fA != 1 {
		goto ah
	}
	cT = 0
	*I(p.Add(a, v(u(c))+3528)) = cT
	*B(p.Add(a, v(u(c))+3532)) = b(cT)
	fB = *I(p.Add(a, v(u(c))+3516))
	Fn9058(m, fB)
	a = m.M
ah:
	{
		m.ExcTag = u(fx)
		m.ExcVals[0] = v(fR)
		m.ExcPending = 1
	}
	goto b
a:
	fu = i(m.ExcTag)
	fQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3492, 1))))
	if fv != 1 {
		goto ai
	}
	fw = *I(p.Add(a, v(u(c))+3476))
	Fn9058(m, fw)
	a = m.M
ai:
	{
		m.ExcTag = u(fu)
		m.ExcVals[0] = v(fQ)
		m.ExcPending = 1
	}
	goto g
v:
	if R&1 != 0 {
		goto aj
	}
	bc = a1
	goto t
w:
	eV = *I(p.Add(a, v(u(l0))+v(k[8])))
	cF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(eV)), 69, 1))) = b(cF)
	eW = 11010312
	cG = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, u(d))) = cG
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(cG+-12)), 0, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+eX)), 0, 4))) = eY
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if cH == cF {
		goto ak
	}
	Fn9058(m, cH)
	a = m.M
ak:
	*I(p.Add(a, u(d))) = 11011844
	cI = *I(p.Add(a, v(u(d))+4))
	if cI == 0 {
		goto al
	}
	eZ = i(*B(p.Add(a, v(u(d))+8)))
	if eZ != 1 {
		goto am
	}
	Fn9058(m, cI)
	a = m.M
am:
	*I(p.Add(a, v(u(d))+4)) = 0
al:
	a1 = cE
	goto v
an:
	eT = Fn9629(m, n)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cE = 1
	goto w
r:
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	eQ = *I(p.Add(a, v(u(l0))+56))
	Fn23142(m, l0, eQ, l)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto g
	}
	cD = 1
	Fn23927(m, l0, l, cD, cD)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto g
	}
	bd = x
	av = eP
	be = O + 1
	goto n
L:
	*I(p.Add(a, v(u(w))+4)) = dy
	*B(p.Add(a, v(u(w))+1026)) = b(dw)
	if ai != 0 {
		goto ao
	}
	fN = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = fN & -2049
ao:
	*I(p.Add(a, v(u(l0))+52)) = 0
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if eE != 1 {
		goto ap
	}
	eF = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704320), 4))), base.Ui32(O)))
	cA = *I(p.Add(a, v(u(l0))+1184))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(eG)), 48, 4)))
	eI = m.T0[eH].(func(*base.Module, i) i)(m, cA)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto g
	}
	eK = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, eI, i(5252), 4))), base.Ui32(O)))
ap:
	eL = i(*B(p.Add(a, v(u(c))+3512)))
	if eL != 1 {
		goto aq
	}
	cB = 0
	*I(p.Add(a, v(u(c))+3508)) = cB
	*B(p.Add(a, v(u(c))+3512)) = b(cB)
	eM = *I(p.Add(a, v(u(c))+3496))
	Fn9058(m, eM)
	a = m.M
aq:
	eN = i(*B(p.Add(a, v(u(c))+3532)))
	if eN != 1 {
		T = x
		goto f
	}
	cC = 0
	*I(p.Add(a, v(u(c))+3528)) = cC
	*B(p.Add(a, v(u(c))+3532)) = b(cC)
	eO = *I(p.Add(a, v(u(c))+3516))
	Fn9058(m, eO)
	a = m.M
	T = x
	goto f
M:
	aM = b1 + 1
	y = b2
	aN = 3
	P = b3
ar:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if P&255 != b4 {
		ak = y
		al = P
		goto o
	}
	if b4 == 0 {
		ak = y
		al = P
		goto o
	}
	if aN == 0 {
		ak = y
		al = P
		goto o
	}
	b5 = 1
	b6 = y + b5
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if b7 != 0 {
		aM = aM + b5
		y = b6
		aN = aN + -1
		P = b7
		goto ar
	}
	ak = b6
	al = 0
o:
	b8 = ak
	b9 = al & 255
	goto N
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if d7 != 3 {
		goto as
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4))) = D
	*I(p.Add(a, v(u(g))+588)) = D
	*B(p.Add(a, v(u(g))+76)) = b(D)
	*H(p.Add(a, v(u(g))+68)) = h(D)
	c1 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 608, 8))) = c1
	*I(p.Add(a, v(u(g))+72)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(g+616)), 0, 8))) = c1
	*I(p.Add(a, base.MemoryEA(m, v(u(g+624)), 0, 4))) = D
as:
	d8 = 256
	*H(p.Add(a, v(u(l0))+v(k[9]))) = h(d8)
	cq = *I(p.Add(a, v(u(l0))+1736))
	d9 = *I(p.Add(a, k[10]))
	*I(p.Add(a, v(u(l0))+1736)) = d9
	if Q&1 != 0 {
		goto at
	}
	a1 = x
	goto v
P:
	aP = A + 1
	C = ce
	aQ = 3
	S = cf
au:
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if S&255 != cg {
		an = C
		ao = S
		goto p
	}
	if cg == 0 {
		an = C
		ao = S
		goto p
	}
	if aQ == 0 {
		an = C
		ao = S
		goto p
	}
	ch = 1
	ci = C + ch
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if cj != 0 {
		aP = aP + ch
		C = ci
		aQ = aQ + -1
		S = cj
		goto au
	}
	an = ci
	ao = 0
p:
	ck = an
	cl = ao & 255
	goto Q
R:
	d0 = Fn9478(m, A)
	a = m.M
	cn = 0
	Fn26823(m, l0, c+3496, A, d0, cn, cn)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = Fn9813(m, c+3496, 44)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	ap = Q
	aq = 1
	goto j
S:
	dW = Fn9478(m, A)
	a = m.M
	cm = 0
	Fn26823(m, l0, c+3516, A, dW, cm, cm)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = Fn9813(m, c+3516, 44)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ap = 1
	aq = R
	goto j
at:
	ea = *I(p.Add(a, v(u(c))+3516))
	eb = *I(p.Add(a, v(u(c))+3520))
	ar = 0
	d = Fn44047(m, c+24, l0, ea, eb+-1, ar, 1, ar, ar, ar)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cr = ed + -12
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 4)))
	ef = *I(p.Add(a, v(u(c))+3476))
	*I(p.Add(a, base.MemoryEA(m, v(u(bZ+ee)), 0, 4))) = ef
	eg = *I(p.Add(a, u(cr)))
	eh = *I(p.Add(a, v(u(l0))+v(k[8])))
	ei = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(eh)), 69, 1))) = b(ei)
	*I(p.Add(a, v(u(l0))+1736)) = cq
	ej = *I(p.Add(a, v(u(c))+3480))
	*I(p.Add(a, base.MemoryEA(m, v(u(bY+eg)), 0, 4))) = ej
	ek = Fn43648(m, 18376512, d)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto d
	}
	if ek != 0 {
		goto av
	}
	em = Fn43619(m, 18376512, l0, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto d
	}
	aR = 0
	if (base.B2i32(em != aR)|x)&1 == aR {
		cE = aR
		goto w
	}
av:
	n = Fn9626(m, c+8)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto d
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aS = 0
	cs = Fn64572(m, ep, 65536, aS, aS)
	a = m.M
	if cs == aS {
		goto aw
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 8))) = 1
aw:
	eq = *I(p.Add(a, u(n)))
	aT = 0
	ct = Fn64572(m, eq, 2, aT, aT)
	a = m.M
	if ct == aT {
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8))) = 10723
ax:
	er = *I(p.Add(a, u(n)))
	aU = 0
	cu = Fn64572(m, er, 128, aU, aU)
	a = m.M
	if cu == aU {
		goto ay
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8))) = 2075
ay:
	as = 28
az:
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+i(k[11]))), 0, 1))))
	if cv == 47 {
		goto x
	}
	if cv == 92 {
		goto x
	}
	aV = -1
	cw = as + aV
	if cw != aV {
		as = cw
		goto az
	}
	aW = aV
aA:
	es = *I(p.Add(a, u(n)))
	aX = 0
	aY = Fn64572(m, es, 64, aX, aX)
	a = m.M
	if aY == aX {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4))) = 27 - aW
	*I(p.Add(a, u(aY))) = aW + 514684
aB:
	et = *I(p.Add(a, u(n)))
	aZ = 0
	a0 = Fn64572(m, et, 256, aZ, aZ)
	a = m.M
	if a0 == aZ {
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4))) = 22
	*I(p.Add(a, u(a0))) = 151979
aC:
	eu = Fn9627(m, n, 10723, 0)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto aD
	}
	goto an
d:
	ez = i(m.ExcTag)
	fM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eA = 11010312
	cx = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = cx
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(cx+-12)), 0, 4)))
	eC = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+eB)), 0, 4))) = eC
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if cy == 0 {
		goto aE
	}
	Fn9058(m, cy)
	a = m.M
aE:
	*I(p.Add(a, u(d))) = 11011844
	cz = *I(p.Add(a, v(u(d))+4))
	if cz == 0 {
		goto aF
	}
	eD = i(*B(p.Add(a, v(u(d))+8)))
	if eD != 1 {
		goto aG
	}
	Fn9058(m, cz)
	a = m.M
aG:
	*I(p.Add(a, v(u(d))+4)) = 0
aF:
	{
		m.ExcTag = u(ez)
		m.ExcVals[0] = v(fM)
		m.ExcPending = 1
	}
	goto a
x:
	aW = as
	goto aA
aD:
	ew = i(m.ExcTag)
	fL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ex = Fn9629(m, n)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto d
	}
	{
		m.ExcTag = u(ew)
		m.ExcVals[0] = v(fL)
		m.ExcPending = 1
	}
	goto d
aj:
	e0 = *I(p.Add(a, v(u(c))+3496))
	e1 = *I(p.Add(a, v(u(c))+3500))
	at = 0
	e = Fn44047(m, c+24, l0, e0, e1+-1, at, 1, at, at, at)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cJ = e3 + -12
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	e5 = *I(p.Add(a, v(u(c))+3476))
	*I(p.Add(a, base.MemoryEA(m, v(u(bZ+e4)), 0, 4))) = e5
	e6 = *I(p.Add(a, u(cJ)))
	e7 = *I(p.Add(a, v(u(l0))+v(k[8])))
	e8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e7)), 69, 1))) = b(e8)
	*I(p.Add(a, v(u(l0))+1736)) = cq
	e9 = *I(p.Add(a, v(u(c))+3480))
	*I(p.Add(a, base.MemoryEA(m, v(u(bY+e6)), 0, 4))) = e9
	fa = Fn43648(m, 18376512, e)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto e
	}
	if fa != 0 {
		goto aH
	}
	fc = Fn43619(m, 18376512, l0, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto e
	}
	a2 = 0
	if (base.B2i32(fc != a2)|a1)&1 == a2 {
		cU = a2
		goto u
	}
aH:
	o = Fn9626(m, c+8)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto e
	}
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	a3 = 0
	cK = Fn64572(m, ff, 65536, a3, a3)
	a = m.M
	if cK == a3 {
		goto aI
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 8))) = 1
aI:
	fg = *I(p.Add(a, u(o)))
	a4 = 0
	cL = Fn64572(m, fg, 2, a4, a4)
	a = m.M
	if cL == a4 {
		goto aJ
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 8))) = 10723
aJ:
	fh = *I(p.Add(a, u(o)))
	a5 = 0
	cM = Fn64572(m, fh, 128, a5, a5)
	a = m.M
	if cM == a5 {
		goto aK
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 8))) = 2103
aK:
	au = 28
aL:
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+i(k[11]))), 0, 1))))
	if cN == 47 {
		goto y
	}
	if cN == 92 {
		goto y
	}
	a6 = -1
	cO = au + a6
	if cO != a6 {
		au = cO
		goto aL
	}
	a7 = a6
aM:
	fi = *I(p.Add(a, u(o)))
	a8 = 0
	a9 = Fn64572(m, fi, 64, a8, a8)
	a = m.M
	if a9 == a8 {
		goto aN
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4))) = 27 - a7
	*I(p.Add(a, u(a9))) = a7 + 514684
aN:
	fj = *I(p.Add(a, u(o)))
	ba = 0
	bb = Fn64572(m, fj, 256, ba, ba)
	a = m.M
	if bb == ba {
		goto aO
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4))) = 22
	*I(p.Add(a, u(bb))) = 151979
aO:
	fk = Fn9627(m, o, 10723, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto aP
	}
	goto af
e:
	fp = i(m.ExcTag)
	fP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fq = 11010312
	cP = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = cP
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(cP+-12)), 0, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+fr)), 0, 4))) = fs
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	if cQ == 0 {
		goto aQ
	}
	Fn9058(m, cQ)
	a = m.M
aQ:
	*I(p.Add(a, u(e))) = 11011844
	cR = *I(p.Add(a, v(u(e))+4))
	if cR == 0 {
		goto aR
	}
	ft = i(*B(p.Add(a, v(u(e))+8)))
	if ft != 1 {
		goto aS
	}
	Fn9058(m, cR)
	a = m.M
aS:
	*I(p.Add(a, v(u(e))+4)) = 0
aR:
	{
		m.ExcTag = u(fp)
		m.ExcVals[0] = v(fP)
		m.ExcPending = 1
	}
	goto a
y:
	a7 = au
	goto aM
aP:
	fm = i(m.ExcTag)
	fO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fn = Fn9629(m, o)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto e
	}
	{
		m.ExcTag = u(fm)
		m.ExcVals[0] = v(fO)
		m.ExcPending = 1
	}
	goto e
}
func Fn25353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, bt, d, bu, aA, bv, bw, bx, s, by, bz, bA, bB, bC, n, bD i
	var bE, bF, X, bG, aB, bH, aC, bI, bJ, aD, t, P, aE, bK, Y, aF i
	var bL, aG, aH, y, Q, bM, an, bN, bO, Z, bP, aI, bQ, aJ, bR, aa i
	var bS, aK, bT, aL, bU, bV, bW, aM, ab, bX, bY, bZ, b0, b1, b2, b3 i
	var ac, b4, b5, b6, b7, ao, ap, aq, b8, b9, ca, cb, cc, cd, ce, cf i
	var cg, c, ch, ci, cj, L, r, aN, aO, aP, ad, aQ, aR, aS, g, ar i
	var z, ck, aT, A, cl, cm, cn, C, aU, aV, co, ae, R, aW, aX, aY i
	var cp, cq, cr, cs, D, e, ct, aZ, cu, cv, cw, l, cx, cy, cz, cA i
	var cB, cC, cD, cE, cF, cG, cH, cI, T, cJ, cK, cL, af, cM, a0, cN i
	var a1, cO, cP, cQ, cR, cS, a2, a3, cT, cU, cV, cW, cX, ag, cY, a4 i
	var cZ, a5, c0, c1, N, o, a6, c2, ah, c3, a7, a8, E, V, c4, as i
	var c5, c6, ai, c7, a9, c8, ba, c9, aj, da, bb, db, bc, dc, dd, de i
	var bd, df, be, bf, bg, dg, dh, bh, bi, di, dj, dk, W, dl, bj, bk i
	var dm, dn, do, ak, G, bl, dp, at, bm, bn, au, dq, bo, al, dr, av i
	var ds, dt, du, dv, dw, dx, bp, dy, dz, dA, dB, dC, dD, K, dE, dF i
	var dG, dH, dI, dJ, dK, w, dL, aw, dM, dN, dO, dP, am, ax i
	var dQ, O, q, dR, dS, x, ay, dT, dU, dV, dW, dX, dY, dZ, bq j
	var br, bs f
	_, _, _, _, _, _, _, _, _, _ = bG, bP, bS, cy, cB, cM, cY, c7, da, dF
	az = 0
	bt = m.G0
	d = bt - 128
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4))) = az
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if bu == az {
		goto y
	}
	aA = 0
	Fn52178(m, 1192, aA, aA)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	am = 1
e:
	m.G0 = d + 128
	return am
y:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 68, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 132, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 156, 4)))
	if by == 0 {
		goto z
	}
	*I(p.Add(a, v(u(d))+64)) = 861419
	bz = 0
	bA = *I(p.Add(a, base.MemoryEA(m, 0, 14840796, 4)))
	*I(p.Add(a, v(u(d))+68)) = bA
	Fn52178(m, 1221, bz, d+64)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		goto b
	}
a:
	return 0
z:
	bC = *I(p.Add(a, v(u(s))+20))
	n = Fn9646(m, d+80, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 1
	*J(p.Add(a, v(u(d))+104)) = 4
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4356, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	bG = base.B2i32(X < 0)
	if X < 0 {
		goto A
	}
	aB = n
B:
	bH = *I(p.Add(a, v(u(n))+4))
	if X < 0 {
		goto C
	}
	aC = X
D:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4360, 4)))
	m.T0[bI].(func(*base.Module, i, i, i, i, i))(m, bE, aB, aC, d+112, d+104)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto i
	}
	ax = l1 + i(k[12])
	aD = l1 + 4332
	t = *I(p.Add(a, v(u(l1))+v(k[13])))
	if t == 0 {
		goto j
	}
	P = *I(p.Add(a, v(u(d))+112))
	aE = base.I32_popcnt(t)
	if 1 < u(aE) {
		goto E
	}
	Y = (t + -1) & P
k:
	aF = 1
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bL+Y<<2)), 0, 4)))
	if aG == 0 {
		ab = aF
		goto f
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if aH == 0 {
		ab = aF
		goto f
	}
	y = aH
F:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if Q == P {
		goto G
	}
	if 1 < u(aE) {
		goto H
	}
	an = Q & (t + -1)
l:
	if an != Y {
		goto j
	}
I:
	aM = *I(p.Add(a, u(y)))
	if aM != 0 {
		y = aM
		goto F
	}
j:
	ab = 1
f:
	bX = i(*S(p.Add(a, v(u(n))+11)))
	if -1 < bX {
		goto J
	}
	bY = *I(p.Add(a, u(n)))
	bZ = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bY, bZ&2147483647)
	a = m.M
J:
	if ab != 0 {
		goto K
	}
	b0 = *I(p.Add(a, v(u(s))+20))
	*I(p.Add(a, v(u(d))+48)) = b0
	Fn52178(m, 1066, 0, d+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto L
	}
	goto b
m:
	if T == 0 {
		goto M
	}
	Fn9058(m, T)
	a = m.M
M:
	du = *I(p.Add(a, v(u(d))+100))
	dv = Fn23963(m, l1, du)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto n
	}
	dx = *I(p.Add(a, v(u(d))+100))
	bp = 0
	dy = Fn15133(m, l1, 1, dx, bp, -1, bp)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != 0 {
		goto n
	}
	dA = *I(p.Add(a, v(u(d))+100))
	dB = Fn25354(m, l1, dA)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == 0 {
		goto N
	}
n:
	dD = *I(p.Add(a, v(u(d))+92))
	K = Fn9646(m, d+80, dD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = Fn25355(m, aD, K)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto O
	}
	dN = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < dN {
		goto b
	}
	dO = *I(p.Add(a, u(K)))
	dP = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, dO, dP&2147483647)
	a = m.M
	goto b
o:
	ak = *I(p.Add(a, v(u(e))+4))
	G = *I(p.Add(a, v(u(l1))+v(k[13])))
	bl = base.I32_popcnt(G)
	if 1 < u(bl) {
		goto P
	}
	at = (G + -1) & ak
p:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bn = bm + at<<2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	if au != 0 {
		goto Q
	}
	dq = *I(p.Add(a, v(u(l1))+v(k[14])))
	*I(p.Add(a, u(e))) = dq
	*I(p.Add(a, v(u(l1))+v(k[14]))) = e
	*I(p.Add(a, u(bn))) = l1 + 4344
	bo = *I(p.Add(a, u(e)))
	if bo == 0 {
		goto q
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	if 1 < u(bl) {
		goto R
	}
	av = al & (G + -1)
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(bm+av<<2)), 0, 4))) = e
q:
	dt = *I(p.Add(a, v(u(l1))+v(k[15])))
	*I(p.Add(a, v(u(l1))+v(k[15]))) = dt + 1
	goto m
S:
	bj = 0
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(l))+12)) = bj
	if bk == bj {
		goto T
	}
	Fn9058(m, bk)
	a = m.M
T:
	dm = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < dm {
		goto U
	}
	dn = *I(p.Add(a, u(l)))
	do = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, dn, do&2147483647)
	a = m.M
U:
	Fn9058(m, e)
	a = m.M
	goto m
c:
	dl = i(m.ExcTag)
	dY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if W == 0 {
		goto V
	}
	Fn9058(m, W)
	a = m.M
V:
	{
		m.ExcTag = u(dl)
		m.ExcVals[0] = v(dY)
		m.ExcPending = 1
	}
	goto a
W:
	dW = *J(p.Add(a, v(u(d))+80))
	*U(p.Add(a, v(u(e))+4)) = u(dW)
	*J(p.Add(a, v(u(d))+80)) = 1
	*J(p.Add(a, v(u(d))+112)) = 4
	cW = *I(p.Add(a, v(u(l1))+v(k[16])))
	cX = *I(p.Add(a, v(u(e))+8))
	ag = i(*S(p.Add(a, v(u(e))+19)))
	cY = base.B2i32(ag < 0)
	if ag < 0 {
		goto X
	}
	a4 = l
Y:
	cZ = *I(p.Add(a, v(u(e))+12))
	if ag < 0 {
		goto Z
	}
	a5 = ag
aa:
	c0 = *I(p.Add(a, v(u(l1))+v(k[17])))
	m.T0[c0].(func(*base.Module, i, i, i, i, i))(m, cW, a4, a5, d+80, d+112)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(d))+80))
	*I(p.Add(a, v(u(e))+4)) = N
	o = *I(p.Add(a, v(u(l1))+v(k[13])))
	if o == 0 {
		goto d
	}
	a6 = base.I32_popcnt(o)
	if 1 < u(a6) {
		goto ab
	}
	ah = (o + -1) & N
s:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c3+ah<<2)), 0, 4)))
	if a7 == 0 {
		goto d
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if a8 == 0 {
		goto d
	}
	E = a8
ac:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if V == N {
		goto ad
	}
	if 1 < u(a6) {
		goto ae
	}
	as = V & (o + -1)
t:
	if as == ah {
		goto u
	}
d:
	br = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 4364, 4)))
	df = *I(p.Add(a, v(u(l1))+v(k[15])))
	bs = base.F32_convert_i32_u(df + 1)
	if o == 0 {
		goto af
	}
	if base.F32_lt(base.F32_mul(br, base.F32_convert_i32_u(o)), bs) == 0 {
		goto o
	}
af:
	be = o<<1 | (base.B2i32(u(o) < 3) | base.B2i32(o&(o+-1) != 0))
	bf = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(bs, br)))
	if u(bf) < u(be) {
		goto ag
	}
	bg = bf
ah:
	Fn24082(m, aD, bg)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto g
	}
	goto o
h:
	cQ = i(m.ExcTag)
	dV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 127, 1))))
	if cS == 0 {
		goto v
	}
	a2 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(l))+12)) = a2
	if a3 == a2 {
		goto ai
	}
	Fn9058(m, a3)
	a = m.M
ai:
	cT = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < cT {
		goto v
	}
	cU = *I(p.Add(a, u(l)))
	cV = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
v:
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(dV)
		m.ExcPending = 1
	}
	W = cR
	goto c
w:
	*J(p.Add(a, v(u(d))+80)) = 1
	*I(p.Add(a, v(u(d))+120)) = T
	cJ = 1
	*B(p.Add(a, v(u(d))+127)) = b(cJ)
	*J(p.Add(a, v(u(d))+112)) = 4
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4356, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	cM = base.B2i32(af < 0)
	if af < 0 {
		goto aj
	}
	a0 = l
ak:
	cN = *I(p.Add(a, v(u(e))+12))
	if af < 0 {
		goto al
	}
	a1 = af
am:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4360, 4)))
	m.T0[cO].(func(*base.Module, i, i, i, i, i))(m, cK, a0, a1, d+80, d+112)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto h
	}
	goto W
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = D
	T = 0
	goto w
i:
	cF = i(m.ExcTag)
	dU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cG {
		goto ao
	}
	cH = *I(p.Add(a, u(n)))
	cI = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(dU)
		m.ExcPending = 1
	}
	goto a
A:
	aB = bF
	goto B
C:
	aC = bH
	goto D
E:
	if u(P) < u(t) {
		Y = P
		goto k
	}
	bK = base.I32_rem_u_s(P, t)
	Y = bK
	goto k
G:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4368, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 19, 1))))
	bP = base.B2i32(Z < 0)
	if Z < 0 {
		goto ap
	}
	aI = y + 8
aq:
	bQ = *I(p.Add(a, v(u(y))+12))
	if Z < 0 {
		goto ar
	}
	aJ = Z
as:
	bR = *I(p.Add(a, u(n)))
	aa = i(*S(p.Add(a, v(u(n))+11)))
	bS = base.B2i32(aa < 0)
	if aa < 0 {
		goto at
	}
	aK = n
au:
	bT = *I(p.Add(a, v(u(n))+4))
	if aa < 0 {
		goto av
	}
	aL = aa
aw:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4372, 4)))
	bV = m.T0[bU].(func(*base.Module, i, i, i, i, i) i)(m, bN, aI, aJ, aK, aL)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto i
	}
	if bV != 0 {
		goto I
	}
	ab = 0
	goto f
H:
	if u(Q) < u(t) {
		an = Q
		goto l
	}
	bM = base.I32_rem_u_s(Q, t)
	an = bM
	goto l
ap:
	aI = bO
	goto aq
ar:
	aJ = bQ
	goto as
at:
	aK = bR
	goto au
av:
	aL = bT
	goto aw
K:
	b2 = *I(p.Add(a, v(u(s))+12))
	b3 = Fn9478(m, b2)
	a = m.M
	ac = 1
	b4 = *I(p.Add(a, v(u(s))+16))
	b5 = Fn9478(m, b4)
	a = m.M
	b6 = *I(p.Add(a, v(u(s))+20))
	b7 = Fn9478(m, b6)
	a = m.M
	ao = b5 + ac
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4))) = 0
	ap = b7 + ac
	*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = ap
	*I(p.Add(a, v(u(d))+4)) = 1200
	aq = b3 + ac
	*I(p.Add(a, v(u(d))+12)) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = d + 96
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = d + 92
	*I(p.Add(a, u(d))) = d + 100
	*I(p.Add(a, v(u(d))+8)) = d + 104
	b8 = *I(p.Add(a, base.MemoryEA(m, 0, 17901612, 4)))
	b9 = Fn52147(m, b8, 16, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		am = ac
		goto e
	}
	if aq == 0 {
		goto ax
	}
	cb = *I(p.Add(a, v(u(d))+104))
	cc = *I(p.Add(a, v(u(s))+12))
	base.MemoryCopy(m, cb, cc, aq)
ax:
	if ao == 0 {
		goto ay
	}
	cd = *I(p.Add(a, v(u(d))+96))
	ce = *I(p.Add(a, v(u(s))+16))
	base.MemoryCopy(m, cd, ce, ao)
ay:
	if ap == 0 {
		goto az
	}
	cf = *I(p.Add(a, v(u(d))+92))
	cg = *I(p.Add(a, v(u(s))+20))
	base.MemoryCopy(m, cf, cg, ap)
az:
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 480, 8)))
	c = *I(p.Add(a, v(u(d))+100))
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = O
	ch = *I(p.Add(a, v(u(d))+92))
	*I(p.Add(a, v(u(c))+20)) = ch
	ci = *I(p.Add(a, v(u(d))+96))
	*I(p.Add(a, v(u(c))+16)) = ci
	cj = *I(p.Add(a, v(u(d))+104))
	*I(p.Add(a, v(u(c))+12)) = cj
	*J(p.Add(a, v(u(c))+4)) = O
	L = 0
	*I(p.Add(a, u(c))) = L
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(L)
	*I(p.Add(a, v(u(c))+72)) = L
	*J(p.Add(a, v(u(c))+64)) = O
	*B(p.Add(a, v(u(c))+60)) = b(L)
	*I(p.Add(a, v(u(c))+56)) = L
	*J(p.Add(a, v(u(c))+48)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(L)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = O
	base.MemoryFill(m, c+92, i(0), i(73))
	base.MemoryFill(m, c+168, i(0), i(84))
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 8))) = q
	r = 0
	dR = *J(p.Add(a, k[18]))
	*J(p.Add(a, v(u(c))+324)) = dR
	aN = c + 340
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = q
	aO = c + 348
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = q
	aP = c + 356
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 8))) = q
	ad = 1
	*I(p.Add(a, v(u(c))+364)) = ad
	aQ = c + 376
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = r
	aR = c + 380
	*I(p.Add(a, v(u(c))+384)) = aR
	aS = 14814388
	*I(p.Add(a, v(u(c))+380)) = aS
	g = c + 252
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 2))) = h(r)
	*J(p.Add(a, u(g))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4))) = r
	*B(p.Add(a, v(u(g))+40)) = b(ad)
	*B(p.Add(a, v(u(g))+30)) = b(ad)
	*I(p.Add(a, v(u(g))+60)) = r
	*I(p.Add(a, v(u(g))+52)) = r
	*I(p.Add(a, v(u(g))+44)) = r
	*J(p.Add(a, v(u(g))+32)) = q
	*B(p.Add(a, v(u(g))+64)) = b(r)
	*B(p.Add(a, v(u(g))+56)) = b(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+260)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+268)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+275)), 0, 4))) = r
	dS = *J(p.Add(a, k[19]))
	*J(p.Add(a, v(u(g))+72)) = dS
	*J(p.Add(a, u(aN))) = q
	*J(p.Add(a, u(aO))) = q
	*J(p.Add(a, u(aP))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 8))) = q
	*I(p.Add(a, v(u(g))+112)) = ad
	*I(p.Add(a, u(aQ))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 136, 4))) = r
	*I(p.Add(a, v(u(g))+128)) = aS
	*I(p.Add(a, v(u(g))+132)) = aR
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 140, 1))) = b(r)
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4))) = ar
	*B(p.Add(a, v(u(c))+464)) = b(ar)
	*I(p.Add(a, v(u(c))+460)) = ar
	base.MemoryFill(m, c+400, i(0), i(57))
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = z
	*J(p.Add(a, v(u(c))+480)) = dQ
	*I(p.Add(a, v(u(c))+476)) = z
	*H(p.Add(a, v(u(c))+472)) = h(z)
	*I(p.Add(a, v(u(c))+452)) = -2147483648
	x = 0
	*J(p.Add(a, v(u(c))+488)) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c+496)), 0, 1))) = b(z)
	*J(p.Add(a, v(u(c))+504)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+525)), 0, 8))) = x
	*I(p.Add(a, v(u(c))+536)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+539)), 0, 4))) = z
	*J(p.Add(a, v(u(c))+544)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 1))) = b(z)
	base.MemoryFill(m, c+572, i(0), i(38))
	ck = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 2))) = h(ck)
	*I(p.Add(a, v(u(c))+616)) = c + 612
	*I(p.Add(a, v(u(c))+612)) = 14814388
	base.MemoryFill(m, c+628, i(0), i(413))
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1044, 8))) = ay
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1072, 4))) = aT
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1052)), 0, 1))) = b(aT)
	*J(p.Add(a, v(u(c))+1056)) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1063)), 0, 8))) = ay
	base.MemoryFill(m, c+1080, i(0), i(116))
	A = c + 648
	cl = 4
	cm = *I(p.Add(a, v(u(c))+12))
	cn = *I(p.Add(a, v(u(c))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 6, 1))) = b(cl)
	C = 0
aA:
	aU = A + C
	if C == 192 {
		goto aB
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm+C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aU+7)), 0, 1))) = b(aV)
	if aV != 0 {
		C = C + 1
		goto aA
	}
aC:
	*H(p.Add(a, v(u(A))+2)) = h(C)
	ae = 0
	R = C + 8
aD:
	aW = A + R
	if ae == 192 {
		goto aE
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cn+ae)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(aX)
	aY = 1
	if aX != 0 {
		ae = ae + aY
		R = R + aY
		goto aD
	}
aF:
	cq = R + -5
	*H(p.Add(a, u(A))) = h(cq)
	cr = i(*H(p.Add(a, v(u(A))+2)))
	cs = R - cr + -8
	*H(p.Add(a, v(u(A))+4)) = h(cs)
	*I(p.Add(a, v(u(c))+1048)) = 2998
	*I(p.Add(a, v(u(c))+1044)) = 340430
	*I(p.Add(a, v(u(c))+644)) = 0
	*J(p.Add(a, v(u(c))+628)) = 4294967297
	D = *I(p.Add(a, v(u(d))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 544, 4))) = 1
	e = Fn52206(m, 24, 1040)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto aG
	}
	if e != 0 {
		goto aH
	}
	aZ = Fn9036(m, 4)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = 9706628
	Fn9040(m, aZ, 9706744, 3542)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto a
aB:
	co = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aU+7)), 0, 1))) = b(co)
	goto aC
aE:
	cp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(cp)
	goto aF
aG:
	W = D
	goto c
aH:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4))) = D
	cw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 127, 1))) = b(cw)
	l = e + 8
	cx = *I(p.Add(a, v(u(d))+92))
	cy = Fn9646(m, l, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto aJ
	}
	goto an
aI:
	W = D
	goto c
x:
	goto h
aJ:
	cA = i(m.ExcTag)
	dT = j(m.ExcVals[0])
	m.ExcPending = 0
	if cA != 0 {
		m.ExcPending = 1
		goto x
	}
	m.G0 = d
	cB = Fn9042(m, i(dT))
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto x
	}
	cD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 127, 1))) = b(cD)
	*I(p.Add(a, v(u(d))+120)) = D
	Fn9043(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto h
	}
	T = D
	goto w
aj:
	a0 = cL
	goto ak
al:
	a1 = cN
	goto am
g:
	dh = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bh = 0
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(l))+12)) = bh
	if bi == bh {
		goto aK
	}
	Fn9058(m, bi)
	a = m.M
aK:
	di = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < di {
		goto aL
	}
	dj = *I(p.Add(a, u(l)))
	dk = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
aL:
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(dh)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
	W = T
	goto c
X:
	a4 = cX
	goto Y
Z:
	a5 = cZ
	goto aa
ab:
	if u(N) < u(o) {
		ah = N
		goto s
	}
	c2 = base.I32_rem_u_s(N, o)
	ah = c2
	goto s
u:
	bd = *I(p.Add(a, u(E)))
	if bd != 0 {
		E = bd
		goto ac
	}
	goto d
ad:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4368, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 19, 1))))
	c7 = base.B2i32(ai < 0)
	if ai < 0 {
		goto aM
	}
	a9 = E + 8
aN:
	c8 = *I(p.Add(a, v(u(E))+12))
	if ai < 0 {
		goto aO
	}
	ba = ai
aP:
	c9 = *I(p.Add(a, v(u(e))+8))
	aj = i(*S(p.Add(a, v(u(e))+19)))
	da = base.B2i32(aj < 0)
	if aj < 0 {
		goto aQ
	}
	bb = l
aR:
	db = *I(p.Add(a, v(u(e))+12))
	if aj < 0 {
		goto aS
	}
	bc = aj
aT:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4372, 4)))
	dd = m.T0[dc].(func(*base.Module, i, i, i, i, i) i)(m, c5, a9, ba, bb, bc)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto g
	}
	if dd == 0 {
		goto S
	}
	goto u
ae:
	if u(V) < u(o) {
		as = V
		goto t
	}
	c4 = base.I32_rem_u_s(V, o)
	as = c4
	goto t
aM:
	a9 = c6
	goto aN
aO:
	ba = c8
	goto aP
aQ:
	bb = c9
	goto aR
aS:
	bc = db
	goto aT
ag:
	bg = be
	goto ah
P:
	if u(ak) < u(G) {
		at = ak
		goto p
	}
	dp = base.I32_rem_u_s(ak, G)
	at = dp
	goto p
Q:
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	*I(p.Add(a, u(e))) = ds
	*I(p.Add(a, u(au))) = e
	goto q
R:
	if u(al) < u(G) {
		av = al
		goto r
	}
	dr = base.I32_rem_u_s(al, G)
	av = dr
	goto r
N:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	if u(dL+-3) < 2 {
		am = 0
		goto e
	}
	bq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 608, 8))) = bq
	aw = 0
	*I(p.Add(a, v(u(w))+588)) = aw
	*B(p.Add(a, v(u(w))+76)) = b(aw)
	*I(p.Add(a, v(u(w))+72)) = 1
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 628, 4)))
	*I(p.Add(a, v(u(w))+624)) = dM
	*J(p.Add(a, base.MemoryEA(m, v(u(w+616)), 0, 8))) = bq
	am = aw
	goto e
O:
	dH = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	dI = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < dI {
		goto aU
	}
	dJ = *I(p.Add(a, u(K)))
	dK = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, dJ, dK&2147483647)
	a = m.M
aU:
	{
		m.ExcTag = u(dH)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn25867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, bm, c, ah, bn, bo, bp, ai, bq, k, f, br, bs, bt, aj, ak i
	var al, am, an, bu, bv, bw, ao, t, bx, by, bz, bA, w, bB, ap, bC i
	var aq, bD, bE, bF, bG, bH, bI, bJ, bK, bL, ar, h, as, bM, l, bN i
	var P, at, au, Q, bO, bP, R, bQ, bR, bS, bT, av, aw, ax, bU, bV i
	var x, bW, ay, bX, az, bY, bZ, b0, b1, b2, b3, b4, b5, y, b6, aA i
	var b7, aB, b8, b9, ca, cb, cc, cd, ce, cf, cg, aC, ch, ci, cj, ck i
	var cl, T, cm, cn, co, cp, aD, aE, cq, cr, z, cs, aF, ct, aG, cu i
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, U, cH, cI, cJ i
	var cK, aH, aI, cL, cM, A, cN, aJ, cO, aK, cP, cQ, cR, cS, cT, cU i
	var cV, cW, cX, cY, cZ, c0, aL, c1, c2, c3, c4, c5, c6, c7, aM, c8 i
	var c9, da, db, dc, dd, de, df, dg, dh, aN, di, dj, aO, dk, dl, dm i
	var dn, do, C, dp, E, dq, aP, dr, aQ, ds, dt, du, dv, dw, F, dx i
	var G, dy, aR, dz, aS, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK i
	var dL, dM, dN, e, dO, V, W, dP, H, dQ, aT, dR, K, g, dS, L i
	var dT, aU, dU, aV, X, Y, Z, aW, aX, aY, aZ, a0, aa, a1, a2, dV i
	var dW, ab, N, dX, n, dY, a3, dZ, d0, d1, a4, ac, ad, ae, a5, a6 i
	var a7, a8, a9, af, d2, ba, d3, d4, O, d5, bb, d6, bc, d7, d8, d9 i
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, bd, be, bf, bg i
	var bh, em, en, eo, ep, eq, bi, er, es, et i
	var eu, ev, bj, bk, ew, ex, bl, ey, ez, eA, o, eB, eC, q, eD, eE j
	var eF, r, eG, s, eH, eI, eJ, eK, eL j
	var eM d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bB, bD, bW, bY, b6, b8, ch, cj, cs, cu, cN, cP, dg, di, dk
	_, _, _, _, _, _, _, _, _, _, _ = dm, dq, ds, du, dy, dA, dQ, dT, dY, d5, d7
	ag = 0
	bm = m.G0
	c = bm - 176
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	ah = l0 + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = ag
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = i(u(bn) >> 1)
	Fn18676(m, c+164, 1560279, c+96)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		bi = ag
		goto g
	}
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 8)))
	*J(p.Add(a, u(l0))) = eu
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, u(ah))) = bp
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 288, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 0
	*J(p.Add(a, v(u(c))+164)) = 0
	k = ai
n:
	if k != ai+bq*48 {
		goto o
	}
	f = 0
p:
	br = *I(p.Add(a, v(u(l1))+24))
	if u(f) < u(br) {
		goto q
	}
	bs = Fn7953(m, l0, 1555689, 2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+152)) = c + 164
	aj = c + 152
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if al == 0 {
		goto r
	}
	Fn14958(m, ak, al)
	a = m.M
	am = *I(p.Add(a, u(aj)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	Fn9018(m, an, bu-an)
	a = m.M
r:
	m.G0 = c + 176
	return
s:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	er = i(m.ExcTag)
	eL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(bi) {
		goto t
	}
	es = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, es, et&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(er)
		m.ExcVals[0] = v(eL)
		m.ExcPending = 1
	}
	return
u:
	eo = i(*S(p.Add(a, v(u(c))+163)))
	if -1 < eo {
		goto v
	}
	ep = *I(p.Add(a, u(e)))
	eq = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, ep, eq&2147483647)
	a = m.M
v:
	k = k + 48
	goto n
c:
	el = i(m.ExcTag)
	eK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = c + 164
	bd = c + 120
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	if bf == 0 {
		goto w
	}
	Fn14958(m, be, bf)
	a = m.M
	bg = *I(p.Add(a, u(bd)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 4)))
	Fn9018(m, bh, em-bh)
	a = m.M
w:
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	{
		m.ExcTag = u(el)
		m.ExcVals[0] = v(eK)
		m.ExcPending = 1
	}
	bi = en
	goto g
o:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 232, 4)))
	e = Fn9646(m, c+152, dN)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto c
	}
x:
	V = *I(p.Add(a, v(u(c))+164))
	W = *I(p.Add(a, v(u(c))+168))
	if V == W {
		a2 = V
		goto h
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = i(*S(p.Add(a, v(u(c))+163)))
	dQ = base.B2i32(H < 0)
	if H < 0 {
		goto y
	}
	aT = e
z:
	dR = *I(p.Add(a, v(u(c))+156))
	if H < 0 {
		goto A
	}
	K = H
B:
	g = V
C:
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+11)), 0, 1))))
	dT = base.B2i32(L < 0)
	if L < 0 {
		goto D
	}
	aU = L
E:
	if aU != K {
		goto F
	}
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if L < 0 {
		goto G
	}
	aV = g
H:
	X = 0
	if K == X {
		aa = X
		goto i
	}
	Y = aV
	Z = aT
	aW = K
I:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aX != aY {
		goto J
	}
	aZ = 1
	a0 = aW + -1
	if a0 != 0 {
		Y = Y + aZ
		Z = Z + aZ
		aW = a0
		goto I
	}
	aa = X
i:
	if aa == 0 {
		a2 = g
		goto h
	}
F:
	a1 = g + 12
	if a1 != W {
		g = a1
		goto C
	}
K:
	dW = *I(p.Add(a, u(k)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 232, 4)))
	N = Fn9478(m, ab)
	a = m.M
	dX = *I(p.Add(a, v(u(c))+156))
	n = i(*S(p.Add(a, v(u(c))+163)))
	dY = base.B2i32(n < 0)
	if n < 0 {
		goto L
	}
	a3 = n
M:
	if N != a3 {
		goto j
	}
	if N != -1 {
		goto N
	}
	Fn15192(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto O
	}
	goto s
q:
	bv = *I(p.Add(a, v(u(l1))+20))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 304, 4)))
	ao = i(u(f)>>1) * 56
	t = *I(p.Add(a, base.MemoryEA(m, v(u(bw+ao)), 0, 4)))
	Fn18677(m, c+152, t)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	by = *I(p.Add(a, v(u(l1))+304))
	eM = *D(p.Add(a, base.MemoryEA(m, v(u(by+ao)), 8, 8)))
	*D(p.Add(a, v(u(c))+64)) = eM
	Fn18676(m, c+136, 1429982, c+64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(c))+136))
	w = i(*S(p.Add(a, v(u(c))+147)))
	bB = base.B2i32(w < 0)
	if w < 0 {
		goto P
	}
	ap = c + 136
Q:
	bC = *I(p.Add(a, v(u(c))+140))
	if w < 0 {
		goto R
	}
	aq = w
S:
	bD = Fn7953(m, c+152, ap, aq)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto T
	}
	bJ = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < bJ {
		goto U
	}
	bK = *I(p.Add(a, v(u(c))+136))
	bL = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
U:
	ar = 4
	h = bv + f<<(uint(ar)%32)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 148, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 152, 4)))
	l = as
V:
	if l != as+bM<<(uint(ar)%32) {
		goto W
	}
	bN = *I(p.Add(a, u(t)))
	if bN != 0 {
		goto X
	}
	P = 393104
Y:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if base.I64_popcnt(bj) != 1 {
		goto k
	}
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.I64_popcnt(bk) != 1 {
		goto k
	}
	at = *I(p.Add(a, v(u(c))+164))
	au = 12
	Q = at + base.I32_wrap_i64(base.I64_ctz(bj))*au
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	R = at + base.I32_wrap_i64(base.I64_ctz(bk))*au
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	bS = *I(p.Add(a, v(u(c))+152))
	bT = i(*S(p.Add(a, v(u(c))+163)))
	*I(p.Add(a, v(u(c))+12)) = P
	if bT < 0 {
		goto Z
	}
	av = c + 152
aa:
	*I(p.Add(a, v(u(c))+8)) = av
	if bR < 0 {
		goto ab
	}
	aw = R
ac:
	*I(p.Add(a, v(u(c))+4)) = aw
	if bP < 0 {
		goto ad
	}
	ax = Q
ae:
	*I(p.Add(a, u(c))) = ax
	Fn18676(m, c+136, 1573456, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, v(u(c))+136))
	x = i(*S(p.Add(a, v(u(c))+147)))
	bW = base.B2i32(x < 0)
	if x < 0 {
		goto af
	}
	ay = c + 136
ag:
	bX = *I(p.Add(a, v(u(c))+140))
	if x < 0 {
		goto ah
	}
	az = x
ai:
	bY = Fn7953(m, l0, ay, az)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto aj
	}
	dG = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < dG {
		goto e
	}
	dH = *I(p.Add(a, v(u(c))+136))
	dI = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, dH, dI&2147483647)
	a = m.M
e:
	dJ = i(*S(p.Add(a, v(u(c))+163)))
	if -1 < dJ {
		goto ak
	}
	dK = *I(p.Add(a, v(u(c))+152))
	dL = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, dK, dL&2147483647)
	a = m.M
ak:
	f = f + 2
	goto p
a:
	dC = i(m.ExcTag)
	eH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if -1 < dD {
		goto al
	}
	dE = *I(p.Add(a, v(u(c))+152))
	dF = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, dE, dF&2147483647)
	a = m.M
al:
	{
		m.ExcTag = u(dC)
		m.ExcVals[0] = v(eH)
		m.ExcPending = 1
	}
	goto c
T:
	bF = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))))
	if -1 < bG {
		goto am
	}
	bH = *I(p.Add(a, v(u(c))+136))
	bI = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto a
P:
	ap = bA
	goto Q
R:
	aq = bC
	goto S
W:
	dg = Fn7953(m, c+152, 10640, 18)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aN = 1
	r = eF
an:
	if r != 0 {
		goto ao
	}
	di = Fn7953(m, c+152, 10563, 6)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	eG = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aO = 1
	s = eG
ap:
	if s != 0 {
		goto aq
	}
	dk = Fn7953(m, c+152, 545323, 2)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	l = l + 16
	goto V
X:
	P = 9359917
	goto Y
k:
	*I(p.Add(a, v(u(c))+48)) = f
	Fn18676(m, c+136, 1573644, c+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, v(u(c))+136))
	y = i(*S(p.Add(a, v(u(c))+147)))
	b6 = base.B2i32(y < 0)
	if y < 0 {
		goto ar
	}
	aA = c + 136
as:
	b7 = *I(p.Add(a, v(u(c))+140))
	if y < 0 {
		goto at
	}
	aB = y
au:
	b8 = Fn7953(m, l0, aA, aB)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto av
	}
	ce = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < ce {
		goto aw
	}
	cf = *I(p.Add(a, v(u(c))+136))
	cg = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
aw:
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = aC
	bl = 0
	*J(p.Add(a, v(u(c))+136)) = bl
	*I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = aC
	*J(p.Add(a, v(u(c))+120)) = bl
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.I64_popcnt(ey) != 1 {
		goto l
	}
	ez = *J(p.Add(a, u(h)))
	if base.I64_popcnt(ez) == 1 {
		goto l
	}
	ch = Fn9696(m, c+120, c+152)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
ax:
	eA = *J(p.Add(a, u(h)))
	o = eA
ay:
	if o == 0 {
		goto az
	}
	cl = *I(p.Add(a, v(u(c))+164))
	T = cl + base.I32_wrap_i64(base.I64_ctz(o))*12
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	co = *I(p.Add(a, v(u(c))+136))
	cp = i(*S(p.Add(a, v(u(c))+147)))
	if cp < 0 {
		goto aA
	}
	aD = c + 136
aB:
	*I(p.Add(a, v(u(c))+40)) = aD
	*I(p.Add(a, v(u(c))+36)) = f
	if cn < 0 {
		goto aC
	}
	aE = T
aD:
	*I(p.Add(a, v(u(c))+32)) = aE
	Fn18676(m, c+108, 1573565, c+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(c))+108))
	z = i(*S(p.Add(a, v(u(c))+119)))
	cs = base.B2i32(z < 0)
	if z < 0 {
		goto aE
	}
	aF = c + 108
aF:
	ct = *I(p.Add(a, v(u(c))+112))
	if z < 0 {
		goto aG
	}
	aG = z
aH:
	cu = Fn7953(m, l0, aF, aG)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto aI
	}
	c2 = i(*S(p.Add(a, v(u(c))+119)))
	if -1 < c2 {
		goto aJ
	}
	c3 = *I(p.Add(a, v(u(c))+108))
	c4 = *I(p.Add(a, v(u(c))+116))
	Fn9018(m, c3, c4&2147483647)
	a = m.M
aJ:
	c5 = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < c5 {
		goto aK
	}
	*I(p.Add(a, v(u(c))+140)) = 0
	c6 = *I(p.Add(a, v(u(c))+136))
	aM = c6
aL:
	c8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))) = b(c8)
	o = (o + -1) & o
	goto ay
Z:
	av = bS
	goto aa
ab:
	aw = bQ
	goto ac
ad:
	ax = bO
	goto ae
aj:
	b0 = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))))
	if -1 < b1 {
		goto aM
	}
	b2 = *I(p.Add(a, v(u(c))+136))
	b3 = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
aM:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto a
af:
	ay = bV
	goto ag
ah:
	az = bX
	goto ai
av:
	ca = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))))
	if -1 < cb {
		goto aN
	}
	cc = *I(p.Add(a, v(u(c))+136))
	cd = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
aN:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	goto a
ar:
	aA = b5
	goto as
at:
	aB = b7
	goto au
b:
	c9 = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	da = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	if -1 < da {
		goto aO
	}
	db = *I(p.Add(a, v(u(c))+120))
	dc = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, db, dc&2147483647)
	a = m.M
aO:
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))))
	if -1 < dd {
		goto aP
	}
	de = *I(p.Add(a, v(u(c))+136))
	df = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, de, df&2147483647)
	a = m.M
aP:
	{
		m.ExcTag = u(c9)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto a
l:
	cj = Fn9696(m, c+136, c+152)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto ax
az:
	eC = *J(p.Add(a, v(u(h))+8))
	q = eC
aQ:
	if q != 0 {
		goto aR
	}
	cA = i(*S(p.Add(a, v(u(c))+131)))
	if -1 < cA {
		goto aS
	}
	cB = *I(p.Add(a, v(u(c))+120))
	cC = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
aS:
	cD = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < cD {
		goto e
	}
	cE = *I(p.Add(a, v(u(c))+136))
	cF = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, cE, cF&2147483647)
	a = m.M
	goto e
aA:
	aD = co
	goto aB
aC:
	aE = cm
	goto aD
aI:
	cw = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cx = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 119, 1))))
	if -1 < cx {
		goto aT
	}
	cy = *I(p.Add(a, v(u(c))+108))
	cz = *I(p.Add(a, v(u(c))+116))
	Fn9018(m, cy, cz&2147483647)
	a = m.M
aT:
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto b
aE:
	aF = cr
	goto aF
aG:
	aG = ct
	goto aH
aR:
	cG = *I(p.Add(a, v(u(c))+164))
	U = cG + base.I32_wrap_i64(base.I64_ctz(q))*12
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 11, 1))))
	cJ = *I(p.Add(a, v(u(c))+120))
	cK = i(*S(p.Add(a, v(u(c))+131)))
	*I(p.Add(a, v(u(c))+28)) = P
	if cK < 0 {
		goto aU
	}
	aH = c + 120
aV:
	*I(p.Add(a, v(u(c))+24)) = aH
	*I(p.Add(a, v(u(c))+16)) = f
	if cI < 0 {
		goto aW
	}
	aI = U
aX:
	*I(p.Add(a, v(u(c))+20)) = aI
	Fn18676(m, c+108, 1573427, c+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	cM = *I(p.Add(a, v(u(c))+108))
	A = i(*S(p.Add(a, v(u(c))+119)))
	cN = base.B2i32(A < 0)
	if A < 0 {
		goto aY
	}
	aJ = c + 108
aZ:
	cO = *I(p.Add(a, v(u(c))+112))
	if A < 0 {
		goto a0
	}
	aK = A
a1:
	cP = Fn7953(m, l0, aJ, aK)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a2
	}
	cV = i(*S(p.Add(a, v(u(c))+119)))
	if -1 < cV {
		goto a3
	}
	cW = *I(p.Add(a, v(u(c))+108))
	cX = *I(p.Add(a, v(u(c))+116))
	Fn9018(m, cW, cX&2147483647)
	a = m.M
a3:
	cY = i(*S(p.Add(a, v(u(c))+131)))
	if -1 < cY {
		goto a4
	}
	*I(p.Add(a, v(u(c))+124)) = 0
	cZ = *I(p.Add(a, v(u(c))+120))
	aL = cZ
a5:
	c1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(c1)
	q = (q + -1) & q
	goto aQ
aU:
	aH = cJ
	goto aV
aW:
	aI = cH
	goto aX
a2:
	cR = i(m.ExcTag)
	eD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 119, 1))))
	if -1 < cS {
		goto a6
	}
	cT = *I(p.Add(a, v(u(c))+108))
	cU = *I(p.Add(a, v(u(c))+116))
	Fn9018(m, cT, cU&2147483647)
	a = m.M
a6:
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(eD)
		m.ExcPending = 1
	}
	goto b
aY:
	aJ = cM
	goto aZ
a0:
	aK = cO
	goto a1
a4:
	c0 = 0
	*B(p.Add(a, v(u(c))+131)) = b(c0)
	aL = c + 120
	goto a5
aK:
	c7 = 0
	*B(p.Add(a, v(u(c))+147)) = b(c7)
	aM = c + 136
	goto aL
ao:
	if aN&1 != 0 {
		goto a7
	}
	du = Fn7953(m, c+152, 1409934, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
a7:
	dw = *I(p.Add(a, v(u(c))+164))
	F = dw + base.I32_wrap_i64(base.I64_ctz(r))*12
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	dy = base.B2i32(G < 0)
	if G < 0 {
		goto a8
	}
	aR = F
a9:
	dz = *I(p.Add(a, v(u(F))+4))
	if G < 0 {
		goto ba
	}
	aS = G
bb:
	dA = Fn7953(m, c+152, aR, aS)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aN = 0
	r = (r + -1) & r
	goto an
aq:
	if aO&1 != 0 {
		goto bc
	}
	dm = Fn7953(m, c+152, 1409934, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
bc:
	do = *I(p.Add(a, v(u(c))+164))
	C = do + base.I32_wrap_i64(base.I64_ctz(s))*12
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	dq = base.B2i32(E < 0)
	if E < 0 {
		goto bd
	}
	aP = C
be:
	dr = *I(p.Add(a, v(u(C))+4))
	if E < 0 {
		goto bf
	}
	aQ = E
bg:
	ds = Fn7953(m, c+152, aP, aQ)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aO = 0
	s = (s + -1) & s
	goto ap
bd:
	aP = dp
	goto be
bf:
	aQ = dr
	goto bg
a8:
	aR = dx
	goto a9
ba:
	aS = dz
	goto bb
d:
	eh = i(m.ExcTag)
	eJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ei = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if -1 < ei {
		goto bh
	}
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ek = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, ej, ek&2147483647)
	a = m.M
bh:
	{
		m.ExcTag = u(eh)
		m.ExcVals[0] = v(eJ)
		m.ExcPending = 1
	}
	goto c
h:
	if a2 == W {
		goto K
	}
	Fn7959(m, e, 95)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto d
	}
	goto x
y:
	aT = dP
	goto z
A:
	K = dR
	goto B
D:
	aU = dS
	goto E
G:
	aV = dU
	goto H
J:
	aa = aX - aY
	goto i
f:
	Fn25868(m, c+164, e)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto d
	}
	goto u
j:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, v(u(c))+84)) = ab
	if n < 0 {
		goto bi
	}
	ba = e
bj:
	*I(p.Add(a, v(u(c))+80)) = ba
	Fn18676(m, c+136, 1956342, c+80)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto d
	}
	d4 = *I(p.Add(a, v(u(c))+136))
	O = i(*S(p.Add(a, v(u(c))+147)))
	d5 = base.B2i32(O < 0)
	if O < 0 {
		goto bk
	}
	bb = c + 136
bl:
	d6 = *I(p.Add(a, v(u(c))+140))
	if O < 0 {
		goto bm
	}
	bc = O
bn:
	d7 = Fn7953(m, l0, bb, bc)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto bo
	}
	ed = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < ed {
		goto f
	}
	ee = *I(p.Add(a, v(u(c))+136))
	ef = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, ee, ef&2147483647)
	a = m.M
	goto f
L:
	a3 = dX
	goto M
N:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n < 0 {
		goto bp
	}
	a4 = e
bq:
	ac = 0
	if N == ac {
		af = ac
		goto m
	}
	ad = a4
	ae = ab
	a5 = N
br:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if a6 != a7 {
		goto bs
	}
	a8 = 1
	a9 = a5 + -1
	if a9 != 0 {
		ad = ad + a8
		ae = ae + a8
		a5 = a9
		goto br
	}
	af = ac
m:
	if af == 0 {
		goto f
	}
	goto j
O:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	a4 = d1
	goto bq
bs:
	af = a6 - a7
	goto m
bi:
	ba = d2
	goto bj
bo:
	d9 = i(m.ExcTag)
	eI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ea = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))))
	if -1 < ea {
		goto bt
	}
	eb = *I(p.Add(a, v(u(c))+136))
	ec = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, eb, ec&2147483647)
	a = m.M
bt:
	{
		m.ExcTag = u(d9)
		m.ExcVals[0] = v(eI)
		m.ExcPending = 1
	}
	goto d
bk:
	bb = d4
	goto bl
bm:
	bc = d6
	goto bn
}
func Fn26264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, c, T, aI, h, s, aJ, aK, V, W, aL, aM, z, aN, A, aO i
	var aP, X, aQ, aR, H, aS, Y, aT, aU, Z, aV, aW, aX, aY, C, aZ i
	var a0, a1, a2, a3, f, a4, e, g, aa, a5, a6, ab, a7, a8, a9, ba i
	var bb, bc, bd, ac, be, bf, ad, bg, bh, bi, bj, bk, ae, bl, t, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, D, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, K, bH, bI, bJ, bK, bL, bM, bN, af, bO, bP i
	var bQ, bR, bS, E, ag, bT, bU, bV, bW, bX, bY, bZ, b0, ah, L, b1 i
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, N, cb, cc, ai, cd, ce, aj i
	var cf, ak, cg, F, ch, al, ci, cj, n, ck, cl, cm, o, cn, co, cp i
	var cq, cr, w, cs, ct, x, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD i
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT i
	var cU, O, am, cV, cW, an, cX, cY, ao, cZ, q, c0, c1, c2, c3, c4 i
	var c5, c6, ap, c7, c8, aq, c9, da, ar, db, y, dc, dd, de, df, dg i
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, as, dr, ds, dt, at, du i
	var P, au, dv, dw, dx, dy, av, dz, dA, aw, dB, dC, dD, dE, dF, dG i
	var ax, dH, dI, dJ, dK, dL, dM, dN, dO, dP, Q, ay, dQ, az, dR, aA i
	var dS, dT, aB, dU, dV, dW, dX, dY, dZ, d0, d1, d2, aC, d3, d4, d5 i
	var d6, d7, d8, d9, ea, eb, ec, ed, aD, ee, ef, aE, eg, eh, ei, aF i
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey i
	var ez, eA, eB, l, eC, R, eD, r, eE, eF, G, eG, eH, eI, eJ, d i
	var eK i
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, aG j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dC, dE, dI, ec, eh, eo, er, et, ew, ey, eA, eE, eG, eI
	aH = m.G0
	c = aH - 608
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 68, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 132, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 524, 4)))
	base.MemoryCopy(m, c+264, s, i(132))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4))) = aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 140, 4)))
	V = *I(p.Add(a, v(u(s))+132))
	*I(p.Add(a, v(u(c))+396)) = V
	if V != 0 {
		goto r
	}
	W = c + 400
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 404, 4))) = W
	base.MemoryCopy(m, c+408, s+144, i(57))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aM = *I(p.Add(a, v(u(l1))+12))
	z = Fn23848(m, c+72, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	A = 1
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6323, 1))))
	if aO != 0 {
		d = A
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	X = 0
	aQ = Fn15060(m, l1, 8242, aP, h+452, h+456, X, X)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		d = A
		goto c
	}
	H = *I(p.Add(a, u(h)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	Y = 0
	aT = Fn15060(m, l1, 8242, aS, H+452, H+456, Y, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		d = A
		goto c
	}
	Z = 0
	aV = Fn15134(m, l1, 8242, h, Z, -1, Z)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		d = A
		goto c
	}
	aX = 0
	aY = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818736, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6335, 1))) = b(aY)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4))) = h
	*I(p.Add(a, v(u(c))+596)) = 10282188
	C = *I(p.Add(a, u(h)))
	aZ = Fn16048(m, 17823484, C, aX)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+68)) = 416629
	*I(p.Add(a, v(u(c))+64)) = 847808
	Fn52178(m, 1221, 0, c+64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4))) = z + 124
	Fn20794(m, c+528)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto d
	}
	m.G0 = c + 608
	return d
r:
	W = aK
	goto s
d:
	return 0
i:
	eG = Fn26267(m, c+576)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto d
	}
	eI = Fn26267(m, c+584)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto d
	}
	d = G
	goto c
e:
	eE = Fn46843(m, c+528)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto d
	}
	G = r
	goto i
j:
	r = 1
	goto e
m:
	*J(p.Add(a, v(u(l1))+v(k[20]))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	if 2 <= u(eC+-3) {
		goto u
	}
	r = 0
	goto e
f:
	eA = Fn26266(m, c+508)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto d
	}
	goto j
v:
	if d9 != 0 {
		goto f
	}
	ey = Fn26266(m, c+508)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto d
	}
	goto m
w:
	if el != 0 {
		r = aF
		goto e
	}
	goto m
a:
	ev = i(m.ExcTag)
	eV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ew = Fn23857(m, z)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto d
	}
	{
		m.ExcTag = u(ev)
		m.ExcVals[0] = v(eV)
		m.ExcPending = 1
	}
	goto d
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 628, 4))) = 8
	a2 = Fn23960(m, l1, c+604, c+592, 0, c+596)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = 1
	if a2 != 0 {
		d = f
		goto c
	}
	a4 = *I(p.Add(a, v(u(c))+604))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 100, 4)))
	if e == 0 {
		goto x
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 100, 4)))
	if g != 0 {
		goto y
	}
x:
	aa = 0
	Fn52178(m, 1177, aa, aa)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = f
	goto c
y:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1800, 4)))
	if a6 != 0 {
		goto z
	}
	ab = 0
	Fn52178(m, 1505, ab, ab)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = f
	goto c
z:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1800, 4)))
	if a8 == 0 {
		goto A
	}
	a9 = *I(p.Add(a, u(g)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 204, 4)))
	*I(p.Add(a, v(u(c))+48)) = ba
	Fn52178(m, 1732, 0, c+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = f
	goto c
A:
	bc = *I(p.Add(a, v(u(e))+4))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 32, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 108, 4)))
	if ac == 0 {
		goto B
	}
	be = m.T0[ac].(func(*base.Module) i)(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be&16 != 0 {
		goto C
	}
B:
	ad = 0
	Fn52178(m, 1505, ad, ad)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = f
	goto c
C:
	bh = *I(p.Add(a, v(u(g))+4))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 32, 4)))
	bj = *I(p.Add(a, v(u(e))+1800))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 240, 4)))
	if bi == bk {
		goto D
	}
	ae = 0
	Fn52178(m, 1497, ae, ae)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = f
	goto c
D:
	t = *I(p.Add(a, u(g)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 332, 4)))
	if bm == 0 {
		goto E
	}
	bn = *I(p.Add(a, v(u(t))+204))
	*I(p.Add(a, v(u(c))+32)) = bn
	Fn52178(m, 1733, 0, c+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = f
	goto c
E:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 552, 4)))
	if bp != 0 {
		goto F
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 560, 4)))
	if bq == 0 {
		goto G
	}
F:
	br = *I(p.Add(a, v(u(t))+204))
	*I(p.Add(a, v(u(c))+16)) = br
	Fn52178(m, 1740, 0, c+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = f
	goto c
G:
	bt = *I(p.Add(a, v(u(c))+604))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 100, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 1800, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 148, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	bx = Fn9694(m, D)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	bA = Fn22116(m, bv, bx, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		d = f
		goto c
	}
	bC = *I(p.Add(a, v(u(c))+604))
	bD = *I(p.Add(a, v(u(c))+592))
	bE = Fn23975(m, l1, bC, bD, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		d = f
		goto c
	}
	bG = 0
	eL = *J(p.Add(a, k[21]))
	*J(p.Add(a, v(u(l1))+v(k[22]))) = eL
	K = *I(p.Add(a, v(u(l1))+v(k[23])))
	if K == bG {
		goto H
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 108, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, K)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(bJ))
H:
	*I(p.Add(a, v(u(l1))+v(k[24]))) = 0
	bL = *I(p.Add(a, v(u(e))+1800))
	bM = Fn9694(m, D)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	af = Fn22127(m, bL, bM, c+600)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if af != 0 {
		goto I
	}
	bP = Fn9694(m, D)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, v(u(e))+232))
	*I(p.Add(a, v(u(c))+4)) = bR
	*I(p.Add(a, u(c))) = bP
	Fn52178(m, 1735, 0, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = f
	goto c
I:
	E = *I(p.Add(a, v(u(c))+600))
	if E != -1 {
		goto J
	}
	ag = 0
	Fn52178(m, 1734, ag, ag)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d = f
	goto c
J:
	bU = Fn26265(m, l1, g, e, af, E)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		d = f
		goto c
	}
	bW = Fn27112(m, g, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		d = f
		goto c
	}
	bY = Fn27112(m, e, g)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		d = f
		goto c
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 172, 4)))
	if b0 == 2 {
		goto K
	}
	*I(p.Add(a, v(u(l1))+v(k[25]))) = 264562
	ah = 0
	*I(p.Add(a, v(u(l1))+v(k[22]))) = ah
	L = *I(p.Add(a, v(u(l1))+v(k[23])))
	if L == ah {
		goto L
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 108, 4)))
	b3 = m.T0[b2].(func(*base.Module, i) i)(m, L)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(b3))
L:
	*I(p.Add(a, v(u(l1))+v(k[24]))) = 0
	b5 = Fn26232(m, g, e, E)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		d = f
		goto c
	}
K:
	*I(p.Add(a, v(u(c))+588)) = l1
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1808, 4)))
	*I(p.Add(a, v(u(c))+584)) = b7
	*I(p.Add(a, v(u(c))+580)) = l1
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1808, 4)))
	*I(p.Add(a, v(u(c))+576)) = b8
	b9 = Fn23899(m, l1, g, 41)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto g
	}
	N = 1
	if b9 != 0 {
		G = N
		goto i
	}
	cb = Fn23899(m, l1, e, 41)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto g
	}
	if cb != 0 {
		G = N
		goto i
	}
	ai = *I(p.Add(a, v(u(e))+4))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 624, 4)))
	aj = m.T0[ce].(func(*base.Module, i) i)(m, ai)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto g
	}
	if aj != 0 {
		goto M
	}
	ak = 0
	Fn52178(m, 1505, ak, ak)
	a = m.M
	cg = m.ExcPending
	if cg == 0 {
		G = N
		goto i
	}
g:
	eq = i(m.ExcTag)
	eU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	er = Fn26267(m, c+576)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = Fn26267(m, c+584)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	{
		m.ExcTag = u(eq)
		m.ExcVals[0] = v(eU)
		m.ExcPending = 1
	}
	goto a
M:
	F = *I(p.Add(a, v(u(l1))+1028))
	*I(p.Add(a, v(u(c))+528)) = F
	base.MemoryFill(m, c+532, i(0), i(40))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 184, 4)))
	*I(p.Add(a, v(u(c))+572)) = ch
	*I(p.Add(a, v(u(F))+184)) = c + 528
	al = 0
	*I(p.Add(a, v(u(c))+524)) = al
	*I(p.Add(a, v(u(c))+520)) = al
	ci = *I(p.Add(a, v(u(c))+604))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 12, 4)))
	n = Fn11138(m, c+508, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	cl = *I(p.Add(a, v(u(c))+604))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 16, 4)))
	o = Fn11138(m, c+496, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto n
	}
	co = Fn46958(m, F, n, o, c+524)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto l
	}
	if co != 0 {
		goto N
	}
	cq = *I(p.Add(a, v(u(l1))+1028))
	cr = *I(p.Add(a, v(u(C))+12))
	w = Fn11138(m, c+484, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto l
	}
	ct = *I(p.Add(a, v(u(C))+16))
	x = Fn11138(m, c+472, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto o
	}
	cv = Fn46958(m, cq, w, x, c+520)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto O
	}
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < cN {
		goto P
	}
	cO = *I(p.Add(a, u(x)))
	Fn9058(m, cO)
	a = m.M
P:
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < cP {
		goto Q
	}
	cQ = *I(p.Add(a, u(w)))
	Fn9058(m, cQ)
	a = m.M
Q:
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cR {
		goto R
	}
	cS = *I(p.Add(a, u(o)))
	Fn9058(m, cS)
	a = m.M
R:
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cT {
		goto S
	}
	cU = *I(p.Add(a, u(n)))
	Fn9058(m, cU)
	a = m.M
S:
	O = 1
	if cv != 0 {
		r = O
		goto e
	}
	am = *I(p.Add(a, v(u(c))+524))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV+-148)), 0, 4)))
	an = am + cW
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 64, 4)))
	ao = m.T0[cY].(func(*base.Module, i) i)(m, an)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto b
	}
	q = Fn11138(m, c+508, 394761)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 40, 4)))
	c3 = m.T0[c2].(func(*base.Module, i, i) i)(m, ao, q)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto k
	}
	if c3 == 0 {
		goto T
	}
	c5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < c5 {
		goto p
	}
	c6 = *I(p.Add(a, u(q)))
	Fn9058(m, c6)
	a = m.M
p:
	as = 0
	Fn52178(m, 3890, as, as)
	a = m.M
	dr = m.ExcPending
	if dr == 0 {
		r = O
		goto e
	}
b:
	en = i(m.ExcTag)
	eT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eo = Fn46843(m, c+528)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto g
	}
	{
		m.ExcTag = u(en)
		m.ExcVals[0] = v(eT)
		m.ExcPending = 1
	}
	goto g
N:
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cJ {
		goto U
	}
	cK = *I(p.Add(a, u(o)))
	Fn9058(m, cK)
	a = m.M
U:
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cL {
		goto j
	}
	cM = *I(p.Add(a, u(n)))
	Fn9058(m, cM)
	a = m.M
	goto j
n:
	cG = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cH {
		goto V
	}
	cI = *I(p.Add(a, u(n)))
	Fn9058(m, cI)
	a = m.M
V:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto b
l:
	cD = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cE {
		goto W
	}
	cF = *I(p.Add(a, u(o)))
	Fn9058(m, cF)
	a = m.M
W:
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto n
o:
	cA = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < cB {
		goto X
	}
	cC = *I(p.Add(a, u(w)))
	Fn9058(m, cC)
	a = m.M
X:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	goto l
O:
	cx = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < cy {
		goto Y
	}
	cz = *I(p.Add(a, u(x)))
	Fn9058(m, cz)
	a = m.M
Y:
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto o
Z:
	ds = *I(p.Add(a, v(u(c))+524))
	dt = *I(p.Add(a, v(u(c))+520))
	at = Fn22179(m, aj, E, ds, dt)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	if at == 0 {
		goto aa
	}
	P = *I(p.Add(a, v(u(e))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	dv = *I(p.Add(a, u(P)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 48, 4)))
	m.T0[dw].(func(*base.Module, i, i, i))(m, P, at, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	dy = *I(p.Add(a, u(g)))
	av = 0
	Fn23917(m, l1, dy, av, av)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	dA = *I(p.Add(a, u(e)))
	aw = 0
	Fn23917(m, l1, dA, aw, aw)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	dC = Fn28317(m, l1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	dE = Fn28314(m, l1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 193, 1))))
	if dG&16 == 0 {
		goto q
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 308, 4)))
	if ax == 0 {
		goto q
	}
	m.T0[ax].(func(*base.Module, i))(m, l1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
q:
	dI = Fn23836(m, l1+6388, l1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	r = O
	goto e
ab:
	dn = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < dn {
		goto ac
	}
	do = *I(p.Add(a, u(y)))
	Fn9058(m, do)
	a = m.M
ac:
	dp = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < dp {
		goto ad
	}
	dq = *I(p.Add(a, u(q)))
	Fn9058(m, dq)
	a = m.M
ad:
	if df == 0 {
		goto Z
	}
	goto p
k:
	dk = i(m.ExcTag)
	eR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dl = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < dl {
		goto ae
	}
	dm = *I(p.Add(a, u(q)))
	Fn9058(m, dm)
	a = m.M
ae:
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(eR)
		m.ExcPending = 1
	}
	goto b
T:
	ap = *I(p.Add(a, v(u(c))+520))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7+-148)), 0, 4)))
	aq = ap + c8
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 64, 4)))
	ar = m.T0[da].(func(*base.Module, i) i)(m, aq)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto k
	}
	y = Fn11138(m, c+496, 394761)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto k
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 40, 4)))
	df = m.T0[de].(func(*base.Module, i, i) i)(m, ar, y)
	a = m.M
	dg = m.ExcPending
	if dg == 0 {
		goto ab
	}
	dh = i(m.ExcTag)
	eQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	di = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < di {
		goto af
	}
	dj = *I(p.Add(a, u(y)))
	Fn9058(m, dj)
	a = m.M
af:
	{
		m.ExcTag = u(dh)
		m.ExcVals[0] = v(eQ)
		m.ExcPending = 1
	}
	goto k
aa:
	dK = *I(p.Add(a, v(u(c))+520))
	dL = Fn46704(m, l1, dK)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	if dL != 0 {
		Q = 1
		goto ag
	}
	dN = *I(p.Add(a, v(u(c))+524))
	dO = Fn46704(m, l1, dN)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	Q = dO
ag:
	ay = *I(p.Add(a, u(g)))
	dQ = *I(p.Add(a, v(u(e))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 32, 4)))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 193, 1))))
	if dR&16 == 0 {
		goto ah
	}
	aA = 0
	Fn23917(m, l1, ay, aA, aA)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	dT = *I(p.Add(a, u(e)))
	aB = 0
	Fn23917(m, l1, dT, aB, aB)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+512)) = az
	*I(p.Add(a, v(u(c))+508)) = l1
	if Q != 0 {
		goto f
	}
	dV = *I(p.Add(a, v(u(l1))+1028))
	dW = *I(p.Add(a, v(u(c))+524))
	dX = Fn46964(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto h
	}
	if dX != 0 {
		goto f
	}
	dZ = *I(p.Add(a, v(u(l1))+1028))
	d0 = *I(p.Add(a, v(u(c))+520))
	d1 = Fn46964(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto h
	}
	if d1 != 0 {
		goto f
	}
	aC = 1
	d3 = *I(p.Add(a, v(u(l1))+1032))
	d4 = *I(p.Add(a, v(u(l1))+1036))
	d5 = Fn26993(m, l1, aC, d3, d4, aC)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto h
	}
	if d5 != 0 {
		goto f
	}
	d7 = Fn28316(m, l1, 0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto h
	}
	if d7 != 0 {
		goto f
	}
	d9 = Fn28313(m, l1, 0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto h
	}
	goto v
ah:
	aD = 0
	Fn23917(m, l1, ay, aD, aD)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto b
	}
	ef = *I(p.Add(a, u(e)))
	aE = 0
	Fn23917(m, l1, ef, aE, aE)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto b
	}
	eh = Fn23836(m, l1+6388, l1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	if Q != 0 {
		goto j
	}
	aF = 1
	ej = *I(p.Add(a, v(u(l1))+1032))
	ek = *I(p.Add(a, v(u(l1))+1036))
	el = Fn26993(m, l1, aF, ej, ek, 0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	goto w
h:
	eb = i(m.ExcTag)
	eS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ec = Fn26266(m, c+508)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	{
		m.ExcTag = u(eb)
		m.ExcVals[0] = v(eS)
		m.ExcPending = 1
	}
	goto b
u:
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 608, 8))) = aG
	R = 0
	*I(p.Add(a, v(u(l))+588)) = R
	*B(p.Add(a, v(u(l))+76)) = b(R)
	*I(p.Add(a, v(u(l))+72)) = 1
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 628, 4)))
	*I(p.Add(a, v(u(l))+624)) = eD
	*J(p.Add(a, base.MemoryEA(m, v(u(l+616)), 0, 8))) = aG
	r = R
	goto e
}
func Fn26483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c2, c, c3, aF, c4, c5, c6, c7, A, ah, bq, c8, br, c9, bs, da i
	var aG, db, bt, dc, ai, aH, dd, bu, de, d, df, aj, bv, r, bw, bx i
	var aI, L, l, by, dg, ak, dh, bz, bA, N, O, di, aJ, bB, dj, dk i
	var bC, e, dl, dm, dn, do, bD, aK, bE, bF, bG, al, am, f, an, dp i
	var C, bH, bI, dq, D, bJ, ao, dr, aL, P, ds, aM, dt, ap, du, bK i
	var Q, dv, aq, dw, aN, dx, dy, dz, bL, aO, bM, bN, bO, aP, bP, aQ i
	var bQ, bR, bS, bT, dA, dB, dC, bU, dD, dE, s, dF, dG, dH, aR, dI i
	var dJ, aS, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, bV i
	var aT, dX, dY, bW, dZ, d0, d1, d2, d3, d4, d5, R, bX, bY, d6, d7 i
	var bZ, d8, d9, ea, b0, T, eb, n, U, aU, V, aV, b1, b2, ec, aW i
	var b3, ed, ee, ef, W, aX, b4, aY, b5, eg, b6, b7, eh, ei, ej, ek i
	var aZ, b8, E, b9, a0, el, em, en, eo, ep, eq, er, es, et, eu, ev i
	var ew, ex, ey, ez, eA, a1, ca, eB, eC, eD, eE, a2, cb, eF, eG, cc i
	var eH, eI, eJ, a3, cd, X, Y, Z, eK, eL, eM, eN, aa, ar, ab, as i
	var eO, F, eP, eQ, eR, eS, ce, a4, cf, a5, a6, eT, g, eU, h, eV i
	var cg, ac, ad, eW, eX, eY, eZ, e0, ch, e1, ci, e2, e3, e4, e5, at i
	var G, e6, au, cj, a7, ck, cl, cm, cn, a8, co, cp, cq, a9, t, e7 i
	var w, cr, cs, ct, ba, e8, e9, cu, cv, fa, bb, bc, av, fb, bd, aw i
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, cw, be, cx, cy i
	var cz, fo, cA, bf, cB, cC, cD, cE, fp, fq, cF, ax, ae, fr, bg, o i
	var fs, ay, cG, ft, fu, K, fv, az, cH, bh, cI, cJ, cK, bi, x, fw i
	var y, cL, cM, cN, bj, fx, fy, cO, cP, fz, bk, bl, aA, fA, bm, aB i
	var fB, fC, fD, fE, fF, fG, fH, fI, cQ, bn, cR, cS, cT, fJ, cU, af i
	var fK, fL, cV, aC, fM, fN, fO, fP, fQ, fR, fS, fT, q, fU, bo, fV i
	var aD, cW, ag, fW, fX, cX, aE, fY, fZ, z, f0, f1, bp, f2, f3 i
	var f4, cY, f5, f6, f7, f8, cZ, c0, f9, ga, gb, gc, gd, ge, gf, c1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = el, en, ew, ey, eB, eD, eK, eM, fd, fp, fC, fS, f2
	c2 = m.G0
	c = c2 - 256
	m.G0 = c
	Fn25361(m, l0, l1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto j
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = aF
	base.MemoryFill(m, c+208, i(0), i(40))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4))) = c4
	*I(p.Add(a, v(u(aF))+184)) = c + 204
	c5 = 0
	c6 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818892, 1))))
	c7 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818893, 1))))
	if (c6|c7)&1 == c5 {
		goto k
	}
	f4 = *J(p.Add(a, k[26]))
	if f4&4 == 0 {
		goto k
	}
	*J(p.Add(a, v(u(c))+152)) = 0
	A = l1
	ah = 0
U:
	if A == 0 {
		goto V
	}
	bq = Fn16048(m, 17823484, A, 1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto d
	}
	if bq == 0 {
		goto r
	}
	br = bq<<2 + (c + 152) + -4
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	if c9 == 0 {
		goto W
	}
	if ah != 0 {
		bt = 0
		goto s
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	*I(p.Add(a, v(u(c))+68)) = bs
	*I(p.Add(a, v(u(c))+64)) = bs
	Fn52178(m, 1581, 0, c+64)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto d
	}
l:
	bp = 1
t:
	f2 = Fn46843(m, c+204)
	a = m.M
	f3 = m.ExcPending
	if f3 == 0 {
		m.G0 = c + 256
		return bp
	}
j:
	return 0
e:
	f0 = *I(p.Add(a, v(u(c))+188))
	if -1 < f0 {
		bp = z
		goto t
	}
	f1 = *I(p.Add(a, v(u(c))+192))
	Fn9058(m, f1)
	a = m.M
	bp = z
	goto t
g:
	cW = c + 120
	ag = *I(p.Add(a, v(u(c))+124))
	if ag == 0 {
		goto X
	}
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	Fn25118(m, cW, fW)
	a = m.M
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	Fn25118(m, cW, fX)
	a = m.M
	Fn25124(m, ag+16)
	a = m.M
	Fn9018(m, ag, 48)
	a = m.M
X:
	cX = c + 132
	aE = *I(p.Add(a, v(u(c))+136))
	if aE == 0 {
		goto Y
	}
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	Fn25119(m, cX, fY)
	a = m.M
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	Fn25119(m, cX, fZ)
	a = m.M
	Fn9018(m, aE, 20)
	a = m.M
Y:
	z = aD
	goto e
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	if 2 <= u(fU+-3) {
		goto Z
	}
	aD = 0
	goto g
m:
	aD = 1
	goto g
d:
	fR = i(m.ExcTag)
	gf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fS = Fn46843(m, c+204)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto j
	}
	{
		m.ExcTag = u(fR)
		m.ExcVals[0] = v(gf)
		m.ExcPending = 1
	}
	goto j
b:
	fO = i(m.ExcTag)
	ge = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	if -1 < fP {
		goto aa
	}
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	Fn9058(m, fQ)
	a = m.M
aa:
	{
		m.ExcTag = u(fO)
		m.ExcVals[0] = v(ge)
		m.ExcPending = 1
	}
	goto d
v:
	R = l1
ab:
	if R == 0 {
		goto ac
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	bY = *I(p.Add(a, v(u(R))+12))
	d6 = *I(p.Add(a, v(u(l0))+64))
	if d6 == 0 {
		goto ad
	}
	Fn23919(m, l0, bY, bX, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
ae:
	d9 = *I(p.Add(a, u(R)))
	R = d9
	goto ab
af:
	*I(p.Add(a, v(u(c))+20)) = aH
	*I(p.Add(a, v(u(c))+16)) = aH
	Fn52178(m, 1581, 0, c+16)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto d
	}
	goto l
k:
	bu = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = bu
	cY = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cY
	*J(p.Add(a, v(u(c))+184)) = cY
	de = *I(p.Add(a, v(u(l0))+64))
	if de == bu {
		goto w
	}
	d = Fn26484(m, c+152)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = l1
	if l1 == 0 {
		goto x
	}
	aj = l1
ag:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, v(u(c))+132)) = bv
	r = 0
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 4)))
	bx = bw + 654
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(bw)), 648, 2))))
	L = Fn52212(m, bx, aI, r)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if l == r {
		e = r
		goto f
	}
	by = base.I32_popcnt(l)
	if 1 < u(by) {
		goto ah
	}
	ak = (l + -1) & L
y:
	dh = *I(p.Add(a, u(d)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(dh+ak<<2)), 0, 4)))
	if bz == 0 {
		e = r
		goto f
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	if bA == 0 {
		e = r
		goto f
	}
	N = bA
ai:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if O == L {
		goto aj
	}
	if 1 < u(by) {
		goto ak
	}
	aJ = O & (l + -1)
z:
	if aJ != ak {
		e = r
		goto f
	}
A:
	bC = *I(p.Add(a, u(N)))
	if bC != 0 {
		N = bC
		goto ai
	}
	e = r
f:
	if e != 0 {
		goto al
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	dn = Fn26486(m, l0, dl, dm)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto B
	}
	if dn == 0 {
		goto C
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if bD == 0 {
		goto am
	}
	aK = bD
an:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	Fn9058(m, aK)
	a = m.M
	if bE != 0 {
		aK = bE
		goto an
	}
am:
	bF = *I(p.Add(a, u(d)))
	bG = 0
	*I(p.Add(a, u(d))) = bG
	if bF == bG {
		goto ao
	}
	Fn9058(m, bF)
	a = m.M
ao:
	z = 1
	goto e
V:
	ai = *I(p.Add(a, v(u(c))+152))
	aH = *I(p.Add(a, v(u(c))+156))
	if ai|aH == 0 {
		goto k
	}
	if ai == 0 {
		goto af
	}
	*I(p.Add(a, v(u(c))+4)) = ai
	*I(p.Add(a, u(c))) = ai
	Fn52178(m, 1581, 0, c)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto d
	}
	goto l
r:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	A = dc
	ah = ah ^ 1
	goto U
s:
	*I(p.Add(a, u(br))) = bt
	goto r
W:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	if ah == 0 {
		bt = aG
		goto s
	}
	*I(p.Add(a, v(u(c))+52)) = aG
	*I(p.Add(a, v(u(c))+48)) = aG
	Fn52178(m, 1581, 0, c+48)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto d
	}
	goto l
w:
	bT = 0
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4)))
	dB = Fn23949(m, l0, l1, bT, dA, bT, c+184)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	bU = 1
	if dB != 0 {
		z = bU
		goto e
	}
	dD = Fn26994(m, l0, l1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	if dD != 0 {
		z = bU
		goto e
	}
	*I(p.Add(a, v(u(c))+148)) = 0
	s = l1
ap:
	if s == 0 {
		goto v
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if dF == 0 {
		goto v
	}
	dG = *I(p.Add(a, v(u(l0))+1028))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	aR = Fn11138(m, c+152, dH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	aS = Fn11138(m, c+92, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto D
	}
	dL = Fn46957(m, dG, aR, aS, c+148)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto aq
	}
	dT = i(*S(p.Add(a, v(u(c))+103)))
	if -1 < dT {
		goto ar
	}
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	Fn9058(m, dU)
	a = m.M
ar:
	dV = i(*S(p.Add(a, v(u(c))+163)))
	if -1 < dV {
		goto as
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	Fn9058(m, dW)
	a = m.M
as:
	bV = 1
	if dL != 0 {
		z = bV
		goto e
	}
	aT = *I(p.Add(a, v(u(c))+148))
	if aT == 0 {
		goto E
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX+-148)), 0, 4)))
	bW = aT + dY
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 96, 4)))
	d1 = m.T0[d0].(func(*base.Module, i) i)(m, bW)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto b
	}
	if d1 != 3 {
		goto E
	}
	f8 = *J(p.Add(a, v(u(s))+12))
	*J(p.Add(a, v(u(c))+32)) = f8
	Fn52178(m, 1146, 0, c+32)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	z = bV
	goto e
x:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if bP == 0 {
		goto at
	}
	aQ = bP
au:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	Fn9058(m, aQ)
	a = m.M
	if bQ != 0 {
		aQ = bQ
		goto au
	}
at:
	bR = *I(p.Add(a, u(d)))
	bS = 0
	*I(p.Add(a, u(d))) = bS
	if bR == bS {
		goto av
	}
	Fn9058(m, bR)
	a = m.M
av:
	goto w
aw:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	*I(p.Add(a, v(u(c))+252)) = aP
	if aP != 0 {
		aj = aP
		goto ag
	}
	goto x
B:
	dz = i(m.ExcTag)
	f5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if bL == 0 {
		goto ax
	}
	aO = bL
ay:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	Fn9058(m, aO)
	a = m.M
	if bM != 0 {
		aO = bM
		goto ay
	}
ax:
	bN = *I(p.Add(a, u(d)))
	bO = 0
	*I(p.Add(a, u(d))) = bO
	if bN == bO {
		goto az
	}
	Fn9058(m, bN)
	a = m.M
az:
	{
		m.ExcTag = u(dz)
		m.ExcVals[0] = v(f5)
		m.ExcPending = 1
	}
	goto b
C:
	Fn26489(m, c+92, d, c+132)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto B
	}
	goto aw
al:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	am = *I(p.Add(a, u(e)))
	f = *I(p.Add(a, v(u(d))+4))
	an = base.I32_popcnt(f)
	if 1 < u(an) {
		goto aA
	}
	C = (f + -1) & al
F:
	bH = *I(p.Add(a, u(d)))
	bI = bH + C<<2
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	D = dq
aB:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if bJ != e {
		D = bJ
		goto aB
	}
	if D == d+12 {
		goto aC
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if 1 < u(an) {
		goto aD
	}
	aL = ao & (f + -1)
G:
	if aL == C {
		ap = am
		goto aE
	}
aC:
	if am == 0 {
		goto aF
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if 1 < u(an) {
		goto aG
	}
	aM = P & (f + -1)
H:
	if aM == C {
		bK = am
		Q = P
		goto I
	}
aF:
	*I(p.Add(a, u(bI))) = 0
	dt = *I(p.Add(a, u(e)))
	ap = dt
aE:
	if ap != 0 {
		goto aH
	}
	aN = 0
J:
	*I(p.Add(a, u(D))) = aN
	*I(p.Add(a, u(e))) = 0
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(d))+20)) = dx + -1
	Fn9058(m, e)
	a = m.M
	goto C
ah:
	if u(L) < u(l) {
		ak = L
		goto y
	}
	dg = base.I32_rem_u_s(L, l)
	ak = dg
	goto y
aj:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	dj = i(*H(p.Add(a, base.MemoryEA(m, v(u(bB)), 648, 2))))
	if dj != aI {
		goto A
	}
	dk = Fn9463(m, bB+654, bx, aI)
	a = m.M
	if dk != 0 {
		goto A
	}
	e = N
	goto f
ak:
	if u(O) < u(l) {
		aJ = O
		goto z
	}
	di = base.I32_rem_u_s(O, l)
	aJ = di
	goto z
aA:
	if u(al) < u(f) {
		C = al
		goto F
	}
	dp = base.I32_rem_u_s(al, f)
	C = dp
	goto F
I:
	if 1 < u(an) {
		goto aI
	}
	aq = Q & (f + -1)
K:
	if aq == C {
		aN = bK
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bH+aq<<2)), 0, 4))) = D
	dw = *I(p.Add(a, u(e)))
	aN = dw
	goto J
aD:
	if u(ao) < u(f) {
		aL = ao
		goto G
	}
	dr = base.I32_rem_u_s(ao, f)
	aL = dr
	goto G
aG:
	if u(P) < u(f) {
		aM = P
		goto H
	}
	ds = base.I32_rem_u_s(P, f)
	aM = ds
	goto H
aH:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	bK = ap
	Q = du
	goto I
aI:
	if u(Q) < u(f) {
		aq = Q
		goto K
	}
	dv = base.I32_rem_u_s(Q, f)
	aq = dv
	goto K
D:
	dQ = i(m.ExcTag)
	f7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if -1 < dR {
		goto aJ
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	Fn9058(m, dS)
	a = m.M
aJ:
	{
		m.ExcTag = u(dQ)
		m.ExcVals[0] = v(f7)
		m.ExcPending = 1
	}
	goto b
aq:
	dN = i(m.ExcTag)
	f6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 103, 1))))
	if -1 < dO {
		goto aK
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	Fn9058(m, dP)
	a = m.M
aK:
	{
		m.ExcTag = u(dN)
		m.ExcVals[0] = v(f6)
		m.ExcPending = 1
	}
	goto D
E:
	d4 = *I(p.Add(a, u(s)))
	s = d4
	goto ap
ac:
	ea = 0
	*B(p.Add(a, v(u(c))+147)) = b(ea)
	b0 = c + 136
	*I(p.Add(a, v(u(c))+132)) = b0
	cZ = 0
	*J(p.Add(a, v(u(c))+136)) = cZ
	*I(p.Add(a, v(u(c))+120)) = c + 124
	*J(p.Add(a, v(u(c))+124)) = cZ
	T = Fn26490(m, l0, l1, c+147, c+132, c+120)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = T
	n = i(*B(p.Add(a, v(u(c))+147)))
	if T == 0 {
		goto L
	}
	if n&1 == 0 {
		goto L
	}
	aU = l1
	aV = 0
	U = aU
	V = aV
aL:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = V
	if b1 != 0 {
		aU = b1
		aV = U
		U = aU
		V = aV
		goto aL
	}
	if V == T {
		b3 = V
		goto aM
	}
	b2 = V
aN:
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 4)))
	if aW != T {
		b2 = aW
		goto aN
	}
	b3 = aW
aM:
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	ee = Fn26490(m, l0, ed, c+147, c+132, c+120)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aX = U
	aY = 0
	W = aX
	b4 = aY
aO:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = b4
	if b5 != 0 {
		aX = b5
		aY = W
		W = aX
		b4 = aY
		goto aO
	}
	eg = i(*B(p.Add(a, v(u(c))+147)))
	X = W
	Y = eg
	Z = base.B2i32(ee == 0)
h:
	eK = Fn28317(m, l0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = Fn28314(m, l0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aa = X
	ar = Z
	ab = 1
	as = Y
n:
	eO = *I(p.Add(a, v(u(c))+132))
	F = eO
M:
	if F != b0 {
		goto aP
	}
	eP = *I(p.Add(a, v(u(l0))+64))
	if eP != 0 {
		goto aQ
	}
	if ab != 0 {
		goto m
	}
	goto u
ad:
	bZ = 0
	Fn23896(m, l0, bZ, bY, bX, bZ)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	goto ae
a:
	fJ = i(m.ExcTag)
	gd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cU = c + 120
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	if af == 0 {
		goto aR
	}
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn25118(m, cU, fK)
	a = m.M
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	Fn25118(m, cU, fL)
	a = m.M
	Fn25124(m, af+16)
	a = m.M
	Fn9018(m, af, 48)
	a = m.M
aR:
	cV = c + 132
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	if aC == 0 {
		goto aS
	}
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	Fn25119(m, cV, fM)
	a = m.M
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	Fn25119(m, cV, fN)
	a = m.M
	Fn9018(m, aC, 20)
	a = m.M
aS:
	{
		m.ExcTag = u(fJ)
		m.ExcVals[0] = v(gd)
		m.ExcPending = 1
	}
	goto b
L:
	b6 = 0
	if T != 0 {
		X = l1
		Y = n
		Z = b6
		goto h
	}
	b7 = 1
	eh = *I(p.Add(a, v(u(l0))+1032))
	ei = *I(p.Add(a, v(u(l0))+1036))
	ej = Fn26993(m, l0, b7, eh, ei, (n^-1)&b7)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		X = l1
		Y = n
		Z = b6
		goto h
	}
	c0 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 8))) = c0
	aZ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4))) = aZ
	*J(p.Add(a, v(u(c))+156)) = c0
	*I(p.Add(a, v(u(c))+152)) = l0
	if l1 == aZ {
		goto aT
	}
	b8 = c + 156
	E = l1
	b9 = aZ
aU:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, v(u(c))+92)) = E
	el = Fn18600(m, b8, c+92)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+92)) = a0
	en = Fn18600(m, b8, c+92)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto o
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 16, 4)))
	et = Fn18579(m, l0, ep, eq, er, es, n&1, c+152)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto o
	}
	if et == 0 {
		goto aV
	}
	*I(p.Add(a, v(u(c))+252)) = b9
	ey = Fn18578(m, c+152)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	X = l1
	Y = n
	Z = 0
	goto h
N:
	cb = 0
	eF = Fn28316(m, l0, cb)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		cd = cb
		goto O
	}
	cc = 0
	eH = Fn28313(m, l0, cc)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 0 {
		cd = cc
		goto O
	}
	Fn27008(m, c+120, l0)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	a3 = 0
	aa = l1
	ar = a3
	ab = a3
	as = a3
	goto n
aT:
	eD = Fn18578(m, c+152)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	a2 = 0
	if n&1 != 0 {
		aa = a2
		ar = a2
		ab = a2
		as = 1
		goto n
	}
	goto N
aW:
	ca = 0
	*I(p.Add(a, v(u(c))+252)) = ca
	eB = Fn18578(m, c+152)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if n&1 == 0 {
		goto N
	}
	aa = l1
	ar = ca
	ab = 0
	as = 1
	goto n
o:
	ev = i(m.ExcTag)
	f9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ew = Fn18578(m, c+152)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	{
		m.ExcTag = u(ev)
		m.ExcVals[0] = v(f9)
		m.ExcPending = 1
	}
	goto a
aV:
	eA = *I(p.Add(a, u(E)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 0, 4)))
	if a1 != 0 {
		E = a1
		b9 = a1
		goto aU
	}
	goto aW
O:
	X = l1
	Y = 0
	Z = cd
	goto h
aQ:
	if ab != 0 {
		goto aX
	}
	g = Fn26484(m, c+152)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	h = Fn26484(m, c+92)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto P
	}
	cg = l0 + 6388
	ac = aa
aY:
	*I(p.Add(a, v(u(c))+252)) = ac
	if ac == 0 {
		goto aZ
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, v(u(c))+88)) = ad
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 644, 4)))
	Fn23837(m, cg, ac, eW, eX, eY)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto c
	}
	Fn26489(m, c+80, g, c+252)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto c
	}
	ch = Fn26485(m, h, c+252)
	a = m.M
	if ch == 0 {
		goto a0
	}
	Fn26488(m, h, ch)
	a = m.M
a0:
	Fn26489(m, c+80, h, c+88)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto c
	}
	ci = Fn26485(m, g, c+88)
	a = m.M
	if ci == 0 {
		goto a1
	}
	Fn26488(m, g, ci)
	a = m.M
a1:
	e2 = *I(p.Add(a, u(ad)))
	ac = e2
	goto aY
aP:
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 308, 4)))
	m.T0[eR].(func(*base.Module, i))(m, l0)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ce = *I(p.Add(a, v(u(F))+4))
	if ce == 0 {
		goto a2
	}
	a4 = ce
a3:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	if cf != 0 {
		a4 = cf
		goto a3
	}
	F = a4
	goto M
a2:
	a5 = F
a4:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	if base.B2i32(a5 == eT) == 0 {
		a5 = a6
		goto a4
	}
	F = a6
	goto M
aX:
	cE = 1
	if (ar|(as^-1))&cE == 0 {
		goto a5
	}
	fp = Fn23836(m, l0+6388, l0)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	aD = cE
	goto g
P:
	fo = i(m.ExcTag)
	gb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if cA == 0 {
		goto a6
	}
	bf = cA
a7:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	Fn9058(m, bf)
	a = m.M
	if cB != 0 {
		bf = cB
		goto a7
	}
a6:
	cC = *I(p.Add(a, u(g)))
	cD = 0
	*I(p.Add(a, u(g))) = cD
	if cC == cD {
		goto a8
	}
	Fn9058(m, cC)
	a = m.M
a8:
	{
		m.ExcTag = u(fo)
		m.ExcVals[0] = v(gb)
		m.ExcPending = 1
	}
	goto a
c:
	fn = i(m.ExcTag)
	ga = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if cw == 0 {
		goto a9
	}
	be = cw
ba:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	Fn9058(m, be)
	a = m.M
	if cx != 0 {
		be = cx
		goto ba
	}
a9:
	cy = *I(p.Add(a, u(h)))
	cz = 0
	*I(p.Add(a, u(h))) = cz
	if cy == cz {
		goto bb
	}
	Fn9058(m, cy)
	a = m.M
bb:
	{
		m.ExcTag = u(fn)
		m.ExcVals[0] = v(ga)
		m.ExcPending = 1
	}
	goto P
aZ:
	e3 = Fn23836(m, cg, l0)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto c
	}
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	at = e5
bc:
	if at != 0 {
		goto bd
	}
	G = l0 + 860
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	au = e6
be:
	if au != 0 {
		goto bf
	}
	cj = *I(p.Add(a, v(u(h))+12))
	if cj == 0 {
		goto bg
	}
	a7 = cj
bh:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	Fn9058(m, a7)
	a = m.M
	if ck != 0 {
		a7 = ck
		goto bh
	}
bg:
	cl = *I(p.Add(a, u(h)))
	cm = 0
	*I(p.Add(a, u(h))) = cm
	if cl == cm {
		goto bi
	}
	Fn9058(m, cl)
	a = m.M
bi:
	cn = *I(p.Add(a, v(u(g))+12))
	if cn == 0 {
		goto bj
	}
	a8 = cn
bk:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	Fn9058(m, a8)
	a = m.M
	if co != 0 {
		a8 = co
		goto bk
	}
bj:
	cp = *I(p.Add(a, u(g)))
	cq = 0
	*I(p.Add(a, u(g))) = cq
	if cp == cq {
		goto bl
	}
	Fn9058(m, cp)
	a = m.M
bl:
	if e3 == 0 {
		goto u
	}
	goto m
bd:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(fj)), 644, 4)))
	Fn15034(m, l0+776, fk)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto c
	}
	fm = *I(p.Add(a, u(at)))
	at = fm
	goto bc
bf:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 644, 4)))
	e7 = m.G0
	w = e7 - 16
	m.G0 = w
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	cs = cr + -1
	*I(p.Add(a, v(u(G))+32)) = cs
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	ba = *I(p.Add(a, v(u(t))+4))
	if ba == 0 {
		goto bm
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4))) = ct
bm:
	*I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4))) = ba
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+868)), 4, 4)))
	if e8 != t {
		goto bn
	}
	e9 = *I(p.Add(a, v(u(t))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+872)), 0, 4))) = e9
bn:
	cu = *I(p.Add(a, v(u(G))+24))
	if u(cs) < u(cu+-1) {
		goto p
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4)))
	if cr != cu {
		goto bo
	}
	Fn15029(m, cv)
	a = m.M
p:
	m.G0 = w + 16
	Fn15012(m, G, 2, t)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto c
	}
	ff = *I(p.Add(a, v(u(a9))+644))
	Fn15036(m, ff, 9)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto c
	}
	Fn26492(m, l0, a9, c+184)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto c
	}
	fi = *I(p.Add(a, u(au)))
	au = fi
	goto be
bo:
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = fa
	Fn15030(m, w+8, cv, w+4)
	a = m.M
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if bb == bc {
		aw = bb
		goto Q
	}
	av = bb
bp:
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	if fb == t {
		aw = av
		goto Q
	}
	bd = *I(p.Add(a, u(av)))
	if bd != bc {
		av = bd
		goto bp
	}
	aw = bd
Q:
	if aw == bc {
		goto p
	}
	fc = *I(p.Add(a, v(u(G))+36))
	fd = Fn15031(m, fc, aw)
	a = m.M
	goto p
a5:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6428, 4)))
	if cF == 0 {
		goto R
	}
	ax = cF
bq:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 100, 4)))
	if fr != 0 {
		goto S
	}
	bg = *I(p.Add(a, v(u(ax))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4))) = ae
	if ae != 0 {
		goto br
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6432, 4))) = bg
R:
	o = Fn26484(m, c+152)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ay = aa
bs:
	*I(p.Add(a, v(u(c))+252)) = ay
	if ay == 0 {
		goto bt
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	*I(p.Add(a, v(u(c))+80)) = cG
	Fn26489(m, c+92, o, c+80)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto i
	}
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4)))
	ay = fu
	goto bs
S:
	if ae != 0 {
		ax = ae
		goto bq
	}
	goto R
br:
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = bg
	goto S
i:
	fI = i(m.ExcTag)
	gc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if cQ == 0 {
		goto bu
	}
	bn = cQ
bv:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	Fn9058(m, bn)
	a = m.M
	if cR != 0 {
		bn = cR
		goto bv
	}
bu:
	cS = *I(p.Add(a, u(o)))
	cT = 0
	*I(p.Add(a, u(o))) = cT
	if cS == cT {
		goto bw
	}
	Fn9058(m, cS)
	a = m.M
bw:
	{
		m.ExcTag = u(fI)
		m.ExcVals[0] = v(gc)
		m.ExcPending = 1
	}
	goto a
bt:
	K = l0 + 860
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	az = fv
bx:
	if az != 0 {
		goto by
	}
	cH = *I(p.Add(a, v(u(o))+12))
	if cH == 0 {
		goto bz
	}
	bh = cH
bA:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	Fn9058(m, bh)
	a = m.M
	if cI != 0 {
		bh = cI
		goto bA
	}
bz:
	cJ = *I(p.Add(a, u(o)))
	cK = 0
	*I(p.Add(a, u(o))) = cK
	if cJ == cK {
		goto bB
	}
	Fn9058(m, cJ)
	a = m.M
bB:
	goto m
by:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 644, 4)))
	fw = m.G0
	y = fw - 16
	m.G0 = y
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	cM = cL + -1
	*I(p.Add(a, v(u(K))+32)) = cM
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	bj = *I(p.Add(a, v(u(x))+4))
	if bj == 0 {
		goto bC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 8, 4))) = cN
bC:
	*I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4))) = bj
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(l0+868)), 4, 4)))
	if fx != x {
		goto bD
	}
	fy = *I(p.Add(a, v(u(x))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+872)), 0, 4))) = fy
bD:
	cO = *I(p.Add(a, v(u(K))+24))
	if u(cM) < u(cO+-1) {
		goto q
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4)))
	if cL != cO {
		goto bE
	}
	Fn15029(m, cP)
	a = m.M
q:
	m.G0 = y + 16
	Fn15012(m, K, 2, x)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto i
	}
	fE = *I(p.Add(a, v(u(bi))+644))
	Fn15036(m, fE, 9)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto i
	}
	Fn26492(m, l0, bi, c+184)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto i
	}
	fH = *I(p.Add(a, u(az)))
	az = fH
	goto bx
bE:
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = fz
	Fn15030(m, y+8, cP, y+4)
	a = m.M
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if bk == bl {
		aB = bk
		goto T
	}
	aA = bk
bF:
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	if fA == x {
		aB = aA
		goto T
	}
	bm = *I(p.Add(a, u(aA)))
	if bm != bl {
		aA = bm
		goto bF
	}
	aB = bm
T:
	if aB == bl {
		goto q
	}
	fB = *I(p.Add(a, v(u(K))+36))
	fC = Fn15031(m, fB, aB)
	a = m.M
	goto q
Z:
	c1 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 608, 8))) = c1
	bo = 0
	*I(p.Add(a, v(u(q))+588)) = bo
	*B(p.Add(a, v(u(q))+76)) = b(bo)
	*I(p.Add(a, v(u(q))+72)) = 1
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 628, 4)))
	*I(p.Add(a, v(u(q))+624)) = fV
	*J(p.Add(a, base.MemoryEA(m, v(u(q+616)), 0, 8))) = c1
	aD = bo
	goto g
}
func Fn27489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, c, d, f, Q, ao, aP, bV, r, aQ, aR, ap, bW, aq, R, bX i
	var bY, ar, bZ, b0, aS, b1, b2, b3, C, b4, as, at, aT, b5, D, b6 i
	var b7, b8, b9, ca, s, S, au, aU, cb, t, aV, aW, av, cc, cd, ce i
	var cf, e, T, aw, aX, cg, w, aY, aZ, ax, ch, ci, cj, ck, cl, cm i
	var cn, co, cp, a0, a1, ay, W, a2, a3, a4, X, cq, cr, cs, o, Y i
	var Z, aa, az, ct, cu, cv, cw, a5, cx, cy, aA, a6, h, cz, a7, cA i
	var cB, a8, cC, cD, cE, a9, cF, cG, cH, cI, cJ, cK, cL, cM, ba, cN i
	var cO, cP, ab, ac, bb, bc, bd, ad, cQ, cR, cS, l, E, F, G, be i
	var cT, cU, cV, cW, cX, cY, cZ, c0, bf, c1, c2, c3, c4, c5, c6, bg i
	var ae, c7, c8, c9, bh, da, db, bi, dc, dd, de, df, dg, dh, di, af i
	var ag, aB, aC, H, ah, x, dj, dk, bj, bk, dl, dm, dn, y, bl, do i
	var dp, dq, aD, dr, ds, dt, ai, K, L, du, bm, dv, dw, bn, dx, aj i
	var dy, dz, aE, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, bo, bp, aF i
	var aG, dK, bq, br, z, dL, dM, bs, dN, dO, dP, aH, bt, dQ, dR, dS i
	var dT, dU, bu, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 i
	var d8, bv, d9, ea, bw, eb, ec, ed, ee, ef, eg, eh, ak, ei, bx, ej i
	var ek, by, el, em, en, eo, ep, bz, eq, aI, bA, er, al, N, es, et i
	var eu, ev, bB, bC, ew, ex, bD, ey, ez, eA, eB, eC, eD, eE, bE, eF i
	var eG, am, eH, eI, bF, eJ, eK, an, bG, bH, eL, eM, eN, eO, bI, eP i
	var eQ, bJ, eR, eS, eT, eU, eV, q, eW, bK, eX, eY, aJ, aK, bL, eZ i
	var O, e0, e1, e2, e3, e4, e5, A, e6, g, n, e7, aL, e8, e9, fa i
	var fb, bM, fc, aM, aN, bN, fd, P, fe, ff, bO, fg, fh, fi, fj, fk i
	var fl, aO, fm, fn i
	var fo, fp, fq, fr, bP, fs, ft, fu, bQ, bR, bS, fv, fw, bT, fx, fy j
	var fz j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dY, d3, d5, ed, eg, em, es, ew, ez, eD, e2, e4, fi, fm, fo
	bU = m.G0
	c = bU - 160
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if f == 0 {
		goto m
	}
	Q = d + 8
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ao
	aP = f + 4
	if ao == 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4))) = Q
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = 0
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if bV != aP {
		goto G
	}
	*I(p.Add(a, v(u(d))+16)) = Q
G:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+155)), 0, 1))) = b(base.B2i32(aQ != aR))
	if aQ == aR {
		goto m
	}
	ap = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 268, 4))) = ap
	*I(p.Add(a, v(u(r))+264)) = ap
	*I(p.Add(a, v(u(r))+132)) = ap
	*I(p.Add(a, u(f))) = 0
	bW = *I(p.Add(a, v(u(r))+128))
	*I(p.Add(a, v(u(r))+128)) = bW + -1
	Fn25555(m, d)
	a = m.M
m:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	bX = *I(p.Add(a, v(u(d))+8))
	bY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 154, 1))) = b(bY)
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(c))+104)) = ar
	base.MemoryFill(m, c+108, i(0), i(40))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 184, 4)))
	*I(p.Add(a, v(u(c))+148)) = bZ
	*I(p.Add(a, v(u(ar))+184)) = c + 104
	b0 = *I(p.Add(a, v(u(l0))+64))
	if b0 == 0 {
		goto H
	}
	aS = 0
	Fn52178(m, 1192, aS, aS)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	A = f
d:
	g = A
	n = 1
c:
	e7 = 0
	fy = *J(p.Add(a, base.MemoryEA(m, 0, 14770328, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8))) = fy
	aL = *I(p.Add(a, v(u(l0))+v(k[23])))
	if aL == e7 {
		goto I
	}
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 108, 4)))
	fa = m.T0[e9].(func(*base.Module, i) i)(m, aL)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(fa))
I:
	bM = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = bM
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if g == bM {
		goto n
	}
	aM = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = aM
	aN = g + 4
	bN = d + 8
	if aM == 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4))) = aN
K:
	fd = *I(p.Add(a, v(u(d))+16))
	if fd != bN {
		goto L
	}
	*I(p.Add(a, v(u(d))+16)) = aN
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4))) = g
	if fc == 0 {
		goto n
	}
	P = *I(p.Add(a, v(u(d))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 264, 4))) = g
	fe = *I(p.Add(a, v(u(P))+132))
	*I(p.Add(a, u(g))) = fe
	*I(p.Add(a, v(u(P))+132)) = g
	ff = *I(p.Add(a, v(u(P))+128))
	*I(p.Add(a, v(u(P))+128)) = ff + 1
n:
	bO = 1
	Fn27414(m, aq, bO)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if n != 0 {
		aO = bO
		goto o
	}
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(fk)), 72, 4)))
	aO = base.B2i32(fl == 3)
o:
	fm = Fn46843(m, c+104)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto p
	}
	m.G0 = c + 160
	return aO
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = Q
	goto F
a:
	fh = i(m.ExcTag)
	fz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fi = Fn46843(m, c+104)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto p
	}
	{
		m.ExcTag = u(fh)
		m.ExcVals[0] = v(fz)
		m.ExcPending = 1
	}
p:
	return 0
i:
	if l == 0 {
		g = e
		n = aA
		goto c
	}
	fx = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 8))) = fx
	e6 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = e6
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(l0))+20)) = F
	*I(p.Add(a, v(u(l0))+12)) = E
	g = e
	n = aA
	goto c
H:
	b2 = Fn27488(m, l0, bX, f, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	C = 1
	if b2 != 0 {
		g = f
		n = C
		goto c
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if f == 0 {
		goto q
	}
	as = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = as
	at = f + 4
	aT = d + 8
	if as == 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4))) = at
N:
	b5 = *I(p.Add(a, v(u(d))+16))
	if b5 != aT {
		goto O
	}
	*I(p.Add(a, v(u(d))+16)) = at
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = f
	if b4 == 0 {
		goto q
	}
	D = *I(p.Add(a, v(u(d))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 264, 4))) = f
	b6 = *I(p.Add(a, v(u(D))+132))
	*I(p.Add(a, u(f))) = b6
	*I(p.Add(a, v(u(D))+132)) = f
	b7 = *I(p.Add(a, v(u(D))+128))
	*I(p.Add(a, v(u(D))+128)) = b7 + 1
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 536, 4))) = 2
	b8 = *I(p.Add(a, v(u(d))+8))
	b9 = Fn23963(m, l0, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto P
	}
	s = *I(p.Add(a, v(u(d))+8))
	if s == 0 {
		goto r
	}
	S = d + 8
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = au
	aU = s + 4
	if au == 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4))) = S
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = 0
	cb = *I(p.Add(a, v(u(d))+16))
	if cb != aU {
		goto S
	}
	*I(p.Add(a, v(u(d))+16)) = S
S:
	t = *I(p.Add(a, v(u(d))+68))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 132, 4)))
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+155)), 0, 1))) = b(base.B2i32(aV != aW))
	if aV == aW {
		goto r
	}
	av = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 268, 4))) = av
	*I(p.Add(a, v(u(t))+264)) = av
	*I(p.Add(a, v(u(t))+132)) = av
	*I(p.Add(a, u(s))) = 0
	cc = *I(p.Add(a, v(u(t))+128))
	*I(p.Add(a, v(u(t))+128)) = cc + -1
	Fn25555(m, d)
	a = m.M
r:
	g = s
	n = C
	goto c
M:
	*I(p.Add(a, v(u(d))+12)) = at
	goto N
P:
	cd = *I(p.Add(a, v(u(d))+8))
	ce = Fn23978(m, l0, cd, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(d))+8))
	if e == 0 {
		goto s
	}
	T = d + 8
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = aw
	aX = e + 4
	if aw == 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4))) = T
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = 0
	cg = *I(p.Add(a, v(u(d))+16))
	if cg != aX {
		goto V
	}
	*I(p.Add(a, v(u(d))+16)) = T
V:
	w = *I(p.Add(a, v(u(d))+68))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+155)), 0, 1))) = b(base.B2i32(aY != aZ))
	if aY == aZ {
		goto s
	}
	ax = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 268, 4))) = ax
	*I(p.Add(a, v(u(w))+264)) = ax
	*I(p.Add(a, v(u(w))+132)) = ax
	*I(p.Add(a, u(e))) = 0
	ch = *I(p.Add(a, v(u(w))+128))
	*I(p.Add(a, v(u(w))+128)) = ch + -1
	Fn25555(m, d)
	a = m.M
s:
	if ce != 0 {
		g = e
		n = C
		goto c
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	cj = Fn46333(m, l0, ci, c+154)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		g = e
		n = C
		goto c
	}
	cl = i(*B(p.Add(a, v(u(c))+154)))
	if cl != 0 {
		goto W
	}
	cm = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(c))+64)) = cm
	Fn52178(m, 1049, 0, c+64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	g = e
	n = C
	goto c
Q:
	*I(p.Add(a, v(u(d))+12)) = S
	goto R
T:
	*I(p.Add(a, v(u(d))+12)) = T
	goto U
W:
	if l2 != 1 {
		goto X
	}
	co = Fn27490(m, l0, e)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		A = e
		goto d
	}
X:
	a0 = 0
	fo = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, a0, i(17902208), 8))), base.Ui64(j(1))))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 328, 4)))
	if a1 != 0 {
		a5 = a1
		goto t
	}
	ay = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	if a2 == 3 {
		o = a0
		Y = ay
		Z = ay
		aa = ay
		goto u
	}
	a3 = *I(p.Add(a, v(u(l0))+12))
	a4 = *I(p.Add(a, v(u(W))+8))
	if a3 != a4 {
		goto Y
	}
	X = 0
	o = X
	Y = X
	Z = X
	aa = X
u:
	az = Fn26130(m, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto Z
	}
	*I(p.Add(a, v(u(d))+328)) = az
	if o == 0 {
		goto aa
	}
	fr = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 8))) = fr
	cw = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = cw
	*I(p.Add(a, v(u(l0))+8)) = aa
	*I(p.Add(a, v(u(l0))+20)) = Y
	*I(p.Add(a, v(u(l0))+12)) = Z
aa:
	if az != 0 {
		a5 = az
		goto t
	}
	g = e
	n = 0
	goto c
t:
	cx = Fn15298(m, l0, a5)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aA = 1
	if cx != 0 {
		g = e
		n = aA
		goto c
	}
	a6 = *I(p.Add(a, v(u(d))+8))
	if a6 == 0 {
		goto v
	}
	h = a6
ab:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 172, 4)))
	if cz == 0 {
		goto j
	}
	a7 = *I(p.Add(a, v(u(h))+12))
	cA = *I(p.Add(a, v(u(e))+12))
	cB = Fn9471(m, a7, cA)
	a = m.M
	if cB != 0 {
		goto j
	}
	a8 = *I(p.Add(a, v(u(h))+16))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	cD = Fn9471(m, a8, cC)
	a = m.M
	if cD != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+52)) = a8
	*I(p.Add(a, v(u(c))+48)) = a7
	Fn52178(m, 1146, 0, c+48)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	A = e
	goto d
Y:
	*I(p.Add(a, v(u(l0))+12)) = a4
	cq = *I(p.Add(a, v(u(l0))+8))
	cr = *I(p.Add(a, v(u(W))+4))
	*I(p.Add(a, v(u(l0))+8)) = cr
	cs = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = a2
	o = W
	Y = cs
	Z = a3
	aa = cq
	goto u
Z:
	cu = i(m.ExcTag)
	fp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if o == 0 {
		goto ac
	}
	fq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 8))) = fq
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = cv
	*I(p.Add(a, v(u(l0))+8)) = aa
	*I(p.Add(a, v(u(l0))+20)) = Y
	*I(p.Add(a, v(u(l0))+12)) = Z
ac:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(fp)
		m.ExcPending = 1
	}
	goto a
v:
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1022, 1))))
	cO = cN | 2
	*B(p.Add(a, v(u(d))+1022)) = b(cO)
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 24, 1))))
	if cP != 0 {
		goto ad
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	if bb == 3 {
		l = ab
		E = ab
		F = ab
		G = ab
		goto w
	}
	bc = *I(p.Add(a, v(u(l0))+12))
	bd = *I(p.Add(a, v(u(ac))+8))
	if bc != bd {
		goto ae
	}
	ad = 0
	l = ad
	E = ad
	F = ad
	G = ad
w:
	be = 0
	bP = 0
	cT = Fn27393(m, aq, l0, be, be, bP, bP)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto g
	}
	if cT != 0 {
		goto i
	}
	Fn27487(m, d)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto g
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 4)))
	cX = Fn27486(m, cW, R+32, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto g
	}
	if cX != 0 {
		goto i
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	c0 = *I(p.Add(a, v(u(R))+36))
	if u(cZ-c0) < 4097 {
		goto af
	}
	bf = 0
	Fn52178(m, 1117, bf, bf)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto g
	}
	goto i
j:
	a9 = *I(p.Add(a, v(u(h))+100))
	if a9 == 0 {
		goto e
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 332, 4)))
	if cG == 0 {
		goto e
	}
	cH = *I(p.Add(a, v(u(h))+144))
	if cH != 0 {
		goto e
	}
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1070, 1))))
	if cI&1 != 0 {
		goto e
	}
	cJ = *I(p.Add(a, v(u(h))+120))
	cK = *I(p.Add(a, v(u(h))+156))
	if cJ|cK != 0 {
		goto e
	}
	cL = *I(p.Add(a, v(u(h))+20))
	*I(p.Add(a, v(u(c))+32)) = cL
	Fn52178(m, 1352, 0, c+32)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	A = e
	goto d
e:
	ba = *I(p.Add(a, v(u(h))+4))
	if ba != 0 {
		h = ba
		goto ab
	}
	goto v
h:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	bi = 0
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	if base.B2i32(db != bi)&base.B2i32(dc == bi) != 0 {
		goto x
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1070, 1))))
	if dd&1 != 0 {
		goto x
	}
	de = *I(p.Add(a, v(u(e))+120))
	if de == 0 {
		goto ag
	}
x:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 452, 4)))
	*I(p.Add(a, v(u(e))+452)) = df | 1
ah:
	af = R
	ag = 0
	aB = 15
ai:
	if af == 0 {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = af + 32
	aC = c + 80
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	bQ = 32
	bR = base.I64_extend_i32_u(H)
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 8))) = base.I64_extend_i32_u(ah)<<(uint(bQ)%64) | bR
	x = *I(p.Add(a, v(u(H))+4))
	*J(p.Add(a, u(aC))) = base.I64_extend_i32_u(x)<<(uint(bQ)%64) | bR
	if x == ah {
		goto y
	}
	dj = *I(p.Add(a, u(H)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	bj = 2
	bk = dj + dk<<(uint(bj)%32)
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+i(u(x)>>6)&67108860)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl+x&255<<(uint(bj)%32))), 0, 4)))
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(dm)), 109, 1))))
	if dn != 1 {
		aD = x
		goto k
	}
	y = x + 1
ak:
	if ah == y {
		goto al
	}
	bl = 1
	do = *I(p.Add(a, base.MemoryEA(m, v(u(bk+i(u(y)>>6)&67108860)), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do+y&255<<2)), 0, 4)))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp)), 109, 1))))
	if dq != bl {
		goto am
	}
	y = y + bl
	goto ak
af:
	if l == 0 {
		goto h
	}
	fu = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 8))) = fu
	da = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = da
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(l0))+20)) = F
	*I(p.Add(a, v(u(l0))+12)) = E
	goto h
ad:
	c4 = *I(p.Add(a, v(u(d))+64))
	Fn25551(m, c4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 4, 4)))
	if bg == 0 {
		goto h
	}
	ae = bg
an:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 392, 4)))
	m.T0[c8].(func(*base.Module, i))(m, ae)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	if bh != 0 {
		ae = bh
		goto an
	}
	goto h
ae:
	*I(p.Add(a, v(u(l0))+12)) = bd
	cQ = *I(p.Add(a, v(u(l0))+8))
	cR = *I(p.Add(a, v(u(ac))+4))
	*I(p.Add(a, v(u(l0))+8)) = cR
	cS = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bb
	l = ac
	E = bc
	F = cS
	G = cQ
	goto w
g:
	c2 = i(m.ExcTag)
	fs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if l == 0 {
		goto ao
	}
	ft = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 8))) = ft
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = c3
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(l0))+20)) = F
	*I(p.Add(a, v(u(l0))+12)) = E
ao:
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(fs)
		m.ExcPending = 1
	}
	goto a
ag:
	dg = *I(p.Add(a, v(u(e))+12))
	dh = *I(p.Add(a, v(u(e))+16))
	Fn15237(m, l0, e+444, dg, dh)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto ah
aj:
	if aB != 0 {
		goto z
	}
	if ag == 0 {
		goto z
	}
	bt = *I(p.Add(a, v(u(l0))+v(k[27])))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 56, 4)))
	dR = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = dR
	*I(p.Add(a, v(u(c))+12)) = dQ
	*I(p.Add(a, v(u(c))+8)) = bt + 564
	*I(p.Add(a, v(u(c))+4)) = bt + 100
	*I(p.Add(a, u(c))) = 42086
	Fn52178(m, 1143, 0, c)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	A = e
	goto d
ap:
	dr = *I(p.Add(a, v(u(c))+156))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 8, 4)))
	dt = *I(p.Add(a, v(u(c))+84))
	ai = dt
	K = ag
	L = aB
aq:
	if ai != ds {
		goto ar
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 520, 4)))
	af = du
	ag = K
	aB = L
	goto ai
y:
	goto ap
k:
	*I(p.Add(a, v(u(aC))+4)) = aD
	goto y
am:
	aD = y + 0
	goto k
al:
	aD = ah
	goto k
ar:
	bm = *I(p.Add(a, v(u(c))+80))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 20, 4)))
	bn = 2
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dv+dw<<(uint(bn)%32)+i(u(ai)>>6)&67108860)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(dx+ai&255<<(uint(bn)%32))), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 556, 4)))
	aE = m.T0[dz].(func(*base.Module, i) i)(m, aj)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *I(p.Add(a, v(u(e))+12))
	dC = *I(p.Add(a, v(u(e))+16))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 56, 4)))
	dE = Fn15189(m, l0, e+444, dB, dC, dD)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if aE == 0 {
		aF = K
		aG = L
		goto A
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 156, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 24, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 332, 4)))
	if dJ != 0 {
		aF = K
		aG = L
		goto A
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 204, 4)))
	if dE&15&(bo^-1) != 0 {
		goto as
	}
	bp = K
at:
	aF = bp
	aG = bo & L
A:
	dK = *I(p.Add(a, v(u(c))+84))
	bq = *I(p.Add(a, v(u(c))+80))
	br = *I(p.Add(a, v(u(c))+92))
	z = dK + 1
au:
	if br != z {
		goto av
	}
	aH = br
aw:
	*I(p.Add(a, v(u(c))+84)) = aH
	ai = aH
	K = aF
	L = aG
	goto aq
as:
	bp = aj
	goto at
ax:
	aH = z
	goto aw
av:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 20, 4)))
	bs = 2
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dL+dM<<(uint(bs)%32)+i(u(z)>>6)&67108860)), 0, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(dN+z&255<<(uint(bs)%32))), 0, 4)))
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(dO)), 109, 1))))
	if dP != 0 {
		z = z + 1
		goto au
	}
	goto ax
z:
	dT = Fn27491(m, l0, e, l2)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		goto f
	}
	bu = 0
	dV = *I(p.Add(a, v(u(e))+12))
	dW = *I(p.Add(a, v(u(e))+16))
	Fn23896(m, l0, bu, dV, dW, bu)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bS = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 8))) = bS
	*I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+84)) = bS
	*I(p.Add(a, v(u(c))+80)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = e
	dY = Fn18600(m, c+84, c+156)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto B
	}
	d0 = Fn18582(m, l0, e, 0, c+80)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto B
	}
	d5 = Fn18578(m, c+80)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d0 != 0 {
		goto f
	}
	d7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if d7 == 1 {
		goto C
	}
	d8 = i(*B(p.Add(a, v(u(l0))+1442)))
	if d8&4 == 0 {
		goto C
	}
	bv = 0
	*B(p.Add(a, v(u(c))+96)) = b(bv)
	*I(p.Add(a, v(u(c))+92)) = bv
	*I(p.Add(a, v(u(c))+88)) = 15060140
	*J(p.Add(a, v(u(c))+80)) = 0
	d9 = *I(p.Add(a, v(u(l0))+1024))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 984, 4)))
	bw = ea << 3
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(bw+i(k[28]))), 0, 4)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(bw+i(k[29]))), 0, 4)))
	ed = Fn28764(m, c+80, eb, ec)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto b
	}
	Fn26832(m, l0, l1, c+80)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	eg = Fn28764(m, c+80, 1529555, 5)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if ak == 0 {
		goto l
	}
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if ei == 0 {
		goto l
	}
	bx = *I(p.Add(a, v(u(l0))+1072))
	if bx == 0 {
		goto ay
	}
	ej = Fn9471(m, ak, bx)
	a = m.M
	if ej == 0 {
		goto l
	}
ay:
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 480, 4)))
	by = 0
	Fn26823(m, l0, c+80, ak, ek, by, by)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	em = Fn9813(m, c+80, 46)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto b
	}
l:
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 484, 4)))
	bz = 0
	Fn26823(m, l0, c+80, eo, ep, bz, bz)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto b
	}
	aI = *I(p.Add(a, v(u(e))+152))
	if aI == 0 {
		goto az
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	al = 0
	N = bA
aA:
	if N != bA+er<<3 {
		goto aB
	}
	es = Fn9813(m, c+80, 41)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto b
	}
az:
	ez = Fn28764(m, c+80, 1529939, 4)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	eB = *I(p.Add(a, v(u(l1))+236))
	eC = *I(p.Add(a, v(u(l1))+240))
	eD = Fn28764(m, c+80, eB, eC)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 72, 4)))
	if eF != 3 {
		am = 0
		goto aC
	}
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 600, 4)))
	am = eG
aC:
	eH = *I(p.Add(a, v(u(l1))+12))
	Fn43759(m, l0, eH)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
	bF = 1
	eJ = *I(p.Add(a, v(u(c))+80))
	eK = *I(p.Add(a, v(u(c))+84))
	an = 0
	if am == 1317 {
		goto aD
	}
	bG = am
aE:
	if am == 1053 {
		goto aF
	}
	bH = bG
aG:
	eL = Fn43746(m, l0, bF, eJ, eK, bF, an, an, bH)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto b
	}
	eQ = i(*B(p.Add(a, v(u(c))+96)))
	if eQ != 1 {
		goto aH
	}
	bJ = 0
	*I(p.Add(a, v(u(c))+92)) = bJ
	*B(p.Add(a, v(u(c))+96)) = b(bJ)
	eR = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, eR)
	a = m.M
aH:
	if eL != 0 {
		goto f
	}
C:
	eS = Fn28316(m, l0, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS != 0 {
		goto f
	}
	eU = Fn28312(m, l0, 0)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU != 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	if u(eW+-3) < 2 {
		goto aI
	}
	bT = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 608, 8))) = bT
	bK = 0
	*I(p.Add(a, v(u(q))+588)) = bK
	*B(p.Add(a, v(u(q))+76)) = b(bK)
	*I(p.Add(a, v(u(q))+72)) = 1
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 628, 4)))
	*I(p.Add(a, v(u(q))+624)) = eX
	*J(p.Add(a, base.MemoryEA(m, v(u(q+616)), 0, 8))) = bT
aI:
	eY = i(*B(p.Add(a, v(u(c))+155)))
	if e == 0 {
		goto D
	}
	aJ = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(e))+4)) = aJ
	aK = e + 4
	bL = d + 8
	if aJ == 0 {
		goto aJ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 4))) = aK
aK:
	eZ = *I(p.Add(a, v(u(d))+16))
	if eZ != bL {
		goto aL
	}
	*I(p.Add(a, v(u(d))+16)) = aK
aL:
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4))) = e
	if eY == 0 {
		goto D
	}
	O = *I(p.Add(a, v(u(d))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 264, 4))) = e
	e0 = *I(p.Add(a, v(u(O))+132))
	*I(p.Add(a, u(e))) = e0
	*I(p.Add(a, v(u(O))+132)) = e
	e1 = *I(p.Add(a, v(u(O))+128))
	*I(p.Add(a, v(u(O))+128)) = e1 + 1
D:
	aO = 0
	goto o
f:
	e2 = Fn28317(m, l0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = Fn28314(m, l0)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	A = e
	goto d
B:
	d2 = i(m.ExcTag)
	fv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d3 = Fn18578(m, c+80)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(d2)
		m.ExcVals[0] = v(fv)
		m.ExcPending = 1
	}
	goto a
b:
	eN = i(m.ExcTag)
	fw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))))
	if eO != 1 {
		goto aM
	}
	bI = 0
	*I(p.Add(a, v(u(c))+92)) = bI
	*B(p.Add(a, v(u(c))+96)) = b(bI)
	eP = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, eP)
	a = m.M
	*J(p.Add(a, v(u(c))+80)) = 0
aM:
	{
		m.ExcTag = u(eN)
		m.ExcVals[0] = v(fw)
		m.ExcPending = 1
	}
	goto a
aB:
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	ev = *I(p.Add(a, u(N)))
	if al != 0 {
		goto aN
	}
	bB = 1476967
aO:
	if al != 0 {
		goto aP
	}
	bC = 1
aQ:
	ew = Fn28764(m, c+80, bB, bC)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto b
	}
	bD = 0
	Fn26823(m, l0, c+80, ev, eu, bD, bD)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto b
	}
	al = al + 1
	N = N + 8
	goto aA
aN:
	bB = 1553880
	goto aO
aP:
	bC = 2
	goto aQ
aD:
	bG = an
	goto aE
aF:
	bH = an
	goto aG
aJ:
	*I(p.Add(a, v(u(d))+12)) = aK
	goto aK
J:
	*I(p.Add(a, v(u(d))+12)) = aN
	goto K
}
func Fn36677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var aC, b, aD, aE, aF, aG, ac, aH, aI, aJ, aK, aL, aM, V, ad, aN i
	var T, ae, aO, aP, aQ, t, aR, K, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, e, w, a5, a6, g, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, bi, af, ag, bj, bk, ah, x, bl, bm, y, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, W, h, bx, X, by, bz, bA i
	var bB, bC, ai, aj, bD, ak, bE, z, bF, bG, A, bH, bI, bJ, bK, bL i
	var bM, bN, bO, bP, bQ, Y, bR, al, bS, bT, s, bU, bV, bW, bX, bY i
	var bZ, b0, b1, b2, b3, B, b4, b5, l, b6, b7, b8, b9, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci, cj, ck, C, cl, cm, n, cn, co, cp, cq i
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, Z, f i
	var cF, aa, cG, o, cH, cI, cJ, E, cK, L, cL, cM, cN, cO, cP, cQ i
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 i
	var c7, q, c8, ab, c9, F, da, db, dc, dd, de, df, dg, dh, di, dj i
	var am, dk, U, an, dl, dm, dn, G, do, N, dp, dq, dr, ds, dt, du i
	var dv, dw, dx, dy, dz, dA, dB, ao, r, dC, dD, H, dE, dF, dG, O i
	var dH, dI, dJ, P, dK, dL, dM, Q, dN, dO, dP, R, dQ, dR, dS, dT i
	var dU, dV, dW, dX, dY, dZ, d0, d1, c i
	var d2, d3, d4, ap, d5, aq, d6, ar, as, at, d7, au, av, d8, aw, d9 j
	var ea, eb, ec, ed, ee, ef, ax, eg j
	var ay, eh, az, ei, aA, ej, aB, ek, el, em, en, eo d
	_, _, _, _, _, _, _, _, _, _, _ = aJ, aL, aT, cM, dk, dl, dn, dq, dt, dR, d0
	aC = m.G0
	b = aC - 128
	m.G0 = b
	aD = m.G1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+384)), 0, 4)))
	aF = Fn16390(m, aE, 20000, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		c = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 9780912
	*I(p.Add(a, v(u(b))+72)) = 5069
	*I(p.Add(a, v(u(b))+64)) = 5070
	ac = l10 + 1
	if u(ac) < 101 {
		goto q
	}
	Fn28973(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto r
	}
	d0 = Fn36679(m, b+64)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 128
	return c
a:
	return 0
q:
	aL = Fn36679(m, b+64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ad = V + 5
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(aN) < u(ad) {
		goto s
	}
	*I(p.Add(a, u(l0))) = V + 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 1, 4)))
	*I(p.Add(a, u(l0))) = ad
	ae = -8
	if u(ae) < u(T+ae) {
		goto t
	}
s:
	*I(p.Add(a, u(b))) = l4
	Fn52178(m, 3037, 0, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = 1
	goto b
r:
	aI = i(m.ExcTag)
	d2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = Fn36679(m, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(d2)
		m.ExcPending = 1
	}
	goto a
t:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(T<<2+i(k[30]))), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	t = Fn9646(m, b+64, 392301)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	K = Fn28846(m, 20, 9685386)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto f
	}
	if K == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 0
	aT = Fn9646(m, K+8, aQ)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto v
	}
u:
	aW = Fn28845(m, l1, t, K)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto f
	}
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a2 {
		goto w
	}
	a3 = *I(p.Add(a, u(t)))
	a4 = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
w:
	e = 1
	if aW != 0 {
		c = e
		goto b
	}
	switch T + -1 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3, 4, 5:
		goto z
	case 6:
		goto A
	}
	w = Fn28846(m, 24, 9685386)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if w == 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10836944
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 8))) = ap
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4))) = a6
	g = Fn9646(m, b+64, 144971)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn28845(m, l1, g, w)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto k
	}
	if a8 != 0 {
		goto B
	}
	ba = Fn36680(m, l0, w, l3, l4, l5, l6)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto k
	}
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < cC {
		goto C
	}
	cD = *I(p.Add(a, u(g)))
	cE = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cD, cE&2147483647)
	a = m.M
C:
	if ba != 0 {
		c = e
		goto b
	}
l:
	Z = 0
m:
	if l2 == 0 {
		goto c
	}
	if l7|l8 != 1 {
		goto c
	}
	if l9 == 0 {
		goto c
	}
	f = Fn28846(m, 24, 9685386)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10836904
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = aa
	*I(p.Add(a, v(u(f))+12)) = aa
	cG = *I(p.Add(a, k[31]))
	*I(p.Add(a, v(u(f))+16)) = cG
	*I(p.Add(a, v(u(f))+8)) = f + 12
	o = Fn9646(m, b+64, 122522)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn28845(m, l1, o, f)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto g
	}
	if cI != 0 {
		goto D
	}
	E = Fn9646(m, b+116, 392301)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto g
	}
	L = Fn28846(m, 20, 9685386)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto h
	}
	if L == 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 0
	cM = Fn9646(m, L+8, 406314)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto F
	}
E:
	cS = Fn28845(m, f, E, L)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto h
	}
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < c2 {
		goto G
	}
	c3 = *I(p.Add(a, u(E)))
	c4 = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, c3, c4&2147483647)
	a = m.M
G:
	c5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < c5 {
		goto H
	}
	c6 = *I(p.Add(a, u(o)))
	c7 = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, c6, c7&2147483647)
	a = m.M
H:
	if cS != 0 {
		goto c
	}
	q = Fn28846(m, 24, 9685386)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 10836904
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4))) = ab
	*I(p.Add(a, v(u(q))+12)) = ab
	c9 = *I(p.Add(a, k[31]))
	*I(p.Add(a, v(u(q))+16)) = c9
	*I(p.Add(a, v(u(q))+8)) = q + 12
	F = Fn9646(m, b+64, 155499)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = Fn28845(m, f, F, q)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto I
	}
	dh = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < dh {
		goto J
	}
	di = *I(p.Add(a, u(F)))
	dj = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, di, dj&2147483647)
	a = m.M
J:
	if db != 0 {
		goto c
	}
	am = b + 105
	dk = Fn65654(m, base.I64_extend_i32_u(l9), am, -10)
	a = m.M
	U = b + 64
	if l8 != 0 {
		goto K
	}
	an = 1028407
L:
	dl = Fn9465(m, U, an)
	a = m.M
	dm = Fn9478(m, U)
	a = m.M
	dn = Fn9472(m, U+dm, am)
	a = m.M
	G = Fn9646(m, b+116, 406314)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	N = Fn28846(m, 20, 9685386)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto i
	}
	if N == 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 0
	dq = Fn9646(m, N+8, U)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto N
	}
M:
	dt = Fn28845(m, q, G, N)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto i
	}
	dz = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < dz {
		goto c
	}
	dA = *I(p.Add(a, u(G)))
	dB = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, dA, dB&2147483647)
	a = m.M
c:
	ao = 0
	if (l6^-1|Z)&1 != 0 {
		c = ao
		goto b
	}
	r = Fn28846(m, 24, 9685386)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if r == 0 {
		c = ao
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10836944
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 8))) = ax
	dD = *I(p.Add(a, k[31]))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4))) = dD
	H = Fn9646(m, b+64, 34398)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = Fn28845(m, l1, H, r)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto d
	}
	if dF != 0 {
		goto e
	}
	O = Fn28846(m, 16, 9685386)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto d
	}
	if O == 0 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 0
	*I(p.Add(a, u(O))) = 10035608
	el = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = el
O:
	dI = Fn36681(m, r, O)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto d
	}
	if dI != 0 {
		goto e
	}
	P = Fn28846(m, 16, 9685386)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto d
	}
	if P == 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 0
	*I(p.Add(a, u(P))) = 10035608
	em = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8))) = em
P:
	dL = Fn36681(m, r, P)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto d
	}
	if dL != 0 {
		goto e
	}
	Q = Fn28846(m, 16, 9685386)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto d
	}
	if Q == 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 0
	*I(p.Add(a, u(Q))) = 10035608
	en = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8))) = en
Q:
	dO = Fn36681(m, r, Q)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto d
	}
	if dO != 0 {
		goto e
	}
	R = Fn28846(m, 16, 9685386)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto d
	}
	if R == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 0
	*I(p.Add(a, u(R))) = 10035608
	eo = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8))) = eo
R:
	dR = Fn36681(m, r, R)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto d
	}
e:
	dX = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < dX {
		goto S
	}
	dY = *I(p.Add(a, u(H)))
	dZ = *I(p.Add(a, v(u(H))+8))
	Fn9018(m, dY, dZ&2147483647)
	a = m.M
S:
	c = 0
	goto b
f:
	aY = i(m.ExcTag)
	d4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aZ {
		goto T
	}
	a0 = *I(p.Add(a, u(t)))
	a1 = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(d4)
		m.ExcPending = 1
	}
	goto a
v:
	aV = i(m.ExcTag)
	d3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, K)
	a = m.M
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(d3)
		m.ExcPending = 1
	}
	goto f
x:
	C = Fn28846(m, 24, 9685386)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if C == 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 10836944
	aw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 8))) = aw
	cm = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4))) = cm
	n = Fn9646(m, b+64, 144971)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn28845(m, l1, n, C)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto n
	}
	if co != 0 {
		goto U
	}
	cq = Fn36683(m, l0, C, l3, l4, l5, l6)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto n
	}
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cz {
		goto V
	}
	cA = *I(p.Add(a, u(n)))
	cB = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
V:
	if cq == 0 {
		goto l
	}
	c = e
	goto b
y:
	B = Fn28846(m, 24, 9685386)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if B == 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = 10836944
	av = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 8))) = av
	b5 = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4))) = b5
	l = Fn9646(m, b+64, 144971)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn28845(m, l1, l, B)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto o
	}
	if b7 != 0 {
		goto W
	}
	b9 = Fn36682(m, l0, B, l3, l4, l5, l6)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto o
	}
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ci {
		goto X
	}
	cj = *I(p.Add(a, u(l)))
	ck = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
X:
	if b9 == 0 {
		goto l
	}
	c = e
	goto b
z:
	ai = *I(p.Add(a, u(l0)))
	aj = ai + 4
	bD = *I(p.Add(a, v(u(l0))+4))
	if u(bD) < u(aj) {
		goto Y
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(l0))) = aj
	if ak != 0 {
		goto Z
	}
Y:
	*I(p.Add(a, v(u(b))+16)) = l4
	Fn52178(m, 3037, 0, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = e
	goto b
A:
	af = *I(p.Add(a, u(l0)))
	ag = af + 4
	bj = *I(p.Add(a, v(u(l0))+4))
	if u(ag) <= u(bj) {
		goto aa
	}
	*I(p.Add(a, v(u(b))+48)) = l4
	Fn52178(m, 3037, 0, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = e
	goto b
B:
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bg {
		goto ab
	}
	bh = *I(p.Add(a, u(g)))
	bi = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
ab:
	c = e
	goto b
k:
	bc = i(m.ExcTag)
	d5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bd {
		goto ac
	}
	be = *I(p.Add(a, u(g)))
	bf = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, be, bf&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(d5)
		m.ExcPending = 1
	}
	goto a
aa:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(l0))) = ag
	x = Fn28846(m, 24, 9685386)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if x == 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 10836944
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 8))) = aq
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4))) = bm
	y = Fn9646(m, b+64, 156202)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn28845(m, l1, y, x)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto ad
	}
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bu {
		goto ae
	}
	bv = *I(p.Add(a, u(y)))
	bw = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
ae:
	if bo != 0 {
		c = e
		goto b
	}
	W = ah
af:
	if W == 0 {
		Z = base.B2i32(ah == 0)
		goto m
	}
	ar = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = ar
	as = 9218868437227405311
	*J(p.Add(a, v(u(b))+64)) = as
	*J(p.Add(a, v(u(b))+72)) = as
	*J(p.Add(a, v(u(b))+80)) = ar
	h = Fn28846(m, 24, 9685386)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if h == 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10836904
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = X
	*I(p.Add(a, v(u(h))+12)) = X
	by = *I(p.Add(a, k[31]))
	*I(p.Add(a, v(u(h))+16)) = by
	*I(p.Add(a, v(u(h))+8)) = h + 12
	bz = Fn36681(m, x, h)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		c = e
		goto b
	}
	bB = Fn36677(m, l0, h, 0, b+64, l4, l5, l6, l7, l8, l9, ac)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		c = e
		goto b
	}
	if l6 == 0 {
		goto p
	}
	ay = *D(p.Add(a, v(u(b))+64))
	eh = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_lt(ay, eh) == 0 {
		goto ag
	}
	*D(p.Add(a, u(l3))) = ay
ag:
	az = *D(p.Add(a, v(u(b))+80))
	ei = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	if base.F64_gt(az, ei) == 0 {
		goto ah
	}
	*D(p.Add(a, v(u(l3))+16)) = az
ah:
	aA = *D(p.Add(a, v(u(b))+72))
	ej = *D(p.Add(a, v(u(l3))+8))
	if base.F64_lt(aA, ej) == 0 {
		goto ai
	}
	*D(p.Add(a, v(u(l3))+8)) = aA
ai:
	aB = *D(p.Add(a, v(u(b))+88))
	ek = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	if base.F64_gt(aB, ek) == 0 {
		goto p
	}
	*D(p.Add(a, v(u(l3))+24)) = aB
p:
	W = W + -1
	goto af
ad:
	bq = i(m.ExcTag)
	d6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < br {
		goto aj
	}
	bs = *I(p.Add(a, u(y)))
	bt = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
aj:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(d6)
		m.ExcPending = 1
	}
	goto a
Z:
	z = Fn28846(m, 24, 9685386)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if z == 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10836944
	at = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 8))) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 8))) = at
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4))) = bG
	A = Fn9646(m, b+64, 144971)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn28845(m, l1, A, z)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto ak
	}
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bO {
		goto al
	}
	bP = *I(p.Add(a, u(A)))
	bQ = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
al:
	if bI != 0 {
		c = e
		goto b
	}
	Y = ak
am:
	if Y == 0 {
		Z = 0
		goto m
	}
	bR = *I(p.Add(a, u(l0)))
	al = bR + 5
	bS = *I(p.Add(a, v(u(l0))+4))
	if u(al) <= u(bS) {
		goto an
	}
	*I(p.Add(a, v(u(b))+32)) = l4
	Fn52178(m, 3037, 0, b+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c = e
	goto b
ak:
	bK = i(m.ExcTag)
	d7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bL {
		goto ao
	}
	bM = *I(p.Add(a, u(A)))
	bN = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(d7)
		m.ExcPending = 1
	}
	goto a
an:
	*I(p.Add(a, u(l0))) = al
	s = Fn28846(m, 24, 9685386)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if s == 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 10836944
	au = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 8))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 8))) = au
	bV = *I(p.Add(a, k[31]))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4))) = bV
	bW = Fn36681(m, z, s)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		c = e
		goto b
	}
	switch T + -4 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
	}
j:
	Y = Y + -1
	goto am
aq:
	b2 = Fn36683(m, l0, s, l3, l4, l5, l6)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		c = e
		goto b
	}
	goto j
ar:
	b0 = Fn36682(m, l0, s, l3, l4, l5, l6)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto j
	}
	c = e
	goto b
ap:
	bY = Fn36680(m, l0, s, l3, l4, l5, l6)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto j
	}
	c = e
	goto b
W:
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < cf {
		goto as
	}
	cg = *I(p.Add(a, u(l)))
	ch = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
as:
	c = e
	goto b
o:
	cb = i(m.ExcTag)
	d8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < cc {
		goto at
	}
	cd = *I(p.Add(a, u(l)))
	ce = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
at:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(d8)
		m.ExcPending = 1
	}
	goto a
U:
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cw {
		goto au
	}
	cx = *I(p.Add(a, u(n)))
	cy = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
au:
	c = e
	goto b
n:
	cs = i(m.ExcTag)
	d9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ct {
		goto av
	}
	cu = *I(p.Add(a, u(n)))
	cv = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
av:
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(d9)
		m.ExcPending = 1
	}
	goto a
g:
	cY = i(m.ExcTag)
	ec = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cZ {
		goto aw
	}
	c0 = *I(p.Add(a, u(o)))
	c1 = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, c0, c1&2147483647)
	a = m.M
aw:
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(ec)
		m.ExcPending = 1
	}
	goto a
h:
	cU = i(m.ExcTag)
	eb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cV = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < cV {
		goto ax
	}
	cW = *I(p.Add(a, u(E)))
	cX = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, cW, cX&2147483647)
	a = m.M
ax:
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(eb)
		m.ExcPending = 1
	}
	goto g
D:
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cP {
		goto ay
	}
	cQ = *I(p.Add(a, u(o)))
	cR = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, cQ, cR&2147483647)
	a = m.M
ay:
	goto c
F:
	cO = i(m.ExcTag)
	ea = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, L)
	a = m.M
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(ea)
		m.ExcPending = 1
	}
	goto h
I:
	dd = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	de = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < de {
		goto az
	}
	df = *I(p.Add(a, u(F)))
	dg = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, df, dg&2147483647)
	a = m.M
az:
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	goto a
K:
	an = 1028525
	goto L
i:
	dv = i(m.ExcTag)
	ef = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < dw {
		goto aA
	}
	dx = *I(p.Add(a, u(G)))
	dy = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, dx, dy&2147483647)
	a = m.M
aA:
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(ef)
		m.ExcPending = 1
	}
	goto a
N:
	ds = i(m.ExcTag)
	ee = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, N)
	a = m.M
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(ee)
		m.ExcPending = 1
	}
	goto i
d:
	dT = i(m.ExcTag)
	eg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dU = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < dU {
		goto aB
	}
	dV = *I(p.Add(a, u(H)))
	dW = *I(p.Add(a, v(u(H))+8))
	Fn9018(m, dV, dW&2147483647)
	a = m.M
aB:
	{
		m.ExcTag = u(dT)
		m.ExcVals[0] = v(eg)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn39765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bZ, c, e, b0, b1, b2, b3, b4, b5, b6, aF, aG, b7, b8, b9, ao i
	var Y, ca, cb, f, aH, cc, aI, aJ, cd, aK, aL, ce, aM, cf, cg, E i
	var ch, ci, cj, ck, Z, cl, cm, g, cn, co, cp, cq, cr, cs, F, ct i
	var cu, cv, cw, cx, cy, cz, aN, cA, cB, cC, cD, cE, cF, aO, aP, cG i
	var cH, cI, ap, aa, cJ, cK, k, aQ, cL, aR, aS, cM, aT, aU, cN, aV i
	var cO, cP, G, cQ, cR, cS, cT, ab, cU, cV, l, cW, cX, cY, cZ, c0 i
	var c1, K, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, aW i
	var aX, df, dg, dh, aq, ac, di, dj, n, aY, dk, aZ, a0, dl, a1, a2 i
	var dm, a3, dn, do, L, dp, dq, dr, ds, ad, dt, du, o, dv, dw, dx i
	var dy, dz, dA, N, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM i
	var dN, a4, a5, dO, dP, dQ, ar, ae, dR, dS, q, a6, dT, a7, a8, dU i
	var a9, ba, dV, bb, dW, dX, O, dY, dZ, d0, d1, af, d2, d3, r, d4 i
	var d5, d6, d7, d8, d9, P, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej i
	var ek, el, em, bc, bd, en, eo, ep, as, ag, eq, er, s, be, es, bf i
	var bg, et, bh, bi, eu, bj, ev, ew, Q, ex, ey, ez, eA, ah, eB, eC i
	var t, eD, eE, eF, eG, eH, eI, R, eJ, eK, eL, eM, eN, eO, eP, eQ i
	var eR, eS, eT, eU, eV, bk, bl, eW, eX, eY, at, ai, eZ, e0, w, bm i
	var e1, bn, bo, e2, bp, bq, e3, br, e4, e5, S, e6, e7, e8, e9, aj i
	var fa, fb, x, fc, fd, fe, ff, fg, fh, T, fi, fj, fk, fl, fm, fn i
	var fo, fp, fq, fr, fs, ft, fu, bs, bt, fv, fw, fx, au, ak, fy, fz i
	var y, bu, fA, bv, bw, fB, bx, by, fC, bz, fD, fE, U, fF, fG, fH i
	var fI, al, fJ, fK, z, fL, fM, fN, fO, fP, fQ, V, fR, fS, fT, fU i
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, bA, bB, f4, f5, f6, av, am i
	var f7, f8, A, bC, f9, bD, bE, ga, bF, bG, gb, bH, gc, gd, W, ge i
	var gf, gg, gh, an, gi, gj, C, gk, gl, gm, gn, gp, gq, X, gr, gs i
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI i
	var gJ, gK, gL, gM, gN, gO, gP, gQ, bI, gR, gS, gT, gU, gV, gW, gX i
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, aw, g9, ha, hb i
	var ax, bJ, bK, hc, hd, ay, bL, bM, he, hf, az, bN, bO, hg, hh, aA j
	var bP, bQ, hi, hj, aB, bR, bS, hk, hl, aC, bT, bU, hm, hn, aD, bV j
	var bW, ho, hp, aE, bX, bY, hq, hr, hs j
	var ht d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cv, cy, c4, c7, c9, dD, dG, dI, ec, ef, eh, eL, eO, eQ, fk, fn
	_, _, _, _, _, _, _, _ = fp, fT, fW, fY, gt, gw, gy, gA
	bZ = m.G0
	c = bZ - 160
	m.G0 = c
	e = Fn30655(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 36, 4)))
	switch b2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	default:
	}
	aN = Fn9036(m, 4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = 9706668
	Fn9040(m, aN, 9706680, 3542)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
l:
	g9 = *I(p.Add(a, u(e)))
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(g9)), 4, 4)))
	m.T0[ha].(func(*base.Module, i))(m, e)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto b
	}
	m.G0 = c + 160
	return aw
a:
	g5 = i(m.ExcTag)
	hs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto E
	}
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g7 = *I(p.Add(a, base.MemoryEA(m, v(u(g6)), 4, 4)))
	m.T0[g7].(func(*base.Module, i))(m, e)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto b
	}
E:
	{
		m.ExcTag = u(g5)
		m.ExcVals[0] = v(hs)
		m.ExcPending = 1
	}
	goto b
c:
	gC = *I(p.Add(a, u(e)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(gC)), 24, 4)))
	gE = m.T0[gD].(func(*base.Module, i) i)(m, e)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE == 0 {
		goto F
	}
	gG = *I(p.Add(a, v(u(l0))+8))
	ht = *D(p.Add(a, base.MemoryEA(m, v(u(gG)), 24, 8)))
	if base.F64_lt(ht, d(0)) == 0 {
		goto m
	}
	gH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(gH)), 12, 4)))
	gJ = m.T0[gI].(func(*base.Module, i) i)(m, l1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ == 3 {
		goto G
	}
	gL = *I(p.Add(a, u(l1)))
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(gL)), 12, 4)))
	gN = m.T0[gM].(func(*base.Module, i) i)(m, l1)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN != 6 {
		goto m
	}
G:
	gP = Fn30678(m)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	aw = gP
	goto l
H:
	gA = Fn39775(m, c+16)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto c
w:
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(f0)), 52, 4)))
	m.T0[f1].(func(*base.Module, i))(m, e)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto b
	}
	aE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aE
	f3 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))) = h(f3)
	*I(p.Add(a, v(u(c))+40)) = -1
	bA = 48
	base.MemoryFill(m, c+bA, i(0), bA)
	bX = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bX
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bX
	bY = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = bY
	*J(p.Add(a, v(u(c))+120)) = bY
	*I(p.Add(a, v(u(c))+128)) = c + 132
	hq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = hq
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = c + 15
	bB = 16
	Fn39766(m, l1, c+bB, l0+bB, l0+48)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto d
	}
	Fn39767(m, c+16)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto d
	}
	Fn39768(m, c+16)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto d
	}
	av = c + 16
	am = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	f7 = *I(p.Add(a, v(u(av))+16))
	f8 = *I(p.Add(a, v(u(av))+12))
	A = f8
I:
	if A == f7 {
		goto J
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(A+48)), 0, 4)))
	f9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+268)), 0, 1))))
	if f9 != 1 {
		goto K
	}
	bD = 28
	bE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(am+bC*bD)), 25, 1))) = b(bE)
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(A+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(am+ga*bD)), 25, 1))) = b(bE)
L:
	A = A + 280
	goto I
x:
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(fr)), 52, 4)))
	m.T0[fs].(func(*base.Module, i))(m, e)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto b
	}
	aD = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aD
	fu = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))) = h(fu)
	*I(p.Add(a, v(u(c))+40)) = -1
	bs = 48
	base.MemoryFill(m, c+bs, i(0), bs)
	bV = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bV
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bV
	bW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = bW
	*J(p.Add(a, v(u(c))+120)) = bW
	*I(p.Add(a, v(u(c))+128)) = c + 132
	ho = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ho
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = c + 15
	bt = 16
	Fn39766(m, l1, c+bt, l0+bt, l0+48)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto e
	}
	Fn39767(m, c+16)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto e
	}
	Fn39768(m, c+16)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto e
	}
	au = c + 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	fy = *I(p.Add(a, v(u(au))+16))
	fz = *I(p.Add(a, v(u(au))+12))
	y = fz
M:
	if y == fy {
		goto N
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(y+48)), 0, 4)))
	fA = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+268)), 0, 1))))
	if fA != 1 {
		goto O
	}
	bv = 28
	bw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+bu*bv)), 25, 1))) = b(bw)
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(y+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+fB*bv)), 25, 1))) = b(bw)
P:
	y = y + 280
	goto M
y:
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(eS)), 52, 4)))
	m.T0[eT].(func(*base.Module, i))(m, e)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto b
	}
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aC
	eV = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))) = h(eV)
	*I(p.Add(a, v(u(c))+40)) = -1
	bk = 48
	base.MemoryFill(m, c+bk, i(0), bk)
	bT = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bT
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bT
	bU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = bU
	*J(p.Add(a, v(u(c))+120)) = bU
	*I(p.Add(a, v(u(c))+128)) = c + 132
	hm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = hm
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = c + 15
	bl = 16
	Fn39766(m, l1, c+bl, l0+bl, l0+48)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto f
	}
	Fn39767(m, c+16)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto f
	}
	Fn39768(m, c+16)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto f
	}
	at = c + 16
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 32, 4)))
	eZ = *I(p.Add(a, v(u(at))+16))
	e0 = *I(p.Add(a, v(u(at))+12))
	w = e0
Q:
	if w == eZ {
		goto R
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(w+48)), 0, 4)))
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+268)), 0, 1))))
	if e1 != 1 {
		goto S
	}
	bn = 28
	bo = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+bm*bn)), 25, 1))) = b(bo)
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(w+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+e2*bn)), 25, 1))) = b(bo)
T:
	w = w + 280
	goto Q
z:
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 52, 4)))
	m.T0[ek].(func(*base.Module, i))(m, e)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	aB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aB
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aB
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aB
	em = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))) = h(em)
	*I(p.Add(a, v(u(c))+40)) = -1
	bc = 48
	base.MemoryFill(m, c+bc, i(0), bc)
	bR = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bR
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bR
	bS = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = bS
	*J(p.Add(a, v(u(c))+120)) = bS
	*I(p.Add(a, v(u(c))+128)) = c + 132
	hk = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = hk
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = c + 15
	bd = 16
	Fn39776(m, l1, c+bd, l0+bd)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto g
	}
	Fn39767(m, c+16)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto g
	}
	Fn39768(m, c+16)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto g
	}
	as = c + 16
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	eq = *I(p.Add(a, v(u(as))+16))
	er = *I(p.Add(a, v(u(as))+12))
	s = er
U:
	if s == eq {
		goto V
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(s+48)), 0, 4)))
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+268)), 0, 1))))
	if es != 1 {
		goto W
	}
	bf = 28
	bg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+be*bf)), 25, 1))) = b(bg)
	et = *I(p.Add(a, base.MemoryEA(m, v(u(s+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+et*bf)), 25, 1))) = b(bg)
X:
	s = s + 280
	goto U
A:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 52, 4)))
	m.T0[dL].(func(*base.Module, i))(m, e)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	aA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aA
	dN = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))) = h(dN)
	*I(p.Add(a, v(u(c))+40)) = -1
	a4 = 48
	base.MemoryFill(m, c+a4, i(0), a4)
	bP = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bP
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bP
	bQ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = bQ
	*J(p.Add(a, v(u(c))+120)) = bQ
	*I(p.Add(a, v(u(c))+128)) = c + 132
	hi = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = hi
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = c + 15
	a5 = 16
	Fn39776(m, l1, c+a5, l0+a5)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto h
	}
	Fn39767(m, c+16)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto h
	}
	Fn39768(m, c+16)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto h
	}
	ar = c + 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	dR = *I(p.Add(a, v(u(ar))+16))
	dS = *I(p.Add(a, v(u(ar))+12))
	q = dS
Y:
	if q == dR {
		goto Z
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(q+48)), 0, 4)))
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+268)), 0, 1))))
	if dT != 1 {
		goto aa
	}
	a7 = 28
	a8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+a6*a7)), 25, 1))) = b(a8)
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(q+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+dU*a7)), 25, 1))) = b(a8)
ab:
	q = q + 280
	goto Y
B:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 52, 4)))
	m.T0[dc].(func(*base.Module, i))(m, e)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	az = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = az
	de = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))) = h(de)
	*I(p.Add(a, v(u(c))+40)) = -1
	aW = 48
	base.MemoryFill(m, c+aW, i(0), aW)
	bN = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bN
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bN
	bO = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = bO
	*J(p.Add(a, v(u(c))+120)) = bO
	*I(p.Add(a, v(u(c))+128)) = c + 132
	hg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = hg
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = c + 15
	aX = 16
	Fn39776(m, l1, c+aX, l0+aX)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto i
	}
	Fn39767(m, c+16)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto i
	}
	Fn39768(m, c+16)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto i
	}
	aq = c + 16
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	di = *I(p.Add(a, v(u(aq))+16))
	dj = *I(p.Add(a, v(u(aq))+12))
	n = dj
ac:
	if n == di {
		goto ad
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n+48)), 0, 4)))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+268)), 0, 1))))
	if dk != 1 {
		goto ae
	}
	aZ = 28
	a0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+aY*aZ)), 25, 1))) = b(a0)
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+dl*aZ)), 25, 1))) = b(a0)
af:
	n = n + 280
	goto ac
C:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 52, 4)))
	m.T0[cD].(func(*base.Module, i))(m, e)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ay
	cF = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))) = h(cF)
	*I(p.Add(a, v(u(c))+40)) = -1
	aO = 48
	base.MemoryFill(m, c+aO, i(0), aO)
	bL = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bL
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bL
	bM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = bM
	*J(p.Add(a, v(u(c))+120)) = bM
	*I(p.Add(a, v(u(c))+128)) = c + 132
	he = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = he
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = c + 15
	aP = 16
	Fn39776(m, l1, c+aP, l0+aP)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto j
	}
	Fn39767(m, c+16)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto j
	}
	Fn39768(m, c+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto j
	}
	ap = c + 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	cJ = *I(p.Add(a, v(u(ap))+16))
	cK = *I(p.Add(a, v(u(ap))+12))
	k = cK
ag:
	if k == cJ {
		goto ah
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(k+48)), 0, 4)))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+268)), 0, 1))))
	if cL != 1 {
		goto ai
	}
	aR = 28
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+aQ*aR)), 25, 1))) = b(aS)
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(k+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+cM*aR)), 25, 1))) = b(aS)
aj:
	k = k + 280
	goto ag
v:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 52, 4)))
	m.T0[b4].(func(*base.Module, i))(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ax
	b6 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))) = h(b6)
	*I(p.Add(a, v(u(c))+40)) = -1
	aF = 48
	base.MemoryFill(m, c+aF, i(0), aF)
	bJ = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bJ
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bJ
	bK = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = bK
	*J(p.Add(a, v(u(c))+120)) = bK
	*I(p.Add(a, v(u(c))+128)) = c + 132
	hc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = hc
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = c + 15
	aG = 16
	Fn39766(m, l1, c+aG, l0+aG, l0+48)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto k
	}
	Fn39767(m, c+16)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto k
	}
	Fn39768(m, c+16)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto k
	}
	ao = c + 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 32, 4)))
	ca = *I(p.Add(a, v(u(ao))+16))
	cb = *I(p.Add(a, v(u(ao))+12))
	f = cb
ak:
	if f == ca {
		goto al
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if cc != 1 {
		goto am
	}
	aI = 28
	aJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+aH*aI)), 25, 1))) = b(aJ)
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+cd*aI)), 25, 1))) = b(aJ)
an:
	f = f + 280
	goto ak
k:
	cx = i(m.ExcTag)
	hd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cy = Fn39775(m, c+16)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(hd)
		m.ExcPending = 1
	}
	goto a
al:
	aM = c + 16
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 4)))
	cg = *I(p.Add(a, v(u(aM))+12))
	E = cg
ao:
	if E == cf {
		goto ap
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+268)), 0, 1))))
	if ch != 0 {
		goto aq
	}
	ci = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E+36)), 0, 1))) = b(ci)
aq:
	E = E + 280
	goto ao
am:
	aK = 28
	aL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+aH*aK)), 26, 1))) = b(aL)
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+ce*aK)), 26, 1))) = b(aL)
	goto an
ap:
	Fn39771(m, c+16)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto k
	}
	Fn39772(m, c+16)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto k
	}
	Z = c + 16
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	cm = *I(p.Add(a, v(u(Z))+32))
	g = cm
ar:
	if g != cl {
		goto as
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 72, 4)))
	co = *I(p.Add(a, v(u(Z))+68))
	F = co
at:
	if F != cn {
		ct = *I(p.Add(a, base.MemoryEA(m, v(u(F+4)), 0, 4)))
		cu = *I(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 4)))
		Fn31897(m, ct, cu)
		a = m.M
		F = F + 24
		goto at
	}
	cv = Fn39774(m, c+16, e)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto k
	}
	goto H
as:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if cp != 0 {
		goto n
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if cq&1 != 0 {
		goto n
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, cr, cs)
	a = m.M
n:
	g = g + 28
	goto ar
au:
	c9 = Fn39775(m, c+16)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
j:
	c6 = i(m.ExcTag)
	hf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c7 = Fn39775(m, c+16)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(hf)
		m.ExcPending = 1
	}
	goto a
ah:
	aV = c + 16
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 16, 4)))
	cP = *I(p.Add(a, v(u(aV))+12))
	G = cP
av:
	if G == cO {
		goto aw
	}
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+268)), 0, 1))))
	if cQ != 0 {
		goto ax
	}
	cR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G+36)), 0, 1))) = b(cR)
ax:
	G = G + 280
	goto av
ai:
	aT = 28
	aU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+aQ*aT)), 26, 1))) = b(aU)
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(k+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+cN*aT)), 26, 1))) = b(aU)
	goto aj
aw:
	Fn39771(m, c+16)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto j
	}
	Fn39772(m, c+16)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto j
	}
	ab = c + 16
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 36, 4)))
	cV = *I(p.Add(a, v(u(ab))+32))
	l = cV
ay:
	if l != cU {
		goto az
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 72, 4)))
	cX = *I(p.Add(a, v(u(ab))+68))
	K = cX
aA:
	if K != cW {
		c2 = *I(p.Add(a, base.MemoryEA(m, v(u(K+4)), 0, 4)))
		c3 = *I(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 4)))
		Fn31897(m, c2, c3)
		a = m.M
		K = K + 24
		goto aA
	}
	c4 = Fn39774(m, c+16, e)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto j
	}
	goto au
az:
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+26)), 0, 1))))
	if cY != 0 {
		goto o
	}
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+25)), 0, 1))))
	if cZ&1 != 0 {
		goto o
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	Fn31897(m, c0, c1)
	a = m.M
o:
	l = l + 28
	goto ay
aB:
	dI = Fn39775(m, c+16)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto c
i:
	dF = i(m.ExcTag)
	hh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dG = Fn39775(m, c+16)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	{
		m.ExcTag = u(dF)
		m.ExcVals[0] = v(hh)
		m.ExcPending = 1
	}
	goto a
ad:
	a3 = c + 16
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 4)))
	do = *I(p.Add(a, v(u(a3))+12))
	L = do
aC:
	if L == dn {
		goto aD
	}
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+268)), 0, 1))))
	if dp != 0 {
		goto aE
	}
	dq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(L+36)), 0, 1))) = b(dq)
aE:
	L = L + 280
	goto aC
ae:
	a1 = 28
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+aY*a1)), 26, 1))) = b(a2)
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+dm*a1)), 26, 1))) = b(a2)
	goto af
aD:
	Fn39771(m, c+16)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto i
	}
	Fn39772(m, c+16)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto i
	}
	ad = c + 16
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 36, 4)))
	du = *I(p.Add(a, v(u(ad))+32))
	o = du
aF:
	if o != dt {
		goto aG
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 72, 4)))
	dw = *I(p.Add(a, v(u(ad))+68))
	N = dw
aH:
	if N != dv {
		dB = *I(p.Add(a, base.MemoryEA(m, v(u(N+4)), 0, 4)))
		dC = *I(p.Add(a, base.MemoryEA(m, v(u(N+8)), 0, 4)))
		Fn31897(m, dB, dC)
		a = m.M
		N = N + 24
		goto aH
	}
	dD = Fn39774(m, c+16, e)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto i
	}
	goto aB
aG:
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+26)), 0, 1))))
	if dx != 0 {
		goto p
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+25)), 0, 1))))
	if dy&1 != 0 {
		goto p
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	Fn31897(m, dz, dA)
	a = m.M
p:
	o = o + 28
	goto aF
aI:
	eh = Fn39775(m, c+16)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto c
h:
	ee = i(m.ExcTag)
	hj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ef = Fn39775(m, c+16)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	{
		m.ExcTag = u(ee)
		m.ExcVals[0] = v(hj)
		m.ExcPending = 1
	}
	goto a
Z:
	bb = c + 16
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 4)))
	dX = *I(p.Add(a, v(u(bb))+12))
	O = dX
aJ:
	if O == dW {
		goto aK
	}
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+268)), 0, 1))))
	if dY != 0 {
		goto aL
	}
	dZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O+36)), 0, 1))) = b(dZ)
aL:
	O = O + 280
	goto aJ
aa:
	a9 = 28
	ba = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+a6*a9)), 26, 1))) = b(ba)
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(q+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+dV*a9)), 26, 1))) = b(ba)
	goto ab
aK:
	Fn39771(m, c+16)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto h
	}
	Fn39772(m, c+16)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto h
	}
	af = c + 16
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 36, 4)))
	d3 = *I(p.Add(a, v(u(af))+32))
	r = d3
aM:
	if r != d2 {
		goto aN
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 72, 4)))
	d5 = *I(p.Add(a, v(u(af))+68))
	P = d5
aO:
	if P != d4 {
		ea = *I(p.Add(a, base.MemoryEA(m, v(u(P+4)), 0, 4)))
		eb = *I(p.Add(a, base.MemoryEA(m, v(u(P+8)), 0, 4)))
		Fn31897(m, ea, eb)
		a = m.M
		P = P + 24
		goto aO
	}
	ec = Fn39774(m, c+16, e)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto h
	}
	goto aI
aN:
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+26)), 0, 1))))
	if d6 != 0 {
		goto q
	}
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+25)), 0, 1))))
	if d7&1 != 0 {
		goto q
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4)))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
	Fn31897(m, d8, d9)
	a = m.M
q:
	r = r + 28
	goto aM
aP:
	eQ = Fn39775(m, c+16)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto c
g:
	eN = i(m.ExcTag)
	hl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eO = Fn39775(m, c+16)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	{
		m.ExcTag = u(eN)
		m.ExcVals[0] = v(hl)
		m.ExcPending = 1
	}
	goto a
V:
	bj = c + 16
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 16, 4)))
	ew = *I(p.Add(a, v(u(bj))+12))
	Q = ew
aQ:
	if Q == ev {
		goto aR
	}
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+268)), 0, 1))))
	if ex != 0 {
		goto aS
	}
	ey = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+36)), 0, 1))) = b(ey)
aS:
	Q = Q + 280
	goto aQ
W:
	bh = 28
	bi = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+be*bh)), 26, 1))) = b(bi)
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(s+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+eu*bh)), 26, 1))) = b(bi)
	goto X
aR:
	Fn39771(m, c+16)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto g
	}
	Fn39772(m, c+16)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto g
	}
	ah = c + 16
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 36, 4)))
	eC = *I(p.Add(a, v(u(ah))+32))
	t = eC
aT:
	if t != eB {
		goto aU
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 72, 4)))
	eE = *I(p.Add(a, v(u(ah))+68))
	R = eE
aV:
	if R != eD {
		eJ = *I(p.Add(a, base.MemoryEA(m, v(u(R+4)), 0, 4)))
		eK = *I(p.Add(a, base.MemoryEA(m, v(u(R+8)), 0, 4)))
		Fn31897(m, eJ, eK)
		a = m.M
		R = R + 24
		goto aV
	}
	eL = Fn39774(m, c+16, e)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto g
	}
	goto aP
aU:
	eF = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+26)), 0, 1))))
	if eF != 0 {
		goto r
	}
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+25)), 0, 1))))
	if eG&1 != 0 {
		goto r
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 4)))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 4)))
	Fn31897(m, eH, eI)
	a = m.M
r:
	t = t + 28
	goto aT
aW:
	fp = Fn39775(m, c+16)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto c
f:
	fm = i(m.ExcTag)
	hn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fn = Fn39775(m, c+16)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	{
		m.ExcTag = u(fm)
		m.ExcVals[0] = v(hn)
		m.ExcPending = 1
	}
	goto a
R:
	br = c + 16
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 16, 4)))
	e5 = *I(p.Add(a, v(u(br))+12))
	S = e5
aX:
	if S == e4 {
		goto aY
	}
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+268)), 0, 1))))
	if e6 != 0 {
		goto aZ
	}
	e7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S+36)), 0, 1))) = b(e7)
aZ:
	S = S + 280
	goto aX
S:
	bp = 28
	bq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+bm*bp)), 26, 1))) = b(bq)
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(w+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+e3*bp)), 26, 1))) = b(bq)
	goto T
aY:
	Fn39771(m, c+16)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto f
	}
	Fn39772(m, c+16)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto f
	}
	aj = c + 16
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 36, 4)))
	fb = *I(p.Add(a, v(u(aj))+32))
	x = fb
a0:
	if x != fa {
		goto a1
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 72, 4)))
	fd = *I(p.Add(a, v(u(aj))+68))
	T = fd
a2:
	if T != fc {
		fi = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
		fj = *I(p.Add(a, base.MemoryEA(m, v(u(T+8)), 0, 4)))
		Fn31897(m, fi, fj)
		a = m.M
		T = T + 24
		goto a2
	}
	fk = Fn39774(m, c+16, e)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto f
	}
	goto aW
a1:
	fe = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+26)), 0, 1))))
	if fe != 0 {
		goto s
	}
	ff = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+25)), 0, 1))))
	if ff&1 != 0 {
		goto s
	}
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(x+4)), 0, 4)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 4)))
	Fn31897(m, fg, fh)
	a = m.M
s:
	x = x + 28
	goto a0
a3:
	fY = Fn39775(m, c+16)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto c
e:
	fV = i(m.ExcTag)
	hp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fW = Fn39775(m, c+16)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	{
		m.ExcTag = u(fV)
		m.ExcVals[0] = v(hp)
		m.ExcPending = 1
	}
	goto a
N:
	bz = c + 16
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 16, 4)))
	fE = *I(p.Add(a, v(u(bz))+12))
	U = fE
a4:
	if U == fD {
		goto a5
	}
	fF = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+268)), 0, 1))))
	if fF != 0 {
		goto a6
	}
	fG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U+36)), 0, 1))) = b(fG)
a6:
	U = U + 280
	goto a4
O:
	bx = 28
	by = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+bu*bx)), 26, 1))) = b(by)
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(y+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+fC*bx)), 26, 1))) = b(by)
	goto P
a5:
	Fn39771(m, c+16)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto e
	}
	Fn39772(m, c+16)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto e
	}
	al = c + 16
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 36, 4)))
	fK = *I(p.Add(a, v(u(al))+32))
	z = fK
a7:
	if z != fJ {
		goto a8
	}
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 72, 4)))
	fM = *I(p.Add(a, v(u(al))+68))
	V = fM
a9:
	if V != fL {
		fR = *I(p.Add(a, base.MemoryEA(m, v(u(V+4)), 0, 4)))
		fS = *I(p.Add(a, base.MemoryEA(m, v(u(V+8)), 0, 4)))
		Fn31897(m, fR, fS)
		a = m.M
		V = V + 24
		goto a9
	}
	fT = Fn39774(m, c+16, e)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto e
	}
	goto a3
a8:
	fN = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+26)), 0, 1))))
	if fN != 0 {
		goto t
	}
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+25)), 0, 1))))
	if fO&1 != 0 {
		goto t
	}
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(z+4)), 0, 4)))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 4)))
	Fn31897(m, fP, fQ)
	a = m.M
t:
	z = z + 28
	goto a7
ba:
	gy = Fn39775(m, c+16)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto c
d:
	gv = i(m.ExcTag)
	hr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gw = Fn39775(m, c+16)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	{
		m.ExcTag = u(gv)
		m.ExcVals[0] = v(hr)
		m.ExcPending = 1
	}
	goto a
J:
	bH = c + 16
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 16, 4)))
	gd = *I(p.Add(a, v(u(bH))+12))
	W = gd
bb:
	if W == gc {
		goto bc
	}
	ge = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+268)), 0, 1))))
	if ge != 0 {
		goto bd
	}
	gf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(W+36)), 0, 1))) = b(gf)
bd:
	W = W + 280
	goto bb
K:
	bF = 28
	bG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(am+bC*bF)), 26, 1))) = b(bG)
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(A+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(am+gb*bF)), 26, 1))) = b(bG)
	goto L
bc:
	Fn39771(m, c+16)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto d
	}
	Fn39772(m, c+16)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto d
	}
	an = c + 16
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 36, 4)))
	gj = *I(p.Add(a, v(u(an))+32))
	C = gj
be:
	if C != gi {
		goto bf
	}
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 72, 4)))
	gl = *I(p.Add(a, v(u(an))+68))
	X = gl
bg:
	if X != gk {
		gr = *I(p.Add(a, base.MemoryEA(m, v(u(X+4)), 0, 4)))
		gs = *I(p.Add(a, base.MemoryEA(m, v(u(X+8)), 0, 4)))
		Fn31897(m, gr, gs)
		a = m.M
		X = X + 24
		goto bg
	}
	gt = Fn39774(m, c+16, e)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto d
	}
	goto ba
bf:
	gm = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+26)), 0, 1))))
	if gm != 0 {
		goto u
	}
	gn = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+25)), 0, 1))))
	if gn&1 != 0 {
		goto u
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(C+4)), 0, 4)))
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 4)))
	Fn31897(m, gp, gq)
	a = m.M
u:
	C = C + 28
	goto be
F:
	gT = *I(p.Add(a, u(e)))
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(gT)), 44, 4)))
	gV = m.T0[gU].(func(*base.Module, i) i)(m, e)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if gV != 1 {
		goto bh
	}
	gX = *I(p.Add(a, u(e)))
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(gX)), 64, 4)))
	gZ = m.T0[gY].(func(*base.Module, i, i) i)(m, e, 0)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = Fn39777(m, gZ)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	aw = g1
	goto l
m:
	bI = Fn9036(m, 4)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4))) = 10889880
	Fn9040(m, bI, 10755256, 3542)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto D
bh:
	g3 = Fn39778(m, e)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	aw = g3
	goto l
}
func Fn41802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b2, b, b3, b4, aa, h, b5, x, b6, b7, b8, b9, ca, cb, ab, ac i
	var cc, ad, a1, a2, cd, a3, a4, ae, ce, cf, cg, ch, ci, af, cj, ck i
	var cl, cm, cn, co, y, ag, cp, cq, a5, cr, ah, a6, cs, a7, k, ai i
	var a8, ct, a9, e, aj, cu, cv, cw, c, cx, ba, bb, ak, cy, cz, cA i
	var f, bc, al, am, an, ao, bd, ap, aq, z, A, cB, C, ar, cC, cD i
	var cE, cF, as, l, at, E, cG, cH, cI, cJ, cK, au, cL, n, o, be i
	var cM, q, av, F, bf, cN, r, aw, G, bg, bh, cO, H, s, ax, bi i
	var cP, K, t, ay, bj, g, bk, az, aA, aB, aC, bl, aD, aE, L, cQ i
	var aF, bm, cR, cS, cT, w, aG, N, cU, cV, cW, cX, cY, cZ, c0, bn i
	var O, c1, bo, P, c2, Q, aH, c3, R, c4, c5, c6, c7, c8, c9, aI i
	var aJ, da, aK, bp, bq, db, br, bs, aL, dc, dd, de, df, dg, aM, dh i
	var di, dj, dk, dl, dm, dn, S, bt i
	var do, bu, dp, bv, aN, bw, dq, dr, ds, dt, bx, du, by j
	var dv, bz, bA, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI d
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, bB, bC, dU, dV, T d
	var U, V, W, bD, aO, bE, dW, bF, aP, bG, aQ, bH, bI, dX, dY, dZ d
	var d0, d1, X, d2, d3, bJ, aR, bK, aS, bL, aT, d4, bM, d5, d6, d7 d
	var d8, d9, bN, bO, bP, ea, eb, aU, aV, ec, aW, bQ, ed, ee, aX, bR d
	var ef, eg, eh, ei, ej, bS, aY, bT, ek, bU, aZ, bV, a0, bW, bX, el d
	var em, en, eo, ep, bY, bZ, eq, b0, b1, Y, Z d
	_, _, _, _, _, _, _, _, _, _ = b9, ca, ce, cJ, cK, cX, cY, c7, c8, dc
	b2 = m.G0
	b = b2 - 128
	m.G0 = b
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	b4 = *I(p.Add(a, u(l4)))
	aa = b3 - b4
	h = base.I32_div_s(aa, i(24))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	if b5 != 1 {
		goto z
	}
	x = Fn41819(m, b+80, -45)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547471
	*I(p.Add(a, v(u(b))+28)) = 556338
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, x, b+24)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto A
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cb = i(*B(p.Add(a, v(u(l1))+235)))
	if cb != 0 {
		goto k
	}
	ab = h
	ac = 16
B:
	if ab == 0 {
		goto k
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ad = cc + ac
	a1 = ad + -8
	dv = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	if base.F64_eq(dv, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto l
	}
	a2 = ad + -16
	Fn41822(m, l0, l1, a2, a2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto C
	}
l:
	ab = ab + -1
	ac = ac + 24
	goto B
a:
	return
A:
	b8 = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 10891920
	b9 = Fn8971(m, x+8)
	a = m.M
	ca = Fn8959(m, x)
	a = m.M
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto a
d:
	m.G0 = b + 128
	return
k:
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_eq(bz, d(0)) != 0 {
		goto m
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = co + 8
	ag = h
D:
	if ag == 0 {
		goto m
	}
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	if base.F64_eq(bA, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto E
	}
	*D(p.Add(a, u(y))) = base.F64_add(bz, bA)
E:
	y = y + 24
	ag = ag + -1
	goto D
C:
	a3 = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	if a3 != 0 {
		m.ExcPending = 1
		goto a
	}
	a4 = i(bu)
	m.G0 = b
	ae = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 10891320
	*I(p.Add(a, u(ae))) = 0
	ce = Fn9026(m, a4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	if cg != 1 {
		goto F
	}
	ch = Fn9042(m, a4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	if u(af+-33) < 2 {
		goto n
	}
	if u(af+-1) < 4294967251 {
		goto G
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-af))%64)&876794552317460479 == 0 {
		goto n
	}
G:
	Fn9045(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
n:
	bv = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = bv
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = bv
	Fn9043(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aa != 24 {
		goto l
	}
	goto d
H:
	ck = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		{
			m.ExcTag = u(ck)
			m.ExcVals[0] = v(dp)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	if cp == 0 {
		goto f
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if cq == 0 {
		goto f
	}
	a5 = *I(p.Add(a, v(u(l1))+228))
	cr = *I(p.Add(a, v(u(l3))+228))
	if a5 != cr {
		goto b
	}
	dw = *D(p.Add(a, v(u(l1))+56))
	dx = *D(p.Add(a, v(u(l3))+56))
	if base.F64_ne(dw, dx) != 0 {
		goto b
	}
	dy = *D(p.Add(a, v(u(l1))+48))
	dz = *D(p.Add(a, v(u(l3))+48))
	if base.F64_gt(base.F64_abs(base.F64_sub(dy, dz)), d(5e-11)) != 0 {
		goto b
	}
	switch a5 + -1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
		e = 1
	}
c:
	aj = e
o:
	if aj != 0 {
		goto f
	}
	bB = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = bB
	bC = *D(p.Add(a, v(u(l3))+56))
	*D(p.Add(a, v(u(b))+40)) = bC
	dU = *D(p.Add(a, v(u(l1))+48))
	dV = *D(p.Add(a, v(u(l3))+48))
	*I(p.Add(a, v(u(b))+24)) = l4
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
	cw = base.I32_div_s(cv-cu, i(24))
	c = Fn40313(m, b+28, cw, b+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l1))+228))
	if ba != 3 {
		T = bB
		U = dU
		goto L
	}
	*J(p.Add(a, v(u(b))+48)) = 4708606483430899712
	T = d(6.378137e+06)
	U = d(0.00669437999014133)
L:
	bb = *I(p.Add(a, v(u(l3))+228))
	if bb != 3 {
		V = bC
		W = dV
		goto M
	}
	*J(p.Add(a, v(u(b))+40)) = 4708606483430899712
	V = d(6.378137e+06)
	W = d(0.00669437999014133)
M:
	if base.F64_ne(U, W) != 0 {
		goto h
	}
	if u(bb+-1) < 2 {
		goto h
	}
	if u(ba+-1) < 2 {
		goto h
	}
	if base.F64_eq(T, V) != 0 {
		goto p
	}
h:
	ak = *I(p.Add(a, v(u(b))+24))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	cz = *I(p.Add(a, u(ak)))
	if base.F64_eq(U, d(0)) != 0 {
		goto N
	}
	bD = base.F64_mul(T, base.F64_sqrt(base.F64_sub(d(1), U)))
O:
	*D(p.Add(a, v(u(b))+8)) = bD
	cA = base.I32_div_s(cy-cz, i(24))
	f = b + 80
	bc = b + 48
	al = b + 8
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8)))
	if base.F64_le(aO, d(0)) != 0 {
		goto P
	}
	am = 0
Q:
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_le(bE, d(0)) != 0 {
		goto R
	}
	an = am
S:
	if base.F64_lt(aO, bE) != 0 {
		goto T
	}
	ao = an
U:
	if ao != 0 {
		goto V
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aO
	dW = *D(p.Add(a, u(al)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = dW
	bF = *D(p.Add(a, u(bc)))
	aP = base.F64_mul(bF, bF)
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aP
	bG = *D(p.Add(a, u(al)))
	aQ = base.F64_mul(bG, bG)
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = aQ
	bH = base.F64_sub(aP, aQ)
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = base.F64_div(bH, aQ)
	*D(p.Add(a, v(u(f))+32)) = base.F64_div(bH, aP)
V:
	if ao != 0 {
		l = -45
		goto q
	}
	bd = 0
	ap = cA
	aq = 16
	z = bd
	A = bd
W:
	if ap == 0 {
		l = A
		goto q
	}
	cB = *I(p.Add(a, u(ak)))
	C = cB + aq
	ar = C + -8
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if base.F64_eq(bI, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		as = A
		goto r
	}
	aN = 0
	*J(p.Add(a, v(u(b))+72)) = aN
	*J(p.Add(a, v(u(b))+64)) = aN
	*J(p.Add(a, v(u(b))+56)) = aN
	dX = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(cC+z)), 0, 8)))
	cD = Fn41825(m, b+80, bI, dX, dY, b+72, b+64, b+56)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		goto X
	}
	bw = 9218868437227405312
	*J(p.Add(a, u(C))) = bw
	*J(p.Add(a, u(ar))) = bw
	as = -14
r:
	ap = ap + -1
	aq = aq + 24
	z = z + 8
	A = as
	goto W
f:
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8)))
	if base.F64_eq(bY, d(0)) != 0 {
		goto s
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Q = c2 + 8
	aH = h
Y:
	if aH == 0 {
		goto s
	}
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	if base.F64_eq(bZ, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto Z
	}
	*D(p.Add(a, u(Q))) = base.F64_sub(bZ, bY)
Z:
	Q = Q + 24
	aH = aH + -1
	goto Y
b:
	aj = 0
	goto o
K:
	ah = *I(p.Add(a, v(u(l1))+220))
	a6 = *I(p.Add(a, v(u(l1))+216))
	cs = *I(p.Add(a, v(u(l3))+220))
	a7 = *I(p.Add(a, v(u(l3))+216))
	if ah-a6 != cs-a7 {
		e = 0
		goto c
	}
	k = a6
	ai = a7
aa:
	a8 = base.B2i32(k == ah)
	if k == ah {
		e = a8
		goto c
	}
	ct = Fn41846(m, k, ai)
	a = m.M
	if ct == 0 {
		e = a8
		goto c
	}
	a9 = 12
	k = k + a9
	ai = ai + a9
	goto aa
J:
	dG = *D(p.Add(a, v(u(l1))+160))
	dH = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(dG, dH) != 0 {
		goto b
	}
	dI = *D(p.Add(a, v(u(l1))+168))
	dJ = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(dI, dJ) != 0 {
		goto b
	}
	dK = *D(p.Add(a, v(u(l1))+176))
	dL = *D(p.Add(a, v(u(l3))+176))
	if base.F64_ne(dK, dL) != 0 {
		goto b
	}
	dM = *D(p.Add(a, v(u(l1))+184))
	dN = *D(p.Add(a, v(u(l3))+184))
	if base.F64_ne(dM, dN) != 0 {
		goto b
	}
	dO = *D(p.Add(a, v(u(l1))+192))
	dP = *D(p.Add(a, v(u(l3))+192))
	if base.F64_ne(dO, dP) != 0 {
		goto b
	}
	dQ = *D(p.Add(a, v(u(l1))+200))
	dR = *D(p.Add(a, v(u(l3))+200))
	if base.F64_ne(dQ, dR) != 0 {
		e = 0
		goto c
	}
	dS = *D(p.Add(a, v(u(l1))+208))
	dT = *D(p.Add(a, v(u(l3))+208))
	e = base.F64_eq(dS, dT)
	goto c
I:
	dA = *D(p.Add(a, v(u(l1))+160))
	dB = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(dA, dB) != 0 {
		goto b
	}
	dC = *D(p.Add(a, v(u(l1))+168))
	dD = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(dC, dD) != 0 {
		e = 0
		goto c
	}
	dE = *D(p.Add(a, v(u(l1))+176))
	dF = *D(p.Add(a, v(u(l3))+176))
	aj = base.F64_eq(dE, dF)
	goto o
p:
	c1 = m.G0
	bo = 16
	P = c1 - bo
	m.G0 = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = c
	Fn40331(m, P+12)
	a = m.M
	m.G0 = P + bo
	goto f
N:
	bD = T
	goto O
q:
	if l != 0 {
		goto ab
	}
	at = 0
t:
	if at == 0 {
		goto ac
	}
	E = Fn41819(m, b+80, l)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973324
	*I(p.Add(a, v(u(b))+12)) = 556025
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, E, b+8)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto ad
	}
	goto g
P:
	am = 4
	goto Q
R:
	an = am | 8
	goto S
T:
	ao = an | 16
	goto U
X:
	dZ = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(ar))) = dZ
	d0 = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(C))) = d0
	cF = *I(p.Add(a, u(c)))
	d1 = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(cF+z)), 0, 8))) = d1
	as = A
	goto r
e:
	cZ = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c0 = m.G0
	bn = 16
	O = c0 - bn
	m.G0 = O
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = c
	Fn40331(m, O+12)
	a = m.M
	m.G0 = O + bn
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto a
ac:
	au = *I(p.Add(a, v(u(b))+24))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	n = *I(p.Add(a, u(au)))
	o = base.I32_div_s(cL-n, i(24))
	be = *I(p.Add(a, v(u(l1))+228))
	if 1 < u(be+-1) {
		goto i
	}
	if be == 1 {
		goto ae
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = n + 16
	av = o
	F = cM
af:
	if av == 0 {
		goto i
	}
	bf = q + -8
	X = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	if base.F64_eq(X, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ag
	}
	d2 = *D(p.Add(a, v(u(l1))+176))
	d3 = *D(p.Add(a, v(u(l1))+168))
	bJ = *D(p.Add(a, v(u(l1))+184))
	aR = *D(p.Add(a, v(u(l1))+208))
	bK = *D(p.Add(a, v(u(l1))+192))
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	bL = *D(p.Add(a, v(u(l1))+200))
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	d4 = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bf))) = base.F64_add(base.F64_mul(aR, base.F64_add(base.F64_mul(bK, aS), base.F64_sub(X, base.F64_mul(bL, aT)))), d4)
	*D(p.Add(a, u(q))) = base.F64_add(d3, base.F64_mul(aR, base.F64_sub(base.F64_add(aT, base.F64_mul(bL, X)), base.F64_mul(bJ, aS))))
	*D(p.Add(a, u(F))) = base.F64_add(d2, base.F64_mul(aR, base.F64_add(aS, base.F64_sub(base.F64_mul(aT, bJ), base.F64_mul(bK, X)))))
ag:
	q = q + 24
	av = av + -1
	F = F + 8
	goto af
ab:
	if !(l <= 0) {
		at = 1
		goto t
	}
	at = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-l))%64)&876794552317460479 != 0)
	goto t
ad:
	cI = i(m.ExcTag)
	dq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 10891920
	cJ = Fn8971(m, E+8)
	a = m.M
	cK = Fn8959(m, E)
	a = m.M
	{
		m.ExcTag = u(cI)
		m.ExcVals[0] = v(dq)
		m.ExcPending = 1
	}
	goto e
i:
	bh = *I(p.Add(a, v(u(l3))+228))
	if 1 < u(bh+-1) {
		goto j
	}
	if bh == 1 {
		goto ah
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = cO
	s = n + 16
	ax = o
ai:
	if ax == 0 {
		goto j
	}
	bi = s + -8
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	if base.F64_eq(bN, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aj
	}
	bO = *D(p.Add(a, v(u(l3))+184))
	bP = *D(p.Add(a, v(u(l3))+200))
	ea = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	eb = *D(p.Add(a, v(u(l3))+168))
	aU = *D(p.Add(a, v(u(l3))+208))
	aV = base.F64_div(base.F64_sub(ea, eb), aU)
	ec = *D(p.Add(a, v(u(l3))+160))
	aW = base.F64_div(base.F64_sub(bN, ec), aU)
	bQ = *D(p.Add(a, v(u(l3))+192))
	ed = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	ee = *D(p.Add(a, v(u(l3))+176))
	aX = base.F64_div(base.F64_sub(ed, ee), aU)
	*D(p.Add(a, u(bi))) = base.F64_sub(base.F64_add(base.F64_mul(bP, aV), aW), base.F64_mul(bQ, aX))
	*D(p.Add(a, u(s))) = base.F64_add(base.F64_mul(bO, aX), base.F64_sub(aV, base.F64_mul(bP, aW)))
	*D(p.Add(a, u(H))) = base.F64_add(aX, base.F64_sub(base.F64_mul(bQ, aW), base.F64_mul(bO, aV)))
aj:
	H = H + 8
	s = s + 24
	ax = ax + -1
	goto ai
ae:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = n + 16
	aw = o
	G = cN
ak:
	if aw == 0 {
		goto i
	}
	bg = r + -8
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	if base.F64_eq(bM, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto al
	}
	d5 = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bg))) = base.F64_add(bM, d5)
	d6 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	d7 = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(r))) = base.F64_add(d6, d7)
	d8 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	d9 = *D(p.Add(a, v(u(l1))+176))
	*D(p.Add(a, u(G))) = base.F64_add(d8, d9)
al:
	r = r + 24
	aw = aw + -1
	G = G + 8
	goto ak
j:
	if base.F64_eq(W, d(0)) != 0 {
		goto am
	}
	bS = base.F64_mul(V, base.F64_sqrt(base.F64_sub(d(1), W)))
an:
	*D(p.Add(a, v(u(b))+8)) = bS
	g = b + 80
	bk = b + 40
	az = b + 8
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	if base.F64_le(aY, d(0)) != 0 {
		goto ao
	}
	aA = 0
ap:
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	if base.F64_le(bT, d(0)) != 0 {
		goto aq
	}
	aB = aA
ar:
	if base.F64_lt(aY, bT) != 0 {
		goto as
	}
	aC = aB
at:
	if aC != 0 {
		goto au
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aY
	ek = *D(p.Add(a, u(az)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ek
	bU = *D(p.Add(a, u(bk)))
	aZ = base.F64_mul(bU, bU)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aZ
	bV = *D(p.Add(a, u(az)))
	a0 = base.F64_mul(bV, bV)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = a0
	bW = base.F64_sub(aZ, a0)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = base.F64_div(bW, a0)
	*D(p.Add(a, v(u(g))+32)) = base.F64_div(bW, aZ)
au:
	if aC != 0 {
		w = -45
		goto u
	}
	bl = 0
	aD = o
	aE = 16
	L = bl
av:
	if aD == 0 {
		w = bl
		goto u
	}
	cQ = *I(p.Add(a, u(au)))
	aF = cQ + aE
	bm = aF + -8
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8)))
	if base.F64_eq(bX, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aw
	}
	*J(p.Add(a, v(u(b))+64)) = 0
	el = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	em = *D(p.Add(a, base.MemoryEA(m, v(u(cR+L)), 0, 8)))
	Fn41827(m, b+80, bX, el, em, b+72, b+64, b+56)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto e
	}
	en = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(bm))) = en
	eo = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(aF))) = eo
	cT = *I(p.Add(a, u(c)))
	ep = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(cT+L)), 0, 8))) = ep
aw:
	aD = aD + -1
	aE = aE + 24
	L = L + 8
	goto av
ah:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = cP
	t = n + 16
	ay = o
ax:
	if ay == 0 {
		goto j
	}
	bj = t + -8
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	if base.F64_eq(bR, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ay
	}
	ef = *D(p.Add(a, v(u(l3))+160))
	*D(p.Add(a, u(bj))) = base.F64_sub(bR, ef)
	eg = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	eh = *D(p.Add(a, v(u(l3))+168))
	*D(p.Add(a, u(t))) = base.F64_sub(eg, eh)
	ei = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	ej = *D(p.Add(a, v(u(l3))+176))
	*D(p.Add(a, u(K))) = base.F64_sub(ei, ej)
ay:
	K = K + 8
	t = t + 24
	ay = ay + -1
	goto ax
am:
	bS = V
	goto an
u:
	if w != 0 {
		goto az
	}
	aG = 0
v:
	if aG == 0 {
		goto p
	}
	N = Fn41819(m, b+80, w)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973360
	*I(p.Add(a, v(u(b))+12)) = 556025
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, N, b+8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto aA
	}
	goto g
ao:
	aA = 4
	goto ap
aq:
	aB = aA | 8
	goto ar
as:
	aC = aB | 16
	goto at
az:
	if !(w <= 0) {
		aG = 1
		goto v
	}
	aG = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-w))%64)&876794552317460479 != 0)
	goto v
aA:
	cW = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 10891920
	cX = Fn8971(m, N+8)
	a = m.M
	cY = Fn8959(m, N)
	a = m.M
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto e
s:
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 236, 1))))
	if c3 != 1 {
		goto aB
	}
	R = Fn41819(m, b+80, -45)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547664
	*I(p.Add(a, v(u(b))+28)) = 556338
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, R, b+24)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto aC
	}
	goto g
aB:
	c9 = i(*B(p.Add(a, v(u(l3))+235)))
	if c9 != 0 {
		goto aD
	}
	aI = h
	aJ = 16
aE:
	if aI == 0 {
		goto d
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aK = da + aJ
	bp = aK + -8
	eq = *D(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8)))
	if base.F64_eq(eq, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto w
	}
	bq = aK + -16
	Fn41828(m, l2, l3, bq, bq)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto aF
	}
w:
	aI = aI + -1
	aJ = aJ + 24
	goto aE
aC:
	c6 = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 10891920
	c7 = Fn8971(m, R+8)
	a = m.M
	c8 = Fn8959(m, R)
	a = m.M
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto a
aD:
	dm = i(*B(p.Add(a, v(u(l3))+232)))
	if dm != 1 {
		goto d
	}
	b0 = *D(p.Add(a, v(u(l3))+144))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	S = 0
aG:
	if S == h {
		goto d
	}
	bt = dn + S*24
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 8)))
	if base.F64_eq(b1, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto x
	}
	Y = b1
aH:
	if base.F64_lt(Y, base.F64_add(b0, d(-3.141592653589793))) == 0 {
		goto aI
	}
	Y = base.F64_add(Y, d(6.283185307179586))
	goto aH
aF:
	br = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	if br != 0 {
		m.ExcPending = 1
		goto a
	}
	bs = i(bx)
	m.G0 = b
	aL = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4))) = 10891320
	*I(p.Add(a, u(aL))) = 1
	dc = Fn9026(m, bs)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	if de != 1 {
		goto aJ
	}
	df = Fn9042(m, bs)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	if u(aM+-33) < 2 {
		goto y
	}
	if u(aM+-1) < 4294967251 {
		goto aK
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-aM))%64)&876794552317460479 == 0 {
		goto y
	}
aK:
	Fn9045(m)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
y:
	by = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8))) = by
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = by
	Fn9043(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if aa != 24 {
		goto w
	}
	goto d
aL:
	di = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dj = m.ExcPending
	if dj == 0 {
		{
			m.ExcTag = u(di)
			m.ExcVals[0] = v(du)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = S + 1
	goto aG
aI:
	Z = Y
aM:
	if base.F64_gt(Z, base.F64_add(b0, d(3.141592653589793))) != 0 {
		Z = base.F64_add(Z, d(-6.283185307179586))
		goto aM
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(bt+8)), 0, 8))) = Z
	goto x
}
func Fn41809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b2, b, b3, b4, aa, h, b5, x, b6, b7, b8, b9, ca, cb, ab, ac i
	var cc, ad, a1, a2, cd, a3, a4, ae, ce, cf, cg, ch, ci, af, cj, ck i
	var cl, cm, cn, co, y, ag, cp, cq, a5, cr, ah, a6, cs, a7, k, ai i
	var a8, ct, a9, e, aj, cu, cv, cw, c, cx, ba, bb, ak, cy, cz, cA i
	var f, bc, al, am, an, ao, bd, ap, aq, z, A, cB, C, ar, cC, cD i
	var cE, cF, as, l, at, E, cG, cH, cI, cJ, cK, au, cL, n, o, be i
	var cM, q, av, F, bf, cN, r, aw, G, bg, bh, cO, H, s, ax, bi i
	var cP, K, t, ay, bj, g, bk, az, aA, aB, aC, bl, aD, aE, L, cQ i
	var aF, bm, cR, cS, cT, w, aG, N, cU, cV, cW, cX, cY, cZ, c0, bn i
	var O, c1, bo, P, c2, Q, aH, c3, R, c4, c5, c6, c7, c8, c9, aI i
	var aJ, da, aK, bp, bq, db, br, bs, aL, dc, dd, de, df, dg, aM, dh i
	var di, dj, dk, dl, dm, dn, S, bt i
	var do, bu, dp, bv, aN, bw, dq, dr, ds, dt, bx, du, by j
	var dv, bz, bA, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI d
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, bB, bC, dU, dV, T d
	var U, V, W, bD, aO, bE, dW, bF, aP, bG, aQ, bH, bI, dX, dY, dZ d
	var d0, d1, X, d2, d3, bJ, aR, bK, aS, bL, aT, d4, bM, d5, d6, d7 d
	var d8, d9, bN, bO, bP, ea, eb, aU, aV, ec, aW, bQ, ed, ee, aX, bR d
	var ef, eg, eh, ei, ej, bS, aY, bT, ek, bU, aZ, bV, a0, bW, bX, el d
	var em, en, eo, ep, bY, bZ, eq, b0, b1, Y, Z d
	_, _, _, _, _, _, _, _, _, _ = b9, ca, ce, cJ, cK, cX, cY, c7, c8, dc
	b2 = m.G0
	b = b2 - 128
	m.G0 = b
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	b4 = *I(p.Add(a, u(l4)))
	aa = b3 - b4
	h = base.I32_div_s(aa, i(24))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	if b5 != 1 {
		goto z
	}
	x = Fn41819(m, b+80, -45)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547471
	*I(p.Add(a, v(u(b))+28)) = 557242
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, x, b+24)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto A
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cb = i(*B(p.Add(a, v(u(l1))+235)))
	if cb != 0 {
		goto k
	}
	ab = h
	ac = 16
B:
	if ab == 0 {
		goto k
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ad = cc + ac
	a1 = ad + -8
	dv = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	if base.F64_eq(dv, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto l
	}
	a2 = ad + -16
	Fn41847(m, l0, l1, a2, a2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto C
	}
l:
	ab = ab + -1
	ac = ac + 24
	goto B
a:
	return
A:
	b8 = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 10891920
	b9 = Fn8971(m, x+8)
	a = m.M
	ca = Fn8959(m, x)
	a = m.M
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto a
d:
	m.G0 = b + 128
	return
k:
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_eq(bz, d(0)) != 0 {
		goto m
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = co + 8
	ag = h
D:
	if ag == 0 {
		goto m
	}
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	if base.F64_eq(bA, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto E
	}
	*D(p.Add(a, u(y))) = base.F64_add(bz, bA)
E:
	y = y + 24
	ag = ag + -1
	goto D
C:
	a3 = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	if a3 != 0 {
		m.ExcPending = 1
		goto a
	}
	a4 = i(bu)
	m.G0 = b
	ae = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 10891336
	*I(p.Add(a, u(ae))) = 0
	ce = Fn9026(m, a4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	if cg != 1 {
		goto F
	}
	ch = Fn9042(m, a4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	if u(af+-33) < 2 {
		goto n
	}
	if u(af+-1) < 4294967251 {
		goto G
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-af))%64)&876794552317460479 == 0 {
		goto n
	}
G:
	Fn9045(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
n:
	bv = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = bv
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = bv
	Fn9043(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aa != 24 {
		goto l
	}
	goto d
H:
	ck = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		{
			m.ExcTag = u(ck)
			m.ExcVals[0] = v(dp)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	if cp == 0 {
		goto f
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if cq == 0 {
		goto f
	}
	a5 = *I(p.Add(a, v(u(l1))+228))
	cr = *I(p.Add(a, v(u(l3))+228))
	if a5 != cr {
		goto b
	}
	dw = *D(p.Add(a, v(u(l1))+56))
	dx = *D(p.Add(a, v(u(l3))+56))
	if base.F64_ne(dw, dx) != 0 {
		goto b
	}
	dy = *D(p.Add(a, v(u(l1))+48))
	dz = *D(p.Add(a, v(u(l3))+48))
	if base.F64_gt(base.F64_abs(base.F64_sub(dy, dz)), d(5e-11)) != 0 {
		goto b
	}
	switch a5 + -1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
		e = 1
	}
c:
	aj = e
o:
	if aj != 0 {
		goto f
	}
	bB = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = bB
	bC = *D(p.Add(a, v(u(l3))+56))
	*D(p.Add(a, v(u(b))+40)) = bC
	dU = *D(p.Add(a, v(u(l1))+48))
	dV = *D(p.Add(a, v(u(l3))+48))
	*I(p.Add(a, v(u(b))+24)) = l4
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
	cw = base.I32_div_s(cv-cu, i(24))
	c = Fn40313(m, b+28, cw, b+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l1))+228))
	if ba != 3 {
		T = bB
		U = dU
		goto L
	}
	*J(p.Add(a, v(u(b))+48)) = 4708606483430899712
	T = d(6.378137e+06)
	U = d(0.00669437999014133)
L:
	bb = *I(p.Add(a, v(u(l3))+228))
	if bb != 3 {
		V = bC
		W = dV
		goto M
	}
	*J(p.Add(a, v(u(b))+40)) = 4708606483430899712
	V = d(6.378137e+06)
	W = d(0.00669437999014133)
M:
	if base.F64_ne(U, W) != 0 {
		goto h
	}
	if u(bb+-1) < 2 {
		goto h
	}
	if u(ba+-1) < 2 {
		goto h
	}
	if base.F64_eq(T, V) != 0 {
		goto p
	}
h:
	ak = *I(p.Add(a, v(u(b))+24))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	cz = *I(p.Add(a, u(ak)))
	if base.F64_eq(U, d(0)) != 0 {
		goto N
	}
	bD = base.F64_mul(T, base.F64_sqrt(base.F64_sub(d(1), U)))
O:
	*D(p.Add(a, v(u(b))+8)) = bD
	cA = base.I32_div_s(cy-cz, i(24))
	f = b + 80
	bc = b + 48
	al = b + 8
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8)))
	if base.F64_le(aO, d(0)) != 0 {
		goto P
	}
	am = 0
Q:
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_le(bE, d(0)) != 0 {
		goto R
	}
	an = am
S:
	if base.F64_lt(aO, bE) != 0 {
		goto T
	}
	ao = an
U:
	if ao != 0 {
		goto V
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aO
	dW = *D(p.Add(a, u(al)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = dW
	bF = *D(p.Add(a, u(bc)))
	aP = base.F64_mul(bF, bF)
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aP
	bG = *D(p.Add(a, u(al)))
	aQ = base.F64_mul(bG, bG)
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = aQ
	bH = base.F64_sub(aP, aQ)
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = base.F64_div(bH, aQ)
	*D(p.Add(a, v(u(f))+32)) = base.F64_div(bH, aP)
V:
	if ao != 0 {
		l = -45
		goto q
	}
	bd = 0
	ap = cA
	aq = 16
	z = bd
	A = bd
W:
	if ap == 0 {
		l = A
		goto q
	}
	cB = *I(p.Add(a, u(ak)))
	C = cB + aq
	ar = C + -8
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if base.F64_eq(bI, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		as = A
		goto r
	}
	aN = 0
	*J(p.Add(a, v(u(b))+72)) = aN
	*J(p.Add(a, v(u(b))+64)) = aN
	*J(p.Add(a, v(u(b))+56)) = aN
	dX = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(cC+z)), 0, 8)))
	cD = Fn41825(m, b+80, bI, dX, dY, b+72, b+64, b+56)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		goto X
	}
	bw = 9218868437227405312
	*J(p.Add(a, u(C))) = bw
	*J(p.Add(a, u(ar))) = bw
	as = -14
r:
	ap = ap + -1
	aq = aq + 24
	z = z + 8
	A = as
	goto W
f:
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8)))
	if base.F64_eq(bY, d(0)) != 0 {
		goto s
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Q = c2 + 8
	aH = h
Y:
	if aH == 0 {
		goto s
	}
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	if base.F64_eq(bZ, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto Z
	}
	*D(p.Add(a, u(Q))) = base.F64_sub(bZ, bY)
Z:
	Q = Q + 24
	aH = aH + -1
	goto Y
b:
	aj = 0
	goto o
K:
	ah = *I(p.Add(a, v(u(l1))+220))
	a6 = *I(p.Add(a, v(u(l1))+216))
	cs = *I(p.Add(a, v(u(l3))+220))
	a7 = *I(p.Add(a, v(u(l3))+216))
	if ah-a6 != cs-a7 {
		e = 0
		goto c
	}
	k = a6
	ai = a7
aa:
	a8 = base.B2i32(k == ah)
	if k == ah {
		e = a8
		goto c
	}
	ct = Fn41846(m, k, ai)
	a = m.M
	if ct == 0 {
		e = a8
		goto c
	}
	a9 = 12
	k = k + a9
	ai = ai + a9
	goto aa
J:
	dG = *D(p.Add(a, v(u(l1))+160))
	dH = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(dG, dH) != 0 {
		goto b
	}
	dI = *D(p.Add(a, v(u(l1))+168))
	dJ = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(dI, dJ) != 0 {
		goto b
	}
	dK = *D(p.Add(a, v(u(l1))+176))
	dL = *D(p.Add(a, v(u(l3))+176))
	if base.F64_ne(dK, dL) != 0 {
		goto b
	}
	dM = *D(p.Add(a, v(u(l1))+184))
	dN = *D(p.Add(a, v(u(l3))+184))
	if base.F64_ne(dM, dN) != 0 {
		goto b
	}
	dO = *D(p.Add(a, v(u(l1))+192))
	dP = *D(p.Add(a, v(u(l3))+192))
	if base.F64_ne(dO, dP) != 0 {
		goto b
	}
	dQ = *D(p.Add(a, v(u(l1))+200))
	dR = *D(p.Add(a, v(u(l3))+200))
	if base.F64_ne(dQ, dR) != 0 {
		e = 0
		goto c
	}
	dS = *D(p.Add(a, v(u(l1))+208))
	dT = *D(p.Add(a, v(u(l3))+208))
	e = base.F64_eq(dS, dT)
	goto c
I:
	dA = *D(p.Add(a, v(u(l1))+160))
	dB = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(dA, dB) != 0 {
		goto b
	}
	dC = *D(p.Add(a, v(u(l1))+168))
	dD = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(dC, dD) != 0 {
		e = 0
		goto c
	}
	dE = *D(p.Add(a, v(u(l1))+176))
	dF = *D(p.Add(a, v(u(l3))+176))
	aj = base.F64_eq(dE, dF)
	goto o
p:
	c1 = m.G0
	bo = 16
	P = c1 - bo
	m.G0 = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = c
	Fn40331(m, P+12)
	a = m.M
	m.G0 = P + bo
	goto f
N:
	bD = T
	goto O
q:
	if l != 0 {
		goto ab
	}
	at = 0
t:
	if at == 0 {
		goto ac
	}
	E = Fn41819(m, b+80, l)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973324
	*I(p.Add(a, v(u(b))+12)) = 556927
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, E, b+8)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto ad
	}
	goto g
P:
	am = 4
	goto Q
R:
	an = am | 8
	goto S
T:
	ao = an | 16
	goto U
X:
	dZ = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(ar))) = dZ
	d0 = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(C))) = d0
	cF = *I(p.Add(a, u(c)))
	d1 = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(cF+z)), 0, 8))) = d1
	as = A
	goto r
e:
	cZ = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c0 = m.G0
	bn = 16
	O = c0 - bn
	m.G0 = O
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = c
	Fn40331(m, O+12)
	a = m.M
	m.G0 = O + bn
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto a
ac:
	au = *I(p.Add(a, v(u(b))+24))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	n = *I(p.Add(a, u(au)))
	o = base.I32_div_s(cL-n, i(24))
	be = *I(p.Add(a, v(u(l1))+228))
	if 1 < u(be+-1) {
		goto i
	}
	if be == 1 {
		goto ae
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = n + 16
	av = o
	F = cM
af:
	if av == 0 {
		goto i
	}
	bf = q + -8
	X = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	if base.F64_eq(X, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ag
	}
	d2 = *D(p.Add(a, v(u(l1))+176))
	d3 = *D(p.Add(a, v(u(l1))+168))
	bJ = *D(p.Add(a, v(u(l1))+184))
	aR = *D(p.Add(a, v(u(l1))+208))
	bK = *D(p.Add(a, v(u(l1))+192))
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	bL = *D(p.Add(a, v(u(l1))+200))
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	d4 = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bf))) = base.F64_add(base.F64_mul(aR, base.F64_add(base.F64_mul(bK, aS), base.F64_sub(X, base.F64_mul(bL, aT)))), d4)
	*D(p.Add(a, u(q))) = base.F64_add(d3, base.F64_mul(aR, base.F64_sub(base.F64_add(aT, base.F64_mul(bL, X)), base.F64_mul(bJ, aS))))
	*D(p.Add(a, u(F))) = base.F64_add(d2, base.F64_mul(aR, base.F64_add(aS, base.F64_sub(base.F64_mul(aT, bJ), base.F64_mul(bK, X)))))
ag:
	q = q + 24
	av = av + -1
	F = F + 8
	goto af
ab:
	if !(l <= 0) {
		at = 1
		goto t
	}
	at = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-l))%64)&876794552317460479 != 0)
	goto t
ad:
	cI = i(m.ExcTag)
	dq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 10891920
	cJ = Fn8971(m, E+8)
	a = m.M
	cK = Fn8959(m, E)
	a = m.M
	{
		m.ExcTag = u(cI)
		m.ExcVals[0] = v(dq)
		m.ExcPending = 1
	}
	goto e
i:
	bh = *I(p.Add(a, v(u(l3))+228))
	if 1 < u(bh+-1) {
		goto j
	}
	if bh == 1 {
		goto ah
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = cO
	s = n + 16
	ax = o
ai:
	if ax == 0 {
		goto j
	}
	bi = s + -8
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	if base.F64_eq(bN, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aj
	}
	bO = *D(p.Add(a, v(u(l3))+184))
	bP = *D(p.Add(a, v(u(l3))+200))
	ea = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	eb = *D(p.Add(a, v(u(l3))+168))
	aU = *D(p.Add(a, v(u(l3))+208))
	aV = base.F64_div(base.F64_sub(ea, eb), aU)
	ec = *D(p.Add(a, v(u(l3))+160))
	aW = base.F64_div(base.F64_sub(bN, ec), aU)
	bQ = *D(p.Add(a, v(u(l3))+192))
	ed = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	ee = *D(p.Add(a, v(u(l3))+176))
	aX = base.F64_div(base.F64_sub(ed, ee), aU)
	*D(p.Add(a, u(bi))) = base.F64_sub(base.F64_add(base.F64_mul(bP, aV), aW), base.F64_mul(bQ, aX))
	*D(p.Add(a, u(s))) = base.F64_add(base.F64_mul(bO, aX), base.F64_sub(aV, base.F64_mul(bP, aW)))
	*D(p.Add(a, u(H))) = base.F64_add(aX, base.F64_sub(base.F64_mul(bQ, aW), base.F64_mul(bO, aV)))
aj:
	H = H + 8
	s = s + 24
	ax = ax + -1
	goto ai
ae:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = n + 16
	aw = o
	G = cN
ak:
	if aw == 0 {
		goto i
	}
	bg = r + -8
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	if base.F64_eq(bM, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto al
	}
	d5 = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bg))) = base.F64_add(bM, d5)
	d6 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	d7 = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(r))) = base.F64_add(d6, d7)
	d8 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	d9 = *D(p.Add(a, v(u(l1))+176))
	*D(p.Add(a, u(G))) = base.F64_add(d8, d9)
al:
	r = r + 24
	aw = aw + -1
	G = G + 8
	goto ak
j:
	if base.F64_eq(W, d(0)) != 0 {
		goto am
	}
	bS = base.F64_mul(V, base.F64_sqrt(base.F64_sub(d(1), W)))
an:
	*D(p.Add(a, v(u(b))+8)) = bS
	g = b + 80
	bk = b + 40
	az = b + 8
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	if base.F64_le(aY, d(0)) != 0 {
		goto ao
	}
	aA = 0
ap:
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	if base.F64_le(bT, d(0)) != 0 {
		goto aq
	}
	aB = aA
ar:
	if base.F64_lt(aY, bT) != 0 {
		goto as
	}
	aC = aB
at:
	if aC != 0 {
		goto au
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aY
	ek = *D(p.Add(a, u(az)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ek
	bU = *D(p.Add(a, u(bk)))
	aZ = base.F64_mul(bU, bU)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aZ
	bV = *D(p.Add(a, u(az)))
	a0 = base.F64_mul(bV, bV)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = a0
	bW = base.F64_sub(aZ, a0)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = base.F64_div(bW, a0)
	*D(p.Add(a, v(u(g))+32)) = base.F64_div(bW, aZ)
au:
	if aC != 0 {
		w = -45
		goto u
	}
	bl = 0
	aD = o
	aE = 16
	L = bl
av:
	if aD == 0 {
		w = bl
		goto u
	}
	cQ = *I(p.Add(a, u(au)))
	aF = cQ + aE
	bm = aF + -8
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8)))
	if base.F64_eq(bX, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aw
	}
	*J(p.Add(a, v(u(b))+64)) = 0
	el = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	em = *D(p.Add(a, base.MemoryEA(m, v(u(cR+L)), 0, 8)))
	Fn41827(m, b+80, bX, el, em, b+72, b+64, b+56)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto e
	}
	en = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(bm))) = en
	eo = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(aF))) = eo
	cT = *I(p.Add(a, u(c)))
	ep = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(cT+L)), 0, 8))) = ep
aw:
	aD = aD + -1
	aE = aE + 24
	L = L + 8
	goto av
ah:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = cP
	t = n + 16
	ay = o
ax:
	if ay == 0 {
		goto j
	}
	bj = t + -8
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	if base.F64_eq(bR, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ay
	}
	ef = *D(p.Add(a, v(u(l3))+160))
	*D(p.Add(a, u(bj))) = base.F64_sub(bR, ef)
	eg = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	eh = *D(p.Add(a, v(u(l3))+168))
	*D(p.Add(a, u(t))) = base.F64_sub(eg, eh)
	ei = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	ej = *D(p.Add(a, v(u(l3))+176))
	*D(p.Add(a, u(K))) = base.F64_sub(ei, ej)
ay:
	K = K + 8
	t = t + 24
	ay = ay + -1
	goto ax
am:
	bS = V
	goto an
u:
	if w != 0 {
		goto az
	}
	aG = 0
v:
	if aG == 0 {
		goto p
	}
	N = Fn41819(m, b+80, w)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973360
	*I(p.Add(a, v(u(b))+12)) = 556927
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, N, b+8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto aA
	}
	goto g
ao:
	aA = 4
	goto ap
aq:
	aB = aA | 8
	goto ar
as:
	aC = aB | 16
	goto at
az:
	if !(w <= 0) {
		aG = 1
		goto v
	}
	aG = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-w))%64)&876794552317460479 != 0)
	goto v
aA:
	cW = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 10891920
	cX = Fn8971(m, N+8)
	a = m.M
	cY = Fn8959(m, N)
	a = m.M
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto e
s:
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 236, 1))))
	if c3 != 1 {
		goto aB
	}
	R = Fn41819(m, b+80, -45)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547664
	*I(p.Add(a, v(u(b))+28)) = 557242
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, R, b+24)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto aC
	}
	goto g
aB:
	c9 = i(*B(p.Add(a, v(u(l3))+235)))
	if c9 != 0 {
		goto aD
	}
	aI = h
	aJ = 16
aE:
	if aI == 0 {
		goto d
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aK = da + aJ
	bp = aK + -8
	eq = *D(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8)))
	if base.F64_eq(eq, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto w
	}
	bq = aK + -16
	Fn41848(m, l2, l3, bq, bq)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto aF
	}
w:
	aI = aI + -1
	aJ = aJ + 24
	goto aE
aC:
	c6 = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 10891920
	c7 = Fn8971(m, R+8)
	a = m.M
	c8 = Fn8959(m, R)
	a = m.M
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto a
aD:
	dm = i(*B(p.Add(a, v(u(l3))+232)))
	if dm != 1 {
		goto d
	}
	b0 = *D(p.Add(a, v(u(l3))+144))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	S = 0
aG:
	if S == h {
		goto d
	}
	bt = dn + S*24
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 8)))
	if base.F64_eq(b1, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto x
	}
	Y = b1
aH:
	if base.F64_lt(Y, base.F64_add(b0, d(-3.141592653589793))) == 0 {
		goto aI
	}
	Y = base.F64_add(Y, d(6.283185307179586))
	goto aH
aF:
	br = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	if br != 0 {
		m.ExcPending = 1
		goto a
	}
	bs = i(bx)
	m.G0 = b
	aL = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4))) = 10891336
	*I(p.Add(a, u(aL))) = 1
	dc = Fn9026(m, bs)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	if de != 1 {
		goto aJ
	}
	df = Fn9042(m, bs)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	if u(aM+-33) < 2 {
		goto y
	}
	if u(aM+-1) < 4294967251 {
		goto aK
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-aM))%64)&876794552317460479 == 0 {
		goto y
	}
aK:
	Fn9045(m)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
y:
	by = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8))) = by
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = by
	Fn9043(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if aa != 24 {
		goto w
	}
	goto d
aL:
	di = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dj = m.ExcPending
	if dj == 0 {
		{
			m.ExcTag = u(di)
			m.ExcVals[0] = v(du)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = S + 1
	goto aG
aI:
	Z = Y
aM:
	if base.F64_gt(Z, base.F64_add(b0, d(3.141592653589793))) != 0 {
		Z = base.F64_add(Z, d(-6.283185307179586))
		goto aM
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(bt+8)), 0, 8))) = Z
	goto x
}
func Fn43681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, c, D, aZ, a0, bP, a1, bQ, bR, q, a2, a3, a4, bS, bT, bU i
	var bV, bW, E, F, r, a5, G, bX, a6, bY, a7, a8, bZ, d, b0, b1 i
	var H, a9, b2, K, ba, b3, L, bb, s, bc, N, bd, O, b4, P, Q i
	var b5, R, S, b6, b7, b8, b9, ca, cb, e, cc, cd, T, be, ce, U i
	var bf, cf, V, bg, t, bh, W, bi, X, cg, Y, Z, ch, aa, ab, ci i
	var cj, ck, cl, cm, cn, co, cp, f, cq, cr, ac, bj, cs, ad, bk, ct i
	var ae, bl, w, bm, af, bn, ag, cu, ah, ai, cv, aj, ak, cw, cx, cy i
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, al, am, x, bo, an, cI, bp i
	var cJ, bq, br, cK, g, cL, cM, ao, bs, cN, ap, bt, cO, aq, bu, y i
	var bv, ar, bw, as, cP, at, au, cQ, av, aw, cR, cS, cT, cU, cV, cW i
	var h, cX, cY, ax, bx, cZ, ay, by, c0, az, bz, z, bA, aA, bB, aB i
	var c1, aC, aD, c2, aE, aF, c3, c4, c5, c6, c7, c8, c9, da, bC, db i
	var dc, dd, de, df, dg, dh, di, bD, dj, aG, l, dk, dl, aH, bE, dm i
	var aI, bF, dn, aJ, bG, A, bH, aK, bI, aL, do, aM, aN, dp, aO, aP i
	var dq, dr, ds, dt, du, dv, dw, n, dx, dy, aQ, bJ, dz, aR, bK, dA i
	var aS, bL, C, bM, aT, bN, aU, dB, aV, aW, dC, aX, aY, dD, dE, dF i
	var dG, dH, dI, dJ, o i
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b6, b9, ci, cl, cw, cz, cR, cU, c3, c6, c8, db, dd, df, dh, dq
	_, _, _, _, _ = dt, dv, dD, dG, dI
	bO = m.G0
	c = bO - 1440
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1292, 4))) = 0
	*J(p.Add(a, v(u(c))+1284)) = 0
	base.MemoryFill(m, c+744, i(0), i(537))
	*I(p.Add(a, v(u(c))+740)) = 0
	*J(p.Add(a, v(u(c))+732)) = 0
	base.MemoryFill(m, c+192, i(0), i(537))
	D = l0 + 2472
	aZ = 0
	a0 = Fn52084(m, D, 1, 0, aZ, aZ)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if a0 != 0 {
		goto m
	}
	a1 = Fn52073(m, D, c+744, 512)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if u(a1) < 2 {
		goto n
	}
	bR = m.G1
	q = bR + 496
	a2 = a1
o:
	a3 = c + 744
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a2+a3+-1)), 0, 1))) = b(a4)
	bS = Fn52202(m, a3, c+1296, a4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto p
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bU != 44 {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 52, 4)))
	E = 1612
	F = 0
	r = -40
s:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[1]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[2]))), 0, 4)))
	if E < G {
		goto d
	}
	if a5+G <= E {
		goto d
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	a6 = 2
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX+(E-G)<<(uint(a6)%32)+F<<(uint(a6)%32))), 0, 4)))
	a8 = bY
t:
	*I(p.Add(a, v(u(c))+32)) = c + 744
	Fn25222(m, l1, 1, 1612, a8, c+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
r:
	d = Fn9626(m, c+176)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = 0
	a9 = Fn64572(m, b1, 65536, H, H)
	a = m.M
	if a9 == H {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = 3
u:
	b2 = *I(p.Add(a, u(d)))
	K = 0
	ba = Fn64572(m, b2, 2, K, K)
	a = m.M
	if ba == K {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8))) = 10849
v:
	b3 = *I(p.Add(a, u(d)))
	L = 0
	bb = Fn64572(m, b3, 128, L, L)
	a = m.M
	if bb == L {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8))) = 6365
w:
	s = 26
x:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[32]))), 0, 1))))
	if bc == 47 {
		goto e
	}
	if bc == 92 {
		goto e
	}
	N = -1
	bd = s + N
	if bd != N {
		s = bd
		goto x
	}
	O = N
y:
	b4 = *I(p.Add(a, u(d)))
	P = 0
	Q = Fn64572(m, b4, 64, P, P)
	a = m.M
	if Q == P {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 25 - O
	*I(p.Add(a, u(Q))) = O + 513228
z:
	b5 = *I(p.Add(a, u(d)))
	R = 0
	S = Fn64572(m, b5, 256, R, R)
	a = m.M
	if S == R {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 17
	*I(p.Add(a, u(S))) = 13678
A:
	*I(p.Add(a, v(u(c))+16)) = c + 744
	b6 = Fn9627(m, d, 10849, c+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto B
	}
	dh = Fn9629(m, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
C:
	*I(p.Add(a, u(q))) = 0
c:
	bD = Fn52073(m, D, c+744, 512)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if 2 <= u(bD) {
		a2 = bD
		goto o
	}
n:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2616, 4)))
	if aG != 0 {
		goto D
	}
	o = 0
b:
	m.G0 = c + 1440
	return o
m:
	n = Fn9626(m, c+1296)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aQ = 0
	bJ = Fn64572(m, dy, 65536, aQ, aQ)
	a = m.M
	if bJ == aQ {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8))) = 1
E:
	dz = *I(p.Add(a, u(n)))
	aR = 0
	bK = Fn64572(m, dz, 2, aR, aR)
	a = m.M
	if bK == aR {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = 10847
F:
	dA = *I(p.Add(a, u(n)))
	aS = 0
	bL = Fn64572(m, dA, 128, aS, aS)
	a = m.M
	if bL == aS {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 8))) = 6332
G:
	C = 26
H:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[32]))), 0, 1))))
	if bM == 47 {
		goto f
	}
	if bM == 92 {
		goto f
	}
	aT = -1
	bN = C + aT
	if bN != aT {
		C = bN
		goto H
	}
	aU = aT
I:
	dB = *I(p.Add(a, u(n)))
	aV = 0
	aW = Fn64572(m, dB, 64, aV, aV)
	a = m.M
	if aW == aV {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4))) = 25 - aU
	*I(p.Add(a, u(aW))) = aU + 513228
J:
	dC = *I(p.Add(a, u(n)))
	aX = 0
	aY = Fn64572(m, dC, 256, aX, aX)
	a = m.M
	if aY == aX {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4))) = 17
	*I(p.Add(a, u(aY))) = 13678
K:
	dD = Fn9627(m, n, 10847, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto L
	}
	dI = Fn9629(m, n)
	a = m.M
	dJ = m.ExcPending
	if dJ == 0 {
		o = a0
		goto b
	}
a:
	return 0
M:
	df = Fn9629(m, e)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	o = -7
	goto b
p:
	cn = Fn43631(m, l0, c+192, c+744, l3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	switch cn + 1 {
	case 0:
		goto N
	case 1:
		goto c
	default:
	}
	if l1 == 0 {
		goto O
	}
	*I(p.Add(a, v(u(c))+96)) = c + 744
	Fn25222(m, l1, 1, 1377, 409192, c+96)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	o = -2
	goto b
q:
	if l1 == 0 {
		goto P
	}
	*I(p.Add(a, v(u(c))+64)) = c + 744
	Fn25222(m, l1, 1, 1377, 151252, c+64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	o = -7
	goto b
Q:
	a8 = 433701
	goto t
d:
	a7 = r + 4
	if a7 != 0 {
		F = a5 + F
		r = a7
		goto s
	}
	goto Q
e:
	O = s
	goto y
B:
	b8 = i(m.ExcTag)
	dK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = Fn9629(m, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(dK)
		m.ExcPending = 1
	}
	goto a
P:
	e = Fn9626(m, c+176)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = 0
	be = Fn64572(m, cd, 65536, T, T)
	a = m.M
	if be == T {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8))) = 3
R:
	ce = *I(p.Add(a, u(e)))
	U = 0
	bf = Fn64572(m, ce, 2, U, U)
	a = m.M
	if bf == U {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8))) = 10850
S:
	cf = *I(p.Add(a, u(e)))
	V = 0
	bg = Fn64572(m, cf, 128, V, V)
	a = m.M
	if bg == V {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = 6382
T:
	t = 26
U:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[32]))), 0, 1))))
	if bh == 47 {
		goto g
	}
	if bh == 92 {
		goto g
	}
	W = -1
	bi = t + W
	if bi != W {
		t = bi
		goto U
	}
	X = W
V:
	cg = *I(p.Add(a, u(e)))
	Y = 0
	Z = Fn64572(m, cg, 64, Y, Y)
	a = m.M
	if Z == Y {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 25 - X
	*I(p.Add(a, u(Z))) = X + 513228
W:
	ch = *I(p.Add(a, u(e)))
	aa = 0
	ab = Fn64572(m, ch, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 17
	*I(p.Add(a, u(ab))) = 13678
X:
	*I(p.Add(a, v(u(c))+48)) = c + 744
	ci = Fn9627(m, e, 10850, c+48)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto Y
	}
	goto M
g:
	X = t
	goto V
Y:
	ck = i(m.ExcTag)
	dL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = Fn9629(m, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(dL)
		m.ExcPending = 1
	}
	goto a
Z:
	dd = Fn9629(m, f)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	o = -2
	goto b
N:
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	if cB != 0 {
		goto aa
	}
	*I(p.Add(a, v(u(c))+176)) = 5
	*I(p.Add(a, v(u(c))+180)) = c + 744
	Fn14770(m, l1, c+176)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
aa:
	cD = Fn52175(m, c+744, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto ab
	}
	if l2 == 0 {
		goto c
	}
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1344, 8)))
	*J(p.Add(a, u(l2))) = dN - dO
	goto c
O:
	f = Fn9626(m, c+176)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ac = 0
	bj = Fn64572(m, cr, 65536, ac, ac)
	a = m.M
	if bj == ac {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = 3
ac:
	cs = *I(p.Add(a, u(f)))
	ad = 0
	bk = Fn64572(m, cs, 2, ad, ad)
	a = m.M
	if bk == ad {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = 10851
ad:
	ct = *I(p.Add(a, u(f)))
	ae = 0
	bl = Fn64572(m, ct, 128, ae, ae)
	a = m.M
	if bl == ae {
		goto ae
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8))) = 6400
ae:
	w = 26
af:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[32]))), 0, 1))))
	if bm == 47 {
		goto h
	}
	if bm == 92 {
		goto h
	}
	af = -1
	bn = w + af
	if bn != af {
		w = bn
		goto af
	}
	ag = af
ag:
	cu = *I(p.Add(a, u(f)))
	ah = 0
	ai = Fn64572(m, cu, 64, ah, ah)
	a = m.M
	if ai == ah {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = 25 - ag
	*I(p.Add(a, u(ai))) = ag + 513228
ah:
	cv = *I(p.Add(a, u(f)))
	aj = 0
	ak = Fn64572(m, cv, 256, aj, aj)
	a = m.M
	if ak == aj {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = 17
	*I(p.Add(a, u(ak))) = 13678
ai:
	*I(p.Add(a, v(u(c))+80)) = c + 744
	cw = Fn9627(m, f, 10851, c+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto aj
	}
	goto Z
h:
	ag = w
	goto ag
aj:
	cy = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cz = Fn9629(m, f)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto a
ab:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if cF != 44 {
		goto ak
	}
	if l1 == 0 {
		goto al
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 52, 4)))
	al = 1612
	am = 0
	x = -40
am:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[1]))), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[2]))), 0, 4)))
	if al < an {
		goto i
	}
	if bo+an <= al {
		goto i
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 4, 4)))
	bp = 2
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI+(al-an)<<(uint(bp)%32)+am<<(uint(bp)%32))), 0, 4)))
	br = cJ
an:
	*I(p.Add(a, v(u(c))+128)) = c + 744
	Fn25222(m, l1, 1, 1612, br, c+128)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
al:
	g = Fn9626(m, c+176)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ao = 0
	bs = Fn64572(m, cM, 65536, ao, ao)
	a = m.M
	if bs == ao {
		goto ao
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8))) = 3
ao:
	cN = *I(p.Add(a, u(g)))
	ap = 0
	bt = Fn64572(m, cN, 2, ap, ap)
	a = m.M
	if bt == ap {
		goto ap
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8))) = 10831
ap:
	cO = *I(p.Add(a, u(g)))
	aq = 0
	bu = Fn64572(m, cO, 128, aq, aq)
	a = m.M
	if bu == aq {
		goto aq
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8))) = 6430
aq:
	y = 26
ar:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[32]))), 0, 1))))
	if bv == 47 {
		goto j
	}
	if bv == 92 {
		goto j
	}
	ar = -1
	bw = y + ar
	if bw != ar {
		y = bw
		goto ar
	}
	as = ar
as:
	cP = *I(p.Add(a, u(g)))
	at = 0
	au = Fn64572(m, cP, 64, at, at)
	a = m.M
	if au == at {
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = 25 - as
	*I(p.Add(a, u(au))) = as + 513228
at:
	cQ = *I(p.Add(a, u(g)))
	av = 0
	aw = Fn64572(m, cQ, 256, av, av)
	a = m.M
	if aw == av {
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = 17
	*I(p.Add(a, u(aw))) = 13678
au:
	*I(p.Add(a, v(u(c))+112)) = c + 744
	cR = Fn9627(m, g, 10831, c+112)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto av
	}
	db = Fn9629(m, g)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto C
ak:
	if l1 == 0 {
		goto aw
	}
	*I(p.Add(a, v(u(c))+160)) = c + 744
	Fn25222(m, l1, 1, 1377, 151137, c+160)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
ax:
	da = *I(p.Add(a, u(q)))
	if da == 33 {
		goto ay
	}
	bC = -7
az:
	o = bC
	goto b
aA:
	br = 433701
	goto an
i:
	bq = x + 4
	if bq != 0 {
		am = bo + am
		x = bq
		goto am
	}
	goto aA
j:
	as = y
	goto as
av:
	cT = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cU = Fn9629(m, g)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	{
		m.ExcTag = u(cT)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto a
aw:
	h = Fn9626(m, c+176)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ax = 0
	bx = Fn64572(m, cY, 65536, ax, ax)
	a = m.M
	if bx == ax {
		goto aB
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8))) = 3
aB:
	cZ = *I(p.Add(a, u(h)))
	ay = 0
	by = Fn64572(m, cZ, 2, ay, ay)
	a = m.M
	if by == ay {
		goto aC
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8))) = 10850
aC:
	c0 = *I(p.Add(a, u(h)))
	az = 0
	bz = Fn64572(m, c0, 128, az, az)
	a = m.M
	if bz == az {
		goto aD
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = 6444
aD:
	z = 26
aE:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[32]))), 0, 1))))
	if bA == 47 {
		goto k
	}
	if bA == 92 {
		goto k
	}
	aA = -1
	bB = z + aA
	if bB != aA {
		z = bB
		goto aE
	}
	aB = aA
aF:
	c1 = *I(p.Add(a, u(h)))
	aC = 0
	aD = Fn64572(m, c1, 64, aC, aC)
	a = m.M
	if aD == aC {
		goto aG
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = 25 - aB
	*I(p.Add(a, u(aD))) = aB + 513228
aG:
	c2 = *I(p.Add(a, u(h)))
	aE = 0
	aF = Fn64572(m, c2, 256, aE, aE)
	a = m.M
	if aF == aE {
		goto aH
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4))) = 17
	*I(p.Add(a, u(aF))) = 13678
aH:
	*I(p.Add(a, v(u(c))+144)) = c + 744
	c3 = Fn9627(m, h, 10850, c+144)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto aI
	}
	c8 = Fn9629(m, h)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ax
k:
	aB = z
	goto aF
aI:
	c5 = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c6 = Fn9629(m, h)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c5)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	goto a
ay:
	bC = -9
	goto az
D:
	l = Fn9626(m, c+176)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aH = 0
	bE = Fn64572(m, dl, 65536, aH, aH)
	a = m.M
	if bE == aH {
		goto aJ
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8))) = 1
aJ:
	dm = *I(p.Add(a, u(l)))
	aI = 0
	bF = Fn64572(m, dm, 2, aI, aI)
	a = m.M
	if bF == aI {
		goto aK
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8))) = 10848
aK:
	dn = *I(p.Add(a, u(l)))
	aJ = 0
	bG = Fn64572(m, dn, 128, aJ, aJ)
	a = m.M
	if bG == aJ {
		goto aL
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8))) = 6343
aL:
	A = 26
aM:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[32]))), 0, 1))))
	if bH == 47 {
		goto l
	}
	if bH == 92 {
		goto l
	}
	aK = -1
	bI = A + aK
	if bI != aK {
		A = bI
		goto aM
	}
	aL = aK
aN:
	do = *I(p.Add(a, u(l)))
	aM = 0
	aN = Fn64572(m, do, 64, aM, aM)
	a = m.M
	if aN == aM {
		goto aO
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4))) = 25 - aL
	*I(p.Add(a, u(aN))) = aL + 513228
aO:
	dp = *I(p.Add(a, u(l)))
	aO = 0
	aP = Fn64572(m, dp, 256, aO, aO)
	a = m.M
	if aP == aO {
		goto aP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4))) = 17
	*I(p.Add(a, u(aP))) = 13678
aP:
	*I(p.Add(a, u(c))) = aG
	dq = Fn9627(m, l, 10848, c)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto aQ
	}
	dv = Fn9629(m, l)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	o = aG
	goto b
l:
	aL = A
	goto aN
aQ:
	ds = i(m.ExcTag)
	dR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dt = Fn9629(m, l)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(dR)
		m.ExcPending = 1
	}
	goto a
f:
	aU = C
	goto I
L:
	dF = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dG = Fn9629(m, n)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	{
		m.ExcTag = u(dF)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
	goto a
}
func Fn53054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, d, aG, bZ, b0, s, b1, b2, aH, b3, Y, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, aI, cd, ce, cf, aJ, cg, N, x, aK, ch, ci, aL i
	var g, cj, Z, aM, ck, aN, cl, cm, aO, cn, co, cp, cq, cr, cs, ct i
	var aa, ab, cu, ac, cv, ad, cw, cx, cy, aP, cz, cA, aQ, cB, cC, cD i
	var cE, cF, cG, ae, af, cH, aR, cI, cJ, cK, cL, cM, cN, cO, cP, cQ i
	var ag, cR, aS, aT, O, ah, E, cS, aU, cT, aV, aW, ai, aj, aX, aY i
	var h, cU, f, aZ, ak, a0, cV, cW, y, a1, a2, al, cX, a3, a4, a5 i
	var F, a6, cY, cZ, a7, c0, a8, c1, c2, c3, c4, c5, c6, am, t, an i
	var a9, c7, c8, ba, bb, ao, w, l, bc, bd, c9, be, da, bf, bg, bh i
	var bi, G, db, dc, dd, bj, de, ap, aq, df, dg, dh, bk, di, bl, dj i
	var dk, P, c, Q, bm, bn, bo, n, dl, dm, bp, dn, do, dp, bq, dq i
	var dr, br, ds, bs, ar, H, bt, z, dt, du, dv, dw, dx, bu, as, K i
	var bv, A, dy, dz, dA, dB, dC, bw, dD, dE, bx, by, o, R, at, bz i
	var dF, T, bA, bB, au, bC, av, bD, bE, aw, dG, bF, dH, dI, dJ, bG i
	var dK, dL, dM, dN, ax, ay, dO, bH, dP, dQ, dR, dS, V, C, bI, bJ i
	var W, bK, bL, az, bM, aA, bN, bO, aB, dT, bP, dU, dV, bQ, dW, dX i
	var dY, dZ, aC, d0, bR, d1, d2, d3, d4, X, d5, aD, d6, d7, d8, d9 i
	var e, ea, bS, aE, L, bT, D, eb, ec, ed, ee, ef, bU, aF, eg, eh i
	var q, r, bV, bW, bX i
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex j
	var ey, ez, eA j
	_, _, _, _, _, _, _, _, _, _, _ = b4, cb, cf, ch, cn, cz, cK, cR, dR, d3, d8
	bY = m.G0
	d = bY - 8320
	m.G0 = d
	switch l3 {
	case 0:
		goto t
	default:
		q = d
		r = 0
	case 2:
		goto u
	}
d:
	m.G0 = q + 8320
	return r
f:
	Fn52819(m, s)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto v
	}
	q = d
	r = aF
	goto d
w:
	Fn9058(m, g)
	a = m.M
	aF = cM
	goto f
u:
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4))) = ag
	*J(p.Add(a, v(u(d))+112)) = 0
	cR = 0
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 18515232, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18515236, 4)))
	if aS == aT {
		P = ag
		c = d
		Q = ag
		goto x
	}
	bV = d + i(k[33])
	O = d + 4236
	ah = aS
y:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if E == 0 {
		goto z
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	aU = E + 16
	Fn53125(m, aU)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		e = d
		goto c
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	if aV == aW {
		goto A
	}
	ai = aV
B:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if aX|aY == 0 {
		goto j
	}
	em = j(*U(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))))
	h = Fn9646(m, d+4224, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		e = d
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4248, 8))) = em
	*I(p.Add(a, v(u(d))+v(k[33]))) = aX
	*J(p.Add(a, v(u(d))+v(k[34]))) = base.I64_extend_i32_u(aY)
	f = *I(p.Add(a, v(u(d))+116))
	aZ = *I(p.Add(a, v(u(d))+120))
	if u(aZ) <= u(f) {
		goto C
	}
	en = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = en
	ak = 8
	a0 = h + ak
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ak)), 0, 4))) = cV
	*J(p.Add(a, u(h))) = 0
	*I(p.Add(a, u(a0))) = 0
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8))) = eo
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(O+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 8))) = ep
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(O+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = cW
	aq = f + 32
k:
	*I(p.Add(a, v(u(d))+116)) = aq
	df = i(*S(p.Add(a, v(u(d))+v(k[35]))))
	if -1 < df {
		goto j
	}
	dg = *I(p.Add(a, u(h)))
	dh = *I(p.Add(a, v(u(d))+v(k[36])))
	Fn9018(m, dg, dh&2147483647)
	a = m.M
j:
	bk = ai + 4
	if bk != aW {
		ai = bk
		goto B
	}
A:
	Fn53127(m, aU)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		e = d
		goto c
	}
z:
	bl = ah + 4
	if bl != aT {
		ah = bl
		goto y
	}
	dj = *I(p.Add(a, v(u(d))+116))
	dk = *I(p.Add(a, v(u(d))+112))
	P = dk
	c = d
	Q = dj
x:
	if Q == P {
		goto D
	}
	bm = 62 - base.I32_clz((Q-P)>>5)<<1
E:
	Fn53137(m, P, Q, bm, 1)
	a = m.M
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if bn == bo {
		goto F
	}
	n = bn
G:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	dm = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if dm < 0 {
		goto H
	}
	bp = n
I:
	*I(p.Add(a, v(u(c))+96)) = bp
	dn = Fn9423(m, c+4224, 4096, 202486, c+96)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		e = c
		goto c
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	*J(p.Add(a, v(u(c))+88)) = ey
	*U(p.Add(a, v(u(c))+84)) = u(ex)
	*I(p.Add(a, v(u(c))+80)) = dp
	bq = c + 128
	dq = Fn9423(m, bq, 4096, 45619, c+80)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		e = c
		goto c
	}
	br = m.T0[l2].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, 11149128, 6, c+4224, dn, bq, dq)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		e = c
		goto c
	}
	bs = n + 32
	if br|base.B2i32(bs == bo) == 0 {
		n = bs
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4224, 4))) = c + 112
	bX = c + i(k[37])
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if H == 0 {
		goto J
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if H == bt {
		bu = H
		goto K
	}
	z = bt + -32
L:
	dt = i(*S(p.Add(a, base.MemoryEA(m, v(u(z+11)), 0, 1))))
	if -1 < dt {
		goto M
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 4)))
	Fn9018(m, du, dv&2147483647)
	a = m.M
M:
	if z != H {
		z = z + -32
		goto L
	}
	dw = *I(p.Add(a, u(bX)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 4)))
	bu = dx
K:
	*I(p.Add(a, v(u(ar))+4)) = H
	Fn9058(m, bu)
	a = m.M
J:
	if br == 0 {
		goto l
	}
m:
	q = c
	r = 1
	goto d
t:
	aG = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4))) = aG
	*I(p.Add(a, v(u(d))+112)) = aG
	bZ = 0
	b0 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if b0 != 0 {
		q = d
		r = bZ
		goto d
	}
	s = Fn52812(m, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 239, 1))))
	if b2 != 1 {
		goto n
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 264, 4)))
	if aH == 0 {
		goto N
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 6321, 1))))
	if b3 != 0 {
		goto n
	}
N:
	Y = 0
	*B(p.Add(a, v(u(s))+239)) = b(Y)
	*I(p.Add(a, v(u(s))+240)) = Y
	b4 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, Y, i(18426988), 4))), base.Ui32(i(1))))
n:
	Fn52818(m, s, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4228, 4))) = 19219
	*I(p.Add(a, v(u(d))+v(k[37]))) = 518332
	ei = *J(p.Add(a, v(u(d))+v(k[37])))
	*J(p.Add(a, v(u(d))+8)) = ei
	Fn52839(m, 18514204, d+8)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	b7 = *I(p.Add(a, k[38]))
	Fn9420(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	b9 = 0
	ca = *I(p.Add(a, k[38]))
	cb = Fn58498(m, ca, b9, d+128, d+112)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	aI = *I(p.Add(a, k[38]))
	cd = Fn9383(m, aI)
	a = m.M
	ce = Fn9401(m, aI)
	a = m.M
	cf = Fn9100(m, cd, base.I64_extend_i32_s(ce))
	a = m.M
	aJ = 0
	cg = *I(p.Add(a, k[38]))
	N = Fn9401(m, cg)
	a = m.M
	if aJ < N {
		goto O
	}
	x = aJ
P:
	aK = 1048577
	if N < aK {
		goto Q
	}
	ch = 0
	ci = *I(p.Add(a, k[39]))
	*I(p.Add(a, k[39])) = ci + 1
	aL = aK
R:
	g = Fn52206(m, aL, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if g != 0 {
		goto S
	}
	Z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Z, i(18514204), 4))), u(Z))
	aM = 1
	ck = base.AtomicLoad32_8u(m, Z, i(18514232))
	if ck != aM {
		aF = aM
		goto f
	}
	aN = 0
	base.AtomicStore32_8(m, aN, i(18514232), aN)
	cl = *I(p.Add(a, k[40]))
	Fn57688(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	aO = 1
	cn = 0
	co = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = co + aO
	aF = aO
	goto f
a:
	return 0
b:
	cO = i(m.ExcTag)
	el = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn52819(m, s)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto T
	}
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(el)
		m.ExcPending = 1
	}
	goto a
O:
	x = N
	goto P
Q:
	aL = x + 1
	goto R
S:
	cp = *I(p.Add(a, k[38]))
	Fn9420(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if 1048575 < N {
		goto U
	}
	cr = *I(p.Add(a, k[38]))
	cs = Fn9393(m, g, 1, x, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	ae = cs
o:
	af = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, af, i(18514204), 4))), u(af))
	cH = base.AtomicLoad32_8u(m, af, i(18514232))
	if cH != 1 {
		goto V
	}
	aR = 0
	base.AtomicStore32_8(m, aR, i(18514232), aR)
	cI = *I(p.Add(a, k[40]))
	Fn57688(m, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	cK = 0
	cL = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = cL + 1
V:
	cM = m.T0[l2].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, 11149128, 6, 9359917, 0, g, ae)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	goto w
U:
	aa = *I(p.Add(a, v(u(d))+112))
	if u(x) <= u(aa) {
		goto g
	}
	ab = *I(p.Add(a, v(u(d))+128))
	if u(aa) <= u(ab) {
		goto g
	}
	if 1048556 < u(x-aa+ab) {
		goto g
	}
	cu = *I(p.Add(a, k[38]))
	ac = Fn9393(m, g, 1, ab, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	ad = g + ac
	cw = 0
	ej = *J(p.Add(a, k[42]))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = ej
	cx = i(*B(p.Add(a, k[43])))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+16)), 0, 1))) = b(cx)
	ek = *J(p.Add(a, k[44]))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad+8)), 0, 8))) = ek
	cy = *I(p.Add(a, k[38]))
	aP = 1048558 - ac
	cz = Fn9399(m, cy, x-aP, cw)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	aQ = ac + 17
	cB = *I(p.Add(a, k[38]))
	cC = Fn9393(m, g+aQ, 1, aP, cB)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	ae = cC + aQ
	goto o
g:
	cE = *I(p.Add(a, k[38]))
	cF = Fn9393(m, g, 1, 1048575, cE)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	ae = cF
	goto o
T:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ea = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4))) = e + 112
	bS = e + 124
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if L == 0 {
		goto W
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	if L == bT {
		bU = L
		goto X
	}
	D = bT + -32
Y:
	eb = i(*S(p.Add(a, base.MemoryEA(m, v(u(D+11)), 0, 1))))
	if -1 < eb {
		goto Z
	}
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 4)))
	Fn9018(m, ec, ed&2147483647)
	a = m.M
Z:
	if D != L {
		D = D + -32
		goto Y
	}
	ee = *I(p.Add(a, u(bS)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 4)))
	bU = ef
X:
	*I(p.Add(a, v(u(aE))+4)) = L
	Fn9058(m, bU)
	a = m.M
W:
	{
		m.ExcTag = u(ea)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto a
C:
	y = *I(p.Add(a, v(u(d))+112))
	a1 = f - y
	a2 = a1 >> 5
	al = a2 + 1
	if u(al) < 134217728 {
		goto aa
	}
	Fn53154(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto e
	}
	goto h
p:
	t = am + a1
	er = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = er
	*J(p.Add(a, u(h))) = 0
	es = *J(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 8))) = es
	an = 8
	a9 = h + an
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+an)), 0, 4))) = c7
	*I(p.Add(a, u(a9))) = 0
	et = *J(p.Add(a, base.MemoryEA(m, v(u(O+an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 8))) = et
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(O+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = c8
	ba = 5
	bb = t - a2<<(uint(ba)%32)
	ao = t + 32
	if y == f {
		ap = y
		goto ab
	}
	w = bb
	l = y
ac:
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = eu
	bc = 8
	bd = l + bc
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+bc)), 0, 4))) = c9
	*J(p.Add(a, u(l))) = 0
	*I(p.Add(a, u(bd))) = 0
	be = 28
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l+be)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+be)), 0, 4))) = da
	bf = 20
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(l+bf)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+bf)), 0, 8))) = ev
	bg = 12
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(l+bg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+bg)), 0, 8))) = ew
	bh = 32
	bi = l + bh
	if bi != f {
		w = w + bh
		l = bi
		goto ac
	}
	G = y
ad:
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(G+11)), 0, 1))))
	if -1 < db {
		goto ae
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(G+8)), 0, 4)))
	Fn9018(m, dc, dd&2147483647)
	a = m.M
ae:
	bj = G + 32
	if bj != f {
		G = bj
		goto ad
	}
	de = *I(p.Add(a, v(u(d))+112))
	ap = de
ab:
	*I(p.Add(a, v(u(d))+120)) = am + F<<(uint(ba)%32)
	*I(p.Add(a, v(u(d))+116)) = ao
	*I(p.Add(a, v(u(d))+112)) = bb
	if ap == 0 {
		aq = ao
		goto k
	}
	Fn9058(m, ap)
	a = m.M
	aq = ao
	goto k
e:
	c3 = i(m.ExcTag)
	eq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 4235, 1))))
	if -1 < c4 {
		goto af
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	c6 = *I(p.Add(a, v(u(d))+v(k[36])))
	Fn9018(m, c5, c6&2147483647)
	a = m.M
af:
	{
		m.ExcTag = u(c3)
		m.ExcVals[0] = v(eq)
		m.ExcPending = 1
	}
	e = d
	goto c
aa:
	a3 = aZ - y
	a4 = a3 >> 4
	if u(al) < u(a4) {
		goto ag
	}
	a5 = al
ah:
	if u(a3) < 2147483616 {
		goto ai
	}
	F = 134217727
aj:
	if F == 0 {
		am = 0
		goto p
	}
	if u(F) < 134217728 {
		goto ak
	}
	a6 = Fn9036(m, 4)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = 9706648
	Fn9040(m, a6, 9706704, 3542)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto e
	}
	goto h
ag:
	a5 = a4
	goto ah
ai:
	F = a5
	goto aj
ak:
	a7 = Fn9055(m, F<<5)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto e
	}
	if a7 != 0 {
		am = a7
		goto p
	}
	a8 = Fn9036(m, 4)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4))) = 9706628
	Fn9040(m, a8, 9706744, 3542)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto e
	}
	goto h
D:
	bm = 0
	goto E
l:
	*I(p.Add(a, v(u(c))+116)) = 19510
	*I(p.Add(a, v(u(c))+112)) = 518332
	ez = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+72)) = ez
	Fn52839(m, 18515164, c+72)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = 0
	bx = *I(p.Add(a, k[45]))
	if bx == dE {
		goto i
	}
	by = 0
	o = bx
	R = by
	at = by
al:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	if bz == 0 {
		V = R
		C = at
		goto q
	}
	dF = i(*B(p.Add(a, v(u(o))+48)))
	if dF != 1 {
		goto am
	}
	V = bz + R
	C = o
q:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 4)))
	if bI != 0 {
		o = bI
		R = V
		at = C
		goto al
	}
	if C == 0 {
		goto i
	}
	bJ = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if bK == bJ {
		aB = bJ
		goto an
	}
	bL = 0
	az = W
	bM = bK
ao:
	if bM&255 == 47 {
		goto ap
	}
	aA = bL
aq:
	bN = az + 1
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 1))))
	if bO != 0 {
		bL = aA
		az = bN
		bM = bO
		goto ao
	}
	aB = aA
an:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	*I(p.Add(a, v(u(c))+36)) = dT
	if aB != 0 {
		goto ar
	}
	bP = 0
as:
	*I(p.Add(a, v(u(c))+32)) = W + bP
	dU = Fn9423(m, c+4224, 4096, 47731, c+32)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		e = c
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = V
	bQ = c + 128
	dW = Fn9423(m, bQ, 4096, 47721, c+16)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto r
	}
	dY = m.T0[l2].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, 11149128, 6, c+4224, dU, bQ, dW)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto r
	}
	if dY == 0 {
		goto i
	}
	aC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aC, i(18515164), 4))), u(aC))
	d0 = base.AtomicLoad32_8u(m, aC, i(18515192))
	if d0 != 1 {
		goto m
	}
	bR = 0
	base.AtomicStore32_8(m, bR, i(18515192), bR)
	d1 = *I(p.Add(a, k[46]))
	Fn57688(m, d1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = 0
	d4 = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = d4 + 1
	goto m
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4224, 4))) = c + 112
	bW = c + i(k[37])
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if K == 0 {
		goto at
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if K == bv {
		bw = K
		goto au
	}
	A = bv + -32
av:
	dy = i(*S(p.Add(a, base.MemoryEA(m, v(u(A+11)), 0, 1))))
	if -1 < dy {
		goto aw
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 4)))
	Fn9018(m, dz, dA&2147483647)
	a = m.M
aw:
	if A != K {
		A = A + -32
		goto av
	}
	dB = *I(p.Add(a, u(bW)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 4)))
	bw = dC
au:
	*I(p.Add(a, v(u(as))+4)) = K
	Fn9058(m, bw)
	a = m.M
at:
	goto l
H:
	bp = dl
	goto I
i:
	X = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, X, i(18515164), 4))), u(X))
	d5 = base.AtomicLoad32_8u(m, X, i(18515192))
	if d5 != 1 {
		q = c
		r = X
		goto d
	}
	aD = 0
	base.AtomicStore32_8(m, aD, i(18515192), aD)
	d6 = *I(p.Add(a, k[46]))
	Fn57688(m, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = 0
	d9 = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = d9 + 1
	q = c
	r = aD
	goto d
am:
	T = *I(p.Add(a, v(u(o))+32))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if bA != 0 {
		goto ax
	}
	aw = 0
ay:
	dG = *I(p.Add(a, v(u(o))+36))
	*I(p.Add(a, v(u(c))+68)) = dG
	if aw != 0 {
		goto az
	}
	bF = 0
aA:
	*I(p.Add(a, v(u(c))+64)) = T + bF
	dH = Fn9423(m, c+4224, 4096, 47735, c+64)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		e = c
		goto c
	}
	dJ = *I(p.Add(a, v(u(o))+56))
	*I(p.Add(a, v(u(c))+48)) = dJ
	bG = c + 128
	dK = Fn9423(m, bG, 4096, 47721, c+48)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto s
	}
	dM = m.T0[l2].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, 11149128, 6, c+4224, dH, bG, dK)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto s
	}
	if dM == 0 {
		V = R
		C = at
		goto q
	}
	ax = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ax, i(18515164), 4))), u(ax))
	ay = 1
	dO = base.AtomicLoad32_8u(m, ax, i(18515192))
	if dO != ay {
		q = c
		r = ay
		goto d
	}
	bH = 0
	base.AtomicStore32_8(m, bH, i(18515192), bH)
	dP = *I(p.Add(a, k[46]))
	Fn57688(m, dP)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = 0
	dS = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = dS + 1
	q = c
	r = ay
	goto d
ax:
	bB = 0
	au = T
	bC = bA
aB:
	if bC&255 == 47 {
		goto aC
	}
	av = bB
aD:
	bD = au + 1
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))))
	if bE != 0 {
		bB = av
		au = bD
		bC = bE
		goto aB
	}
	aw = av
	goto ay
aC:
	av = au
	goto aD
az:
	bF = aw - T + 1
	goto aA
s:
	goto a
ap:
	aA = az
	goto aq
ar:
	bP = aB - W + 1
	goto as
r:
	goto a
v:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int64, l11 int32, l12 int32) int32 {
	a := m.M
	var l, bz, bA, y, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM j
	var s, ax, ay, az, aA, aB, aC, aD, bN j
	var R, bO, c, bP, bQ, aE, ao, d, f, n, bR, o, C, bS, aF, q i
	var bT, aG, bU, t, bV, bW, bX, bY, bZ, T, b0, b1, b2, b3, b4, aH i
	var aI, aJ, aK, b5, b6, b7, b8, b9, aL, aM, ca, ap, aN, aO, cb, cc i
	var r, aq, U, cd, ce, cf, cg, aP, ch, aQ, ci, cj, ck, ar, cl, cm i
	var cn, aR, co, aS, cp, cq, cr, aT, aU, cs, ct, cu, cv, as, V, cw i
	var aV, cx, e, h, g, w, N, cy, cz, cA, cB, cC, cD, cE, cF, z i
	var cG, cH, D, W, cI, at, cJ, aW, aX, aY, cK, aZ, cL, cM, cN, cO i
	var cP, a0, a1, a2, a3, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, E i
	var c0, a4, c1, c2, c3, c4, c5, c6, X, a5, c7, a6, c8, c9, da, db i
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr i
	var ds, a7, dt, a8, du, dv, dw, dx, dy, dz, O, dA, dB, dC, dD, Y i
	var dE, dF, a9, dG, ba, dH, bb, dI, dJ, dK, bc, dL, dM, dN, dO, dP i
	var bd, dQ, dR, dS, Z, aa, dT, be, P, bf, bg, bh, bi, dU, ab, ac i
	var dV, F, bj, ad, ae, dW, bk, bl, Q, bm, bn, dX, dY, af, ag, ah i
	var ai, aj, ak, dZ, au, d0, bo, d1, bp, d2, d3, bq, d4, d5, d6, d7 i
	var d8, d9, al, br, bs, bt, am, bu, bv, bw, ea, eb, ec, ed, ee, x i
	var A, G, K, L, ef, eg, eh, av, bx, ei, aw, by, ej, an i
	_, _, _, _ = cq, cJ, d0, eb
	l = l9
	R = 0
	bO = m.G0
	c = bO - 144
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = R
	if l8 == R {
		aE = R
		goto r
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 44, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 48, 4)))
	aE = bQ
r:
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ao
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	bR = *I(p.Add(a, v(u(f))+64))
	if bR != 0 {
		goto s
	}
	o = ao
t:
	C = Fn54379(m, l0|32, l1, l2, l3, l6, l7, l8, l, l11)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aF = C + -1001
	if 3 < u(aF) {
		goto u
	}
	if aF != 2 {
		goto v
	}
u:
	x = C
	A = R
	G = f
	K = n
	L = o
c:
	if C == 1004 {
		goto e
	}
	if L == 0 {
		goto e
	}
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	if ef&64 != 0 {
		goto e
	}
	eg = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 64, 2))))
	if eg != 0 {
		goto e
	}
	Fn56597(m, G, l11)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
e:
	if A == 0 {
		an = x
		goto g
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	Fn59059(m, av)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if bx == 0 {
		an = x
		goto g
	}
	aw = bx
w:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	Fn59057(m, av, aw)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if by != 0 {
		aw = by
		goto w
	}
	an = x
g:
	m.G0 = c + 144
	return an
s:
	o = f + 64
	goto t
v:
	*I(p.Add(a, v(u(c))+112)) = 3859
	*I(p.Add(a, v(u(c))+108)) = 507200
	q = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = q
	bT = *I(p.Add(a, u(l2)))
	bz = *J(p.Add(a, v(u(c))+108))
	*J(p.Add(a, v(u(c))+64)) = bz
	aG = Fn59087(m, q, d, bT, -1, c+64, l3)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = aG
	t = Fn58298(m, q, d, aG, l4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn58434(m, t, d, l6, 0, l4)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+-5)), 0, 1))))
	if bX&64 != 0 {
		goto l
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if bY&100663296 != 33554432 {
		goto l
	}
	Fn54520(m, t, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
l:
	T = Fn54365(m, d, t)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if 16383 < u(T) {
		goto h
	}
	b1 = i(*B(p.Add(a, v(u(f))+14)))
	if b1&2 == 0 {
		goto x
	}
	b2 = *I(p.Add(a, v(u(f))+8))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if b4&4 != 0 {
		goto y
	}
	aH = 10
z:
	aI = b2&131071 - i(u(b3)>>(uint(aH)%32))<<1&2046
	aJ = 121
	if aJ < aI {
		goto A
	}
	aK = aJ
B:
	if u(aK+-121) <= u(T+-2) {
		goto h
	}
	b5 = 0
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(T) < u(i(u(b6+-132)>>1)) {
		r = b5
		goto i
	}
h:
	aM = Fn54516(m, d, l6, t)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aM != 0 {
		r = aM
		goto i
	}
	ap = 0
	aN = 34
	aO = *I(p.Add(a, v(u(c))+116))
	if aO == ap {
		x = aN
		A = ap
		G = f
		K = n
		L = o
		goto c
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn53483(m, cb, aO)
	a = m.M
	cc = m.ExcPending
	if cc == 0 {
		x = aN
		A = ap
		G = f
		K = n
		L = o
		goto c
	}
a:
	return 0
i:
	aq = *I(p.Add(a, v(u(l1))+8))
	U = *I(p.Add(a, u(l1)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 32, 1))))
	if cd&64 != 0 {
		goto C
	}
	ce = *I(p.Add(a, v(u(l1))+16))
	cf = Fn57010(m, l0, ce, aq, U, l8, l11)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ar = cf
D:
	if ar != 10 {
		x = ar
		A = r
		G = f
		K = n
		L = o
		goto c
	}
	if C != 1001 {
		goto E
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	cm = Fn53374(m, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+76)) = 3920
	*I(p.Add(a, v(u(c))+72)) = 507200
	bA = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+56)) = bA
	aR = cm + 128
	Fn58611(m, aR, 0, c+56)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aS = Fn53755(m, l11, 8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = aR
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = 128
E:
	cq = Fn56670(m, aE, d, l6, l11)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aT = l0 & 1
	if aT == 0 {
		e = l1
		h = f
		g = n
		w = o
		N = q
		goto f
	}
	aU = *I(p.Add(a, u(l2)))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 11, 1))))
	if cs&64 == 0 {
		e = l1
		h = f
		g = n
		w = o
		N = q
		goto f
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 49, 1))))
	if cu&128 != 0 {
		e = l1
		h = f
		g = n
		w = o
		N = q
		goto f
	}
	*I(p.Add(a, v(u(c))+104)) = -1
	*I(p.Add(a, v(u(c))+96)) = 4
	*I(p.Add(a, v(u(c))+92)) = f
	*I(p.Add(a, v(u(c))+88)) = aU
	*I(p.Add(a, v(u(c))+80)) = d
	*I(p.Add(a, v(u(c))+72)) = l11
	*I(p.Add(a, v(u(c))+84)) = q
	*I(p.Add(a, v(u(c))+76)) = l12
	Fn56664(m, c+72, l, l10, l6, 1, r)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 8, 4)))
	if q == as {
		e = l1
		h = f
		g = n
		w = o
		N = q
		goto f
	}
	*I(p.Add(a, v(u(c))+128)) = as
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 16, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 4)))
	if cw != 0 {
		goto F
	}
	aV = 0
G:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 184, 4)))
	e = l12
	h = V
	g = cx
	w = aV
	N = as
f:
	if C != 1001 {
		goto H
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	cA = Fn53299(m, c+116, cy, i(u(cz)>>4)+3, aT<<1, l11, 2)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		x = 14
		A = r
		G = h
		K = g
		L = w
		goto c
	}
H:
	if l0&4 != 0 {
		goto I
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC)), 49, 1))))
	if cD&128 == 0 {
		y = *J(p.Add(a, v(u(c))+120))
		bB = j(v(y) >> 32)
		cE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
		cF = Fn54282(m, d, 2)
		a = m.M
		z = *I(p.Add(a, base.MemoryEA(m, v(u(cE+cF*20)), 0, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(z)), 6, 1))) = b(y)
		bC = j(v(y) >> 16)
		bD = j(v(y) >> 24)
		bE = j(v(y) >> 40)
		bF = j(v(y) >> 48)
		bG = j(v(y) >> 8)
		*B(p.Add(a, v(u(z))+5)) = b(bG)
		*B(p.Add(a, v(u(z))+4)) = b(bC)
		*B(p.Add(a, v(u(z))+3)) = b(bD)
		*B(p.Add(a, v(u(z))+2)) = b(bB)
		*B(p.Add(a, v(u(z))+1)) = b(bE)
		*B(p.Add(a, u(z))) = b(bF)
		bH = j(v(l) >> 32)
		cG = *I(p.Add(a, v(u(t))+8))
		cH = Fn54282(m, d, 1)
		a = m.M
		D = *I(p.Add(a, base.MemoryEA(m, v(u(cG+cH*20)), 0, 4)))
		bI = j(v(l) >> 8)
		bJ = j(v(l) >> 16)
		bK = j(v(l) >> 24)
		bL = j(v(l) >> 40)
		*B(p.Add(a, base.MemoryEA(m, v(u(D)), 5, 1))) = b(l)
		*B(p.Add(a, v(u(D))+4)) = b(bI)
		*B(p.Add(a, v(u(D))+3)) = b(bJ)
		*B(p.Add(a, v(u(D))+2)) = b(bK)
		*B(p.Add(a, v(u(D))+1)) = b(bH)
		*B(p.Add(a, u(D))) = b(bL)
	}
I:
	if w != 0 {
		a2 = 0
		goto J
	}
	W = 0
	cI = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	cJ = base.B2i32(at < W)
	if at < W {
		goto K
	}
	aW = -137
L:
	aX = cI + aW
	if at < W {
		goto M
	}
	aY = -125
N:
	cK = i(*B(p.Add(a, v(u(g))+40)))
	aZ = 8
	cL = i(*B(p.Add(a, v(u(g))+41)))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 46, 1))))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 47, 1))))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 55, 1))))
	cP = i(*B(p.Add(a, v(u(g))+54)))
	a0 = aX - (aY + (cK<<(uint(aZ)%32) | cL) - (cM<<(uint(aZ)%32) | cN) + i(u(cO<<1|cP<<9+5)>>2))
	if u(aX) < u(a0) {
		goto O
	}
	a1 = a0
P:
	a2 = a1
J:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 49, 1))))
	if cQ&128 != 0 {
		goto m
	}
	cR = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 84, 4)))
	if a3 == cS {
		goto m
	}
	Fn56986(m, h, N)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
m:
	Fn53848(m, e)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *I(p.Add(a, u(l2)))
	Fn57713(m, e+4, d, cV, l11)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	cY = Fn54357(m, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+8)) = cY
	E = Fn54380(m, e, t, l2, l3, l11)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+128)) = E
	if E == 0 {
		goto Q
	}
	*I(p.Add(a, v(u(e))+8)) = E
	a4 = *I(p.Add(a, v(u(d))+20))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 49, 1))))
	if c1&128 != 0 {
		X = E
		goto n
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 84, 4)))
	if a4 == c3 {
		X = E
		goto n
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Fn56987(m, c4, E, h)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *I(p.Add(a, v(u(c))+128))
	X = c6
n:
	a5 = *I(p.Add(a, u(l2)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 4)))
	if c7 < 0 {
		goto R
	}
	a6 = -6
S:
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+a6)), 0, 1))))
	if c8&32 != 0 {
		goto T
	}
	*I(p.Add(a, v(u(c))+104)) = -1
	*I(p.Add(a, v(u(c))+96)) = 4
	*I(p.Add(a, v(u(c))+92)) = h
	*I(p.Add(a, v(u(c))+88)) = a5
	*I(p.Add(a, v(u(c))+84)) = X
	*I(p.Add(a, v(u(c))+80)) = d
	*I(p.Add(a, v(u(c))+76)) = l12
	*I(p.Add(a, v(u(c))+72)) = l11
	Fn54376(m, c+72)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
T:
	da = Fn54382(m, e, i(u(l0)>>3)&base.B2i32(r != 0), l11)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 0 {
		goto d
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	if dc&64 != 0 {
		goto d
	}
	dd = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 2))))
	if dd != 0 {
		goto d
	}
	de = *I(p.Add(a, v(u(d))+20))
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(de)), 49, 1))))
	if df&1 != 0 {
		goto d
	}
	if w == 0 {
		goto U
	}
	Fn56597(m, h, l11)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
d:
	if r != 0 {
		goto b
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if di&1 != 0 {
		goto b
	}
	dj = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 2))))
	if dj != 0 {
		goto b
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 46, 1))))
	if dk&192 != 0 {
		goto b
	}
	Fn57566(m, l11, d+472, 384)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
b:
	bq = *I(p.Add(a, v(u(c))+116))
	if bq == 0 {
		goto V
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn53483(m, d4, bq)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
V:
	*I(p.Add(a, u(l5))) = r
	an = 10
	goto g
x:
	b7 = 0
	b8 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if -1 < b9 {
		goto W
	}
	aL = -132
X:
	if u(T) < u(i(u(b8+aL)>>1)) {
		r = b7
		goto i
	}
	goto h
y:
	aH = 20
	goto z
A:
	aK = aI
	goto B
W:
	aL = -137
	goto X
C:
	aP = *I(p.Add(a, u(l2)))
	if l0&2 != 0 {
		goto Y
	}
	ch = *I(p.Add(a, v(u(l1))+16))
	aQ = Fn57008(m, l0, ch, aq, U, aP, l8)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aQ != 10 {
		x = aQ
		A = r
		G = f
		K = n
		L = o
		goto c
	}
Y:
	cj = Fn58753(m, l0, 2, l8, U, 0, l6, l7, aq, aP, c+120)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ar = cj
	goto D
F:
	aV = V + 64
	goto G
K:
	aW = -132
	goto L
M:
	aY = -120
	goto N
O:
	a1 = W
	goto P
Z:
	Fn58989(m, 1435393, 507200, 3766)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	al = *I(p.Add(a, v(u(ac))+34))
	br = 24
	bs = 65280
	bt = 8
	am = *I(p.Add(a, v(u(ac))+4))
	bu = 24
	bv = 65280
	bw = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = am<<(uint(bu)%32) | am&bv<<(uint(bw)%32) | (i(u(am)>>(uint(bw)%32))&bv | i(u(am)>>(uint(bu)%32)))
	*I(p.Add(a, v(u(c))+28)) = al<<(uint(br)%32) | al&bs<<(uint(bt)%32) | (i(u(al)>>(uint(bt)%32))&bs | i(u(al)>>(uint(br)%32)))
	*I(p.Add(a, v(u(c))+16)) = F
	*I(p.Add(a, v(u(c))+24)) = P
	*I(p.Add(a, v(u(c))+20)) = (ab + -1) & P
	ea = *I(p.Add(a, k[47]))
	eb = Fn9386(m, ea, 1557723, c+16)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn58989(m, 204746, 507200, 4113)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn58989(m, 795263, 507200, 4112)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn58989(m, 502297, 507200, 4111)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn58989(m, 764757, 507200, 4070)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if C != 1002 {
		goto af
	}
	if w == 0 {
		goto ae
	}
af:
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	if dm&64 != 0 {
		goto j
	}
	dn = *I(p.Add(a, v(u(d))+20))
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(dn)), 49, 1))))
	if do&1 != 0 {
		goto j
	}
	dp = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 2))))
	if dp != 0 {
		goto j
	}
	Fn56592(m, h, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
j:
	if r == 0 {
		goto o
	}
	dr = *I(p.Add(a, v(u(d))+20))
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(dr)), 49, 1))))
	if ds&128 != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+76)) = 4096
	*I(p.Add(a, v(u(c))+72)) = 507200
	bM = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+48)) = bM
	a7 = d + 472
	Fn58614(m, a7, 0, c+48)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a8 = Fn53755(m, l11, 8)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4))) = a7
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4))) = 256
o:
	dv = 0
	dw = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	dx = *I(p.Add(a, v(u(e))+8))
	dy = Fn54370(m, 7, e, l2, l3, t, c+128, c+132, dv, l11)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(c))+128))
	if O == 0 {
		goto ad
	}
	if dy != 10 {
		goto ac
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if dA != 0 {
		goto ab
	}
	*I(p.Add(a, v(u(e))+8)) = O
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if dB&576 == 64 {
		goto k
	}
	dC = *I(p.Add(a, v(u(d))+20))
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(dC)), 49, 1))))
	if dD&1 != 0 {
		goto k
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 184, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(dE)), 56, 8)))
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	if v(l) <= v(s<<(uint(ax)%64)|s&ay<<(uint(az)%64)|(s&aA<<(uint(aB)%64)|s&aC<<(uint(aD)%64))|(j(v(s)>>(uint(aD)%64))&aC|j(v(s)>>(uint(aB)%64))&aA|(j(v(s)>>(uint(az)%64))&ay|j(v(s)>>(uint(ax)%64))))) {
		goto k
	}
	dF = *I(p.Add(a, v(u(Y))+64))
	if dF != 0 {
		goto ag
	}
	a9 = 0
ah:
	Fn57718(m, Y, a9, l, l11)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
k:
	ba = *I(p.Add(a, u(l2)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4)))
	if dH < 0 {
		goto ai
	}
	bb = -6
aj:
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+bb)), 0, 1))))
	if dI&32 != 0 {
		goto ak
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(c))+104)) = -1
	*I(p.Add(a, v(u(c))+96)) = 4
	*I(p.Add(a, v(u(c))+92)) = dJ
	*I(p.Add(a, v(u(c))+88)) = ba
	*I(p.Add(a, v(u(c))+84)) = O
	*I(p.Add(a, v(u(c))+80)) = d
	*I(p.Add(a, v(u(c))+76)) = 0
	*I(p.Add(a, v(u(c))+72)) = l11
	Fn54376(m, c+72)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
ak:
	bc = *I(p.Add(a, v(u(d))+20))
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 49, 1))))
	if dL&128 != 0 {
		goto p
	}
	dM = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 84, 4)))
	if bc == dN {
		goto p
	}
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Fn56987(m, dO, O, h)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
p:
	switch (dw+-1)&dx + -99 {
	case 0, 2:
		goto b
	default:
	}
	bd = *I(p.Add(a, v(u(d))+20))
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 49, 1))))
	if dQ&128 != 0 {
		goto b
	}
	dR = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 84, 4)))
	if bd == dS {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 184, 4)))
	dT = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 42, 1))))
	if dT < 0 {
		goto al
	}
	be = 101
am:
	P = aa + be
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+-2)), 0, 2))))
	bg = 8
	bh = bf<<(uint(bg)%32) | i(u(bf)>>(uint(bg)%32))
	bi = bh & 65535
	dU = 0
	ab = *I(p.Add(a, k[48]))
	ac = P & (dU - ab)
	dV = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 42, 1))))
	if -1 < dV {
		F = bi
		goto q
	}
	if bh&65535 != 0 {
		goto an
	}
	F = 0
q:
	if u(ab) <= u(F) {
		goto aa
	}
	if F != 0 {
		goto ao
	}
	bj = 0
ap:
	ad = *I(p.Add(a, v(u(c))+128))
	if bj != ad {
		goto b
	}
	ae = *I(p.Add(a, v(u(aa))+8))
	dW = *I(p.Add(a, u(Z)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = dW
	bk = 24
	bl = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = ae<<(uint(bk)%32) | ae&bl<<(uint(Q)%32) | (i(u(ae)>>(uint(Q)%32))&bl | i(u(ae)>>(uint(bk)%32)))
	*I(p.Add(a, v(u(c))+76)) = 3764
	*I(p.Add(a, v(u(c))+72)) = 507200
	bN = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+8)) = bN
	bm = 0
	bn = Fn53750(m, c+136, Z+Q, Q, bm, 4, c+Q, l11, bm)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 184, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 12, 4)))
	ag = 24
	ah = 65280
	ai = 8
	aj = *I(p.Add(a, v(u(aa))+4))
	if af<<(uint(ag)%32)|af&ah<<(uint(ai)%32)|(i(u(af)>>(uint(ai)%32))&ah|i(u(af)>>(uint(ag)%32))) != aj<<(uint(ag)%32)|aj&ah<<(uint(ai)%32)|(i(u(aj)>>(uint(ai)%32))&ah|i(u(aj)>>(uint(ag)%32))) {
		goto Z
	}
	ak = 0
	dZ = *I(p.Add(a, k[48]))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u((ak-dZ)&ad)), 42, 1))))
	d0 = base.B2i32(au < ak)
	if au < ak {
		goto aq
	}
	bo = -5
ar:
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+bo)), 0, 1))))
	if au < ak {
		goto as
	}
	bp = -4
at:
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+bp)), 0, 1))))
	Fn56979(m, bn, Z, 1, i(u(d1<<8|d2)>>3))
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto b
R:
	a6 = -5
	goto S
U:
	Fn56595(m, h, a2, l11)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto d
ag:
	a9 = Y + 64
	goto ah
ai:
	bb = -5
	goto aj
al:
	be = 99
	goto am
an:
	F = (ab + -1) & (P + bi)
	goto q
ao:
	bj = ac + F
	goto ap
aq:
	bo = -4
	goto ar
as:
	bp = -3
	goto at
}
func Fn54597(m *base.Module) int32 {
	var f u
	a := m.M
	var bq, b, br, bs, am, an, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var ao, ap, y, K, bD, bE, bF, bG, bH, bI, aq, ar, as, o, L, bJ i
	var q, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var bZ, b0, b1, b2, N, b3, at, b4, b5, b6, b7, b8, b9, ca, cb, cc i
	var cd, au, c, ce, av, cf, cg, ch, O, ci, cj, aw, ax, ck, cl, cm i
	var P, cn, ay, co, Q, cp, az, cq, cr, aA, aB, cs, ct, cu, cv, cw i
	var cx, cy, cz, aC, w, aD, aE, cA, cB, cC, cD, cE, cF, cG, cH, cI i
	var cJ, cK, aF, cL, cM, aG, aH, x, R, r, z, d, cN, aI, cO, cP i
	var T, cQ, V, cR, cS, cT, cU, aJ, aK, A, cV, g, cW, cX, W, aL i
	var aM, aN, cY, cZ, c0, aO, c1, s, c2, aP, c3, c4, c5, aQ, c6, X i
	var Y, Z, aR, aS, aa, ab, aT, c7, c8, aU, C, c9, da, db, dc, dd i
	var ac, aV, ad, l, de, aW, df, dg, dh, aX, D, di, n, dj, dk, ae i
	var aY, aZ, a0, dl, a1, a2, dm, dn, do, dp, dq, dr, ds, E, dt, a3 i
	var du, dv, a4, F, dw, a5, dx, a6, dy, dz, dA, a7, dB, e, G, a8 i
	var a9, ba, af, dC, bb, bc, bd, be, t, dD, bf, dE, dF, bg, ag, bh i
	var bi, ah, dG, dH, bj, ai, aj, dI, bk, bl, dJ, dK, dL, dM, ak, dN i
	var dO, dP, dQ i
	var bm, dR, al, dS, dT, bn, dU, bo, bp j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bu, bB, bK, bM, bQ, bS, bV, bX, bZ, b1, b4, b7, b9, cb, cg, ct
	_, _, _, _, _, _ = cw, c0, da, dh, dm, dS
	bq = m.G0
	b = bq - 320
	m.G0 = b
	br = 0
	bs = *I(p.Add(a, base.MemoryEA(m, 0, 14853832, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, 0, 14853839, 1))))
	if am < br {
		goto l
	}
	an = am
m:
	if an != 0 {
		goto n
	}
	Fn58989(m, 1464797, 507107, 2753)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bu = 0
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 18407728, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 18407732, 4)))
	if bv == bw {
		goto o
	}
	Fn58989(m, 1464576, 507107, 2754)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
l:
	an = bs
	goto m
o:
	by = 0
	bz = *I(p.Add(a, k[49]))
	if bz == by {
		goto p
	}
	Fn58989(m, 1085225, 507107, 2755)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
p:
	bB = 0
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	ao = bC << 1
	ap = 4
	if u(ap) < u(ao) {
		goto q
	}
	y = ap
r:
	*I(p.Add(a, k[49])) = y
	K = *I(p.Add(a, k[50]))
	if K != 0 {
		goto s
	}
	Fn58989(m, 1088660, 507107, 2763)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
q:
	y = ao
	goto r
s:
	bE = *I(p.Add(a, k[51]))
	if bE != 0 {
		goto t
	}
	Fn58989(m, 1088680, 507107, 2764)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
t:
	if u(K) < u(y) {
		goto u
	}
	Fn54593(m, 18407728, y)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	o = 1
v:
	L = Fn52838(m, b+160, 3, 13566)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 11150376
	q = L + 4
	bK = Fn9639(m, q, 1538704, 27)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = 0
	bN = *I(p.Add(a, k[52]))
	bO = *I(p.Add(a, k[53]))
	bP = base.I32_div_s(bN-bO, i(20))
	bQ = Fn8123(m, q, bP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn9639(m, q, 1018533, 29)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, k[50]))
	bV = Fn8123(m, q, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn9639(m, q, 1019223, 20)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn8119(m, q, o)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn59015(m, L)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	N = Fn52838(m, b+160, 3, 13565)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 11150376
	at = N + 4
	b4 = Fn9639(m, at, 1545928, 40)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, k[51]))
	b7 = Fn8123(m, at, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn59015(m, N)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 0
	cc = *I(p.Add(a, k[51]))
	*I(p.Add(a, k[54])) = cc * o
	cd = *I(p.Add(a, k[52]))
	au = *I(p.Add(a, k[53]))
	c = au
w:
	if c == cd {
		goto x
	}
	ce = base.I32_div_s(c-au, i(20))
	av = Fn54594(m, ce, c, 106, 6)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto c
	}
	if av != 10 {
		bl = av
		goto i
	}
	cg = 0
	ch = *I(p.Add(a, k[51]))
	O = ch * o
	ci = *I(p.Add(a, k[52]))
	cj = *I(p.Add(a, k[53]))
	aw = ci - cj
	ax = 20
	ck = base.I32_div_s(aw, ax)
	if aw != ax {
		goto y
	}
	P = O + 512
j:
	cn = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	ay = Fn54570(m, c, P, cn&131071)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto c
	}
	if ay != 10 {
		bl = ay
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bm = 0
	dR = Fn9101(m, Q, bm, 1)
	a = m.M
	al = Fn9101(m, Q, bm, 2)
	a = m.M
	dS = Fn9101(m, Q, dR, 0)
	a = m.M
	cp = *I(p.Add(a, k[55]))
	az = cp & 131071
	if al == 0 {
		goto z
	}
	dT = base.I64_rem_u_s(al, base.I64_extend_i32_u(az))
	if dT == 0 {
		goto A
	}
z:
	cq = *I(p.Add(a, v(u(c))+4))
	cr = i(*S(p.Add(a, v(u(c))+15)))
	if cr < 0 {
		goto B
	}
	aA = c + 4
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = aA
	*J(p.Add(a, v(u(b))+160)) = al
	*I(p.Add(a, v(u(b))+4)) = az
	aB = Fn54595(m, b+8, 2, 13564, b+316, b+160, b+4)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = 11150336
	ct = Fn59015(m, aB)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
A:
	Fn54568(m, c, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	c = c + 20
	goto w
u:
	Fn54593(m, 18407728, K)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 0
	aq = *I(p.Add(a, k[49]))
	ar = *I(p.Add(a, k[50]))
	as = base.I32_div_u_s(aq, ar)
	o = as + base.B2i32(aq-as*ar != bI)
	goto v
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 320
	return ak
D:
	dK = *I(p.Add(a, k[56]))
	if dK != 2 {
		ak = 10
		goto g
	}
	dL = Fn54598(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto c
	}
	ak = dL
	goto g
i:
	Fn54563(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto c
	}
	ak = bl
	goto g
x:
	cw = 0
	cx = *I(p.Add(a, k[52]))
	cy = *I(p.Add(a, k[53]))
	cz = base.I32_div_s(cx-cy, i(20))
	aC = 1
	w = aC
E:
	if u(w) < u(cz*o+aC) {
		w = w << 1
		goto E
	}
	aD = 2
	if u(aD) < u(w) {
		goto F
	}
	aE = aD
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = aE
	cA = 0
	cB = *I(p.Add(a, k[57]))
	if cB == cA {
		goto H
	}
	Fn58989(m, 203529, 507107, 2265)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto d
	}
	goto b
y:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if cl&1 == 0 {
		P = O
		goto j
	}
	cm = base.I32_div_u_s(i(512), i(u(ck)>>1))
	P = cm + O
	goto j
B:
	aA = cq
	goto C
F:
	aE = w
	goto G
H:
	cD = Fn54578(m, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto d
	}
	cF = 0
	*I(p.Add(a, k[57])) = cD
	cG = *I(p.Add(a, k[58]))
	if cG == cF {
		goto I
	}
	Fn58989(m, 203449, 507107, 2274)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto d
	}
	goto b
I:
	cI = Fn54578(m, b+160)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto d
	}
	cK = 0
	*I(p.Add(a, k[58])) = cI
	aF = *I(p.Add(a, k[51]))
	cL = *I(p.Add(a, k[52]))
	cM = *I(p.Add(a, k[53]))
	aG = aF
	aH = cK
	x = cM
J:
	if x == cL {
		goto K
	}
	R = aG
	r = aH
	z = 0
L:
	if u(aF*o) <= u(z) {
		goto M
	}
	d = Fn9055(m, 176)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	if d != 0 {
		goto N
	}
	aI = Fn9036(m, 4)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = 9706628
	Fn9040(m, aI, 9706744, 3542)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto d
	}
	goto b
K:
	c1 = *I(p.Add(a, k[59]))
	if c1 != 0 {
		goto O
	}
	s = Fn9055(m, 272)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto c
	}
	if s != 0 {
		goto P
	}
	aP = Fn9036(m, 4)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = 9706628
	Fn9040(m, aP, 9706744, 3542)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
	goto b
M:
	aG = R
	aH = r
	x = x + 20
	goto J
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = x
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = T
	*H(p.Add(a, v(u(d))+32)) = h(r)
	*I(p.Add(a, u(d))) = 11155732
	cQ = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	V = cQ & 131071
	*I(p.Add(a, v(u(d))+8)) = V
	bn = base.I64_extend_i32_u(V * z)
	*J(p.Add(a, v(u(d))+16)) = bn
	*J(p.Add(a, v(u(d))+24)) = bn + base.I64_extend_i32_u(V*R)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(172), 4))), u(T))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = d
	cR = *I(p.Add(a, k[52]))
	cS = *I(p.Add(a, k[53]))
	cT = base.I32_div_s(cR-cS, i(20))
	if u(cT) < 2 {
		goto Q
	}
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aJ = base.B2i32(cU&1 == 0)
R:
	if aJ != 0 {
		goto S
	}
	aK = 18407756
T:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
U:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	cV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(136), 4)))))
	g = cV
V:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 64, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 68, 4)))
	W = cW + cX&g<<3
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4)))))
	if aL != g {
		goto W
	}
	aM = g + 1
	aN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(136), 4))), base.Ui32(g), base.Ui32(aM)))
	if aN == g {
		goto X
	}
	g = aN
	goto V
f:
	return 0
Q:
	aJ = base.B2i32(r&1 == 0)
	goto R
S:
	aK = 18407760
	goto T
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = d
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), u(aM))
	Fn54579(m, b+316)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto d
	}
	c0 = 0
	*I(p.Add(a, k[60])) = r & 65535
	aO = *I(p.Add(a, k[51]))
	R = aO
	r = r + 1
	z = aO + z
	goto L
Y:
	Fn58989(m, 116002, 507107, 2307)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto d
	}
	goto b
W:
	if g <= aL {
		goto U
	}
	goto Y
P:
	aQ = Fn9055(m, 4112)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = 4096
	X = aQ + 16
	base.MemoryFill(m, X, i(0), i(4096))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 68, 4))) = 511
	*I(p.Add(a, v(u(s))+64)) = X
	Y = X
	Z = 0
Z:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Y, i(0), 4))), u(Z))
	aR = Z + 1
	if aR != 512 {
		Y = Y + 8
		Z = aR
		goto Z
	}
	aS = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(136), 4))), u(aS))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(204), 4))), u(aS))
	*I(p.Add(a, k[59])) = s
	aa = *I(p.Add(a, k[52]))
	ab = *I(p.Add(a, k[53]))
	aT = aa - ab
	if aT == 20 {
		aU = 512
		goto aa
	}
	c7 = base.I32_div_s(aT, i(20))
	c8 = base.I32_div_u_s(i(512), i(u(c7)>>1))
	aU = c8
aa:
	if ab == aa {
		goto k
	}
	C = ab
ab:
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if c9&1 != 0 {
		goto ac
	}
	da = 0
	db = *I(p.Add(a, k[52]))
	dc = *I(p.Add(a, k[53]))
	dd = base.I32_div_s(db-dc, i(20))
	if 1 < u(dd) {
		goto h
	}
ac:
	ac = *I(p.Add(a, k[54]))
	aV = ac + aU
	if u(aV) <= u(ac) {
		goto h
	}
	ad = ac
ad:
	l = Fn9055(m, 32)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	if l != 0 {
		goto ae
	}
	aW = Fn9036(m, 4)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = 9706628
	Fn9040(m, aW, 9706744, 3542)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	goto b
O:
	Fn58989(m, 203595, 507107, 2373)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	goto b
af:
	dq = 0
	dr = *I(p.Add(a, k[61]))
	if dr == dq {
		goto ag
	}
	Fn58989(m, 203697, 507107, 1369)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto e
	}
	goto b
k:
	Fn58989(m, 1464606, 507107, 1368)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto e
	}
	goto b
ah:
	dm = 0
	dn = *I(p.Add(a, k[53]))
	do = *I(p.Add(a, k[52]))
	if dn != do {
		goto af
	}
	goto k
h:
	a2 = C + 20
	if a2 != aa {
		C = a2
		goto ab
	}
	goto ah
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = C
	*I(p.Add(a, u(l))) = 11155796
	dh = 0
	dU = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514668, 4))))
	bo = dU & 131071
	aX = base.I32_wrap_i64(bo)
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = aX
	bp = base.I64_extend_i32_u(aX * ad)
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = bp
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = bp + bo
	D = *I(p.Add(a, k[59]))
ai:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	di = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(136), 4)))))
	n = di
aj:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 64, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 68, 4)))
	ae = dj + dk&n<<3
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4)))))
	if aY != n {
		goto ak
	}
	aZ = n + 1
	a0 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(136), 4))), base.Ui32(n), base.Ui32(aZ)))
	if a0 != n {
		n = a0
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4))), u(aZ))
	a1 = ad + 1
	if a1 != aV {
		ad = a1
		goto ad
	}
	goto h
al:
	Fn58989(m, 116002, 507107, 2409)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	goto b
ak:
	if n <= aY {
		goto ai
	}
	goto al
ag:
	E = Fn9055(m, 12)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	if E != 0 {
		goto am
	}
	a3 = Fn9036(m, 4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4))) = 9706628
	Fn9040(m, a3, 9706744, 3542)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto e
	}
	goto b
am:
	a4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))) = a4
	*J(p.Add(a, u(E))) = 0
	*I(p.Add(a, k[61])) = E
	F = a4
an:
	dw = *I(p.Add(a, k[49]))
	if u(dw) <= u(F) {
		goto D
	}
	a5 = Fn9055(m, 88)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	if a5 != 0 {
		goto ao
	}
	a6 = Fn9036(m, 4)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = 9706628
	Fn9040(m, a6, 9706744, 3542)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto e
	}
	goto b
ao:
	dA = *I(p.Add(a, k[51]))
	a7 = Fn54551(m, a5, F&65535, dA)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto c
	}
	e = *I(p.Add(a, k[61]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if u(a8) <= u(G) {
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = a7
	bk = G + 4
aq:
	*I(p.Add(a, v(u(e))+4)) = bk
	F = F + 1
	goto an
ap:
	a9 = *I(p.Add(a, u(e)))
	ba = (G - a9) >> 2
	af = ba + 1
	if u(af) < 1073741824 {
		goto ar
	}
	Fn54561(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto e
	}
	goto b
ar:
	bb = a8 - a9
	bc = bb >> 1
	if u(af) < u(bc) {
		goto as
	}
	bd = af
at:
	if u(bb) < 2147483644 {
		goto au
	}
	be = 1073741823
av:
	t = Fn54559(m, b+160, be, ba, e)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto e
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4))) = a7
	dE = *I(p.Add(a, v(u(b))+164))
	dF = *I(p.Add(a, v(u(e))+4))
	bg = *I(p.Add(a, u(e)))
	ag = dF - bg
	bh = dE - ag
	if ag == 0 {
		goto aw
	}
	base.MemoryCopy(m, bh, bg, ag)
aw:
	bi = bf + 4
	*I(p.Add(a, v(u(e))+4)) = bi
	ah = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = bh
	dG = *I(p.Add(a, v(u(e))+8))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	*I(p.Add(a, v(u(e))+8)) = dH
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = ah
	*I(p.Add(a, v(u(b))+164)) = ah
	*I(p.Add(a, v(u(b))+168)) = ah
	*I(p.Add(a, v(u(b))+172)) = dG
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if bj == ai {
		goto ax
	}
	*I(p.Add(a, v(u(t))+8)) = ai + (bj-ai+3)&-4
ax:
	aj = *I(p.Add(a, u(t)))
	if aj == 0 {
		goto ay
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn9018(m, aj, dI-aj)
	a = m.M
ay:
	bk = bi
	goto aq
as:
	bd = bc
	goto at
au:
	be = bd
	goto av
}
func Fn56367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, r, P, j, bB, bC, dO, bD, dP, D, ar, bE, as, at, Q i
	var bF, bG, dQ, bH, dR, bI, dS, bJ, s, R, E, au, t, av, aw, bK i
	var ax, ay, az, aA, aB, aC, bL, bM, bN, dT, bO, S, bP, bQ, bR, dU i
	var bS, bT, bU, aD, aE, T, aF, bV, bW, bX, dV, bY, U, bZ, b0, dW i
	var b1, aG, w, aH, b2, b3, b4, aI, F, aJ, b5, V, b6, W, dX, b7 i
	var b8, b9, ca, aK, cb, dY, cc, cd, aL, aM, ce, aN, aO, aP, cf, aQ i
	var cg, ch, aR, ci, G, aS, cj, X, ck, Y, dZ, cl, cm, cn, co, aT i
	var cp, d0, cq, H, cr, aU, aV, cs, ct, cu, cv, cw, aW, aX, cx, cy i
	var Z, cz, aa, d1, cA, cB, cC, cD, aY, k, ab, d2, cE, cF, cG, cH i
	var cI, d3, cJ, cK, aZ, a0, cL, a1, a2, a3, cM, a4, cN, cO, cP, d4 i
	var cQ, c, l, J, ac, a5, a6, a7, cR, cS, d5, cT, d6, cU, d7, ad i
	var a8, cV, g, a9, ba, bb, cW, cX, d8, cY, d9, cZ, ea, ae, bc, c0 i
	var bd, be, bf, c1, c2, eb, c3, ec, c4, ed, x, af, ag, bg, o, bh i
	var bi, bj, bk, c5, c6, ee, c7, ef, c8, eg, e, f, y, c9, ah, da i
	var ai, bl, aj, db, dc, eh, dd, ei, ej, bm, ek, z, de, el, em, df i
	var en, dg, eo, dh, ep, di, eq, dj, er, dk, es, dl, et, dm, eu, dn i
	var ev, do, ew, dp, ex, dq, ey, ak, ez, K, al, dr, eA, eB, eC, n i
	var eD, eE, A, eF, eG, ds, bn, eH, eI, q, dt, bo, eJ, eK, am, eL i
	var eM, bp, du, bq, dv, dw, L, dx, eN, dy, an, dz, eO, br, bs, eP i
	var B, bt, dA, bu, dB, eQ, N, ao, bv, eR, eS, dC, bw, eT, eU, C i
	var eV, bx, dD, by, dE, bz, ap, dF, eW, dG, aq, dH, eX, h, eY, dI i
	var dJ, eZ, O, dK, e0, e1, bA, dL, dM, e2, dN, e3 i
	_, _, _ = dX, dZ, d1
	b = l0
	d = l1
	r = l2
	P = l3
c:
	j = (d - b) >> 2
	switch j {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 23 < j {
		goto x
	}
	aw = b + 4
	bK = base.B2i32(b == d) | base.B2i32(aw == d)
	if P&1 == 0 {
		goto y
	}
	if bK != 0 {
		goto a
	}
	ay = b
	aA = aw
	aC = 0
	ax = ay
	az = aA
	aB = aC
z:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 36, 4)))
	bN = *I(p.Add(a, u(ax)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 36, 4)))
	if u(dT) <= u(bM) {
		goto A
	}
	bO = bN
	S = aB
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+S+4)), 0, 4))) = bO
	if S != 0 {
		goto C
	}
	bS = b
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4))) = bL
A:
	bT = 4
	bU = az + bT
	if bU != d {
		ay = az
		aA = bU
		aC = aB + bT
		ax = ay
		az = aA
		aB = aC
		goto z
	}
a:
	return
d:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 36, 4)))
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 36, 4)))
	if u(e1) <= u(e0) {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = dK
	*I(p.Add(a, u(bJ))) = O
	bA = *I(p.Add(a, v(u(b))+8))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 36, 4)))
	dM = *I(p.Add(a, v(u(b))+4))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 36, 4)))
	if u(e2) <= u(dL) {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = dM
	*I(p.Add(a, v(u(b))+4)) = bA
	dN = *I(p.Add(a, u(b)))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 36, 4)))
	if u(e3) <= u(dL) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = dN
	*I(p.Add(a, u(b))) = bA
	return
n:
	O = s
	goto d
b:
	K = r + -1
	al = *I(p.Add(a, u(b)))
	dr = P & 1
	if dr == 0 {
		goto E
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 36, 4)))
	B = eA
F:
	bt = 0
G:
	dA = 4
	bu = bt + dA
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(b+bt+dA)), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 36, 4)))
	if u(eQ) < u(B) {
		bt = bu
		goto G
	}
	N = b + bu
	if bu != 4 {
		goto H
	}
	ao = d
I:
	if u(ao) <= u(N) {
		C = ao
		goto o
	}
	bv = ao + -4
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 36, 4)))
	if u(B) <= u(eS) {
		ao = bv
		goto I
	}
	C = bv
o:
	if u(N) < u(C) {
		goto J
	}
	h = N + -4
K:
	if b == h {
		goto L
	}
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = eY
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = al
	if u(N) < u(C) {
		goto k
	}
	dI = Fn56436(m, b, h)
	a = m.M
	dJ = h + 4
	eZ = Fn56436(m, dJ, d)
	a = m.M
	if eZ == 0 {
		goto M
	}
	if dI == 0 {
		d = h
		r = K
		goto c
	}
	goto a
e:
	ez = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = ak
	*I(p.Add(a, u(c))) = ez
	goto b
p:
	ak = ag
	goto e
w:
	e = b + 4
	f = b + 8
	y = b + 12
	c9 = d + -4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 36, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 36, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 36, 4)))
	if u(bl) < u(db) {
		goto N
	}
	if u(da) < u(bl) {
		goto O
	}
	z = ah
f:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 36, 4)))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	if u(em) <= u(el) {
		goto l
	}
	*I(p.Add(a, u(f))) = de
	*I(p.Add(a, u(y))) = z
	df = *I(p.Add(a, u(f)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 36, 4)))
	dg = *I(p.Add(a, u(e)))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 36, 4)))
	if u(eo) <= u(en) {
		goto l
	}
	*I(p.Add(a, u(e))) = df
	*I(p.Add(a, u(f))) = dg
	dh = *I(p.Add(a, u(e)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 36, 4)))
	di = *I(p.Add(a, u(b)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 36, 4)))
	if u(eq) <= u(ep) {
		goto l
	}
	*I(p.Add(a, u(b))) = dh
	*I(p.Add(a, u(e))) = di
l:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 36, 4)))
	dk = *I(p.Add(a, u(y)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 36, 4)))
	if u(es) <= u(er) {
		goto g
	}
	*I(p.Add(a, u(y))) = dj
	*I(p.Add(a, u(c9))) = dk
	dl = *I(p.Add(a, u(y)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 36, 4)))
	dm = *I(p.Add(a, u(f)))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 36, 4)))
	if u(eu) <= u(et) {
		goto g
	}
	*I(p.Add(a, u(f))) = dl
	*I(p.Add(a, u(y))) = dm
	dn = *I(p.Add(a, u(f)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 36, 4)))
	do = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 36, 4)))
	if u(ew) <= u(ev) {
		goto g
	}
	*I(p.Add(a, u(e))) = dn
	*I(p.Add(a, u(f))) = do
	dp = *I(p.Add(a, u(e)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 36, 4)))
	dq = *I(p.Add(a, u(b)))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 36, 4)))
	if u(ey) <= u(ex) {
		goto g
	}
	*I(p.Add(a, u(b))) = dp
	*I(p.Add(a, u(e))) = dq
g:
	goto a
v:
	bJ = d + -4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	E = *I(p.Add(a, v(u(b))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4)))
	t = *I(p.Add(a, u(b)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	if u(au) < u(av) {
		goto P
	}
	if u(au) <= u(R) {
		goto n
	}
	*I(p.Add(a, v(u(b))+8)) = E
	*I(p.Add(a, v(u(b))+4)) = s
	if u(av) <= u(R) {
		O = E
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = t
	*I(p.Add(a, u(b))) = s
	O = E
	goto d
u:
	D = d + -4
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 36, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 36, 4)))
	Q = *I(p.Add(a, u(b)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 36, 4)))
	if u(at) < u(bF) {
		goto Q
	}
	if u(at) <= u(bE) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = ar
	*I(p.Add(a, u(D))) = as
	bG = *I(p.Add(a, v(u(b))+4))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 36, 4)))
	bH = *I(p.Add(a, u(b)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 36, 4)))
	if u(dR) <= u(dQ) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = bH
	*I(p.Add(a, u(b))) = bG
	return
t:
	bB = d + -4
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 36, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 36, 4)))
	if u(dP) <= u(dO) {
		goto a
	}
	*I(p.Add(a, u(b))) = bC
	*I(p.Add(a, u(bB))) = bD
	return
Q:
	if !(u(at) <= u(bE)) {
		*I(p.Add(a, u(b))) = ar
		*I(p.Add(a, u(D))) = Q
		return
	}
	*I(p.Add(a, v(u(b))+4)) = Q
	*I(p.Add(a, u(b))) = as
	bI = *I(p.Add(a, u(D)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 36, 4)))
	if u(bF) <= u(dS) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = bI
	*I(p.Add(a, u(D))) = Q
	return
P:
	if u(au) <= u(R) {
		goto R
	}
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, u(b))) = s
S:
	O = t
	goto d
R:
	*I(p.Add(a, v(u(b))+4)) = t
	*I(p.Add(a, u(b))) = E
	if u(av) <= u(R) {
		goto n
	}
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(b))+4)) = s
	goto S
x:
	if r != 0 {
		goto T
	}
	if b == d {
		goto a
	}
	aG = i(u(j+-2) >> 1)
	w = aG
U:
	if aG < w {
		goto q
	}
	aH = 2
	b2 = b + w<<(uint(aH)%32)
	b3 = 1
	b4 = w << (uint(b3) % 32)
	aI = b4 | b3
	F = b + aI<<(uint(aH)%32)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b5 = b4 + aH
	if j <= b5 {
		ca = F
		aK = aJ
		cb = aI
		goto V
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 36, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 36, 4)))
	dX = base.B2i32(u(V) < u(W))
	if u(V) < u(W) {
		goto W
	}
	b7 = F
X:
	if u(V) < u(W) {
		goto Y
	}
	b8 = aI
Z:
	if u(V) < u(W) {
		goto aa
	}
	b9 = aJ
ab:
	ca = b7
	aK = b9
	cb = b8
V:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 36, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 36, 4)))
	if u(dY) < u(cd) {
		goto q
	}
	aM = ca
	aN = aK
	aP = cb
	aQ = b2
	aL = aM
	ce = aN
	aO = aP
	cf = aQ
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4))) = ce
	if aG < aO {
		goto ad
	}
	cg = 1
	ch = aO << (uint(cg) % 32)
	aR = ch | cg
	ci = 2
	G = b + aR<<(uint(ci)%32)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	cj = ch + ci
	if j <= cj {
		co = G
		aT = aS
		cp = aR
		goto ae
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 36, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 36, 4)))
	dZ = base.B2i32(u(X) < u(Y))
	if u(X) < u(Y) {
		goto af
	}
	cl = G
ag:
	if u(X) < u(Y) {
		goto ah
	}
	cm = aR
ai:
	if u(X) < u(Y) {
		goto aj
	}
	cn = aS
ak:
	co = cl
	aT = cn
	cp = cm
ae:
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 36, 4)))
	if u(cd) <= u(d0) {
		aM = co
		aN = aT
		aP = cp
		aQ = aL
		aL = aM
		ce = aN
		aO = aP
		cf = aQ
		goto ac
	}
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = cc
q:
	if w != 0 {
		w = w + -1
		goto U
	}
	cq = d
	H = j
al:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aU = b
	aV = 0
am:
	cs = 1
	ct = aV << (uint(cs) % 32)
	cu = ct | cs
	cv = 2
	cw = aU + aV<<(uint(cv)%32)
	aW = cw + 4
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cx = ct + cv
	if cx < H {
		goto an
	}
	cD = aX
	aY = cu
	k = aW
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = cD
	if aY <= i(u(H+-2)>>1) {
		aU = k
		aV = aY
		goto am
	}
	ab = cq + -4
	if k != ab {
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = cr
m:
	if 2 < H {
		cq = ab
		H = H + -1
		goto al
	}
	goto a
y:
	if bK != 0 {
		goto a
	}
	aE = b
	aF = aw
	aD = aE
	T = aF
aq:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 36, 4)))
	bX = *I(p.Add(a, u(aD)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 36, 4)))
	if u(dV) <= u(bW) {
		goto ar
	}
	bY = bX
	U = T
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = bY
	bZ = U + -4
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(U+-8)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 36, 4)))
	if u(bW) < u(dW) {
		bY = b0
		U = bZ
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4))) = bV
ar:
	b1 = T + 4
	if b1 != d {
		aE = T
		aF = b1
		aD = aE
		T = aF
		goto aq
	}
	goto a
at:
	bS = bQ + 4
	goto D
C:
	bP = S + -4
	bQ = bP + b
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 36, 4)))
	if u(bM) < u(dU) {
		bO = bR
		S = bP
		goto B
	}
	goto at
T:
	cQ = -4
	c = b + j<<1&cQ
	l = d + cQ
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 36, 4)))
	if u(j) < 129 {
		goto au
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 36, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 36, 4)))
	if u(a6) < u(cR) {
		goto av
	}
	if u(a6) <= u(ac) {
		goto h
	}
	*I(p.Add(a, u(c))) = J
	*I(p.Add(a, u(l))) = a5
	cS = *I(p.Add(a, u(c)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 36, 4)))
	cT = *I(p.Add(a, u(b)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 36, 4)))
	if u(d6) <= u(d5) {
		goto h
	}
	*I(p.Add(a, u(b))) = cS
	*I(p.Add(a, u(c))) = cT
h:
	ad = d + -8
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 36, 4)))
	g = c + -4
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 36, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 36, 4)))
	if u(ba) < u(cW) {
		goto aw
	}
	if u(ba) <= u(cV) {
		goto i
	}
	*I(p.Add(a, u(g))) = a8
	*I(p.Add(a, u(ad))) = a9
	cX = *I(p.Add(a, u(g)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 36, 4)))
	cY = *I(p.Add(a, v(u(b))+4))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 36, 4)))
	if u(d9) <= u(d8) {
		goto i
	}
	*I(p.Add(a, v(u(b))+4)) = cX
	*I(p.Add(a, u(g))) = cY
i:
	ae = d + -12
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 36, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 36, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 36, 4)))
	if u(be) < u(c1) {
		goto ax
	}
	if u(be) <= u(c0) {
		goto j
	}
	*I(p.Add(a, v(u(c))+4)) = bc
	*I(p.Add(a, u(ae))) = bd
	c2 = *I(p.Add(a, v(u(c))+4))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 36, 4)))
	c3 = *I(p.Add(a, v(u(b))+8))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 36, 4)))
	if u(ec) <= u(eb) {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = c2
	*I(p.Add(a, v(u(c))+4)) = c3
j:
	x = *I(p.Add(a, v(u(c))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4)))
	ag = *I(p.Add(a, u(c)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 36, 4)))
	o = *I(p.Add(a, u(g)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if u(bg) < u(bh) {
		goto ay
	}
	if u(bg) <= u(af) {
		goto p
	}
	*I(p.Add(a, v(u(c))+4)) = ag
	*I(p.Add(a, u(c))) = x
	if u(bh) <= u(af) {
		goto r
	}
	*I(p.Add(a, u(c))) = o
	*I(p.Add(a, u(g))) = x
	ak = o
	goto e
W:
	b7 = F + 4
	goto X
Y:
	b8 = b5
	goto Z
aa:
	b9 = b6
	goto ab
af:
	cl = G + 4
	goto ag
ah:
	cm = cj
	goto ai
aj:
	cn = ck
	goto ak
an:
	cy = cw + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 36, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 36, 4)))
	d1 = base.B2i32(u(Z) < u(aa))
	if u(Z) < u(aa) {
		goto az
	}
	cA = aW
aA:
	if u(Z) < u(aa) {
		goto aB
	}
	cB = aX
aC:
	if u(Z) < u(aa) {
		goto aD
	}
	cC = cu
aE:
	cD = cB
	aY = cC
	k = cA
	goto ao
az:
	cA = cy
	goto aA
aB:
	cB = cz
	goto aC
aD:
	cC = cx
	goto aE
ap:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = d2
	*I(p.Add(a, u(ab))) = cr
	cE = 2
	cF = (k - b + 4) >> (uint(cE) % 32)
	if cF < cE {
		goto m
	}
	cG = i(u(cF+-2) >> 1)
	cH = b + cG<<2
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 36, 4)))
	cJ = *I(p.Add(a, u(k)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 36, 4)))
	if u(cK) <= u(d3) {
		goto m
	}
	a0 = cH
	a1 = cI
	a3 = cG
	a4 = k
	aZ = a0
	cL = a1
	a2 = a3
	cM = a4
aF:
	*I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4))) = cL
	if a2 == 0 {
		goto aG
	}
	cN = i(u(a2+-1) >> 1)
	cO = b + cN<<2
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 36, 4)))
	if u(d4) < u(cK) {
		a0 = cO
		a1 = cP
		a3 = cN
		a4 = aZ
		aZ = a0
		cL = a1
		a2 = a3
		cM = a4
		goto aF
	}
aG:
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = cJ
	goto m
au:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 36, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 36, 4)))
	if u(bj) < u(c5) {
		goto aH
	}
	if u(bj) <= u(ac) {
		goto b
	}
	*I(p.Add(a, u(b))) = J
	*I(p.Add(a, u(l))) = bi
	c6 = *I(p.Add(a, u(b)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 36, 4)))
	c7 = *I(p.Add(a, u(c)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 36, 4)))
	if u(ef) <= u(ee) {
		goto b
	}
	*I(p.Add(a, u(c))) = c6
	*I(p.Add(a, u(b))) = c7
	goto b
av:
	if u(a6) <= u(ac) {
		goto aI
	}
	*I(p.Add(a, u(b))) = J
aJ:
	*I(p.Add(a, u(l))) = a7
	goto h
aI:
	*I(p.Add(a, u(b))) = a5
	*I(p.Add(a, u(c))) = a7
	cU = *I(p.Add(a, u(l)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 36, 4)))
	if u(cR) <= u(d7) {
		goto h
	}
	*I(p.Add(a, u(c))) = cU
	goto aJ
aw:
	if u(ba) <= u(cV) {
		goto aK
	}
	*I(p.Add(a, v(u(b))+4)) = a8
aL:
	*I(p.Add(a, u(ad))) = bb
	goto i
aK:
	*I(p.Add(a, v(u(b))+4)) = a9
	*I(p.Add(a, u(g))) = bb
	cZ = *I(p.Add(a, u(ad)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 36, 4)))
	if u(cW) <= u(ea) {
		goto i
	}
	*I(p.Add(a, u(g))) = cZ
	goto aL
ax:
	if u(be) <= u(c0) {
		goto aM
	}
	*I(p.Add(a, v(u(b))+8)) = bc
aN:
	*I(p.Add(a, u(ae))) = bf
	goto j
aM:
	*I(p.Add(a, v(u(b))+8)) = bd
	*I(p.Add(a, v(u(c))+4)) = bf
	c4 = *I(p.Add(a, u(ae)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 36, 4)))
	if u(c1) <= u(ed) {
		goto j
	}
	*I(p.Add(a, v(u(c))+4)) = c4
	goto aN
r:
	ak = x
	goto e
ay:
	if !(u(bg) <= u(af)) {
		*I(p.Add(a, v(u(c))+4)) = o
		*I(p.Add(a, u(g))) = x
		goto p
	}
	*I(p.Add(a, u(c))) = o
	*I(p.Add(a, u(g))) = ag
	if u(bh) <= u(af) {
		ak = o
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = o
	*I(p.Add(a, u(c))) = x
	goto r
aH:
	if u(bj) <= u(ac) {
		goto aO
	}
	*I(p.Add(a, u(c))) = J
aP:
	*I(p.Add(a, u(l))) = bk
	goto b
aO:
	*I(p.Add(a, u(c))) = bi
	*I(p.Add(a, u(b))) = bk
	c8 = *I(p.Add(a, u(l)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 36, 4)))
	if u(c5) <= u(eg) {
		goto b
	}
	*I(p.Add(a, u(b))) = c8
	goto aP
N:
	if u(bl) <= u(da) {
		goto aQ
	}
	*I(p.Add(a, u(b))) = ah
aR:
	*I(p.Add(a, u(f))) = aj
	z = aj
	goto f
O:
	*I(p.Add(a, u(e))) = ah
	*I(p.Add(a, u(f))) = ai
	dc = *I(p.Add(a, u(e)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 36, 4)))
	dd = *I(p.Add(a, u(b)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 36, 4)))
	if u(ei) <= u(eh) {
		z = ai
		goto f
	}
	*I(p.Add(a, u(b))) = dc
	*I(p.Add(a, u(e))) = dd
	ej = *I(p.Add(a, u(f)))
	z = ej
	goto f
aQ:
	*I(p.Add(a, u(b))) = ai
	*I(p.Add(a, u(e))) = aj
	bm = *I(p.Add(a, u(f)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 36, 4)))
	if u(db) <= u(ek) {
		z = bm
		goto f
	}
	*I(p.Add(a, u(e))) = bm
	goto aR
E:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(eB)), 36, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 36, 4)))
	if u(eC) < u(n) {
		B = n
		goto F
	}
	eD = *I(p.Add(a, u(l)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 36, 4)))
	if u(n) < u(eE) {
		goto aS
	}
	A = b + 4
aT:
	if u(d) <= u(A) {
		q = A
		goto s
	}
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 36, 4)))
	if u(eG) <= u(n) {
		A = A + 4
		goto aT
	}
	q = A
s:
	if u(d) <= u(q) {
		am = d
		goto aU
	}
	dt = d
aV:
	bo = dt + -4
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 36, 4)))
	if u(n) < u(eK) {
		dt = bo
		goto aV
	}
	am = bo
aU:
	if u(am) <= u(q) {
		br = q
		goto aW
	}
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bp = q
	du = eL
	bq = am
	dv = eM
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4))) = du
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4))) = dv
	dw = bp
aY:
	L = dw + 4
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 36, 4)))
	if u(eN) <= u(n) {
		dw = L
		goto aY
	}
	dy = bq
aZ:
	an = dy + -4
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 36, 4)))
	if u(n) < u(eO) {
		dy = an
		goto aZ
	}
	if u(L) < u(an) {
		bp = L
		du = dz
		bq = an
		dv = dx
		goto aX
	}
	br = L
aW:
	bs = br + -4
	if b == bs {
		goto a0
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	*I(p.Add(a, u(b))) = eP
a0:
	*I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4))) = al
	b = br
	r = K
	P = 0
	goto c
aS:
	ds = b
a1:
	bn = ds + 4
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 36, 4)))
	if u(eI) <= u(n) {
		ds = bn
		goto a1
	}
	q = bn
	goto s
H:
	dC = d
a2:
	bw = dC + -4
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 36, 4)))
	if u(B) <= u(eU) {
		dC = bw
		goto a2
	}
	C = bw
	goto o
J:
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bx = N
	dD = dB
	by = C
	dE = eV
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4))) = dE
	*I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4))) = dD
	bz = bx
a4:
	ap = bz + 4
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 36, 4)))
	if u(eW) < u(B) {
		bz = ap
		goto a4
	}
	dG = by
a5:
	aq = dG + -4
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 36, 4)))
	if u(B) <= u(eX) {
		dG = aq
		goto a5
	}
	if u(ap) < u(aq) {
		bx = ap
		dD = dF
		by = aq
		dE = dH
		goto a3
	}
	h = bz + 0
	goto K
k:
	Fn56367(m, b, h, K, dr)
	a = m.M
	b = h + 4
	r = K
	P = 0
	goto c
M:
	if dI != 0 {
		b = dJ
		r = K
		goto c
	}
	goto k
	goto k
}
func Fn56514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bo, c, bp, bq, al, s, am, br, bs, an, bt, ao, ap, bu, bv, bw i
	var bx, by, aq, f, bz, ar, R, bA, bB, bC, bD, bE, d, T, z, as i
	var at, bF, bG, bH, au, av, bI, bJ, bK, bL, bM, bN, aw, bO, bP, t i
	var V, W, bQ, bR, bS, bT, bU, F, bV, bW, bX, bY, bZ, b0, l, b1 i
	var b2, ax, b3, ay, az, n, b4, aA, aB, aC, aD, b5, aE, X, aF, b6 i
	var aG, aH, aI, b7, b8, aJ, b9, G, Y, Z, aK, aL, ca, aM, aN, cb i
	var cc, aa, aO, o, cd, K, ab, ac, aP, aQ, ce, aR, aS, cf, aT, D i
	var E, g, aU, cg, ch, ci, cj, ck, cl, cm, aV, cn, co, cp, cq, cr i
	var aW, cs, ct, aX, cu, cv, cw, cx, cy, cz, cA, aY, cB, cC, cD, cE i
	var aZ, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, a0, cQ, cR, cS i
	var cT, cU, cV, a1, cW, cX, L, cY, cZ, c0, c1, c2, c3, ad, c4, a2 i
	var c5, c6, c7, c8, c9, da, db, dc, dd, N, de, df, dg, dh, di, dj i
	var a3, dk, ae, a4, dl, dm, dn, do, q, a5, O, dp, af, dq, dr, ds i
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, ag, dD, dE, dF, dG, dH i
	var dI, dJ, dK, a6, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW i
	var a7, dX, dY, dZ, d0, a8, d1, d2, d3, d4, a9, d5, d6, d7, d8, d9 i
	var ba, ea, eb, ec, ed, ee, P, ah, bb, y, ef, bc, eg, r, eh, bd i
	var ei, ej, ek, el, em, e, ai, A, be, bf, en, eo, ep, bg, bh, eq i
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG i
	var Q i
	var aj, C, bi, eH, w, eI, eJ, eK, eL, bj, eM, eN, eO, eP, eQ, bk j
	var eR, ak, bl, bm, bn, eS, x, eT, eU, eV j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = br, bu, bF, bI, bZ, b7, cc, c2, di, dr, du, dw, dy, dB, dE, dH
	_, _, _, _, _, _, _, _, _, _, _ = dJ, dN, dQ, dT, dV, ec, en, eq, ey, eD, eF
	bo = m.G0
	c = bo - 5856
	m.G0 = c
	base.MemoryFill(m, c+1264, i(0), i(63))
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1336)), 0, 8))) = aj
	bp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1356)), 0, 1))) = b(bp)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1328, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1348, 8))) = aj
	bq = 1
	*B(p.Add(a, v(u(c))+1344)) = b(bq)
	base.MemoryFill(m, c+1360, i(0), i(60))
	al = c + 136
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = C
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = s
	am = c + 148
	*I(p.Add(a, u(al))) = am
	*J(p.Add(a, v(u(c))+128)) = C
	*I(p.Add(a, v(u(c))+668)) = s
	*J(p.Add(a, v(u(c))+660)) = C
	*I(p.Add(a, v(u(c))+132)) = am
	br = 140
	bs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4)))))
	an = 1
	bt = bs + an
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4))), u(bt))
	ao = c + 680
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+688)), 0, 4))) = s
	ap = c + 692
	*I(p.Add(a, u(ao))) = ap
	*J(p.Add(a, v(u(c))+672)) = C
	*I(p.Add(a, v(u(c))+1212)) = s
	*J(p.Add(a, v(u(c))+1204)) = C
	*I(p.Add(a, v(u(c))+676)) = ap
	bu = 684
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(684), 4)))))
	bw = bv + an
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(684), 4))), u(bw))
	*I(p.Add(a, v(u(c))+1220)) = s
	*B(p.Add(a, v(u(c))+1218)) = b(s)
	*I(p.Add(a, v(u(c))+1232)) = s
	*I(p.Add(a, v(u(c))+120)) = s
	bx = Fn15245(m, l0, 256)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	if bx != 0 {
		goto h
	}
	aq = 0
	f = Fn59055(m, aq, 100, aq)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	if f == 0 {
		goto p
	}
	ar = f + 16
	bi = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bi
	R = f + 24
	bA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = bA
	*I(p.Add(a, u(ar))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4)))))
	bC = bB + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), u(bC))
p:
	*I(p.Add(a, v(u(c))+116)) = 6960
	*I(p.Add(a, v(u(c))+112)) = 507062
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	eH = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+48)) = eH
	Fn52839(m, bD, c+48)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	d = c + 128
	T = 1
	z = 0
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = w
	as = c + 680
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(T)
	*I(p.Add(a, v(u(d))+1084)) = z
	*J(p.Add(a, v(u(d))+1076)) = w
	at = c + 692
	*I(p.Add(a, v(u(d))+548)) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(c+688)), 0, 4))) = z
	*I(p.Add(a, u(as))) = at
	bF = 556
	bG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bH = bG + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bH))
	*J(p.Add(a, u(d))) = w
	au = c + 136
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = w
	*I(p.Add(a, v(u(d))+540)) = z
	*J(p.Add(a, v(u(d))+532)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = z
	av = c + 148
	*I(p.Add(a, v(u(d))+4)) = av
	*I(p.Add(a, u(au))) = av
	bI = 12
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bK = bJ + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bK))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = w
	*H(p.Add(a, v(u(d))+1088)) = h(z)
	*B(p.Add(a, v(u(d))+1090)) = b(z)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bL = 0
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 18410580, 4)))
	bN = i(*S(p.Add(a, base.MemoryEA(m, 0, 18410591, 1))))
	if bN < bL {
		goto q
	}
	aw = 18410580
r:
	bO = Fn54207(m, l0, c+120, c+1264, c+128, aw, c+124)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	t = c + 1428
	V = bO
s:
	if V == 0 {
		goto t
	}
	W = 0
	*I(p.Add(a, v(u(c))+104)) = W
	*B(p.Add(a, v(u(c))+91)) = b(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = W
	*J(p.Add(a, v(u(c))+72)) = 0
	bQ = *I(p.Add(a, v(u(c))+124))
	bR = Fn54213(m, f, V, c+108, c+104, c+100, c+96, c+92, c+91, c+64, c+72, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn57561(m, c+128)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 0
	F = *I(p.Add(a, k[62]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), u(bU))
	bV = base.AtomicLoad32_8u(m, F, i(28))
	if bV != 1 {
		goto u
	}
	bW = 0
	base.AtomicStore32_8(m, F, i(28), bW)
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	Fn57688(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 0
	b0 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = b0 + 1
u:
	l = *I(p.Add(a, v(u(c))+108))
	if bR&base.B2i32(l != 0) != 1 {
		goto b
	}
	b1 = i(*S(p.Add(a, v(u(c))+83)))
	b2 = *I(p.Add(a, v(u(c))+72))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	eI = *J(p.Add(a, v(u(c))+64))
	b3 = i(*B(p.Add(a, v(u(c))+91)))
	eJ = j(*U(p.Add(a, v(u(c))+92)))
	ay = *I(p.Add(a, v(u(c))+96))
	az = *I(p.Add(a, v(u(c))+104))
	Q = c + i(k[63])
	n = *I(p.Add(a, v(u(c))+100))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[64]))), 0, 1))))
	aA = i(u(n)>>6) & 15
	if aA != 0 {
		goto v
	}
	aB = 16384
w:
	aC = aB & 130560
	aD = b4<<16&-131072 | aC
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aE = i(u(n)>>1) & 15
	if aE != 0 {
		goto x
	}
	X = aD & 16645632
	aF = aC
y:
	*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 2))) = h(X)
	b6 = i(u(X) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[64]))), 0, 1))) = b(b6)
	*I(p.Add(a, u(Q))) = aF | b5&-131072
	aG = base.I32_div_u_s(ay, i(10000))
	*I(p.Add(a, v(u(c))+32)) = aG
	aH = aG*-10000 + ay
	aI = base.I32_div_u_s(aH, i(100))
	*I(p.Add(a, v(u(c))+36)) = aI
	*I(p.Add(a, v(u(c))+40)) = aI*-100 + aH
	b7 = Fn9423(m, c+5648, 192, 47847, c+32)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aJ = 257856
	if 50800000 <= u(l+50800016) {
		goto z
	}
	D = aJ
	E = 257856
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 32, 4)))
	ci = m.T0[ch].(func(*base.Module, i, j, i) i)(m, aU, base.I64_extend_i32_u(l), 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto b
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	cl = Fn56519(m, ck, az)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 32, 4)))
	cp = m.T0[co].(func(*base.Module, i, j, i) i)(m, aV, base.I64_extend_i32_u(n), 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto b
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	if b3&1 != 0 {
		goto A
	}
	aW = 862720
B:
	cs = Fn56519(m, cr, aW)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto b
	}
	aX = *I(p.Add(a, v(u(g))+40))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 32, 4)))
	cw = m.T0[cv].(func(*base.Module, i, j, i) i)(m, aX, eI, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto b
	}
	cy = *I(p.Add(a, v(u(g))+12))
	cz = Fn56519(m, cy, E)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto b
	}
	aY = *I(p.Add(a, v(u(g))+16))
	eK = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514668, 4))))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 32, 4)))
	cD = m.T0[cC].(func(*base.Module, i, j, i) i)(m, aY, eK&131071, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto b
	}
	aZ = *I(p.Add(a, v(u(g))+20))
	eL = j(*U(p.Add(a, u(Q))))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[64]))), 0, 1))))
	if cF<<16&131072 != 0 {
		goto C
	}
	bj = 0
D:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 32, 4)))
	cI = m.T0[cH].(func(*base.Module, i, j, i) i)(m, aZ, bj, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto b
	}
	cK = *I(p.Add(a, v(u(g))+24))
	cL = Fn56519(m, cK, D)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto b
	}
	cN = *I(p.Add(a, v(u(g))+44))
	cO = Fn56519(m, cN, c+5648)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(g))+48))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 32, 4)))
	cS = m.T0[cR].(func(*base.Module, i, j, i) i)(m, a0, eJ, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 5644, 4))) = 6877
	*I(p.Add(a, v(u(c))+v(k[65]))) = 507062
	cU = *I(p.Add(a, k[62]))
	eM = *J(p.Add(a, v(u(c))+v(k[65])))
	*J(p.Add(a, v(u(c))+24)) = eM
	Fn52839(m, cU, c+24)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a1 = Fn53405(m, l)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = 0
	L = *I(p.Add(a, k[62]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), u(cX))
	cY = base.AtomicLoad32_8u(m, L, i(28))
	if cY != 1 {
		goto E
	}
	cZ = 0
	base.AtomicStore32_8(m, L, i(28), cZ)
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Fn57688(m, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = 0
	c3 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = c3 + 1
E:
	if a1 == 0 {
		goto F
	}
	base.MemoryFill(m, c+1576, i(0), i(4064))
	q = a1
G:
	a5 = 0
	O = Fn57622(m, q, c+1576, a5, a5)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if O == 10 {
		goto H
	}
	if O == 1504 {
		goto j
	}
	if O != 1000 {
		goto I
	}
	af = Fn52838(m, c+1424, 2, 12428)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = 11150336
	dr = Fn9639(m, t, 1497699, 6)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto g
	}
	dt = Fn9478(m, q)
	a = m.M
	du = Fn9639(m, t, q, dt)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto g
	}
	dw = Fn9639(m, t, 1512254, 17)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto g
	}
	dy = Fn9639(m, t, 114429, 5)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto g
	}
	dV = Fn59015(m, af)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
j:
	Fn9058(m, q)
	a = m.M
k:
	*I(p.Add(a, v(u(c))+v(k[66]))) = 0
	ak = 0
	bl = ak
	bm = ak
	bn = ak
J:
	a7 = *I(p.Add(a, v(u(g))+28))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 32, 4)))
	dZ = m.T0[dY].(func(*base.Module, i, j, i) i)(m, a7, bl, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto b
	}
	a8 = *I(p.Add(a, v(u(g))+32))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 32, 4)))
	d3 = m.T0[d2].(func(*base.Module, i, j, i) i)(m, a8, bm, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		goto b
	}
	a9 = *I(p.Add(a, v(u(g))+36))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 32, 4)))
	d7 = m.T0[d6].(func(*base.Module, i, j, i) i)(m, a9, bn, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 != 0 {
		goto b
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	if b1 < 0 {
		goto K
	}
	ba = c + 72
L:
	ea = Fn56519(m, d9, ba)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		goto b
	}
	ec = Fn26892(m, l0, ax)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
b:
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	P = f + ee
	ah = 0
	bb = *I(p.Add(a, v(u(f))+20))
	if bb == ah {
		r = ah
		goto l
	}
	y = bb
M:
	if u(P) < u(y) {
		goto m
	}
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	if u(y+ef) < u(P) {
		goto m
	}
	r = y
l:
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if P == r+eh {
		goto i
	}
	bd = P - r
	*I(p.Add(a, v(u(r))+40)) = bd
	if f == r {
		goto i
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	if bd != ei {
		goto i
	}
	Fn59057(m, f, r)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
i:
	Fn59059(m, f)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = 6993
	*I(p.Add(a, v(u(c))+56)) = 507062
	el = *I(p.Add(a, k[62]))
	eS = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = eS
	Fn52839(m, el, c+16)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	e = c + 128
	ai = 1
	A = 0
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = x
	be = c + 680
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(ai)
	*I(p.Add(a, v(u(e))+1084)) = A
	*J(p.Add(a, v(u(e))+1076)) = x
	bf = c + 692
	*I(p.Add(a, v(u(e))+548)) = bf
	*I(p.Add(a, base.MemoryEA(m, v(u(c+688)), 0, 4))) = A
	*I(p.Add(a, u(be))) = bf
	en = 556
	eo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	ep = eo + ai
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(ep))
	*J(p.Add(a, u(e))) = x
	bg = c + 136
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = x
	*I(p.Add(a, v(u(e))+540)) = A
	*J(p.Add(a, v(u(e))+532)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = A
	bh = c + 148
	*I(p.Add(a, v(u(e))+4)) = bh
	*I(p.Add(a, u(bg))) = bh
	eq = 12
	er = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	es = er + ai
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(es))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = x
	*H(p.Add(a, v(u(e))+1088)) = h(A)
	*B(p.Add(a, v(u(e))+1090)) = b(A)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	ew = i(*S(p.Add(a, v(u(c))+83)))
	if -1 < ew {
		goto N
	}
	ex = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, ex)
	a = m.M
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1580, 4))) = 5480
	*I(p.Add(a, v(u(c))+1576)) = 517148
	eU = *J(p.Add(a, v(u(c))+1576))
	*J(p.Add(a, v(u(c))+8)) = eU
	ey = Fn54335(m, c+1264, 1, c+128, c+8)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto c
	}
	eA = Fn54205(m, c+1264, c+128)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto c
	}
	V = eA
	goto s
h:
	eF = Fn53157(m, c+128)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto n
	}
	m.G0 = c + 5856
	return 0
c:
	eC = i(m.ExcTag)
	eV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eD = Fn53157(m, c+128)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto n
	}
	{
		m.ExcTag = u(eC)
		m.ExcVals[0] = v(eV)
		m.ExcPending = 1
	}
n:
	return 0
q:
	aw = bM
	goto r
a:
	et = i(m.ExcTag)
	eT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))))
	if -1 < eu {
		goto O
	}
	ev = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, ev)
	a = m.M
O:
	{
		m.ExcTag = u(et)
		m.ExcVals[0] = v(eT)
		m.ExcPending = 1
	}
	goto c
P:
	dm = i(*S(p.Add(a, v(u(c))+1587)))
	if -1 < dm {
		goto Q
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	do = *I(p.Add(a, v(u(c))+1584))
	Fn9018(m, dn, do&2147483647)
	a = m.M
Q:
	base.MemoryFill(m, c+1576, i(0), i(4064))
	if a2 == 0 {
		goto k
	}
	q = a2
	goto G
t:
	Fn57561(m, c+128)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto c
	}
	db = *I(p.Add(a, v(u(c))+124))
	Fn54131(m, db, l0, c+120, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto c
	}
	dd = 0
	N = *I(p.Add(a, k[62]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4))), u(dd))
	de = base.AtomicLoad32_8u(m, N, i(28))
	if de != 1 {
		goto R
	}
	df = 0
	base.AtomicStore32_8(m, N, i(28), df)
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	Fn57688(m, dg)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto c
	}
	di = 0
	dj = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = dj + 1
R:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	if a3 == 0 {
		goto h
	}
	ae = a3
S:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	Fn59057(m, f, ae)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	if a4 != 0 {
		ae = a4
		goto S
	}
	goto h
v:
	aB = i(512) << (uint(aA) % 32)
	goto w
x:
	X = aD | 131072
	aF = i(512) << (uint(aE) % 32) & 130048
	goto y
z:
	b9 = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if G == b9 {
		goto T
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	Z = *I(p.Add(a, u(G)))
	if Y != Z {
		goto U
	}
	aM = 0
V:
	if aM != 0 {
		o = 257856
		goto d
	}
T:
	aN = 83823
	if u(l+51200015) < 399999 {
		o = aN
		goto d
	}
	cb = *I(p.Add(a, k[67]))
	if l == cb {
		o = aN
		goto d
	}
	cc = base.B2i32(n&2078 == 2048)
	if n&2078 == 2048 {
		goto W
	}
	aa = 470880
X:
	if n&2078 == 2048 {
		o = aa
		goto d
	}
	if n&30 != 0 {
		o = aa
		goto d
	}
	if n&32 != 0 {
		goto Y
	}
	aO = 83823
Z:
	o = aO
d:
	cd = 0
	K = *I(p.Add(a, k[68]))
	if K == cd {
		goto aa
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	ac = *I(p.Add(a, u(K)))
	if ab != ac {
		goto ab
	}
	aR = 0
ac:
	if aR != 0 {
		D = aJ
		E = o
		goto f
	}
aa:
	aS = 302373
	if u(l+51200015) < 399999 {
		D = aS
		E = o
		goto f
	}
	cf = *I(p.Add(a, k[67]))
	if l == cf {
		D = aS
		E = o
		goto f
	}
	if n&2048 != 0 {
		goto ad
	}
	aT = 412285
ae:
	D = aT
	E = o
	goto f
U:
	aK = Fn9494(m, Z, l, (Y-Z)>>2)
	a = m.M
	if aK != 0 {
		goto af
	}
	aL = Y
ag:
	ca = *I(p.Add(a, v(u(G))+4))
	aM = base.B2i32(aL != ca)
	goto V
af:
	aL = aK
	goto ag
W:
	aa = 23643
	goto X
Y:
	aO = 499718
	goto Z
ab:
	aP = Fn9494(m, ac, l, (ab-ac)>>2)
	a = m.M
	if aP != 0 {
		goto ah
	}
	aQ = ab
ai:
	ce = *I(p.Add(a, v(u(K))+4))
	aR = base.B2i32(aQ != ce)
	goto ac
ah:
	aQ = aP
	goto ai
ad:
	aT = 312922
	goto ae
A:
	aW = 758812
	goto B
C:
	bj = eL & 131071
	goto D
F:
	ad = Fn9646(m, c+1576, az)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a2 = Fn52979(m, ad)
	a = m.M
	c5 = m.ExcPending
	if c5 == 0 {
		goto P
	}
	c6 = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1587, 1))))
	if -1 < c7 {
		goto aj
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	c9 = *I(p.Add(a, v(u(c))+1584))
	Fn9018(m, c8, c9&2147483647)
	a = m.M
aj:
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	goto a
ak:
	dT = Fn59015(m, ag)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto j
H:
	Fn57606(m, c+1424, q)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	eQ = *J(p.Add(a, v(u(c))+1432))
	bk = *J(p.Add(a, v(u(c))+1424))
	Fn9058(m, q)
	a = m.M
	if bk == -1 {
		goto k
	}
	eR = j(*U(p.Add(a, v(u(c))+v(k[66]))))
	bl = eR
	bm = bk
	bn = eQ
	goto J
I:
	ag = Fn52838(m, c+1424, 1, 12429)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = 11150416
	dE = Fn9639(m, t, 1497699, 6)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto e
	}
	dG = Fn9478(m, q)
	a = m.M
	dH = Fn9639(m, t, q, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto e
	}
	dJ = Fn9639(m, t, 1555335, 2)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto e
	}
	a6 = Fn59013(m, O)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto e
	}
	dM = Fn9478(m, a6)
	a = m.M
	dN = Fn9639(m, t, a6, dM)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto e
	}
	goto ak
g:
	dA = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dB = Fn59015(m, af)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	{
		m.ExcTag = u(dA)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto a
e:
	dP = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dQ = Fn59015(m, ag)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	{
		m.ExcTag = u(dP)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto a
K:
	ba = b2
	goto L
o:
	r = ah
	goto l
m:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn59057(m, f, y)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if bc != 0 {
		y = bc
		goto M
	}
	goto o
	goto o
}
func Fn57547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var br, dk, d, A, dl, dm, bs, l, bt, bu, dn, do, dp, dq, bv, f i
	var ab, bw, ac, dr, ds, bx, ad, aE, aF, aG, dt, du, by, dv, aH, dw i
	var bz, bA, g, aI, bB, bC, dx, dy, dz, aJ, aK, bD, bE, dA, bF, bG i
	var bH, bI, bJ, dB, dC, dD, aL, aM, bK, bL, dE, bM, bN, bO, n, dF i
	var dG, bP, bQ, bR, bS, aN, bT, dH, dI, bU, bV, c, dJ, ae, r, F i
	var bW, P, bX, aO, s, bY, aP, o, aQ, G, Q, aR, t, aS, q, bZ i
	var b0, b1, b2, w, aT, dK, dL, dM, dN, dO, b3, dP, dQ, x, y, e i
	var dR, dS, dT, dU, dV, b4, dW, dX, z, dY, aU, b5, b6, aV, b7, dZ i
	var b8, R, S, b9, d0, ca, cb, d1, cc, aW, cd, d2, ce, cf, d3, d4 i
	var cg, ch, aX, d5, d6, d7, d8, d9, ea, ci, cj, eb, ec, ed, ck, cl i
	var af, cm, ee, ef, aY, aZ, ag, ah, ai, eg, cn, aj, ak, eh, ei, co i
	var cp, cq, cr, T, ej, U, al, ek, am, el, cs, em, en, eo, ct, a0 i
	var cu, a1, cv, ep, eq, cw, cx, an, a2, a3, a4, a5, er, es, et, eu i
	var ev, ew, cy, V, a6, W, ex, cz, cA, ey, ez, eA, eB, X, Y, Z i
	var C, D, E, K, cB, cC, ao, eC, ap, eD, cD, eE, eF, eG, cE, a7 i
	var cF, a8, cG, eH, eI, cH, cI, aq, a9, cJ, cK, ba, cL, cM, eJ, eK i
	var eL, bb, cN, cO, bc, ar, as, L, bd, eM, cP, at, be, cQ, eN, au i
	var eO, av, aw, eP, cR, eQ, cS, cT, eR, eS, eT, ax, eU, ay, eV, cU i
	var eW, eX, eY, cV, bf, cW, bg, cX, eZ, e0, cY, cZ, az, bh, c0, c1 i
	var c2, c3, e1, bi, bj, bk, e2, e3, bl, c4, c5, e4, c6, e5, c7, bm i
	var c8, e6, c9, bn, da, bo, N, bp, e7, db, e8, dc, e9, aA, fa, aB i
	var fb, dd, fc, de, df, fd, fe, dg, dh, bq, di, ff, fg, aC, fh, dj i
	var O, aD, fi, aa i
	var fj j
	br = l3
	dk = m.G0
	d = dk - 16
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	l = bs & 67108864
	if l != 0 {
		goto x
	}
	bt = 10
y:
	bu = i(u(dm)>>(uint(bt)%32)) & 1023
	dn = i(*B(p.Add(a, v(u(l2))+33)))
	if dn&16 == 0 {
		f = bu
		goto z
	}
	do = 0
	dp = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	dq = i(*H(p.Add(a, base.MemoryEA(m, v(u((do-dp)&l1)), 64, 2))))
	if dq != 0 {
		goto A
	}
	bv = bu
B:
	f = bv
z:
	ab = dl & 1
	bw = 0
	if l == bw {
		g = bw
		goto m
	}
	ac = Fn9014(m, f)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto h
	}
	if f == 0 {
		goto C
	}
	base.MemoryFill(m, ac, i(0), f)
C:
	if f == 0 {
		g = ac
		goto m
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	bx = 0
	ad = ds
	aE = bx
	aF = bx
D:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 1))))
	if u((dt+-1)&255) < 254 {
		goto n
	}
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 21, 1))))
	if u((du+-1)&255) < 254 {
		goto n
	}
	by = *I(p.Add(a, v(u(aG))+16))
	dv = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad+8)), 0, 2))))
	if dv&4095 != 0 {
		goto E
	}
	aH = by & 32767
F:
	if u(aE&65535) <= u(aH) {
		bz = aH
		goto G
	}
	dw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+aF)), 0, 1))) = b(dw)
n:
	bz = aE
G:
	bA = aF + 1
	if f != bA {
		ad = ad + 12
		aE = bz
		aF = bA
		goto D
	}
	g = ac
m:
	aI = bs & 33554432
	bB = l4 + 13
	bC = ab | l
	if bC == 0 {
		n = bB
		goto i
	}
	if ab != 0 {
		goto H
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 136, 4)))
	dy = *I(p.Add(a, v(u(A))+132))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 140, 4)))
	aJ = 0
	if f == aJ {
		bH = aJ
		goto I
	}
	aK = g
	bD = aJ
	bE = f
J:
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	bF = bD + dA
	bG = bE + -1
	if bG != 0 {
		aK = aK + 1
		bD = bF
		bE = bG
		goto J
	}
	bH = bF
I:
	n = l4 + (dz<<1-(dy+dx)+bH)*6 + 17
i:
	dF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1089, 1))) = b(dF)
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1100, 4)))
	bP = -3
	if u(bP) < u(dG+bP) {
		goto K
	}
	bQ = *I(p.Add(a, v(u(l0))+552))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 520, 4)))
	bS = 512
	if u(n) < u(bS) {
		goto L
	}
	aN = bS
M:
	if u(bR+aN) < 513 {
		bU = bQ
		bV = bR
		goto N
	}
	bT = Fn53450(m, l0+544)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto h
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 520, 4)))
	bU = bT
	bV = dI
N:
	c = bU + bV
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = c
	dJ = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	r = (dJ - ae) & l1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5, 1))))
	bW = 16
	P = i(*B(p.Add(a, v(u(r))+4)))
	bX = 24
	aO = F<<(uint(bW)%32) | P<<(uint(bX)%32)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))))
	bY = 8
	aP = aO | s<<(uint(bY)%32)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 7, 1))))
	aQ = aP | o
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 35, 1))))
	Q = i(*B(p.Add(a, v(u(r))+34)))
	aR = G<<(uint(bW)%32) | Q<<(uint(bX)%32)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))))
	aS = aR | t<<(uint(bY)%32)
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 37, 1))))
	bZ = aS | q
	if bZ != 0 {
		goto O
	}
	if u(ae) < 32769 {
		goto P
	}
	b0 = 4194304
Q:
	if u(ae) < 16385 {
		goto R
	}
	b1 = b0
S:
	b2 = base.I32_div_u_s(b1, ae)
	if u(aQ) < u(b2) {
		goto T
	}
	if u(aQ) < u(b2*3) {
		aU = c
		goto U
	}
T:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(br)
	aT = c + 1
V:
	*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))) = b(q)
	x = aT
	y = 1
b:
	e = x + y
	if 127 < u(aQ) {
		goto W
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
	z = 1
c:
	dY = *I(p.Add(a, v(u(l0))+1096))
	*I(p.Add(a, v(u(l0))+1096)) = dY + 1
	aU = e + z
U:
	*I(p.Add(a, u(l5))) = aU
	b5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(b5)
	b6 = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = b6 + b5
	if aI != 0 {
		goto X
	}
	aV = 0
Y:
	if l != 0 {
		goto Z
	}
	b7 = aV
aa:
	dZ = b7 | ab
	*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 1, 1))) = b(dZ)
	b8 = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = b8 + 1
	R = c + aN
	if bC != 0 {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*J(p.Add(a, u(d))) = 0
	C = R
	D = c
	E = n
f:
	K = *I(p.Add(a, u(l5)))
	cB = *I(p.Add(a, u(d)))
	cC = *I(p.Add(a, v(u(d))+4))
	if cB == cC {
		bo = C
		N = K
		goto j
	}
	if u(K+2) <= u(C) {
		a9 = C
		cJ = D
		cK = E
		ba = K
		goto o
	}
	ao = *I(p.Add(a, v(u(l0))+552))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 520, 4)))
	ap = K - ao
	*I(p.Add(a, v(u(ao))+520)) = ap
	eD = *I(p.Add(a, v(u(l0))+560))
	cD = -16777217
	*I(p.Add(a, v(u(l0))+560)) = eD - eC&cD + ap&cD
	if u(K-D) < u(E) {
		goto ac
	}
	Fn58989(m, 1415246, 513326, 662)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bt = 20
	goto y
A:
	bv = 1
	goto B
h:
	return 0
E:
	aH = i(u(by) >> 16)
	goto F
H:
	if aI != 0 {
		goto ad
	}
	bI = 4
ae:
	bJ = bI + bB + f<<1
	if l == 0 {
		n = bJ
		goto i
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 136, 4)))
	dC = *I(p.Add(a, v(u(A))+132))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 140, 4)))
	aL = 0
	if f == aL {
		bO = aL
		goto af
	}
	aM = g
	bK = aL
	bL = f
ag:
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	bM = bK + dE
	bN = bL + -1
	if bN != 0 {
		aM = aM + 1
		bK = bM
		bL = bN
		goto ag
	}
	bO = bM
af:
	n = bJ + (dD<<1-(dC+dB)+bO)*6 + 2
	goto i
ad:
	bI = 6
	goto ae
d:
	m.G0 = d + 16
	return aa
e:
	aD = *I(p.Add(a, u(d)))
	if aD == 0 {
		aa = O
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = aD
	fi = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aD, fi-aD)
	a = m.M
	aa = O
	goto d
p:
	dj = 0
	*I(p.Add(a, u(l5))) = dj
	O = dj
	goto e
a:
	fg = i(m.ExcTag)
	fj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aC == 0 {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = aC
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, aC, fh-aC)
	a = m.M
ah:
	{
		m.ExcTag = u(fg)
		m.ExcVals[0] = v(fj)
		m.ExcPending = 1
	}
	goto h
ab:
	b9 = 8
	d0 = f<<(uint(b9)%32) | i(u(f)>>(uint(b9)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b8)), 1, 2))) = h(d0)
	ca = *I(p.Add(a, u(l5)))
	cb = ca + 2
	*I(p.Add(a, u(l5))) = cb
	if ab == 0 {
		goto ai
	}
	if aI == 0 {
		ch = cb
		goto aj
	}
	d1 = *I(p.Add(a, v(u(l2))+20))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 52, 4)))
	aW = 1023
	cd = 10
	d2 = *I(p.Add(a, v(u(l2))+40))
	ce = i(u(cc)>>20)&aW - i(u(cc)>>(uint(cd)%32))&aW + i(u(d2)>>(uint(cd)%32))&aW
	cf = 8
	d3 = ce<<(uint(cf)%32) | i(u(ce&65280)>>(uint(cf)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(ca)), 2, 2))) = h(d3)
	d4 = *I(p.Add(a, u(l5)))
	cg = d4 + 2
	*I(p.Add(a, u(l5))) = cg
	ch = cg
aj:
	aX = *I(p.Add(a, v(u(l2))+32))
	d5 = 0
	d6 = *I(p.Add(a, k[48]))
	d7 = i(*H(p.Add(a, base.MemoryEA(m, v(u((d5-d6)&l1)), 64, 2))))
	if d7 != 0 {
		goto ak
	}
	if aX&64 == 0 {
		goto al
	}
	d8 = *I(p.Add(a, v(u(l2))+36))
	cj = i(u(d8) >> 13)
am:
	af = cj & 1023
q:
	cm = 8
	ee = af<<(uint(cm)%32) | i(u(af)>>(uint(cm)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 2))) = h(ee)
	ef = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = ef + 2
	aY = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = aY
	*J(p.Add(a, u(d))) = 0
	if f == aY {
		X = R
		Y = c
		Z = n
		goto k
	}
	aZ = R
	ag = c
	ah = n
	ai = aY
an:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	cn = 12
	aj = eg + ai*cn
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	eh = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 2))))
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+10)), 0, 1))))
	co = i(u(eh|ei<<16)>>(uint(cn)%32)) & 1023
	if co != 0 {
		T = co
		goto l
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	if cp&16711680 != 0 {
		goto r
	}
	cq = 0
	cr = cp & 255
	switch cr + -14 {
	case 0, 2:
		goto r
	case 1:
		T = cq
		goto l
	default:
	}
	if cr != 5 {
		T = cq
		goto l
	}
r:
	T = 32767
l:
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	U = *I(p.Add(a, u(l5)))
	if u(U+2) <= u(aZ) {
		a2 = aZ
		a3 = ag
		a4 = U
		a5 = ah
		goto s
	}
	al = *I(p.Add(a, v(u(l0))+552))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 520, 4)))
	am = U - al
	*I(p.Add(a, v(u(al))+520)) = am
	el = *I(p.Add(a, v(u(l0))+560))
	cs = -16777217
	*I(p.Add(a, v(u(l0))+560)) = el - ek&cs + am&cs
	if u(U-ag) < u(ah) {
		goto ao
	}
	Fn58989(m, 1415246, 513326, 662)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto g
K:
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = S
	if l == S {
		aa = S
		goto d
	}
	if g == 0 {
		aa = S
		goto d
	}
	Fn9016(m, g)
	a = m.M
	aa = S
	goto d
L:
	aN = n
	goto M
ap:
	if 16383 < u(aS) {
		goto aq
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(q)
	dK = t | 128
	*B(p.Add(a, v(u(c))+1)) = b(dK)
	x = w
	y = 2
	goto b
O:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(br)
	w = c + 1
	if 127 < u(bZ) {
		goto ap
	}
	aT = w
	goto V
P:
	b0 = 2097152
	goto Q
R:
	b1 = 1048576
	goto S
aq:
	if !(2097151 < u(aR)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(q)
		*B(p.Add(a, v(u(c))+2)) = b(t)
		dL = G | 192
		*B(p.Add(a, v(u(c))+1)) = b(dL)
		x = w
		y = 3
		goto b
	}
	if !(15 < u(Q&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(q)
		*B(p.Add(a, v(u(c))+3)) = b(t)
		*B(p.Add(a, v(u(c))+2)) = b(G)
		dM = Q | 224
		*B(p.Add(a, v(u(c))+1)) = b(dM)
		x = w
		y = 4
		goto b
	}
	if !(u(aS) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(q)
		dN = t & 251
		*B(p.Add(a, v(u(c))+1)) = b(dN)
		x = w
		y = 2
		goto b
	}
	if !(u(aR) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(q)
		*B(p.Add(a, v(u(c))+2)) = b(t)
		dO = G & 253
		*B(p.Add(a, v(u(c))+1)) = b(dO)
		x = w
		y = 3
		goto b
	}
	b3 = 255
	if Q&b3 == b3 {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(q)
		*B(p.Add(a, v(u(c))+3)) = b(t)
		*B(p.Add(a, v(u(c))+2)) = b(G)
		dP = 254
		*B(p.Add(a, v(u(c))+1)) = b(dP)
		x = w
		y = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(q)
	*B(p.Add(a, v(u(c))+4)) = b(t)
	*B(p.Add(a, v(u(c))+3)) = b(G)
	*B(p.Add(a, v(u(c))+2)) = b(Q)
	dQ = 240
	*B(p.Add(a, v(u(c))+1)) = b(dQ)
	x = w
	y = 5
	goto b
W:
	if !(16383 < u(aP)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(o)
		dR = s | 128
		*B(p.Add(a, u(e))) = b(dR)
		z = 2
		goto c
	}
	if !(2097151 < u(aO)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(o)
		*B(p.Add(a, v(u(e))+1)) = b(s)
		dS = F | 192
		*B(p.Add(a, u(e))) = b(dS)
		z = 3
		goto c
	}
	if !(15 < u(P&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(o)
		*B(p.Add(a, v(u(e))+2)) = b(s)
		*B(p.Add(a, v(u(e))+1)) = b(F)
		dT = P | 224
		*B(p.Add(a, u(e))) = b(dT)
		z = 4
		goto c
	}
	if !(u(aP) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(o)
		dU = s & 251
		*B(p.Add(a, u(e))) = b(dU)
		z = 2
		goto c
	}
	if !(u(aO) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(o)
		*B(p.Add(a, v(u(e))+1)) = b(s)
		dV = F & 253
		*B(p.Add(a, u(e))) = b(dV)
		z = 3
		goto c
	}
	b4 = 255
	if P&b4 == b4 {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(o)
		*B(p.Add(a, v(u(e))+2)) = b(s)
		*B(p.Add(a, v(u(e))+1)) = b(F)
		dW = 254
		*B(p.Add(a, u(e))) = b(dW)
		z = 4
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(o)
	*B(p.Add(a, v(u(e))+3)) = b(s)
	*B(p.Add(a, v(u(e))+2)) = b(F)
	*B(p.Add(a, v(u(e))+1)) = b(P)
	dX = 240
	*B(p.Add(a, u(e))) = b(dX)
	z = 5
	goto c
X:
	aV = 4
	goto Y
Z:
	b7 = aV | 2
	goto aa
k:
	if l == 0 {
		C = X
		D = Y
		E = Z
		goto f
	}
	if g == 0 {
		C = X
		D = Y
		E = Z
		goto f
	}
	Fn9016(m, g)
	a = m.M
	C = X
	D = Y
	E = Z
	goto f
ai:
	a6 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = a6
	*J(p.Add(a, u(d))) = 0
	if l == a6 {
		C = R
		D = c
		E = n
		goto f
	}
	W = a6
ar:
	if u(f) <= u(W) {
		X = R
		Y = c
		Z = n
		goto k
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	cz = ex + W*12
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = cz
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 20, 1))))
	if u((ey+-1)&255) < 254 {
		goto t
	}
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 21, 1))))
	if u((ez+-1)&255) < 254 {
		goto t
	}
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 1))))
	if eA != 1 {
		goto as
	}
t:
	Fn57548(m, d, d+12)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
as:
	W = W + 1
	goto ar
ak:
	if aX&4096 != 0 {
		af = 1
		goto q
	}
	if aX&64 == 0 {
		goto at
	}
	eb = *I(p.Add(a, v(u(l2))+36))
	cl = i(u(eb) >> 13)
au:
	af = cl & 1023
	goto q
al:
	d9 = *I(p.Add(a, v(u(l2))+40))
	ea = i(*B(p.Add(a, v(u(l2))+47)))
	if ea&4 != 0 {
		goto av
	}
	ci = 10
aw:
	cj = i(u(d9) >> (uint(ci) % 32))
	goto am
av:
	ci = 20
	goto aw
at:
	ec = *I(p.Add(a, v(u(l2))+40))
	ed = i(*B(p.Add(a, v(u(l2))+47)))
	if ed&4 != 0 {
		goto ax
	}
	ck = 10
ay:
	cl = i(u(ec) >> (uint(ck) % 32))
	goto au
ax:
	ck = 20
	goto ay
az:
	V = 0
	*I(p.Add(a, u(l5))) = V
	if l == V {
		O = V
		goto e
	}
	if g == 0 {
		O = V
		goto e
	}
	Fn9016(m, g)
	a = m.M
	O = V
	goto e
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 1, 1))) = b(T)
	er = i(u(ej<<7&32768|T) >> 8)
	*B(p.Add(a, u(a4))) = b(er)
	es = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = es + 2
	if l == 0 {
		goto u
	}
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 1))))
	if u((et+-1)&255) < 254 {
		goto v
	}
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 21, 1))))
	if u((eu+-1)&255) < 254 {
		goto v
	}
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+ai)), 0, 1))))
	if ev != 1 {
		goto u
	}
v:
	Fn57548(m, d, d+12)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
u:
	cy = ai + 1
	if cy != f {
		aZ = a2
		ag = a3
		ah = a5
		ai = cy
		goto an
	}
	X = a2
	Y = a3
	Z = a5
	goto k
ao:
	en = 1
	*B(p.Add(a, v(u(l0))+1089)) = b(en)
	eo = *I(p.Add(a, v(u(l0))+1100))
	ct = -3
	if u(ct) < u(eo+ct) {
		goto az
	}
	a0 = ag - U + ah
	cu = 512
	if u(a0) < u(cu) {
		goto aA
	}
	a1 = cu
aB:
	if u(am+a1) < 513 {
		cw = am
		cx = al
		goto aC
	}
	cv = Fn53450(m, l0+544)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 520, 4)))
	cw = eq
	cx = cv
aC:
	an = cx + cw
	*I(p.Add(a, u(l5))) = an
	a2 = an + a1
	a3 = an
	a4 = an
	a5 = a0
	goto s
aA:
	a1 = a0
	goto aB
j:
	if l4 != 0 {
		goto aD
	}
	bp = *I(p.Add(a, v(u(l0))+552))
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 520, 4)))
	db = N - bp
	*I(p.Add(a, v(u(bp))+520)) = db
	e8 = *I(p.Add(a, v(u(l0))+560))
	dc = -16777217
	*I(p.Add(a, v(u(l0))+560)) = e8 - e7&dc + db&dc
	bq = 0
aE:
	*I(p.Add(a, u(l5))) = bq
	di = bq
aF:
	O = base.B2i32(di != 0)
	goto e
o:
	cL = cC - cB
	cM = 2
	eJ = i(u(cL) >> (uint(cM) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 1, 1))) = b(eJ)
	eK = i(u(cL) >> 10)
	*B(p.Add(a, u(ba))) = b(eK)
	eL = *I(p.Add(a, u(l5)))
	bb = eL + cM
	*I(p.Add(a, u(l5))) = bb
	cN = *I(p.Add(a, u(d)))
	cO = *I(p.Add(a, v(u(d))+4))
	if cN == cO {
		bo = a9
		N = bb
		goto j
	}
	bc = a9
	ar = cJ
	as = cK
	L = bb
	bd = cN
aG:
	eM = *I(p.Add(a, v(u(l2))+40))
	cP = eM & 1023
	if cP == 0 {
		goto aH
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 4)))
	eN = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 2))))
	if eN&4095 != 0 {
		goto aI
	}
	au = cQ & 32767
aJ:
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	av = eO
	aw = 0
aK:
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 16, 4)))
	eQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(av+8)), 0, 2))))
	if eQ&4095 != 0 {
		goto aL
	}
	cS = cR & 32767
aM:
	if cS == au {
		goto aN
	}
	cT = aw + 1
	if cP != cT {
		av = av + 12
		aw = cT
		goto aK
	}
aH:
	Fn58989(m, 983317, 513326, 746)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto g
ac:
	eF = 1
	*B(p.Add(a, v(u(l0))+1089)) = b(eF)
	eG = *I(p.Add(a, v(u(l0))+1100))
	cE = -3
	if u(cE) < u(eG+cE) {
		goto p
	}
	a7 = D - K + E
	cF = 512
	if u(a7) < u(cF) {
		goto aO
	}
	a8 = cF
aP:
	if u(ap+a8) < 513 {
		cH = ao
		cI = ap
		goto aQ
	}
	cG = Fn53450(m, l0+544)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 520, 4)))
	cH = cG
	cI = eI
aQ:
	aq = cH + cI
	*I(p.Add(a, u(l5))) = aq
	a9 = aq + a8
	cJ = aq
	cK = a7
	ba = aq
	goto o
aO:
	a8 = a7
	goto aP
aR:
	bo = bh
	N = bn
	goto j
aN:
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 20, 1))))
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 21, 1))))
	if u(L+6) <= u(bc) {
		bh = bc
		c0 = ar
		c1 = as
		c2 = L
		goto w
	}
	ax = *I(p.Add(a, v(u(l0))+552))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 520, 4)))
	ay = L - ax
	*I(p.Add(a, v(u(ax))+520)) = ay
	eV = *I(p.Add(a, v(u(l0))+560))
	cU = -16777217
	*I(p.Add(a, v(u(l0))+560)) = eV - eU&cU + ay&cU
	if u(L-ar) < u(as) {
		goto aS
	}
	Fn58989(m, 1415246, 513326, 662)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto g
aI:
	au = i(u(cQ) >> 16)
	goto aJ
aL:
	cS = i(u(cR) >> 16)
	goto aM
w:
	c3 = 8
	e1 = aw<<(uint(c3)%32) | i(u(aw&65280)>>(uint(c3)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 2))) = h(e1)
	bi = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = bi + 2
	if u((eS+-1)&255) < 254 {
		goto aT
	}
	bj = au
aU:
	if u((eT+-1)&255) < 254 {
		goto aV
	}
	bk = bj
aW:
	*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 3, 1))) = b(bk)
	e2 = i(u(bk) >> 8)
	*B(p.Add(a, v(u(bi))+2)) = b(e2)
	e3 = *I(p.Add(a, u(l5)))
	bl = e3 + 2
	*I(p.Add(a, u(l5))) = bl
	c4 = *I(p.Add(a, u(at)))
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c4)), 20, 1))))
	if 253 < u((c5+-1)&255) {
		c7 = c4
		bm = bl
		goto aX
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))) = b(c5)
	e4 = *I(p.Add(a, u(l5)))
	c6 = e4 + 1
	*I(p.Add(a, u(l5))) = c6
	e5 = *I(p.Add(a, u(at)))
	c7 = e5
	bm = c6
aX:
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 21, 1))))
	if 253 < u((c8+-1)&255) {
		bn = bm
		goto aY
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))) = b(c8)
	e6 = *I(p.Add(a, u(l5)))
	c9 = e6 + 1
	*I(p.Add(a, u(l5))) = c9
	bn = c9
aY:
	da = bd + 4
	if da != cO {
		bc = bh
		ar = c0
		as = c1
		L = bn
		bd = da
		goto aG
	}
	goto aR
aS:
	eX = 1
	*B(p.Add(a, v(u(l0))+1089)) = b(eX)
	eY = *I(p.Add(a, v(u(l0))+1100))
	cV = -3
	if u(cV) < u(eY+cV) {
		goto p
	}
	bf = ar - L + as
	cW = 512
	if u(bf) < u(cW) {
		goto aZ
	}
	bg = cW
a0:
	if u(ay+bg) < 513 {
		cY = ax
		cZ = ay
		goto a1
	}
	cX = Fn53450(m, l0+544)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 520, 4)))
	cY = cX
	cZ = e0
a1:
	az = cY + cZ
	*I(p.Add(a, u(l5))) = az
	bh = az + bg
	c0 = az
	c1 = bf
	c2 = az
	goto w
aZ:
	bg = bf
	goto a0
aT:
	bj = au | -32768
	goto aU
aV:
	bk = bj | 16384
	goto aW
a2:
	*I(p.Add(a, u(l5))) = 0
	Fn58989(m, 116002, 513326, 929)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto g
aD:
	if u(N+l4) <= u(bo) {
		di = N
		goto aF
	}
	e9 = 1
	*B(p.Add(a, v(u(l0))+1089)) = b(e9)
	aA = *I(p.Add(a, v(u(l0))+552))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 520, 4)))
	aB = N - aA
	*I(p.Add(a, v(u(aA))+520)) = aB
	fb = *I(p.Add(a, v(u(l0))+560))
	dd = -16777217
	*I(p.Add(a, v(u(l0))+560)) = fb - fa&dd + aB&dd
	fc = *I(p.Add(a, v(u(l0))+1100))
	de = -3
	if u(de) < u(fc+de) {
		goto a2
	}
	if u(aB+l4) < 513 {
		dg = aA
		dh = aB
		goto a3
	}
	df = Fn53450(m, l0+544)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 520, 4)))
	dg = df
	dh = fe
a3:
	bq = dg + dh
	goto aE
}
func Fn58252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a8 u
	a := m.M
	var a9, c, al, l, am, ba, bb, an, bc, ao, ap, bd, be, bf, bg, bh i
	var bi, D, bj, d, S, o, aq, ar, bk, bl, bm, as, at, bn, bo, bp i
	var bq, br, bs, T, bt, au, E, W, bu, bv, bw, bx, av, by, bz, bA i
	var bB, aw, bC, bD, bE, bF, ax, X, bG, ay, bH, bI, az, bJ, bK, bL i
	var bM, bN, bO, Y, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aA, bY, bZ i
	var aB, b0, b1, b2, F, b3, aC, b4, b5, q, b6, b7, b8, b9, ca, cb i
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aD, aE, aF, aG i
	var co, cp, Z, cq, cr, z, G, K, L, N, O, cs, ct, cu, cv, P i
	var aH, aI, aJ, cw, cx, cy, cz, cA, cB, cC, aa, cD, aK, aL, cE, cF i
	var cG, cH, aM, aN, cI, aO, A, aP, cJ, cK, cL, cM, cN, cO, aQ, aR i
	var aS, aT, ab, cP, cQ, aU, n, cR, cS, aV, cT, cU, cV, cW, cX, Q i
	var cY, e, ac, r, aW, aX, cZ, c0, c1, aY, aZ, c2, c3, c4, c5, c6 i
	var a0, c7, c8, c9, da, R, db, dc, dd, de, df, dg, dh, ad, di, dj i
	var dk, s, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy i
	var dz, dA, dB, ae, a1, dC, dD, dE, a2, dF, dG, dH, C, dI, a3, a4 i
	var dJ, t, af, dK, dL, dM, dN, dO, dP, dQ, dR, w, dS, dT, dU i
	var x, ag, a5, dV, ah, dW, dX, f, dY, dZ, d0, d1, d2, d3, d4, ai j
	var y, a6, d5, aj, d6, d7, g, d8, d9, ea, eb, ak, a7, ec j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ba, bd, bk, bn, bt, bB, bM, bS, bV, bX, b4, b7, ca, cc, cf, ci
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cl, cz, cF, cL, cN, cR, cU, cZ, c2, dj, dm, dp, dr, du, dx, dA
	_, _, _, _ = dD, dG, dM, dO
	a9 = m.G0
	c = a9 - 1488
	m.G0 = c
	if l2 == 0 {
		goto g
	}
	al = c + 192
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = x
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = l
	am = c + 204
	*I(p.Add(a, u(al))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4))) = l
	*J(p.Add(a, v(u(c))+716)) = x
	*I(p.Add(a, v(u(c))+188)) = am
	ba = 196
	bb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(196), 4)))))
	an = 1
	bc = bb + an
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(196), 4))), u(bc))
	ao = c + 736
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 4))) = l
	ap = c + 748
	*I(p.Add(a, u(ao))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 4))) = l
	*J(p.Add(a, v(u(c))+1260)) = x
	*I(p.Add(a, v(u(c))+732)) = ap
	bd = 740
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(740), 4)))))
	bf = be + an
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(740), 4))), u(bf))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 4))) = l
	*B(p.Add(a, v(u(c))+1274)) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1288, 4))) = l
	base.MemoryFill(m, c+1328, i(0), i(63))
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1400)), 0, 8))) = ag
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1420)), 0, 1))) = b(bg)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1392, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1412, 8))) = ag
	bh = 1
	*B(p.Add(a, v(u(c))+1408)) = b(bh)
	base.MemoryFill(m, c+1424, i(0), i(60))
	bi = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if bi != 0 {
		goto k
	}
	D = *I(p.Add(a, k[69]))
	a5 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, D, i(64), 8)))))
	if -1 < a5 {
		ah = a5
		goto s
	}
	dV = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, D, i(72), 8)))))
	ah = dV
s:
	dW = base.I64_div_u_s(ah, j(496))
	dX = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, D, i(2752), 8)))))
	if v(ah+dW<<4+12) <= v(dX) {
		goto k
	}
	Fn57126(m, D)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
k:
	d = c + 184
	S = 1
	o = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	aq = c + 736
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(S)
	*I(p.Add(a, v(u(d))+1084)) = o
	*J(p.Add(a, v(u(d))+1076)) = f
	ar = c + 748
	*I(p.Add(a, v(u(d))+548)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 4))) = o
	*I(p.Add(a, u(aq))) = ar
	bk = 556
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bm = bl + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bm))
	*J(p.Add(a, u(d))) = f
	as = c + 192
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = o
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = o
	at = c + 204
	*I(p.Add(a, v(u(d))+4)) = at
	*I(p.Add(a, u(as))) = at
	bn = 12
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bp = bo + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bp))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(o)
	*B(p.Add(a, v(u(d))+1090)) = b(o)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if bq&1 == 0 {
		goto t
	}
	br = i(*B(p.Add(a, v(u(l1))+33)))
	if br&16 != 0 {
		goto l
	}
	bs = 472
	T = l1 + bs
	bt = base.AtomicFence(m)
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(472), 4)))))
	if au < 1 {
		goto u
	}
	E = au
v:
	a8++
	if a8&16383 == 0 {
		base.SpinRelax()
	}
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), base.Ui32(E), base.Ui32(E+-1)))
	if W == E {
		goto w
	}
	if 0 < W {
		E = W
		goto v
	}
u:
	*J(p.Add(a, v(u(c))+32)) = base.I64_extend_i32_u(i(515677)) | 1949915152384
	dY = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+16)) = dY
	Fn58609(m, T, 0, c+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
x:
	aw = Fn53755(m, c+184, 8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = 64
	bD = i(*B(p.Add(a, v(u(l1))+46)))
	if bD&192 != 0 {
		goto l
	}
	bE = *I(p.Add(a, v(u(l1))+20))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 49, 1))))
	if bF&1 != 0 {
		goto y
	}
	ax = 24578
z:
	X = ax
m:
	*I(p.Add(a, v(u(c))+1348)) = l0
	bG = i(*B(p.Add(a, v(u(l1))+33)))
	if bG&16 == 0 {
		goto A
	}
	*I(p.Add(a, v(u(c))+36)) = 485
	*I(p.Add(a, v(u(c))+32)) = 515677
	dZ = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = dZ
	ay = 0
	Fn58614(m, l1+472, ay, c+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	az = ay
B:
	*I(p.Add(a, v(u(c))+1356)) = az
	bJ = Fn58305(m, l1, l2, X, c+1328, c+184)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = i(*B(p.Add(a, v(u(l1))+33)))
	if bL&16 == 0 {
		goto f
	}
	bM = 480
	d0 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(480), 8)))))
	d1 = d0 + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l1, i(480), 8))), v(d1))
	d2 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(480), 8)))))
	if d2 != 0 {
		goto f
	}
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(472), 4)))))
	if bN < 1 {
		goto C
	}
	bO = 0
	base.AtomicStore32_8(m, l1, i(477), bO)
	Y = 268435456
	bP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(472), 4))), base.Ui32(Y)))
	if Y < bP+Y {
		goto D
	}
	Fn58989(m, 0, 500378, 444)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = c + 1488
	return
E:
	cN = Fn53157(m, c+184)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto e
	}
	if aP != 0 {
		goto g
	}
	aQ = l1 + 472
	aR = c + 36
	aS = c + 748
	aT = c + 204
	ab = 0
F:
	base.MemoryFill(m, c+1328, i(0), i(63))
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1400)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1392)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1412)), 0, 8))) = ai
	cP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1420)), 0, 1))) = b(cP)
	cQ = 1
	*B(p.Add(a, v(u(c))+1408)) = b(cQ)
	base.MemoryFill(m, c+1424, i(0), i(60))
	aU = c + 192
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8))) = y
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = n
	*I(p.Add(a, u(aU))) = aT
	*J(p.Add(a, v(u(c))+184)) = y
	*I(p.Add(a, v(u(c))+724)) = n
	*J(p.Add(a, v(u(c))+716)) = y
	*I(p.Add(a, v(u(c))+188)) = aT
	cR = 196
	cS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(196), 4)))))
	aV = 1
	cT = cS + aV
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(196), 4))), u(cT))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 8))) = y
	*I(p.Add(a, v(u(c))+1268)) = n
	*J(p.Add(a, v(u(c))+1260)) = y
	*I(p.Add(a, v(u(c))+736)) = aS
	*I(p.Add(a, v(u(c))+732)) = aS
	cU = 740
	cV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(740), 4)))))
	cW = cV + aV
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(740), 4))), u(cW))
	*I(p.Add(a, v(u(c))+1276)) = n
	*B(p.Add(a, v(u(c))+1274)) = b(n)
	*I(p.Add(a, v(u(c))+1288)) = n
	cX = i(*B(p.Add(a, k[70])))
	if cX != 0 {
		goto o
	}
	Q = *I(p.Add(a, k[69]))
	a6 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Q, i(64), 8)))))
	if -1 < a6 {
		aj = a6
		goto G
	}
	d5 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Q, i(72), 8)))))
	aj = d5
G:
	d6 = base.I64_div_u_s(aj, j(496))
	d7 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Q, i(2752), 8)))))
	if v(aj+d6<<4+12) <= v(d7) {
		goto o
	}
	Fn57126(m, Q)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
o:
	e = c + 184
	ac = 1
	r = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = g
	aW = c + 736
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(ac)
	*I(p.Add(a, v(u(e))+1084)) = r
	*J(p.Add(a, v(u(e))+1076)) = g
	aX = c + 748
	*I(p.Add(a, v(u(e))+548)) = aX
	*I(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 4))) = r
	*I(p.Add(a, u(aW))) = aX
	cZ = 556
	c0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	c1 = c0 + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(c1))
	*J(p.Add(a, u(e))) = g
	aY = c + 192
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = g
	*I(p.Add(a, v(u(e))+540)) = r
	*J(p.Add(a, v(u(e))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = r
	aZ = c + 204
	*I(p.Add(a, v(u(e))+4)) = aZ
	*I(p.Add(a, u(aY))) = aZ
	c2 = 12
	c3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	c4 = c3 + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(c4))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = g
	*H(p.Add(a, v(u(e))+1088)) = h(r)
	*B(p.Add(a, v(u(e))+1090)) = b(r)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	c5 = i(*B(p.Add(a, v(u(l1))+47)))
	if c5&1 == 0 {
		goto H
	}
	*I(p.Add(a, v(u(c))+36)) = 324
	*I(p.Add(a, v(u(c))+32)) = 515677
	d8 = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, u(c))) = d8
	Fn58614(m, aQ, 0, c)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	a0 = Fn53755(m, c+184, 8)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4))) = 256
	c8 = i(*B(p.Add(a, v(u(l1))+46)))
	if c8&192 != 0 {
		af = 1
		goto I
	}
H:
	c9 = Fn58305(m, l1, l2, 65569, c+1328, c+184)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	R = 1
	switch c9 {
	default:
	case 1:
		C = R
		goto h
	case 2, 3:
		goto J
	}
	dc = Fn58249(m, l0, l1, l2)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	if dc == 0 {
		C = R
		goto h
	}
	de = *I(p.Add(a, v(u(c))+1336))
	df = *I(p.Add(a, v(u(l1))+20))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 48, 4)))
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(de+dg&1+-6)), 0, 1))))
	if dh&32 != 0 {
		goto K
	}
	ad = Fn52838(m, c+32, 1, 12832)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = 11150416
	dj = Fn9639(m, aR, 1510584, 49)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	s = Fn54261(m, aR, l1+12)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	dm = Fn9639(m, s, 1524434, 10)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto c
	}
	do = *I(p.Add(a, v(u(l1))+20))
	dp = Fn54262(m, s, do+20)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	dr = Fn9639(m, s, 1545058, 9)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	Fn54515(m, s, l2)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	du = Fn9639(m, s, 1546131, 10)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+28)) = l1
	dw = *I(p.Add(a, v(u(c))+1336))
	*I(p.Add(a, v(u(c))+24)) = dw
	dx = Fn57951(m, s, c+24)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto c
	}
	dG = Fn59015(m, ad)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	C = R
h:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1468, 4)))
	Fn9058(m, dI)
	a = m.M
	a3 = 0
	*I(p.Add(a, v(u(c))+1468)) = a3
	a4 = *I(p.Add(a, v(u(c))+1404))
	if a4 == a3 {
		goto L
	}
	Fn54401(m, a4, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+1404)) = 0
L:
	t = 0
	*I(p.Add(a, v(u(c))+1424)) = t
	*I(p.Add(a, v(u(c))+1344)) = t
	*I(p.Add(a, v(u(c))+1336)) = t
	*B(p.Add(a, v(u(c))+1420)) = b(t)
	*I(p.Add(a, v(u(c))+1464)) = t
	*I(p.Add(a, v(u(c))+1456)) = t
	*I(p.Add(a, v(u(c))+1416)) = 8
	af = C
I:
	Fn57561(m, c+184)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	dO = Fn53157(m, c+184)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto e
	}
	if af|base.B2i32(99 < u(ab)) != 1 {
		goto M
	}
	if af != 0 {
		goto g
	}
	Fn58989(m, 116002, 515677, 613)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cK = i(m.ExcTag)
	d4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = Fn53157(m, c+184)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto e
	}
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(d4)
		m.ExcPending = 1
	}
e:
	return
p:
	Fn57561(m, c+184)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto E
l:
	aP = 1
	goto p
w:
	by = 454
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 522, 2))) = h(by)
	*I(p.Add(a, v(u(l1))+512)) = 515677
	bz = m.G1
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz+376)), 0, 4)))
	bB = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l1, i(492), 4))), base.Ui32(bA)))
	goto x
t:
	bv = *I(p.Add(a, v(u(l1))+20))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 49, 1))))
	if bw&1 != 0 {
		X = 2
		goto m
	}
	bx = i(*B(p.Add(a, v(u(l1))+33)))
	if bx&16 != 0 {
		goto N
	}
	av = 8194
O:
	X = av
	goto m
N:
	av = 2
	goto O
y:
	ax = 16386
	goto z
A:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	az = bI
	goto B
f:
	aA = 1
	if bJ != 0 {
		aa = aA
		goto j
	}
	bY = Fn58249(m, l0, l1, l2)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		aa = aA
		goto j
	}
	aB = *I(p.Add(a, v(u(c))+1336))
	b0 = *I(p.Add(a, v(u(l1))+20))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 48, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB+b1&1+-6)), 0, 1))))
	if b2&32 != 0 {
		goto P
	}
	F = Fn52838(m, c+32, 1, 12833)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 11150416
	aC = F + 4
	b4 = Fn9639(m, aC, 1510584, 49)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto d
	}
	q = Fn54261(m, aC, l1+12)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto d
	}
	b7 = Fn9639(m, q, 1524434, 10)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto d
	}
	b9 = *I(p.Add(a, v(u(l1))+20))
	ca = Fn54262(m, q, b9+20)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto d
	}
	cc = Fn9639(m, q, 1545058, 9)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto d
	}
	Fn54515(m, q, l2)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto d
	}
	cf = Fn9639(m, q, 1546131, 10)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+28)) = l1
	ch = *I(p.Add(a, v(u(c))+1336))
	*I(p.Add(a, v(u(c))+24)) = ch
	ci = Fn57951(m, q, c+24)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto d
	}
	cF = Fn59015(m, F)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1468, 4)))
	Fn9058(m, cH)
	a = m.M
	aM = 0
	*I(p.Add(a, v(u(c))+1468)) = aM
	aN = *I(p.Add(a, v(u(c))+1404))
	if aN == aM {
		goto Q
	}
	Fn54401(m, aN, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1404)) = 0
Q:
	*I(p.Add(a, v(u(c))+1336)) = 0
	aO = 1
R:
	A = 0
	*I(p.Add(a, v(u(c))+1424)) = A
	*I(p.Add(a, v(u(c))+1344)) = A
	*B(p.Add(a, v(u(c))+1420)) = b(A)
	*I(p.Add(a, v(u(c))+1464)) = A
	*I(p.Add(a, v(u(c))+1456)) = A
	*I(p.Add(a, v(u(c))+1416)) = 8
	aP = aO
	goto p
C:
	bX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(472), 4))), base.Ui32(i(268435456))))
	goto f
D:
	bR = base.AtomicLoad32_8u(m, l1, i(476))
	if bR != 1 {
		goto f
	}
	bS = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l1, i(476), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 496, 4)))
	Fn57688(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 0
	bW = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = bW + 1
	goto f
j:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1468, 4)))
	Fn9058(m, cD)
	a = m.M
	aK = 0
	*I(p.Add(a, v(u(c))+1468)) = aK
	aL = *I(p.Add(a, v(u(c))+1404))
	if aL == aK {
		goto S
	}
	Fn54401(m, aL, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1404)) = 0
S:
	*I(p.Add(a, v(u(c))+1336)) = 0
	aO = aa
	goto R
P:
	cn = i(*B(p.Add(a, v(u(l1))+33)))
	if cn&16 == 0 {
		goto i
	}
	aD = 0
	aE = *I(p.Add(a, v(u(c))+1404))
	if aE == aD {
		Z = aD
		goto q
	}
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 904, 4)))
	if aG == aF {
		Z = aF
		goto q
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 44, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 48, 4)))
	Z = cp
q:
	cq = 0
	cr = *I(p.Add(a, k[48]))
	z = (cq - cr) & aB
	G = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, v(u(c))+36)) = G<<(uint(K)%32) | G&L<<(uint(N)%32) | (i(u(G)>>(uint(N)%32))&L | i(u(G)>>(uint(K)%32)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 34, 4)))
	*I(p.Add(a, v(u(c))+32)) = O<<(uint(K)%32) | O&L<<(uint(N)%32) | (i(u(O)>>(uint(N)%32))&L | i(u(O)>>(uint(K)%32)))
	cs = Fn56905(m, Z, c+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto i
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 54, 1))))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 55, 1))))
	if 1 < u(cu<<8|cv) {
		goto i
	}
	P = *I(p.Add(a, v(u(z))+4))
	aH = 24
	aI = 65280
	aJ = 8
	cw = *I(p.Add(a, v(u(l1))+28))
	if P<<(uint(aH)%32)|P&aI<<(uint(aJ)%32)|(i(u(P)>>(uint(aJ)%32))&aI|i(u(P)>>(uint(aH)%32))) == cw {
		goto i
	}
	Fn54310(m, c+1328)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn57561(m, c+184)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn53157(m, c+184)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto g
d:
	ck = i(m.ExcTag)
	d3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = Fn59015(m, F)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(d3)
		m.ExcPending = 1
	}
	goto a
i:
	cB = Fn54389(m, c+1328, c+184)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aa = cB
	goto j
b:
	dL = i(m.ExcTag)
	eb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dM = Fn53157(m, c+184)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto e
	}
	{
		m.ExcTag = u(dL)
		m.ExcVals[0] = v(eb)
		m.ExcPending = 1
	}
	goto e
J:
	Fn58989(m, 0, 515677, 366)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	goto n
K:
	ae = 0
	a1 = c + 1328
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	dD = Fn54390(m, c+1324, ae, a1, ae, ae, 0, ea, dC, c+184, a1, l0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	a2 = *I(p.Add(a, v(u(c))+1324))
	if a2 == 10 {
		C = R
		goto h
	}
	if a2 != 14 {
		goto T
	}
	C = 0
	goto h
c:
	dz = i(m.ExcTag)
	d9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dA = Fn59015(m, ad)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	{
		m.ExcTag = u(dz)
		m.ExcVals[0] = v(d9)
		m.ExcPending = 1
	}
	goto b
T:
	Fn58989(m, 0, 515677, 401)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	goto n
M:
	*J(p.Add(a, v(u(c))+184)) = 50000000
	dR = m.G0
	w = dR - 16
	m.G0 = w
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8)))
	if ak < 1 {
		goto r
	}
	a7 = base.I64_div_u_s(ak, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = a7
	ec = a7*3294967296 + ak
	*U(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = u(ec)
	dS = m.G1
U:
	dT = Fn9094(m, w, w)
	a = m.M
	if dT != -1 {
		goto r
	}
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dS+28)), 0, 4)))
	if dU == 27 {
		goto U
	}
r:
	m.G0 = w + 16
	ab = ab + 1
	goto F
}
func Fn61793(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, ck, cl, cm, cn, co, cp, cq, cr, cs, b, s, au, ct, av, P i
	var cu, aw, cv, ax, ay, cw, cx, cy, az, cz, cA, x, c, aA, cB, aB i
	var Q, cC, aC, cD, aD, aE, cE, cF, cG, aF, cH, cI, y, e, aG, cJ i
	var aH, R, cK, aI, aJ, aK, aL, aM, cL, S, cM, aN, aO, aP, cN, z i
	var aQ, aR, A, f, aS, cO, aT, T, cP, aU, aV, aW, aX, aY, cQ, W i
	var cR, aZ, a0, a1, cS, B, a2, a3, C, g, a4, cT, a5, X, cU, a6 i
	var a7, a8, a9, ba, cV, Y, cW, bb, bc, bd, cX, D, be, bf, bg, bh i
	var cY, cZ, E, h, bi, c0, bj, Z, c1, bk, bl, bm, bn, bo, c2, aa i
	var c3, bp, bq, br, c4, F, bs, bt, G, l, bu, c5, bv, ab, c6, bw i
	var bx, by, bz, bA, c7, ac, c8, bB, bC, bD, c9, H, bE, bF, K, n i
	var bG, da, bH, ad, db, bI, bJ, bK, bL, bM, dc, ae, dd, bN, bO, bP i
	var de, L, bQ, bR, N, o, bS, df, bT, af, dg, bU, bV, bW, bX, bY i
	var dh, ag, di, bZ, b0, b1, dj, O, b2, b3, dk, b4, b5, ah, dl, dm i
	var b6, b7, t, b8, dn, b9, ai, do, dp, ca, cb, w, cc, cd, ce, cf i
	var dq, dr, ds, cg, dt, du, dv, aj, ak, ch, d, dw, q, ci, dx, al i
	var dy, am, dz, dA, dB, an, dC, dD, dE, ao, dF, dG, dH, ap, dI, dJ j
	var dK, aq, dL, dM, dN, ar, dO, dP, dQ, as, dR, dS, dT, at, cj j
	_, _, _ = cA, cI, ds
	r = 0
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18695392, 4))) = ck
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4))) = cl
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4))) = cm
	cn = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4))) = cn
	co = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, k[71])) = co
	cp = *I(p.Add(a, v(u(l0))+144))
	*I(p.Add(a, k[72])) = cp
	cq = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, k[73])) = cq
	cr = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, k[74])) = cr
	cs = *I(p.Add(a, v(u(l0))+172))
	*I(p.Add(a, k[75])) = cs
	*I(p.Add(a, k[76])) = r
	*I(p.Add(a, k[77])) = r
	*I(p.Add(a, k[78])) = r
	dy = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, r, i(18695200), 8))), v(dy))
	b = *I(p.Add(a, k[79]))
	s = *I(p.Add(a, v(u(l0))+64))
	au = 1
	base.AtomicStore32_8(m, b, i(4), au)
	base.AtomicStore32_8(m, b, i(5), au)
	ct = 1048576
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), u(ct))
	av = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4))), u(av))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4))), u(av))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(r))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), u(r))
	P = r
p:
	cu = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+148+P, i(0), 4))), u(cu))
	aw = P + 4
	if aw != 4096 {
		P = aw
		goto p
	}
	if s != 0 {
		goto q
	}
	cv = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4))), u(cv))
b:
	cA = Fn9545(m, b+4248, 0)
	a = m.M
	x = 0
	c = *I(p.Add(a, k[80]))
	aA = 1
	base.AtomicStore32_8(m, c, i(4), aA)
	base.AtomicStore32_8(m, c, i(5), aA)
	cB = 1048576
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), u(cB))
	aB = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4))), u(aB))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(144), 4))), u(aB))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(x))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(x))
	Q = x
r:
	cC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+148+Q, i(0), 4))), u(cC))
	aC = Q + 4
	if aC != 4096 {
		Q = aC
		goto r
	}
	if s != 0 {
		goto s
	}
	cD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4))), u(cD))
c:
	cI = Fn9545(m, c+4248, 0)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+68))
	e = 0
	aG = 1
	base.AtomicStore32_8(m, e, i(18543044), aG)
	base.AtomicStore32_8(m, e, i(18543045), aG)
	cJ = 1048576
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18543048), 4))), u(cJ))
	aH = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18543180), 4))), u(aH))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18543184), 4))), u(aH))
	*I(p.Add(a, k[81])) = e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18543052), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18543116), 4))), u(e))
	R = 148
t:
	cK = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R+18543040, i(0), 4))), u(cK))
	aI = R + 4
	if aI != 4244 {
		R = aI
		goto t
	}
	if y != 0 {
		goto u
	}
	aJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aJ, i(18543180), 4))), u(aJ))
d:
	cN = m.G0
	z = cN - 32
	aQ = z + 16
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = am
	aR = z + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = am
	dz = *J(p.Add(a, v(u(z))+8))
	*J(p.Add(a, base.MemoryEA(m, 18547288, 0, 8))) = dz
	dA = *J(p.Add(a, u(aQ)))
	*J(p.Add(a, base.MemoryEA(m, 18547296, 0, 8))) = dA
	dB = *J(p.Add(a, u(aR)))
	*J(p.Add(a, base.MemoryEA(m, 18547304, 0, 8))) = dB
	A = *I(p.Add(a, v(u(l0))+72))
	f = 0
	aS = 1
	base.AtomicStore32_8(m, f, i(18547320), aS)
	base.AtomicStore32_8(m, f, i(18547321), aS)
	cO = 65536
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18547324), 4))), u(cO))
	aT = 256
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18547456), 4))), u(aT))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18547460), 4))), u(aT))
	*I(p.Add(a, k[82])) = f
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18547328), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18547392), 4))), u(f))
	T = 148
v:
	cP = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, T+18547316, i(0), 4))), u(cP))
	aU = T + 4
	if aU != 1172 {
		T = aU
		goto v
	}
	if A != 0 {
		goto w
	}
	aV = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aV, i(18547456), 4))), u(aV))
e:
	cS = m.G0
	B = cS - 32
	a2 = B + 16
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = an
	a3 = B + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8))) = an
	dC = *J(p.Add(a, v(u(B))+8))
	*J(p.Add(a, base.MemoryEA(m, 18548492, 0, 8))) = dC
	dD = *J(p.Add(a, u(a2)))
	*J(p.Add(a, base.MemoryEA(m, 18548500, 0, 8))) = dD
	dE = *J(p.Add(a, u(a3)))
	*J(p.Add(a, base.MemoryEA(m, 18548508, 0, 8))) = dE
	C = *I(p.Add(a, v(u(l0))+84))
	g = 0
	a4 = 1
	base.AtomicStore32_8(m, g, i(18548524), a4)
	base.AtomicStore32_8(m, g, i(18548525), a4)
	cT = 16777216
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18548528), 4))), u(cT))
	a5 = 4096
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18548660), 4))), u(a5))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18548664), 4))), u(a5))
	*I(p.Add(a, k[83])) = g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18548532), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18548596), 4))), u(g))
	X = 148
x:
	cU = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, X+18548520, i(0), 4))), u(cU))
	a6 = X + 4
	if a6 != 16532 {
		X = a6
		goto x
	}
	if C != 0 {
		goto y
	}
	a7 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a7, i(18548660), 4))), u(a7))
f:
	cX = m.G0
	D = cX - 32
	be = D + 16
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8))) = ao
	bf = D + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8))) = ao
	dF = *J(p.Add(a, v(u(D))+8))
	*J(p.Add(a, base.MemoryEA(m, 18565056, 0, 8))) = dF
	dG = *J(p.Add(a, u(be)))
	*J(p.Add(a, base.MemoryEA(m, 18565064, 0, 8))) = dG
	dH = *J(p.Add(a, u(bf)))
	*J(p.Add(a, base.MemoryEA(m, 18565072, 0, 8))) = dH
	bg = *I(p.Add(a, k[84]))
	if bg < 1 {
		goto l
	}
	bh = Fn61769(m, 18647936, bg, 4, 32)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*I(p.Add(a, k[77])) = bh
	if bh != 0 {
		goto l
	}
	cZ = 0
	*I(p.Add(a, k[84])) = cZ
g:
	return 1
q:
	if s < 1 {
		goto z
	}
	ax = i(u(s) >> 10)
	ay = s & 1023
	if ay != 0 {
		goto A
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4))), u(ax))
B:
	cx = 0
	base.AtomicStore32_8(m, b, i(5), cx)
	cy = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(cy) < 1025 {
		goto b
	}
	az = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4))), u(az))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4))), u(az))
	goto b
z:
	cz = 0
	base.AtomicStore32_8(m, b, i(5), cz)
	goto b
A:
	cw = ax + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4))), u(cw))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4))), u(ay))
	goto B
s:
	if s < 1 {
		goto C
	}
	aD = i(u(s) >> 10)
	aE = s & 1023
	if aE != 0 {
		goto D
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4))), u(aD))
E:
	cF = 0
	base.AtomicStore32_8(m, c, i(5), cF)
	cG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4)))))
	if u(cG) < 1025 {
		goto c
	}
	aF = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4))), u(aF))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(144), 4))), u(aF))
	goto c
C:
	cH = 0
	base.AtomicStore32_8(m, c, i(5), cH)
	goto c
D:
	cE = aD + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4))), u(cE))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(144), 4))), u(aE))
	goto E
u:
	if y < 1 {
		goto F
	}
	aK = i(u(y) >> 10)
	aL = y & 1023
	if aL != 0 {
		goto G
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18543180), 4))), u(aK))
H:
	S = 0
	base.AtomicStore32_8(m, S, i(18543045), S)
	cM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(18543180), 4)))))
	if u(cM) < 1025 {
		goto d
	}
	aN = 0
	aO = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aN, i(18543180), 4))), u(aO))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aN, i(18543184), 4))), u(aO))
	goto d
F:
	aP = 0
	base.AtomicStore32_8(m, aP, i(18543045), aP)
	goto d
G:
	aM = 0
	cL = aK + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aM, i(18543180), 4))), u(cL))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aM, i(18543184), 4))), u(aL))
	goto H
w:
	if A < 1 {
		goto I
	}
	aW = i(u(A) >> 8)
	aX = A & 255
	if aX != 0 {
		goto J
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18547456), 4))), u(aW))
K:
	W = 0
	base.AtomicStore32_8(m, W, i(18547321), W)
	cR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(18547456), 4)))))
	if u(cR) < 257 {
		goto e
	}
	aZ = 0
	a0 = 256
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aZ, i(18547456), 4))), u(a0))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aZ, i(18547460), 4))), u(a0))
	goto e
I:
	a1 = 0
	base.AtomicStore32_8(m, a1, i(18547321), a1)
	goto e
J:
	aY = 0
	cQ = aW + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aY, i(18547456), 4))), u(cQ))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aY, i(18547460), 4))), u(aX))
	goto K
y:
	if C < 1 {
		goto L
	}
	a8 = i(u(C) >> 12)
	a9 = C & 4095
	if a9 != 0 {
		goto M
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18548660), 4))), u(a8))
N:
	Y = 0
	base.AtomicStore32_8(m, Y, i(18548525), Y)
	cW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(18548660), 4)))))
	if u(cW) < 4097 {
		goto f
	}
	bb = 0
	bc = 4096
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bb, i(18548660), 4))), u(bc))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bb, i(18548664), 4))), u(bc))
	goto f
L:
	bd = 0
	base.AtomicStore32_8(m, bd, i(18548525), bd)
	goto f
M:
	ba = 0
	cV = a8 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ba, i(18548660), 4))), u(cV))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ba, i(18548664), 4))), u(a9))
	goto N
l:
	E = *I(p.Add(a, v(u(l0))+80))
	h = 0
	bi = 1
	base.AtomicStore32_8(m, h, i(18565088), bi)
	base.AtomicStore32_8(m, h, i(18565089), bi)
	c0 = 1048576
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18565092), 4))), u(c0))
	bj = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18565224), 4))), u(bj))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18565228), 4))), u(bj))
	*I(p.Add(a, k[85])) = h
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18565096), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18565160), 4))), u(h))
	Z = 148
O:
	c1 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Z+18565084, i(0), 4))), u(c1))
	bk = Z + 4
	if bk != 4244 {
		Z = bk
		goto O
	}
	if E != 0 {
		goto P
	}
	bl = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bl, i(18565224), 4))), u(bl))
h:
	c4 = m.G0
	F = c4 - 32
	bs = F + 16
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8))) = ap
	bt = F + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = ap
	dI = *J(p.Add(a, v(u(F))+8))
	*J(p.Add(a, base.MemoryEA(m, 18569332, 0, 8))) = dI
	dJ = *J(p.Add(a, u(bs)))
	*J(p.Add(a, base.MemoryEA(m, 18569340, 0, 8))) = dJ
	dK = *J(p.Add(a, u(bt)))
	*J(p.Add(a, base.MemoryEA(m, 18569348, 0, 8))) = dK
	G = *I(p.Add(a, v(u(l0))+92))
	l = 0
	bu = 1
	base.AtomicStore32_8(m, l, i(18569364), bu)
	base.AtomicStore32_8(m, l, i(18569365), bu)
	c5 = 65536
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18569368), 4))), u(c5))
	bv = 256
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18569500), 4))), u(bv))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18569504), 4))), u(bv))
	*I(p.Add(a, k[86])) = l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18569372), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18569436), 4))), u(l))
	ab = 148
Q:
	c6 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ab+18569360, i(0), 4))), u(c6))
	bw = ab + 4
	if bw != 1172 {
		ab = bw
		goto Q
	}
	if G != 0 {
		goto R
	}
	bx = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bx, i(18569500), 4))), u(bx))
i:
	c9 = m.G0
	H = c9 - 32
	bE = H + 16
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8))) = aq
	bF = H + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = aq
	dL = *J(p.Add(a, v(u(H))+8))
	*J(p.Add(a, base.MemoryEA(m, 18570536, 0, 8))) = dL
	dM = *J(p.Add(a, u(bE)))
	*J(p.Add(a, base.MemoryEA(m, 18570544, 0, 8))) = dM
	dN = *J(p.Add(a, u(bF)))
	*J(p.Add(a, base.MemoryEA(m, 18570552, 0, 8))) = dN
	K = *I(p.Add(a, v(u(l0))+196))
	n = 0
	bG = 1
	base.AtomicStore32_8(m, n, i(18570568), bG)
	base.AtomicStore32_8(m, n, i(18570569), bG)
	da = 1048576
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18570572), 4))), u(da))
	bH = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18570704), 4))), u(bH))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18570708), 4))), u(bH))
	*I(p.Add(a, k[87])) = n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18570576), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18570640), 4))), u(n))
	ad = 148
S:
	db = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ad+18570564, i(0), 4))), u(db))
	bI = ad + 4
	if bI != 4244 {
		ad = bI
		goto S
	}
	if K != 0 {
		goto T
	}
	bJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bJ, i(18570704), 4))), u(bJ))
j:
	de = m.G0
	L = de - 32
	bQ = L + 16
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8))) = ar
	bR = L + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 8))) = ar
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = ar
	dO = *J(p.Add(a, v(u(L))+8))
	*J(p.Add(a, base.MemoryEA(m, 18574812, 0, 8))) = dO
	dP = *J(p.Add(a, u(bQ)))
	*J(p.Add(a, base.MemoryEA(m, 18574820, 0, 8))) = dP
	dQ = *J(p.Add(a, u(bR)))
	*J(p.Add(a, base.MemoryEA(m, 18574828, 0, 8))) = dQ
	N = *I(p.Add(a, v(u(l0))+76))
	o = 0
	bS = 1
	base.AtomicStore32_8(m, o, i(18574844), bS)
	base.AtomicStore32_8(m, o, i(18574845), bS)
	df = 65536
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18574848), 4))), u(df))
	bT = 256
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18574980), 4))), u(bT))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18574984), 4))), u(bT))
	*I(p.Add(a, k[88])) = o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18574852), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18574916), 4))), u(o))
	af = 148
U:
	dg = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, af+18574840, i(0), 4))), u(dg))
	bU = af + 4
	if bU != 1172 {
		af = bU
		goto U
	}
	if N != 0 {
		goto V
	}
	bV = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bV, i(18574980), 4))), u(bV))
k:
	dj = m.G0
	O = dj - 32
	b2 = O + 16
	as = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 8))) = as
	b3 = O + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 8))) = as
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = as
	dR = *J(p.Add(a, v(u(O))+8))
	*J(p.Add(a, base.MemoryEA(m, 18576016, 0, 8))) = dR
	dS = *J(p.Add(a, u(b2)))
	*J(p.Add(a, base.MemoryEA(m, 18576024, 0, 8))) = dS
	dT = *J(p.Add(a, u(b3)))
	*J(p.Add(a, base.MemoryEA(m, 18576032, 0, 8))) = dT
	dk = 0
	b4 = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if b4 == dk {
		goto m
	}
	b5 = 32
	ah = Fn61769(m, 18649984, b4, b5, b5)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*I(p.Add(a, k[90])) = ah
	if ah == 0 {
		goto g
	}
	dm = 0
	b6 = *I(p.Add(a, k[91]))
	if b6 == dm {
		goto m
	}
	b7 = b6
	t = ah
W:
	at = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8))) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 8))) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 8))) = -1
	b8 = b7 + -1
	if b8 != 0 {
		b7 = b8
		t = t + 32
		goto W
	}
m:
	dn = 0
	b9 = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if b9 == dn {
		goto n
	}
	ai = Fn61769(m, 18650240, b9, 216, 32)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*I(p.Add(a, k[92])) = ai
	if ai == 0 {
		goto g
	}
	dp = 0
	ca = *I(p.Add(a, k[93]))
	if ca == dp {
		goto n
	}
	cb = ca
	w = ai
X:
	cj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = cj
	*J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8))) = cj
	*J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8))) = -1
	base.MemoryFill(m, w+24, i(0), i(192))
	cc = cb + -1
	if cc != 0 {
		cb = cc
		w = w + 216
		goto X
	}
n:
	cd = 0
	ce = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if ce == cd {
		al = cd
		goto o
	}
	cf = 0
	dq = Fn61769(m, 18650496, ce, 36, 32)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = 18695460
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, cf, i(18695460), 4))), u(dq))
	cg = 0
	dt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cg, i(18695460), 4)))))
	if dt == cg {
		goto g
	}
	du = 0
	dv = *I(p.Add(a, k[89]))
	if dv == du {
		al = cf
		goto o
	}
	aj = 0
	ak = aj
	ch = aj
Y:
	d = 0
	dw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(18695460), 4)))))
	q = dw + ak
	base.AtomicStore32_8(m, q, d, d)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q+4, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q+8, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q+12, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q+16, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q+20, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q+24, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q+28, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q+32, i(0), 4))), u(d))
	ci = ch + 1
	dx = *I(p.Add(a, k[89]))
	if u(ci) < u(dx) {
		ak = ak + 36
		ch = ci
		goto Y
	}
	al = aj
o:
	return al
a:
	return 0
P:
	if E < 1 {
		goto Z
	}
	bm = i(u(E) >> 10)
	bn = E & 1023
	if bn != 0 {
		goto aa
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18565224), 4))), u(bm))
ab:
	aa = 0
	base.AtomicStore32_8(m, aa, i(18565089), aa)
	c3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aa, i(18565224), 4)))))
	if u(c3) < 1025 {
		goto h
	}
	bp = 0
	bq = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bp, i(18565224), 4))), u(bq))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bp, i(18565228), 4))), u(bq))
	goto h
Z:
	br = 0
	base.AtomicStore32_8(m, br, i(18565089), br)
	goto h
aa:
	bo = 0
	c2 = bm + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bo, i(18565224), 4))), u(c2))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bo, i(18565228), 4))), u(bn))
	goto ab
R:
	if G < 1 {
		goto ac
	}
	by = i(u(G) >> 8)
	bz = G & 255
	if bz != 0 {
		goto ad
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18569500), 4))), u(by))
ae:
	ac = 0
	base.AtomicStore32_8(m, ac, i(18569365), ac)
	c8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(18569500), 4)))))
	if u(c8) < 257 {
		goto i
	}
	bB = 0
	bC = 256
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bB, i(18569500), 4))), u(bC))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bB, i(18569504), 4))), u(bC))
	goto i
ac:
	bD = 0
	base.AtomicStore32_8(m, bD, i(18569365), bD)
	goto i
ad:
	bA = 0
	c7 = by + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bA, i(18569500), 4))), u(c7))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bA, i(18569504), 4))), u(bz))
	goto ae
T:
	if K < 1 {
		goto af
	}
	bK = i(u(K) >> 10)
	bL = K & 1023
	if bL != 0 {
		goto ag
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18570704), 4))), u(bK))
ah:
	ae = 0
	base.AtomicStore32_8(m, ae, i(18570569), ae)
	dd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ae, i(18570704), 4)))))
	if u(dd) < 1025 {
		goto j
	}
	bN = 0
	bO = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bN, i(18570704), 4))), u(bO))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bN, i(18570708), 4))), u(bO))
	goto j
af:
	bP = 0
	base.AtomicStore32_8(m, bP, i(18570569), bP)
	goto j
ag:
	bM = 0
	dc = bK + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bM, i(18570704), 4))), u(dc))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bM, i(18570708), 4))), u(bL))
	goto ah
V:
	if N < 1 {
		goto ai
	}
	bW = i(u(N) >> 8)
	bX = N & 255
	if bX != 0 {
		goto aj
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574980), 4))), u(bW))
ak:
	ag = 0
	base.AtomicStore32_8(m, ag, i(18574845), ag)
	di = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ag, i(18574980), 4)))))
	if u(di) < 257 {
		goto k
	}
	bZ = 0
	b0 = 256
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bZ, i(18574980), 4))), u(b0))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bZ, i(18574984), 4))), u(b0))
	goto k
ai:
	b1 = 0
	base.AtomicStore32_8(m, b1, i(18574845), b1)
	goto k
aj:
	bY = 0
	dh = bW + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bY, i(18574980), 4))), u(dh))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bY, i(18574984), 4))), u(bX))
	goto ak
}
