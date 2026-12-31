package p223

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p222"
	"sync/atomic"
	p "unsafe"
)

func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, k, b, w, d, x, y, z, e, A, f, C, D, l, E, F i
	var n, G, g, o, H, J, K, L, h, q, r, N, O, P, Q, R i
	var S, T, j, U, s, V, c i
	t = m.G0
	k = 16
	b = t - k
	m.G0 = b
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 1))))
	if w&k != 0 {
		goto e
	}
	c = 2
c:
	m.G0 = b + 16
	return c
e:
	d = b + 8
	if d != 0 {
		goto f
	}
g:
	if d != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 522350, 1006, 354239)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 786691, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = e
	goto c
h:
	f = *I(p.Add(a, v(u(l0))+1880))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if C != 772 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 736, 4)))
	if D == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(f))+708))
	if l == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	n = F & 255
	if 13 < u(n) {
		g = 0
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+n<<2)), 716, 4)))
	g = G
i:
	if g == 0 {
		goto b
	}
	o = Fn2821(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 1 <= o {
		goto j
	}
	c = 0
	goto c
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	goto g
a:
	return 0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if h&-256 != 256 {
		goto d
	}
	q = 508
	if u(h) < u(q) {
		goto k
	}
	r = 1
l:
	*I(p.Add(a, v(u(b))+8)) = r
	N = Fn3788(m, l1, 21, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto m
	}
	P = *I(p.Add(a, v(u(b))+8))
	Q = Fn3773(m, l1, P, b+12, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 522350, 1051, 354239)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 786691, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = j
	goto c
j:
	J = *I(p.Add(a, v(u(l0))+1880))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 736, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o + K + L + 15
	goto b
d:
	c = 1
	goto c
k:
	r = q - h
	goto l
n:
	s = *I(p.Add(a, v(u(b))+8))
	if s == 0 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	base.MemoryFill(m, V, i(0), s)
	goto d
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, x, b, l, y, z, A, n, B, C, o, D, d, E, F, e i
	var G, H, K, f, L, q, r, N, O, s, P, c i
	var t, w, g, h j
	k = 0
	t = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*J(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l != 0 {
		n = l
		goto e
	}
	y = Fn1219(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = k
		goto b
	}
	A = *I(p.Add(a, u(l0)))
	n = A
e:
	if l2 == 0 {
		h = t
		goto c
	}
	B = Fn1032(m, b+16, b+12, b+28, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto f
	}
	c = 0
b:
	m.G0 = b + 32
	return c
a:
	return 0
c:
	*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = u(h)
	c = 1
	goto b
f:
	o = *I(p.Add(a, v(u(b))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	d = D & 2
	if d != 0 {
		goto d
	}
	if o == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 532056, 196, 328321)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 226, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = e
	goto b
d:
	if o == 0 {
		goto g
	}
	w = *J(p.Add(a, v(u(b))+16))
	if v(w) < 2147483649 {
		goto h
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 532056, 201, 328321)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 13, 224, f, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = f
	goto b
h:
	h = 0 - w
	goto c
g:
	q = 0
	g = *J(p.Add(a, v(u(b))+16))
	if base.B2i32(d != q)&base.B2i32(2147483647 < v(g)) != 0 {
		goto i
	}
	r = 0
	if base.B2i32(d == r)&base.B2i32(4294967295 < v(g)) == r {
		h = g
		goto c
	}
i:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 532056, 208, 328321)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 13, 223, s, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = q
	goto b
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ca, cb, cc, ag, ah, cd, ce, ai, aj, ak, cf, cg, al, am, ch i
	var ci, an, cj, ck, cl, cm, ao, ap, cn, co, aq, ar, as, cp, cq, at i
	var au, av, aw, cr, cs, ax, ay, az, aA, aB, ct, cu, aC, aD, aE, aF i
	var aG, aH, cv, cw, aI, aJ, aK, aL, aM, aN, aO, cx, cy, aP, aQ, aR i
	var aS, aT, aU, cz, cA, aV, aW, aX, aY, aZ, cB, cC, a0, a1, a2, a3 i
	var cD, cE, a4, a5, a6, cF, cG, a7, a8, cH, cI, a9, cJ, cK, cL, cM i
	var gD, gE, ba, cN, cO, bb, bc, Q, bd, cP, cQ, gF, gG, gH, gI, g i
	var cR, cS, cT, cU, cV, cW, be, bf, cX, cY, cZ, c0, c1, c2, c3, c4 i
	var R, s, t, w, S, bg, bh, K, c5, c6, c7, c8, c9, da, db, dc i
	var dd, bi, de, bj, df, bk, dg, bl, dh, bm, di, bn, x, y, z, T i
	var bo, bp, L, dj, dk, dl, dm, dn, do, dp, dq, dr, bq, ds, br, dt i
	var bs, du, bt, dv, bu, dw, bv, dx, r, h, k, V, dy, gJ, gK, dz i
	var bw, bx, dA, by, dB, gL, bz, gM, bA, gN, dC, dD, dE, dF, dG, W i
	var gO, dH, bB, e, l, X, dI, gP, gQ, dJ, bC, bD, dK, bE, dL, gR i
	var bF, gS, bG, gT, dM, dN, dO, dP, dQ, Y, gU, dR, dS, bH, n, o i
	var Z, dT, gV, gW, dU, bI, bJ, dV, bK, dW, gX, bL, gY, bM, gZ, dX i
	var dY, dZ, d0, d1, aa, g0, d2, A, B, C, bN, N, bO, bP, bQ, bR i
	var d3, bS, D, E, F, ab, bT, ac, O, d4, d5, d6, d7, d8, d9, ea i
	var eb, ec, bU, ed, bV, ee, bW, ef, bX, eg, bY, eh, bZ, ei, b0, G i
	var H, J, b1, P, b2, b3, b4, b5, ej, ek, el, em, en, eo, ad, g1 i
	var ep i
	var eq, er, g2, g3, es, f, et, q, eu, ev, ew, g4, g5, ex, ey, ez j
	var g6, g7, eA, eB, eC, g8, g9, eD, eE, eF, eG, eH, ha, hb, eI, eJ j
	var eK, hc, hd, eL, eM, eN, eO, eP, eQ, eR, he, hf, eS, b, eT, d j
	var eU, eV, eW, hg, hh, eX, eY, eZ, hi, hj, e0, e1, e2, hk, hl, e3 j
	var e4, e5, e6, e7, hm, hn, e8, e9, fa, ho, hp, fb, fc, fd, hq, hr j
	var fe, ff, fg, hs, ht, fh, fi, fj, hu, hv, fk, fl, fm, fn, fo, hw j
	var hx, fp, fq, fr, hy, hz, fs, ft, fu, hA, hB, fv, fw, fx, hC, hD j
	var fy, fz, fA, hE, hF, fB, fC, fD, hG, hH, fE, fF, fG, hI, hJ, fH j
	var fI, fJ, fK, fL, hK, hL, fM, fN, fO, hM, hN, fP, fQ, fR, hO, hP j
	var fS, fT, fU, hQ, hR, fV, fW, fX, hS, hT, fY, fZ, f0, hU, hV, f1 j
	var f2, f3, f4, f5, hW, hX, f6, f7, f8, hY, hZ, f9, ga, gb, h0, h1 j
	var gc, gd, ge, h2, h3, gf, gg, gh, gi, gj, h4, h5, gk, gl, gm, h6 j
	var h7, gn, gp, gq, gr, gs, b6, b7, h8, h9, gt, ia, ib, gu, ic, id j
	var ae, gv, ie, ig, gw, ih, ii, gx, b8, b9, ij, ik, gy, il, im, gz j
	var in, io, af, gA, ip, iq, gB, ir, is, gC j
	_, _, _, _, _, _, _, _ = gH, gI, gJ, gK, gP, gQ, gV, gW
	c = base.I32_div_s(l2, i(2))
	switch l2 + -4 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	if 15 < l2 {
		goto l
	}
	cK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = cK
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l2<<3+-4)), 0, 4))) = cK
	cL = l0 + 4
	if 2 <= l2 {
		goto m
	}
	ba = cL
	cN = l1
n:
	cO = l2 << 1
	bb = ba
	bc = cN
	Q = l2 + -2
	bd = l2<<2 + ba + -8
o:
	if Q < 1 {
		goto p
	}
	cP = 4
	cQ = bc + cP
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	gG = Fn1425(m, bb, cQ, Q, gF)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4))) = gG
	bb = bb + 8
	bc = cQ
	Q = Q + -1
	bd = bd + cP
	goto o
k:
	eQ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	eR = eQ * eQ
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = u(eR)
	he = j(*U(p.Add(a, u(l1))))
	hf = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	eS = he * hf
	b = 32
	eT = eS + j(v(eR)>>(uint(b)%64))
	d = 4294967295
	eU = eT&d + eS
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = u(eU)
	eV = j(*U(p.Add(a, v(u(l1))+4)))
	ck = base.I32_wrap_i64(j(v(eU) >> (uint(b) % 64)))
	cl = ck + base.I32_wrap_i64(j(v(eT)>>(uint(b)%64)))
	eW = eV*eV + base.I64_extend_i32_u(cl)
	hg = j(*U(p.Add(a, u(l1))))
	hh = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))))
	eX = hg * hh
	eY = eW&d + eX
	eZ = eY&d + eX
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = u(eZ)
	hi = j(*U(p.Add(a, u(l1))))
	hj = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))))
	e0 = hi * hj
	cm = base.I32_wrap_i64(j(v(eW) >> (uint(b) % 64)))
	ao = cm + base.B2i32(u(cl) < u(ck))
	ap = ao + base.I32_wrap_i64(j(v(eY)>>(uint(b)%64)))
	cn = ap + base.I32_wrap_i64(j(v(eZ)>>(uint(b)%64)))
	e1 = e0 + base.I64_extend_i32_u(cn)
	e2 = e1&d + e0
	hk = j(*U(p.Add(a, v(u(l1))+4)))
	hl = j(*U(p.Add(a, v(u(l1))+8)))
	e3 = hk * hl
	e4 = e2&d + e3
	e5 = e4&d + e3
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = u(e5)
	e6 = j(*U(p.Add(a, v(u(l1))+8)))
	co = base.B2i32(u(ap) < u(ao)) + base.B2i32(u(ao) < u(cm)) + base.B2i32(u(cn) < u(ap))
	aq = co + base.I32_wrap_i64(j(v(e1)>>(uint(b)%64)))
	ar = aq + base.I32_wrap_i64(j(v(e2)>>(uint(b)%64)))
	as = ar + base.I32_wrap_i64(j(v(e4)>>(uint(b)%64)))
	cp = as + base.I32_wrap_i64(j(v(e5)>>(uint(b)%64)))
	e7 = e6*e6 + base.I64_extend_i32_u(cp)
	hm = j(*U(p.Add(a, v(u(l1))+4)))
	hn = j(*U(p.Add(a, v(u(l1))+12)))
	e8 = hm * hn
	e9 = e7&d + e8
	fa = e9&d + e8
	ho = j(*U(p.Add(a, u(l1))))
	hp = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))))
	fb = ho * hp
	fc = fa&d + fb
	fd = fc&d + fb
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = u(fd)
	hq = j(*U(p.Add(a, u(l1))))
	hr = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))))
	fe = hq * hr
	cq = base.B2i32(u(ar) < u(aq)) + base.B2i32(u(aq) < u(co)) + base.B2i32(u(as) < u(ar)) + base.B2i32(u(cp) < u(as))
	at = cq + base.I32_wrap_i64(j(v(e7)>>(uint(b)%64)))
	au = at + base.I32_wrap_i64(j(v(e9)>>(uint(b)%64)))
	av = au + base.I32_wrap_i64(j(v(fa)>>(uint(b)%64)))
	aw = av + base.I32_wrap_i64(j(v(fc)>>(uint(b)%64)))
	cr = aw + base.I32_wrap_i64(j(v(fd)>>(uint(b)%64)))
	ff = fe + base.I64_extend_i32_u(cr)
	fg = ff&d + fe
	hs = j(*U(p.Add(a, v(u(l1))+4)))
	ht = j(*U(p.Add(a, v(u(l1))+16)))
	fh = hs * ht
	fi = fg&d + fh
	fj = fi&d + fh
	hu = j(*U(p.Add(a, v(u(l1))+8)))
	hv = j(*U(p.Add(a, v(u(l1))+12)))
	fk = hu * hv
	fl = fj&d + fk
	fm = fl&d + fk
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = u(fm)
	fn = j(*U(p.Add(a, v(u(l1))+12)))
	cs = base.B2i32(u(au) < u(at)) + base.B2i32(u(at) < u(cq)) + base.B2i32(u(av) < u(au)) + base.B2i32(u(aw) < u(av)) + base.B2i32(u(cr) < u(aw))
	ax = cs + base.I32_wrap_i64(j(v(ff)>>(uint(b)%64)))
	ay = ax + base.I32_wrap_i64(j(v(fg)>>(uint(b)%64)))
	az = ay + base.I32_wrap_i64(j(v(fi)>>(uint(b)%64)))
	aA = az + base.I32_wrap_i64(j(v(fj)>>(uint(b)%64)))
	aB = aA + base.I32_wrap_i64(j(v(fl)>>(uint(b)%64)))
	ct = aB + base.I32_wrap_i64(j(v(fm)>>(uint(b)%64)))
	fo = fn*fn + base.I64_extend_i32_u(ct)
	hw = j(*U(p.Add(a, v(u(l1))+8)))
	hx = j(*U(p.Add(a, v(u(l1))+16)))
	fp = hw * hx
	fq = fo&d + fp
	fr = fq&d + fp
	hy = j(*U(p.Add(a, v(u(l1))+4)))
	hz = j(*U(p.Add(a, v(u(l1))+20)))
	fs = hy * hz
	ft = fr&d + fs
	fu = ft&d + fs
	hA = j(*U(p.Add(a, u(l1))))
	hB = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	fv = hA * hB
	fw = fu&d + fv
	fx = fw&d + fv
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = u(fx)
	hC = j(*U(p.Add(a, u(l1))))
	hD = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	fy = hC * hD
	cu = base.B2i32(u(ay) < u(ax)) + base.B2i32(u(ax) < u(cs)) + base.B2i32(u(az) < u(ay)) + base.B2i32(u(aA) < u(az)) + base.B2i32(u(aB) < u(aA)) + base.B2i32(u(ct) < u(aB))
	aC = cu + base.I32_wrap_i64(j(v(fo)>>(uint(b)%64)))
	aD = aC + base.I32_wrap_i64(j(v(fq)>>(uint(b)%64)))
	aE = aD + base.I32_wrap_i64(j(v(fr)>>(uint(b)%64)))
	aF = aE + base.I32_wrap_i64(j(v(ft)>>(uint(b)%64)))
	aG = aF + base.I32_wrap_i64(j(v(fu)>>(uint(b)%64)))
	aH = aG + base.I32_wrap_i64(j(v(fw)>>(uint(b)%64)))
	cv = aH + base.I32_wrap_i64(j(v(fx)>>(uint(b)%64)))
	fz = fy + base.I64_extend_i32_u(cv)
	fA = fz&d + fy
	hE = j(*U(p.Add(a, v(u(l1))+4)))
	hF = j(*U(p.Add(a, v(u(l1))+24)))
	fB = hE * hF
	fC = fA&d + fB
	fD = fC&d + fB
	hG = j(*U(p.Add(a, v(u(l1))+8)))
	hH = j(*U(p.Add(a, v(u(l1))+20)))
	fE = hG * hH
	fF = fD&d + fE
	fG = fF&d + fE
	hI = j(*U(p.Add(a, v(u(l1))+12)))
	hJ = j(*U(p.Add(a, v(u(l1))+16)))
	fH = hI * hJ
	fI = fG&d + fH
	fJ = fI&d + fH
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = u(fJ)
	fK = j(*U(p.Add(a, v(u(l1))+16)))
	cw = base.B2i32(u(aD) < u(aC)) + base.B2i32(u(aC) < u(cu)) + base.B2i32(u(aE) < u(aD)) + base.B2i32(u(aF) < u(aE)) + base.B2i32(u(aG) < u(aF)) + base.B2i32(u(aH) < u(aG)) + base.B2i32(u(cv) < u(aH))
	aI = cw + base.I32_wrap_i64(j(v(fz)>>(uint(b)%64)))
	aJ = aI + base.I32_wrap_i64(j(v(fA)>>(uint(b)%64)))
	aK = aJ + base.I32_wrap_i64(j(v(fC)>>(uint(b)%64)))
	aL = aK + base.I32_wrap_i64(j(v(fD)>>(uint(b)%64)))
	aM = aL + base.I32_wrap_i64(j(v(fF)>>(uint(b)%64)))
	aN = aM + base.I32_wrap_i64(j(v(fG)>>(uint(b)%64)))
	aO = aN + base.I32_wrap_i64(j(v(fI)>>(uint(b)%64)))
	cx = aO + base.I32_wrap_i64(j(v(fJ)>>(uint(b)%64)))
	fL = fK*fK + base.I64_extend_i32_u(cx)
	hK = j(*U(p.Add(a, v(u(l1))+12)))
	hL = j(*U(p.Add(a, v(u(l1))+20)))
	fM = hK * hL
	fN = fL&d + fM
	fO = fN&d + fM
	hM = j(*U(p.Add(a, v(u(l1))+8)))
	hN = j(*U(p.Add(a, v(u(l1))+24)))
	fP = hM * hN
	fQ = fO&d + fP
	fR = fQ&d + fP
	hO = j(*U(p.Add(a, v(u(l1))+4)))
	hP = j(*U(p.Add(a, v(u(l1))+28)))
	fS = hO * hP
	fT = fR&d + fS
	fU = fT&d + fS
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = u(fU)
	hQ = j(*U(p.Add(a, v(u(l1))+8)))
	hR = j(*U(p.Add(a, v(u(l1))+28)))
	fV = hQ * hR
	cy = base.B2i32(u(aJ) < u(aI)) + base.B2i32(u(aI) < u(cw)) + base.B2i32(u(aK) < u(aJ)) + base.B2i32(u(aL) < u(aK)) + base.B2i32(u(aM) < u(aL)) + base.B2i32(u(aN) < u(aM)) + base.B2i32(u(aO) < u(aN)) + base.B2i32(u(cx) < u(aO))
	aP = cy + base.I32_wrap_i64(j(v(fL)>>(uint(b)%64)))
	aQ = aP + base.I32_wrap_i64(j(v(fN)>>(uint(b)%64)))
	aR = aQ + base.I32_wrap_i64(j(v(fO)>>(uint(b)%64)))
	aS = aR + base.I32_wrap_i64(j(v(fQ)>>(uint(b)%64)))
	aT = aS + base.I32_wrap_i64(j(v(fR)>>(uint(b)%64)))
	aU = aT + base.I32_wrap_i64(j(v(fT)>>(uint(b)%64)))
	cz = aU + base.I32_wrap_i64(j(v(fU)>>(uint(b)%64)))
	fW = fV + base.I64_extend_i32_u(cz)
	fX = fW&d + fV
	hS = j(*U(p.Add(a, v(u(l1))+12)))
	hT = j(*U(p.Add(a, v(u(l1))+24)))
	fY = hS * hT
	fZ = fX&d + fY
	f0 = fZ&d + fY
	hU = j(*U(p.Add(a, v(u(l1))+16)))
	hV = j(*U(p.Add(a, v(u(l1))+20)))
	f1 = hU * hV
	f2 = f0&d + f1
	f3 = f2&d + f1
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = u(f3)
	f4 = j(*U(p.Add(a, v(u(l1))+20)))
	cA = base.B2i32(u(aQ) < u(aP)) + base.B2i32(u(aP) < u(cy)) + base.B2i32(u(aR) < u(aQ)) + base.B2i32(u(aS) < u(aR)) + base.B2i32(u(aT) < u(aS)) + base.B2i32(u(aU) < u(aT)) + base.B2i32(u(cz) < u(aU))
	aV = cA + base.I32_wrap_i64(j(v(fW)>>(uint(b)%64)))
	aW = aV + base.I32_wrap_i64(j(v(fX)>>(uint(b)%64)))
	aX = aW + base.I32_wrap_i64(j(v(fZ)>>(uint(b)%64)))
	aY = aX + base.I32_wrap_i64(j(v(f0)>>(uint(b)%64)))
	aZ = aY + base.I32_wrap_i64(j(v(f2)>>(uint(b)%64)))
	cB = aZ + base.I32_wrap_i64(j(v(f3)>>(uint(b)%64)))
	f5 = f4*f4 + base.I64_extend_i32_u(cB)
	hW = j(*U(p.Add(a, v(u(l1))+16)))
	hX = j(*U(p.Add(a, v(u(l1))+24)))
	f6 = hW * hX
	f7 = f5&d + f6
	f8 = f7&d + f6
	hY = j(*U(p.Add(a, v(u(l1))+12)))
	hZ = j(*U(p.Add(a, v(u(l1))+28)))
	f9 = hY * hZ
	ga = f8&d + f9
	gb = ga&d + f9
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = u(gb)
	h0 = j(*U(p.Add(a, v(u(l1))+16)))
	h1 = j(*U(p.Add(a, v(u(l1))+28)))
	gc = h0 * h1
	cC = base.B2i32(u(aW) < u(aV)) + base.B2i32(u(aV) < u(cA)) + base.B2i32(u(aX) < u(aW)) + base.B2i32(u(aY) < u(aX)) + base.B2i32(u(aZ) < u(aY)) + base.B2i32(u(cB) < u(aZ))
	a0 = cC + base.I32_wrap_i64(j(v(f5)>>(uint(b)%64)))
	a1 = a0 + base.I32_wrap_i64(j(v(f7)>>(uint(b)%64)))
	a2 = a1 + base.I32_wrap_i64(j(v(f8)>>(uint(b)%64)))
	a3 = a2 + base.I32_wrap_i64(j(v(ga)>>(uint(b)%64)))
	cD = a3 + base.I32_wrap_i64(j(v(gb)>>(uint(b)%64)))
	gd = gc + base.I64_extend_i32_u(cD)
	ge = gd&d + gc
	h2 = j(*U(p.Add(a, v(u(l1))+20)))
	h3 = j(*U(p.Add(a, v(u(l1))+24)))
	gf = h2 * h3
	gg = ge&d + gf
	gh = gg&d + gf
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = u(gh)
	gi = j(*U(p.Add(a, v(u(l1))+24)))
	cE = base.B2i32(u(a1) < u(a0)) + base.B2i32(u(a0) < u(cC)) + base.B2i32(u(a2) < u(a1)) + base.B2i32(u(a3) < u(a2)) + base.B2i32(u(cD) < u(a3))
	a4 = cE + base.I32_wrap_i64(j(v(gd)>>(uint(b)%64)))
	a5 = a4 + base.I32_wrap_i64(j(v(ge)>>(uint(b)%64)))
	a6 = a5 + base.I32_wrap_i64(j(v(gg)>>(uint(b)%64)))
	cF = a6 + base.I32_wrap_i64(j(v(gh)>>(uint(b)%64)))
	gj = gi*gi + base.I64_extend_i32_u(cF)
	h4 = j(*U(p.Add(a, v(u(l1))+20)))
	h5 = j(*U(p.Add(a, v(u(l1))+28)))
	gk = h4 * h5
	gl = gj&d + gk
	gm = gl&d + gk
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = u(gm)
	h6 = j(*U(p.Add(a, v(u(l1))+24)))
	h7 = j(*U(p.Add(a, v(u(l1))+28)))
	gn = h6 * h7
	cG = base.B2i32(u(a5) < u(a4)) + base.B2i32(u(a4) < u(cE)) + base.B2i32(u(a6) < u(a5)) + base.B2i32(u(cF) < u(a6))
	a7 = cG + base.I32_wrap_i64(j(v(gj)>>(uint(b)%64)))
	a8 = a7 + base.I32_wrap_i64(j(v(gl)>>(uint(b)%64)))
	cH = a8 + base.I32_wrap_i64(j(v(gm)>>(uint(b)%64)))
	gp = gn + base.I64_extend_i32_u(cH)
	gq = gp&d + gn
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = u(gq)
	gr = j(*U(p.Add(a, v(u(l1))+28)))
	cI = base.B2i32(u(a8) < u(a7)) + base.B2i32(u(a7) < u(cG)) + base.B2i32(u(cH) < u(a8))
	a9 = cI + base.I32_wrap_i64(j(v(gp)>>(uint(b)%64)))
	cJ = a9 + base.I32_wrap_i64(j(v(gq)>>(uint(b)%64)))
	gs = gr*gr + base.I64_extend_i32_u(cJ)
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = u(gs)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = base.B2i32(u(cJ) < u(a9)) + base.B2i32(u(a9) < u(cI)) + base.I32_wrap_i64(j(v(gs)>>(uint(b)%64)))
	return
j:
	eq = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	er = eq * eq
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = u(er)
	g2 = j(*U(p.Add(a, u(l1))))
	g3 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	es = g2 * g3
	f = 32
	et = es + j(v(er)>>(uint(f)%64))
	q = 4294967295
	eu = et&q + es
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = u(eu)
	ev = j(*U(p.Add(a, v(u(l1))+4)))
	ca = base.I32_wrap_i64(j(v(eu) >> (uint(f) % 64)))
	cb = ca + base.I32_wrap_i64(j(v(et)>>(uint(f)%64)))
	ew = ev*ev + base.I64_extend_i32_u(cb)
	g4 = j(*U(p.Add(a, u(l1))))
	g5 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))))
	ex = g4 * g5
	ey = ew&q + ex
	ez = ey&q + ex
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = u(ez)
	g6 = j(*U(p.Add(a, u(l1))))
	g7 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))))
	eA = g6 * g7
	cc = base.I32_wrap_i64(j(v(ew) >> (uint(f) % 64)))
	ag = cc + base.B2i32(u(cb) < u(ca))
	ah = ag + base.I32_wrap_i64(j(v(ey)>>(uint(f)%64)))
	cd = ah + base.I32_wrap_i64(j(v(ez)>>(uint(f)%64)))
	eB = eA + base.I64_extend_i32_u(cd)
	eC = eB&q + eA
	g8 = j(*U(p.Add(a, v(u(l1))+4)))
	g9 = j(*U(p.Add(a, v(u(l1))+8)))
	eD = g8 * g9
	eE = eC&q + eD
	eF = eE&q + eD
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = u(eF)
	eG = j(*U(p.Add(a, v(u(l1))+8)))
	ce = base.B2i32(u(ah) < u(ag)) + base.B2i32(u(ag) < u(cc)) + base.B2i32(u(cd) < u(ah))
	ai = ce + base.I32_wrap_i64(j(v(eB)>>(uint(f)%64)))
	aj = ai + base.I32_wrap_i64(j(v(eC)>>(uint(f)%64)))
	ak = aj + base.I32_wrap_i64(j(v(eE)>>(uint(f)%64)))
	cf = ak + base.I32_wrap_i64(j(v(eF)>>(uint(f)%64)))
	eH = eG*eG + base.I64_extend_i32_u(cf)
	ha = j(*U(p.Add(a, v(u(l1))+4)))
	hb = j(*U(p.Add(a, v(u(l1))+12)))
	eI = ha * hb
	eJ = eH&q + eI
	eK = eJ&q + eI
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = u(eK)
	hc = j(*U(p.Add(a, v(u(l1))+8)))
	hd = j(*U(p.Add(a, v(u(l1))+12)))
	eL = hc * hd
	cg = base.B2i32(u(aj) < u(ai)) + base.B2i32(u(ai) < u(ce)) + base.B2i32(u(ak) < u(aj)) + base.B2i32(u(cf) < u(ak))
	al = cg + base.I32_wrap_i64(j(v(eH)>>(uint(f)%64)))
	am = al + base.I32_wrap_i64(j(v(eJ)>>(uint(f)%64)))
	ch = am + base.I32_wrap_i64(j(v(eK)>>(uint(f)%64)))
	eM = eL + base.I64_extend_i32_u(ch)
	eN = eM&q + eL
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = u(eN)
	eO = j(*U(p.Add(a, v(u(l1))+12)))
	ci = base.B2i32(u(am) < u(al)) + base.B2i32(u(al) < u(cg)) + base.B2i32(u(ch) < u(am))
	an = ci + base.I32_wrap_i64(j(v(eM)>>(uint(f)%64)))
	cj = an + base.I32_wrap_i64(j(v(eN)>>(uint(f)%64)))
	eP = eO*eO + base.I64_extend_i32_u(cj)
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = u(eP)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = base.B2i32(u(cj) < u(an)) + base.B2i32(u(an) < u(ci)) + base.I32_wrap_i64(j(v(eP)>>(uint(f)%64)))
	return
l:
	g = l1 + c<<2
	if c != 0 {
		goto q
	}
	R = 0
d:
	if R < 1 {
		goto r
	}
	if 1 <= c {
		goto s
	}
e:
	dx = 2
	r = l3 + l2<<(uint(dx)%32)
	h = l3 + l2<<3
	k = base.I32_div_s(c, dx)
	switch c + -4 {
	case 0:
		goto t
	default:
	case 4:
		goto u
	}
	if 15 < c {
		goto v
	}
	Fn1481(m, r, l3, c, h)
	a = m.M
a:
	e = h
w:
	l = base.I32_div_s(c, i(2))
	switch c + -4 {
	case 0:
		goto x
	default:
	case 4:
		goto y
	}
	if 15 < c {
		goto z
	}
	Fn1481(m, l0, l1, c, e)
	a = m.M
b:
	dS = 2
	bH = l2 << (uint(dS) % 32)
	n = l0 + bH
	o = base.I32_div_s(c, dS)
	switch c + -4 {
	case 0:
		goto A
	default:
	case 4:
		goto B
	}
	if 15 < c {
		goto C
	}
	Fn1481(m, n, g, c, e)
	a = m.M
c:
	if 1 <= l2 {
		goto D
	}
	d3 = 0
E:
	bS = l3 + bH
	if 1 <= l2 {
		goto F
	}
	ei = 0
G:
	b0 = l0 + c<<2
	if 1 <= l2 {
		goto H
	}
	ej = 0
I:
	ek = d3 - ei + ej
	if ek == 0 {
		goto f
	}
	el = b0 + bH
	em = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 0, 4)))
	en = em + ek
	*I(p.Add(a, u(el))) = en
	if u(em) <= u(en) {
		goto f
	}
	eo = 2
	ad = c<<(uint(eo)%32) + l2<<(uint(eo)%32) + l0 + 4
J:
	g1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ep = g1 + 1
	*I(p.Add(a, u(ad))) = ep
	if ep == 0 {
		ad = ad + 4
		goto J
	}
f:
	return
K:
	return
m:
	cM = l1 + 4
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	gE = Fn1426(m, cL, cM, l2+-1, gD)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l2<<2)), 0, 4))) = gE
	ba = l0 + 12
	cN = cM
	goto n
p:
	gH = Fn1429(m, l0, l0, l0, cO)
	a = m.M
	Fn1427(m, l3, l1, l2)
	a = m.M
	gI = Fn1429(m, l0, l0, l3, cO)
	a = m.M
	goto K
L:
	bB = l2 << 2
	if bB == 0 {
		goto M
	}
	base.MemoryFill(m, l3+bB, i(0), bB)
M:
	e = l3 + l2<<3
	goto w
r:
	if -1 < R {
		goto L
	}
	if 1 <= c {
		goto N
	}
O:
	goto e
q:
	cR = c << 2
	cS = cR + -4
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l1+cS)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(g+cS)), 0, 4)))
	if cT == cU {
		goto P
	}
	if u(cU) < u(cT) {
		goto Q
	}
	cV = -1
R:
	R = cV
	goto d
P:
	cW = cR + -8
	be = l1 + cW
	bf = g + cW
	cX = c + -1
S:
	cY = 0
	cZ = cX + -1
	if cZ < cY {
		c4 = cY
		goto T
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	c2 = -4
	if c1 == c0 {
		be = be + c2
		bf = bf + c2
		cX = cZ
		goto S
	}
	if u(c0) < u(c1) {
		goto U
	}
	c3 = -1
V:
	c4 = c3
T:
	R = c4
	goto d
Q:
	cV = 1
	goto R
U:
	c3 = 1
	goto V
s:
	s = l3
	t = l1
	w = g
	S = 0
	bg = c
W:
	if 3 < u(bg) {
		goto X
	}
	bh = S
	K = 0
Y:
	if c&3<<2 == K {
		goto e
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(t+K)), 0, 4)))
	c6 = c5 - bh
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(w+K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+K)), 0, 4))) = c6 - c7
	bh = base.B2i32(u(c6) < u(c7)) + base.B2i32(u(c5) < u(bh))
	K = K + 4
	goto Y
X:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	c9 = c8 - S
	da = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = c9 - da
	if u(c8) < u(S) {
		goto Z
	}
	db = 0
aa:
	dc = 4
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(t+dc)), 0, 4)))
	bi = db - base.B2i32(u(c9) < u(da)) + dd
	de = *I(p.Add(a, base.MemoryEA(m, v(u(w+dc)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 4))) = bi - de
	bj = 8
	df = *I(p.Add(a, base.MemoryEA(m, v(u(t+bj)), 0, 4)))
	bk = df - base.B2i32(u(bi) < u(de)) - base.B2i32(u(dd) < u(bi))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(w+bj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+bj)), 0, 4))) = bk - dg
	bl = 12
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(t+bl)), 0, 4)))
	bm = dh - base.B2i32(u(bk) < u(dg)) - base.B2i32(u(df) < u(bk))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(w+bl)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+bl)), 0, 4))) = bm - di
	bn = 16
	s = s + bn
	t = t + bn
	w = w + bn
	S = base.B2i32(u(dh) < u(bm)) + base.B2i32(u(bm) < u(di))
	bg = bg + -4
	goto W
Z:
	db = -1
	goto aa
N:
	x = l3
	y = g
	z = l1
	T = 0
	bo = c
ab:
	if 3 < u(bo) {
		goto ac
	}
	bp = T
	L = 0
ad:
	if c&3<<2 == L {
		goto O
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(y+L)), 0, 4)))
	dk = dj - bp
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(z+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+L)), 0, 4))) = dk - dl
	bp = base.B2i32(u(dk) < u(dl)) + base.B2i32(u(dj) < u(bp))
	L = L + 4
	goto ad
ac:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	dn = dm - T
	do = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = dn - do
	if u(dm) < u(T) {
		goto ae
	}
	dp = 0
af:
	dq = 4
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(y+dq)), 0, 4)))
	bq = dp - base.B2i32(u(dn) < u(do)) + dr
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(z+dq)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+4)), 0, 4))) = bq - ds
	br = 8
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(y+br)), 0, 4)))
	bs = dt - base.B2i32(u(bq) < u(ds)) - base.B2i32(u(dr) < u(bq))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(z+br)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+br)), 0, 4))) = bs - du
	bt = 12
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(y+bt)), 0, 4)))
	bu = dv - base.B2i32(u(bs) < u(du)) - base.B2i32(u(dt) < u(bs))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(z+bt)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+bt)), 0, 4))) = bu - dw
	bv = 16
	x = x + bv
	y = y + bv
	z = z + bv
	T = base.B2i32(u(dv) < u(bu)) + base.B2i32(u(bu) < u(dw))
	bo = bo + -4
	goto ab
ae:
	dp = -1
	goto af
u:
	Fn1432(m, r, l3)
	a = m.M
	goto a
t:
	Fn1433(m, r, l3)
	a = m.M
	goto a
v:
	V = l3 + k<<2
	dy = Fn1397(m, l3, V, k)
	a = m.M
	if dy < 1 {
		goto ag
	}
	gJ = Fn1430(m, h, l3, V, k)
	a = m.M
ah:
	dz = h + c<<3
	Fn1482(m, h+c<<2, h, k, dz)
	a = m.M
	bx = dz
ai:
	Fn1482(m, r, l3, k, bx)
	a = m.M
	dA = 2
	by = c << (uint(dA) % 32)
	dB = r + by
	Fn1482(m, dB, V, k, bx)
	a = m.M
	gL = Fn1429(m, h, r, dB, c)
	a = m.M
	bz = h + by
	gM = Fn1430(m, bz, h, bz, c)
	a = m.M
	bA = r + k<<(uint(dA)%32)
	gN = Fn1429(m, bA, bA, bz, c)
	a = m.M
	dC = gL - gM + gN
	if dC == 0 {
		goto g
	}
	dD = bA + by
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 4)))
	dF = dE + dC
	*I(p.Add(a, u(dD))) = dF
	if u(dE) <= u(dF) {
		goto g
	}
	dG = 2
	W = k<<(uint(dG)%32) + c<<(uint(dG)%32) + r + 4
aj:
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	dH = gO + 1
	*I(p.Add(a, u(W))) = dH
	if dH == 0 {
		W = W + 4
		goto aj
	}
g:
	goto a
ak:
	bw = c << 2
	if bw == 0 {
		goto al
	}
	base.MemoryFill(m, h+bw, i(0), bw)
al:
	bx = h + c<<3
	goto ai
ag:
	if -1 < dy {
		goto ak
	}
	gK = Fn1430(m, h, V, l3, k)
	a = m.M
	goto ah
y:
	Fn1432(m, l0, l1)
	a = m.M
	goto b
x:
	Fn1433(m, l0, l1)
	a = m.M
	goto b
z:
	X = l1 + l<<2
	dI = Fn1397(m, l1, X, l)
	a = m.M
	if dI < 1 {
		goto am
	}
	gP = Fn1430(m, e, l1, X, l)
	a = m.M
an:
	dJ = e + c<<3
	Fn1482(m, e+c<<2, e, l, dJ)
	a = m.M
	bD = dJ
ao:
	Fn1482(m, l0, l1, l, bD)
	a = m.M
	dK = 2
	bE = c << (uint(dK) % 32)
	dL = l0 + bE
	Fn1482(m, dL, X, l, bD)
	a = m.M
	gR = Fn1429(m, e, l0, dL, c)
	a = m.M
	bF = e + bE
	gS = Fn1430(m, bF, e, bF, c)
	a = m.M
	bG = l0 + l<<(uint(dK)%32)
	gT = Fn1429(m, bG, bG, bF, c)
	a = m.M
	dM = gR - gS + gT
	if dM == 0 {
		goto h
	}
	dN = bG + bE
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 4)))
	dP = dO + dM
	*I(p.Add(a, u(dN))) = dP
	if u(dO) <= u(dP) {
		goto h
	}
	dQ = 2
	Y = l<<(uint(dQ)%32) + c<<(uint(dQ)%32) + l0 + 4
ap:
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	dR = gU + 1
	*I(p.Add(a, u(Y))) = dR
	if dR == 0 {
		Y = Y + 4
		goto ap
	}
h:
	goto b
aq:
	bC = c << 2
	if bC == 0 {
		goto ar
	}
	base.MemoryFill(m, e+bC, i(0), bC)
ar:
	bD = e + c<<3
	goto ao
am:
	if -1 < dI {
		goto aq
	}
	gQ = Fn1430(m, e, X, l1, l)
	a = m.M
	goto an
B:
	Fn1432(m, n, g)
	a = m.M
	goto c
A:
	Fn1433(m, n, g)
	a = m.M
	goto c
C:
	Z = g + o<<2
	dT = Fn1397(m, g, Z, o)
	a = m.M
	if dT < 1 {
		goto as
	}
	gV = Fn1430(m, e, g, Z, o)
	a = m.M
at:
	dU = e + c<<3
	Fn1482(m, e+c<<2, e, o, dU)
	a = m.M
	bJ = dU
au:
	Fn1482(m, n, g, o, bJ)
	a = m.M
	dV = 2
	bK = c << (uint(dV) % 32)
	dW = n + bK
	Fn1482(m, dW, Z, o, bJ)
	a = m.M
	gX = Fn1429(m, e, n, dW, c)
	a = m.M
	bL = e + bK
	gY = Fn1430(m, bL, e, bL, c)
	a = m.M
	bM = n + o<<(uint(dV)%32)
	gZ = Fn1429(m, bM, bM, bL, c)
	a = m.M
	dX = gX - gY + gZ
	if dX == 0 {
		goto i
	}
	dY = bM + bK
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 0, 4)))
	d0 = dZ + dX
	*I(p.Add(a, u(dY))) = d0
	if u(dZ) <= u(d0) {
		goto i
	}
	d1 = 2
	aa = o<<(uint(d1)%32) + c<<(uint(d1)%32) + n + 4
av:
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	d2 = g0 + 1
	*I(p.Add(a, u(aa))) = d2
	if d2 == 0 {
		aa = aa + 4
		goto av
	}
i:
	goto c
aw:
	bI = c << 2
	if bI == 0 {
		goto ax
	}
	base.MemoryFill(m, e+bI, i(0), bI)
ax:
	bJ = e + c<<3
	goto au
as:
	if -1 < dT {
		goto aw
	}
	gW = Fn1430(m, e, Z, g, o)
	a = m.M
	goto at
D:
	A = l3
	B = l0
	C = n
	b6 = 0
	bN = l2
ay:
	if 3 < u(bN) {
		goto az
	}
	b7 = b6
	N = 0
aA:
	if l2&3<<2 == N {
		goto aB
	}
	h8 = j(*U(p.Add(a, base.MemoryEA(m, v(u(B+N)), 0, 4))))
	h9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+N)), 0, 4))))
	gt = b7 + h8 + h9
	*U(p.Add(a, base.MemoryEA(m, v(u(A+N)), 0, 4))) = u(gt)
	b7 = j(v(gt) >> 32)
	N = N + 4
	goto aA
az:
	ia = j(*U(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))))
	ib = j(*U(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))))
	gu = b6 + ia + ib
	*U(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = u(gu)
	bO = 4
	ic = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+bO)), 0, 4))))
	id = j(*U(p.Add(a, base.MemoryEA(m, v(u(B+bO)), 0, 4))))
	ae = 32
	gv = ic + id + j(v(gu)>>(uint(ae)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(A+bO)), 0, 4))) = u(gv)
	bP = 8
	ie = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+bP)), 0, 4))))
	ig = j(*U(p.Add(a, base.MemoryEA(m, v(u(B+bP)), 0, 4))))
	gw = ie + ig + j(v(gv)>>(uint(ae)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(A+bP)), 0, 4))) = u(gw)
	bQ = 12
	ih = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+bQ)), 0, 4))))
	ii = j(*U(p.Add(a, base.MemoryEA(m, v(u(B+bQ)), 0, 4))))
	gx = ih + ii + j(v(gw)>>(uint(ae)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(A+bQ)), 0, 4))) = u(gx)
	bR = 16
	A = A + bR
	B = B + bR
	C = C + bR
	b6 = j(v(gx) >> (uint(ae) % 64))
	bN = bN + -4
	goto ay
aB:
	d3 = base.I32_wrap_i64(b7)
	goto E
F:
	D = bS
	E = l3
	F = bS
	ab = 0
	bT = l2
aC:
	if 3 < u(bT) {
		goto aD
	}
	ac = ab
	O = 0
aE:
	if l2&3<<2 == O {
		ei = ac
		goto G
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(E+O)), 0, 4)))
	d5 = d4 - ac
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(F+O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+O)), 0, 4))) = d5 - d6
	ac = base.B2i32(u(d5) < u(d6)) + base.B2i32(u(d4) < u(ac))
	O = O + 4
	goto aE
aD:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	d8 = d7 - ab
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = d8 - d9
	if u(d7) < u(ab) {
		goto aF
	}
	ea = 0
aG:
	eb = 4
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(E+eb)), 0, 4)))
	bU = ea - base.B2i32(u(d8) < u(d9)) + ec
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(F+eb)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+4)), 0, 4))) = bU - ed
	bV = 8
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(E+bV)), 0, 4)))
	bW = ee - base.B2i32(u(bU) < u(ed)) - base.B2i32(u(ec) < u(bU))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(F+bV)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+bV)), 0, 4))) = bW - ef
	bX = 12
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(E+bX)), 0, 4)))
	bY = eg - base.B2i32(u(bW) < u(ef)) - base.B2i32(u(ee) < u(bW))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(F+bX)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+bX)), 0, 4))) = bY - eh
	bZ = 16
	D = D + bZ
	E = E + bZ
	F = F + bZ
	ab = base.B2i32(u(eg) < u(bY)) + base.B2i32(u(bY) < u(eh))
	bT = bT + -4
	goto aC
aF:
	ea = -1
	goto aG
H:
	G = b0
	H = b0
	J = bS
	b8 = 0
	b1 = l2
aH:
	if 3 < u(b1) {
		goto aI
	}
	b9 = b8
	P = 0
aJ:
	if l2&3<<2 == P {
		goto aK
	}
	ij = j(*U(p.Add(a, base.MemoryEA(m, v(u(H+P)), 0, 4))))
	ik = j(*U(p.Add(a, base.MemoryEA(m, v(u(J+P)), 0, 4))))
	gy = b9 + ij + ik
	*U(p.Add(a, base.MemoryEA(m, v(u(G+P)), 0, 4))) = u(gy)
	b9 = j(v(gy) >> 32)
	P = P + 4
	goto aJ
aI:
	il = j(*U(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))))
	im = j(*U(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))))
	gz = b8 + il + im
	*U(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = u(gz)
	b2 = 4
	in = j(*U(p.Add(a, base.MemoryEA(m, v(u(J+b2)), 0, 4))))
	io = j(*U(p.Add(a, base.MemoryEA(m, v(u(H+b2)), 0, 4))))
	af = 32
	gA = in + io + j(v(gz)>>(uint(af)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(G+b2)), 0, 4))) = u(gA)
	b3 = 8
	ip = j(*U(p.Add(a, base.MemoryEA(m, v(u(J+b3)), 0, 4))))
	iq = j(*U(p.Add(a, base.MemoryEA(m, v(u(H+b3)), 0, 4))))
	gB = ip + iq + j(v(gA)>>(uint(af)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(G+b3)), 0, 4))) = u(gB)
	b4 = 12
	ir = j(*U(p.Add(a, base.MemoryEA(m, v(u(J+b4)), 0, 4))))
	is = j(*U(p.Add(a, base.MemoryEA(m, v(u(H+b4)), 0, 4))))
	gC = ir + is + j(v(gB)>>(uint(af)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(G+b4)), 0, 4))) = u(gC)
	b5 = 16
	G = G + b5
	H = H + b5
	J = J + b5
	b8 = j(v(gC) >> (uint(af) % 64))
	b1 = b1 + -4
	goto aH
aK:
	ej = base.I32_wrap_i64(b9)
	goto I
}
func Fn1603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, z, l, n, A, o, f, q, g, h, B, d, C, D, r i
	var E, s, t, w, F, G, e, H, J, K, L, N, O, x, P, Q i
	var R, S, T, U, b, V, W, j, X, k i
	y = m.G0
	c = y - 32
	m.G0 = c
	if l3 != 2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	n = z
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	f = n
	q = 1
	g = A
f:
	h = 786690
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if B == 0 {
		b = h
		goto b
	}
	if base.B2i32(l3 == 2)&base.B2i32(f == 0) != 0 {
		b = h
		goto b
	}
	if q&base.B2i32(g == 0) != 0 {
		b = h
		goto b
	}
	d = 524295
	C = Fn1280(m, l0, l2, 128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = d
		goto b
	}
	r = *I(p.Add(a, v(u(l1))+8))
	if r != 0 {
		goto g
	}
	s = -1
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = s
	if l3 == 1 {
		goto i
	}
	t = 119917
j:
	if l3 == 2 {
		goto k
	}
	w = t
l:
	*I(p.Add(a, v(u(c))+16)) = w
	F = Fn1302(m, l0, 9330836, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 1 {
		b = d
		goto b
	}
	e = l2 + 4
	H = Fn1601(m, l0, 1026636, f, 0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		b = d
		goto b
	}
	K = Fn1601(m, l0, 1026649, g, 0, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		b = d
		goto b
	}
	N = Fn3428(m, l0, l1+8, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		b = d
		goto b
	}
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if P == 0 {
		k = x
		goto c
	}
	Q = Fn1280(m, l0, e, 128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		b = d
		goto b
	}
	S = *I(p.Add(a, v(u(l1))+64))
	*I(p.Add(a, u(c))) = S
	T = Fn1302(m, l0, 1558920, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 < T {
		k = x
		goto c
	}
	b = d
b:
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 527284, 297, 75905)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 5, b, j, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = j
c:
	m.G0 = c + 32
	return k
m:
	o = 0
	f = o
	q = l
	g = o
	goto f
d:
	l = 0
	if l3 == l {
		goto m
	}
	n = 0
	goto e
a:
	return 0
g:
	E = Fn1358(m, r)
	a = m.M
	s = E
	goto h
i:
	t = 30500
	goto j
k:
	w = 30485
	goto l
}
func Fn1911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, b, q, J, K, r, s, L, t, N, w, e, x, y, O i
	var P, Q, R, z, A, S, T, B, C, D, f, U, V, W, X, h i
	var j, g, l, E, Y, Z, F, G, n, aa, ab, o, ac, c i
	d = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	if l0 == d {
		c = d
		goto a
	}
	q = Fn3819(m, l1, 356188)
	a = m.M
	if q == 0 {
		goto h
	}
	J = Fn3822(m, q, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	s = 0
	L = Fn2005(m, l0)
	a = m.M
	if 1 < u(r) {
		e = s
		goto c
	}
	t = Fn2045(m, L)
	a = m.M
	if t == 0 {
		e = s
		goto c
	}
	N = Fn1403(m, t)
	a = m.M
	if N != 0 {
		e = 1
		goto c
	}
	w = 1
	if r != w {
		goto i
	}
	Fn2007(m, l0, 4096)
	a = m.M
	x = 1
j:
	if x == 0 {
		c = d
		goto a
	}
h:
	y = Fn3819(m, l1, 499850)
	a = m.M
	if y == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	O = Fn3822(m, y, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		c = d
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if Q != 0 {
		goto l
	}
	z = 2
m:
	*I(p.Add(a, v(u(l0))+24)) = R&-3 | z
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	A = Fn3819(m, l1, 99345)
	a = m.M
	if A == 0 {
		goto e
	}
	S = Fn1912(m, A, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto n
	}
	B = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = B
	C = *I(p.Add(a, v(u(l0))+12))
	if C == 0 {
		goto e
	}
	Fn2051(m, C, B)
	a = m.M
e:
	D = 1
	f = Fn3819(m, l1, 321156)
	a = m.M
	if f == 0 {
		c = D
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	switch U + -4 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
d:
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	x = e
	goto j
i:
	Fn2016(m, l0, 4096)
	a = m.M
	e = w
	goto c
l:
	z = 0
	goto m
n:
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn2573(m, 530143, 524, 536469)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	o = 0
	Fn2574(m, 16, 104, o, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = o
	goto a
f:
	if j != 0 {
		goto q
	}
	G = 0
r:
	Fn2016(m, l0, 24576)
	a = m.M
	Fn2007(m, l0, G)
	a = m.M
	n = 1
g:
	if n != 0 {
		c = D
		goto a
	}
	goto d
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(b))+12)) = h
	if h == 0 {
		goto d
	}
	j = h
	goto f
p:
	V = Fn3864(m, f, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto d
	}
	X = *I(p.Add(a, v(u(b))+12))
	j = X
	goto f
q:
	g = -32
s:
	l = 0
	E = g + 8
	if E == l {
		n = l
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[0]))), 0, 4)))
	Z = Fn3764(m, j, Y)
	a = m.M
	if Z != 0 {
		g = E
		goto s
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 4)))
	if F == -1 {
		n = l
		goto g
	}
	G = F
	goto r
}
func Fn3613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, h, c, R, o, q, r, s, t, w, x, y, z, A, C, D i
	var j, k, l, E, f, d, e, g, F, G, H, J, K, L, S, T i
	var U, n, N, V, O, W, P, X, Y, Z, aa i
	Q = m.G0
	h = 16
	c = Q - h
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 7, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(o)
	q = i(*B(p.Add(a, v(u(l4))+6)))
	*B(p.Add(a, v(u(c))+14)) = b(q)
	r = i(*B(p.Add(a, v(u(l4))+5)))
	*B(p.Add(a, v(u(c))+13)) = b(r)
	s = i(*B(p.Add(a, v(u(l4))+4)))
	*B(p.Add(a, v(u(c))+12)) = b(s)
	t = i(*B(p.Add(a, v(u(l4))+3)))
	*B(p.Add(a, v(u(c))+11)) = b(t)
	w = i(*B(p.Add(a, v(u(l4))+2)))
	*B(p.Add(a, v(u(c))+10)) = b(w)
	x = i(*B(p.Add(a, v(u(l4))+1)))
	*B(p.Add(a, v(u(c))+9)) = b(x)
	y = i(*B(p.Add(a, u(l4))))
	*B(p.Add(a, v(u(c))+8)) = b(y)
	z = 8
	A = 24
	C = s | r<<(uint(z)%32) | q<<(uint(h)%32) | o<<(uint(A)%32)
	*I(p.Add(a, v(u(c))+4)) = C
	D = y | x<<(uint(z)%32) | w<<(uint(h)%32) | t<<(uint(A)%32)
	*I(p.Add(a, u(c))) = D
	j = l0
	k = l1
	l = l2
	E = R
	f = 0
	d = C
	e = D
	for {
		g = E & 7
		if l == 0 {
			break
		}
		if g != 0 {
			J = f
			K = d
			L = e
		} else {
			F = 1
			Fn3606(m, c, l3, F)
			a = m.M
			G = *I(p.Add(a, u(c)))
			*I(p.Add(a, v(u(c))+8)) = G
			H = *I(p.Add(a, v(u(c))+4))
			*I(p.Add(a, v(u(c))+12)) = H
			J = f + F
			K = H
			L = G
		}
		S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8+g)), 0, 1))))
		T = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
		U = S ^ T
		*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(U)
		n = 1
		j = j + n
		k = k + n
		l = l + -1
		E = g + n
		f = J
		d = K
		e = L
		continue
		break
	}
	if f == 0 {
	} else {
		*B(p.Add(a, v(u(l4))+4)) = b(d)
		*B(p.Add(a, u(l4))) = b(e)
		N = 24
		V = i(u(d) >> (uint(N) % 32))
		*B(p.Add(a, v(u(l4))+7)) = b(V)
		O = 16
		W = i(u(d) >> (uint(O) % 32))
		*B(p.Add(a, v(u(l4))+6)) = b(W)
		P = 8
		X = i(u(d) >> (uint(P) % 32))
		*B(p.Add(a, v(u(l4))+5)) = b(X)
		Y = i(u(e) >> (uint(N) % 32))
		*B(p.Add(a, v(u(l4))+3)) = b(Y)
		Z = i(u(e) >> (uint(O) % 32))
		*B(p.Add(a, v(u(l4))+2)) = b(Z)
		aa = i(u(e) >> (uint(P) % 32))
		*B(p.Add(a, v(u(l4))+1)) = b(aa)
	}
	*I(p.Add(a, u(l5))) = g
	m.G0 = c + 16
	return
}
func Fn3945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, d, n, z, c, A, C, D, E, F, e, G, g, o, H, J i
	var K, h, L, N, O, P, j, s, t, w, x, k, q, Q, R, S i
	var T, U, V, W, l, X, Y, Z, aa, ab, ac, r, ad, ae, af, ag i
	var ah, ai, aj, f i
	_, _, _, _, _ = S, U, Y, ae, ai
	y = m.G0
	d = y - 128
	m.G0 = d
	base.MemoryFill(m, d+12, i(0), i(116))
	if l1 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
h:
	n = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn3934(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		f = n
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	D = Fn9564(m, C)
	a = m.M
	if base.B2i32(D == 0) == 0 {
		f = n
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = E
	F = *I(p.Add(a, v(u(c))+4))
	e = Fn4789(m, F, d+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+4))
	if e == -1 {
		goto i
	}
	o = 0
	if g == o {
		h = o
		goto c
	}
	if e < 0 {
		h = o
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if H <= e {
		h = 0
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+e<<2)), 0, 4)))
	h = K
c:
	l = h
d:
	X = *I(p.Add(a, v(u(c))+16))
	Y = Fn9562(m, X)
	a = m.M
	if l1 == 0 {
		goto e
	}
	Z = Fn3937(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 529502, 694, 386974)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 15, 524303, r, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = r
b:
	m.G0 = d + 128
	return f
a:
	return 0
i:
	L = Fn4792(m, g, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	O = Fn3946(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto k
	}
	j = *I(p.Add(a, v(u(c))+4))
	if j != 0 {
		goto l
	}
f:
	T = *I(p.Add(a, v(u(c))+16))
	U = Fn9562(m, T)
	a = m.M
	f = n
	goto b
k:
	if l2 != 0 {
		l = l0
		goto d
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	W = V & 254
	*B(p.Add(a, v(u(c))+36)) = b(W)
	l = l0
	goto d
l:
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if s < t {
		goto m
	}
	w = s
n:
	x = 0
	k = x
	q = x
o:
	if w == k {
		goto p
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+q)), 0, 4)))
	if R != l0 {
		goto q
	}
	S = Fn4787(m, j, k)
	a = m.M
p:
	goto f
m:
	w = t
	goto n
q:
	k = k + 1
	q = q + 4
	goto o
e:
	if e < 0 {
		goto r
	}
	ae = Fn3929(m, l0, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn3930(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	f = 1
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	goto e
r:
	ah = *I(p.Add(a, v(u(l0))+40))
	ai = Fn2406(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4636(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, b, a6, c, a7, d, a8, a9, ba, S, n, T, x, bb, av, aw i
	var ax, H, o, U, V, ay, bc, W, bd, be, bf, az, aA, bg, bh, bi i
	var X, y, q, Y, z, bj, aB, aC, aD, J, r, Z, aa, aE, bk, ab i
	var bl, bm, bn, aF, aG, bo, bp, bq, ac, aH, e, br, aI, f, bs, aJ i
	var g, bt, aK, A, bu, bv, bw, K, ad, bx, by, bz, h, ae, C, bA i
	var aL, aM, aN, L, s, af, ag, aO, bB, ah, bC, bD, bE, aP, aQ, bF i
	var bG, bH, ai, aR, D, bI, bJ, bK, N, aj, bL, bM, bN, j, ak, E i
	var bO, aS, aT, aU, O, t, al, am, aV, bP, an, bQ, bR, bS, aW, aX i
	var bT, bU, bV, ao, aY, F, bW, bX, bY, P, ap, bZ, b0, b1, k, aq i
	var G, b2, aZ, a0, a1, Q, w, ar, as, a2, b3, at, b4, b5, b6, a3 i
	var a4, b7, b8, b9, au, a5, l, ca, cb, cc i
	_, _, _, _, _, _ = a9, bc, bk, bB, bP, b3
	R = 0
	b = Fn4780(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	c = Fn4780(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	d = Fn4780(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if b == 0 {
		l = R
		goto a
	}
	if c == 0 {
		l = R
		goto a
	}
	if d == 0 {
		l = R
		goto a
	}
	a9 = Fn4635(m, l0, b, c, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	S = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == S {
		y = S
		goto n
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	x = T + -1
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if bb&4 == 0 {
		goto s
	}
	av = *I(p.Add(a, v(u(n))+8))
	aw = 0
	if aw < av {
		goto t
	}
	ax = aw
u:
	H = 0
	o = H
	U = H
	V = H
	ay = H
v:
	if ax == o {
		goto w
	}
	bc = base.B2i32(x == o)
	if x == o {
		goto x
	}
	W = ay
y:
	bd = *I(p.Add(a, u(n)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd+U)), 0, 4)))
	bf = Fn1357(m, be)
	a = m.M
	if x == o {
		goto z
	}
	az = 0
A:
	o = o + 1
	U = U + 4
	V = (W^-1)&32 + V + az
	ay = W
	goto v
b:
	return 0
a:
	Fn4778(m, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	Fn4778(m, c)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	Fn4778(m, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	return l
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if q == 0 {
		aH = S
		goto o
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	z = Y + -1
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if bj&4 == 0 {
		goto B
	}
	aB = *I(p.Add(a, v(u(q))+8))
	aC = 0
	if aC < aB {
		goto C
	}
	aD = aC
D:
	J = 0
	r = J
	Z = J
	aa = J
	aE = J
E:
	if aD == r {
		goto F
	}
	bk = base.B2i32(z == r)
	if z == r {
		goto G
	}
	ab = aE
H:
	bl = *I(p.Add(a, u(q)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl+Z)), 0, 4)))
	bn = Fn1357(m, bm)
	a = m.M
	if z == r {
		goto I
	}
	aF = 0
J:
	r = r + 1
	Z = Z + 4
	aa = (ab^-1)&32 + aa + aF
	aE = ab
	goto E
c:
	y = X
	goto n
s:
	if T != 0 {
		goto K
	}
	X = 0
	goto c
t:
	ax = av
	goto u
w:
	if T != 0 {
		goto L
	}
	aA = 0
M:
	X = aA
	goto c
x:
	W = -1
	goto y
z:
	az = bf
	goto A
L:
	aA = V
	goto M
K:
	bg = *I(p.Add(a, u(n)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+x<<2)), 0, 4)))
	bi = Fn1357(m, bh)
	a = m.M
	X = bi + x<<5
	goto c
o:
	if y < aH {
		l = 0
		goto a
	}
	e = 0
N:
	if c != 0 {
		goto O
	}
	aI = -1
P:
	if e < aI {
		goto Q
	}
	f = 0
R:
	if b != 0 {
		goto S
	}
	aJ = -1
T:
	if f < aJ {
		goto U
	}
	g = 0
V:
	if d != 0 {
		goto W
	}
	aK = -1
X:
	if g < aK {
		goto Y
	}
	l = 1
	goto a
d:
	aH = ac
	goto o
B:
	if Y != 0 {
		goto Z
	}
	ac = 0
	goto d
C:
	aD = aB
	goto D
F:
	if Y != 0 {
		goto aa
	}
	aG = 0
ab:
	ac = aG
	goto d
G:
	ab = -1
	goto H
I:
	aF = bn
	goto J
aa:
	aG = aa
	goto ab
Z:
	bo = *I(p.Add(a, u(q)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo+z<<2)), 0, 4)))
	bq = Fn1357(m, bp)
	a = m.M
	ac = bq + z<<5
	goto d
ac:
	l = F
	goto a
Q:
	F = 0
	if c == F {
		P = F
		goto e
	}
	if e < 0 {
		P = F
		goto e
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bW <= e {
		P = 0
		goto e
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX+e<<2)), 0, 4)))
	P = bY
e:
	if P == 0 {
		a5 = F
		goto p
	}
	ap = 0
	if c == ap {
		k = ap
		goto f
	}
	if e < 0 {
		k = ap
		goto f
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bZ <= e {
		k = 0
		goto f
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0+e<<2)), 0, 4)))
	k = b1
f:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	G = aq + -1
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if b2&4 == 0 {
		goto ad
	}
	aZ = *I(p.Add(a, v(u(k))+8))
	a0 = 0
	if a0 < aZ {
		goto ae
	}
	a1 = a0
af:
	Q = 0
	w = Q
	ar = Q
	as = Q
	a2 = Q
ag:
	if a1 == w {
		goto ah
	}
	b3 = base.B2i32(G == w)
	if G == w {
		goto ai
	}
	at = a2
aj:
	b4 = *I(p.Add(a, u(k)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4+ar)), 0, 4)))
	b6 = Fn1357(m, b5)
	a = m.M
	if G == w {
		goto ak
	}
	a3 = 0
al:
	w = w + 1
	ar = ar + 4
	as = (at^-1)&32 + as + a3
	a2 = at
	goto ag
O:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aI = br
	goto P
U:
	D = 0
	if b == D {
		N = D
		goto g
	}
	if f < 0 {
		N = D
		goto g
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if bI <= f {
		N = 0
		goto g
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+f<<2)), 0, 4)))
	N = bK
g:
	if N == 0 {
		aY = D
		goto q
	}
	aj = 0
	if b == aj {
		j = aj
		goto h
	}
	if f < 0 {
		j = aj
		goto h
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if bL <= f {
		j = 0
		goto h
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+f<<2)), 0, 4)))
	j = bN
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	E = ak + -1
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 1))))
	if bO&4 == 0 {
		goto am
	}
	aS = *I(p.Add(a, v(u(j))+8))
	aT = 0
	if aT < aS {
		goto an
	}
	aU = aT
ao:
	O = 0
	t = O
	al = O
	am = O
	aV = O
ap:
	if aU == t {
		goto aq
	}
	bP = base.B2i32(E == t)
	if E == t {
		goto ar
	}
	an = aV
as:
	bQ = *I(p.Add(a, u(j)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+al)), 0, 4)))
	bS = Fn1357(m, bR)
	a = m.M
	if E == t {
		goto at
	}
	aW = 0
au:
	t = t + 1
	al = al + 4
	am = (an^-1)&32 + am + aW
	aV = an
	goto ap
S:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aJ = bs
	goto T
Y:
	A = 0
	if d == A {
		K = A
		goto i
	}
	if g < 0 {
		K = A
		goto i
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bu <= g {
		K = 0
		goto i
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+g<<2)), 0, 4)))
	K = bw
i:
	if K == 0 {
		aR = A
		goto r
	}
	ad = 0
	if d == ad {
		h = ad
		goto j
	}
	if g < 0 {
		h = ad
		goto j
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bx <= g {
		h = 0
		goto j
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by+g<<2)), 0, 4)))
	h = bz
j:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	C = ae + -1
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if bA&4 == 0 {
		goto av
	}
	aL = *I(p.Add(a, v(u(h))+8))
	aM = 0
	if aM < aL {
		goto aw
	}
	aN = aM
ax:
	L = 0
	s = L
	af = L
	ag = L
	aO = L
ay:
	if aN == s {
		goto az
	}
	bB = base.B2i32(C == s)
	if C == s {
		goto aA
	}
	ah = aO
aB:
	bC = *I(p.Add(a, u(h)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC+af)), 0, 4)))
	bE = Fn1357(m, bD)
	a = m.M
	if C == s {
		goto aC
	}
	aP = 0
aD:
	s = s + 1
	af = af + 4
	ag = (ah^-1)&32 + ag + aP
	aO = ah
	goto ay
W:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aK = bt
	goto X
r:
	if aR <= y {
		g = g + 1
		goto V
	}
	l = A
	goto a
k:
	aR = ai
	goto r
av:
	if ae != 0 {
		goto aE
	}
	ai = 0
	goto k
aw:
	aN = aL
	goto ax
az:
	if ae != 0 {
		goto aF
	}
	aQ = 0
aG:
	ai = aQ
	goto k
aA:
	ah = -1
	goto aB
aC:
	aP = bE
	goto aD
aF:
	aQ = ag
	goto aG
aE:
	bF = *I(p.Add(a, u(h)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+C<<2)), 0, 4)))
	bH = Fn1357(m, bG)
	a = m.M
	ai = bH + C<<5
	goto k
q:
	if aY <= y {
		f = f + 1
		goto R
	}
	l = D
	goto a
l:
	aY = ao
	goto q
am:
	if ak != 0 {
		goto aH
	}
	ao = 0
	goto l
an:
	aU = aS
	goto ao
aq:
	if ak != 0 {
		goto aI
	}
	aX = 0
aJ:
	ao = aX
	goto l
ar:
	an = -1
	goto as
at:
	aW = bS
	goto au
aI:
	aX = am
	goto aJ
aH:
	bT = *I(p.Add(a, u(j)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT+E<<2)), 0, 4)))
	bV = Fn1357(m, bU)
	a = m.M
	ao = bV + E<<5
	goto l
p:
	if a5 <= y {
		e = e + 1
		goto N
	}
	goto ac
m:
	a5 = au
	goto p
ad:
	if aq != 0 {
		goto aK
	}
	au = 0
	goto m
ae:
	a1 = aZ
	goto af
ah:
	if aq != 0 {
		goto aL
	}
	a4 = 0
aM:
	au = a4
	goto m
ai:
	at = -1
	goto aj
ak:
	a3 = b6
	goto al
aL:
	a4 = as
	goto aM
aK:
	b7 = *I(p.Add(a, u(k)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7+G<<2)), 0, 4)))
	b9 = Fn1357(m, b8)
	a = m.M
	au = b9 + G<<5
	goto m
}
func Fn6804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, h, q, e, r, s, t, f, w, j, x i
	var y, z, A, C, D, E, F, G, g, H, J, K, L, N, O, b i
	k = m.G0
	c = k - 32
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 521937, 393, 55823)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 786690, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = d
b:
	m.G0 = c + 32
	return b
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if 3 < u(h) {
		e = 0
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 9653168, 4)))
	e = q
f:
	if l2&1 == 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l1))+68))
	if r != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 521937, 414, 55823)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 221, f, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = f
		goto b
	}
a:
	return 0
c:
	L = *I(p.Add(a, v(u(l1))+72))
	N = Fn2865(m, l0, 1028250, l1+9, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = base.B2i32(N != 0)
	goto b
g:
	if l2&2 == 0 {
		goto c
	}
	E = i(*B(p.Add(a, v(u(l1))+8)))
	if E&1 != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 521937, 425, 55823)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 220, g, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = g
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = e
	j = 0
	x = Fn1302(m, l0, 9324464, c+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 1 {
		b = j
		goto b
	}
	z = *I(p.Add(a, v(u(l1))+68))
	A = *I(p.Add(a, v(u(l1))+72))
	C = Fn2865(m, l0, 1026744, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = j
		goto b
	}
	goto c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	J = Fn1302(m, l0, 9324484, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 1 <= J {
		goto c
	}
	b = 0
	goto b
}
func Fn7967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, C, f, D, e, d, E, o, F, c, q, r, h, s, j, g i
	var G, t, k, w, x, l, n, H, y, J, K, z, L i
	_ = D
	A = l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	D = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	e = l0
f:
	d = l1 - e
	E = *I(p.Add(a, v(u(l0))+8))
	if f < 0 {
		goto g
	}
	o = 10
h:
	F = *I(p.Add(a, v(u(l0))+4))
	if f < 0 {
		goto i
	}
	c = f
j:
	if o != c {
		goto k
	}
	q = 2147483639
	if c == q {
		goto l
	}
	if 1073741810 < u(c) {
		j = q
		goto m
	}
	r = 1
	if c != 0 {
		goto n
	}
	h = r
o:
	if u(h) < 11 {
		goto p
	}
	s = h | 7 + 1
q:
	j = s
m:
	g = Fn9012(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l1 == e {
		goto b
	}
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, g, e, d)
b:
	if c == d {
		goto c
	}
	t = c - d
	if t == 0 {
		goto c
	}
	base.MemoryCopy(m, g+d+1, e+d, t)
c:
	k = c + 1
	if k == 11 {
		goto r
	}
	Fn9018(m, e, k)
	a = m.M
r:
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = j | -2147483648
	l = g
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(l+d)), 0, 1))) = b(A)
	n = c + 1
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 1))) = b(H)
	y = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < y {
		goto t
	}
	*I(p.Add(a, v(u(l0))+4)) = n
u:
	K = *I(p.Add(a, u(l0)))
	if y < 0 {
		goto v
	}
	z = l0
w:
	return z + d
e:
	e = C
	goto f
l:
	Fn9654(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if c == d {
		goto d
	}
	w = c - d
	if w == 0 {
		goto d
	}
	x = e + d
	base.MemoryCopy(m, x+1, x, w)
d:
	l = e
	goto s
g:
	o = E&2147483647 + -1
	goto h
i:
	c = F
	goto j
n:
	h = c << (uint(r) % 32)
	goto o
p:
	s = 11
	goto q
a:
	return 0
t:
	J = n & 127
	*B(p.Add(a, v(u(l0))+11)) = b(J)
	goto u
v:
	z = K
	goto w
}
func Fn8770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, y, z, o, A, d, G, C, q, r, D, e, E, J, K, L i
	var s, N, c, j, O, f, g, F, l, P, t, Q, w, x, R, S i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = n + l1<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 396, 4)))
	*I(p.Add(a, v(u(y))+396)) = z + 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4512, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if u(A+-4072) <= 4294963207 {
		goto d
	}
	q = o
	r = A
e:
	D = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = r + D
	e = q + r
	E = e + 13
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	K = J&61440 | 1344
	*H(p.Add(a, u(E))) = h(K)
	L = 33
	*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 1))) = b(L)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 4))) = l1
	s = e + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9699244
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if c == 0 {
		goto f
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if j != O {
		x = j
		goto g
	}
	f = *I(p.Add(a, u(c)))
	g = j - f
	F = g << 1
	if f != c+12 {
		goto h
	}
	l = Fn9055(m, F)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	if j == f {
		goto c
	}
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, l, f, g)
c:
	*I(p.Add(a, u(c))) = l
	w = l
i:
	*I(p.Add(a, v(u(c))+8)) = w + g>>1<<2
	x = w + g
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = s
	*I(p.Add(a, v(u(c))+4)) = x + 4
f:
	return s
b:
	Fn9185(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = Fn9055(m, 4096)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = C
	*I(p.Add(a, u(d))) = o
	*I(p.Add(a, v(u(n))+v(k[2]))) = d
	q = d
	r = C
	goto e
a:
	return 0
h:
	t = Fn9061(m, f, F)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = t
	if t == 0 {
		goto b
	}
	w = t
	goto i
}
func Fn8954(m *base.Module) {
	a := m.M
	var d, c, b, e, f, g, h i
	var k j
	d = m.G1
	c = d + 0
	if c == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	if k&-256 == 4849336966747728640 {
		goto c
	}
a:
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14761816), 4)))))
	Fn8955(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn8955(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn8955(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g, h i
	var k j
	_ = e
	a = m.G0
	m.T0[l0].(func(*base.Module))(m)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn8984(m, 474114, 0)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	if d != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = a
	e = Fn9042(m, i(k))
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn8984(m, 264447, 0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn9042(m *base.Module, l0 int32) int32 {
	a := m.M
	var h j
	var k, b, c, d, e, f, g, l, n, o, q i
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	k = m.G1
	b = k + 0
	c = l0 + -48
	if h&-256 != 4849336966747728640 {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if o != 0 {
			Fn8954(m)
			a = m.M
			q = m.ExcPending
			if q != 0 {
				return 0
			}
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*I(p.Add(a, u(b))) = c
			return l0 + 32
		}
	} else {
		d = l0 + -28
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = e >> 31
		*I(p.Add(a, u(d))) = e ^ f - f + 1
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if c == g {
		} else {
			*I(p.Add(a, u(b))) = c
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+-32)), 0, 4))) = g
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = l + -1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-8)), 0, 4)))
		return n
	}
}
func Fn9855(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, ap, c, aq, S, ar, as, l, at, au, T, av, aw, ax, ay, az i
	var aA, G, aB, U, aC, aD, t, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, V, W, aO, w, x, aP, aQ, aR, X, Y, Z, n, o, aa, ab i
	var H, aS, f, aT, y, d, K, L, aU, g, aV, z, N, e, O, h i
	var ac, aW, P, j, ad, aX, A, Q, aY, ae, af, q, ag, r, ah, C i
	var D, E, s, aZ, ai, aj, a0, R, ak, a1, al, am, an, ao, a2, a3 i
	var a4, k i
	F = 0
	ap = m.G0
	c = ap - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = F
	*I(p.Add(a, v(u(c))+64)) = 9
	*B(p.Add(a, v(u(c))+68)) = b(F)
	*J(p.Add(a, v(u(c))+56)) = 1
	*I(p.Add(a, v(u(c))+72)) = c + 76
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 152, 4)))
	l = m.T0[as].(func(*base.Module, i, i) i)(m, S, c+56)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	au = m.G1
	T = au + 384
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8964, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 72, 4)))
	if ax == 3 {
		k = F
		goto a
	}
	ay = *I(p.Add(a, u(l0)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 106, 1))))
	if aA != 0 {
		goto d
	}
	G = 0
	*I(p.Add(a, v(u(c))+20)) = G
	*I(p.Add(a, v(u(c))+8)) = 9
	*B(p.Add(a, v(u(c))+12)) = b(G)
	*J(p.Add(a, u(c))) = 1
	*I(p.Add(a, v(u(c))+16)) = c + 20
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 152, 4)))
	t = m.T0[aD].(func(*base.Module, i, i) i)(m, U, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	aF = *I(p.Add(a, u(T)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8964, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 72, 4)))
	if aH == 3 {
		k = G
		goto a
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 106, 1))))
	if aK != 0 {
		goto d
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if aL != 1 {
		goto i
	}
	aM = *I(p.Add(a, v(u(l0))+16))
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 106, 1))) = b(aN)
i:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 1))))
	if V != W {
		goto j
	}
	aO = *I(p.Add(a, v(u(t))+4))
	w = 8
	x = 9
	aP = base.I32_div_s(aO+w, x)
	aQ = *I(p.Add(a, v(u(l))+4))
	aR = base.I32_div_s(aQ+w, x)
	X = *I(p.Add(a, u(t)))
	Y = base.I32_div_s(X+w, x)
	Z = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aa = *I(p.Add(a, u(l)))
	ab = base.I32_div_s(aa+w, x)
	H = o + ab<<(uint(Z)%32)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aS != 0 {
		d = o
		K = ab
		goto k
	}
	if aa < 1 {
		y = o
		goto e
	}
	f = o + 4
l:
	if u(H) <= u(f) {
		y = f
		goto e
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aT == 0 {
		f = f + 4
		goto l
	}
	y = f
e:
	d = y
	K = (H - y) >> 2
k:
	L = n + Y<<(uint(Z)%32)
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aU != 0 {
		N = Y
		e = n
		goto m
	}
	if X < 1 {
		z = n
		goto f
	}
	g = n + 4
n:
	if u(L) <= u(g) {
		z = g
		goto f
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aV == 0 {
		g = g + 4
		goto n
	}
	z = g
f:
	N = (L - z) >> 2
	e = z
m:
	if N <= K {
		goto o
	}
	R = 1
g:
	ak = R
p:
	a1 = i(*B(p.Add(a, v(u(l))+12)))
	if a1 == ak {
		goto q
	}
	al = -1
r:
	am = al
s:
	k = am
a:
	m.G0 = c + 112
	return k
c:
	return 0
d:
	ao = -1
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if a2 != 1 {
		k = ao
		goto a
	}
	a3 = *I(p.Add(a, v(u(l0))+16))
	a4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 106, 1))) = b(a4)
	k = ao
	goto a
j:
	if u(W) < u(V) {
		goto t
	}
	an = 1
u:
	k = an
	goto a
o:
	if N != K {
		goto h
	}
	O = aR<<2 + -4
v:
	h = H + O
	ac = base.B2i32(u(h) < u(d))
	if u(h) < u(d) {
		goto w
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aW == 0 {
		O = O + -4
		goto v
	}
w:
	P = aP<<2 + -4
x:
	j = L + P
	ad = base.B2i32(u(j) < u(e))
	if u(j) < u(e) {
		goto y
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if aX == 0 {
		P = P + -4
		goto x
	}
y:
	if u(d) <= u(h) {
		goto z
	}
	C = d
	D = e
	E = ac
	s = ad
b:
	if E != 0 {
		goto A
	}
	if s != 0 {
		goto h
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ai = C
	aj = aZ
B:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	R = base.B2i32(a0 < aj)
	goto g
h:
	ak = 0
	goto p
A:
	if s != 0 {
		goto C
	}
	R = 1
	goto g
z:
	if u(j) < u(e) {
		C = d
		D = e
		E = ac
		s = ad
		goto b
	}
	A = d
	Q = e
D:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aY != ae {
		ai = A
		aj = ae
		goto B
	}
	af = 4
	q = Q + af
	ag = base.B2i32(u(j) < u(q))
	r = A + af
	ah = base.B2i32(u(h) < u(r))
	if u(h) < u(r) {
		C = r
		D = q
		E = ah
		s = ag
		goto b
	}
	if u(q) <= u(j) {
		A = r
		Q = q
		goto D
	}
	C = r
	D = q
	E = ah
	s = ag
	goto b
C:
	am = 0
	goto s
q:
	al = 1
	goto r
t:
	an = -1
	goto u
}
func Fn10671(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, z, W, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah, ai i
	var f, o, A, g, C, D, E, aj, q, F, G, H, J, K, r, d i
	var ak, al, h, am, s, an, ao, ap, j, aq, ar, e, t, L, N, l i
	var c, as, w, O, P, x, Q, R, at, S, T, y, au, U, av i
	V = m.G0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 208, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+80))
	ab = i(*B(p.Add(a, v(u(l0))+98)))
	if ab == 5 {
		goto c
	}
	n = aa
d:
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 84, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		f = n
		goto e
	}
	ag = *I(p.Add(a, v(u(l0))+44))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 88, 4)))
	ai = base.I32_div_u_s(n, ah)
	f = ai
e:
	o = z & 255
	if o != 0 {
		goto f
	}
	r = 0
	d = f
b:
	ak = m.G1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+380)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	s = *I(p.Add(a, v(u(h))+4))
	if u(am-s) < 160 {
		goto g
	}
	*I(p.Add(a, v(u(h))+4)) = s + 160
	j = s
h:
	if j == 0 {
		goto i
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	ar = *I(p.Add(a, v(u(l0))+56))
	e = r & 255
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	L = 0
	if aq != 0 {
		goto j
	}
	N = L
k:
	l = 0
	c = Fn10623(m, j, L, d, N, l, l, ar)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 146, 1))) = b(l)
	*B(p.Add(a, v(u(c))+145)) = b(e)
	*B(p.Add(a, v(u(c))+144)) = b(t)
	if t == l {
		goto l
	}
	as = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = as | 32
l:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))) = b(w)
	*I(p.Add(a, u(c))) = 9767732
	O = d - base.B2i32(e != w) - base.B2i32(d != w)&(t^1)
	P = 65
	if u(O) < u(P) {
		goto m
	}
	x = P
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = x
	Q = x - e
	R = 9
	at = base.I32_div_s(base.I32_extend16_s(Q), R)
	S = base.I32_extend16_s(at)
	T = -9
	y = 2
	au = *I(p.Add(a, base.MemoryEA(m, v(u((S*T+Q)<<(uint(y)%32)+i(k[3]))), 0, 4)))
	U = base.I32_div_u_s(e, R)
	av = *I(p.Add(a, base.MemoryEA(m, v(u((U*T+e)<<(uint(y)%32)+i(k[3]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = au + (S+U)<<(uint(y)%32) + av
i:
	return j
a:
	return 0
c:
	n = 22
	goto d
f:
	A = 30
	if u(o) < u(A) {
		goto o
	}
	g = A
p:
	C = (Y-z)&255 + g
	D = 65
	if u(C) < u(D) {
		goto q
	}
	E = D
r:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	q = 1
	F = E + (aj ^ q) + q
	G = F - f
	if !(q <= G) {
		r = g
		d = F
		goto b
	}
	H = g - G
	J = 0
	if J < H {
		goto s
	}
	K = J
t:
	r = K
	d = f
	goto b
o:
	g = o
	goto p
q:
	E = C
	goto r
s:
	K = H
	goto t
g:
	an = Fn52150(m, h, 160)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		j = an
		goto h
	}
	m.ExcPending = 0
	m.G0 = V
	Fn8954(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	N = 14770904
	goto k
m:
	x = O
	goto n
}
func Fn13313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, k, l, n, o, q, r, s, t, c, w, x, y, z, d i
	var A, B, C, D, e, E, F, G, H, f, K, L, N i
	var g, O j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 9780968
	*I(p.Add(a, v(u(b))+24)) = 5071
	l = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(b))+16)) = l
	*I(p.Add(a, v(u(b))+12)) = 9781020
	*I(p.Add(a, v(u(b))+8)) = 5072
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 1432, 8)))
	q = Fn28922(m, k, b+16, b, l1, i(u(base.I32_wrap_i64(g))>>19)&112|base.I32_wrap_i64(j(v(g)>>30))&4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if e == 0 {
		goto c
	}
	E = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
c:
	H = *I(p.Add(a, v(u(b))+28))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if f == 0 {
		goto e
	}
	K = *I(p.Add(a, v(u(b))+16))
	m.T0[f].(func(*base.Module, i))(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
e:
	m.G0 = b + 32
	return q
b:
	s = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if c == 0 {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	m.T0[c].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if d == 0 {
		goto i
	}
	A = *I(p.Add(a, v(u(b))+16))
	m.T0[d].(func(*base.Module, i))(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
a:
	return 0
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, x, y, h, k, d, z, A, C, D, E, F, e, G, l i
	var H, n, K, f, L, o, N, q, O, g, P, r, Q, s, R, T i
	var U, V, W, X, Y, Z, aa, t i
	var ab, ac j
	_, _, _, _ = G, L, P, R
	w = m.G0
	c = w - 48
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if x != 1 {
		goto a
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(y)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == k {
		goto a
	}
	d = h
b:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	if z < 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = A
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = ab
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	G = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	l = l0
f:
	*I(p.Add(a, v(u(c))+16)) = l
	H = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto g
	}
	n = e
h:
	*I(p.Add(a, v(u(c))+20)) = n
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	L = base.B2i32(f < 0)
	if f < 0 {
		goto i
	}
	o = l0 + 12
j:
	*I(p.Add(a, v(u(c))+8)) = o
	N = *I(p.Add(a, v(u(l0))+16))
	if f < 0 {
		goto k
	}
	q = f
l:
	*I(p.Add(a, v(u(c))+12)) = q
	O = *I(p.Add(a, v(u(c))+24))
	g = i(*S(p.Add(a, v(u(c))+35)))
	P = base.B2i32(g < 0)
	if g < 0 {
		goto m
	}
	r = c + 24
n:
	*I(p.Add(a, u(c))) = r
	Q = *I(p.Add(a, v(u(c))+28))
	if g < 0 {
		goto o
	}
	s = g
p:
	*I(p.Add(a, v(u(c))+4)) = s
	R = Fn15173(m, c, c+16, c+8, c+36)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto q
	}
	Y = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < Y {
		goto r
	}
	Z = *I(p.Add(a, v(u(c))+24))
	aa = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
r:
	t = d + 12
	if t != k {
		d = t
		goto b
	}
a:
	m.G0 = c + 48
	return
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	Fn7948(m, c+24, C, D)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto d
	}
s:
	return
e:
	l = F
	goto f
g:
	n = H
	goto h
i:
	o = K
	goto j
k:
	q = N
	goto l
m:
	r = O
	goto n
o:
	s = Q
	goto p
q:
	U = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < V {
		goto t
	}
	W = *I(p.Add(a, v(u(c))+24))
	X = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, W, X&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto s
}
func Fn15643(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, F, r, G, c, f, s, g, h, j, d, t, w, H, x, k i
	var y, l, n, o, e, z, A, J, C, K, q, L, D, N i
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 1))))
	if F != 1 {
		goto d
	}
	r = 0
	*I(p.Add(a, v(u(l0))+72)) = r
	*B(p.Add(a, v(u(l0))+76)) = b(r)
	G = *I(p.Add(a, v(u(l0))+60))
	Fn9058(m, G)
	a = m.M
d:
	c = 0
	*B(p.Add(a, v(u(l0))+76)) = b(c)
	*I(p.Add(a, v(u(l0))+72)) = c
	*I(p.Add(a, v(u(l0))+64)) = c
	*I(p.Add(a, v(u(l0))+60)) = 9359917
	*I(p.Add(a, v(u(l0))+68)) = E
	f = Fn9478(m, l1)
	a = m.M
	if f == c {
		goto e
	}
	s = 95
	if u(f) < u(s) {
		goto f
	}
	g = s
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = g
	h = l1
	j = g
	d = l0 + 100
h:
	if j == 0 {
		goto i
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(t)
	w = 1
	if t != 0 {
		h = h + w
		j = j + -1
		d = d + w
		goto h
	}
a:
	k = Fn9478(m, l2)
	a = m.M
	if k == 0 {
		goto j
	}
	y = 255
	if u(k) < u(y) {
		goto k
	}
	l = y
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 820, 4))) = l
	n = l
	o = l2
	e = l0 + 564
m:
	if n == 0 {
		goto n
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(z)
	A = 1
	if z != 0 {
		n = n + -1
		o = o + A
		e = e + A
		goto m
	}
b:
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 853, 1))) = b(K)
	*I(p.Add(a, v(u(l0))+824)) = 2147483647
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4)))
	if q == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4260, 4)))
	if L != l0 {
		goto c
	}
	D = 1
	base.AtomicStore32_8(m, q, i(9081), D)
	N = *I(p.Add(a, v(u(l0))+872))
	base.AtomicStore32_8(m, N, i(9082), D)
c:
	return
e:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = x
	*B(p.Add(a, v(u(l0))+100)) = b(x)
	goto a
f:
	g = f
	goto g
i:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(H)
	goto a
j:
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 820, 4))) = C
	*B(p.Add(a, v(u(l0))+564)) = b(C)
	goto b
k:
	l = k
	goto l
n:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(J)
	goto b
}
func Fn15930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t f
	var K, c, w, x, y, L, N, b, z, O, g, P, h, A, d, j i
	var k, e, Q, q, R, T, l, U, B, V, C, W, n, X, D, Y i
	var E, Z, aa, ab, G, H, r, J, o i
	_, _ = U, X
	s = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	K = *I(p.Add(a, v(u(l0))+20))
	t = base.F32_convert_i32_u(K + 1)
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto e
	}
	if base.F32_lt(base.F32_mul(s, base.F32_convert_i32_u(c)), t) == 0 {
		b = c
		goto f
	}
e:
	w = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	x = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(t, s)))
	if u(x) < u(w) {
		goto g
	}
	y = x
h:
	Fn15923(m, l0, y)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+4))
	b = N
f:
	z = base.I32_popcnt(b)
	if 1 < u(z) {
		goto i
	}
	g = (b + -1) & l1
c:
	P = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(P+g<<2)), 0, 4)))
	if h != 0 {
		goto j
	}
	return 0
g:
	y = w
	goto h
b:
	return 0
i:
	if u(l1) < u(b) {
		g = l1
		goto c
	}
	O = base.I32_rem_u_s(l1, b)
	g = O
	goto c
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A == 0 {
		o = h
		goto a
	}
	d = A
	j = 0
	k = h
k:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(z) {
		goto l
	}
	q = e & (b + -1)
d:
	if q != g {
		o = k
		goto a
	}
	if e != l1 {
		G = 0
		goto m
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto n
	}
	B = d + 8
o:
	V = *I(p.Add(a, v(u(d))+12))
	if l < 0 {
		goto p
	}
	C = l
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	X = base.B2i32(n < 0)
	if n < 0 {
		goto r
	}
	D = l2
s:
	Y = *I(p.Add(a, v(u(l2))+4))
	if n < 0 {
		goto t
	}
	E = n
u:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i, i) i)(m, R, B, C, D, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	G = base.B2i32(aa == 0)
m:
	H = base.B2i32(G != j&1)
	if j&H != 0 {
		o = k
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if J != 0 {
		d = J
		j = j | H
		k = r
		goto k
	}
	o = r
a:
	return o
l:
	if u(e) < u(b) {
		q = e
		goto d
	}
	Q = base.I32_rem_u_s(e, b)
	q = Q
	goto d
n:
	B = T
	goto o
p:
	C = V
	goto q
r:
	D = W
	goto s
t:
	E = Y
	goto u
}
func Fn15982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, k, l, d, n, o, q, r, s, e, t, w, x, y i
	var z, A, B, f, C, D, E, F, G, K, L, N, O, P, Q, R i
	var T, U, V i
	var W, X, Y, Z, aa j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn9012(m, 20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if l < 0 {
		goto d
	}
	d = 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = n
	W = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = W
e:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if s < 0 {
		goto f
	}
	X = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = X
	e = 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))) = t
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	z = 0
	*H(p.Add(a, v(u(c))+12)) = h(z)
	A = *I(p.Add(a, u(c)))
	B = i(*S(p.Add(a, v(u(c))+11)))
	if B < 0 {
		goto h
	}
	f = c
i:
	C = Fn52174(m, f, l2, 268435456, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+16)) = C
	R = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < R {
		goto k
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn16003(m, l0, b+12)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 16
		return c
	}
a:
	return 0
b:
	Q = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 20)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
d:
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, b, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto e
c:
	L = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < N {
		goto l
	}
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
f:
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, c, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto g
j:
	E = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto m
	}
	G = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, K&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto c
h:
	f = A
	goto i
}
func Fn16016(m *base.Module, l0 int32) {
	a := m.M
	var q, b, g, r, h, s, t, w, d, x, k, y, z, A, C, D i
	var E, F, G, H, J, K, L, e, c, f, l, n, o, N i
	var O, P j
	_, _, _ = t, F, N
	q = m.G0
	b = q - 32
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 372
	*I(p.Add(a, v(u(b))+12)) = 515595
	*I(p.Add(a, v(u(b))+8)) = 17822468
	g = 17822468
	r = i(*B(p.Add(a, base.MemoryEA(m, 17822468, 0, 1))))
	if r&15 != 0 {
		goto e
	}
	h = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if s == h {
		goto f
	}
e:
	t = Fn9547(m, g, 0)
	a = m.M
f:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17822496, 4)))
	d = Fn9646(m, b+20, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = Fn16015(m, w, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < H {
		goto h
	}
	J = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
h:
	if k == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17822500, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if e == c {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == f {
		goto c
	}
	l = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = c
	*I(p.Add(a, u(c))) = n
	*I(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, u(e))) = c
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if o == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 344, 4))) = 0
b:
	N = Fn9550(m, 17822468)
	a = m.M
d:
	m.G0 = b + 32
	return
a:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn12971(m, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
i:
	return
g:
	z = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < A {
		goto j
	}
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn16598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, aE, aF, o, q, r, N, s, aG, aH, t, w, O, P, x, aI i
	var c, Q, R, d, T, e, U, f, V, W, X, Y, g, Z, h, aJ i
	var aa, aK, y, ab, k, ac, z, A, C, ad, ae, af, D, aL, aM, E i
	var ag, ah, ai, aj, ak, aN, al, aO, F, G, aP, am, an, ao, ap, aq i
	var aQ i
	var ar, aR, as, at, H, au, av, aw, l, ax, ay, K, az, aA, aB, n j
	var aC, aD j
	L = Fn16603(m, l1, l2, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ar = Fn16589(m, L)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = base.I32_wrap_i64(ar)&255 | 256
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aR = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 34, 1))))
	r = base.I32_wrap_i64(j(v(ar) >> (uint(aR) % 64)))
	N = q + r<<3
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if u(s) < u(o) {
		A = N
		C = o
		ad = r
		ae = s
		goto d
	}
	aG = *I(p.Add(a, v(u(l1))+20))
	aH = *I(p.Add(a, u(l1)))
	t = o
	w = r
	O = s
f:
	if t != O {
		goto e
	}
	P = 3
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q+w<<(uint(P)%32))), 4, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+i(u(x)>>7)&33554428)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Q = c + 1
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	as = base.I64_extend_i32_u(R)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aI+x&511<<(uint(P)%32))), 0, 4)))
	if R < 0 {
		goto g
	}
	f = Q
	l = as & 255
b:
	V = d + 1
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	ax = base.I64_extend_i32_u(W)
	X = base.I32_wrap_i64(l)
	if W < 0 {
		goto h
	}
	h = V
	n = ax & 255
c:
	if X != base.I32_wrap_i64(n) {
		aa = 0
		goto i
	}
	aJ = Fn9463(m, f, h, X)
	a = m.M
	aa = base.B2i32(aJ == 0)
i:
	if aa == 0 {
		goto e
	}
	aK = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aK + -1
	ap = 0
	aq = x
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(ap)
	*I(p.Add(a, v(u(l0))+4)) = aq
	aQ = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aQ
	return
d:
	af = *I(p.Add(a, v(u(l1))+12))
	D = af + -1
	aL = *I(p.Add(a, v(u(l1))+24))
	if u(af) <= u(aL) {
		goto k
	}
	Fn16605(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	ap = 1
	aq = D
	goto j
a:
	return
m:
	A = ac
	C = y
	ad = k
	ae = z
	goto d
e:
	y = t + 256
	ab = w + 1
	if ab == aG {
		goto n
	}
	k = ab
o:
	ac = q + k<<3
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if u(y) <= u(z) {
		t = y
		w = k
		O = z
		goto f
	}
	goto m
g:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	at = base.I64_extend_i32_u(T)&255<<7 | as&127
	if -1 < T {
		goto p
	}
	e = c + 3
	H = 14
	au = at
q:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	av = (base.I64_extend_i32_u(U)&255+-1)<<(uint(H)%64) + au
	if 0 <= U {
		f = e
		l = av
		goto b
	}
	aw = H + 7
	if aw != 70 {
		e = e + 1
		H = aw
		au = av
		goto q
	}
	f = 0
	l = 0
	goto b
p:
	f = c + 2
	l = at
	goto b
h:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	ay = base.I64_extend_i32_u(Y)&255<<7 | ax&127
	if -1 < Y {
		goto r
	}
	g = d + 3
	K = 14
	az = ay
s:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+-1)), 0, 1))))
	aA = (base.I64_extend_i32_u(Z)&255+-1)<<(uint(K)%64) + az
	if 0 <= Z {
		h = g
		n = aA
		goto c
	}
	aB = K + 7
	if aB != 70 {
		g = g + 1
		K = aB
		az = aA
		goto s
	}
	h = 0
	n = 0
	goto c
r:
	h = d + 2
	n = ay
	goto c
n:
	k = 0
	goto o
k:
	if ae != 0 {
		goto t
	}
	am = A
	an = C
	ao = D
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = base.I64_extend_i32_u(ao)<<32 | base.I64_extend_i32_u(an)
	goto l
t:
	E = A
	ag = C
	ah = ad
	ai = D
v:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	aD = 32
	*J(p.Add(a, u(E))) = base.I64_extend_i32_u(ai)<<(uint(aD)%64) | base.I64_extend_i32_u(ag)
	aj = base.I32_wrap_i64(aC) + 256
	ak = base.I32_wrap_i64(j(v(aC) >> (uint(aD) % 64)))
	aN = *I(p.Add(a, v(u(l1))+16))
	al = ah + 1
	aO = *I(p.Add(a, v(u(l1))+20))
	if al == aO {
		goto w
	}
	F = al
x:
	G = aN + F<<3
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aP != 0 {
		E = G
		ag = aj
		ah = F
		ai = ak
		goto v
	}
	am = G
	an = aj
	ao = ak
	goto u
w:
	F = 0
	goto x
}
func Fn16748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, D, E, f, F, n, G, K, L, o, e, N, O, d, P, Q i
	var R, S, T, U, V, g, W, q, X, Y, Z, c, aa, w, ab, x i
	var y, k, ac, r, ad, z, ae, af, l, s, ag, ah i
	var A, C j
	t = m.G0
	if l1 == 0 {
		goto c
	}
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	n = *I(p.Add(a, v(u(f))+4))
	if u(F-n) < 160 {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = n + 160
	o = n
e:
	if o == 0 {
		goto b
	}
	e = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	O = 15060140
	d = Fn10623(m, o, e, 24, e, e, e, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = O
	*I(p.Add(a, u(d))) = 9767332
	P = i(*B(p.Add(a, base.MemoryEA(m, 15060140, 12, 1))))
	if P&16 == e {
		goto f
	}
	Q = *I(p.Add(a, v(u(d))+100))
	*I(p.Add(a, v(u(d))+100)) = Q | 128
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4))) = 2
	R = *I(p.Add(a, v(u(d))+96))
	S = *I(p.Add(a, base.MemoryEA(m, 15060140, 88, 4)))
	T = base.I32_div_u_s(R, S)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4))) = T
	l = d
	s = 9775240
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = s
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 336, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, l, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return l
b:
	return 0
c:
	U = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = *I(p.Add(a, v(u(g))+4))
	if u(W-q) < 152 {
		goto h
	}
	*I(p.Add(a, v(u(g))+4)) = q + 152
	c = q
i:
	if c == 0 {
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	w = 0
	ab = *I(p.Add(a, v(u(l0))+80))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	if x != 0 {
		goto j
	}
	y = w
k:
	k = 0
	ac = *I(p.Add(a, v(u(l0))+56))
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = A
	*H(p.Add(a, v(u(c))+16)) = h(k)
	*I(p.Add(a, v(u(c))+12)) = y
	*I(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+4)) = w
	*I(p.Add(a, u(c))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = k
	base.MemoryFill(m, c+56, i(0), i(40))
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = r
	ad = 1
	*B(p.Add(a, v(u(c))+136)) = b(ad)
	*J(p.Add(a, v(u(c))+128)) = 0
	C = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(c))+120)) = C
	*J(p.Add(a, v(u(c))+112)) = C
	*H(p.Add(a, v(u(c))+108)) = h(r)
	*B(p.Add(a, v(u(c))+107)) = b(k)
	*B(p.Add(a, v(u(c))+106)) = b(k)
	*I(p.Add(a, v(u(c))+100)) = r
	*I(p.Add(a, v(u(c))+96)) = ab
	if x != 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+100)) = 1
l:
	z = 0
	*H(p.Add(a, v(u(c))+104)) = h(z)
	*I(p.Add(a, v(u(c))+48)) = z
	*I(p.Add(a, v(u(c))+44)) = 9767320
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 145, 1))) = b(aa)
	ae = 0
	*B(p.Add(a, v(u(c))+144)) = b(ae)
	af = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 146, 2))) = h(af)
	l = c
	s = 9780520
	goto g
d:
	G = Fn52150(m, f, 160)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		o = G
		goto e
	}
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	X = Fn52150(m, g, 152)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		c = X
		goto i
	}
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	y = 14770904
	goto k
}
func Fn17614(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, d, e, w, x, y, z, f, A, B, C, D, E, g, h, F i
	var G, H, K, k, L, N, O, P, Q, l, n, R, S, T, o, q i
	var U, V, W, r, s, X, Y, Z, aa i
	var b, ab, c, ac j
	t = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, e, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if z == 0 {
		goto c
	}
	b = 0
d:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if v(b) < v(ab) {
		goto e
	}
	f = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+36))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 32, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, f, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if K == 0 {
		goto f
	}
	c = 0
g:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if v(c) < v(ac) {
		goto h
	}
	k = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+48))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, k, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if o == 0 {
		goto i
	}
	q = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 32, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, q, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if r == 0 {
		goto j
	}
	s = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	m.T0[Y].(func(*base.Module, i, i))(m, s, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	return l0
a:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *I(p.Add(a, v(u(l0))+36))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E+base.I32_wrap_i64(b)<<2)), 0, 4)))
	if g == 0 {
		goto l
	}
	h = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, h, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	b = b + 1
	goto d
h:
	Q = *I(p.Add(a, v(u(l0))+48))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Q+base.I32_wrap_i64(c)<<2)), 0, 4)))
	if l == 0 {
		goto m
	}
	n = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	m.T0[S].(func(*base.Module, i, i))(m, n, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
m:
	c = c + 1
	goto g
k:
	return 0
}
func Fn18225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, A, C, g, D, E, o, F, G, H, J, K, L, N, O, P i
	var Q, d, q, h, r, c, R, S, j, T, U, V, W, X, Y, Z i
	var k, s, t, aa, w, x, l, y, ab, z, ac, ad, ae, n, af, ag i
	var ah, ai, e i
	f = 1
	A = Fn12006(m, l0, l1, 0, f, f, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		e = f
		goto b
	}
	g = 1
	D = Fn12006(m, l0, l1, g, -1, g, 15)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		e = g
		goto b
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(o)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	G = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 664, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn13022(m, l0+44, K, G+4, F+-1, 11, 1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		e = 1
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+128))
	if u(P) < 2 {
		z = o
		goto d
	}
	Q = *I(p.Add(a, v(u(l0))+116))
	d = 4
	q = Q
	h = 0
	r = 1
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if S == 5 {
		goto f
	}
	j = R
g:
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 84, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		k = j
		goto h
	}
	X = *I(p.Add(a, v(u(c))+44))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 88, 4)))
	Z = base.I32_div_u_s(j, Y)
	k = Z
h:
	s = i(*B(p.Add(a, v(u(l0))+104)))
	t = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t+d)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 104, 1))))
	if u(w) < u(s) {
		goto i
	}
	x = w
j:
	*B(p.Add(a, v(u(l0))+104)) = b(x)
	if u(k) < u(h) {
		goto k
	}
	l = k
l:
	y = r + 1
	ab = *I(p.Add(a, v(u(l0))+128))
	if u(y) < u(ab) {
		d = d + 4
		q = t
		h = l
		r = y
		goto e
	}
	z = l
d:
	ac = 31
	*B(p.Add(a, v(u(l0))+104)) = b(ac)
	ad = *I(p.Add(a, v(u(l0))+44))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 88, 4)))
	n = ae * z
	*I(p.Add(a, v(u(l0))+80)) = n
	if 65535 < u(n) {
		goto m
	}
	af = 15
	*B(p.Add(a, v(u(l0))+98)) = b(af)
c:
	ai = 1
	*B(p.Add(a, v(u(l0))+105)) = b(ai)
	e = 0
b:
	return e
a:
	return 0
f:
	j = 22
	goto g
i:
	x = s
	goto j
k:
	l = h
	goto l
m:
	if !(16777215 < u(n)) {
		ag = 250
		*B(p.Add(a, v(u(l0))+98)) = b(ag)
		goto c
	}
	ah = 251
	*B(p.Add(a, v(u(l0))+98)) = b(ah)
	goto c
}
func Fn19007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, K, k, l, L, N, d, O, q, f, n, o, r, b, s i
	var c, t, P, w, x, y, g, Q, z, A, B, R, C, h, S, D i
	var E, F, G, T i
	var U, V, W, X, Y, Z j
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(H) {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *I(p.Add(a, v(u(e))+4))
	l = l1 << 7
	if u(K-k) < u(l) {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = k + l
	d = k
c:
	if d != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	L = Fn52150(m, e, l)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		d = L
		goto c
	}
	return 0
d:
	O = *I(p.Add(a, v(u(l0))+8))
	if O == 0 {
		goto e
	}
	q = 0
	f = d
	n = q
	o = q
f:
	r = o << 7
	b = d + r
	s = *I(p.Add(a, v(u(l0))+4))
	c = s + r
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = U
	t = 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = P
	w = 8
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = V
	x = s + n
	y = 20
	g = y
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 4))) = Q
	z = g + 4
	if z != 56 {
		g = z
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + y
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = W
	A = 64
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 8))) = X
	B = 72
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c+B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+B)), 0, 4))) = R
	C = 76
	h = C
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = S
	D = h + 4
	if D != 112 {
		h = D
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = b + C
	E = 120
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = Z
	F = 128
	G = o + 1
	T = *I(p.Add(a, v(u(l0))+8))
	if u(G) < u(T) {
		f = f + F
		n = n + F
		o = G
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = d
	goto a
}
func Fn20752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g j
	var c, e, h, f i
	d = 0
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = c
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+104)) = b(c)
	*B(p.Add(a, v(u(l0))+100)) = b(c)
	*I(p.Add(a, v(u(l0))+96)) = c
	*I(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(c)
	*I(p.Add(a, v(u(l0))+48)) = 14814388
	*J(p.Add(a, v(u(l0))+80)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = l1
	*I(p.Add(a, v(u(l0))+224)) = l2
	e = 1
	*B(p.Add(a, v(u(l0))+216)) = b(e)
	*B(p.Add(a, v(u(l0))+196)) = b(e)
	*I(p.Add(a, v(u(l0))+192)) = c
	*I(p.Add(a, v(u(l0))+184)) = c
	*B(p.Add(a, v(u(l0))+176)) = b(e)
	*B(p.Add(a, v(u(l0))+156)) = b(e)
	*I(p.Add(a, v(u(l0))+152)) = c
	*I(p.Add(a, v(u(l0))+144)) = c
	*J(p.Add(a, v(u(l0))+136)) = 844437815033859
	*B(p.Add(a, v(u(l0))+132)) = b(c)
	*I(p.Add(a, v(u(l0))+128)) = c
	*I(p.Add(a, v(u(l0))+52)) = l0 + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+85)), 0, 8))) = d
	g = *J(p.Add(a, base.MemoryEA(m, 0, 10214672, 8)))
	*J(p.Add(a, v(u(l0))+120)) = g
	*J(p.Add(a, v(u(l0))+112)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+244)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4))) = c
	h = 18399584
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 8))) = 1099511628032
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+300)), 0, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4))) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+324)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4))) = -1
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(l0))+232)) = f
	*I(p.Add(a, v(u(l0))+308)) = f
	*I(p.Add(a, v(u(l0))+312)) = f
	return l0
}
func Fn21235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, d, k, f, l, n, o, q, r, s, t, w, x, y, z i
	var A, e, C, g, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, T j
	_, _ = q, G
	h = m.G0
	c = h - 16
	m.G0 = c
	d = Fn9646(m, c+4, 96754)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = Fn52206(m, 12, 16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 0
	*I(p.Add(a, u(f))) = 9755492
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))) = b(o)
c:
	q = Fn28845(m, l1, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < y {
		goto e
	}
	z = *I(p.Add(a, u(d)))
	A = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
e:
	e = Fn9646(m, c+4, 147211)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = Fn52206(m, 12, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	*I(p.Add(a, u(g))) = 9755492
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))) = b(F)
g:
	G = Fn28845(m, l1, e, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto i
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
i:
	m.G0 = c + 16
	return
a:
	return
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < t {
		goto j
	}
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	J = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < K {
		goto k
	}
	L = *I(p.Add(a, u(e)))
	N = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn21922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, q, r, s, t, w, c, x, y, z, A, B i
	var g, C, D, E, F, G, H, J, K, L, N, h, d, e, O, j i
	var P, Q, R, k, S i
	_, _, _, _, _, _, _, _, _, _ = n, q, s, x, z, C, E, H, K, P
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	switch l + -7 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 3, 4, 5:
		goto i
	}
b:
	return
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if N == 0 {
		goto b
	}
	h = 0
	d = h
	e = h
j:
	O = *I(p.Add(a, v(u(l0))+44))
	j = O + d
	if e == 0 {
		goto k
	}
	P = Fn9813(m, l2, 44)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	Fn20612(m, l1, l2, j+8, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = e + 1
	S = *I(p.Add(a, v(u(l0))+48))
	if u(k) < u(S) {
		d = d + 16
		e = k
		goto j
	}
	goto b
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	switch G + -6 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		goto b
	}
g:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if b&8192 != 0 {
		goto n
	}
	if b&4096 != 0 {
		goto c
	}
	if b&1024 != 0 {
		goto d
	}
	if b&16384 == 0 {
		goto b
	}
o:
	E = Fn28764(m, l2, 767914, 12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
e:
	if g&16384 == 0 {
		goto b
	}
	C = Fn28764(m, l2, 1409934, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto o
d:
	z = Fn28764(m, l2, 851075, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+36))
	g = B
	goto e
f:
	if c&1024 == 0 {
		g = c
		goto e
	}
	x = Fn28764(m, l2, 1409934, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
c:
	s = Fn28764(m, l2, 862699, 10)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+36))
	c = w
	goto f
n:
	n = Fn28764(m, l2, 890469, 11)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+36))
	if f&4096 == 0 {
		c = f
		goto f
	}
	q = Fn28764(m, l2, 1409934, 1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
l:
	K = Fn28764(m, l2, 792294, 11)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
m:
	H = Fn28764(m, l2, 851075, 16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
}
func Fn22251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, d, c, s, t, e, w, g, x, k, l, n, f, y, o, z i
	var A, C, D, E, F, G, H, J, K, L, N, q, O, P, h, Q i
	var R, T, U, V, W, X, Y, Z i
	var aa j
	_, _, _, _, _ = w, G, J, V, Y
	r = m.G0
	d = r - 160
	m.G0 = d
	c = Fn15194(m, d+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	w = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	g = l1
e:
	x = *I(p.Add(a, v(u(l1))+4))
	if e < 0 {
		goto f
	}
	k = e
g:
	l = c + 12
	n = c + 8
	f = g
h:
	if f != g+k {
		goto i
	}
	Fn15195(m, l0, l, d+159)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = o
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9686584
	C = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = C
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < D {
		goto j
	}
	E = *I(p.Add(a, v(u(c))+44))
	F = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, E, F&2147483647)
	a = m.M
j:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	G = Fn8423(m, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn8075(m, c+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.G0 = d + 160
	return
b:
	return
d:
	g = t
	goto e
f:
	k = x
	goto g
c:
	f = f + 1
	goto h
a:
	X = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Y = Fn15197(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto b
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-12)), 0, 4)))
	q = l + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = O&-75 | 8
	P = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 159, 1))) = b(P)
	h = Fn16289(m, n, d+159)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+T)), 12, 4))) = 2
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	V = Fn8117(m, h, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64) {
	a := m.M
	var e, C, c, r, E, s, t, k, l, w, F, x, G, y, H, f i
	var K, g, L, N, O, P, Q i
	var z, R, S j
	var n, A, o, h, q d
	_ = N
	e = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = e
	z = 0
	*J(p.Add(a, v(u(l0))+4)) = z
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	*I(p.Add(a, u(l0))) = r
	*B(p.Add(a, v(u(c))+30)) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	*J(p.Add(a, v(u(c))+16)) = z
	*I(p.Add(a, v(u(c))+12)) = r
	Fn22483(m, l1, l2, l3, l4, l5, c+12, c+31, c+30)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+20))
	t = s << 2
	k = *I(p.Add(a, v(u(c))+16))
	if s == 0 {
		h = d(-1)
		goto b
	}
	l = k
	w = t
	n = d(-1)
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 8)))
	A = base.F64_convert_i64_u(R)
	if base.F64_lt(n, A) != 0 {
		goto d
	}
	o = n
e:
	x = w + -4
	if x != 0 {
		l = l + 4
		w = x
		n = o
		goto c
	}
	h = o
b:
	if base.F64_gt(h, d(1)) != 0 {
		goto f
	}
	q = h
g:
	G = i(*B(p.Add(a, v(u(c))+30)))
	y = 1
	H = i(*B(p.Add(a, v(u(c))+31)))
	f = k
h:
	if f == k+t {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = Fn22485(m, l1, l2, l3, K, l6, H&y, G&y)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = g
	if g == 0 {
		goto j
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = q
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = q
	N = Fn22493(m, l0, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	f = f + 4
	goto h
a:
	P = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if Q == 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
k:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	return
d:
	o = A
	goto e
f:
	q = base.F64_add(h, d(-1))
	goto g
i:
	m.G0 = c + 32
	return
}
func Fn22618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, s, f, t, w, x, c, y, g, z, A, C, k, E, F, l i
	var n, G, H, K, L, N i
	var e, h, O, P j
	var Q, R, S, o, q d
	r = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	f = *I(p.Add(a, v(u(l4))+4))
	if u(s-f) < 136 {
		goto a
	}
	*I(p.Add(a, v(u(l4))+4)) = f + 136
	c = f
b:
	if c != 0 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 124, 1))))
	k = y & -16
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 8))) = 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	*J(p.Add(a, v(u(c))+100)) = O
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Q = *D(p.Add(a, v(u(l0))+48))
	R = *D(p.Add(a, v(u(l0))+32))
	S = *D(p.Add(a, v(u(l0))+40))
	P = *J(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, v(u(l0))+4))
	if l3 != 0 {
		goto e
	}
	l = 3
f:
	n = k | l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(n)
	G = 12
	*B(p.Add(a, u(c))) = b(G)
	*J(p.Add(a, v(u(c))+72)) = 0
	*I(p.Add(a, v(u(c))+96)) = l2
	*I(p.Add(a, v(u(c))+116)) = F
	o = base.F64_convert_i64_u(P)
	*D(p.Add(a, v(u(c))+56)) = o
	*D(p.Add(a, v(u(c))+16)) = o
	q = base.F64_add(Q, base.F64_add(R, S))
	*D(p.Add(a, v(u(c))+88)) = q
	*D(p.Add(a, v(u(c))+64)) = q
	*I(p.Add(a, v(u(c))+120)) = E
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H+K*112)), 4, 4)))
	N = i(u(L)>>6)&16 | n&203
	*B(p.Add(a, v(u(c))+124)) = b(N)
	return c
a:
	t = Fn52150(m, l4, 136)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = t
		goto b
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return 0
c:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(g)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = e
	*J(p.Add(a, v(u(c))+80)) = e
	*I(p.Add(a, v(u(c))+48)) = g
	*J(p.Add(a, v(u(c))+40)) = e
	h = 1
	*J(p.Add(a, v(u(c))+32)) = h
	*J(p.Add(a, v(u(c))+24)) = h
	*J(p.Add(a, v(u(c))+4)) = e
	z = 255
	*B(p.Add(a, v(u(c))+3)) = b(z)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = e
	A = i(*B(p.Add(a, v(u(c))+2)))
	C = A & 252
	*B(p.Add(a, v(u(c))+2)) = b(C)
	k = g
	goto d
e:
	l = 11
	goto f
}
func Fn23589(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, t, c, w, x, y, z, l, A, f, n, C, D, E, F, G i
	var H, g, K, L, N, h, O, P, Q, o, R, S, T, q, U, V i
	var r, W, s, X, e i
	var Y j
	k = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(k)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l0, c+60)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != 0 {
		e = 1
		goto a
	}
	l = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if A == l {
		e = l
		goto a
	}
	f = 1
f:
	n = 0
	*B(p.Add(a, v(u(c))+56)) = b(n)
	*I(p.Add(a, v(u(c))+52)) = n
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*J(p.Add(a, v(u(c))+40)) = 0
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 92, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, l0, f, c+40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto g
	}
	G = *I(p.Add(a, v(u(c))+40))
	H = *I(p.Add(a, v(u(c))+44))
	g = Fn23491(m, c+8, G, H, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 100, 4)))
	h = m.T0[N].(func(*base.Module, i, d, i, i, i) i)(m, g, l1, l2, l3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	V = i(*B(p.Add(a, v(u(c))+56)))
	if V != 1 {
		goto i
	}
	r = 0
	*I(p.Add(a, v(u(c))+52)) = r
	*B(p.Add(a, v(u(c))+56)) = b(r)
	W = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, W)
	a = m.M
i:
	if h != 0 {
		e = h
		goto a
	}
	s = f + 1
	X = *I(p.Add(a, v(u(c))+60))
	if u(s) <= u(X) {
		f = s
		goto f
	}
	e = h
a:
	m.G0 = c + 64
	return e
d:
	return 0
c:
	e = 1
	goto a
e:
	q = 0
	*I(p.Add(a, v(u(c))+52)) = q
	*B(p.Add(a, v(u(c))+56)) = b(q)
	U = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, U)
	a = m.M
	goto c
h:
	T = i(*B(p.Add(a, v(u(c))+56)))
	if T != 1 {
		goto c
	}
	goto e
g:
	S = i(*B(p.Add(a, v(u(c))+56)))
	if S != 0 {
		goto e
	}
	goto c
b:
	P = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if Q != 1 {
		goto j
	}
	o = 0
	*I(p.Add(a, v(u(c))+52)) = o
	*B(p.Add(a, v(u(c))+56)) = b(o)
	R = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, R)
	a = m.M
j:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto d
}
func Fn23599(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, t, c, w, x, y, z, l, A, f, n, C, D, E, F, G i
	var H, g, K, L, N, h, O, P, Q, o, R, S, T, q, U, V i
	var r, W, s, X, e i
	var Y j
	k = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(k)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l0, c+60)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != 0 {
		e = 1
		goto a
	}
	l = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if A == l {
		e = l
		goto a
	}
	f = 1
f:
	n = 0
	*B(p.Add(a, v(u(c))+56)) = b(n)
	*I(p.Add(a, v(u(c))+52)) = n
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*J(p.Add(a, v(u(c))+40)) = 0
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 92, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, l0, f, c+40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto g
	}
	G = *I(p.Add(a, v(u(c))+40))
	H = *I(p.Add(a, v(u(c))+44))
	g = Fn23491(m, c+8, G, H, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 100, 4)))
	h = m.T0[N].(func(*base.Module, i, d, i, i, i) i)(m, g, l1, l2, l3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	V = i(*B(p.Add(a, v(u(c))+56)))
	if V != 1 {
		goto i
	}
	r = 0
	*I(p.Add(a, v(u(c))+52)) = r
	*B(p.Add(a, v(u(c))+56)) = b(r)
	W = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, W)
	a = m.M
i:
	if h != 0 {
		e = h
		goto a
	}
	s = f + 1
	X = *I(p.Add(a, v(u(c))+60))
	if u(s) <= u(X) {
		f = s
		goto f
	}
	e = h
a:
	m.G0 = c + 64
	return e
d:
	return 0
c:
	e = 1
	goto a
e:
	q = 0
	*I(p.Add(a, v(u(c))+52)) = q
	*B(p.Add(a, v(u(c))+56)) = b(q)
	U = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, U)
	a = m.M
	goto c
h:
	T = i(*B(p.Add(a, v(u(c))+56)))
	if T != 1 {
		goto c
	}
	goto e
g:
	S = i(*B(p.Add(a, v(u(c))+56)))
	if S != 0 {
		goto e
	}
	goto c
b:
	P = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if Q != 1 {
		goto j
	}
	o = 0
	*I(p.Add(a, v(u(c))+52)) = o
	*B(p.Add(a, v(u(c))+56)) = b(o)
	R = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, R)
	a = m.M
j:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto d
}
func Fn23614(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, t, c, w, x, y, z, l, A, f, n, C, D, E, F, G i
	var H, g, K, L, N, h, O, P, Q, o, R, S, T, q, U, V i
	var r, W, s, X, e i
	var Y j
	k = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(k)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l0, c+60)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != 0 {
		e = 1
		goto a
	}
	l = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if A == l {
		e = l
		goto a
	}
	f = 1
f:
	n = 0
	*B(p.Add(a, v(u(c))+56)) = b(n)
	*I(p.Add(a, v(u(c))+52)) = n
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*J(p.Add(a, v(u(c))+40)) = 0
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 92, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, l0, f, c+40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto g
	}
	G = *I(p.Add(a, v(u(c))+40))
	H = *I(p.Add(a, v(u(c))+44))
	g = Fn23491(m, c+8, G, H, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 100, 4)))
	h = m.T0[N].(func(*base.Module, i, d, i, i, i) i)(m, g, l1, l2, l3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	V = i(*B(p.Add(a, v(u(c))+56)))
	if V != 1 {
		goto i
	}
	r = 0
	*I(p.Add(a, v(u(c))+52)) = r
	*B(p.Add(a, v(u(c))+56)) = b(r)
	W = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, W)
	a = m.M
i:
	if h != 0 {
		e = h
		goto a
	}
	s = f + 1
	X = *I(p.Add(a, v(u(c))+60))
	if u(s) <= u(X) {
		f = s
		goto f
	}
	e = h
a:
	m.G0 = c + 64
	return e
d:
	return 0
c:
	e = 1
	goto a
e:
	q = 0
	*I(p.Add(a, v(u(c))+52)) = q
	*B(p.Add(a, v(u(c))+56)) = b(q)
	U = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, U)
	a = m.M
	goto c
h:
	T = i(*B(p.Add(a, v(u(c))+56)))
	if T != 1 {
		goto c
	}
	goto e
g:
	S = i(*B(p.Add(a, v(u(c))+56)))
	if S != 0 {
		goto e
	}
	goto c
b:
	P = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if Q != 1 {
		goto j
	}
	o = 0
	*I(p.Add(a, v(u(c))+52)) = o
	*B(p.Add(a, v(u(c))+56)) = b(o)
	R = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, R)
	a = m.M
j:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto d
}
func Fn25181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, r, d, s, k, L, t, w, l, x, n, y, z, N, A i
	var o, O, q, C, D, e, P, Q, E, R, f, S, T, U, V, W i
	var X, Y, Z, aa, F, G, g i
	var ab, ac, ad j
	_ = Y
	K = m.G0
	c = K - 32
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r != 0 {
		goto f
	}
	g = 0
a:
	m.G0 = c + 32
	return g
f:
	d = r
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4)))
	if s == 0 {
		goto h
	}
	k = s
i:
	L = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 488, 2))) = h(L)
	t = *I(p.Add(a, v(u(k))+212))
	if t != 0 {
		k = t
		goto i
	}
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 528, 4)))
	if w == 0 {
		goto j
	}
	l = w
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if x == 0 {
		goto l
	}
	n = x
m:
	Fn26577(m, n)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 520, 4)))
	if y != 0 {
		n = y
		goto m
	}
l:
	z = *I(p.Add(a, u(l)))
	if z != 0 {
		l = z
		goto k
	}
j:
	N = 1
	*B(p.Add(a, v(u(d))+500)) = b(N)
	A = 1
	o = Fn26503(m, d, l1, A, A)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if o != 0 {
		g = o
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4)))
	*I(p.Add(a, v(u(l1))+1016)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4294967296
	C = *I(p.Add(a, v(u(d))+36))
	D = *I(p.Add(a, v(u(d))+40))
	if C == D {
		goto c
	}
	e = C
n:
	P = *I(p.Add(a, v(u(d))+32))
	Q = *I(p.Add(a, v(u(d))+52))
	E = 2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P+Q<<(uint(E)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(R+e&255<<(uint(E)%32))), 0, 4)))
	*J(p.Add(a, v(u(c))+16)) = 4294967680
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 300, 4)))
	ab = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = ab
	U = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, f, c+8, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	if U == 0 {
		goto o
	}
	*I(p.Add(a, v(u(l1))+1016)) = q
	g = 1
	goto a
p:
	g = o
	goto a
b:
	return 0
c:
	*I(p.Add(a, v(u(l1))+1016)) = q
	G = *I(p.Add(a, v(u(d))+520))
	if G != 0 {
		d = G
		goto g
	}
	goto p
e:
	F = e + 1
	if D != F {
		e = F
		goto n
	}
	goto c
d:
	aa = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4))) = q
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
o:
	*J(p.Add(a, v(u(c))+16)) = 4294967668
	W = *I(p.Add(a, u(f)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 300, 4)))
	ac = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = ac
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, f, c, 2, c+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn25890(m *base.Module, l0 int32) {
	a := m.M
	var z, b, A, j, B, c, k, C, D, l, E, F, G, H, J, K i
	var d, n, o, e, L, q, N, f, r, O, P, s, Q, g, R, t i
	var S, h, w, T, U, x, V, y i
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch A + -100 {
	case 0:
		goto b
	default:
	case 2:
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn25890(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn25890(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, u(l0)))
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if K != 0 {
		goto b
	}
	d = l0 + 36
	n = l0 + 32
	o = 102
	*I(p.Add(a, u(l0))) = o
	e = *I(p.Add(a, v(u(l0))+32))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if L != o {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	if q == 0 {
		goto d
	}
	N = *I(p.Add(a, v(u(e))+44))
	f = N
	r = q << 2
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = O
	Fn25918(m, l0+40, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = r + -4
	if s != 0 {
		f = f + 4
		r = s
		goto g
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if R != 102 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if t == 0 {
		goto c
	}
	S = *I(p.Add(a, v(u(g))+44))
	h = S
	w = t << 2
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = T
	Fn25918(m, l0+40, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = w + -4
	if x != 0 {
		h = h + 4
		w = x
		goto i
	}
c:
	y = 0
	*I(p.Add(a, u(d))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = y
b:
	m.G0 = b + 16
	return
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if j == 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(l0))+44))
	c = B
	k = j << 2
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn25890(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = k + -4
	if l != 0 {
		c = c + 4
		k = l
		goto j
	}
	goto b
a:
	return
f:
	Fn25918(m, l0+40, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
h:
	Fn25918(m, l0+40, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, A, d, l, C, h, c, e, D, f, E, n, F, o i
	var q, r, G, H, J, K, j, s, L, N, O, P, k, g, t, w i
	var Q, R, S, T, U, b i
	_ = E
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = l0
	}
a:
	return b
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if h == 0 {
		b = l0
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 176, 4)))
	if c == 0 {
		b = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	E = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	n = e + 8
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if f < 0 {
		goto i
	}
	o = f
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<2+-4)), 0, 4)))
	r = *I(p.Add(a, v(u(l0))+88))
	if r != -1 {
		j = r
		goto k
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 84, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	j = J
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if s != -1 {
		k = s
		goto l
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 84, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	k = O
l:
	if j == k {
		goto b
	}
	g = i(*B(p.Add(a, v(u(l0))+98)))
	if 18 < u(g) {
		goto d
	}
	if i(1)<<(uint(g)%32)&414848 == 0 {
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if 18 < u(t) {
		goto m
	}
	if i(1)<<(uint(t)%32)&414848 != 0 {
		goto b
	}
m:
	if k == 0 {
		goto b
	}
	b = l0
	goto a
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if l < 0 {
		goto n
	}
	*I(p.Add(a, v(u(d))+4)) = l + -1
	return l0
c:
	return 0
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = C + -1
	return l0
g:
	n = D
	goto h
i:
	o = F
	goto j
b:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 716, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, q, l0, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if S == 0 {
		b = l0
		goto a
	}
	U = *I(p.Add(a, v(u(h))+176))
	b = U
	goto a
d:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if 18 < u(w) {
		b = l0
		goto a
	}
	if i(1)<<(uint(w)%32)&414848 == 0 {
		b = l0
		goto a
	}
	if 14 < u(g) {
		goto o
	}
	if i(1)<<(uint(g)%32)&21632 != 0 {
		goto b
	}
o:
	if j != 0 {
		b = l0
		goto a
	}
	goto b
	goto b
}
func Fn26252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, g, j, c, k, t, q, w, x, y, z, A, C, D, E, f i
	var F, G, J, d, K, L, N, l, O, e, P, Q, R, S, T, U i
	var r, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, n i
	var s i
	_, _ = ac, ah
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		goto e
	}
	g = l1
	j = l2
	c = o
	k = l0 + 4
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = t
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if q == 0 {
		goto g
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if w&x == 0 {
		goto b
	}
c:
	n = 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if s != 0 {
		g = g + n
		j = j + n
		c = s
		k = k + n
		goto f
	}
e:
	return
b:
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 308, 4)))
	f = m.T0[E].(func(*base.Module, i) i)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 108, 4)))
	d = m.T0[J].(func(*base.Module, i) i)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 128, 4)))
	l = m.T0[N].(func(*base.Module, i, i) i)(m, c, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 168, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 15 {
		goto h
	}
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 380, 4)))
	r = m.T0[U].(func(*base.Module, i) i)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 368, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i, i, i, i, i) i)(m, f, e+r, d, d, Y, l, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if r != 1 {
		goto i
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(l)
d:
	*I(p.Add(a, v(u(c))+4)) = e
	goto c
g:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if y != 1 {
		goto j
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if z == 0 {
		goto b
	}
	goto c
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1690, 1))))
	if C != 0 {
		goto c
	}
	goto b
a:
	return
h:
	ae = *I(p.Add(a, v(u(c))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i, i, i, i, i) i)(m, f, e, d, d, ae, d, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(l)
	goto d
}
func Fn26537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, e, f, c, y, z, g, A, d, h, B, C, D, k, E i
	var l, n, F, G, H, K, L, N, o, O, P, Q, R, q, S, T i
	var U, r, s, t i
	var w, V j
	x = m.G0
	b = x - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == f {
		goto c
	}
	c = e
d:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y+z<<(uint(g)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A+c&255<<(uint(g)%32))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if h == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = h
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, l1, d+56)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	if k == 0 {
		goto f
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = w
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = E
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		goto g
	}
	F = m.T0[n].(func(*base.Module, i) i)(m, base.I32_wrap_i64(w))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = F
g:
	H = Fn26537(m, k, b, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto h
	}
	R = *I(p.Add(a, v(u(b))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if q == 0 {
		goto i
	}
	S = *I(p.Add(a, u(b)))
	m.T0[q].(func(*base.Module, i))(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
i:
	if H != 0 {
		goto b
	}
f:
	r = c + 1
	if f != r {
		c = r
		goto d
	}
c:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = s
	t = s
k:
	m.G0 = b + 16
	return t
b:
	t = 1
	goto k
a:
	return 0
h:
	L = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if o == 0 {
		goto l
	}
	O = *I(p.Add(a, u(b)))
	m.T0[o].(func(*base.Module, i))(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto m
	}
l:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn26778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, K, c, q, l, g, k, d, L, N, r, s, O, P, Q, e i
	var t, R, S, T, n, U, w, V, h, x, W, X, y, Y, Z, aa i
	var ab, ac, z, A, f, ad, ae, C, af, ag, ah, o, ai, D, aj, ak i
	var al, E, am i
	var F, G, an j
	H = 0
	K = m.G0
	c = K - 816
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(H)
	q = 766
	*I(p.Add(a, v(u(c))+40)) = q
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*I(p.Add(a, v(u(c))+32)) = q
	*I(p.Add(a, v(u(c))+28)) = c + 48
	*I(p.Add(a, v(u(c))+24)) = l2
	l = c + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	F = 32
	G = base.I64_extend_i32_u(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.I64_extend_i32_u(k)<<(uint(F)%64) | G
	d = *I(p.Add(a, v(u(g))+4))
	*J(p.Add(a, u(l))) = base.I64_extend_i32_u(d)<<(uint(F)%64) | G
	if d == k {
		goto b
	}
	L = *I(p.Add(a, u(g)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	r = 2
	s = L + N<<(uint(r)%32)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(d)>>6)&67108860)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+d&255<<(uint(r)%32))), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 109, 1))))
	if Q != 1 {
		n = d
		goto a
	}
	e = d + 1
e:
	if k == e {
		goto f
	}
	t = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(e)>>6)&67108860)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+e&255<<2)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 109, 1))))
	if T != t {
		goto g
	}
	e = e + t
	goto e
h:
	ak = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if al != 1 {
		goto i
	}
	E = 0
	*I(p.Add(a, v(u(c))+40)) = E
	*B(p.Add(a, v(u(c))+44)) = b(E)
	am = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, am)
	a = m.M
i:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	return 0
j:
	U = *I(p.Add(a, v(u(c))+24))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	V = *I(p.Add(a, v(u(c))+12))
	h = V
k:
	if h == w {
		goto c
	}
	x = *I(p.Add(a, v(u(c))+8))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	y = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+X<<(uint(y)%32)+i(u(h)>>6)&67108860)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+h&255<<(uint(y)%32))), 0, 4)))
	aa = Fn13318(m, Z, l1, c+28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	if aa != 0 {
		goto c
	}
	ac = *I(p.Add(a, v(u(c))+12))
	z = *I(p.Add(a, v(u(c))+8))
	A = *I(p.Add(a, v(u(c))+20))
	f = ac + 1
l:
	if A != f {
		goto m
	}
	o = A
n:
	*I(p.Add(a, v(u(c))+12)) = o
	h = o
	goto k
b:
	goto j
a:
	*I(p.Add(a, v(u(l))+4)) = n
	goto b
g:
	n = e + 0
	goto a
f:
	n = k
	goto a
c:
	ai = i(*B(p.Add(a, v(u(c))+44)))
	if ai != 1 {
		goto o
	}
	D = 0
	*I(p.Add(a, v(u(c))+40)) = D
	*B(p.Add(a, v(u(c))+44)) = b(D)
	aj = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aj)
	a = m.M
o:
	m.G0 = c + 816
	return base.B2i32(h != w)
d:
	o = f
	goto n
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	C = 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae<<(uint(C)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+f&255<<(uint(C)%32))), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 109, 1))))
	if ah != 0 {
		f = f + 1
		goto l
	}
	goto d
	goto d
}
func Fn27033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, y, z, A, f, g, C, D, d, E, h, F, k, G i
	var H, l, K, L, N, O, n, P, Q, R, S, T, U, o, V, W i
	var X, Y, q, Z, e, r, aa, s, ab, t i
	var ac j
	w = m.G0
	c = w - 48
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if x != 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	z = Fn27030(m, y, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+44)) = z
d:
	f = *I(p.Add(a, v(u(l1))+24))
	if f == 0 {
		goto e
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(g)
	*I(p.Add(a, v(u(c))+40)) = g
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	d = m.T0[D].(func(*base.Module, i, i) i)(m, f, c+28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	h = 1
	F = i(*B(p.Add(a, v(u(l1))+36)))
	if F&h == 0 {
		e = h
		goto b
	}
	k = 0
	G = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(c))) = G
	Fn52178(m, 1067, k, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = k
b:
	r = 1
	aa = i(*B(p.Add(a, v(u(c))+44)))
	if aa != r {
		goto g
	}
	s = 0
	*I(p.Add(a, v(u(c))+40)) = s
	*B(p.Add(a, v(u(c))+44)) = b(s)
	ab = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ab)
	a = m.M
g:
	if e == 0 {
		t = r
		goto h
	}
e:
	t = 0
h:
	m.G0 = c + 48
	return t
c:
	return 0
a:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if Y != 1 {
		goto i
	}
	q = 0
	*I(p.Add(a, v(u(c))+40)) = q
	*B(p.Add(a, v(u(c))+44)) = b(q)
	Z = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, Z)
	a = m.M
i:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto c
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	n = m.T0[O].(func(*base.Module, i, i, i) i)(m, l, K, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = n
	Q = *I(p.Add(a, v(u(l1))+44))
	R = *I(p.Add(a, u(d)))
	S = *I(p.Add(a, v(u(l1))+60))
	T = Fn27604(m, Q, R, n, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		e = 1
		goto b
	}
	o = 0
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+16)) = V
	Fn52178(m, 1067, o, c+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = o
	goto b
}
func Fn27052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var J, c, s, K, b, g, L, t, w, N, O, P, Q, h, R, j i
	var S, d, l, x, T, n, U, y, V, W, z, X, Y, A, Z, aa i
	var o, q, e, C, r, ab, D, ac, E, F, ad, ae, af, ag, G, f i
	J = m.G0
	c = J - 16
	m.G0 = c
	if l5 == 0 {
		goto c
	}
	s = l4 + l5*112
	K = *I(p.Add(a, base.MemoryEA(m, 0, 14839972, 4)))
	b = l4
d:
	if b != l3 {
		goto f
	}
	g = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 136, 1))))
	if L&2 == g {
		f = g
		goto b
	}
	t = b + 112
	if t != s {
		b = t
		goto d
	}
	f = g
b:
	m.G0 = c + 16
	return f
c:
	f = 0
	goto b
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if w&8192 != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if N&11699 != w&3507 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if O == K {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	Q = *I(p.Add(a, v(u(b))+32))
	if P != Q {
		goto a
	}
	h = *I(p.Add(a, v(u(l3))+12))
	R = *I(p.Add(a, v(u(b))+12))
	if h != R {
		goto a
	}
	if h == 0 {
		goto g
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	S = *I(p.Add(a, v(u(b))+52))
	d = 0
h:
	l = j + d
	x = 12
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+x)), 0, 2))))
	n = S + d
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+x)), 0, 2))))
	if T != U {
		goto a
	}
	y = 16
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+y)), 0, 2))))
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+y)), 0, 2))))
	if V != W {
		goto a
	}
	z = 18
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+z)), 0, 2))))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+z)), 0, 2))))
	if X != Y {
		goto a
	}
	A = d + 24
	if u(j+A) < u(j+h*24) {
		d = A
		goto h
	}
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	o = 1831
	q = 0
	e = -40
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	if o < r {
		goto e
	}
	if C+r <= o {
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	D = 2
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+(o-r)<<(uint(D)%32)+q<<(uint(D)%32))), 0, 4)))
	F = ac
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = ad
	Fn25222(m, l0, 1, 1831, F, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 72, 4)))
	f = base.B2i32(ag == 3)
	goto b
a:
	G = b + 112
	if G != s {
		b = G
		goto d
	}
	goto c
l:
	F = 433701
	goto j
e:
	E = e + 4
	if E != 0 {
		q = C + q
		e = E
		goto i
	}
	goto l
k:
	return 0
}
func Fn27487(m *base.Module, l0 int32) {
	a := m.M
	var S, c, z, n, o, q, g, k, d, T, U, A, C, V, W, X i
	var e, D, Y, Z, aa, r, E, ab, F, ac, G, s, t, H, w, ad i
	var ae, K, af, h, ag, x, ah, ai, aj, ak, al, am, an, ao, y, L i
	var f, ap, aq, N, ar, as, at, l, O, P i
	var Q, R, au j
	S = m.G0
	c = S - 224
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if z == 0 {
		goto c
	}
	n = z
	o = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n + 32
	q = c + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Q = 32
	R = base.I64_extend_i32_u(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = base.I64_extend_i32_u(k)<<(uint(Q)%64) | R
	d = *I(p.Add(a, v(u(g))+4))
	*J(p.Add(a, u(q))) = base.I64_extend_i32_u(d)<<(uint(Q)%64) | R
	if d == k {
		goto d
	}
	T = *I(p.Add(a, u(g)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	A = 2
	C = T + U<<(uint(A)%32)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(d)>>6)&67108860)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+d&255<<(uint(A)%32))), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 109, 1))))
	if X != 1 {
		r = d
		goto a
	}
	e = d + 1
g:
	if k == e {
		goto h
	}
	D = 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(e)>>6)&67108860)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+e&255<<2)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 109, 1))))
	if aa != D {
		goto i
	}
	e = e + D
	goto g
c:
	m.G0 = c + 224
	return
j:
	E = *I(p.Add(a, v(u(c))+16))
	ab = *I(p.Add(a, v(u(c))+28))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	if E == F {
		O = o
		goto k
	}
	ac = *I(p.Add(a, v(u(c))+12))
	G = o
	s = E
	t = ac
l:
	H = 1
	w = G + H
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	K = 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae<<(uint(K)%32)+i(u(s)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(af+s&255<<(uint(K)%32))), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 1))))
	if ag != H {
		goto e
	}
	x = h + 56
	ah = Fn28111(m, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto e
	}
	*I(p.Add(a, u(c))) = w
	aj = Fn9423(m, c+32, 192, 50712, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+64)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h+76)), 0, 1))) = b(al)
	au = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 8))) = au
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13055(m, x, c+32, aj, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
e:
	ao = *I(p.Add(a, v(u(c))+16))
	y = *I(p.Add(a, v(u(c))+12))
	L = *I(p.Add(a, v(u(c))+24))
	f = ao + 1
m:
	if L == f {
		l = L
		goto n
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	N = 2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap+aq<<(uint(N)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+f&255<<(uint(N)%32))), 0, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 109, 1))))
	if at != 0 {
		f = f + 1
		goto m
	}
	l = f + 0
n:
	*I(p.Add(a, v(u(c))+16)) = l
	if l != F {
		G = w
		s = l
		t = y
		goto l
	}
	O = w
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 520, 4)))
	if P != 0 {
		n = P
		o = O
		goto f
	}
	goto c
d:
	goto j
a:
	*I(p.Add(a, v(u(q))+4)) = r
	goto d
i:
	r = e + 0
	goto a
h:
	r = k
	goto a
b:
	return
}
func Fn27781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, f, n, o, q, g, r, c, s, t, w, x, y, z, A i
	var C, D, E, F, h, G, H, K, d, L, N, O, P, e i
	var Q, R, T j
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f&-2 != 2 {
		g = f
		goto f
	}
	n = Fn23811(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
	q = *I(p.Add(a, v(u(l2))+8))
	g = q
f:
	if 4294967292 < u(g+-5) {
		goto h
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	R = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1944, 1))))
	if Q == R {
		goto i
	}
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	c = Fn9646(m, b+20, 9359917)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 825, 1))))
	if t&128 == 0 {
		goto j
	}
	d = 1
b:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < L {
		goto k
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
k:
	if d&1 != 0 {
		e = 0
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 859280
	Fn52178(m, 1227, 0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
l:
	e = 1
c:
	m.G0 = b + 32
	return e
d:
	K = i(*B(p.Add(a, v(u(b))+16)))
	d = K
	goto b
i:
	e = 0
	goto c
g:
	h = 0
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(14844664), 4)))))
	m.T0[G].(func(*base.Module, i, i, i))(m, 3093, 1252623, h)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto l
	}
a:
	return 0
j:
	w = *I(p.Add(a, v(u(l1))+v(k[6])))
	Fn15659(m, b+18, w, 859149, 22)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 18, 1))))
	if y == 1 {
		goto m
	}
	d = 0
	goto b
e:
	C = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto n
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
m:
	z = *I(p.Add(a, v(u(l1))+v(k[6])))
	Fn15659(m, b+16, z, 859316, 22)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn28357(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var Z, e, aa, ab, ac, ad, ae, af, ag, o, F, q, ah, ai, aj, d i
	var G, H, K, L, ak, al, f, am, N, an, ao, r, O, s, ap, aq i
	var ar, t, h, w, x, y, z, as, A, l, C, D, P, Q, R, at i
	var au i
	var av, S, aw, n, ax, T, c, ay, az, E, aA, V, aB, W, aC, X j
	var Y, g j
	_, _ = am, as
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if Z != 3 {
		goto d
	}
	e = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, v(u(l1))+4))
	ab = *I(p.Add(a, v(u(l1))+8))
	ac = *I(p.Add(a, v(u(l1))+12))
	ad = *I(p.Add(a, v(u(l1))+16))
	ae = *I(p.Add(a, v(u(l1))+20))
	if e&3 == 0 {
		goto e
	}
	o = 0
b:
	F = -1
	q = e + F
	ah = base.I32_div_s(q, i(4))
	ai = base.I32_div_s(q, i(-100))
	aj = base.I32_div_s(q, i(400))
	av = j(*U(p.Add(a, base.MemoryEA(m, v(u(aa<<2+o*48+i(k[7]))), 0, 4))))
	S = 60
	aw = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))))
	return (((base.I64_extend_i32_s(e*365+ah+ai+aj+-719527)+base.I64_extend_i32_s(ab+F)+av)*24+base.I64_extend_i32_s(ac))*S+base.I64_extend_i32_s(ad))*S + base.I64_extend_i32_s(ae) - aw
d:
	n = 0
	d = *I(p.Add(a, u(l1)))
	if 8030 < u(d+-1969) {
		g = n
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+4))
	H = *I(p.Add(a, v(u(l1))+8))
	K = base.B2i32(d != 9999) | base.B2i32(G != 1) | base.B2i32(u(H) < 5)
	if K != 0 {
		goto f
	}
	L = -2
g:
	ak = *I(p.Add(a, v(u(l1))+12))
	al = *I(p.Add(a, v(u(l1))+16))
	f = *I(p.Add(a, v(u(l1))+20))
	am = base.B2i32(u(f) < 60)
	if u(f) < 60 {
		goto h
	}
	N = 0
i:
	if d&3 == 0 {
		goto j
	}
	r = 0
c:
	O = -1
	s = d + O
	ap = base.I32_div_s(s, i(4))
	aq = base.I32_div_s(s, i(-100))
	ar = base.I32_div_s(s, i(400))
	ax = j(*U(p.Add(a, base.MemoryEA(m, v(u(G<<2+r*48+i(k[7]))), 0, 4))))
	T = 60
	c = (((base.I64_extend_i32_s(d*365+ap+aq+ar+-719527)+base.I64_extend_i32_s(L+H+O)+ax)*24+base.I64_extend_i32_s(ak))*T+base.I64_extend_i32_s(al))*T + base.I64_extend_i32_s(N)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if c < ay {
		g = n
		goto a
	}
	w = *I(p.Add(a, v(u(t))+16))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(h+w<<3)), 0, 8)))
	if az < c {
		g = n
		goto a
	}
	if u(w) < 2 {
		C = 0
		goto k
	}
	x = 0
	y = w
l:
	z = i(u(y+x) >> 1)
	E = *J(p.Add(a, base.MemoryEA(m, v(u(h+z<<3)), 0, 8)))
	as = base.B2i32(c < E)
	if c < E {
		goto m
	}
	A = y
n:
	if c < E {
		goto o
	}
	l = z
p:
	if 1 < u(A-l) {
		x = l
		y = A
		goto l
	}
	C = l
k:
	if u(f) < 60 {
		goto q
	}
	D = f
r:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if K != 0 {
		V = c
		goto s
	}
	aA = j(*I(p.Add(a, base.MemoryEA(m, v(u(P+C<<3)), 0, 4))))
	if aA-base.I64_extend_i32_u(D)+32536598399 < c {
		g = n
		goto a
	}
	V = c + 172800
s:
	Q = C << 3
	R = P + Q
	at = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if at == 0 {
		W = V
		goto t
	}
	au = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(au)
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(h+Q)), 0, 8)))
	W = aB
t:
	aC = j(*I(p.Add(a, u(R))))
	X = W + base.I64_extend_i32_u(D) - aC
	if v(X) < 32536771200 {
		goto u
	}
	Y = 0
v:
	g = Y
a:
	return g
e:
	af = base.I32_rem_s(e, i(100))
	if af != 0 {
		o = 1
		goto b
	}
	ag = base.I32_rem_s(e, i(400))
	o = base.B2i32(ag == 0)
	goto b
f:
	L = 0
	goto g
h:
	N = f
	goto i
j:
	an = base.I32_rem_s(d, i(100))
	if an != 0 {
		r = 1
		goto c
	}
	ao = base.I32_rem_s(d, i(400))
	r = base.B2i32(ao == 0)
	goto c
m:
	A = z
	goto n
o:
	l = x
	goto p
q:
	D = 0
	goto r
u:
	Y = X
	goto v
}
func Fn28740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, G, c, o, J, K, L, q, N, O, P, j, k, r, l, s i
	var t, e, w, Q, R, S, T, U, V, W, X, x, y, z, f, n i
	var A, C, D, g, E, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, d i
	_ = O
	F = l1
	G = m.G0
	c = G - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 320, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto d
	}
	q = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 328, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, q, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(F)
	j = l3 + l5 + 1
	if u(j) < 16777215 {
		n = l3
		A = l4
		C = l5
		D = 5
		g = j
		goto e
	}
	k = 16777214 - l3
	r = l3
	l = l4
	s = j
	t = 5
f:
	e = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = w + e
	Q = 255
	*B(p.Add(a, v(u(c))+13)) = b(Q)
	R = 65535
	*H(p.Add(a, v(u(c))+11)) = h(R)
	*B(p.Add(a, v(u(c))+14)) = b(w)
	S = Fn28737(m, l0, c+11, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		d = e
		goto b
	}
	U = Fn28737(m, l0, l2, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		d = e
		goto b
	}
	W = Fn28737(m, l0, l, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		d = e
		goto b
	}
	x = l + k
	y = 4
	z = 0
	f = s + -16777215
	if 16777214 < u(f) {
		k = 16777215
		r = z
		l = x
		s = f
		t = y
		goto f
	}
	n = z
	A = x
	C = f
	D = y
	g = f
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = E + 1
	*B(p.Add(a, v(u(c))+14)) = b(E)
	*B(p.Add(a, v(u(c))+11)) = b(g)
	Y = i(u(g) >> 16)
	*B(p.Add(a, v(u(c))+13)) = b(Y)
	Z = i(u(g) >> 8)
	*B(p.Add(a, v(u(c))+12)) = b(Z)
	aa = Fn28737(m, l0, c+11, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto c
	}
	if n == 0 {
		goto g
	}
	ac = Fn28737(m, l0, l2, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto c
	}
g:
	ae = Fn28737(m, l0, A, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		d = 1
		goto b
	}
	ag = Fn28733(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = ag
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	d = 1
	goto b
}
func Fn28994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, d, c, g, C, D, k, E, l, F, G, s, e, H, n i
	var J, o, K, L, t, q, f, w, N, O, P, Q, R, S, T, r i
	var V, x, h i
	var y j
	z = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(z)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	if u(c-g) < 4 {
		f = g
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C != 1953718636 {
		f = g
		goto b
	}
	D = 1
	*B(p.Add(a, u(l2))) = b(D)
	k = g + 4
	*I(p.Add(a, u(l0))) = k
	if k == c {
		e = k
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, 36, 16044356, 4)))
	l = k
f:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+1+F)), 0, 1))))
	if G&8 == 0 {
		e = l
		goto c
	}
	s = l + 1
	if s != c {
		l = s
		goto f
	}
	e = c
c:
	*I(p.Add(a, u(l0))) = e
	if c == e {
		goto d
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if H != 45 {
		goto d
	}
	n = e + 1
	*I(p.Add(a, u(l0))) = n
	if n == c {
		q = n
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, 36, 16044356, 4)))
	o = n
g:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+1+K)), 0, 1))))
	if L&8 == 0 {
		q = o
		goto e
	}
	t = o + 1
	if t != c {
		o = t
		goto g
	}
	q = c
e:
	*I(p.Add(a, u(l0))) = q
	f = q
b:
	w = 1
	if c == f {
		h = w
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, 36, 16044356, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+O)), 1, 1))))
	if P&4 == 0 {
		h = w
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 108, 16044356, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 88, 4)))
	y = m.T0[R].(func(*base.Module, i, i, i, i, i, i) j)(m, 16044356, f, c-f, 10, d+12, d+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	r = base.B2i32(4294967295 < v(y)) | base.B2i32(T != 0)
	if r != 0 {
		h = r
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, u(l0))) = V
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(y)
	h = r
a:
	m.G0 = d + 16
	return h
d:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = x
	h = x
	goto a
h:
	return 0
}
func Fn29169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, c, D, E, e, s, F, f, t, G, g, w, d, x, h i
	var y, l, H, n, o, K, q, r, L, z, A, N, O, P, Q, R i
	var S, T i
	var U j
	_, _, _ = N, Q, S
	C = m.G0
	b = C - 32
	m.G0 = b
	c = Fn9626(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 0
	s = Fn64572(m, E, 65536, e, e)
	a = m.M
	if s == e {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 2
c:
	F = *I(p.Add(a, u(c)))
	f = 0
	t = Fn64572(m, F, 2, f, f)
	a = m.M
	if t == f {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 10892
d:
	G = *I(p.Add(a, u(c)))
	g = 0
	w = Fn64572(m, G, 128, g, g)
	a = m.M
	if w == g {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 222
e:
	d = 29
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 1))))
	if x == 47 {
		goto b
	}
	if x == 92 {
		goto b
	}
	h = -1
	y = d + h
	if y != h {
		d = y
		goto f
	}
	l = h
g:
	H = *I(p.Add(a, u(c)))
	n = 0
	o = Fn64572(m, H, 64, n, n)
	a = m.M
	if o == n {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 28 - l
	*I(p.Add(a, u(o))) = l + 505343
h:
	K = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, K, 256, q, q)
	a = m.M
	if r == q {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 13
	*I(p.Add(a, u(r))) = 350184
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l4 != 0 {
		goto j
	}
	z = 1018019
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	if l3 != 0 {
		goto l
	}
	A = 1018008
m:
	*I(p.Add(a, v(u(b))+8)) = A
	*I(p.Add(a, v(u(b))+4)) = l2
	*I(p.Add(a, u(b))) = L
	N = Fn9627(m, c, 10892, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto n
	}
	S = Fn9629(m, c)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	l = d
	goto g
j:
	z = l4
	goto k
l:
	A = l3
	goto m
n:
	P = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn9629(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn29174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, c, D, E, e, s, F, f, t, G, g, w, d, x, h i
	var y, l, H, n, o, K, q, r, L, z, A, N, O, P, Q, R i
	var S, T i
	var U j
	_, _, _ = N, Q, S
	C = m.G0
	b = C - 32
	m.G0 = b
	c = Fn9626(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 0
	s = Fn64572(m, E, 65536, e, e)
	a = m.M
	if s == e {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 2
c:
	F = *I(p.Add(a, u(c)))
	f = 0
	t = Fn64572(m, F, 2, f, f)
	a = m.M
	if t == f {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 10891
d:
	G = *I(p.Add(a, u(c)))
	g = 0
	w = Fn64572(m, G, 128, g, g)
	a = m.M
	if w == g {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 273
e:
	d = 29
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 1))))
	if x == 47 {
		goto b
	}
	if x == 92 {
		goto b
	}
	h = -1
	y = d + h
	if y != h {
		d = y
		goto f
	}
	l = h
g:
	H = *I(p.Add(a, u(c)))
	n = 0
	o = Fn64572(m, H, 64, n, n)
	a = m.M
	if o == n {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 28 - l
	*I(p.Add(a, u(o))) = l + 505343
h:
	K = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, K, 256, q, q)
	a = m.M
	if r == q {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 13
	*I(p.Add(a, u(r))) = 350184
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l4 != 0 {
		goto j
	}
	z = 1018019
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	if l3 != 0 {
		goto l
	}
	A = 1018008
m:
	*I(p.Add(a, v(u(b))+8)) = A
	*I(p.Add(a, v(u(b))+4)) = l2
	*I(p.Add(a, u(b))) = L
	N = Fn9627(m, c, 10891, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto n
	}
	S = Fn9629(m, c)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	l = d
	goto g
j:
	z = l4
	goto k
l:
	A = l3
	goto m
n:
	P = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn9629(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn30880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, c, d, h, Y, s, t, w, x, y, o, z, A, Z, e, C i
	var aa, ab, ac, f, D, E, F, G, ad, ae, af, g, ag, ah, ai, aj i
	var ak, k, H, al, q, K, l, L, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, N, ax, ay, az, aA, aB, O, n, P, Q, r, R, S i
	var T, U, V i
	var aC, aD, W, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	X = m.G0
	c = X - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aD
	d = l2 + 64
	h = 0
e:
	if h == 8 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+h)), 0, 4)))
	switch Y + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if h != 0 {
		goto i
	}
	y = 56
j:
	o = l3 + y
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aK
	z = 16
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = aL
	A = 8
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(o+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aM
b:
	d = d + 64
	h = h + 4
	goto e
k:
	Z = Fn30960(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ac = Fn30921(m, l5)
	a = m.M
	f = Fn29558(m, aa, ab, ac)
	a = m.M
	if e != 0-f {
		goto l
	}
	D = l2 + 40
	E = -1
	F = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f == E)<<(uint(F)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f != E)<<(uint(F)%32))), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	w = 8
	U = 16
	x = c + U
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+w)
	a = m.M
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = aH
	aI = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8))) = aI
	aJ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aJ
	goto b
h:
	s = 8
	V = 16
	t = c + V
	W = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = W
	Fn29578(m, c+s)
	a = m.M
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8))) = aE
	aF = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = aF
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aG
	goto b
i:
	y = 80
	goto j
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	af = Fn30921(m, l5)
	a = m.M
	g = Fn29558(m, ad, ae, af)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ai = Fn30921(m, l5)
	a = m.M
	aj = *I(p.Add(a, v(u(l5))+4))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	k = Fn29558(m, ah, ai, ak)
	a = m.M
	if f&e != -1 {
		goto m
	}
	if g == 1 {
		H = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = H
		*I(p.Add(a, v(u(l2))+40)) = H
		al = 1
		*B(p.Add(a, v(u(l2))+28)) = b(al)
		return
	}
m:
	if e != 1 {
		goto a
	}
	if f != 1 {
		goto a
	}
	if g != -1 {
		goto a
	}
	q = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = q
	*B(p.Add(a, v(u(l2))+28)) = b(q)
	if k == -1 {
		goto n
	}
	K = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = K
	return
a:
	if e != f {
		goto c
	}
	if e != g {
		goto c
	}
	l = base.B2i32(g == 1) ^ base.B2i32(k == 0)
	if base.B2i32(Z == 2)|base.B2i32(k*e != -1) != 0 {
		n = l
		goto d
	}
	L = *I(p.Add(a, v(u(l5))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ao = *I(p.Add(a, v(u(l5))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn29558(m, am, an, ap)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn30920(m, l5)
	a = m.M
	au = *I(p.Add(a, v(u(l5))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn29558(m, as, at, av)
	a = m.M
	if aq*aw != 1 {
		n = l
		goto d
	}
	N = *I(p.Add(a, v(u(l5))+8))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	az = *I(p.Add(a, v(u(l5))+4))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = Fn29558(m, ax, ay, aA)
	a = m.M
	if aB*k == -1 {
		goto p
	}
	O = l
q:
	n = O
d:
	P = l2 + 40
	Q = 6
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+n<<(uint(Q)%32))), 0, 4))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+(n^r)<<(uint(Q)%32))), 0, 4))) = 2
	return
n:
	K = q
	goto o
c:
	if f != 0 {
		goto r
	}
	if e != g {
		goto s
	}
	R = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = R
	*I(p.Add(a, v(u(l2))+40)) = R
	return
p:
	O = l ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = 3
	S = 1
	if g == S {
		goto t
	}
	T = S
u:
	*I(p.Add(a, v(u(l2))+40)) = T
	return
t:
	T = 2
	goto u
}
func Fn31130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 104
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31191(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31191(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31191(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, v(u(l2))+40)) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31192(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn31170(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn30929(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, v(u(l2))+88)) = an
	bl = *D(p.Add(a, v(u(l2))+192))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn30929(m, l1, Y)
	a = m.M
	aX = Fn30929(m, l1, w)
	a = m.M
	aY = Fn31170(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+40)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+144)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+144)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn31170(m, l0, 0)
	a = m.M
	a0 = Fn31170(m, l0, t)
	a = m.M
	a1 = Fn30929(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn31219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 104
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31244(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31244(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31244(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31245(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn30929(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn30929(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = an
	bl = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn30929(m, l1, Y)
	a = m.M
	aX = Fn30929(m, l1, w)
	a = m.M
	aY = Fn30929(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+144)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+40)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, v(u(l2))+40)) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+144)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn30929(m, l0, 0)
	a = m.M
	a0 = Fn30929(m, l0, t)
	a = m.M
	a1 = Fn30929(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn31220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 104
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31244(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31244(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31244(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, v(u(l2))+40)) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31245(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn30929(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn30929(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, v(u(l2))+88)) = an
	bl = *D(p.Add(a, v(u(l2))+192))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn30929(m, l1, Y)
	a = m.M
	aX = Fn30929(m, l1, w)
	a = m.M
	aY = Fn30929(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+40)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+144)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+144)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn30929(m, l0, 0)
	a = m.M
	a0 = Fn30929(m, l0, t)
	a = m.M
	a1 = Fn30929(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn31267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 104
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31293(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31293(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31293(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31294(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn31170(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn31170(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = an
	bl = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn31170(m, l1, Y)
	a = m.M
	aX = Fn31170(m, l1, w)
	a = m.M
	aY = Fn31170(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+144)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+40)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, v(u(l2))+40)) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+144)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn31170(m, l0, 0)
	a = m.M
	a0 = Fn31170(m, l0, t)
	a = m.M
	a1 = Fn31170(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn31268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 104
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31293(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31293(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31293(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, v(u(l2))+40)) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31294(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn31170(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn31170(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, v(u(l2))+88)) = an
	bl = *D(p.Add(a, v(u(l2))+192))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn31170(m, l1, Y)
	a = m.M
	aX = Fn31170(m, l1, w)
	a = m.M
	aY = Fn31170(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+40)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+144)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+144)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn31170(m, l0, 0)
	a = m.M
	a0 = Fn31170(m, l0, t)
	a = m.M
	a1 = Fn31170(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn32430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 104
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31191(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31191(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31191(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31192(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn31170(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn30929(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = an
	bl = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn30929(m, l1, Y)
	a = m.M
	aX = Fn30929(m, l1, w)
	a = m.M
	aY = Fn31170(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+144)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+40)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, v(u(l2))+40)) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+144)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn31170(m, l0, 0)
	a = m.M
	a0 = Fn31170(m, l0, t)
	a = m.M
	a1 = Fn30929(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn32431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 104
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31189(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31189(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31189(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, v(u(l2))+40)) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31190(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn30929(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn31170(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, v(u(l2))+88)) = an
	bl = *D(p.Add(a, v(u(l2))+192))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn31170(m, l1, Y)
	a = m.M
	aX = Fn31170(m, l1, w)
	a = m.M
	aY = Fn30929(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+40)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+144)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+144)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn30929(m, l0, 0)
	a = m.M
	a0 = Fn30929(m, l0, t)
	a = m.M
	a1 = Fn31170(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn32722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, K, L, N, o, c, O, P, l, Q, R, S, T, q, r, U i
	var V, W, X, s, t, Y, Z, aa, ab, e, b, g, w, h, x, ac i
	var y, f, z, ad, ae i
	var n, A, C, E, af d
	var ag, k, F, G j
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	n = *D(p.Add(a, v(u(l2))+48))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	o = l1 * 80
	c = N + o
	ag = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ag
	k = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = k
	*J(p.Add(a, v(u(c))+64)) = k
	*J(p.Add(a, v(u(c))+48)) = k
	*J(p.Add(a, v(u(c))+40)) = k
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(n)
	if K != 0 {
		goto b
	}
	A = n
c:
	*D(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = H
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	l = P + o
	Q = *I(p.Add(a, u(l2)))
	switch Q {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	x = l + 32
	ac = m.G0
	y = 16
	f = ac - y
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = x
	Fn31844(m, f+12)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = x
	Fn31845(m, f+8)
	a = m.M
	m.G0 = f + y
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if base.F64_gt(af, d(0)) == 0 {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = ad + 1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = l1
h:
	return
b:
	A = base.F64_neg(n)
	goto c
a:
	b = l + 32
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if g != w {
		goto i
	}
	F = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = F
	G = 9218868437227405311
	*J(p.Add(a, v(u(b))+8)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = F
	*J(p.Add(a, v(u(b))+16)) = G
j:
	goto g
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aa = *I(p.Add(a, v(u(l2))+4))
	ab = Fn31840(m, Z, aa)
	a = m.M
	e = ab
	goto a
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	X = *I(p.Add(a, v(u(l2))+4))
	s = W + X*44
	t = *I(p.Add(a, v(u(l2))+8))
	if -1 < t {
		goto k
	}
	e = s + 4
	goto a
d:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, v(u(l2))+4))
	q = S + T*44
	r = *I(p.Add(a, v(u(l2))+8))
	if !(-1 < r) {
		e = q + 4
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	e = U + r*24
	goto a
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	e = Y + t*24
	goto a
i:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = E
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = E
	*D(p.Add(a, v(u(b))+32)) = C
	h = g + 24
l:
	if h == w {
		goto j
	}
	Fn30812(m, b, h)
	a = m.M
	h = h + 24
	goto l
}
func Fn32930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, c, d, h, Y, s, t, w, x, y, o, z, A, Z, e, C i
	var aa, ab, ac, f, D, E, F, G, ad, ae, af, g, ag, ah, ai, aj i
	var ak, k, H, al, q, K, l, L, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, N, ax, ay, az, aA, aB, O, n, P, Q, r, R, S i
	var T, U, V i
	var aC, aD, W, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	X = m.G0
	c = X - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aD
	d = l2 + 64
	h = 0
e:
	if h == 8 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+h)), 0, 4)))
	switch Y + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if h != 0 {
		goto i
	}
	y = 56
j:
	o = l3 + y
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aK
	z = 16
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = aL
	A = 8
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(o+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aM
b:
	d = d + 64
	h = h + 4
	goto e
k:
	Z = Fn32994(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ac = Fn32971(m, l5)
	a = m.M
	f = Fn30039(m, l5, aa, ab, ac)
	a = m.M
	if e != 0-f {
		goto l
	}
	D = l2 + 40
	E = -1
	F = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f == E)<<(uint(F)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f != E)<<(uint(F)%32))), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	w = 8
	U = 16
	x = c + U
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+w)
	a = m.M
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = aH
	aI = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8))) = aI
	aJ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aJ
	goto b
h:
	s = 8
	V = 16
	t = c + V
	W = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = W
	Fn29578(m, c+s)
	a = m.M
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8))) = aE
	aF = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = aF
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aG
	goto b
i:
	y = 80
	goto j
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	af = Fn32971(m, l5)
	a = m.M
	g = Fn30039(m, l5, ad, ae, af)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ai = Fn32971(m, l5)
	a = m.M
	aj = *I(p.Add(a, v(u(l5))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	k = Fn30039(m, l5, ah, ai, ak)
	a = m.M
	if f&e != -1 {
		goto m
	}
	if g == 1 {
		H = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = H
		*I(p.Add(a, v(u(l2))+40)) = H
		al = 1
		*B(p.Add(a, v(u(l2))+28)) = b(al)
		return
	}
m:
	if e != 1 {
		goto a
	}
	if f != 1 {
		goto a
	}
	if g != -1 {
		goto a
	}
	q = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = q
	*B(p.Add(a, v(u(l2))+28)) = b(q)
	if k == -1 {
		goto n
	}
	K = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = K
	return
a:
	if e != f {
		goto c
	}
	if e != g {
		goto c
	}
	l = base.B2i32(g == 1) ^ base.B2i32(k == 0)
	if base.B2i32(Z == 2)|base.B2i32(k*e != -1) != 0 {
		n = l
		goto d
	}
	L = *I(p.Add(a, v(u(l5))+16))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ao = *I(p.Add(a, v(u(l5))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn30039(m, l5, am, an, ap)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+16))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn32970(m, l5)
	a = m.M
	au = *I(p.Add(a, v(u(l5))+20))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn30039(m, l5, as, at, av)
	a = m.M
	if aq*aw != 1 {
		n = l
		goto d
	}
	N = *I(p.Add(a, v(u(l5))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	az = *I(p.Add(a, v(u(l5))+16))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = Fn30039(m, l5, ax, ay, aA)
	a = m.M
	if aB*k == -1 {
		goto p
	}
	O = l
q:
	n = O
d:
	P = l2 + 40
	Q = 6
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+n<<(uint(Q)%32))), 0, 4))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+(n^r)<<(uint(Q)%32))), 0, 4))) = 2
	return
n:
	K = q
	goto o
c:
	if f != 0 {
		goto r
	}
	if e != g {
		goto s
	}
	R = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = R
	*I(p.Add(a, v(u(l2))+40)) = R
	return
p:
	O = l ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = 3
	S = 1
	if g == S {
		goto t
	}
	T = S
u:
	*I(p.Add(a, v(u(l2))+40)) = T
	return
t:
	T = 2
	goto u
}
func Fn33160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 104
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33218(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33218(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33218(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33219(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn32978(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn33199(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = ah
	bb = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn33199(m, l1, 1)
	a = m.M
	aN = Fn33199(m, l1, w)
	a = m.M
	aO = Fn32978(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, v(u(l2))+40)) = Z
	return
t:
	aP = Fn32978(m, l0, 0)
	a = m.M
	aQ = Fn32978(m, l0, t)
	a = m.M
	aR = Fn33199(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn33162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 104
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33220(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33220(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33220(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, v(u(l2))+40)) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33221(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn33199(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn32978(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, v(u(l2))+88)) = ah
	bb = *D(p.Add(a, v(u(l2))+192))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn32978(m, l1, 1)
	a = m.M
	aN = Fn32978(m, l1, w)
	a = m.M
	aO = Fn33199(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = Z
	return
t:
	aP = Fn33199(m, l0, 0)
	a = m.M
	aQ = Fn33199(m, l0, t)
	a = m.M
	aR = Fn32978(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn33246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 104
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33269(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33269(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33269(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33270(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn32978(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn32978(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = ah
	bb = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn32978(m, l1, 1)
	a = m.M
	aN = Fn32978(m, l1, w)
	a = m.M
	aO = Fn32978(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, v(u(l2))+40)) = Z
	return
t:
	aP = Fn32978(m, l0, 0)
	a = m.M
	aQ = Fn32978(m, l0, t)
	a = m.M
	aR = Fn32978(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn33247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 104
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33269(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33269(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33269(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, v(u(l2))+40)) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33270(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn32978(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn32978(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, v(u(l2))+88)) = ah
	bb = *D(p.Add(a, v(u(l2))+192))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn32978(m, l1, 1)
	a = m.M
	aN = Fn32978(m, l1, w)
	a = m.M
	aO = Fn32978(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = Z
	return
t:
	aP = Fn32978(m, l0, 0)
	a = m.M
	aQ = Fn32978(m, l0, t)
	a = m.M
	aR = Fn32978(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn33291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 104
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33315(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33315(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33315(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33316(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn33199(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn33199(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = ah
	bb = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn33199(m, l1, 1)
	a = m.M
	aN = Fn33199(m, l1, w)
	a = m.M
	aO = Fn33199(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, v(u(l2))+40)) = Z
	return
t:
	aP = Fn33199(m, l0, 0)
	a = m.M
	aQ = Fn33199(m, l0, t)
	a = m.M
	aR = Fn33199(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn33292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 104
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33315(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33315(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33315(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, v(u(l2))+40)) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33316(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn33199(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn33199(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, v(u(l2))+88)) = ah
	bb = *D(p.Add(a, v(u(l2))+192))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn33199(m, l1, 1)
	a = m.M
	aN = Fn33199(m, l1, w)
	a = m.M
	aO = Fn33199(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = Z
	return
t:
	aP = Fn33199(m, l0, 0)
	a = m.M
	aQ = Fn33199(m, l0, t)
	a = m.M
	aR = Fn33199(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn33439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn33430(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn33430(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn33430(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn33430(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn33952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn33946(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn33946(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn33946(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn33946(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn34418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 104
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33220(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33220(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33220(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33221(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn33199(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn32978(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = ah
	bb = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn32978(m, l1, 1)
	a = m.M
	aN = Fn32978(m, l1, w)
	a = m.M
	aO = Fn33199(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, v(u(l2))+40)) = Z
	return
t:
	aP = Fn33199(m, l0, 0)
	a = m.M
	aQ = Fn33199(m, l0, t)
	a = m.M
	aR = Fn32978(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn34419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 104
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33218(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33218(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33218(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, v(u(l2))+40)) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33219(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn32978(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn33199(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, v(u(l2))+88)) = ah
	bb = *D(p.Add(a, v(u(l2))+192))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn33199(m, l1, 1)
	a = m.M
	aN = Fn33199(m, l1, w)
	a = m.M
	aO = Fn32978(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+144)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = Z
	return
t:
	aP = Fn32978(m, l0, 0)
	a = m.M
	aQ = Fn32978(m, l0, t)
	a = m.M
	aR = Fn33199(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn34477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn34471(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn34471(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn34471(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn34471(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn34623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn34618(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn34618(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn34618(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn34618(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn35405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, c, d, h, Y, s, t, w, x, y, o, z, A, Z, e, C i
	var aa, ab, ac, f, D, E, F, G, ad, ae, af, g, ag, ah, ai, aj i
	var ak, k, H, al, q, K, l, L, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, N, ax, ay, az, aA, aB, O, n, P, Q, r, R, S i
	var T, U, V i
	var aC, aD, W, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	X = m.G0
	c = X - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aD
	d = l2 + 56
	h = 0
e:
	if h == 8 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+h)), 0, 4)))
	switch Y + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if h != 0 {
		goto i
	}
	y = 40
j:
	o = l3 + y
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aK
	z = 16
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = aL
	A = 8
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(o+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aM
b:
	d = d + 64
	h = h + 4
	goto e
k:
	Z = Fn29563(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ac = Fn35441(m, l5)
	a = m.M
	f = Fn29558(m, aa, ab, ac)
	a = m.M
	if e != 0-f {
		goto l
	}
	D = l2 + 32
	E = -1
	F = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f == E)<<(uint(F)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f != E)<<(uint(F)%32))), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	w = 8
	U = 16
	x = c + U
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+w)
	a = m.M
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = aH
	aI = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8))) = aI
	aJ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aJ
	goto b
h:
	s = 8
	V = 16
	t = c + V
	W = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = W
	Fn29578(m, c+s)
	a = m.M
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8))) = aE
	aF = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = aF
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aG
	goto b
i:
	y = 64
	goto j
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	af = Fn35441(m, l5)
	a = m.M
	g = Fn29558(m, ad, ae, af)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ai = Fn35441(m, l5)
	a = m.M
	aj = *I(p.Add(a, v(u(l5))+4))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	k = Fn29558(m, ah, ai, ak)
	a = m.M
	if f&e != -1 {
		goto m
	}
	if g == 1 {
		H = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = H
		*I(p.Add(a, v(u(l2))+32)) = H
		al = 1
		*B(p.Add(a, v(u(l2))+20)) = b(al)
		return
	}
m:
	if e != 1 {
		goto a
	}
	if f != 1 {
		goto a
	}
	if g != -1 {
		goto a
	}
	q = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = q
	*B(p.Add(a, v(u(l2))+20)) = b(q)
	if k == -1 {
		goto n
	}
	K = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = K
	return
a:
	if e != f {
		goto c
	}
	if e != g {
		goto c
	}
	l = base.B2i32(g == 1) ^ base.B2i32(k == 0)
	if base.B2i32(Z == 2)|base.B2i32(k*e != -1) != 0 {
		n = l
		goto d
	}
	L = *I(p.Add(a, v(u(l5))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ao = *I(p.Add(a, v(u(l5))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn29558(m, am, an, ap)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn35440(m, l5)
	a = m.M
	au = *I(p.Add(a, v(u(l5))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn29558(m, as, at, av)
	a = m.M
	if aq*aw != 1 {
		n = l
		goto d
	}
	N = *I(p.Add(a, v(u(l5))+8))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	az = *I(p.Add(a, v(u(l5))+4))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = Fn29558(m, ax, ay, aA)
	a = m.M
	if aB*k == -1 {
		goto p
	}
	O = l
q:
	n = O
d:
	P = l2 + 32
	Q = 6
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+n<<(uint(Q)%32))), 0, 4))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+(n^r)<<(uint(Q)%32))), 0, 4))) = 2
	return
n:
	K = q
	goto o
c:
	if f != 0 {
		goto r
	}
	if e != g {
		goto s
	}
	R = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = R
	*I(p.Add(a, v(u(l2))+32)) = R
	return
p:
	O = l ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	S = 1
	if g == S {
		goto t
	}
	T = S
u:
	*I(p.Add(a, v(u(l2))+32)) = T
	return
t:
	T = 2
	goto u
}
func Fn35420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, c, q, r, P, s, Q, R, S, T, f, t, U i
	var V, W, w, x, e, X, y, z, A, C, Y, Z, aa, ab, ac, g i
	var ad, ae, af, ag, ah, h i
	var ai, aj, ak, al, am, an, ao, ap j
	var E, aq, F, G, ar, H, as, at, K, L, au, N, av, O d
	_ = X
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	l = l3 + k<<4
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aj
	n = 72
	o = 56
	c = l3 + k*o
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ap
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = Fn29563(m, l0)
	a = m.M
	P = base.B2i32(r == 2)
	if r == 2 {
		f = 0
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		S = Fn35440(m, l5)
		a = m.M
		T = Fn29558(m, Q, R, S)
		a = m.M
		f = T
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	W = Fn35441(m, l5)
	a = m.M
	w = Fn29558(m, U, V, W)
	a = m.M
	if q == 1 {
		x = f
	} else {
		x = w
	}
	e = x * q
	X = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = C
	if P|base.B2i32(f != 0) != 0 {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = ac
	} else {
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if Y != 0 {
		} else {
			Z = *I(p.Add(a, v(u(l0))+12))
			Fn29650(m, l0, Z, l0+16)
			a = m.M
			aa = 1
			*B(p.Add(a, v(u(l0))+32)) = b(aa)
		}
		ab = *I(p.Add(a, v(u(l0))+16))
		g = ab
	}
	E = *D(p.Add(a, u(l2)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	F = base.F64_sub(E, aq)
	G = *D(p.Add(a, v(u(l2))+8))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	H = base.F64_sub(G, ar)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		h = ah
		K = E
		L = G
	} else {
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ad != 0 {
		} else {
			ae = *I(p.Add(a, v(u(l1))+12))
			Fn35446(m, l1, ae, l1+16)
			a = m.M
			af = 1
			*B(p.Add(a, v(u(l1))+32)) = b(af)
		}
		ag = *I(p.Add(a, v(u(l1))+16))
		as = *D(p.Add(a, v(u(l2))+8))
		at = *D(p.Add(a, u(l2)))
		h = ag + -24
		K = at
		L = as
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	N = base.F64_sub(K, au)
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	O = base.F64_sub(L, av)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn35800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, c, d, h, Y, s, t, w, x, y, o, z, A, Z, e, C i
	var aa, ab, ac, f, D, E, F, G, ad, ae, af, g, ag, ah, ai, aj i
	var ak, k, H, al, q, K, l, L, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, N, ax, ay, az, aA, aB, O, n, P, Q, r, R, S i
	var T, U, V i
	var aC, aD, W, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	X = m.G0
	c = X - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aD
	d = l2 + 56
	h = 0
e:
	if h == 8 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+h)), 0, 4)))
	switch Y + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if h != 0 {
		goto i
	}
	y = 40
j:
	o = l3 + y
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aK
	z = 16
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = aL
	A = 8
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(o+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aM
b:
	d = d + 64
	h = h + 4
	goto e
k:
	Z = Fn30044(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ac = Fn35834(m, l5)
	a = m.M
	f = Fn30039(m, l5, aa, ab, ac)
	a = m.M
	if e != 0-f {
		goto l
	}
	D = l2 + 32
	E = -1
	F = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f == E)<<(uint(F)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f != E)<<(uint(F)%32))), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	w = 8
	U = 16
	x = c + U
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+w)
	a = m.M
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = aH
	aI = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8))) = aI
	aJ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aJ
	goto b
h:
	s = 8
	V = 16
	t = c + V
	W = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = W
	Fn29578(m, c+s)
	a = m.M
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8))) = aE
	aF = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = aF
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aG
	goto b
i:
	y = 64
	goto j
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	af = Fn35834(m, l5)
	a = m.M
	g = Fn30039(m, l5, ad, ae, af)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ai = Fn35834(m, l5)
	a = m.M
	aj = *I(p.Add(a, v(u(l5))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	k = Fn30039(m, l5, ah, ai, ak)
	a = m.M
	if f&e != -1 {
		goto m
	}
	if g == 1 {
		H = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = H
		*I(p.Add(a, v(u(l2))+32)) = H
		al = 1
		*B(p.Add(a, v(u(l2))+20)) = b(al)
		return
	}
m:
	if e != 1 {
		goto a
	}
	if f != 1 {
		goto a
	}
	if g != -1 {
		goto a
	}
	q = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = q
	*B(p.Add(a, v(u(l2))+20)) = b(q)
	if k == -1 {
		goto n
	}
	K = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = K
	return
a:
	if e != f {
		goto c
	}
	if e != g {
		goto c
	}
	l = base.B2i32(g == 1) ^ base.B2i32(k == 0)
	if base.B2i32(Z == 2)|base.B2i32(k*e != -1) != 0 {
		n = l
		goto d
	}
	L = *I(p.Add(a, v(u(l5))+16))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ao = *I(p.Add(a, v(u(l5))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn30039(m, l5, am, an, ap)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+16))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn35833(m, l5)
	a = m.M
	au = *I(p.Add(a, v(u(l5))+20))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn30039(m, l5, as, at, av)
	a = m.M
	if aq*aw != 1 {
		n = l
		goto d
	}
	N = *I(p.Add(a, v(u(l5))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	az = *I(p.Add(a, v(u(l5))+16))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = Fn30039(m, l5, ax, ay, aA)
	a = m.M
	if aB*k == -1 {
		goto p
	}
	O = l
q:
	n = O
d:
	P = l2 + 32
	Q = 6
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+n<<(uint(Q)%32))), 0, 4))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+(n^r)<<(uint(Q)%32))), 0, 4))) = 2
	return
n:
	K = q
	goto o
c:
	if f != 0 {
		goto r
	}
	if e != g {
		goto s
	}
	R = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = R
	*I(p.Add(a, v(u(l2))+32)) = R
	return
p:
	O = l ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	S = 1
	if g == S {
		goto t
	}
	T = S
u:
	*I(p.Add(a, v(u(l2))+32)) = T
	return
t:
	T = 2
	goto u
}
func Fn35814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, c, q, r, P, s, Q, R, S, T, f, t, U i
	var V, W, w, x, e, X, y, z, A, C, Y, Z, aa, ab, ac, g i
	var ad, ae, af, ag, ah, h i
	var ai, aj, ak, al, am, an, ao, ap j
	var E, aq, F, G, ar, H, as, at, K, L, au, N, av, O d
	_ = X
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	l = l3 + k<<4
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aj
	n = 72
	o = 56
	c = l3 + k*o
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ap
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = Fn30044(m, l0)
	a = m.M
	P = base.B2i32(r == 2)
	if r == 2 {
		f = 0
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		S = Fn35833(m, l5)
		a = m.M
		T = Fn30039(m, l5, Q, R, S)
		a = m.M
		f = T
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	W = Fn35834(m, l5)
	a = m.M
	w = Fn30039(m, l5, U, V, W)
	a = m.M
	if q == 1 {
		x = f
	} else {
		x = w
	}
	e = x * q
	X = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = C
	if P|base.B2i32(f != 0) != 0 {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = ac
	} else {
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if Y != 0 {
		} else {
			Z = *I(p.Add(a, v(u(l0))+12))
			Fn30111(m, l0, Z, l0+16)
			a = m.M
			aa = 1
			*B(p.Add(a, v(u(l0))+32)) = b(aa)
		}
		ab = *I(p.Add(a, v(u(l0))+16))
		g = ab
	}
	E = *D(p.Add(a, u(l2)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	F = base.F64_sub(E, aq)
	G = *D(p.Add(a, v(u(l2))+8))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	H = base.F64_sub(G, ar)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		h = ah
		K = E
		L = G
	} else {
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ad != 0 {
		} else {
			ae = *I(p.Add(a, v(u(l1))+12))
			Fn30269(m, l1, ae, l1+16)
			a = m.M
			af = 1
			*B(p.Add(a, v(u(l1))+32)) = b(af)
		}
		ag = *I(p.Add(a, v(u(l1))+16))
		as = *D(p.Add(a, v(u(l2))+8))
		at = *D(p.Add(a, u(l2)))
		h = ag + -24
		K = at
		L = as
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	N = base.F64_sub(K, au)
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	O = base.F64_sub(L, av)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn36664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, g, h, d, k, e, c, f, l, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, S, T, U, V, W, n i
	var X, Y j
	_, _, _ = H, L, O
	o = m.G0
	b = o - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = *I(p.Add(a, v(u(l1))+8))
	if u(g-h) < 5 {
		goto d
	}
	d = 0
	k = g
	e = h
	c = d
	f = d
e:
	if u((k-e)>>2) <= u(f) {
		n = d
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 7 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 664, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = y
	Fn52178(m, 3072, 0, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	n = 1
f:
	m.G0 = b + 64
	return n
d:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 664, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = U
	Fn52178(m, 3072, 0, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	*J(p.Add(a, v(u(b))+48)) = X&-9007199254740992 | 2199023255579
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 0
	*J(p.Add(a, v(u(b))+36)) = 0
	*I(p.Add(a, v(u(b))+32)) = 10277712
	B = *I(p.Add(a, v(u(l1))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+c)), 0, 4)))
	D = Fn36666(m, l0, C, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		goto h
	}
	Fn23634(m, l2, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	O = Fn23508(m, b+32)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *I(p.Add(a, v(u(l1))+8))
		R = *I(p.Add(a, v(u(l1))+12))
		k = R
		e = Q
		c = c + 4
		f = f + 1
		goto e
	}
a:
	return 0
h:
	L = Fn23508(m, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
c:
	G = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn23508(m, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn37023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, o, q, g, z, r, h, d, A, C, s, D, k, l, E i
	var F, G, H, K, L, N, O, n, t, P, Q, R, S, T, e, U i
	var w, V, f, W, x, X i
	var Y, Z j
	_, _, _ = K, N, R
	y = m.G0
	c = y - 48
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = -4
	g = o + q
	*I(p.Add(a, v(u(l0))+8)) = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = z + q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(l0))+20)) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d != A {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+4))
	if g == C {
		goto b
	}
	s = l1 - h
	D = *I(p.Add(a, v(u(l0))+28))
	if D == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 4)))
	if d != 1 {
		goto e
	}
	switch k + -4 {
	case 0, 3:
		goto d
	default:
	}
e:
	if d != 2 {
		goto f
	}
	if k&-3 == 5 {
		goto d
	}
f:
	if d != 3 {
		goto c
	}
	if k&-2 != 6 {
		goto c
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_u(d<<4&496 | 11)
	l = Fn23534(m, c+16, h, s, c+8, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+28))
	Fn23637(m, F, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	N = Fn23542(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	n = *I(p.Add(a, v(u(l0))+32))
	if n == 0 {
		goto b
	}
	switch d + -3 {
	case 0, 3:
		goto h
	default:
	}
b:
	m.G0 = c + 48
	return
a:
	return
g:
	H = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn23542(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
h:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(t)
	*I(p.Add(a, v(u(c))+28)) = t
	*I(p.Add(a, v(u(c))+24)) = 15060140
	*I(p.Add(a, v(u(c))+20)) = s
	*I(p.Add(a, v(u(c))+16)) = h
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	Q = *I(p.Add(a, v(u(l0))+36))
	R = Fn23603(m, n, P, d, c+16, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto i
	}
	f = c + 16
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if W != 1 {
		goto j
	}
	x = 0
	*I(p.Add(a, v(u(f))+12)) = x
	*B(p.Add(a, v(u(f))+16)) = b(x)
	X = *I(p.Add(a, u(f)))
	Fn9058(m, X)
	a = m.M
	*J(p.Add(a, u(f))) = 0
j:
	goto b
i:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 16
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if U != 1 {
		goto k
	}
	w = 0
	*I(p.Add(a, v(u(e))+12)) = w
	*B(p.Add(a, v(u(e))+16)) = b(w)
	V = *I(p.Add(a, u(e)))
	Fn9058(m, V)
	a = m.M
	*J(p.Add(a, u(e))) = 0
k:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn37028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, o, q, g, z, r, h, d, A, C, s, D, k, l, E i
	var F, G, H, K, L, N, O, n, t, P, Q, R, S, T, e, U i
	var w, V, f, W, x, X i
	var Y, Z j
	_, _, _ = K, N, R
	y = m.G0
	c = y - 48
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = -4
	g = o + q
	*I(p.Add(a, v(u(l0))+8)) = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = z + q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(l0))+20)) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d != A {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+4))
	if g == C {
		goto b
	}
	s = l1 - h
	D = *I(p.Add(a, v(u(l0))+28))
	if D == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 4)))
	if d != 1 {
		goto e
	}
	switch k + -4 {
	case 0, 3:
		goto d
	default:
	}
e:
	if d != 2 {
		goto f
	}
	if k&-3 == 5 {
		goto d
	}
f:
	if d != 3 {
		goto c
	}
	if k&-2 != 6 {
		goto c
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_u(d<<4&496 | 11)
	l = Fn36716(m, c+16, h, s, c+8, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+28))
	Fn23630(m, F, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	N = Fn23553(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	n = *I(p.Add(a, v(u(l0))+32))
	if n == 0 {
		goto b
	}
	switch d + -3 {
	case 0, 3:
		goto h
	default:
	}
b:
	m.G0 = c + 48
	return
a:
	return
g:
	H = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn23553(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
h:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(t)
	*I(p.Add(a, v(u(c))+28)) = t
	*I(p.Add(a, v(u(c))+24)) = 15060140
	*I(p.Add(a, v(u(c))+20)) = s
	*I(p.Add(a, v(u(c))+16)) = h
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	Q = *I(p.Add(a, v(u(l0))+36))
	R = Fn23603(m, n, P, d, c+16, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto i
	}
	f = c + 16
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if W != 1 {
		goto j
	}
	x = 0
	*I(p.Add(a, v(u(f))+12)) = x
	*B(p.Add(a, v(u(f))+16)) = b(x)
	X = *I(p.Add(a, u(f)))
	Fn9058(m, X)
	a = m.M
	*J(p.Add(a, u(f))) = 0
j:
	goto b
i:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 16
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if U != 1 {
		goto k
	}
	w = 0
	*I(p.Add(a, v(u(e))+12)) = w
	*B(p.Add(a, v(u(e))+16)) = b(w)
	V = *I(p.Add(a, u(e)))
	Fn9058(m, V)
	a = m.M
	*J(p.Add(a, u(e))) = 0
k:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn38089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, c, d, h, Y, s, t, w, x, y, o, z, A, Z, e, C i
	var aa, ab, ac, f, D, E, F, G, ad, ae, af, g, ag, ah, ai, aj i
	var ak, k, H, al, q, K, l, L, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, N, ax, ay, az, aA, aB, O, n, P, Q, r, R, S i
	var T, U, V i
	var aC, aD, W, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	X = m.G0
	c = X - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aD
	d = l2 + 56
	h = 0
e:
	if h == 8 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+h)), 0, 4)))
	switch Y + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if h != 0 {
		goto i
	}
	y = 40
j:
	o = l3 + y
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aK
	z = 16
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = aL
	A = 8
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(o+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aM
b:
	d = d + 64
	h = h + 4
	goto e
k:
	Z = Fn29563(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ac = Fn35441(m, l5)
	a = m.M
	f = Fn29558(m, aa, ab, ac)
	a = m.M
	if e != 0-f {
		goto l
	}
	D = l2 + 32
	E = -1
	F = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f == E)<<(uint(F)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f != E)<<(uint(F)%32))), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	w = 8
	U = 16
	x = c + U
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+w)
	a = m.M
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = aH
	aI = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8))) = aI
	aJ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aJ
	goto b
h:
	s = 8
	V = 16
	t = c + V
	W = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = W
	Fn29578(m, c+s)
	a = m.M
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8))) = aE
	aF = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = aF
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aG
	goto b
i:
	y = 64
	goto j
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	af = Fn35441(m, l5)
	a = m.M
	g = Fn29558(m, ad, ae, af)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ai = Fn35441(m, l5)
	a = m.M
	aj = *I(p.Add(a, v(u(l5))+4))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	k = Fn29558(m, ah, ai, ak)
	a = m.M
	if f&e != -1 {
		goto m
	}
	if g == 1 {
		H = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = H
		*I(p.Add(a, v(u(l2))+32)) = H
		al = 1
		*B(p.Add(a, v(u(l2))+20)) = b(al)
		return
	}
m:
	if e != 1 {
		goto a
	}
	if f != 1 {
		goto a
	}
	if g != -1 {
		goto a
	}
	q = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = q
	*B(p.Add(a, v(u(l2))+20)) = b(q)
	if k == -1 {
		goto n
	}
	K = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = K
	return
a:
	if e != f {
		goto c
	}
	if e != g {
		goto c
	}
	l = base.B2i32(g == 1) ^ base.B2i32(k == 0)
	if base.B2i32(Z == 2)|base.B2i32(k*e != -1) != 0 {
		n = l
		goto d
	}
	L = *I(p.Add(a, v(u(l5))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ao = *I(p.Add(a, v(u(l5))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn29558(m, am, an, ap)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn35440(m, l5)
	a = m.M
	au = *I(p.Add(a, v(u(l5))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn29558(m, as, at, av)
	a = m.M
	if aq*aw != 1 {
		n = l
		goto d
	}
	N = *I(p.Add(a, v(u(l5))+8))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	az = *I(p.Add(a, v(u(l5))+4))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = Fn29558(m, ax, ay, aA)
	a = m.M
	if aB*k == -1 {
		goto p
	}
	O = l
q:
	n = O
d:
	P = l2 + 32
	Q = 6
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+n<<(uint(Q)%32))), 0, 4))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+(n^r)<<(uint(Q)%32))), 0, 4))) = 2
	return
n:
	K = q
	goto o
c:
	if f != 0 {
		goto r
	}
	if e != g {
		goto s
	}
	R = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = R
	*I(p.Add(a, v(u(l2))+32)) = R
	return
p:
	O = l ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	S = 1
	if g == S {
		goto t
	}
	T = S
u:
	*I(p.Add(a, v(u(l2))+32)) = T
	return
t:
	T = 2
	goto u
}
func Fn38100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, c, q, r, P, s, Q, R, S, T, f, t, U i
	var V, W, w, x, e, X, y, z, A, C, Y, Z, aa, ab, ac, g i
	var ad, ae, af, ag, ah, h i
	var ai, aj, ak, al, am, an, ao, ap j
	var E, aq, F, G, ar, H, as, at, K, L, au, N, av, O d
	_ = X
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	l = l3 + k<<4
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aj
	n = 72
	o = 56
	c = l3 + k*o
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ap
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = Fn29563(m, l0)
	a = m.M
	P = base.B2i32(r == 2)
	if r == 2 {
		f = 0
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		S = Fn35440(m, l5)
		a = m.M
		T = Fn29558(m, Q, R, S)
		a = m.M
		f = T
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	W = Fn35441(m, l5)
	a = m.M
	w = Fn29558(m, U, V, W)
	a = m.M
	if q == 1 {
		x = f
	} else {
		x = w
	}
	e = x * q
	X = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = C
	if P|base.B2i32(f != 0) != 0 {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = ac
	} else {
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if Y != 0 {
		} else {
			Z = *I(p.Add(a, v(u(l0))+12))
			Fn29650(m, l0, Z, l0+16)
			a = m.M
			aa = 1
			*B(p.Add(a, v(u(l0))+32)) = b(aa)
		}
		ab = *I(p.Add(a, v(u(l0))+16))
		g = ab
	}
	E = *D(p.Add(a, u(l2)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	F = base.F64_sub(E, aq)
	G = *D(p.Add(a, v(u(l2))+8))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	H = base.F64_sub(G, ar)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		h = ah
		K = E
		L = G
	} else {
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ad != 0 {
		} else {
			ae = *I(p.Add(a, v(u(l1))+12))
			Fn35446(m, l1, ae, l1+16)
			a = m.M
			af = 1
			*B(p.Add(a, v(u(l1))+32)) = b(af)
		}
		ag = *I(p.Add(a, v(u(l1))+16))
		as = *D(p.Add(a, v(u(l2))+8))
		at = *D(p.Add(a, u(l2)))
		h = ag + -24
		K = at
		L = as
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	N = base.F64_sub(K, au)
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	O = base.F64_sub(L, av)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn38398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, c, d, h, Y, s, t, w, x, y, o, z, A, Z, e, C i
	var aa, ab, ac, f, D, E, F, G, ad, ae, af, g, ag, ah, ai, aj i
	var ak, k, H, al, q, K, l, L, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, N, ax, ay, az, aA, aB, O, n, P, Q, r, R, S i
	var T, U, V i
	var aC, aD, W, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	X = m.G0
	c = X - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aD
	d = l2 + 56
	h = 0
e:
	if h == 8 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+h)), 0, 4)))
	switch Y + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if h != 0 {
		goto i
	}
	y = 40
j:
	o = l3 + y
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aK
	z = 16
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = aL
	A = 8
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(o+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aM
b:
	d = d + 64
	h = h + 4
	goto e
k:
	Z = Fn30044(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ac = Fn35834(m, l5)
	a = m.M
	f = Fn30039(m, l5, aa, ab, ac)
	a = m.M
	if e != 0-f {
		goto l
	}
	D = l2 + 32
	E = -1
	F = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f == E)<<(uint(F)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f != E)<<(uint(F)%32))), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	w = 8
	U = 16
	x = c + U
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+w)
	a = m.M
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = aH
	aI = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8))) = aI
	aJ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aJ
	goto b
h:
	s = 8
	V = 16
	t = c + V
	W = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = W
	Fn29578(m, c+s)
	a = m.M
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8))) = aE
	aF = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = aF
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aG
	goto b
i:
	y = 64
	goto j
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	af = Fn35834(m, l5)
	a = m.M
	g = Fn30039(m, l5, ad, ae, af)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ai = Fn35834(m, l5)
	a = m.M
	aj = *I(p.Add(a, v(u(l5))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	k = Fn30039(m, l5, ah, ai, ak)
	a = m.M
	if f&e != -1 {
		goto m
	}
	if g == 1 {
		H = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = H
		*I(p.Add(a, v(u(l2))+32)) = H
		al = 1
		*B(p.Add(a, v(u(l2))+20)) = b(al)
		return
	}
m:
	if e != 1 {
		goto a
	}
	if f != 1 {
		goto a
	}
	if g != -1 {
		goto a
	}
	q = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = q
	*B(p.Add(a, v(u(l2))+20)) = b(q)
	if k == -1 {
		goto n
	}
	K = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = K
	return
a:
	if e != f {
		goto c
	}
	if e != g {
		goto c
	}
	l = base.B2i32(g == 1) ^ base.B2i32(k == 0)
	if base.B2i32(Z == 2)|base.B2i32(k*e != -1) != 0 {
		n = l
		goto d
	}
	L = *I(p.Add(a, v(u(l5))+16))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ao = *I(p.Add(a, v(u(l5))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn30039(m, l5, am, an, ap)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+16))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn35833(m, l5)
	a = m.M
	au = *I(p.Add(a, v(u(l5))+20))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn30039(m, l5, as, at, av)
	a = m.M
	if aq*aw != 1 {
		n = l
		goto d
	}
	N = *I(p.Add(a, v(u(l5))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	az = *I(p.Add(a, v(u(l5))+16))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = Fn30039(m, l5, ax, ay, aA)
	a = m.M
	if aB*k == -1 {
		goto p
	}
	O = l
q:
	n = O
d:
	P = l2 + 32
	Q = 6
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+n<<(uint(Q)%32))), 0, 4))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+(n^r)<<(uint(Q)%32))), 0, 4))) = 2
	return
n:
	K = q
	goto o
c:
	if f != 0 {
		goto r
	}
	if e != g {
		goto s
	}
	R = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = R
	*I(p.Add(a, v(u(l2))+32)) = R
	return
p:
	O = l ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	S = 1
	if g == S {
		goto t
	}
	T = S
u:
	*I(p.Add(a, v(u(l2))+32)) = T
	return
t:
	T = 2
	goto u
}
func Fn38408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, c, q, r, P, s, Q, R, S, T, f, t, U i
	var V, W, w, x, e, X, y, z, A, C, Y, Z, aa, ab, ac, g i
	var ad, ae, af, ag, ah, h i
	var ai, aj, ak, al, am, an, ao, ap j
	var E, aq, F, G, ar, H, as, at, K, L, au, N, av, O d
	_ = X
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	l = l3 + k<<4
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aj
	n = 72
	o = 56
	c = l3 + k*o
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ap
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = Fn30044(m, l0)
	a = m.M
	P = base.B2i32(r == 2)
	if r == 2 {
		f = 0
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		S = Fn35833(m, l5)
		a = m.M
		T = Fn30039(m, l5, Q, R, S)
		a = m.M
		f = T
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	W = Fn35834(m, l5)
	a = m.M
	w = Fn30039(m, l5, U, V, W)
	a = m.M
	if q == 1 {
		x = f
	} else {
		x = w
	}
	e = x * q
	X = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = C
	if P|base.B2i32(f != 0) != 0 {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = ac
	} else {
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if Y != 0 {
		} else {
			Z = *I(p.Add(a, v(u(l0))+12))
			Fn30111(m, l0, Z, l0+16)
			a = m.M
			aa = 1
			*B(p.Add(a, v(u(l0))+32)) = b(aa)
		}
		ab = *I(p.Add(a, v(u(l0))+16))
		g = ab
	}
	E = *D(p.Add(a, u(l2)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	F = base.F64_sub(E, aq)
	G = *D(p.Add(a, v(u(l2))+8))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	H = base.F64_sub(G, ar)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		h = ah
		K = E
		L = G
	} else {
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ad != 0 {
		} else {
			ae = *I(p.Add(a, v(u(l1))+12))
			Fn30269(m, l1, ae, l1+16)
			a = m.M
			af = 1
			*B(p.Add(a, v(u(l1))+32)) = b(af)
		}
		ag = *I(p.Add(a, v(u(l1))+16))
		as = *D(p.Add(a, v(u(l2))+8))
		at = *D(p.Add(a, u(l2)))
		h = ag + -24
		K = at
		L = as
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	N = base.F64_sub(K, au)
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	O = base.F64_sub(L, av)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn38686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, c, d, h, Y, s, t, w, x, y, o, z, A, Z, e, C i
	var aa, ab, ac, f, D, E, F, G, ad, ae, af, g, ag, ah, ai, aj i
	var ak, k, H, al, q, K, l, L, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, N, ax, ay, az, aA, aB, O, n, P, Q, r, R, S i
	var T, U, V i
	var aC, aD, W, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	X = m.G0
	c = X - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aD
	d = l2 + 56
	h = 0
e:
	if h == 8 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+h)), 0, 4)))
	switch Y + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if h != 0 {
		goto i
	}
	y = 40
j:
	o = l3 + y
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aK
	z = 16
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = aL
	A = 8
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(o+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aM
b:
	d = d + 64
	h = h + 4
	goto e
k:
	Z = Fn29563(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ac = Fn35441(m, l5)
	a = m.M
	f = Fn29558(m, aa, ab, ac)
	a = m.M
	if e != 0-f {
		goto l
	}
	D = l2 + 32
	E = -1
	F = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f == E)<<(uint(F)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f != E)<<(uint(F)%32))), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	w = 8
	U = 16
	x = c + U
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+w)
	a = m.M
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = aH
	aI = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8))) = aI
	aJ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aJ
	goto b
h:
	s = 8
	V = 16
	t = c + V
	W = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = W
	Fn29578(m, c+s)
	a = m.M
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8))) = aE
	aF = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = aF
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aG
	goto b
i:
	y = 64
	goto j
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	af = Fn35441(m, l5)
	a = m.M
	g = Fn29558(m, ad, ae, af)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ai = Fn35441(m, l5)
	a = m.M
	aj = *I(p.Add(a, v(u(l5))+4))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	k = Fn29558(m, ah, ai, ak)
	a = m.M
	if f&e != -1 {
		goto m
	}
	if g == 1 {
		H = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = H
		*I(p.Add(a, v(u(l2))+32)) = H
		al = 1
		*B(p.Add(a, v(u(l2))+20)) = b(al)
		return
	}
m:
	if e != 1 {
		goto a
	}
	if f != 1 {
		goto a
	}
	if g != -1 {
		goto a
	}
	q = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = q
	*B(p.Add(a, v(u(l2))+20)) = b(q)
	if k == -1 {
		goto n
	}
	K = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = K
	return
a:
	if e != f {
		goto c
	}
	if e != g {
		goto c
	}
	l = base.B2i32(g == 1) ^ base.B2i32(k == 0)
	if base.B2i32(Z == 2)|base.B2i32(k*e != -1) != 0 {
		n = l
		goto d
	}
	L = *I(p.Add(a, v(u(l5))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ao = *I(p.Add(a, v(u(l5))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn29558(m, am, an, ap)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn35440(m, l5)
	a = m.M
	au = *I(p.Add(a, v(u(l5))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn29558(m, as, at, av)
	a = m.M
	if aq*aw != 1 {
		n = l
		goto d
	}
	N = *I(p.Add(a, v(u(l5))+8))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	az = *I(p.Add(a, v(u(l5))+4))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = Fn29558(m, ax, ay, aA)
	a = m.M
	if aB*k == -1 {
		goto p
	}
	O = l
q:
	n = O
d:
	P = l2 + 32
	Q = 6
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+n<<(uint(Q)%32))), 0, 4))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+(n^r)<<(uint(Q)%32))), 0, 4))) = 2
	return
n:
	K = q
	goto o
c:
	if f != 0 {
		goto r
	}
	if e != g {
		goto s
	}
	R = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = R
	*I(p.Add(a, v(u(l2))+32)) = R
	return
p:
	O = l ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	S = 1
	if g == S {
		goto t
	}
	T = S
u:
	*I(p.Add(a, v(u(l2))+32)) = T
	return
t:
	T = 2
	goto u
}
func Fn38695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, c, q, r, P, s, Q, R, S, T, f, t, U i
	var V, W, w, x, e, X, y, z, A, C, Y, Z, aa, ab, ac, g i
	var ad, ae, af, ag, ah, h i
	var ai, aj, ak, al, am, an, ao, ap j
	var E, aq, F, G, ar, H, as, at, K, L, au, N, av, O d
	_ = X
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	l = l3 + k<<4
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aj
	n = 72
	o = 56
	c = l3 + k*o
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ap
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = Fn29563(m, l0)
	a = m.M
	P = base.B2i32(r == 2)
	if r == 2 {
		f = 0
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		S = Fn35440(m, l5)
		a = m.M
		T = Fn29558(m, Q, R, S)
		a = m.M
		f = T
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	W = Fn35441(m, l5)
	a = m.M
	w = Fn29558(m, U, V, W)
	a = m.M
	if q == 1 {
		x = f
	} else {
		x = w
	}
	e = x * q
	X = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = C
	if P|base.B2i32(f != 0) != 0 {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = ac
	} else {
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if Y != 0 {
		} else {
			Z = *I(p.Add(a, v(u(l0))+12))
			Fn29650(m, l0, Z, l0+16)
			a = m.M
			aa = 1
			*B(p.Add(a, v(u(l0))+32)) = b(aa)
		}
		ab = *I(p.Add(a, v(u(l0))+16))
		g = ab
	}
	E = *D(p.Add(a, u(l2)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	F = base.F64_sub(E, aq)
	G = *D(p.Add(a, v(u(l2))+8))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	H = base.F64_sub(G, ar)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		h = ah
		K = E
		L = G
	} else {
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ad != 0 {
		} else {
			ae = *I(p.Add(a, v(u(l1))+12))
			Fn35446(m, l1, ae, l1+16)
			a = m.M
			af = 1
			*B(p.Add(a, v(u(l1))+32)) = b(af)
		}
		ag = *I(p.Add(a, v(u(l1))+16))
		as = *D(p.Add(a, v(u(l2))+8))
		at = *D(p.Add(a, u(l2)))
		h = ag + -24
		K = at
		L = as
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	N = base.F64_sub(K, au)
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	O = base.F64_sub(L, av)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn38929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, c, d, h, Y, s, t, w, x, y, o, z, A, Z, e, C i
	var aa, ab, ac, f, D, E, F, G, ad, ae, af, g, ag, ah, ai, aj i
	var ak, k, H, al, q, K, l, L, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, N, ax, ay, az, aA, aB, O, n, P, Q, r, R, S i
	var T, U, V i
	var aC, aD, W, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	X = m.G0
	c = X - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aD
	d = l2 + 56
	h = 0
e:
	if h == 8 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+h)), 0, 4)))
	switch Y + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if h != 0 {
		goto i
	}
	y = 40
j:
	o = l3 + y
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aK
	z = 16
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = aL
	A = 8
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(o+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aM
b:
	d = d + 64
	h = h + 4
	goto e
k:
	Z = Fn30044(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ac = Fn35834(m, l5)
	a = m.M
	f = Fn30039(m, l5, aa, ab, ac)
	a = m.M
	if e != 0-f {
		goto l
	}
	D = l2 + 32
	E = -1
	F = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f == E)<<(uint(F)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(D+base.B2i32(f != E)<<(uint(F)%32))), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	w = 8
	U = 16
	x = c + U
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+w)
	a = m.M
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = aH
	aI = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8))) = aI
	aJ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aJ
	goto b
h:
	s = 8
	V = 16
	t = c + V
	W = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = W
	Fn29578(m, c+s)
	a = m.M
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8))) = aE
	aF = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = aF
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aG
	goto b
i:
	y = 64
	goto j
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	af = Fn35834(m, l5)
	a = m.M
	g = Fn30039(m, l5, ad, ae, af)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ai = Fn35834(m, l5)
	a = m.M
	aj = *I(p.Add(a, v(u(l5))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	k = Fn30039(m, l5, ah, ai, ak)
	a = m.M
	if f&e != -1 {
		goto m
	}
	if g == 1 {
		H = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = H
		*I(p.Add(a, v(u(l2))+32)) = H
		al = 1
		*B(p.Add(a, v(u(l2))+20)) = b(al)
		return
	}
m:
	if e != 1 {
		goto a
	}
	if f != 1 {
		goto a
	}
	if g != -1 {
		goto a
	}
	q = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = q
	*B(p.Add(a, v(u(l2))+20)) = b(q)
	if k == -1 {
		goto n
	}
	K = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = K
	return
a:
	if e != f {
		goto c
	}
	if e != g {
		goto c
	}
	l = base.B2i32(g == 1) ^ base.B2i32(k == 0)
	if base.B2i32(Z == 2)|base.B2i32(k*e != -1) != 0 {
		n = l
		goto d
	}
	L = *I(p.Add(a, v(u(l5))+16))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ao = *I(p.Add(a, v(u(l5))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn30039(m, l5, am, an, ap)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+16))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn35833(m, l5)
	a = m.M
	au = *I(p.Add(a, v(u(l5))+20))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn30039(m, l5, as, at, av)
	a = m.M
	if aq*aw != 1 {
		n = l
		goto d
	}
	N = *I(p.Add(a, v(u(l5))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	az = *I(p.Add(a, v(u(l5))+16))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = Fn30039(m, l5, ax, ay, aA)
	a = m.M
	if aB*k == -1 {
		goto p
	}
	O = l
q:
	n = O
d:
	P = l2 + 32
	Q = 6
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+n<<(uint(Q)%32))), 0, 4))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+(n^r)<<(uint(Q)%32))), 0, 4))) = 2
	return
n:
	K = q
	goto o
c:
	if f != 0 {
		goto r
	}
	if e != g {
		goto s
	}
	R = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = R
	*I(p.Add(a, v(u(l2))+32)) = R
	return
p:
	O = l ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	S = 1
	if g == S {
		goto t
	}
	T = S
u:
	*I(p.Add(a, v(u(l2))+32)) = T
	return
t:
	T = 2
	goto u
}
func Fn38938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, c, q, r, P, s, Q, R, S, T, f, t, U i
	var V, W, w, x, e, X, y, z, A, C, Y, Z, aa, ab, ac, g i
	var ad, ae, af, ag, ah, h i
	var ai, aj, ak, al, am, an, ao, ap j
	var E, aq, F, G, ar, H, as, at, K, L, au, N, av, O d
	_ = X
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 5
	l = l3 + k<<4
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aj
	n = 72
	o = 56
	c = l3 + k*o
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ap
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	r = Fn30044(m, l0)
	a = m.M
	P = base.B2i32(r == 2)
	if r == 2 {
		f = 0
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		S = Fn35833(m, l5)
		a = m.M
		T = Fn30039(m, l5, Q, R, S)
		a = m.M
		f = T
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	W = Fn35834(m, l5)
	a = m.M
	w = Fn30039(m, l5, U, V, W)
	a = m.M
	if q == 1 {
		x = f
	} else {
		x = w
	}
	e = x * q
	X = base.B2i32(e == 1)
	if e == 1 {
		y = 2
	} else {
		y = 1
	}
	if e != 0 {
		z = y
	} else {
		z = 4
	}
	*I(p.Add(a, v(u(l2))+96)) = z
	if e == 1 {
		A = 1
	} else {
		A = 2
	}
	if e != 0 {
		C = A
	} else {
		C = 4
	}
	*I(p.Add(a, v(u(l2))+32)) = C
	if P|base.B2i32(f != 0) != 0 {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = ac
	} else {
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if Y != 0 {
		} else {
			Z = *I(p.Add(a, v(u(l0))+12))
			Fn30111(m, l0, Z, l0+16)
			a = m.M
			aa = 1
			*B(p.Add(a, v(u(l0))+32)) = b(aa)
		}
		ab = *I(p.Add(a, v(u(l0))+16))
		g = ab
	}
	E = *D(p.Add(a, u(l2)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	F = base.F64_sub(E, aq)
	G = *D(p.Add(a, v(u(l2))+8))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	H = base.F64_sub(G, ar)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(H, H))
	if w != 0 {
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		h = ah
		K = E
		L = G
	} else {
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ad != 0 {
		} else {
			ae = *I(p.Add(a, v(u(l1))+12))
			Fn30269(m, l1, ae, l1+16)
			a = m.M
			af = 1
			*B(p.Add(a, v(u(l1))+32)) = b(af)
		}
		ag = *I(p.Add(a, v(u(l1))+16))
		as = *D(p.Add(a, v(u(l2))+8))
		at = *D(p.Add(a, u(l2)))
		h = ag + -24
		K = at
		L = as
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	N = base.F64_sub(K, au)
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	O = base.F64_sub(L, av)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(N, N), base.F64_mul(O, O))
	return
}
func Fn41033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, F, d, j, G, H, K, L, N, O, P, k, r, Q i
	var l, R, S, s, n, e, T, U, t, w, V, h, c, f, W, X i
	var x, y, Y, o, Z, aa, ab, ac, ad, ae, z, q, g, af, ag, A i
	var B, ah, C i
	D = m.G0
	b = D - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, v(u(l1))+4))
	d = F
	j = 0
h:
	if d != E {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4)))
		K = base.I32_div_s(G-H, i(24))
		d = d + 44
		j = K + j
		goto h
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = O + j
	if k == 0 {
		goto b
	}
	r = Fn9012(m, k<<3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	l = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(b))+4)) = l
	R = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(b))) = R
	S = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, u(b)))
	n = s
	e = s
i:
	if e == S {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4)))
	if T-U != -24 {
		goto j
	}
	t = 44
	w = e + t
	*I(p.Add(a, u(b))) = w
	n = n + t
	e = w
	goto i
b:
	m.G0 = b + 16
	return l0
a:
	return 0
k:
	V = *I(p.Add(a, u(b)))
	h = r
	c = V
l:
	f = *I(p.Add(a, v(u(b))+12))
	if c != l {
		goto m
	}
	W = *I(p.Add(a, v(u(b))+4))
	if l == W {
		goto d
	}
	if f == 0 {
		goto d
	}
	X = *I(p.Add(a, v(u(b))+8))
	y = X
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	o = Y + f*24 + -24
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4))) = aa
	*I(p.Add(a, v(u(b))+12)) = f + 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	ac = *I(p.Add(a, v(u(c))+28))
	ad = base.I32_div_s(ab-ac, i(24))
	if f != ad {
		C = c
		goto e
	}
	*I(p.Add(a, u(b))) = c + 44
	ae = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, u(b)))
	q = z
	g = z
p:
	if g == ae {
		goto f
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 4)))
	if af-ag != -24 {
		goto g
	}
	A = 44
	B = g + A
	*I(p.Add(a, u(b))) = B
	q = q + A
	g = B
	goto p
c:
	goto k
j:
	*I(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+8)) = n
	goto c
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = r
	Fn9058(m, 0)
	a = m.M
	goto b
m:
	x = *I(p.Add(a, v(u(b))+8))
	if f != 0 {
		y = x
		goto n
	}
	o = x + 4
	goto o
e:
	h = h + 8
	c = C
	goto l
q:
	ah = *I(p.Add(a, u(b)))
	C = ah
	goto e
f:
	goto q
g:
	*I(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+8)) = q
	goto f
	goto g
}
func Fn41117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, F, d, j, G, H, K, L, N, O, P, k, r, Q i
	var l, R, S, s, n, e, T, U, t, w, V, h, c, f, W, X i
	var x, y, Y, o, Z, aa, ab, ac, ad, ae, z, q, g, af, ag, A i
	var B, ah, C i
	D = m.G0
	b = D - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, v(u(l1))+4))
	d = F
	j = 0
h:
	if d != E {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4)))
		K = base.I32_div_s(G-H, i(24))
		d = d + 44
		j = K + j
		goto h
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = O + j
	if k == 0 {
		goto b
	}
	r = Fn9012(m, k<<3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	l = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(b))+4)) = l
	R = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(b))) = R
	S = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, u(b)))
	n = s
	e = s
i:
	if e == S {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4)))
	if T-U != -24 {
		goto j
	}
	t = 44
	w = e + t
	*I(p.Add(a, u(b))) = w
	n = n + t
	e = w
	goto i
b:
	m.G0 = b + 16
	return l0
a:
	return 0
k:
	V = *I(p.Add(a, u(b)))
	h = r
	c = V
l:
	f = *I(p.Add(a, v(u(b))+12))
	if c != l {
		goto m
	}
	W = *I(p.Add(a, v(u(b))+4))
	if l == W {
		goto d
	}
	if f == 0 {
		goto d
	}
	X = *I(p.Add(a, v(u(b))+8))
	y = X
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	o = Y + f*24 + -24
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4))) = aa
	*I(p.Add(a, v(u(b))+12)) = f + 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	ac = *I(p.Add(a, v(u(c))+28))
	ad = base.I32_div_s(ab-ac, i(24))
	if f != ad {
		C = c
		goto e
	}
	*I(p.Add(a, u(b))) = c + 44
	ae = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, u(b)))
	q = z
	g = z
p:
	if g == ae {
		goto f
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 4)))
	if af-ag != -24 {
		goto g
	}
	A = 44
	B = g + A
	*I(p.Add(a, u(b))) = B
	q = q + A
	g = B
	goto p
c:
	goto k
j:
	*I(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+8)) = n
	goto c
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = r
	Fn9058(m, 0)
	a = m.M
	goto b
m:
	x = *I(p.Add(a, v(u(b))+8))
	if f != 0 {
		y = x
		goto n
	}
	o = x + 4
	goto o
e:
	h = h + 8
	c = C
	goto l
q:
	ah = *I(p.Add(a, u(b)))
	C = ah
	goto e
f:
	goto q
g:
	*I(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+8)) = q
	goto f
	goto g
}
func Fn41378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, k, l, n, d, o, q, E, f, F, G, H, K, L, N, O i
	var r, P, Q, R, S, c, b, s, t, T, U, V, g, W, X, Y i
	var Z, aa, e, ab, w, x, y, ac, z, A, ad, C, D i
	var ae, af, ag, ah, ai, aj, ak, al j
	_, _, _ = ab, ac, ad
	h = Fn29606(m, l2+80, l2+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 6
	k = 16
	l = 24
	n = l2 + h*l
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = af
	d = l2 + h*56
	o = 72
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8))) = al
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 97, 1))))
	if E != 1 {
		goto c
	}
	f = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, v(u(q))+76))
	if G <= F+1 {
		c = f
		b = f
		s = f
		goto d
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	L = Fn41387(m, l3)
	a = m.M
	N = Fn41386(m, l3)
	a = m.M
	O = Fn30039(m, l3, K, L, N)
	a = m.M
	r = *I(p.Add(a, v(u(l3))+16))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	R = Fn41386(m, l3)
	a = m.M
	S = Fn30039(m, l3, P, Q, R)
	a = m.M
	c = S
	b = O
	s = 1
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	V = Fn41387(m, l3)
	a = m.M
	g = Fn30039(m, l3, T, U, V)
	a = m.M
	if s == 0 {
		goto a
	}
	if c != g {
		goto a
	}
	W = *I(p.Add(a, v(u(l3))+16))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Y = Fn41386(m, l3)
	a = m.M
	Z = Fn41387(m, l3)
	a = m.M
	aa = Fn30039(m, l3, X, Y, Z)
	a = m.M
	if aa*b != -1 {
		goto a
	}
	e = 1
	ab = base.B2i32(b == e)
	if b == e {
		goto e
	}
	w = e
f:
	*I(p.Add(a, v(u(l1))+104)) = w
	if b == e {
		goto g
	}
	x = 2
h:
	*I(p.Add(a, v(u(l1))+40)) = x
	return
a:
	if b != 0 {
		goto b
	}
	if c != g {
		goto b
	}
	y = 4
	*I(p.Add(a, v(u(l1))+104)) = y
	*I(p.Add(a, v(u(l1))+40)) = y
	return
e:
	w = 2
	goto f
g:
	x = 1
	goto h
b:
	if g*c == -1 {
		goto i
	}
	ac = base.B2i32(b == -1)
	if b == -1 {
		goto j
	}
	z = 2
k:
	*I(p.Add(a, v(u(l1))+104)) = z
	if b == -1 {
		goto l
	}
	A = 1
m:
	*I(p.Add(a, v(u(l1))+40)) = A
	return
i:
	ad = base.B2i32(c == -1)
	if c == -1 {
		goto n
	}
	C = 2
o:
	*I(p.Add(a, v(u(l1))+104)) = C
	if c == -1 {
		goto p
	}
	D = 1
q:
	*I(p.Add(a, v(u(l1))+40)) = D
	return
j:
	z = 1
	goto k
l:
	A = 2
	goto m
n:
	C = 1
	goto o
p:
	D = 2
	goto q
}
func Fn42253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, g, av, aw, y, V, ax, ay, z, W, az, aA, A, X, aB, aC i
	var C, Y, aD, K, aE, aF, aG, aH, aI, Z, ak, al, L, E, N, aJ i
	var F, aa, aK, l, G, am i
	var ab, O, aL, o, aM, aN, aO, aP, q, aQ, r, aR, aS, aT, aU, P d
	var aV, s, aW, aX, aY, aZ, t, a0, w, a1, a2, a3, a4, Q, R, S d
	var ac, ad, a5, an, ae, f, x, a6, a7, a8, H, a9, af, b, ba, T d
	var U, bb, bc, bd, be, n, h, k, c, ag, e, ao, ap, bf, bg, aq d
	var ar, ah, ai d
	var bh, as, aj, at j
	_, _ = aH, aI
	au = m.G0
	g = au - 32
	m.G0 = g
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	O = base.F64_add(ab, d(-1))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 1))))
	if av != 1 {
		goto l
	}
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	o = base.F64_div(aL, O)
	aw = m.G0
	y = aw - 16
	m.G0 = y
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto m
	}
	if u(V) < 1044381696 {
		q = o
		goto d
	}
	aM = Fn11988(m, o, d(0), 0)
	a = m.M
	q = aM
d:
	m.G0 = y + 16
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	r = base.F64_div(aQ, O)
	ay = m.G0
	z = ay - 16
	m.G0 = z
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto n
	}
	if u(W) < 1044381696 {
		P = r
		goto e
	}
	aR = Fn11988(m, r, d(0), 0)
	a = m.M
	P = aR
e:
	m.G0 = z + 16
	R = q
	S = base.F64_mul(P, base.F64_sqrt(base.F64_add(base.F64_mul(q, q), d(1))))
o:
	ac = base.F64_mul(ab, d(-2))
	ad = base.F64_add(base.F64_add(base.F64_mul(S, S), base.F64_mul(R, R)), d(1))
	a5 = *D(p.Add(a, v(u(l0))+344))
	an = base.F64_add(base.F64_mul(ac, ac), base.F64_mul(base.F64_mul(ad, d(-4)), a5))
	if base.F64_lt(an, d(0)) == 0 {
		goto p
	}
	K = Fn41819(m, g+16, -20)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 412316860631
	*I(p.Add(a, v(u(g))+4)) = 577760
	*I(p.Add(a, u(g))) = 243026
	Fn41820(m, K, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	s = base.F64_div(aV, O)
	aA = m.G0
	A = aA - 16
	m.G0 = A
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto r
	}
	if u(X) < 1044381696 {
		t = s
		goto f
	}
	aW = Fn11988(m, s, d(0), 0)
	a = m.M
	t = aW
f:
	m.G0 = A + 16
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	w = base.F64_div(a0, O)
	aC = m.G0
	C = aC - 16
	m.G0 = C
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto s
	}
	if u(Y) < 1044381696 {
		Q = w
		goto g
	}
	a1 = Fn11988(m, w, d(0), 0)
	a = m.M
	Q = a1
g:
	m.G0 = C + 16
	R = base.F64_mul(Q, base.F64_sqrt(base.F64_add(base.F64_mul(t, t), d(1))))
	S = t
	goto o
m:
	if !(u(V) < 2146435072) {
		q = base.F64_sub(o, o)
		goto d
	}
	ax = Fn11984(m, o, y)
	a = m.M
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	aP = Fn11988(m, aN, aO, ax&1)
	a = m.M
	q = aP
	goto d
n:
	if !(u(W) < 2146435072) {
		P = base.F64_sub(r, r)
		goto e
	}
	az = Fn11984(m, r, z)
	a = m.M
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	aU = Fn11988(m, aS, aT, az&1)
	a = m.M
	P = aU
	goto e
r:
	if !(u(X) < 2146435072) {
		t = base.F64_sub(s, s)
		goto f
	}
	aB = Fn11984(m, s, A)
	a = m.M
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	aZ = Fn11988(m, aX, aY, aB&1)
	a = m.M
	t = aZ
	goto f
s:
	if !(u(Y) < 2146435072) {
		Q = base.F64_sub(w, w)
		goto g
	}
	aD = Fn11984(m, w, C)
	a = m.M
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	a4 = Fn11988(m, a2, a3, aD&1)
	a = m.M
	Q = a4
	goto g
p:
	ae = base.F64_div(base.F64_sub(base.F64_neg(ac), base.F64_sqrt(an)), base.F64_add(ad, ad))
	f = base.F64_mul(S, ae)
	x = base.F64_sub(ab, ae)
	if base.F64_eq(x, x)&base.F64_eq(f, f) != 0 {
		goto t
	}
	b = base.F64_add(f, x)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = b
	aJ = m.G0
	F = aJ - 16
	m.G0 = F
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto u
	}
	if u(aa) < 1044816030 {
		n = d(1)
		goto b
	}
	ba = Fn11982(m, b, d(0))
	a = m.M
	n = ba
b:
	m.G0 = F + 16
	h = base.F64_div(base.F64_mul(base.F64_mul(R, ae), n), x)
	at = base.I64_reinterpret_f64(h)
	l = base.I32_wrap_i64(j(v(at)>>32)) & 2147483647
	if u(l) < 1141899264 {
		goto v
	}
	if base.F64_ne(h, h) != 0 {
		ah = h
		goto h
	}
	ai = base.F64_copysign(d(1.5707963267948966), h)
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ai
	m.G0 = g + 32
	return
i:
	return
q:
	aG = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 10891920
	aH = Fn8971(m, K+8)
	a = m.M
	aI = Fn8959(m, K)
	a = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto i
t:
	as = base.I64_reinterpret_f64(x)
	Z = base.I32_wrap_i64(j(v(as) >> 32))
	ak = base.I32_wrap_i64(as)
	if Z+-1072693248|ak == 0 {
		a6 = Fn11980(m, f)
		a = m.M
		b = a6
		goto a
	}
	al = i(u(Z)>>30) & 2
	aj = base.I64_reinterpret_f64(f)
	L = al | base.I32_wrap_i64(j(v(aj)>>63))
	E = base.I32_wrap_i64(j(v(aj)>>32)) & 2147483647
	if E|base.I32_wrap_i64(aj) != 0 {
		goto w
	}
	switch L {
	default:
		af = f
	case 2:
		goto x
	case 3:
		goto y
	}
k:
	b = af
	goto a
w:
	N = Z & 2147483647
	if N|ak != 0 {
		goto z
	}
	b = base.F64_copysign(d(1.5707963267948966), f)
	goto a
y:
	b = d(-3.141592653589793)
	goto a
x:
	b = d(3.141592653589793)
	goto a
z:
	if N != 2146435072 {
		goto A
	}
	if E == 2146435072 {
		a7 = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826144, 8)))
		b = a7
		goto a
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826176, 8)))
	af = a9
	goto k
A:
	if E == 2146435072 {
		goto B
	}
	if u(E) <= u(N+67108864) {
		goto C
	}
B:
	b = base.F64_copysign(d(1.5707963267948966), f)
	goto a
C:
	if al == 0 {
		goto D
	}
	if u(E+67108864) < u(N) {
		H = d(0)
		goto E
	}
D:
	a8 = Fn11980(m, base.F64_abs(base.F64_div(f, x)))
	a = m.M
	H = a8
E:
	switch L {
	default:
		af = H
		goto k
	case 1:
		goto F
	case 2:
		goto G
	case 3:
	}
	b = base.F64_add(base.F64_add(H, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
G:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(H, d(-1.2246467991473532e-16)))
	goto a
F:
	b = base.F64_neg(H)
	goto a
u:
	if !(u(aa) < 2146435072) {
		n = base.F64_sub(b, b)
		goto b
	}
	aK = Fn11984(m, b, F)
	a = m.M
	T = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	U = *D(p.Add(a, u(F)))
	switch aK & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	bb = Fn11982(m, U, T)
	a = m.M
	n = bb
	goto b
J:
	be = Fn11985(m, U, T, 1)
	a = m.M
	n = be
	goto b
I:
	bd = Fn11982(m, U, T)
	a = m.M
	n = base.F64_neg(bd)
	goto b
H:
	bc = Fn11985(m, U, T, 1)
	a = m.M
	n = base.F64_neg(bc)
	goto b
h:
	ai = ah
	goto j
v:
	if 1071382527 < u(l) {
		goto K
	}
	if 1044381696 <= u(l) {
		c = h
		G = -1
		goto c
	}
	ah = h
	goto h
c:
	ag = base.F64_mul(c, c)
	e = base.F64_mul(ag, ag)
	ao = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	ap = base.F64_mul(ag, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(l) {
		goto L
	}
	ai = base.F64_sub(c, base.F64_mul(c, base.F64_add(ao, ap)))
	goto j
K:
	k = base.F64_abs(h)
	if 1072889855 < u(l) {
		goto M
	}
	if 1072037887 < u(l) {
		goto N
	}
	c = base.F64_div(base.F64_add(base.F64_add(k, k), d(-1)), base.F64_add(k, d(2)))
	G = 0
	goto c
M:
	if 1073971199 < u(l) {
		goto O
	}
	c = base.F64_div(base.F64_add(k, d(-1.5)), base.F64_add(base.F64_mul(k, d(1.5)), d(1)))
	G = 2
	goto c
N:
	c = base.F64_div(base.F64_add(k, d(-1)), base.F64_add(k, d(1)))
	G = 1
	goto c
O:
	c = base.F64_div(d(-1), k)
	G = 3
	goto c
L:
	am = G << 3
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 9826080, 8)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 9826112, 8)))
	aq = base.F64_sub(bf, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(ao, ap)), bg), c))
	if at < 0 {
		goto P
	}
	ar = aq
Q:
	ah = ar
	goto h
P:
	ar = base.F64_neg(aq)
	goto Q
}
func Fn42648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a0, aS, k, a1, I, aC, a2, a3, J, aD, a4, a5, K, aE, a6, a7 i
	var L, aF, a8, aG, aT, aU, aa, N, ab, a9, ba, O, aH, bb, bc, P i
	var aI, bd, be, Q, aJ, bf, bg, bh, R, aK, bi, bj, S, aL, bk, bl i
	var bm, T, aM, bn, bo, U, aN, bp, bq, V, aO, br, bs, W, aP, bt i
	var aV, c, bu, ac, ad, bv, bw, bx, by, l, aW, bz, ae, af, bA, bB d
	var bC, bD, h, e, bE, ag, ah, bF, bG, bH, bI, n, bJ, bK, ai, aj d
	var bL, bM, bN, bO, q, g, E, bP, bQ, bR, X, bS, aQ, b, bT, aX d
	var aY, f, bU, ak, al, bV, bW, bX, bY, r, F, bZ, am, an, b0, b1 d
	var b2, b3, o, b4, ao, ap, b5, b6, b7, b8, s, t, b9, aq, ar, ca d
	var cb, cc, cd, w, ce, Y, cf, as, at, cg, ch, ci, cj, x, y, ck d
	var cl, G, cm, au, av, cn, co, cp, cq, z, cr, cs, H, ct, aw, ax d
	var cu, cv, cw, cx, A, cy, ay, az, cz, cA, cB, cC, B, cD, Z, cE d
	var aA, aB, cF, cG, cH, cI, C d
	var aZ, aR j
	a0 = m.G0
	aS = 16
	k = a0 - aS
	m.G0 = k
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	a1 = m.G0
	I = a1 - aS
	m.G0 = I
	aC = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aC) {
		goto q
	}
	if u(aC) < 1045430272 {
		l = c
		goto b
	}
	bu = Fn11985(m, c, d(0), 0)
	a = m.M
	l = bu
b:
	m.G0 = I + 16
	aW = *D(p.Add(a, v(u(l0))+368))
	a3 = m.G0
	J = a3 - 16
	m.G0 = J
	aD = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aD) {
		goto r
	}
	if u(aD) < 1044816030 {
		h = d(1)
		goto c
	}
	bz = Fn11982(m, c, d(0))
	a = m.M
	h = bz
c:
	m.G0 = J + 16
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	a5 = m.G0
	K = a5 - 16
	m.G0 = K
	aE = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aE) {
		goto s
	}
	if u(aE) < 1044816030 {
		n = d(1)
		goto d
	}
	bE = Fn11982(m, e, d(0))
	a = m.M
	n = bE
d:
	m.G0 = K + 16
	bJ = *D(p.Add(a, v(u(l0))+296))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_add(base.F64_mul(aV, l), base.F64_mul(n, base.F64_mul(h, aW)))
	a7 = m.G0
	L = a7 - 16
	m.G0 = L
	aF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aF) {
		goto t
	}
	if u(aF) < 1045430272 {
		q = e
		goto e
	}
	bK = Fn11985(m, e, d(0), 0)
	a = m.M
	q = bK
e:
	m.G0 = L + 16
	g = base.F64_mul(h, q)
	E = base.F64_sub(base.F64_mul(aW, l), base.F64_mul(n, base.F64_mul(h, aV)))
	if base.F64_eq(E, E)&base.F64_eq(g, g) != 0 {
		goto u
	}
	b = base.F64_add(g, E)
a:
	bT = Fn42122(m, k+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto o
	}
	if base.F64_lt(base.F64_abs(E), d(1e-50)) != 0 {
		goto v
	}
	aX = b
w:
	if base.F64_lt(base.F64_abs(g), d(1e-50)) != 0 {
		goto x
	}
	aY = b
y:
	f = base.F64_add(bJ, aY)
	ba = m.G0
	O = ba - 16
	m.G0 = O
	aH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aH) {
		goto z
	}
	if u(aH) < 1045430272 {
		r = f
		goto f
	}
	bU = Fn11985(m, f, d(0), 0)
	a = m.M
	r = bU
f:
	m.G0 = O + 16
	F = base.F64_mul(bT, d(0.5))
	bc = m.G0
	P = bc - 16
	m.G0 = P
	aI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(F))>>32)) & 2147483647
	if 1072243195 < u(aI) {
		goto A
	}
	if u(aI) < 1045430272 {
		o = F
		goto g
	}
	bZ = Fn11985(m, F, d(0), 0)
	a = m.M
	o = bZ
g:
	m.G0 = P + 16
	*D(p.Add(a, v(u(k))+8)) = base.F64_mul(r, o)
	be = m.G0
	Q = be - 16
	m.G0 = Q
	aJ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aJ) {
		goto B
	}
	if u(aJ) < 1044816030 {
		s = d(1)
		goto h
	}
	b4 = Fn11982(m, f, d(0))
	a = m.M
	s = b4
h:
	m.G0 = Q + 16
	t = Fn42012(m, k+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto o
	}
	bh = m.G0
	R = bh - 16
	m.G0 = R
	aK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(aK) {
		goto C
	}
	if u(aK) < 1044816030 {
		w = d(1)
		goto i
	}
	b9 = Fn11982(m, t, d(0))
	a = m.M
	w = b9
i:
	m.G0 = R + 16
	ce = *D(p.Add(a, v(u(l0))+320))
	Y = base.F64_mul(t, ce)
	bj = m.G0
	S = bj - 16
	m.G0 = S
	aL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(Y))>>32)) & 2147483647
	if 1072243195 < u(aL) {
		goto D
	}
	if u(aL) < 1044816030 {
		x = d(1)
		goto j
	}
	cf = Fn11982(m, Y, d(0))
	a = m.M
	x = cf
j:
	m.G0 = S + 16
	*D(p.Add(a, v(u(k))+8)) = base.F64_div(base.F64_mul(w, base.F64_mul(o, s)), x)
	y = Fn42012(m, k+8)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto o
	}
	ck = *D(p.Add(a, v(u(l0))+312))
	cl = *D(p.Add(a, v(u(l0))+328))
	G = base.F64_mul(y, cl)
	bm = m.G0
	T = bm - 16
	m.G0 = T
	aM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if 1072243195 < u(aM) {
		goto E
	}
	if u(aM) < 1045430272 {
		z = G
		goto k
	}
	cm = Fn11985(m, G, d(0), 0)
	a = m.M
	z = cm
k:
	m.G0 = T + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(ck, z)
	cr = *D(p.Add(a, v(u(l0))+304))
	cs = *D(p.Add(a, v(u(l0))+320))
	H = base.F64_mul(t, cs)
	bo = m.G0
	U = bo - 16
	m.G0 = U
	aN = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(H))>>32)) & 2147483647
	if 1072243195 < u(aN) {
		goto F
	}
	if u(aN) < 1045430272 {
		A = H
		goto l
	}
	ct = Fn11985(m, H, d(0), 0)
	a = m.M
	A = ct
l:
	m.G0 = U + 16
	bq = m.G0
	V = bq - 16
	m.G0 = V
	aO = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(y))>>32)) & 2147483647
	if 1072243195 < u(aO) {
		goto G
	}
	if u(aO) < 1044816030 {
		B = d(1)
		goto m
	}
	cy = Fn11982(m, y, d(0))
	a = m.M
	B = cy
m:
	m.G0 = V + 16
	cD = *D(p.Add(a, v(u(l0))+328))
	Z = base.F64_mul(y, cD)
	bs = m.G0
	W = bs - 16
	m.G0 = W
	aP = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(Z))>>32)) & 2147483647
	if 1072243195 < u(aP) {
		goto H
	}
	if u(aP) < 1044816030 {
		C = d(1)
		goto n
	}
	cE = Fn11982(m, Z, d(0))
	a = m.M
	C = cE
n:
	m.G0 = W + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(B, base.F64_mul(cr, A)), C)
	m.G0 = k + 16
	return
q:
	if !(u(aC) < 2146435072) {
		l = base.F64_sub(c, c)
		goto b
	}
	a2 = Fn11984(m, c, I)
	a = m.M
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 8, 8)))
	ad = *D(p.Add(a, u(I)))
	switch a2 & 3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	}
	bv = Fn11985(m, ad, ac, 1)
	a = m.M
	l = bv
	goto b
K:
	by = Fn11982(m, ad, ac)
	a = m.M
	l = base.F64_neg(by)
	goto b
J:
	bx = Fn11985(m, ad, ac, 1)
	a = m.M
	l = base.F64_neg(bx)
	goto b
I:
	bw = Fn11982(m, ad, ac)
	a = m.M
	l = bw
	goto b
r:
	if !(u(aD) < 2146435072) {
		h = base.F64_sub(c, c)
		goto c
	}
	a4 = Fn11984(m, c, J)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 8)))
	af = *D(p.Add(a, u(J)))
	switch a4 & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	bA = Fn11982(m, af, ae)
	a = m.M
	h = bA
	goto c
N:
	bD = Fn11985(m, af, ae, 1)
	a = m.M
	h = bD
	goto c
M:
	bC = Fn11982(m, af, ae)
	a = m.M
	h = base.F64_neg(bC)
	goto c
L:
	bB = Fn11985(m, af, ae, 1)
	a = m.M
	h = base.F64_neg(bB)
	goto c
s:
	if !(u(aE) < 2146435072) {
		n = base.F64_sub(e, e)
		goto d
	}
	a6 = Fn11984(m, e, K)
	a = m.M
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ah = *D(p.Add(a, u(K)))
	switch a6 & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	bF = Fn11982(m, ah, ag)
	a = m.M
	n = bF
	goto d
Q:
	bI = Fn11985(m, ah, ag, 1)
	a = m.M
	n = bI
	goto d
P:
	bH = Fn11982(m, ah, ag)
	a = m.M
	n = base.F64_neg(bH)
	goto d
O:
	bG = Fn11985(m, ah, ag, 1)
	a = m.M
	n = base.F64_neg(bG)
	goto d
t:
	if !(u(aF) < 2146435072) {
		q = base.F64_sub(e, e)
		goto e
	}
	a8 = Fn11984(m, e, L)
	a = m.M
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	aj = *D(p.Add(a, u(L)))
	switch a8 & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	bL = Fn11985(m, aj, ai, 1)
	a = m.M
	q = bL
	goto e
T:
	bO = Fn11982(m, aj, ai)
	a = m.M
	q = base.F64_neg(bO)
	goto e
S:
	bN = Fn11985(m, aj, ai, 1)
	a = m.M
	q = base.F64_neg(bN)
	goto e
R:
	bM = Fn11982(m, aj, ai)
	a = m.M
	q = bM
	goto e
u:
	aZ = base.I64_reinterpret_f64(E)
	aG = base.I32_wrap_i64(j(v(aZ) >> 32))
	aT = base.I32_wrap_i64(aZ)
	if aG+-1072693248|aT == 0 {
		bP = Fn11980(m, g)
		a = m.M
		b = bP
		goto a
	}
	aU = i(u(aG)>>30) & 2
	aR = base.I64_reinterpret_f64(g)
	aa = aU | base.I32_wrap_i64(j(v(aR)>>63))
	N = base.I32_wrap_i64(j(v(aR)>>32)) & 2147483647
	if N|base.I32_wrap_i64(aR) != 0 {
		goto U
	}
	switch aa {
	default:
		aQ = g
	case 2:
		goto V
	case 3:
		goto W
	}
p:
	b = aQ
	goto a
U:
	ab = aG & 2147483647
	if ab|aT != 0 {
		goto X
	}
	b = base.F64_copysign(d(1.5707963267948966), g)
	goto a
W:
	b = d(-3.141592653589793)
	goto a
V:
	b = d(3.141592653589793)
	goto a
X:
	if ab != 2146435072 {
		goto Y
	}
	if N == 2146435072 {
		bQ = *D(p.Add(a, base.MemoryEA(m, v(u(aa<<3)), 9826144, 8)))
		b = bQ
		goto a
	}
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(aa<<3)), 9826176, 8)))
	aQ = bS
	goto p
Y:
	if N == 2146435072 {
		goto Z
	}
	if u(N) <= u(ab+67108864) {
		goto aa
	}
Z:
	b = base.F64_copysign(d(1.5707963267948966), g)
	goto a
aa:
	if aU == 0 {
		goto ab
	}
	if u(N+67108864) < u(ab) {
		X = d(0)
		goto ac
	}
ab:
	bR = Fn11980(m, base.F64_abs(base.F64_div(g, E)))
	a = m.M
	X = bR
ac:
	switch aa {
	default:
		aQ = X
		goto p
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
	}
	b = base.F64_add(base.F64_add(X, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ae:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(X, d(-1.2246467991473532e-16)))
	goto a
ad:
	b = base.F64_neg(X)
	goto a
o:
	return
v:
	aX = d(0)
	goto w
x:
	aY = aX
	goto y
z:
	if !(u(aH) < 2146435072) {
		r = base.F64_sub(f, f)
		goto f
	}
	bb = Fn11984(m, f, O)
	a = m.M
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	al = *D(p.Add(a, u(O)))
	switch bb & 3 {
	default:
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	}
	bV = Fn11985(m, al, ak, 1)
	a = m.M
	r = bV
	goto f
ah:
	bY = Fn11982(m, al, ak)
	a = m.M
	r = base.F64_neg(bY)
	goto f
ag:
	bX = Fn11985(m, al, ak, 1)
	a = m.M
	r = base.F64_neg(bX)
	goto f
af:
	bW = Fn11982(m, al, ak)
	a = m.M
	r = bW
	goto f
A:
	if !(u(aI) < 2146435072) {
		o = base.F64_sub(F, F)
		goto g
	}
	bd = Fn11984(m, F, P)
	a = m.M
	am = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	an = *D(p.Add(a, u(P)))
	switch bd & 3 {
	default:
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	}
	b0 = Fn11985(m, an, am, 1)
	a = m.M
	o = b0
	goto g
ak:
	b3 = Fn11982(m, an, am)
	a = m.M
	o = base.F64_neg(b3)
	goto g
aj:
	b2 = Fn11985(m, an, am, 1)
	a = m.M
	o = base.F64_neg(b2)
	goto g
ai:
	b1 = Fn11982(m, an, am)
	a = m.M
	o = b1
	goto g
B:
	if !(u(aJ) < 2146435072) {
		s = base.F64_sub(f, f)
		goto h
	}
	bf = Fn11984(m, f, Q)
	a = m.M
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	ap = *D(p.Add(a, u(Q)))
	switch bf & 3 {
	default:
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	}
	b5 = Fn11982(m, ap, ao)
	a = m.M
	s = b5
	goto h
an:
	b8 = Fn11985(m, ap, ao, 1)
	a = m.M
	s = b8
	goto h
am:
	b7 = Fn11982(m, ap, ao)
	a = m.M
	s = base.F64_neg(b7)
	goto h
al:
	b6 = Fn11985(m, ap, ao, 1)
	a = m.M
	s = base.F64_neg(b6)
	goto h
C:
	if !(u(aK) < 2146435072) {
		w = base.F64_sub(t, t)
		goto i
	}
	bi = Fn11984(m, t, R)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	ar = *D(p.Add(a, u(R)))
	switch bi & 3 {
	default:
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	}
	ca = Fn11982(m, ar, aq)
	a = m.M
	w = ca
	goto i
aq:
	cd = Fn11985(m, ar, aq, 1)
	a = m.M
	w = cd
	goto i
ap:
	cc = Fn11982(m, ar, aq)
	a = m.M
	w = base.F64_neg(cc)
	goto i
ao:
	cb = Fn11985(m, ar, aq, 1)
	a = m.M
	w = base.F64_neg(cb)
	goto i
D:
	if !(u(aL) < 2146435072) {
		x = base.F64_sub(Y, Y)
		goto j
	}
	bk = Fn11984(m, Y, S)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	at = *D(p.Add(a, u(S)))
	switch bk & 3 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	}
	cg = Fn11982(m, at, as)
	a = m.M
	x = cg
	goto j
at:
	cj = Fn11985(m, at, as, 1)
	a = m.M
	x = cj
	goto j
as:
	ci = Fn11982(m, at, as)
	a = m.M
	x = base.F64_neg(ci)
	goto j
ar:
	ch = Fn11985(m, at, as, 1)
	a = m.M
	x = base.F64_neg(ch)
	goto j
E:
	if !(u(aM) < 2146435072) {
		z = base.F64_sub(G, G)
		goto k
	}
	bn = Fn11984(m, G, T)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	av = *D(p.Add(a, u(T)))
	switch bn & 3 {
	default:
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	}
	cn = Fn11985(m, av, au, 1)
	a = m.M
	z = cn
	goto k
aw:
	cq = Fn11982(m, av, au)
	a = m.M
	z = base.F64_neg(cq)
	goto k
av:
	cp = Fn11985(m, av, au, 1)
	a = m.M
	z = base.F64_neg(cp)
	goto k
au:
	co = Fn11982(m, av, au)
	a = m.M
	z = co
	goto k
F:
	if !(u(aN) < 2146435072) {
		A = base.F64_sub(H, H)
		goto l
	}
	bp = Fn11984(m, H, U)
	a = m.M
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	ax = *D(p.Add(a, u(U)))
	switch bp & 3 {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	}
	cu = Fn11985(m, ax, aw, 1)
	a = m.M
	A = cu
	goto l
az:
	cx = Fn11982(m, ax, aw)
	a = m.M
	A = base.F64_neg(cx)
	goto l
ay:
	cw = Fn11985(m, ax, aw, 1)
	a = m.M
	A = base.F64_neg(cw)
	goto l
ax:
	cv = Fn11982(m, ax, aw)
	a = m.M
	A = cv
	goto l
G:
	if !(u(aO) < 2146435072) {
		B = base.F64_sub(y, y)
		goto m
	}
	br = Fn11984(m, y, V)
	a = m.M
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	az = *D(p.Add(a, u(V)))
	switch br & 3 {
	default:
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	}
	cz = Fn11982(m, az, ay)
	a = m.M
	B = cz
	goto m
aC:
	cC = Fn11985(m, az, ay, 1)
	a = m.M
	B = cC
	goto m
aB:
	cB = Fn11982(m, az, ay)
	a = m.M
	B = base.F64_neg(cB)
	goto m
aA:
	cA = Fn11985(m, az, ay, 1)
	a = m.M
	B = base.F64_neg(cA)
	goto m
H:
	if !(u(aP) < 2146435072) {
		C = base.F64_sub(Z, Z)
		goto n
	}
	bt = Fn11984(m, Z, W)
	a = m.M
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aB = *D(p.Add(a, u(W)))
	switch bt & 3 {
	default:
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	}
	cF = Fn11982(m, aB, aA)
	a = m.M
	C = cF
	goto n
aF:
	cI = Fn11985(m, aB, aA, 1)
	a = m.M
	C = cI
	goto n
aE:
	cH = Fn11982(m, aB, aA)
	a = m.M
	C = base.F64_neg(cH)
	goto n
aD:
	cG = Fn11985(m, aB, aA, 1)
	a = m.M
	C = base.F64_neg(cG)
	goto n
}
func Fn42669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var A, B, C, E, F, G, H, K, L, N, O, P, l, t, w, h i
	var e, k, Q, R i
	var S, c, f, T, U, V, g, W, n, b, o, q, r, x, y d
	var z, s j
	A = base.AtomicLoad32_8u(m, i(0), i(18375696))
	if A&1 != 0 {
		goto c
	}
	B = Fn8947(m, 18375696)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375688, 8))) = 4605249457297304856
	Fn8949(m, 18375696)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	F = base.AtomicLoad32_8u(m, i(0), i(18375712))
	if F&1 != 0 {
		goto d
	}
	G = Fn8947(m, 18375712)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375704, 8))) = 4609753056924675352
	Fn8949(m, 18375712)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
d:
	L = base.AtomicLoad32_8u(m, i(0), i(18375728))
	if L&1 != 0 {
		goto e
	}
	N = Fn8947(m, 18375728)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375720, 8))) = 4614256656552045848
	Fn8949(m, 18375728)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
e:
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_lt(S, d(1e-10)) == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	return d(0)
b:
	return d(0)
h:
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_eq(f, f)&base.F64_eq(c, c) != 0 {
		goto i
	}
	b = base.F64_add(c, f)
a:
	Q = 0
	o = *D(p.Add(a, base.MemoryEA(m, 0, 18375688, 8)))
	if base.F64_le(base.F64_abs(b), o) != Q {
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
		return b
	}
	R = 0
	q = *D(p.Add(a, base.MemoryEA(m, 0, 18375704, 8)))
	r = base.F64_add(o, q)
	if base.F64_gt(b, o) == R {
		goto f
	}
	if base.F64_le(b, r) == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 1
	return base.F64_sub(b, q)
i:
	z = base.I64_reinterpret_f64(f)
	l = base.I32_wrap_i64(j(v(z) >> 32))
	t = base.I32_wrap_i64(z)
	if l+-1072693248|t == 0 {
		T = Fn11980(m, c)
		a = m.M
		b = T
		goto a
	}
	w = i(u(l)>>30) & 2
	s = base.I64_reinterpret_f64(c)
	h = w | base.I32_wrap_i64(j(v(s)>>63))
	e = base.I32_wrap_i64(j(v(s)>>32)) & 2147483647
	if e|base.I32_wrap_i64(s) != 0 {
		goto j
	}
	switch h {
	default:
		n = c
	case 2:
		goto k
	case 3:
		goto l
	}
g:
	b = n
	goto a
j:
	k = l & 2147483647
	if k|t != 0 {
		goto m
	}
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
l:
	b = d(-3.141592653589793)
	goto a
k:
	b = d(3.141592653589793)
	goto a
m:
	if k != 2146435072 {
		goto n
	}
	if e == 2146435072 {
		U = *D(p.Add(a, base.MemoryEA(m, v(u(h<<3)), 9826144, 8)))
		b = U
		goto a
	}
	W = *D(p.Add(a, base.MemoryEA(m, v(u(h<<3)), 9826176, 8)))
	n = W
	goto g
n:
	if e == 2146435072 {
		goto o
	}
	if u(e) <= u(k+67108864) {
		goto p
	}
o:
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
p:
	if w == 0 {
		goto q
	}
	if u(e+67108864) < u(k) {
		g = d(0)
		goto r
	}
q:
	V = Fn11980(m, base.F64_abs(base.F64_div(c, f)))
	a = m.M
	g = V
r:
	switch h {
	default:
		n = g
		goto g
	case 1:
		goto s
	case 2:
		goto t
	case 3:
	}
	b = base.F64_add(base.F64_add(g, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
t:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(g, d(-1.2246467991473532e-16)))
	goto a
s:
	b = base.F64_neg(g)
	goto a
f:
	if base.F64_gt(b, r) != 0 {
		goto u
	}
	if base.F64_le(b, base.F64_neg(r)) == 0 {
		goto v
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 2
	x = *D(p.Add(a, base.MemoryEA(m, 0, 18375720, 8)))
	if base.F64_ge(b, d(0)) != 0 {
		goto w
	}
	y = x
x:
	return base.F64_add(b, y)
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 3
	return base.F64_add(b, q)
w:
	y = base.F64_neg(x)
	goto x
}
func Fn45308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, r, b, s, t, f, w, x, k, y, z, A, B, C, D, E i
	var g, F, G, l, H, c, K, n, L, o, N, O, P, Q, R, T i
	var U, V, W, q, X, Y, Z, aa, ab, h i
	var d, ac, ad j
	_, _, _ = K, V, aa
	e = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if t < e {
		goto e
	}
	f = l1
f:
	w = Fn9471(m, f, 230721)
	a = m.M
	if w != 0 {
		goto g
	}
	k = 1
h:
	if k != 0 {
		h = e
		goto b
	}
	y = Fn23824(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		h = e
		goto b
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = d
	*I(p.Add(a, v(u(b))+16)) = 14733960
	*I(p.Add(a, v(u(b))+20)) = 0
	*J(p.Add(a, v(u(b))+24)) = d
	*I(p.Add(a, v(u(b))+48)) = 23988312
	Fn45298(m, l0+64, l1, l2, l3, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	B = Fn66277(m, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if B == 0 {
		q = 1
		goto i
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17703616, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if G < D {
		goto j
	}
	l = g + 24
k:
	H = *I(p.Add(a, u(b)))
	c = i(*S(p.Add(a, v(u(b))+11)))
	K = base.B2i32(c < 0)
	if c < 0 {
		goto l
	}
	n = b
m:
	L = *I(p.Add(a, v(u(b))+4))
	if c < 0 {
		goto n
	}
	o = c
o:
	N = Fn45307(m, b, l, n, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	q = N
i:
	X = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < X {
		goto p
	}
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
p:
	aa = Fn66077(m, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = q
b:
	m.G0 = b + 64
	return h
e:
	f = s
	goto f
g:
	x = Fn9471(m, f, 20821)
	a = m.M
	k = base.B2i32(x == 0)
	goto h
a:
	return 0
c:
	U = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn66077(m, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
d:
	P = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < Q {
		goto q
	}
	R = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto c
j:
	l = F
	goto k
l:
	n = H
	goto m
n:
	o = L
	goto o
}
func Fn45651(m *base.Module, l0 int32) int32 {
	var L u
	a := m.M
	var s, N, c, O, t, P, g, Q, R, S, w, l, x, y, d, z i
	var T, V, A, W, X, Y, Z, aa, ab, C, ac, ad, D, ae, af, E i
	var ag, ah, ai, aj, e, ak, F, n, f, al, G, o, K, q, am, an i
	var r j
	_, _ = P, an
	s = 0
	N = m.G0
	c = N - 48
	m.G0 = c
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = r
	*H(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 2))) = h(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = r
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = O
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	P = Fn9563(m, t+4, s)
	a = m.M
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(g)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 650, 1))))
	if R != 0 {
		goto b
	}
	S = 0
	w = *I(p.Add(a, k[9]))
	if w == S {
		goto b
	}
	l = w
	x = 18381848
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if y < 0 {
		goto f
	}
	d = l
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(y)>>29)&4)), 0, 4)))
	if z != 0 {
		l = z
		x = d
		goto e
	}
	if d == 18381848 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if 0 < T {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if u(V) < 2 {
		goto b
	}
	A = 0
	Fn52178(m, 3079, A, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = 1
c:
	ak = 0
	F = *I(p.Add(a, k[10]))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ak)
	n = F + 4
h:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	G = 0
	o = f & 2147483647
	if o == 1 {
		goto i
	}
	K = f + -1
j:
	if o == 2147483647 {
		goto k
	}
	q = K
l:
	am = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(f), base.Ui32(q)))
	if f != am {
		goto h
	}
	if q != 0 {
		goto d
	}
	if al != 0 {
		goto m
	}
	if -1 < f {
		goto d
	}
m:
	an = Fn9368(m, n, o)
	a = m.M
d:
	m.G0 = c + 48
	return e
b:
	Fn44030(m, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn24164(m, l0, c+16, 5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		e = g
		goto c
	}
	aa = *I(p.Add(a, v(u(l0))+1024))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 640, 4)))
	C = Fn45594(m, 18381844, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if C != 0 {
		goto n
	}
	ad = *I(p.Add(a, v(u(l0))+1024))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 640, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if ae == 0 {
		goto o
	}
	*I(p.Add(a, u(c))) = D
	Fn52178(m, 3074, 0, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = g
	goto c
f:
	d = x
	goto g
a:
	return 0
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 7988, 4)))
	ai = Fn43686(m, l0, ah+1856)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto c
o:
	E = 0
	Fn52178(m, 1794, E, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = g
	goto c
i:
	K = G
	goto j
k:
	q = G
	goto l
}
func Fn45919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var E u
	a := m.M
	var F, G, H, J, K, L, g, N, b, O, P, Q, R, S, T, r i
	var W, X, Y, s, t, w, h, k, Z, aa, ab, l, n, c, d i
	var ac, x, o, ad, q, e, ae, af, y, f, ag, ah, ai, aj, z, A j
	var B, C, D j
	_, _, _, _ = F, S, X, aa
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	ac = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8)))))
	x = 9223372036854775807
	o = ac & x
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, H, i(0), 8)))))
	q = ad & x
	if o == q {
		f = o
		goto c
	}
	e = o
d:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	J = *I(p.Add(a, v(u(l1))+80))
	K = *I(p.Add(a, v(u(l1))+60))
	ae = j(*U(p.Add(a, v(u(l1))+36)))
	af = base.I64_rem_u_s(e, ae)
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, J+K*base.I32_wrap_i64(af), i(0), 4)))))
	if L == l2 {
		f = e
		goto c
	}
	y = e + 1
	if q != y {
		e = y
		goto d
	}
	f = q
c:
	g = -1
	N = *I(p.Add(a, v(u(l1))+124))
	ag = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, N, i(0), 8)))))
	if f != ag&9223372036854775807 {
		goto e
	}
	c = g
	d = -1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = d
	return
e:
	b = l1 + 32
	O = *I(p.Add(a, v(u(l1))+108))
	ah = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, O, i(0), 8)))))
	if f != ah&9223372036854775807 {
		goto f
	}
	P = Fn45913(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = g
	d = P
	goto b
f:
	R = *I(p.Add(a, v(u(l1))+124))
	S = 0
	ai = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, R, i(0), 8)))))
	T = *I(p.Add(a, v(u(l1))+108))
	aj = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, T, i(0), 8)))))
	r = Fn45913(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn45916(m, b, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 9223372036854775807
	A = ai & z
	B = aj & z
	if v(A-B) < 2 {
		c = g
		d = -1
		goto b
	}
	s = -1
	C = B ^ -1 + A
	t = r
	w = s
	h = s
g:
	k = Fn45913(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if h != -1 {
		goto h
	}
	if k == l2 {
		l = t
		n = l2
		goto i
	}
h:
	aa = Fn45916(m, b, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = w
	n = h
i:
	D = C + -1
	if D != 0 {
		C = D
		t = k
		w = l
		h = n
		goto g
	}
	c = l
	d = n
	goto b
a:
	return
}
func Fn46317(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, c, s, b, D, E, e, t, F, f, w, G, g, x, d, y i
	var h, z, l, H, n, o, K, q, r, L, N, O, P, Q, R, S i
	var T, A i
	var U j
	_, _, _ = L, P, S
	C = m.G0
	c = C - 32
	m.G0 = c
	s = l0 + -1
	if u(s) < 20 {
		goto c
	}
	b = Fn9626(m, c+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	t = Fn64572(m, E, 65536, e, e)
	a = m.M
	if t == e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 1
d:
	F = *I(p.Add(a, u(b)))
	f = 0
	w = Fn64572(m, F, 2, f, f)
	a = m.M
	if w == f {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 10004
e:
	G = *I(p.Add(a, u(b)))
	g = 0
	x = Fn64572(m, G, 128, g, g)
	a = m.M
	if x == g {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 186
f:
	d = 31
g:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[11]))), 0, 1))))
	if y == 47 {
		goto b
	}
	if y == 92 {
		goto b
	}
	h = -1
	z = d + h
	if z != h {
		d = z
		goto g
	}
	l = h
h:
	H = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, H, 64, n, n)
	a = m.M
	if o == n {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 30 - l
	*I(p.Add(a, u(o))) = l + 505053
i:
	K = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, K, 256, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 21
	*I(p.Add(a, u(r))) = 389631
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 263571
	L = Fn9627(m, b, 10004, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto k
	}
	S = Fn9629(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = 0
l:
	m.G0 = c + 32
	return A
c:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 11021208, 4)))
	A = R
	goto l
a:
	return 0
b:
	l = d
	goto h
k:
	O = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn9629(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn47486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47487(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47489(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47526(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47528(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47553(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47554(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47555(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47577(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47579(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47604(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47606(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47631(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47633(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47661(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47663(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47688(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47690(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47712(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47714(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47742(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, J, e, r, s, f, t, w, x, c, y, K, z, A, g i
	var d, B, h, j, L, C, D, k, l, n, N, E, F, o, O, G i
	var P, Q, H, R, S i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	o = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	H = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9706628
	Fn9040(m, G, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn47744(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, u(l0)))
	r = b - e
	s = r >> 2
	f = s + 1
	if 1073741824 <= u(f) {
		goto f
	}
	t = q - e
	w = t >> 1
	if u(f) < u(w) {
		goto g
	}
	x = f
h:
	if u(t) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	g = b
	d = e
	B = s
	h = 0
l:
	j = h + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = L
	C = 2
	D = j - B<<(uint(C)%32)
	k = j + 4
	if d == g {
		goto m
	}
	l = d
	n = D
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = N
	E = 4
	F = l + E
	if F != g {
		l = F
		n = n + E
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<(uint(C)%32)
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = D
	if d == 0 {
		o = k
		goto b
	}
	Fn9058(m, d)
	a = m.M
	o = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn52206(m, c<<2, 1040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = z
	d = A
	B = (z - A) >> 2
	h = y
	goto l
g:
	x = w
	goto h
i:
	c = x
	goto j
a:
	return
}
func Fn47948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, b, r, s, t, w, d, x, g, y, h, z, A, B, C i
	var D, e, E, k, F, l, G, H, K, L, N, f, O, n, P, o i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae j
	_, _, _, _, _, _, _ = x, E, O, Q, V, Z, ab
	q = m.G0
	c = q - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	s = Fn8127(m, b+8, ad)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))))
	x = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	g = l1 + 28
d:
	y = *I(p.Add(a, v(u(l1))+32))
	if d < 0 {
		goto e
	}
	h = d
f:
	z = Fn9639(m, s, g, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9639(m, z, 1028868, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	E = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	k = l1 + 44
h:
	F = *I(p.Add(a, v(u(l1))+48))
	if e < 0 {
		goto i
	}
	l = e
j:
	G = Fn9639(m, B, k, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn9639(m, G, 1028868, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 71, 1))))
	O = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	n = l1 + 60
l:
	P = *I(p.Add(a, v(u(l1))+64))
	if f < 0 {
		goto m
	}
	o = f
n:
	Q = Fn9639(m, K, n, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	X = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < X {
		goto o
	}
	Y = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, Y)
	a = m.M
o:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	Z = Fn8423(m, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = Fn8075(m, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	m.G0 = c + 160
	return
a:
	U = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn23160(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
b:
	return
c:
	g = w
	goto d
e:
	h = y
	goto f
g:
	k = D
	goto h
i:
	l = F
	goto j
k:
	n = N
	goto l
m:
	o = P
	goto n
}
func Fn48597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, c, q, r, d, s, t, e, w, x, y, z, f, A i
	var B, g, C, D, h, E, F, G, H, K, k, L, N, O, P, Q i
	var l, R, T, U i
	var V, W, X, Y, Z, aa j
	n = m.G0
	b = n - 16
	m.G0 = b
	Fn47992(m, b+4, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = l0 + 36
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < q {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, r)
	a = m.M
b:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	d = b + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4))) = s
	Fn47992(m, b+4, l1, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = l0 + 48
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, x)
	a = m.M
c:
	W = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = W
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 4))) = y
	Fn47992(m, b+4, l1, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = l0 + 60
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
	if -1 < A {
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, B)
	a = m.M
d:
	X = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = X
	g = b + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 4))) = C
	Fn47992(m, b+4, l1, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = l0 + 72
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))))
	if -1 < E {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, F)
	a = m.M
e:
	Y = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = Y
	G = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 4))) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 48, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	Z = m.T0[N].(func(*base.Module, i) j)(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = Z
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 52, 4)))
	aa = m.T0[T].(func(*base.Module, i) j)(m, l)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = aa
		m.G0 = b + 16
		return 0
	}
a:
	return 0
}
func Fn52084(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var d j
	var h, y, k, e, l, z, A, C, D, E, F, G, H, K, L, N i
	var n, O, P, o, c, Q, g, f, R, q, r, s, S, t, w, x i
	_ = S
	if l4 != 0 {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(l2) < v(d) {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = base.I32_wrap_i64(d)
	e = *I(p.Add(a, v(u(l0))+28))
	if v(base.I64_extend_i32_s(y+k-e)) < v(l2) {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if l1 != 1 {
		goto c
	}
	if l != 2 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+20)) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(base.B2i32(A != -1))
	C = *I(p.Add(a, u(h)))
	*J(p.Add(a, v(u(l0))+8)) = base.I64_extend_i32_s(C + k - e)
e:
	*I(p.Add(a, v(u(l0))+16)) = e + base.I32_wrap_i64(l2-d)
b:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = g
	*I(p.Add(a, v(u(l0))+96)) = l1
	f = *I(p.Add(a, v(u(l0))+96))
	switch f + -3 {
	case 0:
		r = g
		s = 22526
		goto f
	default:
	case 2:
		goto g
	}
	R = *I(p.Add(a, v(u(l0))+84))
	if R != 0 {
		goto h
	}
	q = 22528
i:
	r = 22529
	s = q
f:
	*I(p.Add(a, v(u(l0))+92)) = r
	*I(p.Add(a, v(u(l0))+88)) = s
g:
	S = base.B2i32(f == 2)
	if f == 2 {
		goto j
	}
	t = 20
k:
	*I(p.Add(a, v(u(l0))+52)) = l0 + t
	if f == 2 {
		goto l
	}
	w = 16
m:
	*I(p.Add(a, v(u(l0))+48)) = l0 + w
	x = g
n:
	return x
a:
	if l1 != 1 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if G != 2 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+48))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, v(u(l0))+8)) = base.I64_extend_i32_s(K + L - N)
d:
	if l4 != 0 {
		goto o
	}
	n = 1
	O = Fn52085(m, l0, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto p
	}
	if O != 0 {
		x = n
		goto n
	}
o:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(o)
	*J(p.Add(a, u(l0))) = l2
	c = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+40)) = c
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+16)) = c
	if l1 != o {
		goto q
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	goto b
c:
	if l1 != 2 {
		goto e
	}
	if l != 1 {
		goto r
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(D)
	E = *I(p.Add(a, v(u(l0))+32))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, v(u(l0))+44)) = E + F
r:
	*J(p.Add(a, v(u(l0))+8)) = -1
	*I(p.Add(a, v(u(l0))+40)) = e + base.I32_wrap_i64(l2-d)
	goto b
p:
	return 0
q:
	*J(p.Add(a, v(u(l0))+8)) = -1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, v(u(l0))+44)) = c + Q - base.I32_wrap_i64(l2)&4095
	goto b
h:
	q = 22527
	goto i
j:
	t = 44
	goto k
l:
	w = 40
	goto m
}
func Fn53289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, X, c, e, r, s, t, f, w, x, y, z, A, d, g, C i
	var D, E, F, Y, G, K, L, N, Z, O, k, P, aa, ab, Q, ac i
	var ad, l, R, ae, af, S, T, n, U, V, W, ag, ah, o i
	var ai j
	q = 0
	X = m.G0
	c = X - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = 24
	s = 65280
	t = 8
	if u(e<<(uint(r)%32)|e&s<<(uint(t)%32)|(i(u(e)>>(uint(t)%32))&s|i(u(e)>>(uint(r)%32)))) <= u(l2) {
		o = q
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+8))
	w = 24
	x = 65280
	y = 8
	if u(f<<(uint(w)%32)|f&x<<(uint(y)%32)|(i(u(f)>>(uint(y)%32))&x|i(u(f)>>(uint(w)%32)))) <= u(l2) {
		o = q
		goto a
	}
	z = 0
	A = 16
	d = c + A
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	C = 24
	D = 65280
	E = 8
	F = g<<(uint(C)%32) | g&D<<(uint(E)%32) | (i(u(g)>>(uint(E)%32))&D | i(u(g)>>(uint(C)%32)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))))
	G = i(u(F)>>6) & 15
	if G != 0 {
		goto b
	}
	K = 16384
c:
	L = K & 130560
	N = Y<<(uint(A)%32)&-131072 | L
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = i(u(F)>>1) & 15
	if O != 0 {
		goto d
	}
	k = N & 16645632
	P = L
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(k)
	aa = i(u(k) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))) = b(aa)
	*I(p.Add(a, u(d))) = P | Z&-131072
	ab = *I(p.Add(a, u(d)))
	Q = l2 & (z - ab&131071)
	if Q != 0 {
		goto f
	}
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	S = (ac - ad) & l0
	T = z
g:
	if l4 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = T
h:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(n) < 32769 {
		goto i
	}
	U = 4194304
j:
	if u(n) < 16385 {
		goto k
	}
	V = U
l:
	W = base.I32_div_u_s(V, n)
	ag = *I(p.Add(a, u(d)))
	ah = base.I32_div_u_s((ag&131071+-1)&l2, W)
	o = S + (i(u(W<<1+7)>>3)+24)*ah + 150
a:
	m.G0 = c + 32
	return o
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Q
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 611
	*I(p.Add(a, v(u(c))+24)) = 509650
	ai = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = ai
	l = 0
	R = Fn53750(m, c+8, d, 4, l, l, c, l3, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto m
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 184, 4)))
	S = af
	T = R
	goto g
b:
	K = i(512) << (uint(G) % 32)
	goto c
d:
	k = N | 131072
	P = i(512) << (uint(O) % 32) & 130048
	goto e
m:
	return 0
i:
	U = 2097152
	goto j
k:
	V = 1048576
	goto l
}
func Fn53313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, af, n, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, o, w, x, c, y, z, q, A, d, C, D, E, F i
	var G, H, e, f, g, K, r, L, N, aw, ax, ay, az, aA, h, O i
	var P, aB, l, Q, R, S, s, aC, aD, T, aE, aF, t, U, V, aG i
	var W i
	var b, X, Y, Z, aa, ab, ac, ad j
	ae = 0
	af = m.G0
	n = af - 16
	m.G0 = n
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	ah = i(*B(p.Add(a, v(u(l0))+14)))
	ai = i(*B(p.Add(a, v(u(l0))+13)))
	aj = i(*B(p.Add(a, v(u(l0))+12)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	al = i(*B(p.Add(a, v(u(l0))+46)))
	am = i(*B(p.Add(a, v(u(l0))+45)))
	an = i(*B(p.Add(a, v(u(l0))+44)))
	ao = i(*B(p.Add(a, v(u(l0))+31)))
	ap = i(*B(p.Add(a, v(u(l0))+30)))
	aq = i(*B(p.Add(a, v(u(l0))+29)))
	ar = i(*B(p.Add(a, v(u(l0))+28)))
	as = i(*B(p.Add(a, v(u(l0))+11)))
	at = i(*B(p.Add(a, v(u(l0))+10)))
	au = i(*B(p.Add(a, v(u(l0))+9)))
	av = i(*B(p.Add(a, v(u(l0))+8)))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(o) < 32769 {
		goto c
	}
	w = 4194304
d:
	if u(o) < 16385 {
		goto e
	}
	x = w
f:
	c = base.I32_div_u_s(x, o)
	if u(c) < 2 {
		H = ae
		goto g
	}
	y = 0
	z = y
	q = l0 + 67
	A = y
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q+-3)), 0, 4)))
	C = 24
	D = 65280
	E = 8
	F = z + base.B2i32(d<<(uint(C)%32)|d&D<<(uint(E)%32)|(i(u(d)>>(uint(E)%32))&D|i(u(d)>>(uint(C)%32))) != -1)
	G = A + 1
	if u(G) < u(i(u(c)>>1)) {
		z = F
		q = q + 4
		A = G
		goto h
	}
	H = F
g:
	e = 16
	f = 24
	g = 8
	K = H + (am<<(uint(e)%32)|an<<(uint(f)%32)|al<<(uint(g)%32)|ak)*c
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = K + (au<<(uint(e)%32) | av<<(uint(f)%32) | at<<(uint(g)%32) | as)
	r = *I(p.Add(a, k[12]))
	if u(r) < 32769 {
		goto i
	}
	L = 4194304
j:
	if u(r) < 16385 {
		goto k
	}
	N = L
l:
	aw = base.I32_div_u_s(N, r)
	if u(K+(ai<<(uint(e)%32)|aj<<(uint(f)%32)|ah<<(uint(g)%32)|ag+(aq<<(uint(e)%32)|ar<<(uint(f)%32)|ap<<(uint(g)%32)|ao))*c) < u(aw*40) {
		goto b
	}
	ax = i(*B(p.Add(a, v(u(l0))+13)))
	ay = i(*B(p.Add(a, v(u(l0))+12)))
	az = i(*B(p.Add(a, v(u(l0))+14)))
	aA = i(*B(p.Add(a, v(u(l0))+15)))
	if ax|ay|az|aA != 0 {
		goto b
	}
	h = l3
	O = 4
m:
	P = Fn53310(m, l1, h, l2, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	Q = 24
	R = 65280
	S = 8
	if l<<(uint(Q)%32)|l&R<<(uint(S)%32)|(i(u(l)>>(uint(S)%32))&R|i(u(l)>>(uint(Q)%32))) != 1 {
		goto b
	}
	s = Fn53312(m, l1, l2, h, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = *J(p.Add(a, u(l0)))
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	Fn57542(m, s, b<<(uint(X)%64)|b&Y<<(uint(Z)%64)|(b&aa<<(uint(ab)%64)|b&ac<<(uint(ad)%64))|(j(v(b)>>(uint(ad)%64))&ac|j(v(b)>>(uint(ab)%64))&aa|(j(v(b)>>(uint(Z)%64))&Y|j(v(b)>>(uint(X)%64)))), l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = 4
	Fn57541(m, s+20, T, T, l4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn54500(m, l0+12, s+8, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = *I(p.Add(a, k[12]))
	if u(t) < 32769 {
		goto n
	}
	U = 4194304
o:
	if u(t) < 16385 {
		goto p
	}
	V = U
q:
	aG = base.I32_div_u_s(V, t)
	W = O + -1
	if W != 0 {
		h = aG + h
		O = W
		goto m
	}
b:
	m.G0 = n + 16
	return
c:
	w = 2097152
	goto d
e:
	x = 1048576
	goto f
i:
	L = 2097152
	goto j
k:
	N = 1048576
	goto l
a:
	return
n:
	U = 2097152
	goto o
p:
	V = 1048576
	goto q
}
func Fn53329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, A, b, B, C, D, h, l, n, o, q, k, E, F, r, d i
	var s, t, w, e, G, f, H, K, L, N, O, P, Q, R, S, T i
	var U, V, W, g, x, y, z i
	var X, Y j
	_, _, _, _, _, _ = H, L, O, Q, T, V
	c = 0
	A = m.G0
	b = A - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = c
	*I(p.Add(a, v(u(b))+168)) = l0
	*I(p.Add(a, v(u(b))+20)) = 3918
	*I(p.Add(a, v(u(b))+16)) = 509650
	X = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = X
	B = Fn53750(m, b+168, l1, 1, c, c, b+8, l2, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 184, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(h) < 32769 {
		goto c
	}
	l = 4194304
d:
	if u(h) < 16385 {
		goto e
	}
	n = l
f:
	o = base.I32_div_u_s(n, h)
	q = 1
	k = 24
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = base.I32_div_u_s(E&131071, o)
	r = D + (i(u(o<<(uint(q)%32)+7)>>3)+k)*F
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r+265)), 0, 4)))
	s = 65280
	t = 8
	w = d<<(uint(k)%32) | d&s<<(uint(t)%32) | (i(u(d)>>(uint(t)%32))&s | i(u(d)>>(uint(k)%32)))
	if w == q {
		goto g
	}
	e = Fn52838(m, b+16, 2, 12251)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	f = e + 4
	H = Fn9639(m, f, 1546541, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = Fn8119(m, f, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn9639(m, f, 1540949, 18)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn8119(m, f, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	V = Fn59015(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r+269)), 0, 4)))
	m.G0 = b + 176
	x = 24
	y = 65280
	z = 8
	return g<<(uint(x)%32) | g&y<<(uint(z)%32) | (i(u(g)>>(uint(z)%32))&y | i(u(g)>>(uint(x)%32)))
a:
	return 0
c:
	l = 2097152
	goto d
e:
	n = 1048576
	goto f
b:
	S = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn59015(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn54176(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var h, b, g, k, l, e, n, o, f, q, c, r, s, t, w, x i
	var y, z, A, B, C, D, d, E, F, G, H, K, L, N, O i
	var P, Q j
	_ = F
	h = m.G0
	b = h - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	g = Fn46977(m, l0, l1, b+28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*J(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, u(b))) = 1526624
	Fn52178(m, 1815, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return g
d:
	e = *I(p.Add(a, v(u(b))+28))
	if e == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 4)))
	f = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = Fn11138(m, b+16, 11153776)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, f, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
g:
	if w == 0 {
		goto h
	}
	d = Fn11138(m, b+16, 11153776)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn46407(m, f, d, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < N {
		goto b
	}
	O = *I(p.Add(a, u(d)))
	Fn9058(m, O)
	a = m.M
	goto b
a:
	return 0
e:
	Fn58989(m, 206917, 517148, 4171)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto j
	}
	A = *I(p.Add(a, u(c)))
	Fn9058(m, A)
	a = m.M
j:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	goto b
i:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto k
	}
	L = *I(p.Add(a, u(d)))
	Fn9058(m, L)
	a = m.M
k:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, e, E, F, o, c, G, q, H, r, s, g, t, f, w, h i
	var J, K, k, l, n, L, d, x, y, b, N, z, A, B, O, C i
	var P, Q i
	var R j
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	F = *I(p.Add(a, v(u(l0))+52))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if o != 0 {
		q = o
		goto c
	}
	c = Fn9055(m, 12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+72)) = c
	*I(p.Add(a, v(u(c))+4)) = c
	*I(p.Add(a, u(c))) = c
	q = c
c:
	H = *I(p.Add(a, v(u(l0))+56))
	r = 0
	if l1 == r {
		d = q
		x = r
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	f = l1 << 2
	w = (f + 7) & -8
	R = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(t)+base.I64_extend_i32_u(w)) <= v(R) {
		k = g
		l = t
		goto b
	}
	h = Fn59052(m, s, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	n = 0
g:
	if f == 0 {
		goto h
	}
	base.MemoryFill(m, n, i(0), f)
h:
	L = *I(p.Add(a, v(u(l0))+72))
	d = L
	x = n
e:
	y = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = y
	b = Fn54265(m, e+4, y, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = 0
	z = 1023
	A = F&z + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = i(u(H)>>20)&z + A
	*I(p.Add(a, v(u(b))+8)) = E + A*24
	*I(p.Add(a, v(u(b))+4)) = d
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(b))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4))) = b
	*I(p.Add(a, u(d))) = b
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = O + 1
	m.G0 = e + 16
	return
d:
	C = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 9706628
	Fn9040(m, C, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = l + w
	n = k + l
	goto g
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = h
	l = K
	goto b
}
func Fn54399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, c, o, e, q, r, b, f, s, t, d, g, w, x, y, h i
	var z, A, C, D, E, F, G, H, K, L, N, O, P, Q, R, S i
	var T, l, V i
	var W j
	_, _ = E, P
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 128, 4)))
	if o != 3 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 444
	*I(p.Add(a, v(u(c))+8)) = 518883
	e = *I(p.Add(a, v(u(l3))+76))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	W = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = W
	Fn52839(m, q+131352, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(e))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 131348, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, u(f)))
	d = s
c:
	if d == t {
		goto d
	}
	g = d + -8
	*I(p.Add(a, v(u(f))+4)) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l2 == 0 {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))))
	if x&1 == 0 {
		d = g
		goto c
	}
e:
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(131352), 4))), u(y))
	h = 1
	z = base.AtomicLoad32_8u(m, b, i(131380))
	if z != h {
		goto f
	}
	A = 0
	base.AtomicStore32_8(m, b, i(131380), A)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 131356, 4)))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[13])) = F + 1
f:
	*I(p.Add(a, v(u(l3))+8)) = w
	G = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(l3))+16)) = G + 131080
	l = h
g:
	m.G0 = c + 16
	return l
b:
	Fn58989(m, 982783, 518883, 442)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	H = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(131352), 4))), u(H))
	K = base.AtomicLoad32_8u(m, b, i(131380))
	if K != 1 {
		goto h
	}
	L = 0
	base.AtomicStore32_8(m, b, i(131380), L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 131356, 4)))
	Fn57688(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[13])) = Q + 1
h:
	R = *I(p.Add(a, v(u(l3))+88))
	S = Fn54400(m, l0, l1, l3, l4, R, 0, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = S
	goto g
}
func Fn54770(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, F, b, G, H, K, L, f, N, O, P, n, o, g, q, h i
	var r, s, t, w, Q, x, R, S, j, y, T, c, z, k, l, U i
	var A, B, e, C, V, D, E, W i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = m.T0[F].(func(*base.Module, i, i) i)(m, d, 20)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 12
	*I(p.Add(a, u(b))) = d
	*J(p.Add(a, v(u(b))+8)) = 17179869184
	H = *I(p.Add(a, u(d)))
	K = m.T0[H].(func(*base.Module, i, i) i)(m, d, 48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = K
	f = *I(p.Add(a, v(u(l0))+244))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if N == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	P = *I(p.Add(a, v(u(f))+4))
	n = O
	o = P
	g = 0
d:
	q = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	r = *I(p.Add(a, v(u(b))+12))
	if u(h) < u(r) {
		j = h
		y = q
		goto e
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+16))
	w = r << 1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	x = m.T0[Q].(func(*base.Module, i, i, i, i) i)(m, s, q, t*h, t*w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = w
	*I(p.Add(a, v(u(b))+4)) = x
	S = *I(p.Add(a, v(u(b))+8))
	j = S
	y = x
e:
	*I(p.Add(a, v(u(b))+8)) = j + 1
	T = *I(p.Add(a, v(u(b))+16))
	c = y + T*j
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = z
	k = *I(p.Add(a, v(u(l0))+244))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if l == z {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o+g*n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	B = *I(p.Add(a, v(u(k))+4))
	e = B
	C = l
f:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if V == U {
		goto g
	}
	D = C + -1
	if D == 0 {
		goto c
	}
	e = e + A
	C = D
	goto f
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	*I(p.Add(a, u(c))) = 0
	Fn58989(m, 206773, 505868, 4937)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	*I(p.Add(a, u(c))) = e
	E = g + 1
	if u(E) < u(l) {
		n = A
		o = B
		g = E
		goto d
	}
	goto b
	goto b
}
func Fn55639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, d, e, k, f, l, n, o, q, E, F, r, g, h, G, H i
	var s, J, t, w, K, c, L, N, x, O, y, j, z, P, Q, R i
	var S, T, V, W, X, A, Y, Z, aa, ab, ac, ad, ae, C, af, ag i
	_, _, _, _ = S, W, ad, af
	D = m.G0
	d = D - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	switch l1 + -1 {
	case 0:
		e = 5
		goto d
	case 1:
		goto i
	default:
	}
a:
	m.G0 = d + 32
	return
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if k == 0 {
		goto a
	}
	f = k
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if u(l2) < u(l) {
		n = f
		goto k
	}
	if u(l2) <= u(l) {
		goto l
	}
	n = f + 4
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o != 0 {
		f = o
		goto j
	}
	goto a
i:
	e = 4
	goto d
l:
	q = d + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = q
	Fn44266(m, d+24, l0+108, q, 9958345, d+20, d+19)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	if r == 0 {
		goto a
	}
	g = r + -1
	h = 0
	G = *I(p.Add(a, v(u(l0))+68))
	switch G + -2 {
	case 0, 1:
		goto m
	case 2:
		goto n
	default:
		c = h
	}
c:
	L = *I(p.Add(a, v(u(l0))+68))
	switch L + -1 {
	case 0:
		y = 2
		goto e
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
q:
	j = 5
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = j
	z = 1
	*B(p.Add(a, v(u(c))+16)) = b(z)
	if l1 != z {
		goto r
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(P)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(e))
	goto a
b:
	return
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4)))
	c = K
	goto c
n:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	t = *I(p.Add(a, v(u(l0))+312))
	if u((J-t)>>2) <= u(g) {
		c = h
		goto c
	}
	w = t
	goto g
m:
	H = *I(p.Add(a, v(u(l0))+100))
	s = *I(p.Add(a, v(u(l0))+96))
	if u(g) < u((H-s)>>2) {
		w = s
		goto g
	}
	c = h
	goto c
e:
	j = y
	goto f
s:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x<<2)), 11164184, 4)))
	y = O
	goto e
p:
	j = 4
	goto f
o:
	N = *I(p.Add(a, v(u(l0))+4))
	x = N + -1
	if u(x) < 3 {
		goto s
	}
	goto q
r:
	Q = *I(p.Add(a, v(u(l0))+68))
	switch Q + -2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(R)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(e))
	goto a
h:
	Y = *I(p.Add(a, v(u(d))+12))
	Z = Fn53374(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 76, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ad = Fn55685(m, l0, c+24, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	C = 0
	af = Fn55617(m, l0, 4, c, C, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
u:
	W = 0
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(A)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(e))
	if X != A {
		goto a
	}
	goto h
t:
	S = 0
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(V)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(e))
	if u(T+-1) < 2 {
		goto h
	}
	goto a
	goto a
}
func Fn55760(m *base.Module, l0 int32) {
	a := m.M
	var T, c, V, d, r, s, f, t, w, x, y, W, g, z, X, Y i
	var Z, A, B, C, n, e, D, o, q, b, E, F, G, H, aa, h i
	var K, ab, ac, ad, L, N, l, O, P, Q, ae, af, R, ag, ah, S i
	var ai, aj, ak, al, am, an, ao i
	var ap j
	_, _ = ag, an
	T = m.G0
	c = T - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 763
	*I(p.Add(a, v(u(c))+8)) = 503253
	ap = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ap
	Fn52839(m, l0+96, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = 0
i:
	r = l0 + 9040 + d*12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		goto c
	}
	f = s
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	w = *I(p.Add(a, v(u(l0))+224))
	if u(w) <= u(t) {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	y = 12
	W = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = x + t*y
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 184, 4)))
	if u(f) < u(X) {
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z+Y*264+-80)), 0, 4)))
	if u(Z+W) <= u(f) {
		goto e
	}
	B = 1
l:
	if B != 0 {
		goto m
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	if C != 0 {
		f = C
		goto j
	}
c:
	S = d + 1
	if S != 6 {
		d = S
		goto i
	}
	ai = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(96), 4))), u(ai))
	aj = base.AtomicLoad32_8u(m, l0, i(124))
	if aj != 1 {
		goto n
	}
	ak = 0
	base.AtomicStore32_8(m, l0, i(124), ak)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn57688(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[13])) = ao + 1
n:
	m.G0 = c + 16
	return
a:
	return
m:
	n = i(1024) << (uint(d) % 32)
	e = f
o:
	if n&e != 0 {
		goto p
	}
	D = n
q:
	o = e + D
	q = e
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 156, 4)))
	if b == 0 {
		goto r
	}
	E = *I(p.Add(a, v(u(l0))+228))
	F = *I(p.Add(a, v(u(l0))+224))
	if u(F) <= u(E) {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	H = 12
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	h = G + E*H
s:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 184, 4)))
	if u(b) < u(ab) {
		goto g
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(K+ac*264+-80)), 0, 4)))
	if u(ad+aa) <= u(b) {
		goto g
	}
	N = 1
t:
	if N == 0 {
		q = b
		goto f
	}
	if o == b {
		q = b
		goto f
	}
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 34, 4)))
	O = 24
	P = 65280
	Q = 8
	if l<<(uint(O)%32)|l&P<<(uint(Q)%32)|(i(u(l)>>(uint(Q)%32))&P|i(u(l)>>(uint(O)%32))) != -16 {
		goto h
	}
	ae = *I(p.Add(a, u(o)))
	if ae != d {
		goto h
	}
	Fn55756(m, r, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 34, 4))) = -1
	R = 1
	ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0+280+d*24, i(0), 4))), base.Ui32(R)))
	Fn55757(m, l0, e, d, R)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	if b != 0 {
		e = b
		goto o
	}
	goto c
d:
	B = 0
	goto l
e:
	A = g + 12
	if u(A) < u(x+w*y) {
		g = A
		goto k
	}
	goto d
p:
	D = 0 - n
	goto q
b:
	N = 0
	goto t
g:
	L = h + 12
	if u(L) < u(G+F*H) {
		h = L
		goto s
	}
	goto b
	goto b
}
func Fn55900(m *base.Module, l0 int32) {
	a := m.M
	var n, b, o, c, j, h, k, q, l, r, d, s, t, w, e, x i
	var y, z, f, A, B, C, D, g, E, F, G i
	_, _, _, _ = t, y, B, F
	n = m.G0
	b = n - 656
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, u(l0)))
	j = c + i(u(c)>>12) + i(u(c)>>14) + i(u(c)>>25) + 13
	if u(j) < u(c) {
		goto b
	}
	h = j
c:
	k = Fn9055(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 652, 4))) = h
	l = Fn66509(m, k, b+652, o, c, 6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l + 5 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	}
	g = Fn52838(m, b+12, 1, 13259)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 4))) = 76
	*I(p.Add(a, v(u(g))+152)) = 339808
	*I(p.Add(a, u(g))) = 11200404
	F = Fn59017(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = -1
	goto c
a:
	return
d:
	D = *I(p.Add(a, v(u(b))+652))
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = b + 656
	return
g:
	f = Fn52838(m, b+172, 1, 13258)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = 68
	*I(p.Add(a, v(u(f))+152)) = 339808
	*I(p.Add(a, u(f))) = 11200404
	B = Fn59017(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = Fn52838(m, b+332, 1, 13257)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4))) = 64
	*I(p.Add(a, v(u(e))+152)) = 339808
	*I(p.Add(a, u(e))) = 11200404
	y = Fn59017(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = Fn52838(m, b+492, 1, 13256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = 60
	*I(p.Add(a, v(u(d))+152)) = 339808
	*I(p.Add(a, u(d))) = 11200404
	t = Fn59017(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55981(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11169676), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18409876, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23532, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18409896, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23533, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18409908, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23534, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18409920, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23535, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18409932, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23536, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18409944, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23537, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18409956, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23538, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18409968, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23539, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn56155(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11169868), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18410016, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23542, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18410036, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23543, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18410048, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23544, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18410060, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23545, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18410072, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23546, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18410084, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23547, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18410096, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23548, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18410108, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23549, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn56322(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11171112), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18410120, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23708, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18410140, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23709, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18410152, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23710, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18410164, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23711, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18410176, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23712, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18410188, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23713, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18410200, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23714, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18410212, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23715, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn56344(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11171980), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18410224, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23742, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18410244, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23743, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18410256, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23744, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18410268, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23745, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18410280, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23746, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18410292, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23747, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18410304, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23748, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18410316, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23749, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn56585(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11172952), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18410656, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23833, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18410676, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23834, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18410688, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23835, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18410700, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23836, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18410712, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23837, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18410724, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23838, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18410736, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23839, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18410748, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23840, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn56889(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11175748), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18411200, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23883, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18411220, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23884, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18411232, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23885, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18411244, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23886, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18411256, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23887, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18411268, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23888, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18411280, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23889, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18411292, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23890, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn56971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, c, o, Q, R, S, T, q, b, r, U, V, W, X, f, Y i
	var s, t, w, Z, aa, ab, ac, ad, ae, x, y, z, af i
	var h, l, A, e, d, C, g, D, E, F, G, H, K, L, n, ag j
	var N, O, ah j
	P = m.G0
	c = P - 48
	m.G0 = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 98376, 4)))
	Fn52871(m, c+24, Q+16, c+47)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	A = 0
	e = 4294967295
	d = 32
	C = j(v(h) >> (uint(d) % 64))
	g = h&e*1048577 + C ^ 1653893711
	D = j(v(g) >> (uint(d) % 64))
	E = j(v(l) >> (uint(d) % 64))
	F = g & e
	G = l & e
	H = F * G
	K = j(v(H)>>(uint(d)%64)) + F*E
	L = K&e + D*G
	*J(p.Add(a, v(u(c))+8)) = A*l + A*g + D*E + j(v(K)>>(uint(d)%64)) + j(v(L)>>(uint(d)%64))
	*J(p.Add(a, u(c))) = L<<(uint(d)%64) | H&e
	S = *I(p.Add(a, v(u(o))+v(k[14])))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 40, 4)))
	n = *J(p.Add(a, v(u(c))+24))
	ag = *J(p.Add(a, v(u(c))+8))
	N = g - n*ag
	if v(N) < v(n) {
		goto c
	}
	O = n
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(T+base.I32_wrap_i64(N-O)<<2)), 0, 4)))
	if q == 0 {
		goto e
	}
	b = q
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if U != base.I32_wrap_i64(h) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if V != base.I32_wrap_i64(C) {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if u(W) <= u(l3) {
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l3)>>3))), 56, 1))))
	if i(1)<<(uint(l3&7)%32)&X == 0 {
		goto a
	}
	f = *I(p.Add(a, u(b)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 1))))
	if Y != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if s&2048 != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 412, 1))))
	if Z != 0 {
		goto a
	}
	ah = *J(p.Add(a, v(u(w))+8))
	if 18446744069414584319 < v(ah) {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	if 1 < u(aa) {
		x = f
		y = s
		z = t
		goto g
	}
	ab = base.AtomicLoad32_8u(m, f, i(196))
	if ab != 1 {
		goto a
	}
	ac = *I(p.Add(a, u(b)))
	ad = *I(p.Add(a, v(u(b))+12))
	ae = *I(p.Add(a, v(u(b))+48))
	x = ac
	y = ae
	z = ad
g:
	Fn56964(m, y&15|544, l0, l2, z, x, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
a:
	if r != 0 {
		b = r
		goto f
	}
e:
	m.G0 = c + 48
	return
b:
	return
c:
	O = 0
	goto d
}
func Fn57122(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, w, r, c, s, x, g, y, d, z, A, t, B, h, l, n j
	var o, q, C, e j
	var D, b, E, F, G, H, K, L, N, O, P, Q, R, S i
	_ = P
	f = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	E = base.AtomicLoad32_8u(m, l0, i(2745))
	if E != 1 {
		e = f
		goto b
	}
	Fn57118(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 720
	*I(p.Add(a, v(u(b))+8)) = 510257
	w = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = w
	Fn52839(m, l0+2688, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2728, 8)))
	c = *J(p.Add(a, v(u(l0))+2720))
	H = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(H))
	K = base.AtomicLoad32_8u(m, l0, i(2716))
	if K != 1 {
		goto c
	}
	L = 0
	base.AtomicStore32_8(m, l0, i(2716), L)
	N = *I(p.Add(a, v(u(l0))+2692))
	Fn57688(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[13])) = Q + 1
c:
	s = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < s {
		g = s
		goto d
	}
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	g = x
d:
	y = base.I64_div_u_s(g, j(496))
	d = g + y<<4 + 12
	if v(d) < v(c) {
		goto e
	}
	if d == c {
		e = f
		goto b
	}
	z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2760), 8)))))
	A = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2776), 8)))))
	t = z + A
	B = base.I64_div_u_s(t, j(496))
	h = d + t + B<<4 + 12
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1704), 8)))))
	if v(h-c) <= v(l) {
		n = c
		goto f
	}
	if v(h) <= v(l) {
		goto g
	}
	n = h - l
f:
	if v(n) < v(r) {
		goto h
	}
	o = n
i:
	if v(o) < v(d) {
		goto j
	}
	q = d
k:
	if v(q) <= v(c) {
		e = f
		goto b
	}
	C = j(*U(p.Add(a, v(u(l0))+384)))
	e = q + C
b:
	m.G0 = b + 16
	return e
g:
	Fn58989(m, 426982, 510257, 740)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 260119, 510257, 729)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	o = r
	goto i
j:
	q = o
	goto k
}
func Fn57191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, w, h, x, e, y, n, o, z, A, l, C, f, D, q i
	var E, F, G, H, J, K, L, N, O, P, r, Q, R, S, g, T i
	var s, U, V, W, X, Y, Z, aa, ab, ac, d i
	var ad, ae j
	_, _, _, _, _, _, _, _ = E, G, K, N, U, W, Z, ab
	t = m.G0
	c = t - 160
	m.G0 = c
	w = m.G1
	h = w + 520
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	e = 10
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if y != 0 {
		d = e
		goto b
	}
	if x&1 != 0 {
		d = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	o = base.I32_rotl(n+-512, i(23))
	if 7 < u(o) {
		goto c
	}
	if i(1)<<(uint(o)%32)&139 == 0 {
		goto c
	}
	if n != 4096 {
		d = e
		goto b
	}
c:
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if z != 0 {
		d = e
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 4 < u(A) {
		d = e
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+v(k[15])))
	C = i(*B(p.Add(a, k[16])))
	if C != 1 {
		goto f
	}
	f = Fn52838(m, c+8, 3, 12485)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	q = f + 4
	E = Fn9639(m, q, 1549436, 41)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = Fn8123(m, q, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	N = Fn59015(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	P = 1
	*B(p.Add(a, u(h))) = b(P)
	r = Fn57190(m, c, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	*B(p.Add(a, u(h))) = b(R)
	S = i(*B(p.Add(a, k[16])))
	if S != 1 {
		d = r
		goto b
	}
	g = Fn52838(m, c+8, 3, 12486)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	s = g + 4
	U = Fn9639(m, s, 1549478, 39)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	W = Fn8123(m, s, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	ab = Fn59015(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = r
b:
	m.G0 = c + 160
	return d
a:
	return 0
d:
	J = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn59015(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
e:
	Y = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn59015(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
}
func Fn57193(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11177368), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18411540, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23922, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18411560, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23923, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18411572, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23924, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18411584, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23925, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18411596, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23926, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18411608, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23927, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18411620, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23928, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18411632, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23929, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn57294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, c, t, d, w, x, y, z, e, A, B i
	var C, D, f, E, F, G, g, h, k, H, J, K, L, N, O, P i
	var l i
	var Q, R j
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	Fn57278(m, b+28, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+24)) = 11178072
	*I(p.Add(a, v(u(b))+20)) = 23937
	r = *I(p.Add(a, v(u(b))+28))
	s = i(*S(p.Add(a, v(u(b))+39)))
	c = Fn9012(m, 12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, v(u(c))+4)) = b + 40
	*I(p.Add(a, v(u(b))+12)) = c
	if s < 0 {
		goto c
	}
	d = b + 28
d:
	w = Fn57597(m, d, b+12, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(b))+24))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if f == 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(b))+12))
	m.T0[f].(func(*base.Module, i))(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
f:
	g = *I(p.Add(a, u(l2)))
	h = *I(p.Add(a, v(u(l2))+4))
	k = 1
	Fn7904(m, g, h, 62-base.I32_clz((h-g)>>2)<<(uint(k)%32), k)
	a = m.M
	N = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < N {
		goto h
	}
	O = *I(p.Add(a, v(u(b))+28))
	P = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, O, P&2147483647)
	a = m.M
h:
	m.G0 = b + 48
	if w != 0 {
		goto i
	}
	l = 11
j:
	return l
b:
	return 0
a:
	H = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < J {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+28))
	L = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, K, L&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto b
e:
	y = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if e == 0 {
		goto l
	}
	A = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto m
	}
l:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
c:
	d = r
	goto d
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = 10
	goto j
}
func Fn57469(m *base.Module) {
	a := m.M
	var z, b, A, C, D, E, F, l, G, H, K, L, N, n, e, h i
	var o, f, q, r, s, t, w, O, x, P, c, g, Q, R, y, d i
	var S, T, V, W, X, Y, Z i
	var aa, ab j
	_, _ = Y, ab
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 777
	*I(p.Add(a, v(u(b))+8)) = 503985
	aa = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aa
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	Fn52839(m, A, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn57465(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if E != 0 {
		goto b
	}
	F = 0
	l = *I(p.Add(a, k[17]))
	if l == F {
		goto c
	}
	ab = Fn57690(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, k[18]))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 64, 4)))
	Fn57688(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = 0
	n = *I(p.Add(a, k[18]))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 176, 4)))
	if e == N {
		d = n
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if h == o {
		c = h
		g = e
		goto e
	}
	f = h
f:
	q = f + 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == 0 {
		goto g
	}
	Fn9058(m, r)
	a = m.M
	*I(p.Add(a, u(q))) = 0
g:
	s = f + 20
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		goto h
	}
	Fn9058(m, t)
	a = m.M
	*I(p.Add(a, u(s))) = 0
h:
	w = f + 24
	if w != o {
		f = w
		goto f
	}
	O = *I(p.Add(a, k[18]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 176, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	c = P
	g = x
e:
	if c == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn9018(m, c, Q-c)
	a = m.M
i:
	Fn9058(m, g)
	a = m.M
	R = 0
	y = *I(p.Add(a, k[18]))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 176, 4))) = R
	d = y
d:
	S = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(S))
	T = base.AtomicLoad32_8u(m, d, i(28))
	if T != 1 {
		goto j
	}
	V = 0
	base.AtomicStore32_8(m, d, i(28), V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[13])) = Z + 1
j:
	m.G0 = b + 16
	return
a:
	return
}
func Fn57871(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11193296), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18425472, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24044, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18425492, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24045, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18425504, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24046, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18425516, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24047, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18425528, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24048, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18425540, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24049, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18425552, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24050, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18425564, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24051, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58024(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11194064), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18425720, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24059, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18425740, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24060, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18425752, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24061, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18425764, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24062, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18425776, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24063, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18425788, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24064, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18425800, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24065, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18425812, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24066, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58069(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11194388), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18425824, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24080, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18425844, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24081, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18425856, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24082, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18425868, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24083, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18425880, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24084, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18425892, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24085, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18425904, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24086, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18425916, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24087, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58261(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11196128), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18426152, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24126, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18426172, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24127, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18426184, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24128, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18426196, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24129, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18426208, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24130, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18426220, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24131, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18426232, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24132, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18426244, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24133, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58378(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11197616), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18426344, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24152, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18426364, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24153, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18426376, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24154, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18426388, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24155, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18426400, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24156, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18426412, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24157, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18426424, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24158, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18426436, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24159, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58398(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11197828), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18426468, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24161, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18426488, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24162, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18426500, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24163, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18426512, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24164, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18426524, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24165, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18426536, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24166, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18426548, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24167, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18426560, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24168, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58413(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11197924), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18426572, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24169, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18426592, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24170, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18426604, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24171, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18426616, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24172, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18426628, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24173, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18426640, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24174, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18426652, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24175, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18426664, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24176, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, n, o, f, A, c, C, q, D, E, F, G, K, L, g i
	var h, N, O, P, Q, R, S, T, r, s, k, U, l, V, W, t i
	var X, w, Y, x, d, Z, aa, y, e i
	var ab j
	z = m.G0
	b = z - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if n == 0 {
		goto e
	}
	o = n
	f = 0
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	c = A + f
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+41)), 0, 1))))
	if C&32 != 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	if q != -1 {
		g = q
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if 0 <= D {
		goto h
	}
	g = -1
c:
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	N = Fn57961(m, l0, l1, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < P {
		goto i
	}
	Q = Fn57959(m, l0, l1, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		s = -1
		goto j
	}
i:
	S = Fn57960(m, l0, l1, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto k
	}
	r = N
l:
	s = r
j:
	k = 1
	if s != g {
		e = k
		goto b
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))))
	if U&1 != 0 {
		e = k
		goto b
	}
	l = i(*H(p.Add(a, u(c))))
	if l0 == 0 {
		d = l
		goto d
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if V&4 == 0 {
		d = l
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	t = W + l*12
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 2))))
	if Y&4095 != 0 {
		goto m
	}
	x = w & 32767
n:
	d = x
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 156
	*I(p.Add(a, v(u(b))+8)) = 340804
	ab = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ab
	Fn57954(m, l0, l1, d, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12+d<<2)), 0, 4)))
	if aa&1073741824 != 0 {
		e = k
		goto b
	}
g:
	y = o + -1
	if y != 0 {
		o = y
		f = f + 96
		goto f
	}
e:
	e = 0
b:
	m.G0 = b + 16
	return e
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F*12)), 0, 4)))
	K = Fn53940(m, G, 0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		g = K
		goto c
	}
a:
	return 0
k:
	r = -2
	goto l
m:
	x = i(u(w) >> 16)
	goto n
}
func Fn58457(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11198020), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18426676, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24177, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18426696, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24178, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18426708, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24179, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18426720, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24180, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18426732, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24181, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18426744, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24182, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18426756, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24183, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18426768, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24184, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58472(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11198116), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18426780, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24185, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18426800, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24186, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18426812, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24187, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18426824, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24188, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18426836, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24189, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18426848, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24190, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18426860, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24191, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18426872, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24192, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, d, q, g, r, s, t, w, x, y, h, f, z, A, e i
	var C, D, l, E, F, n, G, H, K, L i
	var N, O, P j
	_, _, _ = z, C, K
	o = m.G0
	c = o - 16
	m.G0 = c
	base.MemoryFill(m, l0, i(0), i(72))
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(d))
	q = 536870912
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(q))
	base.AtomicStore32_8(m, l0, i(4), d)
	base.AtomicStore32_8(m, l0, i(5), d)
	N = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(8), 8))), v(N))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(d))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = d
	*I(p.Add(a, v(u(l0))+50)) = d
	g = 461562
	*I(p.Add(a, v(u(l0))+44)) = g
	*I(p.Add(a, v(u(l0))+40)) = g
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+32)) = O
	r = Fn57687(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = r
	t = Fn57687(m, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*B(p.Add(a, v(u(l0))+48)) = b(x)
	*I(p.Add(a, v(u(l0))+28)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 235
	*I(p.Add(a, v(u(c))+8)) = 503721
	P = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = P
	Fn52839(m, 18515164, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = h
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18515196, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = f
	if f == h {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4))) = l0
b:
	z = 0
	*I(p.Add(a, k[19])) = l0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515200, 4)))
	if A != 0 {
		goto c
	}
	*I(p.Add(a, k[20])) = l0
c:
	e = 0
	C = 18515204
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(18515204), 4)))))
	l = 1
	E = D + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18515204), 4))), u(E))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18515164), 4))), u(e))
	F = base.AtomicLoad32_8u(m, e, i(18515192))
	if F != l {
		goto d
	}
	n = 0
	base.AtomicStore32_8(m, n, i(18515192), n)
	G = *I(p.Add(a, k[21]))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, k[13]))
	*I(p.Add(a, k[13])) = L + 1
d:
	m.G0 = c + 16
	return
a:
	return
}
func Fn58798(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11199660), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18516484, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24241, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18516504, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24242, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18516516, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24243, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18516528, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24244, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18516540, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24245, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18516552, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24246, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18516564, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24247, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18516576, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24248, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58834(m *base.Module, l0 int64) {
	a := m.M
	var f, A, c, o, q, C, D, r, E, s, t, F, G, K, d, l i
	var g, w, x, L, N, O, y, z, P, Q, R, n, S, T, V, W i
	var X, Y, Z, aa, ab, ac, ad i
	var k, e, ae, af j
	_, _, _, _, _, _ = C, F, L, P, aa, ac
	f = 0
	A = m.G0
	c = A - 1168
	m.G0 = c
	o = c + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	q = c + 36
	*I(p.Add(a, u(o))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = q
	C = 28
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	r = 1
	E = D + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(E))
	s = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	t = c + 580
	*I(p.Add(a, u(s))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = t
	F = 572
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	K = G + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(K))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = f
	d = c + 16
	l = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	w = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(l)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	x = c + 580
	*I(p.Add(a, v(u(d))+548)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(w))) = x
	L = 556
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	O = N + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(O))
	*J(p.Add(a, u(d))) = e
	y = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	z = c + 36
	*I(p.Add(a, v(u(d))+4)) = z
	*I(p.Add(a, u(y))) = z
	P = 12
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	R = Q + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(R))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 8))) = 21474836480
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 78
	*I(p.Add(a, v(u(c))+1160)) = 500776
	ae = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = ae
	n = 0
	S = Fn53750(m, c+1152, 18514668, 2, n, n, c+8, c+16, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 184, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	Fn57542(m, V+W+-476, l0, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn57561(m, c+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ac = Fn53157(m, c+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	m.G0 = c + 1168
	return
a:
	Z = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = Fn53157(m, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
b:
	return
}
func Fn58978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, e, o, q, d, r, s, c, f, t, w i
	var x, y, z, A, C, D, E, F, G, H, K, L, N i
	var O j
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(i(u(k)>>4)) <= u(h) {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l
	n = *I(p.Add(a, v(u(l1))+180))
	*I(p.Add(a, v(u(b))+16)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 127
	*I(p.Add(a, v(u(b))+24)) = 501171
	O = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = O
	e = 0
	o = Fn53750(m, b+16, l1+184, 2, e, e, b+8, l3, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 58, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 59, 1))))
	c = d + r<<8 + s
	f = d + 56
	if l2 == 0 {
		goto d
	}
	Fn58965(m, l0, c, l1, l3, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn57541(m, f, 1, 2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return d
c:
	Fn58989(m, 792541, 510481, 1848)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*I(p.Add(a, v(u(l1))+8)) = 6
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	base.MemoryCopy(m, l1+24, x, i(140))
	y = *I(p.Add(a, v(u(l1))+164))
	*I(p.Add(a, v(u(l1))+164)) = y | 1
	Fn57541(m, f, 6, 2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l1))+164))
	Fn57541(m, c+20, A, 1, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l1))+24))
	Fn57541(m, c+46, D, 4, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l1))+28))
	Fn57541(m, c+50, F, 4, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l1))+32))
	Fn57541(m, c+54, H, 4, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn57543(m, c+58, l1+36, 128, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn58984(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11200068), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18516800, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24266, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18516820, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24267, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18516832, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24268, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18516844, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24269, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18516856, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24270, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18516868, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24271, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18516880, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24272, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18516892, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24273, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn59377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, e, f, h, A, n, C, D, E, d, F, o, G, H, J, q i
	var c, r, K, L, N, j, g, l, O, s, t, w, P, x, Q, y i
	var R, S, T i
	_, _, _, _ = K, P, Q, R
	z = m.G0
	e = l0 + 36
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	h = *I(p.Add(a, v(u(l0))+32))
	if f == h {
		d = h
		goto b
	}
	if f == e {
		d = h
		goto b
	}
	if f == 11206224 {
		goto c
	}
	A = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == A {
		goto e
	}
	C = *I(p.Add(a, k[22]))
	m.T0[n].(func(*base.Module, i, i))(m, C, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
c:
	E = *I(p.Add(a, v(u(l0))+32))
	d = E
b:
	if d == e {
		goto a
	}
	if d == 11206224 {
		goto a
	}
	F = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if o == F {
		goto f
	}
	G = *I(p.Add(a, k[22]))
	m.T0[o].(func(*base.Module, i, i))(m, G, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	c = l1 + 36
	if q == c {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	if r != c {
		j = q
		g = r
		goto h
	}
g:
	K = Fn9465(m, e, c)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	N = *I(p.Add(a, v(u(l1))+32))
	j = N
	g = L
h:
	if j == c {
		goto i
	}
	l = j
j:
	*I(p.Add(a, v(u(l0))+32)) = l
	O = *I(p.Add(a, v(u(l1))+32))
	if g == O {
		goto k
	}
	s = g
l:
	if g == c {
		goto m
	}
	t = s
n:
	*I(p.Add(a, v(u(l0))+196)) = t
	w = 4
	P = Fn9465(m, l0+w, l1+w)
	a = m.M
	x = 16
	Q = Fn9465(m, l0+x, l1+x)
	a = m.M
	y = 22
	R = Fn9465(m, l0+y, l1+y)
	a = m.M
	*I(p.Add(a, v(u(l1))+196)) = c
	*I(p.Add(a, v(u(l1))+32)) = c
	S = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l0))+28)) = S
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))) = b(T)
	return l0
f:
	Fn9058(m, d)
	a = m.M
	goto a
d:
	m.ExcPending = 0
	m.G0 = z
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9058(m, f)
	a = m.M
	goto c
o:
	return 0
i:
	l = e
	goto j
k:
	s = l
	goto l
m:
	t = e
	goto n
}
func Fn60028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, w, g, c, h, x, f, y, k, z, d, A, l, C, D, E i
	var n, F, G, H, K, L, N, o, e, O, P, Q, R, S, T, U i
	var V, W, X, Y, Z, q, aa, ab, r, s i
	var ac, ad, ae j
	_, _, _, _, _ = K, P, S, V, Y
	t = l5
	w = 0
	g = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 0
	c = l0 + 24
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(w)
	*I(p.Add(a, v(u(c))+4)) = 40
	*I(p.Add(a, u(c))) = l0 + 33
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = h
	x = *I(p.Add(a, v(u(l0))+24))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(h)
	f = l0 + 80
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))) = b(y)
	*I(p.Add(a, v(u(f))+4)) = 40
	*I(p.Add(a, u(f))) = l0 + 89
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = k
	z = *I(p.Add(a, v(u(l0))+80))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(k)
	d = l0 + 136
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(A)
	*I(p.Add(a, v(u(d))+4)) = 40
	*I(p.Add(a, u(d))) = l0 + 145
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = l
	C = *I(p.Add(a, v(u(l0))+136))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(l)
	if l1 != 0 {
		n = l1
		goto c
	}
	D = Fn59479(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = D
c:
	*I(p.Add(a, u(l0))) = n
	if l2 == 0 {
		goto d
	}
	F = Fn59302(m, d, 47, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9478(m, l2)
	a = m.M
	K = Fn59301(m, F, l2, H, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = Fn9478(m, l3)
	a = m.M
	o = Fn9485(m, l3, 47, N+1)
	a = m.M
	if o != 0 {
		goto e
	}
	e = l3
f:
	*I(p.Add(a, v(u(l0))+8)) = e
	O = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, v(u(l0))+20)) = O
	if e == l3 {
		q = l0
		goto g
	}
	P = Fn59301(m, c, l3, e-l3, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = c
g:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aa
	if l4 != 0 {
		goto h
	}
	r = 0
	s = 9359917
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))) = b(t)
	*I(p.Add(a, v(u(l0))+16)) = r
	*I(p.Add(a, v(u(l0))+12)) = s
	return l0
j:
	X = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Y = Fn59114(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
b:
	return 0
k:
	U = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	V = Fn59114(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto j
a:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	S = Fn59114(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto k
e:
	e = o + 1
	goto f
h:
	ab = Fn9478(m, l4)
	a = m.M
	r = ab
	s = l4
	goto i
}
func Fn60229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, f, g, l, c, d, w, x, y, z, A, B, C i
	var e, n, o, D, q, E, F, G, h, H, J, K, L, N, k, O i
	var P, Q, R, S i
	var U, V j
	_, _, _ = t, L, R
	r = m.G0
	b = r - 112
	m.G0 = b
	if u(l2+-72) < 4294967289 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < s {
		goto b
	}
	t = base.B2i32(l2 == 71)
	if l2 == 71 {
		goto e
	}
	f = l2
f:
	if l2 == 71 {
		goto g
	}
	g = l2
h:
	if u(g) < u(f) {
		goto b
	}
	l = b + 36
	c = f
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2+(l0+8)+-260)), 0, 4)))
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	w = Fn60230(m, b+12, b+8, 0, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	*I(p.Add(a, u(b))) = d
k:
	z = Fn60231(m, w, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		goto l
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	e = i(*T(p.Add(a, v(u(b))+40)))
	if e&2 != 0 {
		goto m
	}
	n = C
n:
	if e&17 != 0 {
		goto o
	}
	o = n
p:
	D = *I(p.Add(a, v(u(b))+44))
	if e < 0 {
		goto q
	}
	q = e >> 5
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	m.T0[E].(func(*base.Module, i, i, i))(m, B, o, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	goto k
b:
	m.G0 = b + 112
	return
e:
	f = 65
	goto f
g:
	g = 70
	goto h
c:
	if c != g {
		c = c + 1
		goto i
	}
	goto b
j:
	y = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
a:
	return
l:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if k == 0 {
		goto s
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
s:
	R = Fn60353(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
d:
	G = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if h == 0 {
		goto t
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	m.T0[J].(func(*base.Module, i))(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
t:
	L = Fn60353(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
m:
	n = b + 42
	goto n
o:
	o = 0
	goto p
q:
	q = D
	goto r
}
func Fn61001(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, C, o, D, E, h, e, k, F, f, q, r, G, K i
	var g, L, N, O, P, Q, s, l, t, w, x, R, S, T, U, V i
	var y, W, X, z, Y, Z, A, aa, ab, n i
	var ac j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	d = b + 12
	C = *I(p.Add(a, v(u(c))+48))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if o == 255 {
		goto c
	}
	h = o + 1
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	k = d + h
	F = *I(p.Add(a, u(b)))
	if F == 0 {
		goto e
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 358, 2))))
	q = 1
	r = *I(p.Add(a, v(u(c))+60))
	G = Fn61000(m, l0, r, d, -1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if G != 0 {
		n = q
		goto b
	}
	g = h + f + b + 12
f:
	L = *I(p.Add(a, u(b)))
	if u(g) < u(L) {
		goto g
	}
	return 0
c:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 13, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	h = D<<8 | E + 3
	goto d
b:
	return n
e:
	P = Fn61002(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+8))
	l = 0 - s
	t = 65280
	w = 8
	x = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = l&t<<(uint(w)%32) - s<<(uint(x)%32) | (i(u(l)>>(uint(w)%32))&t | i(u(l)>>(uint(x)%32)))
	R = *I(p.Add(a, v(u(c))+48))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	T = *I(p.Add(a, v(u(l0))+920))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(S+T<<3)), 0, 8)))
	Fn61159(m, R, k+4, ac)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 4)))
	y = *I(p.Add(a, v(u(l0))+920))
	*I(p.Add(a, v(u(l0))+952)) = V + y*68
	W = *I(p.Add(a, v(u(e))+124))
	*J(p.Add(a, base.MemoryEA(m, v(u(W+y<<3)), 0, 8))) = -1
	X = *I(p.Add(a, v(u(c))+64))
	z = 0
	Y = *I(p.Add(a, v(u(c))+52))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 136, 4)))
	A = X + (z-Z)*1052
	*I(p.Add(a, v(u(c))+60)) = A
	if P == z {
		goto h
	}
	return 1
a:
	return 0
g:
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, k, g, f)
i:
	N = Fn61000(m, l0, r, d, -1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		g = g + f
		goto f
	}
	n = q
	goto b
h:
	aa = Fn61000(m, l0, A, d, -1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = aa
	goto b
}
func Fn64337(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, H, K, l, n, t, L, N, c, O, P, Q, R, S, T, V i
	var W, X, Y, w, Z, f, aa, x, ab, o, d, y, ac, z, e, A i
	var q, C, ad, D, E, ae, g, af, F, r, ag, ah, G, ai, s, aj i
	var ak i
	var al j
	_ = aa
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004480, 4)))
	*I(p.Add(a, v(u(l0))+v(k[23]))) = h
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004484, 4)))
	*I(p.Add(a, v(u(l0))+v(k[24]))) = H
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(K) <= u(h) {
		goto b
	}
	l = h
e:
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(l)>>6)&67108860, i(18574988), 4)))))
	if n == 0 {
		goto b
	}
	t = l & 255
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	if u(L) <= u(t) {
		goto b
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	c = N + t*3904
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if O&3 != 2 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+40))
	if c != P {
		goto f
	}
	Q = i(*B(p.Add(a, v(u(l0))+v(k[25]))))
	if Q&1 != 0 {
		goto g
	}
f:
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if R&3 != 2 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3752, 4)))
	if S == 0 {
		goto a
	}
	T = 1
	*B(p.Add(a, v(u(l0))+v(k[26]))) = b(T)
	V = *I(p.Add(a, v(u(l0))+24))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, l0+24, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto h
	}
	if X != 0 {
		goto a
	}
g:
	w = *I(p.Add(a, v(u(l0))+v(k[24])))
	Z = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	aa = base.B2i32(f < 0)
	if f < 0 {
		goto i
	}
	x = f
j:
	if u(x) <= u(w) {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto k
	}
	o = l0 + 64
l:
	if o == 0 {
		goto a
	}
	d = o + w*4592
	y = 134
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4584, 1))))
	if ac != 1 {
		r = y
		goto c
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	*J(p.Add(a, v(u(l0))+v(k[27]))) = al
	e = *I(p.Add(a, v(u(d))+68))
	A = 64
	if u(e) < u(A) {
		goto m
	}
	q = A
n:
	*I(p.Add(a, v(u(l0))+v(k[28]))) = q
	C = l0 + 1003368
	if e == 0 {
		D = q
		goto o
	}
	if e == 0 {
		goto p
	}
	base.MemoryCopy(m, C, d, e)
p:
	ad = *I(p.Add(a, v(u(l0))+v(k[28])))
	D = ad
o:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C+D)), 0, 1))) = b(E)
	ae = *I(p.Add(a, v(u(d))+1112))
	g = *I(p.Add(a, v(u(d))+1100))
	if g == E {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+1003440, d+72, g)
d:
	*I(p.Add(a, v(u(l0))+v(k[29]))) = ae
	*I(p.Add(a, v(u(l0))+v(k[30]))) = g
	if z&3 != 2 {
		r = y
		goto c
	}
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if z == af {
		goto q
	}
	F = 134
r:
	r = F
c:
	if r != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+v(k[23])))
	*I(p.Add(a, v(u(l0))+v(k[31]))) = ag
	ah = *I(p.Add(a, v(u(l0))+v(k[24])))
	*I(p.Add(a, v(u(l0))+v(k[32]))) = ah + 1
	return 0
b:
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 0
	ak = *I(p.Add(a, v(u(l0))+v(k[23])))
	*I(p.Add(a, v(u(l0))+v(k[23]))) = ak + 1
	return 137
a:
	G = 0
	*I(p.Add(a, v(u(l0))+v(k[24]))) = G
	ai = *I(p.Add(a, v(u(l0))+v(k[23])))
	s = ai + 1
	*I(p.Add(a, v(u(l0))+v(k[23]))) = s
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(18574848), 4)))))
	if u(s) < u(aj) {
		l = s
		goto e
	}
	goto b
h:
	return 0
i:
	x = Z
	goto j
k:
	o = ab
	goto l
m:
	q = e
	goto n
q:
	F = 0
	goto r
}
func Fn64507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, e, f, w, P, x, Q, c, y, R, S, T, U, z, A i
	var C, j, V, W, D, E, k, F, l, n, X, G, Y, o, J, g i
	var K, Z, q, aa, ab, r, L, N, O, ac, d i
	_ = ab
	s = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if t == 0 {
		d = s
		goto a
	}
	e = l0 + 404
	f = t
	w = e
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 4)))
	x = Fn64455(m, f+16, l1, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if x < 0 {
		goto d
	}
	c = f
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(x)>>29)&4)), 0, 4)))
	if y != 0 {
		f = y
		w = c
		goto c
	}
	if c == e {
		d = s
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = c
	R = 257
	*H(p.Add(a, u(l2))) = h(R)
	S = *I(p.Add(a, v(u(l0))+428))
	T = Fn64455(m, l1, c+16, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if -1 < T {
		goto f
	}
	if l3 != 0 {
		goto g
	}
	return 1
a:
	return d
b:
	return 0
d:
	c = w
	goto e
f:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 1))))
	if W != 0 {
		goto h
	}
	D = 0
	if l3 == D {
		d = D
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if E == 0 {
		goto i
	}
	k = E
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if F != 0 {
		k = F
		goto j
	}
	G = k
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = G
	Y = 257
	*H(p.Add(a, u(l3))) = h(Y)
	return 0
g:
	z = i(*B(p.Add(a, v(u(l2))+1)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))) = b(z)
	A = i(*B(p.Add(a, u(l2))))
	*B(p.Add(a, u(l3))) = b(A)
	C = 1
	if z != C {
		d = C
		goto a
	}
	if A&255 != 0 {
		goto l
	}
	j = 4
m:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2+j)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+j)), 0, 4))) = V
	return 1
l:
	j = 8
	goto m
h:
	o = 0
	if l3 == o {
		d = o
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if J == 0 {
		O = e
		goto n
	}
	g = J
	K = e
o:
	Z = *I(p.Add(a, v(u(l0))+428))
	q = Fn64455(m, l1, g+16, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = base.B2i32(q < 0)
	if q < 0 {
		goto p
	}
	r = K
q:
	if q < 0 {
		goto r
	}
	L = 4
s:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+L)), 0, 4)))
	if N != 0 {
		g = N
		K = r
		goto o
	}
	O = r
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = O
	ac = 257
	*H(p.Add(a, u(l3))) = h(ac)
	d = o
	goto a
i:
	l = c
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != X {
		l = n
		goto t
	}
	G = n
	goto k
p:
	r = g
	goto q
r:
	L = 0
	goto s
}
func Fn65633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, g, d, O, c, e, h, w, P, x, y, Q, z, A, B, k i
	var b, R, l, n, f, C, o, q, D, S, E, F, T, U, G, H i
	var K, V, W, X, L, r, s, Y, Z, t, aa, ab i
	var ac j
	N = m.G0
	g = N - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != O {
		t = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	w = 2
	P = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = P << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, h)
d:
	Q = *I(p.Add(a, v(u(l0))+4))
	z = Q
c:
	A = y + h
	*I(p.Add(a, v(u(l0))+8)) = A
	*I(p.Add(a, v(u(l0))+4)) = z + x
	t = A
a:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = aa
	ab = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = ab + 4
	m.G0 = g + 32
	return
b:
	B = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(B) % 32)
f:
	b = Fn65634(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	n = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if n != f {
		goto h
	}
	G = f
	H = n
	K = l
i:
	*I(p.Add(a, v(u(l0))+8)) = K
	*I(p.Add(a, v(u(b))+8)) = H
	ac = *J(p.Add(a, u(b)))
	V = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = V
	*I(p.Add(a, v(u(b))+4)) = G
	*J(p.Add(a, u(l0))) = ac
	W = *I(p.Add(a, v(u(l0))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = X
	*I(p.Add(a, v(u(b))+12)) = W
	L = *I(p.Add(a, v(u(b))+4))
	r = *I(p.Add(a, v(u(b))+8))
	if L == r {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = r + (L-r+3)&-4
j:
	s = *I(p.Add(a, u(b)))
	if s == 0 {
		goto k
	}
	Y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, s, Y-s)
	a = m.M
k:
	Z = *I(p.Add(a, v(u(l0))+8))
	t = Z
	goto a
e:
	k = B
	goto f
g:
	return
h:
	C = n - f
	o = f
	q = l
	D = C
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = S
	E = 4
	F = D + -4
	if F != 0 {
		o = o + E
		q = q + E
		D = F
		goto l
	}
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	G = U
	H = T
	K = l + C
	goto i
}
