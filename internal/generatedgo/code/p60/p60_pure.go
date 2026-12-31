package p60

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p59"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn9959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, h, D, H, K, k, L, w, N, O, P, j, E, Q, R, S i
	var l, T, x, U, V, W, c, F, X, Y, n, Z, y, aa, ab, ac i
	var o, ad, ae, q, af, z, ag, ah, ai, r, aj, ak, s, al, A, am i
	var an, ao, g, ap, aq, ar, as, at, au, av, t, aw, C, ax, ay, az i
	var d, G, e i
	f = 0
	h = m.G0
	switch l1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		e = f
	}
b:
	return e
h:
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+380)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	C = *I(p.Add(a, v(u(t))+4))
	if u(aw-C) < 64 {
		goto i
	}
	*I(p.Add(a, v(u(t))+4)) = C + 64
	d = C
j:
	if d == 0 {
		e = f
		goto b
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = G
	*I(p.Add(a, v(u(d))+16)) = 9
	*I(p.Add(a, u(d))) = 9751260
	*B(p.Add(a, v(u(d))+20)) = b(G)
	*J(p.Add(a, v(u(d))+8)) = 1
	*I(p.Add(a, v(u(d))+24)) = d + 28
	e = d
	goto b
g:
	aj = m.G1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+380)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	A = *I(p.Add(a, v(u(s))+4))
	if u(al-A) < 16 {
		goto k
	}
	*I(p.Add(a, v(u(s))+4)) = A + 16
	g = A
l:
	if g == 0 {
		e = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9731692
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 532, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = ar
	Fn9962(m, g, l0, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return g
e:
	ad = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+380)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	z = *I(p.Add(a, v(u(q))+4))
	if u(af-z) < 16 {
		goto m
	}
	*I(p.Add(a, v(u(q))+4)) = z + 16
	r = z
n:
	if r == 0 {
		e = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 9749360
	return r
f:
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	y = *I(p.Add(a, v(u(n))+4))
	if u(Z-y) < 16 {
		goto o
	}
	*I(p.Add(a, v(u(n))+4)) = y + 16
	o = y
p:
	if o == 0 {
		e = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9749288
	return o
d:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	if 19 < u(D) {
		goto c
	}
	if i(1)<<(uint(D)%32)&949376 == 0 {
		goto c
	}
	H = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	w = *I(p.Add(a, v(u(k))+4))
	if u(L-w) < 24 {
		goto q
	}
	*I(p.Add(a, v(u(k))+4)) = w + 24
	j = w
r:
	if j == 0 {
		e = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4))) = l2
	*I(p.Add(a, u(j))) = 9731736
	E = i(*B(p.Add(a, v(u(l2))+98)))
	Q = base.B2i32(u(E) < 19) & i(base.Ui32(i(414848))>>(uint(E)%32))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 1))) = b(Q)
	return j
c:
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	x = *I(p.Add(a, v(u(l))+4))
	if u(T-x) < 120 {
		goto s
	}
	*I(p.Add(a, v(u(l))+4)) = x + 120
	c = x
t:
	if c == 0 {
		e = f
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(F)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, u(c))) = 9749180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = l3
	*I(p.Add(a, v(u(c))+16)) = F
	*I(p.Add(a, v(u(c))+12)) = c + 29
	return c
q:
	N = Fn52150(m, k, 24)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		j = N
		goto r
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
s:
	U = Fn52150(m, l, 120)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		c = U
		goto t
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aa = Fn52150(m, n, 16)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		o = aa
		goto p
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = Fn52150(m, q, 16)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		r = ag
		goto n
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	am = Fn52150(m, s, 16)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		g = am
		goto l
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = Fn52150(m, t, 64)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		d = ax
		goto j
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, r, b, s, c, d, t, g, h, w, x, e, y, l, j, k i
	var z, A, f, B, C, D, E, F, G, n, H, J, o, K i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 532, 4)))
	b = m.T0[r].(func(*base.Module, i) i)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	c = b << 2
	if u(c) < u(b) {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = (c + 7) & -8
	if u(t-g) < u(h) {
		goto e
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
f:
	if e == 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, e, i(0), c)
c:
	*I(p.Add(a, v(u(l0))+4)) = e
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		goto d
	}
	l = 0
	j = l
	k = l
g:
	z = *I(p.Add(a, u(l2)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 536, 4)))
	f = m.T0[A].(func(*base.Module, i, i) i)(m, l2, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 84, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	n = Fn9959(m, l1, E, f, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(J+k)), 0, 4))) = n
	if n == 0 {
		goto d
	}
	o = j + 1
	K = *I(p.Add(a, v(u(l0))+8))
	if u(o) < u(K) {
		j = o
		k = k + 4
		goto g
	}
d:
	return
a:
	return
b:
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
e:
	w = Fn52150(m, d, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto f
}
func Fn17361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var by, c, bz, bA, aG, bB, bC, bD, bE, bF, bG, bH, bI, r, bJ, bK i
	var R, bL, bM, bN, S, s, t, T, aH, aI, bO, aJ, bP, D, bQ, bR i
	var aK, bS, U, bT, E, bU, bV, bW, bX, bY, V, bZ, b0, b1, b2, b3 i
	var aL, b4, b5, b6, b7, b8, aM, W, n, b9, ca, cb, aN, X, cc, cd i
	var Y, ce, cf, cg, w, k, x, y, l, aO, o, Z, e, ch, ci, cj i
	var ck, cl, cm, aP, cn, co, cp, aa, cq, cr, cs, ct, z, cu, cv, ab i
	var cw, cx, cy, aQ, cz, cA, cB, cC, cD, cE, cF, aR, cG, cH, cI, cJ i
	var cK, cL, aS, cM, cN, cO, ac, aT, cP, aU, cQ, ad, aV, cR, cS, aW i
	var cT, cU, cV, cW, aX, cX, cY, cZ, F, c0, c1, aY, aZ, c2, c3, c4 i
	var c5, G, c6, a0, c7, c8, K, c9, a1, da, ae, q, db, dc, dd, de i
	var L, a2, af, df, a3, f, dg, dh, di, dj, dk, dl, dm, N, O, dn i
	var a4, a5, a6, do, dp, dq, dr, ag, ds, dt, du, ah, dv, dw, dx, a7 i
	var dy, dz, dA, dB, dC, dD, dE, ai, a8, a9, dF, dG, dH, dI, dJ, dK i
	var aj, dL, dM, dN, ak, ba, dO, dP, bb, dQ, dR, dS, dT, dU, dV, dW i
	var dX, dY, dZ, al, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, bc i
	var eb, ec, ed, P, ee, ef, eg, eh, ei, ej, am, ek, el, em, bd, en i
	var be, bf, an, ao, eo, ep, eq, er, es, et, ap, eu, ev, aq, ew, ex i
	var ey, Q, bg, bh, ez, eA, eB, ar, eC, eD, eE, eF, eG, eH, as, eI i
	var eJ, eK, at, eL, eM, eN, eO, eP, eQ, au, eR, eS, eT, eU, eV, eW i
	var eX, av, eY, eZ, e0, bi, e1, e2, aw, e3, e4, e5, e6, e7, e8, e9 i
	var ax, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo i
	var ay, fp, fq, fr, az, bj, fs, bk, g, h, ft, bl, bm, bn, fu, bo i
	var aA, bp, fv, fw, aB, fx, fy, fz, A, fA, fB, aC, fC, fD, fE, fF i
	var fG, fH, aD, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU i
	var fV, fW, fX, bq, br, bs, fY, bt, fZ, aE, bu, f0, f1, bv, f2, f3 i
	var bw, f4, f5, f6, C, f7, f8, aF, f9, ga, gb, d i
	var bx, gc, gd, ge, gf, gg, gh, gi, gj j
	_, _, _, _, _, _, _ = c6, c9, dH, dV, eU, e6, fM
	by = m.G0
	c = by - 272
	m.G0 = c
	bz = m.G1
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz+384)), 0, 4)))
	aG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 1))) = b(aG)
	*B(p.Add(a, v(u(c))+244)) = b(aG)
	*I(p.Add(a, v(u(c))+240)) = 0
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	bC = *I(p.Add(a, u(l0)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 664, 4)))
	bE = m.T0[bD].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto f
	}
	bG = Fn17311(m, bB, 0, l0+940, bE, c+240)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto f
	}
	if bG == 0 {
		goto M
	}
	bI = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bI)
	r = 1
	bJ = i(*B(p.Add(a, v(u(c))+264)))
	if bJ != r {
		d = r
		goto c
	}
	bK = i(*B(p.Add(a, v(u(c))+244)))
	if bK&1 != 0 {
		d = r
		goto c
	}
	R = *I(p.Add(a, v(u(c))+240))
	if R == 0 {
		d = r
		goto c
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	m.T0[bM].(func(*base.Module, i))(m, R)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = r
c:
	m.G0 = c + 272
	return d
j:
	C = 1
	f7 = i(*B(p.Add(a, v(u(c))+264)))
	if f7 != C {
		d = C
		goto c
	}
	f8 = i(*B(p.Add(a, v(u(c))+244)))
	if f8&1 != 0 {
		d = C
		goto c
	}
	aF = *I(p.Add(a, v(u(c))+240))
	if aF == 0 {
		d = C
		goto c
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(f9)), 4, 4)))
	m.T0[ga].(func(*base.Module, i))(m, aF)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	d = C
	goto c
g:
	f6 = 1
	*B(p.Add(a, v(u(l0))+106)) = b(f6)
	d = 0
	goto c
y:
	bw = *I(p.Add(a, v(u(l0))+936))
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 24, 4)))
	Fn28203(m, f4, bw)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto g
z:
	bs = *I(p.Add(a, v(u(l0))+936))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 24, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(fY)), 1828, 4)))
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 36, 4)))
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(bs)), 104, 2))))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(fZ+aE<<2)), 0, 4)))
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 8, 4)))
	if f0 == 0 {
		goto N
	}
	*I(p.Add(a, v(u(bu))+8)) = 0
N:
	f1 = *I(p.Add(a, u(bt)))
	bv = f1 + i(u(aE)>>3)
	f2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 1))))
	f3 = f2 & base.I32_rotl(i(-2), aE&7)
	*B(p.Add(a, u(bv))) = b(f3)
	if br&1 == 0 {
		goto g
	}
	goto y
A:
	if bq&1 == 0 {
		goto g
	}
	goto y
f:
	fF = i(m.ExcTag)
	gh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 1))))
	if fG != 1 {
		goto m
	}
	fH = i(*B(p.Add(a, v(u(c))+244)))
	if fH&1 != 0 {
		goto m
	}
	aD = *I(p.Add(a, v(u(c))+240))
	if aD == 0 {
		goto m
	}
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(fI)), 4, 4)))
	m.T0[fJ].(func(*base.Module, i))(m, aD)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
m:
	{
		m.ExcTag = u(fF)
		m.ExcVals[0] = v(gh)
		m.ExcPending = 1
	}
	fL = i(m.ExcTag)
	gi = j(m.ExcVals[0])
	m.ExcPending = 0
	if fL == 0 {
		goto O
	}
	m.ExcPending = 1
a:
	return 0
M:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if S == 0 {
		goto P
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1828, 4)))
	if t == 0 {
		goto Q
	}
	T = 0
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 104, 2))))
	aI = i(1) << (uint(aH&7) % 32)
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	aJ = i(u(aH) >> 3)
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO+aJ)), 0, 1))))
	D = base.B2i32(aI&bP != T)
	bQ = *I(p.Add(a, u(t)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ+aJ)), 0, 1))))
	aK = aI & bR
	bS = *I(p.Add(a, v(u(l0))+116))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 106, 1))))
	if bT == T {
		goto R
	}
	aN = base.B2i32(aK != 0)
	X = D
S:
	cc = i(*B(p.Add(a, v(u(c))+264)))
	if cc != 1 {
		goto n
	}
	cd = i(*B(p.Add(a, v(u(c))+244)))
	if cd&1 != 0 {
		goto n
	}
	Y = *I(p.Add(a, v(u(c))+240))
	if Y == 0 {
		goto n
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 4, 4)))
	m.T0[cf].(func(*base.Module, i))(m, Y)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
n:
	if aN == 0 {
		bq = X
		goto A
	}
	br = X
	goto z
k:
	l = l0 + 964
	aO = c + 144
	o = 1
	Z = w
	e = x
T:
	ch = *I(p.Add(a, v(u(l0))+128))
	if u(ch) <= u(o) {
		goto U
	}
	ci = *I(p.Add(a, v(u(l0))+116))
	cj = Fn17279(m, l0+220, bA, ci, o, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto f
	}
	if cj == 0 {
		goto V
	}
	cl = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(cl)
	goto j
Q:
	n = 0
	b9 = *I(p.Add(a, v(u(l0))+116))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 106, 1))))
	if cb == n {
		w = n
		k = s
		x = n
		y = n
		goto k
	}
	aN = n
	X = n
	goto S
R:
	if aK != 0 {
		goto W
	}
	w = T
	k = s
	x = D
	y = 0
	goto k
P:
	E = 0
	bU = *I(p.Add(a, v(u(l0))+116))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 106, 1))))
	if bW != 1 {
		w = E
		k = E
		x = E
		y = E
		goto k
	}
	bX = i(*B(p.Add(a, v(u(c))+264)))
	if bX != 1 {
		goto g
	}
	bY = i(*B(p.Add(a, v(u(c))+244)))
	if bY&1 != 0 {
		goto g
	}
	V = *I(p.Add(a, v(u(c))+240))
	if V == 0 {
		goto g
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	m.T0[b0].(func(*base.Module, i))(m, V)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto g
W:
	b2 = *I(p.Add(a, u(U)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 280, 4)))
	aL = m.T0[b3].(func(*base.Module, i) i)(m, U)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto f
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 116, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, aL)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto f
	}
	aM = t + 64
	W = 1
	if b7 != W {
		w = W
		k = s
		x = D
		y = aM
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 68, 4))) = 0
	w = W
	k = s
	x = D
	y = aM
	goto k
X:
	A = 1
	fA = i(*B(p.Add(a, v(u(c))+264)))
	if fA != A {
		d = A
		goto c
	}
	fB = i(*B(p.Add(a, v(u(c))+244)))
	if fB&1 != 0 {
		d = A
		goto c
	}
	aC = *I(p.Add(a, v(u(c))+240))
	if aC == 0 {
		d = A
		goto c
	}
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(fC)), 4, 4)))
	m.T0[fD].(func(*base.Module, i))(m, aC)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	d = A
	goto c
B:
	fv = i(*B(p.Add(a, v(u(c))+232)))
	if fv != 1 {
		goto o
	}
	fw = i(*B(p.Add(a, v(u(c))+212)))
	if fw&1 != 0 {
		goto o
	}
	aB = *I(p.Add(a, v(u(c))+208))
	if aB == 0 {
		goto o
	}
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(fx)), 4, 4)))
	m.T0[fy].(func(*base.Module, i))(m, aB)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
o:
	if aA == 5 {
		goto Y
	}
	if aA != 0 {
		goto X
	}
Y:
	o = o + 2
	Z = bo
	e = bp
	goto T
C:
	if -1 < bl {
		goto Z
	}
	fu = *I(p.Add(a, v(u(c))+144))
	Fn9058(m, fu)
	a = m.M
Z:
	bo = 0
	aA = bm
	bp = bn
	goto B
d:
	ft = *I(p.Add(a, v(u(c))+140))
	bl = ft
	bm = g
	bn = h
	goto C
D:
	g = 0
	h = bk
	goto d
p:
	bj = 0
	Fn12039(m, c+132, bj)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto f
	}
	g = bj
	h = az
	goto d
h:
	fm = i(m.ExcTag)
	gg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 1))))
	if fn != 1 {
		goto q
	}
	fo = i(*B(p.Add(a, v(u(c))+212)))
	if fo&1 != 0 {
		goto q
	}
	ay = *I(p.Add(a, v(u(c))+208))
	if ay == 0 {
		goto q
	}
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(fp)), 4, 4)))
	m.T0[fq].(func(*base.Module, i))(m, ay)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
q:
	{
		m.ExcTag = u(fm)
		m.ExcVals[0] = v(gg)
		m.ExcPending = 1
	}
	goto f
aa:
	az = e
	goto p
b:
	fj = i(m.ExcTag)
	gf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	if -1 < fk {
		goto ab
	}
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	Fn9058(m, fl)
	a = m.M
ab:
	{
		m.ExcTag = u(fj)
		m.ExcVals[0] = v(gf)
		m.ExcPending = 1
	}
	goto h
e:
	fh = i(m.ExcTag)
	ge = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn12039(m, c+132, 0)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto b
	}
	{
		m.ExcTag = u(fh)
		m.ExcVals[0] = v(ge)
		m.ExcPending = 1
	}
	goto b
l:
	fd = *I(p.Add(a, v(u(c))+132))
	*I(p.Add(a, v(u(c))+132)) = 0
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(fe)), 28, 4)))
	m.T0[ff].(func(*base.Module, i, i, i))(m, ai, f, fd)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto e
	}
	goto aa
ac:
	e6 = Fn17281(m, c+8)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto e
	}
	e8 = i(*B(p.Add(a, v(u(c))+120)))
	if e8 != 1 {
		goto l
	}
	e9 = i(*B(p.Add(a, v(u(c))+100)))
	if e9&1 != 0 {
		goto l
	}
	ax = *I(p.Add(a, v(u(c))+96))
	if ax == 0 {
		goto l
	}
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(fa)), 4, 4)))
	m.T0[fb].(func(*base.Module, i))(m, ax)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto l
E:
	e1 = i(*B(p.Add(a, v(u(c))+264)))
	if e1 != 1 {
		goto r
	}
	e2 = i(*B(p.Add(a, v(u(c))+244)))
	if e2&1 != 0 {
		goto r
	}
	aw = *I(p.Add(a, v(u(c))+240))
	if aw == 0 {
		goto r
	}
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 4, 4)))
	m.T0[e4].(func(*base.Module, i))(m, aw)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
r:
	if Z&1 != 0 {
		br = e
		goto z
	}
	bq = e
	goto A
U:
	eU = Fn28887(m, l1, c+240)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto e
	}
	eW = i(*B(p.Add(a, v(u(c))+264)))
	if eW != 1 {
		goto s
	}
	eX = i(*B(p.Add(a, v(u(c))+244)))
	if eX&1 != 0 {
		goto s
	}
	av = *I(p.Add(a, v(u(c))+240))
	if av == 0 {
		goto s
	}
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(eY)), 4, 4)))
	m.T0[eZ].(func(*base.Module, i))(m, av)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
s:
	bi = 0
	*B(p.Add(a, v(u(l0))+106)) = b(bi)
	d = bi
	goto c
V:
	cm = *I(p.Add(a, v(u(l0))+924))
	aP = cm + o<<3
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if cn != 1 {
		goto E
	}
	co = *I(p.Add(a, v(u(l0))+248))
	cp = *I(p.Add(a, v(u(l0))+244))
	if cp < 0 {
		goto ad
	}
	aa = l0 + 248
ae:
	if aa == 0 {
		goto E
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	cr = Fn17362(m, aa+cq*84, l, c+240)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto f
	}
	if cr == 0 {
		goto af
	}
	ct = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ct)
	z = 1
	cu = i(*B(p.Add(a, v(u(c))+264)))
	if cu != z {
		d = z
		goto c
	}
	cv = i(*B(p.Add(a, v(u(c))+244)))
	if cv&1 != 0 {
		d = z
		goto c
	}
	ab = *I(p.Add(a, v(u(c))+240))
	if ab == 0 {
		d = z
		goto c
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 4, 4)))
	m.T0[cx].(func(*base.Module, i))(m, ab)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	d = z
	goto c
ad:
	aa = co
	goto ae
af:
	aQ = 1
	*B(p.Add(a, v(u(c))+232)) = b(aQ)
	*B(p.Add(a, v(u(c))+212)) = b(aQ)
	*I(p.Add(a, v(u(c))+208)) = 0
	cz = *I(p.Add(a, v(u(l0))+116))
	cA = *I(p.Add(a, u(l0)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 664, 4)))
	cC = m.T0[cB].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto h
	}
	cE = Fn17339(m, cz, o+1, cC, l0+160, l0+180, c+208)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto h
	}
	if cE != 0 {
		goto F
	}
	if Z&1 == 0 {
		goto G
	}
	aR = 0
	*B(p.Add(a, v(u(c))+8)) = b(aR)
	*B(p.Add(a, v(u(c))+136)) = b(aR)
	cG = *I(p.Add(a, v(u(l0))+936))
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 1))))
	cI = Fn28928(m, c+240, cG, l, c+208, (cH^-1)&1, y, c+8, c+136)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto h
	}
	if cI == 0 {
		goto ag
	}
	cK = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(cK)
	ac = 1
H:
	bo = 1
	aA = ac
	bp = e
	goto B
F:
	eO = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(eO)
	eP = i(*B(p.Add(a, v(u(c))+232)))
	if eP != 1 {
		goto j
	}
	eQ = i(*B(p.Add(a, v(u(c))+212)))
	if eQ&1 != 0 {
		goto j
	}
	au = *I(p.Add(a, v(u(c))+208))
	if au == 0 {
		goto j
	}
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 4, 4)))
	m.T0[eS].(func(*base.Module, i))(m, au)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto j
G:
	cV = i(*B(p.Add(a, v(u(c))+264)))
	if cV != 1 {
		goto ah
	}
	cW = *I(p.Add(a, v(u(c))+240))
	F = cW
ai:
	if F == 0 {
		goto F
	}
	bx = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 8))) = bx
	*J(p.Add(a, base.MemoryEA(m, v(u(c+148)), 0, 8))) = bx
	c0 = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+136)) = c0
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 976, 4)))
	aY = *I(p.Add(a, v(u(l0))+968))
	if aY < 0 {
		goto aj
	}
	aZ = aY
ak:
	c2 = Fn28904(m, F, l, aZ, c+136, 0, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	if c2 == 0 {
		goto al
	}
	c4 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(c4)
i:
	g = 1
	h = e
	goto d
am:
	aT = *I(p.Add(a, v(u(l0))+936))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 24, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 1828, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 36, 4)))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 104, 2))))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(cQ+ad<<2)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	if cR == 0 {
		goto an
	}
	*I(p.Add(a, v(u(aV))+8)) = 0
an:
	cS = *I(p.Add(a, u(aU)))
	aW = cS + i(u(ad)>>3)
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	cU = cT & base.I32_rotl(i(-2), ad&7)
	*B(p.Add(a, u(aW))) = b(cU)
	goto G
ag:
	cL = i(*B(p.Add(a, v(u(c))+8)))
	if cL != 1 {
		goto am
	}
	aS = 5
	cM = i(*B(p.Add(a, v(u(c))+136)))
	if e&cM&1 == 0 {
		ac = aS
		goto H
	}
	cN = *I(p.Add(a, v(u(l0))+936))
	Fn28202(m, k, cN, l, 0, c+208)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto h
	}
	ac = aS
	goto H
ah:
	aX = Fn28850(m, c+240)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto h
	}
	cY = 1
	*B(p.Add(a, v(u(c))+264)) = b(cY)
	*I(p.Add(a, v(u(c))+240)) = aX
	cZ = 0
	*B(p.Add(a, v(u(c))+244)) = b(cZ)
	F = aX
	goto ai
aj:
	aZ = c1
	goto ak
al:
	c5 = *I(p.Add(a, v(u(c))+148))
	G = *I(p.Add(a, v(u(c))+140))
	c6 = base.B2i32(G < 0)
	if G < 0 {
		goto ao
	}
	a0 = G
ap:
	if a0 != 0 {
		goto aq
	}
	c7 = i(*B(p.Add(a, v(u(l0))+960)))
	if c7 == 1 {
		goto ar
	}
	g = 5
	h = e
	goto d
aq:
	bd = i(*B(p.Add(a, v(u(c))+232)))
	en = *I(p.Add(a, v(u(c))+144))
	if G < 0 {
		goto as
	}
	be = aO
at:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	if an != 0 {
		goto au
	}
	if bd&1 == 0 {
		goto av
	}
	ao = *I(p.Add(a, v(u(c))+208))
	if ao == 0 {
		goto I
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 24, 4)))
	eq = m.T0[ep].(func(*base.Module, i) i)(m, ao)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto b
	}
	ap = eq
aw:
	if ap == 0 {
		goto I
	}
	eu = i(*B(p.Add(a, v(u(c))+264)))
	if eu != 1 {
		goto t
	}
	ev = i(*B(p.Add(a, v(u(c))+244)))
	if ev&1 != 0 {
		goto t
	}
	aq = *I(p.Add(a, v(u(c))+240))
	if aq == 0 {
		goto t
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 4, 4)))
	m.T0[ex].(func(*base.Module, i))(m, aq)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
t:
	Q = 0
	*B(p.Add(a, v(u(c))+244)) = b(Q)
	*I(p.Add(a, v(u(c))+240)) = ap
	bg = 1
	*B(p.Add(a, v(u(c))+264)) = b(bg)
	if e&bg == Q {
		g = Q
		h = Q
		goto d
	}
	bh = *I(p.Add(a, v(u(l0))+936))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 24, 4)))
	Fn28203(m, ez, bh)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	g = 0
	h = 0
	goto d
ao:
	a0 = c5
	goto ap
ar:
	c8 = *I(p.Add(a, v(u(l0))+972))
	K = *I(p.Add(a, v(u(l0))+968))
	c9 = base.B2i32(K < 0)
	if K < 0 {
		goto ax
	}
	a1 = l0 + 972
ay:
	da = *I(p.Add(a, v(u(l0))+976))
	if K < 0 {
		goto az
	}
	ae = K
aA:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(a1+ae<<2+-4)), 0, 4)))
	db = Fn28904(m, F, l, ae+-1, c+136, 0, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	if db == 0 {
		goto aB
	}
	dd = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(dd)
	goto i
ax:
	a1 = c8
	goto ay
az:
	ae = da
	goto aA
aB:
	de = *I(p.Add(a, v(u(c))+148))
	L = *I(p.Add(a, v(u(c))+140))
	if L < 0 {
		goto aC
	}
	a2 = L
aD:
	if a2 == 0 {
		bl = L
		bm = 5
		bn = e
		goto C
	}
	af = 0
	df = *I(p.Add(a, v(u(c))+144))
	if L < af {
		goto aE
	}
	a3 = aO
aF:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	switch dg {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		g = af
		h = e
		goto d
	}
aC:
	a2 = de
	goto aD
aE:
	a3 = df
	goto aF
aG:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 8, 4)))
	d7 = m.T0[d6].(func(*base.Module, i) i)(m, f)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	if d7 != 6 {
		g = af
		h = e
		goto d
	}
	d9 = i(*B(p.Add(a, v(u(c))+232)))
	if d9 != 1 {
		goto aI
	}
	ea = *I(p.Add(a, v(u(c))+208))
	P = ea
aJ:
	if P == 0 {
		goto J
	}
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 24, 4)))
	eg = m.T0[ef].(func(*base.Module, i) i)(m, P)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	ei = Fn28845(m, f, q+20, eg)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto b
	}
	if ei != 0 {
		goto J
	}
	am = 0
	if e&1 == am {
		g = am
		h = am
		goto d
	}
	ek = *I(p.Add(a, v(u(l0))+936))
	Fn28202(m, k, ek, l, 1, c+208)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	bk = 1
	goto D
aH:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 8, 4)))
	dj = m.T0[di].(func(*base.Module, i) i)(m, f)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	if dj != 7 {
		goto aK
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	dm = *I(p.Add(a, v(u(f))+8))
	N = (dl - dm) >> 2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))))
	if dn != 1 {
		goto aL
	}
	if u(O) < u(N) {
		goto aM
	}
	a4 = 0
aN:
	a6 = a4
aO:
	do = Fn28889(m, c+208)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	dq = Fn28843(m, f, a6, do)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	if dq != 0 {
		goto aP
	}
	ag = 0
	if e&1 == ag {
		g = ag
		h = ag
		goto d
	}
	ds = *I(p.Add(a, v(u(l0))+936))
	Fn28202(m, k, ds, l, 1, c+208)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	bk = 1
	goto D
aK:
	ah = Fn17363(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+132)) = ah
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))))
	if dw != 0 {
		a7 = 0
		goto aQ
	}
	dx = *I(p.Add(a, v(u(q))+4))
	a7 = base.B2i32(dx != 0)
aQ:
	if ah == 0 {
		goto u
	}
	dy = Fn12038(m, ah, f)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto e
	}
	if dy != 0 {
		goto u
	}
	dA = *I(p.Add(a, v(u(c))+132))
	dB = Fn28889(m, c+208)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto e
	}
	dD = Fn28843(m, dA, a7, dB)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto e
	}
	if dD != 0 {
		goto u
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ai != 0 {
		goto aR
	}
	a8 = *I(p.Add(a, v(u(c))+132))
	a9 = 0
	*I(p.Add(a, v(u(c))+132)) = a9
	dF = 1
	*B(p.Add(a, v(u(c))+32)) = b(dF)
	*B(p.Add(a, v(u(c))+12)) = b(a9)
	*I(p.Add(a, v(u(c))+8)) = a8
	if a8 != 0 {
		goto aS
	}
	dG = 1
	*B(p.Add(a, v(u(c))+12)) = b(dG)
aS:
	dH = Fn28887(m, c+240, c+8)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto e
	}
	dJ = i(*B(p.Add(a, v(u(c))+32)))
	if dJ != 1 {
		goto v
	}
	dK = i(*B(p.Add(a, v(u(c))+12)))
	if dK&1 != 0 {
		goto v
	}
	aj = *I(p.Add(a, v(u(c))+8))
	if aj == 0 {
		goto v
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 4, 4)))
	m.T0[dM].(func(*base.Module, i))(m, aj)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
v:
	ak = 0
	if e&1 == ak {
		az = ak
		goto p
	}
	ba = *I(p.Add(a, v(u(l0))+936))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 24, 4)))
	Fn28203(m, dO, ba)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto e
	}
	az = ak
	goto p
aL:
	if u(N) < u(O) {
		goto aT
	}
	a5 = O
aU:
	a6 = a5
	goto aO
aM:
	a4 = N + (O ^ -1)
	goto aN
aT:
	a5 = N
	goto aU
aP:
	du = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(du)
	goto i
u:
	d3 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(d3)
	Fn12039(m, c+132, 0)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto e
	}
	goto i
aR:
	if e&1 == 0 {
		goto l
	}
	bb = 1
	*B(p.Add(a, v(u(c))+120)) = b(bb)
	dQ = *I(p.Add(a, v(u(c))+132))
	*I(p.Add(a, v(u(c))+96)) = dQ
	*B(p.Add(a, v(u(c))+100)) = b(bb)
	dR = *I(p.Add(a, v(u(l0))+936))
	Fn28903(m, c+8, f)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto w
	}
	Fn28202(m, k, dR, c+8, 0, c+96)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto aV
	}
	goto ac
w:
	dX = i(m.ExcTag)
	gd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))))
	if dY != 1 {
		goto x
	}
	dZ = i(*B(p.Add(a, v(u(c))+100)))
	if dZ&1 != 0 {
		goto x
	}
	al = *I(p.Add(a, v(u(c))+96))
	if al == 0 {
		goto x
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 4, 4)))
	m.T0[d1].(func(*base.Module, i))(m, al)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
x:
	{
		m.ExcTag = u(dX)
		m.ExcVals[0] = v(gd)
		m.ExcPending = 1
	}
	goto e
aV:
	dU = i(m.ExcTag)
	gc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dV = Fn17281(m, c+8)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto w
	}
	{
		m.ExcTag = u(dU)
		m.ExcVals[0] = v(gc)
		m.ExcPending = 1
	}
	goto w
aI:
	bc = Fn28850(m, c+208)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	ec = 1
	*B(p.Add(a, v(u(c))+232)) = b(ec)
	*I(p.Add(a, v(u(c))+208)) = bc
	ed = 0
	*B(p.Add(a, v(u(c))+212)) = b(ed)
	P = bc
	goto aJ
J:
	em = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(em)
	goto i
au:
	if bd&1 == 0 {
		goto aW
	}
	ar = *I(p.Add(a, v(u(c))+208))
	if ar == 0 {
		goto K
	}
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 24, 4)))
	eE = m.T0[eD].(func(*base.Module, i) i)(m, ar)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto b
	}
	as = eE
aX:
	if as == 0 {
		goto K
	}
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(eI)), 28, 4)))
	m.T0[eJ].(func(*base.Module, i, i, i))(m, an, bf, as)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto b
	}
	at = 0
	if e&1 == at {
		g = at
		h = at
		goto d
	}
	eL = *I(p.Add(a, v(u(l0))+936))
	Fn28202(m, k, eL, l, 0, c+208)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto b
	}
	g = 0
	h = 1
	goto d
as:
	be = en
	goto at
I:
	eB = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(eB)
	goto i
av:
	es = Fn28850(m, c+208)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto b
	}
	ap = es
	goto aw
K:
	eN = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(eN)
	goto i
aW:
	eG = Fn28850(m, c+208)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto b
	}
	as = eG
	goto aX
O:
	m.G0 = c
	fM = Fn9042(m, i(gi))
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(fO)), 664, 4)))
	fQ = m.T0[fP].(func(*base.Module, i) i)(m, l0)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto L
	}
	Fn25232(m, fQ)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto L
	}
	fW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(fW)
	Fn9043(m)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	d = 1
	goto c
L:
	fT = i(m.ExcTag)
	gj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	fU = m.ExcPending
	if fU == 0 {
		{
			m.ExcTag = u(fT)
			m.ExcVals[0] = v(gj)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18664(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var dx, l, aa, bF, ab, dy, dz, aP, aQ, bG, aR, aS, c, dA, ac, dB i
	var aT, ad, ae, af, aU, bH, dC, dD, aV, dE, dF, dG, dH, dI, bI, w i
	var e, N, dJ, dK, o, bJ, bK, dL, dM, aW, bL, bM, q, bN, bO, dN i
	var dO, dP, ag, bP, aX, dQ, dR, dS, dT, dU, bQ, aY, aZ, dV, O, ah i
	var dW, a0, dX, dY, dZ, P, bR, bS, ai, d0, a1, a2, d1, d2, aj, ak i
	var bT, d3, bU, al, a3, x, y, E, a4, d4, bV, d5, d6, d7, d8, d9 i
	var am, ea, bW, eb, bX, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em i
	var r, s, t, a5, a6, a7, a8, a9, bY, bZ, G, b, b0, b1, b2, b3 i
	var ba, K, Q, an, bb, R, b4, bc, b5, T, b6, b7, bd, b8, b9, ca i
	var cb, be, en, ao, cc, cd, bf, bg, ce, bh, eo, bi, cf, cg, ap, h i
	var ep, aq, eq, er, ch, ar, ci, bj, es, et, eu, ev, ew, cj, ck, bk i
	var cl, ex, bl, ey, cm, ez, eA, eB, eC, as, eD, cn, eE, co, eF, eG i
	var eH, eI, eJ, eK, at, eL, cp, eM, cq, eN, eO, eP, eQ, cr, eR, eS i
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, cs, ct, bm, cu, cv i
	var e4, cw, cx, cy, bn, e5, e6, e7, au, cz, bo, e8, e9, fa, fb, fc i
	var cA, cB, bp, cC, cD, cE, cF, bq, fd, fe, ff, cG, fg, cH, br, fh i
	var cI, fi, fj, fk, fl, av, fm, cJ, fn, cK, fo, fp, fq, fr, fs, ft i
	var aw, fu, cL, fv, cM, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG i
	var fH, fI, fJ, fK, fL, fM, fN, fO, U, fP, cN, bs, cO, cP, cQ, cR i
	var bt, cS, bu, ax, ay, az, bv, cT, cU, fQ, fR, fS, fT, fU, V, bw i
	var fV, fW, aA, cV, fX, cW, cX, aB, cY, cZ, c0, fY, c1, fZ, k, f0 i
	var f1, f2, f3, f4, f5, bx, f6, c2, f7, f8, f9, aC, ga, c3, gb, c4 i
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, by, gm, c5, gn, gp, gq i
	var aD, gr, c6, gs, c7, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD i
	var gE, aE, aF, c8, c9, bz, aG, bA, gF, da, gG, gH, gI, gJ, gK, gL i
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ i
	var z, g0, db, aH, dc, dd, bB, g1, de, aI, df, dg, A, dh, g2, g3 j
	var di, g4, g5, g6, W, g7, bC, g8, g9, ha, dj, n, hb, hc, dk, hd j
	var he, hf, hg j
	var hh, X, dl, Y, aJ, aK, dm, Z, aL, hi, L, dn, hj, C, g, do d
	var aM, aN, bD, dp, hk, dq, dr, ds, hl, aO, bE d
	var hm, hn, dt, du, dv, dw f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ea, ee, eo, eD, eL, eU, fm, fu, fy, fP, ga, gc, gr, gt, gS
	dx = m.G0
	l = dx - 112
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = 1
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l))+48)) = z
	aa = base.I32_wrap_i64(j(v(z) >> 32))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = base.I32_wrap_i64(z)
	if v(z) < 274877906944 {
		aP = bF
		goto x
	}
	Fn19048(m, l+56, bF, aa)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *I(p.Add(a, v(u(l0))+12))
	aP = dz
x:
	aQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4))) = aQ
	*J(p.Add(a, v(u(l))+68)) = 0
	*I(p.Add(a, v(u(l))+64)) = aP
	bG = ab + aa<<2
	if v(z) < 4294967296 {
		G = l0
		X = l2
		b = l
		dg = z
		b0 = aa
		b1 = ab
		b2 = bG
		b3 = aQ
		ba = aQ
		goto y
	}
	aR = 0
	aS = l0
	hh = l2
	c = l
	g0 = z
	dA = aa
	ac = aP
	dB = ab
	aT = bG
	ad = aR
	ae = aR
	af = aR
	aU = ab
z:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 284, 4)))
	aV = m.T0[dD].(func(*base.Module, i) i)(m, bH)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 116, 4)))
	dH = m.T0[dG].(func(*base.Module, i) i)(m, aV)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH != 1 {
		a8 = ad
		a9 = ae
		bY = af
		goto A
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 156, 4)))
	db = *J(p.Add(a, base.MemoryEA(m, v(u(bI)), 56, 8)))
	aH = 0
B:
	if base.I32_wrap_i64(j(v(db)>>(uint(aH)%64)))&1 != 0 {
		goto C
	}
	dc = aH + 1
	if dc != 64 {
		aH = dc
		goto B
	}
	a5 = ad
	a6 = ae
	a7 = af
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = a7
	*I(p.Add(a, v(u(c))+72)) = a6
	*I(p.Add(a, v(u(c))+68)) = a5
	a8 = a5
	a9 = a6
	bY = a7
A:
	bZ = aU + 4
	if bZ != aT {
		ad = a8
		ae = a9
		af = bY
		aU = bZ
		goto z
	}
	G = aS
	X = hh
	b = c
	dg = g0
	b0 = dA
	b1 = dB
	b2 = aT
	b3 = a8
	ba = a9
y:
	dl = d(1)
	K = b3
	Q = ba
	an = 0
	bb = ba<<2 + -4
	Y = dl
	aJ = dl
E:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	dh = A & 1
	R = *I(p.Add(a, v(u(b))+48))
	b4 = *I(p.Add(a, v(u(b))+52))
	bc = b4 << 2
	b5 = R + bc
	T = base.I32_wrap_i64(A)
	b6 = T + 8
F:
	if base.I32_wrap_i64(dh) != 0 {
		be = base.I32_wrap_i64(base.I64_popcnt(A)) + -1
		goto m
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if b7 != 0 {
		goto G
	}
	be = 0
m:
	if u(b4) <= u(be) {
		n = A
		U = T
		goto d
	}
	if Q == 0 {
		n = A
		U = T
		goto d
	}
	if Q == 1 {
		ap = K
		goto H
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ao = K + 4
	cc = K
	cd = bb
	bf = en
I:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 4, 4)))
	eo = base.B2i32(u(bg) < u(bh))
	if u(bg) < u(bh) {
		goto J
	}
	bi = cc
K:
	if u(bg) < u(bh) {
		goto L
	}
	cf = bf
M:
	cg = cd + -4
	if cg != 0 {
		ao = ao + 4
		cc = bi
		cd = cg
		bf = cf
		goto I
	}
	ap = bi
H:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if ep == 0 {
		n = A
		U = T
		goto d
	}
	aq = 0
N:
	eq = *I(p.Add(a, u(h)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 52, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(er+aq*24)), 0, 4)))
	ar = R
	ci = bc
O:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 116, 4)))
	eu = m.T0[et].(func(*base.Module, i) i)(m, bj)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu != 1 {
		goto P
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 156, 4)))
	if ew == ch {
		ck = ar
		goto Q
	}
P:
	cj = ci + -4
	if cj != 0 {
		ar = ar + 4
		ci = cj
		goto O
	}
	ck = b5
Q:
	bk = (ck - R) >> 2
	if dh == 0 {
		goto R
	}
	di = A
	cl = bk + 1
S:
	if j(v(di)>>(uint(base.I64_extend_i32_u(cl))%64))&1 == 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = aq
	ex = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(b))+104)) = ex
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6936, 4)))
	if bl == 0 {
		goto e
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if ey == 0 {
		goto e
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 244, 4)))
	if cm == 0 {
		goto e
	}
	ez = Fn9639(m, cm+56, 1510325, 18)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	Fn18675(m, b+92, h)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *I(p.Add(a, v(u(b))+92))
	as = i(*S(p.Add(a, v(u(b))+103)))
	eD = base.B2i32(as < 0)
	if as < 0 {
		goto U
	}
	cn = b + 92
V:
	eE = *I(p.Add(a, v(u(b))+96))
	if as < 0 {
		goto W
	}
	co = as
X:
	eF = Fn9639(m, ez, cn, co)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto f
	}
	eH = Fn9639(m, eF, 1555412, 9)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto f
	}
	Fn18675(m, b+80, b+104)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto f
	}
	eK = *I(p.Add(a, v(u(b))+80))
	at = i(*S(p.Add(a, v(u(b))+91)))
	eL = base.B2i32(at < 0)
	if at < 0 {
		goto Y
	}
	cp = b + 80
Z:
	eM = *I(p.Add(a, v(u(b))+84))
	if at < 0 {
		goto aa
	}
	cq = at
ab:
	eN = Fn9639(m, eH, cp, cq)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto g
	}
	eP = Fn9639(m, eN, 1498052, 17)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto g
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 40, 4)))
	eR = Fn9478(m, cr)
	a = m.M
	eS = Fn9639(m, eP, cr, eR)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto g
	}
	eU = Fn9639(m, eS, 9329382, 45)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto g
	}
	gU = i(*S(p.Add(a, v(u(b))+91)))
	if -1 < gU {
		goto ac
	}
	gV = *I(p.Add(a, v(u(b))+80))
	gW = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, gV, gW&2147483647)
	a = m.M
ac:
	gX = i(*S(p.Add(a, v(u(b))+103)))
	if -1 < gX {
		goto e
	}
	gY = *I(p.Add(a, v(u(b))+92))
	gZ = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, gY, gZ&2147483647)
	a = m.M
e:
	hg = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(h))) = hg
	goto F
a:
	return d(0)
C:
	w = ad
	e = ae
	N = af
	dd = db
	bB = aH
ad:
	dJ = *I(p.Add(a, v(u(bI))+24))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 160, 4)))
	o = dK + base.I32_wrap_i64(bB)*112
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 88, 4)))
	if bJ == 0 {
		goto ae
	}
	hm = *F(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	if base.F32_ne(hm, f(-1)) != 0 {
		goto af
	}
ae:
	bK = *I(p.Add(a, v(u(o))+60))
	if bK == 0 {
		r = w
		s = e
		t = N
		goto c
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	if dL == 0 {
		r = w
		s = e
		t = N
		goto c
	}
af:
	dM = *I(p.Add(a, v(u(o))+16))
	if u(dM) < 2 {
		O = 1
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	bM = bL << 2
	q = 1
ag:
	bN = *I(p.Add(a, v(u(o))+88))
	if bN == 0 {
		goto ah
	}
	hn = *F(p.Add(a, base.MemoryEA(m, v(u(bN+q<<2)), 0, 4)))
	if base.F32_ne(hn, f(-1)) != 0 {
		goto ai
	}
ah:
	bO = *I(p.Add(a, v(u(o))+60))
	if bO == 0 {
		O = q
		goto h
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bO+q<<2)), 0, 4)))
	if dN == 0 {
		O = q
		goto h
	}
ai:
	if bL == 0 {
		aY = aW
		goto n
	}
	dO = *I(p.Add(a, v(u(o))+52))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO+q*24)), 0, 4)))
	ag = aW
	bP = bM
aj:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 116, 4)))
	dS = m.T0[dR].(func(*base.Module, i) i)(m, aX)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 1 {
		goto ak
	}
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 156, 4)))
	if dU == dP {
		aY = ag
		goto n
	}
ak:
	bQ = bP + -4
	if bQ != 0 {
		ag = ag + 4
		bP = bQ
		goto aj
	}
	aY = aW + bM
n:
	if aY == aT {
		O = q
		goto h
	}
	aZ = q + 1
	dV = *I(p.Add(a, v(u(o))+16))
	if u(aZ) < u(dV) {
		q = aZ
		goto ag
	}
	O = aZ
h:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	a0 = *I(p.Add(a, v(u(ah))+4))
	if u(dW-a0) < 8 {
		goto al
	}
	*I(p.Add(a, v(u(ah))+4)) = a0 + 8
	P = a0
am:
	if P == 0 {
		goto an
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = O
	*I(p.Add(a, u(P))) = o
an:
	if e != N {
		al = w
		a3 = N
		goto o
	}
	bR = e << 1
	bS = 20
	if u(bS) < u(bR) {
		goto ao
	}
	ai = bS
ap:
	if u(e) < u(ai) {
		goto aq
	}
	al = w
	a3 = e
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(al+e<<2)), 0, 4))) = P
	x = al
	y = e + 1
	E = a3
ar:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 6936, 4)))
	if a4 == 0 {
		r = x
		s = y
		t = E
		goto c
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	if d4 == 0 {
		r = x
		s = y
		t = E
		goto c
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 244, 4)))
	if bV == 0 {
		r = x
		s = y
		t = E
		goto c
	}
	d5 = Fn9639(m, bV+56, 1537047, 15)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(x+y<<2+-4)), 0, 4)))
	Fn18675(m, c+92, d7)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 103, 1))))
	ea = base.B2i32(am < 0)
	if am < 0 {
		goto as
	}
	bW = c + 92
at:
	eb = *I(p.Add(a, v(u(c))+96))
	if am < 0 {
		goto au
	}
	bX = am
av:
	ec = Fn9639(m, d5, bW, bX)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto p
	}
	ee = Fn9639(m, ec, 9359890, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto p
	}
	ek = i(*S(p.Add(a, v(u(c))+103)))
	if -1 < ek {
		r = x
		s = y
		t = E
		goto c
	}
	el = *I(p.Add(a, v(u(c))+92))
	em = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, el, em&2147483647)
	a = m.M
	r = x
	s = y
	t = E
c:
	de = dd & base.I64_rotl(j(-2), bB)
	aI = 0
aw:
	if base.I32_wrap_i64(j(v(de)>>(uint(aI)%64)))&1 != 0 {
		w = r
		e = s
		N = t
		dd = de
		bB = aI
		goto ad
	}
	df = aI + 1
	if df != 64 {
		aI = df
		goto aw
	}
	a5 = r
	a6 = s
	a7 = t
	goto D
al:
	dX = Fn52150(m, ah, 8)
	a = m.M
	dY = m.ExcPending
	if dY == 0 {
		P = dX
		goto am
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a1 = *I(p.Add(a, v(u(ac))+4))
	a2 = ai << 2
	if u(d0-a1) < u(a2) {
		goto ax
	}
	*I(p.Add(a, v(u(ac))+4)) = a1 + a2
	aj = a1
ay:
	if aj != 0 {
		goto az
	}
	x = w
	y = e
	E = e
	goto ar
ao:
	ai = bR
	goto ap
ax:
	d1 = Fn52150(m, ac, a2)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aj = d1
	goto ay
az:
	if e == 0 {
		goto aA
	}
	ak = 0
	bT = e
aB:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(w+ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+ak)), 0, 4))) = d3
	bU = bT + -1
	if bU != 0 {
		ak = ak + 4
		bT = bU
		goto aB
	}
aA:
	al = aj
	a3 = ai
	goto o
p:
	eg = i(m.ExcTag)
	g1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 103, 1))))
	if -1 < eh {
		goto aC
	}
	ei = *I(p.Add(a, v(u(c))+92))
	ej = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, ei, ej&2147483647)
	a = m.M
aC:
	{
		m.ExcTag = u(eg)
		m.ExcVals[0] = v(g1)
		m.ExcPending = 1
	}
	goto a
as:
	bW = d9
	goto at
au:
	bX = eb
	goto av
G:
	bd = b6
	b8 = b7
	b9 = 0
aD:
	g2 = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8)))
	ca = b9 + base.I32_wrap_i64(base.I64_popcnt(g2))
	cb = b8 + -1
	if cb != 0 {
		bd = bd + 8
		b8 = cb
		b9 = ca
		goto aD
	}
	be = ca
	goto m
d:
	fP = base.B2i32(n&1 == 0)
	if n&1 == 0 {
		goto aE
	}
	bt = base.I32_wrap_i64(base.I64_popcnt(n)) + -1
q:
	cS = b0 - bt
	if v(dg) < 4294967296 {
		bz = an
		aG = cS
		bD = Y
		dp = aJ
		goto aF
	}
	bu = 0
	ax = b1
	ay = an
	az = cS
	Z = Y
	aL = aJ
aG:
	bv = bu >> 2
	if n&1 == 0 {
		goto aH
	}
	dk = n
	cT = bv + 1
aI:
	if base.I32_wrap_i64(j(v(dk)>>(uint(base.I64_extend_i32_u(cT))%64)))&1 != 0 {
		aE = ay
		aF = az
		aM = Z
		aN = aL
		goto r
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4)))
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(fQ)), 116, 4)))
	fS = m.T0[fR].(func(*base.Module, i) i)(m, cU)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS != 1 {
		aE = ay
		aF = az
		aM = Z
		aN = aL
		goto r
	}
	fU = *I(p.Add(a, u(ax)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(fU)), 156, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4)))
	fV = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 104, 2))))
	fW = m.G0
	aA = fW - 16
	m.G0 = aA
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if cV == 0 {
		goto s
	}
	fX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cV)), 584, 1))))
	if fX != 0 {
		goto s
	}
	cX = bw + 4
aJ:
	aB = 0
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4)))
	if cY == aB {
		k = aB
		goto i
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 8, 4)))
	if cZ == 0 {
		k = aB
		goto i
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 24, 4)))
	if c0 == 0 {
		k = aB
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4))) = fV
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 40, 4)))
	c1 = Fn16383(m, fY, aA+12)
	a = m.M
	if c1 == 0 {
		goto t
	}
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 12, 4)))
	k = fZ
i:
	m.G0 = aA + 16
	if k == 0 {
		goto aK
	}
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(f0)), 20, 4)))
	f2 = m.T0[f1].(func(*base.Module, i) i)(m, k)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if f2 != 0 {
		goto u
	}
	hi = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_ne(hi, d(0)) != 0 {
		goto u
	}
aK:
	f4 = *I(p.Add(a, v(u(V))+24))
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(f4)), 4, 4)))
	hd = *J(p.Add(a, base.MemoryEA(m, v(u(f5)), 96, 8)))
	L = base.F64_sqrt(base.F64_convert_i64_u(hd))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6936, 4)))
	if bx == 0 {
		g = L
		goto b
	}
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	if f6 == 0 {
		g = L
		goto b
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 244, 4)))
	if c2 == 0 {
		g = L
		goto b
	}
	f7 = *I(p.Add(a, v(u(V))+40))
	*I(p.Add(a, v(u(b))+8)) = f7
	*D(p.Add(a, u(b))) = L
	Fn18676(m, b+92, 9329317, b)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 103, 1))))
	ga = base.B2i32(aC < 0)
	if aC < 0 {
		goto aL
	}
	c3 = b + 92
aM:
	gb = *I(p.Add(a, v(u(b))+96))
	if aC < 0 {
		goto aN
	}
	c4 = aC
aO:
	gc = Fn9639(m, c2+56, c3, c4)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto aP
	}
	gC = i(*S(p.Add(a, v(u(b))+103)))
	if -1 < gC {
		g = L
		goto b
	}
	gD = *I(p.Add(a, v(u(b))+92))
	gE = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, gD, gE&2147483647)
	a = m.M
	g = L
b:
	if base.F64_lt(g, Z) != 0 {
		goto aQ
	}
	do = g
aR:
	aE = ay + 1
	aF = az + -1
	aM = do
	aN = base.F64_mul(aL, g)
r:
	c8 = 4
	c9 = ax + c8
	if u(c9) < u(b2) {
		bu = bu + c8
		ax = c9
		ay = aE
		az = aF
		Z = aM
		aL = aN
		goto aG
	}
	bz = aE
	aG = aF
	bD = aM
	dp = aN
aF:
	hk = Fn9793(m, base.F64_div(dp, bD), d(0.67))
	a = m.M
	dq = base.F64_convert_i32_u(aG)
	dr = Fn9793(m, X, base.F64_div(dq, base.F64_add(dq, d(1))))
	a = m.M
	ds = base.F64_mul(base.F64_mul(bD, hk), dr)
	if 1 < u(bz) {
		goto aS
	}
	if bz != 1 {
		aO = X
		goto v
	}
	if aG == 0 {
		aO = X
		goto v
	}
aS:
	hl = Fn9793(m, X, d(0.9))
	a = m.M
	aO = hl
v:
	if base.F64_lt(aO, ds) != 0 {
		goto aT
	}
	bE = ds
aU:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6936, 4)))
	if bA == 0 {
		goto l
	}
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	if gF == 0 {
		goto l
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 244, 4)))
	if da == 0 {
		goto l
	}
	gG = Fn9639(m, da+56, 1519989, 11)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = Fn8130(m, gG, dr)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = Fn9639(m, gI, 1514315, 21)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = Fn8123(m, gK, aG)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = Fn9639(m, gM, 1527320, 21)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = Fn8130(m, gO, bE)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = Fn9639(m, gQ, 9329092, 11)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
l:
	m.G0 = b + 112
	return bE
J:
	bi = ao
	goto K
L:
	cf = ce
	goto M
aV:
	bm = ap + 4
	cu = K + Q<<2
	if bm == cu {
		cw = ct
		goto aW
	}
	cv = cu - bm
	if cv == 0 {
		goto aX
	}
	base.MemoryCopy(m, ap, bm, cv)
aX:
	e4 = *I(p.Add(a, v(u(h))+4))
	cw = e4
aW:
	cx = -1
	cy = Q + cx
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = cy
	if cw == 0 {
		cF = cx
		goto aY
	}
	g6 = *J(p.Add(a, v(u(b))+56))
	bn = 0
	W = g6
aZ:
	e5 = *I(p.Add(a, u(h)))
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e5)), 52, 4)))
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(e6+bn*24)), 0, 4)))
	au = R
	cz = bc
a0:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 116, 4)))
	fa = m.T0[e9].(func(*base.Module, i) i)(m, bo)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa != 1 {
		goto a1
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 156, 4)))
	if fc == e7 {
		cB = au
		goto a2
	}
a1:
	cA = cz + -4
	if cA != 0 {
		au = au + 4
		cz = cA
		goto a0
	}
	cB = b5
a2:
	bp = (cB - R) >> 2
	if W&1 == 0 {
		goto a3
	}
	bC = j(1)<<(uint(base.I64_extend_i32_u(bp+1))%64) | W
a4:
	cD = bn + 1
	cE = *I(p.Add(a, v(u(h))+4))
	if u(cD) < u(cE) {
		bn = cD
		W = bC
		goto aZ
	}
	*J(p.Add(a, v(u(b))+56)) = bC
	cF = cE + -1
aY:
	bq = *I(p.Add(a, u(h)))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 96, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(fd)), 4, 4)))
	g8 = *J(p.Add(a, base.MemoryEA(m, v(u(fe)), 96, 8)))
	ff = *I(p.Add(a, v(u(bq))+88))
	cG = cF << 2
	dt = *F(p.Add(a, base.MemoryEA(m, v(u(ff+cG)), 0, 4)))
	if base.F32_ne(dt, f(-1)) != 0 {
		dv = dt
		goto a5
	}
	fg = *I(p.Add(a, v(u(bq))+60))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(fg+cG)), 0, 4)))
	if cH != 0 {
		goto a6
	}
	du = f(-1)
a7:
	dv = du
a5:
	dw = base.F32_div(base.F32_convert_i64_u(g8), dv)
	aK = base.F64_promote_f32(dw)
	br = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6936, 4)))
	if br == 0 {
		goto j
	}
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	if fh == 0 {
		goto j
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 244, 4)))
	if cI == 0 {
		goto j
	}
	fi = Fn9639(m, cI+56, 1510300, 24)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Fn18675(m, b+92, h)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 103, 1))))
	fm = base.B2i32(av < 0)
	if av < 0 {
		goto a8
	}
	cJ = b + 92
a9:
	fn = *I(p.Add(a, v(u(b))+96))
	if av < 0 {
		goto ba
	}
	cK = av
bb:
	fo = Fn9639(m, fi, cJ, cK)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto k
	}
	fq = Fn9639(m, fo, 1538463, 33)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto k
	}
	*D(p.Add(a, v(u(b))+32)) = aK
	Fn18676(m, b+80, 359399, b+32)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto k
	}
	ft = *I(p.Add(a, v(u(b))+80))
	aw = i(*S(p.Add(a, v(u(b))+91)))
	fu = base.B2i32(aw < 0)
	if aw < 0 {
		goto bc
	}
	cL = b + 80
bd:
	fv = *I(p.Add(a, v(u(b))+84))
	if aw < 0 {
		goto be
	}
	cM = aw
bf:
	fw = Fn9639(m, fq, cL, cM)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto w
	}
	fy = Fn9639(m, fw, 9359890, 1)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto w
	}
	fI = i(*S(p.Add(a, v(u(b))+91)))
	if -1 < fI {
		goto bg
	}
	fJ = *I(p.Add(a, v(u(b))+80))
	fK = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, fJ, fK&2147483647)
	a = m.M
bg:
	fL = i(*S(p.Add(a, v(u(b))+103)))
	if -1 < fL {
		goto j
	}
	fM = *I(p.Add(a, v(u(b))+92))
	fN = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, fM, fN&2147483647)
	a = m.M
j:
	if base.F32_eq(dw, f(-1)) != 0 {
		goto bh
	}
	if base.F64_gt(Y, aK) != 0 {
		goto bi
	}
	dm = aK
bj:
	fO = *I(p.Add(a, v(u(b))+68))
	K = fO
	Q = cy
	an = an + 1
	bb = bb + -4
	Y = dm
	aJ = base.F64_mul(aJ, aK)
	goto E
R:
	g3 = *J(p.Add(a, base.MemoryEA(m, v(u(b6+i(u(bk)>>3)&536870904)), 0, 8)))
	di = g3
	cl = bk & 63
	goto S
T:
	cs = aq + 1
	ct = *I(p.Add(a, v(u(h))+4))
	if u(cs) < u(ct) {
		aq = cs
		goto N
	}
	goto aV
f:
	e0 = i(m.ExcTag)
	g5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 103, 1))))
	if -1 < e1 {
		goto bk
	}
	e2 = *I(p.Add(a, v(u(b))+92))
	e3 = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, e2, e3&2147483647)
	a = m.M
bk:
	{
		m.ExcTag = u(e0)
		m.ExcVals[0] = v(g5)
		m.ExcPending = 1
	}
	goto a
U:
	cn = eC
	goto V
W:
	co = eE
	goto X
g:
	eW = i(m.ExcTag)
	g4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eX = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < eX {
		goto bl
	}
	eY = *I(p.Add(a, v(u(b))+80))
	eZ = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, eY, eZ&2147483647)
	a = m.M
bl:
	{
		m.ExcTag = u(eW)
		m.ExcVals[0] = v(g4)
		m.ExcPending = 1
	}
	goto f
Y:
	cp = eK
	goto Z
aa:
	cq = eM
	goto ab
a3:
	cC = base.I32_wrap_i64(W) + i(u(bp)>>3)&536870904
	g7 = *J(p.Add(a, base.MemoryEA(m, v(u(cC)), 8, 8)))
	*J(p.Add(a, v(u(cC))+8)) = g7 | j(1)<<(uint(base.I64_extend_i32_u(bp&63))%64)
	bC = W
	goto a4
a6:
	du = base.F32_convert_i32_u(cH)
	goto a7
k:
	fE = i(m.ExcTag)
	ha = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	fF = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 103, 1))))
	if -1 < fF {
		goto bm
	}
	fG = *I(p.Add(a, v(u(b))+92))
	fH = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, fG, fH&2147483647)
	a = m.M
bm:
	{
		m.ExcTag = u(fE)
		m.ExcVals[0] = v(ha)
		m.ExcPending = 1
	}
	goto a
a8:
	cJ = fl
	goto a9
ba:
	cK = fn
	goto bb
w:
	fA = i(m.ExcTag)
	g9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	fB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < fB {
		goto bn
	}
	fC = *I(p.Add(a, v(u(b))+80))
	fD = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, fC, fD&2147483647)
	a = m.M
bn:
	{
		m.ExcTag = u(fA)
		m.ExcVals[0] = v(g9)
		m.ExcPending = 1
	}
	goto k
bc:
	cL = ft
	goto bd
be:
	cM = fv
	goto bf
bh:
	dj = *J(p.Add(a, v(u(b))+56))
	n = dj
	U = base.I32_wrap_i64(dj)
	goto d
bi:
	dm = Y
	goto bj
aE:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if cN == 0 {
		bt = 0
		goto q
	}
	bs = U + 8
	cO = cN
	cP = 0
bo:
	hb = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8)))
	cQ = cP + base.I32_wrap_i64(base.I64_popcnt(hb))
	cR = cO + -1
	if cR != 0 {
		bs = bs + 8
		cO = cR
		cP = cQ
		goto bo
	}
	bt = cQ
	goto q
aH:
	hc = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(n)+8+i(u(bv)>>3)&536870904)), 0, 8)))
	dk = hc
	cT = bv & 63
	goto aI
u:
	gi = *I(p.Add(a, u(k)))
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(gi)), 20, 4)))
	gk = m.T0[gj].(func(*base.Module, i) i)(m, k)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dn = base.F64_convert_i32_u(gk)
	hj = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_gt(hj, d(0)) != 0 {
		goto bp
	}
	C = dn
bq:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6936, 4)))
	if by == 0 {
		g = C
		goto b
	}
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	if gm == 0 {
		g = C
		goto b
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 244, 4)))
	if c5 == 0 {
		g = C
		goto b
	}
	gn = *I(p.Add(a, v(u(V))+40))
	*I(p.Add(a, v(u(b))+24)) = gn
	*D(p.Add(a, v(u(b))+16)) = C
	Fn18676(m, b+92, 9329028, b+16)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 103, 1))))
	gr = base.B2i32(aD < 0)
	if aD < 0 {
		goto br
	}
	c6 = b + 92
bs:
	gs = *I(p.Add(a, v(u(b))+96))
	if aD < 0 {
		goto bt
	}
	c7 = aD
bu:
	gt = Fn9639(m, c5+56, c6, c7)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto bv
	}
	gz = i(*S(p.Add(a, v(u(b))+103)))
	if -1 < gz {
		g = C
		goto b
	}
	gA = *I(p.Add(a, v(u(b))+92))
	gB = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, gA, gB&2147483647)
	a = m.M
	g = C
	goto b
t:
	k = 0
	goto i
s:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	if cW == 0 {
		goto t
	}
	cX = cW + 248
	goto aJ
aP:
	ge = i(m.ExcTag)
	he = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	gf = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 103, 1))))
	if -1 < gf {
		goto bw
	}
	gg = *I(p.Add(a, v(u(b))+92))
	gh = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, gg, gh&2147483647)
	a = m.M
bw:
	{
		m.ExcTag = u(ge)
		m.ExcVals[0] = v(he)
		m.ExcPending = 1
	}
	goto a
aL:
	c3 = f9
	goto aM
aN:
	c4 = gb
	goto aO
bp:
	C = base.F64_add(dn, d(1))
	goto bq
bv:
	gv = i(m.ExcTag)
	hf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	gw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 103, 1))))
	if -1 < gw {
		goto bx
	}
	gx = *I(p.Add(a, v(u(b))+92))
	gy = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, gx, gy&2147483647)
	a = m.M
bx:
	{
		m.ExcTag = u(gv)
		m.ExcVals[0] = v(hf)
		m.ExcPending = 1
	}
	goto a
br:
	c6 = gq
	goto bs
bt:
	c7 = gs
	goto bu
aQ:
	do = Z
	goto aR
aT:
	bE = aO
	goto aU
}
func Fn25360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cH, c, Z, cI, a6, N, a7, ao, w, r, cJ, cK, a8, cL, cM, a9 i
	var cN, cO, cP, cQ, cR, cS, ba, cT, ap, cU, t, s, cV, cW, cX, cY i
	var aa, cZ, c0, y, G, c1, c2, c3, c4, bb, ab, ac, c5, aq, c6, bc i
	var c7, c8, c9, da, db, dc, dd, de, e, df, bd, dg, dh, be, bf, di i
	var dj, d, dk, O, P, dl, dm, bg, dn, do, dp, bh, bi, bj, dq, dr i
	var bk, ds, dt, du, dv, dw, dx, bl, dy, dz, bm, dA, dB, dC, bn, ar i
	var dD, dE, dF, dG, bo, dH, dI, dJ, dK, dL, dM, dN, dO, bp, ad, as i
	var dP, dQ, dR, dS, Q, dT, dU, dV, dW, dX, dY, at, dZ, d0, d1, d2 i
	var d3, bq, br, R, d4, bs, d5, bt, bu, au, bv, bw, av, ae, aw, ax i
	var ay, bx, d6, by, d7, bz, bA, az, bB, bC, bD, d8, aA, bE, aB, bF i
	var d9, af, bG, bH, bI, aC, ea, aD, ag, eb, ec, ed, ah, ee, ef, bJ i
	var ai, z, eg, eh, bK, ei, ej, ek, el, em, en, eo, ep, bL, eq, er i
	var es, et, bM, aE, bN, aF, bO, bP, aG, g, l, T, bQ, eu, ev, ew i
	var ex, ey, ez, eA, bR, eB, bS, bT, bU, eC, A, eD, eE, bV, eF, bW i
	var bX, bY, eG, aH, aj, eH, eI, aI, eJ, bZ, b0, eK, eL, eM, eN, aJ i
	var eO, eP, eQ, eR, eS, b1, aK, b2, eT, C, eU, eV, b3, eW, b4, b5 i
	var eX, eY, eZ, e0, e1, e2, e3, e4, D, e5, b6, e6, b7, b8, e7, aL i
	var aM, e8, ak, b9, aN, V, W, e9, fa, fb, aO, ca, fc, cb, cc, al i
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, K, fm, fn, fo, fp, fq, fr i
	var fs, ft, fu, fv, fw, fx, fy, aP, fz, fA, am, fB, fC, cd, fD, fE i
	var fF, fG, E, fH, fI, ce, fJ, cf, cg, fK, fL, fM, fN, fO, ch, fP i
	var fQ, ci, cj, fR, fS, ck, fT, cl, cm, fU, fV, fW, fX, n, f, o i
	var q, x, fY, fZ, aQ, cn, f0, aR, co, F, cp, aS, f1, f2, f3, cq i
	var L, f4, aT, aU, f5, f6, aV, cr, an, cs, aW, ct, cu, cv, aX, f7 i
	var aY, aZ, f8, cw, a0, f9, a1, ga, gb, gc, gd, ge, gf, gg, a2, gh i
	var gi, gj, cx, gk, gl, X, gm, gn, gp, gq, gr, gs, gt, gu, gv, cy i
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, cz, gF, gG, gH, gI, gJ, gK i
	var gL, gM, gN, cA, cB, gO, gP, a3, a4, cC, cD, gQ, Y, cE i
	var gR, gS, a5, cF, gT, gU, gV, gW, gX, gY, gZ, g0, cG, g1, g2, g3 j
	var g4, g5, g6 j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cP, cR, c1, dB, dC, dI, dJ, dL, gc, gf, gw, gD, gI
	cH = m.G0
	c = cH - 608
	m.G0 = c
	Z = Fn24176(m, l1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 4))) = 10756840
	a6 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = a6
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 64, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 68, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 568, 4)))
	*I(p.Add(a, v(u(c))+592)) = cJ
	cK = *I(p.Add(a, v(u(l1))+64))
	if cK == a6 {
		goto D
	}
	a8 = 0
	Fn52178(m, 1192, a8, a8)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
k:
	Y = 1
f:
	m.G0 = c + 608
	return Y & 1
a:
	return 0
D:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 204, 4)))
	if a9&-2 != 2 {
		goto E
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(a9<<2)), 14841520, 4)))
	*I(p.Add(a, u(c))) = cN
	Fn52178(m, 1399, 0, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto k
E:
	cP = Fn26513(m, w, l1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn25543(m, ao, l1, w)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(w))+268)) = r
	ba = 0
	*B(p.Add(a, v(u(w))+288)) = b(ba)
	*I(p.Add(a, v(u(w))+264)) = r
	gR = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 104, 8)))
	gS = *J(p.Add(a, v(u(ao))+96))
	a5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = a5
	*J(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 8))) = a5
	*H(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 2))) = h(ba)
	*J(p.Add(a, v(u(c))+552)) = a5
	cT = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+580)) = cT
	ap = Fn9798(m, 212)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if ap == 0 {
		goto g
	}
	t = 0
	s = Fn13123(m, ap, w+256, t, t, 1410103)
	a = m.M
	cF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 152, 8))) = cF
	*I(p.Add(a, u(s))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 208, 2))) = h(t)
	*I(p.Add(a, v(u(s))+204)) = t
	*B(p.Add(a, v(u(s))+200)) = b(t)
	*I(p.Add(a, v(u(s))+196)) = t
	cV = 65535
	*H(p.Add(a, v(u(s))+192)) = h(cV)
	*I(p.Add(a, v(u(s))+188)) = t
	*B(p.Add(a, v(u(s))+184)) = b(t)
	*I(p.Add(a, v(u(s))+180)) = t
	*J(p.Add(a, v(u(s))+172)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(s+160)), 0, 8))) = cF
	*I(p.Add(a, base.MemoryEA(m, v(u(s+168)), 0, 4))) = t
	*I(p.Add(a, v(u(s))+48)) = 2
	cW = m.G1
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW+384)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 1024, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 76, 4)))
	if aa == 0 {
		goto g
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 384, 4)))
	if u(cZ+-15) < 2 {
		goto g
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 400, 4)))
	*I(p.Add(a, v(u(aa))+400)) = c0 + 1
g:
	*I(p.Add(a, v(u(c))+128)) = ap
	y = l1 + 3128
	G = l1 + 776
	c1 = Fn12334(m, c+552, c+128)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *I(p.Add(a, v(u(c))+588))
	c4 = *I(p.Add(a, v(u(c))+584))
	bb = 0
	ab = c3
	ac = c4
F:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	aq = Fn9646(m, c+128, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bc = Fn25357(m, l1+4332, aq)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto G
	}
	dc = i(*S(p.Add(a, v(u(c))+139)))
	if -1 < dc {
		goto H
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	de = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, dd, de&2147483647)
	a = m.M
H:
	if bc == 0 {
		bf = bb
		goto I
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 20, 4)))
	gU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 444, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+444)), 0, 8))) = gU
	df = *I(p.Add(a, base.MemoryEA(m, v(u(e+468)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+468)), 0, 4))) = df
	gV = *J(p.Add(a, base.MemoryEA(m, v(u(e+460)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+460)), 0, 8))) = gV
	cE = 452
	gW = *J(p.Add(a, base.MemoryEA(m, v(u(e+cE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+cE)), 0, 8))) = gW
	bd = *I(p.Add(a, v(u(e))+100))
	if bd != 0 {
		d = bd
		goto l
	}
	dg = Fn25354(m, l1, e)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		bq = ab
		br = ac
		goto m
	}
	be = *I(p.Add(a, v(u(e))+100))
	if be != 0 {
		d = be
		goto l
	}
	bf = e
I:
	*I(p.Add(a, v(u(c))+588)) = ab
	*I(p.Add(a, v(u(c))+584)) = ac
	di = *I(p.Add(a, v(u(r))+20))
	*I(p.Add(a, v(u(c))+16)) = di
	*I(p.Add(a, v(u(c))+20)) = 829202
	Fn52178(m, 1109, 0, c+16)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a3 = bf
J:
	if a3 == 0 {
		goto k
	}
	a4 = a3
K:
	cC = 1
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 100, 4)))
	if cD == 0 {
		Y = cC
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cD)), 220, 4))) = a4
	Y = cC
	goto f
G:
	c8 = i(m.ExcTag)
	gT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = ab
	*I(p.Add(a, v(u(c))+584)) = ac
	c9 = i(*S(p.Add(a, v(u(c))+139)))
	if -1 < c9 {
		goto L
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	db = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, da, db&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(c8)
		m.ExcVals[0] = v(gT)
		m.ExcPending = 1
	}
	goto a
n:
	Fn25358(m, l1, e)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	bb = e
	ab = O
	ac = P
	goto F
o:
	Fn15023(m, G, 0, cB)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	Fn15023(m, G, 1, cA)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	a3 = e
	goto J
c:
	gI = Fn28317(m, l1)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	Fn23139(m, l1, ar)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	Fn28124(m, d)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *I(p.Add(a, v(u(c))+588))
	gN = *I(p.Add(a, v(u(c))+584))
	cA = gM
	cB = gN
	goto o
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if R != 0 {
		goto M
	}
	ai = N
	z = -1
h:
	eg = *I(p.Add(a, v(u(l1))+1012))
	*I(p.Add(a, v(u(l1))+1012)) = 1
	eh = *I(p.Add(a, v(u(c))+556))
	*I(p.Add(a, v(u(c))+132)) = eh
	bK = c + 552
	*I(p.Add(a, v(u(c))+128)) = bK
	ei = *I(p.Add(a, v(u(r))+12))
	ej = *I(p.Add(a, v(u(r))+20))
	ek = Fn23992(m, l1, w, ei, ej, bK, c+128, 0)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+1012)) = eg
	em = Fn24164(m, l1, c+552, 5)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		goto c
	}
	eo = Fn29163(m, l1, e)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		goto c
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 320, 4)))
	m.T0[er].(func(*base.Module, i))(m, bL)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn28120(m, d)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bM = z * 112
	aE = 0
	bN = ai
	aF = aE
	bO = aE
	bP = aE
N:
	cG = base.I64_extend_i32_u(aF)
	aG = bN
	g = bO
	l = bP
q:
	if v(gS) <= v(cG) {
		goto i
	}
	switch aG {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	default:
	}
	ck = 0
	Fn52178(m, 1031, ck, ck)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto c
U:
	*I(p.Add(a, v(u(l1))+1016)) = as
	goto p
r:
	*I(p.Add(a, v(u(l1))+1016)) = as
	goto c
V:
	if d1 == 0 {
		goto U
	}
	goto r
m:
	*I(p.Add(a, v(u(c))+588)) = bq
	*I(p.Add(a, v(u(c))+584)) = br
	a4 = e
	goto K
l:
	dk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 1))) = b(dk)
	O = *I(p.Add(a, v(u(l1))+868))
	P = *I(p.Add(a, v(u(l1))+860))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 332, 4)))
	if dm != 0 {
		bl = d
		goto W
	}
	base.MemoryFill(m, c+136, i(0), i(405))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 654, 1))))
	if u(bg+-5) < 4 {
		goto X
	}
	if bg != 15 {
		goto Y
	}
X:
	dn = i(*H(p.Add(a, v(u(e))+648)))
	do = i(*H(p.Add(a, v(u(e))+652)))
	bh = dn + do + 1
Z:
	bi = bh & 65535
	if bi == 0 {
		goto aa
	}
	base.MemoryCopy(m, c+154, e+654, bi)
aa:
	*I(p.Add(a, v(u(c))+548)) = 484
	*I(p.Add(a, v(u(c))+544)) = 508670
	bj = 0
	*I(p.Add(a, v(u(c))+144)) = bj
	*J(p.Add(a, v(u(c))+128)) = 4294967299
	dq = i(*H(p.Add(a, v(u(e))+648)))
	*H(p.Add(a, v(u(c))+148)) = h(dq)
	dr = *I(p.Add(a, v(u(e))+650))
	*I(p.Add(a, v(u(c))+150)) = dr
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if bk == bj {
		goto ab
	}
	*I(p.Add(a, v(u(c))+600)) = bk
ab:
	*I(p.Add(a, v(u(l1))+v(k[0]))) = c + 596
	gX = j(*U(p.Add(a, v(u(l1))+1500)))
	ds = Fn15017(m, G, c+128, gX)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *I(p.Add(a, v(u(l1))+v(k[0])))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[0]))) = dv
	dw = i(*B(p.Add(a, v(u(c))+604)))
	if dw == 1 {
		goto n
	}
	if ds != 0 {
		bq = O
		br = P
		goto m
	}
	dx = *I(p.Add(a, v(u(e))+100))
	bl = dx
W:
	dy = *I(p.Add(a, v(u(l1))+48))
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if dz&15 != 0 {
		goto ac
	}
	bm = 0
	dA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(bm), base.Ui32(i(10))))
	if dA == bm {
		goto ad
	}
ac:
	dB = Fn9547(m, y, 0)
	a = m.M
ad:
	*I(p.Add(a, v(u(l1))+48)) = bl
	dC = Fn9550(m, y)
	a = m.M
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if bn == 0 {
		goto ae
	}
	*I(p.Add(a, v(u(c))+600)) = bn
ae:
	*I(p.Add(a, v(u(l1))+v(k[0]))) = c + 596
	ar = Fn23134(m, l1, l1+48, 1, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *I(p.Add(a, v(u(l1))+v(k[0])))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[0]))) = dF
	dG = i(*B(p.Add(a, u(y))))
	if dG&15 != 0 {
		goto af
	}
	bo = 0
	dH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(bo), base.Ui32(i(10))))
	if dH == bo {
		goto ag
	}
af:
	dI = Fn9547(m, y, 0)
	a = m.M
ag:
	*I(p.Add(a, v(u(l1))+48)) = dy
	dJ = Fn9550(m, y)
	a = m.M
	dK = i(*B(p.Add(a, v(u(c))+604)))
	if dK != 1 {
		goto ah
	}
	dL = Fn28317(m, l1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn15023(m, G, 0, P)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn15023(m, G, 1, O)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto n
Y:
	dp = i(*H(p.Add(a, v(u(e))+648)))
	bh = dp
	goto Z
ah:
	*I(p.Add(a, v(u(c))+588)) = O
	*I(p.Add(a, v(u(c))+584)) = P
	if ar == 0 {
		cA = O
		cB = P
		goto o
	}
	bp = *I(p.Add(a, v(u(e))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 220, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 4))) = bp
	ad = *I(p.Add(a, v(u(c))+592))
	if ad == 0 {
		goto p
	}
	as = *I(p.Add(a, v(u(l1))+1016))
	*I(p.Add(a, v(u(l1))+1016)) = 0
	gY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 368, 8)))
	gZ = *J(p.Add(a, v(u(l1))+v(k[1])))
	if gY == gZ {
		Q = ad
		goto ai
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 28, 4)))
	m.T0[dQ].(func(*base.Module, i))(m, ad)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto s
	}
	dS = *I(p.Add(a, v(u(c))+592))
	Q = dS
ai:
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 103, 1))))
	if dT != 0 {
		at = Q
		goto aj
	}
	dU = *I(p.Add(a, u(Q)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 44, 4)))
	dW = m.T0[dV].(func(*base.Module, i, i, i) i)(m, Q, l1, c+592)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto s
	}
	if dW != 0 {
		goto r
	}
	dY = *I(p.Add(a, v(u(c))+592))
	at = dY
aj:
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 544, 4)))
	d1 = m.T0[d0].(func(*base.Module, i, i) i)(m, at, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 == 0 {
		goto V
	}
s:
	d3 = i(m.ExcTag)
	g0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4))) = as
	{
		m.ExcTag = u(d3)
		m.ExcVals[0] = v(g0)
		m.ExcPending = 1
	}
	goto a
M:
	d4 = *I(p.Add(a, u(d)))
	bs = d4 + 52
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	if d5 != 0 {
		goto ak
	}
	ag = 0
t:
	if 0 < ag {
		goto al
	}
	eb = *I(p.Add(a, v(u(l0))+20))
	ec = *I(p.Add(a, v(u(r))+20))
	*I(p.Add(a, v(u(c))+116)) = ec
	*I(p.Add(a, v(u(c))+112)) = eb
	Fn52178(m, 1176, 0, c+112)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto c
al:
	ah = ag + -1
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 276, 4)))
	if ah == ef {
		ai = N
		z = ah
		goto h
	}
	if N != 1 {
		goto am
	}
	ai = 0
	z = ah
	goto h
ak:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 8, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	if bu != 0 {
		goto an
	}
	bI = 0
ao:
	aC = 0
	if bI == aC {
		aD = aC
		goto u
	}
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if ea == 0 {
		aD = aC
		goto u
	}
	aD = -1
u:
	ag = aD
	goto t
an:
	au = 0
	bv = *I(p.Add(a, base.MemoryEA(m, 44, 15078284, 4)))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	av = bu
	ae = au
	aw = au
ap:
	if bw&255 != 0 {
		goto aq
	}
	bC = R
	bD = av
ar:
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))))
	aA = bC
	bE = d8
as:
	if bE&255 != 0 {
		goto at
	}
	aB = aA
au:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if bF == 32 {
		goto av
	}
	if bF == 0 {
		goto aw
	}
	af = ae
v:
	bG = aw + 1
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bt+bG<<2)), 0, 4)))
	if bH != 0 {
		av = bH
		ae = af
		aw = bG
		goto ap
	}
	bI = af
	goto ao
aq:
	ax = R
	ay = av
	bx = bw
ax:
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv+bx&255)), 0, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv+by)), 0, 1))))
	if d6 != d7 {
		aA = ax
		bE = by
		goto as
	}
	bz = 1
	bA = ay + bz
	az = ax + bz
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if bB != 0 {
		ax = az
		ay = bA
		bx = bB
		goto ax
	}
	bC = az
	bD = bA
	goto ar
at:
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if d9 != 0 {
		af = ae
		goto v
	}
	af = ae + au
	goto v
av:
	aB = aB + 1
	goto au
aw:
	ag = aw + 1
	goto t
am:
	if N == 2 {
		goto ay
	}
	bJ = N
az:
	ai = bJ
	z = ah
	goto h
ay:
	bJ = 3
	goto az
e:
	*I(p.Add(a, v(u(l1))+1016)) = aL
	goto c
aA:
	gD = Fn9629(m, x)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cz = *I(p.Add(a, v(u(d))+4))
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(gF)), 48, 4)))
	m.T0[gG].(func(*base.Module, i, i, i))(m, cz, f, 0)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto c
aB:
	Y = X
	goto f
aC:
	cy = 0
	gw = Fn28316(m, l1, cy)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *I(p.Add(a, v(u(e))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(gy)), 220, 4))) = e
	Fn23139(m, l1, ar)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	Fn15024(m, G, c+584)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	Fn28124(m, d)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	Fn24192(m, l1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	Y = cy
	goto f
i:
	goto aC
w:
	if v(cG) < v(gR) {
		goto aD
	}
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(gm)), 88, 4)))
	m.T0[gn].(func(*base.Module, i))(m, Z)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = Fn24165(m, l1, c+552)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq != 0 {
		goto c
	}
	gs = *I(p.Add(a, u(Z)))
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(gs)), 92, 4)))
	gu = m.T0[gt].(func(*base.Module, i) i)(m, Z)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		goto c
	}
aD:
	g6 = *J(p.Add(a, v(u(l1))+v(k[2])))
	*J(p.Add(a, v(u(l1))+v(k[2]))) = g6 + 1
	bN = n
	aF = aF + 1
	bO = o
	bP = q
	goto N
aE:
	if X == 15 {
		goto c
	}
	if X != 0 {
		goto aB
	}
	goto w
b:
	switch f + -134 {
	case 0:
		aG = n
		g = o
		l = q
		goto q
	case 1, 2:
		goto aF
	case 3:
		goto i
	default:
	}
	if f == 0 {
		goto aG
	}
	if f == 120 {
		goto i
	}
aF:
	x = Fn9626(m, c+128)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aQ = 0
	cn = Fn64572(m, fZ, 65536, aQ, aQ)
	a = m.M
	if cn == aQ {
		goto aH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 8))) = 1
aH:
	f0 = *I(p.Add(a, u(x)))
	aR = 0
	co = Fn64572(m, f0, 2, aR, aR)
	a = m.M
	if co == aR {
		goto aI
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8))) = 10208
aI:
	F = 0
aJ:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[3]))), 0, 1))))
	if cp == 47 {
		goto x
	}
	if cp == 92 {
		goto x
	}
	F = F + -1
	goto aJ
aK:
	cl = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 260, 4))) = cl
	*B(p.Add(a, v(u(A))+177)) = b(cl)
	cm = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 288, 4))) = cm
	fU = *I(p.Add(a, v(u(d))+4))
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	fW = Fn14716(m, fU, fV)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	n = cm
	f = fW
	o = g
	q = l
	goto b
S:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	b6 = *I(p.Add(a, v(u(D))+4))
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	b7 = e6 + bM
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 12, 4)))
	if u(e5-b6) <= u(b8) {
		goto aL
	}
	*I(p.Add(a, v(u(c))+48)) = b8
	Fn52178(m, 1070, 0, c+48)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto c
T:
	e1 = *I(p.Add(a, v(u(d))+4))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	e3 = Fn14724(m, e1, e2, g, l)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	n = 5
	f = e3
	o = g
	q = l
	goto b
y:
	aK = 2
	b2 = Fn13846(m, b1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if b2 != 0 {
		n = aK
		f = b2
		o = g
		q = l
		goto b
	}
	C = *I(p.Add(a, v(u(d))+4))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(eU)), 468, 4)))
	b3 = m.T0[eV].(func(*base.Module, i, i, i) i)(m, C, z, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if b3 == 0 {
		goto aM
	}
	b4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 260, 4))) = b4
	*B(p.Add(a, v(u(C))+177)) = b(b4)
	n = aK
	f = b3
	o = g
	q = l
	goto b
R:
	eS = *I(p.Add(a, v(u(d))+4))
	b1 = eS
	goto y
Q:
	aJ = *I(p.Add(a, v(u(d))+4))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 288, 4)))
	if eO != 1 {
		b1 = aJ
		goto y
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	eQ = Fn14722(m, aJ, eP)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	n = 2
	f = eQ
	o = g
	q = l
	goto b
z:
	bY = Fn13846(m, bX)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if bY != 0 {
		n = 1
		f = bY
		o = g
		q = l
		goto b
	}
	aH = 1
	aj = *I(p.Add(a, v(u(d))+4))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 476, 4)))
	aI = m.T0[eI].(func(*base.Module, i, i) i)(m, aj, aH)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bZ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 260, 4))) = bZ
	if aI != 0 {
		goto aN
	}
	b0 = 2
aO:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 288, 4))) = b0
	if aI != 0 {
		n = aH
		f = aI
		o = g
		q = l
		goto b
	}
	eK = *I(p.Add(a, v(u(d))+4))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	eM = Fn14704(m, eK, eL)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	n = aH
	f = eM
	o = g
	q = l
	goto b
A:
	bT = 1
	bU = Fn13846(m, bS)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if bU != 0 {
		n = bT
		f = bU
		o = g
		q = l
		goto b
	}
	A = *I(p.Add(a, v(u(d))+4))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 468, 4)))
	bV = m.T0[eE].(func(*base.Module, i, i, i) i)(m, A, z, 1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if bV == 0 {
		goto aK
	}
	bW = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 260, 4))) = bW
	*B(p.Add(a, v(u(A))+177)) = b(bW)
	n = bT
	f = bV
	o = g
	q = l
	goto b
O:
	bR = *I(p.Add(a, v(u(d))+4))
	eB = *I(p.Add(a, v(u(l0))+20))
	if eB == 0 {
		bX = bR
		goto z
	}
	bS = bR
	goto A
P:
	T = *I(p.Add(a, v(u(d))+4))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 288, 4)))
	eu = *I(p.Add(a, v(u(l0))+20))
	if eu == 0 {
		goto aP
	}
	if bQ != 1 {
		bS = T
		goto A
	}
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	ew = Fn14717(m, T, ev)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	n = 1
	f = ew
	o = g
	q = l
	goto b
aP:
	if bQ != 2 {
		bX = T
		goto z
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	ez = Fn14704(m, T, ey)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	n = 1
	f = ez
	o = g
	q = l
	goto b
aN:
	b0 = bZ
	goto aO
aM:
	b5 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 260, 4))) = b5
	*B(p.Add(a, v(u(C))+177)) = b(b5)
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 288, 4))) = 1
	eX = *I(p.Add(a, v(u(d))+4))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	eZ = Fn14723(m, eX, eY)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	n = aK
	f = eZ
	o = g
	q = l
	goto b
aL:
	aL = *I(p.Add(a, v(u(l1))+1016))
	aM = 0
	*I(p.Add(a, v(u(l1))+1016)) = aM
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 52, 4)))
	ak = e8
	b9 = D
	aN = aM
	V = b6
	W = aM
aQ:
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 8, 4)))
	if V == e9 {
		goto aR
	}
	fa = *I(p.Add(a, u(D)))
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	aO = 2
	ca = i(u(V)>>8) << (uint(aO) % 32)
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(fa+fb<<(uint(aO)%32)+ca)), 0, 4)))
	cb = V & 255 << (uint(aO) % 32)
	cc = fc + cb
	al = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 103, 1))))
	if fd != 0 {
		K = al
		goto aS
	}
	fe = *I(p.Add(a, u(al)))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(fe)), 44, 4)))
	fg = m.T0[ff].(func(*base.Module, i, i, i) i)(m, al, l1, cc)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto d
	}
	if fg != 0 {
		goto e
	}
	fi = *I(p.Add(a, u(D)))
	fj = *I(p.Add(a, v(u(D))+20))
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(fi+fj<<2+ca)), 0, 4)))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(fk+cb)), 0, 4)))
	K = fl
aS:
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(fm)), 544, 4)))
	fo = m.T0[fn].(func(*base.Module, i, i) i)(m, K, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto d
	}
	if fo != 0 {
		goto e
	}
	fq = *I(p.Add(a, u(K)))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(fq)), 188, 4)))
	g1 = m.T0[fr].(func(*base.Module, i) j)(m, K)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto d
	}
	if g1&9223372036854775807 == 0 {
		goto aT
	}
	*I(p.Add(a, v(u(c))+96)) = 1002282
	Fn52178(m, 1210, 0, c+96)
	a = m.M
	ft = m.ExcPending
	if ft == 0 {
		goto e
	}
d:
	fS = i(m.ExcTag)
	g2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4))) = aL
	{
		m.ExcTag = u(fS)
		m.ExcVals[0] = v(g2)
		m.ExcPending = 1
	}
	goto a
aU:
	*I(p.Add(a, v(u(c))+64)) = 1002282
	Fn52178(m, 1210, 0, c+64)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto d
	}
	goto e
aR:
	am = Fn13441(m, l1+4, (W+7)&-8)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto d
	}
	if am == 0 {
		goto e
	}
	fC = *I(p.Add(a, v(u(d))+4))
	cd = Fn13846(m, fC)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto d
	}
	if cd != 0 {
		ci = 4
		cj = cd
		goto aV
	}
	fE = *I(p.Add(a, v(u(d))+56))
	fF = *I(p.Add(a, v(u(d))+160))
	Fn16211(m, am, fE, fF+bM, W)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(d))+4))
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(fH)), 468, 4)))
	ce = m.T0[fI].(func(*base.Module, i, i, i) i)(m, E, z, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto d
	}
	if ce == 0 {
		goto aW
	}
	cf = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 260, 4))) = cf
	*B(p.Add(a, v(u(E))+177)) = b(cf)
	ch = ce
aX:
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(fP<<2+i(k[4]))), 0, 4)))
	ci = fQ
	cj = ch
aV:
	*I(p.Add(a, v(u(l1))+1016)) = aL
	n = ci
	f = cj
	o = am
	q = W
	goto b
aT:
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	fv = Fn13080(m, K, fu, 1)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto d
	}
	switch fv + -6 {
	case 0:
		goto aY
	case 1:
		goto aU
	default:
	}
	aP = 1
	fz = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 14, 2))))
	fA = *I(p.Add(a, v(u(l0))+24))
	ak = ak + 24
	b9 = fA
	aN = aN<<(uint(aP)%32) | aP
	V = V + aP
	W = W + fz
	goto aQ
aY:
	fx = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(c))+80)) = fx
	Fn52178(m, 1048, 0, c+80)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto d
	}
	goto e
aW:
	cg = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 260, 4))) = cg
	*B(p.Add(a, v(u(E))+177)) = b(cg)
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 288, 4))) = 1
	fK = *I(p.Add(a, v(u(d))+4))
	fL = *I(p.Add(a, v(u(d))+56))
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	fN = Fn14719(m, fK, fL, am, aN, fM)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto d
	}
	ch = fN
	goto aX
aG:
	g4 = *J(p.Add(a, v(u(l1))+v(k[5])))
	*J(p.Add(a, v(u(l1))+v(k[5]))) = g4 + 1
	a2 = *I(p.Add(a, v(u(c))+592))
	if a2 == 0 {
		goto w
	}
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(gh)), 132, 4)))
	g5 = m.T0[gi].(func(*base.Module, i) j)(m, a2)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if g5 == 0 {
		goto aZ
	}
	cx = 0
a0:
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(gk)), 72, 4)))
	if gl == 3 {
		goto a1
	}
	X = cx
a2:
	if X == 21 {
		aG = n
		g = o
		l = q
		goto q
	}
	goto aE
x:
	aS = 0
	if F != -5 {
		L = aS
		goto j
	}
	f1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[6]))), 0, 1))))
	if f1 != 112 {
		L = aS
		goto j
	}
	f2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[7]))), 0, 1))))
	if f2 != 108 {
		L = aS
		goto j
	}
	f3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[8]))), 0, 1))))
	if f3 == 95 {
		goto a3
	}
	cq = 0
a4:
	L = cq
j:
	if L == 0 {
		goto B
	}
	f4 = *I(p.Add(a, u(x)))
	aT = 0
	aU = Fn64572(m, f4, 512, aT, aT)
	a = m.M
	if aU == aT {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = L
	f5 = Fn9478(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4))) = f5
B:
	f6 = *I(p.Add(a, u(x)))
	aV = 0
	cr = Fn64572(m, f6, 128, aV, aV)
	a = m.M
	if cr == aV {
		goto a5
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8))) = 744
a5:
	an = 31
a6:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+i(k[9]))), 0, 1))))
	if cs == 47 {
		goto C
	}
	if cs == 92 {
		goto C
	}
	aW = -1
	ct = an + aW
	if ct != aW {
		an = ct
		goto a6
	}
	cu = aW
a7:
	cv = cu + 508671
	aX = 0
	f7 = *I(p.Add(a, u(x)))
	aY = Fn64572(m, f7, 64, aX, aX)
	a = m.M
	if aY == aX {
		goto a8
	}
	if cv != 0 {
		goto a9
	}
	aZ = 9359917
ba:
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4))) = aZ
	f8 = Fn9478(m, aZ)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4))) = f8
a8:
	cw = 372824
	a0 = 0
	f9 = *I(p.Add(a, u(x)))
	a1 = Fn64572(m, f9, 256, a0, a0)
	a = m.M
	if a1 == a0 {
		goto bb
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4))) = cw
	ga = Fn9478(m, cw)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4))) = ga
bb:
	gb = *I(p.Add(a, v(u(r))+16))
	*I(p.Add(a, v(u(c))+36)) = gb
	*I(p.Add(a, v(u(c))+32)) = f
	gc = Fn9627(m, x, 10208, c+32)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto bc
	}
	goto aA
a3:
	cq = 305676
	goto a4
bc:
	ge = i(m.ExcTag)
	g3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gf = Fn9629(m, x)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	{
		m.ExcTag = u(ge)
		m.ExcVals[0] = v(g3)
		m.ExcPending = 1
	}
	goto a
C:
	cu = an
	goto a7
a9:
	aZ = cv
	goto ba
aZ:
	cx = 21
	goto a0
a1:
	X = 15
	goto a2
}
func Fn25736(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, j, k, l, c, ax, ay, az, n, aA, aB i
	var o, q, r, e, aC, aD, aE, s, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, t, w, aR, f, x, aS, aT, y, z, A, aU, g i
	var C, aV, aW, E, F, G, aX, h, H, aY, aZ, K, a0, a1, a2, a3 i
	var a4 d
	L = m.G0
	b = L - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	*D(p.Add(a, v(u(b))+8)) = l2
	*D(p.Add(a, u(b))) = l1
	*I(p.Add(a, v(u(b))+16)) = b + 24
	N = Fn25737(m, b, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch P + -13 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	case 12:
		goto f
	case 13:
		goto g
	case 14:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	case 17:
		goto k
	case 18:
		goto l
	case 19:
		goto m
	case 20:
		goto n
	case 21:
		goto o
	case 22:
		goto p
	case 23:
		goto q
	case 24:
		goto r
	case 25:
		goto s
	case 26:
		goto t
	case 27:
		goto u
	case 28:
		goto v
	case 29:
		goto w
	case 30:
		goto x
	case 31:
		goto y
	case 32:
		goto z
	}
b:
	a4 = *D(p.Add(a, v(u(b))+24))
	m.G0 = b + 32
	return a4
a:
	return d(0)
z:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, a2, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
y:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, a0, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto b
	}
	aX = *I(p.Add(a, v(u(F))+4))
	h = aX
	H = G << 2
A:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn25738(m, aY, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	K = H + -4
	if K != 0 {
		h = h + 4
		H = K
		goto A
	}
	goto b
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if A == 0 {
		goto b
	}
	aU = *I(p.Add(a, v(u(z))+4))
	g = aU
	C = A << 2
B:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn25738(m, aV, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	E = C + -4
	if E != 0 {
		g = g + 4
		C = E
		goto B
	}
	goto b
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if w == 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(t))+4))
	f = aR
	x = w << 2
C:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25738(m, aS, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = x + -4
	if y != 0 {
		f = f + 4
		x = y
		goto C
	}
	goto b
x:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, aP, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
w:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25738(m, aN, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
v:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, aL, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
u:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, aJ, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
t:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, aH, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
s:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, aF, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
r:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if q == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(o))+4))
	e = r
D:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	Fn25739(m, aC, aD, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = e + 8
	if s != r+q<<3 {
		e = s
		goto D
	}
	goto b
q:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, aA, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
p:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, av, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if k == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(j))+4))
	c = l
E:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	Fn25739(m, ax, ay, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = c + 36
	if n != l+k*36 {
		c = n
		goto E
	}
	goto b
o:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25739(m, as, at, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, aq, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, am, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Fn25738(m, ao, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, ak, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, ai, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, ag, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
i:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, ac, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25738(m, ae, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, Y, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25738(m, aa, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, U, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25738(m, W, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25738(m, Q, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25738(m, S, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, b, aC, aD, aE, aF, aG, y, e, z, aH, k, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, A, aU, C, aV, aW, aX, E, aY i
	var aZ, F, a0, a1, G, H, o, K, a2, a3, q, L, a4, a5, N, O i
	var l, P, Q, a6, r, s, R, a7, S, a8, a9, ba, T, bb, bc, bd i
	var U, be, bf, V, bg, bh, W, X, bi, Y, bj, bk, Z, bl, aa, ab i
	var bm, t, ac, ad, bn, bo, ae, bp, bq, af, ag, br, ah, bs, bt, ai i
	var bu, bv, aj, bw, bx, ak, by, bz, al, c i
	var am, f, an, bA, g, bB, ao, ap, bC, bD, aq, ar, as, bE, bF, bG d
	var bH, bI, bJ, bK, bL, bM, at, bN, bO, au, w, bP, bQ, bR, bS, av d
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aw d
	var ax, b8, x, b9, ca, cb, cc, cd, ce, cf, cg, ch, ay, n, az, ci d
	var h, cj, aA, ck, cl, cm, cn, co, cp, cq, cr d
	var cs, ct, cu, cv, cw j
	_, _ = bp, bu
	aB = m.G0
	b = aB - 48
	m.G0 = b
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	switch aC {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18:
		goto i
	case 12:
		goto j
	default:
		y = 0
	}
k:
	e = y
l:
	if e == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z == 0 {
		goto d
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 332, 4)))
	if aH == 3 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	if k == 0 {
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	if aI != 0 {
		goto d
	}
	aJ = *I(p.Add(a, v(u(k))+120))
	if aJ != 0 {
		goto d
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1070, 1))))
	if aK&1 != 0 {
		goto d
	}
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	aL = i(*B(p.Add(a, u(l1))))
	if aL != 2 {
		f = am
		goto f
	}
	aM = m.G1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+384)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 1024, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 97, 1))))
	if aP != 0 {
		f = am
		goto f
	}
	aQ = *I(p.Add(a, v(u(e))+4))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 96, 8)))
	f = base.F64_convert_i64_u(cs)
f:
	if base.F64_ne(f, d(0)) != 0 {
		g = f
		goto e
	}
	aR = *I(p.Add(a, u(e)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 584, 1))))
	if aS != 1 {
		g = f
		goto e
	}
	aT = *I(p.Add(a, v(u(e))+4))
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 96, 8)))
	an = base.F64_convert_i64_u(ct)
	A = *I(p.Add(a, v(u(e))+220))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 132, 4)))
	if aU == 0 {
		g = an
		goto e
	}
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 136, 8)))
	g = base.F64_mul(base.F64_div(bA, d(100)), an)
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bB = *D(p.Add(a, u(l0)))
	ao = *D(p.Add(a, v(u(l0))+8))
	if base.F64_lt(g, ao) != 0 {
		goto m
	}
	ap = ao
n:
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*D(p.Add(a, u(C))) = base.F64_add(base.F64_mul(bB, ap), bC)
c:
	c = 1
b:
	m.G0 = b + 48
	return c
d:
	aV = i(*B(p.Add(a, u(l1))))
	switch aV + -25 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	default:
		c = 0
		goto b
	case 10:
		goto x
	case 12:
		goto y
	}
i:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	y = aG
	goto k
j:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4)))
	e = aF
	goto l
m:
	ap = g
	goto n
t:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cq = Fn25736(m, by, cp, math.Float64frombits(v(0x7ff0000000000000)))
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*D(p.Add(a, u(al))) = base.F64_add(cq, cr)
	goto c
s:
	ay = math.Float64frombits(v(0x7ff0000000000000))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(br)), 56, 8)))
	if base.F64_gt(n, d(0)) == 0 {
		h = ay
		goto g
	}
	az = *D(p.Add(a, v(u(l1))+56))
	if base.F64_gt(az, d(0)) == 0 {
		h = ay
		goto g
	}
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	h = base.F64_div(ci, base.F64_div(az, n))
g:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	if base.F64_lt(h, n) != 0 {
		goto z
	}
	aA = n
A:
	*D(p.Add(a, v(u(b))+16)) = base.F64_mul(cj, aA)
	*I(p.Add(a, v(u(b))+24)) = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	*I(p.Add(a, v(u(b))+40)) = 14878
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 300, 4)))
	cw = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = cw
	ai = 1
	bu = m.T0[bt].(func(*base.Module, i, i, i, i) i)(m, ah, b+8, ai, b+16)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ck = *D(p.Add(a, v(u(b))+32))
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*D(p.Add(a, u(aj))) = base.F64_add(ck, cl)
	bw = *I(p.Add(a, v(u(l1))+96))
	cm = *D(p.Add(a, u(l0)))
	cn = Fn25736(m, bw, cm, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+16))
	co = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*D(p.Add(a, u(ak))) = base.F64_add(cn, co)
	c = ai
	goto b
r:
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 56, 8)))
	if base.F64_gt(aw, d(0)) == 0 {
		x = math.Float64frombits(v(0x7ff0000000000000))
		goto h
	}
	ax = *D(p.Add(a, v(u(l1))+56))
	if base.F64_gt(ax, d(0)) == 0 {
		x = math.Float64frombits(v(0x7ff0000000000000))
		goto h
	}
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	x = base.F64_ceil(base.F64_div(b8, base.F64_div(ax, aw)))
h:
	b9 = Fn25736(m, X, b7, x)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*D(p.Add(a, u(Y))) = base.F64_add(b9, ca)
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	cb = *D(p.Add(a, u(l0)))
	cc = Fn25736(m, bj, cb, math.Float64frombits(v(0x7ff0000000000000)))
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+16))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*D(p.Add(a, u(Z))) = base.F64_add(cc, cd)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 64, 4)))
	if ab == 0 {
		goto c
	}
	bm = *I(p.Add(a, v(u(aa))+60))
	t = bm
	ac = ab << 2
B:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ce = *D(p.Add(a, v(u(l1))+56))
	cf = *D(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	*D(p.Add(a, v(u(b))+16)) = base.F64_mul(cf, ce)
	*I(p.Add(a, v(u(b))+24)) = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	*I(p.Add(a, v(u(b))+40)) = 14878
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 300, 4)))
	cv = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, u(b))) = cv
	ae = 1
	bp = m.T0[bo].(func(*base.Module, i, i, i, i) i)(m, ad, b, ae, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+16))
	cg = *D(p.Add(a, v(u(b))+32))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*D(p.Add(a, u(af))) = base.F64_add(cg, ch)
	ag = ac + -4
	if ag != 0 {
		t = t + 4
		ac = ag
		goto B
	}
	c = ae
	goto b
q:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b2 = Fn25736(m, be, b1, math.Float64frombits(v(0x7ff0000000000000)))
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*D(p.Add(a, u(V))) = base.F64_add(b2, b3)
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	b4 = *D(p.Add(a, u(l0)))
	b5 = Fn25736(m, bg, b4, math.Float64frombits(v(0x7ff0000000000000)))
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+16))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*D(p.Add(a, u(W))) = base.F64_add(b5, b6)
	goto c
p:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	bZ = Fn25758(m, l1, bb, bc, bX, bY)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*D(p.Add(a, u(U))) = base.F64_add(bZ, b0)
	goto c
o:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	bV = Fn25758(m, l1, a8, a9, bT, bU)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*D(p.Add(a, u(T))) = base.F64_add(bV, bW)
	goto c
y:
	l = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if Q == 0 {
		c = l
		goto b
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_le(au, d(0)) != 0 {
		c = l
		goto b
	}
	a6 = *I(p.Add(a, v(u(P))+4))
	r = a6
	s = Q<<3 + -8
	w = au
C:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bP = *D(p.Add(a, u(l0)))
	bQ = Fn25736(m, R, bP, w)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*D(p.Add(a, u(S))) = base.F64_add(bQ, bR)
	if s == 0 {
		c = l
		goto b
	}
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 56, 8)))
	av = base.F64_sub(w, bS)
	if base.F64_le(av, d(0)) == 0 {
		r = r + 8
		s = s + -8
		w = av
		goto C
	}
	c = l
	goto b
x:
	H = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if K == 0 {
		c = H
		goto b
	}
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 1))))
	if a2 != 0 {
		goto D
	}
	at = d(1)
E:
	a3 = *I(p.Add(a, v(u(o))+4))
	q = a3
	L = K * 36
F:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bN = Fn25736(m, a4, at, math.Float64frombits(v(0x7ff0000000000000)))
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*D(p.Add(a, u(N))) = base.F64_add(bN, bO)
	O = L + -36
	if O != 0 {
		q = q + 36
		L = O
		goto F
	}
	c = H
	goto b
v:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bK = Fn25736(m, a0, bJ, math.Float64frombits(v(0x7ff0000000000000)))
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*D(p.Add(a, u(G))) = base.F64_add(bK, bL)
	goto c
u:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bH = Fn25736(m, aY, bG, math.Float64frombits(v(0x7ff0000000000000)))
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*D(p.Add(a, u(F))) = base.F64_add(bH, bI)
	goto c
w:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
	aq = base.F64_convert_i64_u(cu)
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_gt(ar, aq) != 0 {
		goto G
	}
	as = ar
H:
	bE = Fn25736(m, aW, bD, as)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*D(p.Add(a, u(E))) = base.F64_add(bE, bF)
	goto c
G:
	as = aq
	goto H
a:
	return 0
D:
	at = bM
	goto E
z:
	aA = h
	goto A
}
func Fn25738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, b, N, O, P, Q, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, ac, j, k, l, c, ad, ae, af, n, o, q, r, d, ag i
	var ah, ai, s, t, w, aj, e, x, ak, al, y, z, A, am, f, C i
	var an, ao, D, E, F, ap, g, G, aq, ar, H, h, J, as, at i
	K = Fn25737(m, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	b = l0
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	switch N + -13 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 12:
		goto i
	case 13:
		goto j
	case 14:
		goto k
	case 15:
		goto l
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		h = 96
		goto d
	case 19:
		goto m
	case 21:
		goto n
	case 22:
		goto o
	case 24:
		goto p
	case 29:
		goto c
	}
b:
	return
a:
	return
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	as = Fn25737(m, l1, J)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		b = J
		goto e
	}
	goto b
c:
	h = 100
	goto d
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if F == 0 {
		goto b
	}
	ap = *I(p.Add(a, v(u(E))+4))
	g = ap
	G = F << 2
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn25738(m, aq, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = G + -4
	if H != 0 {
		g = g + 4
		G = H
		goto q
	}
	goto b
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if A == 0 {
		goto b
	}
	am = *I(p.Add(a, v(u(z))+4))
	f = am
	C = A << 2
r:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25738(m, an, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = C + -4
	if D != 0 {
		f = f + 4
		C = D
		goto r
	}
	goto b
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if w == 0 {
		goto b
	}
	aj = *I(p.Add(a, v(u(t))+4))
	e = aj
	x = w << 2
s:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25738(m, ak, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = x + -4
	if y != 0 {
		e = e + 4
		x = y
		goto s
	}
	goto b
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if q == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(o))+4))
	d = r
t:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	Fn25739(m, ag, ah, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = d + 8
	if s != r+q<<3 {
		d = s
		goto t
	}
	goto b
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25738(m, ab, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if k == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(j))+4))
	c = l
u:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	Fn25739(m, ad, ae, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = c + 36
	if n != l+k*36 {
		c = n
		goto u
	}
	goto b
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	Fn25739(m, Y, Z, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25738(m, W, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = 108
	goto d
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25738(m, U, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25738(m, S, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25738(m, Q, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25738(m, O, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, O, b, c, P, Q, R, S, T, U, V, W, X, Y, Z, aa i
	var ab, ac, l, n, o, f, ad, ae, af, q, r, s, t, g, ag, ah i
	var ai, w, x, y, aj, h, z, ak, al, A, C, D, am, j, E, an i
	var ao, F, G, H, ap, k, J, aq, ar, K, d, e, L, as, at i
	N = Fn25737(m, l2, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto c
	}
	b = l0
	c = l1
d:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	switch P + -13 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	case 12:
		goto h
	case 13:
		goto i
	case 14:
		goto j
	case 15:
		goto k
	case 16:
		goto l
	case 17:
		goto m
	case 18:
		goto n
	case 19:
		goto o
	case 20:
		goto p
	case 21:
		goto q
	case 22:
		goto r
	case 23:
		goto s
	case 24:
		goto t
	case 25:
		goto u
	case 26:
		goto v
	case 27:
		goto w
	case 28:
		goto x
	case 29:
		goto y
	case 30:
		goto z
	case 31:
		goto A
	case 32:
		goto B
	}
c:
	return
b:
	return
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	as = Fn25737(m, l2, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as == 0 {
		b = L
		c = d
		goto d
	}
	goto c
B:
	d = c
	e = b + 96
	goto a
A:
	d = c
	e = b + 96
	goto a
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if H == 0 {
		goto c
	}
	ap = *I(p.Add(a, v(u(G))+4))
	k = ap
	J = H << 2
C:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn25739(m, aq, c, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	K = J + -4
	if K != 0 {
		k = k + 4
		J = K
		goto C
	}
	goto c
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if D == 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(C))+4))
	j = am
	E = D << 2
D:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn25739(m, an, c, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	F = E + -4
	if F != 0 {
		j = j + 4
		E = F
		goto D
	}
	goto c
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if y == 0 {
		goto c
	}
	aj = *I(p.Add(a, v(u(x))+4))
	h = aj
	z = y << 2
E:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn25739(m, ak, c, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	A = z + -4
	if A != 0 {
		h = h + 4
		z = A
		goto E
	}
	goto c
z:
	d = c
	e = b + 96
	goto a
y:
	d = c
	e = b + 100
	goto a
x:
	d = c
	e = b + 96
	goto a
w:
	d = c
	e = b + 96
	goto a
v:
	d = c
	e = b + 96
	goto a
u:
	d = c
	e = b + 96
	goto a
t:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if s == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(r))+4))
	g = t
F:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	Fn25739(m, ag, ah, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	w = g + 8
	if w != t+s<<3 {
		g = w
		goto F
	}
	goto c
s:
	d = c
	e = b + 96
	goto a
r:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25739(m, ab, c, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if n == 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l))+4))
	f = o
G:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	Fn25739(m, ad, ae, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	q = f + 36
	if q != o+n*36 {
		f = q
		goto G
	}
	goto c
q:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	d = aa
	e = b + 96
	goto a
p:
	d = c
	e = b + 96
	goto a
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25739(m, Y, c, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	d = c
	e = b + 108
	goto a
n:
	d = c
	e = b + 96
	goto a
m:
	d = c
	e = b + 96
	goto a
l:
	d = c
	e = b + 96
	goto a
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25739(m, W, c, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	d = c
	e = b + 100
	goto a
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25739(m, U, c, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = c
	e = b + 100
	goto a
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25739(m, S, c, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = c
	e = b + 100
	goto a
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25739(m, Q, c, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	d = c
	e = b + 100
	goto a
}
func Fn25758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64) float64 {
	b := m.M
	var c, e, a, h, f, g, j d
	var k, l i
	c = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 56, 8)))
	if base.F64_gt(c, d(0)) == 0 {
		a = math.Float64frombits(v(0x7ff0000000000000))
		goto a
	}
	e = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if base.F64_gt(e, d(0)) == 0 {
		a = math.Float64frombits(v(0x7ff0000000000000))
		goto a
	}
	a = base.F64_ceil(base.F64_div(l4, base.F64_div(e, c)))
a:
	h = Fn25736(m, l1, l3, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = *D(p.Add(b, v(u(l1))+56))
	if base.F64_lt(f, a) != 0 {
		goto c
	}
	g = a
d:
	j = Fn25736(m, l2, base.F64_mul(l3, g), math.Float64frombits(v(0x7ff0000000000000)))
	b = m.M
	l = m.ExcPending
	if l == 0 {
		return base.F64_add(h, j)
	}
b:
	return d(0)
c:
	g = f
	goto d
}
func Fn25784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cz, b, a2, a3, a4, cA, cB, cC, cD, cE, cF, az, aA, z, aB, cG i
	var a5, cH, cI, cJ, cK, cL, A, cM, a6, cN, a7, cO, cP, cQ, cR, cS i
	var cT, cU, cV, a8, cW, cX, cY, cZ, aC, c0, aD, c1, a9, c2, ba, c3 i
	var aE, bb, C, c4, c5, c6, c7, c8, c9, E, da, bc, db, bd, dc, dd i
	var de, df, dg, dh, di, F, dj, be, dk, bf, dl, dm, dn, do, dp, dq i
	var dr, ds, dt, du, dv, dw, bg, dx, dy, dz, dA, dB, dC, dD, dE, dF i
	var bh, dG, dH, dI, dJ, bi, G, bj, dK, r, aF, bk, H, f, n, K i
	var aG, aH, bl, aI, g, bm, bn, bo, bp, dL, dM, aJ, aK, L, dN, c i
	var bq, br, bs, bt, N, O, bu, dO, aL, dP, bv, bw, bx, P, dQ, e i
	var by, bz, bA, bB, Q, R, bC, dR, aM, dS, bD, aN, bE, bF, bG, T i
	var bH, bI, s, dT, bJ, aO, dU, aP, bK, bL, U, bM, V, bN, bO, W i
	var bP, X, bQ, bR, bS, dV, dW, aQ, bT, dX, bU, dY, dZ, bV, bW, bX i
	var k, o, aR, Y, t, bY, aS, bZ, w, aT, d0, b0, d1, d2, d3, d4 i
	var d5, Z, d6, b1, d7, b2, d8, d9, ea, eb, ec, ed, ee, ef, aU, eg i
	var aV, b3, eh, ei, ej, ek, aa, el, b4, em, b5, en, eo, ep, eq, er i
	var es, et, ab, eu, b6, ev, b7, ew, ex, ey, ez, eA, eB, eC, eD, eE i
	var eF, eG, eH, eI, eJ, eK, ac, eL, b8, eM, b9, eN, eO, eP, eQ, eR i
	var eS, eT, eU, eV, eW, eX, eY, ca, eZ, e0, ad, e1, cb, e2, cc, e3 i
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj i
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, ae, af, fw, aW i
	var fx, fy, fz, q, cd, ag, aX, fA, ce, fB, fC, fD, fE, l, aY, fF i
	var fG, cf, cg, ah, fH, ai, fI, aZ, fJ, ch, fK, fL, fM, fN, fO, aj i
	var fP, ci, fQ, cj, fR, fS, fT, fU, fV, fW, ck, fX, fY, fZ, f0, ak i
	var f1, cl, f2, cm, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge i
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, al, am, gq, a0, gr, gs i
	var gt, an, gu, gv, gw, gx, gy, h i
	var gz, gA, gB, gC, gD, ao, ap, aq, cn, co, cp, ar, gE, cq, gF, gG j
	var cr, gH, gI, gJ, gK, cs, gL, gM, gN, ct, cu, as, gO, cv, gP, gQ j
	var cw, gR, gS, gT, gU, cx, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 j
	var g5 j
	var a1, cy, at, au, x, y, av, aw, g6, ax, g7, ay d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cM, cQ, da, dj, dn, dG, dI, dW, d6, ea, el, eu, ey, eL, eP, e1
	_, _, _, _, _, _ = e3, fG, fP, f1, f5, gu
	cz = m.G0
	b = cz - 64
	m.G0 = b
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if a2 == 0 {
		goto B
	}
	a3 = 0
	a4 = *I(p.Add(a, u(l0)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8964, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 72, 4)))
	if cB == 3 {
		h = a3
		goto c
	}
	cC = *I(p.Add(a, v(u(l0))+40))
	cD = m.T0[a2].(func(*base.Module, i, i, i) i)(m, a4, cC, l1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		h = a3
		goto c
	}
B:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	az = *I(p.Add(a, v(u(l2))+4))
	if az < 0 {
		goto C
	}
	aA = az
D:
	if aA != 0 {
		goto E
	}
	z = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 6936, 4)))
	if aB == 0 {
		al = z
		goto h
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if cG == 0 {
		al = z
		goto h
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 244, 4)))
	if a5 == 0 {
		al = z
		goto h
	}
	cH = Fn9639(m, a5+56, 1553613, 3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+48, l1, cJ, l4)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	cM = base.B2i32(A < 0)
	if A < 0 {
		goto F
	}
	a6 = b + 48
G:
	cN = *I(p.Add(a, v(u(b))+52))
	if A < 0 {
		goto H
	}
	a7 = A
I:
	cO = Fn9639(m, cH, a6, a7)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto o
	}
	cQ = Fn9639(m, cO, 1570391, 31)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto o
	}
	gl = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < gl {
		goto J
	}
	gm = *I(p.Add(a, v(u(b))+48))
	gn = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, gm, gn&2147483647)
	a = m.M
J:
	gp = *I(p.Add(a, u(l0)))
	al = gp
h:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	a0 = *I(p.Add(a, v(u(am))+4))
	if u(gq-a0) < 136 {
		goto K
	}
	*I(p.Add(a, v(u(am))+4)) = a0 + 136
	an = a0
L:
	if an == 0 {
		goto M
	}
	base.MemoryCopy(m, an, l1, i(136))
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = an
	gu = Fn25260(m, l2, b+48)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = *I(p.Add(a, v(u(b))+48))
	Fn25815(m, l0, gw)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *I(p.Add(a, v(u(b))+48))
	h = gy
c:
	m.G0 = b + 64
	return h
a:
	return 0
E:
	a8 = 1
	cW = *I(p.Add(a, v(u(l0))+40))
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 344, 1))))
	if cX != 0 {
		aC = a8
		goto p
	}
	cY = i(*B(p.Add(a, v(u(l0))+44)))
	if cY&1 != 0 {
		aC = a8
		goto p
	}
	cZ = i(*B(p.Add(a, v(u(l0))+45)))
	aC = cZ
p:
	c0 = *I(p.Add(a, u(l0)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 6936, 4)))
	if aD == 0 {
		goto d
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if c1 == 0 {
		goto d
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 244, 4)))
	if a9 == 0 {
		goto d
	}
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if gA != 0 {
		goto d
	}
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	if base.F64_ge(a1, d(0.001)) == 0 {
		goto d
	}
	c2 = *I(p.Add(a, v(u(l2))+8))
	if az < 0 {
		goto N
	}
	ba = l2 + 8
O:
	c3 = i(*B(p.Add(a, v(u(l1))+2)))
	aE = ba
	bb = aA << 2
P:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 2, 1))))
	if (c4^c3)&2 != 0 {
		goto i
	}
	gB = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 8)))
	if gB != 0 {
		goto i
	}
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 8)))
	if base.F64_lt(cy, base.F64_mul(a1, d(0.99))) != 0 {
		goto Q
	}
	if base.F64_gt(cy, base.F64_mul(a1, d(1.01))) == 0 {
		goto i
	}
Q:
	c5 = Fn9639(m, a9+56, 1547505, 12)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+48, l1, c7, 9359917)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	da = base.B2i32(E < 0)
	if E < 0 {
		goto R
	}
	bc = b + 48
S:
	db = *I(p.Add(a, v(u(b))+52))
	if E < 0 {
		goto T
	}
	bd = E
U:
	dc = Fn9639(m, c5, bc, bd)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto e
	}
	de = Fn9639(m, dc, 1519235, 34)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto e
	}
	dg = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+32, C, dg, 9359917)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto e
	}
	di = *I(p.Add(a, v(u(b))+32))
	F = i(*S(p.Add(a, v(u(b))+43)))
	dj = base.B2i32(F < 0)
	if F < 0 {
		goto V
	}
	be = b + 32
W:
	dk = *I(p.Add(a, v(u(b))+36))
	if F < 0 {
		goto X
	}
	bf = F
Y:
	dl = Fn9639(m, de, be, bf)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto q
	}
	dn = Fn9639(m, dl, 1409169, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto q
	}
	dx = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < dx {
		goto Z
	}
	dy = *I(p.Add(a, v(u(b))+32))
	dz = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, dy, dz&2147483647)
	a = m.M
Z:
	dA = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < dA {
		goto aa
	}
	dB = *I(p.Add(a, v(u(b))+48))
	dC = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, dB, dC&2147483647)
	a = m.M
aa:
	dD = *I(p.Add(a, u(l0)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 6936, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 244, 4)))
	bh = dF + 56
	if aC&1 == 0 {
		goto ab
	}
	dG = Fn9639(m, bh, 9329623, 45)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
d:
	bi = *I(p.Add(a, v(u(l2))+12))
	G = *I(p.Add(a, v(u(l2))+4))
	if G < 0 {
		goto ac
	}
	bj = G
ad:
	if bj != 0 {
		goto ae
	}
	dK = *I(p.Add(a, u(l0)))
	w = dK
af:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 6936, 4)))
	if aT == 0 {
		ae = w
		goto j
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if d0 == 0 {
		ae = w
		goto j
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 244, 4)))
	if b0 == 0 {
		ae = w
		goto j
	}
	d1 = Fn9639(m, b0+56, 1553613, 3)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+48, l1, d3, l4)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	d6 = base.B2i32(Z < 0)
	if Z < 0 {
		goto ag
	}
	b1 = b + 48
ah:
	d7 = *I(p.Add(a, v(u(b))+52))
	if Z < 0 {
		goto ai
	}
	b2 = Z
aj:
	d8 = Fn9639(m, d1, b1, b2)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto r
	}
	ea = Fn9639(m, d8, 1570423, 35)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto r
	}
	fs = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < fs {
		goto ak
	}
	ft = *I(p.Add(a, v(u(b))+48))
	fu = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, ft, fu&2147483647)
	a = m.M
ak:
	fv = *I(p.Add(a, u(l0)))
	ae = fv
j:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	aW = *I(p.Add(a, v(u(af))+4))
	if u(fw-aW) < 136 {
		goto al
	}
	*I(p.Add(a, v(u(af))+4)) = aW + 136
	q = aW
am:
	if q == 0 {
		goto an
	}
	base.MemoryCopy(m, q, l1, i(136))
an:
	cd = *I(p.Add(a, v(u(l2))+12))
	ag = *I(p.Add(a, v(u(l2))+4))
	if ag < 0 {
		goto ao
	}
	aX = ag
ap:
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if -1 < ag {
		goto aq
	}
	ce = fA
ar:
	if aX != ce {
		l = ag
		aY = cd
		goto as
	}
	fB = Fn25316(m, l2, aX<<1)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB != 0 {
		ah = q
		goto s
	}
	fD = *I(p.Add(a, v(u(l2))+12))
	fE = *I(p.Add(a, v(u(l2))+4))
	l = fE
	aY = fD
as:
	fF = *I(p.Add(a, v(u(l2))+8))
	fG = base.B2i32(l < 0)
	if l < 0 {
		goto at
	}
	cf = l2 + 8
au:
	if l < 0 {
		goto av
	}
	cg = l
aw:
	if l < 0 {
		goto ax
	}
	*I(p.Add(a, v(u(l2))+4)) = l + 1
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(cf+cg<<2)), 0, 4))) = q
	ah = q
s:
	Fn25815(m, l0, ah)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	h = ah
	goto c
C:
	aA = cF
	goto D
o:
	cS = i(m.ExcTag)
	gz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < cT {
		goto az
	}
	cU = *I(p.Add(a, v(u(b))+48))
	cV = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
az:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(gz)
		m.ExcPending = 1
	}
	goto a
F:
	a6 = cL
	goto G
H:
	a7 = cN
	goto I
N:
	ba = c2
	goto O
i:
	bg = bb + -4
	if bg != 0 {
		aE = aE + 4
		bb = bg
		goto P
	}
	goto d
e:
	dt = i(m.ExcTag)
	gD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	du = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < du {
		goto aA
	}
	dv = *I(p.Add(a, v(u(b))+48))
	dw = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, dv, dw&2147483647)
	a = m.M
aA:
	{
		m.ExcTag = u(dt)
		m.ExcVals[0] = v(gD)
		m.ExcPending = 1
	}
	goto a
R:
	bc = c9
	goto S
T:
	bd = db
	goto U
q:
	dp = i(m.ExcTag)
	gC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < dq {
		goto aB
	}
	dr = *I(p.Add(a, v(u(b))+32))
	ds = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, dr, ds&2147483647)
	a = m.M
aB:
	{
		m.ExcTag = u(dp)
		m.ExcVals[0] = v(gC)
		m.ExcPending = 1
	}
	goto e
V:
	be = di
	goto W
X:
	bf = dk
	goto Y
ab:
	dI = Fn9639(m, bh, 9329152, 16)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto d
t:
	ai = 0
	fI = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(fI)), 6936, 4)))
	if aZ == ai {
		h = ai
		goto c
	}
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	if fJ == 0 {
		h = ai
		goto c
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 244, 4)))
	if ch == 0 {
		h = ai
		goto c
	}
	fK = Fn9639(m, ch+56, 1553613, 3)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+48, l1, fM, l4)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = *I(p.Add(a, v(u(b))+48))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	fP = base.B2i32(aj < 0)
	if aj < 0 {
		goto aC
	}
	ci = b + 48
aD:
	fQ = *I(p.Add(a, v(u(b))+52))
	if aj < 0 {
		goto aE
	}
	cj = aj
aF:
	fR = Fn9639(m, fK, ci, cj)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto f
	}
	fT = Fn9639(m, fR, 1519723, 34)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto f
	}
	fV = *I(p.Add(a, v(u(l2))+8))
	fW = *I(p.Add(a, v(u(l2))+4))
	if fW < 0 {
		goto aG
	}
	ck = r
aH:
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(ck+n<<2)), 0, 4)))
	fY = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+32, fX, fY, 9359917)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto f
	}
	f0 = *I(p.Add(a, v(u(b))+32))
	ak = i(*S(p.Add(a, v(u(b))+43)))
	f1 = base.B2i32(ak < 0)
	if ak < 0 {
		goto aI
	}
	cl = b + 32
aJ:
	f2 = *I(p.Add(a, v(u(b))+36))
	if ak < 0 {
		goto aK
	}
	cm = ak
aL:
	f3 = Fn9639(m, fT, cl, cm)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto u
	}
	f5 = Fn9639(m, f3, 1570459, 13)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto u
	}
	gf = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < gf {
		goto aM
	}
	gg = *I(p.Add(a, v(u(b))+32))
	gh = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, gg, gh&2147483647)
	a = m.M
aM:
	gi = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < gi {
		goto aN
	}
	gj = *I(p.Add(a, v(u(b))+48))
	gk = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, gj, gk&2147483647)
	a = m.M
aN:
	h = 0
	goto c
aO:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 6936, 4)))
	if aU == 0 {
		goto b
	}
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if eg == 0 {
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 244, 4)))
	if aV == 0 {
		goto b
	}
	if aS != 1 {
		goto aP
	}
	b3 = Fn9639(m, aV+56, 1553613, 3)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if t != 1 {
		goto aQ
	}
	ei = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+48, l1, ei, l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *I(p.Add(a, v(u(b))+48))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	el = base.B2i32(aa < 0)
	if aa < 0 {
		goto aR
	}
	b4 = b + 48
aS:
	em = *I(p.Add(a, v(u(b))+52))
	if aa < 0 {
		goto aT
	}
	b5 = aa
aU:
	en = Fn9639(m, b3, b4, b5)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto g
	}
	ep = Fn9639(m, en, 1512467, 25)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto g
	}
	er = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+32, k, er, 9359917)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto g
	}
	et = *I(p.Add(a, v(u(b))+32))
	ab = i(*S(p.Add(a, v(u(b))+43)))
	eu = base.B2i32(ab < 0)
	if ab < 0 {
		goto aV
	}
	b6 = b + 32
aW:
	ev = *I(p.Add(a, v(u(b))+36))
	if ab < 0 {
		goto aX
	}
	b7 = ab
aY:
	ew = Fn9639(m, ep, b6, b7)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto v
	}
	ey = Fn9639(m, ew, 1570527, 12)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto v
	}
	fm = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < fm {
		goto aZ
	}
	fn = *I(p.Add(a, v(u(b))+32))
	fo = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, fn, fo&2147483647)
	a = m.M
aZ:
	fp = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < fp {
		goto b
	}
	fq = *I(p.Add(a, v(u(b))+48))
	fr = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, fq, fr&2147483647)
	a = m.M
b:
	base.MemoryCopy(m, k, l1, i(136))
	ah = k
	goto s
ae:
	r = l2 + 8
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aF = 0
	bk = i(u(G) >> 31)
	H = aF
	f = G
	n = aF
	K = bi
	aG = aF
a0:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if bk&1 != 0 {
		goto a1
	}
	bl = r
a2:
	aI = n << 2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bl+aI)), 0, 4)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	if ap == aq {
		bo = 0
		goto a3
	}
	cn = aq & ap
	if cn == ap {
		goto a4
	}
	bm = 3
a5:
	if cn == aq {
		goto a6
	}
	bn = bm
a7:
	bo = bn
a3:
	bp = *I(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ao
	dL = *I(p.Add(a, v(u(l1))+4))
	dM = *I(p.Add(a, v(u(g))+4))
	*J(p.Add(a, v(u(b))+24)) = ao
	if ap == 0 {
		goto a8
	}
	aJ = 0
a9:
	if aq == 0 {
		goto ba
	}
	aK = 0
bb:
	L = 0
	dN = m.G0
	c = dN - 112
	m.G0 = c
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 88, 4)))
	br = 6
	bs = bq + aJ<<(uint(br)%32)
	co = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 40, 8)))
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	bt = -1
	N = base.I32_wrap_i64(cp) ^ bt
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = base.I32_wrap_i64(co) & N
	ar = 32
	O = base.I32_wrap_i64(j(v(cp)>>(uint(ar)%64))) ^ bt
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = base.I32_wrap_i64(j(v(co)>>(uint(ar)%64))) & O
	bu = bq + aK<<(uint(br)%32)
	gE = *J(p.Add(a, base.MemoryEA(m, v(u(bu)), 40, 8)))
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 48, 8)))
	*I(p.Add(a, v(u(c))+72)) = base.I32_wrap_i64(cq) & N
	*I(p.Add(a, v(u(c))+76)) = base.I32_wrap_i64(j(v(cq)>>(uint(ar)%64))) & O
	gF = *J(p.Add(a, base.MemoryEA(m, v(u(bu)), 48, 8)))
	gG = *J(p.Add(a, v(u(c))+80))
	cr = gE & gG
	*I(p.Add(a, v(u(c))+68)) = base.I32_wrap_i64(j(v(cr)>>(uint(ar)%64))) & O
	*I(p.Add(a, v(u(c))+64)) = base.I32_wrap_i64(cr) & N
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = L
	*I(p.Add(a, v(u(c))+100)) = L
	*I(p.Add(a, v(u(c))+96)) = c + 72
	*I(p.Add(a, v(u(c))+92)) = L
	*I(p.Add(a, v(u(c))+104)) = c + 64
	gH = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+48)) = gH
	gI = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+40)) = gI
	*I(p.Add(a, v(u(c))+88)) = c + 80
	gJ = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+32)) = gJ
	dO = Fn25761(m, c+48, c+40, c+32)
	a = m.M
	if dO == L {
		bv = 1
		goto bc
	}
	gK = *J(p.Add(a, v(u(c))+72))
	cs = gK & gF
	*I(p.Add(a, v(u(c))+56)) = base.I32_wrap_i64(cs) & N
	*I(p.Add(a, v(u(c))+60)) = base.I32_wrap_i64(j(v(cs)>>32)) & O
	aL = 0
	*I(p.Add(a, v(u(c))+108)) = aL
	*I(p.Add(a, v(u(c))+100)) = aL
	*I(p.Add(a, v(u(c))+96)) = c + 64
	*I(p.Add(a, v(u(c))+92)) = aL
	*I(p.Add(a, v(u(c))+104)) = c + 56
	gL = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+24)) = gL
	gM = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+16)) = gM
	*I(p.Add(a, v(u(c))+88)) = c + 72
	gN = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+8)) = gN
	dP = Fn25761(m, c+24, c+16, c+8)
	a = m.M
	bv = dP ^ 1
bc:
	m.G0 = c + 112
	*J(p.Add(a, v(u(b))+16)) = ao
	*J(p.Add(a, v(u(b))+32)) = ao
	bw = bo | bv
	bx = bw | 2
	P = 0
	dQ = m.G0
	e = dQ - 112
	m.G0 = e
	by = *I(p.Add(a, v(u(bp))+88))
	bz = 6
	bA = by + aK<<(uint(bz)%32)
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 40, 8)))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	bB = -1
	Q = base.I32_wrap_i64(cu) ^ bB
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4))) = base.I32_wrap_i64(ct) & Q
	as = 32
	R = base.I32_wrap_i64(j(v(cu)>>(uint(as)%64))) ^ bB
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = base.I32_wrap_i64(j(v(ct)>>(uint(as)%64))) & R
	bC = by + aJ<<(uint(bz)%32)
	gO = *J(p.Add(a, base.MemoryEA(m, v(u(bC)), 40, 8)))
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 48, 8)))
	*I(p.Add(a, v(u(e))+72)) = base.I32_wrap_i64(cv) & Q
	*I(p.Add(a, v(u(e))+76)) = base.I32_wrap_i64(j(v(cv)>>(uint(as)%64))) & R
	gP = *J(p.Add(a, base.MemoryEA(m, v(u(bC)), 48, 8)))
	gQ = *J(p.Add(a, v(u(e))+80))
	cw = gO & gQ
	*I(p.Add(a, v(u(e))+68)) = base.I32_wrap_i64(j(v(cw)>>(uint(as)%64))) & R
	*I(p.Add(a, v(u(e))+64)) = base.I32_wrap_i64(cw) & Q
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4))) = P
	*I(p.Add(a, v(u(e))+100)) = P
	*I(p.Add(a, v(u(e))+96)) = e + 72
	*I(p.Add(a, v(u(e))+92)) = P
	*I(p.Add(a, v(u(e))+104)) = e + 64
	gR = *J(p.Add(a, v(u(e))+104))
	*J(p.Add(a, v(u(e))+48)) = gR
	gS = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(e))+40)) = gS
	*I(p.Add(a, v(u(e))+88)) = e + 80
	gT = *J(p.Add(a, v(u(e))+88))
	*J(p.Add(a, v(u(e))+32)) = gT
	dR = Fn25761(m, e+48, e+40, e+32)
	a = m.M
	if dR == P {
		bD = 1
		goto bd
	}
	gU = *J(p.Add(a, v(u(e))+72))
	cx = gU & gP
	*I(p.Add(a, v(u(e))+56)) = base.I32_wrap_i64(cx) & Q
	*I(p.Add(a, v(u(e))+60)) = base.I32_wrap_i64(j(v(cx)>>32)) & R
	aM = 0
	*I(p.Add(a, v(u(e))+108)) = aM
	*I(p.Add(a, v(u(e))+100)) = aM
	*I(p.Add(a, v(u(e))+96)) = e + 64
	*I(p.Add(a, v(u(e))+92)) = aM
	*I(p.Add(a, v(u(e))+104)) = e + 56
	gV = *J(p.Add(a, v(u(e))+104))
	*J(p.Add(a, v(u(e))+24)) = gV
	gW = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(e))+16)) = gW
	*I(p.Add(a, v(u(e))+88)) = e + 72
	gX = *J(p.Add(a, v(u(e))+88))
	*J(p.Add(a, v(u(e))+8)) = gX
	dS = Fn25761(m, e+24, e+16, e+8)
	a = m.M
	bD = dS ^ 1
bd:
	m.G0 = e + 112
	if bD != 0 {
		goto be
	}
	aN = bw
bf:
	bE = i(*B(p.Add(a, v(u(g))+1)))
	bF = i(*B(p.Add(a, v(u(l1))+1)))
	if u(bE) < u(bF) {
		goto bg
	}
	bG = aN
bh:
	if u(bF) < u(bE) {
		goto bi
	}
	T = bG
bj:
	bH = i(*B(p.Add(a, v(u(l1))+3)))
	bI = i(*B(p.Add(a, v(u(g))+3)))
	if bH == bI {
		s = T
		goto w
	}
	if bH != 255 {
		goto bk
	}
	s = T | 2
w:
	dT = i(*B(p.Add(a, v(u(l1))+2)))
	bJ = dT & 2
	aO = 1
	dU = i(*B(p.Add(a, v(u(g))+2)))
	if i(u(bJ)>>(uint(aO)%32)) == i(u(dU)>>(uint(aO)%32))&aO {
		aP = s
		goto x
	}
	if bJ == 0 {
		goto bl
	}
	aP = s | 1
x:
	bK = 1
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	if base.F64_lt(base.F64_mul(at, d(1.01)), au) != 0 {
		U = bK
		goto k
	}
	if base.F64_lt(base.F64_mul(au, d(1.01)), at) == 0 {
		goto bm
	}
	U = 2
k:
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 8)))
	if base.F64_lt(base.F64_mul(x, d(1.01)), y) != 0 {
		V = bK
		goto l
	}
	if base.F64_lt(base.F64_mul(y, d(1.01)), x) == 0 {
		goto bn
	}
	V = 2
l:
	bN = 1
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8)))
	if base.F64_lt(base.F64_mul(av, d(1.01)), aw) != 0 {
		W = bN
		goto m
	}
	if base.F64_lt(base.F64_mul(aw, d(1.01)), av) == 0 {
		goto bo
	}
	W = 2
m:
	g6 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	ax = base.F64_sub(x, g6)
	g7 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8)))
	ay = base.F64_sub(y, g7)
	if base.F64_lt(base.F64_mul(ax, d(1.01)), ay) != 0 {
		X = bN
		goto n
	}
	if base.F64_lt(base.F64_mul(ay, d(1.01)), ax) == 0 {
		goto bp
	}
	X = 2
n:
	bQ = U | aP | V | W | X
	switch bQ & 3 {
	default:
	case 1:
		goto bq
	case 2:
		goto t
	case 3:
		k = H
		o = f
		aR = n
		Y = K
		t = aG
		goto y
	}
	if bQ&12 != 4 {
		goto t
	}
bq:
	bR = aG + 1
	if H != 0 {
		goto br
	}
	if f < 0 {
		goto bs
	}
	bS = r
bt:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(bS+aI)), 0, 4)))
	k = dV
	o = f
	aR = n
	Y = K
	t = bR
y:
	bY = aR + 1
	if o < 0 {
		goto bu
	}
	aS = o
bv:
	if u(bY) < u(aS) {
		bk = i(u(o) >> 31)
		H = k
		f = o
		n = bY
		K = Y
		aG = t
		goto a0
	}
	bZ = *I(p.Add(a, u(l0)))
	if k != 0 {
		goto aO
	}
	w = bZ
	goto af
ac:
	bj = bi
	goto ad
a1:
	bl = aH
	goto a2
a4:
	bm = 1
	goto a5
a6:
	bn = 2
	goto a7
a8:
	aJ = dL
	goto a9
ba:
	aK = dM
	goto bb
be:
	aN = bx
	goto bf
bg:
	bG = bx
	goto bh
bi:
	T = aN | 1
	goto bj
bk:
	s = T | base.B2i32(bI == 255)
	goto w
bl:
	aP = s | 2
	goto x
bm:
	if base.F64_lt(at, au) != 0 {
		U = 4
		goto k
	}
	if base.F64_lt(au, at) != 0 {
		goto bw
	}
	bL = 0
bx:
	U = bL
	goto k
bw:
	bL = 8
	goto bx
bn:
	if base.F64_lt(x, y) != 0 {
		V = 4
		goto l
	}
	if base.F64_lt(y, x) != 0 {
		goto by
	}
	bM = 0
bz:
	V = bM
	goto l
by:
	bM = 8
	goto bz
bo:
	if base.F64_lt(av, aw) != 0 {
		W = 4
		goto m
	}
	if base.F64_lt(aw, av) != 0 {
		goto bA
	}
	bO = 0
bB:
	W = bO
	goto m
bA:
	bO = 8
	goto bB
bp:
	if base.F64_lt(ax, ay) != 0 {
		X = 4
		goto n
	}
	if base.F64_lt(ay, ax) != 0 {
		goto bC
	}
	bP = 0
bD:
	X = bP
	goto n
bC:
	bP = 8
	goto bD
br:
	dW = base.B2i32(f < 0)
	if f < 0 {
		goto bE
	}
	aQ = r
bF:
	if f < 0 {
		goto bG
	}
	bT = f
bH:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+bT<<2+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+aI)), 0, 4))) = dX
	if f < 0 {
		goto bI
	}
	bU = f + -1
	*I(p.Add(a, v(u(l2))+4)) = bU
	dY = *I(p.Add(a, v(u(l2))+12))
	bW = bU
	bX = dY
bJ:
	k = H
	o = bW
	aR = n + -1
	Y = bX
	t = bR
	goto y
bs:
	bS = aH
	goto bt
bE:
	aQ = aH
	goto bF
bG:
	bT = K
	goto bH
bI:
	dZ = *I(p.Add(a, v(u(l2))+12))
	bV = dZ + -1
	*I(p.Add(a, v(u(l2))+12)) = bV
	bW = f
	bX = bV
	goto bJ
bu:
	aS = Y
	goto bv
r:
	ec = i(m.ExcTag)
	gY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ed = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < ed {
		goto bK
	}
	ee = *I(p.Add(a, v(u(b))+48))
	ef = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, ee, ef&2147483647)
	a = m.M
bK:
	{
		m.ExcTag = u(ec)
		m.ExcVals[0] = v(gY)
		m.ExcPending = 1
	}
	goto a
ag:
	b1 = d5
	goto ah
ai:
	b2 = d7
	goto aj
bL:
	fj = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < fj {
		goto b
	}
	fk = *I(p.Add(a, v(u(b))+48))
	fl = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, fk, fl&2147483647)
	a = m.M
	goto b
aP:
	eV = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+32, l1, eV, l4)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *I(p.Add(a, v(u(b))+32))
	eY = i(*S(p.Add(a, v(u(b))+43)))
	*I(p.Add(a, v(u(b))+4)) = t
	if eY < 0 {
		goto bM
	}
	ca = b + 32
bN:
	*I(p.Add(a, u(b))) = ca
	Fn18676(m, b+48, 1563126, b)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto z
	}
	e0 = *I(p.Add(a, v(u(b))+48))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	e1 = base.B2i32(ad < 0)
	if ad < 0 {
		goto bO
	}
	cb = b + 48
bP:
	e2 = *I(p.Add(a, v(u(b))+52))
	if ad < 0 {
		goto bQ
	}
	cc = ad
bR:
	e3 = Fn9639(m, aV+56, cb, cc)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto bS
	}
	fd = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < fd {
		goto bT
	}
	fe = *I(p.Add(a, v(u(b))+48))
	ff = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, fe, ff&2147483647)
	a = m.M
bT:
	fg = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < fg {
		goto b
	}
	fh = *I(p.Add(a, v(u(b))+32))
	fi = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, fh, fi&2147483647)
	a = m.M
	goto b
aQ:
	eI = *I(p.Add(a, v(u(l0))+40))
	Fn25814(m, b+48, l1, eI, l4)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *I(p.Add(a, v(u(b))+48))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	eL = base.B2i32(ac < 0)
	if ac < 0 {
		goto bU
	}
	b8 = b + 48
bV:
	eM = *I(p.Add(a, v(u(b))+52))
	if ac < 0 {
		goto bW
	}
	b9 = ac
bX:
	eN = Fn9639(m, b3, b8, b9)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto A
	}
	eP = Fn9639(m, eN, 1569878, 57)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto A
	}
	goto bL
g:
	eE = i(m.ExcTag)
	g0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eF = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < eF {
		goto bY
	}
	eG = *I(p.Add(a, v(u(b))+48))
	eH = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, eG, eH&2147483647)
	a = m.M
bY:
	{
		m.ExcTag = u(eE)
		m.ExcVals[0] = v(g0)
		m.ExcPending = 1
	}
	goto a
aR:
	b4 = ek
	goto aS
aT:
	b5 = em
	goto aU
v:
	eA = i(m.ExcTag)
	gZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < eB {
		goto bZ
	}
	eC = *I(p.Add(a, v(u(b))+32))
	eD = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, eC, eD&2147483647)
	a = m.M
bZ:
	{
		m.ExcTag = u(eA)
		m.ExcVals[0] = v(gZ)
		m.ExcPending = 1
	}
	goto g
aV:
	b6 = et
	goto aW
aX:
	b7 = ev
	goto aY
A:
	eR = i(m.ExcTag)
	g1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eS = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < eS {
		goto b0
	}
	eT = *I(p.Add(a, v(u(b))+48))
	eU = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, eT, eU&2147483647)
	a = m.M
b0:
	{
		m.ExcTag = u(eR)
		m.ExcVals[0] = v(g1)
		m.ExcPending = 1
	}
	goto a
bU:
	b8 = eK
	goto bV
bW:
	b9 = eM
	goto bX
bM:
	ca = eX
	goto bN
z:
	e9 = i(m.ExcTag)
	g3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	fa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < fa {
		goto b1
	}
	fb = *I(p.Add(a, v(u(b))+32))
	fc = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, fb, fc&2147483647)
	a = m.M
b1:
	{
		m.ExcTag = u(e9)
		m.ExcVals[0] = v(g3)
		m.ExcPending = 1
	}
	goto a
bS:
	e5 = i(m.ExcTag)
	g2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < e6 {
		goto b2
	}
	e7 = *I(p.Add(a, v(u(b))+48))
	e8 = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, e7, e8&2147483647)
	a = m.M
b2:
	{
		m.ExcTag = u(e5)
		m.ExcVals[0] = v(g2)
		m.ExcPending = 1
	}
	goto z
bO:
	cb = e0
	goto bP
bQ:
	cc = e2
	goto bR
al:
	fx = Fn52150(m, af, 136)
	a = m.M
	fy = m.ExcPending
	if fy == 0 {
		q = fx
		goto am
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aX = cd
	goto ap
aq:
	ce = 4
	goto ar
at:
	cf = fF
	goto au
av:
	cg = aY
	goto aw
ax:
	*I(p.Add(a, v(u(l2))+12)) = aY + 1
	goto ay
f:
	gb = i(m.ExcTag)
	g5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	gc = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < gc {
		goto b3
	}
	gd = *I(p.Add(a, v(u(b))+48))
	ge = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, gd, ge&2147483647)
	a = m.M
b3:
	{
		m.ExcTag = u(gb)
		m.ExcVals[0] = v(g5)
		m.ExcPending = 1
	}
	goto a
aC:
	ci = fO
	goto aD
aE:
	cj = fQ
	goto aF
aG:
	ck = fV
	goto aH
u:
	f7 = i(m.ExcTag)
	g4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < f8 {
		goto b4
	}
	f9 = *I(p.Add(a, v(u(b))+32))
	ga = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, f9, ga&2147483647)
	a = m.M
b4:
	{
		m.ExcTag = u(f7)
		m.ExcVals[0] = v(g4)
		m.ExcPending = 1
	}
	goto f
aI:
	cl = f0
	goto aJ
aK:
	cm = f2
	goto aL
K:
	gr = Fn52150(m, am, 136)
	a = m.M
	gs = m.ExcPending
	if gs == 0 {
		an = gr
		goto L
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn26294(m *base.Module, l0 int32) int32 {
	a := m.M
	var a8, cK, c, t, Q, cL, R, a9, ba, cM, bb, cN, cO, cP, bc, bd i
	var T, be, bf, V, cQ, cR, bg, cS, cT, at, bh, W, bi, cU, bj, au i
	var cV, av, cW, bk, cX, cY, cZ, c0, c1, aw, X, bl, bm, bn, c2, c3 i
	var c4, A, bo, bp, c5, c6, c7, q, c8, c9, bq, ax, da, br, bs, ay i
	var db, dc, dd, bt, de, bu, df, bv, az, dg, dh, aA, di, dj, dk, dl i
	var dm, aB, aC, C, dn, do, dp, dq, g, Y, Z, dr, ds, bw, dt, aD i
	var r, E, aa, bx, by, du, dv, dw, dx, bz, dy, aE, dz, bA, dA, dB i
	var bB, dC, dD, dE, dF, dG, dH, dI, e, dJ, dK, bC, dL, dM, dN, dO i
	var bD, dP, dQ, dR, dS, dT, bE, dU, dV, dW, dX, dY, bF, dZ, d0, d1 i
	var d2, d3, d4, bG, ab, ac, d5, d6, d7, d8, d9, aF, bH, ea, eb, ec i
	var ed, ee, ef, bI, eg, eh, ei, n, aG, aH, aI, ej, ek, el, em, G i
	var en, eo, ep, eq, er, bJ, aJ, s, es, aK, et, bK, bL, ad, eu, ae i
	var ev, bM, ew, bN, ex, bO, bP, aL, bQ, aM, bR, aN, bS, af, bT, ey i
	var ez, eA, bU, ag, ah, eB, eC, eD, eE, eF, aO, bV, eG, eH, w, eI i
	var aP, eJ, bW, eK, eL, bX, eM, bY, H, K, L, ai, aj, o, l, bZ i
	var eN, b0, eO, b1, ak, b2, b3, eP, eQ, eR, eS, aQ, b4, b5, b6, eT i
	var eU, eV, eW, eX, eY, eZ, aR, aS, e0, aT, aU, aV, b7, b8, e1, e2 i
	var e3, e4, b9, ca, cb, e5, e6, e7, e8, e9, fa, fb, fc, N, cc, cd i
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, al, ce, cf, fm, fn, fo, fp i
	var fq, fr, fs, ft, fu, am, cg, ch, ci, fv, fw, fx, fy, fz, fA, fB i
	var fC, fD, fE, fF, fG, cj, fH, fI, fJ, fK, fL, aW, fM, fN, fO, fP i
	var fQ, fR, fS, ck, fT, fU, fV, fW, cl, fX, fY, fZ, f0, cm, f1, f2 i
	var f3, f4, f5, cn, f6, f7, f8, f9, ga, gb, gc, gd, co, ge, gf, gg i
	var gh, gi, gj, gk, gl, cp, gm, gn, gp, h, cq, aX, aY, gq, an, aZ i
	var gr, gs, cr, cs, gt, gu, ao, gv, x, gw, gx, gy, gz, gA, ct, gB i
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, cu, gQ i
	var gR, gS, a0, cv, O i
	var gT, cw, gU, gV, gW, ap, gX, gY, gZ, g0, a1, y, a2, g1, g2, g3 j
	var g4, g5, a3, g6, cx, g7, aq, cy, cz, cA, g8, g9, cB, z, P, a4 j
	var ha, hb, hc, hd, he, hf, hg, hh, hi, cC, hj, cD, cE, hk, a5, a6 j
	var hl, hm, hn j
	var ar, as, cF, cG, ho, hp, hq, hr, hs, ht, cH, a7, hu, cI, cJ, hv d
	var hw, hx f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dk, dH, d1, eV, eY, e7, fb, ff, fh, fk, fo, fq, ft, fx, fA, gG
	_ = gJ
	a8 = 0
	cK = m.G0
	c = cK - 256
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))) = b(a8)
	t = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 76, 4)))
	if Q == a8 {
		goto F
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 180, 4)))
	R = cL + 24
	a9 = Q
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(R+8)), 0, 8))) = 0
	ba = a9 + -1
	if ba != 0 {
		R = R + 176
		a9 = ba
		goto G
	}
F:
	cM = *I(p.Add(a, v(u(t))+68))
	if Q != cM {
		goto H
	}
	bb = Q * 176
	if bb == 0 {
		goto I
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 176, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 180, 4)))
	base.MemoryCopy(m, cN, cO, bb)
I:
	cP = 1
	*B(p.Add(a, v(u(l0))+43)) = b(cP)
	bc = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 200, 8))) = 1
	*J(p.Add(a, v(u(bc))+192)) = 4607182418800017408
	a0 = 0
n:
	m.G0 = c + 256
	return a0
H:
	bd = *I(p.Add(a, u(t)))
	T = bd + 304
	be = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if be == bf {
		goto J
	}
	V = be
K:
	cQ = *I(p.Add(a, u(T)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	bg = 2
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cQ+cR<<(uint(bg)%32)+i(u(V)>>6)&67108860)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS+V&255<<(uint(bg)%32))), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 520, 4)))
	if at == 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 60, 4))) = 0
	Fn26574(m, bd, at)
	a = m.M
L:
	bh = V + 1
	if bf != bh {
		V = bh
		goto K
	}
J:
	W = *I(p.Add(a, v(u(l0))+4))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 68, 4)))
	bj = 2
	au = bi + cU<<(uint(bj)%32)
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 76, 4)))
	av = bi + cV<<(uint(bj)%32)
	cW = *I(p.Add(a, u(W)))
	gT = *J(p.Add(a, base.MemoryEA(m, v(u(cW)), 552, 8)))
	cw = gT & 2
	bk = *I(p.Add(a, v(u(l0))+24))
	if bk == 0 {
		goto M
	}
	Fn26295(m, av, au, bk)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto d
	}
	cY = *I(p.Add(a, v(u(l0))+4))
	cZ = *I(p.Add(a, v(u(l0))+24))
	gU = *J(p.Add(a, base.MemoryEA(m, v(u(cZ)), 64, 8)))
	X = cY
	ap = gU
N:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	bm = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = bm
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = 0
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 6936, 4)))
	if bn == bm {
		A = X
		goto o
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	if c2 == 0 {
		A = X
		goto o
	}
	Fn20658(m, c+80, bl+6936, 1, 0, 128)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto d
	}
	c4 = *I(p.Add(a, v(u(l0))+4))
	A = c4
o:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+64)) = 0
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 6936, 4)))
	if bp == 0 {
		q = A
		goto p
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	if c5 == 0 {
		q = A
		goto p
	}
	Fn20658(m, c+64, bo+6936, 0, 131382, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto i
	}
	c7 = *I(p.Add(a, v(u(l0))+4))
	q = c7
p:
	c8 = *I(p.Add(a, u(l0)))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c8)), 1394, 1))))
	if c9&2 == 0 {
		aB = q
		goto q
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 532, 4)))
	if bq == 0 {
		aB = q
		goto q
	}
	ax = *I(p.Add(a, v(u(q))+76))
	da = *I(p.Add(a, v(u(q))+68))
	if u(da) <= u(ax) {
		aA = bq
		goto O
	}
	br = ax
	bs = q
	ay = ax << 2
P:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 16, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db+ay)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 8, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 312, 4)))
	bu = i(u(de+31)>>3) & 536870908
	if bu == 0 {
		goto Q
	}
	df = *I(p.Add(a, v(u(bt))+308))
	base.MemoryFill(m, df, i(0), bu)
Q:
	bv = br + 1
	az = *I(p.Add(a, v(u(l0))+4))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 68, 4)))
	if u(bv) < u(dg) {
		br = bv
		bs = az
		ay = ay + 4
		goto P
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 532, 4)))
	aA = dh
O:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 4294967636
	di = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 300, 4)))
	gX = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+56)) = gX
	dk = m.T0[dj].(func(*base.Module, i, i, i, i) i)(m, aA, c+56, 2, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto r
	}
	dm = *I(p.Add(a, v(u(l0))+4))
	aB = dm
q:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 76, 4)))
	C = *I(p.Add(a, v(u(l0))+4))
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 398, 1))))
	if dn != 1 {
		goto R
	}
	do = *I(p.Add(a, v(u(C))+68))
	if aC == do {
		a1 = 0
		goto s
	}
	dp = i(*B(p.Add(a, v(u(l0))+43)))
	if dp != 1 {
		goto S
	}
	dq = *I(p.Add(a, v(u(C))+176))
	gY = *J(p.Add(a, base.MemoryEA(m, v(u(dq+aC*176)), 168, 8)))
	a1 = gY
s:
	*J(p.Add(a, v(u(C))+120)) = a1
R:
	g = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8)))
	if cw == 0 {
		goto T
	}
	Z = *I(p.Add(a, v(u(g))+4))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 1024, 4)))
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(dr)), 97, 1))))
	if ds != 0 {
		goto U
	}
	bw = 8988
V:
	dt = *I(p.Add(a, v(u(g))+16))
	cv = Z + i(k[10])
	aD = dt + Y<<2
	r = Y
	a2 = ap
	ar = d(1)
	as = d(0)
W:
	E = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if aa != 0 {
		goto X
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 180, 4)))
	by = *I(p.Add(a, v(u(E))+24))
	if by == 0 {
		cG = as
		goto Y
	}
	du = *I(p.Add(a, v(u(E))+76))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bx+du*176)), 40, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 8, 4)))
	if by == dx {
		goto Z
	}
	cF = base.F64_add(as, ar)
aa:
	cG = cF
Y:
	bz = r * 176
	if bz == 0 {
		goto ab
	}
	dy = *I(p.Add(a, v(u(E))+176))
	base.MemoryCopy(m, dy, bx, bz)
ab:
	aE = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 200, 8))) = base.I64_trunc_sat_f64_u(ar)
	*D(p.Add(a, v(u(aE))+192)) = base.F64_add(cG, d(-0.001))
	w = aE
t:
	*J(p.Add(a, v(u(g))+120)) = y
	eI = 1
	*B(p.Add(a, v(u(l0))+43)) = b(eI)
	aP = 0
	eJ = *I(p.Add(a, v(u(l0))+24))
	if eJ != 0 {
		x = aP
		goto h
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 104, 4)))
	eL = *I(p.Add(a, v(u(bW))+100))
	if eK == eL {
		x = aP
		goto h
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 76, 4)))
	if bX == eM {
		x = aP
		goto h
	}
	bY = *I(p.Add(a, u(l0)))
	O = bY + i(k[10])
	H = bY + 6936
	K = c + 120
	cB = 0
	L = w
	ai = bX
	z = cB
	P = cB
ac:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 176, 4)))
	o = ai + -1
	l = aj + o*176
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(eN)), 48, 8)))
	if a4&z != 0 {
		ao = L
		a5 = a4
		a6 = z
		goto u
	}
	b0 = 0
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	switch eO {
	case 0:
		ao = L
		a5 = a4
		a6 = z
		goto u
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	default:
		aX = L
		aY = b0
	}
ai:
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 176, 4)))
	an = gq + aY*176 + 40
	aZ = b0
	cC = z
aj:
	if aZ == 0 {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an+20)), 0, 4))) = 0
ak:
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	gs = *I(p.Add(a, base.MemoryEA(m, v(u(gr)), 4, 4)))
	hj = *J(p.Add(a, base.MemoryEA(m, v(u(gs)), 48, 8)))
	cD = hj | cC
	cr = aZ + 1
	if u(aY+cr) <= u(o) {
		an = an + 176
		aZ = cr
		cC = cD
		goto aj
	}
	cs = aX
	cE = cD
al:
	gt = *I(p.Add(a, v(u(l))+40))
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(gt)), 4, 4)))
	hk = *J(p.Add(a, base.MemoryEA(m, v(u(gu)), 48, 8)))
	ao = cs
	a5 = hk
	a6 = cE
u:
	gv = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 76, 4)))
	if o != gv {
		L = ao
		ai = o
		z = a6
		P = a5 | P
		goto ac
	}
	x = 0
h:
	*J(p.Add(a, v(u(g))+120)) = y
	gw = i(*B(p.Add(a, v(u(c))+64)))
	if gw&1 == 0 {
		goto am
	}
	gx = *I(p.Add(a, v(u(c))+68))
	gy = *I(p.Add(a, v(u(c))+72))
	gz = i(*B(p.Add(a, v(u(c))+66)))
	gA = i(*B(p.Add(a, v(u(c))+65)))
	if gA != 0 {
		goto an
	}
	ct = 2
ao:
	gB = i(*S(p.Add(a, base.MemoryEA(m, v(u(ct)), 10214465, 1))))
	Fn20663(m, gx, gy, gz, gB)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto ap
	}
am:
	gL = i(*B(p.Add(a, v(u(c))+80)))
	if gL&1 == 0 {
		a0 = x
		goto n
	}
	gM = *I(p.Add(a, v(u(c))+84))
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	gO = i(*B(p.Add(a, v(u(c))+82)))
	gP = i(*B(p.Add(a, v(u(c))+81)))
	if gP != 0 {
		goto aq
	}
	cu = 2
ar:
	gQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(cu)), 10214465, 1))))
	Fn20663(m, gM, gN, gO, gQ)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto as
	}
	a0 = x
	goto n
M:
	if cw == 0 {
		goto at
	}
	Fn26296(m, av, au)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto d
	}
au:
	aw = *I(p.Add(a, v(u(l0))+4))
	gV = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 96, 8)))
	gW = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 104, 8)))
	X = aw
	ap = gV & (gW ^ -1)
	goto N
d:
	return 0
at:
	Fn26297(m, av, au)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto d
	}
	goto au
i:
	gI = i(m.ExcTag)
	hn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gJ = Fn10058(m, c+80)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto d
	}
	{
		m.ExcTag = u(gI)
		m.ExcVals[0] = v(hn)
		m.ExcPending = 1
	}
	goto d
r:
	gF = i(m.ExcTag)
	hm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gG = Fn10058(m, c+64)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto i
	}
	{
		m.ExcTag = u(gF)
		m.ExcVals[0] = v(hm)
		m.ExcPending = 1
	}
	goto i
S:
	gZ = *J(p.Add(a, v(u(l0))+32))
	g0 = Fn25666(m, C, gZ^-1, aC)
	a = m.M
	a1 = g0
	goto s
a:
	gE = i(m.ExcTag)
	hl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = y
	{
		m.ExcTag = u(gE)
		m.ExcVals[0] = v(hl)
		m.ExcPending = 1
	}
	goto r
T:
	n = Y
	aG = g
	a3 = ap
	aH = Y<<2 + 4
	aI = base.I32_wrap_i64(base.I64_popcnt(ap))
av:
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 200, 8))) = -1
	*J(p.Add(a, v(u(aG))+192)) = 9218868437227405311
	ej = 0
	*B(p.Add(a, v(u(l0))+42)) = b(ej)
	ek = *I(p.Add(a, v(u(l0))+8))
	el = Fn26301(m, l0, a3, n, ek)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto v
	}
	if el != 0 {
		goto aw
	}
	G = *I(p.Add(a, v(u(l0))+4))
	hv = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 192, 8)))
	if base.F64_ge(hv, d(1.7976931348623157e+308)) == 0 {
		goto ax
	}
	*I(p.Add(a, u(c))) = 1097967
	Fn52178(m, 1815, 0, c)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto v
	}
aw:
	*J(p.Add(a, v(u(g))+120)) = y
	x = 1
	goto h
U:
	bw = 9000
	goto V
X:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = 0
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	if bA == 0 {
		goto g
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	if dA == 0 {
		goto g
	}
	Fn20658(m, c+96, Z+6936, 1, 0, 128)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto j
	}
	bB = *I(p.Add(a, u(cv)))
	if bB == 0 {
		goto g
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	if dC == 0 {
		goto g
	}
	dD = *I(p.Add(a, v(u(l0))+4))
	g1 = *J(p.Add(a, v(u(l0))+32))
	Fn26299(m, dD, r, g1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto c
	}
	dF = i(*B(p.Add(a, v(u(c))+96)))
	if dF&1 == 0 {
		goto g
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	dH = Fn20670(m, c+96, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto c
	}
g:
	e = dz + r*176
	Fn26291(m, l0, aa, a2, r, 0, ar, e)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto c
	}
	if r != 0 {
		goto ay
	}
	ho = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	hp = *D(p.Add(a, u(e)))
	cH = ho
	a7 = hp
az:
	hw = *F(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = base.F64_mul(a7, base.F64_promote_f32(hw))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(Z+bw)), 8, 4)))
	hu = *D(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = base.F64_add(cH, base.F64_mul(a7, hu))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = 0
	bC = 0
	*I(p.Add(a, v(u(e))+60)) = bC
	cI = *D(p.Add(a, v(u(e))+32))
	cJ = *D(p.Add(a, v(u(e))+24))
	dL = i(*B(p.Add(a, v(u(c))+96)))
	if dL&1 == bC {
		goto k
	}
	hx = *F(p.Add(a, v(u(e))+16))
	*D(p.Add(a, v(u(c))+48)) = base.F64_promote_f32(base.F32_mul(hx, f(100)))
	dM = Fn9423(m, c+112, 14, 356818, c+48)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto c
	}
	dO = *I(p.Add(a, v(u(c))+100))
	bD = 0
	Fn20661(m, dO, 96393, c+112, dM, bD, bD)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto c
	}
	dQ = i(*B(p.Add(a, v(u(c))+96)))
	if dQ&1 == 0 {
		goto k
	}
	*D(p.Add(a, v(u(c))+32)) = cJ
	dR = Fn9423(m, c+112, 14, 356818, c+32)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto c
	}
	dT = *I(p.Add(a, v(u(c))+100))
	bE = 0
	Fn20661(m, dT, 296485, c+112, dR, bE, bE)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto c
	}
	dV = i(*B(p.Add(a, v(u(c))+96)))
	if dV&1 == 0 {
		goto k
	}
	*D(p.Add(a, v(u(c))+16)) = cI
	dW = Fn9423(m, c+112, 14, 356818, c+16)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto c
	}
	dY = *I(p.Add(a, v(u(c))+100))
	bF = 0
	Fn20661(m, dY, 296471, c+112, dW, bF, bF)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto c
	}
k:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	g4 = *J(p.Add(a, base.MemoryEA(m, v(u(d4)), 48, 8)))
	bG = 1
	ab = r + bG
	ac = *I(p.Add(a, v(u(l0))+4))
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 398, 1))))
	if d5 != bG {
		goto e
	}
	d6 = *I(p.Add(a, v(u(ac))+68))
	if ab != d6 {
		goto aA
	}
	*J(p.Add(a, v(u(ac))+120)) = 0
aB:
	eb = i(*B(p.Add(a, v(u(c))+96)))
	if eb&1 == 0 {
		goto aC
	}
	ec = *I(p.Add(a, v(u(c))+100))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	ee = i(*B(p.Add(a, v(u(c))+98)))
	ef = i(*B(p.Add(a, v(u(c))+97)))
	if ef != 0 {
		goto aD
	}
	bI = 2
aE:
	eg = i(*S(p.Add(a, base.MemoryEA(m, v(u(bI)), 10214465, 1))))
	Fn20663(m, ec, ed, ee, eg)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto aF
	}
aC:
	aD = aD + 4
	r = ab
	a2 = a2 & (g4 ^ -1)
	ar = cJ
	as = cI
	goto W
Z:
	cF = as
	goto aa
j:
	d3 = i(m.ExcTag)
	g3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = y
	{
		m.ExcTag = u(d3)
		m.ExcVals[0] = v(g3)
		m.ExcPending = 1
	}
	goto a
c:
	d0 = i(m.ExcTag)
	g2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d1 = Fn10058(m, c+96)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto j
	}
	{
		m.ExcTag = u(d0)
		m.ExcVals[0] = v(g2)
		m.ExcPending = 1
	}
	goto j
ay:
	hq = *D(p.Add(a, base.MemoryEA(m, v(u(e+-144)), 0, 8)))
	hr = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	hs = *D(p.Add(a, base.MemoryEA(m, v(u(e+-152)), 0, 8)))
	ht = *D(p.Add(a, u(e)))
	cH = base.F64_add(hq, hr)
	a7 = base.F64_mul(hs, ht)
	goto az
e:
	goto aB
aA:
	d7 = i(*B(p.Add(a, v(u(l0))+43)))
	if d7 != 0 {
		goto aG
	}
	d8 = *I(p.Add(a, v(u(ac))+16))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(d8+ab<<2+-4)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 4, 4)))
	if aF == 0 {
		goto e
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 144, 4)))
	if bH == 0 {
		goto e
	}
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 172, 4)))
	if ea != 0 {
		goto e
	}
	g5 = *J(p.Add(a, base.MemoryEA(m, v(u(bH)), 128, 8)))
	if g5 == 0 {
		goto e
	}
aG:
	Fn26298(m, l0, ab)
	a = m.M
	goto e
aF:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	bI = 3
	goto aE
ax:
	ep = *I(p.Add(a, v(u(l0))+8))
	if u(aI) <= u(ep) {
		w = G
		goto t
	}
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if eq&1 != 0 {
		w = G
		goto t
	}
	er = *I(p.Add(a, v(u(G))+176))
	bJ = n * 176
	aJ = er + bJ
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 40, 4)))
	base.MemoryCopy(m, c+112, aJ+44, i(132))
	es = *I(p.Add(a, v(u(G))+180))
	aK = es + bJ
	base.MemoryCopy(m, aK, aJ, i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 40, 4))) = s
	base.MemoryCopy(m, aK+44, c+112, i(132))
	cx = *J(p.Add(a, v(u(l0))+16))
	g7 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 120, 8)))
	if cx&(g7^-1) != 0 {
		goto l
	}
	et = *I(p.Add(a, v(u(s))+4))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 524, 4)))
	bL = *I(p.Add(a, v(u(l0))+24))
	if bK == bL {
		goto l
	}
	ad = bK
	aq = cx
aH:
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 1060, 4)))
	if eu == 0 {
		cA = aq
		goto aI
	}
	ae = *I(p.Add(a, v(u(ad))+520))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 60, 4)))
	bM = ev + 1
	*I(p.Add(a, v(u(ae))+60)) = bM
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 64, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cy | aq
	ew = *I(p.Add(a, v(u(ae))+56))
	if ew != bM {
		goto l
	}
	cz = aq & (cy ^ -1)
	*J(p.Add(a, v(u(l0))+16)) = cz
	cA = cz
aI:
	bN = *I(p.Add(a, v(u(ad))+524))
	if bN != bL {
		ad = bN
		aq = cA
		goto aH
	}
l:
	ex = *I(p.Add(a, v(u(l0))+4))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 16, 4)))
	bP = n << 2
	aL = bO + bP
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if bQ == 0 {
		af = n
		goto m
	}
	if s == bQ {
		af = n
		goto m
	}
	aM = bO + aH
	bR = n
aJ:
	aN = bR + 1
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if bS == 0 {
		af = aN
		goto m
	}
	if s != bS {
		aM = aM + 4
		bR = aN
		goto aJ
	}
	af = aN
m:
	bT = (af - n) << 2
	if bT == 0 {
		goto aK
	}
	base.MemoryCopy(m, aL+4, aL, bT)
aK:
	ey = *I(p.Add(a, v(u(l0))+4))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ez+bP)), 0, 4))) = s
	eA = *I(p.Add(a, v(u(s))+4))
	g8 = *J(p.Add(a, base.MemoryEA(m, v(u(eA)), 48, 8)))
	bU = 1
	ag = n + bU
	ah = *I(p.Add(a, v(u(l0))+4))
	eB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 398, 1))))
	if eB != bU {
		goto f
	}
	eC = *I(p.Add(a, v(u(ah))+68))
	if ag != eC {
		goto aL
	}
	*J(p.Add(a, v(u(ah))+120)) = 0
aM:
	eH = *I(p.Add(a, v(u(l0))+4))
	n = ag
	aG = eH
	a3 = a3 & (g8 ^ -1)
	aH = aH + 4
	aI = aI + -1
	goto av
v:
	eo = i(m.ExcTag)
	g6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = y
	{
		m.ExcTag = u(eo)
		m.ExcVals[0] = v(g6)
		m.ExcPending = 1
	}
	goto a
f:
	goto aM
aL:
	eD = i(*B(p.Add(a, v(u(l0))+43)))
	if eD != 0 {
		goto aN
	}
	eE = *I(p.Add(a, v(u(ah))+16))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE+ag<<2+-4)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 4, 4)))
	if aO == 0 {
		goto f
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 144, 4)))
	if bV == 0 {
		goto f
	}
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 172, 4)))
	if eG != 0 {
		goto f
	}
	g9 = *J(p.Add(a, base.MemoryEA(m, v(u(bV)), 128, 8)))
	if g9 == 0 {
		goto f
	}
aN:
	Fn26298(m, l0, ag)
	a = m.M
	goto f
b:
	cq = *I(p.Add(a, v(u(l0))+4))
	if u(o) < u(h) {
		cs = cq
		cE = z
		goto al
	}
	aX = cq
	aY = h
	goto ai
aO:
	gh = i(*B(p.Add(a, v(u(c))+112)))
	if gh&1 == 0 {
		h = aQ
		goto b
	}
	gi = *I(p.Add(a, v(u(c))+116))
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	gk = i(*B(p.Add(a, v(u(c))+114)))
	gl = i(*B(p.Add(a, v(u(c))+113)))
	if gl != 0 {
		goto aP
	}
	cp = 2
aQ:
	gm = i(*S(p.Add(a, base.MemoryEA(m, v(u(cp)), 10214465, 1))))
	Fn20663(m, gi, gj, gk, gm)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto aR
	}
	h = aQ
	goto b
aS:
	f9 = i(*B(p.Add(a, v(u(c))+112)))
	if f9&1 == 0 {
		h = aV
		goto b
	}
	ga = *I(p.Add(a, v(u(c))+116))
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	gc = i(*B(p.Add(a, v(u(c))+114)))
	gd = i(*B(p.Add(a, v(u(c))+113)))
	if gd != 0 {
		goto aT
	}
	co = 2
aU:
	ge = i(*S(p.Add(a, base.MemoryEA(m, v(u(co)), 10214465, 1))))
	Fn20663(m, ga, gb, gc, ge)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto aV
	}
	h = aV
	goto b
aW:
	fW = *I(p.Add(a, v(u(l))+40))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(fW)), 116, 4)))
	fX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 60, 1))))
	if fX != 1 {
		goto w
	}
	fY = *I(p.Add(a, v(u(cl))+56))
	if fY == 0 {
		goto w
	}
	*I(p.Add(a, v(u(l))+60)) = 0
aX:
	f1 = i(*B(p.Add(a, v(u(c))+112)))
	if f1&1 == 0 {
		h = N
		goto b
	}
	f2 = *I(p.Add(a, v(u(c))+116))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	f4 = i(*B(p.Add(a, v(u(c))+114)))
	f5 = i(*B(p.Add(a, v(u(c))+113)))
	if f5 != 0 {
		goto aY
	}
	cn = 2
aZ:
	f6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(cn)), 10214465, 1))))
	Fn20663(m, f2, f3, f4, f6)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a0
	}
	h = N
	goto b
a1:
	fK = *I(p.Add(a, v(u(l0))+4))
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(fK)), 176, 4)))
	aW = fL + al*176
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 60, 4))) = 2
	fM = *I(p.Add(a, v(u(aW))+40))
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(fM)), 116, 4)))
	hh = *J(p.Add(a, base.MemoryEA(m, v(u(fN)), 64, 8)))
	hi = base.I64_popcnt(hh)
	*U(p.Add(a, base.MemoryEA(m, v(u(aW)), 64, 4))) = u(hi)
	fO = i(*B(p.Add(a, v(u(c))+112)))
	if fO&1 == 0 {
		h = al
		goto b
	}
	fP = *I(p.Add(a, v(u(c))+116))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	fR = i(*B(p.Add(a, v(u(c))+114)))
	fS = i(*B(p.Add(a, v(u(c))+113)))
	if fS != 0 {
		goto a2
	}
	ck = 2
a3:
	fT = i(*S(p.Add(a, base.MemoryEA(m, v(u(ck)), 10214465, 1))))
	Fn20663(m, fP, fQ, fR, fT)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a4
	}
	h = al
	goto b
ad:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 136, 4)))
	cg = aj + am*176
	*I(p.Add(a, base.MemoryEA(m, v(u(cg)), 64, 4))) = ai - am
	*I(p.Add(a, v(u(cg))+60)) = 1
	ch = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = ch
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if ci == ch {
		goto x
	}
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	if fv == 0 {
		goto x
	}
	Fn20658(m, c+112, H, 1, 0, 128)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
x:
	fx = Fn14572(m, c+112, 25900, 57571)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a5
	}
	fC = i(*B(p.Add(a, v(u(c))+112)))
	if fC&1 == 0 {
		h = am
		goto b
	}
	fD = *I(p.Add(a, v(u(c))+116))
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	fF = i(*B(p.Add(a, v(u(c))+114)))
	fG = i(*B(p.Add(a, v(u(c))+113)))
	if fG != 0 {
		goto a6
	}
	cj = 2
a7:
	fH = i(*S(p.Add(a, base.MemoryEA(m, v(u(cj)), 10214465, 1))))
	Fn20663(m, fD, fE, fF, fH)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a8
	}
	h = am
	goto b
ae:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 4)))
	ce = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = ce
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if cf == ce {
		goto y
	}
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	if fm == 0 {
		goto y
	}
	Fn20658(m, c+112, H, 1, 0, 128)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
y:
	fo = Fn14572(m, c+112, 25900, 297878)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto z
	}
	fq = Fn26304(m, l0, al, o, P, 1, c+96, c+248)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto z
	}
	goto a1
af:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	cc = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = cc
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if cd == cc {
		goto A
	}
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if fd == 0 {
		goto A
	}
	Fn20658(m, c+112, H, 1, 0, 128)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
A:
	ff = Fn14572(m, c+112, 25900, 336728)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto B
	}
	fh = Fn26304(m, l0, N, o, P, 0, c+96, c+248)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto B
	}
	goto aW
ah:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 152, 4)))
	aS = 176
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(aj+aR*aS)), 40, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e0)), 116, 4)))
	hc = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 64, 8)))
	aU = base.I32_wrap_i64(base.I64_popcnt(hc))
	aV = aR - aU + 1
	b7 = aV * aS
	b8 = aU * aS
	if b8 == 0 {
		goto a9
	}
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 520, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 160, 4)))
	base.MemoryCopy(m, aj+b7, e2, b8)
a9:
	e3 = *I(p.Add(a, v(u(l0))+4))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 176, 4)))
	b9 = e4 + b7
	*I(p.Add(a, base.MemoryEA(m, v(u(b9)), 64, 4))) = aU
	*I(p.Add(a, v(u(b9))+60)) = 5
	ca = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = ca
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if cb == ca {
		goto C
	}
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	if e5 == 0 {
		goto C
	}
	Fn20658(m, c+112, H, 1, 0, 128)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
C:
	e7 = Fn14572(m, c+112, 25900, 297862)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto D
	}
	Fn26303(m, l0, aR, o, P, aT, c+96, c+248)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto D
	}
	goto aS
ag:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 116, 4)))
	ha = *J(p.Add(a, base.MemoryEA(m, v(u(b1)), 64, 8)))
	ak = base.I32_wrap_i64(base.I64_popcnt(ha))
	b2 = ak * 176
	if b2 == 0 {
		goto ba
	}
	b3 = 176
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 520, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 160, 4)))
	base.MemoryCopy(m, l+(0-ak)*b3+b3, eQ, b2)
ba:
	eR = *I(p.Add(a, v(u(l0))+4))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 176, 4)))
	aQ = o - ak + 1
	b4 = eS + aQ*176
	*I(p.Add(a, base.MemoryEA(m, v(u(b4)), 64, 4))) = ak
	*I(p.Add(a, v(u(b4))+60)) = 4
	b5 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = b5
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if b6 == b5 {
		goto E
	}
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	if eT == 0 {
		goto E
	}
	Fn20658(m, c+112, H, 1, 0, 128)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
E:
	eV = Fn14572(m, c+112, 25900, 240679)
	a = m.M
	eW = m.ExcPending
	if eW == 0 {
		goto aO
	}
	eX = i(m.ExcTag)
	hb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eY = Fn10058(m, c+112)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(eX)
		m.ExcVals[0] = v(hb)
		m.ExcPending = 1
	}
	goto a
D:
	fa = i(m.ExcTag)
	hd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fb = Fn10058(m, c+112)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	{
		m.ExcTag = u(fa)
		m.ExcVals[0] = v(hd)
		m.ExcPending = 1
	}
	goto a
B:
	fj = i(m.ExcTag)
	he = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fk = Fn10058(m, c+112)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	{
		m.ExcTag = u(fj)
		m.ExcVals[0] = v(he)
		m.ExcPending = 1
	}
	goto a
z:
	fs = i(m.ExcTag)
	hf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ft = Fn10058(m, c+112)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	{
		m.ExcTag = u(fs)
		m.ExcVals[0] = v(hf)
		m.ExcPending = 1
	}
	goto a
a5:
	fz = i(m.ExcTag)
	hg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fA = Fn10058(m, c+112)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	{
		m.ExcTag = u(fz)
		m.ExcVals[0] = v(hg)
		m.ExcPending = 1
	}
	goto a
a8:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	cj = 3
	goto a7
a4:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	ck = 3
	goto a3
w:
	fZ = *I(p.Add(a, v(u(l0))+4))
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(fZ)), 176, 4)))
	cm = f0 + N*176
	*I(p.Add(a, base.MemoryEA(m, v(u(cm)), 64, 4))) = ai - N
	*I(p.Add(a, v(u(cm))+60)) = 3
	goto aX
a0:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	cn = 3
	goto aZ
aV:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	co = 3
	goto aU
aR:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	cp = 3
	goto aQ
ap:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ct = 3
	goto ao
as:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cu = 3
	goto ar
}
func Fn35238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, c, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, G, g, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, k i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, l, be, bf, bg, bh, bi, bj, bk, bl, n, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, H, o, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, q, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, r, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var s, cm, cn, co, cp, t, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz i
	var cA, cB, cC, cD, cE, cF, cG, cH, K, e, cI, cJ, cK, cL, cM, w i
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 i
	var c3, c4, c5, c6, x, c7, c8, c9, da, db, dc, dd, de, df, dg, dh i
	var di, dj, dk, dl, dm, dn, do, dp, dq, y, dr, ds, dt, du, dv, dw i
	var dx, dy, z, dz, dA, dB, dC, dD, dE, dF, dG, dH, L, f, dI, dJ i
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, A, dT, dU, dV, dW, dX, dY i
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, B, ed i
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et i
	var eu, ev, ew, ex, ey, C, ez, eA, eB, eC, E, eD, eE, eF, eG, F i
	var eH, eI, eJ, eK, eL, b, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, e2 i
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi j
	var fj j
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac d
	ad = m.G0
	c = ad - 48
	m.G0 = c
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	switch ag {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	F = Fn9036(m, 20)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn29284(m, F, l1, l2)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto g
	}
	Fn9040(m, F, 10755152, 16196)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9040(m, h, 10755152, 16196)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9040(m, k, 10755152, 16196)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9040(m, l, 10755152, 16196)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn9040(m, n, 10755152, 16196)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9040(m, q, 10755152, 16196)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn9040(m, r, 10755152, 16196)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9040(m, s, 10755152, 16196)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9040(m, t, 10755152, 16196)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn9040(m, w, 10755152, 16196)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn9040(m, x, 10755152, 16196)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn9040(m, y, 10755152, 16196)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn9040(m, z, 10755152, 16196)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn9040(m, A, 10755152, 16196)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn9040(m, B, 10755152, 16196)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn9040(m, C, 10755152, 16196)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn9040(m, E, 10755152, 16196)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 48
	return b
x:
	eL = Fn29294(m, l1, l2)
	a = m.M
	b = eL ^ 1 ^ 1
	goto b
f:
	cu = *I(p.Add(a, u(l1)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 12, 4)))
	cw = m.T0[cv].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	switch cw + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	default:
	}
	E = Fn9036(m, 20)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn29284(m, E, l1, l2)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto F
	}
	goto w
e:
	ai = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	switch ak + -1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	default:
	}
	t = Fn9036(m, 20)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn29284(m, t, l1, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto N
	}
	goto o
a:
	return 0
O:
	s = Fn9036(m, 20)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn29284(m, s, l1, l2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto P
	}
	goto n
Q:
	ck = Fn35270(m, l1, l2)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	b = ck ^ 1
	goto b
R:
	ci = Fn35269(m, l1, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	b = ci ^ 1
	goto b
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10845168
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = T
	U = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = U
	*D(p.Add(a, v(u(c))+24)) = T
	*D(p.Add(a, v(u(c))+16)) = U
	cg = Fn36064(m, c+8, l1, l2)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	b = cg ^ 1
	goto b
c:
	ce = Fn35268(m, l0, l1, l2)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	b = ce
	goto b
L:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 12, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, l2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	switch b6 + -1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto S
	case 4:
		goto R
	case 5:
		goto Q
	case 6:
		goto c
	default:
		goto O
	}
K:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 12, 4)))
	bM = m.T0[bL].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	switch bM + -1 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto c
	default:
	}
	r = Fn9036(m, 20)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn29284(m, r, l1, l2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto ac
	}
	goto m
J:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 12, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	switch bs + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto c
	default:
	}
	q = Fn9036(m, 20)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn29284(m, q, l1, l2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto aj
	}
	goto l
M:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 12, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	switch bk + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto c
	default:
	}
	n = Fn9036(m, 20)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn29284(m, n, l1, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto ak
	}
	goto k
I:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	switch a0 + -1 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto c
	default:
	}
	l = Fn9036(m, 20)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn29284(m, l, l1, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto ar
	}
	goto j
H:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch aG + -1 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto c
	default:
	}
	k = Fn9036(m, 20)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn29284(m, k, l1, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto ay
	}
	goto i
G:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	switch ao + -1 {
	case 0:
		goto x
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	case 5:
		goto aD
	case 6:
		goto c
	default:
	}
	h = Fn9036(m, 20)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn29284(m, h, l1, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto aE
	}
	goto h
aD:
	ay = Fn35243(m, l1, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b = ay
	goto b
aC:
	aw = Fn35242(m, l1, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	b = aw
	goto b
aB:
	au = m.G0
	G = 16
	g = au - G
	m.G0 = g
	av = Fn35321(m, l2, l1, g+15)
	a = m.M
	m.G0 = g + G
	b = av ^ 1
	goto b
aA:
	as = Fn35240(m, l1, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = as
	goto b
az:
	aq = Fn35239(m, l1, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b = aq
	goto b
aE:
	aC = i(m.ExcTag)
	e3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(e3)
		m.ExcPending = 1
	}
	goto a
ax:
	aS = Fn35249(m, l1, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b = aS ^ 1
	goto b
aw:
	aQ = Fn35248(m, l1, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = aQ ^ 1
	goto b
av:
	aO = Fn35247(m, l1, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b = aO ^ 1
	goto b
au:
	aM = Fn35246(m, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b = aM ^ 1
	goto b
at:
	aK = Fn35245(m, l1, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b = aK ^ 1
	goto b
as:
	aI = Fn35244(m, l1, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b = aI ^ 1
	goto b
ay:
	aW = i(m.ExcTag)
	e4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, k)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(e4)
		m.ExcPending = 1
	}
	goto a
aq:
	bc = Fn35254(m, l1, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b = bc ^ 1
	goto b
ap:
	ba = Fn35253(m, l1, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b = ba ^ 1
	goto b
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10845168
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = N
	O = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = O
	*D(p.Add(a, v(u(c))+24)) = N
	*D(p.Add(a, v(u(c))+16)) = O
	a8 = Fn36064(m, c+8, l1, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b = a8 ^ 1
	goto b
an:
	a6 = Fn35252(m, l1, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b = a6 ^ 1
	goto b
am:
	a4 = Fn35251(m, l1, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = a4 ^ 1
	goto b
al:
	a2 = Fn35250(m, l1, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b = a2 ^ 1
	goto b
ar:
	bg = i(m.ExcTag)
	e5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, l)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(e5)
		m.ExcPending = 1
	}
	goto a
ak:
	bo = i(m.ExcTag)
	e6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, n)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(e6)
		m.ExcPending = 1
	}
	goto a
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10845168
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = R
	S = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = S
	*D(p.Add(a, v(u(c))+24)) = R
	*D(p.Add(a, v(u(c))+16)) = S
	bE = Fn36064(m, c+8, l1, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	b = bE ^ 1
	goto b
ah:
	bC = Fn35258(m, l1, l2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	b = bC ^ 1
	goto b
ag:
	bA = Fn35257(m, l1, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b = bA ^ 1
	goto b
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10845168
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = P
	Q = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = Q
	*D(p.Add(a, v(u(c))+24)) = P
	*D(p.Add(a, v(u(c))+16)) = Q
	by = Fn36064(m, c+8, l1, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	b = by ^ 1
	goto b
ae:
	bw = Fn35256(m, l1, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	b = bw ^ 1
	goto b
ad:
	bu = m.G0
	H = 16
	o = bu - H
	m.G0 = o
	bv = Fn35321(m, l1, l2, o+15)
	a = m.M
	m.G0 = o + H
	b = bv ^ 1
	goto b
aj:
	bI = i(m.ExcTag)
	e7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(e7)
		m.ExcPending = 1
	}
	goto a
ab:
	bY = Fn35264(m, l1, l2)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b = bY ^ 1
	goto b
aa:
	bW = Fn35263(m, l1, l2)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	b = bW ^ 1
	goto b
Z:
	bU = Fn35262(m, l1, l2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b = bU ^ 1
	goto b
Y:
	bS = Fn35261(m, l1, l2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	b = bS ^ 1
	goto b
X:
	bQ = Fn35260(m, l1, l2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	b = bQ ^ 1
	goto b
W:
	bO = Fn35259(m, l1, l2)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	b = bO ^ 1
	goto b
ac:
	b2 = i(m.ExcTag)
	e8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, r)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(e8)
		m.ExcPending = 1
	}
	goto a
V:
	cc = Fn35267(m, l1, l2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	b = cc ^ 1
	goto b
U:
	ca = Fn35266(m, l1, l2)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	b = ca ^ 1
	goto b
T:
	b8 = Fn35265(m, l1, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	b = b8 ^ 1
	goto b
P:
	co = i(m.ExcTag)
	e9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, s)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(e9)
		m.ExcPending = 1
	}
	goto a
N:
	cs = i(m.ExcTag)
	fa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, t)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(fa)
		m.ExcPending = 1
	}
	goto a
aF:
	C = Fn9036(m, 20)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	Fn29284(m, C, l1, l2)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto aG
	}
	goto v
aH:
	ex = Fn35303(m, l1, l2, l0+40)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	b = ex ^ 1
	goto b
aI:
	ev = Fn35302(m, l1, l2, l0+40)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	b = ev ^ 1
	goto b
aJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10845168
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = ab
	ac = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = ac
	*D(p.Add(a, v(u(c))+24)) = ab
	*D(p.Add(a, v(u(c))+16)) = ac
	et = Fn36064(m, c+8, l1, l2)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b = et ^ 1
	goto b
d:
	er = Fn35301(m, l0, l1, l2)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	b = er
	goto b
D:
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 12, 4)))
	ej = m.T0[ei].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	switch ej + -1 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aJ
	case 4:
		goto aI
	case 5:
		goto aH
	case 6:
		goto d
	default:
		goto aF
	}
C:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 12, 4)))
	dZ = m.T0[dY].(func(*base.Module, i) i)(m, l2)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	switch dZ + -1 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	case 4:
		goto aR
	case 5:
		goto aS
	case 6:
		goto d
	default:
	}
	B = Fn9036(m, 20)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn29284(m, B, l1, l2)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto aT
	}
	goto u
B:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 12, 4)))
	dF = m.T0[dE].(func(*base.Module, i) i)(m, l2)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	switch dF + -1 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	case 5:
		goto aZ
	case 6:
		goto d
	default:
	}
	A = Fn9036(m, 20)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn29284(m, A, l1, l2)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a0
	}
	goto t
E:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 12, 4)))
	dx = m.T0[dw].(func(*base.Module, i) i)(m, l2)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	switch dx + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto d
	default:
	}
	z = Fn9036(m, 20)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn29284(m, z, l1, l2)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a1
	}
	goto s
A:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 12, 4)))
	dd = m.T0[dc].(func(*base.Module, i) i)(m, l2)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	switch dd + -1 {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
		goto a5
	case 4:
		goto a6
	case 5:
		goto a7
	case 6:
		goto d
	default:
	}
	y = Fn9036(m, 20)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn29284(m, y, l1, l2)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a8
	}
	goto r
z:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 12, 4)))
	cT = m.T0[cS].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	switch cT + -1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto d
	default:
	}
	x = Fn9036(m, 20)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn29284(m, x, l1, l2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto bf
	}
	goto q
y:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 12, 4)))
	cA = m.T0[cz].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	switch cA + -1 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2:
		goto bi
	case 3:
		goto bj
	case 4:
		goto bk
	case 5:
		goto bl
	case 6:
		goto d
	default:
	}
	w = Fn9036(m, 20)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn29284(m, w, l1, l2)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto bm
	}
	goto p
bl:
	cL = Fn35276(m, l1, l2, l0+24)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	b = cL
	goto b
bk:
	cJ = Fn35275(m, l1, l2, l0+24)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	b = cJ
	goto b
bj:
	cH = m.G0
	K = 16
	e = cH - K
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 4708583521799411664
	*J(p.Add(a, u(e))) = 4708606483430899712
	cI = Fn35721(m, l2, l1, e)
	a = m.M
	m.G0 = e + K
	b = cI ^ 1
	goto b
bi:
	cF = Fn35273(m, l1, l2, l0+24)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	b = cF
	goto b
bh:
	cD = Fn35272(m, l1, l2, l0+24)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	b = cD
	goto b
bg:
	cC = Fn29296(m, l1, l2)
	a = m.M
	b = cC ^ 1 ^ 1
	goto b
bm:
	cP = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, w)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	goto a
be:
	c5 = Fn35282(m, l1, l2, l0+40)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	b = c5 ^ 1
	goto b
bd:
	c3 = Fn35281(m, l1, l2, l0+40)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	b = c3 ^ 1
	goto b
bc:
	c1 = Fn35280(m, l1, l2, l0+24)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	b = c1 ^ 1
	goto b
bb:
	cZ = Fn35279(m, l1, l2, l0+40)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	b = cZ ^ 1
	goto b
ba:
	cX = Fn35278(m, l1, l2, l0+40)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	b = cX ^ 1
	goto b
a9:
	cV = Fn35277(m, l1, l2, l0+24)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	b = cV ^ 1
	goto b
bf:
	c9 = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, x)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	{
		m.ExcTag = u(c9)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	goto a
a7:
	dp = Fn35287(m, l1, l2, l0+40)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	b = dp ^ 1
	goto b
a6:
	dn = Fn35286(m, l1, l2, l0+40)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	b = dn ^ 1
	goto b
a5:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10845168
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = V
	W = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = W
	*D(p.Add(a, v(u(c))+24)) = V
	*D(p.Add(a, v(u(c))+16)) = W
	dl = Fn36064(m, c+8, l1, l2)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	b = dl ^ 1
	goto b
a4:
	dj = Fn35285(m, l1, l2, l0+40)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	b = dj ^ 1
	goto b
a3:
	dh = Fn35284(m, l1, l2, l0+40)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	b = dh ^ 1
	goto b
a2:
	df = Fn35283(m, l1, l2, l0+24)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	b = df ^ 1
	goto b
a8:
	dt = i(m.ExcTag)
	fd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, y)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	{
		m.ExcTag = u(dt)
		m.ExcVals[0] = v(fd)
		m.ExcPending = 1
	}
	goto a
a1:
	dB = i(m.ExcTag)
	fe = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, z)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	{
		m.ExcTag = u(dB)
		m.ExcVals[0] = v(fe)
		m.ExcPending = 1
	}
	goto a
aZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10845168
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = Z
	aa = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = aa
	*D(p.Add(a, v(u(c))+24)) = Z
	*D(p.Add(a, v(u(c))+16)) = aa
	dR = Fn36064(m, c+8, l1, l2)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b = dR ^ 1
	goto b
aY:
	dP = Fn35291(m, l1, l2, l0+24)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b = dP ^ 1
	goto b
aX:
	dN = Fn35290(m, l1, l2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b = dN ^ 1
	goto b
aW:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10845168
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = X
	Y = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = Y
	*D(p.Add(a, v(u(c))+24)) = X
	*D(p.Add(a, v(u(c))+16)) = Y
	dL = Fn36064(m, c+8, l1, l2)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	b = dL ^ 1
	goto b
aV:
	dJ = Fn35289(m, l1, l2, l0+24)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b = dJ ^ 1
	goto b
aU:
	dH = m.G0
	L = 16
	f = dH - L
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 4708583521799411664
	*J(p.Add(a, u(f))) = 4708606483430899712
	dI = Fn35721(m, l1, l2, f)
	a = m.M
	m.G0 = f + L
	b = dI ^ 1
	goto b
a0:
	dV = i(m.ExcTag)
	ff = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, A)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	{
		m.ExcTag = u(dV)
		m.ExcVals[0] = v(ff)
		m.ExcPending = 1
	}
	goto a
aS:
	eb = Fn35297(m, l1, l2, l0+40)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b = eb ^ 1
	goto b
aR:
	d9 = Fn35296(m, l1, l2, l0+40)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	b = d9 ^ 1
	goto b
aQ:
	d7 = Fn35295(m, l1, l2, l0+24)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	b = d7 ^ 1
	goto b
aP:
	d5 = Fn35294(m, l1, l2, l0+40)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b = d5 ^ 1
	goto b
aO:
	d3 = Fn35293(m, l1, l2, l0+40)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	b = d3 ^ 1
	goto b
aN:
	d1 = Fn35292(m, l1, l2, l0+24)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	b = d1 ^ 1
	goto b
aT:
	ef = i(m.ExcTag)
	fg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, B)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	{
		m.ExcTag = u(ef)
		m.ExcVals[0] = v(fg)
		m.ExcPending = 1
	}
	goto a
aM:
	ep = Fn35300(m, l1, l2, l0+40)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	b = ep ^ 1
	goto b
aL:
	en = Fn35299(m, l1, l2, l0+40)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b = en ^ 1
	goto b
aK:
	el = Fn35298(m, l1, l2, l0+24)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	b = el ^ 1
	goto b
aG:
	eB = i(m.ExcTag)
	fh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, C)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	{
		m.ExcTag = u(eB)
		m.ExcVals[0] = v(fh)
		m.ExcPending = 1
	}
	goto a
F:
	eF = i(m.ExcTag)
	fi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, E)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	{
		m.ExcTag = u(eF)
		m.ExcVals[0] = v(fi)
		m.ExcPending = 1
	}
	goto a
g:
	eJ = i(m.ExcTag)
	fj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, F)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	{
		m.ExcTag = u(eJ)
		m.ExcVals[0] = v(fj)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn36712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, bS, c, bT, aH, bU, bV, aI, bW, bX, bY, aJ, e, bZ, b0, b1 i
	var b2, b3, b4, aK, b5, aL, b6, b7, b8, b9, ca, cb, cc, aM, cd, aN i
	var ce, cf, cg, ch, ci, cj, aO, ck, aP, V, L, cl, cm, cn, co, cp i
	var cq, aQ, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE i
	var cF, cG, W, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, h, cS i
	var t, cT, aR, aS, cU, cV, aT, ao, cW, cX, cY, aU, cZ, c0, N, aV i
	var aW, c1, c2, k, F, c3, l, c4, G, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, ap, a5, c5, a6, c6, c7, w, c8, c9, da, db, dc, dd, de, df i
	var dg, X, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, f, ds, O i
	var dt, Y, du, a7, a8, dv, dw, a9, dx, dy, dz, dA, Z, dB, dC, ba i
	var bb, dD, dE, dF, dG, aa, dH, aq, dI, bc, ar, bd, dJ, dK, dL, ab i
	var be, bf, bg, as, bh, dM, at, bi, bj, dN, dO, dP, dQ, dR, dS, dT i
	var dU, dV, dW, ac, dX, dY, dZ, d0, d1, o, d2, q, d3, d4, d5, d6 i
	var d7, au, ad, d8, ae, d9, ea, bk, av, eb, ec, aw, ed, ee, ef, eg i
	var eh, ei, bl, ej, bm, ek, el, s, em, ax, en, eo, ep, eq, er, ay i
	var af, es, ag, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bn, eE i
	var bo, eF, eG, eH, P, eI, eJ, n, eK, az, eL, eM, eN, eO, eP, aA i
	var ah, eQ, ai, eR, bp, eS, eT, eU, eV, bq, eW, eX, eY, eZ, e0, e1 i
	var e2, e3, Q, e4, e5, e6, aB, aj, e7, e8, e9, z, fa, fb, fc, A i
	var C, fd, fe, ff, fg, fh, fi, fj, fk, aC, fl, fm, fn, fo, br, fp i
	var fq, fr, fs, ft, fu, fv, fw, g, fx, fy, fz, fA, fB, fC, fD, fE i
	var fF, fG, fH, fI, fJ, fK, fL, bs, fM, fN, fO, fP, fQ, fR, fS, fT i
	var fU, fV, fW, fX, fY, fZ, ak, x, bt, f0, f1, bu, f2, bv, f3, f4 i
	var H, f5, R, f6, bw, f7, r, f8, S, f9, bx, ga, by, T, gb, bz i
	var gc, E, K, U, gd, bA, ge i
	var gf, bB, gg, gh, gi, gj, gk, aD, gl, aE, gm, gn, gp, gq, gr, gs j
	var gt, gu, gv, gw, gx, gy, gz, bC, gA, gB, aF, gC, gD, gE, gF, al j
	var gG, gH, am, gI, gJ, an, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT j
	var gU, gV, gW, gX j
	var bD, gY, bE, gZ, bF, bG, g0, bH, g1, bI, aG, g2, bJ, bK, bL, g3 d
	var bM, bN, g4, bO, g5, bP, g6, bQ, g7, bR, g8 d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cw, cz, cK, cX, cZ, c6, c9, dk, dz, d0, eh, eu, ev, ew, eG, eU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eZ, e0, e2, e5, e6, e8, fb, fc, fe, fh, fi, fj, fl, fm, fn, fp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = fq, fr, ft, fv, fy, fA, fC, fE, fG, fI, fP, fY, f0, f3
	y = 0
	bS = m.G0
	c = bS - 400
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))) = b(y)
	*I(p.Add(a, v(u(c))+112)) = y
	*I(p.Add(a, v(u(c))+108)) = 15060140
	*J(p.Add(a, v(u(c))+100)) = 0
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 144, 4)))
	aI = m.T0[bV].(func(*base.Module, i, i) i)(m, aH, c+100)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		r = c
		goto c
	}
	if aI == 0 {
		goto F
	}
	bX = *I(p.Add(a, v(u(l0))+116))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(aJ)
	if aJ != 0 {
		E = c
		K = 0
		goto h
	}
	e = Fn36690(m, c+64, aI)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto G
	}
	if e != 0 {
		goto H
	}
	b0 = *I(p.Add(a, u(l0)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 664, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto I
	}
	*I(p.Add(a, u(c))) = b2
	Fn52178(m, 3037, 0, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto J
	}
	aK = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aK)
	if aK != 0 {
		aL = 0
		goto K
	}
	b5 = Fn9923(m, l0)
	a = m.M
	aL = b5
K:
	E = c
	K = aL
h:
	U = E + 100
	gd = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 1))))
	if gd != 1 {
		goto L
	}
	bA = 0
	*I(p.Add(a, v(u(U))+12)) = bA
	*B(p.Add(a, v(u(U))+16)) = b(bA)
	ge = *I(p.Add(a, u(U)))
	Fn9058(m, ge)
	a = m.M
	*J(p.Add(a, u(U))) = 0
L:
	m.G0 = E + 400
	return K
o:
	T = x + 44
	gb = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 1))))
	if gb != 1 {
		goto M
	}
	bz = 0
	*I(p.Add(a, v(u(T))+12)) = bz
	*B(p.Add(a, v(u(T))+16)) = b(bz)
	gc = *I(p.Add(a, u(T)))
	Fn9058(m, gc)
	a = m.M
	*J(p.Add(a, u(T))) = 0
M:
	E = x
	K = by
	goto h
c:
	f8 = i(m.ExcTag)
	gX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	S = r + 100
	f9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 1))))
	if f9 != 1 {
		goto N
	}
	bx = 0
	*I(p.Add(a, v(u(S))+12)) = bx
	*B(p.Add(a, v(u(S))+16)) = b(bx)
	ga = *I(p.Add(a, u(S)))
	Fn9058(m, ga)
	a = m.M
	*J(p.Add(a, u(S))) = 0
N:
	{
		m.ExcTag = u(f8)
		m.ExcVals[0] = v(gX)
		m.ExcPending = 1
	}
	return 0
p:
	by = ak
	goto o
k:
	f5 = i(m.ExcTag)
	gW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = H
	R = H + 44
	f6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 1))))
	if f6 != 1 {
		goto O
	}
	bw = 0
	*I(p.Add(a, v(u(R))+12)) = bw
	*B(p.Add(a, v(u(R))+16)) = b(bw)
	f7 = *I(p.Add(a, u(R)))
	Fn9058(m, f7)
	a = m.M
	*J(p.Add(a, u(R))) = 0
O:
	{
		m.ExcTag = u(f5)
		m.ExcVals[0] = v(gW)
		m.ExcPending = 1
	}
	r = H
	goto c
l:
	bt = i(*B(p.Add(a, v(u(l0))+106)))
	f0 = Fn23508(m, x+120)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		H = x
		goto k
	}
	*B(p.Add(a, v(u(l0))+106)) = b(bt)
	if bt != 1 {
		goto P
	}
	bu = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bu)
	if bu != 0 {
		bv = 0
		goto Q
	}
	f2 = Fn9923(m, l0)
	a = m.M
	bv = f2
Q:
	by = bv
	goto o
i:
	fX = i(m.ExcTag)
	gV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fY = Fn23508(m, c+120)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		H = c
		goto k
	}
	{
		m.ExcTag = u(fX)
		m.ExcVals[0] = v(gV)
		m.ExcPending = 1
	}
	H = c
	goto k
q:
	ak = l1
	x = c
	goto l
a:
	fO = i(m.ExcTag)
	gT = j(m.ExcVals[0])
	m.ExcPending = 0
	if fO == 0 {
		goto R
	}
	m.ExcPending = 1
	goto i
d:
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	*I(p.Add(a, v(u(c))+144)) = fK
	fL = i(*B(p.Add(a, v(u(l0))+106)))
	if fL != 0 {
		ak = l1
		x = c
		goto l
	}
	bs = Fn43033(m, L, c+120, c+44)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(bs)
	if bs != 0 {
		ak = l1
		x = c
		goto l
	}
	fN = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, u(L))) = fN
	Fn36989(m, l0+164, L)
	a = m.M
	goto q
S:
	fI = Fn23508(m, c+320)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto d
T:
	fG = Fn23553(m, W)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto d
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fE = Fn23553(m, h)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto d
U:
	fC = Fn23689(m, X)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto d
t:
	fA = Fn23542(m, f)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto d
b:
	fx = i(m.ExcTag)
	gS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fy = Fn23542(m, g)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	{
		m.ExcTag = u(fx)
		m.ExcVals[0] = v(gS)
		m.ExcPending = 1
	}
	goto a
u:
	fv = Fn36737(m, c+120, f)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		g = f
		goto b
	}
	goto t
V:
	ft = Fn23623(m, ac)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		g = y
		goto b
	}
	goto d
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 4))) = 10887972
	fp = Fn36732(m, c+336)
	a = m.M
	fq = Fn36733(m, c+324)
	a = m.M
	fr = Fn23623(m, o)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		g = br
		goto b
	}
	goto d
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = 10888048
	fl = Fn36732(m, c+248)
	a = m.M
	fm = Fn36733(m, c+236)
	a = m.M
	fn = Fn23689(m, s)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		g = aC
		goto b
	}
	br = aC
	goto v
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4))) = 10888128
	fh = Fn36732(m, c+172)
	a = m.M
	fi = Fn36733(m, c+160)
	a = m.M
	fj = Fn23553(m, n)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		g = n
		goto b
	}
	aC = n
	goto w
y:
	fg = 1
	*B(p.Add(a, v(u(l0))+106)) = b(fg)
	goto x
f:
	fd = i(m.ExcTag)
	gR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fe = Fn23623(m, A)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		g = C
		goto b
	}
	{
		m.ExcTag = u(fd)
		m.ExcVals[0] = v(gR)
		m.ExcPending = 1
	}
	goto a
W:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 8, 4)))
	if 2 < u(bk+-4) {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 4))) = bk + -3
X:
	av = *I(p.Add(a, v(u(e))+8))
	eb = *I(p.Add(a, u(e)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 12, 4)))
	aw = m.T0[ec].(func(*base.Module, i) i)(m, e)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		z = q
		goto g
	}
	ee = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ee)
	*I(p.Add(a, v(u(c))+316)) = aw
	ef = m.G1
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ef+384)), 0, 4)))
	eh = Fn23498(m, eg, av, c+316, 7, 0, c+320)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		z = q
		goto g
	}
	gH = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*J(p.Add(a, v(u(o))+16)) = gH | 2199023255552
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	if bl == 0 {
		goto z
	}
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 16, 4)))
	if ej == 0 {
		goto z
	}
	bm = Fn23620(m, o)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto Y
	}
	if bm == 0 {
		goto Z
	}
	Fn36731(m, o, c+120)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto aa
	}
	br = q
	goto v
F:
	ea = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ea)
	E = c
	K = 0
	goto h
G:
	r = c
	goto c
H:
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if gf&496 == 112 {
		goto A
	}
	b6 = Fn23620(m, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto ab
	}
	if b6 != 0 {
		goto A
	}
	b8 = *I(p.Add(a, u(l0)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 664, 4)))
	ca = m.T0[b9].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto ac
	}
	*I(p.Add(a, v(u(c))+32)) = ca
	Fn52178(m, 3037, 0, c+32)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto ad
	}
	aM = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aM)
	if aM != 0 {
		aN = 0
		goto ae
	}
	cd = Fn9923(m, l0)
	a = m.M
	aN = cd
ae:
	E = c
	K = aN
	goto h
I:
	r = c
	goto c
J:
	r = c
	goto c
A:
	ce = *I(p.Add(a, u(l0)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 664, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto af
	}
	ci = Fn36710(m, e, cg)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto ag
	}
	if ci == 0 {
		goto ah
	}
	aO = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aO)
	if aO != 0 {
		aP = 0
		goto ai
	}
	ck = Fn9923(m, l0)
	a = m.M
	aP = ck
ai:
	E = c
	K = aP
	goto h
ab:
	r = c
	goto c
ac:
	r = c
	goto c
ad:
	r = c
	goto c
af:
	r = c
	goto c
ag:
	r = c
	goto c
ah:
	V = 0
	*B(p.Add(a, v(u(c))+60)) = b(V)
	*I(p.Add(a, v(u(c))+56)) = V
	*I(p.Add(a, v(u(c))+52)) = 15060140
	bB = 0
	*J(p.Add(a, v(u(c))+44)) = bB
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = V
	*J(p.Add(a, v(u(c))+124)) = bB
	*J(p.Add(a, v(u(c))+136)) = 2199023255579
	*I(p.Add(a, v(u(c))+120)) = 10277712
	L = l0 + 160
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, cl)
	a = m.M
	*I(p.Add(a, u(L))) = V
	cm = *I(p.Add(a, u(e)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 8, 4)))
	co = m.T0[cn].(func(*base.Module, i) i)(m, e)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto aj
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 8, 4)))
	switch cq + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	default:
		goto d
	}
aj:
	goto a
aq:
	o = Fn36661(m, c+368, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+332)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+340)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 324, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 8))) = al
	*I(p.Add(a, v(u(c))+348)) = o
	*I(p.Add(a, v(u(c))+320)) = 10887972
	q = c + 324
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 8, 4)))
	d5 = m.T0[d4].(func(*base.Module, i) i)(m, o)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto ar
	}
	goto W
ap:
	dR = *I(p.Add(a, v(u(e))+8))
	dS = *I(p.Add(a, u(e)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 12, 4)))
	dU = m.T0[dT].(func(*base.Module, i) i)(m, e)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gE = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = gE
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	ac = Fn36730(m, c+320, dR, dU, c+232, dW)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn36731(m, ac, c+120)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto as
	}
	goto V
am:
	dm = *I(p.Add(a, v(u(e))+8))
	dn = *I(p.Add(a, u(e)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 12, 4)))
	dp = m.T0[do].(func(*base.Module, i) i)(m, e)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gy = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 8))) = gy
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	f = Fn23534(m, c+232, dm, dp, c+320, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	O = Fn36671(m, f)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto at
	}
	gz = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	bC = gz | 2199023255552
	*J(p.Add(a, v(u(O))+16)) = bC
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	if Y != 0 {
		goto au
	}
	a7 = -1
av:
	a8 = a7 + base.B2i32(Y == 0)
	if 1 < u(a8) {
		goto aw
	}
	if a8 != 0 {
		goto ax
	}
	*I(p.Add(a, v(u(c))+156)) = 10887952
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 8))) = 219043332242
	*I(p.Add(a, v(u(c))+324)) = 559400
	*I(p.Add(a, v(u(c))+320)) = 246186
	Fn36717(m, c+320)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto ay
	}
	goto r
ao:
	db = *I(p.Add(a, v(u(e))+8))
	dc = *I(p.Add(a, u(e)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 12, 4)))
	de = m.T0[dd].(func(*base.Module, i) i)(m, e)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	X = Fn36723(m, c+320, db, de, dg)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn36724(m, X, c+120)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto az
	}
	goto U
al:
	cM = *I(p.Add(a, v(u(e))+8))
	cN = *I(p.Add(a, u(e)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 12, 4)))
	cP = m.T0[cO].(func(*base.Module, i) i)(m, e)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gj = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = gj
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	h = Fn36716(m, c+320, cM, cP, c+232, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	aD = gk | 2199023255552
	*J(p.Add(a, v(u(h))+16)) = aD
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	if t != 0 {
		goto aA
	}
	aR = -1
aB:
	aS = aR + base.B2i32(t == 0)
	if 1 < u(aS) {
		goto aC
	}
	if aS != 0 {
		goto aD
	}
	*I(p.Add(a, v(u(c))+156)) = 10887952
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 8))) = 219043332242
	*I(p.Add(a, v(u(c))+236)) = 559247
	*I(p.Add(a, v(u(c))+232)) = 246186
	Fn36717(m, c+232)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto aE
	}
	goto r
an:
	cB = *I(p.Add(a, v(u(e))+8))
	cC = *I(p.Add(a, u(e)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 12, 4)))
	cE = m.T0[cD].(func(*base.Module, i) i)(m, e)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	gh = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = gh
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	W = Fn36714(m, c+320, cB, cE, c+232, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn36715(m, W, c+120)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto aF
	}
	goto T
ak:
	aQ = *I(p.Add(a, v(u(e))+8))
	cr = *I(p.Add(a, u(e)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 12, 4)))
	ct = m.T0[cs].(func(*base.Module, i) i)(m, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 4))) = aQ
	*I(p.Add(a, v(u(c))+324)) = 0
	*I(p.Add(a, v(u(c))+320)) = 10277712
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = cv
	*J(p.Add(a, v(u(c))+336)) = base.I64_extend_i32_u(ct)<<9&549755813376 | 2199023255579
	cw = Fn23509(m, c+120, c+320)
	a = m.M
	cx = m.ExcPending
	if cx == 0 {
		goto S
	}
	cy = i(m.ExcTag)
	gg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cz = Fn23508(m, c+320)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		A = aQ
		C = y
		goto f
	}
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(gg)
		m.ExcPending = 1
	}
	goto a
aF:
	cJ = i(m.ExcTag)
	gi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cK = Fn23553(m, W)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		A = W
		C = y
		goto f
	}
	{
		m.ExcTag = u(cJ)
		m.ExcVals[0] = v(gi)
		m.ExcPending = 1
	}
	goto a
aA:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	aR = cT
	goto aB
e:
	c8 = i(m.ExcTag)
	gw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c9 = Fn23553(m, h)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		A = w
		C = h
		goto f
	}
	{
		m.ExcTag = u(c8)
		m.ExcVals[0] = v(gw)
		m.ExcPending = 1
	}
	goto a
B:
	c6 = Fn36722(m, c+120, h)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		w = a6
		goto e
	}
	goto s
aC:
	*J(p.Add(a, v(u(h))+16)) = aD
	*I(p.Add(a, v(u(c))+236)) = h
	if t != 0 {
		goto aG
	}
	aU = -1
aH:
	*I(p.Add(a, v(u(c))+232)) = aU
	cZ = Fn36718(m, c+232)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		w = t
		goto e
	}
	aE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = aE
	gm = *J(p.Add(a, v(u(h))+16))
	*J(p.Add(a, v(u(h))+16)) = gm | 2199023255552
	*J(p.Add(a, v(u(c))+232)) = aE
	N = *I(p.Add(a, v(u(h))+28))
	if N == 0 {
		ap = N
		goto m
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	*I(p.Add(a, v(u(c))+160)) = h
	aW = 0
	*I(p.Add(a, v(u(c))+156)) = aW
	if aV == aW {
		ap = N
		goto m
	}
	c1 = Fn36718(m, c+156)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		w = N
		goto e
	}
	k = c1
aI:
	F = c + 156
	Fn36998(m, F, F, 1, 0)
	a = m.M
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if c3 == aV {
		ap = F
		goto m
	}
	l = Fn36718(m, F)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		w = F
		goto e
	}
	G = c + 232
	bD = d(0)
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*J(p.Add(a, v(u(k))+16)) = gn | 2199023255552
	aX = *I(p.Add(a, v(u(k))+8))
	if aX == 0 {
		bE = bD
		goto aJ
	}
	gY = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 8)))
	bE = gY
aJ:
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, v(u(l))+16)) = gp | 2199023255552
	aY = *I(p.Add(a, v(u(l))+8))
	if aY == 0 {
		bF = bD
		goto aK
	}
	gZ = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 8)))
	bF = gZ
aK:
	gq = *J(p.Add(a, v(u(k))+16))
	*J(p.Add(a, v(u(k))+16)) = gq | 2199023255552
	bG = d(0)
	aZ = *I(p.Add(a, v(u(k))+8))
	if aZ == 0 {
		bH = bG
		goto aL
	}
	g0 = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bH = g0
aL:
	gr = *J(p.Add(a, v(u(l))+16))
	*J(p.Add(a, v(u(l))+16)) = gr | 2199023255552
	a0 = *I(p.Add(a, v(u(l))+8))
	if a0 == 0 {
		bI = bG
		goto aM
	}
	g1 = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	bI = g1
aM:
	aG = d(0)
	g2 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	bJ = base.F64_sub(bE, bF)
	bK = base.F64_sub(bH, bI)
	bL = base.F64_sqrt(base.F64_add(base.F64_mul(bJ, bJ), base.F64_add(base.F64_mul(bK, bK), aG)))
	*D(p.Add(a, u(G))) = base.F64_add(g2, bL)
	gs = *J(p.Add(a, v(u(k))+16))
	*J(p.Add(a, v(u(k))+16)) = gs | 2199023255552
	a1 = *I(p.Add(a, v(u(k))+8))
	if a1 == 0 {
		bM = aG
		goto aN
	}
	g3 = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	bM = g3
aN:
	bN = base.F64_mul(bL, d(0.5))
	gt = *J(p.Add(a, v(u(l))+16))
	*J(p.Add(a, v(u(l))+16)) = gt | 2199023255552
	a2 = *I(p.Add(a, v(u(l))+8))
	if a2 == 0 {
		bO = aG
		goto aO
	}
	g4 = *D(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	bO = g4
aO:
	g5 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, v(u(G))+8)) = base.F64_add(g5, base.F64_mul(bN, base.F64_add(bM, bO)))
	gu = *J(p.Add(a, v(u(k))+16))
	*J(p.Add(a, v(u(k))+16)) = gu | 2199023255552
	bP = d(0)
	a3 = *I(p.Add(a, v(u(k))+8))
	if a3 == 0 {
		bQ = bP
		goto aP
	}
	g6 = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 8)))
	bQ = g6
aP:
	gv = *J(p.Add(a, v(u(l))+16))
	*J(p.Add(a, v(u(l))+16)) = gv | 2199023255552
	a4 = *I(p.Add(a, v(u(l))+8))
	if a4 == 0 {
		bR = bP
		goto aQ
	}
	g7 = *D(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 8)))
	bR = g7
aQ:
	g8 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	*D(p.Add(a, v(u(G))+16)) = base.F64_add(g8, base.F64_mul(bN, base.F64_add(bQ, bR)))
	k = l
	goto aI
aD:
	*J(p.Add(a, v(u(h))+16)) = aD
	*I(p.Add(a, v(u(c))+236)) = h
	if t != 0 {
		goto aR
	}
	aT = -1
aS:
	*I(p.Add(a, v(u(c))+232)) = aT
	ao = Fn36718(m, c+232)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		w = t
		goto e
	}
	cX = Fn23509(m, c+120, ao)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		w = ao
		goto e
	}
	a6 = ao
	goto B
aE:
	cV = i(m.ExcTag)
	gl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(cV)
		m.ExcVals[0] = v(gl)
		m.ExcPending = 1
	}
	w = t
	goto e
aR:
	aT = 0
	goto aS
aG:
	aU = 0
	goto aH
m:
	a5 = Fn36721(m, c+232, c+120)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		w = ap
		goto e
	}
	if a5 != 0 {
		goto s
	}
	a6 = a5
	goto B
az:
	dj = i(m.ExcTag)
	gx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dk = Fn23689(m, X)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		A = X
		C = y
		goto f
	}
	{
		m.ExcTag = u(dj)
		m.ExcVals[0] = v(gx)
		m.ExcPending = 1
	}
	goto a
at:
	g = f
	goto b
au:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	a7 = du
	goto av
aw:
	Z = Fn36671(m, f)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto aT
	}
	gB = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 8)))
	*J(p.Add(a, v(u(Z))+16)) = gB | 2199023255552
	*I(p.Add(a, v(u(c))+324)) = Z
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	if dC != 0 {
		goto aU
	}
	ba = -1
aV:
	*I(p.Add(a, v(u(c))+320)) = ba
	bb = Fn36718(m, c+320)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto aW
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 4))) = bb
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = aF
	*J(p.Add(a, v(u(c))+328)) = aF
	*I(p.Add(a, v(u(c))+320)) = 0
	dE = Fn36671(m, f)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto aX
	}
	Fn36725(m, dE, c+368, c+320)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto aY
	}
	aa = Fn36670(m, f)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto aZ
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	if aq == 0 {
		bc = -1
		goto a0
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	bc = dI
a0:
	gC = *J(p.Add(a, v(u(aa))+16))
	*J(p.Add(a, v(u(aa))+16)) = gC | 2199023255552
	*I(p.Add(a, v(u(c))+160)) = aa
	if aq != 0 {
		goto a1
	}
	ar = -1
a2:
	*I(p.Add(a, v(u(c))+156)) = ar
	bd = ar
a3:
	if bd == bc {
		goto a4
	}
	dJ = Fn36726(m, c+156)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a5
	}
	Fn36725(m, dJ, c+368, c+320)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a6
	}
	ab = c + 156
	be = -1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if bf < be {
		bj = be
		goto a7
	}
	bg = bf + 1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	gD = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 8)))
	*J(p.Add(a, v(u(as))+16)) = gD | 2199023255552
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 28, 4)))
	if bh != 0 {
		goto a8
	}
	at = 0
a9:
	if bg < at {
		goto ba
	}
	bi = at
bb:
	bj = bi
a7:
	*I(p.Add(a, u(ab))) = bj
	dN = *I(p.Add(a, u(ab)))
	bd = dN
	goto a3
ax:
	*J(p.Add(a, v(u(O))+16)) = bC
	*I(p.Add(a, v(u(c))+324)) = O
	if Y != 0 {
		goto bc
	}
	a9 = -1
bd:
	*I(p.Add(a, v(u(c))+320)) = a9
	dx = Fn36718(m, c+320)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto be
	}
	dz = Fn23509(m, c+120, dx)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto bf
	}
	goto u
ay:
	dw = i(m.ExcTag)
	gA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(dw)
		m.ExcVals[0] = v(gA)
		m.ExcPending = 1
	}
	g = f
	goto b
bc:
	a9 = 0
	goto bd
be:
	g = f
	goto b
bf:
	g = f
	goto b
aT:
	g = f
	goto b
aU:
	ba = 0
	goto aV
aW:
	g = f
	goto b
aX:
	g = f
	goto b
aY:
	g = f
	goto b
aZ:
	g = f
	goto b
a1:
	ar = 0
	goto a2
a4:
	dO = Fn36728(m, c+320, c+120)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto bg
	}
	if dO == 0 {
		goto u
	}
	Fn36729(m, c+120, bb)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto bh
	}
	goto t
a5:
	g = f
	goto b
a6:
	g = f
	goto b
a8:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 16, 4)))
	at = dM
	goto a9
ba:
	bi = bg
	goto bb
bg:
	g = f
	goto b
bh:
	g = f
	goto b
as:
	dZ = i(m.ExcTag)
	gF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d0 = Fn23623(m, ac)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		A = ac
		C = y
		goto f
	}
	{
		m.ExcTag = u(dZ)
		m.ExcVals[0] = v(gF)
		m.ExcPending = 1
	}
	goto a
ar:
	d7 = i(m.ExcTag)
	gG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = c + 336
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if ad == 0 {
		goto bi
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = ad
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	Fn9018(m, ad, d8-ad)
	a = m.M
bi:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ae == 0 {
		goto bj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ae
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9018(m, ae, d9-ae)
	a = m.M
bj:
	{
		m.ExcTag = u(d7)
		m.ExcVals[0] = v(gG)
		m.ExcPending = 1
	}
	A = o
	C = q
	goto f
g:
	fa = i(m.ExcTag)
	gQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 4))) = 10887972
	fb = Fn36732(m, c+336)
	a = m.M
	fc = Fn36733(m, c+324)
	a = m.M
	{
		m.ExcTag = u(fa)
		m.ExcVals[0] = v(gQ)
		m.ExcPending = 1
	}
	A = o
	C = z
	goto f
n:
	e7 = i(m.ExcTag)
	gP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e8 = Fn23689(m, aB)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		z = aj
		goto g
	}
	{
		m.ExcTag = u(e7)
		m.ExcVals[0] = v(gP)
		m.ExcPending = 1
	}
	z = aj
	goto g
bk:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 8, 4)))
	if 2 < u(bn+-4) {
		goto bl
	}
	*I(p.Add(a, v(u(c))+272)) = bn + -3
bl:
	eE = m.G1
	bo = eE + 384
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	eG = Fn23498(m, eF, av, c+316, 7, 0, c+232)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		Q = bo
		goto j
	}
	gJ = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*J(p.Add(a, v(u(s))+16)) = gJ | 2199023255552
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	if P == 0 {
		goto C
	}
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	if eI == 0 {
		goto C
	}
	Fn36724(m, s, c+120)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		Q = P
		goto j
	}
	aC = P
	goto w
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 4))) = 10887972
	eu = Fn36732(m, c+336)
	a = m.M
	ev = Fn36733(m, c+324)
	a = m.M
	ew = Fn23623(m, o)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		aB = bm
		aj = q
		goto n
	}
	ey = *I(p.Add(a, u(l0)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 664, 4)))
	eA = m.T0[ez].(func(*base.Module, i) i)(m, l0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = eA
	Fn52178(m, 3037, 0, c+16)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(eD)
	goto d
z:
	s = Fn36663(m, c+280, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto bm
	}
	*I(p.Add(a, v(u(c))+316)) = aw
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 8))) = am
	*J(p.Add(a, v(u(c))+236)) = am
	*J(p.Add(a, v(u(c))+264)) = am
	*I(p.Add(a, v(u(c))+260)) = s
	*I(p.Add(a, v(u(c))+232)) = 10888048
	ax = c + 236
	en = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 8, 4)))
	ep = m.T0[eo].(func(*base.Module, i) i)(m, s)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto bn
	}
	goto bk
Y:
	z = q
	goto g
aa:
	z = q
	goto g
bm:
	z = q
	goto g
bn:
	er = i(m.ExcTag)
	gI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = c + 248
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if af == 0 {
		goto bo
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = af
	es = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	Fn9018(m, af, es-af)
	a = m.M
bo:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if ag == 0 {
		goto bp
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4))) = ag
	et = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	Fn9018(m, ag, et-ag)
	a = m.M
bp:
	{
		m.ExcTag = u(er)
		m.ExcVals[0] = v(gI)
		m.ExcPending = 1
	}
	aB = s
	aj = q
	goto n
j:
	e4 = i(m.ExcTag)
	gO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = 10888048
	e5 = Fn36732(m, c+248)
	a = m.M
	e6 = Fn36733(m, c+236)
	a = m.M
	{
		m.ExcTag = u(e4)
		m.ExcVals[0] = v(gO)
		m.ExcPending = 1
	}
	aB = s
	aj = Q
	goto n
C:
	n = Fn36665(m, c+200, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		Q = P
		goto j
	}
	*I(p.Add(a, v(u(c))+316)) = aw
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = an
	*J(p.Add(a, v(u(c))+160)) = an
	*J(p.Add(a, v(u(c))+188)) = an
	*I(p.Add(a, v(u(c))+184)) = n
	*I(p.Add(a, v(u(c))+156)) = 10888128
	az = c + 160
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 8, 4)))
	eN = m.T0[eM].(func(*base.Module, i) i)(m, n)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto bq
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 8, 4)))
	if 2 < u(bp+-4) {
		goto br
	}
	*I(p.Add(a, v(u(c))+196)) = bp + -3
br:
	eS = m.G1
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(eS+384)), 0, 4)))
	eU = Fn23498(m, eT, av, c+316, 7, 0, c+156)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto D
	}
	gL = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*J(p.Add(a, v(u(n))+16)) = gL | 2199023255552
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if bq == 0 {
		goto y
	}
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 16, 4)))
	if eW == 0 {
		goto y
	}
	Fn36715(m, n, c+120)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto D
	}
	goto x
E:
	e1 = i(m.ExcTag)
	gN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e2 = Fn23553(m, n)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		Q = n
		goto j
	}
	{
		m.ExcTag = u(e1)
		m.ExcVals[0] = v(gN)
		m.ExcPending = 1
	}
	Q = n
	goto j
bq:
	eP = i(m.ExcTag)
	gK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = c + 172
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if ah == 0 {
		goto bs
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4))) = ah
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	Fn9018(m, ah, eQ-ah)
	a = m.M
bs:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if ai == 0 {
		goto bt
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = ai
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	Fn9018(m, ai, eR-ai)
	a = m.M
bt:
	{
		m.ExcTag = u(eP)
		m.ExcVals[0] = v(gK)
		m.ExcPending = 1
	}
	goto E
D:
	eY = i(m.ExcTag)
	gM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4))) = 10888128
	eZ = Fn36732(m, c+172)
	a = m.M
	e0 = Fn36733(m, c+160)
	a = m.M
	{
		m.ExcTag = u(eY)
		m.ExcVals[0] = v(gM)
		m.ExcPending = 1
	}
	goto E
R:
	m.G0 = c
	fP = Fn9042(m, i(gT))
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto i
	}
	fR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(fR)
	Fn25233(m, 452845)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto bu
	}
	Fn9043(m)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto i
	}
	goto q
bu:
	fT = i(m.ExcTag)
	gU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	fU = m.ExcPending
	if fU == 0 {
		{
			m.ExcTag = u(fT)
			m.ExcVals[0] = v(gU)
			m.ExcPending = 1
		}
		goto i
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	f3 = Fn28758(m, ak, x+44)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		H = x
		goto k
	}
	goto p
	goto p
}
func Fn39310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b5, b6, c, e, aB, aC, k, b7, b8, al, b9, ca, aD, aE, am, cb i
	var cc, cd, ce, aF, cf, aG, h, cg, ch, aH, aI, ci, cj, ck, cl, aJ i
	var N, cm, aK, O, P, aL, cn, Q, co, cp, cq, cr, cs, ct, aM, R i
	var cu, aN, S, cv, aO, T, cw, aP, U, cx, aQ, V, cy, aR, W, cz i
	var cA, cB, cC, cD, aS, aT, cE, cF, cG, cH, an, ao, cI, aU, ap, aV i
	var aW, f, aX, cJ, cK, s, l, aY, cL, aZ, a0, a1, cM, a2, cN, cO i
	var t, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 i
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, a3, di i
	var a4, a5, dj, w, dk, dl, a6, a7, dm, dn, do, dp, a8, dq, a9, ba i
	var dr, x, ds, dt, bb, du, dv, dw, dx, dy, dz, bc, aq, dA, A, dB i
	var X, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, C, dM, bd, E, dN i
	var Y, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, F, be, Z, ar, bf i
	var bg, dY, dZ, d0, d1, d2, d3, d4, bh, d5, d6, d7, d8, d9, ea, eb i
	var ec, ed, bi, ee, ef, bj, as, eg, eh, bk, at, ei, ej, ek, au, el i
	var em, en, eo, ep, eq, er, aa, es, et, eu, ev, ew, ex, ey, ez, bl i
	var eA, eB, eC, eD, eE, bm, eF, eG, eH, eI, eJ, eK, eL, eM, q, eN i
	var eO, eP, bn, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bo, ab, eZ, e0 i
	var e1, bp, ac, e2, e3, e4, e5, e6, bq, av, br, bs, g, n, bt, e7 i
	var e8, bu, bv, e9, bw, bx, by, fa, bz, fb, fc, o, bA, fd, fe, ff i
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv i
	var fw, fx, fy, bB, fz, bC, bD, fA, y, fB, fC, bE, bF, fD, fE, fF i
	var fG, bG, fH, bH, bI, fI, z, fJ, fK, bJ, fL, aw, bK, fM, G, fN i
	var ad, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, H, K, fY, ae, fZ i
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, L, ax, ay, bL, f9, ga, gb i
	var gc, gd, bM, ge, gf, gg, gh, gi, bN, gj, gk, bO, bP, bQ, r, gl i
	var gm, gn, bR, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB i
	var az, gC, gD, gE, bS, gF, gG, gH, gI, gJ, gK, bT, af, bU, gL, gM i
	var bV, gN, gO, gP, gQ, bW, ag, gR, bX, ah, gS, bY, ai, gT, gU, bZ i
	var gV, gW, b0, aj, gX, gY, b1, ak i
	var aA, b2, gZ, g0, b3, g1, b4, g2, g3, g4 j
	var g5, g6, g7, g8, g9, ha, hb, hc d
	_, _, _, _, _, _, _, _, _, _, _, _ = ci, dB, dN, eR, eV, fN, fY, gf, gq, gv, gz, gO
	b5 = 0
	b6 = m.G0
	c = b6 - 208
	m.G0 = c
	e = Fn29445(m, c+14)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(b5)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l0
	aB = 0
	*I(p.Add(a, v(u(c))+44)) = aB
	*J(p.Add(a, v(u(c))+36)) = 0
	*B(p.Add(a, v(u(c))+32)) = b(aB)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = c + 13
	aC = c + 36
	k = Fn29286(m, c+24, l1, c+13)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto A
	}
	b8 = i(*B(p.Add(a, v(u(e))+9)))
	if b8 != 0 {
		goto Q
	}
	al = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = al
	aA = 0
	*J(p.Add(a, v(u(c))+104)) = aA
	*I(p.Add(a, v(u(c))+100)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = al
	*J(p.Add(a, v(u(c))+172)) = aA
	*I(p.Add(a, v(u(c))+168)) = al
	*J(p.Add(a, v(u(c))+160)) = aA
	Fn29376(m, l0, c+119, c+172, c+13, 0, 10)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto l
	}
	Fn29287(m, l1, c+119, c+160, c+13, 1, 10)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+140)) = l1
	*I(p.Add(a, v(u(c))+136)) = 1
	*I(p.Add(a, v(u(c))+132)) = l0
	*I(p.Add(a, v(u(c))+128)) = 0
	aD = *I(p.Add(a, v(u(c))+172))
	aE = *I(p.Add(a, v(u(c))+176))
	*I(p.Add(a, v(u(c))+156)) = c + 100
	*I(p.Add(a, v(u(c))+152)) = c + 104
	*I(p.Add(a, v(u(c))+148)) = c + 119
	am = c + 13
	*I(p.Add(a, v(u(c))+144)) = am
	*I(p.Add(a, v(u(c))+124)) = am
	*I(p.Add(a, v(u(c))+120)) = am
	cb = base.I32_div_s(aE-aD, i(88))
	if u(cb) < 17 {
		goto B
	}
	cc = *I(p.Add(a, v(u(c))+164))
	cd = *I(p.Add(a, v(u(c))+160))
	ce = base.I32_div_s(cc-cd, i(88))
	if u(ce) < 17 {
		goto B
	}
	aF = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = aF
	b2 = 0
	*J(p.Add(a, v(u(c))+196)) = b2
	*I(p.Add(a, v(u(c))+192)) = aF
	*J(p.Add(a, v(u(c))+184)) = b2
	cf = m.G0
	aG = 32
	h = cf - aG
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(h))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = c + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = h
	*I(p.Add(a, v(u(h))+20)) = h + 8
	Fn29462(m, h+16)
	a = m.M
	m.G0 = h + aG
	Fn29289(m, c+172, c+56, c+196, c+124)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto u
	}
	Fn29289(m, c+160, c+56, c+184, c+124)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto u
	}
	aH = c + 124
	aI = c + 120
	ci = Fn39451(m, c+56, c+196, c+184, 0, c+128, aH, aI, aH, aI)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto u
	}
	cv = m.G0
	aO = 16
	T = cv - aO
	m.G0 = T
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4))) = c + 184
	Fn29485(m, T+12)
	a = m.M
	m.G0 = T + aO
	cw = m.G0
	aP = 16
	U = cw - aP
	m.G0 = U
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4))) = c + 196
	Fn29485(m, U+12)
	a = m.M
	m.G0 = U + aP
C:
	cx = m.G0
	aQ = 16
	V = cx - aQ
	m.G0 = V
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = c + 160
	Fn29451(m, V+12)
	a = m.M
	m.G0 = V + aQ
	cy = m.G0
	aR = 16
	W = cy - aR
	m.G0 = W
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = c + 172
	Fn29451(m, W+12)
	a = m.M
	m.G0 = W + aR
	cz = i(*B(p.Add(a, v(u(e))+9)))
	if cz != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+136)) = 0
	*I(p.Add(a, v(u(c))+128)) = e
	*I(p.Add(a, v(u(c))+132)) = c + 32
	cA = *I(p.Add(a, v(u(c))+104))
	cB = *I(p.Add(a, v(u(c))+108))
	Fn39453(m, cA, cB, l0, c+128)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto k
	}
	cD = i(*B(p.Add(a, v(u(e))+9)))
	if cD != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = 3
	*I(p.Add(a, v(u(c))+200)) = k
	*I(p.Add(a, v(u(c))+196)) = e
	aS = *I(p.Add(a, v(u(c))+104))
	aT = *I(p.Add(a, v(u(c))+108))
	if aS != aT {
		an = aS
		ao = aT
		goto R
	}
	Fn39367(m, c+196, l1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto k
	}
	cF = i(*B(p.Add(a, v(u(e))+9)))
	if cF != 0 {
		goto i
	}
	cG = *I(p.Add(a, v(u(c))+108))
	cH = *I(p.Add(a, v(u(c))+104))
	an = cH
	ao = cG
R:
	if an == ao {
		goto i
	}
	cI = m.G0
	aU = 16
	ap = cI - aU
	m.G0 = ap
	Fn29446(m, an, ao, ap+15)
	a = m.M
	m.G0 = ap + aU
	base.MemoryFill(m, c+56, i(0), i(37))
	aV = *I(p.Add(a, v(u(c))+104))
	aW = *I(p.Add(a, v(u(c))+108))
	if aV == aW {
		goto D
	}
	f = aV
S:
	if f == aW {
		goto T
	}
	aX = *I(p.Add(a, v(u(c))+76))
	if aX != 0 {
		goto U
	}
	s = 1
V:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	*I(p.Add(a, v(u(c))+76)) = f + 36
	aY = -4
	if u(aY) < u(l+aY) {
		goto W
	}
	if l != 4 {
		goto d
	}
	cL = *I(p.Add(a, v(u(f))+16))
	if cL != 0 {
		goto d
	}
	aZ = c + 56
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 12, 4)))
	if a0 != a1 {
		goto X
	}
	a2 = 1
Y:
	if a2 == 0 {
		goto d
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	t = cN + cO*20
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	switch cP {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
	}
d:
	e0 = i(*B(p.Add(a, v(u(e))+9)))
	if e0 == 0 {
		f = f + 160
		goto S
	}
D:
	e1 = m.G0
	bp = 16
	ac = e1 - bp
	m.G0 = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4))) = c + 64
	Fn29697(m, ac+12)
	a = m.M
	m.G0 = ac + bp
	e2 = i(*B(p.Add(a, v(u(e))+9)))
	if e2 != 0 {
		goto i
	}
	e3 = i(*B(p.Add(a, u(e))))
	if e3&255 != 70 {
		goto i
	}
	e4 = *I(p.Add(a, v(u(c))+104))
	e5 = *I(p.Add(a, v(u(c))+108))
	e6 = m.G0
	bq = 16
	av = e6 - bq
	m.G0 = av
	Fn29447(m, e4, e5, av+15)
	a = m.M
	m.G0 = av + bq
	base.MemoryFill(m, c+56, i(0), i(37))
	br = *I(p.Add(a, v(u(c))+104))
	bs = *I(p.Add(a, v(u(c))+108))
	if br == bs {
		goto E
	}
	g = br
ac:
	if g == bs {
		goto ad
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+96)), 0, 4)))
	bt = *I(p.Add(a, v(u(c))+76))
	if bt != 0 {
		goto ae
	}
	bu = 1
af:
	*I(p.Add(a, v(u(c))+76)) = g + 100
	bv = -4
	if u(bv) < u(n+bv) {
		goto ag
	}
	if n != 4 {
		goto e
	}
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4)))
	if e9 != 0 {
		goto e
	}
	bw = c + 56
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 12, 4)))
	if bx != by {
		goto ah
	}
	bz = 1
ai:
	if bz == 0 {
		goto e
	}
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	o = fb + fc*20
	bA = g + 152
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	switch fd {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
e:
	gP = i(*B(p.Add(a, v(u(e))+9)))
	if gP == 0 {
		g = g + 160
		goto ac
	}
E:
	gQ = m.G0
	bW = 16
	ag = gQ - bW
	m.G0 = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4))) = c + 64
	Fn29697(m, ag+12)
	a = m.M
	m.G0 = ag + bW
i:
	gR = m.G0
	bX = 16
	ah = gR - bX
	m.G0 = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4))) = c + 104
	Fn29448(m, ah+12)
	a = m.M
	m.G0 = ah + bX
Q:
	gS = m.G0
	bY = 16
	ai = gS - bY
	m.G0 = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4))) = aC
	Fn29782(m, ai+12)
	a = m.M
	m.G0 = ai + bY
	gT = i(*B(p.Add(a, v(u(e))+9)))
	if gT != 0 {
		bZ = 0
		goto am
	}
	gU = Fn39368(m, e)
	a = m.M
	bZ = gU
am:
	m.G0 = c + 208
	return bZ
A:
	gX = i(m.ExcTag)
	g4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gY = m.G0
	b1 = 16
	ak = gY - b1
	m.G0 = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4))) = aC
	Fn29782(m, ak+12)
	a = m.M
	m.G0 = ak + b1
	{
		m.ExcTag = u(gX)
		m.ExcVals[0] = v(g4)
		m.ExcPending = 1
	}
	return 0
k:
	gV = i(m.ExcTag)
	g3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gW = m.G0
	b0 = 16
	aj = gW - b0
	m.G0 = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4))) = c + 104
	Fn29448(m, aj+12)
	a = m.M
	m.G0 = aj + b0
	{
		m.ExcTag = u(gV)
		m.ExcVals[0] = v(g3)
		m.ExcPending = 1
	}
	goto A
l:
	cs = i(m.ExcTag)
	g0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = m.G0
	aM = 16
	R = ct - aM
	m.G0 = R
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4))) = c + 160
	Fn29451(m, R+12)
	a = m.M
	m.G0 = R + aM
	cu = m.G0
	aN = 16
	S = cu - aN
	m.G0 = S
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4))) = c + 172
	Fn29451(m, S+12)
	a = m.M
	m.G0 = S + aN
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(g0)
		m.ExcPending = 1
	}
	goto k
B:
	P = aD
	aL = aE
an:
	if P == aL {
		goto C
	}
	cn = *I(p.Add(a, v(u(c))+160))
	Q = cn
ao:
	co = *I(p.Add(a, v(u(c))+164))
	if Q == co {
		goto ap
	}
	cp = Fn39452(m, c+128, P, Q)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto l
	}
	if cp != 0 {
		Q = Q + 88
		goto ao
	}
	goto C
u:
	ck = i(m.ExcTag)
	gZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = m.G0
	aJ = 16
	N = cl - aJ
	m.G0 = N
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4))) = c + 184
	Fn29485(m, N+12)
	a = m.M
	m.G0 = N + aJ
	cm = m.G0
	aK = 16
	O = cm - aK
	m.G0 = O
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = c + 196
	Fn29485(m, O+12)
	a = m.M
	m.G0 = O + aK
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(gZ)
		m.ExcPending = 1
	}
	goto l
ap:
	cr = *I(p.Add(a, v(u(c))+176))
	P = P + 88
	aL = cr
	goto an
b:
	*I(p.Add(a, v(u(c))+84)) = l
	*I(p.Add(a, v(u(c))+80)) = f
	goto d
aq:
	eZ = 1
	*B(p.Add(a, v(u(c))+92)) = b(eZ)
	goto b
a:
	eX = i(m.ExcTag)
	g1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eY = m.G0
	bo = 16
	ab = eY - bo
	m.G0 = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4))) = c + 64
	Fn29697(m, ab+12)
	a = m.M
	m.G0 = ab + bo
	{
		m.ExcTag = u(eX)
		m.ExcVals[0] = v(g1)
		m.ExcPending = 1
	}
	goto k
F:
	q = c + 56
	eN = *I(p.Add(a, v(u(f))+32))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	bn = Fn29701(m, eO, eP, f+100)
	a = m.M
	eQ = *I(p.Add(a, v(u(q))+12))
	if bn == eQ {
		goto G
	}
	eR = Fn29702(m, c+64, bn)
	a = m.M
	eS = *I(p.Add(a, v(u(q))+8))
	eT = *I(p.Add(a, v(u(q))+12))
	if eS != eT {
		goto G
	}
	*I(p.Add(a, v(u(q))+4)) = f
	*I(p.Add(a, u(q))) = eN
G:
	eU = *I(p.Add(a, v(u(f))+88))
	if eU != 2 {
		goto aq
	}
	if l != 3 {
		goto b
	}
	eV = Fn29383(m, c+32, f)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto b
m:
	es = *I(p.Add(a, v(u(f))+16))
	if es != 2 {
		goto ar
	}
	et = i(*B(p.Add(a, u(e))))
	if 245 < u((et+-58)&255) {
		goto as
	}
	eu = 48
	*B(p.Add(a, u(e))) = b(eu)
as:
	if s == 0 {
		goto b
	}
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ew = *I(p.Add(a, v(u(f))+40))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ev+ew*20)), 4, 4)))
	ey = Fn29384(m, c+32, ex)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != 0 {
		goto H
	}
	goto b
I:
	aa = 0
	goto m
T:
	at = *I(p.Add(a, v(u(c))+88))
	ei = *I(p.Add(a, v(u(c))+84))
	if ei == 1 {
		goto at
	}
	if at == 0 {
		goto v
	}
at:
	ej = 1
	*B(p.Add(a, v(u(e))+9)) = b(ej)
	ek = *I(p.Add(a, v(u(c))+80))
	if at != 0 {
		goto au
	}
	au = ek
av:
	if au == 0 {
		goto v
	}
	el = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(el+em*20)), 8, 4)))
	eo = Fn29384(m, c+32, en+-24)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto v
	}
	eq = 1
	*B(p.Add(a, v(u(e))+9)) = b(eq)
v:
	b3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = b3
	*J(p.Add(a, base.MemoryEA(m, v(u(c+85)), 0, 8))) = b3
	*I(p.Add(a, v(u(c))+56)) = 0
	er = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+68)) = er
	goto D
U:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	s = base.B2i32(cJ != cK)
	goto V
W:
	bc = f + 32
	aq = 0
	*I(p.Add(a, v(u(c))+88)) = aq
	dA = *I(p.Add(a, v(u(c))+56))
	switch dA + -1 {
	case 0:
		goto aw
	default:
		Z = aq
	case 2:
		goto ax
	}
w:
	if l != 2 {
		goto ay
	}
	ar = Z
az:
	bf = *I(p.Add(a, v(u(c))+68))
	bg = *I(p.Add(a, v(u(c))+64))
	Fn29386(m, c+56, f)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = i(*B(p.Add(a, u(e))))
	if 246 < u((dZ+-58)&255) {
		goto aA
	}
	d0 = 49
	*B(p.Add(a, u(e))) = b(d0)
aA:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	if d1 != 1 {
		goto aB
	}
	d2 = Fn39329(m, f, bc, c+32)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if (d2|(ar|base.B2i32(bg != bf)))&1 != 0 {
		goto j
	}
	d4 = *I(p.Add(a, v(u(f))+88))
	bh = base.B2i32(d4 == 1)
aC:
	if bh != 0 {
		goto j
	}
	d5 = i(*B(p.Add(a, v(u(c))+92)))
	if d5&1 != 0 {
		goto j
	}
	d6 = 1
	*B(p.Add(a, v(u(e))+9)) = b(d6)
	if s == 0 {
		goto j
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d8 = *I(p.Add(a, v(u(f))+40))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(d7+d8*20)), 4, 4)))
	ea = Fn29384(m, c+32, d9)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		goto j
	}
	ec = 1
	*B(p.Add(a, v(u(e))+9)) = b(ec)
j:
	ed = 0
	*B(p.Add(a, v(u(c))+92)) = b(ed)
	goto b
X:
	cM = Fn29698(m, a0, a1, f+100)
	a = m.M
	a2 = cM
	goto Y
f:
	dz = *I(p.Add(a, v(u(f))+88))
	if dz != 2 {
		goto d
	}
	*I(p.Add(a, v(u(c))+56)) = 0
	*I(p.Add(a, v(u(c))+84)) = 3
	goto d
x:
	*I(p.Add(a, v(u(c))+88)) = f
	goto f
n:
	dy = 1
	*B(p.Add(a, v(u(e))+9)) = b(dy)
	goto x
Z:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 152, 4)))
	if db != 0 {
		goto d
	}
	dc = i(*B(p.Add(a, u(e))))
	if 245 < u((dc+-58)&255) {
		goto aD
	}
	dd = 48
	*B(p.Add(a, u(e))) = b(dd)
aD:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 44, 4)))
	dg = m.T0[df].(func(*base.Module, i) i)(m, t)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 2 {
		a7 = 1
		goto aE
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	a4 = di + -24
	a5 = 0
	dj = m.G0
	w = dj - 16
	m.G0 = w
	g5 = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = g5
	g6 = *D(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 8)))
	*D(p.Add(a, u(w))) = g6
	dk = Fn29370(m, w+8, w)
	a = m.M
	if dk == a5 {
		a6 = a5
		goto aF
	}
	dl = Fn29440(m, a3, a4)
	a = m.M
	a6 = dl
aF:
	m.G0 = w + 16
	a7 = a6 ^ 1
aE:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 44, 4)))
	do = m.T0[dn].(func(*base.Module, i) i)(m, l1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do != 2 {
		goto f
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a9 = dq + -24
	ba = 0
	dr = m.G0
	x = dr - 16
	m.G0 = x
	g7 = *D(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = g7
	g8 = *D(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 8)))
	*D(p.Add(a, u(x))) = g8
	ds = Fn29370(m, x+8, x)
	a = m.M
	if ds == ba {
		bb = ba
		goto aG
	}
	dt = Fn29440(m, a8, a9)
	a = m.M
	bb = dt
aG:
	m.G0 = x + 16
	if a7&bb != 1 {
		goto f
	}
	du = 1
	*B(p.Add(a, v(u(e))+9)) = b(du)
	if s == 0 {
		goto x
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	dw = Fn29384(m, c+32, dv)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto x
	}
	goto n
ab:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 44, 4)))
	c0 = m.T0[cZ].(func(*base.Module, i) i)(m, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 2 {
		goto f
	}
	c2 = 1
	*B(p.Add(a, v(u(e))+9)) = b(c2)
	c3 = Fn29383(m, c+32, f)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 != 0 {
		goto J
	}
	c5 = i(*B(p.Add(a, u(e))))
	if 245 < u((c5+-58)&255) {
		goto J
	}
	c6 = 48
	*B(p.Add(a, u(e))) = b(c6)
J:
	if s == 0 {
		goto f
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	c8 = Fn29384(m, c+32, c7)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto f
	}
	da = 1
	*B(p.Add(a, v(u(e))+9)) = b(da)
	goto f
aa:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 44, 4)))
	cS = m.T0[cR].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 2 {
		goto f
	}
	cU = Fn29383(m, c+32, f)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		goto n
	}
	cW = i(*B(p.Add(a, u(e))))
	if 245 < u((cW+-58)&255) {
		goto n
	}
	cX = 48
	*B(p.Add(a, u(e))) = b(cX)
	goto n
ay:
	switch l + -1 {
	case 0, 2:
		goto aH
	default:
		goto b
	}
ax:
	switch l + -2 {
	case 0:
		goto aI
	case 1:
		goto d
	default:
		be = 0
	}
aJ:
	*I(p.Add(a, v(u(c))+56)) = 0
	Z = be
	goto w
aw:
	A = *I(p.Add(a, v(u(c))+60))
	dB = *I(p.Add(a, v(u(c))+52))
	X = 0
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if dC != dD {
		C = X
		goto o
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if dE != dF {
		C = X
		goto o
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if dG == dH {
		goto aK
	}
	dI = Fn29699(m, f+56)
	a = m.M
	if dI == 0 {
		C = X
		goto o
	}
	dJ = *I(p.Add(a, v(u(A))+48))
	dK = *I(p.Add(a, v(u(f))+48))
	if dJ+1 != dK {
		C = X
		goto o
	}
aK:
	dL = Fn29651(m, A, f)
	a = m.M
	C = dL
o:
	if C == 0 {
		dM = 1
		*B(p.Add(a, v(u(e))+9)) = b(dM)
		bd = 0
		*I(p.Add(a, v(u(c))+56)) = bd
		Z = bd
		goto w
	}
	if l != 2 {
		Z = aq
		goto w
	}
	*I(p.Add(a, v(u(c))+56)) = 0
	ar = 1
	goto az
aI:
	E = *I(p.Add(a, v(u(c))+60))
	dN = *I(p.Add(a, v(u(c))+52))
	Y = 0
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if dO != dP {
		F = Y
		goto p
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if dQ != dR {
		F = Y
		goto p
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if dS == dT {
		goto aL
	}
	dU = Fn29699(m, f+56)
	a = m.M
	if dU == 0 {
		F = Y
		goto p
	}
	dV = *I(p.Add(a, v(u(E))+48))
	dW = *I(p.Add(a, v(u(f))+48))
	if dV+1 != dW {
		F = Y
		goto p
	}
aL:
	dX = Fn29651(m, E, f)
	a = m.M
	F = dX
p:
	be = F
	goto aJ
aB:
	if ar|base.B2i32(bg != bf) != 0 {
		goto j
	}
	bh = 0
	goto aC
aH:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 1))))
	ee = *I(p.Add(a, v(u(c))+64))
	ef = *I(p.Add(a, v(u(c))+68))
	if ee != ef {
		goto aM
	}
	bj = *I(p.Add(a, v(u(c))+56))
	if bj == 0 {
		goto aN
	}
	if bi&1 != 0 {
		goto F
	}
aN:
	if bj != 0 {
		goto I
	}
	as = 1
	eg = *I(p.Add(a, v(u(f))+88))
	if eg == as {
		aa = as
		goto m
	}
	eh = i(*B(p.Add(a, v(u(c))+92)))
	if eh&1 != 0 {
		aa = as
		goto m
	}
	bk = 1
	*B(p.Add(a, v(u(e))+9)) = b(bk)
	aa = bk
	goto m
aM:
	if bi&1 != 0 {
		goto F
	}
	goto I
au:
	au = at
	goto av
H:
	eM = 1
	*B(p.Add(a, v(u(e))+9)) = b(eM)
	goto b
ar:
	bl = Fn39329(m, f, bc, c+32)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 152, 4)))
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if bl|base.B2i32(u(eB+-1) < 2)&eC != 0 {
		goto K
	}
	eD = i(*B(p.Add(a, u(e))))
	if 245 < u((eD+-58)&255) {
		goto K
	}
	eE = 48
	*B(p.Add(a, u(e))) = b(eE)
K:
	if s == 0 {
		goto b
	}
	bm = 1
	if aa&(base.B2i32(l == 3)|(bl^bm)) != bm {
		goto b
	}
	eF = *I(p.Add(a, v(u(f))+88))
	if eF == 1 {
		goto b
	}
	eG = i(*B(p.Add(a, v(u(c))+92)))
	if eG&1 != 0 {
		goto b
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	eI = *I(p.Add(a, v(u(f))+40))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(eH+eI*20)), 4, 4)))
	eK = Fn29384(m, c+32, eJ)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		goto b
	}
	goto H
c:
	*I(p.Add(a, v(u(c))+84)) = n
	*I(p.Add(a, v(u(c))+80)) = g
	goto e
L:
	bU = base.B2i32(u(gF+-1) < 2) & gG
	if gH|bU != 0 {
		goto M
	}
	gL = i(*B(p.Add(a, u(e))))
	if 245 < u((gL+-58)&255) {
		goto M
	}
	gM = 48
	*B(p.Add(a, u(e))) = b(gM)
M:
	if bu == 0 {
		goto c
	}
	bV = 1
	if az&(base.B2i32(n == 3)|(bU^bV)) != bV {
		goto c
	}
	gN = *I(p.Add(a, u(bS)))
	if gN == 1 {
		goto c
	}
	gO = i(*B(p.Add(a, v(u(c))+92)))
	goto c
g:
	gJ = i(m.ExcTag)
	g2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gK = m.G0
	bT = 16
	af = gK - bT
	m.G0 = af
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4))) = c + 64
	Fn29697(m, af+12)
	a = m.M
	m.G0 = af + bT
	{
		m.ExcTag = u(gJ)
		m.ExcVals[0] = v(g2)
		m.ExcPending = 1
	}
	goto k
y:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4)))
	if gC != 2 {
		goto aO
	}
	gD = i(*B(p.Add(a, u(e))))
	if 245 < u((gD+-58)&255) {
		goto c
	}
	gE = 48
	*B(p.Add(a, u(e))) = b(gE)
	goto c
aP:
	gB = 1
	*B(p.Add(a, v(u(c))+92)) = b(gB)
	goto c
ad:
	gx = *I(p.Add(a, v(u(c))+88))
	gy = *I(p.Add(a, v(u(c))+84))
	if gy == 1 {
		goto aQ
	}
	if gx == 0 {
		goto aR
	}
aQ:
	gz = *I(p.Add(a, v(u(c))+80))
aR:
	b4 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = b4
	*J(p.Add(a, base.MemoryEA(m, v(u(c+85)), 0, 8))) = b4
	*I(p.Add(a, v(u(c))+56)) = 0
	gA = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+68)) = gA
	goto E
ae:
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	bu = base.B2i32(e7 != e8)
	goto af
ag:
	aw = g + 32
	bK = 0
	*I(p.Add(a, v(u(c))+88)) = bK
	fM = *I(p.Add(a, v(u(c))+56))
	switch fM + -1 {
	case 0:
		goto aS
	default:
		ay = bK
	case 2:
		goto aT
	}
N:
	if n != 2 {
		goto aU
	}
	bL = ay
aV:
	f9 = *I(p.Add(a, v(u(c))+68))
	ga = *I(p.Add(a, v(u(c))+64))
	Fn29393(m, c+56, g)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto g
	}
	gc = i(*B(p.Add(a, u(e))))
	if 246 < u((gc+-58)&255) {
		goto aW
	}
	gd = 49
	*B(p.Add(a, u(e))) = b(gd)
aW:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(g+152)), 0, 4)))
	if bM != 1 {
		goto O
	}
	ge = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ge&1 == 0 {
		goto O
	}
	gf = Fn39329(m, g, aw, c+32)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto g
	}
q:
	gi = 0
	*B(p.Add(a, v(u(c))+92)) = b(gi)
	goto c
ah:
	fa = Fn29698(m, bx, by, g+36)
	a = m.M
	bz = fa
	goto ai
h:
	fL = *I(p.Add(a, u(bA)))
	if fL != 2 {
		goto e
	}
	*I(p.Add(a, v(u(c))+56)) = 0
	*I(p.Add(a, v(u(c))+84)) = 3
	goto e
r:
	*I(p.Add(a, v(u(c))+88)) = g
	goto h
aj:
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 4)))
	if fs != 0 {
		goto e
	}
	ft = i(*B(p.Add(a, u(e))))
	if 245 < u((ft+-58)&255) {
		goto aX
	}
	fu = 48
	*B(p.Add(a, u(e))) = b(fu)
aX:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(fv)), 44, 4)))
	fx = m.T0[fw].(func(*base.Module, i) i)(m, l1)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto g
	}
	if fx != 2 {
		bF = 1
		goto aY
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bC = fz + -24
	bD = 0
	fA = m.G0
	y = fA - 16
	m.G0 = y
	g9 = *D(p.Add(a, base.MemoryEA(m, v(u(bB)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = g9
	ha = *D(p.Add(a, base.MemoryEA(m, v(u(bC)), 8, 8)))
	*D(p.Add(a, u(y))) = ha
	fB = Fn29370(m, y+8, y)
	a = m.M
	if fB == bD {
		bE = bD
		goto aZ
	}
	fC = Fn29440(m, bB, bC)
	a = m.M
	bE = fC
aZ:
	m.G0 = y + 16
	bF = bE ^ 1
aY:
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(fD)), 44, 4)))
	fF = m.T0[fE].(func(*base.Module, i) i)(m, o)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto g
	}
	if fF != 2 {
		goto h
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	bH = fH + -24
	bI = 0
	fI = m.G0
	z = fI - 16
	m.G0 = z
	hb = *D(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = hb
	hc = *D(p.Add(a, base.MemoryEA(m, v(u(bH)), 8, 8)))
	*D(p.Add(a, u(z))) = hc
	fJ = Fn29370(m, z+8, z)
	a = m.M
	if fJ == bI {
		bJ = bI
		goto a0
	}
	fK = Fn29440(m, bG, bH)
	a = m.M
	bJ = fK
a0:
	m.G0 = z + 16
	if bF&bJ != 1 {
		goto h
	}
	goto r
al:
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 44, 4)))
	fn = m.T0[fm].(func(*base.Module, i) i)(m, o)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto g
	}
	if fn != 2 {
		goto h
	}
	fp = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if fp != 0 {
		goto h
	}
	fq = i(*B(p.Add(a, u(e))))
	if 245 < u((fq+-58)&255) {
		goto h
	}
	fr = 48
	*B(p.Add(a, u(e))) = b(fr)
	goto h
ak:
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(fe)), 44, 4)))
	fg = m.T0[ff].(func(*base.Module, i) i)(m, o)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto g
	}
	if fg != 2 {
		goto h
	}
	fi = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if fi != 0 {
		goto r
	}
	fj = i(*B(p.Add(a, u(e))))
	if 245 < u((fj+-58)&255) {
		goto r
	}
	fk = 48
	*B(p.Add(a, u(e))) = b(fk)
	goto r
aU:
	switch n + -1 {
	case 0, 2:
		goto a1
	default:
		goto c
	}
z:
	*I(p.Add(a, v(u(c))+56)) = 0
	ay = ax
	goto N
aT:
	switch n + -2 {
	case 0:
		goto a2
	case 1:
		goto e
	default:
		ax = 0
		goto z
	}
aS:
	G = *I(p.Add(a, v(u(c))+60))
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ad = 0
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 4)))
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	if fO != fP {
		H = ad
		goto s
	}
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 108, 4)))
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	if fQ != fR {
		H = ad
		goto s
	}
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	if fS == fT {
		goto a3
	}
	fU = Fn29699(m, g+120)
	a = m.M
	if fU == 0 {
		H = ad
		goto s
	}
	fV = *I(p.Add(a, v(u(G))+112))
	fW = *I(p.Add(a, v(u(g))+112))
	if fV+1 != fW {
		H = ad
		goto s
	}
a3:
	fX = Fn29651(m, G, g)
	a = m.M
	H = fX
s:
	if H == 0 {
		ax = 0
		goto z
	}
	if n != 2 {
		ay = 0
		goto N
	}
	*I(p.Add(a, v(u(c))+56)) = 0
	bL = 1
	goto aV
a2:
	K = *I(p.Add(a, v(u(c))+60))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ae = 0
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 104, 4)))
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	if fZ != f0 {
		L = ae
		goto t
	}
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	if f1 != f2 {
		L = ae
		goto t
	}
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	if f3 == f4 {
		goto a4
	}
	f5 = Fn29699(m, g+120)
	a = m.M
	if f5 == 0 {
		L = ae
		goto t
	}
	f6 = *I(p.Add(a, v(u(K))+112))
	f7 = *I(p.Add(a, v(u(g))+112))
	if f6+1 != f7 {
		L = ae
		goto t
	}
a4:
	f8 = Fn29651(m, K, g)
	a = m.M
	L = f8
t:
	ax = L
	goto z
O:
	if bL|base.B2i32(ga != f9) != 0 {
		goto q
	}
	if bM == 1 {
		goto q
	}
	gh = i(*B(p.Add(a, v(u(c))+92)))
	if gh&1 != 0 {
		goto q
	}
	goto q
a1:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+156)), 0, 1))))
	gj = *I(p.Add(a, v(u(c))+64))
	gk = *I(p.Add(a, v(u(c))+68))
	if gj != gk {
		goto a5
	}
	bO = *I(p.Add(a, v(u(c))+56))
	bP = base.B2i32(bO == 0)
	if bO == 0 {
		az = bP
		goto y
	}
	if bN&1 == 0 {
		az = bP
		goto y
	}
a6:
	r = c + 56
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	bR = Fn29701(m, gm, gn, g+36)
	a = m.M
	gp = *I(p.Add(a, v(u(r))+12))
	if bR == gp {
		goto P
	}
	gq = Fn29702(m, c+64, bR)
	a = m.M
	gr = *I(p.Add(a, v(u(r))+8))
	gs = *I(p.Add(a, v(u(r))+12))
	if gr != gs {
		goto P
	}
	*I(p.Add(a, v(u(r))+4)) = g
	*I(p.Add(a, u(r))) = gl
P:
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(g+152)), 0, 4)))
	if gt != 2 {
		goto aP
	}
	if n != 3 {
		goto c
	}
	gu = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if gu&1 == 0 {
		goto c
	}
	gv = Fn39329(m, g, aw, c+32)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto g
	}
	goto c
a5:
	bQ = 0
	if bN&1 == bQ {
		az = bQ
		goto y
	}
	goto a6
aO:
	bS = g + 152
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	gG = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	gH = Fn39329(m, g, aw, c+32)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto g
	}
	goto L
	goto L
}
func Fn48482(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, b, f, an, g, ao, ap, aq, ar, as, at, au, av, h, aw, k i
	var ax, c, d, e, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, l i
	var aJ, n, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, o, aW i
	var q, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, r, a9, s i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, t, bm, bn, w i
	var bo, af, bp, ai, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, x, bH, y, bI, bJ, bK, bL, bM, bN, bO, bP i
	var bQ, bR, bS, bT, z, bU, A, bV, bW, bX, bY, bZ, b0, b1, b2, b3 i
	var b4, b5, b6, B, b7, C, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch i
	var ci, cj, D, ck, E, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv i
	var cw, F, cx, G, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ i
	var H, cK, K, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, L i
	var cX, N, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, O, da i
	var P, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, Q, dn, R i
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, T, dA, U, dB i
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, V, dN, W, dO, ag i
	var ah, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, X, d0, Y, d1 i
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, Z, ed, aa, ee, ef i
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, ab, eq, ac, er, aj, ak i
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, ad, eD, ae, eE, eF i
	var eG, eH, eI, eJ, eK, eL, eM, eN, al, eO, eP, eQ, eR, eS, eT, eU i
	var eV i
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb j
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr j
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD j
	_, _, _, _ = ap, eN, eQ, eR
	am = m.G0
	b = am - 208
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	f = Fn49950(m, l0, 11049396)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11049336
	g = Fn11138(m, b+196, 119807)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn12400(m, f+24, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto x
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < au {
		goto y
	}
	av = *I(p.Add(a, u(g)))
	Fn9058(m, av)
	a = m.M
y:
	h = Fn11138(m, b+196, 967009)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = Fn11138(m, b+184, 778036)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	c = f + 8
	d = f + 48
	e = f + 60
	Fn46625(m, c, 0, h, k, d, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto z
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aF {
		goto A
	}
	aG = *I(p.Add(a, u(k)))
	Fn9058(m, aG)
	a = m.M
A:
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aH {
		goto B
	}
	aI = *I(p.Add(a, u(h)))
	Fn9058(m, aI)
	a = m.M
B:
	l = Fn11138(m, b+196, 966823)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = Fn11138(m, b+172, 872415)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	Fn46625(m, c, 1, l, n, d, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto C
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aS {
		goto D
	}
	aT = *I(p.Add(a, u(n)))
	Fn9058(m, aT)
	a = m.M
D:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aU {
		goto E
	}
	aV = *I(p.Add(a, u(l)))
	Fn9058(m, aV)
	a = m.M
E:
	o = Fn11138(m, b+196, 848135)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = Fn11138(m, b+160, 872698)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	Fn46625(m, c, 2, o, q, d, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto F
	}
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < a5 {
		goto G
	}
	a6 = *I(p.Add(a, u(q)))
	Fn9058(m, a6)
	a = m.M
G:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a7 {
		goto H
	}
	a8 = *I(p.Add(a, u(o)))
	Fn9058(m, a8)
	a = m.M
H:
	r = Fn11138(m, b+196, 948155)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = Fn11138(m, b+148, 1473226)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto f
	}
	Fn46625(m, c, 3, r, s, d, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto I
	}
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bi {
		goto J
	}
	bj = *I(p.Add(a, u(s)))
	Fn9058(m, bj)
	a = m.M
J:
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bk {
		goto K
	}
	bl = *I(p.Add(a, u(r)))
	Fn9058(m, bl)
	a = m.M
K:
	t = Fn11138(m, b+196, 930682)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, base.MemoryEA(m, 20, 16043876, 4)))
	w = Fn11138(m, b+124, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto g
	}
	af = Fn12957(m, w, 0, 1534272, 25)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto h
	}
	ai = af + 8
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 4))) = bq
	e5 = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = e5
	*J(p.Add(a, u(af))) = 0
	*I(p.Add(a, u(ai))) = 0
	Fn46625(m, c, 4, t, b+136, d, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto L
	}
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 147, 1))))
	if -1 < bB {
		goto M
	}
	bC = *I(p.Add(a, v(u(b))+136))
	Fn9058(m, bC)
	a = m.M
M:
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bD {
		goto N
	}
	bE = *I(p.Add(a, u(w)))
	Fn9058(m, bE)
	a = m.M
N:
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bF {
		goto O
	}
	bG = *I(p.Add(a, u(t)))
	Fn9058(m, bG)
	a = m.M
O:
	x = Fn11138(m, b+196, 924401)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	y = Fn11138(m, b+112, 875180)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto i
	}
	Fn46625(m, c, 5, x, y, d, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto P
	}
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bQ {
		goto Q
	}
	bR = *I(p.Add(a, u(y)))
	Fn9058(m, bR)
	a = m.M
Q:
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bS {
		goto R
	}
	bT = *I(p.Add(a, u(x)))
	Fn9058(m, bT)
	a = m.M
R:
	z = Fn11138(m, b+196, 1032981)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	A = Fn11138(m, b+100, 870664)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto j
	}
	Fn46625(m, c, 6, z, A, d, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto S
	}
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < b3 {
		goto T
	}
	b4 = *I(p.Add(a, u(A)))
	Fn9058(m, b4)
	a = m.M
T:
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < b5 {
		goto U
	}
	b6 = *I(p.Add(a, u(z)))
	Fn9058(m, b6)
	a = m.M
U:
	B = Fn11138(m, b+196, 879185)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	C = Fn11138(m, b+88, 868772)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto k
	}
	Fn46625(m, c, 7, B, C, d, e)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto V
	}
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < cg {
		goto W
	}
	ch = *I(p.Add(a, u(C)))
	Fn9058(m, ch)
	a = m.M
W:
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < ci {
		goto X
	}
	cj = *I(p.Add(a, u(B)))
	Fn9058(m, cj)
	a = m.M
X:
	D = Fn11138(m, b+196, 983529)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	E = Fn11138(m, b+76, 868805)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto l
	}
	Fn46625(m, c, 8, D, E, d, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto Y
	}
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < ct {
		goto Z
	}
	cu = *I(p.Add(a, u(E)))
	Fn9058(m, cu)
	a = m.M
Z:
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cv {
		goto aa
	}
	cw = *I(p.Add(a, u(D)))
	Fn9058(m, cw)
	a = m.M
aa:
	F = Fn11138(m, b+196, 887795)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	G = Fn11138(m, b+64, 984166)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto m
	}
	Fn46625(m, c, 9, F, G, d, e)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto ab
	}
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cG {
		goto ac
	}
	cH = *I(p.Add(a, u(G)))
	Fn9058(m, cH)
	a = m.M
ac:
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cI {
		goto ad
	}
	cJ = *I(p.Add(a, u(F)))
	Fn9058(m, cJ)
	a = m.M
ad:
	H = Fn11138(m, b+196, 855965)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	K = Fn11138(m, b+52, 984135)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto n
	}
	Fn46625(m, c, 10, H, K, d, e)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto ae
	}
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cT {
		goto af
	}
	cU = *I(p.Add(a, u(K)))
	Fn9058(m, cU)
	a = m.M
af:
	cV = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cV {
		goto ag
	}
	cW = *I(p.Add(a, u(H)))
	Fn9058(m, cW)
	a = m.M
ag:
	L = Fn11138(m, b+196, 943119)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	N = Fn11138(m, b+40, 984191)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto o
	}
	Fn46625(m, c, 11, L, N, d, e)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto ah
	}
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < c6 {
		goto ai
	}
	c7 = *I(p.Add(a, u(N)))
	Fn9058(m, c7)
	a = m.M
ai:
	c8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < c8 {
		goto aj
	}
	c9 = *I(p.Add(a, u(L)))
	Fn9058(m, c9)
	a = m.M
aj:
	O = Fn11138(m, b+196, 855909)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	P = Fn11138(m, b+28, 984103)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto p
	}
	Fn46625(m, c, 12, O, P, d, e)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto ak
	}
	dj = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if -1 < dj {
		goto al
	}
	dk = *I(p.Add(a, u(P)))
	Fn9058(m, dk)
	a = m.M
al:
	dl = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	if -1 < dl {
		goto am
	}
	dm = *I(p.Add(a, u(O)))
	Fn9058(m, dm)
	a = m.M
am:
	Q = Fn11138(m, b+196, 966236)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	R = Fn11138(m, b+16, 983968)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto q
	}
	Fn46625(m, c, 13, Q, R, d, e)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto an
	}
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < dw {
		goto ao
	}
	dx = *I(p.Add(a, u(R)))
	Fn9058(m, dx)
	a = m.M
ao:
	dy = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if -1 < dy {
		goto ap
	}
	dz = *I(p.Add(a, u(Q)))
	Fn9058(m, dz)
	a = m.M
ap:
	T = Fn11138(m, b+196, 798041)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	U = Fn11138(m, b+4, 766470)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto r
	}
	Fn46625(m, c, 14, T, U, d, e)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto aq
	}
	dJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 11, 1))))
	if -1 < dJ {
		goto ar
	}
	dK = *I(p.Add(a, u(U)))
	Fn9058(m, dK)
	a = m.M
ar:
	dL = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if -1 < dL {
		goto as
	}
	dM = *I(p.Add(a, u(T)))
	Fn9058(m, dM)
	a = m.M
as:
	V = Fn11138(m, b+196, 966515)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	W = Fn11138(m, b+124, 1439473)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto s
	}
	ag = f + 72
	ah = f + 84
	Fn46625(m, c, 0, V, W, ag, ah)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto at
	}
	dW = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	if -1 < dW {
		goto au
	}
	dX = *I(p.Add(a, u(W)))
	Fn9058(m, dX)
	a = m.M
au:
	dY = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if -1 < dY {
		goto av
	}
	dZ = *I(p.Add(a, u(V)))
	Fn9058(m, dZ)
	a = m.M
av:
	X = Fn11138(m, b+196, 848234)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	Y = Fn11138(m, b+124, 1427261)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto t
	}
	Fn46625(m, c, 1, X, Y, ag, ah)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto aw
	}
	d9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 11, 1))))
	if -1 < d9 {
		goto ax
	}
	ea = *I(p.Add(a, u(Y)))
	Fn9058(m, ea)
	a = m.M
ax:
	eb = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	if -1 < eb {
		goto ay
	}
	ec = *I(p.Add(a, u(X)))
	Fn9058(m, ec)
	a = m.M
ay:
	Z = Fn11138(m, b+196, 966199)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	aa = Fn11138(m, b+124, 1437352)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto u
	}
	Fn46625(m, c, 2, Z, aa, ag, ah)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto az
	}
	em = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	if -1 < em {
		goto aA
	}
	en = *I(p.Add(a, u(aa)))
	Fn9058(m, en)
	a = m.M
aA:
	eo = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 11, 1))))
	if -1 < eo {
		goto aB
	}
	ep = *I(p.Add(a, u(Z)))
	Fn9058(m, ep)
	a = m.M
aB:
	ab = Fn11138(m, b+196, 966809)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ac = Fn11138(m, b+124, 1439145)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto v
	}
	aj = f + 96
	ak = f + 108
	Fn46625(m, c, 0, ab, ac, aj, ak)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto aC
	}
	ez = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 11, 1))))
	if -1 < ez {
		goto aD
	}
	eA = *I(p.Add(a, u(ac)))
	Fn9058(m, eA)
	a = m.M
aD:
	eB = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	if -1 < eB {
		goto aE
	}
	eC = *I(p.Add(a, u(ab)))
	Fn9058(m, eC)
	a = m.M
aE:
	ad = Fn11138(m, b+196, 966220)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ae = Fn11138(m, b+124, 1438677)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto w
	}
	Fn46625(m, c, 1, ad, ae, aj, ak)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto aF
	}
	eS = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
	if -1 < eS {
		goto aG
	}
	eT = *I(p.Add(a, u(ae)))
	Fn9058(m, eT)
	a = m.M
aG:
	eU = i(*S(p.Add(a, base.MemoryEA(m, v(u(ad)), 11, 1))))
	if -1 < eU {
		goto aH
	}
	eV = *I(p.Add(a, u(ad)))
	Fn9058(m, eV)
	a = m.M
aH:
	m.G0 = b + 208
	return f
b:
	return 0
a:
	eM = i(m.ExcTag)
	fD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eN = 11049396
	al = *I(p.Add(a, base.MemoryEA(m, 11049396, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = al
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(al+-60)), 0, 4)))
	eP = *I(p.Add(a, base.MemoryEA(m, 11049396, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+eO)), 0, 4))) = eP
	eQ = Fn46627(m, f+160)
	a = m.M
	eR = Fn46627(m, f+8)
	a = m.M
	{
		m.ExcTag = u(eM)
		m.ExcVals[0] = v(fD)
		m.ExcPending = 1
	}
	goto b
x:
	ar = i(m.ExcTag)
	eW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < as {
		goto aI
	}
	at = *I(p.Add(a, u(g)))
	Fn9058(m, at)
	a = m.M
aI:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(eW)
		m.ExcPending = 1
	}
	goto a
c:
	aC = i(m.ExcTag)
	eY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aD {
		goto aJ
	}
	aE = *I(p.Add(a, u(h)))
	Fn9058(m, aE)
	a = m.M
aJ:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(eY)
		m.ExcPending = 1
	}
	goto a
z:
	az = i(m.ExcTag)
	eX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aA {
		goto aK
	}
	aB = *I(p.Add(a, u(k)))
	Fn9058(m, aB)
	a = m.M
aK:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(eX)
		m.ExcPending = 1
	}
	goto c
d:
	aP = i(m.ExcTag)
	e0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aQ {
		goto aL
	}
	aR = *I(p.Add(a, u(l)))
	Fn9058(m, aR)
	a = m.M
aL:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(e0)
		m.ExcPending = 1
	}
	goto a
C:
	aM = i(m.ExcTag)
	eZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aN {
		goto aM
	}
	aO = *I(p.Add(a, u(n)))
	Fn9058(m, aO)
	a = m.M
aM:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(eZ)
		m.ExcPending = 1
	}
	goto d
e:
	a2 = i(m.ExcTag)
	e2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a3 {
		goto aN
	}
	a4 = *I(p.Add(a, u(o)))
	Fn9058(m, a4)
	a = m.M
aN:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(e2)
		m.ExcPending = 1
	}
	goto a
F:
	aZ = i(m.ExcTag)
	e1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < a0 {
		goto aO
	}
	a1 = *I(p.Add(a, u(q)))
	Fn9058(m, a1)
	a = m.M
aO:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(e1)
		m.ExcPending = 1
	}
	goto e
f:
	bf = i(m.ExcTag)
	e4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bg {
		goto aP
	}
	bh = *I(p.Add(a, u(r)))
	Fn9058(m, bh)
	a = m.M
aP:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(e4)
		m.ExcPending = 1
	}
	goto a
I:
	bc = i(m.ExcTag)
	e3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bd {
		goto aQ
	}
	be = *I(p.Add(a, u(s)))
	Fn9058(m, be)
	a = m.M
aQ:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(e3)
		m.ExcPending = 1
	}
	goto f
g:
	by = i(m.ExcTag)
	e8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bz {
		goto aR
	}
	bA = *I(p.Add(a, u(t)))
	Fn9058(m, bA)
	a = m.M
aR:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(e8)
		m.ExcPending = 1
	}
	goto a
h:
	bv = i(m.ExcTag)
	e7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bw {
		goto aS
	}
	bx = *I(p.Add(a, u(w)))
	Fn9058(m, bx)
	a = m.M
aS:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(e7)
		m.ExcPending = 1
	}
	goto g
L:
	bs = i(m.ExcTag)
	e6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 147, 1))))
	if -1 < bt {
		goto aT
	}
	bu = *I(p.Add(a, v(u(b))+136))
	Fn9058(m, bu)
	a = m.M
aT:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(e6)
		m.ExcPending = 1
	}
	goto h
i:
	bN = i(m.ExcTag)
	fa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bO {
		goto aU
	}
	bP = *I(p.Add(a, u(x)))
	Fn9058(m, bP)
	a = m.M
aU:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(fa)
		m.ExcPending = 1
	}
	goto a
P:
	bK = i(m.ExcTag)
	e9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bL {
		goto aV
	}
	bM = *I(p.Add(a, u(y)))
	Fn9058(m, bM)
	a = m.M
aV:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(e9)
		m.ExcPending = 1
	}
	goto i
j:
	b0 = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < b1 {
		goto aW
	}
	b2 = *I(p.Add(a, u(z)))
	Fn9058(m, b2)
	a = m.M
aW:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	goto a
S:
	bX = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bY {
		goto aX
	}
	bZ = *I(p.Add(a, u(A)))
	Fn9058(m, bZ)
	a = m.M
aX:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	goto j
k:
	cd = i(m.ExcTag)
	fe = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < ce {
		goto aY
	}
	cf = *I(p.Add(a, u(B)))
	Fn9058(m, cf)
	a = m.M
aY:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(fe)
		m.ExcPending = 1
	}
	goto a
V:
	ca = i(m.ExcTag)
	fd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < cb {
		goto aZ
	}
	cc = *I(p.Add(a, u(C)))
	Fn9058(m, cc)
	a = m.M
aZ:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(fd)
		m.ExcPending = 1
	}
	goto k
l:
	cq = i(m.ExcTag)
	fg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cr {
		goto a0
	}
	cs = *I(p.Add(a, u(D)))
	Fn9058(m, cs)
	a = m.M
a0:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(fg)
		m.ExcPending = 1
	}
	goto a
Y:
	cn = i(m.ExcTag)
	ff = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < co {
		goto a1
	}
	cp = *I(p.Add(a, u(E)))
	Fn9058(m, cp)
	a = m.M
a1:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(ff)
		m.ExcPending = 1
	}
	goto l
m:
	cD = i(m.ExcTag)
	fi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cE {
		goto a2
	}
	cF = *I(p.Add(a, u(F)))
	Fn9058(m, cF)
	a = m.M
a2:
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(fi)
		m.ExcPending = 1
	}
	goto a
ab:
	cA = i(m.ExcTag)
	fh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cB {
		goto a3
	}
	cC = *I(p.Add(a, u(G)))
	Fn9058(m, cC)
	a = m.M
a3:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(fh)
		m.ExcPending = 1
	}
	goto m
n:
	cQ = i(m.ExcTag)
	fk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cR {
		goto a4
	}
	cS = *I(p.Add(a, u(H)))
	Fn9058(m, cS)
	a = m.M
a4:
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(fk)
		m.ExcPending = 1
	}
	goto a
ae:
	cN = i(m.ExcTag)
	fj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cO {
		goto a5
	}
	cP = *I(p.Add(a, u(K)))
	Fn9058(m, cP)
	a = m.M
a5:
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(fj)
		m.ExcPending = 1
	}
	goto n
o:
	c3 = i(m.ExcTag)
	fm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < c4 {
		goto a6
	}
	c5 = *I(p.Add(a, u(L)))
	Fn9058(m, c5)
	a = m.M
a6:
	{
		m.ExcTag = u(c3)
		m.ExcVals[0] = v(fm)
		m.ExcPending = 1
	}
	goto a
ah:
	c0 = i(m.ExcTag)
	fl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < c1 {
		goto a7
	}
	c2 = *I(p.Add(a, u(N)))
	Fn9058(m, c2)
	a = m.M
a7:
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(fl)
		m.ExcPending = 1
	}
	goto o
p:
	dg = i(m.ExcTag)
	fo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dh = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	if -1 < dh {
		goto a8
	}
	di = *I(p.Add(a, u(O)))
	Fn9058(m, di)
	a = m.M
a8:
	{
		m.ExcTag = u(dg)
		m.ExcVals[0] = v(fo)
		m.ExcPending = 1
	}
	goto a
ak:
	dd = i(m.ExcTag)
	fn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	de = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if -1 < de {
		goto a9
	}
	df = *I(p.Add(a, u(P)))
	Fn9058(m, df)
	a = m.M
a9:
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(fn)
		m.ExcPending = 1
	}
	goto p
q:
	dt = i(m.ExcTag)
	fq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	du = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if -1 < du {
		goto ba
	}
	dv = *I(p.Add(a, u(Q)))
	Fn9058(m, dv)
	a = m.M
ba:
	{
		m.ExcTag = u(dt)
		m.ExcVals[0] = v(fq)
		m.ExcPending = 1
	}
	goto a
an:
	dq = i(m.ExcTag)
	fp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dr = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < dr {
		goto bb
	}
	ds = *I(p.Add(a, u(R)))
	Fn9058(m, ds)
	a = m.M
bb:
	{
		m.ExcTag = u(dq)
		m.ExcVals[0] = v(fp)
		m.ExcPending = 1
	}
	goto q
r:
	dG = i(m.ExcTag)
	fs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dH = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if -1 < dH {
		goto bc
	}
	dI = *I(p.Add(a, u(T)))
	Fn9058(m, dI)
	a = m.M
bc:
	{
		m.ExcTag = u(dG)
		m.ExcVals[0] = v(fs)
		m.ExcPending = 1
	}
	goto a
aq:
	dD = i(m.ExcTag)
	fr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dE = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 11, 1))))
	if -1 < dE {
		goto bd
	}
	dF = *I(p.Add(a, u(U)))
	Fn9058(m, dF)
	a = m.M
bd:
	{
		m.ExcTag = u(dD)
		m.ExcVals[0] = v(fr)
		m.ExcPending = 1
	}
	goto r
s:
	dT = i(m.ExcTag)
	fu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dU = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if -1 < dU {
		goto be
	}
	dV = *I(p.Add(a, u(V)))
	Fn9058(m, dV)
	a = m.M
be:
	{
		m.ExcTag = u(dT)
		m.ExcVals[0] = v(fu)
		m.ExcPending = 1
	}
	goto a
at:
	dQ = i(m.ExcTag)
	ft = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dR = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	if -1 < dR {
		goto bf
	}
	dS = *I(p.Add(a, u(W)))
	Fn9058(m, dS)
	a = m.M
bf:
	{
		m.ExcTag = u(dQ)
		m.ExcVals[0] = v(ft)
		m.ExcPending = 1
	}
	goto s
t:
	d6 = i(m.ExcTag)
	fw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	if -1 < d7 {
		goto bg
	}
	d8 = *I(p.Add(a, u(X)))
	Fn9058(m, d8)
	a = m.M
bg:
	{
		m.ExcTag = u(d6)
		m.ExcVals[0] = v(fw)
		m.ExcPending = 1
	}
	goto a
aw:
	d3 = i(m.ExcTag)
	fv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 11, 1))))
	if -1 < d4 {
		goto bh
	}
	d5 = *I(p.Add(a, u(Y)))
	Fn9058(m, d5)
	a = m.M
bh:
	{
		m.ExcTag = u(d3)
		m.ExcVals[0] = v(fv)
		m.ExcPending = 1
	}
	goto t
u:
	ej = i(m.ExcTag)
	fy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ek = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 11, 1))))
	if -1 < ek {
		goto bi
	}
	el = *I(p.Add(a, u(Z)))
	Fn9058(m, el)
	a = m.M
bi:
	{
		m.ExcTag = u(ej)
		m.ExcVals[0] = v(fy)
		m.ExcPending = 1
	}
	goto a
az:
	eg = i(m.ExcTag)
	fx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eh = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	if -1 < eh {
		goto bj
	}
	ei = *I(p.Add(a, u(aa)))
	Fn9058(m, ei)
	a = m.M
bj:
	{
		m.ExcTag = u(eg)
		m.ExcVals[0] = v(fx)
		m.ExcPending = 1
	}
	goto u
v:
	ew = i(m.ExcTag)
	fA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ex = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	if -1 < ex {
		goto bk
	}
	ey = *I(p.Add(a, u(ab)))
	Fn9058(m, ey)
	a = m.M
bk:
	{
		m.ExcTag = u(ew)
		m.ExcVals[0] = v(fA)
		m.ExcPending = 1
	}
	goto a
aC:
	et = i(m.ExcTag)
	fz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eu = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 11, 1))))
	if -1 < eu {
		goto bl
	}
	ev = *I(p.Add(a, u(ac)))
	Fn9058(m, ev)
	a = m.M
bl:
	{
		m.ExcTag = u(et)
		m.ExcVals[0] = v(fz)
		m.ExcPending = 1
	}
	goto v
w:
	eJ = i(m.ExcTag)
	fC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eK = i(*S(p.Add(a, base.MemoryEA(m, v(u(ad)), 11, 1))))
	if -1 < eK {
		goto bm
	}
	eL = *I(p.Add(a, u(ad)))
	Fn9058(m, eL)
	a = m.M
bm:
	{
		m.ExcTag = u(eJ)
		m.ExcVals[0] = v(fC)
		m.ExcPending = 1
	}
	goto a
aF:
	eG = i(m.ExcTag)
	fB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eH = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
	if -1 < eH {
		goto bn
	}
	eI = *I(p.Add(a, u(ae)))
	Fn9058(m, eI)
	a = m.M
bn:
	{
		m.ExcTag = u(eG)
		m.ExcVals[0] = v(fB)
		m.ExcPending = 1
	}
	goto w
}
func Fn51892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, dY, ak, dZ, bB, d0, bC, d1, aI, bD, X, d2, bE, bF, d3, bG i
	var bH, bI, bJ, bK, d4, d5, d6, d7, d8, d9, bL, ea, eb, al, aJ, Y i
	var ec, bM, ed, ee, aK, ef, eg, eh, x, ei, ej, ek, bN, bO, el, em i
	var en, bP, bQ, eo, ep, eq, Z, er, bR, es, et, aL, bS, eu, ev, ew i
	var bT, ex, ey, am, ez, bU, aa, eA, bV, eB, eC, aM, eD, eE, eF, aN i
	var eG, eH, bW, bX, eI, eJ, eK, ab, eL, bY, eM, eN, aO, bZ, eO, eP i
	var eQ, b0, b1, eR, eS, ac, eT, b2, eU, eV, s, eW, an, eX, eY, C i
	var eZ, c, ao, aP, b3, ap, b4, b5, b6, b7, e0, b8, b9, ca, e1, t i
	var cb, w, e, ad, aQ, cc, aq, aR, cd, ce, cf, e2, y, cg, ch, ae i
	var ci, e3, e4, aS, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu i
	var cv, cw, cx, cy, o, q, aT, cz, cA, aU, ar, cB, cC, e5, e6, aV i
	var e7, af, e8, cD, e9, fa, N, fb, f, k, cE, cF, cG, cH, cI, cJ i
	var fc, aW, fd, aX, fe, aY, ff, cK, cL, cM, aZ, a0, cN, as, fg, cO i
	var fh, cP, fi, a1, fj, a2, fk, ag, fl, fm, fn, cQ, a3, a4, fo, fp i
	var O, fq, at, fr, cR, cS, a5, a6, fs, ft, cT, cU, fu, fv, a7, cV i
	var fw, fx, fy, fz, fA, g, P, a8, au, n, cW, cX, cY, cZ, fB, ah i
	var a9, c0, c1, fC, ba, c2, fD, c3, c4, av, fE, c5, c6, c7, bb, c8 i
	var fF, c9, fG, fH, fI, fJ, z, E, da, db, fK, fL, fM, fN, dc, fO i
	var aw, fP, fQ, A, F, dd, de, fR, fS, fT, fU, l, df, fV i
	var fW, fX, dg, fY, fZ, dh, bc, di, bd, dj, G, dk, dl, be, dm, dn j
	var do, dp, Q, dq, R, bf, dr, bg, K, bh, ds, dt, du, bi, bj, bk j
	var bl, dv, dw, r, dx, dy, dz, dA, ax, dB, dC, dD, dE, dF, bm, ai j
	var U, dG, dH, bn, bo, dI, ay, dJ, dK, dL, az, bp, bq, br, aA, aB j
	var bs, bt, dM, bu, dN, bv, V, f0, bw, aC, dO, dP, dQ, dR, aj, aD j
	var bx, aE, f1, W, by, bz, dS, dT, dU, dV, aF, aG, bA, dW j
	var aH, dX d
	_ = e0
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	switch L & 7 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	default:
	}
	if L&512 == 0 {
		goto u
	}
	aH = *D(p.Add(a, u(l0)))
	Fn51894(m, l1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bc = base.I64_reinterpret_f64(aH)
	di = 9218868437227405312
	if bc&di == di {
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	b2 = *I(p.Add(a, v(u(ac))+12))
	if 24 < eT-b2 {
		s = b2
		goto v
	}
	Fn17613(m, ac, 25)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *I(p.Add(a, v(u(ac))+12))
	s = eV
v:
	*I(p.Add(a, v(u(ac))+12)) = s + 25
	if base.F64_ne(aH, d(0)) != 0 {
		goto w
	}
	if -1 < bc {
		an = s
		goto x
	}
	eW = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(eW)
	an = s + 1
x:
	eX = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 2, 1))) = b(eX)
	eY = 11824
	*H(p.Add(a, u(an))) = h(eY)
	l = an + 3
b:
	df = *I(p.Add(a, u(l1)))
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 12, 4)))
	*I(p.Add(a, v(u(df))+12)) = fV + (l - s) + -25
e:
	return 1
h:
	return 0
t:
	eP = *I(p.Add(a, v(u(l0))+16))
	fY = *J(p.Add(a, u(l0)))
	fZ = j(*S(p.Add(a, v(u(l0))+21)))
	Fn51894(m, l1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	b0 = L & 4096
	if b0 != 0 {
		goto y
	}
	b1 = eP
z:
	if b0 != 0 {
		goto A
	}
	dh = fY
B:
	Fn51897(m, l1, b1, dh)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto e
s:
	Fn51894(m, l1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	bT = *I(p.Add(a, v(u(l1))+16))
	if 7 < ew-bT {
		am = bT
		goto C
	}
	Fn51896(m, l1+4)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *I(p.Add(a, v(u(l1))+16))
	am = ey
C:
	*I(p.Add(a, v(u(l1))+16)) = am + 8
	ez = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 1))) = b(ez)
	bU = 0
	*I(p.Add(a, u(am))) = bU
	aa = *I(p.Add(a, u(l1)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	bV = *I(p.Add(a, v(u(aa))+12))
	if bU < eA-bV {
		aM = bV
		goto D
	}
	Fn17613(m, aa, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *I(p.Add(a, v(u(aa))+12))
	aM = eC
D:
	*I(p.Add(a, v(u(aa))+12)) = aM + 1
	eD = 91
	*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))) = b(eD)
	eE = *I(p.Add(a, u(l0)))
	if eE == 0 {
		goto E
	}
	eF = *I(p.Add(a, v(u(l0))+16))
	aN = eF
F:
	eG = Fn51892(m, aN, l1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto h
	}
	bW = 24
	bX = aN + bW
	eI = *I(p.Add(a, v(u(l0))+16))
	eJ = *I(p.Add(a, u(l0)))
	if bX != eI+eJ*bW {
		aN = bX
		goto F
	}
E:
	eK = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l1))+16)) = eK + -8
	ab = *I(p.Add(a, u(l1)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	bY = *I(p.Add(a, v(u(ab))+12))
	if 0 < eL-bY {
		aO = bY
		goto G
	}
	Fn17613(m, ab, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *I(p.Add(a, v(u(ab))+12))
	aO = eN
G:
	bZ = 1
	*I(p.Add(a, v(u(ab))+12)) = aO + bZ
	eO = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))) = b(eO)
	return bZ
r:
	Fn51894(m, l1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	bL = *I(p.Add(a, v(u(l1))+16))
	if 7 < d9-bL {
		al = bL
		goto H
	}
	Fn51896(m, l1+4)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *I(p.Add(a, v(u(l1))+16))
	al = eb
H:
	*I(p.Add(a, v(u(l1))+16)) = al + 8
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 1))) = b(aJ)
	*I(p.Add(a, u(al))) = aJ
	Y = *I(p.Add(a, u(l1)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	bM = *I(p.Add(a, v(u(Y))+12))
	if aJ < ec-bM {
		aK = bM
		goto I
	}
	Fn17613(m, Y, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *I(p.Add(a, v(u(Y))+12))
	aK = ee
I:
	*I(p.Add(a, v(u(Y))+12)) = aK + 1
	ef = 123
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(ef)
	eg = *I(p.Add(a, u(l0)))
	if eg == 0 {
		goto J
	}
	eh = *I(p.Add(a, v(u(l0))+16))
	x = eh
K:
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 4)))
	fW = j(*S(p.Add(a, base.MemoryEA(m, v(u(x+21)), 0, 1))))
	ej = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+22)), 0, 2))))
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	Fn51894(m, l1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bN = ej & 4096
	if bN != 0 {
		goto L
	}
	bO = ei
M:
	if bN != 0 {
		goto N
	}
	dg = fX
O:
	Fn51897(m, l1, bO, dg)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = Fn51892(m, x+24, l1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto h
	}
	bP = 48
	bQ = x + bP
	eo = *I(p.Add(a, v(u(l0))+16))
	ep = *I(p.Add(a, u(l0)))
	if bQ != eo+ep*bP {
		x = bQ
		goto K
	}
J:
	eq = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l1))+16)) = eq + -8
	Z = *I(p.Add(a, u(l1)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	bR = *I(p.Add(a, v(u(Z))+12))
	if 0 < er-bR {
		aL = bR
		goto P
	}
	Fn17613(m, Z, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *I(p.Add(a, v(u(Z))+12))
	aL = et
P:
	bS = 1
	*I(p.Add(a, v(u(Z))+12)) = aL + bS
	eu = 125
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(eu)
	return bS
q:
	Fn51894(m, l1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	Fn51895(m, l1, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	return 1
p:
	Fn51894(m, l1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn51895(m, l1, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto e
o:
	Fn51894(m, l1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	bB = *I(p.Add(a, v(u(ak))+12))
	if 3 < dZ-bB {
		aI = bB
		bD = ak
		goto Q
	}
	Fn17613(m, ak, 4)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bC = *I(p.Add(a, u(l1)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 12, 4)))
	aI = d1
	bD = bC
Q:
	X = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bD)), 12, 4))) = aI + X
	d2 = 110
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))) = b(d2)
	bE = *I(p.Add(a, u(l1)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 12, 4)))
	*I(p.Add(a, v(u(bE))+12)) = bF + X
	d3 = 117
	*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))) = b(d3)
	bG = *I(p.Add(a, u(l1)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 12, 4)))
	*I(p.Add(a, v(u(bG))+12)) = bH + X
	bI = 108
	*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))) = b(bI)
	bJ = *I(p.Add(a, u(l1)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 12, 4)))
	*I(p.Add(a, v(u(bJ))+12)) = bK + X
	*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))) = b(bI)
	return X
a:
	return 0
L:
	bO = x
	goto M
N:
	dg = 21 - fW
	goto O
y:
	b1 = l0
	goto z
A:
	dh = 21 - fZ
	goto B
f:
	a8 = P - b7
	au = a8 + 348
	n = au + g
	if au < 0 {
		goto i
	}
	if 21 < n {
		goto i
	}
	if au == 0 {
		goto j
	}
	cW = g + 1
	if cW < n {
		goto R
	}
	cX = cW
S:
	cY = cX - g
	if cY == 0 {
		goto j
	}
	base.MemoryFill(m, c+g, i(48), cY)
j:
	cZ = c + n
	fB = 12334
	*H(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 2))) = h(fB)
	l = cZ + 2
	goto b
g:
	g = ar
	P = aS
	goto f
u:
	if L&32 == 0 {
		goto T
	}
	aV = *I(p.Add(a, u(l0)))
	Fn51894(m, l1)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	cD = *I(p.Add(a, v(u(af))+12))
	if 10 < e8-cD {
		N = cD
		goto U
	}
	Fn17613(m, af, 11)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *I(p.Add(a, v(u(af))+12))
	N = fa
U:
	*I(p.Add(a, v(u(af))+12)) = N + 11
	if aV <= -1 {
		goto V
	}
	f = aV
	k = N
W:
	if 9999 < u(f) {
		goto X
	}
	cE = 65535
	cF = 100
	cG = base.I32_div_u_s(f&cE, cF)
	cH = 1
	cI = cG << (uint(cH) % 32)
	cJ = (f - cG*cF) & cE << (uint(cH) % 32)
	if u(f) < 1000 {
		goto Y
	}
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(fc)
	aW = k + 1
Z:
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(fd)
	aX = aW + 1
aa:
	fe = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))) = b(fe)
	aY = aX + 1
ab:
	ff = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(ff)
	a7 = aY + 1
k:
	cV = *I(p.Add(a, u(l1)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 12, 4)))
	*I(p.Add(a, v(u(cV))+12)) = fw + (a7 - N) + -11
	goto e
w:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if base.F64_lt(aH, d(0)) == 0 {
		bd = bc
		c = s
		goto ac
	}
	eZ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(eZ)
	bd = base.I64_reinterpret_f64(aH) ^ j(-9223372036854775807-1)
	c = s + 1
ac:
	dj = bd & 4503599627370495
	ao = base.I32_wrap_i64(j(v(bd)>>52)) & 2047
	if ao != 0 {
		goto ad
	}
	G = dj
ae:
	dk = 1
	dl = G << (uint(dk) % 64)
	be = dl | dk
	if ao != 0 {
		goto af
	}
	aP = -1074
ag:
	b3 = aP + -1
	if ao == 0 {
		goto ah
	}
	ap = b3
	dn = be
ai:
	dX = base.F64_add(base.F64_mul(base.F64_convert_i32_s(-51-ap), d(0.30102999566398114)), d(347))
	b4 = base.I32_trunc_sat_f64_s(dX)
	b5 = 3
	b6 = (base.F64_gt(dX, base.F64_convert_i32_s(b4))+b4)>>(uint(b5)%32) + 1
	b7 = b6 << (uint(b5) % 32)
	do = *J(p.Add(a, base.MemoryEA(m, v(u(b7)), 11136752, 8)))
	dp = 4294967295
	Q = do & dp
	dq = G << (uint(base.I64_clz(G)) % 64)
	R = 32
	bf = j(v(dq) >> (uint(R) % 64))
	dr = Q * bf
	bg = j(v(dr) >> (uint(R) % 64))
	K = j(v(do) >> (uint(R) % 64))
	bh = K * bf
	ds = 4294967294
	dt = dq & ds
	du = K * dt
	bi = j(v(du) >> (uint(R) % 64))
	bj = dr & dp
	bk = j(v(Q*dt) >> (uint(R) % 64))
	bl = du & ds
	e0 = base.B2i32(G == 4503599627370496)
	if G == 4503599627370496 {
		goto aj
	}
	dv = dl + -1
ak:
	if G == 4503599627370496 {
		goto al
	}
	b8 = b3
am:
	b9 = 10
	dw = dv << (uint(base.I64_extend_i32_u(b8-ap+b9)) % 64)
	r = 32
	dx = j(v(dw) >> (uint(r) % 64))
	dy = dx * Q
	dz = j(v(dy) >> (uint(r) % 64))
	dA = dx * K
	ax = 4294967295
	dB = dw & ax
	dC = dB * K
	dD = j(v(dC) >> (uint(r) % 64))
	dE = dy&ax + j(v(dB*Q)>>(uint(r)%64)) + dC&ax
	dF = 2147483648
	bm = -1
	ca = 1
	e1 = i(*T(p.Add(a, base.MemoryEA(m, v(u(b6<<(uint(ca)%32))), 11137456, 2))))
	ai = base.I64_extend_i32_u(-54 - (ap + e1))
	U = j(1) << (uint(ai) % 64)
	dG = U + bm
	dH = dn << 10
	bn = j(v(dH) >> (uint(r) % 64))
	bo = K * bn
	dI = Q * bn
	ay = j(v(dI) >> (uint(r) % 64))
	dJ = 4294966272
	dK = dH & dJ
	dL = K * dK
	az = j(v(dL) >> (uint(r) % 64))
	bp = dI & ax
	bq = j(v(Q*dK) >> (uint(r) % 64))
	br = dL & dJ
	aA = bo + ay + az + j(v(bp+bq+br+dF)>>(uint(r)%64)) + bm
	t = base.I32_wrap_i64(j(v(aA) >> (uint(ai) % 64)))
	if u(t) < u(b9) {
		w = ca
		goto d
	}
	if 100 <= u(t) {
		goto an
	}
	w = 2
d:
	aB = aA - (bg + bh + bi + j(v(bj+bk+bl+2147483648)>>(uint(R)%64)))
	bs = aA + (dz + dA + dD + j(v(dE+dF)>>(uint(r)%64)) ^ bm)
	bt = aA & dG
	e = t
	ad = 0
	aQ = w
	cc = w<<3 + 11137632
ao:
	if 0 < aQ {
		goto ap
	}
	aq = ad
	aR = 1
	dM = bt
	cd = 11137632
	bu = bs
aq:
	dN = dM * 10
	ce = base.I32_wrap_i64(j(v(dN) >> (uint(ai) % 64)))
	if ce&255 != 0 {
		goto ar
	}
	cf = 0
	if aq == cf {
		y = cf
		goto as
	}
ar:
	e2 = ce + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c+aq)), 0, 1))) = b(e2)
	y = aq + 1
as:
	cg = aR + -1
	ch = cd + 8
	bv = bu * 10
	V = dN & dG
	if v(bv) <= v(V) {
		aq = y
		aR = cg
		dM = V
		cd = ch
		bu = bv
		goto aq
	}
	if cg < -18 {
		bw = 0
		goto at
	}
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8)))
	bw = f0
at:
	ae = aR + -2
	if v(bv-V) < v(U) {
		g = y
		P = ae
		goto f
	}
	aC = bw * aB
	if v(aC) <= v(V) {
		g = y
		P = ae
		goto f
	}
	dO = 0
	dP = 2147483648
	dQ = 32
	dR = U + V
	ci = c + y + -1
	aj = dR
	aD = dO
au:
	if v(aj) < v(aC) {
		goto av
	}
	if v(aC-V+aD) <= v(dO-bw*(bi+bg+j(v(bk+bl+bj+dP)>>(uint(dQ)%64))+bh^-1+(az+ay+j(v(bq+br+bp+dP)>>(uint(dQ)%64))+bo))+aj) {
		g = y
		P = ae
		goto f
	}
av:
	e3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))))
	e4 = e3 + -1
	*B(p.Add(a, u(ci))) = b(e4)
	if v(aC) <= v(aj) {
		g = y
		P = ae
		goto f
	}
	if v(U) <= v(bu*10-dR+aD) {
		aj = aj + U
		aD = aD - U
		goto au
	}
	g = y
	P = ae
	goto f
ad:
	G = dj | 4503599627370496
	goto ae
af:
	aP = ao + -1075
	goto ag
ah:
	dm = base.I64_clz(be & 9007199254740991)
	ap = -1065 - base.I32_wrap_i64(dm)
	dn = be << (uint(53-(dm^63)) % 64)
	goto ai
aj:
	dv = 18014398509481983
	goto ak
al:
	b8 = aP + -2
	goto am
an:
	if !(1000 <= u(t)) {
		w = 3
		goto d
	}
	if !(10000 <= u(t)) {
		w = 4
		goto d
	}
	if !(100000 <= u(t)) {
		w = 5
		goto d
	}
	if !(1000000 <= u(t)) {
		w = 6
		goto d
	}
	if !(10000000 <= u(t)) {
		w = 7
		goto d
	}
	if u(t) < 100000000 {
		goto aw
	}
	cb = 9
ax:
	w = cb
	goto d
aw:
	cb = 8
	goto ax
ay:
	if v(aB) <= v(aE) {
		goto g
	}
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 8)))
	W = f1 << (uint(ai) % 64)
	if v(bs-aE) < v(W) {
		goto g
	}
	by = 2147483648
	bz = 32
	dS = j(v(bq+br+bp+by) >> (uint(bz) % 64))
	dT = bt + W
	dU = dT + bx
	dV = bi + bg + j(v(bk+bl+bj+by)>>(uint(bz)%64))
	cC = c + ar + -1
	aF = dU
	aG = az + ay + dS + bo
	bA = dV + dT + K*(bf-bn) - az - ay - dS + bx + 1
az:
	if v(aF) < v(aB) {
		goto aA
	}
	if v(dV+bh+aE^-1+aG) <= v(bA) {
		goto g
	}
aA:
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 1))))
	e6 = e5 + -1
	*B(p.Add(a, u(cC))) = b(e6)
	if v(aB) <= v(aF) {
		goto g
	}
	if v(-2-(dz+dD+j(v(dE+by)>>(uint(bz)%64))+dA+dU)+aG) < v(W) {
		goto g
	}
	aF = aF + W
	aG = aG - W
	bA = bA + W
	goto az
ap:
	aS = aQ + -1
	switch aS {
	case 0:
		o = e
		q = 0
		goto c
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	case 8:
		goto aI
	default:
		aT = e
	}
aJ:
	if ad != 0 {
		cz = aT
		cA = 48
		goto l
	}
	aU = aT
	ar = 0
aK:
	cB = cc + -8
	bx = base.I64_extend_i32_u(aU) << (uint(ai) % 64)
	aE = bx + bt
	if v(bs) < v(aE) {
		e = aU
		ad = ar
		aQ = aS
		cc = cB
		goto ao
	}
	goto ay
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+ad)), 0, 1))) = b(cA)
	aU = cz
	ar = ad + 1
	goto aK
aL:
	cz = q
	cA = o + 48
	goto l
c:
	if o != 0 {
		goto aL
	}
	aT = q
	goto aJ
aB:
	cx = 10
	cy = base.I32_div_u_s(e, cx)
	o = cy
	q = e - cy*cx
	goto c
aC:
	cv = 100
	cw = base.I32_div_u_s(e, cv)
	o = cw
	q = e - cw*cv
	goto c
aD:
	ct = 1000
	cu = base.I32_div_u_s(e, ct)
	o = cu
	q = e - cu*ct
	goto c
aE:
	cr = 10000
	cs = base.I32_div_u_s(e, cr)
	o = cs
	q = e - cs*cr
	goto c
aF:
	cp = 100000
	cq = base.I32_div_u_s(e, cp)
	o = cq
	q = e - cq*cp
	goto c
aG:
	cn = 1000000
	co = base.I32_div_u_s(e, cn)
	o = co
	q = e - co*cn
	goto c
aH:
	cl = 10000000
	cm = base.I32_div_u_s(e, cl)
	o = cm
	q = e - cm*cl
	goto c
aI:
	cj = 100000000
	ck = base.I32_div_u_s(e, cj)
	o = ck
	q = e - ck*cj
	goto c
T:
	if L&64 == 0 {
		goto aM
	}
	fx = *I(p.Add(a, u(l0)))
	Fn51898(m, l1, fx)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto e
V:
	fb = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(fb)
	f = 0 - aV
	k = N + 1
	goto W
X:
	if 99999999 < u(f) {
		goto aN
	}
	cK = 10000
	cL = base.I32_div_u_s(f, cK)
	cM = f - cL*cK
	aZ = 65535
	a0 = 100
	cN = base.I32_div_u_s(cM&aZ, a0)
	as = 1
	fg = base.I32_div_u_s(f, i(1000000))
	cO = fg << (uint(as) % 32)
	fh = base.I32_rem_u_s(cL&aZ, a0)
	cP = fh << (uint(as) % 32)
	if u(f) < 10000000 {
		goto aO
	}
	fi = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(fi)
	a1 = k + 1
aP:
	fj = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))) = b(fj)
	a2 = a1 + 1
aQ:
	fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))) = b(fk)
	ag = a2 + 1
aR:
	fl = i(*H(p.Add(a, base.MemoryEA(m, v(u((cM-cN*a0)&aZ<<(uint(as)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 3, 2))) = h(fl)
	fm = i(*H(p.Add(a, base.MemoryEA(m, v(u(cN<<(uint(as)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(ag))+1)) = h(fm)
	fn = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 10039569, 1))))
	*B(p.Add(a, u(ag))) = b(fn)
	a7 = ag + 5
	goto k
aS:
	if u(f) < 10 {
		aY = k
		goto ab
	}
	aX = k
	goto aa
Y:
	if u(f) < 100 {
		goto aS
	}
	aW = k
	goto Z
aN:
	cQ = 100000000
	a3 = base.I32_div_u_s(f, cQ)
	a4 = f - a3*cQ
	if u(f) < 1000000000 {
		goto aT
	}
	fo = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3<<1)), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(fo)
	O = k + 2
aU:
	fq = base.I32_div_u_s(a4, i(1000000))
	at = 1
	fr = i(*H(p.Add(a, base.MemoryEA(m, v(u(fq<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))) = h(fr)
	cR = 10000
	cS = base.I32_div_u_s(a4, cR)
	a5 = 65535
	a6 = 100
	fs = base.I32_rem_u_s(cS&a5, a6)
	ft = i(*H(p.Add(a, base.MemoryEA(m, v(u(fs<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 2, 2))) = h(ft)
	cT = a4 - cS*cR
	cU = base.I32_div_u_s(cT&a5, a6)
	fu = i(*H(p.Add(a, base.MemoryEA(m, v(u(cU<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 2))) = h(fu)
	fv = i(*H(p.Add(a, base.MemoryEA(m, v(u((cT-cU*a6)&a5<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 6, 2))) = h(fv)
	a7 = O + 8
	goto k
aV:
	if u(f) < 100000 {
		ag = k
		goto aR
	}
	a2 = k
	goto aQ
aO:
	if u(f) < 1000000 {
		goto aV
	}
	a1 = k
	goto aP
aT:
	fp = a3 | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(fp)
	O = k + 1
	goto aU
aM:
	dW = *J(p.Add(a, u(l0)))
	if L&128 == 0 {
		goto aW
	}
	Fn51899(m, l1, dW)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto e
aW:
	Fn51900(m, l1, dW)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto e
i:
	ah = n + -1
	if 20 < u(ah) {
		goto aX
	}
	a9 = c + n
	c0 = n + 1
	c1 = -348 - a8
	if c1 == 0 {
		goto aY
	}
	base.MemoryCopy(m, c+c0, a9, c1)
aY:
	fC = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))) = b(fC)
	if -1 < au+C {
		goto aZ
	}
	if C < 2 {
		goto m
	}
	ba = n + C
a0:
	c2 = c + ba
	fD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 1))))
	if fD != 48 {
		goto a1
	}
	c3 = ba + -1
	if c3 <= c0 {
		goto m
	}
	ba = c3
	goto a0
R:
	cX = n
	goto S
aX:
	c4 = 5
	if u(c4) < u(n+c4) {
		goto a2
	}
	av = 2 - n
	if g == 0 {
		goto a3
	}
	base.MemoryCopy(m, c+av, c, g)
a3:
	fE = 11824
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(fE)
	if -1 < n {
		goto n
	}
	c5 = 3
	if u(c5) < u(av) {
		goto a4
	}
	c6 = c5
a5:
	c7 = c6 + -2
	if c7 == 0 {
		goto n
	}
	base.MemoryFill(m, c+2, i(48), c7)
n:
	if -348-a8 <= C {
		goto a6
	}
	if C < 2 {
		goto a7
	}
	bb = C + 2
a8:
	c8 = c + bb
	fF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c8+-1)), 0, 1))))
	if fF != 48 {
		l = c8
		goto b
	}
	c9 = bb + -1
	if 4 <= c9 {
		bb = c9
		goto a8
	}
a7:
	l = c + 3
	goto b
aZ:
	l = c + g + 1
	goto b
m:
	l = a9 + 2
	goto b
a1:
	l = c2 + 1
	goto b
a2:
	if 0-C <= n {
		goto a9
	}
	fG = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(fG)
	fH = 11824
	*H(p.Add(a, u(c))) = h(fH)
	l = c + 3
	goto b
a4:
	c6 = av
	goto a5
a6:
	l = c + g + av
	goto b
a9:
	if g != 1 {
		goto ba
	}
	fI = 101
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(fI)
	if ah <= -1 {
		goto bb
	}
	z = c + 2
	E = ah
bc:
	if u(E) < 100 {
		goto bd
	}
	da = 100
	db = base.I32_div_u_s(E, da)
	fK = db + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(fK)
	fL = i(*H(p.Add(a, base.MemoryEA(m, v(u((E-db*da)<<1)), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 2))) = h(fL)
	l = z + 3
	goto b
ba:
	dc = g + -1
	if dc == 0 {
		goto be
	}
	base.MemoryCopy(m, c+2, c+1, dc)
be:
	fO = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(fO)
	aw = c + g
	fP = 101
	*B(p.Add(a, base.MemoryEA(m, v(u(aw+1)), 0, 1))) = b(fP)
	if ah <= -1 {
		goto bf
	}
	A = aw + 2
	F = ah
bg:
	if u(F) < 100 {
		goto bh
	}
	dd = 100
	de = base.I32_div_u_s(F, dd)
	fR = de + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(fR)
	fS = i(*H(p.Add(a, base.MemoryEA(m, v(u((F-de*dd)<<1)), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 2))) = h(fS)
	l = A + 3
	goto b
bb:
	fJ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(fJ)
	z = c + 3
	E = 1 - n
	goto bc
bd:
	if !(u(E) < 10) {
		fM = i(*H(p.Add(a, base.MemoryEA(m, v(u(E<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))) = h(fM)
		l = z + 2
		goto b
	}
	fN = E | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(fN)
	l = z + 1
	goto b
bf:
	fQ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aw+2)), 0, 1))) = b(fQ)
	A = aw + 3
	F = 1 - n
	goto bg
bh:
	if !(u(F) < 10) {
		fT = i(*H(p.Add(a, base.MemoryEA(m, v(u(F<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))) = h(fT)
		l = A + 2
		goto b
	}
	fU = F | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(fU)
	l = A + 1
	goto b
}
func Fn54772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b2, c, b3, R, aH, x, aI, b4, b5, aJ, b6, aK, aL, b7, b8, b9 i
	var ca, cb, aM, aN, y, cc, cd, ce, aO, cf, cg, ch, ci, cj, aa, aP i
	var s, ck, aQ, ab, cl, cm, cn, z, f, d, ac, A, aR, aS, co, cp i
	var cq, aT, aU, cr, cs, ct, C, aV, ad, aW, aX, cu, cv, ae, af, q i
	var aY, aZ, cw, cx, cy, cz, a0, cA, cB, cC, cD, S, cE, cF, cG, a1 i
	var cH, cI, T, a2, ag, a3, a4, ah, a5, a6, cJ, cK, ai, aj, l, ak i
	var cL, cM, a7, cN, cO, cP, cQ, a8, cR, a9, g, V, cS, ba, bb, D i
	var cT, bc, bd, cU, E, al, cV, cW, cX, cY, F, cZ, c0, G, c1, c2 i
	var r, c3, c4, be, bf, bg, bh, c5, am, an, W, X, c6, bi, c7, bj i
	var c8, ao, Y, c9, da, bk, bl, K, db, dc, dd, bm, bn, de, ap, df i
	var dg, dh, di, dj, dk, dl, dm, dn, do, bo, dp, bp, dq, bq, aq, dr i
	var ds, dt, br, du, dv, dw, bs, ar, dx, bt, dy, as, dz, dA, dB, dC i
	var dD, dE, bu, dF, bv, dG, bw, dH, bx, L, dI, at, Z, by, au, av i
	var dJ, dK, bz, dL, dM, aw, bA, dN, dO, ax, bB, bC, ay, az, bD, dP i
	var dQ, dR, bE, dS, dT, bF, dU, bG, bH, bI, dV, dW, dX, dY, dZ, d0 i
	var d1, bJ, d2, aA, bK, d3, d4, d5, d6, bL, d7, d8, d9, bM, ea, eb i
	var ec, ed, ee, ef, aB, eg, n, eh, ei, ej, ek, el, bN, em, en, eo i
	var ep, eq, er, es, et, eu, ev, ew, bO, bP, ex, ey, e, aC, N, bQ i
	var bR, ez, eA, eB, bS, bT, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL i
	var eM, bU, bV, eN, O, aD, bW, eO, aE, bX, eP, eQ, eR, eS, eT, eU i
	var eV, P, eW, bY, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bZ, e6, e7 i
	var e8 i
	var o, Q, aF, b0, t, e9, fa, fb, fc, fd, fe, ff, fg, aG, fh, fi j
	var fj, fk, fl, b1, fm, w, fn, fo, fp, fq j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b4, b7, cd, co, cr, dg, di, dk, du, d3, eq, et, ex, ez, eC, eF
	_, _, _, _ = eJ, eQ, e2, e7
	b2 = m.G0
	c = b2 - 1744
	m.G0 = c
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if 2 <= u(b3) {
		goto n
	}
	o = *J(p.Add(a, u(l1)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aH = c + 456
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = Q
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+464)), 0, 4))) = x
	aI = c + 468
	*I(p.Add(a, u(aH))) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 988, 4))) = x
	*J(p.Add(a, v(u(c))+980)) = Q
	*I(p.Add(a, v(u(c))+452)) = aI
	b4 = 460
	b5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(460), 4)))))
	aJ = 1
	b6 = b5 + aJ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(460), 4))), u(b6))
	aK = c + 1000
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1008)), 0, 4))) = x
	aL = c + 1012
	*I(p.Add(a, u(aK))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 992, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1532, 4))) = x
	*J(p.Add(a, v(u(c))+1524)) = Q
	*I(p.Add(a, v(u(c))+996)) = aL
	b7 = 1004
	b8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1004), 4)))))
	b9 = b8 + aJ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1004), 4))), u(b9))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1540, 4))) = x
	*B(p.Add(a, v(u(c))+1538)) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1552, 4))) = x
	base.MemoryFill(m, c+280, i(0), i(63))
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+352)), 0, 8))) = aF
	ca = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+372)), 0, 1))) = b(ca)
	*J(p.Add(a, v(u(c))+344)) = aF
	*J(p.Add(a, v(u(c))+364)) = aF
	cb = 1
	*B(p.Add(a, v(u(c))+360)) = b(cb)
	base.MemoryFill(m, c+376, i(0), i(60))
	aM = *I(p.Add(a, u(l0)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 320, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 44, 4)))
	cc = i(*B(p.Add(a, v(u(aN))+36)))
	if cc&8 != 0 {
		goto o
	}
	cd = Fn54765(m, aM, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
o:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 248, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	if cf != 0 {
		goto p
	}
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e6 = i(m.ExcTag)
	fq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e7 = Fn53157(m, c+448)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto b
	}
	{
		m.ExcTag = u(e6)
		m.ExcVals[0] = v(fq)
		m.ExcPending = 1
	}
b:
	return
c:
	Fn57561(m, c+448)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *I(p.Add(a, v(u(c))+420))
	Fn9058(m, eM)
	a = m.M
	bU = 0
	*I(p.Add(a, v(u(c))+420)) = bU
	bV = *I(p.Add(a, v(u(c))+356))
	if bV == bU {
		goto q
	}
	Fn54401(m, bV, 1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+356)) = 0
q:
	O = 0
	*I(p.Add(a, v(u(c))+376)) = O
	*I(p.Add(a, v(u(c))+296)) = O
	*I(p.Add(a, v(u(c))+288)) = O
	*B(p.Add(a, v(u(c))+372)) = b(O)
	*I(p.Add(a, v(u(c))+416)) = O
	*I(p.Add(a, v(u(c))+408)) = O
	*I(p.Add(a, v(u(c))+368)) = 8
	aD = *I(p.Add(a, v(u(c))+444))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	Fn59059(m, aD)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if bW == 0 {
		goto r
	}
	aE = bW
s:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	Fn59057(m, aD, aE)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if bX != 0 {
		aE = bX
		goto s
	}
r:
	eQ = Fn53157(m, c+448)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+52)) = 3083
	*I(p.Add(a, v(u(c))+48)) = 505868
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 320, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(eS)), 44, 4)))
	fo = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+32)) = fo
	Fn52839(m, eT+176, c+32)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto b
	}
	eV = *I(p.Add(a, v(u(R))+320))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 44, 4)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 308, 4)))
	bY = 1
	*I(p.Add(a, v(u(P))+308)) = eW + bY
	eX = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, P, i(176), 4))), u(eX))
	eY = base.AtomicLoad32_8u(m, P, i(204))
	if eY != bY {
		goto t
	}
	eZ = 0
	base.AtomicStore32_8(m, P, i(204), eZ)
	e0 = *I(p.Add(a, v(u(P))+180))
	Fn57688(m, e0)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto b
	}
	e2 = 0
	e3 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = e3 + 1
t:
	e4 = i(*B(p.Add(a, v(u(R))+49)))
	if e4&2 != 0 {
		goto g
	}
	e5 = *I(p.Add(a, v(u(R))+320))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(e5)), 44, 4)))
	fp = *J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 280, 8)))
	if v(o) < v(fp) {
		goto g
	}
	*J(p.Add(a, v(u(bZ))+280)) = o + 1
g:
	m.G0 = c + 1744
	return
u:
	eJ = Fn59017(m, ap)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 754335, 505868, 3079)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = *I(p.Add(a, v(u(aO))+4))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 20, 4)))
	aP = 0
	s = Fn59055(m, aP, 512, aP)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if s == 0 {
		goto v
	}
	aQ = s + 16
	b0 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = b0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = b0
	ab = s + 24
	cl = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = cl
	*I(p.Add(a, u(aQ))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4))) = s
	cm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(0), 4)))))
	cn = cm + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ab, i(0), 4))), u(cn))
v:
	*I(p.Add(a, v(u(c))+444)) = s
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 96, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 100, 4)))
	d = c + 448
	ac = 1
	A = 0
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = t
	aR = c + 1000
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(ac)
	*I(p.Add(a, v(u(d))+1084)) = A
	*J(p.Add(a, v(u(d))+1076)) = t
	aS = c + 1012
	*I(p.Add(a, v(u(d))+548)) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1008)), 0, 4))) = A
	*I(p.Add(a, u(aR))) = aS
	co = 556
	cp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	cq = cp + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(cq))
	*J(p.Add(a, u(d))) = t
	aT = c + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = t
	*I(p.Add(a, v(u(d))+540)) = A
	*J(p.Add(a, v(u(d))+532)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+464)), 0, 4))) = A
	aU = c + 468
	*I(p.Add(a, v(u(d))+4)) = aU
	*I(p.Add(a, u(aT))) = aU
	cr = 12
	cs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ct = cs + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ct))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = t
	*H(p.Add(a, v(u(d))+1088)) = h(A)
	*B(p.Add(a, v(u(d))+1090)) = b(A)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	C = 0
	*I(p.Add(a, v(u(c))+420)) = C
	*B(p.Add(a, v(u(c))+372)) = b(C)
	*I(p.Add(a, v(u(c))+364)) = C
	*I(p.Add(a, v(u(c))+376)) = C
	*J(p.Add(a, v(u(c))+428)) = 0
	*I(p.Add(a, v(u(c))+356)) = C
	*I(p.Add(a, v(u(c))+388)) = C
	aV = *I(p.Add(a, v(u(c))+444))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	e9 = j(*U(p.Add(a, v(u(ad))+28)))
	if v(base.I64_extend_i32_u(aW)+48) <= v(e9) {
		ae = aW
		af = ad
		goto w
	}
	aX = Fn59052(m, aV, 48)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 40, 4)))
	ae = cv
	af = aX
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 4))) = ae + 48
	q = af + ae
	base.MemoryFill(m, q, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = q + 28
	*I(p.Add(a, v(u(q))+2)) = 65537
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8))) = 25769805568
	*B(p.Add(a, v(u(c))+279)) = b(o)
	fa = j(v(o) >> 8)
	*B(p.Add(a, v(u(c))+278)) = b(fa)
	fb = j(v(o) >> 16)
	*B(p.Add(a, v(u(c))+277)) = b(fb)
	fc = j(v(o) >> 24)
	*B(p.Add(a, v(u(c))+276)) = b(fc)
	fd = j(v(o) >> 32)
	*B(p.Add(a, v(u(c))+275)) = b(fd)
	fe = j(v(o) >> 40)
	*B(p.Add(a, v(u(c))+274)) = b(fe)
	ff = j(v(o) >> 48)
	*B(p.Add(a, v(u(c))+273)) = b(ff)
	fg = j(v(o) >> 56)
	*B(p.Add(a, v(u(c))+272)) = b(fg)
	*I(p.Add(a, v(u(q))+36)) = 8
	aY = 0
	*B(p.Add(a, v(u(q))+32)) = b(aY)
	*I(p.Add(a, v(u(c))+412)) = 4
	*I(p.Add(a, v(u(c))+368)) = 1
	*I(p.Add(a, v(u(q))+28)) = c + 272
	aZ = *I(p.Add(a, v(u(c))+428))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(cw)), 49, 1))))
	if cx&128 == aY {
		goto x
	}
	Fn54359(m, z, aZ, q, 4, c+280, 505868, 3666, c+448, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
y:
	a0 = 0
	*I(p.Add(a, v(u(c))+416)) = a0
	*B(p.Add(a, v(u(c))+372)) = b(a0)
	*I(p.Add(a, v(u(c))+408)) = 3
	cA = *I(p.Add(a, v(u(c))+328))
	if cA != 1 {
		goto c
	}
	base.MemoryFill(m, c+112, i(0), i(63))
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = aG
	cB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 1))) = b(cB)
	*J(p.Add(a, v(u(c))+176)) = aG
	*J(p.Add(a, v(u(c))+196)) = aG
	cC = 1
	*B(p.Add(a, v(u(c))+192)) = b(cC)
	base.MemoryFill(m, c+208, i(0), i(60))
	cD = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	S = *I(p.Add(a, v(u(c))+288))
	switch (cD+-1)&S + -99 {
	case 0, 2:
		goto c
	default:
	}
	cE = *I(p.Add(a, v(u(aa))+48))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+cE&1+-6)), 0, 1))))
	if cF&32 != 0 {
		goto c
	}
	cG = *I(p.Add(a, v(u(y))+248))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 8, 4)))
	cH = base.B2i32(f == z)
	if cH == 0 {
		goto z
	}
	a9 = S
	g = c + 280
A:
	*I(p.Add(a, v(u(c))+108)) = 3708
	*I(p.Add(a, v(u(c))+104)) = 505868
	fi = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+40)) = fi
	V = Fn59087(m, a9, f, 0, -1, c+40, c+444)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ba = V + 12
	bb = c + 1588
	D = 0
B:
	if u(D) < u(a1) {
		goto C
	}
	if f == z {
		goto c
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 140, 4)))
	Fn9058(m, cT)
	a = m.M
	bc = 0
	*I(p.Add(a, v(u(g))+140)) = bc
	bd = *I(p.Add(a, v(u(g))+76))
	if bd == bc {
		goto D
	}
	Fn54401(m, bd, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+76)) = 0
D:
	E = 0
	*I(p.Add(a, v(u(g))+96)) = E
	*I(p.Add(a, v(u(g))+16)) = E
	*I(p.Add(a, v(u(g))+8)) = E
	*B(p.Add(a, v(u(g))+92)) = b(E)
	*I(p.Add(a, v(u(g))+136)) = E
	*I(p.Add(a, v(u(g))+128)) = E
	*I(p.Add(a, v(u(g))+88)) = 8
	goto c
x:
	Fn54348(m, z, aZ, q, 4, 1, c+280, 0, 505868, 3666, c+448)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto y
z:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	T = i(u(cI)>>13) & 1023
	a2 = T * 20
	ag = a2 + 28
	a3 = (a2 + 35) & 65528
	a4 = *I(p.Add(a, v(u(c))+444))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	fh = j(*U(p.Add(a, v(u(ah))+28)))
	if v(base.I64_extend_i32_u(a3)+base.I64_extend_i32_u(a5)) <= v(fh) {
		ai = ah
		aj = a5
		goto E
	}
	a6 = Fn59052(m, a4, ag)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 40, 4)))
	ai = a6
	aj = cK
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4))) = aj + a3
	l = ai + aj
	if ag == 0 {
		goto F
	}
	base.MemoryFill(m, l, i(0), ag)
F:
	ak = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 2))) = h(ak)
	*H(p.Add(a, v(u(l))+2)) = h(T)
	*H(p.Add(a, u(l))) = h(ak)
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = ak
	*I(p.Add(a, v(u(l))+8)) = l + 28
	*H(p.Add(a, v(u(l))+4)) = h(T)
	Fn53946(m, l, f, T)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn58300(m, l, S, z, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+244)) = 4
	*I(p.Add(a, v(u(c))+200)) = 1
	a7 = *I(p.Add(a, v(u(c))+260))
	cN = *I(p.Add(a, v(u(f))+20))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 49, 1))))
	if cO&128 == 0 {
		goto G
	}
	Fn54359(m, f, a7, l, 4, c+112, 505868, 3701, c+448, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
H:
	a8 = 0
	*I(p.Add(a, v(u(c))+248)) = a8
	*B(p.Add(a, v(u(c))+204)) = b(a8)
	*I(p.Add(a, v(u(c))+240)) = 3
	cR = *I(p.Add(a, v(u(c))+120))
	a9 = cR
	g = c + 112
	goto A
G:
	Fn54348(m, f, a7, l, 4, 1, c+112, 0, 505868, 3701, c+448)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto H
C:
	al = *I(p.Add(a, v(u(y))+248))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	if u(D) < u(cV) {
		goto I
	}
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto f
I:
	cX = *I(p.Add(a, v(u(al))+4))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	F = cX + cY*D
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 20, 4)))
	Fn54773(m, c+64)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *I(p.Add(a, u(F)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 47, 1))))
	if c4&4 != 0 {
		goto J
	}
	be = 10
K:
	bf = i(u(c3)>>(uint(be)%32)) & 1023
	if bf == 0 {
		goto h
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 336, 4)))
	c5 = *I(p.Add(a, v(u(r))+20))
	am = 0
	an = am
	W = am
	X = am
L:
	c6 = *I(p.Add(a, v(u(r))+60))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c6+an*12)), 0, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	bj = c7 & 1023
	if bj != 0 {
		goto M
	}
	K = 65535
N:
	db = *I(p.Add(a, u(F)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 20, 4)))
	if dc != 0 {
		goto i
	}
	dd = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi)), 6, 2))))
	bm = dd & 32767
	bn = Fn52007(m, bm, 16)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if bn != 0 {
		goto O
	}
	ap = Fn52838(m, c+1584, 1, 12286)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = 11200404
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1740, 4))) = 295
	*I(p.Add(a, v(u(c))+1736)) = 505868
	dg = Fn9639(m, bb, 1516771, 33)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto j
	}
	di = Fn8119(m, bb, bm)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto j
	}
	goto u
h:
	dV = i(*B(p.Add(a, v(u(c))+76)))
	if dV != 1 {
		goto d
	}
	Fn54330(m, g, c+448)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn57561(m, c+448)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 320, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1588, 4))) = 3728
	*I(p.Add(a, v(u(c))+1584)) = 505868
	fl = *J(p.Add(a, v(u(c))+1584))
	*J(p.Add(a, v(u(c))+16)) = fl
	Fn58611(m, dZ, 0, c+16)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *I(p.Add(a, v(u(G))+320))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 44, 4)))
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 312, 1))))
	if d2&1 == 0 {
		bL = bJ
		goto P
	}
	aA = 0
	bK = 1
	d3 = Fn54781(m, G, aA, aA, aA, bK, bK)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *I(p.Add(a, v(u(G))+320))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 44, 4)))
	bL = d6
P:
	d7 = *I(p.Add(a, u(F)))
	d8 = *I(p.Add(a, v(u(c))+80))
	Fn54782(m, bL, d7, o, d8)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bM = 0
	b1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(y)), 252, 4))))
	fm = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 256, 8)))
	ea = *I(p.Add(a, base.MemoryEA(m, 0, 18408188, 4)))
	eb = base.I32_div_u_s(ea, i(10))
	if v(base.I64_extend_i32_u(eb)) < v(b1-fm) {
		goto Q
	}
	ec = 0
	ed = i(*B(p.Add(a, k[12])))
	if ed&1 == ec {
		aB = bM
		goto k
	}
Q:
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 264, 4)))
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(ee)), 56, 1))))
	if ef != 0 {
		aB = bM
		goto k
	}
	*J(p.Add(a, v(u(y))+256)) = b1
	aB = 1
k:
	eg = *I(p.Add(a, v(u(G))+320))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 44, 4)))
	eh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if eh != 0 {
		goto R
	}
	ei = 0
	base.AtomicStore32_8(m, n, i(5), ei)
R:
	ej = 0
	ek = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if ek == ej {
		goto S
	}
	el = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if el != -268435456 {
		goto T
	}
S:
	bN = 536870912
	em = 0
	en = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(bN)))
	if em < en+bN {
		goto U
	}
	Fn58989(m, 0, 500378, 399)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto f
J:
	be = 20
	goto K
M:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	ao = 0
	Y = c8
V:
	c9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y+8)), 0, 2))))
	if c9&4095 != 0 {
		goto W
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if da == bi {
		bl = ao
		goto X
	}
W:
	bk = ao + 1
	if bj != bk {
		ao = bk
		Y = Y + 12
		goto V
	}
	bl = -1
X:
	K = bl & 65535
	goto N
i:
	dn = i(*B(p.Add(a, v(u(r))+47)))
	if dn&4 == 0 {
		aq = K
		goto Y
	}
	do = *I(p.Add(a, v(u(r))+60))
	bo = do + K*12
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 16, 4)))
	dq = i(*H(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 2))))
	if dq&4095 != 0 {
		goto Z
	}
	bq = bp & 32767
aa:
	aq = bq
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1588, 4))) = 156
	*I(p.Add(a, v(u(c))+1584)) = 340804
	fj = *J(p.Add(a, v(u(c))+1584))
	*J(p.Add(a, v(u(c))+24)) = fj
	Fn57954(m, r, V, aq, c+24)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ba+aq<<2)), 0, 4)))
	if ds&1073741824 == 0 {
		goto ab
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 48, 4)))
	br = i(u(dt)>>1) & 15
	if br != 0 {
		goto ac
	}
	fk = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1584)) = fk
ad:
	as = 0
	dz = *I(p.Add(a, v(u(c))+84))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 12, 4)))
	dB = Fn56658(m, as, f, bg, V, c+1584, K, c+68, as, dA, as)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+64)) = dB
	dD = *I(p.Add(a, v(u(c))+68))
	bD = dD
ae:
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 340, 1))))
	*B(p.Add(a, v(u(c))+96)) = b(dP)
	dQ = *I(p.Add(a, u(F)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 20, 4)))
	*I(p.Add(a, v(u(c))+88)) = dR
	bE = 1
	*B(p.Add(a, v(u(c))+76)) = b(bE)
	if u(bD+bE) < 2 {
		bG = W
		bH = X
		goto af
	}
	if W != 0 {
		goto ag
	}
	Fn54776(m, c+64, 0, bh)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
ah:
	bF = 1
	dU = *I(p.Add(a, v(u(c))+68))
	bG = W + bF
	bH = X + dU + bF
af:
	bI = an + 1
	if bI != bf {
		an = bI
		W = bG
		X = bH
		goto L
	}
	goto h
O:
	dm = *I(p.Add(a, u(F)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dm)), 20, 4))) = bn
	goto i
j:
	m.ExcPending = 0
	m.G0 = c
	dk = Fn59017(m, ap)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bq = i(u(bp) >> 16)
	goto aa
ab:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	bu = dE & 67108864
	if bu == 0 {
		L = K
		goto ai
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	bv = dF + K*12
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 16, 4)))
	dH = i(*H(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 2))))
	if dH&4095 != 0 {
		goto aj
	}
	bx = bw & 32767
ak:
	L = bx
ai:
	if L != 0 {
		goto al
	}
	at = 0
am:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(ba+L<<2)), 0, 4)))
	if -1 < Z {
		goto an
	}
	by = -1
	*I(p.Add(a, v(u(c))+68)) = by
	bC = by
ao:
	ay = bC
	az = bg + at
l:
	*I(p.Add(a, v(u(c))+64)) = az
	bD = ay
	goto ae
ac:
	*I(p.Add(a, v(u(c))+1584)) = i(512) << (uint(br) % 32) & 130048
	du = 0
	dv = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	dw = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	bs = (dv | dw<<16) & 131071
	if bs != 0 {
		goto ap
	}
	ar = 147456
aq:
	*H(p.Add(a, v(u(c))+1588)) = h(ar)
	dx = i(*B(p.Add(a, v(u(c))+1590)))
	bt = 16
	dy = i(u(dx<<(uint(bt)%32)&16515072|ar) >> (uint(bt) % 32))
	*B(p.Add(a, v(u(c))+1590)) = b(dy)
	goto ad
ap:
	ar = bs | 131072
	goto aq
aj:
	bx = i(u(bw) >> 16)
	goto ak
al:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(V+8+L<<2)), 0, 4)))
	at = dI & 268435455
	goto am
an:
	if Z&536870912 != 0 {
		goto ar
	}
	if Z&268435456 != 0 {
		goto m
	}
	au = Z&268435455 - at
	*I(p.Add(a, v(u(c))+68)) = au
	switch au + 5 {
	case 0:
		goto m
	default:
		bC = au
		goto ao
	case 3:
	}
ar:
	if bu == 0 {
		bz = L
		goto as
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	dK = i(*H(p.Add(a, base.MemoryEA(m, v(u(dJ+L<<1)), 0, 2))))
	bz = dK
as:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL+bz*12)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4)))
	if aw != 0 {
		goto at
	}
	bA = 0
	ax = bA
	bB = bA
au:
	*I(p.Add(a, v(u(c))+68)) = ax
	ay = ax
	az = bB
	goto l
m:
	av = 0
	*I(p.Add(a, v(u(c))+68)) = av
	ay = av
	az = av
	goto l
at:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	ax = dO
	bB = dN
	goto au
ag:
	Fn54777(m, c+64, X, 0, bh)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto ah
d:
	Fn54774(m, c+64)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	D = D + 1
	goto B
e:
	if aB == 0 {
		goto av
	}
	Fn54676(m, G)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
av:
	e = c + 448
	aC = 1
	N = 0
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = w
	bQ = c + 1000
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(aC)
	*I(p.Add(a, v(u(e))+1084)) = N
	*J(p.Add(a, v(u(e))+1076)) = w
	bR = c + 1012
	*I(p.Add(a, v(u(e))+548)) = bR
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1008)), 0, 4))) = N
	*I(p.Add(a, u(bQ))) = bR
	ez = 556
	eA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	eB = eA + aC
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(eB))
	*J(p.Add(a, u(e))) = w
	bS = c + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8))) = w
	*I(p.Add(a, v(u(e))+540)) = N
	*J(p.Add(a, v(u(e))+532)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+464)), 0, 4))) = N
	bT = c + 468
	*I(p.Add(a, v(u(e))+4)) = bT
	*I(p.Add(a, u(bS))) = bT
	eC = 12
	eD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	eE = eD + aC
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(eE))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = w
	*H(p.Add(a, v(u(e))+1088)) = h(N)
	*B(p.Add(a, v(u(e))+1090)) = b(N)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	if u(a1+-1) <= u(D) {
		goto d
	}
	*I(p.Add(a, v(u(c))+60)) = 3778
	*I(p.Add(a, v(u(c))+56)) = 505868
	fn = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = fn
	eF = Fn54335(m, g, 1, c+448, c+8)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto d
T:
	ev = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if ev == -536870912 {
		bP = 536870912
		goto aw
	}
	ew = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if ew == -805306368 {
		goto ax
	}
	bO = 1
ay:
	bP = bO
aw:
	ex = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(bP)))
	goto e
U:
	ep = base.AtomicLoad32_8u(m, n, i(4))
	if ep != 1 {
		goto e
	}
	eq = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, n, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	Fn57688(m, er)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = 0
	eu = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = eu + 1
	goto e
ax:
	bO = 536870912
	goto ay
	goto b
}
func Fn55796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b6, q, aa, bo, e, T, ee, g, h, ef, bp, b7, b8, b9, bq, ca i
	var br, bs, c, w, b, x, s, y, G, eg, cb, eh, ei, ab, ac, ad i
	var ej, cc, ek, el, U, ae, cd, bt, ce, em, en, eo, ep, eq, er, af i
	var es, cf, bu, cg, et, eu, ev, ew, ex, ey, ag, ez, ch, ci, eA, eB i
	var t, ah, ai, eC, cj, eD, eE, r, bv, ck, eF, aj, ak, V, eG, eH i
	var cl, cm, bw, eI, bx, by, cn, co, bz, cp, bA, cq, bB, al, cr, cs i
	var ct, cu, cv, cw, eJ, eK, am, an, ao, eL, cx, eM, eN, W, ap, cy i
	var bC, cz, eO, eP, eQ, eR, eS, eT, aq, eU, cA, cB, eV, eW, O, ar i
	var as, eX, cC, eY, eZ, K, bD, cD, cE, bE, at, e0, e1, cF, cG, au i
	var cH, cI, cJ, cK, cL, cM, cN, cO, av, cP, cQ, cR, cS, cT, cU, cV i
	var cW, cX, aw, cY, cZ, c0, c1, c2, c3, c4, c5, c6, ax, ay, az, aA i
	var bF, aB, bG, c7, c8, aC, aD, aE, aF, bH, aG, bI, c9, da, db, e2 i
	var e3, dc, aH, dd, e4, e5, de, aI, df, dg, e6, dh, e7, e8, di, bJ i
	var e9, fa, fb, bK, dj, dk, aJ, aK, aL, aM, aN, aO, dl, aP, dm, L i
	var aQ, P, aR, dn, do, dp, dq, dr, bL, aS, bM, fc, ds, dt, bN, bO i
	var bP, aT, fd, du, dv, Q, bQ, N, aU, X, Y, dw, fe, dx, bR, dy i
	var dz, dA, dB, aV, aW, aX, dC, aY, dD, aZ, bS, dE, dF, dG, dH, bT i
	var a0, bU, dI, dJ, dK, dL, bV, dM, Z, a1, dN, dO, dP, bW, bX, bY i
	var dQ, dR, k, l, n, o, dS, ff, dT, dU, dV, dW, dX, dY, dZ, R i
	var d0, d1, fg, bZ, b0, b1, d2, d3, d4, a2, d5, d6, d7, d8, d9 i
	var ea, eb f
	var z, a3, a4, a5, a6, a7, a8, a9, A, C, ba, bb, bc, bd, be, bf j
	var bg, b2, D, b3, E, bh, bi, bj, bk, bl, bm, bn, b4, F, b5 j
	var ec, ed d
	_, _, _, _, _ = ej, eC, eI, eL, eX
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	b6 = 1
	if b6 <= l3 {
		goto q
	}
	dT = l0
	dU = l1
	dV = l4
	dW = b6
	dX = l2
r:
	*I(p.Add(a, u(l5))) = dW
	dY = dT
	dZ = dU
	R = dV
	d0 = dX
s:
	if R&1 == 0 {
		goto t
	}
	return 0
h:
	return -1
q:
	q = l0
	aa = l1
	bo = l3
	e = l4
	T = l2
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4))) = T - l2
	ee = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = ee + 1
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 14, 2))))
	h = g & 256
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 21, 1))))
	if ef == 0 {
		c = aa
		w = bo
		b = T
		goto i
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if bp == b7 {
		goto j
	}
	if h != 0 {
		goto j
	}
	b8 = bp - b7
	if g&128 != 0 {
		goto v
	}
	b9 = b8
w:
	return b9
x:
	ff = *I(p.Add(a, u(l5)))
	dT = dS
	dU = k
	dV = n
	dW = ff + 1
	dX = o
	goto r
a:
	dS = q + 28
	if 0 < l {
		q = dS
		aa = k
		bo = l
		e = n
		T = o
		goto u
	}
	goto x
i:
	x = i(*H(p.Add(a, v(u(q))+16)))
	s = w - x
	if u(w) < u(x) {
		goto y
	}
	y = x
z:
	G = c + y
	eg = i(*B(p.Add(a, v(u(q))+20)))
	switch eg {
	case 0:
		dY = q
		dZ = c
		R = e
		d0 = b
		goto s
	case 1:
		goto A
	case 2, 19:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	case 12:
		goto L
	case 13:
		goto M
	case 14:
		goto N
	case 15, 17:
		goto O
	case 16, 18:
		goto P
	default:
		k = c
		l = s
		n = e
		o = b
		goto a
	}
j:
	bq = bo + -1
	ca = 1
	br = aa + ca
	bs = T + ca
	if bp != 0 {
		c = br
		w = bq
		b = bs
		goto i
	}
	if e != 65 {
		goto Q
	}
	k = br
	l = bq
	n = 4
	o = bs
	goto a
v:
	b9 = 0 - b8
	goto w
Q:
	if e&65536 == 0 {
		k = br
		l = bq
		n = e
		o = bs
		goto a
	}
	goto h
y:
	y = w
	goto z
k:
	if bY != 0 {
		goto R
	}
	dQ = bX
S:
	if bY != 0 {
		goto T
	}
	dR = bW
U:
	k = dQ
	l = bQ
	n = e
	o = dR
	goto a
l:
	if aX == 0 {
		dG = aV
		goto V
	}
	aZ = aV
	bS = aX
W:
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	if dE == 48 {
		goto X
	}
	if dE != 43 {
		dH = aZ
		bT = bS
		goto Y
	}
X:
	dF = bS + -1
	if dF != 0 {
		aZ = aZ + 1
		bS = dF
		goto W
	}
	dG = aV + aX
V:
	dH = dG
	bT = 0
Y:
	if aY == 0 {
		dK = aW
		goto Z
	}
	a0 = aW
	bU = aY
aa:
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	if dI == 48 {
		goto ab
	}
	if dI != 43 {
		dL = a0
		bV = bU
		goto ac
	}
ab:
	dJ = bU + -1
	if dJ != 0 {
		a0 = a0 + 1
		bU = dJ
		goto aa
	}
	dK = aW + aY
Z:
	dL = dK
	bV = 0
ac:
	if bT == bV {
		goto ad
	}
	if bT < bV {
		goto ae
	}
	dM = 1
af:
	return dM
m:
	k = c + x
	l = s
	n = e
	o = b + x
	goto a
d:
	k = ah + t
	l = ck
	n = e
	o = bv + r
	goto a
ag:
	dA = base.B2i32(v(b5) < v(b4)) - base.B2i32(v(b4) < v(b5))
	if g&128 != 0 {
		goto ah
	}
	dB = dA
ai:
	return dB
b:
	k = G
	l = s
	n = e
	o = b + 8
	goto a
K:
	if h != 0 {
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bh = 56
	bi = 65280
	bj = 40
	bk = 16711680
	bl = 24
	bm = 4278190080
	bn = 8
	b4 = E<<(uint(bh)%64) | E&bi<<(uint(bj)%64) | (E&bk<<(uint(bl)%64) | E&bm<<(uint(bn)%64)) | (j(v(E)>>(uint(bn)%64))&bm | j(v(E)>>(uint(bl)%64))&bk | (j(v(E)>>(uint(bj)%64))&bi | j(v(E)>>(uint(bh)%64))))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	b5 = F<<(uint(bh)%64) | F&bi<<(uint(bj)%64) | (F&bk<<(uint(bl)%64) | F&bm<<(uint(bn)%64)) | (j(v(F)>>(uint(bn)%64))&bm | j(v(F)>>(uint(bl)%64))&bk | (j(v(F)>>(uint(bj)%64))&bi | j(v(F)>>(uint(bh)%64))))
	if b4 != b5 {
		goto ag
	}
	goto b
J:
	if h != 0 {
		goto b
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	ba = 56
	bb = 65280
	bc = 40
	bd = 16711680
	be = 24
	bf = 4278190080
	bg = 8
	b2 = C<<(uint(ba)%64) | C&bb<<(uint(bc)%64) | (C&bd<<(uint(be)%64) | C&bf<<(uint(bg)%64)) | (j(v(C)>>(uint(bg)%64))&bf | j(v(C)>>(uint(be)%64))&bd | (j(v(C)>>(uint(bc)%64))&bb | j(v(C)>>(uint(ba)%64))))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	b3 = D<<(uint(ba)%64) | D&bb<<(uint(bc)%64) | (D&bd<<(uint(be)%64) | D&bf<<(uint(bg)%64)) | (j(v(D)>>(uint(bg)%64))&bf | j(v(D)>>(uint(be)%64))&bd | (j(v(D)>>(uint(bc)%64))&bb | j(v(D)>>(uint(ba)%64))))
	if b2 == b3 {
		goto b
	}
	dy = base.B2i32(b3 < b2) - base.B2i32(b2 < b3)
	if g&128 != 0 {
		goto aj
	}
	dz = dy
ak:
	return dz
G:
	if g&128 != 0 {
		goto al
	}
	L = c
	aQ = G
	P = b
	aR = 0
am:
	if g&1 == 0 {
		goto an
	}
	dn = 1
	do = L + dn
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	Q = do
	bQ = w + (dq ^ -1)
	N = P + dn
	aU = dp
	X = do + dp
	Y = dq
n:
	if h != 0 {
		goto ao
	}
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	fe = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if fe != 45 {
		goto ap
	}
	if dw&255 != 45 {
		goto h
	}
	dx = -1
	bR = 1
	aV = N + bR
	aW = Q + bR
	aX = Y + dx
	dC = N + Y
	aY = aU + dx
	dD = aR ^ bR
	goto l
F:
	if h != 0 {
		goto b
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	a3 = 56
	a4 = 65280
	a5 = 40
	a6 = 16711680
	a7 = 24
	a8 = 4278190080
	a9 = 8
	ec = base.F64_reinterpret_i64(z<<(uint(a3)%64) | z&a4<<(uint(a5)%64) | (z&a6<<(uint(a7)%64) | z&a8<<(uint(a9)%64)) | (j(v(z)>>(uint(a9)%64))&a8 | j(v(z)>>(uint(a7)%64))&a6 | (j(v(z)>>(uint(a5)%64))&a4 | j(v(z)>>(uint(a3)%64)))))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	ed = base.F64_reinterpret_i64(A<<(uint(a3)%64) | A&a4<<(uint(a5)%64) | (A&a6<<(uint(a7)%64) | A&a8<<(uint(a9)%64)) | (j(v(A)>>(uint(a9)%64))&a8 | j(v(A)>>(uint(a7)%64))&a6 | (j(v(A)>>(uint(a5)%64))&a4 | j(v(A)>>(uint(a3)%64)))))
	if base.F64_lt(ec, ed) != 0 {
		goto aq
	}
	aP = base.F64_ne(ec, ed)
ar:
	if aP == 0 {
		goto b
	}
	if g&128 != 0 {
		goto as
	}
	dm = aP
at:
	return dm
c:
	k = G
	l = s
	n = e
	o = b + 4
	goto a
E:
	if h != 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aK = 24
	aL = 65280
	aM = 8
	ea = base.F32_reinterpret_i32(aJ<<(uint(aK)%32) | aJ&aL<<(uint(aM)%32) | (i(u(aJ)>>(uint(aM)%32))&aL | i(u(aJ)>>(uint(aK)%32))))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	eb = base.F32_reinterpret_i32(aN<<(uint(aK)%32) | aN&aL<<(uint(aM)%32) | (i(u(aN)>>(uint(aM)%32))&aL | i(u(aN)>>(uint(aK)%32))))
	if base.F32_lt(ea, eb) != 0 {
		goto au
	}
	aO = base.F32_ne(ea, eb)
av:
	if aO == 0 {
		goto c
	}
	if g&128 != 0 {
		goto aw
	}
	dl = aO
ax:
	return dl
f:
	k = G
	l = s
	n = e
	o = b + 3
	goto a
M:
	if h != 0 {
		goto f
	}
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	dh = 8
	e7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	e8 = i(*B(p.Add(a, u(c))))
	di = 16
	bJ = e6<<(uint(dh)%32) | e7 | e8<<(uint(di)%32)
	e9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	fa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	fb = i(*B(p.Add(a, u(b))))
	bK = e9<<(uint(dh)%32) | fa | fb<<(uint(di)%32)
	if bJ == bK {
		goto f
	}
	dj = base.B2i32(u(bK) < u(bJ)) - base.B2i32(u(bJ) < u(bK))
	if g&128 != 0 {
		goto ay
	}
	dk = dj
az:
	return dk
L:
	if h != 0 {
		goto f
	}
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	e3 = i(*B(p.Add(a, v(u(c))+1)))
	dc = db&255<<16 | e2 | e3<<8
	if db < 0 {
		goto aA
	}
	aH = dc
aB:
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	e4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	e5 = i(*B(p.Add(a, v(u(b))+1)))
	de = dd&255<<16 | e4 | e5<<8
	if dd < 0 {
		goto aC
	}
	aI = de
aD:
	if aH == aI {
		goto f
	}
	df = base.B2i32(aI < aH) - base.B2i32(aH < aI)
	if g&128 != 0 {
		goto aE
	}
	dg = df
aF:
	return dg
I:
	if h != 0 {
		goto c
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aD = 24
	aE = 65280
	aF = 8
	bH = aC<<(uint(aD)%32) | aC&aE<<(uint(aF)%32) | (i(u(aC)>>(uint(aF)%32))&aE | i(u(aC)>>(uint(aD)%32)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bI = aG<<(uint(aD)%32) | aG&aE<<(uint(aF)%32) | (i(u(aG)>>(uint(aF)%32))&aE | i(u(aG)>>(uint(aD)%32)))
	if bH == bI {
		goto c
	}
	c9 = base.B2i32(u(bI) < u(bH)) - base.B2i32(u(bH) < u(bI))
	if g&128 != 0 {
		goto aG
	}
	da = c9
aH:
	return da
D:
	if h != 0 {
		goto c
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ay = 24
	az = 65280
	aA = 8
	bF = ax<<(uint(ay)%32) | ax&az<<(uint(aA)%32) | (i(u(ax)>>(uint(aA)%32))&az | i(u(ax)>>(uint(ay)%32)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bG = aB<<(uint(ay)%32) | aB&az<<(uint(aA)%32) | (i(u(aB)>>(uint(aA)%32))&az | i(u(aB)>>(uint(ay)%32)))
	if bF == bG {
		goto c
	}
	c7 = base.B2i32(bG < bF) - base.B2i32(bF < bG)
	if g&128 != 0 {
		goto aI
	}
	c8 = c7
aJ:
	return c8
aK:
	c2 = 65535
	c3 = cY & c2
	c4 = c1 & c2
	c5 = base.B2i32(u(c4) < u(c3)) - base.B2i32(u(c3) < u(c4))
	if g&128 != 0 {
		goto aL
	}
	c6 = c5
aM:
	return c6
g:
	k = G
	l = s
	n = e
	o = b + 2
	goto a
H:
	if h != 0 {
		goto g
	}
	cX = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	aw = 8
	cY = cX<<(uint(aw)%32) | i(u(cX)>>(uint(aw)%32))
	cZ = 65535
	c0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	c1 = c0<<(uint(aw)%32) | i(u(c0)>>(uint(aw)%32))
	if cY&cZ != c1&cZ {
		goto aK
	}
	goto g
C:
	if h != 0 {
		goto g
	}
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	av = 8
	cP = cO<<(uint(av)%32) | i(u(cO)>>(uint(av)%32))
	cQ = 65535
	cR = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	cS = cR<<(uint(av)%32) | i(u(cR)>>(uint(av)%32))
	if cP&cQ == cS&cQ {
		goto g
	}
	cT = base.I32_extend16_s(cP)
	cU = base.I32_extend16_s(cS)
	cV = base.B2i32(cU < cT) - base.B2i32(cT < cU)
	if g&128 != 0 {
		goto aN
	}
	cW = cV
aO:
	return cW
N:
	if h != 0 {
		goto aP
	}
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if cI != cJ {
		goto aQ
	}
aP:
	k = G
	l = s
	n = e
	o = b + 1
	goto a
P:
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if cB == 255 {
		goto aR
	}
	O = cB
	ar = c + 1
aS:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	eX = base.B2i32(as == 255)
	if as == 255 {
		goto aT
	}
	cC = -1
aU:
	if as == 255 {
		goto aV
	}
	K = as
	bD = b + 1
aW:
	cD = cC + w - K
	if h != 0 {
		goto o
	}
	if u(K) < u(O) {
		goto aX
	}
	cE = O
aY:
	bE = bD
	at = ar
aZ:
	if u(ar+cE) <= u(at) {
		goto a0
	}
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))))
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	cF = 1
	cG = e1 - e0
	if cG == 0 {
		bE = bE + cF
		at = at + cF
		goto aZ
	}
	au = cG
a1:
	if au != 0 {
		goto a2
	}
o:
	k = ar + O
	l = cD
	n = e
	o = bD + K
	goto a
O:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if cw == 255 {
		goto a3
	}
	am = cw
	an = c + 1
a4:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	eL = base.B2i32(ao == 255)
	if ao == 255 {
		goto a5
	}
	cx = -1
a6:
	if ao == 255 {
		goto a7
	}
	W = ao
	ap = b + 1
a8:
	cy = cx + w - W
	if h != 0 {
		goto a9
	}
	bC = *I(p.Add(a, u(q)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 112, 4)))
	if e&128 == 0 {
		goto ba
	}
	if cy == 0 {
		goto bb
	}
ba:
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 12, 4)))
	eP = m.T0[eO].(func(*base.Module, i, i, i, i, i) i)(m, bC, an, am, ap, W)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto e
	}
	aq = eP
bc:
	if aq != 0 {
		goto bd
	}
a9:
	k = an + am
	l = cy
	n = e
	o = ap + W
	goto a
B:
	if g&1 == 0 {
		goto be
	}
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ci == 255 {
		goto bf
	}
	t = ci
	ah = c + 1
bg:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	eC = base.B2i32(ai == 255)
	if ai == 255 {
		goto bh
	}
	cj = -1
bi:
	if ai == 255 {
		goto bj
	}
	r = ai
	bv = b + 1
bk:
	ck = cj + w - r
	if h != 0 {
		goto d
	}
	eF = base.B2i32(u(r) < u(t))
	if u(r) < u(t) {
		goto bl
	}
	aj = t
bm:
	ak = bv
	V = ah
bn:
	if u(ah+aj) <= u(V) {
		goto bo
	}
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	cl = 1
	cm = eH - eG
	if cm == 0 {
		ak = ak + cl
		V = V + cl
		goto bn
	}
	bA = cm
bp:
	if g&128 != 0 {
		goto bq
	}
	cq = bA
br:
	return cq
A:
	if g&1 == 0 {
		goto bs
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if cb == 255 {
		goto bt
	}
	ab = cb
	ac = c + 1
bu:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	ej = base.B2i32(ad == 255)
	if ad == 255 {
		goto bv
	}
	cc = -1
bw:
	if ad == 255 {
		goto bx
	}
	U = ad
	ae = b + 1
by:
	cd = cc + w - U
	if h != 0 {
		goto bz
	}
	bt = *I(p.Add(a, u(q)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 112, 4)))
	if e&128 == 0 {
		goto bA
	}
	if cd == 0 {
		goto bB
	}
bA:
	em = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 12, 4)))
	en = m.T0[em].(func(*base.Module, i, i, i, i, i) i)(m, bt, ac, ab, ae, U)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto e
	}
	af = en
bC:
	if af != 0 {
		goto bD
	}
bz:
	k = ac + ab
	l = cd
	n = e
	o = ae + U
	goto a
bs:
	if h != 0 {
		goto bE
	}
	bu = *I(p.Add(a, u(q)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 112, 4)))
	if e&128 == 0 {
		goto bF
	}
	if s == 0 {
		goto bG
	}
bF:
	et = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 12, 4)))
	eu = m.T0[et].(func(*base.Module, i, i, i, i, i) i)(m, bu, c, y, b, y)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto e
	}
	ag = eu
bH:
	if ag != 0 {
		goto bI
	}
bE:
	k = G
	l = s
	n = e
	o = b + y
	goto a
bt:
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	ab = eh<<8 | ei
	ac = c + 3
	goto bu
bv:
	cc = -3
	goto bw
bx:
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	U = ek<<8 | el
	ae = b + 3
	goto by
bD:
	es = i(*B(p.Add(a, v(u(q))+14)))
	if es&128 != 0 {
		goto bJ
	}
	cf = af
bK:
	return cf
bB:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 8, 4)))
	eq = m.T0[ep].(func(*base.Module, i, i, i, i, i, i) i)(m, bt, ac, ab, ae, U, 1)
	a = m.M
	er = m.ExcPending
	if er == 0 {
		af = eq
		goto bC
	}
e:
	return 0
bJ:
	cf = 0 - af
	goto bK
bI:
	ez = i(*B(p.Add(a, v(u(q))+14)))
	if ez&128 != 0 {
		goto bL
	}
	ch = ag
bM:
	return ch
bG:
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 8, 4)))
	ex = m.T0[ew].(func(*base.Module, i, i, i, i, i, i) i)(m, bu, c, y, b, y, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto e
	}
	ag = ex
	goto bH
bL:
	ch = 0 - ag
	goto bM
be:
	if h != 0 {
		goto m
	}
	bB = b
	al = c
bN:
	if u(c+x) <= u(al) {
		goto m
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	ct = 1
	if cs == cr {
		bB = bB + ct
		al = al + ct
		goto bN
	}
	cu = cs - cr
	if g&128 != 0 {
		goto bO
	}
	cv = cu
bP:
	return cv
bf:
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	eB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	t = eA<<8 | eB
	ah = c + 3
	goto bg
bh:
	cj = -3
	goto bi
bj:
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	r = eD<<8 | eE
	bv = b + 3
	goto bk
bl:
	aj = r
	goto bm
bo:
	if t == r {
		goto d
	}
	if eF&(i(u(e)>>7)&base.B2i32(ck == 0)) != 0 {
		goto d
	}
	if u(r) < u(t) {
		goto bQ
	}
	bw = r
bR:
	if u(bw) <= u(aj) {
		goto d
	}
	eI = base.B2i32(u(t) < u(r))
	if u(t) < u(r) {
		goto bS
	}
	bx = V
bT:
	by = bx
bU:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	if cn != 32 {
		goto bV
	}
	co = by + 1
	if u(bx+bw-aj) <= u(co) {
		goto d
	}
	by = co
	goto bU
bQ:
	bw = t
	goto bR
bS:
	bx = ak
	goto bT
bV:
	if u(t) < u(r) {
		goto bW
	}
	bz = 1
bX:
	if u(cn) < 32 {
		goto bY
	}
	cp = bz
bZ:
	bA = cp
	goto bp
bW:
	bz = -1
	goto bX
bY:
	cp = 0 - bz
	goto bZ
bq:
	cq = 0 - bA
	goto br
bO:
	cv = 0 - cu
	goto bP
a3:
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	am = eJ<<8 | eK
	an = c + 3
	goto a4
a5:
	cx = -3
	goto a6
a7:
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	eN = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	W = eM<<8 | eN
	ap = b + 3
	goto a8
bd:
	eU = i(*B(p.Add(a, v(u(q))+14)))
	if eU&128 != 0 {
		goto b0
	}
	cA = aq
b1:
	return cA
bb:
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 8, 4)))
	eS = m.T0[eR].(func(*base.Module, i, i, i, i, i, i) i)(m, bC, an, am, ap, W, 1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto e
	}
	aq = eS
	goto bc
b0:
	cA = 0 - aq
	goto b1
aR:
	eV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	eW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	O = eV<<8 | eW
	ar = c + 3
	goto aS
aT:
	cC = -3
	goto aU
aV:
	eY = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	K = eY<<8 | eZ
	bD = b + 3
	goto aW
a2:
	if g&128 != 0 {
		goto b2
	}
	cH = au
b3:
	return cH
aX:
	cE = K
	goto aY
a0:
	if base.B2i32(u(K) < u(O))&(i(u(e)>>7)&base.B2i32(cD == 0)) != 0 {
		goto o
	}
	au = O - K
	goto a1
b2:
	cH = 0 - au
	goto b3
aQ:
	cK = base.I32_extend8_s(cI)
	cL = base.I32_extend8_s(cJ)
	cM = base.B2i32(cL < cK) - base.B2i32(cK < cL)
	if g&128 != 0 {
		goto b4
	}
	cN = cM
b5:
	return cN
b4:
	cN = 0 - cM
	goto b5
aN:
	cW = 0 - cV
	goto aO
aL:
	c6 = 0 - c5
	goto aM
aI:
	c8 = 0 - c7
	goto aJ
aG:
	da = 0 - c9
	goto aH
aA:
	aH = dc | -16777216
	goto aB
aC:
	aI = de | -16777216
	goto aD
aE:
	dg = 0 - df
	goto aF
ay:
	dk = 0 - dj
	goto az
au:
	aO = -1
	goto av
aw:
	dl = 0 - aO
	goto ax
aq:
	aP = -1
	goto ar
as:
	dm = 0 - aP
	goto at
al:
	L = b
	aQ = b + y
	P = c
	aR = 1
	goto am
an:
	dr = 0
	bL = aQ - L
	if bL == dr {
		dt = L
		goto b6
	}
	aS = L
	bM = bL
b7:
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))))
	if fc != 32 {
		bN = aS
		bO = bM
		goto b8
	}
	ds = bM + -1
	if ds != 0 {
		aS = aS + 1
		bM = ds
		goto b7
	}
	dt = L + bL
b6:
	bN = dt
	bO = 0
b8:
	if x != 0 {
		goto b9
	}
	dv = P
ca:
	Q = bN
	bQ = s
	N = dv
	aU = bO
	X = aQ
	Y = dr
	goto n
b9:
	bP = x
	aT = P
cb:
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	if fd == 32 {
		goto cc
	}
	Q = bN
	bQ = s
	N = aT
	aU = bO
	X = aQ
	Y = bP
	goto n
cd:
	dv = P + x
	goto ca
cc:
	du = bP + -1
	if du != 0 {
		bP = du
		aT = aT + 1
		goto cb
	}
	goto cd
ao:
	bW = N + (X - Q)
	bX = X
	bY = aR
	goto k
ap:
	if dw&255 != 45 {
		aV = Q
		aW = N
		aX = aU
		dC = X
		aY = Y
		dD = aR
		goto l
	}
	return 1
aj:
	dz = 0 - dy
	goto ak
ah:
	dB = 0 - dA
	goto ai
ad:
	Z = dH
	a1 = dL
ce:
	if u(Z) < u(dC) {
		goto cf
	}
	bW = a1
	bX = Z
	bY = dD
	goto k
ae:
	dM = -1
	goto af
cg:
	return dO - dN
cf:
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	dP = 1
	if dO == dN {
		Z = Z + dP
		a1 = a1 + dP
		goto ce
	}
	goto cg
R:
	dQ = bW
	goto S
T:
	dR = bX
	goto U
t:
	if R&258 == 0 {
		goto ch
	}
	if R&264 != 0 {
		goto ci
	}
	d1 = 1
cj:
	return d1
ch:
	fg = i(*H(p.Add(a, base.MemoryEA(m, v(u(dY)), 16, 2))))
	bZ = fg
	b0 = dZ
	b1 = d0
ck:
	if bZ != 0 {
		goto cl
	}
	a2 = 0
cm:
	if R&4 != 0 {
		d9 = a2
		goto p
	}
	if R&8 == 0 {
		goto cn
	}
	d5 = 1
	if a2 < d5 {
		goto co
	}
	d6 = d5
cp:
	return d6
ci:
	d1 = -1
	goto cj
cq:
	a2 = d3 - d2
	goto cm
cl:
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))))
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 1))))
	d4 = 1
	if d3 == d2 {
		bZ = bZ + -1
		b0 = b0 + d4
		b1 = b1 + d4
		goto ck
	}
	goto cq
p:
	return d9
cn:
	d7 = -1
	if d7 < a2 {
		goto cr
	}
	d8 = d7
cs:
	d9 = d8
	goto p
co:
	d6 = -1
	goto cp
cr:
	d8 = 1
	goto cs
}
func Fn56424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b9, c, aV, aW, aX, ca, aY, cb, cc, aZ, a0, K, ar, as, a1, at i
	var au, av, a2, aw, cd, ce, cf, a3, t, cg, ch, a4, ci, cj, ck, cl i
	var e, ax, A, a5, a6, cm, cn, co, a7, a8, cp, cq, cr, a9, cs, ct i
	var cu, ba, cv, cw, cx, bb, ay, cy, bc, cz, az, cA, cB, w, cC, cD i
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, bd, be, cN, cO, bf, cP, cQ i
	var aA, aB, aC, aD, aE, bg, V, cR, bh, cS, cT, cU, aF, bi, bj, bk i
	var W, bl, bm, x, bn, cV, cW, bo, cX, bp, bq, cY, cZ, c0, f, aG i
	var C, br, bs, c1, c2, c3, bt, bu, c4, c5, c6, c7, bv, c8, bw, c9 i
	var da, bx, L, X, N, by, db, bz, bA, Y, Z, bB, bC, bD, dc, bE i
	var dd, de, bF, bG, df, dg, d, dh, bH, di, dj, O, dk, dl, dm, dn i
	var do, dp, dq, aa, aH, dr, ds, bI, ab, aI, ac, dt, aJ, bJ, du, dv i
	var ad, dw, bK, dx, dy, dz, n, ae, dA, dB, dC, dD, dE, dF, dG, aK i
	var aL, dH, aM, aN, dI, D, bL, dJ, dK, dL, dM, dN, dO, dP, dQ, dR i
	var dS, dT, dU, af, dV, l, dW, dX, dY, dZ, g, d0, d1, d2, d3, bM i
	var ag, d4, bN, d5, d6, bO, d7, d8, bP, d9, ea, bQ, ah, bR, eb, ec i
	var ai, ed, bS, bT, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep i
	var eq, er, es, et, P, aO, eu, ev, ew, ex, ey, bU, ez, eA, bV, bW i
	var eB, eC, eD, bX, eE, eF, eG, bY, aP, eH, bZ, eI, aQ, aR, eJ, aS i
	var eK, b0, Q, b1, b2, b3, b4, eL, R, aj, eM, E, ak, al, am, an i
	var ao, eN, eO, eP, eQ, T, b5, eR, eS, eT, eU, eV, ap, eW, eX, eY i
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, b6, b7, b8, o, fa i
	var fb, fc, fd, fe, ff, q, fg, aT, fh, aU i
	var F, r, fi, fj, fk, fl, y, G, s, fm, z, fn, aq, fo, fp, fq j
	var fr, fs, ft, fu, fv j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cg, cj, cm, cp, cv, cL, cN, cV, cY, c1, c4, dF, dX, eb, eu, ew
	_, _, _, _, _ = eE, eO, e3, fb, fd
	b9 = m.G0
	c = b9 - 1360
	m.G0 = c
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	if aW != aX {
		goto t
	}
	aU = 10
h:
	m.G0 = c + 1360
	return aU
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 0
	*J(p.Add(a, v(u(c))+156)) = 0
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 496, 4)))
	if aY == 0 {
		goto u
	}
	cb = *I(p.Add(a, v(u(l0))+4))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 28, 4)))
	aZ = c + 732
	a0 = c + 188
	K = 0
	ar = K
	as = aW
	a1 = aX
	at = K
	au = K
	av = K
	a2 = K
v:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(as+ar)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 92, 4)))
	if cd != l1 {
		aA = as
		aB = a1
		aC = at
		aD = au
		aE = av
		goto w
	}
	ce = *I(p.Add(a, v(u(aw))+16))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce+-4)), 0, 4)))
	a3 = c + 176
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = F
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = t
	*I(p.Add(a, u(a3))) = a0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 4))) = t
	*J(p.Add(a, v(u(c))+700)) = F
	*I(p.Add(a, v(u(c))+172)) = a0
	cg = 180
	ch = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(180), 4)))))
	a4 = 1
	ci = ch + a4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(180), 4))), u(ci))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+720)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1252, 4))) = t
	*J(p.Add(a, v(u(c))+1244)) = F
	*I(p.Add(a, v(u(c))+720)) = aZ
	*I(p.Add(a, v(u(c))+716)) = aZ
	cj = 724
	ck = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(724), 4)))))
	cl = ck + a4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(724), 4))), u(cl))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = t
	*B(p.Add(a, v(u(c))+1258)) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 4))) = t
	e = c + 168
	ax = 1
	A = 0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = r
	a5 = c + 720
	*J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(ax)
	*I(p.Add(a, v(u(e))+1084)) = A
	*J(p.Add(a, v(u(e))+1076)) = r
	a6 = c + 732
	*I(p.Add(a, v(u(e))+548)) = a6
	*I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4))) = A
	*I(p.Add(a, u(a5))) = a6
	cm = 556
	cn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	co = cn + ax
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(co))
	*J(p.Add(a, u(e))) = r
	a7 = c + 176
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = r
	*I(p.Add(a, v(u(e))+540)) = A
	*J(p.Add(a, v(u(e))+532)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = A
	a8 = c + 188
	*I(p.Add(a, v(u(e))+4)) = a8
	*I(p.Add(a, u(a7))) = a8
	cp = 12
	cq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	cr = cq + ax
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(cr))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = r
	*H(p.Add(a, v(u(e))+1088)) = h(A)
	*B(p.Add(a, v(u(e))+1090)) = b(A)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	a9 = *I(p.Add(a, v(u(aw))+80))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1308, 4))) = cf
	*I(p.Add(a, v(u(c))+1304)) = cs
	ct = *I(p.Add(a, v(u(a9))+20))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 48, 4)))
	ba = i(u(cu)>>1) & 15
	if ba != 0 {
		goto x
	}
	fi = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1344, 8))) = fi
y:
	*I(p.Add(a, v(u(c))+52)) = 1953
	*I(p.Add(a, v(u(c))+48)) = 518209
	fj = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+40)) = fj
	az = 0
	cA = Fn53750(m, c+1304, c+1344, 1, az, az, c+40, c+168, az)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 184, 4)))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 55, 1))))
	cD = i(*B(p.Add(a, v(u(w))+54)))
	cE = i(*B(p.Add(a, v(u(w))+47)))
	cF = i(*B(p.Add(a, v(u(w))+46)))
	cG = i(*S(p.Add(a, v(u(w))+42)))
	cH = i(*B(p.Add(a, v(u(w))+41)))
	cI = i(*B(p.Add(a, v(u(w))+40)))
	Fn57561(m, c+168)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto i
	}
	if cG < 0 {
		goto z
	}
	bd = -125
A:
	be = 8
	cN = Fn53157(m, c+168)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		q = c
		goto e
	}
	bf = *I(p.Add(a, u(l0)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	cQ = *I(p.Add(a, u(bf)))
	aA = cQ
	aB = cP
	aC = at + 1
	aD = cI<<8 | cH + au + bd - (cF<<(uint(be)%32) | cE)
	aE = cD<<(uint(be)%32) | cC + av
w:
	bg = a2 + 1
	if u(bg) < u((aB-aA)>>2) {
		ar = ar + 4
		as = aA
		a1 = aB
		at = aC
		au = aD
		av = aE
		a2 = bg
		goto v
	}
	V = 0
	cR = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	bh = *I(p.Add(a, v(u(l0))+4))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 20, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 48, 4)))
	cU = *I(p.Add(a, v(u(l0))+8))
	fl = *J(p.Add(a, base.MemoryEA(m, v(u(cU)), 48, 8)))
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(c+132)), 0, 1))) = b(V)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+141)), 0, 8))) = y
	*J(p.Add(a, v(u(c))+96)) = y
	*I(p.Add(a, v(u(c))+84)) = cc
	*I(p.Add(a, v(u(c))+80)) = V
	*J(p.Add(a, v(u(c))+72)) = y
	*J(p.Add(a, v(u(c))+64)) = fl
	*I(p.Add(a, v(u(c))+56)) = V
	*I(p.Add(a, v(u(c))+52)) = bh
	*I(p.Add(a, v(u(c))+48)) = V
	*J(p.Add(a, v(u(c))+124)) = y
	*I(p.Add(a, v(u(c))+120)) = aY
	*J(p.Add(a, v(u(c))+136)) = y
	aF = 1
	bi = cT & aF
	*B(p.Add(a, v(u(c))+92)) = b(bi)
	if bi != 0 {
		goto B
	}
	bj = -137
C:
	bk = cR + bj
	W = base.B2i32(u(aF) < u(aC)) & base.B2i32(u(bk) <= u(i(u(aE<<(uint(aF)%32)+3)>>2)+aD))
	bl = l1 + W
	*I(p.Add(a, v(u(c))+88)) = bl
	bm = c + 176
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = G
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = x
	bn = c + 188
	*I(p.Add(a, u(bm))) = bn
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 4))) = x
	*J(p.Add(a, v(u(c))+700)) = G
	*I(p.Add(a, v(u(c))+172)) = bn
	cV = 180
	cW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(180), 4)))))
	bo = 1
	cX = cW + bo
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(180), 4))), u(cX))
	bp = c + 720
	*J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4))) = x
	bq = c + 732
	*I(p.Add(a, u(bp))) = bq
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1252, 4))) = x
	*J(p.Add(a, v(u(c))+1244)) = G
	*I(p.Add(a, v(u(c))+716)) = bq
	cY = 724
	cZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(724), 4)))))
	c0 = cZ + bo
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(724), 4))), u(c0))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = x
	*B(p.Add(a, v(u(c))+1258)) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 4))) = x
	f = c + 168
	aG = 1
	C = 0
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = s
	br = c + 720
	*J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(aG)
	*I(p.Add(a, v(u(f))+1084)) = C
	*J(p.Add(a, v(u(f))+1076)) = s
	bs = c + 732
	*I(p.Add(a, v(u(f))+548)) = bs
	*I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4))) = C
	*I(p.Add(a, u(br))) = bs
	c1 = 556
	c2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	c3 = c2 + aG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(c3))
	*J(p.Add(a, u(f))) = s
	bt = c + 176
	*J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8))) = s
	*I(p.Add(a, v(u(f))+540)) = C
	*J(p.Add(a, v(u(f))+532)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = C
	bu = c + 188
	*I(p.Add(a, v(u(f))+4)) = bu
	*I(p.Add(a, u(bt))) = bu
	c4 = 12
	c5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	c6 = c5 + aG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(c6))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = s
	*H(p.Add(a, v(u(f))+1088)) = h(C)
	*B(p.Add(a, v(u(f))+1090)) = b(C)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	c7 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1308, 4))) = 2899
	*I(p.Add(a, v(u(c))+1304)) = 518209
	fm = *J(p.Add(a, v(u(c))+1304))
	*J(p.Add(a, v(u(c))+32)) = fm
	bv = c7 + 472
	Fn58611(m, bv, 0, c+32)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		o = c
		goto g
	}
	bw = Fn53755(m, c+168, 8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		o = c
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4))) = bv
	*I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4))) = 128
	if W != 0 {
		goto D
	}
	Fn56390(m, c+48)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		o = c
		goto g
	}
D:
	bx = 0
	L = bx
	X = 1
	N = bx
E:
	by = *I(p.Add(a, u(l0)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	bz = *I(p.Add(a, u(by)))
	if u(L) < u((db-bz)>>2) {
		goto F
	}
	if W == 0 {
		goto j
	}
	bA = L
	Y = bl
	Z = N
G:
	if u(Z) <= u(bk) {
		goto H
	}
	bB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1352, 4))) = bB
	*J(p.Add(a, v(u(c))+1344)) = 0
	*I(p.Add(a, v(u(c))+1340)) = bB
	bC = *I(p.Add(a, v(u(l0))+8))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 496, 4)))
	if bD != 0 {
		goto I
	}
	Fn58989(m, 205767, 518209, 3022)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		g = 0
		goto c
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fg = i(m.ExcTag)
	fv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 156, 4)))
	if aT == 0 {
		goto J
	}
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 164, 4)))
	Fn9018(m, aT, fh-aT)
	a = m.M
J:
	{
		m.ExcTag = u(fg)
		m.ExcVals[0] = v(fv)
		m.ExcPending = 1
	}
K:
	return 0
u:
	Fn58989(m, 205767, 518209, 2871)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		q = c
		goto e
	}
	goto d
i:
	cK = i(m.ExcTag)
	fk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = Fn53157(m, c+168)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		q = c
		goto e
	}
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(fk)
		m.ExcPending = 1
	}
	q = c
	goto e
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1344, 4))) = i(512) << (uint(ba) % 32) & 130048
	cv = 0
	cw = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	cx = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	bb = (cw | cx<<16) & 131071
	if bb != 0 {
		goto L
	}
	ay = 147456
M:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1348, 2))) = h(ay)
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1350, 1))))
	bc = 16
	cz = i(u(cy<<(uint(bc)%32)&16515072|ay) >> (uint(bc) % 32))
	*B(p.Add(a, v(u(c))+1350)) = b(cz)
	goto y
L:
	ay = bb | 131072
	goto M
z:
	bd = -120
	goto A
B:
	bj = -132
	goto C
g:
	fa = i(m.ExcTag)
	fu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	fb = Fn53157(m, o+168)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		q = o
		goto e
	}
	fd = Fn56369(m, o+48)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		q = o
		goto e
	}
	{
		m.ExcTag = u(fa)
		m.ExcVals[0] = v(fu)
		m.ExcPending = 1
	}
	q = o
	goto e
k:
	L = L + 1
	X = b7
	N = b8
	goto E
l:
	b7 = 0
	b8 = b6
	goto k
a:
	e7 = i(m.ExcTag)
	ft = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn57561(m, c+168)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto N
	}
	{
		m.ExcTag = u(e7)
		m.ExcVals[0] = v(ft)
		m.ExcPending = 1
	}
	o = c
	goto g
F:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bz+L<<2)), 0, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 92, 4)))
	if ez != l1 {
		b7 = X
		b8 = N
		goto k
	}
	eA = *I(p.Add(a, v(u(bU))+16))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(eA+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1348, 4))) = bV
	bW = *I(p.Add(a, v(u(l0))+4))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 24, 4)))
	*I(p.Add(a, v(u(c))+1344)) = eB
	eC = *I(p.Add(a, v(u(bW))+20))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 48, 4)))
	bX = i(u(eD)>>1) & 15
	if bX != 0 {
		goto O
	}
	fr = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1328)) = fr
P:
	*I(p.Add(a, v(u(c))+1308)) = 2924
	*I(p.Add(a, v(u(c))+1304)) = 518209
	fs = *J(p.Add(a, v(u(c))+1304))
	*J(p.Add(a, v(u(c))+24)) = fs
	aQ = 0
	aR = Fn53750(m, c+1344, c+1328, 2, aQ, aQ, c+24, c+168, aQ)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 184, 4)))
	eK = i(*S(p.Add(a, base.MemoryEA(m, v(u(aS)), 42, 1))))
	if eK < 0 {
		goto Q
	}
	b0 = 101
R:
	Q = aS + b0
	b1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+-2)), 0, 2))))
	b2 = 8
	b3 = b1<<(uint(b2)%32) | i(u(b1)>>(uint(b2)%32))
	b4 = b3 & 65535
	eL = 0
	R = *I(p.Add(a, k[13]))
	aj = Q & (eL - R)
	eM = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 42, 1))))
	if -1 < eM {
		E = b4
		goto m
	}
	if b3&65535 != 0 {
		goto S
	}
	E = 0
m:
	if u(E) < u(R) {
		goto T
	}
	ak = *I(p.Add(a, v(u(aj))+34))
	al = *I(p.Add(a, v(u(aj))+4))
	am = 24
	an = 65280
	ao = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = al<<(uint(am)%32) | al&an<<(uint(ao)%32) | (i(u(al)>>(uint(ao)%32))&an | i(u(al)>>(uint(am)%32)))
	*I(p.Add(a, u(c))) = E
	*I(p.Add(a, v(u(c))+8)) = Q
	*I(p.Add(a, v(u(c))+4)) = (R + -1) & Q
	*I(p.Add(a, v(u(c))+12)) = ak<<(uint(am)%32) | ak&an<<(uint(ao)%32) | (i(u(ak)>>(uint(ao)%32))&an | i(u(ak)>>(uint(am)%32)))
	eN = *I(p.Add(a, k[14]))
	eO = Fn9386(m, eN, 1557723, c)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto d
n:
	eu = Fn53157(m, c+168)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = Fn56369(m, c+48)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if P == 0 {
		aU = aO
		goto h
	}
	*I(p.Add(a, v(u(c))+160)) = P
	ey = *I(p.Add(a, v(u(c))+164))
	Fn9018(m, P, ey-P)
	a = m.M
	aU = aO
	goto h
j:
	eg = *I(p.Add(a, v(u(c))+76))
	eh = *I(p.Add(a, v(u(c))+56))
	Fn57541(m, eg+12, -1, 4, eh)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto U
	}
	ek = *I(p.Add(a, v(u(c))+76))
	el = *I(p.Add(a, v(u(c))+56))
	Fn57541(m, ek+8, -1, 4, el)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto V
	}
	eo = *I(p.Add(a, v(u(c))+56))
	Fn56409(m, c+48, eo)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn56393(m, c+48)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn57561(m, c+168)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn56394(m, c+48)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *I(p.Add(a, v(u(c))+156))
	P = et
	aO = 10
	goto n
o:
	Fn57561(m, c+168)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto W
	}
	P = bS
	aO = bT
	goto n
p:
	eb = Fn56431(m, c+1328)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(c))+1344))
	if ai == 0 {
		goto X
	}
	*I(p.Add(a, v(u(c))+1348)) = ai
	ed = *I(p.Add(a, v(u(c))+1352))
	Fn9018(m, ai, ed-ai)
	a = m.M
X:
	if ah != 10 {
		bS = bQ
		bT = ah
		goto o
	}
	bA = ah
	Y = Y + 1
	Z = bR
	goto G
Y:
	bP = *I(p.Add(a, v(u(c))+1344))
	*I(p.Add(a, v(u(c))+156)) = bP
	*I(p.Add(a, v(u(c))+1344)) = aa
	fq = *J(p.Add(a, v(u(c))+1348))
	*I(p.Add(a, v(u(c))+1348)) = bI
	d9 = *I(p.Add(a, v(u(c))+164))
	*J(p.Add(a, v(u(c))+160)) = fq
	*I(p.Add(a, v(u(c))+1352)) = d9
	ea = *I(p.Add(a, v(u(c))+1340))
	bQ = bP
	ah = 10
	bR = ea
	goto p
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*I(p.Add(a, v(u(c))+88)) = Y
	Fn56390(m, c+48)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto f
	}
	d3 = *I(p.Add(a, v(u(c))+160))
	bM = *I(p.Add(a, v(u(c))+156))
	ag = bM
Z:
	if ag == d3 {
		goto j
	}
	d4 = *I(p.Add(a, v(u(l0))+4))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	d5 = Fn56402(m, d4, bN)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bO = Fn56392(m, c+48, bN, d5)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto f
	}
	if bO == 10 {
		ag = ag + 4
		goto Z
	}
	bS = bM
	bT = bO
	goto o
c:
	d0 = i(m.ExcTag)
	fp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if g == 0 {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1348, 4))) = g
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1352, 4)))
	Fn9018(m, g, d1-g)
	a = m.M
aa:
	{
		m.ExcTag = u(d0)
		m.ExcVals[0] = v(fp)
		m.ExcPending = 1
	}
	goto a
I:
	bE = *I(p.Add(a, v(u(l0))+4))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 48, 4)))
	bF = de & 1
	if bF != 0 {
		goto ab
	}
	bG = -137
ac:
	df = *I(p.Add(a, k[13]))
	if u(bG+df) < u(Z) {
		goto ad
	}
	Fn58989(m, 427388, 518209, 3026)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		g = 0
		goto c
	}
	goto d
ad:
	d = Fn9055(m, 104)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		g = bA
		goto c
	}
	if d != 0 {
		goto ae
	}
	bH = Fn9036(m, 4)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4))) = 9706628
	Fn9040(m, bH, 9706744, 3542)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		g = 0
		goto c
	}
	goto d
ab:
	bG = -132
	goto ac
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = Y
	*J(p.Add(a, v(u(d))+32)) = -4294967296
	z = 0
	*J(p.Add(a, v(u(d))+24)) = z
	O = 0
	*I(p.Add(a, v(u(d))+8)) = O
	*I(p.Add(a, v(u(d))+4)) = bE
	*I(p.Add(a, u(d))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4))) = bD
	fn = *J(p.Add(a, v(u(bC))+48))
	*J(p.Add(a, v(u(d))+48)) = z
	*B(p.Add(a, v(u(d))+44)) = b(bF)
	*J(p.Add(a, v(u(d))+16)) = fn
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 8))) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(d+84)), 0, 1))) = b(O)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d+93)), 0, 8))) = z
	*I(p.Add(a, v(u(c))+1336)) = d
	*B(p.Add(a, v(u(c))+1328)) = b(O)
	*I(p.Add(a, v(u(c))+1332)) = c + 1336
	*I(p.Add(a, v(u(c))+1324)) = -1
	Fn56389(m, d)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		g = d
		goto c
	}
	dl = *I(p.Add(a, v(u(c))+1336))
	Fn56390(m, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		g = d
		goto c
	}
	dn = *I(p.Add(a, v(u(c))+1336))
	Fn56398(m, dn, -1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		g = d
		goto c
	}
	dp = *I(p.Add(a, v(u(c))+1336))
	Fn56397(m, dp, -1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		g = d
		goto c
	}
	aa = *I(p.Add(a, v(u(c))+156))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	dr = i(*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))))
	ds = dr | 16
	*H(p.Add(a, u(aH))) = h(ds)
	*I(p.Add(a, v(u(c))+1308)) = l0
	*I(p.Add(a, v(u(c))+1320)) = c + 1324
	*I(p.Add(a, v(u(c))+1316)) = c + 1340
	*I(p.Add(a, v(u(c))+1312)) = c + 1344
	*I(p.Add(a, v(u(c))+1304)) = c + 1336
	bI = *I(p.Add(a, v(u(c))+160))
	ab = aH
	aI = O
	ac = aa
af:
	if ac == bI {
		goto ag
	}
	dt = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bJ = Fn56402(m, dt, aJ)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		l = ab
		goto b
	}
	dv = *I(p.Add(a, v(u(c))+1336))
	ad = Fn56392(m, dv, aJ, bJ)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		l = ab
		goto b
	}
	if aI != 0 {
		goto ah
	}
	bK = *I(p.Add(a, v(u(c))+1336))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	Fn56409(m, bK, dx)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		l = ad
		goto b
	}
ah:
	if ad != 1000 {
		af = ad
		goto q
	}
	Fn56430(m, c+1304)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		l = ad
		goto b
	}
	n = *I(p.Add(a, v(u(c))+1336))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if ae != 0 {
		goto ai
	}
	Fn58989(m, 205663, 518209, 1029)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto f
	}
	goto d
b:
	dW = i(m.ExcTag)
	fo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dX = Fn56431(m, c+1328)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		g = l
		goto c
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1344, 4)))
	{
		m.ExcTag = u(dW)
		m.ExcVals[0] = v(fo)
		m.ExcPending = 1
	}
	g = dZ
	goto c
ag:
	Fn56430(m, c+1304)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		l = ab
		goto b
	}
	goto Y
aj:
	bQ = aa
	ah = af
	bR = Z
	goto p
q:
	if af == 10 {
		ab = af
		aI = aI + 1
		ac = ac + 4
		goto af
	}
	goto aj
ai:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 1104, 4)))
	if dB != 12231 {
		goto ak
	}
	Fn58989(m, 1469476, 518209, 1030)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto f
	}
	goto d
ak:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	if dD != -1 {
		goto al
	}
	Fn58989(m, 869923, 518209, 1031)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto f
	}
	goto d
al:
	dF = Fn53157(m, ae)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		l = ae
		goto b
	}
	aK = *I(p.Add(a, u(n)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	Fn59059(m, aK)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto f
	}
	if aL == 0 {
		D = aL
		goto am
	}
	aM = aL
an:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	Fn59057(m, aK, aM)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto f
	}
	if aN != 0 {
		aM = aN
		goto an
	}
	D = aN
am:
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8))) = aq
	*J(p.Add(a, v(u(n))+32)) = -4294967296
	*J(p.Add(a, v(u(n))+24)) = aq
	bL = 0
	*I(p.Add(a, u(n))) = bL
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(n+56)), 0, 8))) = aq
	*B(p.Add(a, base.MemoryEA(m, v(u(n+84)), 0, 1))) = b(bL)
	dJ = *I(p.Add(a, v(u(c))+1336))
	Fn56389(m, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		l = D
		goto b
	}
	dL = *I(p.Add(a, v(u(c))+1336))
	Fn56390(m, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		l = D
		goto b
	}
	dN = *I(p.Add(a, v(u(c))+1336))
	dO = *I(p.Add(a, v(u(c))+1324))
	Fn56398(m, dN, dO)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		l = D
		goto b
	}
	dQ = *I(p.Add(a, v(u(c))+1336))
	Fn56397(m, dQ, -1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		l = D
		goto b
	}
	dS = *I(p.Add(a, v(u(c))+1336))
	dT = Fn56392(m, dS, aJ, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		l = D
		goto b
	}
	af = dT
	goto q
W:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*I(p.Add(a, v(u(c))+1328)) = i(512) << (uint(bX) % 32) & 130048
	eE = 0
	eF = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	eG = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	bY = (eF | eG<<16) & 131071
	if bY != 0 {
		goto ao
	}
	aP = 147456
ap:
	*H(p.Add(a, v(u(c))+1332)) = h(aP)
	eH = i(*B(p.Add(a, v(u(c))+1334)))
	bZ = 16
	eI = i(u(eH<<(uint(bZ)%32)&16515072|aP) >> (uint(bZ) % 32))
	*B(p.Add(a, v(u(c))+1334)) = b(eI)
	goto P
ao:
	aP = bY | 131072
	goto ap
Q:
	b0 = 99
	goto R
S:
	E = (R + -1) & (Q + b4)
	goto m
T:
	if E != 0 {
		goto aq
	}
	T = 0
ar:
	b5 = (R + -1) & T
	switch b5 + -99 {
	case 0, 2:
		goto r
	case 1:
		goto as
	default:
	}
	switch b5 + -112 {
	case 0, 4:
		goto r
	default:
	}
as:
	if l1 == 0 {
		goto s
	}
	if X&1 == 0 {
		goto at
	}
	Fn54480(m, T, c+168)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
s:
	if W == 0 {
		goto au
	}
	eU = *I(p.Add(a, v(u(l0))+4))
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ap = Fn53958(m, eU, T, bV, eV, l1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1304)) = ap
	eX = *I(p.Add(a, v(u(l0))+4))
	eY = Fn56402(m, eX, ap)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if X&1 == 0 {
		goto av
	}
	e0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	e1 = e0 | 16
	*H(p.Add(a, u(ap))) = h(e1)
av:
	Fn56432(m, c+156, c+1304)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	b6 = eY + N
	goto l
r:
	Fn58989(m, 1444256, 518209, 2927)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto d
aq:
	T = aj + E
	goto ar
at:
	Fn54482(m, aR, T, c+168)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto s
au:
	e3 = Fn56396(m, c+48, aS)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *I(p.Add(a, v(u(l0))+4))
	Fn54452(m, e5, aR, l1, c+168)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	b6 = N
	goto l
N:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		o = c
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aD, bt, c, bu, ac, d, bv, g, bw, bx, aE, aF, Q, f, by, bz i
	var bA, ad, bB, bC, ae, bD, aG, aH, af, aI, x, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, ag, bP, bQ, R, bR, bS, bT, aJ, bU, bV i
	var bW, bX, bY, ah, s, bZ, b0, b1, b2, aK, y, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ai, ch, ci, S, cj, ck, cl i
	var aL, cm, cn, co, cp, cq, cr, cs, T, h, e, U, ct, aM, cu, cv i
	var aN, cw, cx, cy, cz, aO, cA, cB, cC, aP, cD, cE, cF, cG, aQ, cH i
	var cI, cJ, cK, cL, cM, aR, cN, cO, aS, cP, cQ, H, cR, aT, aU, K i
	var aV, aW, cS, aX, cT, cU, cV, cW, cX, V, cY, aj, cZ, aY, c0, c1 i
	var c2, c3, ak, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg i
	var dh, L, di, dj, aZ, a0, al, am, dk, dl, dm, dn, a1, a2, do, dp i
	var dq, dr, N, an, ds, dt, du, a3, dv, dw, dx, dy, dz, dA, dB, l i
	var dC, ao, dD, a4, dE, dF, dG, q, a5, z, ap, a6, A, a7, dH, dI i
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, a8, a9, C, dT, dU, dV i
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, aq, d9, ea i
	var W, eb, ec, ar, ed, ee, as, ef, ba, bb, at, eg, bc, eh, ei, ej i
	var ek, el, au, O, em, en, eo, ep, bd, D, eq, er, es, et, eu, ev i
	var ew, ex, ey, ez, eA, eB, eC, eD, av, eE, eF, X, eG, eH, eI, r i
	var be, bf, bg, E, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, aw i
	var eU, eV, Y, eW, eX, ax, eY, eZ, ay, e0, bh, bi, az, e1, bj, e2 i
	var e3, e4, e5, e6, aA, e7, e8, e9, fa, fb, t, fc, fd, fe, ff, bk i
	var F, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, aB i
	var fu, fv, Z, fw, fx, fy, bl, fz, fA, n, aa i
	var bm, o, fB, bn, fC, fD, fE, fF, fG, fH, fI, fJ, aC, fK, bo, G j
	var fL, bp, P, fM, fN, fO, bq, fP, fQ, br, fR, fS, fT, fU, fV, fW j
	var fX, fY, ab, w, fZ, bs, f0, f1, f2, f3, f4, f5 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bR, b1, ca, cc, cj, cr, c6, dg, dq, dz, dQ, d1, d4, eb, eo
	_, _, _, _, _, _, _, _, _, _ = ex, ez, eG, eP, eW, fa, fe, fn, fp, fw
	aD = 0
	bt = m.G0
	c = bt - 128
	m.G0 = c
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if aD < bu {
		aa = aD
		goto h
	}
	ac = 0
	if ac < l3 {
		goto H
	}
	*I(p.Add(a, u(l4))) = 1
	aa = ac
h:
	m.G0 = c + 128
	return aa
H:
	d = Fn59119(m, l0, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	if bm == 0 {
		aa = ac
		goto h
	}
	g = l3 + -1
	if l3 == 1 {
		ab = bm
		w = 0
		goto x
	}
	bw = *I(p.Add(a, v(u(d))+4))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 108, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	aF = l3 + -2
	Q = c + 26
	o = 0
	f = 0
I:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4)))
	if 0 < by {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	bz = Fn59132(m, d, c+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto y
	}
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if fB != 0 {
		goto z
	}
	bn = *J(p.Add(a, v(u(d))+24))
	fC = *J(p.Add(a, v(u(l1))+16))
	if bn != fC {
		goto z
	}
	fD = j(*I(p.Add(a, v(u(l1))+28)))
	if bn == fD {
		goto J
	}
z:
	ad = 0
	*I(p.Add(a, v(u(c))+12)) = ad
	fE = *J(p.Add(a, v(u(d))+112))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 28, 4)))
	ae = m.T0[bC].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, o, fE, ad, ad, c+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aG = 1
	aH = ae + aG
	af = aH << (uint(aG) % 32)
	if af != 0 {
		goto K
	}
	s = 11206224
L:
	fH = *J(p.Add(a, v(u(d))+112))
	bZ = *I(p.Add(a, v(u(l1))+52))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 28, 4)))
	b1 = m.T0[b0].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, o, fH, s, aH, l4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aK = l2 + f<<2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if y == 0 {
		goto M
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 20, 4)))
	fI = m.T0[b4].(func(*base.Module, i) j)(m, y)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, u(l4)))
	if 0 < b6 {
		goto i
	}
	b7 = i(*B(p.Add(a, v(u(y))+8)))
	if b7&8 != 0 {
		goto N
	}
	*I(p.Add(a, u(l4))) = 30
i:
	if s == 11206224 {
		goto g
	}
	cl = 0
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if aL == cl {
		goto O
	}
	cm = *I(p.Add(a, k[15]))
	m.T0[aL].(func(*base.Module, i, i))(m, cm, s)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
g:
	aC = *J(p.Add(a, v(u(d))+120))
	if aE < 1 {
		z = f
		goto A
	}
	if aF <= f {
		z = f
		goto A
	}
	T = l2 + 4 + f<<2
	h = 1
P:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, v(u(d))+16))
	ct = *I(p.Add(a, u(l4)))
	if 0 < ct {
		bo = -1
		goto B
	}
	aM = *I(p.Add(a, v(u(d))+260))
	if aM < 1 {
		goto Q
	}
	*I(p.Add(a, u(l4))) = aM
	G = -1
j:
	cA = *I(p.Add(a, u(l4)))
	if 0 < cA {
		bp = -1
		goto C
	}
	cB = i(*B(p.Add(a, v(u(d))+106)))
	if cB != 0 {
		goto R
	}
	*I(p.Add(a, u(l4))) = 66306
	P = -1
D:
	cH = *I(p.Add(a, u(l4)))
	if 0 < cH {
		q = e
		goto c
	}
	if G != P {
		goto S
	}
	if e == 0 {
		goto T
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 20, 4)))
	fM = m.T0[cJ].(func(*base.Module, i) j)(m, e)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *I(p.Add(a, u(l4)))
	if 0 < cL {
		q = e
		goto c
	}
	cM = i(*B(p.Add(a, v(u(e))+8)))
	if cM&8 != 0 {
		goto U
	}
	*I(p.Add(a, u(l4))) = 30
	q = e
c:
	*I(p.Add(a, u(T))) = q
	a5 = h + 1
	if aE <= h {
		goto V
	}
	if f+h < aF {
		T = T + 4
		h = a5
		goto P
	}
V:
	z = f + a5 + -1
A:
	bq = *J(p.Add(a, v(u(d))+96))
	if aC != bq {
		goto W
	}
	ap = z + 1
	if l3 <= ap {
		n = z
		goto b
	}
	a6 = l2 + ap<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	if A != 0 {
		goto X
	}
	a7 = 0
	dH = Fn60591(m, a7, a7, 0, l4)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*I(p.Add(a, u(a6))) = dH
k:
	n = ap
b:
	aa = n + 1
	goto h
a:
	return 0
x:
	if ab <= w {
		n = g
		goto b
	}
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if fZ != 0 {
		goto l
	}
	bs = *J(p.Add(a, v(u(d))+24))
	f0 = *J(p.Add(a, v(u(l1))+16))
	if bs != f0 {
		goto l
	}
	f1 = j(*I(p.Add(a, v(u(l1))+28)))
	if bs != f1 {
		goto l
	}
	bf = base.I32_wrap_i64(w)
	bg = l2 + g<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	if E == 0 {
		goto Y
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 20, 4)))
	f2 = m.T0[eK].(func(*base.Module, i) j)(m, E)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *I(p.Add(a, u(l4)))
	if 0 < eM {
		n = g
		goto b
	}
	eN = i(*B(p.Add(a, v(u(E))+8)))
	if eN&8 != 0 {
		goto Z
	}
	*I(p.Add(a, u(l4))) = 30
	n = g
	goto b
aa:
	ab = bq
	w = aC
	goto x
ab:
	be = z + 1
	if be < g {
		o = aC
		f = be
		goto I
	}
	goto aa
f:
	n = r
	goto b
y:
	fQ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if fQ != 0 {
		goto m
	}
	br = *J(p.Add(a, v(u(d))+24))
	fR = *J(p.Add(a, v(u(l1))+16))
	if br != fR {
		goto m
	}
	fS = j(*I(p.Add(a, v(u(l1))+28)))
	if br != fS {
		goto m
	}
	a8 = base.I32_wrap_i64(o)
	a9 = l2 + f<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if C == 0 {
		goto ac
	}
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 20, 4)))
	fT = m.T0[dU].(func(*base.Module, i) j)(m, C)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *I(p.Add(a, u(l4)))
	if 0 < dW {
		r = f
		goto f
	}
	dX = i(*B(p.Add(a, v(u(C))+8)))
	if dX&8 != 0 {
		goto ad
	}
	*I(p.Add(a, u(l4))) = 30
	r = f
	goto f
ae:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	fJ = *J(p.Add(a, v(u(d))+112))
	cp = *I(p.Add(a, v(u(x))+52))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 32, 4)))
	cr = m.T0[cq].(func(*base.Module, i, j, j, i, i, i) i)(m, x, 0, fF, co+base.I32_wrap_i64(o)<<1, base.I32_wrap_i64(fJ-o), l4)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto g
af:
	*I(p.Add(a, u(l4))) = 7
	r = f
	goto f
K:
	bT = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if aJ == bT {
		goto ag
	}
	bU = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	bV = m.T0[aJ].(func(*base.Module, i, i) i)(m, bU, af)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ah = bV
ah:
	if ah == 0 {
		goto af
	}
	s = ah
	goto L
J:
	aI = l2 + f<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if x == 0 {
		goto ai
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4)))
	fF = m.T0[bF].(func(*base.Module, i) j)(m, x)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, u(l4)))
	if 0 < bH {
		goto g
	}
	bI = i(*B(p.Add(a, v(u(x))+8)))
	if bI&8 != 0 {
		goto ae
	}
	*I(p.Add(a, u(l4))) = 30
	goto g
ai:
	base.MemoryFill(m, c+16, i(0), i(112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 112
	*I(p.Add(a, v(u(c))+16)) = 878368812
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	fG = *J(p.Add(a, v(u(d))+112))
	bK = Fn60591(m, c+16, bJ+base.I32_wrap_i64(o)<<1, fG-o, l4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, u(l4)))
	if 0 < bM {
		R = 0
		goto n
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 16, 4)))
	ag = m.T0[bO].(func(*base.Module, i, i, i, i) i)(m, 0, c+16, 1, l4)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if ag != 0 {
		R = ag
		goto n
	}
	bQ = *I(p.Add(a, u(l4)))
	if 0 < bQ {
		R = ag
		goto n
	}
	*I(p.Add(a, u(l4))) = 7
	R = 0
n:
	*I(p.Add(a, u(aI))) = R
	bR = Fn60589(m, c+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto g
ag:
	bX = Fn9055(m, af)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ah = bX
	goto ah
M:
	base.MemoryFill(m, c+16, i(0), i(112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 112
	*I(p.Add(a, v(u(c))+16)) = 878368812
	cc = Fn60591(m, c+16, s, base.I64_extend_i32_s(ae), l4)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *I(p.Add(a, u(l4)))
	if 0 < ce {
		S = 0
		goto o
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 16, 4)))
	ai = m.T0[cg].(func(*base.Module, i, i, i, i) i)(m, 0, c+16, 1, l4)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if ai != 0 {
		S = ai
		goto o
	}
	ci = *I(p.Add(a, u(l4)))
	if 0 < ci {
		S = ai
		goto o
	}
	*I(p.Add(a, u(l4))) = 7
	S = 0
o:
	*I(p.Add(a, u(aK))) = S
	cj = Fn60589(m, c+16)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto i
N:
	b8 = *I(p.Add(a, v(u(y))+52))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 32, 4)))
	ca = m.T0[b9].(func(*base.Module, i, j, j, i, i, i) i)(m, y, 0, fI, s, ae, l4)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto i
O:
	Fn9058(m, s)
	a = m.M
	goto g
B:
	G = bo
	goto j
Q:
	cu = i(*B(p.Add(a, v(u(d))+106)))
	if cu == 0 {
		*I(p.Add(a, u(l4))) = 66306
		G = -1
		goto j
	}
	if h < 0 {
		goto aj
	}
	cv = *I(p.Add(a, v(u(d))+4))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 108, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if h <= cw {
		goto ak
	}
aj:
	*I(p.Add(a, u(l4))) = 8
	G = -1
	goto j
ak:
	if h != 0 {
		goto al
	}
	aO = d + 112
am:
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	bo = fK
	goto B
al:
	cx = *I(p.Add(a, v(u(d))+152))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy+h<<2+-4)), 0, 4)))
	aO = cx + cz<<3 + 16
	goto am
C:
	P = bp
	goto D
R:
	if h < 0 {
		goto an
	}
	cC = *I(p.Add(a, v(u(d))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 108, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	if h <= cD {
		goto ao
	}
an:
	*I(p.Add(a, u(l4))) = 8
	P = -1
	goto D
ao:
	if h != 0 {
		goto ap
	}
	aQ = d + 120
aq:
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	bp = fL
	goto C
ap:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE+h<<2+-4)), 0, 4)))
	cG = *I(p.Add(a, v(u(d))+152))
	aQ = cF<<3 + cG + 24
	goto aq
d:
	dC = i(*B(p.Add(a, v(u(c))+24)))
	if dC == 0 {
		q = l
		goto c
	}
	ao = *I(p.Add(a, v(u(c))+16))
	if ao == 11206224 {
		q = l
		goto c
	}
	dD = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if a4 == dD {
		goto ar
	}
	dE = *I(p.Add(a, k[15]))
	m.T0[a4].(func(*base.Module, i, i))(m, dE, ao)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto as
	}
	q = l
	goto c
at:
	Fn9058(m, N)
	a = m.M
	l = L
	goto d
au:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	*I(p.Add(a, v(u(an))+8)) = dB | 32
	l = an
	goto d
e:
	dy = i(m.ExcTag)
	fO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dz = Fn59178(m, c+16)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	{
		m.ExcTag = u(dy)
		m.ExcVals[0] = v(fO)
		m.ExcPending = 1
	}
	goto a
E:
	an = Fn60591(m, 0, N, base.I64_extend_i32_s(H), l4)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto e
	}
	dt = *I(p.Add(a, u(l4)))
	if dt < 1 {
		goto au
	}
	if N == 11206224 {
		l = L
		goto d
	}
	du = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if a3 == du {
		goto at
	}
	dv = 0
	dw = *I(p.Add(a, k[15]))
	m.T0[a3].(func(*base.Module, i, i))(m, dw, N)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto e
	}
	l = dv
	goto d
U:
	a2 = 0
	do = *I(p.Add(a, v(u(e))+52))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 32, 4)))
	dq = m.T0[dp].(func(*base.Module, i, j, j, i, i, i) i)(m, e, 0, fM, a2, a2, l4)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	q = e
	goto c
S:
	aS = 0
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 52, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 28, 4)))
	H = m.T0[cQ].(func(*base.Module, i, j, j, i, i, i) i)(m, U, G, P, aS, aS, l4)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aT = *I(p.Add(a, u(l4)))
	if aT == 15 {
		goto av
	}
	if 0 < aT {
		q = e
		goto c
	}
av:
	aU = 0
	*I(p.Add(a, u(l4))) = aU
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(aU)
	*I(p.Add(a, v(u(c))+16)) = Q
	K = H + 1
	aV = 40
	*I(p.Add(a, v(u(c))+20)) = aV
	if H < aV {
		ak = Q
		goto F
	}
	aW = K << 1
	cS = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if aX == cS {
		goto aw
	}
	cT = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	cU = m.T0[aX].(func(*base.Module, i, i) i)(m, cT, aW)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto e
	}
	V = cU
ax:
	if V == 0 {
		goto ay
	}
	cY = i(*B(p.Add(a, v(u(c))+24)))
	if cY == 0 {
		goto p
	}
	aj = *I(p.Add(a, v(u(c))+16))
	if aj == 11206224 {
		goto p
	}
	cZ = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if aY == cZ {
		goto az
	}
	c0 = *I(p.Add(a, k[15]))
	m.T0[aY].(func(*base.Module, i, i))(m, c0, aj)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto e
	}
p:
	c2 = 1
	*B(p.Add(a, v(u(c))+24)) = b(c2)
	*I(p.Add(a, v(u(c))+20)) = K
	*I(p.Add(a, v(u(c))+16)) = V
	ak = V
F:
	c4 = *I(p.Add(a, v(u(U))+52))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 28, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, j, j, i, i, i) i)(m, U, G, P, ak, K, l4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto e
	}
	if e == 0 {
		goto aA
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 20, 4)))
	fN = m.T0[c9].(func(*base.Module, i) j)(m, e)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto e
	}
	db = *I(p.Add(a, u(l4)))
	if 0 < db {
		l = e
		goto d
	}
	dc = i(*B(p.Add(a, v(u(e))+8)))
	if dc&8 != 0 {
		goto aB
	}
	*I(p.Add(a, u(l4))) = 30
	l = e
	goto d
T:
	aR = 0
	cN = Fn60591(m, aR, aR, 0, l4)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	q = cN
	goto c
aw:
	cW = Fn9055(m, aW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto e
	}
	V = cW
	goto ax
ay:
	*I(p.Add(a, u(l4))) = 7
	c3 = *I(p.Add(a, v(u(c))+16))
	ak = c3
	goto F
az:
	Fn9058(m, aj)
	a = m.M
	goto p
aA:
	L = 0
	di = *I(p.Add(a, u(l4)))
	if L < di {
		l = L
		goto d
	}
	dj = i(*B(p.Add(a, v(u(c))+24)))
	if dj != 0 {
		goto aC
	}
	if H < 0 {
		goto q
	}
	aZ = *I(p.Add(a, v(u(c))+20))
	if K < aZ {
		goto aD
	}
	a0 = aZ
aE:
	al = a0 << 1
	am = Fn59308(m, al)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto e
	}
	if am == 0 {
		goto q
	}
	if al == 0 {
		goto aF
	}
	dl = *I(p.Add(a, v(u(c))+16))
	base.MemoryCopy(m, am, dl, al)
aF:
	dm = 0
	*B(p.Add(a, v(u(c))+24)) = b(dm)
	*I(p.Add(a, v(u(c))+20)) = 40
	*I(p.Add(a, v(u(c))+16)) = Q
	N = am
	goto E
aB:
	dd = *I(p.Add(a, v(u(c))+16))
	de = *I(p.Add(a, v(u(e))+52))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 32, 4)))
	dg = m.T0[df].(func(*base.Module, i, j, j, i, i, i) i)(m, e, 0, fN, dd, H, l4)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto e
	}
	l = e
	goto d
q:
	*I(p.Add(a, u(l4))) = 7
	l = L
	goto d
aC:
	dn = 0
	*B(p.Add(a, v(u(c))+24)) = b(dn)
	*I(p.Add(a, v(u(c))+20)) = 40
	a1 = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = Q
	if a1 != 0 {
		N = a1
		goto E
	}
	goto q
aD:
	a0 = K
	goto aE
ar:
	Fn9058(m, ao)
	a = m.M
	q = l
	goto c
as:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dS = *I(p.Add(a, u(l4)))
	if dS <= 0 {
		goto ab
	}
	r = z
	goto f
X:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 20, 4)))
	fP = m.T0[dK].(func(*base.Module, i) j)(m, A)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *I(p.Add(a, u(l4)))
	if 0 < dM {
		goto k
	}
	dN = i(*B(p.Add(a, v(u(A))+8)))
	if dN&8 == 0 {
		*I(p.Add(a, u(l4))) = 30
		goto k
	}
	dO = *I(p.Add(a, v(u(A))+52))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 32, 4)))
	dQ = m.T0[dP].(func(*base.Module, i, j, j, i, i, i) i)(m, A, 0, fP, 11201608, 0, l4)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto k
m:
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ar
	fW = *J(p.Add(a, v(u(d))+96))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 28, 4)))
	as = m.T0[ee].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, o, fW, ar, ar, c+12)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ba = 1
	bb = as + ba
	at = bb << (uint(ba) % 32)
	if at != 0 {
		goto aG
	}
	O = 11206224
aH:
	fX = *J(p.Add(a, v(u(d))+96))
	em = *I(p.Add(a, v(u(l1))+52))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 28, 4)))
	eo = m.T0[en].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, o, fX, O, bb, l4)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bd = l2 + f<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if D == 0 {
		goto aI
	}
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 52, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 20, 4)))
	fY = m.T0[er].(func(*base.Module, i) j)(m, D)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *I(p.Add(a, u(l4)))
	if 0 < et {
		goto r
	}
	eu = i(*B(p.Add(a, v(u(D))+8)))
	if eu&8 != 0 {
		goto aJ
	}
	*I(p.Add(a, u(l4))) = 30
r:
	Fn59310(m, O)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	r = f
	goto f
ac:
	base.MemoryFill(m, c+16, i(0), i(112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 112
	*I(p.Add(a, v(u(c))+16)) = 878368812
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	fV = *J(p.Add(a, v(u(d))+96))
	d4 = Fn60591(m, c+16, d3+a8<<1, fV-o, l4)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *I(p.Add(a, u(l4)))
	if 0 < d6 {
		W = 0
		goto s
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 16, 4)))
	aq = m.T0[d8].(func(*base.Module, i, i, i, i) i)(m, 0, c+16, 1, l4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if aq != 0 {
		W = aq
		goto s
	}
	ea = *I(p.Add(a, u(l4)))
	if 0 < ea {
		W = aq
		goto s
	}
	*I(p.Add(a, u(l4))) = 7
	W = 0
s:
	*I(p.Add(a, u(a9))) = W
	eb = Fn60589(m, c+16)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	r = f
	goto f
ad:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	fU = *J(p.Add(a, v(u(d))+96))
	dZ = *I(p.Add(a, v(u(C))+52))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 32, 4)))
	d1 = m.T0[d0].(func(*base.Module, i, j, j, i, i, i) i)(m, C, 0, fT, dY+a8<<1, base.I32_wrap_i64(fU-o), l4)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	r = f
	goto f
aG:
	eg = 0
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if bc == eg {
		goto aK
	}
	eh = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	ei = m.T0[bc].(func(*base.Module, i, i) i)(m, eh, at)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	au = ei
aL:
	if au != 0 {
		O = au
		goto aH
	}
	*I(p.Add(a, u(l4))) = 7
	r = f
	goto f
aK:
	ek = Fn9055(m, at)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	au = ek
	goto aL
aI:
	base.MemoryFill(m, c+16, i(0), i(112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 112
	*I(p.Add(a, v(u(c))+16)) = 878368812
	ez = Fn60591(m, c+16, O, base.I64_extend_i32_s(as), l4)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *I(p.Add(a, u(l4)))
	if 0 < eB {
		X = 0
		goto t
	}
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 16, 4)))
	av = m.T0[eD].(func(*base.Module, i, i, i, i) i)(m, 0, c+16, 1, l4)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if av != 0 {
		X = av
		goto t
	}
	eF = *I(p.Add(a, u(l4)))
	if 0 < eF {
		X = av
		goto t
	}
	*I(p.Add(a, u(l4))) = 7
	X = 0
t:
	*I(p.Add(a, u(bd))) = X
	eG = Fn60589(m, c+16)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto r
aJ:
	ev = *I(p.Add(a, v(u(D))+52))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ev)), 32, 4)))
	ex = m.T0[ew].(func(*base.Module, i, j, j, i, i, i) i)(m, D, 0, fY, O, as, l4)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto r
G:
	f4 = *J(p.Add(a, v(u(d))+96))
	fc = *I(p.Add(a, v(u(l1))+52))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(fc)), 28, 4)))
	fe = m.T0[fd].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, w, f4, t, bi, l4)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bk = l2 + g<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if F == 0 {
		goto aM
	}
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 4)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(fg)), 20, 4)))
	f5 = m.T0[fh].(func(*base.Module, i) j)(m, F)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *I(p.Add(a, u(l4)))
	if 0 < fj {
		goto u
	}
	fk = i(*B(p.Add(a, v(u(F))+8)))
	if fk&8 != 0 {
		goto aN
	}
	*I(p.Add(a, u(l4))) = 30
u:
	if t == 11206224 {
		n = g
		goto b
	}
	fy = 0
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if bl == fy {
		goto aO
	}
	fz = *I(p.Add(a, k[15]))
	m.T0[bl].(func(*base.Module, i, i))(m, fz, t)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	n = g
	goto b
Z:
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	f3 = *J(p.Add(a, v(u(d))+96))
	e8 = *I(p.Add(a, v(u(E))+52))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 32, 4)))
	fa = m.T0[e9].(func(*base.Module, i, j, j, i, i, i) i)(m, E, 0, f2, e7+bf<<1, base.I32_wrap_i64(f3-w), l4)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	n = g
	goto b
l:
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ax
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(eY)), 28, 4)))
	ay = m.T0[eZ].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, w, ab, ax, ax, c+12)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bh = 1
	bi = ay + bh
	az = bi << (uint(bh) % 32)
	if az != 0 {
		goto aP
	}
	t = 11206224
	goto G
Y:
	base.MemoryFill(m, c+16, i(0), i(112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 112
	*I(p.Add(a, v(u(c))+16)) = 878368812
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	eP = Fn60591(m, c+16, eO+bf<<1, ab-w, l4)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *I(p.Add(a, u(l4)))
	if 0 < eR {
		Y = 0
		goto v
	}
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(eS)), 16, 4)))
	aw = m.T0[eT].(func(*base.Module, i, i, i, i) i)(m, 0, c+16, 1, l4)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if aw != 0 {
		Y = aw
		goto v
	}
	eV = *I(p.Add(a, u(l4)))
	if 0 < eV {
		Y = aw
		goto v
	}
	*I(p.Add(a, u(l4))) = 7
	Y = 0
v:
	*I(p.Add(a, u(bg))) = Y
	eW = Fn60589(m, c+16)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	n = g
	goto b
aP:
	e1 = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if bj == e1 {
		goto aQ
	}
	e2 = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	e3 = m.T0[bj].(func(*base.Module, i, i) i)(m, e2, az)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aA = e3
aR:
	if aA != 0 {
		t = aA
		goto G
	}
	*I(p.Add(a, u(l4))) = 7
	n = g
	goto b
aQ:
	e5 = Fn9055(m, az)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aA = e5
	goto aR
aM:
	base.MemoryFill(m, c+16, i(0), i(112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 112
	*I(p.Add(a, v(u(c))+16)) = 878368812
	fp = Fn60591(m, c+16, t, base.I64_extend_i32_s(ay), l4)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *I(p.Add(a, u(l4)))
	if 0 < fr {
		Z = 0
		goto w
	}
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 16, 4)))
	aB = m.T0[ft].(func(*base.Module, i, i, i, i) i)(m, 0, c+16, 1, l4)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if aB != 0 {
		Z = aB
		goto w
	}
	fv = *I(p.Add(a, u(l4)))
	if 0 < fv {
		Z = aB
		goto w
	}
	*I(p.Add(a, u(l4))) = 7
	Z = 0
w:
	*I(p.Add(a, u(bk))) = Z
	fw = Fn60589(m, c+16)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto u
aN:
	fl = *I(p.Add(a, v(u(F))+52))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 32, 4)))
	fn = m.T0[fm].(func(*base.Module, i, j, j, i, i, i) i)(m, F, 0, f5, t, ay, l4)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto u
aO:
	Fn9058(m, t)
	a = m.M
	n = g
	goto b
}
func Fn65945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c5, iq, r, ir, is, c6, bf, it, aC, iu, c7, c8, c9, da, bg, db i
	var bh, iv, iw, bi, z, dc, dd, ix, bI, bJ, bK, de, bj, iy, iz, df i
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, f, U, C, D, c, g i
	var l, d, w, O, E, x, s, F, V, G, W, P, K, L, aD, iA i
	var iB, X, af, dq, iC, bk, iD, bL, iE, bM, bl, iF, bN, iG, iH, iI i
	var bO, aE, iJ, aF, dr, ds, dt, du, dv, iK, bP, iL, iM, iN, iO, dw i
	var dx, dy, dz, dA, dB, ap, iP, dC, dD, bQ, aG, dE, aq, bR, dF, dG i
	var dH, dI, dJ, iQ, bS, bT, Q, dK, iR, iS, dL, dM, iT, bU, iU, iV i
	var iW, dN, dO, dP, iX, iY, dQ, bm, dR, iZ, i0, aH, dS, dT, dU, i1 i
	var bV, i2, i3, i4, i5, dV, dW, dX, dY, dZ, bn, d0, d1, R, A, Y i
	var i6, i7, i8, i9, ja, d2, d3, d4, d5, d6, d7, d8, bW, n, d9, jb i
	var ag, ea, S, jc, aI, eb, ec, ed, ee, ef, jd, bX, je, jf, jg, jh i
	var eg, eh, ei, ej, ek, ji, aJ, el, em, en, eo, ep, jj, bY, jk, jl i
	var jm, jn, eq, er, es, et, eu, T, bZ, jo, bo, ev, ew, jp, jq, ex i
	var jr, aK, ey, ez, eA, js, b0, jt, ju, jv, jw, eB, eC, eD, eE, eF i
	var eG, jx, aL, eH, eI, eJ, jy, b1, jz, jA, jB, jC, eK, eL, eM, eN i
	var eO, eP, jD, jE, jF, jG, jH, eQ, eR, eS, eT, eU, eV, eW, bp, b2 i
	var jI, aM, eX, eY, eZ, e0, e1, jJ, b3, jK, jL, jM, jN, e2, e3, e4 i
	var e5, e6, jO, aN, e7, e8, e9, fa, fb, jP, b4, jQ, jR, jS, jT, fc i
	var fd, fe, ff, fg, b5, ah, jU, b6, b7, jV, jW, b8, fh, jX, jY, fi i
	var fj, fk, jZ, fl, j0, fm, N, Z, ai, b9, j1, ca, j2, cb, j3, cc i
	var fn, j4, j5, fo, fp, fq, j6, fr, j7, j8, aO, fs, ft, fu, j9, cd i
	var ka, kb, kc, kd, fv, fw, fx, fy, fz, ke, kf, aa, aj, fA, kg, bq i
	var kh, ce, ki, cf, br, kj, cg, kk, kl, km, ch, fB, aP, fC, ci, bs i
	var cj, fD, kn, ck, fE, fF, fG, ko, ar, as, fH, fI, fJ, kp, kq, fK i
	var fL, cl, kr, cm, ks, kt, ku, fM, fN, fO, kv, kw, fP, fQ, bt, fR i
	var bu, fS, cn, kx, fT, bv, co, fU, bw, fV, aQ, fW, aR, aS, at, aT i
	var aU, ab, ak, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, bx, fX, ac, ky, by, a9, fY, cp, ba, kz, cq, fZ, ad, kA, kB i
	var kC, f0, f1, f2, f3, f4, f5, f6, cr, f7, cs, f8, f9, ga, gb, gc i
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, kD, gn, gp, ct, gq, bb i
	var gr, y, gs, cu, gt, bz, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD i
	var gE, gF, gG, gH, gI, cv, gJ, kE, cw, gK, kF, kG, gL, gM, gN, kH i
	var gO, kI, gP, o, gQ, gR, gS, ae, gT, gU, au, gV, cx, e, gW, gX i
	var gY, gZ, g0, g1, cy, g2, av, g3, g4, cz, cA, aw, g5, g6, al, g7 i
	var kJ, cB, bc, kK, g8, g9, cC, cD, ha, am, hb, hc, hd, kL, he, bd i
	var kM, hf, hg, cE, hh, cF, q, cG, t, bA, hi, kN, kO, cH, hj, kP i
	var hk, hl, kQ, hm, kR, kS, hn, kT, ho, hp, kU, bB, kV, kW, hq, kX i
	var kY, cI, kZ, hr, k0, hs, k1, ht, k2, an, bC, hu, be, k3, hv, ax i
	var ay, hw, hx, hy, hz, hA, hB, az, aA, hC, hD, hE, hF, cJ, cK, cL i
	var k4, hG, hH, k5, cM, k6, ao, hI, k7, hJ, hK, cN, hL, hM, hN, k8 i
	var k9, hO, hP, hQ, la, hR, cO, hS, aB, lb, hT, hU, hV, lc, hW, hX i
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id i
	var ie, ig, ih, ii, ij, ik, cP, cQ, cR, cS, bD, cT, cU, cV, bE, bF i
	var cW, bG, cX, cY, cZ, c0, c1, c2, c3, bH, c4, il, im, in i
	var ld, le, io, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr j
	var ls, lt, lu, lv, lw, lx, ip, ly, lz, lA, lB, lC, lD, lE, lF, lG j
	var lH, lI, lJ, lK, lL, lM, lN, lO j
	c5 = 0
	iq = m.G0
	r = iq - 64
	m.G0 = r
	ir = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	is = *I(p.Add(a, v(u(l0))+4))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	bf = *I(p.Add(a, v(u(l0))+200))
	it = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4))) = it
	aC = *I(p.Add(a, v(u(l0))+132))
	iu = *I(p.Add(a, v(u(l0))+128))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+56)), 0, 4))) = c5
	*J(p.Add(a, v(u(r))+48)) = 0
	c7 = 6
	if u(bf) < u(c7) {
		goto r
	}
	c8 = c7
s:
	if u(bf) < 3 {
		goto t
	}
	c9 = c8 + -3
u:
	da = l0 + 112
	bg = l3 + l4
	db = bg + -8
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if bh == 0 {
		goto v
	}
	iv = *I(p.Add(a, base.MemoryEA(m, v(u(bh+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+32)), 0, 4))) = iv
	ld = *J(p.Add(a, base.MemoryEA(m, v(u(bh+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 8))) = ld
	le = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	*J(p.Add(a, v(u(r))+16)) = le
w:
	iw = *I(p.Add(a, base.MemoryEA(m, v(u(l5<<4+c9<<2)), 14729872, 4)))
	*J(p.Add(a, v(u(r))+36)) = 0
	bi = 0
	*I(p.Add(a, v(u(r))+44)) = bi
	z = r + 16
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	if dc == bi {
		goto x
	}
	dd = *I(p.Add(a, v(u(z))+4))
	if u(dd) < u(dc) {
		goto y
	}
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 8))) = -1
e:
	Fn65939(m, da, l3, l4, 2)
	a = m.M
	dl = l3 + base.B2i32(l3 == is+ir)
	if u(db) <= u(dl) {
		il = l3
		im = r
		in = bg
		goto z
	}
	dm = 3
	if bf == dm {
		goto A
	}
	dn = 4
B:
	do = 4095
	if u(c6) < u(do) {
		goto C
	}
	dp = do
D:
	f = l0
	U = l1
	C = l2
	D = l3
	c = r
	g = aC
	l = iu
	d = da
	w = bg
	O = db
	E = iw
	x = dl
	s = dn
	F = dp
	V = aC + -28
	G = aC + 40
	W = bg + -32
	P = aC + 28
	K = aC + 16
	L = l3
	aD = 0
E:
	iA = m.T0[E].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l, f, c+60, x, w, C, base.B2i32(x == L), s)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = iA
	X = c + 16
	af = x - D
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	if dq == 0 {
		goto a
	}
	iC = *I(p.Add(a, v(u(X))+4))
	if u(dq) <= u(iC) {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if u(af) < u(bk) {
		bL = bk
		goto F
	}
	if u(af) <= u(bk) {
		goto G
	}
	Fn65953(m, X, af-bk)
	a = m.M
G:
	Fn65938(m, X, af, w-x)
	a = m.M
	iD = *I(p.Add(a, v(u(X))+24))
	bL = iD
F:
	iE = *I(p.Add(a, v(u(X))+20))
	if u(af) < u(iE) {
		goto a
	}
	if u(bL) <= u(af) {
		goto a
	}
	bM = bL - af
	if u(bM) < u(s) {
		goto a
	}
	bl = *I(p.Add(a, u(c)))
	if bl == 0 {
		goto H
	}
	if 4095 < u(bl) {
		goto a
	}
	iF = *I(p.Add(a, base.MemoryEA(m, v(u(l+bl<<3+-4)), 0, 4)))
	if u(bM) <= u(iF) {
		goto a
	}
H:
	bN = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l+bl<<(uint(bN)%32))), 4, 4))) = bM
	iG = *I(p.Add(a, u(c)))
	iH = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+iG<<(uint(bN)%32))), 0, 4))) = iH + bN
	iI = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = iI + 1
a:
	bO = *I(p.Add(a, u(c)))
	if bO != 0 {
		goto I
	}
	cP = f
	cQ = U
	cR = C
	cS = D
	bD = c
	cT = g
	cU = l
	cV = d
	bE = w
	bF = O
	cW = E
	bG = x + 1
	cX = s
	cY = F
	cZ = V
	c0 = G
	c1 = W
	c2 = P
	c3 = K
	bH = L
	c4 = aD
i:
	if u(bG) < u(bF) {
		f = cP
		U = cQ
		C = cR
		D = cS
		c = bD
		g = cT
		l = cU
		d = cV
		w = bE
		O = bF
		E = cW
		x = bG
		s = cX
		F = cY
		V = cZ
		G = c0
		W = c1
		P = c2
		K = c3
		L = bH
		aD = c4
		goto E
	}
	il = bH
	im = bD
	in = bE
z:
	m.G0 = im + 64
	return in - il
r:
	c8 = bf
	goto s
t:
	c9 = c5
	goto u
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(r+32)), 0, 4))) = 0
	io = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 8))) = io
	*J(p.Add(a, v(u(r))+16)) = io
	goto w
y:
	ix = *I(p.Add(a, u(z)))
	bI = ix + dd*12
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, v(u(z))+8))
	de = bJ - bK
	if u(bJ) < u(de) {
		goto J
	}
	bj = de
K:
	if !(u(bj) < u(l4)) {
		*J(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 8))) = -1
		Fn65953(m, z, l4)
		a = m.M
		goto e
	}
	iy = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	iz = *I(p.Add(a, u(bI)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4))) = iz
	df = bj + bi
	*I(p.Add(a, v(u(z))+20)) = df
	dg = bK - bJ
	if u(bK) < u(dg) {
		goto L
	}
	dh = dg
M:
	di = iy - dh
	dj = df + di
	*I(p.Add(a, v(u(z))+24)) = dj
	dk = l4 + bi
	if u(dj) <= u(dk) {
		goto N
	}
	*I(p.Add(a, v(u(z))+24)) = dk
	Fn65953(m, z, l4)
	a = m.M
	goto e
J:
	bj = 0
	goto K
L:
	dh = 0
	goto M
N:
	Fn65953(m, z, di+bj)
	a = m.M
	goto e
A:
	dn = dm
	goto B
C:
	dp = c6
	goto D
h:
	return 0
I:
	aE = x - L
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = aE
	*I(p.Add(a, v(u(g))+8)) = 0
	iJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if iJ == 1 {
		goto O
	}
	aF = aE
	dr = -256
P:
	ds = dr + 256
	if aF == 131072 {
		aF = 131071
		dr = ds
		goto P
	}
	if u(aF) < 64 {
		goto Q
	}
	bP = 50 - base.I32_clz(aF)
R:
	iL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 14730192, 1))))
	iM = *I(p.Add(a, v(u(d))+44))
	iN = *I(p.Add(a, v(u(d))+4))
	iO = *I(p.Add(a, base.MemoryEA(m, v(u(iN+bP<<2)), 0, 4)))
	dw = iO + 1
	dx = base.I32_clz(dw)
	dy = 8
	dz = iL<<8 + iM + (dx<<(uint(dy)%32) - i(u(dw<<(uint(dy)%32))>>(uint(31-dx)%32)) + -7936)
	dA = ds
S:
	*I(p.Add(a, u(g))) = dz + dA
	dB = 8
	ap = C + dB
	iP = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+dB)), 0, 4))) = iP
	lf = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = lf
	dC = l + bO<<3
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC+-4)), 0, 4)))
	if u(F) < u(dD) {
		goto T
	}
	bQ = 1
	aG = G
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = aE + bQ
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+-4)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+-12)), 0, 4))) = 1073741824
	dE = bQ + 1
	if s != dE {
		bQ = dE
		aG = aG + 28
		goto U
	}
	aq = s
	bR = 0
V:
	dF = l + bR<<3
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 4, 4)))
	if u(dG) < u(aq) {
		bn = aq
		goto W
	}
	dH = *I(p.Add(a, u(dF)))
	dI = base.I32_clz(dH)
	dJ = 31 - dI
	iQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 4)))
	bS = aq * 28
	bT = aq<<8 + -512
	Q = aq + -3
X:
	if iQ != 1 {
		goto Y
	}
	dK = 31 - base.I32_clz(Q+1)
	dQ = i(u(bT)>>(uint(dK)%32)) + (dK+dJ)<<8 + 4096
Z:
	bm = g + bS
	*I(p.Add(a, base.MemoryEA(m, v(u(bm+8)), 0, 4))) = Q + 3
	dR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bm+12)), 0, 4))) = dR
	*I(p.Add(a, base.MemoryEA(m, v(u(bm+4)), 0, 4))) = dH
	iZ = *I(p.Add(a, u(g)))
	i0 = *I(p.Add(a, v(u(d))+56))
	if i0 == 1 {
		goto aa
	}
	aH = dR
	dS = -256
ab:
	dT = dS + 256
	if aH == 131072 {
		aH = 131071
		dS = dT
		goto ab
	}
	if u(aH) < 64 {
		goto ac
	}
	bV = 50 - base.I32_clz(aH)
ad:
	i2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 14730192, 1))))
	i3 = *I(p.Add(a, v(u(d))+44))
	i4 = *I(p.Add(a, v(u(d))+4))
	i5 = *I(p.Add(a, base.MemoryEA(m, v(u(i4+bV<<2)), 0, 4)))
	dV = i5 + 1
	dW = base.I32_clz(dV)
	dX = 8
	dY = i2<<8 + i3 + (dW<<(uint(dX)%32) - i(u(dV<<(uint(dX)%32))>>(uint(31-dW)%32)) + -7936)
	dZ = dT
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4))) = iZ + dQ + (dY + dZ)
	if u(Q+4) <= u(dG) {
		bS = bS + 28
		bT = bT + 256
		Q = Q + 1
		goto X
	}
	bn = Q + 4
W:
	d0 = bR + 1
	if d0 != bO {
		aq = bn
		bR = d0
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+bn*28)), 0, 4))) = 1073741824
	d1 = bn + -1
	if d1 != 0 {
		goto af
	}
	aR = f
	aS = U
	at = C
	aT = D
	aU = 0
	ab = c
	ak = g
	aV = l
	aW = d
	aX = w
	aY = O
	aZ = E
	a0 = x
	a1 = s
	a2 = F
	a3 = V
	a4 = G
	a5 = W
	a6 = P
	a7 = K
	a8 = L
	bx = ap
j:
	fX = ab + 56
	ac = ak + aU*28
	ky = *I(p.Add(a, base.MemoryEA(m, v(u(ac+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 4))) = ky
	lp = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 8))) = lp
	by = *I(p.Add(a, u(ac)))
	a9 = *I(p.Add(a, v(u(ac))+8))
	if a9 != 0 {
		goto ag
	}
	hY = aR
	hZ = aS
	h0 = at
	h1 = aT
	h2 = ab
	h3 = aU
	h4 = ak
	h5 = aV
	h6 = aW
	h7 = aX
	h8 = aY
	h9 = aZ
	ia = a0
	ib = a1
	ic = a2
	id = a3
	ie = a4
	ig = a5
	ih = a6
	ii = a7
	ij = a8
	ik = by
ah:
	cP = hY
	cQ = hZ
	cR = h0
	cS = h1
	bD = h2
	cT = h4
	cU = h5
	cV = h6
	bE = h7
	bF = h8
	cW = h9
	bG = ia + h3
	cX = ib
	cY = ic
	cZ = id
	c0 = ie
	c1 = ig
	c2 = ih
	c3 = ii
	bH = ij
	c4 = ik
	goto i
Q:
	iK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 14730240, 1))))
	bP = iK
	goto R
O:
	dt = aE + 1
	du = 31 - base.I32_clz(dt)
	dv = 8
	dz = du<<(uint(dv)%32) + i(u(dt<<(uint(dv)%32))>>(uint(du)%32))
	dA = 0
	goto S
k:
	g5 = 28
	g6 = aw * g5
	al = au + g6
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4))) = gT
	*I(p.Add(a, v(u(al))+8)) = gU
	*I(p.Add(a, v(u(al))+4)) = gS
	*I(p.Add(a, u(al))) = cA
	lv = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8))) = lv
	g7 = 24
	kJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(al+g7)), 0, 4))) = kJ
	cB = ae + 8
	bc = au + cx*g5
	kK = *I(p.Add(a, base.MemoryEA(m, v(u(bc+g7)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4))) = kK
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 4)))
	*I(p.Add(a, v(u(al))+12)) = g8
	lw = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 16, 8)))
	*J(p.Add(a, u(ae))) = lw
	g9 = *I(p.Add(a, v(u(bc))+8))
	if g9 == 0 {
		goto ai
	}
	lx = *J(p.Add(a, u(bc)))
	cC = g8
	cD = g9
	ha = aw
	am = cy + g6
	hb = cx
	ip = lx
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = ip
	hc = am + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(hc)), 0, 4))) = cC
	*I(p.Add(a, base.MemoryEA(m, v(u(am+8)), 0, 4))) = cD
	ly = *J(p.Add(a, u(ae)))
	*J(p.Add(a, base.MemoryEA(m, v(u(am+16)), 0, 8))) = ly
	hd = 24
	kL = *I(p.Add(a, u(cB)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am+hd)), 0, 4))) = kL
	he = hb - (cD + cC)
	bd = au + he*28
	kM = *I(p.Add(a, base.MemoryEA(m, v(u(bd+hd)), 0, 4)))
	*I(p.Add(a, u(cB))) = kM
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4)))
	lz = *J(p.Add(a, u(bd)))
	lA = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 16, 8)))
	hg = *I(p.Add(a, v(u(bd))+12))
	*I(p.Add(a, u(hc))) = hg
	*J(p.Add(a, u(ae))) = lA
	cE = ha + -1
	if hf != 0 {
		cC = hg
		cD = hf
		ha = cE
		am = am + -28
		hb = he
		ip = lz
		goto aj
	}
	if u(cE) <= u(aw) {
		hh = cE
		goto l
	}
	hM = gZ
	hN = cz
ak:
	k8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	if k8 == 2 {
		goto al
	}
	k9 = *I(p.Add(a, v(u(e))+24))
	hO = k9 + 1
	hP = 31 - base.I32_clz(hO)
	hQ = 8
	*I(p.Add(a, v(u(e))+40)) = hP<<(uint(hQ)%32) + i(u(hO<<(uint(hQ)%32))>>(uint(hP)%32))
al:
	la = *I(p.Add(a, v(u(e))+28))
	hR = la + 1
	cO = 31
	hS = cO - base.I32_clz(hR)
	aB = 8
	lb = *I(p.Add(a, v(u(e))+36))
	hT = 1
	hU = lb + hT
	hV = cO - base.I32_clz(hU)
	lc = *I(p.Add(a, v(u(e))+32))
	hW = lc + hT
	hX = cO - base.I32_clz(hW)
	*I(p.Add(a, v(u(e))+52)) = hV<<(uint(aB)%32) + i(u(hU<<(uint(aB)%32))>>(uint(hV)%32))
	*I(p.Add(a, v(u(e))+48)) = hX<<(uint(aB)%32) + i(u(hW<<(uint(aB)%32))>>(uint(hX)%32))
	*I(p.Add(a, v(u(e))+44)) = hS<<(uint(aB)%32) + i(u(hR<<(uint(aB)%32))>>(uint(hS)%32))
	cP = gP
	cQ = o
	cR = gQ
	cS = gR
	bD = ae
	cT = au
	cU = gV
	cV = e
	bE = gW
	bF = gX
	cW = gY
	bG = hM
	cX = g0
	cY = g1
	cZ = cy
	c0 = g2
	c1 = av
	c2 = g3
	c3 = g4
	bH = hN
	c4 = cA
	goto i
m:
	cv = y + 8
	gJ = cu + bz*28
	kE = *I(p.Add(a, base.MemoryEA(m, v(u(gJ+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4))) = kE
	ls = *J(p.Add(a, base.MemoryEA(m, v(u(gJ)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ls
	if u(bb) < 4 {
		goto am
	}
	lt = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 8))) = lt
	gO = bb + -3
an:
	*I(p.Add(a, u(y))) = gO
ao:
	lu = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8))) = lu
	kI = *I(p.Add(a, u(cv)))
	*I(p.Add(a, base.MemoryEA(m, v(u(gI)), 0, 4))) = kI
	gP = gn
	o = gp
	gQ = ct
	gR = gq
	gS = bb
	ae = y
	gT = 0
	gU = gs
	au = cu
	gV = gt
	cx = bz
	e = gu
	gW = gv
	gX = gw
	gY = gx
	gZ = gy
	g0 = gz
	g1 = gA
	cy = gB
	g2 = gC
	av = gD
	g3 = gE
	g4 = gF
	cz = gG
	cA = gH
	aw = bz + 2
	goto k
n:
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(cr+cs*28)), 12, 4)))
	gn = f0
	gp = f1
	ct = f2
	gq = f3
	bb = f4
	gr = kD
	y = f5
	gs = f6
	cu = cr
	gt = f7
	bz = cs
	gu = f8
	gv = f9
	gw = ga
	gx = gb
	gy = gc
	gz = gd
	gA = ge
	gB = gf
	gC = gg
	gD = gh
	gE = gi
	gF = gj
	gG = gk
	gH = gl
	gI = gm
	goto m
f:
	if aP == 0 {
		hY = f
		hZ = U
		h0 = C
		h1 = D
		h2 = c
		h3 = fC
		h4 = g
		h5 = l
		h6 = d
		h7 = w
		h8 = O
		h9 = E
		ia = x
		ib = s
		ic = F
		id = V
		ie = G
		ig = W
		ih = P
		ii = K
		ij = L
		ik = aD
		goto ah
	}
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(fB+-8)), 0, 4)))
	f0 = f
	f1 = U
	f2 = C
	f3 = D
	f4 = kC
	f5 = c
	f6 = aP
	cr = g
	f7 = l
	cs = A
	f8 = d
	f9 = w
	ga = O
	gb = E
	gc = x
	gd = s
	ge = F
	gf = V
	gg = G
	gh = W
	gi = P
	gj = K
	gk = L
	gl = aD
	gm = ap
	goto n
T:
	kB = *I(p.Add(a, base.MemoryEA(m, v(u(dC+-8)), 0, 4)))
	gn = f
	gp = U
	ct = C
	gq = D
	bb = kB
	gr = aE
	y = c
	gs = dD
	cu = g
	gt = l
	bz = 0
	gu = d
	gv = w
	gw = O
	gx = E
	gy = x
	gz = s
	gA = F
	gB = V
	gC = G
	gD = W
	gE = P
	gF = K
	gG = L
	gH = aD
	gI = ap
	goto m
Y:
	iR = *I(p.Add(a, v(u(f))+124))
	iS = *I(p.Add(a, base.MemoryEA(m, v(u(iR+dJ<<2)), 0, 4)))
	dL = iS + 1
	dM = base.I32_clz(dL)
	if u(Q) < 128 {
		goto ap
	}
	bU = 67 - base.I32_clz(Q)
aq:
	iU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 14730304, 1))))
	iV = *I(p.Add(a, v(u(f))+120))
	iW = *I(p.Add(a, base.MemoryEA(m, v(u(iV+bU<<2)), 0, 4)))
	dN = iW + 1
	dO = base.I32_clz(dN)
	dP = 8
	iX = *I(p.Add(a, v(u(f))+164))
	iY = *I(p.Add(a, v(u(f))+160))
	dQ = (dM-dI+iU+dO)<<(uint(dP)%32) + (iX + iY - (i(u(dL<<8)>>(uint(31-dM)%32)) + i(u(dN<<(uint(dP)%32))>>(uint(31-dO)%32)))) + -7885
	goto Z
ap:
	iT = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[16]))), 0, 1))))
	bU = iT
	goto aq
ac:
	i1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 14730240, 1))))
	bV = i1
	goto ad
aa:
	dU = 31 - base.I32_clz(i(1))
	dY = dU<<8 + i(base.Ui32(i(256))>>(uint(dU)%32))
	dZ = 0
	goto ae
af:
	R = d1
	A = 1
ar:
	Y = x + A
	i6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if i6 != 2 {
		goto as
	}
	bW = 2048
o:
	n = g + A*28
	d9 = n + -28
	jb = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n+-16)), 0, 4)))
	ea = 1
	S = ag + ea
	jc = *I(p.Add(a, v(u(d))+56))
	if jc == ea {
		goto at
	}
	aI = S
	eb = -256
au:
	ec = eb + 256
	if aI == 131072 {
		aI = 131071
		eb = ec
		goto au
	}
	if u(aI) < 64 {
		goto av
	}
	bX = 50 - base.I32_clz(aI)
aw:
	je = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 14730192, 1))))
	jf = *I(p.Add(a, v(u(d))+44))
	jg = *I(p.Add(a, v(u(d))+4))
	jh = *I(p.Add(a, base.MemoryEA(m, v(u(jg+bX<<2)), 0, 4)))
	eg = jh + 1
	eh = base.I32_clz(eg)
	ei = 8
	ej = je<<8 + jf + (eh<<(uint(ei)%32) - i(u(eg<<(uint(ei)%32))>>(uint(31-eh)%32)) + -7936)
	ek = ec
ax:
	ji = *I(p.Add(a, v(u(d))+56))
	if ji == 1 {
		goto ay
	}
	aJ = ag
	el = -256
az:
	em = el + 256
	if aJ == 131072 {
		aJ = 131071
		el = em
		goto az
	}
	if u(aJ) < 64 {
		goto aA
	}
	bY = 50 - base.I32_clz(aJ)
aB:
	jk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 14730192, 1))))
	jl = *I(p.Add(a, v(u(d))+44))
	jm = *I(p.Add(a, v(u(d))+4))
	jn = *I(p.Add(a, base.MemoryEA(m, v(u(jm+bY<<2)), 0, 4)))
	eq = jn + 1
	er = base.I32_clz(eq)
	es = 8
	et = jk<<8 + jl + (er<<(uint(es)%32) - i(u(eq<<(uint(es)%32))>>(uint(31-er)%32)) + -7936)
	eu = em
aC:
	T = bW + jb + (ej + ek - (et + eu))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if T <= bZ {
		goto aD
	}
	jo = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	N = R
	Z = jo
	ai = bZ
c:
	if Z != 0 {
		goto aE
	}
	b9 = c + 8
	j1 = *I(p.Add(a, v(u(n))+8))
	ca = g + (A-j1)*28
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(ca+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4))) = j2
	lm = *J(p.Add(a, base.MemoryEA(m, v(u(ca)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = lm
	cb = *I(p.Add(a, v(u(n))+4))
	if u(cb) < 4 {
		goto aF
	}
	ln = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ln
	fr = cb + -3
aG:
	*I(p.Add(a, u(c))) = fr
aH:
	lo = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = lo
	j7 = *I(p.Add(a, u(b9)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 4))) = j7
aE:
	if u(O) < u(Y) {
		aQ = N
		goto g
	}
	if A != N {
		goto aI
	}
	aR = f
	aS = U
	at = C
	aT = D
	aU = A
	ab = c
	ak = g
	aV = l
	aW = d
	aX = w
	aY = O
	aZ = E
	a0 = x
	a1 = s
	a2 = F
	a3 = V
	a4 = G
	a5 = W
	a6 = P
	a7 = K
	a8 = L
	bx = ap
	goto j
aJ:
	aR = f
	aS = U
	at = C
	aT = D
	aU = aQ
	ab = c
	ak = g
	aV = l
	aW = d
	aX = w
	aY = O
	aZ = E
	a0 = x
	a1 = s
	a2 = F
	a3 = V
	a4 = G
	a5 = W
	a6 = P
	a7 = K
	a8 = L
	bx = ap
	goto j
aD:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	lg = *J(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 8)))
	*J(p.Add(a, u(n))) = lg
	ev = n + 8
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ev)), 0, 4)))
	jp = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	lh = *J(p.Add(a, base.MemoryEA(m, v(u(n+-20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ev)), 0, 8))) = lh
	*I(p.Add(a, u(n))) = T
	li = *J(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = li
	jq = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 4))) = jq
	*I(p.Add(a, v(u(n))+12)) = S
	if jp != 0 {
		N = R
		Z = S
		ai = T
		goto c
	}
	ex = 1
	jr = *I(p.Add(a, v(u(d))+56))
	if jr == ex {
		goto aK
	}
	aK = ex
	ey = -256
aL:
	ez = ey + 256
	if aK == 131072 {
		aK = 131071
		ey = ez
		goto aL
	}
	if u(aK) < 64 {
		goto aM
	}
	b0 = 50 - base.I32_clz(aK)
aN:
	jt = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 14730192, 1))))
	ju = *I(p.Add(a, v(u(d))+44))
	jv = *I(p.Add(a, v(u(d))+4))
	jw = *I(p.Add(a, base.MemoryEA(m, v(u(jv+b0<<2)), 0, 4)))
	eB = jw + 1
	eC = base.I32_clz(eB)
	eD = 8
	eE = jt<<8 + ju + (eC<<(uint(eD)%32) - i(u(eB<<(uint(eD)%32))>>(uint(31-eC)%32)) + -7936)
	eF = ez
aO:
	eG = eE + eF
	jx = *I(p.Add(a, v(u(d))+56))
	if jx == 1 {
		goto aP
	}
	aL = 0
	eH = -256
aQ:
	eI = eH + 256
	if aL == 131072 {
		aL = 131071
		eH = eI
		goto aQ
	}
	if u(aL) < 64 {
		goto aR
	}
	b1 = 50 - base.I32_clz(aL)
aS:
	jz = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 14730192, 1))))
	jA = *I(p.Add(a, v(u(d))+44))
	jB = *I(p.Add(a, v(u(d))+4))
	jC = *I(p.Add(a, base.MemoryEA(m, v(u(jB+b1<<2)), 0, 4)))
	eK = jC + 1
	eL = base.I32_clz(eK)
	eM = 8
	eN = jz<<8 + jA + (eL<<(uint(eM)%32) - i(u(eK<<(uint(eM)%32))>>(uint(31-eL)%32)) + -7936)
	eO = eI
aT:
	eP = eN + eO
	if eP <= eG {
		N = R
		Z = S
		ai = T
		goto c
	}
	if u(w) <= u(Y) {
		N = R
		Z = S
		ai = T
		goto c
	}
	jD = *I(p.Add(a, v(u(d))+64))
	if jD != 2 {
		goto aU
	}
	bp = 2048
p:
	b2 = eG + bZ - eP + bp
	jI = *I(p.Add(a, v(u(d))+56))
	if jI == 1 {
		goto aV
	}
	aM = ag + 2
	eX = -256
aW:
	eY = eX + 256
	if aM == 131072 {
		aM = 131071
		eX = eY
		goto aW
	}
	if u(aM) < 64 {
		goto aX
	}
	b3 = 50 - base.I32_clz(aM)
aY:
	jK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 14730192, 1))))
	jL = *I(p.Add(a, v(u(d))+44))
	jM = *I(p.Add(a, v(u(d))+4))
	jN = *I(p.Add(a, base.MemoryEA(m, v(u(jM+b3<<2)), 0, 4)))
	e2 = jN + 1
	e3 = base.I32_clz(e2)
	e4 = 8
	e5 = jK<<8 + jL + (e3<<(uint(e4)%32) - i(u(e2<<(uint(e4)%32))>>(uint(31-e3)%32)) + -7936)
	e6 = eY
aZ:
	jO = *I(p.Add(a, v(u(d))+56))
	if jO == 1 {
		goto a0
	}
	aN = S
	e7 = -256
a1:
	e8 = e7 + 256
	if aN == 131072 {
		aN = 131071
		e7 = e8
		goto a1
	}
	if u(aN) < 64 {
		goto a2
	}
	b4 = 50 - base.I32_clz(aN)
a3:
	jQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 14730192, 1))))
	jR = *I(p.Add(a, v(u(d))+44))
	jS = *I(p.Add(a, v(u(d))+4))
	jT = *I(p.Add(a, base.MemoryEA(m, v(u(jS+b4<<2)), 0, 4)))
	fc = jT + 1
	fd = base.I32_clz(fc)
	fe = 8
	ff = jQ<<8 + jR + (fd<<(uint(fe)%32) - i(u(fc<<(uint(fe)%32))>>(uint(31-fd)%32)) + -7936)
	fg = e8
a4:
	if bp+T+(e5+e6)-(ff+fg) <= b2 {
		N = R
		Z = S
		ai = T
		goto c
	}
	b5 = A + 1
	ah = g + b5*28
	jU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if jU <= b2 {
		N = R
		Z = S
		ai = T
		goto c
	}
	b6 = c + 8
	b7 = g + (A-ew)*28
	jV = *I(p.Add(a, base.MemoryEA(m, v(u(b7+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4))) = jV
	lj = *J(p.Add(a, base.MemoryEA(m, v(u(b7)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = lj
	if u(bo) < 4 {
		goto a5
	}
	lk = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = lk
	fl = bo + -3
a6:
	*I(p.Add(a, u(c))) = fl
a7:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4))) = ew
	*I(p.Add(a, v(u(ah))+4)) = bo
	ll = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 8))) = ll
	*I(p.Add(a, v(u(ah))+12)) = 1
	*I(p.Add(a, u(ah))) = b2
	j0 = *I(p.Add(a, u(b6)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+24)), 0, 4))) = j0
	if u(b5) < u(R) {
		goto a8
	}
	fm = b5
a9:
	N = fm
	Z = S
	ai = T
	goto c
as:
	i7 = *I(p.Add(a, v(u(d))+56))
	if i7 == 1 {
		bW = 1536
		goto o
	}
	i8 = *I(p.Add(a, u(d)))
	i9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+-1)), 0, 1))))
	ja = *I(p.Add(a, base.MemoryEA(m, v(u(i8+i9<<2)), 0, 4)))
	d2 = ja + 1
	d3 = 31 - base.I32_clz(d2)
	d4 = 8
	d5 = d3<<(uint(d4)%32) + i(u(d2<<(uint(d4)%32))>>(uint(d3)%32))
	d6 = *I(p.Add(a, v(u(d))+40))
	d7 = d6 + -256
	if u(d5) <= u(d7) {
		d8 = d5
		goto ba
	}
	d8 = d7
ba:
	bW = d6 - d8
	goto o
av:
	jd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 14730240, 1))))
	bX = jd
	goto aw
at:
	ed = ag + 2
	ee = 31 - base.I32_clz(ed)
	ef = 8
	ej = ee<<(uint(ef)%32) + i(u(ed<<(uint(ef)%32))>>(uint(ee)%32))
	ek = 0
	goto ax
aA:
	jj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 14730240, 1))))
	bY = jj
	goto aB
ay:
	en = ag + 1
	eo = 31 - base.I32_clz(en)
	ep = 8
	et = eo<<(uint(ep)%32) + i(u(en<<(uint(ep)%32))>>(uint(eo)%32))
	eu = 0
	goto aC
aM:
	js = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 14730240, 1))))
	b0 = js
	goto aN
aK:
	eA = 31 - base.I32_clz(i(2))
	eE = eA<<8 + i(base.Ui32(i(512))>>(uint(eA)%32))
	eF = 0
	goto aO
aR:
	jy = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 14730240, 1))))
	b1 = jy
	goto aS
aP:
	eJ = 31 - base.I32_clz(i(1))
	eN = eJ<<8 + i(base.Ui32(i(256))>>(uint(eJ)%32))
	eO = 0
	goto aT
aU:
	jE = *I(p.Add(a, v(u(d))+56))
	if jE == 1 {
		bp = 1536
		goto p
	}
	jF = *I(p.Add(a, u(d)))
	jG = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	jH = *I(p.Add(a, base.MemoryEA(m, v(u(jF+jG<<2)), 0, 4)))
	eQ = jH + 1
	eR = 31 - base.I32_clz(eQ)
	eS = 8
	eT = eR<<(uint(eS)%32) + i(u(eQ<<(uint(eS)%32))>>(uint(eR)%32))
	eU = *I(p.Add(a, v(u(d))+40))
	eV = eU + -256
	if u(eT) <= u(eV) {
		eW = eT
		goto bb
	}
	eW = eV
bb:
	bp = eU - eW
	goto p
aX:
	jJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 14730240, 1))))
	b3 = jJ
	goto aY
aV:
	eZ = ag + 3
	e0 = 31 - base.I32_clz(eZ)
	e1 = 8
	e5 = e0<<(uint(e1)%32) + i(u(eZ<<(uint(e1)%32))>>(uint(e0)%32))
	e6 = 0
	goto aZ
a2:
	jP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 14730240, 1))))
	b4 = jP
	goto a3
a0:
	e9 = ag + 2
	fa = 31 - base.I32_clz(e9)
	fb = 8
	ff = fa<<(uint(fb)%32) + i(u(e9<<(uint(fb)%32))>>(uint(fa)%32))
	fg = 0
	goto a4
a5:
	jW = *I(p.Add(a, v(u(b7))+12))
	b8 = bo + base.B2i32(jW == 0) + -1
	switch b8 {
	case 0:
		goto a7
	default:
	case 3:
		goto bc
	}
	jX = *I(p.Add(a, base.MemoryEA(m, v(u(c+b8<<2)), 0, 4)))
	jY = *I(p.Add(a, u(c)))
	fi = jX
	fj = jY
bd:
	if b8 == 1 {
		goto be
	}
	fk = c | 4
bf:
	jZ = *I(p.Add(a, base.MemoryEA(m, v(u(fk)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = jZ
	*I(p.Add(a, v(u(c))+4)) = fj
	fl = fi
	goto a6
bc:
	fh = *I(p.Add(a, u(c)))
	fi = fh + -1
	fj = fh
	goto bd
be:
	fk = b6
	goto bf
a8:
	fm = R
	goto a9
aF:
	j3 = *I(p.Add(a, v(u(ca))+12))
	cc = cb + base.B2i32(j3 == 0) + -1
	switch cc {
	case 0:
		goto aH
	default:
	case 3:
		goto bg
	}
	j4 = *I(p.Add(a, base.MemoryEA(m, v(u(c+cc<<2)), 0, 4)))
	j5 = *I(p.Add(a, u(c)))
	fo = j4
	fp = j5
bh:
	if cc == 1 {
		goto bi
	}
	fq = c | 4
bj:
	j6 = *I(p.Add(a, base.MemoryEA(m, v(u(fq)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j6
	*I(p.Add(a, v(u(c))+4)) = fp
	fr = fo
	goto aG
bg:
	fn = *I(p.Add(a, u(c)))
	fo = fn + -1
	fp = fn
	goto bh
bi:
	fq = b9
	goto bj
g:
	fW = A + 1
	if u(fW) <= u(aQ) {
		R = aQ
		A = fW
		goto ar
	}
	goto aJ
aI:
	j8 = *I(p.Add(a, v(u(d))+56))
	if j8 == 1 {
		goto bk
	}
	aO = 0
	fs = -256
bl:
	ft = fs + 256
	if aO == 131072 {
		aO = 131071
		fs = ft
		goto bl
	}
	if u(aO) < 64 {
		goto bm
	}
	cd = 50 - base.I32_clz(aO)
bn:
	ka = i(*B(p.Add(a, base.MemoryEA(m, v(u(cd)), 14730192, 1))))
	kb = *I(p.Add(a, v(u(d))+44))
	kc = *I(p.Add(a, v(u(d))+4))
	kd = *I(p.Add(a, base.MemoryEA(m, v(u(kc+cd<<2)), 0, 4)))
	fv = kd + 1
	fw = base.I32_clz(fv)
	fx = 8
	fy = ka<<8 + kb + (fw<<(uint(fx)%32) - i(u(fv<<(uint(fx)%32))>>(uint(31-fw)%32)) + -7936)
	fz = ft
bo:
	ke = m.T0[E].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l, f, c+60, Y, w, n+16, base.B2i32(Z == 0), s)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto h
	}
	*I(p.Add(a, u(c))) = ke
	aa = c + 16
	aj = Y - D
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	if fA == 0 {
		goto b
	}
	kg = *I(p.Add(a, v(u(aa))+4))
	if u(fA) <= u(kg) {
		goto b
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	if u(aj) < u(bq) {
		ce = bq
		goto bp
	}
	if u(aj) <= u(bq) {
		goto bq
	}
	Fn65953(m, aa, aj-bq)
	a = m.M
bq:
	Fn65938(m, aa, aj, w-Y)
	a = m.M
	kh = *I(p.Add(a, v(u(aa))+24))
	ce = kh
bp:
	ki = *I(p.Add(a, v(u(aa))+20))
	if u(aj) < u(ki) {
		goto b
	}
	if u(ce) <= u(aj) {
		goto b
	}
	cf = ce - aj
	if u(cf) < u(s) {
		goto b
	}
	br = *I(p.Add(a, u(c)))
	if br == 0 {
		goto br
	}
	if 4095 < u(br) {
		goto b
	}
	kj = *I(p.Add(a, base.MemoryEA(m, v(u(l+br<<3+-4)), 0, 4)))
	if u(cf) <= u(kj) {
		goto b
	}
br:
	cg = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l+br<<(uint(cg)%32))), 4, 4))) = cf
	kk = *I(p.Add(a, u(c)))
	kl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+kk<<(uint(cg)%32))), 0, 4))) = kl + cg
	km = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = km + 1
b:
	ch = *I(p.Add(a, u(c)))
	if ch == 0 {
		aQ = N
		goto g
	}
	fB = l + ch<<3
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(fB+-4)), 0, 4)))
	fC = aP + A
	if u(F) < u(aP) {
		goto f
	}
	if 4095 < u(fC) {
		goto f
	}
	if u(w) <= u(Y+aP) {
		goto f
	}
	ci = N
	bs = 0
bs:
	cj = l + bs<<3
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 4, 4)))
	if bs == 0 {
		ck = s
		goto bt
	}
	kn = *I(p.Add(a, base.MemoryEA(m, v(u(cj+-4)), 0, 4)))
	ck = kn + 1
bt:
	if u(fD) < u(ck) {
		bw = ci
		goto bu
	}
	fE = *I(p.Add(a, u(cj)))
	fF = base.I32_clz(fE)
	fG = 31 - fF
	ko = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 4)))
	ar = ci
	as = fD
bv:
	if ko != 1 {
		goto bw
	}
	fH = as + -2
	fI = 8
	fJ = 31 - base.I32_clz(fH)
	fP = i(u(fH<<(uint(fI)%32))>>(uint(fJ)%32)) + (fJ+fG)<<(uint(fI)%32) + 4096
bx:
	fQ = fy + fz + ai + fP
	bt = as + A
	if u(bt) <= u(ar) {
		goto by
	}
	fR = ar
	bu = G + ar*28
bz:
	fS = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4))) = fS
	*I(p.Add(a, base.MemoryEA(m, v(u(bu+-12)), 0, 4))) = 1073741824
	cn = fR + fS
	if u(cn) < u(bt) {
		fR = cn
		bu = bu + 28
		goto bz
	}
	fT = cn
bA:
	bv = g + bt*28
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 12, 4))) = 0
	*I(p.Add(a, v(u(bv))+4)) = fE
	*I(p.Add(a, v(u(bv))+8)) = as
	*I(p.Add(a, u(bv))) = fQ
	co = fT
bB:
	fU = as + -1
	if u(ck) <= u(fU) {
		ar = co
		as = fU
		goto bv
	}
	bw = co
bu:
	fV = bs + 1
	if fV != ch {
		ci = bw
		bs = fV
		goto bs
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P+bw*28)), 0, 4))) = 1073741824
	aQ = bw
	goto g
bm:
	j9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 14730240, 1))))
	cd = j9
	goto bn
bk:
	fu = 31 - base.I32_clz(i(1))
	fy = fu<<8 + i(base.Ui32(i(256))>>(uint(fu)%32))
	fz = 0
	goto bo
bw:
	kp = *I(p.Add(a, v(u(f))+124))
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(kp+fG<<2)), 0, 4)))
	fK = kq + 1
	fL = base.I32_clz(fK)
	cl = as + -3
	if u(cl) < 128 {
		goto bC
	}
	cm = 67 - base.I32_clz(cl)
bD:
	ks = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 14730304, 1))))
	kt = *I(p.Add(a, v(u(f))+120))
	ku = *I(p.Add(a, base.MemoryEA(m, v(u(kt+cm<<2)), 0, 4)))
	fM = ku + 1
	fN = base.I32_clz(fM)
	fO = 8
	kv = *I(p.Add(a, v(u(f))+164))
	kw = *I(p.Add(a, v(u(f))+160))
	fP = (fL-fF+ks+fN)<<(uint(fO)%32) + (kv + kw - (i(u(fK<<8)>>(uint(31-fL)%32)) + i(u(fM<<(uint(fO)%32))>>(uint(31-fN)%32)))) + -7885
	goto bx
bC:
	kr = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 14730368, 1))))
	cm = kr
	goto bD
by:
	kx = *I(p.Add(a, base.MemoryEA(m, v(u(g+bt*28)), 0, 4)))
	if kx <= fQ {
		co = ar
		goto bB
	}
	fT = ar
	goto bA
ag:
	fY = aU - a9
	cp = *I(p.Add(a, v(u(ac))+4))
	ba = *I(p.Add(a, v(u(ac))+12))
	if ba == 0 {
		f0 = aR
		f1 = aS
		f2 = at
		f3 = aT
		f4 = cp
		f5 = ab
		f6 = a9
		cr = ak
		f7 = aV
		cs = fY
		f8 = aW
		f9 = aX
		ga = aY
		gb = aZ
		gc = a0
		gd = a1
		ge = a2
		gf = a3
		gg = a4
		gh = a5
		gi = a6
		gj = a7
		gk = a8
		gl = by
		gm = bx
		goto n
	}
	lq = *J(p.Add(a, base.MemoryEA(m, v(u(ac+16)), 0, 8)))
	kz = *I(p.Add(a, base.MemoryEA(m, v(u(ac+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4))) = kz
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = lq
	cq = fY - ba
	fZ = 28
	ad = ak + cq*fZ
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+64)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+68)), 0, 4))) = ba
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+40)), 0, 4))) = ba
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+36)), 0, 4))) = a9
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+32)), 0, 4))) = cp
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+fZ)), 0, 4))) = by
	lr = *J(p.Add(a, v(u(ab))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad+44)), 0, 8))) = lr
	kA = *I(p.Add(a, u(fX)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+52)), 0, 4))) = kA
	gP = aR
	o = aS
	gQ = at
	gR = aT
	gS = cp
	ae = ab
	gT = ba
	gU = a9
	au = ak
	gV = aV
	cx = cq
	e = aW
	gW = aX
	gX = aY
	gY = aZ
	gZ = a0
	g0 = a1
	g1 = a2
	cy = a3
	g2 = a4
	av = a5
	g3 = a6
	g4 = a7
	cz = a8
	cA = by
	aw = cq + 2
	goto k
am:
	cw = bb - base.B2i32(gr != 0)
	switch cw {
	case 0:
		goto ao
	default:
	case 3:
		goto bE
	}
	kF = *I(p.Add(a, base.MemoryEA(m, v(u(y+cw<<2)), 0, 4)))
	kG = *I(p.Add(a, u(y)))
	gL = kF
	gM = kG
bF:
	if cw == 1 {
		goto bG
	}
	gN = y | 4
bH:
	kH = *I(p.Add(a, base.MemoryEA(m, v(u(gN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = kH
	*I(p.Add(a, v(u(y))+4)) = gM
	gO = gL
	goto an
bE:
	gK = *I(p.Add(a, u(y)))
	gL = gK + -1
	gM = gK
	goto bF
bG:
	gN = cv
	goto bH
l:
	cF = hh
	q = cz
bI:
	cG = au + cF*28
	t = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 12, 4)))
	bA = *I(p.Add(a, v(u(cG))+8))
	if bA != 0 {
		goto bJ
	}
	hK = q + t
	cN = q
bK:
	hL = cF + 1
	if u(hL) <= u(aw) {
		cF = hL
		q = cN
		goto bI
	}
	hM = hK
	hN = cN
	goto ak
ai:
	hh = aw
	goto l
bJ:
	hi = *I(p.Add(a, v(u(cG))+4))
	kN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	if kN == 2 {
		goto bL
	}
	if t == 0 {
		goto bM
	}
	kO = *I(p.Add(a, u(e)))
	cH = q
	hj = t
bN:
	kP = i(*B(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 1))))
	hk = 2
	hl = kO + kP<<(uint(hk)%32)
	kQ = *I(p.Add(a, base.MemoryEA(m, v(u(hl)), 0, 4)))
	*I(p.Add(a, u(hl))) = kQ + hk
	hm = hj + -1
	if hm != 0 {
		cH = cH + 1
		hj = hm
		goto bN
	}
bM:
	kR = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, v(u(e))+24)) = kR + t<<1
bL:
	if u(t) < 64 {
		goto bO
	}
	hn = 50 - base.I32_clz(t)
bP:
	kT = *I(p.Add(a, v(u(e))+4))
	ho = 2
	hp = kT + hn<<(uint(ho)%32)
	kU = *I(p.Add(a, base.MemoryEA(m, v(u(hp)), 0, 4)))
	bB = 1
	*I(p.Add(a, u(hp))) = kU + bB
	kV = *I(p.Add(a, v(u(e))+28))
	*I(p.Add(a, v(u(e))+28)) = kV + bB
	kW = *I(p.Add(a, v(u(e))+12))
	hq = kW + (31-base.I32_clz(hi))<<(uint(ho)%32)
	kX = *I(p.Add(a, base.MemoryEA(m, v(u(hq)), 0, 4)))
	*I(p.Add(a, u(hq))) = kX + bB
	kY = *I(p.Add(a, v(u(e))+36))
	*I(p.Add(a, v(u(e))+36)) = kY + bB
	cI = bA + -3
	if u(cI) < 128 {
		goto bQ
	}
	hr = 67 - base.I32_clz(cI)
bR:
	k0 = *I(p.Add(a, v(u(e))+8))
	hs = k0 + hr<<2
	k1 = *I(p.Add(a, base.MemoryEA(m, v(u(hs)), 0, 4)))
	ht = 1
	*I(p.Add(a, u(hs))) = k1 + ht
	k2 = *I(p.Add(a, v(u(e))+32))
	*I(p.Add(a, v(u(e))+32)) = k2 + ht
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	bC = q + t
	if u(av) < u(bC) {
		goto bS
	}
	lB = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	hu = 8
	lC = *J(p.Add(a, base.MemoryEA(m, v(u(q+hu)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an+hu)), 0, 8))) = lC
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = lB
	be = *I(p.Add(a, v(u(o))+12))
	if 16 < u(t) {
		goto bT
	}
	*I(p.Add(a, v(u(o))+12)) = be + t
	k3 = *I(p.Add(a, v(u(o))+4))
	ao = k3
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = hi
	*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 2))) = h(t)
	hI = bA + -3
	if u(hI) < 65536 {
		goto bU
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4))) = 2
	k7 = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = (ao - k7) >> 3
bU:
	*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 6, 2))) = h(hI)
	*I(p.Add(a, v(u(o))+4)) = ao + 8
	hJ = bC + bA
	hK = hJ
	cN = hJ
	goto bK
bO:
	kS = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 14730240, 1))))
	hn = kS
	goto bP
bQ:
	kZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 14730368, 1))))
	hr = kZ
	goto bR
d:
	k5 = *I(p.Add(a, v(u(o))+12))
	*I(p.Add(a, v(u(o))+12)) = k5 + t
	cM = *I(p.Add(a, v(u(o))+4))
	if u(t) < 65536 {
		ao = cM
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4))) = 1
	k6 = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = (cM - k6) >> 3
	ao = cM
	goto q
bS:
	if u(av) < u(q) {
		hF = an
		cJ = q
		goto bV
	}
	lJ = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	hz = 8
	lK = *J(p.Add(a, base.MemoryEA(m, v(u(q+hz)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an+hz)), 0, 8))) = lK
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = lJ
	hA = av - q
	hB = an + hA
	if hA < 17 {
		goto bW
	}
	az = q + 32
	aA = an + 16
bX:
	lL = *J(p.Add(a, base.MemoryEA(m, v(u(az+-16)), 0, 8)))
	hC = 8
	lM = *J(p.Add(a, base.MemoryEA(m, v(u(az+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA+hC)), 0, 8))) = lM
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = lL
	lN = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	lO = *J(p.Add(a, base.MemoryEA(m, v(u(az+hC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA+24)), 0, 8))) = lO
	*J(p.Add(a, base.MemoryEA(m, v(u(aA+16)), 0, 8))) = lN
	hD = 32
	hE = aA + hD
	if u(hE) < u(hB) {
		az = az + hD
		aA = hE
		goto bX
	}
bW:
	hF = hB
	cJ = av
bV:
	if u(bC) <= u(cJ) {
		goto d
	}
	cK = hF
	cL = cJ
bY:
	k4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 1))) = b(k4)
	hG = 1
	hH = cL + hG
	if hH != bC {
		cK = cK + hG
		cL = hH
		goto bY
	}
	goto d
bT:
	lD = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	hv = 24
	lE = *J(p.Add(a, base.MemoryEA(m, v(u(q+hv)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(be+hv)), 0, 8))) = lE
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 8))) = lD
	if t < 33 {
		goto d
	}
	ax = q + 48
	ay = be + 32
bZ:
	lF = *J(p.Add(a, base.MemoryEA(m, v(u(ax+-16)), 0, 8)))
	hw = 8
	lG = *J(p.Add(a, base.MemoryEA(m, v(u(ax+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay+hw)), 0, 8))) = lG
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = lF
	lH = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	lI = *J(p.Add(a, base.MemoryEA(m, v(u(ax+hw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay+24)), 0, 8))) = lI
	*J(p.Add(a, base.MemoryEA(m, v(u(ay+16)), 0, 8))) = lH
	hx = 32
	hy = ay + hx
	if u(hy) < u(be+t) {
		ax = ax + hx
		ay = hy
		goto bZ
	}
	goto d
	goto d
}
