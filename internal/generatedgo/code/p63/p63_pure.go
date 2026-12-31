package p63

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p62"
	"sync/atomic"
	p "unsafe"
)

func Fn9796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, t, w, x, y, z, A, B, C, D, E i
	var F, G, H, J, K, L, h, N, O, P, Q, R, S, d, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, e, ag, f, ah, ai i
	var aj, c, ak, al, am, j, an, ao, ap, aq, ar, k, as, l, at, au i
	var av, aw, ax, ay, az, aA, g i
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 16 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 16 {
		goto b
	}
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 532, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l2)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 532, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if B == F {
		goto d
	}
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 532, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = K
	h = 0
	Fn52178(m, 1241, h, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = h
c:
	m.G0 = b + 32
	return g
b:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 24, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		g = az
		goto c
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+24)) = b + 20
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 532, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	S = m.G1
	d = 0
f:
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 536, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 536, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, l2, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, l0, V, Z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(S+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(ag-f) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(e))+4)) = f + 8
	c = f
h:
	if c != 0 {
		goto i
	}
	ak = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 0
j:
	j = d + 1
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 532, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if u(j) < u(ap) {
		d = j
		goto f
	}
e:
	ar = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+8)) = ar
	k = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+16)) = k
	as = *I(p.Add(a, v(u(b))+24))
	if k != 0 {
		goto k
	}
	l = b + 8
l:
	*I(p.Add(a, v(u(b))+12)) = l
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 28, 4)))
	av = m.T0[au].(func(*base.Module, i, i) i)(m, l0, b+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = av
	goto c
g:
	ah = Fn52150(m, e, 8)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		c = ah
		goto h
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ad
	al = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	am = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+28)) = am + 1
	goto j
k:
	l = as
	goto l
}
func Fn16290(m *base.Module, l0 int32, l1 int32) int32 {
	var cK u
	a := m.M
	var cL, c, cM, bd, cN, cO, cP, cQ, cR, cS, be, cT, cU, cV, cW, bf i
	var bg, C, cX, bh, F, cY, P, cZ, c0, c1, bi, s, bj, bk, c2, c3 i
	var c4, c5, c6, Q, c7, c8, c9, da, bl, R, db, bm, dc, bn, T, dd i
	var bo, de, df, V, dg, dh, di, dj, W, dk, dl, dm, dn, do, dp, X i
	var dq, dr, ds, Y, Z, dt, du, dv, bp, bq, D, dw, br, aa, bs, ab i
	var dx, dy, bt, bu, dz, bv, bw, dA, e, dB, dC, ac, bx, dD, ad, by i
	var bz, l, bA, ae, dE, dF, dG, bB, t, dH, af, ag, dI, bC, dJ, ah i
	var ai, dK, dL, aj, bD, G, bE, ak, bF, bG, bH, al, dM, am, an, dN i
	var bI, ao, dO, ap, dP, dQ, dR, dS, dT, dU, dV, dW, bJ, dX, dY, bK i
	var dZ, H, d0, d1, d2, d3, bL, bM, aq, bN, bO, d4, d5, f, d6, d7 i
	var ar, bP, d8, as, bQ, n, bR, at, d9, ea, eb, bS, w, ec, au, av i
	var ed, bT, ee, aw, ax, ef, eg, ay, bU, K, bV, az, bW, bX, bY, aA i
	var eh, aB, aC, ei, bZ, aD, ej, aE, ek, b0, el, em, en, eo, ep, x i
	var eq, b1, er, g, es, et, aF, b2, eu, aG, b3, o, b4, aH, ev, ew i
	var ex, b5, y, ey, aI, aJ, ez, b6, eA, aK, aL, eB, eC, aM, b7, L i
	var b8, aN, b9, ca, cb, aO, eD, aP, aQ, eE, cc, aR, eF, aS, eG, cd i
	var eH, ce, eI, eJ, eK, eL, eM, eN, eO, eP, cf, eQ, cg, eR, eS, eT i
	var eU, eV, ch, eW, aT, ci, eX, eY, eZ, cj, N, ck, e0, e1, e2, e3 i
	var cl, cm, cn, co, e4, e5, cp, e6, cq, cr, e7, cs, e8, e9, aU, fa i
	var z, fb, fc, fd, fe, q, ff, fg, fh, fi, fj, fk, h, fl, fm, aV i
	var ct, fn, aW, cu, cv, r, cw, aX, fo, fp, fq, cx, A, fr, aY, aZ i
	var fs, cy, ft, a0, a1, fu, fv, a2, cz, O, cA, a3, cB, cC, cD, a4 i
	var fw, a5, a6, fx, cE, a7, fy, a8, fz, fA, fB, fC, fD, fE, fF, fG i
	var fH, fI, fJ, a9, ba, cF, fK, fL, fM, cG, fN, fO, fP, fQ, fR, fS i
	var cH, fT, fU, fV, bb, bc, cI, fW, fX, fY, cJ, fZ, f0, f1, f2, d i
	var f3, f4, f5, E i
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cR, do, dy, dQ, dT, dV, el, eo, eJ, eM, e8, fA, fD, fR, fZ, f1
	cL = m.G0
	c = cL - 1296
	m.G0 = c
	Fn52328(m, c+1104, 21)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	bd = 2
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cO = m.T0[cN].(func(*base.Module, i, i, i) i)(m, l0, c+1104, 21)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto c
	}
	if cO != 0 {
		E = bd
		goto d
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	cR = Fn9466(m, cQ, c+1104, 21)
	a = m.M
	cS = *I(p.Add(a, u(l0)))
	be = m.T0[cS].(func(*base.Module, i, i) i)(m, l0, c+1140)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto c
	}
	switch be + 1 {
	case 0:
		E = bd
		goto d
	case 1:
		goto n
	case 2:
		goto H
	default:
	}
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 628, 4))) = 1
	bg = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = bg
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	C = l1 + 16
	cX = *I(p.Add(a, v(u(l0))+676))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4)))
	if bh != 0 {
		goto J
	}
	F = 9359917
K:
	Fn16291(m, C, F, c+48)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if be != 32 {
		d = bg
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1140, 4)))
	if P != 0 {
		goto L
	}
	cZ = *I(p.Add(a, v(u(l0))+4))
	bJ = cZ
M:
	dX = m.T0[bJ].(func(*base.Module, i, i, i) i)(m, l0, 14771988, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bK = 2
	if dX != 0 {
		d = bK
		goto b
	}
	dZ = *I(p.Add(a, u(l0)))
	H = m.T0[dZ].(func(*base.Module, i, i) i)(m, l0, c+1140)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if H < 1 {
		d = bK
		goto b
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 748, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 12, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(d2)), 5216, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 12, 4)))
	if 5 < u(bL) {
		goto N
	}
	if i(1)<<(uint(bL)%32)&52 != 0 {
		co = H
		goto o
	}
N:
	bM = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 17823772, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if bN == bM {
		goto O
	}
	bO = *I(p.Add(a, u(aq)))
	if bO != 0 {
		goto P
	}
O:
	d4 = 0
	d5 = *I(p.Add(a, k[0]))
	if d5 == d4 {
		d = bM
		goto b
	}
	f = Fn9626(m, c+1216)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ar = 0
	bP = Fn64572(m, d7, 65536, ar, ar)
	a = m.M
	if bP == ar {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 8))) = 1
Q:
	d8 = *I(p.Add(a, u(f)))
	as = 0
	bQ = Fn64572(m, d8, 2, as, as)
	a = m.M
	if bQ == as {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8))) = 11248
R:
	n = 0
S:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[1]))), 0, 1))))
	if bR == 47 {
		goto p
	}
	if bR == 92 {
		goto p
	}
	n = n + -1
	goto S
c:
	return 0
d:
	m.G0 = c + 1296
	return E
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 628, 4))) = 0
	cW = *I(p.Add(a, v(u(l1))+12))
	if cW != 0 {
		goto T
	}
	bf = -1
U:
	E = bf
	goto d
H:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1140, 4)))
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 1))))
	if cV != 0 {
		goto I
	}
	goto n
T:
	bf = 1
	goto U
b:
	f3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < f3 {
		E = d
		goto d
	}
	f4 = *I(p.Add(a, v(u(c))+48))
	f5 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, f4, f5&2147483647)
	a = m.M
	E = d
	goto d
V:
	f1 = Fn9629(m, f)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto c
	}
	d = b0
	goto b
W:
	fZ = Fn9629(m, g)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto c
	}
	d = 0
	goto b
q:
	fT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < fT {
		goto X
	}
	fU = *I(p.Add(a, u(q)))
	fV = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, fU, fV&2147483647)
	a = m.M
X:
	bb = 24
Y:
	bc = c + 1216 + bb
	cI = -1
	fW = i(*S(p.Add(a, base.MemoryEA(m, v(u(bc+cI)), 0, 1))))
	if cI < fW {
		goto Z
	}
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(bc+-12)), 0, 4)))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(bc+-4)), 0, 4)))
	Fn9018(m, fX, fY&2147483647)
	a = m.M
Z:
	cJ = bb + -12
	if cJ == 0 {
		d = cH
		goto b
	}
	bb = cJ
	goto Y
r:
	cH = -1
	goto q
aa:
	fR = Fn9629(m, h)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto c
	}
	goto r
a:
	fN = i(m.ExcTag)
	gh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < fO {
		goto ab
	}
	fP = *I(p.Add(a, v(u(c))+48))
	fQ = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, fP, fQ&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(fN)
		m.ExcVals[0] = v(gh)
		m.ExcPending = 1
	}
	goto c
J:
	F = bh
	goto K
L:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 644, 4)))
	c1 = 0
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 17823764, 4)))
	s = bi + 16
	bj = Fn9559(m, s, c1)
	a = m.M
	if bj != 0 {
		goto ac
	}
	bk = s
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1292, 4))) = bk
	c2 = i(*S(p.Add(a, v(u(c))+59)))
	if c2 < 0 {
		goto ae
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1208)), 0, 4))) = c3
	f6 = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+1200)) = f6
af:
	Q = Fn16285(m, bi+52, c+1200)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto e
	}
	if Q == 0 {
		goto ag
	}
	base.MemoryCopy(m, c+1216, Q+20, i(64))
ag:
	c8 = i(*S(p.Add(a, v(u(c))+1211)))
	if -1 < c8 {
		goto ah
	}
	c9 = *I(p.Add(a, v(u(c))+1200))
	da = *I(p.Add(a, v(u(c))+1208))
	Fn9018(m, c9, da&2147483647)
	a = m.M
ah:
	if Q != 0 {
		goto ai
	}
	bl = 1
	bp = bl
	bq = bl
aj:
	if bj != 0 {
		goto g
	}
ak:
	cK++
	if cK&16383 == 0 {
		base.SpinRelax()
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	br = 0
	aa = D & 2147483647
	if aa == 1 {
		goto al
	}
	bs = D + -1
am:
	if aa == 2147483647 {
		goto an
	}
	ab = bs
ao:
	dx = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(D), base.Ui32(ab)))
	if D != dx {
		goto ak
	}
	if ab != 0 {
		goto g
	}
	if dw != 0 {
		goto ap
	}
	if -1 < D {
		goto g
	}
ap:
	dy = Fn9368(m, s, aa)
	a = m.M
g:
	bt = *I(p.Add(a, v(u(l0))+4))
	if bp != 0 {
		bJ = bt
		goto M
	}
	bu = m.T0[bt].(func(*base.Module, i, i, i) i)(m, l0, 14771989, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bv = 0
	if bq|base.B2i32(bu != bv) == bv {
		goto aq
	}
	if bu != 0 {
		goto ar
	}
	bw = -1
as:
	d = bw
	goto b
ac:
	bk = 0
	goto ad
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	if Z == 0 {
		goto at
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 16, 4)))
	m.T0[du].(func(*base.Module, i))(m, Z)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto c
	}
at:
	bp = Y
	bq = bn ^ 1
	goto aj
au:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	if X == 0 {
		Y = bo
		goto h
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 16, 4)))
	m.T0[dr].(func(*base.Module, i))(m, X)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	Y = bo
	goto h
e:
	dn = i(m.ExcTag)
	f9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	do = Fn22857(m, c+1292)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	{
		m.ExcTag = u(dn)
		m.ExcVals[0] = v(f9)
		m.ExcPending = 1
	}
	goto a
ae:
	c4 = *I(p.Add(a, v(u(c))+48))
	c5 = *I(p.Add(a, v(u(c))+52))
	Fn7948(m, c+1200, c4, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto e
	}
	goto af
ai:
	R = Fn16311(m, c+1172, P, c+1216, c+1104, 20, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto e
	}
	bm = Fn16312(m, R)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto i
	}
	bn = base.B2i32(c0 != 0) & bm
	if bn != 1 {
		Y = bm
		goto h
	}
	T = Fn16311(m, c+1144, P, c+1248, c+1104, 20, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto i
	}
	bo = Fn16312(m, T)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto av
	}
	goto au
i:
	dj = i(m.ExcTag)
	f8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	if W == 0 {
		goto aw
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 16, 4)))
	m.T0[dl].(func(*base.Module, i))(m, W)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto c
	}
aw:
	{
		m.ExcTag = u(dj)
		m.ExcVals[0] = v(f8)
		m.ExcPending = 1
	}
	goto e
av:
	df = i(m.ExcTag)
	f7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	if V == 0 {
		goto ax
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 16, 4)))
	m.T0[dh].(func(*base.Module, i))(m, V)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto c
	}
ax:
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(f7)
		m.ExcPending = 1
	}
	goto i
al:
	bs = br
	goto am
an:
	ab = br
	goto ao
aq:
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	e = Fn9626(m, c+1216)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ac = 0
	bx = Fn64572(m, dC, 65536, ac, ac)
	a = m.M
	if bx == ac {
		goto ay
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8))) = 3
ay:
	dD = *I(p.Add(a, u(e)))
	ad = 0
	by = Fn64572(m, dD, 2, ad, ad)
	a = m.M
	if by == ad {
		goto az
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8))) = 13302
az:
	if dA != 0 {
		goto aA
	}
	bz = 9359917
aB:
	l = 0
aC:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[1]))), 0, 1))))
	if bA == 47 {
		goto s
	}
	if bA == 92 {
		goto s
	}
	l = l + -1
	goto aC
ar:
	bw = 2
	goto as
aA:
	bz = C
	goto aB
s:
	ae = 0
	if l != -6 {
		t = ae
		goto j
	}
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[2]))), 0, 1))))
	if dE != 112 {
		t = ae
		goto j
	}
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 1))))
	if dF != 108 {
		t = ae
		goto j
	}
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[4]))), 0, 1))))
	if dG == 95 {
		goto aD
	}
	bB = 0
aE:
	t = bB
j:
	if t == 0 {
		goto t
	}
	dH = *I(p.Add(a, u(e)))
	af = 0
	ag = Fn64572(m, dH, 512, af, af)
	a = m.M
	if ag == af {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = t
	dI = Fn9478(m, t)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = dI
t:
	bC = 441715
	dJ = *I(p.Add(a, u(e)))
	ah = 0
	ai = Fn64572(m, dJ, 1024, ah, ah)
	a = m.M
	if ai == ah {
		goto aF
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = bC
	dK = Fn9478(m, bC)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = dK
aF:
	dL = *I(p.Add(a, u(e)))
	aj = 0
	bD = Fn64572(m, dL, 128, aj, aj)
	a = m.M
	if bD == aj {
		goto aG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8))) = 1011
aG:
	G = 38
aH:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[5]))), 0, 1))))
	if bE == 47 {
		goto u
	}
	if bE == 92 {
		goto u
	}
	ak = -1
	bF = G + ak
	if bF != ak {
		G = bF
		goto aH
	}
	bG = ak
aI:
	bH = bG + 516850
	al = 0
	dM = *I(p.Add(a, u(e)))
	am = Fn64572(m, dM, 64, al, al)
	a = m.M
	if am == al {
		goto aJ
	}
	if bH != 0 {
		goto aK
	}
	an = 9359917
aL:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = an
	dN = Fn9478(m, an)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = dN
aJ:
	bI = 378349
	ao = 0
	dO = *I(p.Add(a, u(e)))
	ap = Fn64572(m, dO, 256, ao, ao)
	a = m.M
	if ap == ao {
		goto aM
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bI
	dP = Fn9478(m, bI)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = dP
aM:
	*I(p.Add(a, v(u(c))+36)) = F
	*I(p.Add(a, v(u(c))+32)) = bz
	dQ = Fn15986(m, e, 13302, 465121, c+32)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto aN
	}
	dV = Fn9629(m, e)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	d = -1
	goto b
aD:
	bB = 305676
	goto aE
aN:
	dS = i(m.ExcTag)
	ga = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dT = Fn9629(m, e)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	{
		m.ExcTag = u(dS)
		m.ExcVals[0] = v(ga)
		m.ExcPending = 1
	}
	goto a
u:
	bG = G
	goto aI
aK:
	an = bH
	goto aL
o:
	e4 = *I(p.Add(a, v(u(l1))+8))
	e5 = *I(p.Add(a, v(u(l1))+12))
	cp = Fn9782(m, c+1216, e4, e5)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		aU = c + 1216
		goto v
	}
	cq = cp + 12
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 644, 4)))
	if cr != 0 {
		goto aO
	}
	cs = 9359917
aP:
	e8 = Fn9782(m, cq, cs, cr)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		aU = cq
		goto v
	}
	fe = *I(p.Add(a, v(u(c))+1140))
	q = Fn9782(m, c+1144, fe, co+-1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto w
	}
	fg = *I(p.Add(a, base.MemoryEA(m, 0, 17823764, 4)))
	Fn16286(m, c+1200, fg, c+48, cp, q)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto f
	}
	fi = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1200, 1))))
	if fi == 0 {
		goto aQ
	}
	cH = 1
	goto q
P:
	x = Fn3275(m, bO)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4))) = x
	if x < 1025 {
		goto aR
	}
	b1 = 0
	er = *I(p.Add(a, k[0]))
	if er == b1 {
		d = b1
		goto b
	}
	g = Fn9626(m, c+1216)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aF = 0
	b2 = Fn64572(m, et, 65536, aF, aF)
	a = m.M
	if b2 == aF {
		goto aS
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 8))) = 1
aS:
	eu = *I(p.Add(a, u(g)))
	aG = 0
	b3 = Fn64572(m, eu, 2, aG, aG)
	a = m.M
	if b3 == aG {
		goto aT
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 8))) = 11249
aT:
	o = 0
aU:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[1]))), 0, 1))))
	if b4 == 47 {
		goto x
	}
	if b4 == 92 {
		goto x
	}
	o = o + -1
	goto aU
p:
	at = 0
	if n != -6 {
		w = at
		goto k
	}
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[2]))), 0, 1))))
	if d9 != 112 {
		w = at
		goto k
	}
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[3]))), 0, 1))))
	if ea != 108 {
		w = at
		goto k
	}
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[4]))), 0, 1))))
	if eb == 95 {
		goto aV
	}
	bS = 0
aW:
	w = bS
k:
	if w == 0 {
		goto y
	}
	ec = *I(p.Add(a, u(f)))
	au = 0
	av = Fn64572(m, ec, 512, au, au)
	a = m.M
	if av == au {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = w
	ed = Fn9478(m, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = ed
y:
	bT = 441715
	ee = *I(p.Add(a, u(f)))
	aw = 0
	ax = Fn64572(m, ee, 1024, aw, aw)
	a = m.M
	if ax == aw {
		goto aX
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = bT
	ef = Fn9478(m, bT)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4))) = ef
aX:
	eg = *I(p.Add(a, u(f)))
	ay = 0
	bU = Fn64572(m, eg, 128, ay, ay)
	a = m.M
	if bU == ay {
		goto aY
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8))) = 1036
aY:
	K = 38
aZ:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+i(k[5]))), 0, 1))))
	if bV == 47 {
		goto z
	}
	if bV == 92 {
		goto z
	}
	az = -1
	bW = K + az
	if bW != az {
		K = bW
		goto aZ
	}
	bX = az
a0:
	bY = bX + 516850
	aA = 0
	eh = *I(p.Add(a, u(f)))
	aB = Fn64572(m, eh, 64, aA, aA)
	a = m.M
	if aB == aA {
		goto a1
	}
	if bY != 0 {
		goto a2
	}
	aC = 9359917
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = aC
	ei = Fn9478(m, aC)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4))) = ei
a1:
	bZ = 378349
	aD = 0
	ej = *I(p.Add(a, u(f)))
	aE = Fn64572(m, ej, 256, aD, aD)
	a = m.M
	if aE == aD {
		goto a4
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = bZ
	ek = Fn9478(m, bZ)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4))) = ek
a4:
	b0 = 0
	el = Fn15986(m, f, 11248, 465121, b0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a5
	}
	goto V
aV:
	bS = 305676
	goto aW
a5:
	en = i(m.ExcTag)
	gb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eo = Fn9629(m, f)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	{
		m.ExcTag = u(en)
		m.ExcVals[0] = v(gb)
		m.ExcPending = 1
	}
	goto a
z:
	bX = K
	goto a0
a2:
	aC = bY
	goto a3
aR:
	if H != 1 {
		aT = H
		goto A
	}
	eO = *I(p.Add(a, v(u(c))+1140))
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(eO)), 0, 1))))
	if eP != 2 {
		aT = 1
		goto A
	}
	cf = 0
	eQ = *I(p.Add(a, k[6]))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 12, 4)))
	eR = Fn9478(m, cg)
	a = m.M
	eS = *I(p.Add(a, v(u(l0))+4))
	eT = m.T0[eS].(func(*base.Module, i, i, i) i)(m, l0, cg, eR)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		d = cf
		goto b
	}
	eV = *I(p.Add(a, u(l0)))
	ch = m.T0[eV].(func(*base.Module, i, i) i)(m, l0, c+1140)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if ch < 1 {
		d = cf
		goto b
	}
	aT = ch
A:
	ci = 0
	if aT != x {
		d = ci
		goto b
	}
	eX = *I(p.Add(a, v(u(c))+1140))
	eY = Fn15519(m, eX, x, c+64, 1024, bN)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY != 0 {
		d = ci
		goto b
	}
	cj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64+x)), 0, 1))) = b(cj)
	N = cj
a6:
	ck = c + 64 + N
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 1))))
	e1 = base.I32_rem_s(N, i(20))
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1104+e1)), 0, 1))))
	e3 = e0 ^ e2
	*B(p.Add(a, u(ck))) = b(e3)
	cl = N + 1
	if x+1 != cl {
		N = cl
		goto a6
	}
	cm = c + 64
	*I(p.Add(a, v(u(c))+1140)) = cm
	cn = Fn9478(m, cm)
	a = m.M
	if cn == 0 {
		d = 1
		goto b
	}
	co = cn + 1
	goto o
x:
	aH = 0
	if o != -6 {
		y = aH
		goto l
	}
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[2]))), 0, 1))))
	if ev != 112 {
		y = aH
		goto l
	}
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[3]))), 0, 1))))
	if ew != 108 {
		y = aH
		goto l
	}
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[4]))), 0, 1))))
	if ex == 95 {
		goto a7
	}
	b5 = 0
a8:
	y = b5
l:
	if y == 0 {
		goto B
	}
	ey = *I(p.Add(a, u(g)))
	aI = 0
	aJ = Fn64572(m, ey, 512, aI, aI)
	a = m.M
	if aJ == aI {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = y
	ez = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4))) = ez
B:
	b6 = 441715
	eA = *I(p.Add(a, u(g)))
	aK = 0
	aL = Fn64572(m, eA, 1024, aK, aK)
	a = m.M
	if aL == aK {
		goto a9
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = b6
	eB = Fn9478(m, b6)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4))) = eB
a9:
	eC = *I(p.Add(a, u(g)))
	aM = 0
	b7 = Fn64572(m, eC, 128, aM, aM)
	a = m.M
	if b7 == aM {
		goto ba
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 8))) = 1045
ba:
	L = 38
bb:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+i(k[5]))), 0, 1))))
	if b8 == 47 {
		goto C
	}
	if b8 == 92 {
		goto C
	}
	aN = -1
	b9 = L + aN
	if b9 != aN {
		L = b9
		goto bb
	}
	ca = aN
bc:
	cb = ca + 516850
	aO = 0
	eD = *I(p.Add(a, u(g)))
	aP = Fn64572(m, eD, 64, aO, aO)
	a = m.M
	if aP == aO {
		goto bd
	}
	if cb != 0 {
		goto be
	}
	aQ = 9359917
bf:
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = aQ
	eE = Fn9478(m, aQ)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4))) = eE
bd:
	cc = 378349
	aR = 0
	eF = *I(p.Add(a, u(g)))
	aS = Fn64572(m, eF, 256, aR, aR)
	a = m.M
	if aS == aR {
		goto bg
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = cc
	eG = Fn9478(m, cc)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = eG
bg:
	cd = *I(p.Add(a, k[6]))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	ce = Fn3275(m, eH)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cd)), 8, 4))) = ce
	*I(p.Add(a, v(u(c))+4)) = 1024
	*I(p.Add(a, u(c))) = ce
	eJ = Fn15986(m, g, 11249, 465121, c)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto D
	}
	goto W
a7:
	b5 = 305676
	goto a8
D:
	eL = i(m.ExcTag)
	gc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eM = Fn9629(m, g)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	{
		m.ExcTag = u(eL)
		m.ExcVals[0] = v(gc)
		m.ExcPending = 1
	}
	goto a
C:
	ca = L
	goto bc
be:
	aQ = cb
	goto bf
v:
	fa = i(m.ExcTag)
	gd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if c+1216 == aU {
		goto bh
	}
	z = aU + -12
bi:
	fb = i(*S(p.Add(a, base.MemoryEA(m, v(u(z+11)), 0, 1))))
	if -1 < fb {
		goto bj
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 4)))
	Fn9018(m, fc, fd&2147483647)
	a = m.M
bj:
	if z != c+1216 {
		z = z + -12
		goto bi
	}
bh:
	{
		m.ExcTag = u(fa)
		m.ExcVals[0] = v(gd)
		m.ExcPending = 1
	}
	goto a
aO:
	e7 = *I(p.Add(a, v(u(l1))+640))
	cs = e7
	goto aP
w:
	fJ = i(m.ExcTag)
	gg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = 24
bk:
	ba = c + 1216 + a9
	cF = -1
	fK = i(*S(p.Add(a, base.MemoryEA(m, v(u(ba+cF)), 0, 1))))
	if cF < fK {
		goto bl
	}
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(ba+-12)), 0, 4)))
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(ba+-4)), 0, 4)))
	Fn9018(m, fL, fM&2147483647)
	a = m.M
bl:
	cG = a9 + -12
	if cG != 0 {
		a9 = cG
		goto bk
	}
	{
		m.ExcTag = u(fJ)
		m.ExcVals[0] = v(gg)
		m.ExcPending = 1
	}
	goto a
f:
	fF = i(m.ExcTag)
	gf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fG = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < fG {
		goto bm
	}
	fH = *I(p.Add(a, u(q)))
	fI = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, fH, fI&2147483647)
	a = m.M
bm:
	{
		m.ExcTag = u(fF)
		m.ExcVals[0] = v(gf)
		m.ExcPending = 1
	}
	goto w
aQ:
	fj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1201, 1))))
	if fj != 1 {
		goto r
	}
	fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	h = Fn9626(m, c+1172)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto f
	}
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aV = 0
	ct = Fn64572(m, fm, 65536, aV, aV)
	a = m.M
	if ct == aV {
		goto bn
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8))) = 3
bn:
	fn = *I(p.Add(a, u(h)))
	aW = 0
	cu = Fn64572(m, fn, 2, aW, aW)
	a = m.M
	if cu == aW {
		goto bo
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8))) = 13302
bo:
	if fk != 0 {
		goto bp
	}
	cv = 9359917
bq:
	r = 0
br:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[1]))), 0, 1))))
	if cw == 47 {
		goto E
	}
	if cw == 92 {
		goto E
	}
	r = r + -1
	goto br
bp:
	cv = C
	goto bq
E:
	aX = 0
	if r != -6 {
		A = aX
		goto m
	}
	fo = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[2]))), 0, 1))))
	if fo != 112 {
		A = aX
		goto m
	}
	fp = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[3]))), 0, 1))))
	if fp != 108 {
		A = aX
		goto m
	}
	fq = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[4]))), 0, 1))))
	if fq == 95 {
		goto bs
	}
	cx = 0
bt:
	A = cx
m:
	if A == 0 {
		goto F
	}
	fr = *I(p.Add(a, u(h)))
	aY = 0
	aZ = Fn64572(m, fr, 512, aY, aY)
	a = m.M
	if aZ == aY {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = A
	fs = Fn9478(m, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4))) = fs
F:
	cy = 441715
	ft = *I(p.Add(a, u(h)))
	a0 = 0
	a1 = Fn64572(m, ft, 1024, a0, a0)
	a = m.M
	if a1 == a0 {
		goto bu
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4))) = cy
	fu = Fn9478(m, cy)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4))) = fu
bu:
	fv = *I(p.Add(a, u(h)))
	a2 = 0
	cz = Fn64572(m, fv, 128, a2, a2)
	a = m.M
	if cz == a2 {
		goto bv
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 8))) = 1106
bv:
	O = 38
bw:
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+i(k[5]))), 0, 1))))
	if cA == 47 {
		goto G
	}
	if cA == 92 {
		goto G
	}
	a3 = -1
	cB = O + a3
	if cB != a3 {
		O = cB
		goto bw
	}
	cC = a3
bx:
	cD = cC + 516850
	a4 = 0
	fw = *I(p.Add(a, u(h)))
	a5 = Fn64572(m, fw, 64, a4, a4)
	a = m.M
	if a5 == a4 {
		goto by
	}
	if cD != 0 {
		goto bz
	}
	a6 = 9359917
bA:
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4))) = a6
	fx = Fn9478(m, a6)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4))) = fx
by:
	cE = 378349
	a7 = 0
	fy = *I(p.Add(a, u(h)))
	a8 = Fn64572(m, fy, 256, a7, a7)
	a = m.M
	if a8 == a7 {
		goto bB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4))) = cE
	fz = Fn9478(m, cE)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4))) = fz
bB:
	*I(p.Add(a, v(u(c))+20)) = F
	*I(p.Add(a, v(u(c))+16)) = cv
	fA = Fn15986(m, h, 13302, 465121, c+16)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto bC
	}
	goto aa
bs:
	cx = 305676
	goto bt
bC:
	fC = i(m.ExcTag)
	ge = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fD = Fn9629(m, h)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto f
	}
	{
		m.ExcTag = u(fC)
		m.ExcVals[0] = v(ge)
		m.ExcPending = 1
	}
	goto f
G:
	cC = O
	goto bx
bz:
	a6 = cD
	goto bA
}
func Fn26345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cV, f, cW, q, G, bx, ai, by, cX, cY, cZ, c0, bz, H, K, aj i
	var c1, c2, n, c3, c4, c5, c6, c7, L, c8, c9, bA, da, ak, al, db i
	var dc, am, y, dd, an, de, N, O, ao, bB, bC, bD, bE, df, bF, bG i
	var bH, dg, ap, bI, dh, z, P, aq, bJ, bK, bL, bM, bN, di, bO, ar i
	var bP, dj, dk, dl, dm, Q, bQ, R, dn, do, A, bR, dp, dq, bS, dr i
	var ds, as, bT, C, at, l, au, bU, dt, du, dv, bV, r, dw, dx, av i
	var bW, dy, aw, bX, dz, ax, bY, S, bZ, ay, b0, b1, b2, az, dA, aA i
	var aB, dB, b3, aC, dC, aD, dD, dE, dF, dG, dH, dI, dJ, b4, dK, aE i
	var b5, c, aF, e, aG, g, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU i
	var s, dV, dW, aH, b6, dX, aI, b7, dY, aJ, b8, T, b9, aK, ca, aL i
	var dZ, aM, aN, d0, aO, aP, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea i
	var eb, ec, t, ed, ee, aQ, cb, ef, aR, cc, eg, aS, cd, V, ce, aT i
	var cf, aU, eh, aV, aW, ei, aX, aY, ej, ek, el, em, en, eo, ep, eq i
	var er, es, et, h, W, w, eu, ev, aZ, cg, ew, a0, ch, ex, a1, ci i
	var X, cj, a2, ck, a3, ey, a4, a5, ez, a6, a7, eA, eB, eC, eD, eE i
	var eF, a8, cl, a9, eG, eH, eI, Y, cm, cn, eJ, ba, eK, Z, aa, bb i
	var co, cp, cq, cr, cs, eL, ab, eM, x, eN, eO, bc, ct, eP, bd, cu i
	var eQ, be, cv, ac, cw, bf, cx, bg, eR, bh, bi, eS, bj, bk, eT, eU i
	var eV, eW, eX, eY, bl, eZ, cy, e0, e1, E, bm, bn, ad, e2, e3, cz i
	var e4, ae, F, e5, e6, e7, e8, cA, e9, cB, cC, fa, fb, fc, fd, cD i
	var fe, cE, cF, cG, ff, cH, fg, fh, fi, bo, cI, fj, bp, bq, fk, fl i
	var br, cJ, fm, bs, fn, af, ag, bt, cK, cL, cM, cN, fo, fp, bu, fq i
	var fr, ah, fs, cO, ft, fu, cP, fv, bv, bw, cQ, fw, fx, fy, fz, fA i
	var fB, o i
	var cR, cS, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP j
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, cT, f4 j
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk j
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, cU, gA j
	var gB, gC j
	var gD, gE d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c3, c6, dF, dI, d2, d5, ek, en, ep, er, eA, eD, eU, eX, fw, fy
	_ = fA
	cV = m.G0
	f = cV - 160
	m.G0 = f
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 8, 4)))
	G = Fn9478(m, q)
	a = m.M
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = *I(p.Add(a, v(u(l0))+4))
	if u(bx-ai) < 184 {
		goto t
	}
	by = ai + 184
	*I(p.Add(a, v(u(l0))+4)) = by
	bz = bx
	H = ai
	K = by
u:
	aj = G&-8 + 8
	if u(bz-K) < u(aj) {
		goto v
	}
	*I(p.Add(a, v(u(l0))+4)) = K + aj
	n = K
w:
	c3 = Fn9465(m, n, q)
	a = m.M
	c4 = *I(p.Add(a, base.MemoryEA(m, 108, 15078284, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 48, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, 15078284, n)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	L = n
x:
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if c8 != 95 {
		goto y
	}
	c9 = 45
	*B(p.Add(a, u(L))) = b(c9)
y:
	bA = L + 1
	if u(bA) <= u(n+G) {
		L = bA
		goto x
	}
	da = *I(p.Add(a, v(u(l0))+8))
	ak = *I(p.Add(a, v(u(l0))+4))
	al = (G + 15) & -8
	if u(da-ak) < u(al) {
		goto z
	}
	*I(p.Add(a, v(u(l0))+4)) = ak + al
	am = ak
A:
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 132, 4))) = y
	*I(p.Add(a, v(u(f))+128)) = n
	dd = m.G0
	an = dd - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4))) = f + 128
	de = *I(p.Add(a, v(u(an))+12))
	N = am
	O = 1409227
	ao = de
g:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(bB)
	if bB == 0 {
		goto B
	}
	bC = 1
	N = N + bC
	O = O + bC
	goto g
t:
	cX = Fn52150(m, l0, 184)
	a = m.M
	cY = m.ExcPending
	if cY == 0 {
		cZ = *I(p.Add(a, v(u(l0))+8))
		c0 = *I(p.Add(a, v(u(l0))+4))
		bz = cZ
		H = cX
		K = c0
		goto u
	}
a:
	return 0
v:
	c1 = Fn52150(m, l0, aj)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	n = c1
	goto w
z:
	db = Fn52150(m, l0, al)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	am = db
	goto A
C:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	if bF&-2 == 2 {
		bR = l2
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4))) = am
	*I(p.Add(a, u(l2))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4))) = -1
	bG = 0
	*I(p.Add(a, v(u(l2))+4)) = bG
	cR = 4294967308
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8))) = cR
	*J(p.Add(a, v(u(l2))+24)) = cR
	bH = 14836436
	*I(p.Add(a, v(u(l2))+92)) = bH
	*I(p.Add(a, v(u(l2))+20)) = bH
	cS = base.I64_extend_i32_u(bF)
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 8))) = cS
	*J(p.Add(a, v(u(l2))+32)) = cS
	*I(p.Add(a, v(u(f))+120)) = bG
	*I(p.Add(a, v(u(f))+116)) = 1385789
	*I(p.Add(a, v(u(f))+112)) = q
	dg = m.G0
	ap = dg - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4))) = f + 112
	bI = H + 180
	dh = *I(p.Add(a, v(u(ap))+12))
	z = H
	P = 1525120
	aq = dh
h:
	if z != bI {
		goto E
	}
	bN = bI
F:
	di = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 1))) = b(di)
	*I(p.Add(a, v(u(l2))+8)) = H
	bO = *I(p.Add(a, v(u(l0))+8))
	ar = *I(p.Add(a, v(u(l0))+4))
	if u(bO-ar) < 8 {
		goto G
	}
	bP = ar + 8
	*I(p.Add(a, v(u(l0))+4)) = bP
	Q = ar
	bQ = bO
	R = bP
H:
	*I(p.Add(a, v(u(l2))+12)) = Q
	*I(p.Add(a, v(u(l2))+84)) = Q
	fC = *J(p.Add(a, v(u(l2))+32))
	*U(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = u(fC)
	if u(bQ-R) < 520 {
		goto I
	}
	*I(p.Add(a, v(u(l0))+4)) = R + 520
	A = R
J:
	*I(p.Add(a, v(u(l2))+56)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 4))) = A
	base.MemoryFill(m, A, i(0), i(512))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 512, 4))) = 1
	bR = l2 + 144
D:
	dp = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 32, 4)))
	bS = m.T0[dq].(func(*base.Module, i, i, i) i)(m, 15078284, n, 825880)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *I(p.Add(a, v(u(l1))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 44, 4)))
	if as == 0 {
		o = y
		goto e
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if bT == 0 {
		o = y
		goto e
	}
	if bS != 0 {
		goto K
	}
	C = 534597
L:
	if bS != 0 {
		goto M
	}
	at = 3
N:
	l = bT
	au = as + 4
O:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bU&256 == 0 {
		goto d
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	du = Fn26374(m, C, dt, bU)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du == 0 {
		goto d
	}
	bV = *I(p.Add(a, u(l)))
	switch bV&127 + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	default:
	}
	r = Fn9626(m, f+144)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	av = 0
	bW = Fn64572(m, dx, 65536, av, av)
	a = m.M
	if bW == av {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 8))) = 1
X:
	dy = *I(p.Add(a, u(r)))
	aw = 0
	bX = Fn64572(m, dy, 2, aw, aw)
	a = m.M
	if bX == aw {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 8))) = 10740
Y:
	dz = *I(p.Add(a, u(r)))
	ax = 0
	bY = Fn64572(m, dz, 128, ax, ax)
	a = m.M
	if bY == ax {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8))) = 3311
Z:
	S = 30
aa:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+i(k[7]))), 0, 1))))
	if bZ == 47 {
		goto i
	}
	if bZ == 92 {
		goto i
	}
	ay = -1
	b0 = S + ay
	if b0 != ay {
		S = b0
		goto aa
	}
	b1 = ay
ab:
	b2 = b1 + 511114
	az = 0
	dA = *I(p.Add(a, u(r)))
	aA = Fn64572(m, dA, 64, az, az)
	a = m.M
	if aA == az {
		goto ac
	}
	if b2 != 0 {
		goto ad
	}
	aB = 9359917
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = aB
	dB = Fn9478(m, aB)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4))) = dB
ac:
	b3 = 124779
	aC = 0
	dC = *I(p.Add(a, u(r)))
	aD = Fn64572(m, dC, 256, aC, aC)
	a = m.M
	if aD == aC {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = b3
	dD = Fn9478(m, b3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = dD
af:
	dE = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(f))+100)) = q
	*I(p.Add(a, v(u(f))+96)) = dE
	dF = Fn9627(m, r, 10740, f+96)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto ag
	}
	fA = Fn9629(m, r)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	o = -1
e:
	m.G0 = f + 160
	return o
ah:
	df = 0
	*B(p.Add(a, u(N))) = b(df)
	goto C
B:
	bD = ao + 4
	*I(p.Add(a, v(u(an))+12)) = bD
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if bE != 0 {
		O = bE
		ao = bD
		goto g
	}
	goto ah
ai:
	bN = z
	goto F
E:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(bJ)
	if bJ != 0 {
		bK = 1
		z = z + bK
		P = P + bK
		goto h
	}
	bL = aq + 4
	*I(p.Add(a, v(u(ap))+12)) = bL
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if bM != 0 {
		P = bM
		aq = bL
		goto h
	}
	goto ai
G:
	dj = Fn52150(m, l0, 8)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *I(p.Add(a, v(u(l0))+8))
	dm = *I(p.Add(a, v(u(l0))+4))
	Q = dj
	bQ = dl
	R = dm
	goto H
I:
	dn = Fn52150(m, l0, 520)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	A = dn
	goto J
K:
	C = n
	goto L
M:
	at = G
	goto N
aj:
	dK = *I(p.Add(a, v(u(l1))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 44, 4)))
	if aE == 0 {
		o = y
		goto e
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if b5 == 0 {
		o = y
		goto e
	}
	c = bR
	aF = aE
	e = b5
	aG = 0
ak:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch g&127 + -1 {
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
		goto ar
	case 7:
		goto as
	default:
	}
	t = Fn9626(m, f+144)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aQ = 0
	cb = Fn64572(m, ee, 65536, aQ, aQ)
	a = m.M
	if cb == aQ {
		goto at
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 8))) = 1
at:
	ef = *I(p.Add(a, u(t)))
	aR = 0
	cc = Fn64572(m, ef, 2, aR, aR)
	a = m.M
	if cc == aR {
		goto au
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8))) = 10740
au:
	eg = *I(p.Add(a, u(t)))
	aS = 0
	cd = Fn64572(m, eg, 128, aS, aS)
	a = m.M
	if cd == aS {
		goto av
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 8))) = 3360
av:
	V = 30
aw:
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+i(k[7]))), 0, 1))))
	if ce == 47 {
		goto j
	}
	if ce == 92 {
		goto j
	}
	aT = -1
	cf = V + aT
	if cf != aT {
		V = cf
		goto aw
	}
	aU = aT
ax:
	eh = *I(p.Add(a, u(t)))
	aV = 0
	aW = Fn64572(m, eh, 64, aV, aV)
	a = m.M
	if aW == aV {
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4))) = 29 - aU
	*I(p.Add(a, u(aW))) = aU + 511114
ay:
	ei = *I(p.Add(a, u(t)))
	aX = 0
	aY = Fn64572(m, ei, 256, aX, aX)
	a = m.M
	if aY == aX {
		goto az
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4))) = 17
	*I(p.Add(a, u(aY))) = 124779
az:
	ej = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(f))+4)) = q
	*I(p.Add(a, u(f))) = ej
	ek = Fn9627(m, t, 10740, f)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto aA
	}
	ep = Fn9629(m, t)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	o = -1
	goto e
d:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if b4 != 0 {
		l = b4
		au = au + 4
		goto O
	}
	goto aj
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4))) = 14956
	goto d
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4))) = 14955
	goto d
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4))) = 14953
	goto d
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4))) = 14952
	goto d
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4))) = 14954
	goto d
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4))) = 14953
	goto d
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = 14952
	goto d
Q:
	if bV&128 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = 14950
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = 14951
	goto d
i:
	b1 = S
	goto ab
ag:
	dH = i(m.ExcTag)
	fD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	dI = Fn9629(m, r)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(dH)
		m.ExcVals[0] = v(fD)
		m.ExcPending = 1
	}
	goto a
ad:
	aB = b2
	goto ae
aB:
	fy = Fn9629(m, w)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	o = -1
	goto e
aC:
	fw = Fn9629(m, x)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	o = -1
	goto e
aD:
	o = 0
	goto e
c:
	if h&2304 == 2048 {
		bv = c
		bw = aG
		goto f
	}
	W = *I(p.Add(a, v(u(e))+4))
	if W != 0 {
		goto aE
	}
	w = Fn9626(m, f+144)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aZ = 0
	cg = Fn64572(m, ev, 65536, aZ, aZ)
	a = m.M
	if cg == aZ {
		goto aF
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 8))) = 1
aF:
	ew = *I(p.Add(a, u(w)))
	a0 = 0
	ch = Fn64572(m, ew, 2, a0, a0)
	a = m.M
	if ch == a0 {
		goto aG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8))) = 10742
aG:
	ex = *I(p.Add(a, u(w)))
	a1 = 0
	ci = Fn64572(m, ex, 128, a1, a1)
	a = m.M
	if ci == a1 {
		goto aH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = 3369
aH:
	X = 30
aI:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+i(k[7]))), 0, 1))))
	if cj == 47 {
		goto k
	}
	if cj == 92 {
		goto k
	}
	a2 = -1
	ck = X + a2
	if ck != a2 {
		X = ck
		goto aI
	}
	a3 = a2
aJ:
	ey = *I(p.Add(a, u(w)))
	a4 = 0
	a5 = Fn64572(m, ey, 64, a4, a4)
	a = m.M
	if a5 == a4 {
		goto aK
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4))) = 29 - a3
	*I(p.Add(a, u(a5))) = a3 + 511114
aK:
	ez = *I(p.Add(a, u(w)))
	a6 = 0
	a7 = Fn64572(m, ez, 256, a6, a6)
	a = m.M
	if a7 == a6 {
		goto aL
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4))) = 17
	*I(p.Add(a, u(a7))) = 124779
aL:
	*I(p.Add(a, v(u(f))+16)) = q
	eA = Fn9627(m, w, 10742, f+16)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto aM
	}
	goto aB
l:
	*I(p.Add(a, v(u(e))+16)) = 14970
	h = g
	goto c
m:
	*I(p.Add(a, v(u(e))+16)) = 14969
	h = g
	goto c
aN:
	er = Fn9629(m, s)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *I(p.Add(a, u(e)))
	h = et
	goto c
as:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if eb != 0 {
		goto aO
	}
	*I(p.Add(a, v(u(e))+12)) = 14967
aO:
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if ec != 0 {
		h = g
		goto c
	}
	*I(p.Add(a, v(u(e))+16)) = 14968
	h = g
	goto c
ar:
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if d9 != 0 {
		goto aP
	}
	*I(p.Add(a, v(u(e))+12)) = 14966
aP:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if ea == 0 {
		goto m
	}
	h = g
	goto c
aq:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if d7 != 0 {
		goto aQ
	}
	*I(p.Add(a, v(u(e))+12)) = 14965
aQ:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if d8 == 0 {
		goto l
	}
	h = g
	goto c
ap:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if dT != 0 {
		goto aR
	}
	*I(p.Add(a, v(u(e))+12)) = 14963
aR:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if dU != 0 {
		h = g
		goto c
	}
	*I(p.Add(a, v(u(e))+16)) = 14964
	if g&33280 != 0 {
		h = g
		goto c
	}
	*I(p.Add(a, u(e))) = g | 512
	s = Fn9626(m, f+144)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aH = 0
	b6 = Fn64572(m, dW, 65536, aH, aH)
	a = m.M
	if b6 == aH {
		goto aS
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 8))) = 2
aS:
	dX = *I(p.Add(a, u(s)))
	aI = 0
	b7 = Fn64572(m, dX, 2, aI, aI)
	a = m.M
	if b7 == aI {
		goto aT
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 8))) = 10741
aT:
	dY = *I(p.Add(a, u(s)))
	aJ = 0
	b8 = Fn64572(m, dY, 128, aJ, aJ)
	a = m.M
	if b8 == aJ {
		goto aU
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8))) = 3342
aU:
	T = 30
aV:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+i(k[7]))), 0, 1))))
	if b9 == 47 {
		goto n
	}
	if b9 == 92 {
		goto n
	}
	aK = -1
	ca = T + aK
	if ca != aK {
		T = ca
		goto aV
	}
	aL = aK
aW:
	dZ = *I(p.Add(a, u(s)))
	aM = 0
	aN = Fn64572(m, dZ, 64, aM, aM)
	a = m.M
	if aN == aM {
		goto aX
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4))) = 29 - aL
	*I(p.Add(a, u(aN))) = aL + 511114
aX:
	d0 = *I(p.Add(a, u(s)))
	aO = 0
	aP = Fn64572(m, d0, 256, aO, aO)
	a = m.M
	if aP == aO {
		goto aY
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4))) = 17
	*I(p.Add(a, u(aP))) = 124779
aY:
	d1 = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(f))+84)) = q
	*I(p.Add(a, v(u(f))+80)) = d1
	d2 = Fn9627(m, s, 10741, f+80)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto aZ
	}
	goto aN
ao:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if dR != 0 {
		goto a0
	}
	*I(p.Add(a, v(u(e))+12)) = 14962
a0:
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if dS != 0 {
		h = g
		goto c
	}
	goto m
an:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if dP != 0 {
		goto a1
	}
	*I(p.Add(a, v(u(e))+12)) = 14961
a1:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if dQ != 0 {
		h = g
		goto c
	}
	goto l
am:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if dN != 0 {
		goto a2
	}
	*I(p.Add(a, v(u(e))+12)) = 14959
a2:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if dO != 0 {
		h = g
		goto c
	}
	*I(p.Add(a, v(u(e))+16)) = 14960
	h = g
	goto c
al:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if dL != 0 {
		goto a3
	}
	*I(p.Add(a, v(u(e))+12)) = 14957
a3:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if dM != 0 {
		h = g
		goto c
	}
	*I(p.Add(a, v(u(e))+16)) = 14958
	h = g
	goto c
n:
	aL = T
	goto aW
aZ:
	d4 = i(m.ExcTag)
	fE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	d5 = Fn9629(m, s)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(d4)
		m.ExcVals[0] = v(fE)
		m.ExcPending = 1
	}
	goto a
j:
	aU = V
	goto ax
aA:
	em = i(m.ExcTag)
	fF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	en = Fn9629(m, t)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	{
		m.ExcTag = u(em)
		m.ExcVals[0] = v(fF)
		m.ExcPending = 1
	}
	goto a
f:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	if cQ != 0 {
		c = bv
		aF = aF + 4
		e = cQ
		aG = bw
		goto ak
	}
	goto aD
aE:
	if h&256 != 0 {
		goto a4
	}
	eF = *I(p.Add(a, v(u(l0))+8))
	a8 = *I(p.Add(a, v(u(l0))+4))
	cl = Fn9478(m, W)
	a = m.M
	a9 = (at + 9 + cl) & -8
	if u(eF-a8) < u(a9) {
		goto a5
	}
	*I(p.Add(a, v(u(l0))+4)) = a8 + a9
	Y = a8
	cm = W
a6:
	cn = 0
	*I(p.Add(a, v(u(f))+56)) = cn
	*I(p.Add(a, v(u(f))+52)) = cm
	*I(p.Add(a, v(u(f))+48)) = 1409390
	eJ = m.G0
	ba = eJ - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 12, 4))) = f + 48
	if C == cn {
		cs = Y
		goto o
	}
	eK = *I(p.Add(a, v(u(ba))+12))
	Z = Y
	aa = C
	bb = eK
p:
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(co)
	if co == 0 {
		goto a7
	}
	cp = 1
	Z = Z + cp
	aa = aa + cp
	goto p
k:
	a3 = X
	goto aJ
aM:
	eC = i(m.ExcTag)
	fG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	eD = Fn9629(m, w)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	{
		m.ExcTag = u(eC)
		m.ExcVals[0] = v(fG)
		m.ExcPending = 1
	}
	goto a
q:
	ad = E
a8:
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if e2 != 95 {
		goto a9
	}
	e3 = 45
	*B(p.Add(a, u(ad))) = b(e3)
a9:
	cz = ad + 1
	if u(cz) <= u(E+bm) {
		ad = cz
		goto a8
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = e
	*I(p.Add(a, v(u(c))+4)) = 0
	e4 = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(c))+8)) = e4
	ae = *I(p.Add(a, u(e)))
	F = ae & 511
	if 256 < F {
		goto ba
	}
	switch F + -1 {
	case 0:
		goto bb
	case 1:
		goto bc
	case 2:
		goto bd
	case 3:
		goto be
	case 4:
		goto bf
	case 5:
		goto bg
	case 6:
		goto bh
	case 7:
		goto bi
	default:
	}
	switch F + -130 {
	case 0:
		goto bj
	case 1:
		goto bk
	case 2:
		goto bl
	default:
	}
b:
	cG = i(u(ae^-1)>>11) & 2
	*I(p.Add(a, v(u(c))+28)) = cG
	ff = *I(p.Add(a, u(e)))
	if ff&8192 != 0 {
		goto bm
	}
	cH = cG
bn:
	*I(p.Add(a, v(u(c))+28)) = cH
	fg = i(*B(p.Add(a, v(u(e))+1)))
	if fg&1 == 0 {
		goto bo
	}
	fh = *I(p.Add(a, base.MemoryEA(m, 0, 17709732, 4)))
	bo = fh + bn
bp:
	*I(p.Add(a, v(u(c))+12)) = bo
	*I(p.Add(a, v(u(c))+16)) = bo
	cI = 72
	base.MemoryCopy(m, c+cI, c, cI)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = -1
	fj = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, v(u(l0))+4))
	bq = (bm + 15) & -8
	if u(fj-bp) < u(bq) {
		goto bq
	}
	*I(p.Add(a, v(u(l0))+4)) = bp + bq
	br = bp
br:
	cJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = cJ
	*I(p.Add(a, v(u(c))+72)) = br
	*I(p.Add(a, v(u(f))+36)) = cJ
	*I(p.Add(a, v(u(f))+32)) = E
	fm = m.G0
	bs = fm - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bs)), 12, 4))) = f + 32
	fn = *I(p.Add(a, v(u(bs))+12))
	af = br
	ag = 1409227
	bt = fn
r:
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(cK)
	if cK == 0 {
		goto bs
	}
	cL = 1
	af = af + cL
	ag = ag + cL
	goto r
a4:
	ab = Fn26422(m, C, W, h)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if ab != 0 {
		goto bt
	}
	x = Fn9626(m, f+144)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bc = 0
	ct = Fn64572(m, eO, 65536, bc, bc)
	a = m.M
	if ct == bc {
		goto bu
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8))) = 1
bu:
	eP = *I(p.Add(a, u(x)))
	bd = 0
	cu = Fn64572(m, eP, 2, bd, bd)
	a = m.M
	if cu == bd {
		goto bv
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8))) = 10743
bv:
	eQ = *I(p.Add(a, u(x)))
	be = 0
	cv = Fn64572(m, eQ, 128, be, be)
	a = m.M
	if cv == be {
		goto bw
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 8))) = 3382
bw:
	ac = 30
bx:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+i(k[7]))), 0, 1))))
	if cw == 47 {
		goto s
	}
	if cw == 92 {
		goto s
	}
	bf = -1
	cx = ac + bf
	if cx != bf {
		ac = cx
		goto bx
	}
	bg = bf
by:
	eR = *I(p.Add(a, u(x)))
	bh = 0
	bi = Fn64572(m, eR, 64, bh, bh)
	a = m.M
	if bi == bh {
		goto bz
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4))) = 29 - bg
	*I(p.Add(a, u(bi))) = bg + 511114
bz:
	eS = *I(p.Add(a, u(x)))
	bj = 0
	bk = Fn64572(m, eS, 256, bj, bj)
	a = m.M
	if bk == bj {
		goto bA
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4))) = 17
	*I(p.Add(a, u(bk))) = 124779
bA:
	eT = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(f))+68)) = q
	*I(p.Add(a, v(u(f))+64)) = eT
	eU = Fn9627(m, x, 10743, f+64)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto bB
	}
	goto aC
a5:
	eG = Fn52150(m, l0, a9)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *I(p.Add(a, v(u(e))+4))
	Y = eG
	cm = eI
	goto a6
bC:
	E = Y
	bm = at + 1 + cl
	bn = aG
	goto q
o:
	eL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 1))) = b(eL)
	goto bC
bD:
	cs = Z
	goto o
a7:
	cq = bb + 4
	*I(p.Add(a, v(u(ba))+12)) = cq
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if cr != 0 {
		aa = cr
		bb = cq
		goto p
	}
	goto bD
bt:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = bl
	eZ = i(*B(p.Add(a, v(u(e))+1)))
	if eZ&8 != 0 {
		bv = c
		bw = bl
		goto f
	}
	cy = *I(p.Add(a, u(ab)))
	e0 = Fn52157(m, l0, ab+13, cy+1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	E = e0
	bm = cy
	bn = bl
	goto q
s:
	bg = ac
	goto by
bB:
	eW = i(m.ExcTag)
	fH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	eX = Fn9629(m, x)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	{
		m.ExcTag = u(eW)
		m.ExcVals[0] = v(fH)
		m.ExcPending = 1
	}
	goto a
bE:
	gC = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = gC
	if ae&32768 != 0 {
		goto bF
	}
	cF = 9
bG:
	*I(p.Add(a, v(u(c))+24)) = cF
	goto b
bH:
	*I(p.Add(a, v(u(c))+24)) = 2
	gB = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	*J(p.Add(a, v(u(c))+32)) = gB
	goto b
bI:
	*I(p.Add(a, v(u(c))+24)) = 13
	*I(p.Add(a, v(u(c))+60)) = 0
	*J(p.Add(a, v(u(c))+40)) = 0
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+20)) = cE
	gz = *J(p.Add(a, v(u(e))+24))
	*J(p.Add(a, v(u(c))+32)) = gz
	cU = -1
	gA = j(*U(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 4))))
	*J(p.Add(a, v(u(c))+48)) = cU<<(uint(gA)%64) ^ cU
	goto b
bJ:
	*I(p.Add(a, v(u(c))+24)) = 12
	*I(p.Add(a, v(u(c))+60)) = 0
	*J(p.Add(a, v(u(c))+40)) = 0
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = cD
	gy = j(*U(p.Add(a, v(u(e))+24)))
	*J(p.Add(a, v(u(c))+32)) = gy
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	*J(p.Add(a, v(u(c))+48)) = base.I64_extend_i32_u(fe + -1)
	goto b
bK:
	*I(p.Add(a, v(u(c))+24)) = 14
	gv = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(c))+32)) = gv
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, v(u(c))+40)) = gw
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+48)) = gx
	gE = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*I(p.Add(a, v(u(c))+60)) = base.I32_trunc_sat_f64_s(gE)
	goto b
bL:
	*I(p.Add(a, v(u(c))+24)) = 8
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(c))+32)) = gr
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, v(u(c))+40)) = gs
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+48)) = gt
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*U(p.Add(a, v(u(c))+60)) = u(gu)
	goto b
bM:
	*I(p.Add(a, v(u(c))+24)) = 7
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(c))+32)) = gm
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, v(u(c))+40)) = gn
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+48)) = gp
	gq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*U(p.Add(a, v(u(c))+60)) = u(gq)
	goto b
bN:
	*I(p.Add(a, v(u(c))+24)) = 6
	gj = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = gj
	gk = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))))
	*J(p.Add(a, v(u(c))+40)) = gk
	gl = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))))
	*J(p.Add(a, v(u(c))+48)) = gl
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+60)) = fd
	goto b
bO:
	*I(p.Add(a, v(u(c))+24)) = 5
	gg = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = gg
	gh = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))))
	*J(p.Add(a, v(u(c))+40)) = gh
	gi = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))))
	*J(p.Add(a, v(u(c))+48)) = gi
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+60)) = fc
	goto b
bP:
	*I(p.Add(a, v(u(c))+24)) = 4
	gd = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = gd
	ge = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))))
	*J(p.Add(a, v(u(c))+40)) = ge
	gf = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))))
	*J(p.Add(a, v(u(c))+48)) = gf
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+60)) = fb
	goto b
bQ:
	*I(p.Add(a, v(u(c))+24)) = 3
	ga = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = ga
	gb = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))))
	*J(p.Add(a, v(u(c))+40)) = gb
	gc = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))))
	*J(p.Add(a, v(u(c))+48)) = gc
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+60)) = fa
	goto b
bi:
	*I(p.Add(a, v(u(c))+24)) = 14
	f7 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(c))+32)) = f7
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, v(u(c))+40)) = f8
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+48)) = f9
	gD = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*I(p.Add(a, v(u(c))+60)) = base.I32_trunc_sat_f64_s(gD)
	goto b
bf:
	f6 = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = f6
	if ae&32768 != 0 {
		goto bR
	}
	cC = 9
bS:
	*I(p.Add(a, v(u(c))+24)) = cC
	goto b
bb:
	*I(p.Add(a, v(u(c))+24)) = 2
	f5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	*J(p.Add(a, v(u(c))+32)) = f5
	goto b
bh:
	*I(p.Add(a, v(u(c))+24)) = 13
	*I(p.Add(a, v(u(c))+60)) = 0
	*J(p.Add(a, v(u(c))+40)) = 0
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = cB
	f3 = *J(p.Add(a, v(u(e))+24))
	*J(p.Add(a, v(u(c))+32)) = f3
	cT = -1
	f4 = j(*U(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4))))
	*J(p.Add(a, v(u(c))+48)) = cT<<(uint(f4)%64) ^ cT
	goto b
bg:
	*I(p.Add(a, v(u(c))+24)) = 12
	*I(p.Add(a, v(u(c))+60)) = 0
	*J(p.Add(a, v(u(c))+40)) = 0
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	*I(p.Add(a, v(u(c))+20)) = cA
	f2 = j(*U(p.Add(a, v(u(e))+24)))
	*J(p.Add(a, v(u(c))+32)) = f2
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	*J(p.Add(a, v(u(c))+48)) = base.I64_extend_i32_u(e9 + -1)
	goto b
bl:
	*I(p.Add(a, v(u(c))+24)) = 8
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(c))+32)) = fY
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, v(u(c))+40)) = fZ
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+48)) = f0
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*U(p.Add(a, v(u(c))+60)) = u(f1)
	goto b
be:
	*I(p.Add(a, v(u(c))+24)) = 7
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(c))+32)) = fU
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, v(u(c))+40)) = fV
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+48)) = fW
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*U(p.Add(a, v(u(c))+60)) = u(fX)
	goto b
bk:
	*I(p.Add(a, v(u(c))+24)) = 6
	fR = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = fR
	fS = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))))
	*J(p.Add(a, v(u(c))+40)) = fS
	fT = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))))
	*J(p.Add(a, v(u(c))+48)) = fT
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+60)) = e8
	goto b
bd:
	*I(p.Add(a, v(u(c))+24)) = 5
	fO = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = fO
	fP = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))))
	*J(p.Add(a, v(u(c))+40)) = fP
	fQ = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))))
	*J(p.Add(a, v(u(c))+48)) = fQ
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+60)) = e7
	goto b
bj:
	*I(p.Add(a, v(u(c))+24)) = 4
	fL = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = fL
	fM = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))))
	*J(p.Add(a, v(u(c))+40)) = fM
	fN = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))))
	*J(p.Add(a, v(u(c))+48)) = fN
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+60)) = e6
	goto b
bc:
	*I(p.Add(a, v(u(c))+24)) = 3
	fI = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	*J(p.Add(a, v(u(c))+32)) = fI
	fJ = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))))
	*J(p.Add(a, v(u(c))+40)) = fJ
	fK = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))))
	*J(p.Add(a, v(u(c))+48)) = fK
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+60)) = e5
	goto b
ba:
	switch F + -257 {
	case 0:
		goto bH
	case 1:
		goto bQ
	case 2:
		goto bO
	case 3:
		goto bM
	case 4:
		goto bE
	case 5:
		goto bJ
	case 6:
		goto bI
	case 7:
		goto bK
	default:
	}
	switch F + -386 {
	case 0:
		goto bP
	case 1:
		goto bN
	case 2:
		goto bL
	default:
		goto b
	}
bR:
	cC = 10
	goto bS
bF:
	cF = 10
	goto bG
bm:
	cH = 1
	goto bn
bo:
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	bo = fi
	goto bp
bq:
	fk = Fn52150(m, l0, bq)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	br = fk
	goto br
bT:
	fp = *I(p.Add(a, v(u(l0))+8))
	bu = *I(p.Add(a, v(u(l0))+4))
	if u(fp-bu) < 520 {
		goto bU
	}
	*I(p.Add(a, v(u(l0))+4)) = bu + 520
	ah = bu
bV:
	*I(p.Add(a, v(u(c))+56)) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = ah
	base.MemoryFill(m, ah, i(0), i(516))
	fs = *I(p.Add(a, v(u(c))+56))
	cO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(fs)), 0, 1))) = b(cO)
	ft = *I(p.Add(a, v(u(c))+128))
	*B(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 1))) = b(cO)
	fu = *I(p.Add(a, v(u(c))+128))
	cP = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(fu)), 512, 4))) = cP
	fv = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(fv)), 512, 4))) = cP
	bv = c + 144
	bw = bn
	goto f
bW:
	fo = 0
	*B(p.Add(a, u(af))) = b(fo)
	goto bT
bs:
	cM = bt + 4
	*I(p.Add(a, v(u(bs))+12)) = cM
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	if cN != 0 {
		ag = cN
		bt = cM
		goto r
	}
	goto bW
bU:
	fq = Fn52150(m, l0, 520)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ah = fq
	goto bV
}
func Fn45415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b4, c, b5, b6, b7, b8, aY, b9, ca, cb, cc, cd, ce, aZ, cf i
	var cg, ch, a0, ci, cj, a1, ck, cl, cm, cn, co, cp, a2, cq, cr, cs i
	var ct, cu, cv, e, cw, cx, R, a3, cy, T, a4, l, a5, V, cz, cA i
	var cB, a6, w, cC, W, X, cD, cE, Y, a7, G, a8, Z, a9, aa, cF i
	var ab, ac, cG, ad, ae, cH, cI, cJ, cK, cL, cM, H, ba, cN, bb, cO i
	var cP, cQ, cR, cS, cT, cU, d, cV, cW, cX, C, cY, cZ, c0, c1, c2 i
	var r, bc, bd, K, c3, c4, be, c5, af, bf, c6, c7, ag, c8, c9, bg i
	var da, db, bh, bi, dc, dd, de, df, dg, dh, ah, di, dj, dk, dl, dm i
	var dn, do, dp, dq, dr, ds, dt, f, du, dv, ai, bj, dw, aj, bk, n i
	var bl, ak, dx, dy, dz, bm, x, dA, al, am, dB, dC, an, bn, L, bo i
	var ao, bp, ap, dD, aq, ar, dE, as, at, bq, dF, dG, dH, dI, dJ, dK i
	var dL, dM, N, D, O, E, au, dN, dO, dP, dQ, br, dR, dS, dT, dU i
	var dV, dW, dX, bs, dY, dZ, d0, d1, d2, d3, bt, d4, bu, d5, av, aw i
	var d6, d7, g, d8, d9, ax, bv, ea, ay, bw, o, bx, az, eb, ec, ed i
	var by, y, ee, aA, aB, ef, eg, aC, bz, P, bA, aD, bB, aE, eh, aF i
	var aG, ei, aH, aI, ej, ek, el, em, en, bC, s, eo, ep, eq, er, es i
	var et, eu, ev, ew, bD, ex, z, aJ, ey, ez, eA, F, eB, t, eC, bE i
	var eD, eE, eF, eG, eH, bF, eI, bG, eJ, bH, bI, eK, eL, h, eM, eN i
	var aK, bJ, eO, aL, bK, q, bL, aM, eP, eQ, eR, bM, A, eS, aN, aO i
	var eT, eU, aP, bN, Q, bO, aQ, bP, aR, eV, aS, aT, eW, aU, aV, eX i
	var eY, eZ, e0, e1, e2, e3, aW, aX, e4, bQ, bR, bS, bT, bU, e5, e6 i
	var e7, e8, e9, bV, bW, bX, bY, bZ, b0, fa i
	var b1, fb, b2, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cb, cm, cH, cK, cP, de, dF, dI, dK, dP, dS, ej, em, eK, eX, e0
	_, _, _ = e2, e6, e8
	b3 = 0
	b1 = 0
	b4 = m.G0
	c = b4 - 976
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, 0, 18381700, 18381704))) = 15
	*J(p.Add(a, base.MemoryEA32(m, 0, 18381712, 18381720))) = b1
	b5 = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[9])) = b5
	b6 = *I(p.Add(a, k[10]))
	*I(p.Add(a, k[11])) = b6
	*I(p.Add(a, base.MemoryEA32(m, u(c), 88, 92))) = b3
	*J(p.Add(a, v(u(c))+80)) = b1
	*I(p.Add(a, v(u(c))+68)) = 3
	Fn45657(m, 18381720)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	aY = 33
	*I(p.Add(a, base.MemoryEA32(m, 0, 18381740, 18381744))) = aY
	*I(p.Add(a, base.MemoryEA32(m, 0, 18381756, 18381760))) = 11017236
	*I(p.Add(a, k[12])) = 1
	b9 = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[13])) = b9
	ca = *I(p.Add(a, k[14]))
	*I(p.Add(a, k[15])) = ca
	cb = Fn52159(m, 18381760, b8, aY)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = 0
	ce = *I(p.Add(a, base.MemoryEA32(m, 0, 18381764, 18381768)))
	aZ = i(u(ce+31)>>3) & 536870908
	if aZ == cd {
		goto C
	}
	cf = 0
	cg = *I(p.Add(a, k[16]))
	base.MemoryFill(m, cg, cf, aZ)
C:
	ch = 0
	a0 = *I(p.Add(a, k[16]))
	ci = i(*B(p.Add(a, base.MemoryEA32(m, u(a0), 3, 4))))
	cj = ci | 64
	*B(p.Add(a, v(u(a0))+3)) = b(cj)
	a1 = 13
	*I(p.Add(a, base.MemoryEA32(m, 0, 18381780, 18381784))) = a1
	*I(p.Add(a, base.MemoryEA32(m, 0, 18381796, 18381800))) = 11017824
	*I(p.Add(a, k[17])) = 2
	ck = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[18])) = ck
	cl = *I(p.Add(a, k[19]))
	*I(p.Add(a, k[20])) = cl
	cm = Fn52159(m, 18381800, ch, a1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = 0
	cp = *I(p.Add(a, base.MemoryEA32(m, 0, 18381804, 18381808)))
	a2 = i(u(cp+31)>>3) & 536870908
	if a2 == co {
		goto D
	}
	cq = 0
	cr = *I(p.Add(a, k[21]))
	base.MemoryFill(m, cr, cq, a2)
D:
	cs = Fn45413(m, c+72, c+68, 18381736)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto E
	}
	cu = Fn45413(m, c+56, c+52, 18381696)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto F
	}
E:
	e = Fn9626(m, c+144)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	R = 0
	a3 = Fn64572(m, cx, 65536, R, R)
	a = m.M
	if a3 == R {
		goto G
	}
	*J(p.Add(a, base.MemoryEA32(m, u(a3), 0, 8))) = 1
G:
	cy = *I(p.Add(a, u(e)))
	T = 0
	a4 = Fn64572(m, cy, 2, T, T)
	a = m.M
	if a4 == T {
		goto H
	}
	*J(p.Add(a, base.MemoryEA32(m, u(a4), 0, 8))) = 10423
H:
	l = 36
I:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[22]))), 0, 1))))
	if a5 == 47 {
		goto i
	}
	if a5 == 92 {
		goto i
	}
	l = l + -1
	goto I
j:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 144, 148))) = c + 80
	bW = c + 144
	bX = *I(p.Add(a, base.MemoryEA32(m, u(bW), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA32(m, u(bX), 0, 4)))
	if bY == 0 {
		goto J
	}
	Fn14958(m, bX, bY)
	a = m.M
	bZ = *I(p.Add(a, u(bW)))
	b0 = *I(p.Add(a, base.MemoryEA32(m, u(bZ), 0, 4)))
	fa = *I(p.Add(a, base.MemoryEA32(m, u(bZ), 8, 12)))
	Fn9018(m, b0, fa-b0)
	a = m.M
J:
	m.G0 = c + 976
	return bV & 1
k:
	bV = 1
	goto j
K:
	e8 = Fn9629(m, e)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto c
	}
	goto k
L:
	e6 = Fn9629(m, g)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto c
	}
	goto k
a:
	e4 = i(m.ExcTag)
	fo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 912, 916))) = c + 80
	bQ = c + 912
	bR = *I(p.Add(a, base.MemoryEA32(m, u(bQ), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA32(m, u(bR), 0, 4)))
	if bS == 0 {
		goto M
	}
	Fn14958(m, bR, bS)
	a = m.M
	bT = *I(p.Add(a, u(bQ)))
	bU = *I(p.Add(a, base.MemoryEA32(m, u(bT), 0, 4)))
	e5 = *I(p.Add(a, base.MemoryEA32(m, u(bT), 8, 12)))
	Fn9018(m, bU, e5-bU)
	a = m.M
M:
	{
		m.ExcTag = u(e4)
		m.ExcVals[0] = v(fo)
		m.ExcPending = 1
	}
c:
	return 0
F:
	cM = *I(p.Add(a, v(u(c))+68))
	if cM != 1 {
		goto l
	}
	H = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 972, 976))) = H
	b2 = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+920), 0, 8))) = b2
	*I(p.Add(a, base.MemoryEA32(m, u(c+928), 0, 4))) = H
	*J(p.Add(a, v(u(c))+912)) = b2
	*I(p.Add(a, v(u(c))+956)) = H
	*B(p.Add(a, v(u(c))+140)) = b(H)
	ba = 766
	*I(p.Add(a, v(u(c))+136)) = ba
	cN = *I(p.Add(a, k[23]))
	*I(p.Add(a, v(u(c))+132)) = cN
	*I(p.Add(a, v(u(c))+128)) = ba
	*I(p.Add(a, v(u(c))+124)) = c + 144
	bb = Fn9012(m, 84)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	cP = 0
	cQ = *I(p.Add(a, k[24]))
	cR = *I(p.Add(a, k[13]))
	cS = *I(p.Add(a, k[15]))
	cT = *I(p.Add(a, k[12]))
	cU = *I(p.Add(a, k[25]))
	d = Fn45451(m, bb, cQ, cR, cS, cT, cU, 18381760)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto N
	}
	cX = *I(p.Add(a, base.MemoryEA32(m, u(d), 76, 80)))
	C = Fn45500(m, cX)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	fd = *J(p.Add(a, v(u(d))+48))
	*J(p.Add(a, v(u(c))+116)) = fd
	fe = *J(p.Add(a, v(u(d))+56))
	*J(p.Add(a, v(u(c))+108)) = fe
	ff = j(*U(p.Add(a, base.MemoryEA32(m, u(C), 1432, 1436))))
	cZ = *I(p.Add(a, v(u(d))+76))
	c0 = *I(p.Add(a, v(u(d))+8))
	fg = *J(p.Add(a, v(u(c))+116))
	*J(p.Add(a, v(u(c))+40)) = fg
	fh = *J(p.Add(a, v(u(c))+108))
	*J(p.Add(a, v(u(c))+32)) = fh
	c1 = Fn45044(m, cZ, C, c+40, c+32, c0, 2, c+972, c+912)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(c))+972))
	if c1 == 0 {
		goto O
	}
	bc = 0
	N = r
	D = bc
	O = bc
m:
	E = *I(p.Add(a, base.MemoryEA32(m, u(N), 4, 8)))
	au = 0
	*I(p.Add(a, base.MemoryEA32(m, u(E), 288, 292))) = au
	*I(p.Add(a, v(u(E))+260)) = au
	*I(p.Add(a, v(u(E))+220)) = au
	dN = *I(p.Add(a, u(E)))
	dO = *I(p.Add(a, base.MemoryEA32(m, u(dN), 480, 484)))
	dP = m.T0[dO].(func(*base.Module, i) i)(m, E)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	br = *I(p.Add(a, v(u(d))+76))
	dR = i(*B(p.Add(a, base.MemoryEA32(m, u(br), 8, 9))))
	dS = Fn45046(m, br, C, N, c+912, base.B2i32(D != 0), dR)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA32(m, u(C), 1432, 1440))) = ff
	dU = *I(p.Add(a, v(u(d))+76))
	Fn45501(m, dU, C)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	d1 = *I(p.Add(a, u(d)))
	d2 = *I(p.Add(a, base.MemoryEA32(m, u(d1), 4, 8)))
	m.T0[d2].(func(*base.Module, i))(m, d)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto c
	}
	bt = base.B2i32(D != 137) & base.B2i32(D != 0)
	d4 = i(*B(p.Add(a, v(u(c))+140)))
	if d4 != 1 {
		av = bt
		aw = O
		goto n
	}
	bu = 0
	*I(p.Add(a, v(u(c))+136)) = bu
	*B(p.Add(a, v(u(c))+140)) = b(bu)
	d5 = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, d5)
	a = m.M
	av = bt
	aw = O
n:
	d6 = *I(p.Add(a, v(u(c))+916))
	if -1 < d6 {
		goto P
	}
	d7 = *I(p.Add(a, v(u(c))+920))
	Fn9058(m, d7)
	a = m.M
P:
	if av == 0 {
		goto Q
	}
	g = Fn9626(m, c+144)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	ax = 0
	bv = Fn64572(m, d9, 65536, ax, ax)
	a = m.M
	if bv == ax {
		goto R
	}
	*J(p.Add(a, base.MemoryEA32(m, u(bv), 0, 8))) = 1
R:
	ea = *I(p.Add(a, u(g)))
	ay = 0
	bw = Fn64572(m, ea, 2, ay, ay)
	a = m.M
	if bw == ay {
		goto S
	}
	*J(p.Add(a, base.MemoryEA32(m, u(bw), 0, 8))) = 10424
S:
	o = 36
T:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[22]))), 0, 1))))
	if bx == 47 {
		goto o
	}
	if bx == 92 {
		goto o
	}
	o = o + -1
	goto T
i:
	V = 0
	if l == 30 {
		goto U
	}
	if l != 16 {
		w = V
		goto d
	}
U:
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[26]))), 0, 1))))
	if cz != 112 {
		w = V
		goto d
	}
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[27]))), 0, 1))))
	if cA != 108 {
		w = V
		goto d
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[28]))), 0, 1))))
	if cB == 95 {
		goto V
	}
	a6 = 0
W:
	w = a6
d:
	if w == 0 {
		goto p
	}
	cC = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, cC, 512, W, W)
	a = m.M
	if X == W {
		goto p
	}
	*I(p.Add(a, base.MemoryEA32(m, u(X), 0, 4))) = w
	cD = Fn9478(m, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(X), 4, 8))) = cD
p:
	cE = *I(p.Add(a, u(e)))
	Y = 0
	a7 = Fn64572(m, cE, 128, Y, Y)
	a = m.M
	if a7 == Y {
		goto X
	}
	*J(p.Add(a, base.MemoryEA32(m, u(a7), 0, 8))) = 612
X:
	G = 36
Y:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[22]))), 0, 1))))
	if a8 == 47 {
		goto q
	}
	if a8 == 92 {
		goto q
	}
	Z = -1
	a9 = G + Z
	if a9 != Z {
		G = a9
		goto Y
	}
	aa = Z
Z:
	cF = *I(p.Add(a, u(e)))
	ab = 0
	ac = Fn64572(m, cF, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ac), 4, 8))) = 35 - aa
	*I(p.Add(a, u(ac))) = aa + 503060
aa:
	cG = *I(p.Add(a, u(e)))
	ad = 0
	ae = Fn64572(m, cG, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ae), 4, 8))) = 25
	*I(p.Add(a, u(ae))) = 114064
ab:
	*I(p.Add(a, u(c))) = 161667
	cH = Fn9627(m, e, 10423, c)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto ac
	}
	goto K
V:
	a6 = 305676
	goto W
ac:
	cJ = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cK = Fn9629(m, e)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	{
		m.ExcTag = u(cJ)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	goto a
q:
	aa = G
	goto Z
r:
	ex = *I(p.Add(a, v(u(c))+80))
	z = ex
	aJ = 0
ad:
	ey = *I(p.Add(a, v(u(c))+84))
	if z == ey {
		bV = aJ
		goto j
	}
	ez = *I(p.Add(a, base.MemoryEA32(m, u(z), 0, 4)))
	eA = i(*S(p.Add(a, base.MemoryEA32(m, u(z), 11, 12))))
	if eA < 0 {
		goto ae
	}
	F = z
af:
	eB = i(*B(p.Add(a, base.MemoryEA32(m, u(F), 0, 1))))
	t = Fn45416(m, l0, l1, F, l3)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if t == 0 {
		goto s
	}
	bE = 0
	if bD|base.B2i32(eB&255 != bE) == bE {
		goto s
	}
	eD = *I(p.Add(a, v(u(c))+84))
	eE = *I(p.Add(a, v(u(c))+80))
	eF = Fn45800(m, t, base.B2i32(eD-eE == 12), l2, 0, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto t
	}
ag:
	h = Fn9626(m, c+144)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *I(p.Add(a, base.MemoryEA32(m, u(h), 0, 4)))
	aK = 0
	bJ = Fn64572(m, eN, 65536, aK, aK)
	a = m.M
	if bJ == aK {
		goto ah
	}
	*J(p.Add(a, base.MemoryEA32(m, u(bJ), 0, 8))) = 1
ah:
	eO = *I(p.Add(a, u(h)))
	aL = 0
	bK = Fn64572(m, eO, 2, aL, aL)
	a = m.M
	if bK == aL {
		goto ai
	}
	*J(p.Add(a, base.MemoryEA32(m, u(bK), 0, 8))) = 10426
ai:
	q = 36
aj:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[22]))), 0, 1))))
	if bL == 47 {
		goto u
	}
	if bL == 92 {
		goto u
	}
	q = q + -1
	goto aj
l:
	s = Fn9646(m, c+144, 9359917)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn15182(m, c+80, s)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto ak
	}
	eu = i(*S(p.Add(a, base.MemoryEA32(m, u(s), 11, 12))))
	if -1 < eu {
		goto al
	}
	ev = *I(p.Add(a, u(s)))
	ew = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, ev, ew&2147483647)
	a = m.M
al:
	bD = 0
	goto r
b:
	dW = i(m.ExcTag)
	fk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dX = i(*B(p.Add(a, base.MemoryEA32(m, u(c), 140, 141))))
	if dX != 1 {
		goto am
	}
	bs = 0
	*I(p.Add(a, v(u(c))+136)) = bs
	*B(p.Add(a, v(u(c))+140)) = b(bs)
	dY = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, dY)
	a = m.M
am:
	dZ = *I(p.Add(a, base.MemoryEA32(m, u(c), 916, 920)))
	if -1 < dZ {
		goto an
	}
	d0 = *I(p.Add(a, base.MemoryEA32(m, u(c), 920, 924)))
	Fn9058(m, d0)
	a = m.M
an:
	{
		m.ExcTag = u(dW)
		m.ExcVals[0] = v(fk)
		m.ExcPending = 1
	}
	goto a
N:
	cW = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, bb, 84)
	a = m.M
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	goto b
O:
	bd = 1
	K = *I(p.Add(a, base.MemoryEA32(m, u(r), 4, 8)))
	c3 = *I(p.Add(a, base.MemoryEA32(m, u(K), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA32(m, u(c3), 476, 480)))
	be = m.T0[c4].(func(*base.Module, i, i) i)(m, K, bd)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	af = 0
	*I(p.Add(a, base.MemoryEA32(m, u(K), 260, 264))) = af
	if be != 0 {
		goto ao
	}
	bf = 2
ap:
	*I(p.Add(a, base.MemoryEA32(m, u(K), 288, 292))) = bf
	if be != 0 {
		av = bd
		aw = af
		goto n
	}
	c6 = Fn45456(m, d, r)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	if c6 != 0 {
		goto aq
	}
	ag = 0
ar:
	c8 = *I(p.Add(a, v(u(r))+4))
	c9 = *I(p.Add(a, base.MemoryEA32(m, u(r), 56, 60)))
	bg = Fn14704(m, c8, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	if bg != 0 {
		N = r
		D = bg
		O = ag
		goto m
	}
	db = *I(p.Add(a, v(u(r))+48))
	bh = *I(p.Add(a, base.MemoryEA32(m, u(db+92), 0, 4)))
	bi = c + 124
	dc = *I(p.Add(a, base.MemoryEA32(m, u(bh), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA32(m, u(dc), 76, 80)))
	de = m.T0[dd].(func(*base.Module, i, i, i) i)(m, bh, bi, bi)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	dg = Fn11009(m, c+124)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	ah = Fn9646(m, c+92, dg)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	Fn25868(m, c+80, ah)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto as
	}
	do = i(*S(p.Add(a, v(u(c))+103)))
	if -1 < do {
		goto at
	}
	dp = *I(p.Add(a, base.MemoryEA32(m, u(ah), 0, 4)))
	dq = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, dp, dq&2147483647)
	a = m.M
at:
	dr = Fn11009(m, c+124)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	dt = i(*B(p.Add(a, base.MemoryEA32(m, u(dr), 0, 1))))
	ag = base.B2i32(dt == 0) | ag
	goto ar
ao:
	bf = af
	goto ap
aq:
	f = Fn9626(m, c+92)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	dv = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	ai = 0
	bj = Fn64572(m, dv, 65536, ai, ai)
	a = m.M
	if bj == ai {
		goto au
	}
	*J(p.Add(a, base.MemoryEA32(m, u(bj), 0, 8))) = 1
au:
	dw = *I(p.Add(a, u(f)))
	aj = 0
	bk = Fn64572(m, dw, 2, aj, aj)
	a = m.M
	if bk == aj {
		goto av
	}
	*J(p.Add(a, base.MemoryEA32(m, u(bk), 0, 8))) = 10428
av:
	n = 36
aw:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[22]))), 0, 1))))
	if bl == 47 {
		goto v
	}
	if bl == 92 {
		goto v
	}
	n = n + -1
	goto aw
as:
	dk = i(m.ExcTag)
	fi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dl = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 103, 104))))
	if -1 < dl {
		goto ax
	}
	dm = *I(p.Add(a, base.MemoryEA32(m, u(ah), 0, 4)))
	dn = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, dm, dn&2147483647)
	a = m.M
ax:
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(fi)
		m.ExcPending = 1
	}
	goto b
v:
	ak = 0
	if n == 30 {
		goto ay
	}
	if n != 16 {
		x = ak
		goto e
	}
ay:
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[26]))), 0, 1))))
	if dx != 112 {
		x = ak
		goto e
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[27]))), 0, 1))))
	if dy != 108 {
		x = ak
		goto e
	}
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[28]))), 0, 1))))
	if dz == 95 {
		goto az
	}
	bm = 0
aA:
	x = bm
e:
	if x == 0 {
		goto w
	}
	dA = *I(p.Add(a, u(f)))
	al = 0
	am = Fn64572(m, dA, 512, al, al)
	a = m.M
	if am == al {
		goto w
	}
	*I(p.Add(a, base.MemoryEA32(m, u(am), 0, 4))) = x
	dB = Fn9478(m, x)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(am), 4, 8))) = dB
w:
	dC = *I(p.Add(a, u(f)))
	an = 0
	bn = Fn64572(m, dC, 128, an, an)
	a = m.M
	if bn == an {
		goto aB
	}
	*J(p.Add(a, base.MemoryEA32(m, u(bn), 0, 8))) = 842
aB:
	L = 36
aC:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+i(k[22]))), 0, 1))))
	if bo == 47 {
		goto x
	}
	if bo == 92 {
		goto x
	}
	ao = -1
	bp = L + ao
	if bp != ao {
		L = bp
		goto aC
	}
	ap = ao
aD:
	dD = *I(p.Add(a, u(f)))
	aq = 0
	ar = Fn64572(m, dD, 64, aq, aq)
	a = m.M
	if ar == aq {
		goto aE
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ar), 4, 8))) = 35 - ap
	*I(p.Add(a, u(ar))) = ap + 503060
aE:
	dE = *I(p.Add(a, u(f)))
	as = 0
	at = Fn64572(m, dE, 256, as, as)
	a = m.M
	if at == as {
		goto aF
	}
	*I(p.Add(a, base.MemoryEA32(m, u(at), 4, 8))) = 29
	*I(p.Add(a, u(at))) = 414358
aF:
	bq = 0
	dF = Fn9627(m, f, 10428, bq)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto aG
	}
	dK = Fn9629(m, f)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	dM = *I(p.Add(a, v(u(c))+972))
	N = dM
	D = -1
	O = bq
	goto m
az:
	bm = 305676
	goto aA
aG:
	dH = i(m.ExcTag)
	fj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dI = Fn9629(m, f)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	{
		m.ExcTag = u(dH)
		m.ExcVals[0] = v(fj)
		m.ExcPending = 1
	}
	goto b
x:
	ap = L
	goto aD
Q:
	bC = 1
	if aw&bC != 0 {
		bD = bC
		goto r
	}
	goto l
o:
	az = 0
	if o == 30 {
		goto aH
	}
	if o != 16 {
		y = az
		goto f
	}
aH:
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[26]))), 0, 1))))
	if eb != 112 {
		y = az
		goto f
	}
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[27]))), 0, 1))))
	if ec != 108 {
		y = az
		goto f
	}
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[28]))), 0, 1))))
	if ed == 95 {
		goto aI
	}
	by = 0
aJ:
	y = by
f:
	if y == 0 {
		goto y
	}
	ee = *I(p.Add(a, u(g)))
	aA = 0
	aB = Fn64572(m, ee, 512, aA, aA)
	a = m.M
	if aB == aA {
		goto y
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aB), 0, 4))) = y
	ef = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(aB), 4, 8))) = ef
y:
	eg = *I(p.Add(a, u(g)))
	aC = 0
	bz = Fn64572(m, eg, 128, aC, aC)
	a = m.M
	if bz == aC {
		goto aK
	}
	*J(p.Add(a, base.MemoryEA32(m, u(bz), 0, 8))) = 622
aK:
	P = 36
aL:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+i(k[22]))), 0, 1))))
	if bA == 47 {
		goto z
	}
	if bA == 92 {
		goto z
	}
	aD = -1
	bB = P + aD
	if bB != aD {
		P = bB
		goto aL
	}
	aE = aD
aM:
	eh = *I(p.Add(a, u(g)))
	aF = 0
	aG = Fn64572(m, eh, 64, aF, aF)
	a = m.M
	if aG == aF {
		goto aN
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aG), 4, 8))) = 35 - aE
	*I(p.Add(a, u(aG))) = aE + 503060
aN:
	ei = *I(p.Add(a, u(g)))
	aH = 0
	aI = Fn64572(m, ei, 256, aH, aH)
	a = m.M
	if aI == aH {
		goto aO
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aI), 4, 8))) = 25
	*I(p.Add(a, u(aI))) = 114064
aO:
	ej = Fn9627(m, g, 10424, 0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto aP
	}
	goto L
aI:
	by = 305676
	goto aJ
aP:
	el = i(m.ExcTag)
	fl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	em = Fn9629(m, g)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	{
		m.ExcTag = u(el)
		m.ExcVals[0] = v(fl)
		m.ExcPending = 1
	}
	goto a
z:
	aE = P
	goto aM
ak:
	eq = i(m.ExcTag)
	fm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	er = i(*S(p.Add(a, base.MemoryEA32(m, u(s), 11, 12))))
	if -1 < er {
		goto aQ
	}
	es = *I(p.Add(a, u(s)))
	et = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, es, et&2147483647)
	a = m.M
aQ:
	{
		m.ExcTag = u(eq)
		m.ExcVals[0] = v(fm)
		m.ExcPending = 1
	}
	goto a
ae:
	F = ez
	goto af
g:
	z = z + 12
	aJ = aW | aX
	goto ad
t:
	eH = *I(p.Add(a, base.MemoryEA32(m, u(t), 7988, 7992)))
	bF = Fn45414(m, eH, F)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bG = 0
	eJ = i(*B(p.Add(a, base.MemoryEA32(m, u(t), 10272, 10273))))
	if eJ != 1 {
		aW = bG
		aX = bF
		goto g
	}
	bH = 1
	*B(p.Add(a, base.MemoryEA32(m, u(t), 10273, 10274))) = b(bH)
	bI = *I(p.Add(a, v(u(t))+v(k[29])))
	*B(p.Add(a, base.MemoryEA32(m, u(bI), 6936, 6937))) = b(bH)
	eK = Fn45410(m, bI)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	aW = bG
	aX = bF
	goto g
s:
	if t == 0 {
		goto ag
	}
	goto t
u:
	aM = 0
	if q == 30 {
		goto aR
	}
	if q != 16 {
		A = aM
		goto h
	}
aR:
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[26]))), 0, 1))))
	if eP != 112 {
		A = aM
		goto h
	}
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[27]))), 0, 1))))
	if eQ != 108 {
		A = aM
		goto h
	}
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[28]))), 0, 1))))
	if eR == 95 {
		goto aS
	}
	bM = 0
aT:
	A = bM
h:
	if A == 0 {
		goto A
	}
	eS = *I(p.Add(a, u(h)))
	aN = 0
	aO = Fn64572(m, eS, 512, aN, aN)
	a = m.M
	if aO == aN {
		goto A
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aO), 0, 4))) = A
	eT = Fn9478(m, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(aO), 4, 8))) = eT
A:
	eU = *I(p.Add(a, u(h)))
	aP = 0
	bN = Fn64572(m, eU, 128, aP, aP)
	a = m.M
	if bN == aP {
		goto aU
	}
	*J(p.Add(a, base.MemoryEA32(m, u(bN), 0, 8))) = 668
aU:
	Q = 36
aV:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[22]))), 0, 1))))
	if bO == 47 {
		goto B
	}
	if bO == 92 {
		goto B
	}
	aQ = -1
	bP = Q + aQ
	if bP != aQ {
		Q = bP
		goto aV
	}
	aR = aQ
aW:
	eV = *I(p.Add(a, u(h)))
	aS = 0
	aT = Fn64572(m, eV, 64, aS, aS)
	a = m.M
	if aT == aS {
		goto aX
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aT), 4, 8))) = 35 - aR
	*I(p.Add(a, u(aT))) = aR + 503060
aX:
	eW = *I(p.Add(a, u(h)))
	aU = 0
	aV = Fn64572(m, eW, 256, aU, aU)
	a = m.M
	if aV == aU {
		goto aY
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aV), 4, 8))) = 25
	*I(p.Add(a, u(aV))) = 114064
aY:
	*I(p.Add(a, v(u(c))+16)) = F
	eX = Fn9627(m, h, 10426, c+16)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto aZ
	}
	e2 = Fn9629(m, h)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aW = 1
	aX = aJ
	goto g
aS:
	bM = 305676
	goto aT
aZ:
	eZ = i(m.ExcTag)
	fn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e0 = Fn9629(m, h)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(eZ)
		m.ExcVals[0] = v(fn)
		m.ExcPending = 1
	}
	goto a
B:
	aR = Q
	goto aW
}
func Fn46047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46295(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46295(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46296(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46296(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46047(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46297(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46297(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46298(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46298(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46053(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46299(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46299(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46300(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46300(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46065(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46301(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46301(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46302(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46302(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46070(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46303(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46303(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46304(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46304(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46075(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46305(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46305(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46306(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46306(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46080(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46307(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46307(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46308(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46308(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46085(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46309(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46309(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46310(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46310(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46112(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46311(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46311(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46312(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46312(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46117(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, s, K, k, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, l, cn, co, cp, aX, cq, cr, cs, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, cB, cC, cD, cE, cF, aY, L, t, cG, ad, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, cU, cV, cW, cX, a0 i
	var cY, cZ, c0, c1, c2, ae, a1, af, ag, N, ah, ai, aj, c3, c4, c5 i
	var c6, c7, a2, O, a3, c8, a4, a5, c9, da, db, dc, a6, a7, a8, ak i
	var al, P, am, an, ao, dd, de, df, dg, dh, a9, w, di, dj, dk, dl i
	var dm, ba, bb, ap, x, aq, ar, bc, bd, as, B, be, dn, do, dp, bf i
	var dq, bg, bh, bi, at, dr, ds, dt, du, dv, bj, au, av, Q, aw, bk i
	var ax, dw, bl, bm, ay, bn, C, bo, dx, dy, dz, bp, dA, bq, br, bs i
	var az, dB, dC, dD, dE, bt, D, bu, aA, aB, bv, bw, bx, by, bz, aC i
	var bA, dF, bB, dG, dH, bC, dI, bD, bE, aD, g, dJ, R, dK, bF, bG i
	var bH, bI, dL, dM, dN, dO, dP, bJ, aE, aF, S, aG, bK, aH, dQ, bL i
	var bM, dR, dS, dT, dU, bN, f, c, bO, dV, dW, dX, dY, dZ, d0, d1 i
	var bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aI, ec, ed, ee, ef i
	var eg, eh, ei, ej, e, ek, el, em, en, eo, n, ep, eq, er, bQ, es i
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aJ, eC, eD, eE, eF, eG, eH i
	var eI, eJ, eK, eL, eM, eN, eO, o, eP, eQ, eR, bR, eS, eT, eU, eV i
	var eW, eX, eY, eZ, e0, e1, aK, e2, e3, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, fd, fe, ff, fg, fh, bS, fi, bT, bU, fj, fk, fl, fm, bV i
	var bW, aL, fn, fo, fp, fq, fr, fs, ft, bX, bY, y, fu, fv, fw, fx i
	var fy, fz, fA, fB, bZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aM i
	var fM, fN, fO, fP, fQ, fR, fS, fT, E, b0, b1, fU, fV, fW, fX, q i
	var fY, fZ, f0, f1, z, f2, f3, f4, f5, b2, aN, f6, f7, f8, f9, A i
	var b3, aO, ga, gb, gc, gd, aP, T, U, ge, gf, b4, F, gg, gh, gi i
	var gj, b5, V, gk, gl, gm, gn, aQ, aR, gp, r, aS, b6, aT, gq, gr i
	var gs, gt, G, W, aU, gu, gv, gw, gx, b7, aV, gy, gz, gA, gB, H i
	var X, Y, gC, gD, aW, Z, gE, gF, gG, gH, b8, aa, gI, gJ, gK, gL i
	var h, gM, b9, gN, ca, gO, gP, gQ, gR i
	var gS, gT j
	b = l0
	d = l1
	s = l3
	K = l4
h:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto b
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	if 23 < k {
		goto s
	}
	ae = b + 4
	a1 = base.B2i32(b == d) | base.B2i32(ae == d)
	if K&1 == 0 {
		goto t
	}
	if a1 != 0 {
		goto b
	}
	ag = b
	ah = ae
	aj = 0
	af = ag
	N = ah
	ai = aj
u:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c4 = *I(p.Add(a, u(af)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, c3, c4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = ai
w:
	a3 = b + O
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+4)), 0, 4))) = c8
	if O != 0 {
		goto x
	}
	a6 = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = a2
v:
	a7 = 4
	a8 = N + a7
	if a8 != d {
		ag = N
		ah = a8
		aj = ai + a7
		af = ag
		N = ah
		ai = aj
		goto u
	}
b:
	return
q:
	Fn46313(m, b, b+4, b+8, d+-4, l2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
r:
	aY = b + 4
	L = b + 8
	t = b + 12
	Fn46313(m, b, aY, L, t, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ad = d + -4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i) i)(m, cH, cI)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cN = *I(p.Add(a, u(ad)))
	*I(p.Add(a, u(t))) = cN
	*I(p.Add(a, u(ad))) = cM
	cO = *I(p.Add(a, u(t)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cQ = *I(p.Add(a, u(l2)))
	cR = m.T0[cQ].(func(*base.Module, i, i) i)(m, cO, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto b
	}
	cT = *I(p.Add(a, u(L)))
	aZ = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(L))) = aZ
	*I(p.Add(a, u(t))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cV = *I(p.Add(a, u(l2)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, aZ, cU)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	cY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+8)) = cY
	*I(p.Add(a, v(u(b))+4)) = a0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, u(l2)))
	c1 = m.T0[c0].(func(*base.Module, i, i) i)(m, a0, cZ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	gT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gT, j(32))
	return
p:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, u(b)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i) i)(m, ci, cj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = d + -4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	co = *I(p.Add(a, v(u(b))+4))
	cp = *I(p.Add(a, u(l2)))
	aX = m.T0[cp].(func(*base.Module, i, i) i)(m, cn, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cl != 0 {
		goto z
	}
	if aX == 0 {
		goto b
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cs
	*I(p.Add(a, u(l))) = cr
	ct = *I(p.Add(a, v(u(b))+4))
	cu = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, ct, cu)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	gS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(gS, j(32))
	return
o:
	ab = d + -4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i) i)(m, cb, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(b))) = ch
	*I(p.Add(a, u(ab))) = cg
	return
a:
	return
z:
	ac = *I(p.Add(a, u(b)))
	if aX != 0 {
		cy = *I(p.Add(a, u(l)))
		*I(p.Add(a, u(b))) = cy
		*I(p.Add(a, u(l))) = ac
		return
	}
	cz = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ac
	*I(p.Add(a, u(b))) = cz
	cA = *I(p.Add(a, u(l)))
	cB = *I(p.Add(a, u(l2)))
	cC = m.T0[cB].(func(*base.Module, i, i) i)(m, cA, ac)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(b))+4))
	cF = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+4)) = cF
	*I(p.Add(a, u(l))) = cE
	return
s:
	if s != 0 {
		goto A
	}
	if b == d {
		goto b
	}
	ap = i(u(k+-2) >> 1)
	x = ap
B:
	if ap < x {
		goto k
	}
	aq = 2
	ar = b + x<<(uint(aq)%32)
	bc = 1
	bd = x << (uint(bc) % 32)
	as = bd | bc
	B = b + as<<(uint(aq)%32)
	be = bd + aq
	if k <= be {
		bi = as
		at = B
		goto C
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bf = m.T0[dp].(func(*base.Module, i, i) i)(m, dn, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bf != 0 {
		goto D
	}
	bg = as
E:
	if bf != 0 {
		goto F
	}
	bh = B
G:
	bi = bg
	at = bh
C:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	du = m.T0[dt].(func(*base.Module, i, i) i)(m, dr, ds)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(ar)))
	av = bi
	aw = at
	ax = ar
	au = av
	Q = aw
	bk = ax
H:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = dw
	if ap < au {
		goto I
	}
	bl = 1
	bm = au << (uint(bl) % 32)
	ay = bm | bl
	bn = 2
	C = b + ay<<(uint(bn)%32)
	bo = bm + bn
	if k <= bo {
		bs = ay
		az = C
		goto J
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	dz = *I(p.Add(a, u(l2)))
	bp = m.T0[dz].(func(*base.Module, i, i) i)(m, dx, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bp != 0 {
		goto K
	}
	bq = ay
L:
	if bp != 0 {
		goto M
	}
	br = C
N:
	bs = bq
	az = br
J:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dC = *I(p.Add(a, u(l2)))
	dD = m.T0[dC].(func(*base.Module, i, i) i)(m, dB, bj)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		av = bs
		aw = az
		ax = Q
		au = av
		Q = aw
		bk = ax
		goto H
	}
I:
	*I(p.Add(a, u(Q))) = bj
k:
	if x != 0 {
		x = x + -1
		goto B
	}
	bt = d
	D = k
O:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = 0
	aB = b
P:
	bv = 1
	bw = aA << (uint(bv) % 32)
	bx = bw | bv
	by = 2
	bz = aB + aA<<(uint(by)%32)
	aC = bz + 4
	bA = bw + by
	if bA < D {
		goto Q
	}
	aD = bx
	g = aC
R:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = dJ
	if aD <= i(u(D+-2)>>1) {
		aA = aD
		aB = g
		goto P
	}
	R = bt + -4
	if g != R {
		goto S
	}
	*I(p.Add(a, u(g))) = bu
i:
	if 2 < D {
		bt = R
		D = D + -1
		goto O
	}
	goto b
t:
	if a1 != 0 {
		goto b
	}
	al = b
	am = ae
	ao = b + -4
	ak = al
	P = am
	an = ao
T:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	de = *I(p.Add(a, u(ak)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i) i)(m, dd, de)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto U
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = an
V:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = di
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dk = *I(p.Add(a, u(l2)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, a9, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		w = w + -4
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = a9
U:
	ba = 4
	bb = P + ba
	if bb != d {
		al = P
		am = bb
		ao = an + ba
		ak = al
		P = am
		an = ao
		goto T
	}
	goto b
W:
	a6 = a5 + 4
	goto y
x:
	a4 = O + -4
	a5 = a4 + b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	da = *I(p.Add(a, u(l2)))
	db = m.T0[da].(func(*base.Module, i, i) i)(m, a2, c9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		O = a4
		goto w
	}
	goto W
A:
	bN = -4
	f = d + bN
	c = b + k<<1&bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(k) < 129 {
		goto X
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dX = m.T0[bO].(func(*base.Module, i, i) i)(m, dV, dW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d0 = *I(p.Add(a, u(c)))
	d1 = *I(p.Add(a, u(l2)))
	bP = m.T0[d1].(func(*base.Module, i, i) i)(m, dZ, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if dX != 0 {
		goto Y
	}
	if bP == 0 {
		goto d
	}
	d3 = *I(p.Add(a, u(c)))
	d4 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = d4
	*I(p.Add(a, u(f))) = d3
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, u(b)))
	d7 = *I(p.Add(a, u(l2)))
	d8 = m.T0[d7].(func(*base.Module, i, i) i)(m, d5, d6)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto d
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = eb
	*I(p.Add(a, u(c))) = ea
d:
	e = c + -4
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	em = *I(p.Add(a, u(l2)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ek, el)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = d + -8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, u(l2)))
	bQ = m.T0[er].(func(*base.Module, i, i) i)(m, ep, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if en != 0 {
		goto Z
	}
	if bQ == 0 {
		goto e
	}
	et = *I(p.Add(a, u(e)))
	eu = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eu
	*I(p.Add(a, u(n))) = et
	ev = *I(p.Add(a, u(e)))
	ew = *I(p.Add(a, v(u(b))+4))
	ex = *I(p.Add(a, u(l2)))
	ey = m.T0[ex].(func(*base.Module, i, i) i)(m, ev, ew)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(e))) = eA
e:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	eM = *I(p.Add(a, u(l2)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, eK, eL)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = d + -12
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	eQ = *I(p.Add(a, v(u(c))+4))
	eR = *I(p.Add(a, u(l2)))
	bR = m.T0[eR].(func(*base.Module, i, i) i)(m, eP, eQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN != 0 {
		goto aa
	}
	if bR == 0 {
		goto f
	}
	eT = *I(p.Add(a, v(u(c))+4))
	eU = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = eU
	*I(p.Add(a, u(o))) = eT
	eV = *I(p.Add(a, v(u(c))+4))
	eW = *I(p.Add(a, v(u(b))+8))
	eX = *I(p.Add(a, u(l2)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, eV, eW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto f
	}
	e0 = *I(p.Add(a, v(u(b))+8))
	e1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e1
	*I(p.Add(a, v(u(c))+4)) = e0
f:
	fa = *I(p.Add(a, u(c)))
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, u(l2)))
	fd = m.T0[fc].(func(*base.Module, i, i) i)(m, fa, fb)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *I(p.Add(a, v(u(c))+4))
	fg = *I(p.Add(a, u(c)))
	fh = *I(p.Add(a, u(l2)))
	bS = m.T0[fh].(func(*base.Module, i, i) i)(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fd != 0 {
		goto ab
	}
	bT = *I(p.Add(a, u(c)))
	if bS == 0 {
		y = bT
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bT
	*I(p.Add(a, u(c))) = bU
	fj = *I(p.Add(a, u(e)))
	fk = *I(p.Add(a, u(l2)))
	fl = m.T0[fk].(func(*base.Module, i, i) i)(m, bU, fj)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = *I(p.Add(a, u(c)))
	if fl != 0 {
		goto ac
	}
	y = bV
g:
	fu = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, u(c))) = fu
c:
	E = s + -1
	b0 = *I(p.Add(a, u(b)))
	b1 = K & 1
	if b1 != 0 {
		r = b0
		goto l
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	fV = *I(p.Add(a, u(l2)))
	fW = m.T0[fV].(func(*base.Module, i, i) i)(m, fU, b0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	if fW != 0 {
		r = q
		goto l
	}
	fY = *I(p.Add(a, u(f)))
	fZ = *I(p.Add(a, u(l2)))
	f0 = m.T0[fZ].(func(*base.Module, i, i) i)(m, q, fY)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		goto ad
	}
	z = b + 4
ae:
	if u(d) <= u(z) {
		A = z
		goto m
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f3 = *I(p.Add(a, u(l2)))
	f4 = m.T0[f3].(func(*base.Module, i, i) i)(m, q, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		z = z + 4
		goto ae
	}
	A = z
m:
	if u(d) <= u(A) {
		aP = d
		goto af
	}
	b3 = d
ag:
	aO = b3 + -4
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	gb = *I(p.Add(a, u(l2)))
	gc = m.T0[gb].(func(*base.Module, i, i) i)(m, q, ga)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		b3 = aO
		goto ag
	}
	aP = aO
af:
	if u(aP) <= u(A) {
		aQ = A
		goto ah
	}
	T = A
	U = aP
ai:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = gf
	*I(p.Add(a, u(U))) = ge
	b4 = T
aj:
	F = b4 + 4
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	gh = *I(p.Add(a, u(l2)))
	gi = m.T0[gh].(func(*base.Module, i, i) i)(m, q, gg)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		b4 = F
		goto aj
	}
	b5 = U
ak:
	V = b5 + -4
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	gl = *I(p.Add(a, u(l2)))
	gm = m.T0[gl].(func(*base.Module, i, i) i)(m, q, gk)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		b5 = V
		goto ak
	}
	if u(F) < u(V) {
		T = F
		U = V
		goto ai
	}
	aQ = F
ah:
	aR = aQ + -4
	if b == aR {
		goto al
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(b))) = gp
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	b = aQ
	s = E
	K = 0
	goto h
D:
	bg = be
	goto E
F:
	bh = B + 4
	goto G
K:
	bq = bo
	goto L
M:
	br = C + 4
	goto N
Q:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bB = bz + 8
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bC = m.T0[dH].(func(*base.Module, i, i) i)(m, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bC != 0 {
		goto am
	}
	bD = bx
an:
	if bC != 0 {
		goto ao
	}
	bE = aC
ap:
	aD = bD
	g = bE
	goto R
am:
	bD = bA
	goto an
ao:
	bE = bB
	goto ap
S:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(g))) = dK
	*I(p.Add(a, u(R))) = bu
	bF = 2
	bG = (g - b + 4) >> (uint(bF) % 32)
	if bG < bF {
		goto i
	}
	bH = i(u(bG+-2) >> 1)
	bI = b + bH<<2
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = *I(p.Add(a, u(g)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dO = m.T0[dN].(func(*base.Module, i, i) i)(m, dL, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto i
	}
	bJ = *I(p.Add(a, u(g)))
	aF = bH
	aG = bI
	aH = g
	aE = aF
	S = aG
	bK = aH
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = dQ
	if aE == 0 {
		goto ar
	}
	bL = i(u(aE+-1) >> 1)
	bM = b + bL<<2
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dS = *I(p.Add(a, u(l2)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, dR, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		aF = bL
		aG = bM
		aH = S
		aE = aF
		S = aG
		bK = aH
		goto aq
	}
ar:
	*I(p.Add(a, u(S))) = bJ
	goto i
X:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fx = m.T0[bO].(func(*base.Module, i, i) i)(m, fv, fw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fA = *I(p.Add(a, u(b)))
	fB = *I(p.Add(a, u(l2)))
	bZ = m.T0[fB].(func(*base.Module, i, i) i)(m, fz, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fx != 0 {
		goto as
	}
	if bZ == 0 {
		goto c
	}
	fD = *I(p.Add(a, u(b)))
	fE = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fE
	*I(p.Add(a, u(f))) = fD
	fF = *I(p.Add(a, u(b)))
	fG = *I(p.Add(a, u(c)))
	fH = *I(p.Add(a, u(l2)))
	fI = m.T0[fH].(func(*base.Module, i, i) i)(m, fF, fG)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto c
	}
	fK = *I(p.Add(a, u(c)))
	fL = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fL
	*I(p.Add(a, u(b))) = fK
	goto c
Y:
	aI = *I(p.Add(a, u(b)))
	if bP != 0 {
		ec = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(b))) = ec
		*I(p.Add(a, u(f))) = aI
		goto d
	}
	ed = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = ed
	*I(p.Add(a, u(c))) = aI
	ee = *I(p.Add(a, u(f)))
	ef = *I(p.Add(a, u(l2)))
	eg = m.T0[ef].(func(*base.Module, i, i) i)(m, ee, aI)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto d
	}
	ei = *I(p.Add(a, u(c)))
	ej = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(c))) = ej
	*I(p.Add(a, u(f))) = ei
	goto d
Z:
	aJ = *I(p.Add(a, v(u(b))+4))
	if bQ != 0 {
		eC = *I(p.Add(a, u(n)))
		*I(p.Add(a, v(u(b))+4)) = eC
		*I(p.Add(a, u(n))) = aJ
		goto e
	}
	eD = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+4)) = eD
	*I(p.Add(a, u(e))) = aJ
	eE = *I(p.Add(a, u(n)))
	eF = *I(p.Add(a, u(l2)))
	eG = m.T0[eF].(func(*base.Module, i, i) i)(m, eE, aJ)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto e
	}
	eI = *I(p.Add(a, u(e)))
	eJ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = eJ
	*I(p.Add(a, u(n))) = eI
	goto e
aa:
	aK = *I(p.Add(a, v(u(b))+8))
	if bR != 0 {
		e2 = *I(p.Add(a, u(o)))
		*I(p.Add(a, v(u(b))+8)) = e2
		*I(p.Add(a, u(o))) = aK
		goto f
	}
	e3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+8)) = e3
	*I(p.Add(a, v(u(c))+4)) = aK
	e4 = *I(p.Add(a, u(o)))
	e5 = *I(p.Add(a, u(l2)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e4, aK)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto f
	}
	e8 = *I(p.Add(a, v(u(c))+4))
	e9 = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(c))+4)) = e9
	*I(p.Add(a, u(o))) = e8
	goto f
ab:
	aL = *I(p.Add(a, u(e)))
	if bS == 0 {
		goto at
	}
	fn = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(e))) = fn
	*I(p.Add(a, v(u(c))+4)) = aL
	fo = *I(p.Add(a, u(c)))
	y = fo
	goto g
ac:
	bW = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = bW
	*I(p.Add(a, u(e))) = bV
	y = bW
	goto g
at:
	fp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = fp
	*I(p.Add(a, u(c))) = aL
	fq = *I(p.Add(a, v(u(c))+4))
	fr = *I(p.Add(a, u(l2)))
	fs = m.T0[fr].(func(*base.Module, i, i) i)(m, fq, aL)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(c)))
	if fs == 0 {
		y = bX
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bX
	*I(p.Add(a, u(c))) = bY
	y = bY
	goto g
as:
	aM = *I(p.Add(a, u(c)))
	if bZ != 0 {
		fM = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(c))) = fM
		*I(p.Add(a, u(f))) = aM
		goto c
	}
	fN = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(c))) = fN
	*I(p.Add(a, u(b))) = aM
	fO = *I(p.Add(a, u(f)))
	fP = *I(p.Add(a, u(l2)))
	fQ = m.T0[fP].(func(*base.Module, i, i) i)(m, fO, aM)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto c
	}
	fS = *I(p.Add(a, u(b)))
	fT = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = fT
	*I(p.Add(a, u(f))) = fS
	goto c
l:
	aS = 0
au:
	b6 = 4
	aT = aS + b6
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b+aS+b6)), 0, 4)))
	gr = *I(p.Add(a, u(l2)))
	gs = m.T0[gr].(func(*base.Module, i, i) i)(m, gq, r)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		aS = aT
		goto au
	}
	G = b + aT
	if aT != 4 {
		goto av
	}
	W = d
aw:
	if u(W) <= u(G) {
		H = W
		goto n
	}
	aU = W + -4
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	gv = *I(p.Add(a, u(l2)))
	gw = m.T0[gv].(func(*base.Module, i, i) i)(m, gu, r)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		W = aU
		goto aw
	}
	H = aU
n:
	if u(G) < u(H) {
		goto ax
	}
	h = G + -4
ay:
	if b == h {
		goto az
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = gM
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	if u(G) < u(H) {
		goto j
	}
	b9 = Fn46314(m, b, h, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ca = h + 4
	gO = Fn46314(m, ca, d, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto aA
	}
	if b9 == 0 {
		d = h
		s = E
		goto h
	}
	goto b
ad:
	b2 = b
aB:
	aN = b2 + 4
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	f7 = *I(p.Add(a, u(l2)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, q, f6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		b2 = aN
		goto aB
	}
	A = aN
	goto m
av:
	b7 = d
aC:
	aV = b7 + -4
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	gz = *I(p.Add(a, u(l2)))
	gA = m.T0[gz].(func(*base.Module, i, i) i)(m, gy, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		b7 = aV
		goto aC
	}
	H = aV
	goto n
ax:
	X = G
	Y = H
aD:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(X))) = gD
	*I(p.Add(a, u(Y))) = gC
	aW = X
aE:
	Z = aW + 4
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	gF = *I(p.Add(a, u(l2)))
	gG = m.T0[gF].(func(*base.Module, i, i) i)(m, gE, r)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		aW = Z
		goto aE
	}
	b8 = Y
aF:
	aa = b8 + -4
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	gJ = *I(p.Add(a, u(l2)))
	gK = m.T0[gJ].(func(*base.Module, i, i) i)(m, gI, r)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		b8 = aa
		goto aF
	}
	if u(Z) < u(aa) {
		X = Z
		Y = aa
		goto aD
	}
	h = aW + 0
	goto ay
j:
	Fn46122(m, b, h, l2, E, b1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = h + 4
	s = E
	K = 0
	goto h
aA:
	if b9 != 0 {
		b = ca
		s = E
		goto h
	}
	goto j
	goto j
}
func Fn46357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var a2, c, ae, a3, a4, af, a5, a6, a7, a8, a9, ba, G, bb, bc, bd i
	var d, be, bf, ag, bg, bh, bi, bj, ah, ai, bk, bl, bm, bn, bo, aj i
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, ak, bz, bA, bB, bC, x i
	var bD, bE, bF, bG, bH, H, bI, bJ, bK, bL, bM, K, bN, bO, bP, al i
	var bQ, bR, bS, bT, bU, bV, y, bW, bX, o, bY, bZ, b0, am, b1, L i
	var b2, b3, an, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, q i
	var cg, ch, ci, cj, ao, ck, ap, cl, cm, cn, co, cp, aq, cq, cr, r i
	var cs, ct, z, cu, ar, as, cv, at, cw, cx, cy, cz, cA, cB, cC, cD i
	var cE, cF, au, cG, cH, cI, cJ, cK, cL, cM, cN, av, cO, cP, cQ, cR i
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, A, c1, c2, N, c3, c4, c5 i
	var e, c6, s, c7, c8, c9, t, da, db, dc, w, dd, de, df, aw, dg i
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, C, ds, dt, O, du i
	var dv, dw, dx, ax, dy, dz, P, dA, dB, dC, ay, dD, dE, dF, dG, dH i
	var dI, dJ, dK, dL, dM, dN, dO, dP, Q, dQ, dR, R, az, aA, aB, dS i
	var aC, h, aD, T, dT, g, dU, dV, dW, dX, dY, dZ, d0, d1, aE, U i
	var d2, d3, d4, aF, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, aG, ef i
	var eg, V, eh, aH, aI, l, W, X, aJ, ei, n, ej, ek, el, em, en i
	var eo, ep, eq, aK, Y, er, es, et, aL, eu, ev, ew, ex, ey, ez, eA i
	var eB, eC, eD, eE, eF, eG, eH, eI, aM, eJ, eK, Z, eL, eM, eN, aN i
	var eO, aO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 i
	var e3, D, aP, e4, aQ, aR, e5, e6, e7, e8, e9, fa, fb, aS, fc, fd i
	var aa, fe, ff, fg, aT, fh, E, fi, fj, fk, fl, fm, fn, fo, f, fp i
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, F, aU, fA, aV, aW, fB i
	var fC, fD, fE, fF, fG, ab, fH, fI, fJ, fK, fL, fM, fN, aX, fO, fP i
	var ac, fQ, fR, fS, aY, fT, fU, fV, fW, aZ, fX, fY, fZ, f0, f1, f2 i
	var a0, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ad i
	var ge, gf, gg, a1, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt j
	var gu, gv, gw, gx j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cu, cK, dM, dX, em, eR, eU, e0, e2, e4, fk, fq, fw, fy, fA
	a2 = m.G0
	c = a2 - 272
	m.G0 = c
	ae = *I(p.Add(a, base.MemoryEA32(m, 0, 18385280, 18385284)))
	a3 = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA32(m, u(a3+-48), 0, 4)))
	af = l1 + a4
	a5 = *I(p.Add(a, base.MemoryEA32(m, u(af), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA32(m, u(a5), 20, 24)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, af)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA32(m, u(ae), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA32(m, u(a9), 0, 4)))
	G = m.T0[ba].(func(*base.Module, i, i, i) i)(m, ae, a7, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = *I(p.Add(a, u(l1)))
	bd = *I(p.Add(a, base.MemoryEA32(m, u(bc), 132, 136)))
	d = m.T0[bd].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA32(m, u(bf+-148), 0, 4)))
	if G == 0 {
		goto B
	}
	bg = *I(p.Add(a, base.MemoryEA32(m, u(G), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA32(m, u(bg), 36, 40)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, G)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	ah = d + ag
	if bi != 0 {
		goto C
	}
	ai = 1
D:
	bk = *I(p.Add(a, base.MemoryEA32(m, u(ah), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA32(m, u(bk), 100, 104)))
	m.T0[bl].(func(*base.Module, i, i))(m, ah, ai)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	bn = *I(p.Add(a, u(l1)))
	bo = *I(p.Add(a, base.MemoryEA32(m, u(bn+-48), 0, 4)))
	aj = l1 + bo
	bp = *I(p.Add(a, base.MemoryEA32(m, u(aj), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA32(m, u(bp), 20, 24)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, aj)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	bt = Fn46348(m, l0, d, l2, br, l3, l4, l5, l6, 1, l8, l9, l10, l11)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	if bt != 0 {
		goto i
	}
	bv = Fn46585(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto f
	}
	bx = *I(p.Add(a, u(l1)))
	by = *I(p.Add(a, base.MemoryEA32(m, u(bx+-48), 0, 4)))
	ak = l1 + by
	bz = *I(p.Add(a, base.MemoryEA32(m, u(ak), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA32(m, u(bz), 20, 24)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, ak)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	x = Fn46347(m, bv, bB, l2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	bE = 0
	bF = i(*B(p.Add(a, k[30])))
	if bF != 0 {
		goto E
	}
	if x == 0 {
		goto o
	}
	bG = *I(p.Add(a, base.MemoryEA32(m, u(x), 0, 4)))
	if bG != 0 {
		goto o
	}
	H = 1
p:
	bI = *I(p.Add(a, base.MemoryEA32(m, u(l11), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA32(m, u(bI), 612, 616)))
	bK = m.T0[bJ].(func(*base.Module, i, i, i) i)(m, l11, d, H)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
	if bK == 0 {
		goto q
	}
i:
	gb = *I(p.Add(a, u(d)))
	gc = *I(p.Add(a, base.MemoryEA32(m, u(gb), 8, 12)))
	m.T0[gc].(func(*base.Module, i))(m, d)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto b
	}
F:
	ad = 0
r:
	m.G0 = c + 272
	return ad
b:
	return 0
c:
	f7 = i(m.ExcTag)
	gx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto G
	}
	f8 = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	f9 = *I(p.Add(a, base.MemoryEA32(m, u(f8), 8, 12)))
	m.T0[f9].(func(*base.Module, i))(m, d)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto b
	}
G:
	{
		m.ExcTag = u(f7)
		m.ExcVals[0] = v(gx)
		m.ExcPending = 1
	}
	goto b
q:
	fZ = *I(p.Add(a, k[31]))
	f0 = Fn14662(m, l0, fZ)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto c
	}
	f2 = *I(p.Add(a, base.MemoryEA32(m, u(f0), 24, 28)))
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(f2), 164, 168)))
	if a0 == 0 {
		goto i
	}
	f3 = *I(p.Add(a, u(d)))
	f4 = *I(p.Add(a, base.MemoryEA32(m, u(f3), 208, 212)))
	gw = m.T0[f4].(func(*base.Module, i) j)(m, d)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto c
	}
	m.T0[a0].(func(*base.Module, j))(m, gw)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto c
	}
	ad = d
	goto r
s:
	fX = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 267, 268))))
	if -1 < fX {
		goto H
	}
	fY = *I(p.Add(a, v(u(c))+256))
	Fn9058(m, fY)
	a = m.M
H:
	if aZ != 0 {
		goto i
	}
	goto q
f:
	fU = i(m.ExcTag)
	gv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fV = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 267, 268))))
	if -1 < fV {
		goto I
	}
	fW = *I(p.Add(a, v(u(c))+256))
	Fn9058(m, fW)
	a = m.M
I:
	{
		m.ExcTag = u(fU)
		m.ExcVals[0] = v(gv)
		m.ExcPending = 1
	}
	goto c
t:
	fM = *I(p.Add(a, u(d)))
	fN = *I(p.Add(a, base.MemoryEA32(m, u(fM+-48), 0, 4)))
	aX = d + fN
	fO = *I(p.Add(a, base.MemoryEA32(m, u(aX), 0, 4)))
	fP = *I(p.Add(a, base.MemoryEA32(m, u(fO), 20, 24)))
	ac = m.T0[fP].(func(*base.Module, i) i)(m, aX)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto f
	}
	fR = *I(p.Add(a, base.MemoryEA32(m, u(ac), 0, 4)))
	fS = i(*S(p.Add(a, base.MemoryEA32(m, u(ac), 11, 12))))
	if fS < 0 {
		goto J
	}
	aY = ac
K:
	*I(p.Add(a, u(c))) = aY
	Fn52178(m, 10024, 0, c)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto f
	}
	aZ = 1
	goto s
u:
	e = Fn46546(m, c+256)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto f
	}
	a1 = -1
	*J(p.Add(a, v(u(c))+248)) = a1
	*J(p.Add(a, v(u(c))+240)) = a1
	*I(p.Add(a, base.MemoryEA32(m, u(c+232), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+224)) = 0
	s = Fn11138(m, c+52, 459957)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = Fn46407(m, e, s, c+248)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto j
	}
	if c8 != 0 {
		O = 1
		goto v
	}
	t = Fn11138(m, c+212, 456897)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto j
	}
	db = Fn46407(m, e, t, c+240)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto k
	}
	if db != 0 {
		C = 1
		goto w
	}
	w = Fn11138(m, c+200, 538467)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto k
	}
	de = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA32(m, u(de), 52, 56)))
	aw = m.T0[df].(func(*base.Module, i, i, i) i)(m, e, w, c+224)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto L
	}
	dq = i(*S(p.Add(a, base.MemoryEA32(m, u(w), 11, 12))))
	if -1 < dq {
		C = aw
		goto w
	}
	dr = *I(p.Add(a, u(w)))
	Fn9058(m, dr)
	a = m.M
	C = aw
w:
	ds = i(*S(p.Add(a, base.MemoryEA32(m, u(t), 11, 12))))
	if -1 < ds {
		O = C
		goto v
	}
	dt = *I(p.Add(a, u(t)))
	Fn9058(m, dt)
	a = m.M
	O = C
v:
	du = i(*S(p.Add(a, base.MemoryEA32(m, u(s), 11, 12))))
	if -1 < du {
		goto M
	}
	dv = *I(p.Add(a, u(s)))
	Fn9058(m, dv)
	a = m.M
M:
	if O == 0 {
		goto N
	}
	dw = *I(p.Add(a, u(d)))
	dx = *I(p.Add(a, base.MemoryEA32(m, u(dw+-48), 0, 4)))
	ax = d + dx
	dy = *I(p.Add(a, base.MemoryEA32(m, u(ax), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA32(m, u(dy), 20, 24)))
	P = m.T0[dz].(func(*base.Module, i) i)(m, ax)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4)))
	dC = i(*S(p.Add(a, base.MemoryEA32(m, u(P), 11, 12))))
	if dC < 0 {
		goto O
	}
	ay = P
P:
	*I(p.Add(a, v(u(c))+16)) = ay
	Fn52178(m, 10024, 0, c+16)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
Q:
	ab = 1
x:
	fH = i(*S(p.Add(a, v(u(c))+235)))
	if -1 < fH {
		goto R
	}
	fI = *I(p.Add(a, v(u(c))+224))
	Fn9058(m, fI)
	a = m.M
R:
	fJ = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	fK = *I(p.Add(a, base.MemoryEA32(m, u(fJ), 64, 68)))
	m.T0[fK].(func(*base.Module, i))(m, e)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto b
	}
	aZ = ab
	goto s
h:
	c1 = i(*S(p.Add(a, base.MemoryEA32(m, u(o), 11, 12))))
	if -1 < c1 {
		goto S
	}
	c2 = *I(p.Add(a, u(o)))
	Fn9058(m, c2)
	a = m.M
S:
	N = *I(p.Add(a, v(u(c))+224))
	if N == 0 {
		goto T
	}
	c3 = *I(p.Add(a, base.MemoryEA32(m, u(N), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA32(m, u(c3), 64, 68)))
	m.T0[c4].(func(*base.Module, i))(m, N)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
T:
	if A != 0 {
		goto t
	}
	goto u
B:
	ao = d + ag
	ck = i(*B(p.Add(a, base.MemoryEA32(m, u(l3), 168, 169))))
	if ck != 0 {
		goto U
	}
	ap = 1
V:
	cl = *I(p.Add(a, base.MemoryEA32(m, u(ao), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA32(m, u(cl), 100, 104)))
	m.T0[cm].(func(*base.Module, i, i))(m, ao, ap)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto e
	}
	co = *I(p.Add(a, u(l1)))
	cp = *I(p.Add(a, base.MemoryEA32(m, u(co+-48), 0, 4)))
	aq = l1 + cp
	cq = *I(p.Add(a, base.MemoryEA32(m, u(aq), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA32(m, u(cq), 20, 24)))
	r = m.T0[cr].(func(*base.Module, i) i)(m, aq)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto e
	}
	ct = *I(p.Add(a, base.MemoryEA32(m, u(r), 4, 8)))
	z = i(*S(p.Add(a, base.MemoryEA32(m, u(r), 11, 12))))
	cu = base.B2i32(z < 0)
	if z < 0 {
		goto W
	}
	ar = z
X:
	if ar != 18 {
		goto l
	}
	as = *I(p.Add(a, k[23]))
	cv = *I(p.Add(a, u(r)))
	if z < 0 {
		goto Y
	}
	at = r
Z:
	cw = *I(p.Add(a, base.MemoryEA32(m, u(as), 112, 116)))
	cx = *I(p.Add(a, base.MemoryEA32(m, u(cw), 32, 36)))
	cy = m.T0[cx].(func(*base.Module, i, i, i) i)(m, as, 542566, at)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto e
	}
	if cy != 0 {
		goto l
	}
	cA = Fn46585(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto e
	}
	cC = Fn46358(m, cA, r, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto e
	}
	if cC == 0 {
		goto l
	}
	cE = *I(p.Add(a, u(d)))
	cF = *I(p.Add(a, base.MemoryEA32(m, u(cE+-148), 0, 4)))
	au = d + cF
	cG = *I(p.Add(a, base.MemoryEA32(m, u(au), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA32(m, u(cG), 64, 68)))
	cI = m.T0[cH].(func(*base.Module, i) i)(m, au)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto e
	}
	cK = Fn27109(m, cI, 18390028, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto e
	}
l:
	cM = *I(p.Add(a, u(l1)))
	cN = *I(p.Add(a, base.MemoryEA32(m, u(cM+-48), 0, 4)))
	av = l1 + cN
	cO = *I(p.Add(a, base.MemoryEA32(m, u(av), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA32(m, u(cO), 20, 24)))
	cQ = m.T0[cP].(func(*base.Module, i) i)(m, av)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto e
	}
	cS = Fn46348(m, l0, d, l2, cQ, l3, l4, l5, l6, l7, l8, l9, l10, l11)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto e
	}
	if cS == 0 {
		ad = d
		goto r
	}
	cY = *I(p.Add(a, u(d)))
	cZ = *I(p.Add(a, base.MemoryEA32(m, u(cY), 8, 12)))
	m.T0[cZ].(func(*base.Module, i))(m, d)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	goto F
C:
	ai = 2
	goto D
o:
	*I(p.Add(a, base.MemoryEA32(m, u(c+264), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c), 256, 264))) = 0
	bM = m.G1
	K = *I(p.Add(a, base.MemoryEA32(m, u(bM+492), 0, 4)))
	if K == 0 {
		goto y
	}
	bN = *I(p.Add(a, base.MemoryEA32(m, u(K), 0, 4)))
	if bN != l0 {
		goto y
	}
	bO = *I(p.Add(a, u(d)))
	bP = *I(p.Add(a, base.MemoryEA32(m, u(bO+-48), 0, 4)))
	al = d + bP
	bQ = *I(p.Add(a, base.MemoryEA32(m, u(al), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA32(m, u(bQ), 20, 24)))
	bS = m.T0[bR].(func(*base.Module, i) i)(m, al)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto f
	}
	bU = Fn48414(m, K, bS, c+256)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto f
	}
	if bU == 0 {
		goto u
	}
	goto t
E:
	if x == 0 {
		H = bE
		goto p
	}
	bH = *I(p.Add(a, base.MemoryEA32(m, u(x), 0, 4)))
	H = base.B2i32(bH == 0)
	goto p
y:
	y = 0
	*I(p.Add(a, v(u(c))+224)) = y
	*B(p.Add(a, v(u(c))+212)) = b(y)
	bW = Fn48400(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		q = y
		goto m
	}
	o = Fn11138(m, c+52, 804226)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		q = y
		goto m
	}
	bZ = Fn48415(m, bW, l0, o, c+224, c+212)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto n
	}
	am = 1
	if bZ != 0 {
		A = am
		goto h
	}
	b1 = i(*B(p.Add(a, v(u(c))+212)))
	if b1&1 == 0 {
		A = am
		goto h
	}
	L = *I(p.Add(a, v(u(c))+224))
	if L == 0 {
		A = 1
		goto h
	}
	b2 = *I(p.Add(a, u(d)))
	b3 = *I(p.Add(a, base.MemoryEA32(m, u(b2+-48), 0, 4)))
	an = d + b3
	b4 = *I(p.Add(a, base.MemoryEA32(m, u(an), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA32(m, u(b4), 20, 24)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, an)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto n
	}
	b8 = *I(p.Add(a, base.MemoryEA32(m, u(L), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA32(m, u(b8), 52, 56)))
	ca = m.T0[b9].(func(*base.Module, i, i, i) i)(m, L, b6, c+256)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto n
	}
	A = ca
	goto h
m:
	cg = i(m.ExcTag)
	gf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if q == 0 {
		goto aa
	}
	ch = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA32(m, u(ch), 64, 68)))
	m.T0[ci].(func(*base.Module, i))(m, q)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
aa:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(gf)
		m.ExcPending = 1
	}
	goto f
n:
	cc = i(m.ExcTag)
	ge = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cd = i(*S(p.Add(a, base.MemoryEA32(m, u(o), 11, 12))))
	if -1 < cd {
		goto ab
	}
	ce = *I(p.Add(a, u(o)))
	Fn9058(m, ce)
	a = m.M
ab:
	cf = *I(p.Add(a, base.MemoryEA32(m, u(c), 224, 228)))
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(ge)
		m.ExcPending = 1
	}
	q = cf
	goto m
e:
	cU = i(m.ExcTag)
	gg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cV = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA32(m, u(cV), 8, 12)))
	m.T0[cW].(func(*base.Module, i))(m, d)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto ac
	}
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(gg)
		m.ExcPending = 1
	}
ac:
	goto b
U:
	ap = 4
	goto V
W:
	ar = ct
	goto X
Y:
	at = cv
	goto Z
a:
	fB = i(m.ExcTag)
	gu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fC = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 235, 236))))
	if -1 < fC {
		goto ad
	}
	fD = *I(p.Add(a, v(u(c))+224))
	Fn9058(m, fD)
	a = m.M
ad:
	if e == 0 {
		goto ae
	}
	fE = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	fF = *I(p.Add(a, base.MemoryEA32(m, u(fE), 64, 68)))
	m.T0[fF].(func(*base.Module, i))(m, e)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto b
	}
ae:
	{
		m.ExcTag = u(fB)
		m.ExcVals[0] = v(gu)
		m.ExcPending = 1
	}
	goto f
j:
	dn = i(m.ExcTag)
	gj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	do = i(*S(p.Add(a, base.MemoryEA32(m, u(s), 11, 12))))
	if -1 < do {
		goto af
	}
	dp = *I(p.Add(a, u(s)))
	Fn9058(m, dp)
	a = m.M
af:
	{
		m.ExcTag = u(dn)
		m.ExcVals[0] = v(gj)
		m.ExcPending = 1
	}
	goto a
k:
	dk = i(m.ExcTag)
	gi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dl = i(*S(p.Add(a, base.MemoryEA32(m, u(t), 11, 12))))
	if -1 < dl {
		goto ag
	}
	dm = *I(p.Add(a, u(t)))
	Fn9058(m, dm)
	a = m.M
ag:
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(gi)
		m.ExcPending = 1
	}
	goto j
L:
	dh = i(m.ExcTag)
	gh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	di = i(*S(p.Add(a, base.MemoryEA32(m, u(w), 11, 12))))
	if -1 < di {
		goto ah
	}
	dj = *I(p.Add(a, u(w)))
	Fn9058(m, dj)
	a = m.M
ah:
	{
		m.ExcTag = u(dh)
		m.ExcVals[0] = v(gh)
		m.ExcPending = 1
	}
	goto k
N:
	gk = *J(p.Add(a, v(u(c))+248))
	dE = *I(p.Add(a, u(d)))
	dF = *I(p.Add(a, base.MemoryEA32(m, u(dE), 212, 216)))
	m.T0[dF].(func(*base.Module, i, j))(m, d, gk)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gl = *J(p.Add(a, v(u(c))+240))
	dH = *I(p.Add(a, u(d)))
	dI = *I(p.Add(a, base.MemoryEA32(m, u(dH), 152, 156)))
	m.T0[dI].(func(*base.Module, i, j))(m, d, gl)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *I(p.Add(a, u(d)))
	dL = *I(p.Add(a, base.MemoryEA32(m, u(dK), 200, 204)))
	dM = m.T0[dL].(func(*base.Module, i, i) i)(m, d, c+224)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *I(p.Add(a, u(d)))
	dP = *I(p.Add(a, base.MemoryEA32(m, u(dO), 308, 312)))
	Q = m.T0[dP].(func(*base.Module, i) i)(m, d)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = 0
	R = *I(p.Add(a, k[32]))
	az = R + -12
	aA = *I(p.Add(a, base.MemoryEA32(m, 36, 9687200, 9687204)))
	aB = *I(p.Add(a, base.MemoryEA32(m, 32, 9687200, 9687204)))
	dS = *I(p.Add(a, base.MemoryEA32(m, u(Q), 4, 8)))
	aC = *I(p.Add(a, u(Q)))
	h = aC
	aD = aC
	T = dR
ai:
	if aD == dS {
		goto aj
	}
	dT = *I(p.Add(a, base.MemoryEA32(m, u(h), 0, 4)))
	g = Fn15194(m, c+52)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = Fn9639(m, c+60, 38752, 3)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		f = g
		goto d
	}
	dX = Fn8117(m, dV, T)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		f = g
		goto d
	}
	Fn15195(m, c+200, c+64, c+212)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		f = g
		goto d
	}
	d0 = *I(p.Add(a, v(u(c))+200))
	d1 = i(*S(p.Add(a, v(u(c))+211)))
	if d1 < 0 {
		goto ak
	}
	aE = c + 200
al:
	U = Fn11138(m, c+212, aE)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto z
	}
	d3 = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	d4 = *I(p.Add(a, base.MemoryEA32(m, u(d3), 52, 56)))
	aF = m.T0[d4].(func(*base.Module, i, i, i) i)(m, e, U, c+224)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto am
	}
	e5 = i(*S(p.Add(a, v(u(c))+223)))
	if -1 < e5 {
		goto an
	}
	e6 = *I(p.Add(a, base.MemoryEA32(m, u(U), 0, 4)))
	Fn9058(m, e6)
	a = m.M
an:
	e7 = i(*S(p.Add(a, v(u(c))+211)))
	if -1 < e7 {
		goto ao
	}
	e8 = *I(p.Add(a, v(u(c))+200))
	e9 = *I(p.Add(a, v(u(c))+208))
	Fn9018(m, e8, e9&2147483647)
	a = m.M
ao:
	if aF == 0 {
		goto ap
	}
	fa = *I(p.Add(a, u(d)))
	fb = *I(p.Add(a, base.MemoryEA32(m, u(fa+-48), 0, 4)))
	aS = d + fb
	fc = *I(p.Add(a, base.MemoryEA32(m, u(aS), 0, 4)))
	fd = *I(p.Add(a, base.MemoryEA32(m, u(fc), 20, 24)))
	aa = m.T0[fd].(func(*base.Module, i) i)(m, aS)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		f = g
		goto d
	}
	ff = *I(p.Add(a, base.MemoryEA32(m, u(aa), 0, 4)))
	fg = i(*S(p.Add(a, base.MemoryEA32(m, u(aa), 11, 12))))
	if fg < 0 {
		goto aq
	}
	aT = aa
ar:
	*I(p.Add(a, v(u(c))+48)) = aT
	Fn52178(m, 10024, 0, c+48)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		f = g
		goto d
	}
as:
	*I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4))) = R
	fs = *I(p.Add(a, base.MemoryEA32(m, u(az), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(g+fs), 0, 4))) = aB
	*I(p.Add(a, v(u(c))+64)) = 9686584
	*I(p.Add(a, v(u(c))+60)) = aA
	ft = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < ft {
		goto at
	}
	fu = *I(p.Add(a, v(u(c))+96))
	fv = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, fu, fv&2147483647)
	a = m.M
at:
	*I(p.Add(a, v(u(c))+64)) = 9686480
	fw = Fn8423(m, c+68)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = Fn8075(m, c+116)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if aF != 0 {
		goto Q
	}
	F = *I(p.Add(a, v(u(Q))+4))
	aU = h + 4
	fA = base.B2i32(h == F)
	if h == F {
		goto au
	}
	aV = aU
av:
	if h == F {
		goto aw
	}
	aW = aU
ax:
	h = aW
	aD = aV
	T = T + 1
	goto ai
O:
	ay = dB
	goto P
d:
	fp = i(m.ExcTag)
	gt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fq = Fn15197(m, f)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	{
		m.ExcTag = u(fp)
		m.ExcVals[0] = v(gt)
		m.ExcPending = 1
	}
	goto a
aj:
	ed = *I(p.Add(a, u(d)))
	ee = *I(p.Add(a, base.MemoryEA32(m, u(ed+-148), 0, 4)))
	aG = d + ee
	ef = *I(p.Add(a, base.MemoryEA32(m, u(aG), 0, 4)))
	eg = *I(p.Add(a, base.MemoryEA32(m, u(ef), 116, 120)))
	V = m.T0[eg].(func(*base.Module, i) i)(m, aG)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA32(m, u(V), 4, 8)))
	aI = *I(p.Add(a, u(V)))
	l = aI
	W = aI
	X = 0
ay:
	aJ = base.B2i32(W != aH)
	if W == aH {
		ab = aJ
		goto x
	}
	ei = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	n = Fn15194(m, c+52)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = Fn9639(m, c+60, 307602, 3)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto g
	}
	em = Fn8117(m, ek, X)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto g
	}
	Fn15195(m, c+200, c+64, c+212)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto g
	}
	ep = *I(p.Add(a, v(u(c))+200))
	eq = i(*S(p.Add(a, v(u(c))+211)))
	if eq < 0 {
		goto az
	}
	aK = c + 200
aA:
	Y = Fn11138(m, c+212, aK)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto A
	}
	es = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	et = *I(p.Add(a, base.MemoryEA32(m, u(es), 52, 56)))
	aL = m.T0[et].(func(*base.Module, i, i, i) i)(m, e, Y, c+224)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto aB
	}
	eC = i(*S(p.Add(a, v(u(c))+223)))
	if -1 < eC {
		goto aC
	}
	eD = *I(p.Add(a, base.MemoryEA32(m, u(Y), 0, 4)))
	Fn9058(m, eD)
	a = m.M
aC:
	eE = i(*S(p.Add(a, v(u(c))+211)))
	if -1 < eE {
		goto aD
	}
	eF = *I(p.Add(a, v(u(c))+200))
	eG = *I(p.Add(a, v(u(c))+208))
	Fn9018(m, eF, eG&2147483647)
	a = m.M
aD:
	if aL == 0 {
		goto aE
	}
	eH = *I(p.Add(a, u(d)))
	eI = *I(p.Add(a, base.MemoryEA32(m, u(eH+-48), 0, 4)))
	aM = d + eI
	eJ = *I(p.Add(a, base.MemoryEA32(m, u(aM), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA32(m, u(eJ), 20, 24)))
	Z = m.T0[eK].(func(*base.Module, i) i)(m, aM)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto g
	}
	eM = *I(p.Add(a, base.MemoryEA32(m, u(Z), 0, 4)))
	eN = i(*S(p.Add(a, base.MemoryEA32(m, u(Z), 11, 12))))
	if eN < 0 {
		goto aF
	}
	aN = Z
aG:
	*I(p.Add(a, v(u(c))+32)) = aN
	Fn52178(m, 10024, 0, c+32)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto g
	}
aH:
	*I(p.Add(a, base.MemoryEA32(m, u(n), 0, 4))) = R
	eW = *I(p.Add(a, base.MemoryEA32(m, u(az), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(n+eW), 0, 4))) = aB
	*I(p.Add(a, v(u(c))+64)) = 9686584
	*I(p.Add(a, v(u(c))+60)) = aA
	eX = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < eX {
		goto aI
	}
	eY = *I(p.Add(a, v(u(c))+96))
	eZ = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, eY, eZ&2147483647)
	a = m.M
aI:
	*I(p.Add(a, v(u(c))+64)) = 9686480
	e0 = Fn8423(m, c+68)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		f = n
		goto d
	}
	e2 = Fn8075(m, c+116)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		f = n
		goto d
	}
	if aL != 0 {
		ab = aJ
		goto x
	}
	D = *I(p.Add(a, v(u(V))+4))
	aP = l + 4
	e4 = base.B2i32(l == D)
	if l == D {
		goto aJ
	}
	aQ = aP
aK:
	if l == D {
		goto aL
	}
	aR = aP
aM:
	l = aR
	W = aQ
	X = X + 1
	goto ay
z:
	d9 = i(m.ExcTag)
	gn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ea = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 211, 212))))
	if -1 < ea {
		goto aN
	}
	eb = *I(p.Add(a, v(u(c))+200))
	ec = *I(p.Add(a, v(u(c))+208))
	Fn9018(m, eb, ec&2147483647)
	a = m.M
aN:
	{
		m.ExcTag = u(d9)
		m.ExcVals[0] = v(gn)
		m.ExcPending = 1
	}
	f = g
	goto d
ak:
	aE = d0
	goto al
am:
	d6 = i(m.ExcTag)
	gm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d7 = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 223, 224))))
	if -1 < d7 {
		goto aO
	}
	d8 = *I(p.Add(a, base.MemoryEA32(m, u(U), 0, 4)))
	Fn9058(m, d8)
	a = m.M
aO:
	{
		m.ExcTag = u(d6)
		m.ExcVals[0] = v(gm)
		m.ExcPending = 1
	}
	goto z
g:
	eT = i(m.ExcTag)
	gr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eU = Fn15197(m, n)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		f = n
		goto d
	}
	{
		m.ExcTag = u(eT)
		m.ExcVals[0] = v(gr)
		m.ExcPending = 1
	}
	goto a
A:
	ey = i(m.ExcTag)
	gq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ez = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 211, 212))))
	if -1 < ez {
		goto aP
	}
	eA = *I(p.Add(a, v(u(c))+200))
	eB = *I(p.Add(a, v(u(c))+208))
	Fn9018(m, eA, eB&2147483647)
	a = m.M
aP:
	{
		m.ExcTag = u(ey)
		m.ExcVals[0] = v(gq)
		m.ExcPending = 1
	}
	goto g
az:
	aK = ep
	goto aA
aB:
	ev = i(m.ExcTag)
	gp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ew = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 223, 224))))
	if -1 < ew {
		goto aQ
	}
	ex = *I(p.Add(a, base.MemoryEA32(m, u(Y), 0, 4)))
	Fn9058(m, ex)
	a = m.M
aQ:
	{
		m.ExcTag = u(ev)
		m.ExcVals[0] = v(gp)
		m.ExcPending = 1
	}
	goto A
aE:
	aO = ei + 32
	eP = *I(p.Add(a, base.MemoryEA32(m, u(aO), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA32(m, u(eP), 288, 292)))
	eR = m.T0[eQ].(func(*base.Module, i, i) i)(m, aO, c+224)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto g
	}
	goto aH
aF:
	aN = eM
	goto aG
aJ:
	aQ = D
	goto aK
aL:
	aR = l
	goto aM
ap:
	E = dT + 32
	fi = *I(p.Add(a, base.MemoryEA32(m, u(E), 0, 4)))
	fj = *I(p.Add(a, base.MemoryEA32(m, u(fi), 92, 96)))
	fk = m.T0[fj].(func(*base.Module, i, i) i)(m, E, c+224)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		f = g
		goto d
	}
	gs = *J(p.Add(a, v(u(c))+240))
	fm = *I(p.Add(a, u(E)))
	fn = *I(p.Add(a, base.MemoryEA32(m, u(fm), 104, 108)))
	m.T0[fn].(func(*base.Module, i, j))(m, E, gs)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		f = g
		goto d
	}
	goto as
aq:
	aT = ff
	goto ar
au:
	aV = F
	goto av
aw:
	aW = h
	goto ax
J:
	aY = fR
	goto K
}
func Fn52367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var dz, c, dA, dB, dC, bp, bq, aG, aa, ai, br, bs, aH, bt, aI, dD i
	var Q, aj, bu, bv, bw, ak, dE, bx, dF, dG, by, aJ, bz, dH, bA, al i
	var aK, bB, bC, aL, bD, f, d, e, l, g, E, n, bE, dI, dJ, bF i
	var dK, dL, dM, bG, dN, dO, bH, F, am, A, ab, dP, bI, y, aM, R i
	var dQ, aN, bJ, dR, dS, dT, bK, bL, dU, bM, dV, dW, aO, dX, dY, dZ i
	var d0, d1, d2, aP, d3, d4, bN, d5, d6, d7, d8, d9, bO, bP, G, bQ i
	var bR, ea, eb, ec, ed, ee, ef, eg, bS, eh, ei, bT, bU, ej, aQ, aR i
	var ac, ek, bV, el, bW, em, en, eo, an, ao, aS, ep, eq, ap, bX, er i
	var bY, bZ, b0, b1, aT, aU, b2, es, b3, b4, b5, b6, b7, et, eu, ev i
	var H, aq, b8, b9, aV, ca, cb, cc, aW, cd, ce, aX, ew, cf, cg, ch i
	var ci, cj, aY, aZ, ar, ck, cl, a0, a1, ex, J, T, a2, C, ey, ez i
	var a3, eA, cm, eB, eC, eD, eE, eF, eG, eH, eI, cn, co, as, a4, at i
	var eJ, cp, cq, a5, U, a6, a7, au, a8, eK, eL, cr, cs, ct, cu, av i
	var aw, eM, eN, eO, cv, cw, eP, cx, a9, ba, eQ, ad, V, ae, ax, cy i
	var cz, cA, ay, bb, cB, bc, bd, cC, cD, cE, cF, cG, cH, eR, cI, cJ i
	var cK, cL, W, az, X, aA, cM, be, eS, aB, cN, cO, cP, cQ, cR, cS i
	var K, cT, D, aC, cU, cV, cW, aD, bf, cX, bg, bh, cY, cZ, c0, c1 i
	var c2, c3, eT, c4, c5, bi, bj, bk, af, c6, eU, eV, c7, aE, c8, eW i
	var c9, da, eX, eY, db, dc, dd, eZ, e0, e1, e2, de, df, dg, bl, dh i
	var e3, e4, e5, e6, e7, L, N, w, O, z, di, e8, dj, dk, dl, e9 i
	var fa, fb, dm, fc, fd, fe, ff, dn, aF, do, fg, dp, fh, fi, fj, fk i
	var fl, dq, fm, fn, dr, fo, fp, fq, fr, bm, fs, ft, fu, fv, fw, fx i
	var fy, fz, ag, ds, fA, fB, dt, fC, fD, fE, fF, fG, du, fH, fI, fJ i
	var fK, fL, fM, Y, P, fN, fO, fP, fQ, ah, Z, dv, fR, dw, fS, fT i
	var fU, fV, o, q, h, r, s, t, dx, fW, bn, bo, dy, x i
	var fX j
	_, _, _, _, _, _ = dF, d5, ed, ey, fi, fI
	dz = m.G0
	c = dz - 688
	m.G0 = c
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = dA + -1
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = dB + 4
	Fn52369(m, l2, 22579)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bp = *I(p.Add(a, u(l1)))
	bq = *I(p.Add(a, u(l0)))
	if bq == 0 {
		bC = bp
		goto J
	}
	aG = bq << 2
	aa = 0
K:
	ai = bp + aa
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if br == 1409341 {
		goto L
	}
	bs = aa + 4
	if aG != bs {
		aa = bs
		goto K
	}
	al = 1
g:
	aK = *I(p.Add(a, u(l1)))
	bB = *I(p.Add(a, u(l0)))
	if bB != 0 {
		goto M
	}
	bC = aK
J:
	bn = bC
	bo = 0
l:
	dy = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bn+bo<<2)), 0, 4))) = dy
	x = dy
c:
	m.G0 = c + 688
	return x
a:
	return 0
M:
	aL = aK + bB<<2
	bD = 0
	f = l4
	d = aK
	e = bD
	l = al
	g = base.B2i32(br != 1409341)
	E = bD
N:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bE = g & 1
	if bE != 0 {
		goto m
	}
	if n != 1409341 {
		goto m
	}
	dI = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402628, 1))))
	if dI != 1 {
		goto O
	}
	dJ = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dJ+e<<2)), 0, 4))) = 1409341
	bF = 1
	o = f
	q = d
	h = e + bF
	r = l
	s = bF
	t = E
b:
	dx = q + 4
	if dx != aL {
		f = o
		d = dx
		e = h
		l = r
		g = s
		E = t
		goto N
	}
	fW = *I(p.Add(a, u(l1)))
	bn = fW
	bo = h
	goto l
L:
	if aG == aa {
		goto n
	}
	aH = aG - aa + -4
	bt = ai
P:
	if aH == 0 {
		goto n
	}
	aI = bt + 4
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if dD != 1409310 {
		aH = aH + -4
		bt = aI
		goto P
	}
	Q = aI
	aj = 0
Q:
	bu = ai + 4
	if bu == Q {
		goto h
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if bv == 0 {
		goto h
	}
	bw = bv
	ak = ai + 8
R:
	Fn52342(m, bw, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if ak == Q {
		goto h
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if bx != 0 {
		bw = bx
		ak = ak + 4
		goto R
	}
h:
	if Q == 0 {
		al = aj
		goto g
	}
	base.MemoryFill(m, c+176, i(0), i(512))
	dF = Fn52070(m, c+176, 253149, 18401024, 357425, 196)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if by == 0 {
		al = aj
		goto g
	}
	aJ = Q + 8
	bz = by
S:
	Fn52342(m, bz, c+176)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if bA != 0 {
		aJ = aJ + 4
		bz = bA
		goto S
	}
	al = aj
	goto g
n:
	Q = 0
	aj = 1
	goto Q
m:
	if (l|base.B2i32(n != 1409310))&1 != 0 {
		goto T
	}
	dL = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402628, 1))))
	if dL != 1 {
		goto U
	}
	dM = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dM+e<<2)), 0, 4))) = 1409310
	bG = 1
	o = f
	q = d
	h = e + bG
	r = bG
	s = g
	t = E
	goto b
O:
	dK = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = dK + -1
	o = f
	q = d
	h = e
	r = l
	s = 1
	t = E
	goto b
T:
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if dO != 45 {
		goto o
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	if (base.B2i32(bH == 0)|E)&1 != 0 {
		goto o
	}
	if bH == 45 {
		goto V
	}
	F = d
	am = e
	A = n + 1
	ab = 0
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l2
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if dP == 0 {
		goto q
	}
	bI = A + 1
	y = l2
	aM = 0
W:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if R == 0 {
		G = aM
		goto e
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if R != dQ {
		G = aM
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	bJ = aN & 127
	if bJ == 2 {
		goto X
	}
	if bJ == 11 {
		goto Y
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	aO = dR
Z:
	if 1 < u(aO+-1) {
		bO = F
		bP = ab
		goto r
	}
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))))
	if dX == 0 {
		goto aa
	}
	if (g^-1|base.B2i32(aN != 16))&1 != 0 {
		goto s
	}
	dY = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402636, 1))))
	if dY != 0 {
		goto s
	}
	Fn52183(m, 2, 57, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = 1
	*B(p.Add(a, k[33])) = b(d0)
s:
	aQ = F
	aR = 14844910
	ac = bI
ab:
	ek = *I(p.Add(a, v(u(y))+12))
	bV = Fn52370(m, y, ek, ac, 0, l6)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if bV != 0 {
		x = bV
		goto c
	}
	if l3 == 0 {
		an = aQ
		ao = aR
		aS = ac
		goto t
	}
	bW = *I(p.Add(a, v(u(c))+172))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	en = m.T0[l3].(func(*base.Module, i, i, i) i)(m, em, bW, ac)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en != 0 {
		goto u
	}
	an = aQ
	ao = aR
	aS = ac
t:
	ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 1, 1))))
	if ep != 0 {
		F = an
		A = ao + 1
		ab = aS
		goto p
	}
	eq = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = eq + -1
	o = f
	q = an
	h = am
	r = l
	s = g
	t = 0
	goto b
U:
	dN = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = dN + -1
	o = f
	q = d
	h = e
	r = 1
	s = g
	t = E
	goto b
u:
	x = 1
	goto c
v:
	x = 5
	goto c
ac:
	*I(p.Add(a, v(u(c))+160)) = 0
	if di&128 != 0 {
		goto ad
	}
	fb = *I(p.Add(a, v(u(z))+12))
	aF = fb
ae:
	do = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	if do != 0 {
		goto af
	}
	fg = *I(p.Add(a, v(u(z))+24))
	dp = fg & 127
	if w == 0 {
		goto ag
	}
	if dp == 2 {
		goto ah
	}
	fh = *I(p.Add(a, u(z)))
	fi = 0
	fj = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, v(u(c))+64)) = fj
	*I(p.Add(a, v(u(c))+68)) = fh
	fk = *I(p.Add(a, k[34]))
	m.T0[fk].(func(*base.Module, i, i, i))(m, 1, 70, c+64)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	x = 4
	goto c
ai:
	fa = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = fa + -1
	o = f
	q = d
	h = e
	r = l
	s = g
	t = 0
	goto b
w:
	x = 12
	goto c
d:
	z = *I(p.Add(a, v(u(c))+172))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	if di&127 != 11 {
		goto ac
	}
	*I(p.Add(a, v(u(c))+36)) = L
	e8 = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, v(u(c))+32)) = e8
	dj = 1
	dk = O & dj
	if dk != 0 {
		goto aj
	}
	dl = dj
ak:
	Fn52183(m, dl, 55, c+32)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if dk != 0 {
		goto ai
	}
	goto w
i:
	e6 = 0
	e7 = *I(p.Add(a, base.MemoryEA(m, 0, 14844904, 4)))
	L = D
	N = e6
	w = e7
	O = K
	goto d
x:
	e5 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e5 + -1
	o = f
	q = d
	h = e
	r = l
	s = g
	t = 0
	goto b
y:
	x = 2
	goto c
V:
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if eu != 0 {
		goto al
	}
	ev = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = ev + -1
	o = f
	q = d
	h = e
	r = l
	s = g
	t = 1
	goto b
o:
	if f != 0 {
		goto am
	}
	b7 = 0
an:
	et = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(et+e<<2)), 0, 4))) = n
	o = b7
	q = d
	h = e + 1
	r = l
	s = g
	t = E
	goto b
q:
	eb = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402628, 1))))
	if eb != 0 {
		goto ao
	}
	ec = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ed = 0
	ee = *I(p.Add(a, k[35]))
	*I(p.Add(a, v(u(c))+96)) = ee
	*I(p.Add(a, v(u(c))+100)) = ec
	ef = *I(p.Add(a, k[34]))
	m.T0[ef].(func(*base.Module, i, i, i))(m, 1, 69, c+96)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto y
ap:
	if G == 0 {
		goto q
	}
	an = F
	ao = A
	aS = ab
	goto t
e:
	bQ = *I(p.Add(a, v(u(c))+172))
	bR = bQ + 72
	*I(p.Add(a, v(u(c))+172)) = bR
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 72, 4)))
	if ea != 0 {
		y = bR
		aM = G
		goto W
	}
	goto ap
X:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	if bK != 0 {
		aO = bK
		goto Z
	}
	bL = 1
	dU = *I(p.Add(a, v(u(y))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 1))) = b(bL)
	if l3 == 0 {
		G = bL
		goto e
	}
	bM = 1
	dV = m.T0[l3].(func(*base.Module, i, i, i) i)(m, R, y, ab)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 0 {
		x = bM
		goto c
	}
	G = bM
	goto e
Y:
	*I(p.Add(a, v(u(c))+132)) = R
	dS = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, v(u(c))+128)) = dS
	Fn52183(m, 1, 56, c+128)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto w
r:
	aQ = bO
	aR = A
	ac = bP
	goto ab
aa:
	if aO != 1 {
		goto aq
	}
	if aN != 2 {
		goto ar
	}
	d1 = *I(p.Add(a, v(u(y))+12))
	d2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 1))) = b(d2)
ar:
	aP = 1
	if l3 == 0 {
		G = aP
		goto e
	}
	d3 = m.T0[l3].(func(*base.Module, i, i, i) i)(m, R, y, ab)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		G = aP
		goto e
	}
	x = aP
	goto c
aq:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if bN != 0 {
		goto as
	}
	*I(p.Add(a, v(u(c))+116)) = R
	d5 = 0
	d6 = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, v(u(c))+112)) = d6
	d7 = *I(p.Add(a, k[34]))
	m.T0[d7].(func(*base.Module, i, i, i))(m, 1, 72, c+112)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto v
as:
	d9 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d9 + -1
	bO = F + 4
	bP = bN
	goto r
ao:
	bS = A + -1
	eh = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 1))) = b(eh)
	ei = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ei+am<<2)), 0, 4))) = bS
	bT = am + 1
	bU = 0
	ej = i(*B(p.Add(a, k[36])))
	if ej == bU {
		o = f
		q = F
		h = bT
		r = l
		s = g
		t = bU
		goto b
	}
	am = bT
	A = 14844911
	goto p
am:
	ap = f
at:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if bX == 0 {
		b7 = ap
		goto an
	}
	er = Fn9471(m, bX, n)
	a = m.M
	if er != 0 {
		ap = ap + 4
		goto at
	}
	bY = *I(p.Add(a, u(l1)))
	bZ = bY + e<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4))) = n
	b0 = e + 1
	b1 = d + 4
	if b1 == aL {
		b6 = b0
		goto au
	}
	aT = bZ + 4
	aU = b1
	b2 = b0
av:
	es = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = es
	b3 = 4
	b4 = b2 + 1
	b5 = aU + b3
	if b5 != aL {
		aT = aT + b3
		aU = b5
		b2 = b4
		goto av
	}
	b6 = b4
au:
	bn = bY
	bo = b6
	goto l
al:
	H = n + 2
	aq = 3
aw:
	b8 = aq + 1
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+aq)), 0, 1))))
	if b9 == 46 {
		goto ax
	}
	if b9 != 0 {
		aq = b8
		goto aw
	}
ax:
	aV = n + b8
	ca = aV + -1
	cb = n + 1
	cc = cb
ay:
	aW = cc + 1
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	if cd == 61 {
		goto az
	}
	if cd != 0 {
		cc = aW
		goto ay
	}
az:
	ce = cb
aA:
	aX = ce + 1
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	cf = 32
	if ew|cf != cf {
		ce = aX
		goto aA
	}
	cg = c + 176
	if u(ca) < u(aW) {
		goto aB
	}
	a0 = cg
	a1 = H
z:
	ex = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))) = b(ex)
	J = a1
aC:
	T = 0
aD:
	a2 = T + 1
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+T)), 0, 1))))
	ey = base.B2i32(C == 61)
	if C == 61 {
		goto aE
	}
	if C != 0 {
		T = a2
		goto aD
	}
aE:
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))))
	if ez != 0 {
		goto aF
	}
	ad = J
	V = T
A:
	ae = J + a2
	if C == 61 {
		goto aG
	}
	ax = 0
aH:
	*I(p.Add(a, v(u(c))+172)) = l2
	cy = c + 172
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	if cA == 0 {
		goto B
	}
	ay = cz
	bb = cA
aI:
	if V == 0 {
		goto aJ
	}
	cB = V
	bc = bb
	bd = ad
aK:
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	if cC == 45 {
		goto aL
	}
	cD = cC
aM:
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 1))))
	if cE == 45 {
		goto aN
	}
	cF = cE
aO:
	if cD != cF {
		goto C
	}
	cG = 1
	cH = cB + -1
	if cH != 0 {
		cB = cH
		bc = bc + cG
		bd = bd + cG
		goto aK
	}
aJ:
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb+V)), 0, 1))))
	if eR != 0 {
		goto C
	}
	*I(p.Add(a, u(cy))) = ay
	cJ = 1
aP:
	if cJ == 0 {
		goto aQ
	}
	cK = 0
	L = ad
	N = cK
	w = ax
	O = cK
	goto d
aB:
	if u(aX) <= u(ca) {
		a0 = cg
		a1 = H
		goto z
	}
	ch = aq + -2
	ci = 511
	if u(ch) < u(ci) {
		goto aR
	}
	cj = ci
aS:
	aY = cj
	aZ = H
	ar = c + 176
aT:
	if aY != 0 {
		goto aU
	}
	a0 = ar
	a1 = aV
	goto z
aR:
	cj = ch
	goto aS
aV:
	J = aV
	goto aC
aU:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(ck)
	cl = 1
	if ck != 0 {
		aY = aY + -1
		aZ = aZ + cl
		ar = ar + cl
		goto aT
	}
	goto aV
aF:
	a3 = Fn9646(m, c+148, J)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cm = Fn7955(m, c+160, a3, 0, T, c+147)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto aW
	}
	eG = i(*S(p.Add(a, v(u(c))+159)))
	if -1 < eG {
		goto aX
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	eI = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, eH, eI&2147483647)
	a = m.M
aX:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4)))
	co = i(*S(p.Add(a, v(u(c))+171)))
	if co < 0 {
		goto aY
	}
	as = cm
aZ:
	a4 = Fn9478(m, as)
	a = m.M
	at = -32
a0:
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(k[37]))), 0, 4)))
	if a4 != eJ {
		goto D
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(k[38]))), 0, 4)))
	if a4 != 0 {
		goto a1
	}
	cv = 0
a2:
	if cv != 0 {
		goto D
	}
	a9 = J
	ba = T
a3:
	if -1 < co {
		ad = a9
		V = ba
		goto A
	}
	eQ = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, cn, eQ&2147483647)
	a = m.M
	ad = a9
	V = ba
	goto A
aW:
	eC = i(m.ExcTag)
	fX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))))
	if -1 < eD {
		goto a4
	}
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	eF = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, eE, eF&2147483647)
	a = m.M
a4:
	{
		m.ExcTag = u(eC)
		m.ExcVals[0] = v(fX)
		m.ExcPending = 1
	}
	goto a
aY:
	as = cn
	goto aZ
a5:
	if C != 61 {
		goto a6
	}
	cx = J - n + a2 + -3
a7:
	a9 = H
	ba = cx
	goto a3
D:
	cw = at + 8
	if cw != 0 {
		at = cw
		goto a0
	}
	goto a5
a1:
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if cq == 0 {
		cu = cp
		goto a8
	}
	a5 = as + 1
	U = cp
	a6 = a4 + -1
	a7 = cq
a9:
	au = a7 & 255
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if a8 == 0 {
		av = U
		aw = au
		goto j
	}
	if a6 == 0 {
		av = U
		aw = au
		goto j
	}
	if a7&255 == a8 {
		goto ba
	}
	eK = Fn9245(m, au)
	a = m.M
	eL = Fn9245(m, a8)
	a = m.M
	if eK != eL {
		av = U
		aw = au
		goto j
	}
ba:
	cr = 1
	cs = U + cr
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	if ct != 0 {
		a5 = a5 + cr
		U = cs
		a6 = a6 + -1
		a7 = ct
		goto a9
	}
	cu = cs
a8:
	av = cu
	aw = 0
j:
	eM = Fn9245(m, aw)
	a = m.M
	eN = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	eO = Fn9245(m, eN)
	a = m.M
	cv = eM - eO
	goto a2
a6:
	eP = Fn9478(m, H)
	a = m.M
	cx = eP
	goto a7
aG:
	ax = ae
	goto aH
aQ:
	cL = 0
	W = ad
	az = V
	X = cL
	aA = cL
bb:
	cM = X << 2
	be = *I(p.Add(a, base.MemoryEA(m, v(u(cM+i(k[39]))), 0, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(cM+i(k[40]))), 0, 4)))
	aB = 0
bc:
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(eS+aB)), 0, 1))))
	if cN == 45 {
		goto bd
	}
	cO = cN
be:
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+aB)), 0, 1))))
	if cP == 45 {
		goto bf
	}
	cQ = cP
bg:
	if cO != cQ {
		bi = W
		bj = az
		bk = X
		af = aA
		goto E
	}
	cR = aB + 1
	if be != cR {
		aB = cR
		goto bc
	}
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+be)), 0, 1))))
	if cS == 45 {
		goto bh
	}
	if cS != 95 {
		bi = W
		bj = az
		bk = X
		af = aA
		goto E
	}
bh:
	K = base.B2i32(X == 4) | aA
	cT = be + 1
	D = W + cT
	aC = az - cT
	cU = c + 172
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4)))
	if cW == 0 {
		goto F
	}
	aD = cV
	bf = cW
bi:
	if aC == 0 {
		goto bj
	}
	cX = aC
	bg = bf
	bh = D
bk:
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	if cY == 45 {
		goto bl
	}
	cZ = cY
bm:
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	if c0 == 45 {
		goto bn
	}
	c1 = c0
bo:
	if cZ != c1 {
		goto G
	}
	c2 = 1
	c3 = cX + -1
	if c3 != 0 {
		cX = c3
		bg = bg + c2
		bh = bh + c2
		goto bk
	}
bj:
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf+aC)), 0, 1))))
	if eT != 0 {
		goto G
	}
	*I(p.Add(a, u(cU))) = aD
	c5 = 1
bp:
	if c5 != 0 {
		goto bq
	}
	bi = D
	bj = aC
	bk = -1
	af = K
E:
	c6 = bk + 1
	if c6 != 5 {
		W = bi
		az = bj
		X = c6
		aA = af
		goto bb
	}
	eU = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402628, 1))))
	if eU != 1 {
		goto br
	}
	eV = *I(p.Add(a, u(l1)))
	c7 = 0
	aE = c7
	c8 = e
bs:
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(eV+e<<2+aE)), 0, 4))) = eW
	c9 = c8 + 1
	da = aE + 4
	if u(d+da) <= u(d) {
		aE = da
		c8 = c9
		goto bs
	}
	o = f
	q = d
	h = c9
	r = l
	s = g
	t = c7
	goto b
B:
	cJ = 0
	goto aP
C:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 72, 4)))
	if cI != 0 {
		ay = ay + 72
		bb = cI
		goto aI
	}
	goto B
aL:
	cD = 95
	goto aM
aN:
	cF = 95
	goto aO
br:
	df = 1
	dg = af & df
	if dg != 0 {
		goto bt
	}
	bl = df
bu:
	dh = *I(p.Add(a, k[34]))
	if C != 61 {
		goto bv
	}
	*I(p.Add(a, u(c))) = H
	m.T0[dh].(func(*base.Module, i, i, i))(m, bl, 67, c)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if dg != 0 {
		goto x
	}
	x = 7
	goto c
bq:
	switch X {
	case 0, 1:
		goto bw
	case 2:
		goto bx
	case 3:
		L = D
		N = 1
		w = ax
		O = K
		goto d
	default:
		db = ax
	}
by:
	L = D
	N = 0
	w = db
	O = K
	goto d
bd:
	cO = 95
	goto be
bf:
	cQ = 95
	goto bg
F:
	c5 = 0
	goto bp
G:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 72, 4)))
	if c4 != 0 {
		aD = aD + 72
		bf = c4
		goto bi
	}
	goto F
bl:
	cZ = 95
	goto bm
bn:
	c1 = 95
	goto bo
bx:
	dc = 14844908
	dd = 0
	if C != 61 {
		L = D
		N = dd
		w = dc
		O = K
		goto d
	}
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if eZ != 48 {
		L = D
		N = dd
		w = dc
		O = K
		goto d
	}
	e0 = 0
	e1 = *I(p.Add(a, base.MemoryEA(m, 0, 14844904, 4)))
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+1)), 0, 1))))
	if e2 != 0 {
		goto bz
	}
	de = e1
bA:
	L = D
	N = e0
	w = de
	O = K
	goto d
bw:
	if C != 61 {
		goto i
	}
	eX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if eX != 48 {
		goto i
	}
	eY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+1)), 0, 1))))
	if eY != 0 {
		goto i
	}
	db = 14844908
	goto by
bz:
	de = 14844908
	goto bA
bt:
	bl = 2
	goto bu
bv:
	*I(p.Add(a, v(u(c))+16)) = H
	m.T0[dh].(func(*base.Module, i, i, i))(m, bl, 68, c+16)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if (l5|af)&1 != 0 {
		goto x
	}
	goto y
aj:
	dl = 2
	goto ak
ad:
	dm = c + 176
	fc = Fn9478(m, dm)
	a = m.M
	fd = *I(p.Add(a, base.MemoryEA(m, 0, 18402632, 4)))
	fe = m.T0[fd].(func(*base.Module, i, i, i, i) i)(m, dm, fc, z, c+160)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	dn = *I(p.Add(a, v(u(c))+160))
	if dn != 0 {
		x = dn
		goto c
	}
	aF = fe
	goto ae
f:
	dv = Fn52370(m, z, aF, Z, N, l6)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if dv != 0 {
		x = dv
		goto c
	}
	if l3 == 0 {
		goto bB
	}
	dw = *I(p.Add(a, v(u(c))+172))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 4, 4)))
	fT = m.T0[l3].(func(*base.Module, i, i, i) i)(m, fS, dw, Z)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if fT != 0 {
		goto u
	}
bB:
	fV = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = fV + -1
	o = f
	q = ah
	h = e
	r = l
	s = g
	t = 0
	goto b
af:
	if do != 2 {
		Y = d
		P = w
		goto k
	}
	if w != 0 {
		Y = d
		P = w
		goto k
	}
	if bE == 0 {
		goto bC
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if du != 0 {
		goto bD
	}
bC:
	fH = *I(p.Add(a, u(z)))
	fI = 0
	fJ = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, v(u(c))+80)) = fJ
	*I(p.Add(a, v(u(c))+84)) = fH
	fK = *I(p.Add(a, k[34]))
	m.T0[fK].(func(*base.Module, i, i, i))(m, 1, 71, c+80)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto v
H:
	if l3 == 0 {
		goto I
	}
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, 0, 14844904, 4)))
	if ds != 0 {
		goto bE
	}
	dt = fB
bF:
	fC = m.T0[l3].(func(*base.Module, i, i, i) i)(m, fA, ag, dt)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		goto I
	}
	x = 13
	goto c
ah:
	fn = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = fn + -1
	dr = 0
	*B(p.Add(a, v(u(c))+160)) = b(dr)
	if l6 == dr {
		goto bG
	}
	fo = Fn52372(m, w, c+160)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	bm = fo
bH:
	fs = i(*B(p.Add(a, v(u(c))+160)))
	if fs != 1 {
		goto bI
	}
	ft = *I(p.Add(a, v(u(c))+172))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 4)))
	fv = 0
	fw = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, v(u(c))+48)) = fw
	*I(p.Add(a, v(u(c))+52)) = fu
	*I(p.Add(a, v(u(c))+56)) = w
	fx = *I(p.Add(a, k[34]))
	m.T0[fx].(func(*base.Module, i, i, i))(m, 2, 73, c+48)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	o = f
	q = d
	h = e
	r = l
	s = g
	t = fv
	goto b
ag:
	if dp != 2 {
		ah = d
		Z = 0
		goto f
	}
	dq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))) = b(dq)
	fm = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = fm + -1
	ag = z
	ds = dq
	goto H
bG:
	fq = Fn52373(m, w, c+160)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bm = fq
	goto bH
bI:
	*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))) = b(bm)
	fz = *I(p.Add(a, v(u(c))+172))
	ag = fz
	ds = bm
	goto H
I:
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 56, 4)))
	Fn52358(m, fE, fF)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	o = f
	q = d
	h = e
	r = l
	s = g
	t = 0
	goto b
bE:
	dt = 14844908
	goto bF
k:
	fN = *I(p.Add(a, v(u(z))+24))
	if (g^-1|base.B2i32(fN != 16))&1 != 0 {
		ah = Y
		Z = P
		goto f
	}
	if P == 0 {
		ah = Y
		Z = P
		goto f
	}
	fO = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402636, 1))))
	if fO != 0 {
		ah = Y
		Z = P
		goto f
	}
	Fn52183(m, 2, 57, 0)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = 1
	*B(p.Add(a, k[33])) = b(fQ)
	ah = Y
	Z = P
	goto f
bD:
	fM = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = fM + -1
	Y = d + 4
	P = du
	goto k
}
func Fn53487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var a7, c, g, s, a8, a9, ba, bb, bc, an, bd, be, l, o, bf, ao i
	var bg, ap, q, h, r, aq, bh, C, bi, ar, as, t, w, bj, S, bk i
	var at, n, bl, e, bm, au, T, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var V, bw, bx, by, bz, bA, bB, bC, D, W, bD, bE, bF, bG, av, bH i
	var aw, ax, X, ay, az, aA, Y, bI, bJ, bK, bL, bM, bN, bO, E, bP i
	var x, bQ, bR, bS, bT, aB, aC, bU, bV, bW, bX, Z, bY, bZ, b0, b1 i
	var b2, b3, b4, b5, b6, b7, aa, aD, b8, b9, ca, cb, cc, cd, ce, cf i
	var cg, ch, aE, ci, cj, ck, aF, cl, cm, cn, co, cp, cq, cr, f, cs i
	var F, ct, aG, cu, cv, cw, cx, cy, cz, ab, cA, cB, cC, cD, cE, cF i
	var cG, aH, cH, cI, ac, cJ, cK, cL, cM, cN, cO, cP, cQ, aI, cR, cS i
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, aJ, ad i
	var c7, c8, y, c9, G, ae, af, aK, aL, da, aM, db, dc, dd, de, df i
	var dg, dh, di, aN, aO, K, dj, z, dk, dl, dm, dn, aP, aQ, do, dp i
	var dq, dr, ds, dt, ag, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE i
	var dF, ah, dG, ai, aj, dH, dI, dJ, dK, dL, dM, dN, aR, dO, dP, L i
	var dQ, dR, aS, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, aT, d2, d3 i
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej i
	var N, ek, el, aU, em, aV, aW, en, eo, O, ep, eq, er, aX, es, P i
	var ak, al, aY, aZ, et, a0, a1, eu, ev, ew, ex, ey, ez, eA, a2, eB i
	var eC, eD, Q, eE, eF, R, eG, am, eH, eI, a3, eJ, eK, eL, eM, eN i
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 i
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, A, fh, fi i
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, d i
	var fu, fv, fw, a4, a5, a6, fx j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, bd, bB, bN, bQ, bS, bU, bW, bZ, b1, b3, b6, cp, cy, cV, c5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c7, dh, dk, dm, do, dq, dv, dx, dz, dC, dW, d6, eh, eB, eH, eK
	_, _, _, _, _, _ = eM, eP, fe, fo, fq, fs
	a7 = m.G0
	c = a7 - 224
	m.G0 = c
	base.MemoryCopy(m, c+184, l1, i(40))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	if g&16 != 0 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
	s = 21
z:
	if g&1 == 0 {
		goto A
	}
	a8 = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 18472076, 4)))
	*I(p.Add(a, k[41])) = a9 + l6
	if l2 != 0 {
		l = g
		o = s
		goto e
	}
	ba = i(*B(p.Add(a, k[42])))
	if ba&1 != 0 {
		l = g
		o = s
		goto e
	}
	*I(p.Add(a, v(u(c))+36)) = 7631
	*I(p.Add(a, v(u(c))+32)) = 512239
	fu = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = fu
	bb = Fn56599(m, l3, l4, c+8, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		l = g
		o = 21
		goto e
	}
	an = g & -81
	*I(p.Add(a, v(u(c))+188)) = an
	l = an
	o = 22
e:
	Fn53366(m, l0, 7673)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if ao != 0 {
		goto B
	}
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	e = bg
m:
	if e == 0 {
		goto C
	}
	if l2 != 0 {
		goto h
	}
	if l&1 == 0 {
		goto h
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 1))))
	if bm != 1 {
		goto h
	}
C:
	au = 0
	if l8 == au {
		V = au
		goto n
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 80, 4)))
	if T == 0 {
		goto D
	}
	bn = *I(p.Add(a, u(l8)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	if bn != bo {
		goto E
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 88, 4)))
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(24), 4)))))
	if u(bq) < u(bp) {
		goto F
	}
	br = *I(p.Add(a, v(u(l8))+88))
	bs = *I(p.Add(a, v(u(l8))+80))
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bs, i(24), 4)))))
	if br != bt {
		V = 1
		goto n
	}
	bu = *I(p.Add(a, v(u(l8))+80))
	bv = base.AtomicLoad32_8u(m, bu, i(32))
	if bv == 1 {
		goto G
	}
	V = 0
n:
	bw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(bw))
	bx = base.AtomicLoad32_8u(m, l0, i(116))
	if bx != 1 {
		goto H
	}
	by = 0
	base.AtomicStore32_8(m, l0, i(116), by)
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 0
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = bC + 1
H:
	D = 43
	if e != 0 {
		d = D
		goto b
	}
	W = *I(p.Add(a, v(u(c))+188))
	if V^1|base.B2i32(W&2 == 0) != 0 {
		goto I
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 80, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 20, 4)))
	bF = *I(p.Add(a, u(l3)))
	if bE == bF {
		d = 122
		goto b
	}
	Fn58989(m, 1469941, 512239, 7690)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 224
	return d
J:
	fs = Fn59015(m, E)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	d = D
	goto b
K:
	fq = Fn59015(m, K)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	d = aN
	goto b
i:
	if l2 == 0 {
		d = A
		goto b
	}
	Fn53366(m, l0, 7903)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Fn53403(m, l0, f, c+184)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(fj))
	fk = base.AtomicLoad32_8u(m, l0, i(116))
	if fk != 1 {
		d = A
		goto b
	}
	fl = 0
	base.AtomicStore32_8(m, l0, i(116), fl)
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, fm)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = 0
	fp = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = fp + 1
	d = A
	goto b
o:
	fg = 0
	*B(p.Add(a, v(u(f))+80)) = b(fg)
	A = 10
	goto i
L:
	fe = Fn59015(m, R)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto o
M:
	if Q == 10 {
		A = Q
		goto i
	}
	fc = *I(p.Add(a, v(u(c))+188))
	if fc&4 != 0 {
		A = Q
		goto i
	}
	Fn58989(m, 795240, 512239, 7897)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn58989(m, 1468496, 512239, 7610)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	s = 24
	goto z
A:
	if g&2 == 0 {
		l = g
		o = s
		goto e
	}
	bd = 0
	be = *I(p.Add(a, base.MemoryEA(m, 0, 18470484, 4)))
	*I(p.Add(a, k[44])) = be + l6
	l = g
	o = s
	goto e
a:
	return 0
B:
	*I(p.Add(a, v(u(c))+32)) = ao
	ap = l0 + 4
	q = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if h == q {
		n = q
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	aq = base.I32_popcnt(h)
	if 1 < u(aq) {
		goto N
	}
	C = (h + -1) & r
p:
	bi = *I(p.Add(a, u(ap)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bi+C<<2)), 0, 4)))
	if ar == 0 {
		n = q
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if as == 0 {
		n = q
		goto f
	}
	t = as
O:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if r == w {
		goto P
	}
	if 1 < u(aq) {
		goto Q
	}
	S = w & (h + -1)
q:
	if S != C {
		n = q
		goto f
	}
R:
	at = *I(p.Add(a, u(t)))
	if at != 0 {
		t = at
		goto O
	}
	n = q
f:
	if n == 0 {
		e = 0
		goto m
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	e = bl
	goto m
N:
	if u(r) < u(h) {
		C = r
		goto p
	}
	bh = base.I32_rem_u_s(r, h)
	C = bh
	goto p
P:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if bk != r {
		goto R
	}
	n = t
	goto f
Q:
	if u(w) < u(h) {
		S = w
		goto q
	}
	bj = base.I32_rem_u_s(w, h)
	S = bj
	goto q
D:
	Fn58989(m, 206898, 340107, 1242)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn58989(m, 457346, 340107, 1243)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn58989(m, 1467504, 340107, 1244)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn58989(m, 1470847, 340107, 1246)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l8 == 0 {
		goto r
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 80, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 4)))
	b8 = *I(p.Add(a, u(l3)))
	if aD != b8 {
		goto S
	}
	if l&2 == 0 {
		aE = aa
		goto T
	}
	b9 = *I(p.Add(a, u(l8)))
	if b9 != aD {
		goto U
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 88, 4)))
	cb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aa, i(24), 4)))))
	if u(cb) < u(ca) {
		goto V
	}
	cc = *I(p.Add(a, v(u(l8))+88))
	cd = *I(p.Add(a, v(u(l8))+80))
	ce = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cd, i(24), 4)))))
	if cc != ce {
		goto W
	}
	cf = *I(p.Add(a, v(u(l8))+80))
	cg = base.AtomicLoad32_8u(m, cf, i(32))
	if cg != 0 {
		goto X
	}
	ch = *I(p.Add(a, v(u(l8))+80))
	aE = ch
T:
	if aE == e {
		goto r
	}
	Fn58989(m, 440913, 512239, 7729)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if W&128 != 0 {
		d = D
		goto b
	}
	av = *I(p.Add(a, u(l3)))
	Fn53366(m, l0, 902)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if aw == ax {
		Y = 0
		goto s
	}
	X = aw
Y:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	az = base.B2i32(ay == av)
	if ay == av {
		Y = az
		goto s
	}
	aA = X + 8
	if aA != ax {
		X = aA
		goto Y
	}
	Y = az
s:
	bI = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(bI))
	bJ = base.AtomicLoad32_8u(m, l0, i(116))
	if bJ != 1 {
		goto Z
	}
	bK = 0
	base.AtomicStore32_8(m, l0, i(116), bK)
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = 0
	bO = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = bO + 1
Z:
	if Y != 0 {
		d = D
		goto b
	}
	E = Fn52838(m, c+32, 1, 12155)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 11150416
	x = E + 4
	bQ = Fn9639(m, x, 439743, 32)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	bS = Fn9639(m, x, 1544335, 33)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto d
	}
	aB = W & 1
	if aB != 0 {
		goto aa
	}
	aC = 373731
ab:
	bU = Fn9639(m, x, aC, aB^5)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto d
	}
	bW = Fn9639(m, x, 1545578, 8)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto d
	}
	Z = Fn59032(m, x, l3)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto d
	}
	bZ = Fn9639(m, Z, 1542333, 14)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto d
	}
	b1 = Fn8123(m, Z, l6)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	b3 = Fn9639(m, Z, 143606, 6)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		goto J
	}
d:
	b5 = i(m.ExcTag)
	fv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = Fn59015(m, E)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(fv)
		m.ExcPending = 1
	}
	goto a
aa:
	aC = 492509
	goto ab
S:
	Fn58989(m, 1469941, 512239, 7723)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn58989(m, 457346, 340107, 1243)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn58989(m, 1467504, 340107, 1244)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = cr
	f = Fn53486(m, e, c+28)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if f != 0 {
		goto ac
	}
	F = *I(p.Add(a, v(u(c))+188))
	if F&128 == 0 {
		goto ad
	}
	ct = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(ct))
	aG = 11
	cu = base.AtomicLoad32_8u(m, l0, i(116))
	if cu != 1 {
		d = aG
		goto b
	}
	cv = 0
	base.AtomicStore32_8(m, l0, i(116), cv)
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = 0
	cz = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = cz + 1
	d = aG
	goto b
W:
	ck = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(ck))
	aF = 122
	cl = base.AtomicLoad32_8u(m, l0, i(116))
	if cl != 1 {
		d = aF
		goto b
	}
	cm = 0
	base.AtomicStore32_8(m, l0, i(116), cm)
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 0
	cq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = cq + 1
	d = aF
	goto b
X:
	Fn58989(m, 1470847, 340107, 1246)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn58989(m, 206898, 340107, 1242)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn58989(m, 457346, 340107, 1243)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn58989(m, 1467504, 340107, 1244)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn58989(m, 1469941, 512239, 7748)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cX = Fn53402(m, l0, f)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX != 0 {
		goto ai
	}
	cZ = base.AtomicLoad32_8u(m, e, i(32))
	if cZ != 1 {
		goto aj
	}
	c0 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(c0))
	c1 = base.AtomicLoad32_8u(m, l0, i(116))
	if c1 != 1 {
		goto ak
	}
	c2 = 0
	base.AtomicStore32_8(m, l0, i(116), c2)
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = 0
	c6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = c6 + 1
ak:
	aJ = 43
	if l2 != 0 {
		d = aJ
		goto b
	}
	ad = 0
	c7 = Fn53765(m, l8, ad, ad, ad)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d = aJ
	goto b
ad:
	if l8 == 0 {
		ac = F
		goto t
	}
	if F&2 == 0 {
		ac = F
		goto t
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 80, 4)))
	if ab == 0 {
		goto ae
	}
	cA = *I(p.Add(a, u(l8)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	if cA != cB {
		goto af
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 88, 4)))
	cD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(24), 4)))))
	if u(cD) < u(cC) {
		goto ag
	}
	cE = *I(p.Add(a, v(u(l8))+88))
	cF = *I(p.Add(a, v(u(l8))+80))
	cG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cF, i(24), 4)))))
	aH = *I(p.Add(a, v(u(l8))+80))
	if cE != cG {
		goto al
	}
	cH = base.AtomicLoad32_8u(m, aH, i(32))
	if cH != 0 {
		goto am
	}
	cI = *I(p.Add(a, v(u(c))+188))
	ac = cI
t:
	cJ = *I(p.Add(a, v(u(l3))+4))
	cK = *I(p.Add(a, u(l3)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Fn53488(m, cJ, cK, cL, l5, l6, ac&1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 20, 4)))
	cP = *I(p.Add(a, u(l3)))
	if cO != cP {
		goto ah
	}
	cQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(cQ))
	aI = 122
	cR = base.AtomicLoad32_8u(m, l0, i(116))
	if cR != 1 {
		d = aI
		goto b
	}
	cS = 0
	base.AtomicStore32_8(m, l0, i(116), cS)
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, cT)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = 0
	cW = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = cW + 1
	d = aI
	goto b
am:
	Fn58989(m, 1470847, 340107, 1246)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	ah = *I(p.Add(a, v(u(c))+28))
	if u(ah) < u(dF) {
		goto u
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if dG == 0 {
		goto u
	}
	ai = *I(p.Add(a, v(u(c))+188))
	if l8 == 0 {
		L = ai
		goto v
	}
	if ai&2 == 0 {
		L = ai
		goto v
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 80, 4)))
	if aj == 0 {
		goto an
	}
	dH = *I(p.Add(a, u(l8)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	if dH != dI {
		goto ao
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 88, 4)))
	dK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aj, i(24), 4)))))
	if u(dK) < u(dJ) {
		goto ap
	}
	dL = *I(p.Add(a, v(u(l8))+88))
	dM = *I(p.Add(a, v(u(l8))+80))
	dN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, dM, i(24), 4)))))
	aR = *I(p.Add(a, v(u(l8))+80))
	if dL != dN {
		goto aq
	}
	dO = base.AtomicLoad32_8u(m, aR, i(32))
	if dO != 0 {
		goto ar
	}
	dP = *I(p.Add(a, v(u(c))+188))
	L = dP
v:
	if L&128 == 0 {
		goto as
	}
	Fn53403(m, l0, f, c+184)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(dR))
	aS = 11
	dS = base.AtomicLoad32_8u(m, l0, i(116))
	if dS != 1 {
		d = aS
		goto b
	}
	dT = 0
	base.AtomicStore32_8(m, l0, i(116), dT)
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, dU)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = 0
	dX = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = dX + 1
	d = aS
	goto b
aj:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if y == 0 {
		goto g
	}
	if u(y+50800016) < 50800000 {
		goto g
	}
	c9 = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if G == c9 {
		goto at
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	af = *I(p.Add(a, u(G)))
	if ae != af {
		goto au
	}
	aM = 0
av:
	if aM != 0 {
		goto g
	}
at:
	if u(y+51200015) < 399999 {
		goto g
	}
	db = *I(p.Add(a, k[45]))
	if y == db {
		goto g
	}
	dc = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(dc))
	dd = base.AtomicLoad32_8u(m, l0, i(116))
	if dd != 1 {
		goto aw
	}
	de = 0
	base.AtomicStore32_8(m, l0, i(116), de)
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, df)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = 0
	di = *I(p.Add(a, k[43]))
	*I(p.Add(a, k[43])) = di + 1
aw:
	aN = 43
	aO = *I(p.Add(a, v(u(c))+188))
	if aO&128 != 0 {
		d = aN
		goto b
	}
	K = Fn52838(m, c+32, 1, 12157)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 11150416
	z = K + 4
	dk = Fn9639(m, z, 538396, 66)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	dm = Fn9639(m, z, 1544369, 17)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto c
	}
	aP = aO & 1
	if aP != 0 {
		goto ax
	}
	aQ = 373731
ay:
	do = Fn9639(m, z, aQ, aP^5)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto c
	}
	dq = Fn9639(m, z, 1545578, 8)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto c
	}
	ds = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+24)) = ds
	dt = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(c))+20)) = dt
	ag = Fn59032(m, z, c+20)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	dv = Fn9639(m, ag, 1542333, 14)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	dx = Fn8123(m, ag, l6)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto c
	}
	dz = Fn9639(m, ag, 143606, 6)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto c
	}
	goto K
g:
	Fn58989(m, 0, 512239, 7795)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aK = Fn9494(m, af, y, (ae-af)>>2)
	a = m.M
	if aK != 0 {
		goto az
	}
	aL = ae
aA:
	da = *I(p.Add(a, v(u(G))+4))
	aM = base.B2i32(aL != da)
	goto av
az:
	aL = aK
	goto aA
c:
	dB = i(m.ExcTag)
	fw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dC = Fn59015(m, K)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	{
		m.ExcTag = u(dB)
		m.ExcVals[0] = v(fw)
		m.ExcPending = 1
	}
	goto a
ax:
	aQ = 492509
	goto ay
an:
	Fn58989(m, 206898, 340107, 1242)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn58989(m, 457346, 340107, 1243)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn58989(m, 1467504, 340107, 1244)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn58989(m, 1469941, 512239, 7803)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ec = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(ec))
	ed = base.AtomicLoad32_8u(m, l0, i(116))
	if ed != 1 {
		goto aC
	}
	ee = 0
	base.AtomicStore32_8(m, l0, i(116), ee)
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = 0
	ei = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = ei + 1
aC:
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	N = ej & 131071
	ek = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 2))))
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+6)), 0, 1))))
	aU = ek | el<<16
	if aU&131072 != 0 {
		goto aD
	}
	if N != aU&131071 {
		goto aE
	}
aD:
	em = *I(p.Add(a, v(u(f))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if u(aV) < u(l6) {
		goto aF
	}
	aW = aV
aG:
	en = base.I32_div_u_s(l5+N+aW+-1, N)
	if u(em-ah) < u(en) {
		goto aH
	}
	if l6&511 != 0 {
		goto aI
	}
	if l5&511 != 0 {
		goto aJ
	}
	eo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 1))) = b(eo)
	O = *I(p.Add(a, v(u(c))+188))
	*I(p.Add(a, v(u(c))+188)) = O & -257
	if O&16 != 0 {
		goto aK
	}
	if O&2 == 0 {
		goto aL
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 284, 4)))
	if ep == 1 {
		goto w
	}
aL:
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 4)))
	if eq == 0 {
		goto w
	}
	er = *I(p.Add(a, v(u(l3))+4))
	if er != 0 {
		goto aM
	}
w:
	a4 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 8))) = a4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 8))) = a4
j:
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	*I(p.Add(a, v(u(c))+184)) = ey
	ez = *I(p.Add(a, v(u(f))+4))
	eA = *I(p.Add(a, v(u(f))+12))
	a2 = *I(p.Add(a, u(l3)))
	eB = 0
	eC = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	eD = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	Q = Fn57646(m, c+184, o, ez, eA, l7, base.I64_extend_i32_u(N)*base.I64_extend_i32_u(ah)+base.I64_extend_i32_u(l5), l6, base.B2i32(u(a2+50800016) < 4294567297)&base.B2i32(a2 != eC)&eD, f, l8)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if Q != 102 {
		goto M
	}
	eF = i(*B(p.Add(a, v(u(f))+80)))
	if eF != 1 {
		goto o
	}
	R = Fn52838(m, c+32, 2, 12158)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 11150336
	am = R + 4
	eH = Fn9639(m, am, 1495981, 23)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto k
	}
	a3 = *I(p.Add(a, v(u(f))+4))
	eJ = Fn9478(m, a3)
	a = m.M
	eK = Fn9639(m, am, a3, eJ)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto k
	}
	eM = Fn9639(m, am, 1498852, 1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto k
	}
	goto L
as:
	d8 = *I(p.Add(a, v(u(l3))+4))
	d9 = *I(p.Add(a, u(l3)))
	ea = *I(p.Add(a, v(u(e))+16))
	Fn53488(m, d8, d9, ea, l5, l6, L&1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 20, 4)))
	d0 = *I(p.Add(a, u(l3)))
	if dZ != d0 {
		goto aB
	}
	d1 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(d1))
	aT = 122
	d2 = base.AtomicLoad32_8u(m, l0, i(116))
	if d2 != 1 {
		d = aT
		goto b
	}
	d3 = 0
	base.AtomicStore32_8(m, l0, i(116), d3)
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, d4)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = 0
	d7 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = d7 + 1
	d = aT
	goto b
ar:
	Fn58989(m, 1470847, 340107, 1246)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn58989(m, 1468164, 512239, 7832)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn58989(m, 1467905, 512239, 7842)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aW = l6
	goto aG
aI:
	Fn58989(m, 1086653, 512239, 7844)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn58989(m, 1086274, 512239, 7845)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn58989(m, 1468496, 512239, 7556)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	aX = *I(p.Add(a, v(u(e))+20))
	if u(aX+50800016) < 50800000 {
		a1 = 0
		goto aN
	}
	es = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if P == es {
		goto l
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	al = *I(p.Add(a, u(P)))
	if ak != al {
		goto aO
	}
	a0 = 0
aP:
	a1 = a0 ^ 1
aN:
	if a1 != 0 {
		goto l
	}
	eu = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514192, 1))))
	if eu&1 != 0 {
		goto l
	}
	if O&2 != 0 {
		a5 = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 8))) = a5
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 8))) = a5
		goto j
	}
l:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if ev == 0 {
		goto aQ
	}
	a6 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+196)), 0, 8))) = a6
	*J(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 8))) = a6
	goto j
aO:
	aY = Fn9494(m, al, aX, (ak-al)>>2)
	a = m.M
	if aY != 0 {
		goto aR
	}
	aZ = ak
aS:
	et = *I(p.Add(a, v(u(P))+4))
	a0 = base.B2i32(aZ != et)
	goto aP
aR:
	aZ = aY
	goto aS
aQ:
	*I(p.Add(a, v(u(c))+200)) = e + 216
	ew = *I(p.Add(a, v(u(e))+212))
	*I(p.Add(a, v(u(c))+196)) = ew
	*I(p.Add(a, v(u(c))+208)) = e + 252
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	*I(p.Add(a, v(u(c))+204)) = ex
	goto j
k:
	eO = i(m.ExcTag)
	fx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eP = Fn59015(m, R)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(eO)
		m.ExcVals[0] = v(fx)
		m.ExcPending = 1
	}
	goto a
}
func Fn54423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var a7, d0, c, e, d1, f, d2, a8, d3, a9, o, d4, ba, aM, d5, d6 i
	var d7, bb, w, bc, d8, bd, d9, be, bf, W, bg, ea, bh, G, bi, bj i
	var bk, bl, eb, X, Y, ec, x, bm, bn, bo, bp, bq, K, ed, br, bs i
	var bt, bu, ee, ef, bv, eg, bw, Z, bx, by, bz, r, aN, aa, L, aO i
	var eh, ei, aP, bA, bB, bC, bD, bE, aQ, bF, ej, bG, bH, bI, bJ, ab i
	var aR, ek, el, bK, em, bL, bM, en, ac, bN, bO, bP, bQ, aS, eo, bR i
	var bS, bT, bU, ad, aT, ep, eq, bV, er, bW, bX, bY, aU, ae, af, n i
	var ag, bZ, es, et, eu, ev, ew, ex, ey, ez, y, b0, eA, eB, b1, eC i
	var eD, eE, eF, eG, b2, b3, b4, g, eH, eI, b5, eJ, eK, aV, eL, b6 i
	var eM, b7, eN, eO, b8, eP, b9, eQ, eR, eS, eT, eU, N, ah, O, aW i
	var eV, eW, aX, ca, cb, cc, cd, ce, aY, cf, eX, cg, ch, ci, cj, ai i
	var aZ, eY, eZ, ck, e0, cl, cm, e1, aj, cn, co, cp, cq, a0, e2, cr i
	var cs, ct, cu, ak, a1, e3, e4, cv, e5, cw, cx, cy, e6, e7, e8, cz i
	var e9, fa, fb, fc, al, cA, cB, cC, am, cD, cE, cF, fd, fe, ff, fg i
	var a2, cG, cH, cI, cJ, an, ao, fh, z, fi, cK, fj, cL, fk, fl, s i
	var cM, cN, fm, fn, cO, fo, cP, cQ, cR, cS, fp, ap, aq, fq, A, cT i
	var fr, fs, t, ft, cU, fu, cV, fv, fw, fx, fy, fz, cW, fA, fB, a3 i
	var P, fC, cX, ar, fD, fE, cY, fF, cZ, as, c0, c1, c2, fG, c3, fH i
	var c4, Q, c5, c6, c7, c8, fI, R, at, fJ, C, au, l, c9, av, fK i
	var fL, da, fM, db, aw, dc, dd, de, fN, df, dg, dh, di, fO, T, ax i
	var fP, E, ay, V, q, fQ, dj, fR, dk, dl, dm, dn, do, az, aA, fS i
	var F, dp, fT, fU, dq, fV, fW, aB, dr, fX, a4, ds, fY, fZ, f0, a5 i
	var dt, f1, a6, du, f2, aC, dv, dw, dx, aD, dy, dz, dA, f3, f4, f5 i
	var f6, aE, dB, dC, dD, aF, dE, dF, dG, f7, f8, f9, ga, aG, dH, dI i
	var dJ, aH, dK, dL, dM, gb, gc, gd, ge, aI, dN, dO, dP, aJ, dQ, dR i
	var dS, gf, gg, gh, gi, aK, dT, dU, dV, aL, dW, dX, dY, gj, gk, gl i
	var gm i
	var dZ, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy j
	var gz, gA, gB, gC d
	_, _, _, _, _, _, _, _, _, _, _ = e6, fe, fw, fA, fV, fZ, f4, f8, gc, gg, gk
	a7 = 0
	d0 = m.G0
	c = d0 - 352
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 4))) = a7
	*I(p.Add(a, v(u(c))+304)) = a7
	d1 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < d2 {
		goto r
	}
	a8 = -5
s:
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+a8)), 0, 1))))
	a9 = 0
	o = Fn59055(m, a9, 100, a9)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if o == 0 {
		goto t
	}
	ba = o + 16
	dZ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8))) = dZ
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = dZ
	aM = o + 24
	d5 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = d5
	*I(p.Add(a, u(ba))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = o
	d6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aM, i(0), 4)))))
	d7 = d6 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aM, i(0), 4))), u(d7))
t:
	bb = l1 + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = o
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bc = 0
	d8 = *I(p.Add(a, v(u(l1))+4))
	bd = d8 + -1
	if bd == bc {
		be = bc
		goto u
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(bb+bd<<2)), 0, 4)))
	be = d9 & 268435455
u:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f+be)), 0, 4)))
	if l5 != 0 {
		bn = l5
		goto v
	}
	bg = 0
	ea = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 42, 1))))
	if ea < bg {
		goto w
	}
	bh = 101
x:
	G = l3 + bh
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+-2)), 0, 2))))
	bj = 8
	bk = bi<<(uint(bj)%32) | i(u(bi)>>(uint(bj)%32))
	bl = bk & 65535
	eb = 0
	X = *I(p.Add(a, k[46]))
	Y = G & (eb - X)
	ec = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 42, 1))))
	if ec <= -1 {
		goto y
	}
	x = bl
f:
	if u(X) <= u(x) {
		goto z
	}
	if x != 0 {
		goto A
	}
	bm = 0
B:
	bn = bm
v:
	bo = 24
	bp = 65280
	bq = 8
	K = Fn54422(m, e, l4, bn, W<<(uint(bo)%32)|W&bp<<(uint(bq)%32)|(i(u(W)>>(uint(bq)%32))&bp|i(u(W)>>(uint(bo)%32))), o)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if l2 != 0 {
		goto C
	}
	br = 0
	aU = br
	ae = br
D:
	af = l0 + 4
	n = (0 - d1) & f
	ag = d3 & 16
	if ag == 0 {
		goto E
	}
	bZ = w + 64
	if bf == 0 {
		y = f
		goto g
	}
	es = *I(p.Add(a, v(u(l1))+8))
	et = *I(p.Add(a, v(u(l1))+4))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(bb+et<<2)), 0, 4)))
	ev = Fn54374(m, bZ, af, e, es&1073741823+eu&268435455, 0, l6)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev != 0 {
		goto F
	}
	if l2 == 0 {
		goto h
	}
	ex = Fn57731(m, n, ae)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = ex
h:
	a2 = 0
	*I(p.Add(a, v(u(c))+284)) = a2
	cG = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	cH = 8
	cI = cG<<(uint(cH)%32) | i(u(cG)>>(uint(cH)%32))
	cJ = cI & 65535
	an = *I(p.Add(a, k[46]))
	ao = (a2 - an) & f
	fh = i(*S(p.Add(a, base.MemoryEA(m, v(u(ao)), 42, 1))))
	if fh <= -1 {
		goto G
	}
	z = cJ
i:
	if u(an) <= u(z) {
		goto H
	}
	Fn57713(m, af, e, l1, l6)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if ag == 0 {
		goto I
	}
	if z != 0 {
		goto J
	}
	cK = 0
K:
	Fn54480(m, cK, l6)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
I:
	cL = 0
	if l2 == cL {
		t = cL
		goto j
	}
	fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 54, 1))))
	fl = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 55, 1))))
	if 2 <= u(fk<<8|fl) {
		goto L
	}
	t = l2
j:
	Fn57696(m, w, e, K, 4, c+308, c+304, af, 0)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cU = Fn54364(m, 7, l0, c+284, c+312, K, c+320, c+316, 0, l6)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ag != 0 {
		goto k
	}
	if cU == 10 {
		goto k
	}
	cV = 0
	fv = *I(p.Add(a, k[47]))
	fw = Fn54463(m, cV, fv, af, e, l6)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = Fn54364(m, 7, l0, c+284, c+312, K, c+320, c+316, 0, l6)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == 10 {
		goto c
	}
	a3 = cV
l:
	if t == 0 {
		goto M
	}
	P = Fn57731(m, n, ae)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = P
	*I(p.Add(a, v(u(c))+252)) = 484
	*I(p.Add(a, v(u(c))+248)) = 515972
	gx = *J(p.Add(a, v(u(c))+248))
	*J(p.Add(a, v(u(c))+112)) = gx
	cX = 0
	ar = Fn59087(m, P, e, cX, -1, c+112, c+312)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	cY = fE + -1
	if cY == 0 {
		cZ = cX
		goto N
	}
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(ar+cY<<2)), 8, 4)))
	cZ = fF & 268435455
N:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(P+cZ)), 0, 4)))
	c0 = 24
	c1 = 65280
	c2 = 8
	if aU != as<<(uint(c0)%32)|as&c1<<(uint(c2)%32)|(i(u(as)>>(uint(c2)%32))&c1|i(u(as)>>(uint(c0)%32))) {
		goto O
	}
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4)))
	if P != fG {
		V = ar
		q = P
		goto d
	}
O:
	c3 = 0
	fH = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if fH < c3 {
		goto P
	}
	c4 = 101
Q:
	Q = n + c4
	c5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+-2)), 0, 2))))
	c6 = 8
	c7 = c5<<(uint(c6)%32) | i(u(c5)>>(uint(c6)%32))
	c8 = c7 & 65535
	fI = 0
	R = *I(p.Add(a, k[46]))
	at = Q & (fI - R)
	fJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(at)), 42, 1))))
	if fJ <= -1 {
		goto R
	}
	C = c8
m:
	if u(R) <= u(C) {
		goto S
	}
	if C != 0 {
		goto T
	}
	au = 0
U:
	if (R+-1)&au&-5 == 112 {
		V = ar
		q = au
		goto d
	}
	l = au
V:
	*I(p.Add(a, v(u(c))+244)) = 494
	*I(p.Add(a, v(u(c))+240)) = 515972
	gy = *J(p.Add(a, v(u(c))+240))
	*J(p.Add(a, v(u(c))+72)) = gy
	c9 = 0
	av = Fn59087(m, l, e, c9, -1, c+72, c+312)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	da = fL + -1
	if da == 0 {
		db = c9
		goto W
	}
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(av+da<<2)), 8, 4)))
	db = fM & 268435455
W:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l+db)), 0, 4)))
	dc = 24
	dd = 65280
	de = 8
	if aw<<(uint(dc)%32)|aw&dd<<(uint(de)%32)|(i(u(aw)>>(uint(de)%32))&dd|i(u(aw)>>(uint(dc)%32))) != aU {
		goto n
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4)))
	if fN == l {
		goto n
	}
	*I(p.Add(a, v(u(t))+8)) = l
	V = av
	q = l
d:
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if -1 < fQ {
		goto X
	}
	dj = -5
Y:
	fR = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+dj)), 0, 1))))
	if fR&16 == 0 {
		goto Z
	}
	dk = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+-2)), 0, 2))))
	dl = 8
	dm = dk<<(uint(dl)%32) | i(u(dk)>>(uint(dl)%32))
	dn = dm & 65535
	do = 0
	az = *I(p.Add(a, k[46]))
	aA = (do - az) & q
	fS = i(*S(p.Add(a, base.MemoryEA(m, v(u(aA)), 42, 1))))
	if fS <= -1 {
		goto aa
	}
	F = dn
o:
	if u(az) <= u(F) {
		goto ab
	}
	if F != 0 {
		goto ac
	}
	dp = 0
ad:
	Fn54480(m, dp, l6)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
Z:
	Fn57713(m, t+4, e, V, l6)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
M:
	if a3 != 0 {
		goto e
	}
	dq = 0
	*I(p.Add(a, v(u(c))+280)) = dq
	fV = Fn54370(m, 7, l0, c+284, c+280, K, c+320, c+316, dq, l6)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(c))+280))
	if aB == 0 {
		goto e
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	Fn59059(m, aB)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if dr == 0 {
		goto e
	}
	a4 = dr
ae:
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4)))
	Fn59057(m, aB, a4)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if ds != 0 {
		a4 = ds
		goto ae
	}
e:
	if t == 0 {
		goto b
	}
	fZ = Fn54382(m, l0, 0, l6)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
b:
	a5 = *I(p.Add(a, v(u(c))+312))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 20, 4)))
	Fn59059(m, a5)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if dt == 0 {
		goto af
	}
	a6 = dt
ag:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	Fn59057(m, a5, a6)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if du != 0 {
		a6 = du
		goto ag
	}
af:
	m.G0 = c + 352
	return 1
r:
	a8 = -6
	goto s
a:
	return 0
ab:
	aK = *I(p.Add(a, v(u(aA))+34))
	dT = 24
	dU = 65280
	dV = 8
	aL = *I(p.Add(a, v(u(aA))+4))
	dW = 24
	dX = 65280
	dY = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = aL<<(uint(dW)%32) | aL&dX<<(uint(dY)%32) | (i(u(aL)>>(uint(dY)%32))&dX | i(u(aL)>>(uint(dW)%32)))
	*I(p.Add(a, v(u(c))+28)) = aK<<(uint(dT)%32) | aK&dU<<(uint(dV)%32) | (i(u(aK)>>(uint(dV)%32))&dU | i(u(aK)>>(uint(dT)%32)))
	*I(p.Add(a, v(u(c))+16)) = F
	*I(p.Add(a, v(u(c))+24)) = q
	*I(p.Add(a, v(u(c))+20)) = (az + -1) & q
	gj = *I(p.Add(a, k[48]))
	gk = Fn9386(m, gj, 1557723, c+16)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aI = *I(p.Add(a, v(u(ax))+34))
	dN = 24
	dO = 65280
	dP = 8
	aJ = *I(p.Add(a, v(u(ax))+4))
	dQ = 24
	dR = 65280
	dS = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = aJ<<(uint(dQ)%32) | aJ&dR<<(uint(dS)%32) | (i(u(aJ)>>(uint(dS)%32))&dR | i(u(aJ)>>(uint(dQ)%32)))
	*I(p.Add(a, v(u(c))+60)) = aI<<(uint(dN)%32) | aI&dO<<(uint(dP)%32) | (i(u(aI)>>(uint(dP)%32))&dO | i(u(aI)>>(uint(dN)%32)))
	*I(p.Add(a, v(u(c))+56)) = l
	*I(p.Add(a, v(u(c))+52)) = (T + -1) & l
	*I(p.Add(a, v(u(c))+48)) = E
	gf = *I(p.Add(a, k[48]))
	gg = Fn9386(m, gf, 1557723, c+48)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aG = *I(p.Add(a, v(u(at))+34))
	dH = 24
	dI = 65280
	dJ = 8
	aH = *I(p.Add(a, v(u(at))+4))
	dK = 24
	dL = 65280
	dM = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = aH<<(uint(dK)%32) | aH&dL<<(uint(dM)%32) | (i(u(aH)>>(uint(dM)%32))&dL | i(u(aH)>>(uint(dK)%32)))
	*I(p.Add(a, v(u(c))+92)) = aG<<(uint(dH)%32) | aG&dI<<(uint(dJ)%32) | (i(u(aG)>>(uint(dJ)%32))&dI | i(u(aG)>>(uint(dH)%32)))
	*I(p.Add(a, v(u(c))+80)) = C
	*I(p.Add(a, v(u(c))+88)) = Q
	*I(p.Add(a, v(u(c))+84)) = (R + -1) & Q
	gb = *I(p.Add(a, k[48]))
	gc = Fn9386(m, gb, 1557723, c+80)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aE = *I(p.Add(a, v(u(aq))+34))
	dB = 24
	dC = 65280
	dD = 8
	aF = *I(p.Add(a, v(u(aq))+4))
	dE = 24
	dF = 65280
	dG = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = aF<<(uint(dE)%32) | aF&dF<<(uint(dG)%32) | (i(u(aF)>>(uint(dG)%32))&dF | i(u(aF)>>(uint(dE)%32)))
	*I(p.Add(a, v(u(c))+140)) = aE<<(uint(dB)%32) | aE&dC<<(uint(dD)%32) | (i(u(aE)>>(uint(dD)%32))&dC | i(u(aE)>>(uint(dB)%32)))
	*I(p.Add(a, v(u(c))+128)) = A
	*I(p.Add(a, v(u(c))+136)) = s
	*I(p.Add(a, v(u(c))+132)) = (ap + -1) & s
	f7 = *I(p.Add(a, k[48]))
	f8 = Fn9386(m, f7, 1557723, c+128)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aC = *I(p.Add(a, v(u(ao))+34))
	dv = 24
	dw = 65280
	dx = 8
	aD = *I(p.Add(a, v(u(ao))+4))
	dy = 24
	dz = 65280
	dA = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 4))) = aD<<(uint(dy)%32) | aD&dz<<(uint(dA)%32) | (i(u(aD)>>(uint(dA)%32))&dz | i(u(aD)>>(uint(dy)%32)))
	*I(p.Add(a, v(u(c))+172)) = aC<<(uint(dv)%32) | aC&dw<<(uint(dx)%32) | (i(u(aC)>>(uint(dx)%32))&dw | i(u(aC)>>(uint(dv)%32)))
	*I(p.Add(a, v(u(c))+160)) = z
	*I(p.Add(a, v(u(c))+168)) = f
	*I(p.Add(a, v(u(c))+164)) = (an + -1) & f
	f3 = *I(p.Add(a, k[48]))
	f4 = Fn9386(m, f3, 1557723, c+160)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	al = *I(p.Add(a, v(u(Y))+34))
	cA = 24
	cB = 65280
	cC = 8
	am = *I(p.Add(a, v(u(Y))+4))
	cD = 24
	cE = 65280
	cF = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = am<<(uint(cD)%32) | am&cE<<(uint(cF)%32) | (i(u(am)>>(uint(cF)%32))&cE | i(u(am)>>(uint(cD)%32)))
	*I(p.Add(a, v(u(c))+220)) = al<<(uint(cA)%32) | al&cB<<(uint(cC)%32) | (i(u(al)>>(uint(cC)%32))&cB | i(u(al)>>(uint(cA)%32)))
	*I(p.Add(a, v(u(c))+208)) = x
	*I(p.Add(a, v(u(c))+216)) = G
	*I(p.Add(a, v(u(c))+212)) = (X + -1) & G
	fd = *I(p.Add(a, k[48]))
	fe = Fn9386(m, fd, 1557723, c+208)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bh = 99
	goto x
y:
	if bk&65535 == 0 {
		x = bg
		goto f
	}
	x = (X + -1) & (G + bl)
	goto f
A:
	bm = Y + x
	goto B
C:
	*I(p.Add(a, v(u(c))+300)) = 306
	*I(p.Add(a, v(u(c))+296)) = 515972
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	gn = *J(p.Add(a, v(u(c))+296))
	*J(p.Add(a, v(u(c))+200)) = gn
	bt = 0
	bu = Fn59087(m, bs, e, bt, -1, c+200, c+312)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	bv = ef + -1
	if bv == 0 {
		bw = bt
		goto aj
	}
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(bu+bv<<2)), 8, 4)))
	bw = eg & 268435455
aj:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bs+bw)), 0, 4)))
	bx = 24
	by = 65280
	bz = 8
	r = *I(p.Add(a, v(u(l2))+8))
	aN = 0
	aa = *I(p.Add(a, k[46]))
	L = aN - aa
	aO = L & r
	eh = i(*S(p.Add(a, base.MemoryEA(m, v(u(aO)), 42, 1))))
	if eh < aN {
		goto ak
	}
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+-6)), 0, 1))))
	if ei&15 != 0 {
		bG = r
		bH = aN
		goto al
	}
	aP = r
	bA = 0
am:
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP+-2)), 0, 2))))
	bC = 8
	bD = (bB<<(uint(bC)%32) | i(u(bB)>>(uint(bC)%32))) & 65535
	bE = aP&L + bD
	if bD != 0 {
		goto an
	}
	aQ = 0
ao:
	bF = bA + -1
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE+-6)), 0, 1))))
	if ej&15 == 0 {
		aP = aQ
		bA = bF
		goto am
	}
	bG = aQ
	bH = bF
al:
	bI = aa + aO + -10
	bJ = bH
	ab = bI
	aR = bI
ap:
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+1)), 0, 1))))
	bK = aR&L + ek<<8 + el
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK+-6)), 0, 1))))
	bL = bJ + em&15
	bM = -2
	if bG != bK {
		bJ = bL
		ab = ab + bM
		aR = aR + bM
		goto ap
	}
	bY = bL
aq:
	aU = Z<<(uint(bx)%32) | Z&by<<(uint(bz)%32) | (i(u(Z)>>(uint(bz)%32))&by | i(u(Z)>>(uint(bx)%32)))
	ae = bY + -1
	goto D
ak:
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+-5)), 0, 1))))
	if en&15 != 0 {
		bR = r
		bS = 0
		goto ar
	}
	ac = r
	bN = 0
as:
	bO = bN + -1
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac+-2)), 0, 2))))
	bQ = 8
	aS = ac&L + (aa+-1)&(ac+(bP<<(uint(bQ)%32)|i(u(bP)>>(uint(bQ)%32)))&65535)
	eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS+-5)), 0, 1))))
	if eo&15 == 0 {
		ac = aS
		bN = bO
		goto as
	}
	bR = aS
	bS = bO
ar:
	bT = aa + aO + -10
	bU = bS
	ad = bT
	aT = bT
at:
	ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+1)), 0, 1))))
	bV = aT&L + ep<<8 + eq
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV+-5)), 0, 1))))
	bW = bU + er&15
	bX = -2
	if bR != bV {
		bU = bW
		ad = ad + bX
		aT = aT + bX
		goto at
	}
	bY = bW
	goto aq
an:
	aQ = bE
	goto ao
E:
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 54, 1))))
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 55, 1))))
	if eT<<8|eU != 1 {
		goto h
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 4))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 8))) = 0
	*I(p.Add(a, v(u(c))+280)) = N
	ah = *I(p.Add(a, k[46]))
	O = N - ah
	aW = O & f
	eV = i(*S(p.Add(a, base.MemoryEA(m, v(u(aW)), 42, 1))))
	if eV < N {
		goto au
	}
	eW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-6)), 0, 1))))
	if eW&15 != 0 {
		cg = f
		ch = N
		goto av
	}
	aX = f
	ca = 0
aw:
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX+-2)), 0, 2))))
	cc = 8
	cd = (cb<<(uint(cc)%32) | i(u(cb)>>(uint(cc)%32))) & 65535
	ce = aX&O + cd
	if cd != 0 {
		goto ax
	}
	aY = 0
ay:
	cf = ca + -1
	eX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ce+-6)), 0, 1))))
	if eX&15 == 0 {
		aX = aY
		ca = cf
		goto aw
	}
	cg = aY
	ch = cf
av:
	ci = ah + aW + -10
	cj = ch
	ai = ci
	aZ = ci
az:
	eY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+1)), 0, 1))))
	ck = aZ&O + eY<<8 + eZ
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck+-6)), 0, 1))))
	cl = cj + e0&15
	cm = -2
	if cg != ck {
		cj = cl
		ai = ai + cm
		aZ = aZ + cm
		goto az
	}
	cy = cl
aA:
	e6 = Fn54364(m, 7, l0, c+280, c+312, K, c+284, c+316, 0, l6)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = w
	*I(p.Add(a, u(l0))) = e
	e8 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(l0))+8)) = e8
	cz = Fn57731(m, n, cy+-1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+276)) = 394
	*I(p.Add(a, v(u(c))+272)) = 515972
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = w
	*I(p.Add(a, v(u(c))+324)) = cz
	gu = *J(p.Add(a, v(u(c))+272))
	*J(p.Add(a, v(u(c))+8)) = gu
	fa = Fn59087(m, cz, e, 0, -1, c+8, c+312)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn57713(m, c+320, e, fa, l6)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto b
g:
	b0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = b0
	gz = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 8))) = gz
	gA = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 8))) = gA
	gB = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 8))) = gB
	gC = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = gC
	Fn57962(m, e, y, l1, b0, c+320, 32)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *I(p.Add(a, v(u(l1))+8))
	if -1 < eB {
		goto aB
	}
	b1 = -5
aC:
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+b1)), 0, 1))))
	eD = Fn57547(m, l6, y, e, 70, 280, c+316)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto aD
	}
	eF = *I(p.Add(a, v(u(c))+316))
	eG = 7
	*B(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 1))) = b(eG)
	b2 = *I(p.Add(a, v(u(c))+316))
	b3 = 1
	*I(p.Add(a, v(u(c))+316)) = b2 + b3
	b4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 1, 1))) = b(b4)
	g = *I(p.Add(a, v(u(c))+316))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+9)), 0, 4))) = b4
	eH = eC & 240
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 15, 1))) = b(eH)
	eI = *I(p.Add(a, k[46]))
	b5 = (eI + -1) & y
	*B(p.Add(a, v(u(g))+14)) = b(b5)
	eJ = i(u(b5) >> 8)
	*B(p.Add(a, v(u(g))+13)) = b(eJ)
	eK = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 18, 1))) = b(eK)
	*H(p.Add(a, v(u(g))+16)) = h(b3)
	gp = *J(p.Add(a, v(u(c))+320))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 8))) = gp
	gq = *J(p.Add(a, v(u(c))+328))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+27)), 0, 8))) = gq
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+35)), 0, 8))) = gr
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+43)), 0, 8))) = gs
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 552, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 520, 4)))
	b6 = g - aV + 51
	*I(p.Add(a, v(u(aV))+520)) = b6
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 560, 4)))
	b7 = -16777217
	*I(p.Add(a, v(u(l6))+560)) = eM - eL&b7 + b6&b7
aD:
	if bf != 0 {
		goto aE
	}
	if l2 == 0 {
		goto b
	}
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	b9 = eN
aF:
	*I(p.Add(a, v(u(c))+292)) = 359
	*I(p.Add(a, v(u(c))+288)) = 515972
	gt = *J(p.Add(a, v(u(c))+288))
	*J(p.Add(a, v(u(c))+192)) = gt
	eQ = Fn59087(m, b9, e, 0, -1, c+192, c+312)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	Fn57713(m, l2+4, e, eQ, l6)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto b
F:
	ez = *I(p.Add(a, v(u(l0))+8))
	y = ez
	goto g
aB:
	b1 = -6
	goto aC
aE:
	Fn57759(m, bZ, y, e, l1, 0)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	b8 = Fn57731(m, n, ae)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = b8
	b9 = b8
	goto aF
au:
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-5)), 0, 1))))
	if e1&15 != 0 {
		cr = f
		cs = 0
		goto aG
	}
	aj = f
	cn = 0
aH:
	co = cn + -1
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj+-2)), 0, 2))))
	cq = 8
	a0 = aj&O + (ah+-1)&(aj+(cp<<(uint(cq)%32)|i(u(cp)>>(uint(cq)%32)))&65535)
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0+-5)), 0, 1))))
	if e2&15 == 0 {
		aj = a0
		cn = co
		goto aH
	}
	cr = a0
	cs = co
aG:
	ct = ah + aW + -10
	cu = cs
	ak = ct
	a1 = ct
aI:
	e3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	e4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+1)), 0, 1))))
	cv = a1&O + e3<<8 + e4
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cv+-5)), 0, 1))))
	cw = cu + e5&15
	cx = -2
	if cr != cv {
		cu = cw
		ak = ak + cx
		a1 = a1 + cx
		goto aI
	}
	cy = cw
	goto aA
ax:
	aY = ce
	goto ay
G:
	if cI&65535 == 0 {
		z = a2
		goto i
	}
	z = (an + -1) & (f + cJ)
	goto i
J:
	cK = ao + z
	goto K
L:
	*I(p.Add(a, v(u(c))+268)) = 422
	*I(p.Add(a, v(u(c))+264)) = 515972
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	gv = *J(p.Add(a, v(u(c))+264))
	*J(p.Add(a, v(u(c))+152)) = gv
	cM = 0
	cN = Fn59087(m, s, e, cM, -1, c+152, c+312)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 8, 4)))
	if -1 < fn {
		goto aJ
	}
	cO = -5
aK:
	fo = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+cO)), 0, 1))))
	if fo&16 == 0 {
		goto aL
	}
	cP = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+-2)), 0, 2))))
	cQ = 8
	cR = cP<<(uint(cQ)%32) | i(u(cP)>>(uint(cQ)%32))
	cS = cR & 65535
	fp = 0
	ap = *I(p.Add(a, k[46]))
	aq = (fp - ap) & s
	fq = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 42, 1))))
	if -1 < fq {
		A = cS
		goto p
	}
	if cR&65535 != 0 {
		goto aM
	}
	A = 0
p:
	if u(ap) <= u(A) {
		goto ai
	}
	if A != 0 {
		goto aN
	}
	cT = 0
aO:
	Fn54480(m, cT, l6)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
aL:
	Fn57713(m, l2+4, e, cN, l6)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	t = cM
	goto j
aJ:
	cO = -6
	goto aK
aM:
	A = (ap + -1) & (s + cS)
	goto p
aN:
	cT = aq + A
	goto aO
c:
	*I(p.Add(a, v(u(l0))+16)) = w
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4)))
	*I(p.Add(a, v(u(l0))+8)) = cW
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(c))+260)) = 471
	*I(p.Add(a, v(u(c))+256)) = 515972
	gw = *J(p.Add(a, v(u(c))+256))
	*J(p.Add(a, v(u(c))+120)) = gw
	fA = Fn59087(m, cW, e, l1, -1, c+120, c+312)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	a3 = 1
	goto l
k:
	if ag == 0 {
		goto c
	}
	if cU != 10 {
		a3 = 0
		goto l
	}
	goto c
P:
	c4 = 99
	goto Q
R:
	if c7&65535 == 0 {
		C = c3
		goto m
	}
	C = (R + -1) & (Q + c8)
	goto m
T:
	au = at + C
	goto U
aP:
	V = av
	q = ay
	goto d
n:
	df = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-2)), 0, 2))))
	dg = 8
	dh = df<<(uint(dg)%32) | i(u(df)>>(uint(dg)%32))
	di = dh & 65535
	fO = 0
	T = *I(p.Add(a, k[46]))
	ax = l & (fO - T)
	fP = i(*S(p.Add(a, base.MemoryEA(m, v(u(ax)), 42, 1))))
	if -1 < fP {
		E = di
		goto q
	}
	if dh&65535 != 0 {
		goto aQ
	}
	E = 0
q:
	if u(T) <= u(E) {
		goto ah
	}
	if E != 0 {
		goto aR
	}
	ay = 0
aS:
	if (T+-1)&ay&-5 != 112 {
		l = ay
		goto V
	}
	goto aP
aQ:
	E = (T + -1) & (l + di)
	goto q
aR:
	ay = ax + E
	goto aS
X:
	dj = -6
	goto Y
aa:
	if dm&65535 == 0 {
		F = do
		goto o
	}
	F = (az + -1) & (q + dn)
	goto o
ac:
	dp = aA + F
	goto ad
}
