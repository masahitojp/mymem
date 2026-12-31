package p130

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p129"
	"sync/atomic"
	p "unsafe"
)

func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ad, c, ae, af, o, ag, k, J, e, ah, ai, aj, q, ak, al, K i
	var am, an, ao, L, ap, aq, N, ar, as, at, r, au, h, O, P, av i
	var aw, s, ax, t, f, ay, az, aA, aB, aC, Q, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, R, aN, S, aO, aP, aQ, aR, aS, T, aT, aU i
	var U, g, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var w, a9, ba, bb, V, x, bc, bd, W, y, z, A, C, be, bf, X i
	var D, bg, bh, l, bi, bj, E, bk, bl, Y, F, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, Z, bv, G, bw, bx, by, n, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL, H, aa, ab, bM, bN, bO, bP, bQ i
	var bR, ac, bS, bT, bU, d i
	var bV, bW j
	ad = m.G0
	c = ad - 128
	m.G0 = c
	if l2 == 1 {
		goto i
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 527678, 107, 232694)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	Fn654(m, l0, 80, 786691, o, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = o
b:
	m.G0 = c + 128
	return d
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2600, 4)))
	J = *I(p.Add(a, v(u(l0))+2596))
	e = *I(p.Add(a, v(u(l0))+2476))
	if e != 0 {
		goto e
	}
	ah = *I(p.Add(a, v(u(l0))+2480))
	if ah != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 527678, 116, 232694)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 0
	Fn654(m, l0, 80, 786691, q, q)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		d = q
		goto b
	}
a:
	return 0
e:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if al != 21 {
		goto j
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if K == 0 {
		goto k
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	base.MemoryCopy(m, am, an, K)
k:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = ao
l:
	d = 1
	goto b
f:
	d = 0
	goto b
j:
	L = *I(p.Add(a, v(u(l0))+2480))
	if L == 0 {
		goto m
	}
	ap = Fn3070(m, L)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = ap
n:
	if l3 != 0 {
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2612, 4)))
	if u(O) < u(P+1) {
		goto f
	}
	*I(p.Add(a, v(u(l1))+8)) = O - P
o:
	if 7 < u(h) {
		goto p
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 527678, 159, 232694)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = 0
	Fn654(m, l0, 80, 786691, s, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = s
	goto b
m:
	N = Fn2793(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if -1 < N {
		h = N
		goto n
	}
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 527678, 140, 232694)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = 0
	Fn654(m, l0, 80, 786691, r, r)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = r
	goto b
p:
	t = h + -8
	if t == 0 {
		goto q
	}
	base.MemoryCopy(m, k, J, t)
q:
	f = 0
r:
	if f != 8 {
		ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+f+2452)), 0, 1))))
		az = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+J+f)), 0, 1))))
		aA = ay ^ az
		*B(p.Add(a, base.MemoryEA(m, v(u(k+h+f+-8)), 0, 1))) = b(aA)
		f = f + 1
		goto r
	}
	aB = Fn700(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto f
	}
	Q = 0
	aD = Fn3778(m, c+12, c+123, 5, Q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto c
	}
	bV = j(*I(p.Add(a, v(u(l1))+4)))
	aF = Fn3788(m, c+12, bV, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto c
	}
	bW = j(*I(p.Add(a, u(l1))))
	aH = Fn3788(m, c+12, bW, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2612, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aL = Fn3788(m, c+12, base.I64_extend_i32_u(aJ+aK), 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto c
	}
	R = c + 44
	if R != 0 {
		goto s
	}
	S = 0
t:
	if S == 0 {
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if aO != 5 {
		goto c
	}
	aP = Fn3789(m, c+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto u
	}
c:
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 527678, 180, 232694)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = 0
	Fn654(m, l0, 80, 786691, T, T)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn3797(m, c+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = Q
	goto b
u:
	U = *I(p.Add(a, v(u(l0))+2480))
	if U == 0 {
		goto v
	}
	g = Fn3068(m, U)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	aW = Fn3073(m, g, k, h)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto d
	}
	aY = Fn3073(m, g, c+123, 5)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto d
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	a1 = *I(p.Add(a, v(u(l1))+8))
	a2 = Fn3073(m, g, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto d
	}
	a4 = *I(p.Add(a, v(u(l0))+2612))
	a5 = Fn3074(m, g, c+48, c+40, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto w
	}
d:
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 527678, 193, 232694)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = 0
	Fn654(m, l0, 80, 786691, w, w)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	D = w
g:
	Fn3067(m, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = D
	goto b
s:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aN
	S = 1
	goto t
v:
	if e != 0 {
		goto x
	}
	l = 0
y:
	if l != 0 {
		goto z
	}
	Fn2571(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn2573(m, 527678, 213, 232694)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	E = 0
	Fn654(m, l0, 80, 786691, E, E)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = E
	goto b
w:
	ba = *I(p.Add(a, v(u(l1))+20))
	bb = *I(p.Add(a, v(u(l1))+8))
	V = ba + bb
	x = *I(p.Add(a, v(u(l0))+2612))
	if l3 == 0 {
		goto A
	}
	if x == 0 {
		goto B
	}
	base.MemoryCopy(m, V, c+48, x)
B:
	bc = *I(p.Add(a, v(u(l1))+8))
	bd = *I(p.Add(a, v(u(l0))+2612))
	*I(p.Add(a, v(u(l1))+8)) = bc + bd
C:
	D = 1
	goto g
A:
	W = 0
	y = c + 48
	z = V
	A = x
	C = W
D:
	if A != 0 {
		be = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
		bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
		X = 1
		y = y + X
		z = z + X
		A = A + -1
		C = be ^ bf | C
		goto D
	}
	if C&255 != 0 {
		D = W
		goto g
	}
	goto C
z:
	if l != 0 {
		goto E
	}
	Y = 0
F:
	F = 0
	bm = Fn2723(m, e, F, F, F, k, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm < 1 {
		goto G
	}
	if l3 != 0 {
		goto h
	}
	bo = *I(p.Add(a, v(u(l0))+2612))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	bq = *I(p.Add(a, v(u(l1))+8))
	br = Fn2721(m, e, 17, bo, bp+bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if 0 < br {
		goto h
	}
G:
	Fn2571(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn2573(m, 527678, 220, 232694)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Z = 0
	Fn654(m, l0, 80, 786691, Z, Z)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = 0
	goto b
x:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = bh
	goto y
E:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Y = bl & 983047
	goto F
h:
	if Y != 7 {
		goto H
	}
	G = 0
	bw = *I(p.Add(a, v(u(l1))+8))
	bx = Fn2724(m, e, G, c+48, G, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx < 1 {
		d = G
		goto b
	}
H:
	n = 0
	bz = Fn2724(m, e, n, c+48, c+123, 5)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz < 1 {
		d = n
		goto b
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	bD = *I(p.Add(a, v(u(l1))+8))
	bE = Fn2724(m, e, bB, c+48, bC, bD)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE < 1 {
		d = n
		goto b
	}
	bG = *I(p.Add(a, v(u(l1))+20))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	bI = Fn2729(m, e, bG+bH, c+40)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI < 1 {
		d = n
		goto b
	}
	bK = *I(p.Add(a, v(u(c))+40))
	bL = *I(p.Add(a, v(u(c))+48))
	H = bK + bL
	aa = *I(p.Add(a, v(u(l1))+8))
	ab = base.B2i32(H == aa)
	if l3 == 0 {
		d = ab
		goto b
	}
	if H != aa {
		d = ab
		goto b
	}
	bM = *I(p.Add(a, v(u(l0))+2612))
	bN = *I(p.Add(a, v(u(l1))+20))
	bO = Fn2721(m, e, 16, bM, bN+H)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 0 < bO {
		goto I
	}
	Fn2571(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn2573(m, 527678, 247, 232694)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ac = 0
	Fn654(m, l0, 80, 786691, ac, ac)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = 0
	goto b
I:
	bT = *I(p.Add(a, v(u(l1))+8))
	bU = *I(p.Add(a, v(u(l0))+2612))
	*I(p.Add(a, v(u(l1))+8)) = bT + bU
	goto l
}
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cS, cT, cU, cV, cW, cX, cY, cZ, a0, c0, c1, c2, c3, c4, a1, c5 i
	var c6, R, g, c7, b, c8, c9, da, db, dc, dd, a2, de, a3, df, a4 i
	var dg, a5, dh, a6, di, a7, dj, a8, dk, a9, dl, ba, dm, h, dn, f i
	var do, c, dp, dq, dr, ds, dt, ao, S, du, bb, bc, bd, ab, O, ap i
	var aq, be, dv, ar, dw, dx, dy, bf, bg, dz, dA, dB, F, bh, as, ac i
	var dC, dD, dE, dF, dG, dH, dI, at, T, dJ, bi, bj, bk, ad, P, au i
	var av, bl, dK, aw, dL, dM, dN, bm, bn, dO, dP, dQ, ax, dR, dS, dT i
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, ay, d3, bo, d4, d5, az, bp i
	var d6, d7, bq, x, U, d8, br, d9, bs, ea, eb, bt, ec, bu, ed, ee i
	var bv, ef, bw, bx, aA, ae, eg, aB, eh, ei, aC, ej, ek, el, by, em i
	var en, d, r, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA i
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, bz i
	var eQ, bA, eR, eS, eT, bB, eU, eV, eW, eX, eY, eZ, bC, Q, aD, af i
	var aE, e0, bD, e1, e2, ag, ah, G, j, bE, e3, e4, bF, y, V, e5 i
	var bG, e6, bH, e7, e8, bI, e9, bJ, fa, fb, bK, fc, bL, bM, aF, ai i
	var fd, aG, fe, ff, aH, fg, fh, fi, bN, fj, H, k, bO, fk, fl, bP i
	var z, W, fm, bQ, fn, bR, fo, fp, bS, fq, bT, fr, fs, bU, ft, bV i
	var bW, aI, aj, fu, aJ, fv, fw, aK, fx, fy, fz, bX, fA, J, l, bY i
	var fB, fC, bZ, A, X, fD, b0, fE, b1, fF, fG, b2, fH, b3, fI, fJ i
	var b4, fK, b5, b6, aL, ak, fL, aM, fM, fN, aN, fO, fP, fQ, b7, fR i
	var fS, b8, b9, fT, fU, ca, fV, fW, fX, fY, fZ, f0, cb, K, n, cc i
	var f1, f2, cd, C, Y, f3, ce, f4, cf, f5, f6, cg, f7, ch, f8, f9 i
	var ci, ga, cj, ck, aO, al, gb, aP, gc, gd, aQ, ge, gf, gg, cl, gh i
	var L, o, cm, gi, gj, cn, D, Z, gk, co, gl, cp, gm, gn, cq, gp i
	var cr, gq, gr, cs, gs, ct, cu, aR, am, gt, aS, gu, gv, aT, gw, gx i
	var gy, cv, gz, N, q, cw, gA, gB, cx, E, aa, gC, cy, gD, cz, gE i
	var gF, cA, gG, cB, gH, gI, cC, gJ, cD, cE, aU, an, gK, aV, gL, gM i
	var aW, gN, gO, gP, cF, gQ, gR, cG, cH, gS, gT, cI, gU, gV, e, s i
	var t, w, gW, gX, cJ, gY, cK, cL, gZ, g0, cM, g1, cN, g2, aX, cO i
	var cP, cQ, aY, aZ, g3, g4, cR i
	_, _ = dv, dK
	if l3 == 0 {
		goto f
	}
	cS = Fn2069(m, l0, l3)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 0 {
		goto f
	}
	cU = Fn2064(m, l0, l1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	return cU
f:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 4, 4)))
	if base.B2i32(cX == 0) == 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn2573(m, 522829, 157, 235722)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a0 = 0
	Fn2574(m, 16, 114, a0, a0)
	a = m.M
	c0 = m.ExcPending
	if c0 == 0 {
		return 0
	}
a:
	return 0
r:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 4, 4)))
	if base.B2i32(c2 == 0) == 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn2573(m, 522829, 161, 235722)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a1 = 0
	Fn2574(m, 16, 164, a1, a1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	return 0
s:
	Fn1421(m, l4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	R = 524304
	g = Fn2036(m, l0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	b = Fn2036(m, l0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if l3 != 0 {
		goto t
	}
	c9 = *I(p.Add(a, v(u(l0))+4))
	da = Fn2037(m, g, c9)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 0 {
		goto h
	}
	s = R
	t = 175
	w = b
c:
	Fn2571(m)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	Fn2573(m, 522829, t, 235722)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	cJ = 0
	Fn2574(m, 16, s, cJ, cJ)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	cK = 0
	cL = w
u:
	Fn2033(m, g)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	Fn2034(m, cL)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if l4 == 0 {
		goto i
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if cM == 0 {
		goto v
	}
	*I(p.Add(a, v(u(l4))+36)) = cM + -1
w:
	return cK
g:
	s = R
	t = 169
	w = 0
	goto c
h:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 16, 4)))
	*I(p.Add(a, v(u(a2))+16)) = de | 4
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 4)))
	*I(p.Add(a, v(u(a3))+16)) = df | 4
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 16, 4)))
	*I(p.Add(a, v(u(a4))+16)) = dg | 4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 16, 4)))
	*I(p.Add(a, v(u(a5))+16)) = dh | 4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 16, 4)))
	*I(p.Add(a, v(u(a6))+16)) = di | 4
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 16, 4)))
	*I(p.Add(a, v(u(a7))+16)) = dj | 4
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 16, 4)))
	*I(p.Add(a, v(u(a8))+16)) = dk | 4
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 16, 4)))
	*I(p.Add(a, v(u(a9))+16)) = dl | 4
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 4)))
	*I(p.Add(a, v(u(ba))+16)) = dm | 4
	h = Fn1423(m, l4)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	f = Fn1423(m, l4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	c = Fn1423(m, l4)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if c != 0 {
		goto x
	}
	e = 193
b:
	s = 524291
	t = e
	w = b
	goto c
t:
	dc = Fn2037(m, g, l3)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto h
	}
	s = R
	t = 180
	w = b
	goto c
x:
	dq = *I(p.Add(a, v(u(l0))+8))
	dr = *I(p.Add(a, v(u(l0))+12))
	ds = Fn1471(m, h, dq, dr, l4)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == 0 {
		e = 198
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	S = ao + -1
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if du&4 == 0 {
		goto y
	}
	bb = *I(p.Add(a, v(u(h))+8))
	bc = 0
	if bc < bb {
		goto z
	}
	bd = bc
A:
	ab = 0
	O = ab
	ap = ab
	aq = ab
	be = ab
B:
	if bd == O {
		goto C
	}
	dv = base.B2i32(S == O)
	if S == O {
		goto D
	}
	ar = be
E:
	dw = *I(p.Add(a, u(h)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw+ap)), 0, 4)))
	dy = Fn1357(m, dx)
	a = m.M
	if S == O {
		goto F
	}
	bf = 0
G:
	O = O + 1
	ap = ap + 4
	aq = (ar^-1)&32 + aq + bf
	be = ar
	goto B
d:
	bh = 212
	as = *I(p.Add(a, v(u(h))+4))
	ac = as + 2
	dC = Fn1370(m, c, ac)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		e = bh
		goto b
	}
	dE = Fn1370(m, f, ac)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE == 0 {
		e = bh
		goto b
	}
	dG = Fn1369(m, c, l2)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto H
	}
	e = 228
	goto b
y:
	if ao != 0 {
		goto I
	}
	F = 0
	goto d
z:
	bd = bb
	goto A
C:
	if ao != 0 {
		goto J
	}
	bg = 0
K:
	F = bg
	goto d
D:
	ar = -1
	goto E
F:
	bf = dy
	goto G
J:
	bg = aq
	goto K
I:
	dz = *I(p.Add(a, u(h)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz+S<<2)), 0, 4)))
	dB = Fn1357(m, dA)
	a = m.M
	F = dB + S<<5
	goto d
H:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = dI | 4
	at = *I(p.Add(a, v(u(c))+4))
	T = at + -1
	dJ = i(*B(p.Add(a, v(u(c))+16)))
	if dJ&4 == 0 {
		goto L
	}
	bi = *I(p.Add(a, v(u(c))+8))
	bj = 0
	if bj < bi {
		goto M
	}
	bk = bj
N:
	ad = 0
	P = ad
	au = ad
	av = ad
	bl = ad
O:
	if bk == P {
		goto P
	}
	dK = base.B2i32(T == P)
	if T == P {
		goto Q
	}
	aw = bl
R:
	dL = *I(p.Add(a, u(c)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL+au)), 0, 4)))
	dN = Fn1357(m, dM)
	a = m.M
	if T == P {
		goto S
	}
	bm = 0
T:
	P = P + 1
	au = au + 4
	av = (aw^-1)&32 + av + bm
	bl = aw
	goto O
j:
	dU = Fn1598(m, c, as)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU != 0 {
		goto U
	}
	e = 256
	goto b
k:
	dS = Fn1440(m, c, c, h, l4)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		goto j
	}
	e = 240
	goto b
e:
	if F < ax {
		goto k
	}
	dR = *I(p.Add(a, v(u(c))+12))
	if base.B2i32(dR != 0) == 0 {
		goto j
	}
	goto k
L:
	if at != 0 {
		goto V
	}
	ax = 0
	goto e
M:
	bk = bi
	goto N
P:
	if at != 0 {
		goto W
	}
	bn = 0
X:
	ax = bn
	goto e
Q:
	aw = -1
	goto R
S:
	bm = dN
	goto T
W:
	bn = av
	goto X
V:
	dO = *I(p.Add(a, u(c)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO+T<<2)), 0, 4)))
	dQ = Fn1357(m, dP)
	a = m.M
	ax = dQ + T<<5
	goto e
U:
	dW = Fn1436(m, f, c, h)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		e = 261
		goto b
	}
	dY = Fn1598(m, f, as+1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		e = 272
		goto b
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = d0 | 4
	d1 = Fn1436(m, c, f, h)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		e = 277
		goto b
	}
	ay = 0
	if F < ay {
		az = ay
		goto l
	}
	d3 = *I(p.Add(a, v(u(f))+4))
	bo = i(u(F) >> 5)
	if d3 <= bo {
		az = ay
		goto l
	}
	d4 = *I(p.Add(a, u(f)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4+bo<<2)), 0, 4)))
	az = i(u(d5)>>(uint(F)%32)) & 1
l:
	bp = 0
	d6 = m.G0
	d7 = *I(p.Add(a, v(u(f))+4))
	bq = *I(p.Add(a, v(u(c))+4))
	x = d6 - 16
	if az != 0 {
		goto Y
	}
	U = bp
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = U
	d8 = *I(p.Add(a, v(u(x))+12))
	br = d8 & (d7 ^ bq)
	*I(p.Add(a, v(u(c))+4)) = bq ^ br
	d9 = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(f))+4)) = d9 ^ br
	bs = *I(p.Add(a, v(u(c))+12))
	ea = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(x))+12)) = U
	eb = *I(p.Add(a, v(u(x))+12))
	bt = eb & (ea ^ bs)
	*I(p.Add(a, v(u(c))+12)) = bs ^ bt
	ec = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(f))+12)) = ec ^ bt
	bu = *I(p.Add(a, v(u(c))+16))
	ed = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(x))+12)) = U
	ee = *I(p.Add(a, v(u(x))+12))
	bv = (ed ^ bu) & ee & 4
	*I(p.Add(a, v(u(c))+16)) = bu ^ bv
	ef = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(f))+16)) = ef ^ bv
	bw = 0
	if bw < ac {
		goto aa
	}
	bx = bw
ab:
	aA = bx
	ae = bp
ac:
	if aA != 0 {
		eg = *I(p.Add(a, u(f)))
		aB = eg + ae
		eh = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
		ei = *I(p.Add(a, u(c)))
		aC = ei + ae
		ej = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
		*I(p.Add(a, v(u(x))+12)) = U
		ek = *I(p.Add(a, v(u(x))+12))
		el = *I(p.Add(a, u(aC)))
		by = ek & (eh ^ ej)
		*I(p.Add(a, u(aC))) = el ^ by
		em = *I(p.Add(a, u(aB)))
		*I(p.Add(a, u(aB))) = em ^ by
		aA = aA + -1
		ae = ae + 4
		goto ac
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 4, 4)))
	r = 297
	eo = *I(p.Add(a, v(u(b))+8))
	ep = Fn1370(m, eo, d)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		e = r
		goto b
	}
	er = *I(p.Add(a, v(u(b))+12))
	es = Fn1370(m, er, d)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		e = r
		goto b
	}
	eu = *I(p.Add(a, v(u(b))+16))
	ev = Fn1370(m, eu, d)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		e = r
		goto b
	}
	ex = *I(p.Add(a, v(u(l1))+8))
	ey = Fn1370(m, ex, d)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		e = r
		goto b
	}
	eA = *I(p.Add(a, v(u(l1))+12))
	eB = Fn1370(m, eA, d)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		e = r
		goto b
	}
	eD = *I(p.Add(a, v(u(l1))+16))
	eE = Fn1370(m, eD, d)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		e = r
		goto b
	}
	eG = *I(p.Add(a, v(u(g))+8))
	eH = Fn1370(m, eG, d)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		e = r
		goto b
	}
	eJ = *I(p.Add(a, v(u(g))+12))
	eK = Fn1370(m, eJ, d)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		e = r
		goto b
	}
	eM = *I(p.Add(a, v(u(g))+16))
	eN = Fn1370(m, eM, d)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		e = r
		goto b
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if eP != 0 {
		goto ad
	}
	bz = 303
	eQ = *I(p.Add(a, u(l0)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 108, 4)))
	if bA == 0 {
		s = R
		t = bz
		w = b
		goto c
	}
	eR = m.T0[bA].(func(*base.Module, i, i, i) i)(m, l0, g, l4)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR == 0 {
		s = R
		t = bz
		w = b
		goto c
	}
ad:
	eT = *I(p.Add(a, u(l0)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 212, 4)))
	if bB == 0 {
		goto ae
	}
	eU = m.T0[bB].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, b, g, l4)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bC = eU
af:
	if bC == 0 {
		goto m
	}
	Q = 1
	aD = F
ag:
	if aD < 1 {
		goto ah
	}
	af = aD + -1
	aE = 0
	if af < aE {
		ag = aE
		goto n
	}
	e0 = *I(p.Add(a, v(u(c))+4))
	bD = i(u(af) >> 5)
	if e0 <= bD {
		ag = aE
		goto n
	}
	e1 = *I(p.Add(a, u(c)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(e1+bD<<2)), 0, 4)))
	ag = i(u(e2)>>(uint(af)%32)) & 1
n:
	ah = ag ^ Q
	G = *I(p.Add(a, v(u(l1))+8))
	j = *I(p.Add(a, v(u(b))+8))
	bE = 0
	e3 = m.G0
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	y = e3 - 16
	if ah != 0 {
		goto ai
	}
	V = bE
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = V
	e5 = *I(p.Add(a, v(u(y))+12))
	bG = e5 & (e4 ^ bF)
	*I(p.Add(a, v(u(G))+4)) = bF ^ bG
	e6 = *I(p.Add(a, v(u(j))+4))
	*I(p.Add(a, v(u(j))+4)) = e6 ^ bG
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	*I(p.Add(a, v(u(y))+12)) = V
	e8 = *I(p.Add(a, v(u(y))+12))
	bI = e8 & (e7 ^ bH)
	*I(p.Add(a, v(u(G))+12)) = bH ^ bI
	e9 = *I(p.Add(a, v(u(j))+12))
	*I(p.Add(a, v(u(j))+12)) = e9 ^ bI
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	*I(p.Add(a, v(u(y))+12)) = V
	fb = *I(p.Add(a, v(u(y))+12))
	bK = (fa ^ bJ) & fb & 4
	*I(p.Add(a, v(u(G))+16)) = bJ ^ bK
	fc = *I(p.Add(a, v(u(j))+16))
	*I(p.Add(a, v(u(j))+16)) = fc ^ bK
	bL = 0
	if bL < d {
		goto ak
	}
	bM = bL
al:
	aF = bM
	ai = bE
am:
	if aF == 0 {
		goto an
	}
	fd = *I(p.Add(a, u(j)))
	aG = fd + ai
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	ff = *I(p.Add(a, u(G)))
	aH = ff + ai
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	*I(p.Add(a, v(u(y))+12)) = V
	fh = *I(p.Add(a, v(u(y))+12))
	fi = *I(p.Add(a, u(aH)))
	bN = fh & (fe ^ fg)
	*I(p.Add(a, u(aH))) = fi ^ bN
	fj = *I(p.Add(a, u(aG)))
	*I(p.Add(a, u(aG))) = fj ^ bN
	aF = aF + -1
	ai = ai + 4
	goto am
Y:
	U = -1
	goto Z
aa:
	bx = ac
	goto ab
m:
	s = 153
	t = 309
	w = b
	goto c
ae:
	eW = Fn2037(m, b, g)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		goto m
	}
	eY = Fn2071(m, l0, l1, b, l4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bC = eY
	goto af
o:
	s = 162
	t = 390
	w = b
	goto c
ah:
	K = *I(p.Add(a, v(u(l1))+8))
	n = *I(p.Add(a, v(u(b))+8))
	cc = 0
	f1 = m.G0
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	C = f1 - 16
	if Q != 0 {
		goto ao
	}
	Y = cc
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = Y
	f3 = *I(p.Add(a, v(u(C))+12))
	ce = f3 & (f2 ^ cd)
	*I(p.Add(a, v(u(K))+4)) = cd ^ ce
	f4 = *I(p.Add(a, v(u(n))+4))
	*I(p.Add(a, v(u(n))+4)) = f4 ^ ce
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	*I(p.Add(a, v(u(C))+12)) = Y
	f6 = *I(p.Add(a, v(u(C))+12))
	cg = f6 & (f5 ^ cf)
	*I(p.Add(a, v(u(K))+12)) = cf ^ cg
	f7 = *I(p.Add(a, v(u(n))+12))
	*I(p.Add(a, v(u(n))+12)) = f7 ^ cg
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(C))+12)) = Y
	f9 = *I(p.Add(a, v(u(C))+12))
	ci = (f8 ^ ch) & f9 & 4
	*I(p.Add(a, v(u(K))+16)) = ch ^ ci
	ga = *I(p.Add(a, v(u(n))+16))
	*I(p.Add(a, v(u(n))+16)) = ga ^ ci
	cj = 0
	if cj < d {
		goto aq
	}
	ck = cj
ar:
	aO = ck
	al = cc
as:
	if aO == 0 {
		goto at
	}
	gb = *I(p.Add(a, u(n)))
	aP = gb + al
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	gd = *I(p.Add(a, u(K)))
	aQ = gd + al
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	*I(p.Add(a, v(u(C))+12)) = Y
	gf = *I(p.Add(a, v(u(C))+12))
	gg = *I(p.Add(a, u(aQ)))
	cl = gf & (gc ^ ge)
	*I(p.Add(a, u(aQ))) = gg ^ cl
	gh = *I(p.Add(a, u(aP)))
	*I(p.Add(a, u(aP))) = gh ^ cl
	aO = aO + -1
	al = al + 4
	goto as
an:
	H = *I(p.Add(a, v(u(l1))+12))
	k = *I(p.Add(a, v(u(b))+12))
	bO = 0
	fk = m.G0
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	z = fk - 16
	if ah != 0 {
		goto au
	}
	W = bO
av:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = W
	fm = *I(p.Add(a, v(u(z))+12))
	bQ = fm & (fl ^ bP)
	*I(p.Add(a, v(u(H))+4)) = bP ^ bQ
	fn = *I(p.Add(a, v(u(k))+4))
	*I(p.Add(a, v(u(k))+4)) = fn ^ bQ
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	*I(p.Add(a, v(u(z))+12)) = W
	fp = *I(p.Add(a, v(u(z))+12))
	bS = fp & (fo ^ bR)
	*I(p.Add(a, v(u(H))+12)) = bR ^ bS
	fq = *I(p.Add(a, v(u(k))+12))
	*I(p.Add(a, v(u(k))+12)) = fq ^ bS
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, v(u(z))+12)) = W
	fs = *I(p.Add(a, v(u(z))+12))
	bU = (fr ^ bT) & fs & 4
	*I(p.Add(a, v(u(H))+16)) = bT ^ bU
	ft = *I(p.Add(a, v(u(k))+16))
	*I(p.Add(a, v(u(k))+16)) = ft ^ bU
	bV = 0
	if bV < d {
		goto aw
	}
	bW = bV
ax:
	aI = bW
	aj = bO
ay:
	if aI == 0 {
		goto az
	}
	fu = *I(p.Add(a, u(k)))
	aJ = fu + aj
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	fw = *I(p.Add(a, u(H)))
	aK = fw + aj
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, v(u(z))+12)) = W
	fy = *I(p.Add(a, v(u(z))+12))
	fz = *I(p.Add(a, u(aK)))
	bX = fy & (fv ^ fx)
	*I(p.Add(a, u(aK))) = fz ^ bX
	fA = *I(p.Add(a, u(aJ)))
	*I(p.Add(a, u(aJ))) = fA ^ bX
	aI = aI + -1
	aj = aj + 4
	goto ay
ai:
	V = -1
	goto aj
ak:
	bM = d
	goto al
az:
	J = *I(p.Add(a, v(u(l1))+16))
	l = *I(p.Add(a, v(u(b))+16))
	bY = 0
	fB = m.G0
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	A = fB - 16
	if ah != 0 {
		goto aA
	}
	X = bY
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = X
	fD = *I(p.Add(a, v(u(A))+12))
	b0 = fD & (fC ^ bZ)
	*I(p.Add(a, v(u(J))+4)) = bZ ^ b0
	fE = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, v(u(l))+4)) = fE ^ b0
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(A))+12)) = X
	fG = *I(p.Add(a, v(u(A))+12))
	b2 = fG & (fF ^ b1)
	*I(p.Add(a, v(u(J))+12)) = b1 ^ b2
	fH = *I(p.Add(a, v(u(l))+12))
	*I(p.Add(a, v(u(l))+12)) = fH ^ b2
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(A))+12)) = X
	fJ = *I(p.Add(a, v(u(A))+12))
	b4 = (fI ^ b3) & fJ & 4
	*I(p.Add(a, v(u(J))+16)) = b3 ^ b4
	fK = *I(p.Add(a, v(u(l))+16))
	*I(p.Add(a, v(u(l))+16)) = fK ^ b4
	b5 = 0
	if b5 < d {
		goto aC
	}
	b6 = b5
aD:
	aL = b6
	ak = bY
aE:
	if aL == 0 {
		goto aF
	}
	fL = *I(p.Add(a, u(l)))
	aM = fL + ak
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	fN = *I(p.Add(a, u(J)))
	aN = fN + ak
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	*I(p.Add(a, v(u(A))+12)) = X
	fP = *I(p.Add(a, v(u(A))+12))
	fQ = *I(p.Add(a, u(aN)))
	b7 = fP & (fM ^ fO)
	*I(p.Add(a, u(aN))) = fQ ^ b7
	fR = *I(p.Add(a, u(aM)))
	*I(p.Add(a, u(aM))) = fR ^ b7
	aL = aL + -1
	ak = ak + 4
	goto aE
au:
	W = -1
	goto av
aw:
	bW = d
	goto ax
aF:
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b9 = (fS ^ b8) & ah
	*I(p.Add(a, v(u(l1))+20)) = b9 ^ b8
	fT = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = fT ^ b9
	fU = *I(p.Add(a, u(l0)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(fU)), 216, 4)))
	if ca == 0 {
		goto aG
	}
	fV = m.T0[ca].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, b, g, l4)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cb = fV
aH:
	if cb != 0 {
		Q = ag
		aD = af
		goto ag
	}
	goto o
aA:
	X = -1
	goto aB
aC:
	b6 = d
	goto aD
aG:
	fX = Fn2070(m, l0, b, l1, b, l4)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX == 0 {
		goto o
	}
	fZ = Fn2071(m, l0, l1, l1, l4)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cb = fZ
	goto aH
at:
	L = *I(p.Add(a, v(u(l1))+12))
	o = *I(p.Add(a, v(u(b))+12))
	cm = 0
	gi = m.G0
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	D = gi - 16
	if Q != 0 {
		goto aI
	}
	Z = cm
aJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = Z
	gk = *I(p.Add(a, v(u(D))+12))
	co = gk & (gj ^ cn)
	*I(p.Add(a, v(u(L))+4)) = cn ^ co
	gl = *I(p.Add(a, v(u(o))+4))
	*I(p.Add(a, v(u(o))+4)) = gl ^ co
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	*I(p.Add(a, v(u(D))+12)) = Z
	gn = *I(p.Add(a, v(u(D))+12))
	cq = gn & (gm ^ cp)
	*I(p.Add(a, v(u(L))+12)) = cp ^ cq
	gp = *I(p.Add(a, v(u(o))+12))
	*I(p.Add(a, v(u(o))+12)) = gp ^ cq
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, v(u(D))+12)) = Z
	gr = *I(p.Add(a, v(u(D))+12))
	cs = (gq ^ cr) & gr & 4
	*I(p.Add(a, v(u(L))+16)) = cr ^ cs
	gs = *I(p.Add(a, v(u(o))+16))
	*I(p.Add(a, v(u(o))+16)) = gs ^ cs
	ct = 0
	if ct < d {
		goto aK
	}
	cu = ct
aL:
	aR = cu
	am = cm
aM:
	if aR == 0 {
		goto aN
	}
	gt = *I(p.Add(a, u(o)))
	aS = gt + am
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	gv = *I(p.Add(a, u(L)))
	aT = gv + am
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	*I(p.Add(a, v(u(D))+12)) = Z
	gx = *I(p.Add(a, v(u(D))+12))
	gy = *I(p.Add(a, u(aT)))
	cv = gx & (gu ^ gw)
	*I(p.Add(a, u(aT))) = gy ^ cv
	gz = *I(p.Add(a, u(aS)))
	*I(p.Add(a, u(aS))) = gz ^ cv
	aR = aR + -1
	am = am + 4
	goto aM
ao:
	Y = -1
	goto ap
aq:
	ck = d
	goto ar
aN:
	N = *I(p.Add(a, v(u(l1))+16))
	q = *I(p.Add(a, v(u(b))+16))
	cw = 0
	gA = m.G0
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	E = gA - 16
	if Q != 0 {
		goto aO
	}
	aa = cw
aP:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = aa
	gC = *I(p.Add(a, v(u(E))+12))
	cy = gC & (gB ^ cx)
	*I(p.Add(a, v(u(N))+4)) = cx ^ cy
	gD = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(q))+4)) = gD ^ cy
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	*I(p.Add(a, v(u(E))+12)) = aa
	gF = *I(p.Add(a, v(u(E))+12))
	cA = gF & (gE ^ cz)
	*I(p.Add(a, v(u(N))+12)) = cz ^ cA
	gG = *I(p.Add(a, v(u(q))+12))
	*I(p.Add(a, v(u(q))+12)) = gG ^ cA
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	gH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(E))+12)) = aa
	gI = *I(p.Add(a, v(u(E))+12))
	cC = (gH ^ cB) & gI & 4
	*I(p.Add(a, v(u(N))+16)) = cB ^ cC
	gJ = *I(p.Add(a, v(u(q))+16))
	*I(p.Add(a, v(u(q))+16)) = gJ ^ cC
	cD = 0
	if cD < d {
		goto aQ
	}
	cE = cD
aR:
	aU = cE
	an = cw
aS:
	if aU == 0 {
		goto aT
	}
	gK = *I(p.Add(a, u(q)))
	aV = gK + an
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gM = *I(p.Add(a, u(N)))
	aW = gM + an
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	*I(p.Add(a, v(u(E))+12)) = aa
	gO = *I(p.Add(a, v(u(E))+12))
	gP = *I(p.Add(a, u(aW)))
	cF = gO & (gL ^ gN)
	*I(p.Add(a, u(aW))) = gP ^ cF
	gQ = *I(p.Add(a, u(aV)))
	*I(p.Add(a, u(aV))) = gQ ^ cF
	aU = aU + -1
	an = an + 4
	goto aS
aI:
	Z = -1
	goto aJ
aK:
	cu = d
	goto aL
aT:
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	cH = (gR ^ cG) & Q
	*I(p.Add(a, v(u(l1))+20)) = cH ^ cG
	gS = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = gS ^ cH
	gT = *I(p.Add(a, u(l0)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(gT)), 220, 4)))
	if cI == 0 {
		goto p
	}
	gU = m.T0[cI].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, b, g, l4)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU != 0 {
		goto p
	}
	s = 136
	t = 405
	w = b
	goto c
aO:
	aa = -1
	goto aP
aQ:
	cE = d
	goto aR
p:
	cK = 1
	cL = b
	goto u
i:
	goto w
v:
	g1 = *I(p.Add(a, v(u(l4))+24))
	cN = g1 + -1
	*I(p.Add(a, v(u(l4))+24)) = cN
	g2 = *I(p.Add(a, v(u(l4))+20))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g2+cN<<2)), 0, 4)))
	cO = *I(p.Add(a, v(u(l4))+32))
	if u(cO) <= u(aX) {
		goto q
	}
	cP = *I(p.Add(a, v(u(l4))+12))
	cQ = aX - cO
	*I(p.Add(a, v(u(l4))+12)) = cP + cQ
	aY = cQ
	aZ = (cP + -1) & 15
aU:
	if aY == 0 {
		goto q
	}
	if aZ != 0 {
		goto aV
	}
	g3 = *I(p.Add(a, v(u(l4))+4))
	g4 = *I(p.Add(a, base.MemoryEA(m, v(u(g3)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = g4
	cR = 15
aW:
	aY = aY + 1
	aZ = cR
	goto aU
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = aX
	goto i
aV:
	cR = aZ + -1
	goto aW
}
func Fn5510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var O, U, a6, c, a7, a8, a9, ba, bb, bc, bd, V, be, av, bf, aw i
	var ax, bg, bh, j, ay, az, aA, bi, aB, W, P, X, bj, bk, bl, D i
	var bm, bn, bo, l, aC, bp, aD, Y, Z, bq, br, bs, n, bt, bu, bv i
	var bw, bx, by, bz, bA, o, aE, bB, aF, aa, ab, bC, bD, bE, q, bF i
	var bG, bH, bI, bJ, bK, b, ac, bL, ad, ae, d, aG, bM, aH, af, ag i
	var bN, bO, bP, e, bQ, aI, r, ah, bR, aJ, ai, aj, bS, bT, bU, E i
	var bV, bW, bX, bY, bZ, b0, aK, b1, ak, b2, aL, b3, aM, F, b4, aN i
	var s, G, aO, b5, aP, H, al, b6, b7, b8, k, aQ, b9, ca, cb, cc i
	var t, aR, cd, aS, am, an, ce, cf, cg, J, ch, aT, ci, aU, cj, aV i
	var ck, ao, ap, cl, cm, cn, w, aq, co, cp, cq, x, K, cr, f, cs i
	var ct, cu, aW, aX, aY, L, y, cv, aZ, ar, cw, cx, cy, N, cz, cA i
	var cB, cC, z, a0, cD, a1, Q, as, cE, cF, cG, R, A, a2, cH, a3 i
	var at, au, cI, cJ, cK, S, cL, cM, a4, a5, cN, cO, cP, cQ, T, g i
	var h, C i
	O = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	if U&2 != 0 {
		C = O
		goto e
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if a6 != 0 {
		C = O
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 21, 1))))
	if a8&16 != 0 {
		goto A
	}
	if U&96 == 0 {
		goto g
	}
	C = O
e:
	return C
v:
	return 0
g:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	bb = *I(p.Add(a, v(u(l3))+12))
	bc = Fn5335(m, ba, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		av = 32
		goto B
	}
	V = 0
	be = i(*B(p.Add(a, v(u(l3))+84)))
	if be&32 == V {
		C = V
		goto e
	}
	av = V
B:
	bf = *I(p.Add(a, v(u(l3))+72))
	aw = 256
	ax = i(u(bf)>>1)&aw | av ^ aw
	bg = Fn5512(m, l0, l3, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto C
	}
	j = ax
D:
	ay = *I(p.Add(a, v(u(l3))+12))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	aA = *I(p.Add(a, v(u(l0))+80))
	if aA != 0 {
		goto E
	}
	aB = -1
F:
	W = *I(p.Add(a, v(u(l0))+80))
	P = az + base.B2i32(az != aB+-1)
	X = 0
	if W == X {
		D = X
		goto h
	}
	if P < 0 {
		D = X
		goto h
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if bj <= P {
		D = 0
		goto h
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+P<<2)), 0, 4)))
	D = bl
h:
	bm = *I(p.Add(a, v(u(l3))+76))
	bn = Fn5209(m, D, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto G
	}
	if j&32 != 0 {
		goto H
	}
G:
	l = P + 1
I:
	aC = *I(p.Add(a, v(u(l0))+80))
	if aC != 0 {
		goto J
	}
	aD = -1
K:
	if aD <= l {
		goto L
	}
	Y = *I(p.Add(a, v(u(l0))+80))
	Z = 0
	if Y == Z {
		n = Z
		goto i
	}
	if l < 0 {
		n = Z
		goto i
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if bq <= l {
		n = 0
		goto i
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+l<<2)), 0, 4)))
	n = bs
i:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	bu = Fn5335(m, bt, ay)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto M
	}
	bw = *I(p.Add(a, v(u(l3))+76))
	bx = Fn5209(m, n, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto N
	}
M:
	l = l + 1
	goto I
A:
	if U&64 == 0 {
		goto g
	}
	a9 = *I(p.Add(a, v(u(l3))+88))
	if a9&(c^-1) == 0 {
		C = O
		goto e
	}
	goto g
a:
	return 0
C:
	j = ax | 64
	goto D
E:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = bi
	goto F
f:
	if b&4 == 0 {
		goto v
	}
	ac = *I(p.Add(a, v(u(l3))+84))
	if ac&16 != 0 {
		g = b
		h = c
		goto c
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 132, 1))))
	if bL&16 == 0 {
		goto O
	}
	if ac&4 == 0 {
		goto w
	}
	g = b
	h = c
c:
	*I(p.Add(a, u(l2))) = h
	C = g
	goto e
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = D
	b = j | 28
	goto f
L:
	bz = *I(p.Add(a, v(u(l0))+16))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 21, 1))))
	if bA&16 == 0 {
		b = j
		goto f
	}
	o = 0
P:
	aE = *I(p.Add(a, v(u(l0))+8))
	if aE != 0 {
		goto Q
	}
	aF = -1
R:
	if aF <= o {
		b = j
		goto f
	}
	aa = *I(p.Add(a, v(u(l0))+8))
	ab = 0
	if aa == ab {
		q = ab
		goto j
	}
	if o < 0 {
		q = ab
		goto j
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if bC <= o {
		q = 0
		goto j
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+o<<2)), 0, 4)))
	q = bE
j:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	bG = Fn5335(m, bF, ay)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto x
	}
	bI = *I(p.Add(a, v(u(l3))+76))
	bJ = Fn5209(m, q, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
	b = j | 4
	goto f
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = n
	b = j | 12
	goto f
J:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = bp
	goto K
Q:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aF = bB
	goto R
x:
	o = o + 1
	goto P
w:
	ad = b & 32
	ae = *I(p.Add(a, v(u(l3))+88))
	d = 0
S:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 160, 4)))
	if aG != 0 {
		goto T
	}
	aH = -1
U:
	if aH <= d {
		goto V
	}
	af = *I(p.Add(a, v(u(l4))+160))
	ag = 0
	if af == ag {
		e = ag
		goto k
	}
	if d < 0 {
		e = ag
		goto k
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bN <= d {
		e = 0
		goto k
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO+d<<2)), 0, 4)))
	e = bP
k:
	bQ = *I(p.Add(a, v(u(l3))+12))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aI == 0 {
		goto W
	}
	r = 0
	ah = aI
X:
	if ah != 0 {
		goto Y
	}
	aJ = -1
Z:
	if aJ <= r {
		goto b
	}
	ai = *I(p.Add(a, v(u(e))+8))
	aj = 0
	if ai == aj {
		E = aj
		goto l
	}
	if r < 0 {
		E = aj
		goto l
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if bS <= r {
		E = 0
		goto l
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT+r<<2)), 0, 4)))
	E = bU
l:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if bV != 4 {
		goto aa
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	bX = Fn5335(m, bW, bQ)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto y
	}
aa:
	bZ = *I(p.Add(a, v(u(e))+8))
	r = r + 1
	ah = bZ
	goto X
O:
	if ac&8 != 0 {
		g = b
		h = c
		goto c
	}
	goto w
m:
	if T&(c^-1) == 0 {
		goto v
	}
	g = b | 128
	h = T | c
	goto c
b:
	d = d + 1
	goto S
d:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	T = cQ & ae
	goto m
ab:
	cO = Fn5335(m, x, a4)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto b
	}
	goto d
V:
	a5 = *I(p.Add(a, v(u(l3))+80))
	if a5 == 0 {
		goto ac
	}
	if ad == 0 {
		g = b
		h = c
		goto c
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if cN == 0 {
		T = ae
		goto m
	}
	g = b
	h = c
	goto c
T:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aH = bM
	goto U
y:
	b0 = *I(p.Add(a, v(u(l3))+80))
	if b0 == 0 {
		goto d
	}
	aK = *I(p.Add(a, u(e)))
	if aK != 0 {
		goto ad
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	w = b1
n:
	aq = 0
	if w == aq {
		x = aq
		goto o
	}
	if d < 0 {
		x = aq
		goto o
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if co <= d {
		x = 0
		goto o
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp+d<<2)), 0, 4)))
	x = cq
o:
	K = *I(p.Add(a, u(e)))
	if K == 0 {
		goto d
	}
	cr = *I(p.Add(a, v(u(l3))+80))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 4)))
	if f == 0 {
		goto d
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if cs != 1 {
		goto ae
	}
	if x == 0 {
		goto b
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ct == 1 {
		goto af
	}
	aX = x
	aY = f
ag:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	y = 0
ah:
	if L != 0 {
		goto ai
	}
	aZ = -1
aj:
	if aZ <= y {
		goto b
	}
	ar = 0
	if L == ar {
		N = ar
		goto p
	}
	if y < 0 {
		N = ar
		goto p
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if cw <= y {
		N = 0
		goto p
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx+y<<2)), 0, 4)))
	N = cy
p:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if cz != 4 {
		goto ak
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	cB = Fn5335(m, aX, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto d
	}
ak:
	y = y + 1
	goto ah
W:
	if ad == 0 {
		goto b
	}
	goto y
Y:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aJ = bR
	goto Z
ad:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if b2 != 1 {
		w = ak
		goto n
	}
	if ak != 0 {
		w = ak
		goto n
	}
	aL = *I(p.Add(a, v(u(l4))+160))
	if aL != 0 {
		goto al
	}
	aM = -1
am:
	F = Fn4781(m, 0, aM)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if F == 0 {
		goto an
	}
	aN = 0
	s = aN
	G = aN
ao:
	aO = *I(p.Add(a, v(u(l4))+160))
	if aO != 0 {
		goto ap
	}
	aP = -1
aq:
	if aP <= s {
		goto ar
	}
	H = 0
	al = *I(p.Add(a, v(u(l4))+160))
	if al == H {
		k = H
		goto q
	}
	if s < 0 {
		k = H
		goto q
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if b6 <= s {
		k = 0
		goto q
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7+s<<2)), 0, 4)))
	k = b8
q:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if aQ == 0 {
		ao = H
		ap = G
		goto r
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if b9 != 1 {
		ao = H
		ap = G
		goto r
	}
	if G < 16 {
		goto as
	}
	Fn2571(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn2573(m, 520340, 1095, 150090)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn2574(m, 11, 143, 379008, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
z:
	Fn4796(m, F, 49)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 1
	*I(p.Add(a, u(l5))) = 0
	g = b
	h = c
	goto c
ar:
	*I(p.Add(a, u(l5))) = F
	w = F
	goto n
al:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aM = b3
	goto am
ap:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aP = b5
	goto aq
r:
	cl = Fn4792(m, F, ao)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		s = s + 1
		G = ap
		goto ao
	}
	goto z
as:
	t = 0
at:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if aR != 0 {
		goto au
	}
	aS = -1
av:
	if aS <= t {
		goto aw
	}
	am = *I(p.Add(a, v(u(k))+8))
	an = 0
	if am == an {
		J = an
		goto s
	}
	if t < 0 {
		J = an
		goto s
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if ce <= t {
		J = 0
		goto s
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf+t<<2)), 0, 4)))
	J = cg
s:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if ch != 4 {
		t = t + 1
		goto at
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if aT != 0 {
		aU = aT
		goto ax
	}
aw:
	ci = *I(p.Add(a, v(u(l4))+28))
	aU = ci
ax:
	cj = *I(p.Add(a, u(k)))
	aV = Fn5020(m, cj, aU)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aV == 0 {
		goto z
	}
	ao = aV
	ap = G + 1
	goto r
au:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aS = cd
	goto av
af:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if a4 != 0 {
		goto ab
	}
	goto b
ay:
	z = 0
az:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if a0 != 0 {
		goto aA
	}
	a1 = -1
aB:
	if a1 <= z {
		goto b
	}
	Q = 0
	as = *I(p.Add(a, v(u(K))+4))
	if as == Q {
		R = Q
		goto t
	}
	if z < 0 {
		R = Q
		goto t
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if cE <= z {
		R = 0
		goto t
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF+z<<2)), 0, 4)))
	R = cG
t:
	A = Q
aC:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if a2 != 0 {
		goto aD
	}
	a3 = -1
aE:
	if a3 <= A {
		goto aF
	}
	at = *I(p.Add(a, v(u(f))+4))
	au = 0
	if at == au {
		S = au
		goto u
	}
	if A < 0 {
		S = au
		goto u
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if cI <= A {
		S = 0
		goto u
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+A<<2)), 0, 4)))
	S = cK
u:
	cL = Fn4992(m, R, S)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		A = A + 1
		goto aC
	}
	goto d
ae:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cu != 1 {
		goto ay
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if aW == 0 {
		goto b
	}
	aX = aW
	aY = K
	goto ag
ai:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aZ = cv
	goto aj
aA:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a1 = cD
	goto aB
aF:
	z = z + 1
	goto az
aD:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	a3 = cH
	goto aE
ac:
	if ad == 0 {
		g = b
		h = c
		goto c
	}
	T = ae
	goto m
}
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bN, k, bO, ax, ab, bP, e, ay, ac, bQ, l, bR, bS, bT, N i
	var ad, az, O, P, n, bU, bV, bW, bX, o, bY, bZ, b0, b1, aA, aB i
	var b2, aC, b3, ae, aD, E, aE, F, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, Q, aQ, aR, G, q, b4, b5, b6, b7, aS, aT, af, b8 i
	var aU, H, r, s, ag, t, b9, ca, cb, cc, aV, aW, ah, cd, aX, aY i
	var ce, aZ, cf, cg, a0, a1, ch, ai, a2, J, aj, ci, cj, a3, ck, ak i
	var a4, a5, w, a6, al, cl, cm, R, S, cn i
	var a7, am, an, a8, a9, x, ba, bb, K, bc, bd, y, be, bf, L, T j
	var U, bg, V, W, d, f, bh, bi, bj, bk, bl, bm, bn, z, bo, ao j
	var ap, bp, bq, aq, br, bs, bt, ar, bu, g, bv, bw, bx, by, bz, A j
	var bA, as, at, bB, bC, au, bD, bE, bF, C, X, Y, bG, Z, aa, h j
	var D, av, bH, bI, bJ, bK, aw, bL, bM j
	_ = cg
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2+-4)), 0, 4)))
	if c < bN {
		goto j
	}
	k = l1 + 4
k:
	if u(l2) <= u(k) {
		e = k
		goto d
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bO <= c {
		k = k + 4
		goto k
	}
	e = k
d:
	if u(l2) <= u(e) {
		l = l2
		goto l
	}
	ay = l2
m:
	ac = ay + -4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if c < bQ {
		ay = ac
		goto m
	}
	l = ac
l:
	bR = base.B2i32(u(l) <= u(e))
	if u(l) <= u(e) {
		N = e
		goto n
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(e))) = bT
	*I(p.Add(a, u(l))) = bS
	N = e + 4
n:
	ad = l + -4
	az = ad - N
	if az < 505 {
		goto o
	}
	a7 = 0
	O = N
	P = ad
	am = a7
	an = a7
p:
	if an != 0 {
		K = an
		goto q
	}
	a8 = 0
	n = O
	a9 = a8
	x = a8
r:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ba = base.I64_extend_i32_u(base.B2i32(c <= bU))<<(uint(x+3)%64) | (base.I64_extend_i32_u(base.B2i32(c <= bV))<<(uint(x+2)%64) | (base.I64_extend_i32_u(base.B2i32(c <= bW))<<(uint(x+1)%64) | (base.I64_extend_i32_u(base.B2i32(c <= bX))<<(uint(x)%64) | a9)))
	bb = x + 4
	if bb != 64 {
		n = n + 16
		a9 = ba
		x = bb
		goto r
	}
	K = ba
q:
	if am != 0 {
		L = am
		goto s
	}
	bc = 0
	o = P
	bd = bc
	y = bc
t:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	be = base.I64_extend_i32_u(base.B2i32(bY < c))<<(uint(y+3)%64) | (base.I64_extend_i32_u(base.B2i32(bZ < c))<<(uint(y+2)%64) | (base.I64_extend_i32_u(base.B2i32(b0 < c))<<(uint(y+1)%64) | (base.I64_extend_i32_u(base.B2i32(b1 < c))<<(uint(y)%64) | bd)))
	bf = y + 4
	if bf != 64 {
		o = o + -16
		bd = be
		y = bf
		goto t
	}
	L = be
s:
	if K == 0 {
		d = L
		f = K
		goto a
	}
	if L == 0 {
		d = L
		f = K
		goto a
	}
	T = L
	U = K
u:
	aA = 2
	aB = O + base.I32_wrap_i64(base.I64_ctz(U))<<(uint(aA)%32)
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = P - base.I32_wrap_i64(base.I64_ctz(T))<<(uint(aA)%32)
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, u(aB))) = b3
	*I(p.Add(a, u(aC))) = b2
	bg = -1
	V = (U + bg) & U
	W = (T + bg) & T
	if W == 0 {
		d = W
		f = V
		goto a
	}
	if V != 0 {
		T = W
		U = V
		goto u
	}
	d = W
	f = V
a:
	ae = base.B2i32(d == 0)
	if d == 0 {
		goto v
	}
	aD = 0
w:
	E = P + aD
	if f == 0 {
		goto x
	}
	aE = 0
y:
	F = O + aE
	aF = E - F
	if 504 < aF {
		O = F
		P = E
		am = d
		an = f
		goto p
	}
	aG = aF >> 2
	if f|d == 0 {
		aJ = aG
		aK = ae
		aL = F
		aM = E
		bh = d
		goto e
	}
	aH = aG + -63
	aI = 64
	if f == 0 {
		aP = ae
		Q = F
		aQ = E
		bi = d
		aR = aI
		G = aH
		goto f
	}
	aU = ae
	H = F
	r = E
	bu = d
	g = f
	s = aH
	ag = aI
z:
	if aU == 0 {
		C = bu
		goto g
	}
	if s < 1 {
		goto A
	}
	bv = base.I64_extend_i32_u(s)
	bw = bv & 3
	if 4 <= u(s) {
		goto B
	}
	bx = 0
	aW = r
	at = bx
	bB = bx
C:
	if bw == 0 {
		C = at
		goto g
	}
	ah = aW
	bC = at
	au = bB
	bD = bw
D:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bE = base.I64_extend_i32_u(base.B2i32(cd < c))<<(uint(au)%64) | bC
	bF = bD + -1
	if bF != 0 {
		ah = ah + -4
		bC = bE
		au = au + 1
		bD = bF
		goto D
	}
	C = bE
g:
	if g == 0 {
		h = C
		D = g
		goto b
	}
	if C == 0 {
		h = C
		D = g
		goto b
	}
	X = C
	Y = g
E:
	aX = 2
	aY = H + base.I32_wrap_i64(base.I64_ctz(Y))<<(uint(aX)%32)
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	aZ = r - base.I32_wrap_i64(base.I64_ctz(X))<<(uint(aX)%32)
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	*I(p.Add(a, u(aY))) = cf
	*I(p.Add(a, u(aZ))) = ce
	bG = -1
	Z = (Y + bG) & Y
	aa = (X + bG) & X
	if aa == 0 {
		h = aa
		D = Z
		goto b
	}
	if Z != 0 {
		X = aa
		Y = Z
		goto E
	}
	h = aa
	D = Z
b:
	cg = base.B2i32(h == 0)
	if h == 0 {
		goto F
	}
	a0 = 0
G:
	a1 = r - a0<<2
	ch = base.B2i32(D == 0)
	if D == 0 {
		goto H
	}
	ai = 0
I:
	if ch == 0 {
		a4 = a1
		a5 = ai
		bK = D
		goto h
	}
	a2 = H + ai<<2
	if h == 0 {
		R = a2
		goto c
	}
	J = a2
	av = h
J:
	bH = -1
	bI = base.I64_clz(av)
	bJ = av & (bH<<(uint(bI^63)%64) ^ bH)
	aj = a1 + -252 + base.I32_wrap_i64(bI)<<2
	if J == aj {
		goto K
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, u(aj))) = cj
	*I(p.Add(a, u(J))) = ci
K:
	a3 = J + 4
	if base.B2i32(bJ == 0) == 0 {
		J = a3
		av = bJ
		goto J
	}
	R = a3
c:
	S = R + -4
	if l1 == S {
		goto L
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(l1))) = cn
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(bR)
	return
j:
	ax = l1
M:
	ab = ax + 4
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if bP <= c {
		ax = ab
		goto M
	}
	e = ab
	goto d
f:
	if 1 <= G {
		goto N
	}
	ar = 0
i:
	aU = aP
	H = Q
	r = aQ
	bu = bi
	g = ar
	s = aR
	ag = G
	goto z
e:
	aN = aJ + 1
	aO = base.I32_div_s(aN, i(2))
	aP = aK
	Q = aL
	aQ = aM
	bi = bh
	aR = aN - aO
	G = aO
	goto f
o:
	aJ = az >> 2
	aK = 1
	aL = N
	aM = ad
	bh = 0
	goto e
v:
	aD = -256
	goto w
x:
	aE = 256
	goto y
N:
	bj = base.I64_extend_i32_u(G)
	bk = bj & 3
	if 4 <= u(G) {
		goto O
	}
	bl = 0
	aT = Q
	ap = bl
	bp = bl
P:
	if bk == 0 {
		ar = ap
		goto i
	}
	af = aT
	bq = ap
	aq = bp
	br = bk
Q:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bs = base.I64_extend_i32_u(base.B2i32(c <= b8))<<(uint(aq)%64) | bq
	bt = br + -1
	if bt != 0 {
		af = af + 4
		bq = bs
		aq = aq + 1
		br = bt
		goto Q
	}
	ar = bs
	goto i
O:
	bm = 0
	q = Q
	bn = bm
	z = bm
R:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(q+4)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bo = base.I64_extend_i32_u(base.B2i32(c <= b4))<<(uint(z+3)%64) | (base.I64_extend_i32_u(base.B2i32(c <= b5))<<(uint(z+2)%64) | (base.I64_extend_i32_u(base.B2i32(c <= b6))<<(uint(z+1)%64) | (base.I64_extend_i32_u(base.B2i32(c <= b7))<<(uint(z)%64) | bn)))
	aS = q + 16
	ao = z + 4
	if ao != bj&2147483644 {
		q = aS
		bn = bo
		z = ao
		goto R
	}
	aT = aS
	ap = bo
	bp = ao
	goto P
h:
	w = a4
	aw = bK
S:
	bL = -1
	a6 = base.I32_wrap_i64(base.I64_clz(aw)) ^ 63
	bM = aw & (bL<<(uint(base.I64_extend_i32_u(a6))%64) ^ bL)
	al = H + a5<<2 + a6<<2
	if w == al {
		goto T
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(al))) = cm
	*I(p.Add(a, u(w))) = cl
T:
	if base.B2i32(bM == 0) == 0 {
		w = w + -4
		aw = bM
		goto S
	}
	R = w + 0
	goto c
A:
	ck = base.B2i32(g == 0)
	if g == 0 {
		goto U
	}
	ak = 0
V:
	if ck == 0 {
		goto W
	}
	R = H + ak<<2
	goto c
B:
	by = 0
	t = r
	bz = by
	A = by
X:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bA = base.I64_extend_i32_u(base.B2i32(b9 < c))<<(uint(A+3)%64) | (base.I64_extend_i32_u(base.B2i32(ca < c))<<(uint(A+2)%64) | (base.I64_extend_i32_u(base.B2i32(cb < c))<<(uint(A+1)%64) | (base.I64_extend_i32_u(base.B2i32(cc < c))<<(uint(A)%64) | bz)))
	aV = t + -16
	as = A + 4
	if as != bv&2147483644 {
		t = aV
		bz = bA
		A = as
		goto X
	}
	aW = aV
	at = bA
	bB = as
	goto C
F:
	a0 = s
	goto G
H:
	ai = ag
	goto I
U:
	ak = ag
	goto V
W:
	a4 = r - s<<2
	a5 = ak
	bK = g
	goto h
}
func Fn7901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bN, k, bO, ax, ab, bP, e, ay, ac, bQ, l, bR, bS, bT, N i
	var ad, az, O, P, n, bU, bV, bW, bX, o, bY, bZ, b0, b1, aA, aB i
	var b2, aC, b3, ae, aD, E, aE, F, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, Q, aQ, aR, G, q, b4, b5, b6, b7, aS, aT, af, b8 i
	var aU, H, r, s, ag, t, b9, ca, cb, cc, aV, aW, ah, cd, aX, aY i
	var ce, aZ, cf, cg, a0, a1, ch, ai, a2, J, aj, ci, cj, a3, ck, ak i
	var a4, a5, w, a6, al, cl, cm, R, S, cn i
	var a7, am, an, a8, a9, x, ba, bb, K, bc, bd, y, be, bf, L, T j
	var U, bg, V, W, d, f, bh, bi, bj, bk, bl, bm, bn, z, bo, ao j
	var ap, bp, bq, aq, br, bs, bt, ar, bu, g, bv, bw, bx, by, bz, A j
	var bA, as, at, bB, bC, au, bD, bE, bF, C, X, Y, bG, Z, aa, h j
	var D, av, bH, bI, bJ, bK, aw, bL, bM j
	_ = cg
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2+-4)), 0, 4)))
	if u(c) < u(bN) {
		goto j
	}
	k = l1 + 4
k:
	if u(l2) <= u(k) {
		e = k
		goto d
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if u(bO) <= u(c) {
		k = k + 4
		goto k
	}
	e = k
d:
	if u(l2) <= u(e) {
		l = l2
		goto l
	}
	ay = l2
m:
	ac = ay + -4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if u(c) < u(bQ) {
		ay = ac
		goto m
	}
	l = ac
l:
	bR = base.B2i32(u(l) <= u(e))
	if u(l) <= u(e) {
		N = e
		goto n
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(e))) = bT
	*I(p.Add(a, u(l))) = bS
	N = e + 4
n:
	ad = l + -4
	az = ad - N
	if az < 505 {
		goto o
	}
	a7 = 0
	O = N
	P = ad
	am = a7
	an = a7
p:
	if an != 0 {
		K = an
		goto q
	}
	a8 = 0
	n = O
	a9 = a8
	x = a8
r:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ba = base.I64_extend_i32_u(base.B2i32(u(c) <= u(bU)))<<(uint(x+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(bV)))<<(uint(x+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(bW)))<<(uint(x+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(bX)))<<(uint(x)%64) | a9)))
	bb = x + 4
	if bb != 64 {
		n = n + 16
		a9 = ba
		x = bb
		goto r
	}
	K = ba
q:
	if am != 0 {
		L = am
		goto s
	}
	bc = 0
	o = P
	bd = bc
	y = bc
t:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	be = base.I64_extend_i32_u(base.B2i32(u(bY) < u(c)))<<(uint(y+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(bZ) < u(c)))<<(uint(y+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(b0) < u(c)))<<(uint(y+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(b1) < u(c)))<<(uint(y)%64) | bd)))
	bf = y + 4
	if bf != 64 {
		o = o + -16
		bd = be
		y = bf
		goto t
	}
	L = be
s:
	if K == 0 {
		d = L
		f = K
		goto a
	}
	if L == 0 {
		d = L
		f = K
		goto a
	}
	T = L
	U = K
u:
	aA = 2
	aB = O + base.I32_wrap_i64(base.I64_ctz(U))<<(uint(aA)%32)
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = P - base.I32_wrap_i64(base.I64_ctz(T))<<(uint(aA)%32)
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, u(aB))) = b3
	*I(p.Add(a, u(aC))) = b2
	bg = -1
	V = (U + bg) & U
	W = (T + bg) & T
	if W == 0 {
		d = W
		f = V
		goto a
	}
	if V != 0 {
		T = W
		U = V
		goto u
	}
	d = W
	f = V
a:
	ae = base.B2i32(d == 0)
	if d == 0 {
		goto v
	}
	aD = 0
w:
	E = P + aD
	if f == 0 {
		goto x
	}
	aE = 0
y:
	F = O + aE
	aF = E - F
	if 504 < aF {
		O = F
		P = E
		am = d
		an = f
		goto p
	}
	aG = aF >> 2
	if f|d == 0 {
		aJ = aG
		aK = ae
		aL = F
		aM = E
		bh = d
		goto e
	}
	aH = aG + -63
	aI = 64
	if f == 0 {
		aP = ae
		Q = F
		aQ = E
		bi = d
		aR = aI
		G = aH
		goto f
	}
	aU = ae
	H = F
	r = E
	bu = d
	g = f
	s = aH
	ag = aI
z:
	if aU == 0 {
		C = bu
		goto g
	}
	if s < 1 {
		goto A
	}
	bv = base.I64_extend_i32_u(s)
	bw = bv & 3
	if 4 <= u(s) {
		goto B
	}
	bx = 0
	aW = r
	at = bx
	bB = bx
C:
	if bw == 0 {
		C = at
		goto g
	}
	ah = aW
	bC = at
	au = bB
	bD = bw
D:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bE = base.I64_extend_i32_u(base.B2i32(u(cd) < u(c)))<<(uint(au)%64) | bC
	bF = bD + -1
	if bF != 0 {
		ah = ah + -4
		bC = bE
		au = au + 1
		bD = bF
		goto D
	}
	C = bE
g:
	if g == 0 {
		h = C
		D = g
		goto b
	}
	if C == 0 {
		h = C
		D = g
		goto b
	}
	X = C
	Y = g
E:
	aX = 2
	aY = H + base.I32_wrap_i64(base.I64_ctz(Y))<<(uint(aX)%32)
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	aZ = r - base.I32_wrap_i64(base.I64_ctz(X))<<(uint(aX)%32)
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	*I(p.Add(a, u(aY))) = cf
	*I(p.Add(a, u(aZ))) = ce
	bG = -1
	Z = (Y + bG) & Y
	aa = (X + bG) & X
	if aa == 0 {
		h = aa
		D = Z
		goto b
	}
	if Z != 0 {
		X = aa
		Y = Z
		goto E
	}
	h = aa
	D = Z
b:
	cg = base.B2i32(h == 0)
	if h == 0 {
		goto F
	}
	a0 = 0
G:
	a1 = r - a0<<2
	ch = base.B2i32(D == 0)
	if D == 0 {
		goto H
	}
	ai = 0
I:
	if ch == 0 {
		a4 = a1
		a5 = ai
		bK = D
		goto h
	}
	a2 = H + ai<<2
	if h == 0 {
		R = a2
		goto c
	}
	J = a2
	av = h
J:
	bH = -1
	bI = base.I64_clz(av)
	bJ = av & (bH<<(uint(bI^63)%64) ^ bH)
	aj = a1 + -252 + base.I32_wrap_i64(bI)<<2
	if J == aj {
		goto K
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, u(aj))) = cj
	*I(p.Add(a, u(J))) = ci
K:
	a3 = J + 4
	if base.B2i32(bJ == 0) == 0 {
		J = a3
		av = bJ
		goto J
	}
	R = a3
c:
	S = R + -4
	if l1 == S {
		goto L
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(l1))) = cn
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(bR)
	return
j:
	ax = l1
M:
	ab = ax + 4
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if u(bP) <= u(c) {
		ax = ab
		goto M
	}
	e = ab
	goto d
f:
	if 1 <= G {
		goto N
	}
	ar = 0
i:
	aU = aP
	H = Q
	r = aQ
	bu = bi
	g = ar
	s = aR
	ag = G
	goto z
e:
	aN = aJ + 1
	aO = base.I32_div_s(aN, i(2))
	aP = aK
	Q = aL
	aQ = aM
	bi = bh
	aR = aN - aO
	G = aO
	goto f
o:
	aJ = az >> 2
	aK = 1
	aL = N
	aM = ad
	bh = 0
	goto e
v:
	aD = -256
	goto w
x:
	aE = 256
	goto y
N:
	bj = base.I64_extend_i32_u(G)
	bk = bj & 3
	if 4 <= u(G) {
		goto O
	}
	bl = 0
	aT = Q
	ap = bl
	bp = bl
P:
	if bk == 0 {
		ar = ap
		goto i
	}
	af = aT
	bq = ap
	aq = bp
	br = bk
Q:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bs = base.I64_extend_i32_u(base.B2i32(u(c) <= u(b8)))<<(uint(aq)%64) | bq
	bt = br + -1
	if bt != 0 {
		af = af + 4
		bq = bs
		aq = aq + 1
		br = bt
		goto Q
	}
	ar = bs
	goto i
O:
	bm = 0
	q = Q
	bn = bm
	z = bm
R:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(q+4)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bo = base.I64_extend_i32_u(base.B2i32(u(c) <= u(b4)))<<(uint(z+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(b5)))<<(uint(z+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(b6)))<<(uint(z+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(b7)))<<(uint(z)%64) | bn)))
	aS = q + 16
	ao = z + 4
	if ao != bj&2147483644 {
		q = aS
		bn = bo
		z = ao
		goto R
	}
	aT = aS
	ap = bo
	bp = ao
	goto P
h:
	w = a4
	aw = bK
S:
	bL = -1
	a6 = base.I32_wrap_i64(base.I64_clz(aw)) ^ 63
	bM = aw & (bL<<(uint(base.I64_extend_i32_u(a6))%64) ^ bL)
	al = H + a5<<2 + a6<<2
	if w == al {
		goto T
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(al))) = cm
	*I(p.Add(a, u(w))) = cl
T:
	if base.B2i32(bM == 0) == 0 {
		w = w + -4
		aw = bM
		goto S
	}
	R = w + 0
	goto c
A:
	ck = base.B2i32(g == 0)
	if g == 0 {
		goto U
	}
	ak = 0
V:
	if ck == 0 {
		goto W
	}
	R = H + ak<<2
	goto c
B:
	by = 0
	t = r
	bz = by
	A = by
X:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bA = base.I64_extend_i32_u(base.B2i32(u(b9) < u(c)))<<(uint(A+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(ca) < u(c)))<<(uint(A+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(cb) < u(c)))<<(uint(A+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(cc) < u(c)))<<(uint(A)%64) | bz)))
	aV = t + -16
	as = A + 4
	if as != bv&2147483644 {
		t = aV
		bz = bA
		A = as
		goto X
	}
	aW = aV
	at = bA
	bB = as
	goto C
F:
	a0 = s
	goto G
H:
	ai = ag
	goto I
U:
	ak = ag
	goto V
W:
	a4 = r - s<<2
	a5 = ak
	bK = g
	goto h
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bN, k, bO, ax, ab, bP, e, ay, ac, bQ, l, bR, bS, bT, N i
	var ad, az, O, P, n, bU, bV, bW, bX, o, bY, bZ, b0, b1, aA, aB i
	var b2, aC, b3, ae, aD, E, aE, F, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, Q, aQ, aR, G, q, b4, b5, b6, b7, aS, aT, af, b8 i
	var aU, H, r, s, ag, t, b9, ca, cb, cc, aV, aW, ah, cd, aX, aY i
	var ce, aZ, cf, cg, a0, a1, ch, ai, a2, J, aj, ci, cj, a3, ck, ak i
	var a4, a5, w, a6, al, cl, cm, R, S, cn i
	var a7, am, an, a8, a9, x, ba, bb, K, bc, bd, y, be, bf, L, T j
	var U, bg, V, W, d, f, bh, bi, bj, bk, bl, bm, bn, z, bo, ao j
	var ap, bp, bq, aq, br, bs, bt, ar, bu, g, bv, bw, bx, by, bz, A j
	var bA, as, at, bB, bC, au, bD, bE, bF, C, X, Y, bG, Z, aa, h j
	var D, av, bH, bI, bJ, bK, aw, bL, bM j
	_ = cg
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2+-4)), 0, 4)))
	if u(c) < u(bN) {
		goto j
	}
	k = l1 + 4
k:
	if u(l2) <= u(k) {
		e = k
		goto d
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if u(bO) <= u(c) {
		k = k + 4
		goto k
	}
	e = k
d:
	if u(l2) <= u(e) {
		l = l2
		goto l
	}
	ay = l2
m:
	ac = ay + -4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if u(c) < u(bQ) {
		ay = ac
		goto m
	}
	l = ac
l:
	bR = base.B2i32(u(l) <= u(e))
	if u(l) <= u(e) {
		N = e
		goto n
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(e))) = bT
	*I(p.Add(a, u(l))) = bS
	N = e + 4
n:
	ad = l + -4
	az = ad - N
	if az < 505 {
		goto o
	}
	a7 = 0
	O = N
	P = ad
	am = a7
	an = a7
p:
	if an != 0 {
		K = an
		goto q
	}
	a8 = 0
	n = O
	a9 = a8
	x = a8
r:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ba = base.I64_extend_i32_u(base.B2i32(u(c) <= u(bU)))<<(uint(x+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(bV)))<<(uint(x+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(bW)))<<(uint(x+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(bX)))<<(uint(x)%64) | a9)))
	bb = x + 4
	if bb != 64 {
		n = n + 16
		a9 = ba
		x = bb
		goto r
	}
	K = ba
q:
	if am != 0 {
		L = am
		goto s
	}
	bc = 0
	o = P
	bd = bc
	y = bc
t:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	be = base.I64_extend_i32_u(base.B2i32(u(bY) < u(c)))<<(uint(y+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(bZ) < u(c)))<<(uint(y+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(b0) < u(c)))<<(uint(y+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(b1) < u(c)))<<(uint(y)%64) | bd)))
	bf = y + 4
	if bf != 64 {
		o = o + -16
		bd = be
		y = bf
		goto t
	}
	L = be
s:
	if K == 0 {
		d = L
		f = K
		goto a
	}
	if L == 0 {
		d = L
		f = K
		goto a
	}
	T = L
	U = K
u:
	aA = 2
	aB = O + base.I32_wrap_i64(base.I64_ctz(U))<<(uint(aA)%32)
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = P - base.I32_wrap_i64(base.I64_ctz(T))<<(uint(aA)%32)
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, u(aB))) = b3
	*I(p.Add(a, u(aC))) = b2
	bg = -1
	V = (U + bg) & U
	W = (T + bg) & T
	if W == 0 {
		d = W
		f = V
		goto a
	}
	if V != 0 {
		T = W
		U = V
		goto u
	}
	d = W
	f = V
a:
	ae = base.B2i32(d == 0)
	if d == 0 {
		goto v
	}
	aD = 0
w:
	E = P + aD
	if f == 0 {
		goto x
	}
	aE = 0
y:
	F = O + aE
	aF = E - F
	if 504 < aF {
		O = F
		P = E
		am = d
		an = f
		goto p
	}
	aG = aF >> 2
	if f|d == 0 {
		aJ = aG
		aK = ae
		aL = F
		aM = E
		bh = d
		goto e
	}
	aH = aG + -63
	aI = 64
	if f == 0 {
		aP = ae
		Q = F
		aQ = E
		bi = d
		aR = aI
		G = aH
		goto f
	}
	aU = ae
	H = F
	r = E
	bu = d
	g = f
	s = aH
	ag = aI
z:
	if aU == 0 {
		C = bu
		goto g
	}
	if s < 1 {
		goto A
	}
	bv = base.I64_extend_i32_u(s)
	bw = bv & 3
	if 4 <= u(s) {
		goto B
	}
	bx = 0
	aW = r
	at = bx
	bB = bx
C:
	if bw == 0 {
		C = at
		goto g
	}
	ah = aW
	bC = at
	au = bB
	bD = bw
D:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bE = base.I64_extend_i32_u(base.B2i32(u(cd) < u(c)))<<(uint(au)%64) | bC
	bF = bD + -1
	if bF != 0 {
		ah = ah + -4
		bC = bE
		au = au + 1
		bD = bF
		goto D
	}
	C = bE
g:
	if g == 0 {
		h = C
		D = g
		goto b
	}
	if C == 0 {
		h = C
		D = g
		goto b
	}
	X = C
	Y = g
E:
	aX = 2
	aY = H + base.I32_wrap_i64(base.I64_ctz(Y))<<(uint(aX)%32)
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	aZ = r - base.I32_wrap_i64(base.I64_ctz(X))<<(uint(aX)%32)
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	*I(p.Add(a, u(aY))) = cf
	*I(p.Add(a, u(aZ))) = ce
	bG = -1
	Z = (Y + bG) & Y
	aa = (X + bG) & X
	if aa == 0 {
		h = aa
		D = Z
		goto b
	}
	if Z != 0 {
		X = aa
		Y = Z
		goto E
	}
	h = aa
	D = Z
b:
	cg = base.B2i32(h == 0)
	if h == 0 {
		goto F
	}
	a0 = 0
G:
	a1 = r - a0<<2
	ch = base.B2i32(D == 0)
	if D == 0 {
		goto H
	}
	ai = 0
I:
	if ch == 0 {
		a4 = a1
		a5 = ai
		bK = D
		goto h
	}
	a2 = H + ai<<2
	if h == 0 {
		R = a2
		goto c
	}
	J = a2
	av = h
J:
	bH = -1
	bI = base.I64_clz(av)
	bJ = av & (bH<<(uint(bI^63)%64) ^ bH)
	aj = a1 + -252 + base.I32_wrap_i64(bI)<<2
	if J == aj {
		goto K
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, u(aj))) = cj
	*I(p.Add(a, u(J))) = ci
K:
	a3 = J + 4
	if base.B2i32(bJ == 0) == 0 {
		J = a3
		av = bJ
		goto J
	}
	R = a3
c:
	S = R + -4
	if l1 == S {
		goto L
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(l1))) = cn
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(bR)
	return
j:
	ax = l1
M:
	ab = ax + 4
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if u(bP) <= u(c) {
		ax = ab
		goto M
	}
	e = ab
	goto d
f:
	if 1 <= G {
		goto N
	}
	ar = 0
i:
	aU = aP
	H = Q
	r = aQ
	bu = bi
	g = ar
	s = aR
	ag = G
	goto z
e:
	aN = aJ + 1
	aO = base.I32_div_s(aN, i(2))
	aP = aK
	Q = aL
	aQ = aM
	bi = bh
	aR = aN - aO
	G = aO
	goto f
o:
	aJ = az >> 2
	aK = 1
	aL = N
	aM = ad
	bh = 0
	goto e
v:
	aD = -256
	goto w
x:
	aE = 256
	goto y
N:
	bj = base.I64_extend_i32_u(G)
	bk = bj & 3
	if 4 <= u(G) {
		goto O
	}
	bl = 0
	aT = Q
	ap = bl
	bp = bl
P:
	if bk == 0 {
		ar = ap
		goto i
	}
	af = aT
	bq = ap
	aq = bp
	br = bk
Q:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bs = base.I64_extend_i32_u(base.B2i32(u(c) <= u(b8)))<<(uint(aq)%64) | bq
	bt = br + -1
	if bt != 0 {
		af = af + 4
		bq = bs
		aq = aq + 1
		br = bt
		goto Q
	}
	ar = bs
	goto i
O:
	bm = 0
	q = Q
	bn = bm
	z = bm
R:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(q+4)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bo = base.I64_extend_i32_u(base.B2i32(u(c) <= u(b4)))<<(uint(z+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(b5)))<<(uint(z+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(b6)))<<(uint(z+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(c) <= u(b7)))<<(uint(z)%64) | bn)))
	aS = q + 16
	ao = z + 4
	if ao != bj&2147483644 {
		q = aS
		bn = bo
		z = ao
		goto R
	}
	aT = aS
	ap = bo
	bp = ao
	goto P
h:
	w = a4
	aw = bK
S:
	bL = -1
	a6 = base.I32_wrap_i64(base.I64_clz(aw)) ^ 63
	bM = aw & (bL<<(uint(base.I64_extend_i32_u(a6))%64) ^ bL)
	al = H + a5<<2 + a6<<2
	if w == al {
		goto T
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(al))) = cm
	*I(p.Add(a, u(w))) = cl
T:
	if base.B2i32(bM == 0) == 0 {
		w = w + -4
		aw = bM
		goto S
	}
	R = w + 0
	goto c
A:
	ck = base.B2i32(g == 0)
	if g == 0 {
		goto U
	}
	ak = 0
V:
	if ck == 0 {
		goto W
	}
	R = H + ak<<2
	goto c
B:
	by = 0
	t = r
	bz = by
	A = by
X:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bA = base.I64_extend_i32_u(base.B2i32(u(b9) < u(c)))<<(uint(A+3)%64) | (base.I64_extend_i32_u(base.B2i32(u(ca) < u(c)))<<(uint(A+2)%64) | (base.I64_extend_i32_u(base.B2i32(u(cb) < u(c)))<<(uint(A+1)%64) | (base.I64_extend_i32_u(base.B2i32(u(cc) < u(c)))<<(uint(A)%64) | bz)))
	aV = t + -16
	as = A + 4
	if as != bv&2147483644 {
		t = aV
		bz = bA
		A = as
		goto X
	}
	aW = aV
	at = bA
	bB = as
	goto C
F:
	a0 = s
	goto G
H:
	ai = ag
	goto I
U:
	ak = ag
	goto V
W:
	a4 = r - s<<2
	a5 = ak
	bK = g
	goto h
}
func Fn16027(m *base.Module, l0 int32) int32 {
	a := m.M
	var be, c, bf, au, K, bg, bh, bi, bj, L, bk, N, bl, bm, bn, bo i
	var bp, e, bq, av, br, bs, bt, g, bu, bv, O, aw, bw, P, ax, Q i
	var ay, bx, R, az, y, aA, S, aB, T, by, U, V, bz, W, X, bA i
	var bB, bC, bD, bE, bF, bG, bH, Y, bI, bJ, bK, bL, bM, bN, bO, aC i
	var aD, bP, l, Z, n, aE, aF, z, o, q, aG, bQ, A, aa, C, ab i
	var aH, aI, aJ, aK, ac, ad, D, E, aL, aM, aN, ae, af, F, aO, aP i
	var aQ, aR, ag, r, s, aS, t, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, d, b1, aT, b2, b3, b4, w, aU, aV, aW, b5, b6, ah, G, aX i
	var ai, aY, aZ, a0, b7, a1, aj, b8, f, ak, a2, b9, a3, ca, H, al i
	var am, a4, a5, cb, cc, cd, ce, x, a6, cf, a7, cg, h, ch, ci, an i
	var a8, cj, ao, a9, ck, ap, ba, cl, aq, bb, cm, ar, as, cn, co, cp i
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, at i
	var cC, bc, bd, cD, cE j
	_, _, _, _, _, _, _, _, _, _, _ = bA, bD, bL, bZ, b8, cc, cq, ct, cv, cx, cz
	be = m.G0
	c = be - 5056
	m.G0 = c
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 1))))
	if bf != 0 {
		at = 0
		goto e
	}
	au = 0
	*B(p.Add(a, v(u(l0))+741)) = b(au)
	K = l0 + 36
	bg = Fn52202(m, K, c+4400, au)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto m
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4424, 4)))
	if bi&57344 != 32768 {
		d = -1
		goto b
	}
m:
	bj = 0
	*B(p.Add(a, v(u(l0))+548)) = b(bj)
	L = Fn52214(m, K, 268439553, 16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if 0 <= L {
		goto n
	}
	d = L
b:
	base.MemoryFill(m, c+208, i(0), i(96))
	b1 = *I(p.Add(a, base.MemoryEA(m, 0, 17708036, 4)))
	aT = *I(p.Add(a, v(u(l0))+32))
	b2 = Fn9471(m, b1, aT)
	a = m.M
	if b2 != 0 {
		goto o
	}
	w = 10011
p:
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if aV == aU {
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 52, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	if b5 == 0 {
		goto f
	}
	b6 = Fn11504(m, aW, w)
	a = m.M
	aj = b6
g:
	b8 = Fn9465(m, c+208, aj)
	a = m.M
q:
	f = c + 80
	ak = m.G4
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	b9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(b9)
	a3 = a2 + -120
	if 89 < u(a3) {
		goto r
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(a3<<2)), 11141184, 4)))
	H = f
	al = ca
	am = 127
s:
	if am == 0 {
		goto t
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(a4)
	a5 = 1
	if a4 != 0 {
		H = H + a5
		al = al + a5
		am = am + -1
		goto s
	}
h:
	cd = i(*B(p.Add(a, u(f))))
	if cd == 0 {
		goto u
	}
	ce = Fn9471(m, f, 276951)
	a = m.M
	if ce != 0 {
		goto i
	}
u:
	x = 0
v:
	a6 = f + x
	if 127 == x {
		goto w
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[0]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))) = b(cf)
	a7 = x + 1
	if a7 != 14 {
		x = a7
		goto v
	}
i:
	h = Fn9626(m, c+64)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = 0
	a8 = Fn64572(m, ci, 1, an, an)
	a = m.M
	if a8 == an {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = 1
x:
	cj = *I(p.Add(a, u(h)))
	ao = 0
	a9 = Fn64572(m, cj, 65536, ao, ao)
	a = m.M
	if a9 == ao {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = 1
y:
	ck = *I(p.Add(a, u(h)))
	ap = 0
	ba = Fn64572(m, ck, 2, ap, ap)
	a = m.M
	if ba == ap {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8))) = 11263
z:
	cD = j(*I(p.Add(a, u(ak))))
	cl = *I(p.Add(a, u(h)))
	aq = 0
	bb = Fn64572(m, cl, 16, aq, aq)
	a = m.M
	if bb == aq {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8))) = cD
A:
	cm = *I(p.Add(a, u(h)))
	ar = 0
	as = Fn64572(m, cm, 32, ar, ar)
	a = m.M
	if as == ar {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = f
	cn = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = cn
B:
	co = *I(p.Add(a, v(u(l0))+32))
	cp = *I(p.Add(a, u(ak)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f
	*I(p.Add(a, v(u(c))+4)) = cp
	*I(p.Add(a, u(c))) = co
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = c + 208
	cq = Fn9627(m, h, 11263, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto C
	}
	cv = Fn9629(m, h)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if d < 0 {
		goto D
	}
	cx = Fn52215(m, d, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
D:
	cz = Fn52094(m, l0+744)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 0
	*B(p.Add(a, v(u(l0))+928)) = b(cB)
	at = 1
e:
	m.G0 = c + 5056
	return at
a:
	return 0
n:
	N = -1
	bl = Fn9289(m, K, c+304)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn52215(m, L, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bl == 0 {
		d = N
		goto b
	}
	if bn != 0 {
		d = N
		goto b
	}
	bp = Fn9478(m, c+304)
	a = m.M
	if 512 < u(bp) {
		d = N
		goto b
	}
	e = Fn52214(m, c+304, 285216769, 16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if e < 0 {
		d = e
		goto b
	}
	av = c + 304
	br = Fn9478(m, av)
	a = m.M
	bs = Fn16025(m, av, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto E
	}
	g = Fn9626(m, c+4544)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = 0
	aw = Fn64572(m, bv, 65536, O, O)
	a = m.M
	if aw == O {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 1
F:
	bw = *I(p.Add(a, u(g)))
	P = 0
	ax = Fn64572(m, bw, 2, P, P)
	a = m.M
	if ax == P {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 10188
G:
	Q = 513486
H:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if ay == 47 {
		goto j
	}
	if ay == 92 {
		goto j
	}
	Q = Q + -1
	goto H
I:
	bZ = Fn9629(m, g)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = e
	goto b
E:
	bc = Fn52221(m, e, 16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bc != -1 {
		bd = bc
		goto J
	}
	bG = m.G1
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG+496)), 0, 4)))
	if bH != 70 {
		d = e
		goto b
	}
	bd = 0
J:
	Y = l0 + 744
	bI = *I(p.Add(a, v(u(l0))+880))
	bJ = Fn52077(m, Y, e, 4096, 2, bd, 0, 20, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		d = e
		goto b
	}
	bL = 0
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 17707664, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = bM
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 17818768
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 262799
	bN = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, v(u(c))+16)) = bN
	bO = *I(p.Add(a, k[1]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = bO
	aC = c + 4544
	aD = Fn9423(m, aC, 512, 1561953, c+16)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	l = aC + aD
	Z = 1558379
	n = 512 - aD
	if (Z^l)&3 == 0 {
		goto K
	}
	ad = Z
	D = n
	E = l
k:
	if D == 0 {
		ag = E
		goto c
	}
	aL = ad
	aM = D
	aN = E
L:
	ae = aL
	af = aM
	F = aN
M:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aO)
	if aO != 0 {
		goto N
	}
	r = F
	s = af
d:
	if s == 0 {
		goto O
	}
	base.MemoryFill(m, r, i(0), s)
O:
	aS = *I(p.Add(a, v(u(l0))+784))
	t = r - (c + 4544)
	bR = *I(p.Add(a, v(u(l0))+788))
	if u(bR) < u(aS+t) {
		goto P
	}
	if t == 0 {
		goto Q
	}
	base.MemoryCopy(m, aS, c+4544, t)
Q:
	bS = *I(p.Add(a, v(u(l0))+784))
	*I(p.Add(a, v(u(l0))+784)) = bS + t
R:
	bW = Fn52085(m, Y, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		d = e
		goto b
	}
	bY = 1
	*B(p.Add(a, v(u(l0))+928)) = b(bY)
	at = 0
	goto e
j:
	bx = *I(p.Add(a, u(g)))
	R = 0
	az = Fn64572(m, bx, 128, R, R)
	a = m.M
	if az == R {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 544
S:
	y = 23
T:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[2]))), 0, 1))))
	if aA == 47 {
		goto l
	}
	if aA == 92 {
		goto l
	}
	S = -1
	aB = y + S
	if aB != S {
		y = aB
		goto T
	}
	T = S
U:
	by = *I(p.Add(a, u(g)))
	U = 0
	V = Fn64572(m, by, 64, U, U)
	a = m.M
	if V == U {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 22 - T
	*I(p.Add(a, u(V))) = T + 513464
V:
	bz = *I(p.Add(a, u(g)))
	W = 0
	X = Fn64572(m, bz, 256, W, W)
	a = m.M
	if X == W {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 4
	*I(p.Add(a, u(X))) = 293941
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = c + 304
	bA = Fn9627(m, g, 10188, c+48)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto X
	}
	goto I
l:
	T = y
	goto U
X:
	bC = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = Fn9629(m, g)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
c:
	r = ag
	s = 0
	goto d
K:
	if n != 0 {
		goto Y
	}
	z = Z
	o = n
	q = l
	aG = base.B2i32(n != 0)
Z:
	if aG == 0 {
		ag = q
		goto c
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if bQ != 0 {
		goto aa
	}
	r = q
	s = o
	goto d
Y:
	aE = i(*B(p.Add(a, base.MemoryEA(m, 1558379, 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aE)
	if aE == 0 {
		r = l
		s = n
		goto d
	}
	aF = n + -1
	z = 1558380
	o = aF
	q = l + 1
	aG = base.B2i32(aF != 0)
	goto Z
aa:
	if u(o) < 4 {
		ad = z
		D = o
		E = q
		goto k
	}
	A = z
	aa = o
	C = q
ab:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aH = -2139062144
	if (16843008-ab|ab)&aH != aH {
		aL = A
		aM = aa
		aN = C
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = ab
	aI = 4
	aJ = C + aI
	aK = A + aI
	ac = aa + -4
	if 3 < u(ac) {
		A = aK
		aa = ac
		C = aJ
		goto ab
	}
	ad = aK
	D = ac
	E = aJ
	goto k
ac:
	ag = aQ
	goto c
N:
	aP = 1
	aQ = F + aP
	aR = af + -1
	if aR != 0 {
		ae = ae + aP
		af = aR
		F = aQ
		goto M
	}
	goto ac
P:
	bT = *I(p.Add(a, v(u(l0))+836))
	bU = m.T0[bT].(func(*base.Module, i, i, i) i)(m, Y, c+4544, t)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		d = e
		goto b
	}
	goto R
o:
	b3 = *I(p.Add(a, k[3]))
	b4 = Fn9471(m, b3, aT)
	a = m.M
	if b4 != 0 {
		goto q
	}
	w = 10012
	goto p
f:
	ah = aU
	G = -40
ad:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[4]))), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[5]))), 0, 4)))
	if w < ai {
		goto ae
	}
	if w < aX+ai {
		goto af
	}
ae:
	aY = G + 4
	if aY != 0 {
		ah = aX + ah
		G = aY
		goto ad
	}
	aj = 0
	goto g
af:
	aZ = 0
	a0 = ah + w - ai
	if a0 < aZ {
		a1 = aZ
		goto ag
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(a0*24+i(k[6]))), 0, 4)))
	a1 = b7
ag:
	aj = a1
	goto g
r:
	cc = Fn9475(m, a2, f, 128)
	a = m.M
	goto h
t:
	cb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(cb)
	goto h
w:
	cg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))) = b(cg)
	goto i
C:
	cs = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = Fn9629(m, h)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto a
}
func Fn16209(m *base.Module) {
	a := m.M
	var ai, c, aj, ak, K, al, am, an, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, L, aH, aI, aJ, aK i
	var aL, aM, aN, aO, N, O, aP, aQ, aR, aS, aT, aU, aV, P, Q, aW i
	var aX, aY, aZ, a0, a1, a2, R, a3, a4, T, t, a5, a6, a7, a8, a9 i
	var ba, bb, U, V, e, w, x, h, q, W, bc, y, f, X, Y, Z i
	var z, bd, be, aa, r, s, d, bf, bg, ab, ac, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, g, bs, bt, bu, bv, bw, bx, A, C, ad i
	var by, bz, bA, ae, bB, bC, af, bD, bE, bF, bG, bH, bI, D, E, ag i
	var F, G, ah, bJ, bK, bL, H, bM, bN, n, l, bO, o, bP, bQ, bR i
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, an, ap, ar, at, av, ax, az, aB, aD, aF, aJ, aL, aQ, aS
	_, _, _, _, _, _, _ = aX, aZ, a6, a8, bD, bG, bM
	ai = m.G0
	c = ai - 112
	m.G0 = c
	aj = Fn9646(m, 17823572, 441569)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	K = 0
	al = Fn9255(m, 9016, K, 1024)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9646(m, 17823584, 126940)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9255(m, 9017, 0, 1024)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9646(m, 17823596, 352534)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn9255(m, 9018, 0, 1024)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9646(m, 17823608, 105975)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9255(m, 9019, 0, 1024)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn9646(m, 17823620, 101444)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9255(m, 9020, 0, 1024)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9646(m, 17823632, 279025)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn9255(m, 9021, 0, 1024)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	L = c + 8
	aH = 0
	aI = i(*S(p.Add(a, base.MemoryEA(m, 0, 17823583, 1))))
	if aI < aH {
		goto k
	}
	aJ = 0
	aK = *I(p.Add(a, k[7]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aK
	bS = *J(p.Add(a, k[8]))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = bS
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1
	N = 0
	O = c + 24
	aP = i(*S(p.Add(a, base.MemoryEA(m, 0, 17823595, 1))))
	if aP < N {
		goto m
	}
	aQ = 0
	aR = *I(p.Add(a, k[9]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = aR
	bT = *J(p.Add(a, k[10]))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = bT
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 2
	P = 0
	Q = c + 40
	aW = i(*S(p.Add(a, base.MemoryEA(m, 0, 17823607, 1))))
	if aW < P {
		goto o
	}
	aX = 0
	aY = *I(p.Add(a, k[11]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = aY
	bU = *J(p.Add(a, k[12]))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = bU
p:
	R = 0
	a3 = *I(p.Add(a, k[13]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = a3
	a4 = *I(p.Add(a, k[14]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = a4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 5
	bV = *J(p.Add(a, k[15]))
	*J(p.Add(a, v(u(c))+56)) = bV
	bW = *J(p.Add(a, k[16]))
	*J(p.Add(a, v(u(c))+72)) = bW
	T = c + 88
	t = c + 84
	a5 = i(*S(p.Add(a, base.MemoryEA(m, 0, 17823643, 1))))
	if a5 < R {
		goto q
	}
	a6 = 0
	a7 = *I(p.Add(a, k[17]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = a7
	bX = *J(p.Add(a, k[18]))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = bX
r:
	U = 0
	V = 17823648
	*I(p.Add(a, base.MemoryEA(m, 0, 17823644, 4))) = V
	*J(p.Add(a, base.MemoryEA(m, 0, 17823648, 8))) = 0
	e = U
	w = V
	x = U
s:
	h = c + 4 + x
	if w == 17823648 {
		goto t
	}
	if e == 0 {
		goto d
	}
	q = e
u:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if W != 0 {
		q = W
		goto u
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bc < y {
		z = q
		goto e
	}
	f = e
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if X <= y {
		goto v
	}
	Y = *I(p.Add(a, u(f)))
	if Y != 0 {
		f = Y
		goto f
	}
	r = f
	s = f
c:
	d = Fn9012(m, 32)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		g = e
		goto g
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = bg
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = 17823644
	ab = d + 20
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(ac)
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 15, 1))))
	if bh < ac {
		goto w
	}
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = bY
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = bi
x:
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = r
	bB = 0
	bC = *I(p.Add(a, k[19]))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	if af == bB {
		goto y
	}
	*I(p.Add(a, k[19])) = af
y:
	bD = 0
	bE = *I(p.Add(a, k[20]))
	Fn13373(m, bE, d)
	a = m.M
	bF = *I(p.Add(a, k[21]))
	*I(p.Add(a, k[21])) = bF + 1
	bG = 0
	bH = *I(p.Add(a, k[20]))
	bI = *I(p.Add(a, k[19]))
	D = bH
	E = bI
h:
	ag = x + 16
	if ag != 96 {
		e = D
		w = E
		x = ag
		goto s
	}
	F = 96
z:
	G = c + 4 + F
	ah = -1
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(G+ah)), 0, 1))))
	if ah < bJ {
		goto A
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(G+-12)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(G+-4)), 0, 4)))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
A:
	H = F + -16
	if H != 0 {
		F = H
		goto z
	}
	bM = Fn9255(m, 9022, 0, 1024)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		n = H
		l = t
		goto b
	}
	m.G0 = c + 112
	return
a:
	return
b:
	bO = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if n != 0 {
		goto i
	}
	if c+4 == l {
		goto i
	}
	o = l + -12
B:
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+11)), 0, 1))))
	if -1 < bP {
		goto C
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
C:
	if o+-4 != c+4 {
		o = o + -16
		goto B
	}
i:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
k:
	aL = 0
	aM = *I(p.Add(a, k[8]))
	aN = *I(p.Add(a, k[22]))
	Fn7948(m, L, aM, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		n = K
		l = c + 4
		goto b
	}
	goto l
m:
	aS = 0
	aT = *I(p.Add(a, k[10]))
	aU = *I(p.Add(a, k[23]))
	Fn7948(m, O, aT, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		n = N
		l = c + 20
		goto b
	}
	goto n
o:
	aZ = 0
	a0 = *I(p.Add(a, k[12]))
	a1 = *I(p.Add(a, k[24]))
	Fn7948(m, Q, a0, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		n = P
		l = c + 36
		goto b
	}
	goto p
q:
	a8 = 0
	a9 = *I(p.Add(a, k[18]))
	ba = *I(p.Add(a, k[25]))
	Fn7948(m, T, a9, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		n = R
		l = t
		goto b
	}
	goto r
d:
	aa = 17823648
	r = aa
	s = aa
	goto c
t:
	if e == 0 {
		goto d
	}
	bd = 0
	be = *I(p.Add(a, k[21]))
	if be == bd {
		goto D
	}
	D = e
	E = 17823648
	goto h
e:
	r = z
	s = z + 4
	goto c
E:
	z = f
	goto e
v:
	if y <= X {
		D = e
		E = w
		goto h
	}
	Z = *I(p.Add(a, v(u(f))+4))
	if Z != 0 {
		f = Z
		goto f
	}
	goto E
D:
	r = 17823648
	s = 17823652
	goto c
g:
	bs = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if g == 0 {
		goto F
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn16172(m, bt)
	a = m.M
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn16172(m, bu)
	a = m.M
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 31, 1))))
	if -1 < bv {
		goto G
	}
	bw = *I(p.Add(a, v(u(g))+20))
	bx = *I(p.Add(a, v(u(g))+28))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
G:
	Fn9018(m, g, 32)
	a = m.M
F:
	A = 96
H:
	C = c + 4 + A
	ad = -1
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(C+ad)), 0, 1))))
	if ad < by {
		goto I
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(C+-12)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
I:
	ae = A + -16
	if ae != 0 {
		A = ae
		goto H
	}
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	n = 1
	l = t
	goto b
w:
	bj = *I(p.Add(a, v(u(h))+4))
	bk = *I(p.Add(a, v(u(h))+8))
	Fn7948(m, ab, bj, bk)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		goto x
	}
	bm = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 0
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+104)), 4, 1))))
	if bn != 1 {
		goto j
	}
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
	if -1 < bo {
		goto j
	}
	bp = *I(p.Add(a, v(u(d))+20))
	bq = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
j:
	Fn9018(m, d, 32)
	a = m.M
	br = *I(p.Add(a, base.MemoryEA(m, 0, 17823648, 4)))
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	g = br
	goto g
}
func Fn16579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var am, an, c, e, w, x, ao, ap, aq, ar, as, y, at, z, au, av i
	var aw, ax, A, C, ay, az, aA, aB, D, d, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS, F, aT, aU, aV i
	var aW, l, aX, G, aY, aZ, H, a0, K, a1, a2, h, a3, L, a4, a5 i
	var N, O, n, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, P i
	var o, bi, bj, bk, Q, bl, q, bm, bn, bo, bp, bq, br, R, bs, bt i
	var bu, bv, bw, T, bx, r, U, by, bz, bA, k, V, W, s, X, Y i
	var bB, bC, bD, bE, bF, bG, bH, bI, Z, bJ, bK, bL, aa, bM, bN, f i
	var bO, ab, bP, bQ, bR, bS, bT, ac, ad, ae, bU, bV, bW, af, ag, ah j
	var ai, t, aj, ak, g, al j
	_, _, _, _, _, _, _ = aD, aI, aM, aV, aY, a6, a9
	am = 0
	an = m.G0
	c = an - 416
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(am)
	e = l0 + 180
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 2008, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if ao != 0 {
		goto d
	}
	ap = *I(p.Add(a, v(u(w))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 16384
	aq = Fn16596(m, ap, c+40)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn16467(m, e, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if at == 0 {
		f = y
		goto b
	}
	z = Fn9012(m, 36)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn16566(m, z)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto k
	}
	A = l0 + 192
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = av
	if C == 0 {
		goto l
	}
	ay = Fn16565(m, C)
	a = m.M
	Fn9018(m, ay, 36)
	a = m.M
l:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if az != 0 {
		goto m
	}
	*I(p.Add(a, u(c))) = 36
	Fn52178(m, 1037, 1024, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = y
b:
	m.G0 = c + 416
	return f
d:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 1))))
	if aO == 0 {
		goto n
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 52, 4)))
	bT = m.T0[aQ].(func(*base.Module, i) j)(m, E)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ad = bT
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	G = *I(p.Add(a, v(u(l))+4))
	if 17 < u(aX-G) {
		h = G
		goto e
	}
	aY = Fn52151(m, l, 18)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = *I(p.Add(a, u(e)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	K = *I(p.Add(a, v(u(H))+4))
	if 17 < u(a0-K) {
		h = K
		goto e
	}
	if l2 != 0 {
		goto p
	}
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(a1)
q:
	bn = *I(p.Add(a, v(u(l0))+192))
	Fn16599(m, c+40, bn, c+392)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	af = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(l0))+204)) = af
	bp = *I(p.Add(a, v(u(l0))+192))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 12, 4)))
	if bq == base.I32_wrap_i64(j(v(af)>>32)) {
		f = 0
		goto b
	}
	*I(p.Add(a, v(u(l0))+212)) = 0
r:
	br = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 304, 4)))
	if R == 0 {
		goto s
	}
	bs = *I(p.Add(a, v(u(l1))+60))
	bt = *I(p.Add(a, v(u(l1))+56))
	base.MemoryCopy(m, bs, bt, R)
s:
	bu = i(*B(p.Add(a, v(u(l0))+564)))
	if bu != 1 {
		goto t
	}
	Fn16600(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
t:
	bw = *I(p.Add(a, v(u(l0))+204))
	T = *I(p.Add(a, v(u(l0))+208))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+i(u(T)>>7)&33554428)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(bx+T&511<<3)), 4, 4)))
	*I(p.Add(a, v(u(l0))+216)) = r
	if r == 0 {
		goto f
	}
	U = l0 + 224
	Fn18651(m, U, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn25294(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto g
	}
u:
	k = *I(p.Add(a, v(u(l0))+216))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	ag = base.I64_extend_i32_u(V)
	if V < 0 {
		goto v
	}
	g = ag & 255
h:
	if g != 0 {
		goto w
	}
x:
	*I(p.Add(a, v(u(l0))+216)) = 0
f:
	bF = i(*B(p.Add(a, v(u(l0))+564)))
	if bF != 1 {
		goto y
	}
	Fn16600(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
y:
	bH = i(*B(p.Add(a, u(l3))))
	if bH != 0 {
		goto i
	}
	bI = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 304, 4)))
	if Z == 0 {
		goto i
	}
	bJ = *I(p.Add(a, v(u(l1))+56))
	bK = *I(p.Add(a, v(u(l1))+60))
	base.MemoryCopy(m, bJ, bK, Z)
i:
	bL = *I(p.Add(a, v(u(l0))+204))
	aa = *I(p.Add(a, v(u(l0))+208))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL+i(u(aa)>>7)&33554428)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+aa&511<<3)), 4, 4)))
	*I(p.Add(a, v(u(l0))+212)) = bN
c:
	f = 0
	goto b
a:
	return 0
k:
	ax = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, z, 36)
	a = m.M
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 404, 8))) = 0
	*I(p.Add(a, v(u(c))+400)) = l1
	*I(p.Add(a, v(u(c))+396)) = 1
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17901664, 4)))
	*I(p.Add(a, v(u(c))+392)) = aB
	D = l0 + 224
	ab = 0
	d = Fn20682(m, c+40, c+392, 0, ab, ab)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn16597(m, D, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto j
	}
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 328, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(d+344)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(d+336)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 8))) = bR
	aF = Fn20684(m, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+188)) = aF
	aK = *I(p.Add(a, v(u(l0))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	*I(p.Add(a, v(u(l0))+184)) = aL
	aM = Fn13942(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
j:
	aH = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = Fn13942(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
n:
	ac = Fn25292(m, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	aV = m.T0[aU].(func(*base.Module, i, j, i) i)(m, F, ac, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ad = ac
	goto o
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 8))) = ad
	a3 = 8
	*B(p.Add(a, u(h))) = b(a3)
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(L)
	*I(p.Add(a, v(u(c))+392)) = h
	if l2 == L {
		goto q
	}
	a4 = *I(p.Add(a, v(u(l0))+192))
	*I(p.Add(a, v(u(c))+36)) = 0
	Fn16598(m, c+40, a4, c+392, c+36)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto z
	}
	bh = i(*B(p.Add(a, v(u(c))+48)))
	bW = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(l0))+204)) = bW
	P = 0
	*I(p.Add(a, v(u(l0))+212)) = P
	*B(p.Add(a, u(l3))) = b(P)
	if bh != 1 {
		goto r
	}
	o = *I(p.Add(a, v(u(l0))+192))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	bj = *I(p.Add(a, u(o)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	Q = (bi-bj)<<10 + bk<<3
	if u(Q) < u(x) {
		goto A
	}
	bl = 1
	*B(p.Add(a, u(l4))) = b(bl)
	goto c
p:
	a2 = 1
	*B(p.Add(a, u(l4))) = b(a2)
	goto c
z:
	N = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	if N != 0 {
		m.ExcPending = 1
		goto a
	}
	O = i(ae)
	m.G0 = c
	n = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 9976308
	*I(p.Add(a, u(n))) = 0
	a6 = Fn9026(m, O)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if a8 != 1 {
		goto B
	}
	a9 = Fn9042(m, O)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 2008, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bU
	Fn52178(m, 1037, 1024, c+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto C
	}
	Fn9043(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = 1
	goto b
B:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
C:
	bd = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		{
			m.ExcTag = u(bd)
			m.ExcVals[0] = v(bV)
			m.ExcPending = 1
		}
		goto a
	}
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
A:
	q = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4))) = x - Q
	bm = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(q))+4)) = bm + 9
	goto c
g:
	bE = 1
	*B(p.Add(a, u(l3))) = b(bE)
	goto f
w:
	al = 1
	Y = k + base.I32_wrap_i64(j(v(g)>>(uint(al)%64))^(0-g&al))
	*I(p.Add(a, v(u(l0))+216)) = Y
	Fn18651(m, U, Y)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn25294(m, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto u
	}
	goto g
v:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	ah = base.I64_extend_i32_u(W)&255<<7 | ag&127
	if -1 < W {
		g = ah
		goto h
	}
	s = k + 2
	ai = ah
	t = 14
D:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aj = (base.I64_extend_i32_u(X)&255+-1)<<(uint(t)%64) + ai
	if 0 <= X {
		g = aj
		goto h
	}
	ak = t + 7
	if ak == 70 {
		goto x
	}
	s = s + 1
	ai = aj
	t = ak
	goto D
}
func Fn18098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cl, cm, c, aD, cn, co, G, cp, H, cq, K, cr, L, cs, ct, cu i
	var cv, aE, aF, aG, cw, z, cx, cy, N, cz, aH, cA, aI, aJ, aK, cB i
	var ad, ae, aL, k, aM, l, af, cC, cD, cE, aN, aO, aP, cF, d, ag i
	var cG, cH, cI, cJ, cK, o, cL, cM, cN, aQ, aR, aS, aT, cO, cP, cQ i
	var aU, aV, cR, ah, aW, ai, aX, q, aj, O, aY, aZ, a0, cS, a1, a2 i
	var cT, a3, a4, cU, a5, A, n, P, cV, Q, cW, a6, cX, cY, a7, ak i
	var a8, r, cZ, c0, c1, a9, ba, bb, bc, c2, c3, c4, c5, s, c6, c7 i
	var c8, bd, be, bf, bg, c9, da, db, bh, bi, bj, dc, dd, bk, bl, de i
	var df, R, dg, t, dh, di, dj, bm, bn, bo, bp, dk, dl, dm, dn, w i
	var do, dp, dq, bq, br, bs, bt, dr, ds, dt, du, bu, dv, dw, dx, bv i
	var dy, dz, dA, dB, dC, S, dD, T, dE, U, dF, V, dG, dH, dI, W i
	var al, bw, bx, dJ, dK, am, dL, by, bz, bA, bB, bC, e, f, bD, bE i
	var an, dM, dN, g, bF, x, bG, ao, X, bH, bI, bJ, dO, bK, bL, dP i
	var bM, bN, dQ, bO, ap, C, bP, dR, dS, aq, bQ, dT, dU, Y, D, ar i
	var bR, bS, dV, dW, Z, bT, bU, bV, as, at, bW, bX, au, dX, bY, dY i
	var bZ, h, b0, y, b1, av, aa, b2, b3, b4, dZ, b5, b6, d0, b7, b8 i
	var d1, b9, aw, E, ca, d2, d3, ax, cb, d4, d5, ab, F, ay, cc, cd i
	var d6, d7, ac, ce, cf, cg, az, aA, ch, ci, aB, d8, cj, d9, ck i
	var aC, ea, eb, ec, ed, ee, ef, eg j
	_, _, _, _, _, _, _ = cQ, c4, db, dm, dt, dY, d9
	cl = l5
	cm = m.G0
	c = cm - 80
	m.G0 = c
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if aD == 0 {
		goto e
	}
	base.MemoryFill(m, c, i(0), i(49))
	Fn18100(m, c+56, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto m
	}
	K = *I(p.Add(a, v(u(c))+28))
	if K == 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+32)) = K
	cr = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, K, cr-K)
	a = m.M
n:
	L = *I(p.Add(a, v(u(c))+16))
	if L == 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+20)) = L
	cs = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, L, cs-L)
	a = m.M
o:
	ct = *I(p.Add(a, v(u(c))+60))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	cv = *I(p.Add(a, v(u(c))+72))
	aE = cu + cv + -1
	aF = 78
	aG = base.I32_div_u_s(aE, aF)
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ct+aG<<2)), 0, 4)))
	z = cw + (aE-aG*aF)*52
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = l2
	*I(p.Add(a, v(u(z))+8)) = l1
	*I(p.Add(a, v(u(z))+4)) = l1
	*I(p.Add(a, u(z))) = 0
	cx = *I(p.Add(a, v(u(l0))+20))
	Fn17797(m, z+28, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	N = l2 - l1
	cz = *I(p.Add(a, v(u(c))+60))
	aH = *I(p.Add(a, v(u(c))+76))
	cA = *I(p.Add(a, v(u(c))+72))
	aI = aH + cA + -1
	aJ = 78
	aK = base.I32_div_u_s(aI, aJ)
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cz+aK<<2)), 0, 4)))
	ad = cB + (aI-aK*aJ)*52
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 1))) = b(cl)
	*I(p.Add(a, v(u(ad))+44)) = l4
	*I(p.Add(a, v(u(ad))+40)) = aD
	ae = 0
	aL = ae
	k = ae
	aM = aH
	l = ae
p:
	af = aL + 1
	if af&4095 != 0 {
		goto f
	}
	if i(u(af)>>12) < N {
		goto f
	}
	Fn17798(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = c + 56
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	y = *I(p.Add(a, v(u(h))+4))
	if b0 != y {
		goto r
	}
	ab = y
	F = y
	ay = c + 76
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = 0
	cc = (ab - F) >> 2
	if u(cc) < 3 {
		az = ab
		aA = F
		ch = cc
		goto s
	}
	cd = F
t:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	Fn9018(m, d6, 4056)
	a = m.M
	d7 = *I(p.Add(a, v(u(h))+4))
	ac = d7 + 4
	*I(p.Add(a, v(u(h))+4)) = ac
	ce = *I(p.Add(a, v(u(h))+8))
	cf = 2
	cg = (ce - ac) >> (uint(cf) % 32)
	if u(cf) < u(cg) {
		cd = ac
		goto t
	}
	az = ce
	aA = ac
	ch = cg
s:
	switch ch + -1 {
	case 0:
		ci = 39
		goto i
	case 1:
		goto u
	default:
	}
v:
	if aA == az {
		goto w
	}
	aB = aA
x:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	Fn9018(m, d8, 4056)
	a = m.M
	cj = aB + 4
	if cj != az {
		aB = cj
		goto x
	}
w:
	d9 = Fn18109(m, h)
	a = m.M
	m.G0 = c + 80
	return bZ
e:
	bZ = 0
	goto g
b:
	dN = i(m.ExcTag)
	eg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = c + 56
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	x = *I(p.Add(a, v(u(g))+4))
	if bF != x {
		goto y
	}
	Y = x
	D = x
	ar = c + 76
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = 0
	bR = (Y - D) >> 2
	if u(bR) < 3 {
		as = Y
		at = D
		bW = bR
		goto z
	}
	bS = D
A:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	Fn9018(m, dV, 4056)
	a = m.M
	dW = *I(p.Add(a, v(u(g))+4))
	Z = dW + 4
	*I(p.Add(a, v(u(g))+4)) = Z
	bT = *I(p.Add(a, v(u(g))+8))
	bU = 2
	bV = (bT - Z) >> (uint(bU) % 32)
	if u(bU) < u(bV) {
		bS = Z
		goto A
	}
	as = bT
	at = Z
	bW = bV
z:
	switch bW + -1 {
	case 0:
		bX = 39
		goto k
	case 1:
		goto B
	default:
	}
C:
	if at == as {
		goto D
	}
	au = at
E:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	Fn9018(m, dX, 4056)
	a = m.M
	bY = au + 4
	if bY != as {
		au = bY
		goto E
	}
D:
	dY = Fn18109(m, g)
	a = m.M
	{
		m.ExcTag = u(dN)
		m.ExcVals[0] = v(eg)
		m.ExcPending = 1
	}
	return 0
m:
	co = i(m.ExcTag)
	ea = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if G == 0 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = G
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Fn9018(m, G, cp-G)
	a = m.M
F:
	H = *I(p.Add(a, v(u(c))+16))
	if H == 0 {
		goto G
	}
	*I(p.Add(a, v(u(c))+20)) = H
	cq = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, H, cq-H)
	a = m.M
G:
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(ea)
		m.ExcPending = 1
	}
	goto b
H:
	bE = 1
	if f&bE == 0 {
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	dM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 1))) = b(dM)
	*I(p.Add(a, v(u(an))+4)) = l1 + e
	*I(p.Add(a, u(an))) = l1
	bZ = bE
	goto g
f:
	cD = *I(p.Add(a, v(u(c))+60))
	cE = *I(p.Add(a, v(u(c))+72))
	aN = aM + cE + -1
	aO = 78
	aP = base.I32_div_u_s(aN, aO)
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cD+aP<<2)), 0, 4)))
	d = cF + (aN-aP*aO)*52
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if ag == 0 {
		goto I
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 8, 4)))
	m.T0[cH].(func(*base.Module, i, i))(m, ag, d)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
I:
	cJ = *I(p.Add(a, u(d)))
	switch cJ + 1000 {
	case 0:
		goto J
	case 1, 6, 9:
		e = k
		f = l
		goto a
	default:
	case 5:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	}
	Fn17802(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	goto q
a:
	bD = *I(p.Add(a, v(u(c))+76))
	if bD != 0 {
		aL = af
		k = e
		aM = bD
		l = f
		goto p
	}
	goto H
c:
	*I(p.Add(a, v(u(c))+76)) = 0
	bw = (al - W) >> 2
	if u(bw) < 3 {
		bA = bw
		goto N
	}
	bx = W
O:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	Fn9018(m, dJ, 4056)
	a = m.M
	dK = *I(p.Add(a, v(u(c))+60))
	am = dK + 4
	*I(p.Add(a, v(u(c))+60)) = am
	dL = *I(p.Add(a, v(u(c))+64))
	by = 2
	bz = (dL - am) >> (uint(by) % 32)
	if u(by) < u(bz) {
		bx = am
		goto O
	}
	bA = bz
N:
	bB = 1
	switch bA + -1 {
	case 0:
		bC = 39
		goto l
	case 1:
		goto P
	default:
		e = N
		f = bB
		goto a
	}
Q:
	dH = *I(p.Add(a, v(u(c))+60))
	dI = *I(p.Add(a, v(u(c))+64))
	W = dH
	al = dI
	goto c
R:
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ee
	ck = 48
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+ck)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+ck)), 0, 1))) = b(du)
	bu = *I(p.Add(a, v(u(d))+40))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 12, 4)))
	m.T0[dw].(func(*base.Module, i, i, i))(m, bu, 1, d)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto d
	}
	bv = *I(p.Add(a, v(u(c))+40))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 12, 4)))
	m.T0[dz].(func(*base.Module, i, i, i))(m, bv, 0, c)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto d
	}
	Fn18100(m, c+56, c)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto d
	}
	U = *I(p.Add(a, v(u(c))+28))
	if U == 0 {
		goto S
	}
	*I(p.Add(a, v(u(c))+32)) = U
	dF = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, U, dF-U)
	a = m.M
S:
	V = *I(p.Add(a, v(u(c))+16))
	if V == 0 {
		e = k
		f = l
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = V
	dG = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, V, dG-V)
	a = m.M
	e = k
	f = l
	goto a
T:
	w = c + 56
	do = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	dq = *I(p.Add(a, v(u(w))+16))
	bq = -1
	br = dp + dq + bq
	bs = 78
	bt = base.I32_div_u_s(br, bs)
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(do+bt<<2)), 0, 4)))
	Fn17799(m, dr+(br-bt*bs)*52)
	a = m.M
	ds = *I(p.Add(a, v(u(w))+20))
	*I(p.Add(a, v(u(w))+20)) = ds + bq
	dt = Fn18107(m, w, 1)
	a = m.M
	e = k
	f = l
	goto a
L:
	t = c + 56
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	dj = *I(p.Add(a, v(u(t))+16))
	bm = -1
	bn = di + dj + bm
	bo = 78
	bp = base.I32_div_u_s(bn, bo)
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dh+bp<<2)), 0, 4)))
	Fn17799(m, dk+(bn-bp*bo)*52)
	a = m.M
	dl = *I(p.Add(a, v(u(t))+20))
	*I(p.Add(a, v(u(t))+20)) = dl + bm
	dm = Fn18107(m, t, 1)
	a = m.M
	e = k
	f = l
	goto a
M:
	bh = 8
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(d+bh)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bh)), 0, 8))) = eb
	ec = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = ec
	*I(p.Add(a, v(u(c))+16)) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	bi = *I(p.Add(a, v(u(d))+16))
	bj = *I(p.Add(a, v(u(d))+20))
	dc = base.I32_div_s(bj-bi, i(12))
	Fn17800(m, c+16, bi, bj, dc)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+28)) = 0
	*I(p.Add(a, v(u(c))+36)) = 0
	bk = *I(p.Add(a, v(u(d))+28))
	bl = *I(p.Add(a, v(u(d))+32))
	Fn17801(m, c+28, bk, bl, (bl-bk)>>3)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto U
	}
	goto R
K:
	Fn18102(m, c+56, d)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	s = c + 56
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	c8 = *I(p.Add(a, v(u(s))+16))
	bd = -1
	be = c7 + c8 + bd
	bf = 78
	bg = base.I32_div_u_s(be, bf)
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c6+bg<<2)), 0, 4)))
	Fn17799(m, c9+(be-bg*bf)*52)
	a = m.M
	da = *I(p.Add(a, v(u(s))+20))
	*I(p.Add(a, v(u(s))+20)) = da + bd
	db = Fn18107(m, s, 1)
	a = m.M
	e = k
	f = l
	goto a
J:
	if l4&32 == 0 {
		goto V
	}
	cK = *I(p.Add(a, v(u(d))+8))
	if cK == l1 {
		o = c + 56
		cL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
		cM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
		cN = *I(p.Add(a, v(u(o))+16))
		aQ = -1
		aR = cM + cN + aQ
		aS = 78
		aT = base.I32_div_u_s(aR, aS)
		cO = *I(p.Add(a, base.MemoryEA(m, v(u(cL+aT<<2)), 0, 4)))
		Fn17799(m, cO+(aR-aT*aS)*52)
		a = m.M
		cP = *I(p.Add(a, v(u(o))+20))
		*I(p.Add(a, v(u(o))+20)) = cP + aQ
		cQ = Fn18107(m, o, 1)
		a = m.M
		e = k
		f = l
		goto a
	}
V:
	aU = *I(p.Add(a, v(u(d))+8))
	if l4&4096 == 0 {
		aV = aU
		goto W
	}
	if aU != l2 {
		goto T
	}
	aV = l2
W:
	cR = *I(p.Add(a, v(u(d))+4))
	ah = aV - cR
	if ah < k {
		goto X
	}
	aW = ah
Y:
	if l&1 != 0 {
		goto Z
	}
	ai = ah
aa:
	if ai != N {
		goto ab
	}
	aX = *I(p.Add(a, v(u(c))+64))
	q = *I(p.Add(a, v(u(c))+60))
	if aX != q {
		goto ac
	}
	W = q
	al = q
	goto c
ab:
	a8 = 1
	r = c + 56
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	c1 = *I(p.Add(a, v(u(r))+16))
	a9 = -1
	ba = c0 + c1 + a9
	bb = 78
	bc = base.I32_div_u_s(ba, bb)
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+bc<<2)), 0, 4)))
	Fn17799(m, c2+(ba-bc*bb)*52)
	a = m.M
	c3 = *I(p.Add(a, v(u(r))+20))
	*I(p.Add(a, v(u(r))+20)) = c3 + a9
	c4 = Fn18107(m, r, a8)
	a = m.M
	e = ai
	f = a8
	goto a
X:
	aW = k
	goto Y
Z:
	ai = aW
	goto aa
ac:
	aj = *I(p.Add(a, v(u(c))+72))
	O = 78
	aY = base.I32_div_u_s(aj, O)
	aZ = 2
	a0 = q + aY<<(uint(aZ)%32)
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a1 = 52
	a2 = cS + (aj-aY*O)*a1
	cT = *I(p.Add(a, v(u(c))+76))
	a3 = cT + aj
	a4 = base.I32_div_u_s(a3, O)
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(q+a4<<(uint(aZ)%32))), 0, 4)))
	a5 = cU + (a3-a4*O)*a1
	if a2 == a5 {
		W = q
		al = aX
		goto c
	}
	A = a0
	n = a2
ad:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if P == 0 {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4))) = P
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	Fn9018(m, P, cV-P)
	a = m.M
ae:
	Q = *I(p.Add(a, v(u(n))+16))
	if Q == 0 {
		goto af
	}
	*I(p.Add(a, v(u(n))+20)) = Q
	cW = *I(p.Add(a, v(u(n))+24))
	Fn9018(m, Q, cW-Q)
	a = m.M
af:
	a6 = n + 52
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if a6-cX != 4056 {
		a7 = A
		ak = a6
		goto ag
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	a7 = A + 4
	ak = cY
ag:
	if ak == a5 {
		goto Q
	}
	A = a7
	n = ak
	goto ad
U:
	df = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if R == 0 {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = R
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn9018(m, R, dg-R)
	a = m.M
ah:
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	goto b
d:
	dC = i(m.ExcTag)
	ef = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if S == 0 {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = S
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Fn9018(m, S, dD-S)
	a = m.M
ai:
	T = *I(p.Add(a, v(u(c))+16))
	if T == 0 {
		goto aj
	}
	*I(p.Add(a, v(u(c))+20)) = T
	dE = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, T, dE-T)
	a = m.M
aj:
	{
		m.ExcTag = u(dC)
		m.ExcVals[0] = v(ef)
		m.ExcPending = 1
	}
	goto b
l:
	*I(p.Add(a, v(u(c))+72)) = bC
	e = N
	f = bB
	goto a
P:
	bC = 78
	goto l
y:
	bG = c + 76
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	X = 78
	bH = base.I32_div_u_s(ao, X)
	bI = 2
	bJ = x + bH<<(uint(bI)%32)
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	bK = 52
	bL = dO + (ao-bH*X)*bK
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	bM = dP + ao
	bN = base.I32_div_u_s(bM, X)
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(x+bN<<(uint(bI)%32))), 0, 4)))
	bO = dQ + (bM-bN*X)*bK
	if bL == bO {
		Y = bF
		D = x
		ar = bG
		goto j
	}
	ap = bL
	C = bJ
ak:
	Fn17799(m, ap)
	a = m.M
	bP = ap + 52
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bP-dR != 4056 {
		aq = bP
		bQ = C
		goto al
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aq = dS
	bQ = C + 4
al:
	if aq != bO {
		ap = aq
		C = bQ
		goto ak
	}
	dT = *I(p.Add(a, v(u(g))+4))
	dU = *I(p.Add(a, v(u(g))+8))
	Y = dU
	D = dT
	ar = bG
	goto j
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = bX
	goto C
B:
	bX = 78
	goto k
r:
	b1 = c + 76
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aa = 78
	b2 = base.I32_div_u_s(av, aa)
	b3 = 2
	b4 = y + b2<<(uint(b3)%32)
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	b5 = 52
	b6 = dZ + (av-b2*aa)*b5
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	b7 = d0 + av
	b8 = base.I32_div_u_s(b7, aa)
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(y+b8<<(uint(b3)%32))), 0, 4)))
	b9 = d1 + (b7-b8*aa)*b5
	if b6 == b9 {
		ab = b0
		F = y
		ay = b1
		goto h
	}
	aw = b6
	E = b4
am:
	Fn17799(m, aw)
	a = m.M
	ca = aw + 52
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ca-d2 != 4056 {
		ax = ca
		cb = E
		goto an
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ax = d3
	cb = E + 4
an:
	if ax != b9 {
		aw = ax
		E = cb
		goto am
	}
	d4 = *I(p.Add(a, v(u(h))+4))
	d5 = *I(p.Add(a, v(u(h))+8))
	ab = d5
	F = d4
	ay = b1
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = ci
	goto v
u:
	ci = 78
	goto i
}
func Fn18303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, c, e, W, d, X, Y, Z, aa, ab, ac, ad, ae, f, l, af i
	var t, ag, ah, g, ai, aj, w, ak, al, n, am, an, x, ao, ap, y i
	var aq, ar, as, at, z, au, av, aw, ax, ay, az, A, o, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, h, q, aN, aO, r, C i
	var aP, aQ, aR, aS, aT, aU, D, aV, aW, aX, E, aY, aZ, F, a0, a1 i
	var a2, a3, G, a4, H, K, a5, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, L, bi, bj, N, bk, bl, O, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, P, bw, bx, Q, by, bz, R, bA, T, bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ i
	var bK, s, U, bL, bM, bN j
	_, _, _, _, _, _, _, _ = at, aS, aW, aY, a6, bn, bG, bI
	V = m.G0
	c = V - 256
	m.G0 = c
	e = Fn9646(m, c+24, 9359917)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = Fn12430(m, c+112, e, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ac {
		goto f
	}
	ad = *I(p.Add(a, u(e)))
	ae = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
f:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(f)
	*I(p.Add(a, v(u(c))+104)) = f
	l = 15060140
	*I(p.Add(a, v(u(c))+100)) = l
	s = 0
	*J(p.Add(a, v(u(c))+92)) = s
	*B(p.Add(a, v(u(c))+88)) = b(f)
	*I(p.Add(a, v(u(c))+84)) = f
	*I(p.Add(a, v(u(c))+80)) = l
	*J(p.Add(a, v(u(c))+72)) = s
	*B(p.Add(a, v(u(c))+68)) = b(f)
	*I(p.Add(a, v(u(c))+64)) = f
	*I(p.Add(a, v(u(c))+60)) = l
	*J(p.Add(a, v(u(c))+52)) = s
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 144, 4)))
	g = m.T0[ah].(func(*base.Module, i, i) i)(m, t, c+92)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	aj = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 144, 4)))
	n = m.T0[al].(func(*base.Module, i, i) i)(m, w, c+72)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	an = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 144, 4)))
	y = m.T0[ap].(func(*base.Module, i, i) i)(m, x, c+52)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	ar = Fn11009(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	au = *I(p.Add(a, k[26]))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i, i) i)(m, z, au, ar)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto g
	}
	az = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(az+384)), 0, 4)))
	U = 0
	*J(p.Add(a, v(u(c))+29)) = U
	o = 0
	*I(p.Add(a, v(u(c))+48)) = o
	*B(p.Add(a, v(u(c))+44)) = b(o)
	*I(p.Add(a, v(u(c))+40)) = o
	*J(p.Add(a, v(u(c))+24)) = U
	*I(p.Add(a, v(u(c))+32)) = -2147483648
	aA = Fn11009(m, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn11009(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15237(m, A, c+24, aA, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn11009(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn11009(m, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn11009(m, y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn15189(m, A, c+24, aF, aH, aJ)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = aL & 2055
	q = 0
h:
	if h == 0 {
		goto c
	}
	if h&1 == 0 {
		goto i
	}
	Fn15195(m, c+12, d+4, c+255)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(c))+16))
	r = i(*S(p.Add(a, v(u(c))+23)))
	if r < 0 {
		goto j
	}
	C = r
k:
	if -1 < r {
		goto l
	}
	aP = *I(p.Add(a, v(u(c))+12))
	aQ = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	aR = 44
	*B(p.Add(a, v(u(c))+12)) = b(aR)
	aS = Fn9639(m, d, c+12, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
m:
	aU = *I(p.Add(a, k[27]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aU+q<<2)), 0, 4)))
	aV = Fn9478(m, D)
	a = m.M
	aW = Fn9639(m, d, D, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	E = 1
	h = i(u(h) >> (uint(E) % 32))
	q = q + E
	goto h
e:
	Y = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Z {
		goto n
	}
	aa = *I(p.Add(a, u(e)))
	ab = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
b:
	return 0
o:
	bp = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bp {
		goto p
	}
	bq = *I(p.Add(a, v(u(c))+12))
	br = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bq, br&2147483647)
	a = m.M
p:
	bs = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < bs {
		goto q
	}
	bt = *I(p.Add(a, v(u(c))+24))
	bu = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
q:
	bv = i(*B(p.Add(a, v(u(c))+68)))
	if bv != 1 {
		goto r
	}
	P = 0
	*I(p.Add(a, v(u(c))+64)) = P
	*B(p.Add(a, v(u(c))+68)) = b(P)
	bw = *I(p.Add(a, v(u(c))+52))
	Fn9058(m, bw)
	a = m.M
r:
	bx = i(*B(p.Add(a, v(u(c))+88)))
	if bx != 1 {
		goto s
	}
	Q = 0
	*I(p.Add(a, v(u(c))+84)) = Q
	*B(p.Add(a, v(u(c))+88)) = b(Q)
	by = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, by)
	a = m.M
s:
	bz = i(*B(p.Add(a, v(u(c))+108)))
	if bz != 1 {
		goto t
	}
	R = 0
	*I(p.Add(a, v(u(c))+104)) = R
	*B(p.Add(a, v(u(c))+108)) = b(R)
	bA = *I(p.Add(a, v(u(c))+92))
	Fn9058(m, bA)
	a = m.M
t:
	T = *I(p.Add(a, k[28]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = T
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(T+-12)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+bB)), 0, 4))) = bC
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < bD {
		goto u
	}
	bE = *I(p.Add(a, v(u(d))+36))
	bF = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
u:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	bG = Fn8423(m, d+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = Fn8075(m, d+56)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	m.G0 = c + 256
	return l1
a:
	bg = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if bh != 1 {
		goto v
	}
	L = 0
	*I(p.Add(a, v(u(c))+64)) = L
	*B(p.Add(a, v(u(c))+68)) = b(L)
	bi = *I(p.Add(a, v(u(c))+52))
	Fn9058(m, bi)
	a = m.M
v:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))))
	if bj != 1 {
		goto w
	}
	N = 0
	*I(p.Add(a, v(u(c))+84)) = N
	*B(p.Add(a, v(u(c))+88)) = b(N)
	bk = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, bk)
	a = m.M
w:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))))
	if bl != 1 {
		goto x
	}
	O = 0
	*I(p.Add(a, v(u(c))+104)) = O
	*B(p.Add(a, v(u(c))+108)) = b(O)
	bm = *I(p.Add(a, v(u(c))+92))
	Fn9058(m, bm)
	a = m.M
x:
	bn = Fn15421(m, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto b
c:
	F = d + 4
	Fn15195(m, c+24, F, c+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(*S(p.Add(a, v(u(c))+35)))
	a2 = *I(p.Add(a, v(u(c))+24))
	Fn15195(m, c+12, F, c+255)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	if a1 < 0 {
		goto y
	}
	G = c + 24
z:
	a4 = *I(p.Add(a, v(u(c))+16))
	H = i(*S(p.Add(a, v(u(c))+23)))
	if H < 0 {
		goto A
	}
	K = H
B:
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a6 = Fn28756(m, l1, G, K, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto C
	}
	goto o
g:
	aY = Fn9639(m, d, 97661, 6)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
j:
	C = aO
	goto k
d:
	bc = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < bd {
		goto D
	}
	be = *I(p.Add(a, v(u(c))+24))
	bf = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, be, bf&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
C:
	a8 = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < a9 {
		goto E
	}
	ba = *I(p.Add(a, v(u(c))+12))
	bb = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto d
y:
	G = a2
	goto z
A:
	K = a4
	goto B
}
func Fn25302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ah, d, ai, C, x, D, aj, ak, n, E, al, am, an, o, F, ao i
	var q, k, ap, aq, G, ar, c, as, at, K, au, av, aw, ax, ay, az i
	var aA, aB, aC, y, aD, aE, aF, aG, aH, aI, aJ, aK, aL, L, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, N, aZ, l, a0, e i
	var a1, O, P, a2, Q, R, S, r, a3, T, a4, U, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, z, be, bf, s, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, V, bs, bt, bu, t, W, bv, bw, bx, by, bz i
	var f, bA, bB, bC, w, bD, bE, bF, bG, bH, X, bI, bJ, bK, bL, Y i
	var bM, bN, bO, bP, g, bQ, bR, bS, Z, bT, aa, ab, ac, ad, bU, ae i
	var af, ag i
	var bV, bW, bX, bY, bZ, b0, b1, A, b2, b3, b4 j
	_, _ = bE, bR
	ah = m.G0
	d = ah - 48
	m.G0 = d
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	C = i(u(ai) >> 1)
	*I(p.Add(a, v(u(l3))+8)) = C
	*I(p.Add(a, v(u(l3))+4)) = C
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x == D {
		goto g
	}
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = x
	E = 0
h:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ak<<2+i(u(n)>>6)&67108860)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+n&255<<2)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 109, 1))))
	o = E + an
	F = n + 1
	if D != F {
		n = F
		E = o
		goto h
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = x
	k = 0
i:
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, v(u(l0))+20))
	G = 2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap+aq<<(uint(G)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ar+q&255<<(uint(G)%32))), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 280, 4)))
	K = m.T0[at].(func(*base.Module, i) i)(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 116, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 1 {
		y = 0
		goto j
	}
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 280, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = aB
j:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if aD&4 == 0 {
		goto k
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 116, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 3 {
		goto e
	}
k:
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 116, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	L = *I(p.Add(a, u(c)))
	if aK != 1 {
		goto l
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 288, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = aN
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = z
	g = z
b:
	bQ = i(*B(p.Add(a, v(u(c))+109)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 109, 1))) = b(bQ)
	bR = Fn12335(m, l3, d+44)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	bT = *I(p.Add(a, v(u(l0))+4))
	aa = Z - bT
	if u(o) <= u(k) {
		goto n
	}
	ad = k ^ -1 - l4 + aa
o:
	bU = *I(p.Add(a, v(u(d))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+ad<<2)), 0, 4))) = bU
	ae = 1
	af = q + ae
	if af != Z {
		q = af
		k = k + ae
		goto i
	}
g:
	ag = 0
p:
	m.G0 = d + 48
	return ag
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = c
	g = c
	goto b
q:
	bL = *I(p.Add(a, v(u(d))+20))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	if Y == 0 {
		goto r
	}
	bM = *I(p.Add(a, v(u(d))+8))
	m.T0[Y].(func(*base.Module, i))(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto s
	}
r:
	bP = *I(p.Add(a, v(u(d))+44))
	g = bP
	goto b
c:
	ag = 1
	goto p
d:
	be = *I(p.Add(a, u(c)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 176, 4)))
	s = m.T0[bf].(func(*base.Module, i) i)(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if s == 0 {
		goto t
	}
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 116, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 3 {
		goto f
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 228, 4)))
	if bm == 0 {
		goto f
	}
	bn = *I(p.Add(a, u(c)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 752, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i) i)(m, c, s)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	t = bp
u:
	b2 = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 8))) = b2
	W = 64
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+W)), 0, 1))) = b(bv)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = t
	bw = *I(p.Add(a, u(c)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 116, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(d))+44))
	if by != 13 {
		goto v
	}
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 132, 8))) = b3
	bA = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, v(u(f))+112)) = bA
v:
	if y == 0 {
		g = f
		goto b
	}
	if c == f {
		g = f
		goto b
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4))) = bB
	g = f
	goto b
l:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 2 {
		goto d
	}
	aS = *I(p.Add(a, u(c)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 672, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 44 {
		goto d
	}
	if l5 == 0 {
		goto w
	}
	aW = i(*B(p.Add(a, v(u(c))+111)))
	if aW&8 == 0 {
		goto d
	}
w:
	aX = *I(p.Add(a, u(c)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 176, 4)))
	N = m.T0[aY].(func(*base.Module, i) i)(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	l = Fn9798(m, 264)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if l == 0 {
		goto x
	}
	e = Fn12000(m, l, l1, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9916812
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 1))) = b(O)
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8)))
	*J(p.Add(a, v(u(e))+160)) = bV
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8)))
	*J(p.Add(a, v(u(e))+168)) = bW
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8)))
	*J(p.Add(a, v(u(e))+176)) = bX
	P = 204
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+P)), 0, 4))) = a2
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 188, 8))) = bY
	Q = 196
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+Q)), 0, 8))) = bZ
	R = 208
	S = e + R
	r = O
y:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+R+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S+r)), 0, 4))) = a3
	T = r + 4
	if T != 36 {
		r = T
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 204, 4))) = S
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 1))) = b(a4)
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 8))) = b0
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 256, 8))) = b1
x:
	U = Fn9798(m, 212)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	a6 = Fn13131(m, U, N)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = A
	a8 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 2))) = h(a8)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = A
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = a9
	*I(p.Add(a, v(u(d))+4)) = a6
	ba = Fn12334(m, d+8, d+4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto c
	}
	bc = Fn11997(m, l, d+8, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto c
	}
	z = l
	goto m
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = c
	bC = i(*B(p.Add(a, v(u(c))+111)))
	if bC&16 == 0 {
		g = c
		goto b
	}
	*I(p.Add(a, v(u(d))+20)) = 10755784
	*I(p.Add(a, v(u(d))+16)) = 14772
	w = Fn9012(m, 12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = l0
	*I(p.Add(a, v(u(w))+4)) = c
	*I(p.Add(a, u(w))) = l1
	*I(p.Add(a, v(u(d))+8)) = w
	bE = Fn26530(m, l1, c, d+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto z
	}
	goto q
f:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	V = Fn9693(m, 212, br, 9685386)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	bt = Fn13131(m, V, s)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	t = bt
	goto u
z:
	bG = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	if X == 0 {
		goto A
	}
	bI = *I(p.Add(a, v(u(d))+8))
	m.T0[X].(func(*base.Module, i))(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto B
	}
A:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
B:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ab = k - o
	if u(ab) < u(aa-(o+l4)) {
		goto C
	}
	ac = k
D:
	ad = ac
	goto o
C:
	ac = ab
	goto D
}
func Fn27336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, c, al, am, an, r, ao, F, ap, aq, ar, as, at, au, G, s i
	var av, K, aw, ax, ay, az, aA, L, aB, aC, aD, aE, t, aF, aG, aH i
	var aI, aJ, N, aK, O, aL, w, x, aM, aN, aO, aP, o, y, aQ, n i
	var aR, aS, P, Q, R, q, T, aT, V, aU, W, z, aV, aW, h, aX i
	var f, aY, X, aZ, a0, a1, a2, Y, a3, a4, a5, g, a6, a7, a8, a9 i
	var ba, bb, bc, Z, bd, be, bf, bg, bh, bi, bj, aa, A, bk, bl, bm i
	var bn, ab, C, bo, bp, bq, br, D, bs, bt, bu, ac, bv, bw, bx, by i
	var bz, bA, bB, bC, bD, ad, bE, bF, e, bG, E, bH, l, bI, bJ, bK i
	var bL, bM, ae, bN, bO, af, bP, bQ, bR, bS, bT, bU, ag, bV, bW, bX i
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, d, cc i
	var cd, ah, ce, cf, ai i
	var cg, ch, ci, aj, cj, ck, cl, cm j
	_, _, _, _, _, _ = by, bA, b4, b7, cc, ce
	ak = m.G0
	c = ak - 112
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 1088, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if an == 0 {
		goto m
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 480, 4)))
	if ao != 0 {
		goto n
	}
m:
	F = 0
	Fn52178(m, 1046, F, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	ai = 1
o:
	m.G0 = c + 112
	return ai
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 0
	*I(p.Add(a, v(u(c))+104)) = l1
	aq = *I(p.Add(a, v(u(l1))+64))
	if aq == 0 {
		G = r
		goto p
	}
	ar = *I(p.Add(a, v(u(r))+12))
	as = Fn46334(m, l1, ar, 2, c+108)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	if as != 0 {
		ah = 1
		goto q
	}
	au = *I(p.Add(a, v(u(l0))+16))
	G = au
p:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+56)) = s
	base.MemoryFill(m, c+60, i(0), i(40))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*I(p.Add(a, v(u(c))+100)) = av
	*I(p.Add(a, v(u(s))+184)) = c + 56
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i) i)(m, K, 305464, aw)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto r
	}
	L = 0
	Fn52178(m, 1465, L, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
s:
	d = 1
b:
	cc = Fn46843(m, c+56)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto d
	}
	ah = d
q:
	ce = Fn46335(m, c+104)
	a = m.M
	cf = m.ExcPending
	if cf == 0 {
		ai = ah
		goto o
	}
d:
	return 0
i:
	b9 = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < b9 {
		d = f
		goto b
	}
	ca = *I(p.Add(a, v(u(c))+20))
	cb = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
	d = f
	goto b
f:
	b6 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = Fn46335(m, c+104)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto d
	}
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto d
a:
	b3 = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = Fn46843(m, c+56)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto f
	}
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto f
r:
	aC = i(*B(p.Add(a, k[29])))
	if aC != 0 {
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if aE == 1 {
		goto g
	}
	t = Fn9646(m, c+20, 9359917)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 824, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aH {
		goto t
	}
	aI = *I(p.Add(a, u(t)))
	aJ = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
t:
	if aG&32768 != 0 {
		goto g
	}
	N = 0
	Fn52178(m, 1419, N, N)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto s
g:
	O = *I(p.Add(a, v(u(l1))+1024))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	w = 0
	*I(p.Add(a, v(u(O))+16)) = w
	x = 1
	aM = *I(p.Add(a, v(u(l0))+16))
	aN = Fn15133(m, l1, 134217728, aM, w, x, w)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 4))) = aL
	if aN != 0 {
		d = x
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+16))
	y = 0
	aQ = m.G0
	n = aQ - 16
	m.G0 = n
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = aR
	aS = *I(p.Add(a, v(u(l1))+1712))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = aS
	P = *I(p.Add(a, v(u(l1))+52))
	if P == y {
		z = y
		goto j
	}
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 648, 2))))
	R = Q + -1
	q = P
u:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 192, 4)))
	if aT != Q+7 {
		goto h
	}
	V = *I(p.Add(a, v(u(T))+188))
	aU = Fn9463(m, V, o+655, R)
	a = m.M
	if aU != 0 {
		goto h
	}
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(V+R)), 0, 8)))
	ch = *J(p.Add(a, v(u(n))+8))
	if cg != ch {
		goto h
	}
	z = q
j:
	m.G0 = n + 16
	if z == 0 {
		goto v
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	*I(p.Add(a, v(u(c))+16)) = aV
	Fn52178(m, 1361, 0, c+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = x
	goto b
v:
	*I(p.Add(a, v(u(c))+52)) = 0
	h = Fn27335(m, l1, o, c+52)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = 1
	if h == 0 {
		d = f
		goto b
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 32, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 194, 1))))
	if aZ&16 == 0 {
		goto w
	}
	a0 = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	a2 = *I(p.Add(a, k[30]))
	if a2 < a0 {
		goto x
	}
	Y = 17821000
y:
	a3 = *I(p.Add(a, v(u(X))+8))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Y+a3<<2)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	g = Fn9646(m, c+40, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn21390(m, c+20, 1510296, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto z
	}
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bQ {
		goto A
	}
	bR = *I(p.Add(a, u(g)))
	bS = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
A:
	bT = *I(p.Add(a, v(u(c))+20))
	bU = i(*S(p.Add(a, v(u(c))+31)))
	*I(p.Add(a, u(c))) = 830222
	if bU < 0 {
		goto B
	}
	ag = c + 20
C:
	*I(p.Add(a, v(u(c))+4)) = ag
	Fn52178(m, 3658, 0, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto k
	}
	bW = *I(p.Add(a, v(u(l1))+64))
	if bW == 0 {
		goto i
	}
	bX = *I(p.Add(a, v(u(c))+52))
	Fn15036(m, bX, 9)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto k
	}
	goto i
D:
	z = y
	goto j
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if W != 0 {
		q = W
		goto u
	}
	goto D
w:
	bc = *I(p.Add(a, v(u(l1))+1024))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 1088, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	bf = Fn27333(m, l1, bd, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto E
	}
	bh = *I(p.Add(a, v(u(l1))+64))
	if bh == 0 {
		d = f
		goto b
	}
	bi = *I(p.Add(a, v(u(c))+52))
	Fn15036(m, bi, 9)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	d = f
	goto b
x:
	Y = a1
	goto y
z:
	a8 = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a9 {
		goto F
	}
	ba = *I(p.Add(a, u(g)))
	bb = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto a
E:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 216, 4)))
	if aa != 0 {
		ab = aa
		goto l
	}
	A = Fn28261(m, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, v(u(h))+216)) = A
	if A != 0 {
		ab = A
		goto l
	}
	bl = *I(p.Add(a, v(u(l1))+64))
	if bl == 0 {
		d = f
		goto b
	}
	bm = *I(p.Add(a, v(u(c))+52))
	Fn15036(m, bm, 9)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = f
	goto b
l:
	C = 0
	*B(p.Add(a, v(u(c))+36)) = b(C)
	*I(p.Add(a, v(u(c))+32)) = C
	*J(p.Add(a, v(u(c))+20)) = 0
	bo = *I(p.Add(a, k[31]))
	*I(p.Add(a, v(u(c))+28)) = bo
	*B(p.Add(a, v(u(c))+40)) = b(C)
	bp = *I(p.Add(a, v(u(l1))+1024))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 524, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 156, 4)))
	D = Fn28264(m, ab, l1, c+20, i(u(br&2)>>1), c+40)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	bt = *I(p.Add(a, v(u(l0))+16))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 12, 4)))
	ac = 1
	bv = i(*B(p.Add(a, v(u(c))+40)))
	bw = Fn27337(m, l1, bu, h, c+20, D^ac, (D|bv^-1)&ac)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	if D|bw != 1 {
		goto G
	}
	by = Fn28317(m, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	bA = Fn28314(m, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	l = 1
e:
	bI = *I(p.Add(a, v(u(l1))+64))
	if bI == 0 {
		goto H
	}
	bJ = *I(p.Add(a, v(u(c))+52))
	Fn15036(m, bJ, 9)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
H:
	bO = i(*B(p.Add(a, v(u(c))+36)))
	if bO != 1 {
		d = l
		goto b
	}
	af = 0
	*I(p.Add(a, v(u(c))+32)) = af
	*B(p.Add(a, v(u(c))+36)) = b(af)
	bP = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, bP)
	a = m.M
	d = l
	goto b
c:
	bL = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if bM != 1 {
		goto I
	}
	ae = 0
	*I(p.Add(a, v(u(c))+32)) = ae
	*B(p.Add(a, v(u(c))+36)) = b(ae)
	bN = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, bN)
	a = m.M
I:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto a
G:
	bC = Fn28316(m, l1, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	ad = 1
	if bC != 0 {
		l = ad
		goto e
	}
	bE = Fn28312(m, l1, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	if bE != 0 {
		l = ad
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if !(2 <= u(bG+-3)) {
		l = 0
		goto e
	}
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = aj
	E = 0
	*I(p.Add(a, v(u(e))+588)) = E
	*B(p.Add(a, v(u(e))+76)) = b(E)
	*I(p.Add(a, v(u(e))+72)) = 1
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = bH
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = aj
	l = E
	goto e
B:
	ag = bT
	goto C
k:
	bZ = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < b0 {
		goto J
	}
	b1 = *I(p.Add(a, v(u(c))+20))
	b2 = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
}
func Fn28112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, c, f, aJ, aK, E, r, F, aL, aM, G, H, s, aa, J, aN i
	var ab, aO, ac, ad, aP, aQ, aR, aS, aT, aU, aV, K, L, t, ae, N i
	var aW, af, aX, ag, ah, aY, aZ, a0, a1, a2, O, g, d, P, w, ai i
	var a3, Q, a4, a5, e, R, S, aj, ak, T, h, U, n, al, am, an i
	var ao, x, y, ap, aq, a6, ar, a7, a8, a9, ba, bb, bc, bd, be, as i
	var bf, V, at, au, W, l, X, o, av, aw, ax, ay, z, A, az, aA i
	var bg, aB, bh, bi, bj, bk, bl, bm, bn, bo, bp, C, bq, br, bs, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, aC i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var bZ, b0, b1, b2, b3, b4, aD, b5, q, b6, aE, b7, aF, b8, aG, b9 i
	var Y, Z, aH, ca, cb, cc, cd, ce, D i
	var cf j
	aI = m.G0
	c = aI - 336
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 524, 4)))
	if aJ == l3 {
		Z = f
		goto h
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	E = *I(p.Add(a, v(u(f))+364))
	r = *I(p.Add(a, u(l3)))
	if E == r {
		goto i
	}
	F = *I(p.Add(a, v(u(f))+300))
	if 80412 < u(F) {
		goto m
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 52, 4)))
	G = 3009
	H = 0
	s = -40
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[4]))), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[5]))), 0, 4)))
	if G < J {
		goto j
	}
	if aa+J <= G {
		goto j
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	ab = 2
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+(G-J)<<(uint(ab)%32)+H<<(uint(ab)%32))), 0, 4)))
	ad = aO
o:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aR = *I(p.Add(a, v(u(f))+196))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+196)), 0, 4))) = 80413
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = E
	*I(p.Add(a, v(u(c))+184)) = r
	*I(p.Add(a, v(u(c))+180)) = aS
	*I(p.Add(a, v(u(c))+176)) = aR
	m.T0[aQ].(func(*base.Module, i, i, i, i))(m, l0, 3009, ad, c+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
k:
	D = 1
d:
	m.G0 = c + 336
	return D
h:
	aH = 0
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if ca != 1 {
		D = aH
		goto d
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	if cb != 0 {
		D = aH
		goto d
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 196, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = cd
	*I(p.Add(a, u(c))) = cc
	Fn52178(m, 1886, 0, c)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	goto k
i:
	if r == 0 {
		Y = f
		goto p
	}
	O = 0
	g = O
	d = aK
	P = O
	w = O
q:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))) = b(ai)
	*I(p.Add(a, v(u(c))+248)) = 80
	*I(p.Add(a, v(u(c))+240)) = ai
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+244)) = a3
	Q = *I(p.Add(a, u(l2)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 364, 4)))
	*I(p.Add(a, v(u(c))+236)) = c + 256
	if u(a4) <= u(g) {
		goto r
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(a5+P)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if aj != 0 {
		goto s
	}
	ar = 0
t:
	if ar == 0 {
		goto u
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a9 = *I(p.Add(a, v(u(Q))+196))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = R
	*I(p.Add(a, v(u(c))+124)) = g
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, v(u(c))+116)) = ba
	*I(p.Add(a, v(u(c))+112)) = a9
	m.T0[a8].(func(*base.Module, i, i, i, i))(m, l0, 0, 1402118, c+112)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
u:
	bc = *I(p.Add(a, u(e)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 216, 4)))
	m.T0[bd].(func(*base.Module, i, i))(m, e, c+236)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	as = Fn11009(m, c+236)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	if at+-1 != 0 {
		goto v
	}
	aB = 0
w:
	if aB == 0 {
		goto x
	}
	bh = *I(p.Add(a, u(d)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	bj = *I(p.Add(a, u(l2)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 196, 4)))
	bl = Fn11009(m, c+236)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4))) = bl
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = V
	*I(p.Add(a, v(u(c))+92)) = g
	*I(p.Add(a, v(u(c))+88)) = bh
	*I(p.Add(a, v(u(c))+84)) = bi
	*I(p.Add(a, v(u(c))+80)) = bk
	m.T0[bo].(func(*base.Module, i, i, i, i))(m, l0, 1728, 1176658, c+80)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	q = 1
e:
	b6 = i(*B(p.Add(a, v(u(c))+252)))
	if b6 != 1 {
		goto y
	}
	aE = 0
	*I(p.Add(a, v(u(c))+248)) = aE
	*B(p.Add(a, v(u(c))+252)) = b(aE)
	b7 = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, b7)
	a = m.M
y:
	aF = g + 1
	b8 = *I(p.Add(a, u(l3)))
	if u(aF) < u(b8) {
		g = aF
		d = d + 24
		P = P + 4
		w = q
		goto q
	}
	aG = 1
	if q&aG != 0 {
		D = aG
		goto d
	}
	b9 = *I(p.Add(a, u(l2)))
	Y = b9
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 524, 4))) = l3
	Z = Y
	goto h
m:
	if F != 80413 {
		goto i
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 52, 4)))
	K = 1805
	L = 0
	t = -40
z:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[4]))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[5]))), 0, 4)))
	if K < N {
		goto l
	}
	if ae+N <= K {
		goto l
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	af = 2
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+(K-N)<<(uint(af)%32)+L<<(uint(af)%32))), 0, 4)))
	ah = aX
A:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	a0 = *I(p.Add(a, v(u(f))+196))
	a1 = *I(p.Add(a, v(u(f))+204))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = E
	*I(p.Add(a, v(u(c))+216)) = r
	*I(p.Add(a, v(u(c))+212)) = a1
	*I(p.Add(a, v(u(c))+208)) = a0
	m.T0[aZ].(func(*base.Module, i, i, i, i))(m, l0, 1805, ah, c+208)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	goto k
B:
	ad = 433701
	goto o
j:
	ac = s + 4
	if ac != 0 {
		H = aa + H
		s = ac
		goto n
	}
	goto B
b:
	return 0
C:
	ah = 433701
	goto A
l:
	ag = t + 4
	if ag != 0 {
		L = ae + L
		t = ag
		goto z
	}
	goto C
a:
	b3 = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))))
	if b4 != 1 {
		goto D
	}
	aD = 0
	*I(p.Add(a, v(u(c))+248)) = aD
	*B(p.Add(a, v(u(c))+252)) = b(aD)
	b5 = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, b5)
	a = m.M
D:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto b
r:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	bY = *I(p.Add(a, v(u(Q))+196))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4))) = b1
	*I(p.Add(a, v(u(c))+156)) = g
	*I(p.Add(a, v(u(c))+152)) = b0
	*I(p.Add(a, v(u(c))+148)) = bZ
	*I(p.Add(a, v(u(c))+144)) = bY
	m.T0[bX].(func(*base.Module, i, i, i, i))(m, l0, 1728, 1305602, c+144)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
s:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if ak != 0 {
		goto E
	}
	ap = S
	aq = 0
F:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	ar = aq - a6
	goto t
E:
	T = R + 1
	h = S
	U = aj + -1
	n = ak
G:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if n&255 != al {
		x = h
		y = n
		goto f
	}
	if al == 0 {
		x = h
		y = n
		goto f
	}
	if U == 0 {
		x = h
		y = n
		goto f
	}
	am = 1
	an = h + am
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if ao != 0 {
		T = T + am
		h = an
		U = U + -1
		n = ao
		goto G
	}
	x = an
	y = 0
f:
	ap = x
	aq = y & 255
	goto F
x:
	C = d + 16
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bq == 0 {
		q = w
		goto e
	}
	br = *I(p.Add(a, u(e)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 316, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto H
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	bx = *I(p.Add(a, u(l2)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 196, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	bA = *I(p.Add(a, u(d)))
	bB = *I(p.Add(a, u(C)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = bB
	*I(p.Add(a, v(u(c))+60)) = g
	*I(p.Add(a, v(u(c))+56)) = bA
	*I(p.Add(a, v(u(c))+52)) = bz
	*I(p.Add(a, v(u(c))+48)) = by
	m.T0[bw].(func(*base.Module, i, i, i, i))(m, l0, 1728, 1134776, c+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
v:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if au != 0 {
		goto I
	}
	az = V
	aA = 0
J:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	aB = aA - bg
	goto w
I:
	W = as + 1
	l = V
	X = at + -2
	o = au
K:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if o&255 != av {
		z = l
		A = o
		goto g
	}
	if av == 0 {
		z = l
		A = o
		goto g
	}
	if X == 0 {
		z = l
		A = o
		goto g
	}
	aw = 1
	ax = l + aw
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if ay != 0 {
		W = W + aw
		l = ax
		X = X + -1
		o = ay
		goto K
	}
	z = ax
	A = 0
g:
	az = z
	aA = A & 255
	goto J
H:
	bD = *I(p.Add(a, u(C)))
	if bD == 0 {
		q = w
		goto e
	}
	bE = *I(p.Add(a, u(e)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 308, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, e)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 16, 4)))
	aC = *I(p.Add(a, u(C)))
	bJ = Fn9471(m, bI, aC)
	a = m.M
	if bJ == 0 {
		q = w
		goto e
	}
	bK = *I(p.Add(a, u(d)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	bM = *I(p.Add(a, u(l2)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 196, 4)))
	bO = *I(p.Add(a, u(e)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 308, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = bU
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = aC
	*I(p.Add(a, v(u(c))+28)) = g
	*I(p.Add(a, v(u(c))+24)) = bK
	*I(p.Add(a, v(u(c))+20)) = bL
	*I(p.Add(a, v(u(c))+16)) = bN
	m.T0[bT].(func(*base.Module, i, i, i, i))(m, l0, 1728, 1397650, c+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn28292(m *base.Module, l0 int32) int32 {
	a := m.M
	var aF, c, ac, aG, d, aH, aI, q, ad, aJ, r, ae, aK, s, af, l i
	var ag, t, ah, w, aL, x, y, aM, z, A, aN, aO, aP, aQ, aR, aS i
	var aT, e, aU, aV, C, ai, aW, D, aj, aX, E, ak, n, al, F, am i
	var G, aY, H, K, aZ, L, N, a0, a1, a2, a3, a4, a5, a6, a7, an i
	var O, ao, a8, ap, aq, a9, h, ba, g, bb, bc, bd, be, bf, ar, as i
	var bg, at, P, au, av, aw, bh, ax, Q, ay, R, az, bi, bj, bk, bl i
	var bm, f, bn, bo, S, aA, bp, T, aB, bq, U, aC, o, aD, V, aE i
	var W, br, X, Y, bs, Z, aa, bt, bu, bv, bw, bx, by, bz, ab i
	var bA, bB, bC, bD, bE j
	_, _, _, _, _, _, _, _, _ = aN, aQ, a2, a5, bj, bl, bt, bw, by
	aF = m.G0
	c = aF - 80
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if aG == 1946493950 {
		goto h
	}
	d = Fn9626(m, c+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = 0
	ad = Fn64572(m, aI, 65536, q, q)
	a = m.M
	if ad == q {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 1
i:
	aJ = *I(p.Add(a, u(d)))
	r = 0
	ae = Fn64572(m, aJ, 2, r, r)
	a = m.M
	if ae == r {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 10523
j:
	aK = *I(p.Add(a, u(d)))
	s = 0
	af = Fn64572(m, aK, 128, s, s)
	a = m.M
	if af == s {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 700
k:
	l = 26
l:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[32]))), 0, 1))))
	if ag == 47 {
		goto c
	}
	if ag == 92 {
		goto c
	}
	t = -1
	ah = l + t
	if ah != t {
		l = ah
		goto l
	}
	w = t
m:
	aL = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, aL, 64, x, x)
	a = m.M
	if y == x {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 25 - w
	*I(p.Add(a, u(y))) = w + 513255
n:
	aM = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, aM, 256, z, z)
	a = m.M
	if A == z {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 7
	*I(p.Add(a, u(A))) = 225211
o:
	aN = Fn9627(m, d, 10523, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto p
	}
	bl = Fn9629(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
d:
	f = Fn9626(m, c+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = 0
	aA = Fn64572(m, bo, 65536, S, S)
	a = m.M
	if aA == S {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 1
q:
	bp = *I(p.Add(a, u(f)))
	T = 0
	aB = Fn64572(m, bp, 2, T, T)
	a = m.M
	if aB == T {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 10525
r:
	bq = *I(p.Add(a, u(f)))
	U = 0
	aC = Fn64572(m, bq, 128, U, U)
	a = m.M
	if aC == U {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = 732
s:
	o = 26
t:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[32]))), 0, 1))))
	if aD == 47 {
		goto e
	}
	if aD == 92 {
		goto e
	}
	V = -1
	aE = o + V
	if aE != V {
		o = aE
		goto t
	}
	W = V
u:
	br = *I(p.Add(a, u(f)))
	X = 0
	Y = Fn64572(m, br, 64, X, X)
	a = m.M
	if Y == X {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 25 - W
	*I(p.Add(a, u(Y))) = W + 513255
v:
	bs = *I(p.Add(a, u(f)))
	Z = 0
	aa = Fn64572(m, bs, 256, Z, Z)
	a = m.M
	if aa == Z {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 7
	*I(p.Add(a, u(aa))) = 225211
w:
	bt = Fn9627(m, f, 10525, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto x
	}
	by = Fn9629(m, f)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ab = 1
f:
	m.G0 = c + 80
	return ab
h:
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 17821620, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 1))))
	if aS == aT {
		goto y
	}
	e = Fn9626(m, c+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = 0
	ai = Fn64572(m, aV, 65536, C, C)
	a = m.M
	if ai == C {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1
z:
	aW = *I(p.Add(a, u(e)))
	D = 0
	aj = Fn64572(m, aW, 2, D, D)
	a = m.M
	if aj == D {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 10524
A:
	aX = *I(p.Add(a, u(e)))
	E = 0
	ak = Fn64572(m, aX, 128, E, E)
	a = m.M
	if ak == E {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 710
B:
	n = 26
C:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[32]))), 0, 1))))
	if al == 47 {
		goto g
	}
	if al == 92 {
		goto g
	}
	F = -1
	am = n + F
	if am != F {
		n = am
		goto C
	}
	G = F
D:
	aY = *I(p.Add(a, u(e)))
	H = 0
	K = Fn64572(m, aY, 64, H, H)
	a = m.M
	if K == H {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 25 - G
	*I(p.Add(a, u(K))) = G + 513255
E:
	aZ = *I(p.Add(a, u(e)))
	L = 0
	N = Fn64572(m, aZ, 256, L, L)
	a = m.M
	if N == L {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 7
	*I(p.Add(a, u(N))) = 225211
F:
	a0 = *I(p.Add(a, v(u(l0))+536))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a1
	a2 = Fn9627(m, e, 10524, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto G
	}
	bj = Fn9629(m, e)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		goto d
	}
a:
	return 0
c:
	w = l
	goto m
p:
	aP = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = Fn9629(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
y:
	a7 = *I(p.Add(a, v(u(l0))+528))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 1))) = b(O)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = 0
	ao = 18399584
	*I(p.Add(a, v(u(c))+40)) = ao
	*I(p.Add(a, v(u(c))+36)) = ao
	*I(p.Add(a, v(u(c))+32)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = O
	*I(p.Add(a, v(u(c))+64)) = 4192
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 18365608, 4)))
	ap = base.I32_div_u_s(a8, i(3))
	*I(p.Add(a, v(u(c))+48)) = ap
	*I(p.Add(a, v(u(c))+44)) = ap
	aq = Fn26061(m, c+4, c+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	h = an
H:
	if u(an+a7*84) <= u(h) {
		goto I
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	g = ba
J:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if u(g) < u(bb) {
		goto K
	}
	h = h + 84
	goto H
g:
	G = n
	goto D
G:
	a4 = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn9629(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto a
L:
	av = *I(p.Add(a, v(u(c))+32))
	if av == 0 {
		goto M
	}
	aw = 0
	*I(p.Add(a, v(u(c))+32)) = aw
	bh = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+44)) = bh
	*I(p.Add(a, v(u(c))+56)) = aw
	ax = 18399584
	*I(p.Add(a, v(u(c))+40)) = ax
	*I(p.Add(a, v(u(c))+36)) = ax
	Q = av
N:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, Q)
	a = m.M
	if ay != 0 {
		Q = ay
		goto N
	}
M:
	if bd != 0 {
		goto d
	}
	R = 0
	az = *I(p.Add(a, v(u(l0))+520))
	if az == R {
		ab = R
		goto f
	}
	bi = *I(p.Add(a, v(u(l0))+536))
	base.MemoryFill(m, bi, i(0), az)
	ab = R
	goto f
b:
	bf = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if ar == 0 {
		goto O
	}
	as = 0
	*I(p.Add(a, v(u(c))+32)) = as
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	*I(p.Add(a, v(u(c))+44)) = bg
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = as
	at = 18399584
	*I(p.Add(a, v(u(c))+40)) = at
	*I(p.Add(a, v(u(c))+36)) = at
	P = ar
P:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, P)
	a = m.M
	if au != 0 {
		P = au
		goto P
	}
O:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
I:
	bd = Fn28434(m, aq, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	goto L
K:
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if bC == 0 {
		goto Q
	}
	Fn28293(m, c+72, aq, g, g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
Q:
	g = g + 8
	goto J
e:
	W = o
	goto u
x:
	bv = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = Fn9629(m, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
}
func Fn28408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, b, aI, aJ, aK, aL, aM, aN, P, k, aO, aP, Q, R, aQ, aR i
	var aS, S, T, aT, U, V, q, r, aU, aV, s, aW, f, W, c, aX i
	var X, Y, aY, aZ, Z, a0, aa, ab, A, a1, a2, a3, a4, a5, a6, t i
	var ac, w, a7, ad, ae, d, a8, af, a9, ba, bb, ag, ah, B, bc, bd i
	var be, bf, bg, bh, bi, ai, aj, C, D, bj, ak, al, bk, bl, am, an i
	var ao, bm, bn, bo, bp, bq, E, ap, br, aq, bs, bt, ar, bu, as, bv i
	var bw, bx, at, by, bz, au, l, bA, av, bB, bC, n, F, bD, bE, bF i
	var aw, bG, G, x, ax, ay, az, bH, bI, bJ, bK, H, K, y, aA, L i
	var g, bL, bM, bN, bO, aB, o, bP, aC, bQ, bR, bS, bT, bU, bV, bW i
	var N, e, O, z, h i
	var aD, aE, bX, aF, bY, aG, bZ, b0, b1 j
	_, _, _, _, _ = aW, a1, a4, bc, bf
	aH = m.G0
	b = aH - 80
	m.G0 = b
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1464, 4)))
	if aI != 0 {
		goto j
	}
	aJ = *I(p.Add(a, v(u(l0))+1104))
	aK = Fn52318(m, l0+1104, aJ, l1, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	h = base.B2i32(aK != 0)
d:
	m.G0 = b + 80
	return h
j:
	aM = Fn28405(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM != 0 {
		h = 1
		goto d
	}
	P = 1
	k = l0 + 920
	aO = Fn52085(m, k, P)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		h = P
		goto d
	}
	Q = 1
	R = 0
	aQ = Fn52084(m, k, Q, 0, R, R)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ != 0 {
		h = Q
		goto d
	}
	aS = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, v(u(l0))+4))
	if S < 0 {
		goto k
	}
	T = S
l:
	aT = *I(p.Add(a, v(u(l0))+1460))
	U = (T + 1) * aT
	V = *I(p.Add(a, v(u(l0))+912))
	if u(V) < u(U) {
		goto m
	}
	q = V
n:
	r = Fn52206(m, q, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if r == 0 {
		h = 1
		goto d
	}
	aV = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	aW = base.B2i32(s < 0)
	if s < 0 {
		goto o
	}
	f = s
p:
	if f != 0 {
		goto q
	}
	z = 1
e:
	Fn9058(m, r)
	a = m.M
	h = z
	goto d
b:
	return 0
k:
	T = aS
	goto l
m:
	q = U
	goto n
q:
	W = 1
	c = *I(p.Add(a, v(u(l0))+1460))
	if u(q) < u((f+W)*c) {
		z = W
		goto e
	}
	aX = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+1400))
	Y = *I(p.Add(a, v(u(l0))+1396))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 0
	aY = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 17901620, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = aZ
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(X)<<32 | base.I64_extend_i32_u(Y)
	Z = b + 56
	Fn14595(m, Z, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto r
	}
	if s < 0 {
		goto s
	}
	t = l0 + 8
t:
	base.MemoryFill(m, b, i(0), i(40))
	*I(p.Add(a, u(b))) = c
	ac = q - c
	w = r + ac
	a7 = base.I32_div_u_s(ac, f)
	ad = base.I32_div_u_s(a7, c)
	ae = ad * c
	d = t
u:
	*I(p.Add(a, v(u(b))+44)) = d
	if d == t+f*56 {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = base.I64_extend_i32_u(ad)
	a8 = base.I32_div_s(d-t, i(56))
	af = r + a8*ae
	*I(p.Add(a, v(u(d))+16)) = af
	*I(p.Add(a, v(u(d))+20)) = af + ae
	a9 = Fn28409(m, k, d, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto h
	}
	Fn14600(m, Z, b+44)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto w
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	ai = *I(p.Add(a, v(u(b))+56))
	aj = (bi-ai)>>2 + -1
	if aj == 0 {
		goto f
	}
	C = ai
	D = aj
x:
	bj = *I(p.Add(a, v(u(b))+52))
	ak = 2
	al = D << (uint(ak) % 32)
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(C+al)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	am = D + -1
	an = i(u(am) >> 1)
	ao = an << (uint(ak) % 32)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(C+ao)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	bo = *I(p.Add(a, v(u(b))+48))
	bp = m.T0[bo].(func(*base.Module, i, i, i) i)(m, bj, bl, bn)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if 0 < bp {
		goto f
	}
	E = *I(p.Add(a, v(u(b))+56))
	ap = E + ao
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = E + al
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(ap))) = bs
	*I(p.Add(a, u(aq))) = br
	if 1 < u(am) {
		C = E
		D = an
		goto x
	}
f:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	d = bt + 56
	goto u
o:
	f = aV
	goto p
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if O == 0 {
		z = e
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = O
	Fn9058(m, O)
	a = m.M
	z = e
	goto e
h:
	e = 1
	goto c
a:
	bW = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if N == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = N
	Fn9058(m, N)
	a = m.M
y:
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto b
r:
	aa = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	if aa != 0 {
		m.ExcPending = 1
		goto a
	}
	ab = i(aD)
	m.G0 = b
	A = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 10832400
	*I(p.Add(a, u(A))) = 0
	a1 = Fn9026(m, ab)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if a3 != 1 {
		goto z
	}
	a4 = Fn9042(m, ab)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = 1
	goto c
z:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
s:
	t = aX
	goto t
v:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = bu
	as = ar
A:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if 4 < u(bv-as) {
		goto B
	}
C:
	bw = *I(p.Add(a, v(u(b))+44))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	at = bx
D:
	by = m.T0[l1].(func(*base.Module, i, i, i) i)(m, at, 1, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	au = 1
	if by != 0 {
		e = au
		goto c
	}
	l = *I(p.Add(a, v(u(b))+44))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	av = bA + c
	*I(p.Add(a, u(l))) = av
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	aF = bX + -1
	*J(p.Add(a, v(u(l))+40)) = aF
	if aF != 0 {
		at = av
		goto D
	}
	bB = Fn28409(m, k, l, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	switch bB + 1 {
	case 0:
		e = au
		goto c
	case 1:
		goto E
	default:
		goto C
	}
w:
	ag = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	if ag != 0 {
		m.ExcPending = 1
		goto a
	}
	ah = i(aE)
	m.G0 = b
	B = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4))) = 10832400
	*I(p.Add(a, u(B))) = 1
	bc = Fn9026(m, ah)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	if be != 1 {
		goto F
	}
	bf = Fn9042(m, ah)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
F:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
E:
	e = 0
	goto c
B:
	n = *I(p.Add(a, v(u(b))+44))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = F + c
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 8)))
	aG = bY + -1
	*J(p.Add(a, v(u(n))+40)) = aG
	if aG == 0 {
		goto G
	}
	Fn28410(m, b+48)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	o = F
g:
	bP = *I(p.Add(a, v(u(b))+56))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = aC
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bR = m.T0[Y].(func(*base.Module, i, i, i) i)(m, X, o, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto H
	}
	bT = m.T0[l1].(func(*base.Module, i, i, i) i)(m, o, 1, l2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto h
	}
H:
	bV = *I(p.Add(a, v(u(b))+56))
	as = bV
	goto A
G:
	if c == 0 {
		goto I
	}
	base.MemoryCopy(m, w, F, c)
I:
	bE = Fn28409(m, k, n, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aw = 1
	switch bE + aw {
	case 0:
		e = aw
		goto c
	case 1:
		goto J
	default:
	}
	Fn28410(m, b+48)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	o = w
	goto g
J:
	G = *I(p.Add(a, v(u(b))+60))
	x = *I(p.Add(a, v(u(b))+56))
	ax = G - x
	if ax != 4 {
		goto K
	}
	ay = G + -4
	*I(p.Add(a, v(u(b))+60)) = ay
	H = x
	K = ay
L:
	if H == K {
		o = w
		goto g
	}
	y = *I(p.Add(a, v(u(b))+44))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	L = H
M:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if bL != aA {
		goto N
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	*I(p.Add(a, v(u(g))+20)) = bM
O:
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 8)))
	*J(p.Add(a, v(u(g))+48)) = bZ + b0
P:
	o = w
	goto g
K:
	az = -4
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(x+ax+az)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = bH
	*I(p.Add(a, v(u(b))+60)) = G + az
	Fn28410(m, b+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, v(u(b))+60))
	bK = *I(p.Add(a, v(u(b))+56))
	H = bK
	K = bJ
	goto L
i:
	*I(p.Add(a, v(u(g))+16)) = aA
	goto O
N:
	bN = *I(p.Add(a, v(u(g))+16))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	if bN == bO {
		goto i
	}
	aB = L + 4
	if aB == K {
		goto P
	}
	L = aB
	goto M
	goto i
}
func Fn29354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, T, e, f, aP, g, U, y, V, q, r, s, z, W, aQ i
	var X, aR, aS, aT, aU, aV, Y, aW, aX, Z, aY, E, F, G, aa, aZ i
	var K, L, N, ab, ac, a0, a1, t, ad, k, O, ae, af, ag, a2, a3 i
	var P, a4, a5, ah, ai, aj, a6, a7, ak, a8, al, a9, ba, A, bb, am i
	var bc, bd, be, bf, n, bg, bh, bi, bj, C, bk, an, bl, bm, ao, l i
	var Q, ap, aq, ar, bn, bo, R, bp, bq, as, at, br, bs, au, bt, av i
	var bu, bv, aw, bw, ax, bx, by, bz, bA, w, bB, bC, bD, ay, bE, bF i
	var az, bG, bH, bI, bJ, bK, bL, bM, bN, x, bO, aA, bP, bQ, bR, bS i
	var bT, aB, bU, bV, bW, bX, bY, bZ, b0, aC, b1, b2, aD, b3, b4, aE i
	var b5, b6, aF, b7, o i
	var aG, aH, aI, S, aJ, b8, aK, aL, aM, aN, b9, ca, cb, cc d
	var cd, ce, cf, cg, ch, ci j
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
	b8 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b8, aK)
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
		y = 1
		goto c
	}
b:
	U = 1
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b9, ca) != 0 {
		y = U
		goto c
	}
	cb = *D(p.Add(a, v(u(e))+8))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cb, cc) != 0 {
		y = U
		goto c
	}
	y = 0
c:
	m.G0 = g + 16
	if y != 0 {
		o = 1
		goto a
	}
	V = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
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
	t = 0
	*I(p.Add(a, v(u(c))+340)) = t
	*I(p.Add(a, v(u(c))+336)) = t
	*I(p.Add(a, v(u(c))+332)) = t
	ad = c + 360
	k = c + 340
	O = c + 336
	ae = c + 332
	af = c + 348
	ag = c + 344
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a2 + (t-a3)*P
	a4 = *I(p.Add(a, u(ad)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a4 + (t-a5)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, u(ae)))
	if aj == a6 {
		goto f
	}
	a7 = Fn29994(m, ac, aj+-24, l1+P, f, s)
	a = m.M
	if a7 == 0 {
		goto f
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
	bf = Fn29994(m, 0-ac, be+-24, e, f, s)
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
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = cd
	an = z + 8
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = ce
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
		goto g
	}
	bs = Fn29994(m, ab, at+-24, l2+R, e, s)
	a = m.M
	if bs == 0 {
		goto g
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
f:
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
		goto h
	}
	bz = *I(p.Add(a, v(u(c))+236))
	bA = Fn29994(m, 0-ab, bz+-24, f, e, s)
	a = m.M
	if bA != 0 {
		goto h
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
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
	cf = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cf
	cg = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cg
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bF = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aQ
	bG = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bG
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ch
	bH = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bH
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = ci
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bJ = *I(p.Add(a, u(r)))
	bK = Fn30234(m, c+248, c+144, c, z, s, r)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto x
	}
	bM = *I(p.Add(a, u(r)))
	bN = *I(p.Add(a, v(u(r))+4))
	x = bM + (bI - bJ)
y:
	if x == bN {
		goto z
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bO + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
d:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	switch bT + -3 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
e:
	x = x + 144
	goto y
g:
	bv = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bv
	goto v
h:
	b4 = *I(p.Add(a, v(u(c))+340))
	aE = -24
	*I(p.Add(a, v(u(c))+340)) = b4 + aE
	b5 = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+348))
	aF = 1
	*I(p.Add(a, v(u(c))+348)) = b6 + aF
	Fn30283(m, c+316, aF)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = b7 + 1
	goto s
x:
	return 0
z:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 9, 1))))
	if bZ != 0 {
		goto u
	}
	b0 = *I(p.Add(a, v(u(c))+236))
	aC = -24
	*I(p.Add(a, v(u(c))+236)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+244))
	aD = 1
	*I(p.Add(a, v(u(c))+244)) = b2 + aD
	Fn30283(m, c+212, aD)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = b3 + 1
	goto w
A:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 9, 1))) = b(bS)
	goto d
B:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bP+-58)&255) {
		goto d
	}
	bQ = 50
	*B(p.Add(a, u(aA))) = b(bQ)
	goto d
C:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 9, 1))) = b(bX)
	goto e
D:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 247 < u((bU+-58)&255) {
		goto e
	}
	bV = 50
	*B(p.Add(a, u(aB))) = b(bV)
	goto e
}
func Fn37075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bf, c, O, ah, g, k, bg, l, ai, A, bh, bi, C, aj, bj, P i
	var bk, n, t, E, bl, ak, Q, R, al, bm, S, T, U, am, an, bn i
	var bo, V, ao, o, W, ap, aq, ar, bp, bq, w, br, bs, X, as, at i
	var bt, bu, bv, au, Y, bw, av, bx, F, by, aw, bz, bA, bB, bC, G i
	var bD, bE, bF, bG, bH, ax, bI, bJ, ay, q, Z, az, aA, aB, bK, bL i
	var x, bM, bN, aa, aC, aD, bO, bP, bQ, aE, ab, bR, aF, bS, aG, bT i
	var aH, bU, bV, bW, bX, bY, bZ, b0, r, b1, b2, b3, b4, b5, b6, y i
	var z, b7, b8, b9, f, ca, aI, cb, cc, cd, ce, cf, ac, aJ, cg, K i
	var ch, aK, aL, ci, cj, aM, aN, aO, ck, cl, aP, aQ, ad, L, e, aR i
	var ae, cm, cn, aS, aT, co, cp, N, aU, aV, cq, aW, cr, aX, cs, af i
	var ct, aY, cu, aZ, cv, cw, a0, cx, cy, a1, cz, s i
	var a2, a3, a4, ag, a5, cA, a6, a7, a8, a9, cB, cC, cD, cE d
	var cF, cG, cH, cI, ba, cJ, cK, cL, bb, bc, bd, cM, be j
	_, _, _ = ca, ce, ch
	bf = m.G0
	c = bf - 400
	m.G0 = c
	O = 1
	ah = 24
	g = l1 + ah
	k = l2 + ah
	bg = m.G0
	l = bg - 16
	m.G0 = l
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(l))) = a4
	if base.F64_lt(base.F64_sub(a3, a2), d(6.283185307179586)) == 0 {
		goto d
	}
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	a5 = base.F64_sub(ag, a4)
	if base.F64_lt(a5, d(6.283185307179586)) == 0 {
		goto d
	}
	cA = Fn29993(m, l+8, l)
	a = m.M
	a6 = *D(p.Add(a, v(u(l))+8))
	a7 = base.F64_add(cA, a6)
	if base.F64_gt(a7, a3) == 0 {
		goto d
	}
	a8 = base.F64_add(a5, base.F64_add(a7, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(a8, ag)), d(3.141592653589793)) != 0 {
		goto j
	}
	a9 = a8
k:
	if base.F64_lt(a9, a6) != 0 {
		A = 1
		goto e
	}
d:
	ai = 1
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(cB, cC) != 0 {
		A = ai
		goto e
	}
	cD = *D(p.Add(a, v(u(g))+16))
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8)))
	if base.F64_gt(cD, cE) != 0 {
		A = ai
		goto e
	}
	A = 0
e:
	m.G0 = l + 16
	if A != 0 {
		s = O
		goto a
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if bh&1 != 0 {
		s = O
		goto a
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if bi&1 != 0 {
		s = O
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, v(u(l1))+16))
	if -1 < aj {
		goto l
	}
	P = C + 4
m:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	ak = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = R
	*I(p.Add(a, v(u(c))+392)) = Q
	al = *I(p.Add(a, v(u(l2))+16))
	if -1 < al {
		goto n
	}
	S = C + 4
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = U
	*I(p.Add(a, v(u(c))+384)) = T
	am = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, u(l1)))
	bn = *I(p.Add(a, v(u(l1))+72))
	*I(p.Add(a, v(u(c))+380)) = bn
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	*I(p.Add(a, v(u(c))+376)) = bo
	V = 0
	*I(p.Add(a, v(u(c))+372)) = V
	*I(p.Add(a, v(u(c))+368)) = V
	*I(p.Add(a, v(u(c))+364)) = V
	ao = c + 392
	o = c + 372
	W = c + 368
	ap = c + 364
	aq = c + 380
	ar = c + 376
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bq = *I(p.Add(a, v(u(l1))+72))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = bp + bq*w
	br = *I(p.Add(a, u(ao)))
	bs = *I(p.Add(a, v(u(l1))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = br + bs*w + w
	X = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = X + w
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = X
	as = X
p:
	at = *I(p.Add(a, u(o)))
	bt = *I(p.Add(a, u(ap)))
	if at == bt {
		au = as
		goto q
	}
	bu = Fn32925(m, an, at, l1+w, k, t)
	a = m.M
	if bu != 0 {
		goto r
	}
	bv = *I(p.Add(a, u(W)))
	au = bv
q:
	*I(p.Add(a, u(o))) = au
	F = 1
	*B(p.Add(a, v(u(c))+360)) = b(F)
	*I(p.Add(a, v(u(c))+356)) = R
	*I(p.Add(a, v(u(c))+352)) = Q
	by = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = by
	Fn30113(m, c+348, F)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = aw
	*I(p.Add(a, v(u(c))+368)) = aw + 24
	Fn30113(m, c+348, 1)
	a = m.M
s:
	bz = *I(p.Add(a, v(u(c))+368))
	bA = *I(p.Add(a, v(u(c))+364))
	if bz == bA {
		s = F
		goto a
	}
	bB = *I(p.Add(a, v(u(c))+372))
	bC = Fn32925(m, 0-an, bB, g, k, t)
	a = m.M
	if bC != 0 {
		s = F
		goto a
	}
	G = 0
	*B(p.Add(a, v(u(c))+312)) = b(G)
	bD = 1
	*B(p.Add(a, v(u(c))+308)) = b(bD)
	*I(p.Add(a, v(u(c))+304)) = R
	*I(p.Add(a, v(u(c))+300)) = Q
	bE = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bE
	bF = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bF
	bG = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bG
	bH = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bH
	*I(p.Add(a, v(u(c))+280)) = l1
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = cF
	ax = E + 8
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cG
	bI = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+276)) = bI
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+272)) = bJ
	*I(p.Add(a, v(u(c))+268)) = G
	*I(p.Add(a, v(u(c))+264)) = G
	*I(p.Add(a, v(u(c))+260)) = G
	ay = c + 384
	q = c + 268
	Z = c + 264
	az = c + 260
	aA = c + 276
	aB = c + 272
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bL = *I(p.Add(a, v(u(l2))+72))
	x = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bK + bL*x
	bM = *I(p.Add(a, u(ay)))
	bN = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = bM + bN*x + x
	aa = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = aa + x
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aa
	aC = aa
t:
	aD = *I(p.Add(a, u(q)))
	bO = *I(p.Add(a, u(az)))
	if aD == bO {
		aE = aC
		goto u
	}
	bP = Fn32925(m, am, aD, l2+x, g, t)
	a = m.M
	if bP != 0 {
		goto v
	}
	bQ = *I(p.Add(a, u(Z)))
	aE = bQ
u:
	*I(p.Add(a, u(q))) = aE
	aG = 1
	*B(p.Add(a, v(u(c))+256)) = b(aG)
	*I(p.Add(a, v(u(c))+252)) = U
	*I(p.Add(a, v(u(c))+248)) = T
	bT = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bT
	Fn30113(m, c+244, aG)
	a = m.M
	aH = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aH
	*I(p.Add(a, v(u(c))+264)) = aH + 24
	Fn30113(m, c+244, 1)
	a = m.M
w:
	bU = *I(p.Add(a, v(u(c))+264))
	bV = *I(p.Add(a, v(u(c))+260))
	if bU == bV {
		goto g
	}
	bW = *I(p.Add(a, v(u(c))+268))
	bX = Fn32925(m, 0-am, bW, k, g, t)
	a = m.M
	if bX != 0 {
		goto g
	}
	bY = *I(p.Add(a, v(u(l1))+12))
	bZ = *I(p.Add(a, v(u(l2))+12))
	if bY == bZ {
		goto x
	}
	b0 = *I(p.Add(a, v(u(c))+276))
	y = b0
b:
	z = 0
	*B(p.Add(a, v(u(c))+208)) = b(z)
	*B(p.Add(a, v(u(c))+204)) = b(z)
	*I(p.Add(a, v(u(c))+200)) = U
	*I(p.Add(a, v(u(c))+196)) = T
	b7 = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = b7
	b8 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = b8
	b9 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = b9
	*I(p.Add(a, v(u(c))+180)) = y
	*I(p.Add(a, v(u(c))+176)) = l2
	cH = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cH
	cI = *J(p.Add(a, u(ax)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cI
	f = c + 24
	ba = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = ba
	*J(p.Add(a, v(u(f))+8)) = ba
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 2))) = h(z)
	*I(p.Add(a, v(u(f))+32)) = -1
	*B(p.Add(a, v(u(f))+28)) = b(z)
	*I(p.Add(a, v(u(f))+24)) = z
	*I(p.Add(a, u(f))) = 10841392
	ca = Fn33658(m, c+64)
	a = m.M
	aI = -1
	*I(p.Add(a, v(u(c))+84)) = aI
	*I(p.Add(a, v(u(c))+68)) = ak
	*I(p.Add(a, v(u(c))+140)) = aI
	*I(p.Add(a, v(u(c))+124)) = ak
	cb = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+80)) = cb
	cJ = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = cJ
	cc = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+136)) = cc
	cK = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = cK
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	ce = Fn33655(m, c+280, c+176, f, E, t, n)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto y
	}
	ac = 16
	aJ = c + ac
	cg = m.G0
	K = cg - ac
	m.G0 = K
	Fn33633(m, K+8, n)
	a = m.M
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = cL
	ch = Fn33670(m, aJ, cd)
	a = m.M
	m.G0 = K + ac
	aK = c + 8
	aL = *I(p.Add(a, v(u(n))+4))
	ci = *I(p.Add(a, v(u(n))+16))
	cj = *I(p.Add(a, v(u(n))+20))
	aM = ci + cj
	aN = base.I32_div_u_s(aM, i(26))
	aO = aL + aN<<2
	ck = *I(p.Add(a, v(u(n))+8))
	if ck != aL {
		goto z
	}
	aP = 0
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4))) = aP
	*I(p.Add(a, u(aK))) = aO
	bb = *J(p.Add(a, v(u(c))+16))
	bc = 32
	bd = j(v(bb) >> (uint(bc) % 64))
	cM = *J(p.Add(a, v(u(c))+8))
	be = j(v(cM) >> (uint(bc) % 64))
	aQ = base.I32_wrap_i64(be)
	ad = base.I32_wrap_i64(bd)
	L = base.I32_wrap_i64(bb)
B:
	e = ad
	aR = ad + -3952
C:
	if e == aQ {
		goto h
	}
	ae = 0
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	if cm == cn {
		N = ae
		goto c
	}
	aS = *I(p.Add(a, v(u(e))+40))
	aT = *I(p.Add(a, v(u(e))+24))
	if aT != 4 {
		goto i
	}
	if aS != 1 {
		goto i
	}
	co = *I(p.Add(a, v(u(e))+96))
	aU = base.B2i32(co == 1)
D:
	if aU == 0 {
		goto h
	}
	aV = 152
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aW = aR + aV
	if cq != aW {
		e = e + aV
		aR = aW
		goto C
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	ad = cr
	L = L + 4
	goto B
a:
	m.G0 = c + 400
	return s
j:
	a9 = ag
	goto k
l:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	P = bj + aj*24
	goto m
n:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	S = bm + al*24
	goto o
r:
	Y = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = Y + 24
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bw + av
	*I(p.Add(a, u(W))) = Y
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bx + av
	as = Y
	goto p
E:
	s = 0
	goto a
v:
	ab = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = ab + 24
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aF = 1
	*I(p.Add(a, u(aA))) = bR + aF
	*I(p.Add(a, u(Z))) = ab
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	*I(p.Add(a, u(aB))) = bS + aF
	aC = ab
	goto t
g:
	cw = *I(p.Add(a, v(u(c))+372))
	a0 = 24
	*I(p.Add(a, v(u(c))+372)) = cw + a0
	cx = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = cx + a0
	cy = *I(p.Add(a, v(u(c))+380))
	a1 = 1
	*I(p.Add(a, v(u(c))+380)) = cy + a1
	Fn30113(m, c+348, a1)
	a = m.M
	cz = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = cz + 1
	goto s
f:
	ct = *I(p.Add(a, v(u(c))+268))
	aY = 24
	*I(p.Add(a, v(u(c))+268)) = ct + aY
	cu = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = cu + aY
	aZ = 1
	*I(p.Add(a, v(u(c))+276)) = af + aZ
	Fn30113(m, c+244, aZ)
	a = m.M
	cv = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = cv + 1
	goto w
x:
	r = *I(p.Add(a, v(u(c))+276))
	b1 = *I(p.Add(a, v(u(l1))+16))
	b2 = *I(p.Add(a, v(u(l2))+16))
	if b1 != b2 {
		y = r
		goto b
	}
	if bl&1 == 0 {
		y = r
		goto b
	}
	b3 = *I(p.Add(a, v(u(c))+272))
	b4 = *I(p.Add(a, v(u(c))+376))
	if b3 == b4+1 {
		af = r
		goto f
	}
	b5 = *I(p.Add(a, v(u(c))+380))
	if b5 != 0 {
		y = r
		goto b
	}
	b6 = *I(p.Add(a, v(u(l1))+84))
	if b6+-2 <= r {
		af = r
		goto f
	}
	y = r
	goto b
y:
	return 0
z:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aP = cl + (aM-aN*26)*152
	goto A
F:
	aX = base.B2i32(e != aQ) & base.B2i32(bd != be)
	*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))) = b(aX)
	if aX != 0 {
		goto E
	}
	cs = *I(p.Add(a, v(u(c))+276))
	af = cs
	goto f
h:
	goto F
c:
	aU = N
	goto D
i:
	if aT != 3 {
		N = ae
		goto c
	}
	if aS != 1 {
		N = ae
		goto c
	}
	cp = *I(p.Add(a, v(u(e))+96))
	N = base.B2i32(cp == 1)
	goto c
}
func Fn39199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, R, e, f, aO, g, S, w, T, l, r, s, x, aP, aQ i
	var U, aR, aS, aT, aU, aV, V, aW, aX, z, A, aY, aZ, W, X, a0 i
	var C, E, F, Y, Z, a1, a2, G, aa, h, H, ab, ac, ad, a3, a4 i
	var t, a5, a6, K, ae, af, a7, a8, a9, ag, L, ba, ah, bb, y, bc i
	var ai, bd, be, bf, bg, n, bh, bi, bj, bk, bl, aj, bm, bn, ak, k i
	var N, al, am, an, bo, bp, O, bq, br, ao, ap, aq, bs, bt, ar, bu i
	var as, bv, bw, at, bx, au, by, bz, bA, bB, P, bC, bD, bE, av, bF i
	var aw, ax, bG, bH, bI, bJ, bK, bL, bM, bN, o, bO, bP, bQ, bR, ay i
	var bS, bT, bU, bV, az, bW, bX, bY, bZ, aA, b0, b1, b2, b3, b4, aB i
	var b5, b6, aC, b7, b8, aD, b9, ca, aE, cb, q i
	var aF, aG, aH, Q, aI, cc, aJ, aK, aL, aM, cd, ce, cf, cg d
	var ch, ci, cj, ck, cl, cm j
	_ = bK
	aN = m.G0
	c = aN - 400
	m.G0 = c
	R = 24
	e = l1 + R
	f = l2 + R
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(Q, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	cc = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(cc, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, Q)), d(3.141592653589793)) != 0 {
		goto g
	}
	aM = aL
h:
	if base.F64_lt(aM, aJ) != 0 {
		w = 1
		goto d
	}
c:
	S = 1
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(cd, ce) != 0 {
		w = S
		goto d
	}
	cf = *D(p.Add(a, v(u(e))+8))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cf, cg) != 0 {
		w = S
		goto d
	}
	w = 0
d:
	m.G0 = g + 16
	if w != 0 {
		q = 1
		goto a
	}
	T = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	aP = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != T {
		goto i
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		q = T
		goto a
	}
i:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto j
	}
	V = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+V) < u(aX) {
		q = V
		goto a
	}
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = A
	*I(p.Add(a, v(u(c))+392)) = z
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l2))+12))
	W = aY + aZ*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto k
	}
	C = W + 4
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = F
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	a1 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a2
	G = 0
	*I(p.Add(a, v(u(c))+372)) = G
	*I(p.Add(a, v(u(c))+368)) = G
	*I(p.Add(a, v(u(c))+364)) = G
	aa = c + 392
	h = c + 372
	H = c + 368
	ab = c + 364
	ac = c + 380
	ad = c + 376
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a4 = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = a3 + a4*t
	a5 = *I(p.Add(a, u(aa)))
	a6 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a5 + a6*t + t
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = K + t
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	ae = K
m:
	af = *I(p.Add(a, u(h)))
	a7 = *I(p.Add(a, u(ab)))
	if af == a7 {
		ag = ae
		goto n
	}
	a8 = Fn29994(m, Z, af, l1+t, f, s)
	a = m.M
	if a8 != 0 {
		goto o
	}
	a9 = *I(p.Add(a, u(H)))
	ag = a9
n:
	*I(p.Add(a, u(h))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+360)) = b(y)
	*I(p.Add(a, v(u(c))+356)) = A
	*I(p.Add(a, v(u(c))+352)) = z
	bc = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = bc
	Fn30113(m, c+348, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ai
	*I(p.Add(a, v(u(c))+368)) = ai + 24
	Fn30113(m, c+348, 1)
	a = m.M
p:
	bd = *I(p.Add(a, v(u(c))+368))
	be = *I(p.Add(a, v(u(c))+364))
	if bd == be {
		q = y
		goto a
	}
	bf = *I(p.Add(a, v(u(c))+372))
	bg = Fn29994(m, 0-Z, bf, e, f, s)
	a = m.M
	if bg != 0 {
		q = y
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+312)) = b(n)
	bh = 1
	*B(p.Add(a, v(u(c))+308)) = b(bh)
	*I(p.Add(a, v(u(c))+304)) = A
	*I(p.Add(a, v(u(c))+300)) = z
	bi = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bi
	bj = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bj
	bk = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bk
	bl = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bl
	*I(p.Add(a, v(u(c))+280)) = l1
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = ch
	aj = x + 8
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = ci
	bm = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bm
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bn
	*I(p.Add(a, v(u(c))+268)) = n
	*I(p.Add(a, v(u(c))+264)) = n
	*I(p.Add(a, v(u(c))+260)) = n
	ak = c + 384
	k = c + 268
	N = c + 264
	al = c + 260
	am = c + 276
	an = c + 272
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bp = *I(p.Add(a, v(u(l2))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bo + (n-bp)*O
	bq = *I(p.Add(a, u(ak)))
	br = *I(p.Add(a, v(u(l2))+60))
	ao = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bq + (n-br)*O + ao
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + ao
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ap
q:
	aq = *I(p.Add(a, u(k)))
	bs = *I(p.Add(a, u(al)))
	if aq == bs {
		goto e
	}
	bt = Fn29994(m, Y, aq+-24, l2+O, e, s)
	a = m.M
	if bt == 0 {
		goto e
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(N))) = ar
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	as = 1
	*I(p.Add(a, u(am))) = bu + as
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bv + as
	goto q
a:
	m.G0 = c + 400
	return q
g:
	aM = Q
	goto h
k:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	C = a0 + X*24
	goto l
o:
	L = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = L + 24
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = ba + ah
	*I(p.Add(a, u(H))) = L
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = bb + ah
	ae = L
	goto m
r:
	q = 0
	goto a
s:
	at = 1
	*B(p.Add(a, v(u(c))+256)) = b(at)
	*I(p.Add(a, v(u(c))+252)) = E
	*I(p.Add(a, v(u(c))+248)) = F
	bx = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bx
	Fn30283(m, c+244, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = au
	*I(p.Add(a, v(u(c))+264)) = au + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	by = *I(p.Add(a, v(u(c))+264))
	bz = *I(p.Add(a, v(u(c))+260))
	if by == bz {
		goto f
	}
	bA = *I(p.Add(a, v(u(c))+268))
	bB = Fn29994(m, 0-Y, bA+-24, f, e, s)
	a = m.M
	if bB != 0 {
		goto f
	}
	P = 0
	*B(p.Add(a, v(u(c))+208)) = b(P)
	*B(p.Add(a, v(u(c))+204)) = b(P)
	*I(p.Add(a, v(u(c))+200)) = E
	*I(p.Add(a, v(u(c))+196)) = F
	bC = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bC
	bD = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bD
	bE = *I(p.Add(a, v(u(c))+264))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bE + av
	bF = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bF + av
	*I(p.Add(a, v(u(c))+176)) = l2
	cj = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cj
	ck = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = ck
	aw = Fn29977(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 160, 4))) = P
	ax = -1
	*I(p.Add(a, v(u(c))+60)) = ax
	*I(p.Add(a, v(u(c))+44)) = aR
	*I(p.Add(a, v(u(c))+124)) = ax
	*I(p.Add(a, v(u(c))+108)) = aQ
	bG = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+56)) = bG
	cl = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = cl
	bH = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+120)) = bH
	cm = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = cm
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bJ = *I(p.Add(a, u(r)))
	bK = Fn38925(m, c+280, c+176, aw, x, s, r)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto u
	}
	bM = *I(p.Add(a, u(r)))
	bN = *I(p.Add(a, v(u(r))+4))
	o = bM + (bI - bJ)
v:
	if o == bN {
		goto w
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o+32)), 0, 4)))
	switch bO + -1 {
	case 0, 2:
		goto x
	case 1:
		goto y
	case 3:
		goto z
	default:
	}
b:
	o = o + 168
	goto v
e:
	bw = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = bw
	goto s
f:
	b8 = *I(p.Add(a, v(u(c))+372))
	aD = 24
	*I(p.Add(a, v(u(c))+372)) = b8 + aD
	b9 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b9 + aD
	ca = *I(p.Add(a, v(u(c))+380))
	aE = 1
	*I(p.Add(a, v(u(c))+380)) = ca + aE
	Fn30113(m, c+348, aE)
	a = m.M
	cb = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = cb + 1
	goto p
u:
	return 0
w:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 9, 1))))
	if b3 != 0 {
		goto r
	}
	b4 = *I(p.Add(a, v(u(c))+268))
	aB = -24
	*I(p.Add(a, v(u(c))+268)) = b4 + aB
	b5 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = b5 + aB
	b6 = *I(p.Add(a, v(u(c))+276))
	aC = 1
	*I(p.Add(a, v(u(c))+276)) = b6 + aC
	Fn30283(m, c+244, aC)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b7 + 1
	goto t
x:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(o+88)), 0, 4)))
	if bZ != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 1, 1))))
	if 245 < u((b0+-58)&255) {
		goto b
	}
	b1 = 48
	*B(p.Add(a, v(u(aA))+1)) = b(b1)
	goto b
z:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 1, 1))))
	if 246 < u((bW+-58)&255) {
		goto A
	}
	bX = 49
	*B(p.Add(a, v(u(az))+1)) = b(bX)
A:
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))) = b(bY)
	goto b
y:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 4, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(o+104)), 0, 4)))
	ay = bQ + bR*44
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	bT = *I(p.Add(a, v(u(ay))+28))
	if bS != bT {
		goto b
	}
	bU = *I(p.Add(a, u(l)))
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))) = b(bV)
	goto b
}
func Fn39229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, R, e, f, aO, g, S, w, T, l, r, s, x, aP, aQ i
	var aR, aS, aT, aU, aV, aW, U, aX, aY, aZ, a0, V, z, A, a1, a2 i
	var W, X, a3, C, E, F, Y, Z, a4, a5, G, aa, h, H, ab, ac i
	var ad, a6, a7, t, a8, a9, K, ae, af, ba, bb, bc, ag, L, bd, ah i
	var be, y, bf, ai, bg, bh, bi, bj, n, bk, bl, bm, bn, bo, aj, bp i
	var bq, ak, k, N, al, am, an, br, bs, O, bt, bu, ao, ap, aq, bv i
	var bw, ar, bx, as, by, bz, at, bA, au, bB, bC, bD, bE, P, bF, bG i
	var bH, av, bI, aw, ax, bJ, bK, bL, bM, bN, bO, bP, bQ, o, bR, bS i
	var bT, bU, ay, bV, bW, bX, bY, az, bZ, b0, b1, b2, aA, b3, b4, b5 i
	var b6, b7, aB, b8, b9, aC, ca, cb, aD, cc, cd, aE, ce, q i
	var aF, aG, aH, Q, aI, cf, aJ, aK, aL, aM, cg, ch, ci, cj d
	var ck, cl, cm, cn, co, cp j
	_ = bN
	aN = m.G0
	c = aN - 400
	m.G0 = c
	R = 24
	e = l1 + R
	f = l2 + R
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(Q, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	cf = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(cf, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, Q)), d(3.141592653589793)) != 0 {
		goto g
	}
	aM = aL
h:
	if base.F64_lt(aM, aJ) != 0 {
		w = 1
		goto d
	}
c:
	S = 1
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(cg, ch) != 0 {
		w = S
		goto d
	}
	ci = *D(p.Add(a, v(u(e))+8))
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(ci, cj) != 0 {
		w = S
		goto d
	}
	w = 0
d:
	m.G0 = g + 16
	if w != 0 {
		q = 1
		goto a
	}
	T = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	aP = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != T {
		goto i
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		q = T
		goto a
	}
i:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto j
	}
	U = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+U) < u(aY) {
		q = U
		goto a
	}
j:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	a0 = *I(p.Add(a, v(u(l1))+12))
	V = aZ + a0*20
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = A
	*I(p.Add(a, v(u(c))+392)) = z
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	a2 = *I(p.Add(a, v(u(l2))+12))
	W = a1 + a2*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto k
	}
	C = W + 4
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = F
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a5
	G = 0
	*I(p.Add(a, v(u(c))+372)) = G
	*I(p.Add(a, v(u(c))+368)) = G
	*I(p.Add(a, v(u(c))+364)) = G
	aa = c + 392
	h = c + 372
	H = c + 368
	ab = c + 364
	ac = c + 380
	ad = c + 376
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a7 = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = a6 + a7*t
	a8 = *I(p.Add(a, u(aa)))
	a9 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a8 + a9*t + t
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = K + t
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	ae = K
m:
	af = *I(p.Add(a, u(h)))
	ba = *I(p.Add(a, u(ab)))
	if af == ba {
		ag = ae
		goto n
	}
	bb = Fn29994(m, Z, af, l1+t, f, s)
	a = m.M
	if bb != 0 {
		goto o
	}
	bc = *I(p.Add(a, u(H)))
	ag = bc
n:
	*I(p.Add(a, u(h))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+360)) = b(y)
	*I(p.Add(a, v(u(c))+356)) = A
	*I(p.Add(a, v(u(c))+352)) = z
	bf = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = bf
	Fn30113(m, c+348, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ai
	*I(p.Add(a, v(u(c))+368)) = ai + 24
	Fn30113(m, c+348, 1)
	a = m.M
p:
	bg = *I(p.Add(a, v(u(c))+368))
	bh = *I(p.Add(a, v(u(c))+364))
	if bg == bh {
		q = y
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+372))
	bj = Fn29994(m, 0-Z, bi, e, f, s)
	a = m.M
	if bj != 0 {
		q = y
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+312)) = b(n)
	bk = 1
	*B(p.Add(a, v(u(c))+308)) = b(bk)
	*I(p.Add(a, v(u(c))+304)) = A
	*I(p.Add(a, v(u(c))+300)) = z
	bl = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bl
	bm = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bm
	bn = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bn
	bo = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bo
	*I(p.Add(a, v(u(c))+280)) = l1
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = ck
	aj = x + 8
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cl
	bp = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bq
	*I(p.Add(a, v(u(c))+268)) = n
	*I(p.Add(a, v(u(c))+264)) = n
	*I(p.Add(a, v(u(c))+260)) = n
	ak = c + 384
	k = c + 268
	N = c + 264
	al = c + 260
	am = c + 276
	an = c + 272
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bs = *I(p.Add(a, v(u(l2))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = br + (n-bs)*O
	bt = *I(p.Add(a, u(ak)))
	bu = *I(p.Add(a, v(u(l2))+60))
	ao = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bt + (n-bu)*O + ao
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + ao
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ap
q:
	aq = *I(p.Add(a, u(k)))
	bv = *I(p.Add(a, u(al)))
	if aq == bv {
		goto e
	}
	bw = Fn29994(m, Y, aq+-24, l2+O, e, s)
	a = m.M
	if bw == 0 {
		goto e
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(N))) = ar
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	as = 1
	*I(p.Add(a, u(am))) = bx + as
	by = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = by + as
	goto q
a:
	m.G0 = c + 400
	return q
g:
	aM = Q
	goto h
k:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	C = a3 + X*24
	goto l
o:
	L = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = L + 24
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = bd + ah
	*I(p.Add(a, u(H))) = L
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = be + ah
	ae = L
	goto m
r:
	q = 0
	goto a
s:
	at = 1
	*B(p.Add(a, v(u(c))+256)) = b(at)
	*I(p.Add(a, v(u(c))+252)) = E
	*I(p.Add(a, v(u(c))+248)) = F
	bA = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bA
	Fn30283(m, c+244, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = au
	*I(p.Add(a, v(u(c))+264)) = au + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	bB = *I(p.Add(a, v(u(c))+264))
	bC = *I(p.Add(a, v(u(c))+260))
	if bB == bC {
		goto f
	}
	bD = *I(p.Add(a, v(u(c))+268))
	bE = Fn29994(m, 0-Y, bD+-24, f, e, s)
	a = m.M
	if bE != 0 {
		goto f
	}
	P = 0
	*B(p.Add(a, v(u(c))+208)) = b(P)
	*B(p.Add(a, v(u(c))+204)) = b(P)
	*I(p.Add(a, v(u(c))+200)) = E
	*I(p.Add(a, v(u(c))+196)) = F
	bF = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bF
	bG = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bG
	bH = *I(p.Add(a, v(u(c))+264))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bH + av
	bI = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bI + av
	*I(p.Add(a, v(u(c))+176)) = l2
	cm = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cm
	cn = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cn
	aw = Fn29977(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 160, 4))) = P
	ax = -1
	*I(p.Add(a, v(u(c))+60)) = ax
	*I(p.Add(a, v(u(c))+44)) = aS
	*I(p.Add(a, v(u(c))+124)) = ax
	*I(p.Add(a, v(u(c))+108)) = aQ
	bJ = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+56)) = bJ
	co = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = co
	bK = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+120)) = bK
	cp = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = cp
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bM = *I(p.Add(a, u(r)))
	bN = Fn38394(m, c+280, c+176, aw, x, s, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto u
	}
	bP = *I(p.Add(a, u(r)))
	bQ = *I(p.Add(a, v(u(r))+4))
	o = bP + (bL - bM)
v:
	if o == bQ {
		goto w
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(o+32)), 0, 4)))
	switch bR + -1 {
	case 0, 2:
		goto x
	case 1:
		goto y
	case 3:
		goto z
	default:
	}
b:
	o = o + 168
	goto v
e:
	bz = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = bz
	goto s
f:
	cb = *I(p.Add(a, v(u(c))+372))
	aD = 24
	*I(p.Add(a, v(u(c))+372)) = cb + aD
	cc = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = cc + aD
	cd = *I(p.Add(a, v(u(c))+380))
	aE = 1
	*I(p.Add(a, v(u(c))+380)) = cd + aE
	Fn30113(m, c+348, aE)
	a = m.M
	ce = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = ce + 1
	goto p
u:
	return 0
w:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 9, 1))))
	if b6 != 0 {
		goto r
	}
	b7 = *I(p.Add(a, v(u(c))+268))
	aB = -24
	*I(p.Add(a, v(u(c))+268)) = b7 + aB
	b8 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = b8 + aB
	b9 = *I(p.Add(a, v(u(c))+276))
	aC = 1
	*I(p.Add(a, v(u(c))+276)) = b9 + aC
	Fn30283(m, c+244, aC)
	a = m.M
	ca = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = ca + 1
	goto t
x:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(o+88)), 0, 4)))
	if b2 != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 1, 1))))
	if 245 < u((b3+-58)&255) {
		goto b
	}
	b4 = 48
	*B(p.Add(a, v(u(aA))+1)) = b(b4)
	goto b
z:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 1, 1))))
	if 246 < u((bZ+-58)&255) {
		goto A
	}
	b0 = 49
	*B(p.Add(a, v(u(az))+1)) = b(b0)
A:
	b1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))) = b(b1)
	goto b
y:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(o+104)), 0, 4)))
	ay = bT + bU*44
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	bW = *I(p.Add(a, v(u(ay))+28))
	if bV != bW {
		goto b
	}
	bX = *I(p.Add(a, u(l)))
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 9, 1))) = b(bY)
	goto b
}
func Fn39520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, T, e, f, aP, g, U, x, V, y, q, r, z, aQ, aR i
	var W, aS, aT, aU, aV, aW, X, aX, aY, Y, aZ, E, F, G, a0, a1 i
	var Z, aa, a2, K, L, N, ab, ac, a3, a4, s, ad, k, O, ae, af i
	var ag, a5, a6, P, a7, a8, ah, ai, aj, a9, ba, ak, bb, al, bc, bd i
	var A, be, am, bf, bg, bh, bi, n, bj, bk, bl, bm, C, bn, an, bo i
	var bp, ao, l, Q, ap, aq, ar, bq, br, R, bs, bt, as, at, bu, bv i
	var au, bw, av, bx, by, aw, bz, ax, bA, bB, bC, bD, t, bE, bF, bG i
	var ay, bH, bI, az, bJ, bK, bL, bM, bN, bO, bP, bQ, w, bR, aA, bS i
	var bT, bU, bV, bW, aB, bX, bY, bZ, b0, b1, aC, b2, b3, aD, b4, b5 i
	var aE, b6, b7, aF, b8, o i
	var aG, aH, aI, S, aJ, b9, aK, aL, aM, aN, ca, cb, cc, cd d
	var ce, cf, cg, ch, ci, cj j
	_, _ = bI, bN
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
	b9 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b9, aK)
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
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ca, cb) != 0 {
		x = U
		goto c
	}
	cc = *D(p.Add(a, v(u(e))+8))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cc, cd) != 0 {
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
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != V {
		goto k
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		o = V
		goto a
	}
k:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto l
	}
	X = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+X) < u(aY) {
		o = X
		goto a
	}
l:
	Y = *I(p.Add(a, v(u(l1))+16))
	if -1 < Y {
		goto m
	}
	E = W + 4
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+360)) = G
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l2))+12))
	Z = a0 + a1*44
	aa = *I(p.Add(a, v(u(l2))+16))
	if -1 < aa {
		goto o
	}
	K = Z + 4
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(c))+356)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+352)) = N
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = a4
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
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a5 + (s-a6)*P
	a7 = *I(p.Add(a, u(ad)))
	a8 = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a7 + (s-a8)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	a9 = *I(p.Add(a, u(ae)))
	if aj == a9 {
		goto e
	}
	ba = Fn29994(m, ac, aj+-24, l1+P, f, r)
	a = m.M
	if ba == 0 {
		goto e
	}
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ak + -24
	*I(p.Add(a, u(O))) = ak
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = bb + al
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bc + al
	goto q
a:
	m.G0 = c + 368
	return o
i:
	aN = S
	goto j
m:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	E = aZ + Y*24
	goto n
o:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	K = a2 + aa*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	be = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = be
	Fn30283(m, c+316, A)
	a = m.M
	am = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = am
	*I(p.Add(a, v(u(c))+336)) = am + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bf = *I(p.Add(a, v(u(c))+336))
	bg = *I(p.Add(a, v(u(c))+332))
	if bf == bg {
		o = A
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+340))
	bi = Fn29994(m, 0-ac, bh+-24, e, f, r)
	a = m.M
	if bi != 0 {
		o = A
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+280)) = b(n)
	bj = 1
	*B(p.Add(a, v(u(c))+276)) = b(bj)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bk = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bk
	bl = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bl
	*I(p.Add(a, v(u(c))+248)) = l1
	bm = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = bm + C
	bn = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bn + C
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = ce
	an = z + 8
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = cf
	bo = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bp
	*I(p.Add(a, v(u(c))+236)) = n
	*I(p.Add(a, v(u(c))+232)) = n
	*I(p.Add(a, v(u(c))+228)) = n
	ao = c + 352
	l = c + 236
	Q = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	br = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bq + (n-br)*R
	bs = *I(p.Add(a, u(ao)))
	bt = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bs + (n-bt)*R + C
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
t:
	at = *I(p.Add(a, u(l)))
	bu = *I(p.Add(a, u(ap)))
	if at == bu {
		goto f
	}
	bv = Fn29994(m, ab, at+-24, l2+R, e, r)
	a = m.M
	if bv == 0 {
		goto f
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bw + av
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bx + av
	goto t
e:
	bd = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = bd
	goto r
u:
	o = 0
	goto a
v:
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bz = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bz
	Fn30283(m, c+212, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ax
	*I(p.Add(a, v(u(c))+232)) = ax + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bA = *I(p.Add(a, v(u(c))+232))
	bB = *I(p.Add(a, v(u(c))+228))
	if bA == bB {
		goto g
	}
	bC = *I(p.Add(a, v(u(c))+236))
	bD = Fn29994(m, 0-ab, bC+-24, f, e, r)
	a = m.M
	if bD != 0 {
		goto g
	}
	t = 0
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*B(p.Add(a, v(u(c))+172)) = b(t)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bE = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bE
	bF = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bF
	bG = *I(p.Add(a, v(u(c))+232))
	ay = -24
	*I(p.Add(a, v(u(c))+156)) = bG + ay
	bH = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bH + ay
	*I(p.Add(a, v(u(c))+144)) = l2
	cg = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cg
	ch = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = ch
	*H(p.Add(a, v(u(c))+28)) = h(t)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = t
	bI = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aS
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aR
	bJ = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bJ
	ci = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ci
	bK = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bK
	cj = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cj
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bM = *I(p.Add(a, u(q)))
	bN = Fn30234(m, c+248, c+144, c, z, r, q)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto x
	}
	bP = *I(p.Add(a, u(q)))
	bQ = *I(p.Add(a, v(u(q))+4))
	w = bP + (bL - bM)
y:
	if w == bQ {
		goto z
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(w+32)), 0, 4)))
	switch bR + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
d:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w+88)), 0, 4)))
	if bW != 4 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 247 < u((bX+-58)&255) {
		goto h
	}
	bY = 50
	*B(p.Add(a, u(aB))) = b(bY)
h:
	w = w + 144
	goto y
f:
	by = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = by
	goto v
g:
	b5 = *I(p.Add(a, v(u(c))+340))
	aE = -24
	*I(p.Add(a, v(u(c))+340)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = b6 + aE
	b7 = *I(p.Add(a, v(u(c))+348))
	aF = 1
	*I(p.Add(a, v(u(c))+348)) = b7 + aF
	Fn30283(m, c+316, aF)
	a = m.M
	b8 = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = b8 + 1
	goto s
x:
	return 0
z:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 9, 1))))
	if b0 != 0 {
		goto u
	}
	b1 = *I(p.Add(a, v(u(c))+236))
	aC = -24
	*I(p.Add(a, v(u(c))+236)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = b2 + aC
	b3 = *I(p.Add(a, v(u(c))+244))
	aD = 1
	*I(p.Add(a, v(u(c))+244)) = b3 + aD
	Fn30283(m, c+212, aD)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = b4 + 1
	goto w
A:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))) = b(bV)
	goto d
B:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bS+-58)&255) {
		goto d
	}
	bT = 50
	*B(p.Add(a, u(aA))) = b(bT)
	goto d
}
func Fn39539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, c, T, e, f, aQ, g, U, y, V, n, r, s, z, W, aR i
	var aS, aT, aU, aV, aW, aX, X, aY, aZ, a0, a1, Y, C, E, Z, a2 i
	var F, G, K, aa, ab, a3, a4, L, ac, k, N, ad, ae, af, a5, a6 i
	var t, a7, a8, O, ag, ah, a9, ba, bb, ai, P, bc, aj, bd, A, be i
	var ak, bf, bg, bh, bi, o, bj, bk, bl, bm, bn, al, bo, bp, am, l i
	var Q, an, ao, ap, bq, br, R, bs, bt, aq, ar, as, bu, bv, at, bw i
	var au, bx, by, av, bz, aw, bA, bB, bC, bD, w, bE, bF, bG, ax, bH i
	var bI, ay, bJ, bK, bL, bM, bN, bO, bP, bQ, x, bR, az, bS, bT, aA i
	var bU, bV, aB, bW, bX, bY, bZ, aC, b0, b1, b2, b3, b4, aD, b5, b6 i
	var aE, b7, b8, aF, b9, ca, aG, cb, q i
	var aH, aI, aJ, S, aK, cc, aL, aM, aN, aO, cd, ce, cf, cg d
	var ch, ci, cj, ck, cl, cm j
	_, _ = bI, bN
	aP = m.G0
	c = aP - 384
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aH
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aJ
	if base.F64_lt(base.F64_sub(aI, aH), d(6.283185307179586)) == 0 {
		goto c
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aK = base.F64_sub(S, aJ)
	if base.F64_lt(aK, d(6.283185307179586)) == 0 {
		goto c
	}
	cc = Fn29993(m, g+8, g)
	a = m.M
	aL = *D(p.Add(a, v(u(g))+8))
	aM = base.F64_add(cc, aL)
	if base.F64_gt(aM, aI) == 0 {
		goto c
	}
	aN = base.F64_add(aK, base.F64_add(aM, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aN, S)), d(3.141592653589793)) != 0 {
		goto g
	}
	aO = aN
h:
	if base.F64_lt(aO, aL) != 0 {
		y = 1
		goto d
	}
c:
	U = 1
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(cd, ce) != 0 {
		y = U
		goto d
	}
	cf = *D(p.Add(a, v(u(e))+8))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cf, cg) != 0 {
		y = U
		goto d
	}
	y = 0
d:
	m.G0 = g + 16
	if y != 0 {
		q = 1
		goto b
	}
	V = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, u(l0)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aU != V {
		goto i
	}
	aV = *I(p.Add(a, v(u(l1))+64))
	aW = *I(p.Add(a, v(u(l1))+68))
	if u(aV+1) < u(aW) {
		q = V
		goto b
	}
i:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aX != 1 {
		goto j
	}
	X = 1
	aY = *I(p.Add(a, v(u(l2))+64))
	aZ = *I(p.Add(a, v(u(l2))+68))
	if u(aY+X) < u(aZ) {
		q = X
		goto b
	}
j:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l1))+12))
	Y = a0 + a1*20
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
	a3 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a4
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
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a5 + a6*t
	a7 = *I(p.Add(a, u(ac)))
	a8 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a7 + a8*t + t
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + t
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
m:
	ah = *I(p.Add(a, u(k)))
	a9 = *I(p.Add(a, u(ad)))
	if ah == a9 {
		ai = ag
		goto n
	}
	ba = Fn29994(m, ab, ah, l1+t, f, s)
	a = m.M
	if ba != 0 {
		goto o
	}
	bb = *I(p.Add(a, u(N)))
	ai = bb
n:
	*I(p.Add(a, u(k))) = ai
	A = 1
	*B(p.Add(a, v(u(c))+344)) = b(A)
	*I(p.Add(a, v(u(c))+340)) = E
	*I(p.Add(a, v(u(c))+336)) = C
	be = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = be
	Fn30113(m, c+332, A)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
p:
	bf = *I(p.Add(a, v(u(c))+352))
	bg = *I(p.Add(a, v(u(c))+348))
	if bf == bg {
		q = A
		goto b
	}
	bh = *I(p.Add(a, v(u(c))+356))
	bi = Fn29994(m, 0-ab, bh, e, f, s)
	a = m.M
	if bi != 0 {
		q = A
		goto b
	}
	o = 0
	*B(p.Add(a, v(u(c))+296)) = b(o)
	bj = 1
	*B(p.Add(a, v(u(c))+292)) = b(bj)
	*I(p.Add(a, v(u(c))+288)) = E
	*I(p.Add(a, v(u(c))+284)) = C
	bk = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bk
	bl = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bl
	bm = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bm
	bn = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bn
	*I(p.Add(a, v(u(c))+264)) = l1
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = ch
	al = z + 8
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ci
	bo = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bp
	*I(p.Add(a, v(u(c))+252)) = o
	*I(p.Add(a, v(u(c))+248)) = o
	*I(p.Add(a, v(u(c))+244)) = o
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	br = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bq + (o-br)*R
	bs = *I(p.Add(a, u(am)))
	bt = *I(p.Add(a, v(u(l2))+60))
	aq = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bs + (o-bt)*R + aq
	ar = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ar + aq
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ar
q:
	as = *I(p.Add(a, u(l)))
	bu = *I(p.Add(a, u(an)))
	if as == bu {
		goto e
	}
	bv = Fn29994(m, aa, as+-24, l2+R, e, s)
	a = m.M
	if bv == 0 {
		goto e
	}
	at = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = at + -24
	*I(p.Add(a, u(Q))) = at
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ao))) = bw + au
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bx + au
	goto q
b:
	m.G0 = c + 384
	return q
g:
	aO = S
	goto h
k:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	F = a2 + Z*24
	goto l
o:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = bc + aj
	*I(p.Add(a, u(N))) = P
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = bd + aj
	ag = P
	goto m
r:
	q = 0
	goto b
s:
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = G
	*I(p.Add(a, v(u(c))+232)) = K
	bz = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bz
	Fn30283(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + -24
	Fn30283(m, c+228, 1)
	a = m.M
t:
	bA = *I(p.Add(a, v(u(c))+248))
	bB = *I(p.Add(a, v(u(c))+244))
	if bA == bB {
		goto f
	}
	bC = *I(p.Add(a, v(u(c))+252))
	bD = Fn29994(m, 0-aa, bC+-24, f, e, s)
	a = m.M
	if bD != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = K
	bE = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bE
	bF = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bF
	bG = *I(p.Add(a, v(u(c))+248))
	ax = -24
	*I(p.Add(a, v(u(c))+172)) = bG + ax
	bH = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bH + ax
	*I(p.Add(a, v(u(c))+160)) = l2
	cj = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cj
	ck = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ck
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bI = Fn29995(m, c+32)
	a = m.M
	ay = -1
	*I(p.Add(a, v(u(c))+52)) = ay
	*I(p.Add(a, v(u(c))+36)) = aT
	*I(p.Add(a, v(u(c))+116)) = ay
	*I(p.Add(a, v(u(c))+100)) = aR
	bJ = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bJ
	cl = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cl
	bK = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bK
	cm = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cm
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bM = *I(p.Add(a, u(r)))
	bN = Fn39051(m, c+264, c+160, c, z, s, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto u
	}
	bP = *I(p.Add(a, u(r)))
	bQ = *I(p.Add(a, v(u(r))+4))
	x = bP + (bL - bM)
v:
	if x == bQ {
		goto w
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bR + -1 {
	case 0, 2:
		goto x
	case 1:
		goto y
	case 3:
		goto z
	default:
	}
a:
	x = x + 160
	goto v
e:
	by = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = by
	goto s
f:
	b8 = *I(p.Add(a, v(u(c))+356))
	aF = 24
	*I(p.Add(a, v(u(c))+356)) = b8 + aF
	b9 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b9 + aF
	ca = *I(p.Add(a, v(u(c))+364))
	aG = 1
	*I(p.Add(a, v(u(c))+364)) = ca + aG
	Fn30113(m, c+332, aG)
	a = m.M
	cb = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = cb + 1
	goto p
u:
	return 0
w:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 9, 1))))
	if b3 != 0 {
		goto r
	}
	b4 = *I(p.Add(a, v(u(c))+252))
	aD = -24
	*I(p.Add(a, v(u(c))+252)) = b4 + aD
	b5 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = b5 + aD
	b6 = *I(p.Add(a, v(u(c))+260))
	aE = 1
	*I(p.Add(a, v(u(c))+260)) = b6 + aE
	Fn30283(m, c+228, aE)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b7 + 1
	goto t
x:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	if bZ != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 1, 1))))
	if 245 < u((b0+-58)&255) {
		goto a
	}
	b1 = 48
	*B(p.Add(a, v(u(aC))+1)) = b(b1)
	goto a
z:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 1, 1))))
	if 246 < u((bW+-58)&255) {
		goto A
	}
	bX = 49
	*B(p.Add(a, v(u(aB))+1)) = b(bX)
A:
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))) = b(bY)
	goto a
y:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	bT = *I(p.Add(a, v(u(az))+28))
	if bS != bT {
		goto a
	}
	aA = *I(p.Add(a, u(n)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 246 < u((bU+-58)&255) {
		goto a
	}
	bV = 49
	*B(p.Add(a, u(aA))) = b(bV)
	goto a
}
func Fn39608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, T, e, f, aP, g, U, x, V, y, q, r, z, W, aQ i
	var aR, aS, aT, aU, aV, aW, X, aX, aY, aZ, a0, Y, Z, a1, E, F i
	var G, aa, a2, K, L, N, ab, ac, a3, a4, s, ad, k, O, ae, af i
	var ag, a5, a6, P, a7, a8, ah, ai, aj, a9, ba, ak, bb, al, bc, bd i
	var A, be, am, bf, bg, bh, bi, n, bj, bk, bl, bm, C, bn, an, bo i
	var bp, ao, l, Q, ap, aq, ar, bq, br, R, bs, bt, as, at, bu, bv i
	var au, bw, av, bx, by, aw, bz, ax, bA, bB, bC, bD, t, bE, bF, bG i
	var ay, bH, bI, az, bJ, bK, bL, bM, bN, bO, bP, bQ, w, bR, aA, bS i
	var bT, bU, bV, bW, aB, bX, bY, bZ, b0, b1, aC, b2, b3, aD, b4, b5 i
	var aE, b6, b7, aF, b8, o i
	var aG, aH, aI, S, aJ, b9, aK, aL, aM, aN, ca, cb, cc, cd d
	var ce, cf, cg, ch, ci, cj j
	_, _ = bI, bN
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
	b9 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b9, aK)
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
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ca, cb) != 0 {
		x = U
		goto c
	}
	cc = *D(p.Add(a, v(u(e))+8))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cc, cd) != 0 {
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
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != V {
		goto k
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		o = V
		goto a
	}
k:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto l
	}
	X = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+X) < u(aY) {
		o = X
		goto a
	}
l:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	a0 = *I(p.Add(a, v(u(l1))+12))
	Y = aZ + a0*44
	Z = *I(p.Add(a, v(u(l1))+16))
	if -1 < Z {
		goto m
	}
	E = Y + 4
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
	a3 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = a4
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
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a5 + (s-a6)*P
	a7 = *I(p.Add(a, u(ad)))
	a8 = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a7 + (s-a8)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	a9 = *I(p.Add(a, u(ae)))
	if aj == a9 {
		goto e
	}
	ba = Fn29994(m, ac, aj+-24, l1+P, f, r)
	a = m.M
	if ba == 0 {
		goto e
	}
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ak + -24
	*I(p.Add(a, u(O))) = ak
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = bb + al
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bc + al
	goto q
a:
	m.G0 = c + 368
	return o
i:
	aN = S
	goto j
m:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	E = a1 + Z*24
	goto n
o:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	K = a2 + aa*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	be = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = be
	Fn30283(m, c+316, A)
	a = m.M
	am = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = am
	*I(p.Add(a, v(u(c))+336)) = am + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bf = *I(p.Add(a, v(u(c))+336))
	bg = *I(p.Add(a, v(u(c))+332))
	if bf == bg {
		o = A
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+340))
	bi = Fn29994(m, 0-ac, bh+-24, e, f, r)
	a = m.M
	if bi != 0 {
		o = A
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+280)) = b(n)
	bj = 1
	*B(p.Add(a, v(u(c))+276)) = b(bj)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bk = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bk
	bl = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bl
	*I(p.Add(a, v(u(c))+248)) = l1
	bm = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = bm + C
	bn = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bn + C
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = ce
	an = z + 8
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = cf
	bo = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bp
	*I(p.Add(a, v(u(c))+236)) = n
	*I(p.Add(a, v(u(c))+232)) = n
	*I(p.Add(a, v(u(c))+228)) = n
	ao = c + 352
	l = c + 236
	Q = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	br = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bq + (n-br)*R
	bs = *I(p.Add(a, u(ao)))
	bt = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bs + (n-bt)*R + C
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
t:
	at = *I(p.Add(a, u(l)))
	bu = *I(p.Add(a, u(ap)))
	if at == bu {
		goto f
	}
	bv = Fn29994(m, ab, at+-24, l2+R, e, r)
	a = m.M
	if bv == 0 {
		goto f
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bw + av
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bx + av
	goto t
e:
	bd = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = bd
	goto r
u:
	o = 0
	goto a
v:
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bz = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bz
	Fn30283(m, c+212, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ax
	*I(p.Add(a, v(u(c))+232)) = ax + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bA = *I(p.Add(a, v(u(c))+232))
	bB = *I(p.Add(a, v(u(c))+228))
	if bA == bB {
		goto g
	}
	bC = *I(p.Add(a, v(u(c))+236))
	bD = Fn29994(m, 0-ab, bC+-24, f, e, r)
	a = m.M
	if bD != 0 {
		goto g
	}
	t = 0
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*B(p.Add(a, v(u(c))+172)) = b(t)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bE = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bE
	bF = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bF
	bG = *I(p.Add(a, v(u(c))+232))
	ay = -24
	*I(p.Add(a, v(u(c))+156)) = bG + ay
	bH = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bH + ay
	*I(p.Add(a, v(u(c))+144)) = l2
	cg = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cg
	ch = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = ch
	*H(p.Add(a, v(u(c))+28)) = h(t)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = t
	bI = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aS
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aQ
	bJ = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bJ
	ci = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ci
	bK = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bK
	cj = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cj
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bM = *I(p.Add(a, u(q)))
	bN = Fn30234(m, c+248, c+144, c, z, r, q)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto x
	}
	bP = *I(p.Add(a, u(q)))
	bQ = *I(p.Add(a, v(u(q))+4))
	w = bP + (bL - bM)
y:
	if w == bQ {
		goto z
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(w+32)), 0, 4)))
	switch bR + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
d:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w+88)), 0, 4)))
	if bW != 4 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 247 < u((bX+-58)&255) {
		goto h
	}
	bY = 50
	*B(p.Add(a, u(aB))) = b(bY)
h:
	w = w + 144
	goto y
f:
	by = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = by
	goto v
g:
	b5 = *I(p.Add(a, v(u(c))+340))
	aE = -24
	*I(p.Add(a, v(u(c))+340)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = b6 + aE
	b7 = *I(p.Add(a, v(u(c))+348))
	aF = 1
	*I(p.Add(a, v(u(c))+348)) = b7 + aF
	Fn30283(m, c+316, aF)
	a = m.M
	b8 = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = b8 + 1
	goto s
x:
	return 0
z:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 9, 1))))
	if b0 != 0 {
		goto u
	}
	b1 = *I(p.Add(a, v(u(c))+236))
	aC = -24
	*I(p.Add(a, v(u(c))+236)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = b2 + aC
	b3 = *I(p.Add(a, v(u(c))+244))
	aD = 1
	*I(p.Add(a, v(u(c))+244)) = b3 + aD
	Fn30283(m, c+212, aD)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = b4 + 1
	goto w
A:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))) = b(bV)
	goto d
B:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bS+-58)&255) {
		goto d
	}
	bT = 50
	*B(p.Add(a, u(aA))) = b(bT)
	goto d
}
func Fn39622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, T, e, f, aP, g, U, x, V, y, q, r, z, aQ, aR i
	var aS, aT, aU, aV, aW, aX, W, aY, aZ, a0, a1, X, Y, a2, E, F i
	var G, a3, a4, Z, aa, a5, K, L, N, ab, ac, a6, a7, s, ad, k i
	var O, ae, af, ag, a8, a9, P, ba, bb, ah, ai, aj, bc, bd, ak, be i
	var al, bf, bg, A, bh, am, bi, bj, bk, bl, n, bm, bn, bo, bp, C i
	var bq, an, br, bs, ao, l, Q, ap, aq, ar, bt, bu, R, bv, bw, as i
	var at, bx, by, au, bz, av, bA, bB, aw, bC, ax, bD, bE, bF, bG, t i
	var bH, bI, bJ, ay, bK, bL, az, bM, bN, bO, bP, bQ, bR, bS, bT, w i
	var bU, aA, bV, bW, bX, bY, bZ, aB, b0, b1, b2, b3, b4, aC, b5, b6 i
	var aD, b7, b8, aE, b9, ca, aF, cb, o i
	var aG, aH, aI, S, aJ, cc, aK, aL, aM, aN, cd, ce, cf, cg d
	var ch, ci, cj, ck, cl, cm j
	_, _ = bL, bQ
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
	cc = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(cc, aK)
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
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(cd, ce) != 0 {
		x = U
		goto c
	}
	cf = *D(p.Add(a, v(u(e))+8))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cf, cg) != 0 {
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
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, u(l0)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aU != V {
		goto k
	}
	aV = *I(p.Add(a, v(u(l1))+64))
	aW = *I(p.Add(a, v(u(l1))+68))
	if u(aV+1) < u(aW) {
		o = V
		goto a
	}
k:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aX != 1 {
		goto l
	}
	W = 1
	aY = *I(p.Add(a, v(u(l2))+64))
	aZ = *I(p.Add(a, v(u(l2))+68))
	if u(aY+W) < u(aZ) {
		o = W
		goto a
	}
l:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l1))+12))
	X = a0 + a1*44
	Y = *I(p.Add(a, v(u(l1))+16))
	if -1 < Y {
		goto m
	}
	E = X + 4
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+360)) = G
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	a4 = *I(p.Add(a, v(u(l2))+12))
	Z = a3 + a4*44
	aa = *I(p.Add(a, v(u(l2))+16))
	if -1 < aa {
		goto o
	}
	K = Z + 4
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(c))+356)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+352)) = N
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a6 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = a7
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
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a9 = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a8 + (s-a9)*P
	ba = *I(p.Add(a, u(ad)))
	bb = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = ba + (s-bb)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	bc = *I(p.Add(a, u(ae)))
	if aj == bc {
		goto e
	}
	bd = Fn29994(m, ac, aj+-24, l1+P, f, r)
	a = m.M
	if bd == 0 {
		goto e
	}
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ak + -24
	*I(p.Add(a, u(O))) = ak
	be = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = be + al
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bf + al
	goto q
a:
	m.G0 = c + 368
	return o
i:
	aN = S
	goto j
m:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	E = a2 + Y*24
	goto n
o:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	K = a5 + aa*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	bh = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = bh
	Fn30283(m, c+316, A)
	a = m.M
	am = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = am
	*I(p.Add(a, v(u(c))+336)) = am + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bi = *I(p.Add(a, v(u(c))+336))
	bj = *I(p.Add(a, v(u(c))+332))
	if bi == bj {
		o = A
		goto a
	}
	bk = *I(p.Add(a, v(u(c))+340))
	bl = Fn29994(m, 0-ac, bk+-24, e, f, r)
	a = m.M
	if bl != 0 {
		o = A
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+280)) = b(n)
	bm = 1
	*B(p.Add(a, v(u(c))+276)) = b(bm)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bn = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bn
	bo = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bo
	*I(p.Add(a, v(u(c))+248)) = l1
	bp = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = bp + C
	bq = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bq + C
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = ch
	an = z + 8
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = ci
	br = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = br
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bs
	*I(p.Add(a, v(u(c))+236)) = n
	*I(p.Add(a, v(u(c))+232)) = n
	*I(p.Add(a, v(u(c))+228)) = n
	ao = c + 352
	l = c + 236
	Q = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bu = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bt + (n-bu)*R
	bv = *I(p.Add(a, u(ao)))
	bw = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bv + (n-bw)*R + C
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
t:
	at = *I(p.Add(a, u(l)))
	bx = *I(p.Add(a, u(ap)))
	if at == bx {
		goto f
	}
	by = Fn29994(m, ab, at+-24, l2+R, e, r)
	a = m.M
	if by == 0 {
		goto f
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bz + av
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bA + av
	goto t
e:
	bg = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = bg
	goto r
u:
	o = 0
	goto a
v:
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bC = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bC
	Fn30283(m, c+212, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ax
	*I(p.Add(a, v(u(c))+232)) = ax + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bD = *I(p.Add(a, v(u(c))+232))
	bE = *I(p.Add(a, v(u(c))+228))
	if bD == bE {
		goto g
	}
	bF = *I(p.Add(a, v(u(c))+236))
	bG = Fn29994(m, 0-ab, bF+-24, f, e, r)
	a = m.M
	if bG != 0 {
		goto g
	}
	t = 0
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*B(p.Add(a, v(u(c))+172)) = b(t)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bH = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bH
	bI = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bI
	bJ = *I(p.Add(a, v(u(c))+232))
	ay = -24
	*I(p.Add(a, v(u(c))+156)) = bJ + ay
	bK = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bK + ay
	*I(p.Add(a, v(u(c))+144)) = l2
	cj = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cj
	ck = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = ck
	*H(p.Add(a, v(u(c))+28)) = h(t)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = t
	bL = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aT
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aR
	bM = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bM
	cl = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cl
	bN = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bN
	cm = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cm
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bP = *I(p.Add(a, u(q)))
	bQ = Fn30234(m, c+248, c+144, c, z, r, q)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto x
	}
	bS = *I(p.Add(a, u(q)))
	bT = *I(p.Add(a, v(u(q))+4))
	w = bS + (bO - bP)
y:
	if w == bT {
		goto z
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(w+32)), 0, 4)))
	switch bU + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
d:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(w+88)), 0, 4)))
	if bZ != 4 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 247 < u((b0+-58)&255) {
		goto h
	}
	b1 = 50
	*B(p.Add(a, u(aB))) = b(b1)
h:
	w = w + 144
	goto y
f:
	bB = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bB
	goto v
g:
	b8 = *I(p.Add(a, v(u(c))+340))
	aE = -24
	*I(p.Add(a, v(u(c))+340)) = b8 + aE
	b9 = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = b9 + aE
	ca = *I(p.Add(a, v(u(c))+348))
	aF = 1
	*I(p.Add(a, v(u(c))+348)) = ca + aF
	Fn30283(m, c+316, aF)
	a = m.M
	cb = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = cb + 1
	goto s
x:
	return 0
z:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 9, 1))))
	if b3 != 0 {
		goto u
	}
	b4 = *I(p.Add(a, v(u(c))+236))
	aC = -24
	*I(p.Add(a, v(u(c))+236)) = b4 + aC
	b5 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = b5 + aC
	b6 = *I(p.Add(a, v(u(c))+244))
	aD = 1
	*I(p.Add(a, v(u(c))+244)) = b6 + aD
	Fn30283(m, c+212, aD)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = b7 + 1
	goto w
A:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 9, 1))) = b(bY)
	goto d
B:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bV+-58)&255) {
		goto d
	}
	bW = 50
	*B(p.Add(a, u(aA))) = b(bW)
	goto d
}
func Fn41130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aQ, b, aR, aS, aT, aU, aV, h, k, r, aa, L, ab, aW, ac, N i
	var ad, aX, ae, aY, af, ag, s, t, O, ah, ai, aj, ak, f, P, g i
	var w, l, al, aZ, a0, Q, R, x, y, z, a1, am, an, a2, ao, a3 i
	var S, a4, ap, a5, a6, a7, e, A, T, n, aq, ar, a8, a9, ba, as i
	var bb, at, au, av, bc, aw, ax, ay, bd, d, az, aA, o, be, U, V i
	var aB, aC, bf, bg, aD, W, aE, bh, aF, bi, aG, aH, B, c, C, X i
	var bj, bk, bl, bm, bn, bo, bp, bq, br, aI, bs, bt, bu, bv, bw, bx i
	var q, Y, by, bz, aJ, aK, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ i
	var bK, bL, D, aL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX i
	var bY, E, bZ, b0, F, b1, b2, b3, b4, G, H, b5, b6, K, b7, b8 i
	var aM i
	var Z, b9, ca, aN, aO, aP, cb, cc, cd, ce, cf j
	_, _, _, _, _, _, _, _ = a8, bw, bK, bQ, bW, b2, b3, b8
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 44, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	if aT == 0 {
		aM = l3
		goto g
	}
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = Z
	Fn31045(m, 0, l0, 1, l1, l4, l2, b+24, b+23)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(b))+28))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	r = base.I32_div_u_s(k, i(24))
	aa = h + r<<2
	L = *I(p.Add(a, v(u(b))+32))
	if L != h {
		goto m
	}
	ab = 0
	af = ab
	ag = ab
n:
	s = 0
	t = aa
	O = af
	ah = s
	ai = s
	aj = s
	ak = s
o:
	f = O
	P = ah
	g = ai
	w = aj
	l = ak
	al = O + -4032
p:
	if f == ag {
		goto q
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4)))
	if aZ == 2 {
		e = h
		A = k
		T = r
		n = L
		goto e
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	switch a0 + -1 {
	case 0:
		goto r
	case 1:
		x = 1
		y = g
		z = l
		goto s
	default:
		Q = g
		R = l
	case 3:
		goto t
	}
h:
	x = w
	y = Q
	z = R
s:
	if (x|z)&1 == 0 {
		goto u
	}
	if y&1 != 0 {
		e = h
		A = k
		T = r
		n = L
		goto e
	}
u:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 4)))
	am = base.B2i32(a1 == 1) | P
	an = 168
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ao = al + an
	if a2 != ao {
		f = f + an
		P = am
		g = y
		w = x
		l = z
		al = ao
		goto p
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	t = t + 4
	O = a3
	ah = am
	ai = y
	aj = x
	ak = z
	goto o
g:
	m.G0 = b + 96
	return aM
d:
	return 0
c:
	H = b + 24
	Fn30798(m, H)
	a = m.M
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	b6 = *I(p.Add(a, v(u(H))+4))
	K = b6
v:
	if K == b5 {
		goto w
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn9018(m, b7, 4032)
	a = m.M
	K = K + 4
	goto v
x:
	b3 = Fn30458(m, b+68)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto d
	}
	G = l3
	goto c
b:
	bY = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = b + 24
	Fn30798(m, E)
	a = m.M
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	b0 = *I(p.Add(a, v(u(E))+4))
	F = b0
y:
	if F == bZ {
		goto z
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9018(m, b1, 4032)
	a = m.M
	F = F + 4
	goto y
m:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	ac = aW + k
	N = 24
	ad = base.I32_div_u_s(ac, N)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h+ad<<2)), 0, 4)))
	ae = 168
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	af = aY + (k-r*N)*ae
	ag = aX + (ac-ad*N)*ae
	goto n
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 10842864
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = 0
	bO = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = bO
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = bP
	bQ = Fn30716(m, b+72, l0+4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto j
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 28, 4)))
	m.T0[bT].(func(*base.Module, i, i))(m, l3, b+68)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto j
	}
	goto x
A:
	if S < 0 {
		G = l3
		goto c
	}
	goto i
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = l3
	aq = e + T<<2
	ar = 0
	a8 = base.B2i32(n == e)
	if n == e {
		as = ar
		goto B
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ba = base.I32_rem_u_s(A, i(24))
	as = a9 + ba*168
B:
	bb = *I(p.Add(a, v(u(b))+44))
	at = bb + A
	au = base.I32_div_u_s(at, i(24))
	av = e + au<<2
	if n == e {
		aw = ar
		goto C
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = bc + (at-au*24)*168
C:
	*I(p.Add(a, v(u(b))+72)) = as
	*I(p.Add(a, v(u(b))+68)) = aq
	*I(p.Add(a, v(u(b))+52)) = aw
	*I(p.Add(a, v(u(b))+48)) = av
	b9 = *J(p.Add(a, v(u(b))+68))
	*J(p.Add(a, v(u(b))+8)) = b9
	ca = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, u(b))) = ca
	ax = 8
	ay = b + ax
	bd = m.G0
	d = bd - 32
	m.G0 = d
	az = Fn30985(m, b, ay)
	a = m.M
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = aN
	aO = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(d))) = aO
	*J(p.Add(a, v(u(d))+8)) = aN
	*J(p.Add(a, v(u(d))+16)) = aO
	if az != 0 {
		goto D
	}
	aA = 0
E:
	Fn30986(m, d+ax, d, b+95, aA, 1)
	a = m.M
	m.G0 = d + 32
	*I(p.Add(a, v(u(b))+68)) = 10842864
	o = 0
	be = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+84)) = be
	*I(p.Add(a, v(u(b))+80)) = o
	*J(p.Add(a, v(u(b))+72)) = 0
	aP = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = aP
	*J(p.Add(a, v(u(b))+52)) = aP
	*I(p.Add(a, v(u(b))+48)) = o
	U = *I(p.Add(a, v(u(b))+28))
	V = *I(p.Add(a, v(u(b))+40))
	aB = base.I32_div_u_s(V, i(24))
	aC = U + aB<<2
	bf = *I(p.Add(a, v(u(b))+32))
	if bf == U {
		aG = o
		aH = o
		goto F
	}
	bg = *I(p.Add(a, v(u(b))+44))
	aD = bg + V
	W = 24
	aE = base.I32_div_u_s(aD, W)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(U+aE<<2)), 0, 4)))
	aF = 168
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aG = bi + (V-aB*W)*aF
	aH = bh + (aD-aE*W)*aF
F:
	B = aC
	c = aG
	C = o
	X = 1
k:
	if c != aH {
		goto G
	}
	if C&1 == 0 {
		goto H
	}
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 44, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn30775(m, l0, b+48, bl+-1, l4, l2, b+68)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
H:
	bo = *I(p.Add(a, v(u(b))+68))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 44, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, b+68)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if u(bq) < 2 {
		goto I
	}
	aI = *I(p.Add(a, v(u(b))+88))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 28, 4)))
	m.T0[bt].(func(*base.Module, i, i))(m, aI, b+68)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
I:
	bv = *I(p.Add(a, v(u(b))+88))
	bw = Fn30458(m, b+68)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	G = bv
	goto c
q:
	if P&1 == 0 {
		goto J
	}
	if (w|(g^-1))&1 == 0 {
		G = l3
		goto c
	}
	goto i
t:
	Q = g
	R = 1
	goto h
r:
	Q = 1
	R = l
	goto h
J:
	S = Fn41186(m, l0, l1, l4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if (w|l)&base.B2i32(S == -1) != 0 {
		goto K
	}
	if g&base.B2i32(S == 1) == 0 {
		goto A
	}
K:
	ap = *I(p.Add(a, v(u(b))+40))
	a5 = base.I32_div_u_s(ap, i(24))
	a6 = *I(p.Add(a, v(u(b))+32))
	a7 = *I(p.Add(a, v(u(b))+28))
	e = a7
	A = ap
	T = a5
	n = a6
	goto e
D:
	aA = 62 - base.I32_clz(az)<<1
	goto E
f:
	aL = c + 168
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if aL-bM != 4032 {
		c = aL
		C = D
		X = 0
		goto k
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	B = B + 4
	c = bN
	C = D
	X = 0
	goto k
l:
	D = 1
	goto f
a:
	bJ = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bK = Fn30458(m, b+68)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto b
G:
	q = c + 40
	Y = X & 1
	by = Fn31050(m, c, q, Y, l0, l1, l4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aJ = C | by
	aK = aJ & 1
	bA = Fn31051(m, c, q, aK, Y, l0, l1, l4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto l
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if 2 < u(bC+-2) {
		goto L
	}
	Fn30776(m, b+68, c, l4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = bE
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = cb
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8)))
	*J(p.Add(a, v(u(b))+48)) = cc
	goto l
L:
	bF = Fn31052(m, c, q, aK, Y, l0, l1, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		D = aJ
		goto f
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	Fn30796(m, b+68, l0, b+48, bH, c, q, l4, l2, b+88)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	D = 0
	goto f
j:
	bV = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bW = Fn30458(m, b+68)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto b
M:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto d
z:
	b2 = Fn30799(m, E)
	a = m.M
	goto M
N:
	aM = G
	goto g
w:
	b8 = Fn30799(m, H)
	a = m.M
	goto N
}
func Fn43407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, c, o, R, e, f, q, S, r, s, t, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, T, aO, aP, aQ, aR, U, V, aS, C, E, F, aT i
	var aU, W, X, aV, G, K, L, Y, Z, aW, aX, w, aa, g, N, ab i
	var ac, ad, aY, aZ, O, a0, a1, ae, af, ag, a2, a3, ah, a4, ai, a5 i
	var a6, z, a7, aj, a8, a9, ba, bb, l, bc, bd, be, bf, A, bg, bh i
	var bi, ak, k, P, al, am, an, bj, bk, Q, bl, bm, ao, ap, bn, bo i
	var aq, bp, ar, bq, br, as, bs, at, bt, bu, bv, bw, x, bx, by, bz i
	var au, bA, bB, av, bC, bD, bE, bF, bG, bH, bI, bJ, y, bK, aw, bL i
	var bM, ax, bN, bO, bP, ay, bQ, bR, az, bS, bT, bU, bV, bW, aA, bX i
	var bY, aB, bZ, b0, aC, b1, b2, aD, b3, n i
	var b4, b5, b6, b7, b8, b9, ca, cb d
	var cc, cd j
	_, _ = bB, bG
	aE = m.G0
	c = aE - 304
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(b4, b5) != 0 {
		q = o
		goto b
	}
	b6 = *D(p.Add(a, u(e)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b6, b7) != 0 {
		q = o
		goto b
	}
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b9 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b8, b9) != 0 {
		q = o
		goto b
	}
	ca = *D(p.Add(a, v(u(e))+8))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(ca, cb) != 0 {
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
	aG = *I(p.Add(a, v(u(l0))+12))
	aH = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, u(l0)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aK != S {
		goto h
	}
	aL = *I(p.Add(a, v(u(l1))+64))
	aM = *I(p.Add(a, v(u(l1))+68))
	if u(aL+1) < u(aM) {
		n = S
		goto a
	}
h:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aN != 1 {
		goto i
	}
	T = 1
	aO = *I(p.Add(a, v(u(l2))+64))
	aP = *I(p.Add(a, v(u(l2))+68))
	if u(aO+T) < u(aP) {
		n = T
		goto a
	}
i:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	aR = *I(p.Add(a, v(u(l1))+12))
	U = aQ + aR*44
	V = *I(p.Add(a, v(u(l1))+16))
	if -1 < V {
		goto j
	}
	C = U + 4
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = F
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aU = *I(p.Add(a, v(u(l2))+12))
	W = aT + aU*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto l
	}
	G = W + 4
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = L
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aW = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = aX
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
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aY + (w-aZ)*O
	a0 = *I(p.Add(a, u(aa)))
	a1 = *I(p.Add(a, v(u(l1))+60))
	ae = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a0 + (w-a1)*O + ae
	af = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = af + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = af
n:
	ag = *I(p.Add(a, u(g)))
	a2 = *I(p.Add(a, u(ab)))
	if ag == a2 {
		goto e
	}
	a3 = Fn29510(m, Z, ag+-24, l1+O, f, t)
	a = m.M
	if a3 == 0 {
		goto e
	}
	ah = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ah + -24
	*I(p.Add(a, u(N))) = ah
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ac))) = a4 + ai
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a5 + ai
	goto n
a:
	m.G0 = c + 304
	return n
j:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	C = aS + V*24
	goto k
l:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	G = aV + X*24
	goto m
o:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = E
	*I(p.Add(a, v(u(c))+256)) = F
	a7 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = a7
	Fn30981(m, c+252, z)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = aj
	*I(p.Add(a, v(u(c))+272)) = aj + -24
	Fn30981(m, c+252, 1)
	a = m.M
p:
	a8 = *I(p.Add(a, v(u(c))+272))
	a9 = *I(p.Add(a, v(u(c))+268))
	if a8 == a9 {
		n = z
		goto a
	}
	ba = *I(p.Add(a, v(u(c))+276))
	bb = Fn29510(m, 0-Z, ba+-24, e, f, t)
	a = m.M
	if bb != 0 {
		n = z
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+248)) = b(l)
	bc = 1
	*B(p.Add(a, v(u(c))+244)) = b(bc)
	*I(p.Add(a, v(u(c))+240)) = E
	*I(p.Add(a, v(u(c))+236)) = F
	bd = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = bd
	be = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = be
	*I(p.Add(a, v(u(c))+216)) = l1
	bf = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = bf + A
	bg = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = bg + A
	bh = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = bi
	*I(p.Add(a, v(u(c))+204)) = l
	*I(p.Add(a, v(u(c))+200)) = l
	*I(p.Add(a, v(u(c))+196)) = l
	ak = c + 288
	k = c + 204
	P = c + 200
	al = c + 196
	am = c + 212
	an = c + 208
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bk = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bj + (l-bk)*Q
	bl = *I(p.Add(a, u(ak)))
	bm = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bl + (l-bm)*Q + A
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + A
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
q:
	ap = *I(p.Add(a, u(k)))
	bn = *I(p.Add(a, u(al)))
	if ap == bn {
		goto f
	}
	bo = Fn29510(m, Y, ap+-24, l2+Q, e, t)
	a = m.M
	if bo == 0 {
		goto f
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(am))) = bp + ar
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bq + ar
	goto q
e:
	a6 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(g))) = a6
	goto o
r:
	n = 0
	goto a
s:
	as = 1
	*B(p.Add(a, v(u(c))+192)) = b(as)
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = L
	bs = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = bs
	Fn30981(m, c+180, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = at
	*I(p.Add(a, v(u(c))+200)) = at + -24
	Fn30981(m, c+180, 1)
	a = m.M
t:
	bt = *I(p.Add(a, v(u(c))+200))
	bu = *I(p.Add(a, v(u(c))+196))
	if bt == bu {
		goto g
	}
	bv = *I(p.Add(a, v(u(c))+204))
	bw = Fn29510(m, 0-Y, bv+-24, f, e, t)
	a = m.M
	if bw != 0 {
		goto g
	}
	x = 0
	*B(p.Add(a, v(u(c))+176)) = b(x)
	*B(p.Add(a, v(u(c))+172)) = b(x)
	*I(p.Add(a, v(u(c))+168)) = K
	*I(p.Add(a, v(u(c))+164)) = L
	bx = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bx
	by = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = by
	bz = *I(p.Add(a, v(u(c))+200))
	au = -24
	*I(p.Add(a, v(u(c))+156)) = bz + au
	bA = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = bA + au
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bB = Fn35543(m, c+32)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+52)) = av
	*I(p.Add(a, v(u(c))+36)) = aJ
	*I(p.Add(a, v(u(c))+108)) = av
	*I(p.Add(a, v(u(c))+92)) = aH
	bC = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bC
	cc = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cc
	bD = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = bD
	cd = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cd
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bF = *I(p.Add(a, u(s)))
	bG = Fn37211(m, c+216, c+144, c, aF, t, s)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto u
	}
	bI = *I(p.Add(a, u(s)))
	bJ = *I(p.Add(a, v(u(s))+4))
	y = bI + (bE - bF)
v:
	if y == bJ {
		goto w
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch bK + -3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
c:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	switch bP + -3 {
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
	br = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = br
	goto s
g:
	b0 = *I(p.Add(a, v(u(c))+276))
	aC = -24
	*I(p.Add(a, v(u(c))+276)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+284))
	aD = 1
	*I(p.Add(a, v(u(c))+284)) = b2 + aD
	Fn30981(m, c+252, aD)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = b3 + 1
	goto p
u:
	return 0
w:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	if bV != 0 {
		goto r
	}
	bW = *I(p.Add(a, v(u(c))+204))
	aA = -24
	*I(p.Add(a, v(u(c))+204)) = bW + aA
	bX = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = bX + aA
	bY = *I(p.Add(a, v(u(c))+212))
	aB = 1
	*I(p.Add(a, v(u(c))+212)) = bY + aB
	Fn30981(m, c+180, aB)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = bZ + 1
	goto t
x:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 2, 1))))
	if 247 < u((bN+-58)&255) {
		goto c
	}
	bO = 50
	*B(p.Add(a, v(u(ax))+2)) = b(bO)
	goto c
y:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 247 < u((bL+-58)&255) {
		goto c
	}
	bM = 50
	*B(p.Add(a, u(aw))) = b(bM)
	goto c
z:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 6, 1))))
	if 247 < u((bS+-58)&255) {
		goto d
	}
	bT = 50
	*B(p.Add(a, v(u(az))+6)) = b(bT)
	goto d
A:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if 247 < u((bQ+-58)&255) {
		goto d
	}
	bR = 50
	*B(p.Add(a, u(ay))) = b(bR)
	goto d
}
func Fn43571(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var n, e, o, q, r, k, d, s, t, w, x, b, y, z, A, C i
	var D, E, F, G, f, H, K, L, N, O, P, Q, R, l, S, T i
	var U, V, W, X, Y, c, Z, aa, ab, ac, g, ad, ae, af, h i
	var ag, ah, ai, aj j
	_ = K
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	ag = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if v(l1) <= v(ag) {
		c = 0
		goto b
	}
	k = l0 + 96
	d = 0
c:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	ah = m.T0[t].(func(*base.Module, i) j)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = ah
	x = i(*B(p.Add(a, v(u(l0))+272)))
	b = Fn43579(m, l0+80, k, x, e+15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 15 {
		goto e
	}
	if d == 0 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	f = Fn8999(m, b, 11011604, 11011612, 176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn43580(m, k, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	ai = m.T0[O].(func(*base.Module, i) j)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v(ai) < v(l1) {
		d = f
		goto c
	}
	c = f
b:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto g
	}
	h = c
d:
	m.G0 = e + 16
	return h
a:
	return 0
h:
	c = d
	goto b
e:
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	l = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	m.T0[U].(func(*base.Module, i))(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l == 35 {
		goto i
	}
	if l != 4 {
		c = d
		goto b
	}
i:
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	aj = m.T0[X].(func(*base.Module, i) j)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if v(aj) < v(l1) {
		goto c
	}
	goto h
g:
	g = 0
	if c == g {
		h = g
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	m.T0[ae].(func(*base.Module, i))(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = g
	goto d
}
func Fn43898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, b, n, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, x, aj i
	var e, ak, H, y, f, al, z, am, K, L, N, an, ao, ap, aq, o i
	var ar, as, A, O, at, P, au, c, av, aw, C, ax, ay, az, Q, D i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, R, aK, E, aL, aM, aN i
	var aO, aP, aQ, g, aR, q, aS, aT, aU, aV, aW, aX, r, aY, F, aZ i
	var G, a0, h, a1, a2, a3, a4, a5, a6, s, a7, T, a8, V, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, W, bl, bm, bn, bo, bp i
	var bq, br, bs, k, bt, bu, bv, bw, bx, by, bz, t, bA, bB, d, l i
	var bC, bD, bE, bF, bG, bH, bI, w i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, ac, av, aB, aD, aF, aH, aM, aP, a7, a9, bg, bj, bp, br, by
	_ = bH
	X = m.G0
	b = X - 384
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if n != 0 {
		goto k
	}
	Fn43894(m, b+208, l0, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9639(m, b+228, 304143, 38)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto l
	}
	bH = Fn43913(m, b+208)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	w = 2
g:
	m.G0 = b + 384
	return w
k:
	bK = *J(p.Add(a, v(u(l0))+44))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 8))) = bK
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+76)), 0, 4))) = ae
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+68)), 0, 8))) = bL
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	af = *I(p.Add(a, v(u(l0))+64))
	ag = Fn52745(m, af, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 96, 4)))
	if ai != 0 {
		goto m
	}
	x = *I(p.Add(a, v(u(b))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	e = m.T0[aj].(func(*base.Module, i) i)(m, l0+116)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	base.MemoryCopy(m, b+216, e+8, i(84))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = 11147356
	base.MemoryCopy(m, b+304, e+96, i(62))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 4))) = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 4)))
	y = *I(p.Add(a, v(u(e))+160))
	if H == y {
		goto h
	}
	f = H - y
	if -1 < f {
		goto n
	}
	Fn43585(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
l:
	ab = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = Fn43913(m, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
e:
	l = *I(p.Add(a, v(u(b))+16))
	if l == 0 {
		w = d
		goto g
	}
	bC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(i(-1))))
	if bC != 0 {
		w = d
		goto g
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 8, 4)))
	m.T0[bE].(func(*base.Module, i))(m, l)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn7929(m, l)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	w = d
	goto g
f:
	*I(p.Add(a, v(u(b))+296)) = L
	*I(p.Add(a, v(u(b))+208)) = 11147356
	t = *I(p.Add(a, v(u(b))+368))
	if t == 0 {
		goto o
	}
	*I(p.Add(a, v(u(b))+372)) = t
	bA = *I(p.Add(a, v(u(b))+376))
	Fn9018(m, t, bA-t)
	a = m.M
o:
	if o != 0 {
		d = 2
		goto e
	}
	bB = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+80)) = bB + 1
	d = 0
	goto e
p:
	by = Fn43913(m, b+24)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto f
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = g
	*I(p.Add(a, u(q))) = 10998896
	*J(p.Add(a, v(u(q))+4)) = 0
	*I(p.Add(a, v(u(b))+28)) = q
	br = Fn43897(m, l1, b+24)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+28))
	if k == 0 {
		goto f
	}
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(i(-1))))
	if bt != 0 {
		goto f
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 8, 4)))
	m.T0[bv].(func(*base.Module, i))(m, k)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn7929(m, k)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto f
r:
	bm = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bm {
		goto s
	}
	bn = *I(p.Add(a, v(u(b))+24))
	bo = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
s:
	bp = Fn43913(m, b+208)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	d = 2
	goto e
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = 0
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = W
	Fn43830(m, F, W)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = 1
	goto e
b:
	bi = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = Fn43899(m, b+12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
m:
	F = l0 + 64
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 96, 4)))
	if G == 0 {
		goto i
	}
	if G == 5 {
		goto i
	}
	Fn43894(m, b+208, l0, G)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	h = *I(p.Add(a, u(F)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 111, 1))))
	if a1 < 0 {
		goto t
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(h+108)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = a2
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(h+100)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = bQ
u:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	a7 = base.B2i32(s < 0)
	if s < 0 {
		goto v
	}
	T = b + 24
w:
	a8 = *I(p.Add(a, v(u(b))+28))
	if s < 0 {
		goto x
	}
	V = s
y:
	a9 = Fn9639(m, b+228, T, V)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto z
	}
	goto r
h:
	L = *I(p.Add(a, v(u(b))+296))
	N = 0
	*I(p.Add(a, v(u(b))+296)) = N
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 380, 4))) = an
	*I(p.Add(a, v(u(b))+204)) = N
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	aq = i(*B(p.Add(a, v(u(l0))+4)))
	o = Fn43988(m, ao, ap, b+208, aq, b+204)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	if o == 0 {
		goto A
	}
	as = *I(p.Add(a, v(u(x))+4))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 1))))
	O = o + -1
	if 16 < u(O) {
		P = 0
		goto B
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(O<<2)), 10999136, 4)))
	P = at
B:
	Fn43894(m, b+24, l0, P)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	c = b + 44
	av = Fn9639(m, c, 1521991, 30)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if 43 < u(A) {
		D = 258358
		goto C
	}
	C = Fn52568(m, A)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if az < 0 {
		goto D
	}
	Q = C
E:
	D = Q
C:
	aA = Fn9478(m, D)
	a = m.M
	aB = Fn9639(m, c, D, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	aD = Fn9639(m, c, 1476966, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	aF = Fn8119(m, c, A)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	aH = Fn9639(m, c, 1548842, 3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+20)) = o
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	R = aJ + -1
	if 16 < u(R) {
		E = 0
		goto F
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(R<<2)), 11000264, 4)))
	E = aK
F:
	aL = Fn9478(m, E)
	a = m.M
	aM = Fn9639(m, c, E, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	goto p
n:
	z = Fn9012(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+368)) = z
	K = z + f
	*I(p.Add(a, v(u(b))+376)) = K
	if f == 0 {
		goto G
	}
	base.MemoryCopy(m, z, y, f)
G:
	*I(p.Add(a, v(u(b))+372)) = K
	goto h
d:
	aX = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 4))) = L
	*I(p.Add(a, v(u(b))+208)) = 11147356
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 4)))
	if r == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = r
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 4)))
	Fn9018(m, r, aY-r)
	a = m.M
H:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto b
A:
	g = *I(p.Add(a, v(u(b))+204))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	bN = *J(p.Add(a, v(u(l0))+72))
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 32, 8))) = bN
	*I(p.Add(a, v(u(b))+24)) = g
	q = Fn9012(m, 16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto I
	}
	goto q
c:
	aO = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = Fn43913(m, b+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto d
D:
	Q = ay
	goto E
I:
	aT = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	m.T0[aV].(func(*base.Module, i))(m, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto d
j:
	bf = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bg = Fn43913(m, b+208)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto b
t:
	a3 = *I(p.Add(a, v(u(h))+100))
	a4 = *I(p.Add(a, v(u(h))+104))
	Fn7948(m, b+24, a3, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto j
	}
	goto u
z:
	bb = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < bc {
		goto J
	}
	bd = *I(p.Add(a, v(u(b))+24))
	be = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, bd, be&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto j
v:
	T = a6
	goto w
x:
	V = a8
	goto y
}
func Fn44226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, a4, c, h, a5, a6, a7, ab, ac, ad, a8, a9, ae, af, ag, ba i
	var ah, ai, bb, bc, l, bd, A, be, bf, bg, bh, bi, bj, bk, bl, O i
	var aj, e, n, C, o, bm, ak, bn, bo, al, bp, bq, br, am, bs, an i
	var bt, bu, ao, bv, bw, bx, ap, aq, by, D, E, q, bz, bA, bB, ar i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, P, bN, as, bO, bP i
	var bQ, at, au, av, bR, bS, aw, ax, bT, Q, bU, ay, bV, bW, az, bX i
	var d, bY, aA, bZ, b0, aB, b1, aC, f, F, r, b2, aD, b3, R, aE i
	var b4, aF, b5, b6, s, b7, aG, aH, b8, b9, aI, aJ, ca, cb, cc, S i
	var aK, t, cd, T, ce, G, cf, cg, aL, aM, ch, aN, U, aO, ci, aP i
	var cj, ck, cl, aQ, H, cm, aR, w, cn, co, K, cp, aS, cq, aT, aU i
	var cr, cs, ct, aV, cu, cv, aW, cw, cx, aX, cy, V, W, cz, cA, cB i
	var cC, X, cD, cE, cF, g, aY, aZ, Y, L, cG, k, x, a0, cH, cI i
	var cJ, cK, cL, a1, cM, cN, N, Z, cO, a2, a3, y, z i
	var cP, cQ j
	_, _, _ = be, cq, cK
	aa = 0
	a4 = m.G0
	c = a4 - 16
	m.G0 = c
	h = Fn45057(m, l0, aa, aa)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a7
	ab = *I(p.Add(a, v(u(l0))+136))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 304, 4)))
	if ad == 0 {
		goto p
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 56, 4)))
	a9 = *I(p.Add(a, v(u(ac))+128))
	base.MemoryCopy(m, a8, a9, ad)
p:
	ae = l0 + 140
	af = 0
	ag = Fn44204(m, l0, l1, ae, af, af)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ag == 0 {
		goto q
	}
	if h == 0 {
		goto r
	}
	ah = *I(p.Add(a, u(h)))
	if ah == 0 {
		goto s
	}
	Fn9058(m, ah)
	a = m.M
s:
	ai = *I(p.Add(a, v(u(h))+4))
	if ai == 0 {
		goto t
	}
	Fn9058(m, ai)
	a = m.M
t:
	Fn9058(m, h)
	a = m.M
r:
	y = c
	z = ag
b:
	m.G0 = y + 16
	return z
a:
	return 0
q:
	bb = *I(p.Add(a, v(u(h))+4))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4))) = bc
	l = l0 + 172
	bd = *I(p.Add(a, v(u(l0))+136))
	A = l0 + 156
	be = Fn45058(m, l, bd, A, h)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	if 63 < u(bg) {
		goto h
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	bi = *I(p.Add(a, v(u(l0))+136))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 56, 4)))
	bk = *I(p.Add(a, v(u(l0))+296))
	Fn16211(m, bh, bj, bk, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	O = l0 + 304
	aj = *I(p.Add(a, v(u(l0))+304))
	if aj != 0 {
		goto u
	}
	D = O
	E = O
e:
	q = Fn9012(m, 20)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = D
	bA = *I(p.Add(a, v(u(l0))+320))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = bA
	bB = *I(p.Add(a, v(u(l0))+300))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	if ar == 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+300)) = ar
v:
	bC = *I(p.Add(a, v(u(l0))+304))
	Fn13373(m, bC, q)
	a = m.M
	bD = *I(p.Add(a, v(u(l0))+308))
	*I(p.Add(a, v(u(l0))+308)) = bD + 1
	bE = *I(p.Add(a, v(u(l0))+64))
	bF = *I(p.Add(a, v(u(l0))+296))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	bH = Fn13858(m, bE+4, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+320)) = bH
h:
	bJ = *I(p.Add(a, u(l0)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 84, 4)))
	bL = m.T0[bK].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 31 {
		goto w
	}
	P = *I(p.Add(a, v(u(l0))+136))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 304, 4)))
	if as == 0 {
		goto x
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 60, 4)))
	bP = *I(p.Add(a, v(u(P))+56))
	base.MemoryCopy(m, bO, bP, as)
x:
	bQ = *I(p.Add(a, v(u(l0))+284))
	*I(p.Add(a, v(u(l0))+280)) = bQ
	at = *I(p.Add(a, v(u(l0))+136))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 304, 4)))
	if av == 0 {
		goto y
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 56, 4)))
	bS = *I(p.Add(a, v(u(au))+128))
	base.MemoryCopy(m, bR, bS, av)
y:
	aw = 1
	ax = Fn44204(m, l0, l1, l0+204, aw, aw)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+136))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 304, 4)))
	if ay == 0 {
		goto z
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 56, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 60, 4)))
	base.MemoryCopy(m, bV, bW, ay)
z:
	if ax != 0 {
		y = c
		z = ax
		goto b
	}
w:
	az = *I(p.Add(a, v(u(l0))+284))
	bX = *I(p.Add(a, v(u(l0))+276))
	if u(az) < u(bX) {
		y = c
		z = 0
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+136))
	bY = *I(p.Add(a, v(u(l0))+280))
	aA = Fn44222(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if aA != 0 {
		N = aA
		Z = 0
		goto i
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 444, 4)))
	b1 = *I(p.Add(a, v(u(l0))+292))
	aC = 0
	f = aC
	F = aC
j:
	r = Fn44221(m, l0, base.B2i32(F == 0))
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = r
	if r == 134 {
		g = f
		goto c
	}
	if r == 120 {
		goto A
	}
	if r != 0 {
		k = r
		x = f
		goto f
	}
	aD = Fn45061(m, l, d, A)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = aD
	R = aD
	aE = 0
B:
	b4 = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 304, 4)))
	if aF == 0 {
		goto C
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	b6 = *I(p.Add(a, v(u(d))+56))
	base.MemoryCopy(m, b5, b6, aF)
C:
	if R == 0 {
		U = aE
		goto D
	}
	s = R
E:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 8)))
	*J(p.Add(a, v(u(l0))+280)) = cP
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 304, 4)))
	if aH == 0 {
		goto F
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	b9 = *I(p.Add(a, v(u(aG))+128))
	base.MemoryCopy(m, b8, b9, aH)
F:
	aI = 0
	aJ = Fn44204(m, l0, l1, ae, aI, aI)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aJ != 0 {
		k = aJ
		x = f
		goto f
	}
	cb = Fn44224(m, d, A)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto G
	}
	S = c + 4
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if aK != 0 {
		goto H
	}
I:
	aN = *I(p.Add(a, v(u(c))+4))
	if aN != 0 {
		s = aN
		goto E
	}
	U = 0
D:
	*I(p.Add(a, v(u(c))+8)) = U
	V = 1
	W = U
k:
	cz = *I(p.Add(a, u(l0)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 84, 4)))
	cB = m.T0[cA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if V != 0 {
		g = f
		goto c
	}
	if (base.B2i32(cB != 31)|base.B2i32(u(aB) < 64)&base.B2i32(b1 == aB))&1 != 0 {
		g = f
		goto c
	}
	X = Fn45061(m, l, d, A)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = X
	if X != 0 {
		R = X
		aE = W
		goto B
	}
	g = f
c:
	aY = *I(p.Add(a, v(u(l0))+192))
	if aY <= g {
		L = g
		goto d
	}
	if aY == 0 {
		L = g
		goto d
	}
	aZ = F + 1
	Y = *I(p.Add(a, v(u(c))+8))
	if Y == 0 {
		f = g
		F = aZ
		goto j
	}
	if Y == 134 {
		f = g
		F = aZ
		goto j
	}
	k = Y
	x = g
f:
	if k == 0 {
		goto l
	}
	if k == 134 {
		goto l
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 48, 4)))
	m.T0[cI].(func(*base.Module, i, i, i))(m, a0, k, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn44220(m, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	N = k
	Z = x
i:
	cO = *I(p.Add(a, v(u(l0))+192))
	if Z < cO {
		y = c
		z = N
		goto b
	}
	a2 = c
	a3 = N
J:
	*I(p.Add(a, v(u(l0))+284)) = az
	*I(p.Add(a, v(u(l0))+280)) = bY
	y = a2
	z = a3
	goto b
u:
	n = aj
	o = O
	e = n
	C = o
m:
	bm = *I(p.Add(a, v(u(l0))+312))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	bo = *I(p.Add(a, v(u(l0))+320))
	al = *I(p.Add(a, u(ak)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bq = Fn16218(m, bn, bo, al, bp, al)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if -1 < bq {
		goto K
	}
	am = *I(p.Add(a, u(e)))
	if am != 0 {
		n = am
		o = e
		e = n
		C = o
		goto m
	}
	D = e
	E = e
	goto e
L:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if by != 0 {
		goto h
	}
	D = e
	E = C
	goto e
K:
	bs = *I(p.Add(a, v(u(l0))+312))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 52, 4)))
	bu = *I(p.Add(a, v(u(e))+16))
	ao = *I(p.Add(a, u(an)))
	bv = *I(p.Add(a, v(u(l0))+320))
	bw = Fn16218(m, bt, bu, ao, bv, ao)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if -1 < bw {
		goto L
	}
	ap = e + 4
	aq = *I(p.Add(a, v(u(e))+4))
	if aq != 0 {
		n = aq
		o = ap
		e = n
		C = o
		goto m
	}
	D = e
	E = ap
	goto e
d:
	cG = *I(p.Add(a, v(u(c))+8))
	k = cG
	x = L
	goto f
A:
	cE = Fn44216(m, l0, l1, c+8)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		L = f
		goto d
	}
	g = f + 1
	goto c
G:
	aO = 0
	*I(p.Add(a, v(u(c))+8)) = aO
	ci = *I(p.Add(a, u(d)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 304, 4)))
	if aP == aO {
		goto M
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	base.MemoryCopy(m, cj, ck, aP)
M:
	cl = *I(p.Add(a, v(u(s))+4))
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 8)))
	*J(p.Add(a, v(u(l0))+280)) = cQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s
	aQ = *I(p.Add(a, u(s)))
	H = Fn45062(m, l, aQ)
	a = m.M
	if H == 0 {
		goto g
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aR = H
N:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if w == 0 {
		goto O
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if cn == cm {
		aR = w
		goto N
	}
O:
	if H == w {
		goto g
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	K = H
P:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	if cp == co {
		goto Q
	}
	aS = *I(p.Add(a, u(K)))
	if aS != w {
		K = aS
		goto P
	}
g:
	aT = *I(p.Add(a, v(u(l0))+136))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 44, 4)))
	if aU != 0 {
		goto R
	}
	cr = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(aT))+44)) = cr
R:
	cs = *I(p.Add(a, u(l0)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 104, 4)))
	aV = m.T0[ct].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(cv)), 44, 4))) = aU
	*I(p.Add(a, v(u(c))+8)) = aV
	if aV != 0 {
		goto S
	}
	aW = 0
	V = aW
	W = aW
	goto k
H:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 1))))
	if cd != 1 {
		goto n
	}
	T = 0
	*B(p.Add(a, v(u(t))+8)) = b(T)
	ce = *I(p.Add(a, v(u(t))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	*I(p.Add(a, v(u(t))+4)) = T
	if G == T {
		goto o
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	cg = *I(p.Add(a, u(t)))
	if cf != cg {
		goto o
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	*I(p.Add(a, u(S))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	ch = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 1))) = b(ch)
	*I(p.Add(a, v(u(aM))+4)) = G
n:
	goto I
o:
	*I(p.Add(a, u(S))) = 0
	goto n
Q:
	cq = Fn45065(m, l, K)
	a = m.M
	goto g
S:
	cw = Fn44216(m, l0, l1, c+8)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		L = f
		goto d
	}
	aX = *I(p.Add(a, v(u(c))+8))
	Fn44215(m, l0, l1, aX)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	V = 0
	W = aX
	goto k
l:
	a1 = Fn44220(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *I(p.Add(a, v(u(l0))+192))
	if a1|cN != 0 {
		N = a1
		Z = x
		goto i
	}
	a2 = c
	a3 = 0
	goto J
}
func Fn45795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var s u
	a := m.M
	var ac, az, b, aA, ad, aB, aC, aD, aE, aF, aG, t, w, aH, aI, c i
	var aJ, aK, x, ae, aL, y, af, f, ag, z, aM, aN, aO, ah, h, aP i
	var A, C, aQ, aR, D, ai, q, aj, E, ak, F, aS, G, H, aT, K i
	var L, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, N i
	var O, a8, a9, ba, o, al, bb, bc, d, bd, be, P, am, bf, Q, an i
	var g, ao, R, bg, bh, bi, ap, l, bj, S, T, bk, bl, V, aq, r i
	var ar, W, as, X, bm, Y, Z, bn, aa, ab, bo, bp, bq, br, bs, bt i
	var bu, bv, bw, bx, e, by, at, au, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, av, bJ, bK, bL, bM, bN, aw, bO, bP, bQ, ax, bR, bS, bT i
	var ay, bU, n, bV i
	var bW, bX j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aC, aF, aI, aY, a1, a6, a9, bs, bv, bD, bE, bK, bP, bS, bV
	ac = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = ac
	if l2 == ac {
		goto f
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aA&15 != 0 {
		goto q
	}
	ad = 0
	aB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l2, i(4), 4))), base.Ui32(ad), base.Ui32(i(10))))
	if aB == ad {
		goto f
	}
q:
	aC = Fn9547(m, l2, 0)
	a = m.M
f:
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	if aD != 0 {
		goto r
	}
	if l4 == 0 {
		goto g
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if aE != 0 {
		goto s
	}
	aF = Fn9521(m, l4, -1)
	a = m.M
g:
	c = Fn9626(m, b+44)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = 0
	ae = Fn64572(m, aK, 65536, x, x)
	a = m.M
	if ae == x {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 1
t:
	aL = *I(p.Add(a, u(c)))
	y = 0
	af = Fn64572(m, aL, 2, y, y)
	a = m.M
	if af == y {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 10546
u:
	f = 35
v:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[33]))), 0, 1))))
	if ag == 47 {
		goto h
	}
	if ag == 92 {
		goto h
	}
	f = f + -1
	goto v
b:
	if l2 == 0 {
		goto w
	}
	bV = Fn9550(m, l2)
	a = m.M
w:
	m.G0 = b + 64
	return n
c:
	n = 1
	goto b
x:
	bS = Fn9629(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ay = 0
	Fn52178(m, 1200, ay, ay)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto c
r:
	a3 = 0
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l5, i(0), 4)))))
	if a4 == a3 {
		goto y
	}
	if l4 == 0 {
		goto i
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if a5 != 0 {
		goto z
	}
	a6 = Fn9521(m, l4, -1)
	a = m.M
i:
	*I(p.Add(a, v(u(b))+32)) = l7 + 1516
	Fn52178(m, 3081, 0, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
s:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if aG == 0 {
		goto A
	}
	t = l4 + 8
B:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(w), base.Ui32(w+1)))
	if w != aH {
		goto B
	}
	aI = Fn9368(m, t, 2147483647)
	a = m.M
A:
	goto g
a:
	return 0
h:
	z = 0
	if (f+-3)&-5 != 17 {
		h = z
		goto d
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[34]))), 0, 1))))
	if aM != 112 {
		h = z
		goto d
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[35]))), 0, 1))))
	if aN != 108 {
		h = z
		goto d
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[36]))), 0, 1))))
	if aO == 95 {
		goto C
	}
	ah = 0
D:
	h = ah
d:
	if h == 0 {
		goto j
	}
	aP = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aP, 512, A, A)
	a = m.M
	if C == A {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = h
	aQ = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = aQ
j:
	aR = *I(p.Add(a, u(c)))
	D = 0
	ai = Fn64572(m, aR, 128, D, D)
	a = m.M
	if ai == D {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1999
E:
	q = 31
F:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[36]))), 0, 1))))
	if aj == 47 {
		goto k
	}
	if aj == 92 {
		goto k
	}
	E = -1
	ak = q + E
	if ak != E {
		q = ak
		goto F
	}
	F = E
G:
	aS = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, aS, 64, G, G)
	a = m.M
	if H == G {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 30 - F
	*I(p.Add(a, u(H))) = F + 519067
H:
	aT = *I(p.Add(a, u(c)))
	K = 0
	L = Fn64572(m, aT, 256, K, K)
	a = m.M
	if L == K {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 18
	*I(p.Add(a, u(L))) = 489877
I:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i) i)(m, l7, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto l
	}
	*I(p.Add(a, u(b))) = aW
	aY = Fn9627(m, c, 10546, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto l
	}
	goto x
C:
	ah = 305676
	goto D
l:
	a0 = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = Fn9629(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto a
k:
	F = q
	goto G
y:
	o = 0
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l6, i(0), 4)))))
	bb = Fn61424(m, l0, o, b+60, 17704384, l1, l7)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto J
	}
	d = Fn9626(m, b+44)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = 0
	am = Fn64572(m, be, 65536, P, P)
	a = m.M
	if am == P {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 1
K:
	bf = *I(p.Add(a, u(d)))
	Q = 0
	an = Fn64572(m, bf, 2, Q, Q)
	a = m.M
	if an == Q {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 10547
L:
	g = 35
M:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[33]))), 0, 1))))
	if ao == 47 {
		goto m
	}
	if ao == 92 {
		goto m
	}
	g = g + -1
	goto M
z:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if a7 == 0 {
		goto N
	}
	N = l4 + 8
O:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	a8 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4))), base.Ui32(O), base.Ui32(O+1)))
	if O != a8 {
		goto O
	}
	a9 = Fn9368(m, N, 2147483647)
	a = m.M
N:
	goto i
P:
	bP = Fn9629(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ax = 0
	Fn52178(m, 1202, ax, ax)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto c
J:
	if l3 == 0 {
		n = o
		goto b
	}
	if l4 == 0 {
		n = o
		goto b
	}
	bx = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(bx+384)), 0, 4)))
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l6, i(0), 4)))))
	if al != by {
		n = o
		goto b
	}
	if e == 0 {
		n = o
		goto b
	}
Q:
	at = 9359917
	*I(p.Add(a, v(u(b))+56)) = at
	au = 0
	*I(p.Add(a, v(u(b))+52)) = au
	*I(p.Add(a, v(u(b))+48)) = at
	*I(p.Add(a, v(u(b))+44)) = au
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	m.T0[bA].(func(*base.Module, i, i, i, i, i, i, i, i))(m, e, l4, l3, 14769760, b+44, 489877, 519066, 2025)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(6288), 4)))))
	if bC == 0 {
		bD = Fn9520(m, l4, l3, 0)
		a = m.M
	}
	bE = Fn9550(m, l3)
	a = m.M
	bF = *I(p.Add(a, u(e)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 12, 4)))
	m.T0[bG].(func(*base.Module, i, i, i, i, i))(m, e, b+44, 489877, 519066, 2035)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if bI&15 != 0 {
		goto R
	}
	av = 0
	bJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l3, i(4), 4))), base.Ui32(av), base.Ui32(i(10))))
	if bJ == av {
		goto S
	}
R:
	bK = Fn9547(m, l3, 0)
	a = m.M
S:
	bL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(6288), 4)))))
	if bL != 0 {
		goto T
	}
	bM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l6, i(0), 4)))))
	if al == bM {
		goto Q
	}
	n = 0
	goto b
m:
	R = 0
	if (g+-3)&-5 != 17 {
		l = R
		goto e
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[34]))), 0, 1))))
	if bg != 112 {
		l = R
		goto e
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[35]))), 0, 1))))
	if bh != 108 {
		l = R
		goto e
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[36]))), 0, 1))))
	if bi == 95 {
		goto U
	}
	ap = 0
V:
	l = ap
e:
	if l == 0 {
		goto n
	}
	bj = *I(p.Add(a, u(d)))
	S = 0
	T = Fn64572(m, bj, 512, S, S)
	a = m.M
	if T == S {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = l
	bk = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = bk
n:
	bl = *I(p.Add(a, u(d)))
	V = 0
	aq = Fn64572(m, bl, 128, V, V)
	a = m.M
	if aq == V {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 2014
W:
	r = 31
X:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[36]))), 0, 1))))
	if ar == 47 {
		goto o
	}
	if ar == 92 {
		goto o
	}
	W = -1
	as = r + W
	if as != W {
		r = as
		goto X
	}
	X = W
Y:
	bm = *I(p.Add(a, u(d)))
	Y = 0
	Z = Fn64572(m, bm, 64, Y, Y)
	a = m.M
	if Z == Y {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 30 - X
	*I(p.Add(a, u(Z))) = X + 519067
Z:
	bn = *I(p.Add(a, u(d)))
	aa = 0
	ab = Fn64572(m, bn, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 18
	*I(p.Add(a, u(ab))) = 489877
aa:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	bq = m.T0[bp].(func(*base.Module, i, i) i)(m, l7, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+16)) = bq
	bs = Fn9627(m, d, 10547, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto p
	}
	goto P
U:
	ap = 305676
	goto V
p:
	bu = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bv = Fn9629(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
o:
	X = r
	goto Y
T:
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(6288), 4)))))
	aw = 0
	Fn52178(m, bN, aw, aw)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn49950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, d, H, P, Q, c, R, e, T, n, U, o, V, k, l, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, q, ah, r, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, s, au, t, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, w, aH, x, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, y, aU, z, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, a6, A, a7, C, a8, a9, f, ba, bb, D, bc i
	var K, bd, L, G, be, N, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo i
	var bp, bq, br, bs, bt, bu, E, bv, bw, bx, by, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ, F, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var g, h, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj j
	var ck, cl j
	_ = bc
	O = m.G0
	d = O - 48
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = H
	P = *I(p.Add(a, base.MemoryEA(m, v(u(H+-60)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 4))) = Q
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
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(R)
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
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))) = b(T)
	n = Fn11138(m, d+36, 927126)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = Fn11138(m, d+24, 1008258)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	k = l0 + 120
	l = l0 + 132
	Fn46625(m, c, 0, n, o, k, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto j
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, u(o)))
	Fn9058(m, ae)
	a = m.M
k:
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < af {
		goto l
	}
	ag = *I(p.Add(a, u(n)))
	Fn9058(m, ag)
	a = m.M
l:
	q = Fn11138(m, d+36, 784995)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = Fn11138(m, d+24, 1057755)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	Fn46625(m, c, 1, q, r, k, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto m
	}
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aq {
		goto n
	}
	ar = *I(p.Add(a, u(r)))
	Fn9058(m, ar)
	a = m.M
n:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < as {
		goto o
	}
	at = *I(p.Add(a, u(q)))
	Fn9058(m, at)
	a = m.M
o:
	s = Fn11138(m, d+36, 853328)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = Fn11138(m, d+24, 290059)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	Fn46625(m, c, 2, s, t, k, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto p
	}
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aD {
		goto q
	}
	aE = *I(p.Add(a, u(t)))
	Fn9058(m, aE)
	a = m.M
q:
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aF {
		goto r
	}
	aG = *I(p.Add(a, u(s)))
	Fn9058(m, aG)
	a = m.M
r:
	w = Fn11138(m, d+36, 788738)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	x = Fn11138(m, d+24, 1003899)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	Fn46625(m, c, 3, w, x, k, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto s
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < aQ {
		goto t
	}
	aR = *I(p.Add(a, u(x)))
	Fn9058(m, aR)
	a = m.M
t:
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aS {
		goto u
	}
	aT = *I(p.Add(a, u(w)))
	Fn9058(m, aT)
	a = m.M
u:
	y = Fn11138(m, d+36, 775977)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	z = Fn11138(m, d+24, 1077961)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto f
	}
	Fn46625(m, c, 4, y, z, k, l)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto v
	}
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < a3 {
		goto w
	}
	a4 = *I(p.Add(a, u(z)))
	Fn9058(m, a4)
	a = m.M
w:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < a5 {
		goto x
	}
	a6 = *I(p.Add(a, u(y)))
	Fn9058(m, a6)
	a = m.M
x:
	A = Fn11138(m, d+36, 952999)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	C = Fn11138(m, d+12, 1020120)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto g
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 14840756, 4)))
	f = Fn11138(m, d, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	bc = base.B2i32(D < 0)
	if D < 0 {
		goto y
	}
	K = f
z:
	bd = *I(p.Add(a, v(u(f))+4))
	if D < 0 {
		goto A
	}
	L = D
B:
	G = Fn12956(m, C, K, L)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto i
	}
	N = G + 8
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4))) = bf
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = cg
	*J(p.Add(a, u(G))) = 0
	*I(p.Add(a, u(N))) = 0
	Fn46625(m, c, 5, A, d+24, k, l)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto C
	}
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bY {
		goto D
	}
	bZ = *I(p.Add(a, v(u(d))+24))
	Fn9058(m, bZ)
	a = m.M
D:
	b0 = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < b0 {
		goto E
	}
	b1 = *I(p.Add(a, u(f)))
	Fn9058(m, b1)
	a = m.M
E:
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < b2 {
		goto F
	}
	b3 = *I(p.Add(a, u(C)))
	Fn9058(m, b3)
	a = m.M
F:
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < b4 {
		goto G
	}
	b5 = *I(p.Add(a, u(A)))
	Fn9058(m, b5)
	a = m.M
G:
	m.G0 = d + 48
	return l0
a:
	bt = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bu = m.G0
	E = bu - 16
	m.G0 = E
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = l0 + 296
	Fn23093(m, E+12)
	a = m.M
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	Fn46651(m, l0+284, bv)
	a = m.M
	bw = *I(p.Add(a, v(u(e))+116))
	Fn46652(m, l0+272, bw)
	a = m.M
	bx = *I(p.Add(a, v(u(e))+104))
	Fn46651(m, l0+260, bx)
	a = m.M
	by = *I(p.Add(a, v(u(e))+92))
	Fn46652(m, l0+248, by)
	a = m.M
	bz = *I(p.Add(a, v(u(e))+80))
	Fn46651(m, l0+236, bz)
	a = m.M
	bA = *I(p.Add(a, v(u(e))+68))
	Fn46652(m, l0+224, bA)
	a = m.M
	bB = *I(p.Add(a, v(u(e))+56))
	Fn46651(m, l0+212, bB)
	a = m.M
	bC = *I(p.Add(a, v(u(e))+44))
	Fn46652(m, l0+200, bC)
	a = m.M
	bD = i(*S(p.Add(a, v(u(e))+39)))
	if -1 < bD {
		goto H
	}
	bE = *I(p.Add(a, v(u(e))+28))
	Fn9058(m, bE)
	a = m.M
H:
	bF = i(*S(p.Add(a, v(u(e))+27)))
	if -1 < bF {
		goto I
	}
	bG = *I(p.Add(a, v(u(e))+16))
	Fn9058(m, bG)
	a = m.M
I:
	bH = i(*S(p.Add(a, v(u(e))+15)))
	if -1 < bH {
		goto J
	}
	bI = *I(p.Add(a, v(u(e))+4))
	Fn9058(m, bI)
	a = m.M
J:
	m.G0 = E + 16
	bJ = m.G0
	F = bJ - 16
	m.G0 = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = l0 + 144
	Fn23093(m, F+12)
	a = m.M
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+132, bK)
	a = m.M
	bL = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+120, bL)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+108, bM)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+96, bN)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+84, bO)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+72, bP)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+60, bQ)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+48, bR)
	a = m.M
	bS = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bS {
		goto K
	}
	bT = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bT)
	a = m.M
K:
	bU = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bU {
		goto L
	}
	bV = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bV)
	a = m.M
L:
	bW = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bW {
		goto M
	}
	bX = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bX)
	a = m.M
M:
	m.G0 = F + 16
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	return 0
b:
	aa = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ab {
		goto N
	}
	ac = *I(p.Add(a, u(n)))
	Fn9058(m, ac)
	a = m.M
N:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
j:
	X = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < Y {
		goto O
	}
	Z = *I(p.Add(a, u(o)))
	Fn9058(m, Z)
	a = m.M
O:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto b
c:
	an = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < ao {
		goto P
	}
	ap = *I(p.Add(a, u(q)))
	Fn9058(m, ap)
	a = m.M
P:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto a
m:
	ak = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < al {
		goto Q
	}
	am = *I(p.Add(a, u(r)))
	Fn9058(m, am)
	a = m.M
Q:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto c
d:
	aA = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aB {
		goto R
	}
	aC = *I(p.Add(a, u(s)))
	Fn9058(m, aC)
	a = m.M
R:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto a
p:
	ax = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < ay {
		goto S
	}
	az = *I(p.Add(a, u(t)))
	Fn9058(m, az)
	a = m.M
S:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto d
e:
	aN = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aO {
		goto T
	}
	aP = *I(p.Add(a, u(w)))
	Fn9058(m, aP)
	a = m.M
T:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
s:
	aK = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < aL {
		goto U
	}
	aM = *I(p.Add(a, u(x)))
	Fn9058(m, aM)
	a = m.M
U:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto e
f:
	a0 = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < a1 {
		goto V
	}
	a2 = *I(p.Add(a, u(y)))
	Fn9058(m, a2)
	a = m.M
V:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
v:
	aX = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < aY {
		goto W
	}
	aZ = *I(p.Add(a, u(z)))
	Fn9058(m, aZ)
	a = m.M
W:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto f
g:
	bq = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < br {
		goto X
	}
	bs = *I(p.Add(a, u(A)))
	Fn9058(m, bs)
	a = m.M
X:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
h:
	bn = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bo {
		goto Y
	}
	bp = *I(p.Add(a, u(C)))
	Fn9058(m, bp)
	a = m.M
Y:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto g
i:
	bk = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bl {
		goto Z
	}
	bm = *I(p.Add(a, u(f)))
	Fn9058(m, bm)
	a = m.M
Z:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto h
y:
	K = bb
	goto z
A:
	L = bd
	goto B
C:
	bh = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bi {
		goto aa
	}
	bj = *I(p.Add(a, v(u(d))+24))
	Fn9058(m, bj)
	a = m.M
aa:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto i
}
func Fn52676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, o, c, aN, L, aO, aP, r, Z, n, k, aa, ab, q, ac, aQ i
	var N, O, aR, P, A, d, f, aS, aT, w, ad, s, C, aU, ae, af i
	var Q, t, aV, ag, aW, aX, R, aY, S, T, ah, l, aZ, D, x, ai i
	var V, aj, ak, W, X, al, am, an, ao, a0, ap, a1, a2, aq, ar, as i
	var a3, a4, at, au, av, a5, aw, a6, a7, a8, ax, E, a9, F, ba, G i
	var bb, bc, ay, az, g i
	var y, aA, bd, be, bf, bg, aB, K, e, aC, aD, aE, z, aF, aG, aH j
	var aI, aJ, aK, aL, bh, Y, bi j
	_, _ = aS, aU
	aM = m.G0
	o = aM - 16
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = l1
	c = Fn52576(m, l0, o+12, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 0
	*J(p.Add(a, v(u(c))+96)) = 0
	*I(p.Add(a, u(c))) = 11147672
	L = c + 120
	base.MemoryFill(m, L, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 0
	*J(p.Add(a, v(u(c))+156)) = 9223372034707292159
	aO = i(*B(p.Add(a, v(u(c))+82)))
	if aO != 1 {
		goto j
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	r = *I(p.Add(a, v(u(c))+56))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP+r+-1)), 0, 1))))
	*I(p.Add(a, v(u(c))+92)) = r
	y = *J(p.Add(a, v(u(c))+24))
	n = *I(p.Add(a, v(u(c))+12))
	k = *I(p.Add(a, v(u(c))+8))
	aA = y - base.I64_extend_i32_s(n-k)
	if Z != 6 {
		goto k
	}
	if u(n) < u(k) {
		goto l
	}
	if 3 < v(aA) {
		goto m
	}
l:
	*J(p.Add(a, v(u(c))+96)) = 0
a:
	az = 163899
	*I(p.Add(a, v(u(c))+32)) = az
	g = az
b:
	*B(p.Add(a, v(u(c))+82)) = b(base.B2i32(g == 0))
j:
	m.G0 = o + 16
	return c
e:
	return 0
f:
	ac = *I(p.Add(a, v(u(c))+32))
	if ac != 0 {
		g = ac
		goto b
	}
	if u(q) < u(k) {
		goto n
	}
	if 1 < v(y-base.I64_extend_i32_s(q-k)) {
		goto o
	}
n:
	aQ = 0
	*H(p.Add(a, v(u(c))+104)) = h(aQ)
	goto a
k:
	if u(n) < u(k) {
		goto p
	}
	if 5 < v(aA) {
		goto q
	}
p:
	*J(p.Add(a, v(u(c))+96)) = 0
	goto a
m:
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	aa = n + 4
	*I(p.Add(a, v(u(c))+12)) = aa
	*J(p.Add(a, v(u(c))+96)) = bd
	q = aa
	goto f
q:
	be = j(*H(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 2))))
	bf = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	ab = n + 6
	*I(p.Add(a, v(u(c))+12)) = ab
	*J(p.Add(a, v(u(c))+96)) = bf | be<<32
	q = ab
	goto f
o:
	N = c + 144
	O = c + 132
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	*H(p.Add(a, v(u(c))+104)) = h(aR)
	P = q + 2
	*I(p.Add(a, v(u(c))+12)) = P
	if Z != 10 {
		goto g
	}
	if u(P) < u(k) {
		goto a
	}
	if v(y-base.I64_extend_i32_s(P-k)) <= 1 {
		goto a
	}
	bg = j(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 2))))
	A = q + 4
	*I(p.Add(a, v(u(c))+12)) = A
	if u(A) < u(k) {
		goto r
	}
	aB = base.I64_extend_i32_s(A - k)
s:
	K = aB + (bg+4294967294)&4294967295
	d = k
	f = A
	e = y
t:
	aC = base.I64_extend_i32_s(f - d)
	aS = base.B2i32(u(f) < u(d))
	if u(f) < u(d) {
		goto u
	}
	aD = aC
v:
	if v(K) <= v(aD) {
		goto g
	}
	if u(f) < u(d) {
		goto a
	}
	if e == aC {
		goto a
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	w = f + 1
	*I(p.Add(a, v(u(c))+12)) = w
	ad = *I(p.Add(a, v(u(c))+32))
	if ad != 0 {
		g = ad
		goto b
	}
	switch aT {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if v(K) < v(e) {
		goto y
	}
	*I(p.Add(a, v(u(c))+32)) = 163862
c:
	aI = *J(p.Add(a, v(u(c))+24))
	S = *I(p.Add(a, v(u(c))+12))
	T = *I(p.Add(a, v(u(c))+8))
	if u(S) < u(T) {
		goto z
	}
	aJ = base.I64_extend_i32_s(S - T)
A:
	if v(aJ) <= v(K) {
		d = T
		f = S
		e = aI
		goto t
	}
	ah = 236173
	*I(p.Add(a, v(u(c))+32)) = ah
	g = ah
	goto b
h:
	ay = 163862
	*I(p.Add(a, v(u(c))+32)) = ay
	g = ay
	goto b
B:
	bc = *I(p.Add(a, v(u(c))+32))
	g = bc
	goto b
d:
	a8 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	if ax == 0 {
		goto C
	}
	Fn9058(m, ax)
	a = m.M
	*I(p.Add(a, v(u(c))+164)) = 0
C:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if E == 0 {
		goto D
	}
	*I(p.Add(a, v(u(c))+148)) = E
	a9 = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, E, a9-E)
	a = m.M
D:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if F == 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+136)) = F
	ba = *I(p.Add(a, v(u(c))+140))
	Fn9018(m, F, ba-F)
	a = m.M
E:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if G == 0 {
		goto F
	}
	*I(p.Add(a, v(u(c))+124)) = G
	bb = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, G, bb-G)
	a = m.M
F:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto e
g:
	l = c + 8
	aZ = m.G0
	D = aZ - 16
	m.G0 = D
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ai = *I(p.Add(a, u(l)))
	if u(x) < u(ai) {
		goto G
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	aL = base.I64_extend_i32_s(x - ai)
	if aK != aL {
		goto H
	}
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = 163899
	Y = 0
i:
	m.G0 = D + 16
	X = base.I32_wrap_i64(Y)
	*I(p.Add(a, v(u(c))+108)) = X
	al = *I(p.Add(a, v(u(c))+32))
	if al != 0 {
		g = al
		goto b
	}
	am = -4097
	if u(am) < u(X+am) {
		goto I
	}
	an = 331683
	*I(p.Add(a, v(u(c))+32)) = an
	g = an
	goto b
r:
	aB = y
	goto s
u:
	aD = e
	goto v
x:
	if u(w) < u(d) {
		goto a
	}
	if v(e-base.I64_extend_i32_s(w-d)) <= 1 {
		goto a
	}
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	*I(p.Add(a, v(u(c))+156)) = aX
	R = f + 3
	*I(p.Add(a, v(u(c))+12)) = R
	if r == 39 {
		goto J
	}
	if r != 31 {
		goto c
	}
J:
	if u(R) < u(d) {
		goto a
	}
	if v(e-base.I64_extend_i32_s(R-d)) <= 1 {
		goto a
	}
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 2))))
	*I(p.Add(a, v(u(c))+160)) = aY
	*I(p.Add(a, v(u(c))+12)) = f + 5
	goto c
w:
	if u(w) < u(d) {
		goto a
	}
	if e == base.I64_extend_i32_s(w-d) {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	C = f + 2
	*I(p.Add(a, v(u(c))+12)) = C
	if u(C) < u(d) {
		goto K
	}
	aE = base.I64_extend_i32_s(C - d)
L:
	z = aE + -1
	aU = base.B2i32(v(z) < v(e))
	if v(z) < v(e) {
		goto M
	}
	ae = 163862
	*I(p.Add(a, v(u(c))+32)) = ae
	Q = ae
	t = C
N:
	aF = base.I64_extend_i32_u(s)
	aV = *I(p.Add(a, v(u(c))+164))
	if aV != 0 {
		goto O
	}
	if u(t) < u(d) {
		goto P
	}
	aG = e - base.I64_extend_i32_s(t-d)
Q:
	if v(aG) < v(aF) {
		goto h
	}
	*I(p.Add(a, v(u(c))+12)) = t + s
	if v(e) <= v(z) {
		g = Q
		goto b
	}
	ag = Fn52206(m, s, 16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+164)) = ag
	if s == 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	base.MemoryCopy(m, ag, t, s)
	goto c
M:
	af = d + base.I32_wrap_i64(z)
	*I(p.Add(a, v(u(c))+12)) = af
	Q = 0
	t = af
	goto N
K:
	aE = e
	goto L
O:
	aH = base.I64_extend_i32_s(t-d) + aF
	if v(e) <= v(aH) {
		goto h
	}
	*I(p.Add(a, v(u(c))+12)) = d + base.I32_wrap_i64(aH)
	if v(z) < v(e) {
		goto c
	}
	g = Q
	goto b
P:
	aG = 0
	goto Q
y:
	*I(p.Add(a, v(u(c))+12)) = d + base.I32_wrap_i64(K)
	goto c
z:
	aJ = aI
	goto A
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = x
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if V == 253 {
		goto R
	}
	aj = 9
S:
	if V == 252 {
		goto T
	}
	ak = aj
U:
	if u(V) < 252 {
		goto V
	}
	W = ak
W:
	if !(v(base.I64_extend_i32_u(W)) <= v(aK-aL)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = 163899
		Y = 0
		goto i
	}
	bh = Fn52249(m, D+12)
	a = m.M
	*I(p.Add(a, v(u(l))+4)) = x + W
	Y = bh
	goto i
R:
	aj = 4
	goto S
T:
	ak = 3
	goto U
V:
	W = 1
	goto W
I:
	ao = i(u(X+7) >> 3)
	*I(p.Add(a, v(u(c))+112)) = ao
	Fn52667(m, l, L, ao)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	ap = *I(p.Add(a, v(u(c))+32))
	if ap != 0 {
		g = ap
		goto b
	}
	if r == 39 {
		goto X
	}
	if r != 31 {
		goto Y
	}
X:
	a1 = *I(p.Add(a, v(u(c))+112))
	Fn52667(m, l, O, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	aq = *I(p.Add(a, v(u(c))+32))
	if aq != 0 {
		g = aq
		goto b
	}
Z:
	a4 = *I(p.Add(a, v(u(c))+24))
	at = *I(p.Add(a, v(u(c))+12))
	au = *I(p.Add(a, v(u(c))+8))
	if u(at) < u(au) {
		goto aa
	}
	av = a4 - at + au
ab:
	Fn52667(m, l, N, av)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	aw = *I(p.Add(a, v(u(c))+32))
	if aw != 0 {
		g = aw
		goto b
	}
	a6 = 0
	*B(p.Add(a, v(u(o))+11)) = b(a6)
	Fn52677(m, N, o+11)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	goto B
Y:
	ar = *I(p.Add(a, v(u(c))+120))
	as = *I(p.Add(a, v(u(c))+124))
	Fn43564(m, O, ar, as, as-ar)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	goto Z
aa:
	av = 0
	goto ab
}
func Fn53300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, aH, b, aI, aJ, c, W, H, aK, q, X, Y, Z, aL, K, aM i
	var aa, r, ab, ac, L, aN, ad, s, aO, aP, aQ, t, aR, aS, aT, N i
	var d, w, f, ae, af, g, O, h, aU, ag, ah, ai, x, P, aV, aj i
	var ak, aW, aX, aY, aZ, Q, y, l, z, A, al, a0, C, n, a1, D i
	var a2, e, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, bl, bm, bn, am, an, ao, ap, aq, bo, ar, E, as i
	var at, au, av, bp, bq, F, aw, R, ax, S, T, U, ay, az, br, aA i
	var aB, aC, aD, aE, bs, bt, bu, V, aF, aG, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, G i
	var bE, bF, bG j
	_, _, _, _, _, _, _, _, _, _ = aX, a3, a5, a7, a9, bb, bd, bf, bi, bC
	o = 0
	aH = m.G0
	b = aH - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = o
	*I(p.Add(a, v(u(b))+168)) = l0
	*I(p.Add(a, v(u(b))+20)) = 204
	*I(p.Add(a, v(u(b))+16)) = 509650
	bE = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = bE
	aI = Fn53750(m, b+168, l1, 4, o, o, b+8, l3, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 184, 4)))
	W = c + 38
	H = Fn53289(m, W, l0, l2, l3, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	X = 24
	Y = 65280
	Z = 8
	if q<<(uint(X)%32)|q&Y<<(uint(Z)%32)|(i(u(q)>>(uint(Z)%32))&Y|i(u(q)>>(uint(X)%32))) == 2 {
		N = l2
		d = H
		goto d
	}
g:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 86, 1))))
	K = 8
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 87, 1))))
	aa = aL<<(uint(K)%32) | aM
	r = *I(p.Add(a, v(u(c))+82))
	ab = 24
	ac = 65280
	L = r<<(uint(ab)%32) | r&ac<<(uint(K)%32) | (i(u(r)>>(uint(K)%32))&ac | i(u(r)>>(uint(ab)%32)))
	if L == -1 {
		goto h
	}
	if u(aa) <= 37 {
		goto i
	}
h:
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((aN+-1)&(c+82)) <= 37 {
		goto j
	}
	ad = -1
	if L != ad {
		goto k
	}
	s = Fn53312(m, l0, l1, l2, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if s == 0 {
		G = ad
		goto c
	}
	Fn57541(m, s+20, 2, 4, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn54500(m, c+78, s+8, l3)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	N = 0
	d = s
d:
	w = d + 24
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(f) < 32769 {
		goto l
	}
	ae = 4194304
m:
	if u(f) < 16385 {
		goto n
	}
	af = ae
o:
	g = base.I32_div_u_s(af, f)
	O = base.I32_rem_u_s(N, g)
	h = O
p:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(u(h)>>2))), 0, 1))))
	ag = 1
	if i(u(aU)>>(uint(h<<(uint(ag)%32)&6)%32))&ag != 0 {
		Q = h
		goto e
	}
	ah = h + 1
	if u(ah) < u(g) {
		h = ah
		goto p
	}
	if O == 0 {
		goto q
	}
	ai = 0
	x = ai
	P = ai
r:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(u(x)>>2))), 0, 1))))
	if i(u(aV)>>(uint(P&6)%32))&1 != 0 {
		Q = x
		goto e
	}
	aj = x + 1
	if O != aj {
		x = aj
		P = P + 2
		goto r
	}
q:
	ak = *I(p.Add(a, k[37]))
	Fn59095(m, ak, d+-500, 1000)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn9415(m, 10, ak)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn58989(m, 0, 509650, 1757)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 176
	return G
s:
	bC = Fn59015(m, D)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	G = -1
	goto c
t:
	Fn58989(m, 1425671, 509650, 1648)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 1436361, 509650, 1771)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 1436393, 509650, 1770)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	*I(p.Add(a, v(u(b))+172)) = L
	*I(p.Add(a, v(u(b))+168)) = l0
	*I(p.Add(a, v(u(b))+20)) = 57
	*I(p.Add(a, v(u(b))+16)) = 500576
	bF = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = bF
	t = 0
	aR = Fn53750(m, b+168, l1, 4, t, t, b, l3, t)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 184, 4)))
	N = t
	d = aT + aa + -8
	goto d
l:
	ae = 2097152
	goto m
n:
	af = 1048576
	goto o
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 4)))
	l = 24
	z = 65280
	A = 8
	al = y<<(uint(l)%32) | y&z<<(uint(A)%32) | (i(u(y)>>(uint(A)%32))&z | i(u(y)>>(uint(l)%32)))
	a0 = base.I32_div_u_s((f+-1)&d+-150, i(u(g<<1+7)>>3)+l)
	C = *I(p.Add(a, base.MemoryEA(m, v(u((0-f)&d)), 4, 4)))
	n = a0*g + Q + (C<<(uint(l)%32) | C&z<<(uint(A)%32) | (i(u(C)>>(uint(A)%32))&z | i(u(C)>>(uint(l)%32))))
	if u(n) < u(al) {
		goto f
	}
	if l0 == 0 {
		goto v
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if l0 == a1 {
		goto u
	}
	if u(n) < u(g) {
		goto w
	}
	D = Fn52838(m, b+16, 1, 12242)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150416
	e = D + 4
	a3 = Fn9639(m, e, 1526459, 43)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = Fn8119(m, e, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = Fn9639(m, e, 1520879, 43)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = Fn8119(m, e, al)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = Fn9639(m, e, 1516228, 10)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = Fn8119(m, e, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = Fn9639(m, e, 1409169, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto s
f:
	am = 1
	an = Q << (uint(am) % 32)
	ao = am << (uint(an&6) % 32)
	ap = w + i(u(an)>>3)
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if ao&aq == 0 {
		goto t
	}
	Fn57541(m, ap, aq&i(j(ao)^j(i(-1))), 1, l3)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ar = c + 58
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 58, 4)))
	as = 24
	at = 65280
	au = 8
	av = E<<(uint(as)%32) | E&at<<(uint(au)%32) | (i(u(E)>>(uint(au)%32))&at | i(u(E)>>(uint(as)%32))) + 1
	Fn57541(m, ar, av, 4, l3)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 0
	F = *I(p.Add(a, k[38]))
	if u(F) < 32769 {
		goto x
	}
	aw = 4194304
y:
	if u(F) < 16385 {
		goto z
	}
	R = aw
A:
	ax = base.I32_div_u_s(R, F)
	if u(R) < u(F) {
		aD = bq
		goto B
	}
	S = 0
	T = S
	U = S
	ay = S
C:
	az = 2
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(u(U)>>(uint(az)%32)))), 0, 1))))
	aA = 1
	aB = i(u(br^-1)>>(uint(T&6)%32))&aA + ay
	aC = U + aA
	if u(aC) < u(ax) {
		T = T + az
		U = aC
		ay = aB
		goto C
	}
	aD = aB
B:
	if ax != aD {
		goto D
	}
	aE = d + 8
	Fn54504(m, c+78, aE, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn57541(m, d+20, 3, 4, l3)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn54500(m, c+94, aE, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	V = *I(p.Add(a, k[38]))
	if u(V) < 32769 {
		goto E
	}
	aF = 4194304
F:
	if u(V) < 16385 {
		goto G
	}
	aG = aF
H:
	bv = base.I32_div_u_s(aG, V)
	Fn57541(m, ar, av-bv, 4, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
D:
	G = n
	goto c
w:
	bk = Fn53374(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn53316(m, bk, n, W, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		G = -1
		goto c
	}
	goto f
b:
	bh = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = Fn59015(m, D)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
x:
	aw = 2097152
	goto y
z:
	R = 1048576
	goto A
E:
	aF = 2097152
	goto F
G:
	aG = 1048576
	goto H
}
func Fn55690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, z, aY, ak, c, aZ, A, n, al, a0, am, a1, a2, o, an i
	var a3, a4, a5, a6, a7, a8, ao, a9, ba, bb, bc, ap, bd, be, bf, aq i
	var bg, bh, bi, f, g, ar, B, h, as, C, at, D, E, bj, F, G i
	var au, e, av, aw, ax, H, q, ay, K, az, L, N, bk, O, aA, aB i
	var P, bl, aC, aD, Q, bm, aE, R, bn, aF, aG, aH, S, T, V, aI i
	var W, aJ, X, Y, bo, k, r, Z, aK, aa, aL, ab, ac, bp, ad, s i
	var aM, t, ae, aN, af, aO, ag, ah, bq, ai, aP, aQ, br, aR, aS, w i
	var bs, d, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, bY, bZ, b0, b1, aj, x, l, b2, b3 i
	var b4, aT, b5, b6, y, b7, b8, aU, b9, aV, ca, cb, cc, cd, ce, cf j
	var cg, aW, ch, ci j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bt, bw, by, bB, bD, bG, bI, bK, bO, bQ, bT, bV, bZ, b2
	aX = m.G0
	b = aX - 160
	m.G0 = b
	z = Fn55616(m, b+152, l0, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto f
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ak != 0 {
		l = ak
		goto c
	}
	c = l0 + 376
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	switch aZ + -1 {
	case 0:
		n = 2
		goto d
	case 1:
		goto j
	default:
	}
k:
	al = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 4))) = al
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 4))) = al
	a0 = *I(p.Add(a, v(u(l0))+4))
	if a0 != 3 {
		goto h
	}
	am = Fn55686(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if am == 0 {
		goto h
	}
	Fn55017(m, l0+152)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	l = am
c:
	b2 = Fn55619(m, z)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		m.G0 = b + 160
		return l
	}
f:
	return 0
d:
	*I(p.Add(a, v(u(c))+40)) = n
	goto k
j:
	A = 0
	b4 = *J(p.Add(a, v(u(c))+32))
	if b4 == 0 {
		n = A
		goto d
	}
	aT = *J(p.Add(a, v(u(c))+8))
	b5 = *J(p.Add(a, u(c)))
	b6 = *J(p.Add(a, v(u(c))+24))
	if v(b5+base.I64_extend_i32_u(base.B2i32(b6 != 0))) <= v(aT) {
		n = A
		goto d
	}
	*J(p.Add(a, v(u(c))+8)) = aT + 1
	n = A
	goto d
l:
	b1 = *I(p.Add(a, v(u(c))+40))
	switch b1 + -1 {
	case 0:
		x = 2
		goto e
	case 1:
		goto m
	default:
	}
n:
	l = bh
	goto c
a:
	bY = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bZ = Fn55619(m, z)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto f
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto f
h:
	o = l0 + 152
	an = Fn55013(m, o, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if an == 0 {
		goto o
	}
	Fn55017(m, o)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	l = an
	goto c
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 11164892
	*I(p.Add(a, v(u(b))+8)) = 23481
	*I(p.Add(a, u(b))) = l0
	a5 = Fn53423(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto p
	}
	bc = *I(p.Add(a, v(u(b))+12))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	if ap == 0 {
		goto q
	}
	bd = *I(p.Add(a, u(b)))
	m.T0[ap].(func(*base.Module, i))(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto r
	}
q:
	if a5 != 10 {
		l = 1815
		goto c
	}
	aq = *I(p.Add(a, v(u(l0))+264))
	if aq == 0 {
		goto s
	}
	b8 = *J(p.Add(a, v(u(l0))+400))
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aU = b8 + base.I64_extend_i32_u(bg*aq)
	b9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))))
	aV = aU & (0 - b9)
	*J(p.Add(a, v(u(l0))+400)) = aU - aV
	ca = *J(p.Add(a, v(u(l0))+376))
	*J(p.Add(a, v(u(l0))+376)) = j(v(aV)>>20) + ca
s:
	bh = Fn55016(m, o, 23482, l0, l2, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+256))
	g = l0 + 260
	if f == g {
		goto t
	}
	ar = l0 + 268
	B = f
	h = 0
u:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if as == 0 {
		goto v
	}
	C = as
w:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if at != 0 {
		C = at
		goto w
	}
	F = C
x:
	G = h + 1
	if F != g {
		B = F
		h = G
		goto u
	}
	au = *I(p.Add(a, v(u(l0))+276))
	e = *I(p.Add(a, v(u(l0))+268))
	av = au - e
	if u(av>>3) <= u(h) {
		goto y
	}
	aw = *I(p.Add(a, v(u(l0))+272))
	ax = (aw - e) >> 3
	if u(ax) <= u(h) {
		goto z
	}
	H = e
	q = f
A:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = cb
	ay = *I(p.Add(a, v(u(q))+4))
	if ay == 0 {
		goto B
	}
	K = ay
C:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if az != 0 {
		K = az
		goto C
	}
	O = K
D:
	aA = H + 8
	if O != g {
		H = aA
		q = O
		goto A
	}
	aG = aA
	aH = l0 + 272
	S = e
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = S + (aG - S)
F:
	br = *I(p.Add(a, v(u(l0))+280))
	aR = *I(p.Add(a, v(u(l0))+80))
	aS = i(1) << (uint(aR) % 32)
	*I(p.Add(a, v(u(l0))+88)) = i(u((i(j(br)+j(aS))+-1)&(0-aS)) >> (uint(aR) % 32))
	w = Fn52838(m, b, 3, 13458)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150376
	d = w + 4
	bt = Fn9639(m, d, 1549609, 24)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	bv = *I(p.Add(a, v(u(l0))+280))
	bw = Fn8119(m, d, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = Fn9639(m, d, 1553810, 8)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = *I(p.Add(a, v(u(l0))+284))
	bB = Fn8119(m, d, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = Fn9639(m, d, 1553800, 18)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, v(u(l0))+88))
	bG = Fn8119(m, d, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = Fn9639(m, d, 1553712, 9)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = Fn9639(m, d, 1549267, 14)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	bN = *I(p.Add(a, v(u(l0))+80))
	bO = Fn8123(m, d, i(u(bM<<(uint(bN)%32))>>20))
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = Fn9639(m, d, 867393, 2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bV = Fn59015(m, w)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn55017(m, o)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto l
p:
	a7 = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	if ao == 0 {
		goto G
	}
	a9 = *I(p.Add(a, u(b)))
	m.T0[ao].(func(*base.Module, i))(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto H
	}
G:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
H:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if s == g {
		aQ = aM
		goto I
	}
	t = s
	ae = aM
J:
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cd
	aN = *I(p.Add(a, v(u(t))+4))
	if aN == 0 {
		goto K
	}
	af = aN
L:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aO != 0 {
		af = aO
		goto L
	}
	ai = af
M:
	aP = ae + 8
	if ai != g {
		t = ai
		ae = aP
		goto J
	}
	aQ = aP
I:
	*I(p.Add(a, v(u(ar))+4)) = aQ
	goto F
z:
	if aw == e {
		s = f
		goto g
	}
	T = f
	V = ax
N:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if aI == 0 {
		goto O
	}
	W = aI
P:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aJ != 0 {
		W = aJ
		goto P
	}
	k = W
Q:
	if 1 < V {
		T = k
		V = V + -1
		goto N
	}
	if f == k {
		goto R
	}
	r = f
	Z = e
S:
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = cc
	aK = *I(p.Add(a, v(u(r))+4))
	if aK == 0 {
		goto T
	}
	aa = aK
U:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if aL != 0 {
		aa = aL
		goto U
	}
	ad = aa
V:
	if ad != k {
		r = ad
		Z = Z + 8
		goto S
	}
R:
	s = k
	goto g
i:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aF = *I(p.Add(a, v(u(l0))+268))
	aG = aF
	aH = l0 + 272
	S = aF
	goto E
v:
	D = B
W:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D != bj {
		D = E
		goto W
	}
	F = E
	goto x
y:
	if e == 0 {
		P = au
		goto X
	}
	*I(p.Add(a, v(u(l0))+272)) = e
	Fn9018(m, e, av)
	a = m.M
	aB = 0
	*I(p.Add(a, v(u(l0))+276)) = aB
	*J(p.Add(a, v(u(l0))+268)) = 0
	P = aB
X:
	if u(h) < 536870911 {
		goto Y
	}
	Fn55693(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto i
B:
	L = q
Z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != bk {
		L = N
		goto Z
	}
	O = N
	goto D
Y:
	aC = P >> 2
	if u(G) < u(aC) {
		goto aa
	}
	aD = G
ab:
	if u(P) < 2147483640 {
		goto ac
	}
	Q = 536870911
ad:
	if u(Q) < 536870912 {
		goto ae
	}
	Fn55693(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto i
ae:
	aE = Q << 3
	R = Fn9012(m, aE)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+272)) = R
	*I(p.Add(a, v(u(l0))+268)) = R
	*I(p.Add(a, v(u(l0))+276)) = R + aE
	s = f
	goto g
aa:
	aD = aC
	goto ab
ac:
	Q = aD
	goto ad
O:
	X = T
af:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if X != bo {
		X = Y
		goto af
	}
	k = Y
	goto Q
T:
	ab = r
ag:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ab != bp {
		ab = ac
		goto ag
	}
	ad = ac
	goto V
K:
	ag = t
ah:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ag != bq {
		ag = ah
		goto ah
	}
	ai = ah
	goto M
b:
	bS = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bT = Fn59015(m, w)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
e:
	*I(p.Add(a, v(u(c))+40)) = x
	goto n
m:
	aj = 0
	cg = *J(p.Add(a, v(u(c))+32))
	if cg == 0 {
		x = aj
		goto e
	}
	aW = *J(p.Add(a, v(u(c))+8))
	ch = *J(p.Add(a, u(c)))
	ci = *J(p.Add(a, v(u(c))+24))
	if v(ch+base.I64_extend_i32_u(base.B2i32(ci != 0))) <= v(aW) {
		x = aj
		goto e
	}
	*J(p.Add(a, v(u(c))+8)) = aW + 1
	x = aj
	goto e
}
func Fn55699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, c, au, F, w, av, aw, G, H, ax, K, ay, L, az, e, N i
	var aA, aB, f, O, aC, aD, P, Q, aE, x, aF, aG, R, aH, aI, aJ i
	var S, aK, aL, aM, y, T, aN, h, V, W, aO, X, aP, aQ, aR, aS i
	var Y, aT, aU, aV, Z, aW, aX, o, aa, aY, aZ, l, z, a0, a1, A i
	var a2, ab, a3, ac, a4, ad, d, a5, C, q, ae, a6, a7, a8, a9, af i
	var ba, bb, bc, bd, ag, be, bf, bg, bh, bi, bj, ah, ai, r, bk, g i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, bG, bH, bI, aj, bJ, bK, bL, D, s, n, bM i
	var bN, E i
	var bO, bP, bQ, bR, bS, bT, bU, ak, bV, bW, t, bX, bY, bZ, al, b0 j
	var am, an, ao, b1, ap, aq, ar, b2, b3, b4, b5, b6, as, b7, b8 j
	_, _, _, _, _, _, _, _, _, _, _, _ = aN, aQ, bl, bo, bq, bs, bw, by, bB, bE, bJ, bM
	at = m.G0
	c = at - 1120
	m.G0 = c
	au = m.G1
	F = au + 384
	w = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	av = Fn23832(m, w)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto h
	}
	if av != 0 {
		goto m
	}
	if w != 0 {
		H = w
		goto n
	}
	G = *I(p.Add(a, u(F)))
	if G == 0 {
		goto l
	}
	H = G
n:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H, i(6288), 4)))))
	if ax == 0 {
		goto l
	}
	K = 0
	Fn52178(m, 1317, K, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = 1317
i:
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4)))
	a0 = 1
	base.AtomicStore32_8(m, z, i(48), a0)
	Fn53979(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	A = Fn55616(m, c+592, l0, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto j
	}
	ab = l0 + 288
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	ac = Fn55117(m, ab, a3, l0+348, l0+352)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if l != 0 {
		n = l
		goto e
	}
	if ac != 0 {
		n = ac
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if ad != 0 {
		n = ad
		goto e
	}
	d = l0 + 376
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	switch a5 + -1 {
	case 0:
		q = 2
		goto f
	case 1:
		goto o
	default:
	}
p:
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 4))) = ae
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 11165112
	*I(p.Add(a, v(u(c))+40)) = 23484
	*I(p.Add(a, v(u(c))+32)) = l0
	a6 = Fn53423(m, c+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto q
	}
	bd = *I(p.Add(a, v(u(c))+44))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	if ag == 0 {
		goto r
	}
	be = *I(p.Add(a, v(u(c))+32))
	m.T0[ag].(func(*base.Module, i))(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto s
	}
r:
	if a6 != 10 {
		n = 1815
		goto e
	}
	bh = Fn55121(m, ab, 23485, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *I(p.Add(a, v(u(l0))+368))
	ah = bj + 2
	*I(p.Add(a, v(u(l0))+368)) = ah
	bY = *J(p.Add(a, v(u(l0))+400))
	bZ = j(*U(p.Add(a, v(u(l0))+340)))
	al = bY + bZ
	b0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))))
	am = 0 - b0
	an = al & am
	ao = al - an
	*J(p.Add(a, v(u(l0))+400)) = ao
	b1 = *J(p.Add(a, v(u(l0))+376))
	ap = j(v(an)>>20) + b1
	*J(p.Add(a, v(u(l0))+376)) = ap
	ai = *I(p.Add(a, v(u(l0))+348))
	if ai == 0 {
		goto t
	}
	aq = ao + base.I64_extend_i32_u(ai)
	ar = aq & am
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = aq - ar
	*J(p.Add(a, u(d))) = j(v(ar)>>20) + ap
t:
	*I(p.Add(a, v(u(l0))+88)) = ah
	r = Fn52838(m, c+32, 3, 13458)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150376
	g = r + 4
	bl = Fn9639(m, g, 1549559, 24)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	bn = *I(p.Add(a, v(u(l0))+88))
	bo = Fn8119(m, g, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	bq = Fn9639(m, g, 1553712, 9)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto d
	}
	bs = Fn9639(m, g, 1549267, 14)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	bu = *I(p.Add(a, k[38]))
	bv = *I(p.Add(a, v(u(l0))+80))
	bw = Fn8123(m, g, i(u(bu<<(uint(bv)%32))>>20))
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	by = Fn9639(m, g, 867393, 2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto d
	}
	bJ = Fn59015(m, r)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto h
	}
	bL = *I(p.Add(a, v(u(d))+40))
	switch bL + -1 {
	case 0:
		s = 2
		goto g
	case 1:
		goto u
	default:
	}
v:
	n = bh
e:
	bM = Fn55619(m, A)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto h
	}
	E = 0
	base.AtomicStore32_8(m, z, i(48), E)
	base.AtomicStore32_8(m, E, i(17902488), E)
	m.G0 = c + 1120
	return n
a:
	bI = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = 0
	base.AtomicStore32_8(m, aj, i(17902488), aj)
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
h:
	return 0
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aa == 0 {
		l = o
		goto i
	}
	m.T0[aa].(func(*base.Module, i))(m, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto w
	}
	l = o
	goto i
c:
	aV = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if Z == 0 {
		goto x
	}
	m.T0[Z].(func(*base.Module, i))(m, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto y
	}
x:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
z:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if S == 0 {
		goto A
	}
	m.T0[S].(func(*base.Module, i))(m, x)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto B
	}
A:
	Fn58836(m, c+592, c+584)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4))) = 0
	*J(p.Add(a, v(u(c))+572)) = 0
	base.MemoryFill(m, c+32, i(0), i(537))
	y = c + 32
	T = 18376516
	aN = Fn9546(m, T)
	a = m.M
	h = 0
C:
	V = y + h
	if h == 511 {
		goto D
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[39]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(W)
	if W != 0 {
		h = h + 1
		goto C
	}
E:
	X = *I(p.Add(a, base.MemoryEA(m, 18376512, 744, 4)))
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 528, 8))) = bQ
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 544, 4))) = aP
	aQ = Fn9550(m, T)
	a = m.M
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 8)))
	bS = *J(p.Add(a, v(u(c))+560))
	aR = Fn58838(m, c+592, bR, c+32, bS)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	Y = 0
	if aR == Y {
		o = Y
		goto k
	}
	aT = Fn55696(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	o = aT
	goto k
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1116584
	Fn52178(m, 1815, 0, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto F
	}
	l = 1815
	goto i
m:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	bO = j(*U(p.Add(a, v(u(l2))+4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if N == 0 {
		f = L
		goto G
	}
	aA = m.T0[N].(func(*base.Module, i) i)(m, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
G:
	O = Fn55696(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	if O != 0 {
		o = O
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = az
	*J(p.Add(a, v(u(c))+16)) = bO<<32 | base.I64_extend_i32_u(f)
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	P = *I(p.Add(a, u(e)))
	if P != 0 {
		goto H
	}
	x = f
I:
	Fn55720(m, aD+80, 1, 0, c+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto J
	}
	goto z
H:
	Q = m.T0[P].(func(*base.Module, i) i)(m, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = Q
	x = Q
	goto I
J:
	aG = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if R == 0 {
		goto K
	}
	m.T0[R].(func(*base.Module, i))(m, x)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto L
	}
K:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto c
L:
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
F:
	goto a
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(aO)
	goto E
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bG = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = 0
	base.AtomicStore32_8(m, z, i(48), bH)
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
b:
	bD = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = Fn55619(m, A)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto j
	}
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto j
f:
	*I(p.Add(a, v(u(d))+40)) = q
	goto p
o:
	C = 0
	bU = *J(p.Add(a, v(u(d))+32))
	if bU == 0 {
		q = C
		goto f
	}
	ak = *J(p.Add(a, v(u(d))+8))
	bV = *J(p.Add(a, u(d)))
	bW = *J(p.Add(a, v(u(d))+24))
	if v(bV+base.I64_extend_i32_u(base.B2i32(bW != 0))) <= v(ak) {
		q = C
		goto f
	}
	*J(p.Add(a, v(u(d))+8)) = ak + 1
	q = C
	goto f
q:
	a8 = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	if af == 0 {
		goto M
	}
	ba = *I(p.Add(a, v(u(c))+32))
	m.T0[af].(func(*base.Module, i))(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto N
	}
M:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
N:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bA = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = Fn59015(m, r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto b
g:
	*I(p.Add(a, v(u(d))+40)) = s
	goto v
u:
	D = 0
	b6 = *J(p.Add(a, v(u(d))+32))
	if b6 == 0 {
		s = D
		goto g
	}
	as = *J(p.Add(a, v(u(d))+8))
	b7 = *J(p.Add(a, u(d)))
	b8 = *J(p.Add(a, v(u(d))+24))
	if v(b7+base.I64_extend_i32_u(base.B2i32(b8 != 0))) <= v(as) {
		s = D
		goto g
	}
	*J(p.Add(a, v(u(d))+8)) = as + 1
	s = D
	goto g
}
func Fn56332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, aI, b, q, W, r, aJ, X, s, Y, t, aK, aL, D, Z, aa i
	var c, aM, aN, aO, aP, aQ, aR, ab, w, n, ac, ad, E, ae, aS, F i
	var af, aT, aU, x, aV, aW, ag, e, f, aX, g, aY, aZ, ah, a0, ai i
	var a1, aj, a2, G, ak, H, a3, a4, al, a5, k, a6, a7, am, a8, an i
	var ao, a9, ap, ba, bb, y, K, bc, bd, L, N, l, be, bf, aq, bg i
	var ar, as, bh, at, bi, O, au, z, bj, bk, av, bl, bm, bn, bo, P i
	var Q, h, bp, bq, aw, br, ax, bs, ay, bt, bu, bv, bw, bx, R, by i
	var bz, az, A, bA, aA, bB, bC, bD, bE, bF, aB, d, bG, aC, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var aD, C, o, aE, aF, T, aG, bZ, U, aH, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci j
	_, _ = aX, bA
	V = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = V
	*J(p.Add(a, v(u(b))+52)) = 0
	q = b + 4
	W = b + 48
	r = V
o:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 364, 4)))
	if u(r) < u(X) {
		goto p
	}
	s = 0
	Y = X
q:
	if u(s) < u(Y) {
		goto r
	}
	t = 0
s:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 364, 4)))
	if u(t) < u(aL) {
		goto t
	}
	D = *I(p.Add(a, v(u(b))+52))
	Z = *I(p.Add(a, v(u(b))+56))
	if D == Z {
		goto u
	}
	aa = Z
v:
	c = aa + -24
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aM {
		goto w
	}
	aN = *I(p.Add(a, v(u(c))+12))
	aO = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
w:
	aP = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aP {
		goto x
	}
	aQ = *I(p.Add(a, u(c)))
	aR = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
x:
	if c != D {
		aa = c
		goto v
	}
u:
	*I(p.Add(a, v(u(b))+56)) = D
	*I(p.Add(a, v(u(b))+16)) = b + 52
	ab = b + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if n == 0 {
		goto y
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if n == ac {
		F = n
		af = w
		goto z
	}
	ad = ac
A:
	E = ad + -24
	Fn16124(m, E)
	a = m.M
	if E != n {
		ad = E
		goto A
	}
	ae = *I(p.Add(a, u(ab)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	F = aS
	af = ae
z:
	*I(p.Add(a, v(u(w))+4)) = n
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	Fn9018(m, F, aT-F)
	a = m.M
y:
	m.G0 = b + 64
	return
e:
	ca = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < ca {
		goto B
	}
	cb = *I(p.Add(a, v(u(b))+40))
	cc = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
B:
	r = r + 1
	goto o
C:
	b1 = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < b1 {
		goto D
	}
	b2 = *I(p.Add(a, v(u(b))+28))
	b3 = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
D:
	b4 = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < b4 {
		goto E
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b6 = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
E:
	b7 = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < b7 {
		goto e
	}
	b8 = *I(p.Add(a, v(u(b))+4))
	b9 = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
	goto e
a:
	bY = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = b + 52
	aD = b + 40
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if o == 0 {
		goto F
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if o == aE {
		U = o
		aH = C
		goto G
	}
	aF = aE
H:
	T = aF + -24
	Fn16124(m, T)
	a = m.M
	if T != o {
		aF = T
		goto H
	}
	aG = *I(p.Add(a, u(aD)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	U = bZ
	aH = aG
G:
	*I(p.Add(a, v(u(C))+4)) = o
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	Fn9018(m, U, b0-U)
	a = m.M
F:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	return
p:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+r<<2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	by = Fn54141(m, l0, R, b+40)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto d
	}
	if by == 0 {
		goto e
	}
	az = *I(p.Add(a, v(u(b))+44))
	A = i(*S(p.Add(a, v(u(b))+51)))
	bA = base.B2i32(A < 0)
	if A < 0 {
		goto I
	}
	aA = A
J:
	if aA != 0 {
		goto K
	}
	Fn58989(m, 1464903, 504303, 300)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(bb+s<<2)), 0, 4)))
	*I(p.Add(a, v(u(b))+16)) = y
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	if bc == 0 {
		goto L
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 136, 1))))
	if bd != 1 {
		goto b
	}
L:
	L = *I(p.Add(a, v(u(b))+52))
	N = *I(p.Add(a, v(u(b))+56))
	if L == N {
		as = L
		goto f
	}
	l = L
M:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+11)), 0, 1))))
	if bf < 0 {
		goto N
	}
	aq = l
O:
	bg = Fn9471(m, aq, K)
	a = m.M
	if bg == 0 {
		as = l
		goto f
	}
	ar = l + 24
	if ar != N {
		l = ar
		goto M
	}
P:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 364, 4)))
	if at == 0 {
		goto g
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	O = bi
	au = at
Q:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(b))) = z
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	if bj == 0 {
		goto R
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 136, 1))))
	if bk != 1 {
		goto h
	}
R:
	av = *I(p.Add(a, v(u(z))+40))
	bl = Fn9471(m, K, av)
	a = m.M
	if bl != 0 {
		goto h
	}
	bm = Fn54142(m, l0, K)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto b
	}
	Fn56335(m, l4, b+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(b))+52))
	Q = *I(p.Add(a, v(u(b))+56))
	if P == Q {
		ax = P
		goto i
	}
	h = P + 12
S:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+11)), 0, 1))))
	if bq < 0 {
		goto T
	}
	aw = h
U:
	br = Fn9471(m, aw, av)
	a = m.M
	if br == 0 {
		goto V
	}
	if h+12 != Q {
		h = h + 24
		goto S
	}
W:
	Fn56335(m, l3, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	bu = *I(p.Add(a, u(l1)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 364, 4)))
	s = s + 1
	Y = bv
	goto q
t:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aU+t<<2)), 0, 4)))
	*I(p.Add(a, v(u(b))+16)) = x
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 132, 4)))
	if aV == 0 {
		goto X
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 136, 1))))
	if aW != 1 {
		goto c
	}
X:
	ag = *I(p.Add(a, v(u(x))+40))
	e = *I(p.Add(a, v(u(b))+52))
	f = *I(p.Add(a, v(u(b))+56))
	aX = base.B2i32(e == f)
	if e == f {
		ai = e
		goto j
	}
	g = e + 12
Y:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+11)), 0, 1))))
	if aZ < 0 {
		goto Z
	}
	ah = g
aa:
	a0 = Fn9471(m, ah, ag)
	a = m.M
	if a0 == 0 {
		goto ab
	}
	if g+12 != f {
		g = g + 24
		goto Y
	}
ac:
	a1 = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 364, 4)))
	if aj == 0 {
		goto k
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	G = a2
	ak = aj
ad:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 132, 4)))
	if a3 == 0 {
		goto ae
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 136, 1))))
	if a4 != 1 {
		goto l
	}
ae:
	al = *I(p.Add(a, v(u(H))+40))
	a5 = Fn9471(m, al, ag)
	a = m.M
	if a5 != 0 {
		goto l
	}
	if e == f {
		ao = e
		goto m
	}
	k = e
af:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k+11)), 0, 1))))
	if a7 < 0 {
		goto ag
	}
	am = k
ah:
	a8 = Fn9471(m, am, al)
	a = m.M
	if a8 == 0 {
		ao = k
		goto m
	}
	an = k + 24
	if an != f {
		k = an
		goto af
	}
c:
	t = t + 1
	goto s
j:
	if ai != f {
		goto c
	}
	goto ac
ab:
	ai = g + -12
	goto j
Z:
	ah = aY
	goto aa
k:
	Fn56335(m, l3, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
l:
	ap = ak + -1
	if ap != 0 {
		G = G + 4
		ak = ap
		goto ad
	}
	goto k
m:
	if ao == f {
		goto c
	}
	Fn56335(m, l3, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
ag:
	am = a6
	goto ah
f:
	if as != N {
		goto b
	}
	goto P
N:
	aq = be
	goto O
g:
	Fn56335(m, l4, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
h:
	ay = au + -1
	if ay != 0 {
		O = O + 4
		au = ay
		goto Q
	}
	goto g
i:
	if ax != Q {
		goto b
	}
	goto W
V:
	ax = h + -12
	goto i
T:
	aw = bp
	goto U
d:
	bU = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < bV {
		goto ai
	}
	bW = *I(p.Add(a, v(u(b))+40))
	bX = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
ai:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
K:
	*I(p.Add(a, u(b))) = R
	if A < 0 {
		goto aj
	}
	cd = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = cd
	bC = *I(p.Add(a, u(W)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = bC
	aB = R
ak:
	d = Fn9646(m, b+16, aB)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto n
	}
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = ce
	*J(p.Add(a, u(q))) = 0
	aC = b + 12
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = bH
	*I(p.Add(a, u(aC))) = 0
	Fn17874(m, b+52, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto al
	}
	goto C
I:
	aA = az
	goto J
aj:
	bD = *I(p.Add(a, v(u(b))+40))
	Fn7948(m, q, bD, az)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto d
	}
	bF = *I(p.Add(a, u(b)))
	aB = bF
	goto ak
n:
	bQ = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < bR {
		goto am
	}
	bS = *I(p.Add(a, v(u(b))+4))
	bT = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto d
al:
	bJ = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < bK {
		goto an
	}
	bL = *I(p.Add(a, v(u(d))+12))
	bM = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
an:
	bN = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bN {
		goto ao
	}
	bO = *I(p.Add(a, u(d)))
	bP = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto n
}
func Fn57003(m *base.Module, l0 int32) {
	var aD u
	a := m.M
	var aE, c, aF, aG, aH, aI, aJ, aK, G, K, L, e, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, N, O, P, aX, aY, Q, R, S i
	var T, z, aZ, V, W, A, X, s, Y, Z, l, a0, aa, ab, ac, a1 i
	var ad, ae, C, r, t, af, D, w, f, a2, ag, a3, a4, ah, n, a5 i
	var a6, ai, a7, a8, a9, ba, aj, ak, bb, bc, bd, x, be, bf, bg, bh i
	var bi, bj, bk, al, bl, d, E, o, am, an, bm, bn, bo, ao, ap, bp i
	var bq, br, aq, bs, bt, bu, bv, bw, ar, as, at, F, bx, au, by, bz i
	var bA, bB, bC, bD, bE, bF, bG, bH, av, aw, bI, bJ, ax, bK, bL, bM i
	var bN, ay, az, aA, aB, bO, y, bP, bQ, bR, bS, bT, bU, bV i
	var bW, bX, aC, q, g, bY, bZ, b0, b1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aF, aN, aV, a5, a8, bi, bm, bp, bs, bB, bE, bI, bM, bT
	aE = m.G0
	c = aE - 1248
	m.G0 = c
	aF = Fn9405(m, 9326216, 39, 1, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 4800
	*I(p.Add(a, v(u(c))+56)) = 512797
	bW = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+48)) = bW
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, aI+440, c+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 0
	G = *I(p.Add(a, k[40]))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 612, 4)))
	if K == aK {
		P = aH
		goto i
	}
	L = 0
	e = K
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 4546
	*I(p.Add(a, v(u(c))+80)) = 512797
	bX = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+40)) = bX
	Fn52839(m, e, c+40)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(64), 4)))))
	if aM != 0 {
		goto k
	}
	aN = Fn9391(m, 1409360, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn58910(m, l0, e, 600)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
k:
	aQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(aQ))
	aR = base.AtomicLoad32_8u(m, e, i(28))
	if aR != 1 {
		goto l
	}
	aS = 0
	base.AtomicStore32_8(m, e, i(28), aS)
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	aW = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = aW + 1
l:
	N = L + 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 292, 4)))
	if O != 0 {
		L = N
		e = O
		goto j
	}
	P = N
i:
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(620), 4)))))
	if P != aX {
		goto m
	}
	aY = 0
	Q = *I(p.Add(a, k[40]))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 536, 4)))
	if R == aY {
		goto e
	}
	S = c + 644
	T = c + 100
	z = 0
	aZ = i(*B(p.Add(a, k[42])))
	V = 1
	W = R
	A = z
	X = V
	s = z
	Y = z
n:
	Z = -1
	l = W
o:
	aD++
	if aD&16383 == 0 {
		base.SpinRelax()
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(64), 4)))))
	aa = a0 + -2
	ab = Z + 1
	if s == ab {
		goto p
	}
	if 3 <= u(aa) {
		goto q
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 4)))
	if ac != 0 {
		Z = ab
		l = ac
		goto o
	}
e:
	bO = 0
	y = *I(p.Add(a, k[40]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(440), 4))), u(bO))
	bP = base.AtomicLoad32_8u(m, y, i(468))
	if bP != 1 {
		goto r
	}
	bQ = 0
	base.AtomicStore32_8(m, y, i(468), bQ)
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 444, 4)))
	Fn57688(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	bU = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = bU + 1
r:
	m.G0 = c + 1248
	return
a:
	return
m:
	Fn58989(m, 1468413, 337996, 471)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto e
f:
	aB = *I(p.Add(a, v(u(Q))+536))
	if aB != 0 {
		W = aB
		A = ad
		X = ay
		s = az
		Y = aA
		goto n
	}
	goto s
t:
	bM = Fn53157(m, c+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ay = 0
	az = s
	aA = r
	goto f
u:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if 3 <= u(aa) {
		goto u
	}
	if l == A {
		ad = A
		ae = X
		goto v
	}
	Fn57000(m, l0, l)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ad = l
	ae = 1
v:
	if aZ&V == 0 {
		goto c
	}
	C = ae
	r = Y
w:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 4)))
	if t == 0 {
		f = t
		goto d
	}
	if r == 0 {
		f = t
		goto d
	}
	af = t
	D = 1
x:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	if w == 0 {
		f = w
		goto d
	}
	if r != D {
		af = w
		D = D + 1
		goto x
	}
	f = w
d:
	if f == 0 {
		goto c
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if a2&240 != 32 {
		goto y
	}
	if C&1 == 0 {
		goto g
	}
	aC = *J(p.Add(a, v(u(f))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1232, 8))) = aC
	ag = base.I32_wrap_i64(aC)
	Fn53413(m, c+1220, ag, c+1231)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = i(*B(p.Add(a, v(u(c))+1231)))
	if a4 != 1 {
		goto z
	}
	ah = c + 88
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = q
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = n
	*I(p.Add(a, u(ah))) = T
	*J(p.Add(a, v(u(c))+80)) = q
	*I(p.Add(a, v(u(c))+620)) = n
	*J(p.Add(a, v(u(c))+612)) = q
	*I(p.Add(a, v(u(c))+84)) = T
	a5 = 92
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(92), 4)))))
	ai = 1
	a7 = a6 + ai
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(92), 4))), u(a7))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 8))) = q
	*I(p.Add(a, v(u(c))+1164)) = n
	*J(p.Add(a, v(u(c))+1156)) = q
	*I(p.Add(a, v(u(c))+632)) = S
	*I(p.Add(a, v(u(c))+628)) = S
	a8 = 636
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(636), 4)))))
	ba = a9 + ai
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(636), 4))), u(ba))
	*I(p.Add(a, v(u(c))+1172)) = n
	*B(p.Add(a, v(u(c))+1170)) = b(n)
	*I(p.Add(a, v(u(c))+1184)) = n
	aj = *I(p.Add(a, k[43]))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 64, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 68, 4)))
	Fn56860(m, ak, ak+bb*136)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = 0
	x = *I(p.Add(a, k[40]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(440), 4))), u(bd))
	be = base.AtomicLoad32_8u(m, x, i(468))
	if be != 1 {
		goto A
	}
	bf = 0
	base.AtomicStore32_8(m, x, i(468), bf)
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 444, 4)))
	Fn57688(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = 0
	bj = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = bj + 1
A:
	bk = *I(p.Add(a, k[44]))
	al = Fn53429(m, bk, ag, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if al == 0 {
		goto B
	}
	d = c + 80
	E = 1
	o = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	am = c + 632
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(E)
	*I(p.Add(a, v(u(d))+1084)) = o
	*J(p.Add(a, v(u(d))+1076)) = g
	an = c + 644
	*I(p.Add(a, v(u(d))+548)) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 4))) = o
	*I(p.Add(a, u(am))) = an
	bm = 556
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bo = bn + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bo))
	*J(p.Add(a, u(d))) = g
	ao = c + 88
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = o
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = o
	ap = c + 100
	*I(p.Add(a, v(u(d))+4)) = ap
	*I(p.Add(a, u(ao))) = ap
	bp = 12
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	br = bq + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(br))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(o)
	*B(p.Add(a, v(u(d))+1090)) = b(o)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+76)) = 4715
	*I(p.Add(a, v(u(c))+72)) = 512797
	bY = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+24)) = bY
	aq = 0
	bs = Fn53750(m, c+1232, c+1220, 8, aq, 6, c+24, c+80, aq)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	Fn57561(m, c+80)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	Fn53430(m, al)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
B:
	bw = 0
	ar = *I(p.Add(a, k[43]))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 68, 4)))
	if as == bw {
		goto C
	}
	at = *I(p.Add(a, v(u(ar))+64))
	F = at
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1244, 4))) = 4720
	*I(p.Add(a, v(u(c))+1240)) = 512797
	bZ = *J(p.Add(a, v(u(c))+1240))
	*J(p.Add(a, v(u(c))+16)) = bZ
	Fn58611(m, F, 0, c+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	au = F + 136
	if au != at+as*136 {
		F = au
		goto D
	}
C:
	*I(p.Add(a, v(u(c))+68)) = 4722
	*I(p.Add(a, v(u(c))+64)) = 512797
	by = *I(p.Add(a, k[40]))
	b0 = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = b0
	Fn52839(m, by+440, c+8)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto t
c:
	ax = 1
	ay = ax
	az = s + ax
	aA = 0
	goto f
E:
	bI = Fn9405(m, 1573991, 58, 1, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
h:
	aw = r + 1
	if u(aw) < 10 {
		C = av
		r = aw
		goto w
	}
	goto E
y:
	Fn57002(m, l0, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	av = C
	goto h
g:
	Fn57001(m, l0, f)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	av = 1
	goto h
z:
	bD = *I(p.Add(a, v(u(f))+20))
	*I(p.Add(a, v(u(c))+32)) = bD
	bE = Fn9386(m, l0, 1558260, c+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto g
b:
	bA = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = Fn53157(m, c+80)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
}
func Fn57309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, n, L, ap, e, aq, ar, as, at, k, g, au, av j
	var aw, c, ax, ay, N, az, w, f, o, h, d, x, aA, aB, aC, O i
	var aD, aE, aF, aG, P, aH, aI, aJ, aK, Q, q, aL, aM, aN, aO, R i
	var T, aP, aQ, aR, V, aS, aT, aU, aV, W, X, aW, aX, aY, aZ, a0 i
	var Y, Z, a1, a2, a3, a4, a5, a6, aa, ab, a7, a8, a9, ba, bb, bc i
	var ac, ad, bd, be, bf, bg, bh, y, ae, bi, bj, l, bk, bl, bm, bn i
	var r, af, z, bo, ag, ah, ai, A, aj, bp, bq, ak, C, br, al, bs i
	var bt, bu, am, D, bv, s, an, E, F, G, bw, H, ao, t i
	_, _, _, _, _, _ = aq, aQ, aX, a2, a8, bi
	K = 0
	aw = m.G0
	c = aw - 208
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	*J(p.Add(a, v(u(c))+12)) = K
	ax = Fn57294(m, l0, 9359917, c+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto i
	}
	N = *I(p.Add(a, v(u(c))+12))
	if ax != 10 {
		ao = 11
		t = N
		goto j
	}
	az = *I(p.Add(a, v(u(c))+16))
	w = 0
	f = w
	o = N
	h = w
	d = w
	n = K
l:
	if o == az {
		goto m
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn57275(m, c+196, l0, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if aC < 0 {
		goto n
	}
	O = c + 196
o:
	aD = Fn57620(m, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto p
	}
	l = 1504
	g = n
e:
	bk = i(*S(p.Add(a, v(u(c))+207)))
	if -1 < bk {
		goto q
	}
	bl = *I(p.Add(a, v(u(c))+196))
	bm = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
q:
	switch l + -10 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if l == 1504 {
		E = f
		F = h
		G = d
		goto f
	}
	Fn58989(m, 0, 510431, 1181)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if t == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+16)) = t
	Fn9058(m, t)
	a = m.M
t:
	m.G0 = c + 208
	return ao
i:
	bw = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if H == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = H
	Fn9058(m, H)
	a = m.M
u:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
g:
	return 0
f:
	f = E
	o = o + 4
	h = F
	d = G
	n = g
	goto l
v:
	s = C + r
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = g
	*I(p.Add(a, u(s))) = x
	an = s - af<<4
	if r == 0 {
		goto w
	}
	base.MemoryCopy(m, an, d, r)
w:
	if d == 0 {
		goto x
	}
	Fn9058(m, d)
	a = m.M
x:
	E = s + 16
	F = C + ak
	G = an
	goto f
h:
	bv = *I(p.Add(a, v(u(c))+12))
	ao = D
	t = bv
	goto j
s:
	am = 11
	if d == 0 {
		D = am
		goto h
	}
	Fn9058(m, d)
	a = m.M
	D = am
	goto h
b:
	bu = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto y
	}
	Fn9058(m, d)
	a = m.M
y:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto i
c:
	l = 11
	g = k
	goto e
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = 11150416
	bi = Fn59015(m, ad)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	k = e
	goto c
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if y == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = y
	Fn9058(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = 0
	*J(p.Add(a, u(l2))) = 0
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = h
	*I(p.Add(a, v(u(l2))+4)) = f
	*I(p.Add(a, u(l2))) = d
	if d == f {
		goto B
	}
	ae = 10
C:
	D = ae
	goto h
a:
	be = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if -1 < bf {
		goto D
	}
	bg = *I(p.Add(a, v(u(c))+196))
	bh = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto b
n:
	O = aB
	goto o
p:
	aF = *I(p.Add(a, v(u(c))+196))
	aG = i(*S(p.Add(a, v(u(c))+207)))
	if aG < 0 {
		goto E
	}
	P = c + 196
F:
	aH = Fn57624(m, P, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		k = n
		goto c
	}
	aJ = *I(p.Add(a, v(u(c))+196))
	aK = i(*S(p.Add(a, v(u(c))+207)))
	if aK < 0 {
		goto G
	}
	Q = c + 196
H:
	q = Fn57598(m, Q, 51, 101, l1, c+195)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = i(*B(p.Add(a, v(u(c))+195)))
	if aM != 0 {
		goto I
	}
	aN = *I(p.Add(a, v(u(c))+196))
	aO = i(*S(p.Add(a, v(u(c))+207)))
	if aO < 0 {
		goto J
	}
	R = c + 196
K:
	*I(p.Add(a, v(u(c))+24)) = R
	*I(p.Add(a, v(u(c))+36)) = 11
	T = Fn57277(m, c+40, 1, 12894, c+24, c+36)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 11150416
	aQ = Fn59015(m, T)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	k = n
	goto c
E:
	P = aF
	goto F
G:
	Q = aJ
	goto H
I:
	L = 0
	ap = Fn9101(m, q, L, 1)
	a = m.M
	e = Fn9101(m, q, L, 2)
	a = m.M
	aq = Fn9101(m, q, ap, 0)
	a = m.M
	V = Fn57604(m, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+195)) = b(V)
	if V != 0 {
		goto L
	}
	Fn58989(m, 93291, 510431, 1130)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
J:
	R = aN
	goto K
L:
	if e != 0 {
		goto M
	}
	aU = *I(p.Add(a, v(u(c))+196))
	aV = i(*S(p.Add(a, v(u(c))+207)))
	if aV < 0 {
		goto N
	}
	W = c + 196
O:
	*I(p.Add(a, v(u(c))+24)) = W
	X = Fn52841(m, c+40, 1, 13856, c+24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 11150416
	aX = Fn59015(m, X)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	l = 11
	g = 0
	goto e
M:
	if 65535 < v(e) {
		goto P
	}
	aZ = *I(p.Add(a, v(u(c))+196))
	a0 = i(*S(p.Add(a, v(u(c))+207)))
	if a0 < 0 {
		goto Q
	}
	Y = c + 196
R:
	*I(p.Add(a, v(u(c))+36)) = Y
	*J(p.Add(a, v(u(c))+24)) = 65536
	Z = Fn57114(m, c+40, 1, 13857, c+36, c+24)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 11150416
	a2 = Fn59015(m, Z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	k = e
	goto c
N:
	W = aU
	goto O
P:
	if v(e) < 17179869185 {
		goto k
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if a4 < 1 {
		goto k
	}
	a5 = *I(p.Add(a, v(u(c))+196))
	a6 = i(*S(p.Add(a, v(u(c))+207)))
	if a6 < 0 {
		goto S
	}
	aa = c + 196
T:
	*I(p.Add(a, v(u(c))+36)) = aa
	*J(p.Add(a, v(u(c))+24)) = 17179869184
	ab = Fn57114(m, c+40, 1, 13858, c+36, c+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 11150416
	a8 = Fn59015(m, ab)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	k = e
	goto c
Q:
	Y = aZ
	goto R
k:
	ba = 0
	ar = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870640, 4))))
	as = base.I64_rem_u_s(e, ar)
	if base.B2i32(as == 0) == ba {
		goto U
	}
	l = 10
	g = e
	goto e
S:
	aa = a5
	goto T
U:
	bb = *I(p.Add(a, v(u(c))+196))
	bc = i(*S(p.Add(a, v(u(c))+207)))
	if bc < 0 {
		goto V
	}
	ac = c + 196
W:
	*I(p.Add(a, v(u(c))+36)) = ac
	*J(p.Add(a, v(u(c))+24)) = e
	ad = Fn57114(m, c+40, 1, 12962, c+36, c+24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto z
V:
	ac = bb
	goto W
B:
	ae = 1504
	goto C
r:
	if !(u(h) <= u(f)) {
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = g
		*I(p.Add(a, u(f))) = x
		E = f + 16
		F = h
		G = d
		goto f
	}
	r = f - d
	af = r >> 4
	z = af + 1
	if u(z) < 268435456 {
		goto X
	}
	Fn57310(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto d
X:
	ag = h - d
	ah = ag >> 3
	if u(z) < u(ah) {
		goto Y
	}
	ai = z
Z:
	if u(ag) < 2147483632 {
		goto aa
	}
	A = 268435455
ab:
	if u(A) < 268435456 {
		goto ac
	}
	aj = Fn9036(m, 4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 9706648
	Fn9040(m, aj, 9706704, 3542)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	goto d
ac:
	ak = A << 4
	C = Fn9055(m, ak)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if C != 0 {
		goto v
	}
	al = Fn9036(m, 4)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 9706628
	Fn9040(m, al, 9706744, 3542)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	goto d
Y:
	ai = ah
	goto Z
aa:
	A = ai
	goto ab
	goto g
}
func Fn58497(m *base.Module) {
	a := m.M
	var az, c, aA, aB, e, aC, N, aD, aE, aF, O, aG, P, aH, aI, aJ i
	var aK, aL, aM, aN, Q, aO, aP, aQ, aR, aS, g, aT, aU, aV, aW, aX i
	var aY, aZ, a0, l, n, R, a1, S, s, T, V, W, X, a2, a3, a4 i
	var a5, a6, h, a7, a8, a9, ba, bb, Y, Z, bc, bd, be, aa, o, ab i
	var bf, ac, t, ad, ae, d, bg, af, bh, ag, f, bi, bj, q, bk, w i
	var ah, ai, bl, aj, ak, bm, al, am, an, bn, bo, bp, bq, br, bs, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, ao, ap, bE, bF, aq, bG i
	var bH, bI, r, ar, x, as, at, y, au, av, z, A, bJ, C, D, bK i
	var aw, ax, ay, bL i
	var E, F, G, H, K, L j
	_, _, _, _, _, _, _, _ = aP, aR, aY, a0, a3, a5, bc, be
	az = m.G0
	c = az - 16
	m.G0 = c
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18517128, 4)))
	Fn58621(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, k[45])) = 128
	*J(p.Add(a, k[46])) = 0
	*B(p.Add(a, k[47])) = b(e)
	*B(p.Add(a, k[48])) = b(e)
	*B(p.Add(a, k[49])) = b(e)
	*B(p.Add(a, k[50])) = b(e)
	*I(p.Add(a, k[51])) = e
	*I(p.Add(a, k[52])) = e
	*B(p.Add(a, k[53])) = b(e)
	Fn58862(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 0
	E = 0
	*J(p.Add(a, k[54])) = E
	*J(p.Add(a, k[55])) = E
	*J(p.Add(a, k[56])) = E
	*B(p.Add(a, k[57])) = b(N)
	*I(p.Add(a, k[58])) = N
	Fn53123(m, 18426032, 91, 511683, 4750)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 1
	*B(p.Add(a, k[59])) = b(aE)
	Fn58543(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	O = 0
	F = 0
	*J(p.Add(a, k[60])) = F
	*J(p.Add(a, k[61])) = F
	*J(p.Add(a, k[62])) = F
	*B(p.Add(a, k[63])) = b(O)
	*I(p.Add(a, k[64])) = O
	Fn53123(m, 18405580, 113, 503904, 1120)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = 0
	G = 0
	*J(p.Add(a, k[65])) = G
	*J(p.Add(a, k[66])) = G
	*J(p.Add(a, k[67])) = G
	*B(p.Add(a, k[68])) = b(P)
	*I(p.Add(a, k[69])) = P
	Fn53123(m, 18459444, 69, 503904, 1123)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = Fn57687(m, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, k[70])) = aJ
	aL = 0
	aM = Fn57687(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, k[71])) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = 0
	Q = 0
	aO = *I(p.Add(a, k[72]))
	*I(p.Add(a, k[72])) = Q
	*I(p.Add(a, u(c))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aO
	aP = Fn8033(m, c+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn54681(m, 18514576, c+4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+8))
	if g == 0 {
		goto b
	}
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if aT != 0 {
		goto b
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	m.T0[aV].(func(*base.Module, i))(m, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn7929(m, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	aY = Fn8033(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	l = *I(p.Add(a, k[73]))
	*I(p.Add(a, k[74])) = l
	n = l * 12
	R = Fn9055(m, n+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = n
	S = R + 16
	if n == 0 {
		goto e
	}
	s = 0
f:
	T = S + s
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(T+8)), 0, 4))) = 0
	V = s + 12
	if u(V) < u(n) {
		s = V
		goto f
	}
e:
	W = 0
	*I(p.Add(a, k[75])) = S
	X = i(*B(p.Add(a, k[76])))
	*J(p.Add(a, v(u(c))+4)) = 0
	a2 = *I(p.Add(a, k[77]))
	*I(p.Add(a, k[77])) = W
	*I(p.Add(a, u(c))) = W
	*I(p.Add(a, v(u(c))+12)) = a2
	a3 = Fn8033(m, c+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn54681(m, 18514596, c+4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(c))+8))
	if h == 0 {
		goto c
	}
	a7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(-1))))
	if a7 != 0 {
		goto c
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4)))
	m.T0[a9].(func(*base.Module, i))(m, h)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn7929(m, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	if X != 0 {
		goto g
	}
	Y = l + 1
h:
	if X != 0 {
		goto i
	}
	Z = l*40 + 272
j:
	bc = Fn8033(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 0
	aa = *I(p.Add(a, k[78]))
	*I(p.Add(a, k[79])) = aa
	o = aa * 12
	ab = Fn9055(m, o+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = o
	ac = ab + 16
	if o == 0 {
		goto k
	}
	t = 0
l:
	ad = ac + t
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+8)), 0, 4))) = 0
	ae = t + 12
	if u(ae) < u(o) {
		t = ae
		goto l
	}
k:
	*I(p.Add(a, k[80])) = ac
	d = Fn9060(m, 1, Z)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = Y
	af = 0
	*I(p.Add(a, k[81])) = d
	*B(p.Add(a, v(u(d))+72)) = b(af)
	*I(p.Add(a, v(u(d))+68)) = af
	H = 0
	*J(p.Add(a, v(u(d))+44)) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(d+57)), 0, 8))) = H
	Fn53123(m, d+44, 81, 503904, 1162)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ag = 0
	f = *I(p.Add(a, k[81]))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))) = b(ag)
	*I(p.Add(a, v(u(f))+24)) = ag
	K = 0
	*J(p.Add(a, u(f))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(f+13)), 0, 8))) = K
	Fn53123(m, f, 82, 503904, 1164)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	q = *I(p.Add(a, k[81]))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 80, 4))) = q + 232
	bk = *I(p.Add(a, v(u(q))+76))
	if bk == bj {
		goto d
	}
	w = 32
	ah = 0
	ai = q
m:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 80, 4)))
	aj = bl + w
	ak = Fn57687(m, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = ak
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aj+-28)), 0, 1))) = b(al)
	if ak == al {
		goto n
	}
	am = ah + 1
	an = *I(p.Add(a, k[81]))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 76, 4)))
	if u(bn) <= u(am) {
		goto d
	}
	w = w + 40
	ah = am
	ai = an
	goto m
a:
	return
g:
	Y = 0
	goto h
i:
	Z = 232
	goto j
d:
	bp = 0
	bq = Fn57687(m, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, k[82])) = bq
	bs = 0
	bt = Fn57687(m, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, k[83])) = bt
	bv = 0
	bw = Fn57687(m, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, k[84])) = bw
	by = 0
	bz = Fn57687(m, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, k[85])) = bz
	bB = 0
	bC = Fn57687(m, bB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*I(p.Add(a, k[86])) = bC
	ao = 0
	ap = *I(p.Add(a, k[81]))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+40)), 0, 4))) = ao
	bE = Fn57687(m, ao)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*I(p.Add(a, k[87])) = bE
	aq = 0
	L = 0
	*J(p.Add(a, k[88])) = L
	*J(p.Add(a, k[89])) = L
	*J(p.Add(a, k[90])) = L
	*B(p.Add(a, k[91])) = b(aq)
	*I(p.Add(a, k[92])) = aq
	Fn53123(m, 18459636, 83, 503904, 1203)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn53980(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn58671(m, 18515272)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	r = 0
o:
	ar = 8
	x = r
p:
	as = 1
	at = i(u(x) >> (uint(as) % 32))
	if x&as != 0 {
		goto q
	}
	y = at
r:
	au = ar + -1
	if au != 0 {
		ar = au
		x = y
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 18517184, 4))) = y
	av = r + 1
	if av != 256 {
		r = av
		goto o
	}
	z = 0
	A = 18517184
s:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(z<<2)), 18517184, 4)))
	C = 1024
	D = bJ
t:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(D&255<<2)), 18517184, 4)))
	aw = bK ^ i(u(D)>>8)
	*I(p.Add(a, base.MemoryEA(m, v(u(A+C)), 0, 4))) = aw
	ax = C + 1024
	if ax != 8192 {
		C = ax
		D = aw
		goto t
	}
	ay = z + 1
	if ay != 256 {
		z = ay
		A = A + 4
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4))) = 24291
	Fn54288(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.G0 = c + 16
	return
n:
	Fn58989(m, 78290, 503904, 1175)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	y = at ^ -2097792136
	goto r
}
func Fn59003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, T, q, d, U, al, V, am, W, X, Y, an, ao, ap, aq, H i
	var ar, as, Z, r, c, aa, at, ab, au, o, b, g, h, av, w, x i
	var aw, ax, J, e, K, ac, j, ad, L, y, ay, z, az, aA, s, l i
	var N, aB, ae, A, aC, aD, B, C, aE, aF, O, f, P, af, k, ag i
	var ah, aG, Q, D, aH, E, aI, aJ, t, n, R, aK, ai, F, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, S, aj, ak, aW, aX i
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	T = *I(p.Add(a, v(u(l1))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if T != q {
		goto e
	}
	H = G
f:
	Fn59004(m, l1, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l1)))
	Z = as
	r = H
g:
	c = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = c
	*I(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, v(u(l1))+4)) = c
	if Z != 1 {
		goto h
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = ab
	if r == ab {
		goto i
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if au != 1 {
		S = r
		goto b
	}
	o = r
j:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = *I(p.Add(a, v(u(b))+4))
	if h != o {
		goto k
	}
	if g == c {
		goto l
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if av == 0 {
		goto m
	}
	e = g
n:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	j = *I(p.Add(a, v(u(e))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if ad != 1 {
		goto o
	}
	if ac != 1 {
		s = j
		l = e
		N = K
		goto c
	}
	ah = e
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 0
	aG = *I(p.Add(a, u(b)))
	if aG == 1 {
		o = b
		goto j
	}
	aj = b
q:
	ak = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = ak
	aW = *I(p.Add(a, v(u(aa))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = ak
h:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aX + -1
	return
e:
	if G == q {
		H = T
		goto f
	}
	d = G
r:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if U != q {
		d = U
		goto r
	}
	if d == q {
		goto s
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if al == q {
		goto t
	}
	V = *I(p.Add(a, v(u(d))+8))
	Fn59004(m, d, V)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = d
	*I(p.Add(a, v(u(d))+4)) = W
	X = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(d))+8)) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4))) = d
	Y = *I(p.Add(a, u(d)))
	Fn59004(m, l1, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(d))) = ao
	*I(p.Add(a, u(l1))) = Y
	Z = Y
	r = V
	goto g
t:
	Fn58989(m, 310101, 505753, 460)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 310126, 505753, 459)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	aj = S
	goto q
u:
	Fn58989(m, 310143, 505753, 577)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 980076, 505753, 568)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn58989(m, 310143, 505753, 557)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn58989(m, 310143, 505753, 547)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn58989(m, 310143, 505753, 524)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn58989(m, 980112, 505753, 516)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn58989(m, 310143, 505753, 505)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 310143, 505753, 494)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 66594, 505753, 625)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn58989(m, 0, 505753, 617)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = aK
	ai = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = ai
	*I(p.Add(a, v(u(b))+4)) = t
	*I(p.Add(a, u(b))) = ai
	if t == c {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = b
C:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = F
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if b != aL {
		goto D
	}
	*I(p.Add(a, v(u(F))+8)) = n
E:
	*I(p.Add(a, v(u(b))+12)) = n
	*I(p.Add(a, v(u(n))+8)) = b
	S = o
	goto b
F:
	if af != 1 {
		t = k
		n = f
		R = P
		goto d
	}
	if ag != 0 {
		goto v
	}
	*I(p.Add(a, u(f))) = 0
	*I(p.Add(a, u(k))) = 1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(f))+8)) = Q
	if Q == c {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = f
G:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = D
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if f != aH {
		goto H
	}
	*I(p.Add(a, v(u(D))+4)) = k
I:
	*I(p.Add(a, v(u(k))+4)) = f
	*I(p.Add(a, v(u(f))+12)) = k
	E = *I(p.Add(a, v(u(b))+4))
	if E == c {
		goto u
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	aJ = *I(p.Add(a, v(u(E))+4))
	t = aI
	n = E
	R = aJ
	goto d
k:
	if g != o {
		goto B
	}
	if h == c {
		goto x
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aD == 0 {
		goto J
	}
	f = h
K:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if ag != 1 {
		goto F
	}
	if af != 1 {
		t = k
		n = f
		R = P
		goto d
	}
	ah = f
	goto p
m:
	*I(p.Add(a, u(b))) = 0
	*I(p.Add(a, u(g))) = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(b))+8)) = w
	if w == c {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = b
L:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = x
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if b != aw {
		goto M
	}
	*I(p.Add(a, v(u(x))+4)) = g
	J = w
N:
	*I(p.Add(a, v(u(b))+12)) = g
	*I(p.Add(a, v(u(g))+4)) = b
	if J == c {
		goto A
	}
	e = J
	goto n
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = g
	ax = *I(p.Add(a, v(u(b))+8))
	J = ax
	goto N
c:
	aB = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aB
	ae = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ae
	*I(p.Add(a, v(u(b))+8)) = s
	*I(p.Add(a, u(b))) = ae
	if s == c {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = b
O:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = A
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if b != aC {
		goto P
	}
	*I(p.Add(a, v(u(A))+4)) = l
Q:
	*I(p.Add(a, v(u(b))+12)) = l
	*I(p.Add(a, v(u(l))+4)) = b
	S = o
	goto b
o:
	if ac != 1 {
		s = j
		l = e
		N = K
		goto c
	}
	if ad != 0 {
		goto z
	}
	*I(p.Add(a, u(e))) = 0
	*I(p.Add(a, u(j))) = 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	*I(p.Add(a, v(u(e))+4)) = L
	if L == c {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4))) = e
R:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = y
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if e != ay {
		goto S
	}
	*I(p.Add(a, v(u(y))+8)) = j
T:
	*I(p.Add(a, v(u(j))+8)) = e
	*I(p.Add(a, v(u(e))+12)) = j
	z = *I(p.Add(a, v(u(b))+8))
	if z == c {
		goto y
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	s = az
	l = z
	N = aA
	goto c
S:
	*I(p.Add(a, v(u(y))+4)) = j
	goto T
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = l
	goto Q
J:
	*I(p.Add(a, u(b))) = 0
	*I(p.Add(a, u(h))) = 1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = B
	if B == c {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4))) = b
U:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = C
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if b != aE {
		goto V
	}
	*I(p.Add(a, v(u(C))+8)) = h
	O = B
W:
	*I(p.Add(a, v(u(b))+12)) = h
	*I(p.Add(a, v(u(h))+8)) = b
	if O == c {
		goto w
	}
	f = O
	goto K
V:
	*I(p.Add(a, v(u(C))+4)) = h
	aF = *I(p.Add(a, v(u(b))+4))
	O = aF
	goto W
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4))) = k
	goto I
D:
	*I(p.Add(a, v(u(F))+4)) = n
	goto E
}
func Fn59411(m *base.Module) int32 {
	a := m.M
	var J, b, K, L, N, c, O, d, P, Q, R, e, S, T, s, V i
	var t, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, ag, ah, g, ai i
	var aj, ak, al, am, an, ao, h, ap, aq, ar, as, at, au, av, l, aw i
	var ax, ay, az, aA, aB, aC, n, aD, aE, aF, aG, aH, aI, aJ, o, aK i
	var aL, aM, aN, aO, aP, aQ, q, aR, aS, aT, aU, aV, aW, aX, r, aY i
	var aZ, a0, a1, a2, a3, a4, w, a5, a6, a7, a8, a9, ba, bb, x, bc i
	var bd, be, bf, bg, bh, bi, y, bj, bk, bl, bm, bn, bo, bp, z, bq i
	var br, bs, bt, bu, bv, bw, A, bx, by, bz, bA, bB, bC, bD, B, bE i
	var bF, bG, bH, bI, bJ, bK, C, bL, bM, bN, bO, bP, bQ, bR, D, bS i
	var bT, bU, bV, bW, bX, bY, E, bZ, b0, b1, b2, b3, b4, b5, F, b6 i
	var b7, b8, b9, ca, cb, cc, G, cd, ce, cf, cg, ch, ci, cj, ck, H i
	var cl, cm i
	var cn j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = P, S, ab, ae, ag, ai, al, an, ap, as, au, aw, az, aB, aD, aG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aI, aK, aN, aP, aR, aU, aW, aY, a1, a3, a5, a8, ba, bc, bf, bh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bj, bm, bo, bq, bt, bv, bx, bA, bC, bE, bH, bJ, bL, bO, bQ, bS
	_, _, _, _, _, _, _, _, _, _, _ = bV, bX, bZ, b2, b4, b6, b9, cb, cd, cg, ci
	J = m.G0
	b = J - 208
	m.G0 = b
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525644), 4)))))
	if K == 2 {
		goto b
	}
	L = Fn60174(m, 18525644)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	c = Fn60394(m, 3880)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 19
	d = 0
d:
	P = Fn59372(m, c+d+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	t = d + 204
	if t != 3876 {
		d = t
		goto d
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18525584, 4))) = c + 4
	Fn60173(m, 18526348)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526072, 4))) = 24463
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(18526372), 4)))))
	Fn8040(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = 0
	ab = Fn59375(m, b+4, 9359917, f, f, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, k[93]))
	ae = Fn59377(m, ad+3672, b+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn59370(m, b+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = 0
	ai = Fn59375(m, b+4, 296213, g, g, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, k[93]))
	al = Fn59377(m, ak, b+4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn59370(m, b+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = 0
	ap = Fn59375(m, b+4, 215536, h, h, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, k[93]))
	as = Fn59377(m, ar+204, b+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn59370(m, b+4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = 0
	aw = Fn59375(m, b+4, 434359, l, l, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, k[93]))
	az = Fn59377(m, ay+408, b+4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn59370(m, b+4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = 0
	aD = Fn59375(m, b+4, 89571, n, n, n)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, k[93]))
	aG = Fn59377(m, aF+612, b+4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn59370(m, b+4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	o = 0
	aK = Fn59375(m, b+4, 542868, o, o, o)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, k[93]))
	aN = Fn59377(m, aM+816, b+4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn59370(m, b+4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = 0
	aR = Fn59375(m, b+4, 254868, q, q, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, k[93]))
	aU = Fn59377(m, aT+1020, b+4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn59370(m, b+4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	r = 0
	aY = Fn59375(m, b+4, 328653, r, r, r)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, k[93]))
	a1 = Fn59377(m, a0+1224, b+4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn59370(m, b+4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = 0
	a5 = Fn59375(m, b+4, 215536, 824726, w, w)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, k[93]))
	a8 = Fn59377(m, a7+1428, b+4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn59370(m, b+4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	x = 0
	bc = Fn59375(m, b+4, 434359, 949069, x, x)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, k[93]))
	bf = Fn59377(m, be+1632, b+4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn59370(m, b+4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	y = 0
	bj = Fn59375(m, b+4, 89571, 782963, y, y)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, k[93]))
	bm = Fn59377(m, bl+1836, b+4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn59370(m, b+4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	z = 0
	bq = Fn59375(m, b+4, 542868, 836753, z, z)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, k[93]))
	bt = Fn59377(m, bs+2040, b+4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn59370(m, b+4)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	A = 0
	bx = Fn59375(m, b+4, 254868, 823112, A, A)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, k[93]))
	bA = Fn59377(m, bz+2244, b+4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn59370(m, b+4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	B = 0
	bE = Fn59375(m, b+4, 328653, 862300, B, B)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, k[93]))
	bH = Fn59377(m, bG+2448, b+4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn59370(m, b+4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	C = 0
	bL = Fn59375(m, b+4, 328653, 764031, C, C)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, k[93]))
	bO = Fn59377(m, bN+2652, b+4)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn59370(m, b+4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	D = 0
	bS = Fn59375(m, b+4, 296213, 1007002, D, D)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, k[93]))
	bV = Fn59377(m, bU+2856, b+4)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn59370(m, b+4)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	E = 0
	bZ = Fn59375(m, b+4, 296213, 791323, E, E)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *I(p.Add(a, k[93]))
	b2 = Fn59377(m, b1+3060, b+4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn59370(m, b+4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	F = 0
	b6 = Fn59375(m, b+4, 296213, 1015137, F, F)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, k[93]))
	b9 = Fn59377(m, b8+3264, b+4)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn59370(m, b+4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	G = 0
	cd = Fn59375(m, b+4, 215536, 1015137, G, G)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, k[93]))
	cg = Fn59377(m, cf+3468, b+4)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn59370(m, b+4)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	H = W
f:
	*I(p.Add(a, base.MemoryEA(m, 0, 18525648, 4))) = H
	Fn60175(m, 18525644)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
b:
	cm = *I(p.Add(a, base.MemoryEA(m, 0, 18525584, 4)))
	m.G0 = b + 208
	return cm
a:
	return 0
c:
	ck = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18525584, 4))) = ck
	H = 7
	goto f
e:
	R = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d == 0 {
		goto g
	}
	e = d
h:
	S = Fn59370(m, c+-200+e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = e + -204
	if s != 0 {
		e = s
		goto h
	}
g:
	Fn60395(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
}
func Fn65853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, x, d, c, bm, ai, N, aj, bn, ak, al, am, O, y, z, bo i
	var A, l, C, an, ao, ap, bp, bq, aq, P, ar, as, at, Q, au, av i
	var br, bs, R, S, e, aw, ax, ay, az, aA, aB, T, bt, bu, D, aC i
	var bv, aD, E, U, V, bw, bx, n, aE, aF, by, bz, aG, W, aH, aI i
	var aJ, X, aK, aL, aM, bA, bB, bC, o, aN, bD, aO, F, q, Y, bE i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, r, Z, aY, aZ, a0, G, aa i
	var s, a1, a2, ab, a3, a4, a5, a6, a7, ac, f, ad, ae, bF, bG, a8 i
	var a9, K, ba, af, bb, bc, bd, g, t, bH, bI, be, h, ag, bJ, bK i
	var bf, k, L, bg, ah i
	var bh, bi, bj, w, bk j
	bl = m.G0
	x = bl - 256
	m.G0 = x
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	ai = i(1) << (uint(bm) % 32)
	N = *I(p.Add(a, v(u(l0))+16))
	if u(ai) < u(c-N) {
		goto g
	}
	aj = N
h:
	bn = *I(p.Add(a, v(u(l0))+24))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	al = 4
	if u(ak) < u(al) {
		goto i
	}
	am = al
j:
	bh = *J(p.Add(a, v(u(l0))+80))
	O = *I(p.Add(a, v(u(l0))+36))
	y = *I(p.Add(a, v(u(l0))+40))
	z = *I(p.Add(a, v(u(l0))+92))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if bo != 0 {
		goto k
	}
	A = l0 + 44
	l = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-l) {
		goto l
	}
	E = l
	U = y
	V = z
b:
	if u(c) <= u(E) {
		goto m
	}
	bw = *I(p.Add(a, v(u(l0))+4))
	bx = *I(p.Add(a, v(u(l0))+36))
	n = E
n:
	aE = A + n&7<<2
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bw+8+n)), 0, 4)))
	bz = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(aE))) = i(u(by*-1640531535^bz) >> (uint(24-bx) % 32))
	aG = i(u(aF)>>4) & 268435440
	W = U + aG
	aH = 15
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aI&aH == 1 {
		goto o
	}
	aJ = 0
p:
	X = aJ + (aI+-1)&15
	*B(p.Add(a, u(W))) = b(X)
	*B(p.Add(a, base.MemoryEA(m, v(u(W+X)), 0, 1))) = b(aF)
	aK = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(V+aG<<(uint(aK)%32)+X<<(uint(aK)%32))), 0, 4))) = n
	aL = n + 1
	if u(aL) < u(c) {
		n = aL
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+28)) = c
	aM = A + c&7<<2
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 4)))
	*I(p.Add(a, u(aM))) = i(u(bB*-1640531535^base.I32_wrap_i64(bh)) >> (uint(24-O) % 32))
	o = bA
q:
	if bn != 0 {
		goto r
	}
	aN = aj
s:
	bD = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = bD + o
	aO = i(u(o)>>4) & 268435440
	F = y + aO
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	Y = 20
	bi = 0
t:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(F+Y+-8)), 0, 4)))
	aP = bE ^ o&255*16843009
	aQ = -2139062144
	bj = bi<<4 | base.I64_extend_i32_u(i(u((aP|aQ+-16843009|aP)&aQ*2113665)>>28))
	aR = Y + -4
	if 7 < u(aR) {
		Y = aR
		bi = bj
		goto t
	}
	aS = z + aO<<2
	aT = base.I32_wrap_i64(bj)
	aU = 65535
	if aT&aU == aU {
		s = 0
		goto a
	}
	aV = aT ^ -1
	aW = 15
	aX = 0
	w = base.I64_extend_i32_u(i(j(i(u(aV&65535)>>(uint(q&aW)%32)))|j(aV<<(uint((aX-q)&aW)%32)))) & 65535
	r = aX
	Z = i(1) << (uint(am) % 32)
u:
	if w == 0 {
		goto v
	}
	aY = base.I32_ctz(base.I32_wrap_i64(w))
w:
	aZ = (aY + q) & 15
	if aZ == 0 {
		G = r
		aa = Z
		goto x
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS+aZ<<2)), 0, 4)))
	if u(a0) < u(aN) {
		s = r
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+r<<2)), 0, 4))) = a0
	G = r + 1
	aa = Z + -1
x:
	bk = (w + -1) & w
	if bk == 0 {
		s = G
		goto a
	}
	if aa != 0 {
		w = bk
		r = G
		Z = aa
		goto u
	}
	s = G
a:
	a1 = 15
	if q&a1 == 1 {
		goto y
	}
	a2 = 0
z:
	ab = a2 + (q+-1)&15
	*B(p.Add(a, u(F))) = b(ab)
	*B(p.Add(a, base.MemoryEA(m, v(u(F+ab)), 0, 1))) = b(o)
	a3 = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = a3 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+ab<<2)), 0, 4))) = a3
	if s != 0 {
		goto A
	}
	ah = 3
c:
	m.G0 = x + 256
	return ah
g:
	aj = c - ai
	goto h
i:
	am = ak
	goto j
k:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = c
	o = i(u(bC*-1640531535^base.I32_wrap_i64(bh)) >> (uint(24-O) % 32))
	goto q
l:
	if 4294967199 < u(l) {
		R = y
		S = z
		goto B
	}
	C = 0
C:
	an = l + C
	ao = A + an&7<<2
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(d+8+l+C)), 0, 4)))
	bq = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(ao))) = i(u(bp*-1640531535^bq) >> (uint(24-O) % 32))
	aq = i(u(ap)>>4) & 268435440
	P = y + aq
	ar = 15
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if as&ar == 1 {
		goto D
	}
	at = 0
E:
	Q = at + (as+-1)&15
	*B(p.Add(a, u(P))) = b(Q)
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(ap)
	au = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(z+aq<<(uint(au)%32)+Q<<(uint(au)%32))), 0, 4))) = an
	av = C + 1
	if av != 96 {
		C = av
		goto C
	}
	br = *I(p.Add(a, v(u(l0))+40))
	bs = *I(p.Add(a, v(u(l0))+92))
	R = br
	S = bs
B:
	e = c + -32
	aw = 1
	ax = l1 + aw
	ay = d + e
	az = ax - ay + aw
	aA = 8
	if u(az) < u(aA) {
		goto F
	}
	aB = aA
G:
	if u(ax) < u(ay) {
		goto H
	}
	T = aB
I:
	if u(e+T) <= u(e) {
		E = e
		U = R
		V = S
		goto b
	}
	bt = *I(p.Add(a, v(u(l0))+36))
	bu = *I(p.Add(a, v(u(l0))+80))
	D = e
	aC = T
J:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+D&7<<2)), 0, 4))) = i(u(bv*-1640531535^bu) >> (uint(24-bt) % 32))
	aD = aC + -1
	if aD != 0 {
		D = D + 1
		aC = aD
		goto J
	}
	E = e
	U = R
	V = S
	goto b
D:
	at = ar
	goto E
F:
	aB = az
	goto G
H:
	T = 0
	goto I
o:
	aJ = aH
	goto p
r:
	aN = N
	goto s
v:
	aY = 0
	goto w
y:
	a2 = a1
	goto z
A:
	a4 = -3
	a5 = 4
	a6 = 3
	a7 = l2 + a4
	ac = 0
	f = a6
K:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x+ac<<2)), 0, 4)))
	ae = d + ad
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ae+f+-3)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l1+a4+f)), 0, 4)))
	if bF != bG {
		L = f
		goto d
	}
	if u(l1) < u(a7) {
		goto L
	}
	g = l1
	t = ae
M:
	if u(l2+-1) <= u(g) {
		h = g
		ag = t
		goto e
	}
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if bH != bI {
		h = g
		ag = t
		goto e
	}
	be = 2
	h = g + be
	ag = t + be
e:
	if u(l2) <= u(h) {
		bf = h
		goto N
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	bf = h + base.B2i32(bJ == bK)
N:
	k = bf - l1
f:
	if u(k) <= u(f) {
		L = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + a6 - ad
	if l1+k == l2 {
		ah = k
		goto c
	}
	L = k
d:
	bg = ac + 1
	if bg != s {
		ac = bg
		f = L
		goto K
	}
	ah = L
	goto c
L:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a8 != a9 {
		goto O
	}
	K = 0
P:
	ba = d + a5 + ad + K
	af = l1 + a5 + K
	if u(a7) <= u(af) {
		g = af
		t = ba
		goto M
	}
	bb = K + 4
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bc == bd {
		K = bb
		goto P
	}
	k = i(u(base.I32_ctz(bd^bc))>>3) + bb
	goto f
O:
	k = i(u(base.I32_ctz(a9^a8)) >> 3)
	goto f
}
func Fn65858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, w, d, c, bl, ak, N, al, bm, am, an, ao, O, x, y, bn i
	var z, l, A, ap, aq, ar, as, at, P, au, av, aw, Q, ax, ay, bo i
	var bp, R, S, e, az, aA, aB, aC, aD, aE, T, bq, C, aF, aG, D i
	var V, W, br, bs, n, aH, aI, aJ, aK, X, aL, aM, aN, Y, aO, aP i
	var aQ, bt, o, aR, bu, aS, E, F, Z, bv, aT, aU, aV, aW, q, aa i
	var aX, aY, aZ, a0, G, ab, r, a1, a2, ac, a3, a4, a5, a6, a7, ad i
	var f, ae, af, bw, bx, a8, a9, K, ba, ag, bb, bc, bd, g, s, by i
	var bz, be, h, ah, bA, bB, bf, k, L, bg, ai i
	var bh, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bi, aj, t j
	var bj j
	bk = m.G0
	w = bk - 256
	m.G0 = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	ak = i(1) << (uint(bl) % 32)
	N = *I(p.Add(a, v(u(l0))+16))
	if u(ak) < u(c-N) {
		goto g
	}
	al = N
h:
	bm = *I(p.Add(a, v(u(l0))+24))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	an = 6
	if u(am) < u(an) {
		goto i
	}
	ao = an
j:
	bh = *J(p.Add(a, v(u(l0))+80))
	O = *I(p.Add(a, v(u(l0))+36))
	x = *I(p.Add(a, v(u(l0))+40))
	y = *I(p.Add(a, v(u(l0))+92))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if bn != 0 {
		goto k
	}
	z = l0 + 44
	l = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-l) {
		goto l
	}
	D = l
	V = x
	W = y
b:
	if u(c) <= u(D) {
		goto m
	}
	br = *I(p.Add(a, v(u(l0))+4))
	bs = *I(p.Add(a, v(u(l0))+36))
	n = D
n:
	aH = 2
	aI = z + n&7<<(uint(aH)%32)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(br+8+n)), 0, 8)))
	bJ = *J(p.Add(a, v(u(l0))+80))
	bK = j(v(bI*-3523014627271114752^bJ) >> (uint(base.I64_extend_i32_u(56-bs)) % 64))
	*U(p.Add(a, u(aI))) = u(bK)
	aK = i(u(aJ)>>(uint(aH)%32)) & 1073741760
	X = V + aK
	aL = 63
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aM&aL == 1 {
		goto o
	}
	aN = 0
p:
	Y = aN + (aM+-1)&63
	*B(p.Add(a, u(X))) = b(Y)
	*B(p.Add(a, base.MemoryEA(m, v(u(X+Y)), 0, 1))) = b(aJ)
	aO = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(W+aK<<(uint(aO)%32)+Y<<(uint(aO)%32))), 0, 4))) = n
	aP = n + 1
	if u(aP) < u(c) {
		n = aP
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+28)) = c
	aQ = z + c&7<<2
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	bM = j(v(bL*-3523014627271114752^bh) >> (uint(base.I64_extend_i32_u(56-O)) % 64))
	*U(p.Add(a, u(aQ))) = u(bM)
	o = bt
q:
	if bm != 0 {
		goto r
	}
	aR = al
s:
	bu = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = bu + o
	aS = i(u(o)>>2) & 1073741760
	E = x + aS
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Z = 68
	bi = 0
t:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(E+Z+-8)), 0, 4)))
	aT = bv ^ o&255*16843009
	aU = -2139062144
	aj = bi<<4 | base.I64_extend_i32_u(i(u((aT|aU+-16843009|aT)&aU*2113665)>>28))
	aV = Z + -4
	if 7 < u(aV) {
		Z = aV
		bi = aj
		goto t
	}
	aW = y + aS<<2
	if aj == -1 {
		r = 0
		goto a
	}
	q = 0
	t = base.I64_rotr(aj^-1, base.I64_extend_i32_u(F))
	aa = i(1) << (uint(ao) % 32)
u:
	aX = base.I32_wrap_i64(t)
	if aX != 0 {
		goto v
	}
	aY = base.I32_ctz(base.I32_wrap_i64(j(v(t)>>32))) ^ 32
w:
	aZ = (aY + F) & 63
	if aZ == 0 {
		G = q
		ab = aa
		goto x
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aW+aZ<<2)), 0, 4)))
	if u(a0) < u(aR) {
		r = q
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+q<<2)), 0, 4))) = a0
	G = q + 1
	ab = aa + -1
x:
	bj = (t + -1) & t
	if bj == 0 {
		r = G
		goto a
	}
	if ab != 0 {
		q = G
		t = bj
		aa = ab
		goto u
	}
	r = G
a:
	a1 = 63
	if F&a1 == 1 {
		goto y
	}
	a2 = 0
z:
	ac = a2 + (F+-1)&63
	*B(p.Add(a, u(E))) = b(ac)
	*B(p.Add(a, base.MemoryEA(m, v(u(E+ac)), 0, 1))) = b(o)
	a3 = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = a3 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aW+ac<<2)), 0, 4))) = a3
	if r != 0 {
		goto A
	}
	ai = 3
c:
	m.G0 = w + 256
	return ai
g:
	al = c - ak
	goto h
i:
	ao = am
	goto j
k:
	*I(p.Add(a, v(u(l0))+28)) = c
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = base.I32_wrap_i64(j(v(bN*-3523014627271114752^bh) >> (uint(base.I64_extend_i32_u(56-O)) % 64)))
	goto q
l:
	if 4294967199 < u(l) {
		R = x
		S = y
		goto B
	}
	A = 0
C:
	ap = l + A
	aq = 2
	ar = z + ap&7<<(uint(aq)%32)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+l+A)), 0, 8)))
	bD = *J(p.Add(a, v(u(l0))+80))
	bE = j(v(bC*-3523014627271114752^bD) >> (uint(base.I64_extend_i32_u(56-O)) % 64))
	*U(p.Add(a, u(ar))) = u(bE)
	at = i(u(as)>>(uint(aq)%32)) & 1073741760
	P = x + at
	au = 63
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if av&au == 1 {
		goto D
	}
	aw = 0
E:
	Q = aw + (av+-1)&63
	*B(p.Add(a, u(P))) = b(Q)
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(as)
	ax = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(y+at<<(uint(ax)%32)+Q<<(uint(ax)%32))), 0, 4))) = ap
	ay = A + 1
	if ay != 96 {
		A = ay
		goto C
	}
	bo = *I(p.Add(a, v(u(l0))+40))
	bp = *I(p.Add(a, v(u(l0))+92))
	R = bo
	S = bp
B:
	e = c + -32
	az = 1
	aA = l1 + az
	aB = d + e
	aC = aA - aB + az
	aD = 8
	if u(aC) < u(aD) {
		goto F
	}
	aE = aD
G:
	if u(aA) < u(aB) {
		goto H
	}
	T = aE
I:
	if u(e+T) <= u(e) {
		D = e
		V = R
		W = S
		goto b
	}
	bq = *I(p.Add(a, v(u(l0))+36))
	bF = *J(p.Add(a, v(u(l0))+80))
	C = e
	aF = T
J:
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 8)))
	bH = j(v(bG*-3523014627271114752^bF) >> (uint(base.I64_extend_i32_u(56-bq)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(z+C&7<<2)), 0, 4))) = u(bH)
	aG = aF + -1
	if aG != 0 {
		C = C + 1
		aF = aG
		goto J
	}
	D = e
	V = R
	W = S
	goto b
D:
	aw = au
	goto E
F:
	aE = aC
	goto G
H:
	T = 0
	goto I
o:
	aN = aL
	goto p
r:
	aR = N
	goto s
v:
	aY = base.I32_ctz(aX)
	goto w
y:
	a2 = a1
	goto z
A:
	a4 = -3
	a5 = 4
	a6 = 3
	a7 = l2 + a4
	ad = 0
	f = a6
K:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w+ad<<2)), 0, 4)))
	af = d + ae
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(af+f+-3)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1+a4+f)), 0, 4)))
	if bw != bx {
		L = f
		goto d
	}
	if u(l1) < u(a7) {
		goto L
	}
	g = l1
	s = af
M:
	if u(l2+-1) <= u(g) {
		h = g
		ah = s
		goto e
	}
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if by != bz {
		h = g
		ah = s
		goto e
	}
	be = 2
	h = g + be
	ah = s + be
e:
	if u(l2) <= u(h) {
		bf = h
		goto N
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	bf = h + base.B2i32(bA == bB)
N:
	k = bf - l1
f:
	if u(k) <= u(f) {
		L = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + a6 - ae
	if l1+k == l2 {
		ai = k
		goto c
	}
	L = k
d:
	bg = ad + 1
	if bg != r {
		ad = bg
		f = L
		goto K
	}
	ai = L
	goto c
L:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a8 != a9 {
		goto O
	}
	K = 0
P:
	ba = d + a5 + ae + K
	ag = l1 + a5 + K
	if u(a7) <= u(ag) {
		g = ag
		s = ba
		goto M
	}
	bb = K + 4
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bc == bd {
		K = bb
		goto P
	}
	k = i(u(base.I32_ctz(bd^bc))>>3) + bb
	goto f
O:
	k = i(u(base.I32_ctz(a9^a8)) >> 3)
	goto f
}
func Fn65861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, w, d, c, bl, ak, N, al, bm, am, an, ao, O, x, y, bn i
	var z, l, A, ap, aq, ar, as, at, P, au, av, aw, Q, ax, ay, bo i
	var bp, R, S, e, az, aA, aB, aC, aD, aE, T, bq, C, aF, aG, D i
	var V, W, br, bs, n, aH, aI, aJ, aK, X, aL, aM, aN, Y, aO, aP i
	var aQ, bt, o, aR, bu, aS, E, F, Z, bv, aT, aU, aV, aW, q, aa i
	var aX, aY, aZ, a0, G, ab, r, a1, a2, ac, a3, a4, a5, a6, a7, ad i
	var f, ae, af, bw, bx, a8, a9, K, ba, ag, bb, bc, bd, g, s, by i
	var bz, be, h, ah, bA, bB, bf, k, L, bg, ai i
	var bh, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bi, aj, t j
	var bj j
	bk = m.G0
	w = bk - 256
	m.G0 = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	ak = i(1) << (uint(bl) % 32)
	N = *I(p.Add(a, v(u(l0))+16))
	if u(ak) < u(c-N) {
		goto g
	}
	al = N
h:
	bm = *I(p.Add(a, v(u(l0))+24))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	an = 6
	if u(am) < u(an) {
		goto i
	}
	ao = an
j:
	bh = *J(p.Add(a, v(u(l0))+80))
	O = *I(p.Add(a, v(u(l0))+36))
	x = *I(p.Add(a, v(u(l0))+40))
	y = *I(p.Add(a, v(u(l0))+92))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if bn != 0 {
		goto k
	}
	z = l0 + 44
	l = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-l) {
		goto l
	}
	D = l
	V = x
	W = y
b:
	if u(c) <= u(D) {
		goto m
	}
	br = *I(p.Add(a, v(u(l0))+4))
	bs = *I(p.Add(a, v(u(l0))+36))
	n = D
n:
	aH = 2
	aI = z + n&7<<(uint(aH)%32)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(br+8+n)), 0, 8)))
	bJ = *J(p.Add(a, v(u(l0))+80))
	bK = j(v(bI*-3523014627193847808^bJ) >> (uint(base.I64_extend_i32_u(56-bs)) % 64))
	*U(p.Add(a, u(aI))) = u(bK)
	aK = i(u(aJ)>>(uint(aH)%32)) & 1073741760
	X = V + aK
	aL = 63
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aM&aL == 1 {
		goto o
	}
	aN = 0
p:
	Y = aN + (aM+-1)&63
	*B(p.Add(a, u(X))) = b(Y)
	*B(p.Add(a, base.MemoryEA(m, v(u(X+Y)), 0, 1))) = b(aJ)
	aO = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(W+aK<<(uint(aO)%32)+Y<<(uint(aO)%32))), 0, 4))) = n
	aP = n + 1
	if u(aP) < u(c) {
		n = aP
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+28)) = c
	aQ = z + c&7<<2
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	bM = j(v(bL*-3523014627193847808^bh) >> (uint(base.I64_extend_i32_u(56-O)) % 64))
	*U(p.Add(a, u(aQ))) = u(bM)
	o = bt
q:
	if bm != 0 {
		goto r
	}
	aR = al
s:
	bu = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = bu + o
	aS = i(u(o)>>2) & 1073741760
	E = x + aS
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Z = 68
	bi = 0
t:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(E+Z+-8)), 0, 4)))
	aT = bv ^ o&255*16843009
	aU = -2139062144
	aj = bi<<4 | base.I64_extend_i32_u(i(u((aT|aU+-16843009|aT)&aU*2113665)>>28))
	aV = Z + -4
	if 7 < u(aV) {
		Z = aV
		bi = aj
		goto t
	}
	aW = y + aS<<2
	if aj == -1 {
		r = 0
		goto a
	}
	q = 0
	t = base.I64_rotr(aj^-1, base.I64_extend_i32_u(F))
	aa = i(1) << (uint(ao) % 32)
u:
	aX = base.I32_wrap_i64(t)
	if aX != 0 {
		goto v
	}
	aY = base.I32_ctz(base.I32_wrap_i64(j(v(t)>>32))) ^ 32
w:
	aZ = (aY + F) & 63
	if aZ == 0 {
		G = q
		ab = aa
		goto x
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aW+aZ<<2)), 0, 4)))
	if u(a0) < u(aR) {
		r = q
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+q<<2)), 0, 4))) = a0
	G = q + 1
	ab = aa + -1
x:
	bj = (t + -1) & t
	if bj == 0 {
		r = G
		goto a
	}
	if ab != 0 {
		q = G
		t = bj
		aa = ab
		goto u
	}
	r = G
a:
	a1 = 63
	if F&a1 == 1 {
		goto y
	}
	a2 = 0
z:
	ac = a2 + (F+-1)&63
	*B(p.Add(a, u(E))) = b(ac)
	*B(p.Add(a, base.MemoryEA(m, v(u(E+ac)), 0, 1))) = b(o)
	a3 = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = a3 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aW+ac<<2)), 0, 4))) = a3
	if r != 0 {
		goto A
	}
	ai = 3
c:
	m.G0 = w + 256
	return ai
g:
	al = c - ak
	goto h
i:
	ao = am
	goto j
k:
	*I(p.Add(a, v(u(l0))+28)) = c
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = base.I32_wrap_i64(j(v(bN*-3523014627193847808^bh) >> (uint(base.I64_extend_i32_u(56-O)) % 64)))
	goto q
l:
	if 4294967199 < u(l) {
		R = x
		S = y
		goto B
	}
	A = 0
C:
	ap = l + A
	aq = 2
	ar = z + ap&7<<(uint(aq)%32)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+l+A)), 0, 8)))
	bD = *J(p.Add(a, v(u(l0))+80))
	bE = j(v(bC*-3523014627193847808^bD) >> (uint(base.I64_extend_i32_u(56-O)) % 64))
	*U(p.Add(a, u(ar))) = u(bE)
	at = i(u(as)>>(uint(aq)%32)) & 1073741760
	P = x + at
	au = 63
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if av&au == 1 {
		goto D
	}
	aw = 0
E:
	Q = aw + (av+-1)&63
	*B(p.Add(a, u(P))) = b(Q)
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(as)
	ax = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(y+at<<(uint(ax)%32)+Q<<(uint(ax)%32))), 0, 4))) = ap
	ay = A + 1
	if ay != 96 {
		A = ay
		goto C
	}
	bo = *I(p.Add(a, v(u(l0))+40))
	bp = *I(p.Add(a, v(u(l0))+92))
	R = bo
	S = bp
B:
	e = c + -32
	az = 1
	aA = l1 + az
	aB = d + e
	aC = aA - aB + az
	aD = 8
	if u(aC) < u(aD) {
		goto F
	}
	aE = aD
G:
	if u(aA) < u(aB) {
		goto H
	}
	T = aE
I:
	if u(e+T) <= u(e) {
		D = e
		V = R
		W = S
		goto b
	}
	bq = *I(p.Add(a, v(u(l0))+36))
	bF = *J(p.Add(a, v(u(l0))+80))
	C = e
	aF = T
J:
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 8)))
	bH = j(v(bG*-3523014627193847808^bF) >> (uint(base.I64_extend_i32_u(56-bq)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(z+C&7<<2)), 0, 4))) = u(bH)
	aG = aF + -1
	if aG != 0 {
		C = C + 1
		aF = aG
		goto J
	}
	D = e
	V = R
	W = S
	goto b
D:
	aw = au
	goto E
F:
	aE = aC
	goto G
H:
	T = 0
	goto I
o:
	aN = aL
	goto p
r:
	aR = N
	goto s
v:
	aY = base.I32_ctz(aX)
	goto w
y:
	a2 = a1
	goto z
A:
	a4 = -3
	a5 = 4
	a6 = 3
	a7 = l2 + a4
	ad = 0
	f = a6
K:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w+ad<<2)), 0, 4)))
	af = d + ae
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(af+f+-3)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1+a4+f)), 0, 4)))
	if bw != bx {
		L = f
		goto d
	}
	if u(l1) < u(a7) {
		goto L
	}
	g = l1
	s = af
M:
	if u(l2+-1) <= u(g) {
		h = g
		ah = s
		goto e
	}
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if by != bz {
		h = g
		ah = s
		goto e
	}
	be = 2
	h = g + be
	ah = s + be
e:
	if u(l2) <= u(h) {
		bf = h
		goto N
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	bf = h + base.B2i32(bA == bB)
N:
	k = bf - l1
f:
	if u(k) <= u(f) {
		L = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + a6 - ae
	if l1+k == l2 {
		ai = k
		goto c
	}
	L = k
d:
	bg = ad + 1
	if bg != r {
		ad = bg
		f = L
		goto K
	}
	ai = L
	goto c
L:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a8 != a9 {
		goto O
	}
	K = 0
P:
	ba = d + a5 + ae + K
	ag = l1 + a5 + K
	if u(a7) <= u(ag) {
		g = ag
		s = ba
		goto M
	}
	bb = K + 4
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bc == bd {
		K = bb
		goto P
	}
	k = i(u(base.I32_ctz(bd^bc))>>3) + bb
	goto f
O:
	k = i(u(base.I32_ctz(a9^a8)) >> 3)
	goto f
}
