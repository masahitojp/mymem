package p50

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p49"
	"sync/atomic"
	p "unsafe"
)

func Fn9657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var qE, b, c, e, E, b2, N, F, b3, e3, e4, e5, e6, e7, O, P i
	var b4, b5, e8, e9, fa, fb, fc, fd, b6, fe, ff, j, fg, fh, fi, fj i
	var fk, Q, R, b7, b8, fl, fm, fn, fo, fp, fq, b9, n, fr, fs, ft i
	var fu, fv, S, T, ca, cb, fw, fx, fy, fz, fA, fB, U, fC, fD, fE i
	var fF, fG, fH, fI, V, W, cc, cd, fJ, fK, fL, fM, fN, fO, ce, fP i
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, X, Y, cf, cg, f0, f1 i
	var f2, f3, f4, f5, ch, f6, f7, t, w, x, ci, f8, f9, ga, gb, gc i
	var Z, aa, cj, ck, gd, ge, gf, gg, gh, gi, cl, gj, gk, gl, gm, gn i
	var gp, gq, ab, ac, cm, cn, gr, gs, gt, gu, gv, gw, co, gx, gy, gz i
	var gA, gB, gC, gD, ad, ae, cp, cq, gE, gF, gG, gH, gI, gJ, cr, gK i
	var gL, gM, gN, gO, gP, gQ, af, ag, cs, ct, gR, gS, gT, gU, gV, gW i
	var cu, gX, gY, cv, gZ, G, cw, g0, cx, cy, cz, g1, g2, g3, g4, g5 i
	var ah, ai, cA, cB, g6, g7, g8, g9, ha, hb, cC, hc, aj, hd, he, hf i
	var hg, hh, hi, hj, hk, hl, ak, al, cD, cE, hm, hn, ho, hp, hq, hr i
	var cF, hs, ht, hu, hv, H, cG, hw, cH, cI, cJ, hx, hy, hz, hA, hB i
	var am, an, cK, cL, hC, hD, hE, hF, hG, hH, cM, hI, y, hJ, hK, hL i
	var hM, hN, hO, ao, ap, cN, cO, hP, hQ, hR, hS, hT, hU, cP, hV, hW i
	var cQ, z, hX, cR, hY, hZ, cS, aq, h0, h1, h2, h3, h4, h5, h6, ar i
	var as, cT, cU, h7, h8, h9, ia, ib, ic, at, id, ie, cV, ig, ih, ii i
	var ij, ik, il, au, av, cW, cX, im, in, io, ip, iq, ir, cY, is, aw i
	var cZ, c0, c1, it, c2, iu, iv, c3, ax, iw, ix, iy, iz, iA, iB, iC i
	var ay, az, c4, c5, iD, iE, iF, iG, iH, iI, aA, iJ, iK, c6, iL, iM i
	var iN, iO, iP, iQ, aB, aC, c7, c8, iR, iS, iT, iU, iV, iW, c9, iX i
	var qF, J, iY, qG, da, db, iZ, i0, i1, i2, i3, dc, i4, i5, i6, i7 i
	var i8, i9, ja, aD, aE, dd, de, jb, jc, jd, je, jf, jg, aF, jh, ji i
	var k, df, aG, jj, jk, qH, jl, jm, jn, jo, jp, jq, jr, aH, aI, dg i
	var dh, js, jt, ju, jv, jw, jx, di, jy, jz, dj, aJ, dk, dl, dm, jA i
	var jB, jC, jD, jE, jF, jG, jH, aK, aL, dn, do, jI, jJ, jK, jL, jM i
	var jN, dp, jO, h, d, jP, jQ, jR, jS, jT, aM, aN, dq, dr, jU, jV i
	var jW, jX, jY, jZ, ds, j0, j1, j2, j3, j4, aO, aP, dt, du, j5, j6 i
	var j7, j8, j9, ka, aQ, kb, kc, kd, ke, kf, kg, kh, aR, aS, dv, dw i
	var ki, kj, kk, kl, km, kn, dx, ko, kp, kq, kr, ks, kt, ku, kv, kw i
	var kx, ky, aT, aU, dy, dz, kz, kA, kB, kC, kD, kE, dA, kF, kG, f i
	var o, kH, kI, kJ, kK, kL, aV, aW, dB, dC, kM, kN, kO, kP, kQ, kR i
	var dD, q, kS, kT, kU, kV, kW, aX, aY, dE, dF, kX, kY, kZ, k0, k1 i
	var k2, aZ, k3, k4, k5, k6, k7, k8, k9, a0, a1, dG, dH, la, lb, lc i
	var ld, le, lf, dI, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, a2 i
	var a3, dJ, dK, lr, ls, lt, lu, lv, lw, dL, lx, ly, g, r, lz, lA i
	var lB, lC, lD, a4, a5, dM, dN, lE, lF, lG, lH, lI, lJ, dO, s, lK i
	var lL, lM, lN, lO, a6, a7, dP, dQ, lP, lQ, lR, lS, lT, lU, a8, lV i
	var lW, lX, lY, lZ, l4, l5, a9, ba, dR, dS, l6, l7, l8, l9, ma, mb i
	var dT, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, bb, bc, dU, dV i
	var mn, mo, mp, mq, mr, ms, dW, mt, mu, mv, mw, mx, my, mz, bd, be i
	var dX, dY, mA, mB, mC, mD, mE, mF, dZ, mG, mH, mI, mJ, mK, bf, bg i
	var d0, d1, mL, mM, mN, mO, mP, mQ, bh, mR, mS, mT, mU, mV, mW, mX i
	var bi, bj, d2, d3, mY, mZ, m0, m1, m2, m3, d4, m4, m5, m6, m7, m8 i
	var m9, na, nb, nc, nd, ne, bk, bl, d5, d6, nf, ng, nh, ni, nj, nk i
	var d7, nl, nm, nn, no, np, nq, nr, ns, nt, bm, bn, d8, d9, nu, nv i
	var nw, nx, ny, nz, ea, nA, nB, nC, nD, nE, bo, bp, eb, ec, nF, nG i
	var nH, nI, nJ, nK, bq, nL, nM, nN, nO, nP, nQ, nR, br, bs, ed, ee i
	var nS, nT, nU, nV, nW, nX, ef, nY, nZ, n0, n1, n2, n3, n4, n5, n6 i
	var n7, n8, bt, bu, eg, eh, n9, oa, ob, oc, od, oe, ei, of, og, bv i
	var oh, oi, oj, ok, ol, om, bw, bx, ej, ek, on, oo, op, oq, or, os i
	var el, ot, ou, ov, ow, ox, by, bz, em, en, oy, oz, oA, oB, oC, oD i
	var eo, A, oE, oF, oG, oH, oI, bA, bB, ep, eq, oJ, oK, oL, oM, oN i
	var oO, er, oP, es, oQ, oR, oS, oT, oU, bC, bD, et, eu, oV, oW, oX i
	var oY, oZ, o0, ev, C, o1, ew, o2, o3, o4, o5, o6, bE, bF, ex, ey i
	var o7, o8, o9, pa, pb, pc, ez, eA, bG, bH, pd, pe, pf, K, pg, ph i
	var pi, pj, pk, bI, bJ, eB, eC, pl, pm, pn, po, pp, pq, eD, pr, bK i
	var ps, pt, pu, pv, pw, bL, bM, eE, eF, px, py, pz, pA, pB, pC, eG i
	var eH, eI, pD, eJ, D, pE, pF, pG, pH, pI, bN, bO, eK, eL, pJ, pK i
	var pL, pM, pN, pO, eM, bP, eN, pP, pQ, pR, pS, pT, bQ, bR, eO, eP i
	var pU, pV, pW, pX, pY, pZ, eQ, p0, eR, p1, p2, p3, p4, p5, bS, bT i
	var eS, eT, p6, p7, p8, p9, qa, qb, eU, L, bU, bV, qc, qd, eV, bW i
	var qe, qf, qg, qh, qi, bX, bY, eW, eX, qj, qk, ql, qm, qn, qo, eY i
	var qp, bZ, qq, qr, qs, qt, qu, b0, b1, eZ, e0, qv, qw, qx, qy, qz i
	var qA, e1, l, qB, qC, qI, qD, e2 i
	qE = m.G0
	b = qE - 144
	m.G0 = b
	c = l0
	e = l1
	E = l2
	b2 = l3
ag:
	N = e - c
	F = base.I32_div_s(N, i(72))
	switch F {
	case 0, 1:
		goto a
	case 2:
		goto b4
	case 3:
		goto b5
	case 4:
		goto b6
	case 5:
		goto b7
	default:
	}
	if 1727 < N {
		goto b8
	}
	cv = c + 72
	gZ = base.B2i32(c == e) | base.B2i32(cv == e)
	if b2&1 == 0 {
		goto b9
	}
	if gZ != 0 {
		goto a
	}
	cw = cv
	cx = c
	cz = 0
	G = cw
	g0 = cx
	cy = cz
ca:
	g1 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	g2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g1)), 0, 1))))
	g3 = *I(p.Add(a, base.MemoryEA(m, v(u(g0)), 0, 4)))
	g4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g3)), 0, 1))))
	if (g2|g4)&255 == 0 {
		goto g
	}
	g5 = 1
	ah = g2
	ai = g4
	cA = g1 + g5
	cB = g3 + g5
cb:
	g6 = base.I32_extend8_s(ah)
	g7 = base.I32_extend8_s(ai)
	if g7 <= g6 {
		goto cc
	}
	g8 = 1
	if ai&255 != 95 {
		cC = g8
		goto a9
	}
	if ah&255 == 45 {
		goto ah
	}
	cC = g8
a9:
	if cC == 0 {
		goto cd
	}
	hc = 72
	base.MemoryCopy(m, b+hc, G, hc)
	aj = cy
ce:
	hd = c + aj
	he = 72
	base.MemoryCopy(m, hd+he, hd, he)
	if aj != 0 {
		goto cf
	}
	hs = c
cg:
	ht = 72
	base.MemoryCopy(m, hs, b+ht, ht)
cd:
	hu = 72
	hv = G + hu
	if hv != e {
		cw = hv
		cx = G
		cz = cy + hu
		G = cw
		g0 = cx
		cy = cz
		goto ca
	}
a:
	m.G0 = b + 144
	return
ba:
	c = qD
	E = bv
	b2 = 0
	goto ag
b6:
	Fn9775(m, c, c+72, c+144, e+-72)
	a = m.M
	goto a
b7:
	t = c + 72
	w = c + 144
	x = c + 216
	Fn9775(m, c, t, w, x)
	a = m.M
	ci = e + -72
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	f9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f8)), 0, 1))))
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	gb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ga)), 0, 1))))
	if (f9|gb)&255 == 0 {
		goto h
	}
	gc = 1
	Z = f9
	aa = gb
	cj = f8 + gc
	ck = ga + gc
ch:
	gd = base.I32_extend8_s(Z)
	ge = base.I32_extend8_s(aa)
	if ge <= gd {
		goto ci
	}
	gf = 1
	if aa&255 != 95 {
		cl = gf
		goto bb
	}
	if Z&255 == 45 {
		goto ai
	}
	cl = gf
bb:
	if cl == 0 {
		goto a
	}
	gj = 72
	base.MemoryCopy(m, b+gj, x, gj)
	base.MemoryCopy(m, x, ci, i(72))
	gk = 72
	base.MemoryCopy(m, ci, b+gk, gk)
	gl = *I(p.Add(a, u(x)))
	gm = i(*B(p.Add(a, base.MemoryEA(m, v(u(gl)), 0, 1))))
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	gp = i(*B(p.Add(a, base.MemoryEA(m, v(u(gn)), 0, 1))))
	if (gm|gp)&255 == 0 {
		goto i
	}
	gq = 1
	ab = gm
	ac = gp
	cm = gl + gq
	cn = gn + gq
cj:
	gr = base.I32_extend8_s(ab)
	gs = base.I32_extend8_s(ac)
	if gs <= gr {
		goto ck
	}
	gt = 1
	if ac&255 != 95 {
		co = gt
		goto bc
	}
	if ab&255 == 45 {
		goto aj
	}
	co = gt
bc:
	if co == 0 {
		goto a
	}
	gx = 72
	base.MemoryCopy(m, b+gx, w, gx)
	base.MemoryCopy(m, w, x, i(72))
	gy = 72
	base.MemoryCopy(m, x, b+gy, gy)
	gz = *I(p.Add(a, u(w)))
	gA = i(*B(p.Add(a, base.MemoryEA(m, v(u(gz)), 0, 1))))
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	gC = i(*B(p.Add(a, base.MemoryEA(m, v(u(gB)), 0, 1))))
	if (gA|gC)&255 == 0 {
		goto j
	}
	gD = 1
	ad = gA
	ae = gC
	cp = gz + gD
	cq = gB + gD
cl:
	gE = base.I32_extend8_s(ad)
	gF = base.I32_extend8_s(ae)
	if gF <= gE {
		goto cm
	}
	gG = 1
	if ae&255 != 95 {
		cr = gG
		goto bd
	}
	if ad&255 == 45 {
		goto ak
	}
	cr = gG
bd:
	if cr == 0 {
		goto a
	}
	gK = 72
	base.MemoryCopy(m, b+gK, t, gK)
	base.MemoryCopy(m, t, w, i(72))
	gL = 72
	base.MemoryCopy(m, w, b+gL, gL)
	gM = *I(p.Add(a, u(t)))
	gN = i(*B(p.Add(a, base.MemoryEA(m, v(u(gM)), 0, 1))))
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	gP = i(*B(p.Add(a, base.MemoryEA(m, v(u(gO)), 0, 1))))
	if (gN|gP)&255 == 0 {
		goto k
	}
	gQ = 1
	af = gN
	ag = gP
	cs = gM + gQ
	ct = gO + gQ
cn:
	gR = base.I32_extend8_s(af)
	gS = base.I32_extend8_s(ag)
	if gS <= gR {
		goto co
	}
	gT = 1
	if ag&255 != 95 {
		cu = gT
		goto be
	}
	if af&255 == 45 {
		goto al
	}
	cu = gT
be:
	if cu == 0 {
		goto a
	}
	gX = 72
	base.MemoryCopy(m, b+gX, c, gX)
	base.MemoryCopy(m, c, t, i(72))
	gY = 72
	base.MemoryCopy(m, t, b+gY, gY)
	goto a
b5:
	j = c + 72
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	fh = i(*B(p.Add(a, base.MemoryEA(m, v(u(fg)), 0, 1))))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fj = i(*B(p.Add(a, base.MemoryEA(m, v(u(fi)), 0, 1))))
	if (fh|fj)&255 == 0 {
		goto l
	}
	fk = 1
	Q = fh
	R = fj
	b7 = fg + fk
	b8 = fi + fk
cp:
	fl = base.I32_extend8_s(Q)
	fm = base.I32_extend8_s(R)
	if fm <= fl {
		goto cq
	}
	fn = 1
	if R&255 != 95 {
		b9 = fn
		goto bf
	}
	if Q&255 == 45 {
		goto am
	}
	b9 = fn
bf:
	n = e + -72
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	fs = i(*B(p.Add(a, base.MemoryEA(m, v(u(fr)), 0, 1))))
	ft = *I(p.Add(a, u(j)))
	fu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 1))))
	if (fs|fu)&255 == 0 {
		goto m
	}
	fv = 1
	S = fs
	T = fu
	ca = fr + fv
	cb = ft + fv
cr:
	fw = base.I32_extend8_s(S)
	fx = base.I32_extend8_s(T)
	if fx <= fw {
		goto cs
	}
	fy = 1
	if T&255 != 95 {
		U = fy
		goto bg
	}
	if S&255 == 45 {
		goto an
	}
	U = fy
bg:
	if b9 != 0 {
		goto ct
	}
	if U == 0 {
		goto a
	}
	fC = 72
	base.MemoryCopy(m, b+fC, j, fC)
	base.MemoryCopy(m, j, n, i(72))
	fD = 72
	base.MemoryCopy(m, n, b+fD, fD)
	fE = *I(p.Add(a, u(j)))
	fF = i(*B(p.Add(a, base.MemoryEA(m, v(u(fE)), 0, 1))))
	fG = *I(p.Add(a, u(c)))
	fH = i(*B(p.Add(a, base.MemoryEA(m, v(u(fG)), 0, 1))))
	if (fF|fH)&255 == 0 {
		goto n
	}
	fI = 1
	V = fF
	W = fH
	cc = fE + fI
	cd = fG + fI
cu:
	fJ = base.I32_extend8_s(V)
	fK = base.I32_extend8_s(W)
	if fK <= fJ {
		goto cv
	}
	fL = 1
	if W&255 != 95 {
		ce = fL
		goto bh
	}
	if V&255 == 45 {
		goto ao
	}
	ce = fL
bh:
	if ce == 0 {
		goto a
	}
	fP = 72
	base.MemoryCopy(m, b+fP, c, fP)
	base.MemoryCopy(m, c, j, i(72))
	fQ = 72
	base.MemoryCopy(m, j, b+fQ, fQ)
	goto a
b4:
	b3 = e + -72
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	e4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e3)), 0, 1))))
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e5)), 0, 1))))
	if (e4|e6)&255 == 0 {
		goto o
	}
	e7 = 1
	O = e4
	P = e6
	b4 = e3 + e7
	b5 = e5 + e7
cw:
	e8 = base.I32_extend8_s(O)
	e9 = base.I32_extend8_s(P)
	if e9 <= e8 {
		goto cx
	}
	fa = 1
	if P&255 != 95 {
		b6 = fa
		goto bi
	}
	if O&255 == 45 {
		goto ap
	}
	b6 = fa
bi:
	if b6 == 0 {
		goto a
	}
	fe = 72
	base.MemoryCopy(m, b+fe, c, fe)
	base.MemoryCopy(m, c, b3, i(72))
	ff = 72
	base.MemoryCopy(m, b3, b+ff, ff)
	goto a
o:
	b6 = 0
	goto bi
ap:
	fb = 1
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 1))))
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))))
	if (fc|fd)&255 != 0 {
		O = fc
		P = fd
		b4 = b4 + fb
		b5 = b5 + fb
		goto cw
	}
	goto o
cx:
	if e8 <= e9 {
		goto ap
	}
	if P&255 != 45 {
		goto o
	}
	if O&255 != 95 {
		goto o
	}
	goto ap
l:
	b9 = 0
	goto bf
am:
	fo = 1
	fp = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	fq = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 1))))
	if (fp|fq)&255 != 0 {
		Q = fp
		R = fq
		b7 = b7 + fo
		b8 = b8 + fo
		goto cp
	}
	goto l
cq:
	if fl <= fm {
		goto am
	}
	if R&255 != 45 {
		goto l
	}
	if Q&255 != 95 {
		goto l
	}
	goto am
m:
	U = 0
	goto bg
an:
	fz = 1
	fA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 1))))
	fB = i(*B(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 1))))
	if (fA|fB)&255 != 0 {
		S = fA
		T = fB
		ca = ca + fz
		cb = cb + fz
		goto cr
	}
	goto m
cs:
	if fw <= fx {
		goto an
	}
	if T&255 != 45 {
		goto m
	}
	if S&255 != 95 {
		goto m
	}
	goto an
ct:
	if U == 0 {
		goto cy
	}
	fR = 72
	base.MemoryCopy(m, b+fR, c, fR)
	base.MemoryCopy(m, c, n, i(72))
	fS = 72
	base.MemoryCopy(m, n, b+fS, fS)
	goto a
n:
	ce = 0
	goto bh
ao:
	fM = 1
	fN = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 1))))
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 1))))
	if (fN|fO)&255 != 0 {
		V = fN
		W = fO
		cc = cc + fM
		cd = cd + fM
		goto cu
	}
	goto n
cv:
	if fJ <= fK {
		goto ao
	}
	if W&255 != 45 {
		goto n
	}
	if V&255 != 95 {
		goto n
	}
	goto ao
cy:
	fT = 72
	base.MemoryCopy(m, b+fT, c, fT)
	base.MemoryCopy(m, c, j, i(72))
	fU = 72
	base.MemoryCopy(m, j, b+fU, fU)
	fV = *I(p.Add(a, u(n)))
	fW = i(*B(p.Add(a, base.MemoryEA(m, v(u(fV)), 0, 1))))
	fX = *I(p.Add(a, u(j)))
	fY = i(*B(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 1))))
	if (fW|fY)&255 == 0 {
		goto p
	}
	fZ = 1
	X = fW
	Y = fY
	cf = fV + fZ
	cg = fX + fZ
cz:
	f0 = base.I32_extend8_s(X)
	f1 = base.I32_extend8_s(Y)
	if f1 <= f0 {
		goto cA
	}
	f2 = 1
	if Y&255 != 95 {
		ch = f2
		goto bj
	}
	if X&255 == 45 {
		goto aq
	}
	ch = f2
bj:
	if ch == 0 {
		goto a
	}
	f6 = 72
	base.MemoryCopy(m, b+f6, j, f6)
	base.MemoryCopy(m, j, n, i(72))
	f7 = 72
	base.MemoryCopy(m, n, b+f7, f7)
	goto a
p:
	ch = 0
	goto bj
aq:
	f3 = 1
	f4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 1))))
	f5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))))
	if (f4|f5)&255 != 0 {
		X = f4
		Y = f5
		cf = cf + f3
		cg = cg + f3
		goto cz
	}
	goto p
cA:
	if f0 <= f1 {
		goto aq
	}
	if Y&255 != 45 {
		goto p
	}
	if X&255 != 95 {
		goto p
	}
	goto aq
h:
	cl = 0
	goto bb
ai:
	gg = 1
	gh = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 1))))
	gi = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 1))))
	if (gh|gi)&255 != 0 {
		Z = gh
		aa = gi
		cj = cj + gg
		ck = ck + gg
		goto ch
	}
	goto h
ci:
	if gd <= ge {
		goto ai
	}
	if aa&255 != 45 {
		goto h
	}
	if Z&255 != 95 {
		goto h
	}
	goto ai
i:
	co = 0
	goto bc
aj:
	gu = 1
	gv = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 1))))
	gw = i(*B(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 1))))
	if (gv|gw)&255 != 0 {
		ab = gv
		ac = gw
		cm = cm + gu
		cn = cn + gu
		goto cj
	}
	goto i
ck:
	if gr <= gs {
		goto aj
	}
	if ac&255 != 45 {
		goto i
	}
	if ab&255 != 95 {
		goto i
	}
	goto aj
j:
	cr = 0
	goto bd
ak:
	gH = 1
	gI = i(*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 1))))
	gJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 1))))
	if (gI|gJ)&255 != 0 {
		ad = gI
		ae = gJ
		cp = cp + gH
		cq = cq + gH
		goto cl
	}
	goto j
cm:
	if gE <= gF {
		goto ak
	}
	if ae&255 != 45 {
		goto j
	}
	if ad&255 != 95 {
		goto j
	}
	goto ak
k:
	cu = 0
	goto be
al:
	gU = 1
	gV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 1))))
	gW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 1))))
	if (gV|gW)&255 != 0 {
		af = gV
		ag = gW
		cs = cs + gU
		ct = ct + gU
		goto cn
	}
	goto k
co:
	if gR <= gS {
		goto al
	}
	if ag&255 != 45 {
		goto k
	}
	if af&255 != 95 {
		goto k
	}
	goto al
b8:
	if E != 0 {
		goto cB
	}
	if c == e {
		goto a
	}
	cQ = i(u(F+-2) >> 1)
	z = cQ
cC:
	if cQ < z {
		goto bk
	}
	hX = 72
	cR = c + z*hX
	hY = 1
	hZ = z << (uint(hY) % 32)
	cS = hZ | hY
	aq = c + cS*hX
	h0 = hZ + 2
	if F <= h0 {
		cV = aq
		ig = cS
		goto cD
	}
	h1 = aq + 72
	h2 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	h3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h2)), 0, 1))))
	h4 = *I(p.Add(a, base.MemoryEA(m, v(u(h1)), 0, 4)))
	h5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h4)), 0, 1))))
	if (h3|h5)&255 == 0 {
		goto q
	}
	h6 = 1
	ar = h3
	as = h5
	cT = h2 + h6
	cU = h4 + h6
cE:
	h7 = base.I32_extend8_s(ar)
	h8 = base.I32_extend8_s(as)
	if h8 <= h7 {
		goto cF
	}
	h9 = 1
	if as&255 != 95 {
		at = h9
		goto bl
	}
	if ar&255 == 45 {
		goto ar
	}
	at = h9
bl:
	if at != 0 {
		goto cG
	}
	id = aq
cH:
	if at != 0 {
		goto cI
	}
	ie = cS
cJ:
	cV = id
	ig = ie
cD:
	ih = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4)))
	ii = i(*B(p.Add(a, base.MemoryEA(m, v(u(ih)), 0, 1))))
	ij = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	ik = i(*B(p.Add(a, base.MemoryEA(m, v(u(ij)), 0, 1))))
	if (ii|ik)&255 == 0 {
		goto r
	}
	il = 1
	au = ii
	av = ik
	cW = ih + il
	cX = ij + il
cK:
	im = base.I32_extend8_s(au)
	in = base.I32_extend8_s(av)
	if in <= im {
		goto cL
	}
	io = 1
	if av&255 != 95 {
		cY = io
		goto bm
	}
	if au&255 == 45 {
		goto as
	}
	cY = io
bm:
	if cY != 0 {
		goto bk
	}
	is = 72
	base.MemoryCopy(m, b+is, cR, is)
	cZ = cV
	c1 = ig
	c2 = cR
	aw = cZ
	c0 = c1
	it = c2
cM:
	base.MemoryCopy(m, it, aw, i(72))
	if cQ < c0 {
		goto cN
	}
	iu = 1
	iv = c0 << (uint(iu) % 32)
	c3 = iv | iu
	ax = c + c3*72
	iw = iv + 2
	if F <= iw {
		c6 = ax
		iL = c3
		goto cO
	}
	ix = ax + 72
	iy = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	iz = i(*B(p.Add(a, base.MemoryEA(m, v(u(iy)), 0, 1))))
	iA = *I(p.Add(a, base.MemoryEA(m, v(u(ix)), 0, 4)))
	iB = i(*B(p.Add(a, base.MemoryEA(m, v(u(iA)), 0, 1))))
	if (iz|iB)&255 == 0 {
		goto s
	}
	iC = 1
	ay = iz
	az = iB
	c4 = iy + iC
	c5 = iA + iC
cP:
	iD = base.I32_extend8_s(ay)
	iE = base.I32_extend8_s(az)
	if iE <= iD {
		goto cQ
	}
	iF = 1
	if az&255 != 95 {
		aA = iF
		goto bn
	}
	if ay&255 == 45 {
		goto at
	}
	aA = iF
bn:
	if aA != 0 {
		goto cR
	}
	iJ = ax
cS:
	if aA != 0 {
		goto cT
	}
	iK = c3
cU:
	c6 = iJ
	iL = iK
cO:
	iM = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 4)))
	iN = i(*B(p.Add(a, base.MemoryEA(m, v(u(iM)), 0, 1))))
	iO = *I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4)))
	iP = i(*B(p.Add(a, base.MemoryEA(m, v(u(iO)), 0, 1))))
	if (iN|iP)&255 == 0 {
		goto t
	}
	iQ = 1
	aB = iN
	aC = iP
	c7 = iM + iQ
	c8 = iO + iQ
cV:
	iR = base.I32_extend8_s(aB)
	iS = base.I32_extend8_s(aC)
	if iS <= iR {
		goto cW
	}
	iT = 1
	if aC&255 != 95 {
		c9 = iT
		goto bo
	}
	if aB&255 == 45 {
		goto au
	}
	c9 = iT
bo:
	if c9 == 0 {
		cZ = c6
		c1 = iL
		c2 = aw
		aw = cZ
		c0 = c1
		it = c2
		goto cM
	}
cN:
	iX = 72
	base.MemoryCopy(m, aw, b+iX, iX)
bk:
	if z != 0 {
		z = z + -1
		goto cC
	}
	qF = base.I32_div_u_s(N, i(72))
	J = qF
	iY = e
cX:
	base.MemoryCopy(m, b, c, i(72))
	qG = base.I32_div_s(J+-2, i(2))
	da = 0
	db = c
cY:
	iZ = 1
	i0 = da << (uint(iZ) % 32)
	i1 = i0 | iZ
	i2 = 72
	i3 = db + da*i2
	dc = i3 + i2
	i4 = i0 + 2
	if i4 < J {
		goto cZ
	}
	k = dc
	df = i1
c0:
	base.MemoryCopy(m, db, k, i(72))
	if df <= qG {
		da = df
		db = k
		goto cY
	}
	aG = iY + -72
	if k != aG {
		goto c1
	}
	base.MemoryCopy(m, k, b, i(72))
av:
	if 2 < J {
		J = J + -1
		iY = aG
		goto cX
	}
	goto a
b9:
	if gZ != 0 {
		goto a
	}
	cG = cv
	cH = c
	cJ = c + -72
	H = cG
	hw = cH
	cI = cJ
c2:
	hx = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	hy = i(*B(p.Add(a, base.MemoryEA(m, v(u(hx)), 0, 1))))
	hz = *I(p.Add(a, base.MemoryEA(m, v(u(hw)), 0, 4)))
	hA = i(*B(p.Add(a, base.MemoryEA(m, v(u(hz)), 0, 1))))
	if (hy|hA)&255 == 0 {
		goto u
	}
	hB = 1
	am = hy
	an = hA
	cK = hx + hB
	cL = hz + hB
c3:
	hC = base.I32_extend8_s(am)
	hD = base.I32_extend8_s(an)
	if hD <= hC {
		goto c4
	}
	hE = 1
	if an&255 != 95 {
		cM = hE
		goto bp
	}
	if am&255 == 45 {
		goto aw
	}
	cM = hE
bp:
	if cM == 0 {
		goto c5
	}
	hI = 72
	base.MemoryCopy(m, b+hI, H, hI)
	y = cI
c6:
	hJ = 72
	base.MemoryCopy(m, y+144, y+hJ, hJ)
	hK = *I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4)))
	hL = i(*B(p.Add(a, base.MemoryEA(m, v(u(hK)), 0, 1))))
	hM = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	hN = i(*B(p.Add(a, base.MemoryEA(m, v(u(hM)), 0, 1))))
	if (hL|hN)&255 == 0 {
		goto v
	}
	hO = 1
	ao = hL
	ap = hN
	cN = hK + hO
	cO = hM + hO
c7:
	hP = base.I32_extend8_s(ao)
	hQ = base.I32_extend8_s(ap)
	if hQ <= hP {
		goto c8
	}
	hR = 1
	if ap&255 != 95 {
		cP = hR
		goto bq
	}
	if ao&255 == 45 {
		goto ax
	}
	cP = hR
bq:
	if cP != 0 {
		y = y + -72
		goto c6
	}
	e2 = 72
	base.MemoryCopy(m, y+e2, b+e2, e2)
c5:
	hV = 72
	hW = H + hV
	if hW != e {
		cG = hW
		cH = H
		cJ = cI + hV
		H = cG
		hw = cH
		cI = cJ
		goto c2
	}
	goto a
g:
	cC = 0
	goto a9
ah:
	g9 = 1
	ha = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 1))))
	hb = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 1))))
	if (ha|hb)&255 != 0 {
		ah = ha
		ai = hb
		cA = cA + g9
		cB = cB + g9
		goto cb
	}
	goto g
cc:
	if g6 <= g7 {
		goto ah
	}
	if ai&255 != 45 {
		goto g
	}
	if ah&255 != 95 {
		goto g
	}
	goto ah
c9:
	hs = hg + 72
	goto cg
cf:
	hf = aj + -72
	hg = hf + c
	hh = *I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4)))
	hi = i(*B(p.Add(a, base.MemoryEA(m, v(u(hh)), 0, 1))))
	hj = *I(p.Add(a, base.MemoryEA(m, v(u(hg)), 0, 4)))
	hk = i(*B(p.Add(a, base.MemoryEA(m, v(u(hj)), 0, 1))))
	if (hi|hk)&255 == 0 {
		goto w
	}
	hl = 1
	ak = hi
	al = hk
	cD = hh + hl
	cE = hj + hl
da:
	hm = base.I32_extend8_s(ak)
	hn = base.I32_extend8_s(al)
	if hn <= hm {
		goto db
	}
	ho = 1
	if al&255 != 95 {
		cF = ho
		goto br
	}
	if ak&255 == 45 {
		goto ay
	}
	cF = ho
br:
	if cF != 0 {
		aj = hf
		goto ce
	}
	goto c9
w:
	cF = 0
	goto br
ay:
	hp = 1
	hq = i(*B(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 1))))
	hr = i(*B(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 1))))
	if (hq|hr)&255 != 0 {
		ak = hq
		al = hr
		cD = cD + hp
		cE = cE + hp
		goto da
	}
	goto w
db:
	if hm <= hn {
		goto ay
	}
	if al&255 != 45 {
		goto w
	}
	if ak&255 != 95 {
		goto w
	}
	goto ay
u:
	cM = 0
	goto bp
aw:
	hF = 1
	hG = i(*B(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 1))))
	hH = i(*B(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 1))))
	if (hG|hH)&255 != 0 {
		am = hG
		an = hH
		cK = cK + hF
		cL = cL + hF
		goto c3
	}
	goto u
c4:
	if hC <= hD {
		goto aw
	}
	if an&255 != 45 {
		goto u
	}
	if am&255 != 95 {
		goto u
	}
	goto aw
v:
	cP = 0
	goto bq
ax:
	hS = 1
	hT = i(*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 1))))
	hU = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 1))))
	if (hT|hU)&255 != 0 {
		ao = hT
		ap = hU
		cN = cN + hS
		cO = cO + hS
		goto c7
	}
	goto v
c8:
	if hP <= hQ {
		goto ax
	}
	if ap&255 != 45 {
		goto v
	}
	if ao&255 != 95 {
		goto v
	}
	goto ax
cB:
	h = e + -72
	d = c + i(u(F)>>1)*72
	if u(N) < 9217 {
		goto dc
	}
	jP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	jQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(jP)), 0, 1))))
	jR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	jS = i(*B(p.Add(a, base.MemoryEA(m, v(u(jR)), 0, 1))))
	if (jQ|jS)&255 == 0 {
		goto x
	}
	jT = 1
	aM = jQ
	aN = jS
	dq = jP + jT
	dr = jR + jT
dd:
	jU = base.I32_extend8_s(aM)
	jV = base.I32_extend8_s(aN)
	if jV <= jU {
		goto de
	}
	jW = 1
	if aN&255 != 95 {
		ds = jW
		goto bs
	}
	if aM&255 == 45 {
		goto az
	}
	ds = jW
bs:
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j0)), 0, 1))))
	j2 = *I(p.Add(a, u(d)))
	j3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j2)), 0, 1))))
	if (j1|j3)&255 == 0 {
		goto y
	}
	j4 = 1
	aO = j1
	aP = j3
	dt = j0 + j4
	du = j2 + j4
df:
	j5 = base.I32_extend8_s(aO)
	j6 = base.I32_extend8_s(aP)
	if j6 <= j5 {
		goto dg
	}
	j7 = 1
	if aP&255 != 95 {
		aQ = j7
		goto bt
	}
	if aO&255 == 45 {
		goto aA
	}
	aQ = j7
bt:
	if ds != 0 {
		goto dh
	}
	if aQ == 0 {
		goto c
	}
	kb = 72
	base.MemoryCopy(m, b+kb, d, kb)
	base.MemoryCopy(m, d, h, i(72))
	kc = 72
	base.MemoryCopy(m, h, b+kc, kc)
	kd = *I(p.Add(a, u(d)))
	ke = i(*B(p.Add(a, base.MemoryEA(m, v(u(kd)), 0, 1))))
	kf = *I(p.Add(a, u(c)))
	kg = i(*B(p.Add(a, base.MemoryEA(m, v(u(kf)), 0, 1))))
	if (ke|kg)&255 == 0 {
		goto z
	}
	kh = 1
	aR = ke
	aS = kg
	dv = kd + kh
	dw = kf + kh
di:
	ki = base.I32_extend8_s(aR)
	kj = base.I32_extend8_s(aS)
	if kj <= ki {
		goto dj
	}
	kk = 1
	if aS&255 != 95 {
		dx = kk
		goto bu
	}
	if aR&255 == 45 {
		goto aB
	}
	dx = kk
bu:
	if dx == 0 {
		goto c
	}
	ko = 72
	base.MemoryCopy(m, b+ko, c, ko)
	base.MemoryCopy(m, c, d, i(72))
	kp = 72
	base.MemoryCopy(m, d, b+kp, kp)
c:
	f = d + -72
	o = c + 72
	kH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	kI = i(*B(p.Add(a, base.MemoryEA(m, v(u(kH)), 0, 1))))
	kJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	kK = i(*B(p.Add(a, base.MemoryEA(m, v(u(kJ)), 0, 1))))
	if (kI|kK)&255 == 0 {
		goto A
	}
	kL = 1
	aV = kI
	aW = kK
	dB = kH + kL
	dC = kJ + kL
dk:
	kM = base.I32_extend8_s(aV)
	kN = base.I32_extend8_s(aW)
	if kN <= kM {
		goto dl
	}
	kO = 1
	if aW&255 != 95 {
		dD = kO
		goto bv
	}
	if aV&255 == 45 {
		goto aC
	}
	dD = kO
bv:
	q = e + -144
	kS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	kT = i(*B(p.Add(a, base.MemoryEA(m, v(u(kS)), 0, 1))))
	kU = *I(p.Add(a, u(f)))
	kV = i(*B(p.Add(a, base.MemoryEA(m, v(u(kU)), 0, 1))))
	if (kT|kV)&255 == 0 {
		goto B
	}
	kW = 1
	aX = kT
	aY = kV
	dE = kS + kW
	dF = kU + kW
dm:
	kX = base.I32_extend8_s(aX)
	kY = base.I32_extend8_s(aY)
	if kY <= kX {
		goto dn
	}
	kZ = 1
	if aY&255 != 95 {
		aZ = kZ
		goto bw
	}
	if aX&255 == 45 {
		goto aD
	}
	aZ = kZ
bw:
	if dD != 0 {
		goto do
	}
	if aZ == 0 {
		goto d
	}
	k3 = 72
	base.MemoryCopy(m, b+k3, f, k3)
	base.MemoryCopy(m, f, q, i(72))
	k4 = 72
	base.MemoryCopy(m, q, b+k4, k4)
	k5 = *I(p.Add(a, u(f)))
	k6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k5)), 0, 1))))
	k7 = *I(p.Add(a, u(o)))
	k8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k7)), 0, 1))))
	if (k6|k8)&255 == 0 {
		goto C
	}
	k9 = 1
	a0 = k6
	a1 = k8
	dG = k5 + k9
	dH = k7 + k9
dp:
	la = base.I32_extend8_s(a0)
	lb = base.I32_extend8_s(a1)
	if lb <= la {
		goto dq
	}
	lc = 1
	if a1&255 != 95 {
		dI = lc
		goto bx
	}
	if a0&255 == 45 {
		goto aE
	}
	dI = lc
bx:
	if dI == 0 {
		goto d
	}
	lg = 72
	base.MemoryCopy(m, b+lg, o, lg)
	base.MemoryCopy(m, o, f, i(72))
	lh = 72
	base.MemoryCopy(m, f, b+lh, lh)
d:
	g = d + 72
	r = c + 144
	lz = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	lA = i(*B(p.Add(a, base.MemoryEA(m, v(u(lz)), 0, 1))))
	lB = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	lC = i(*B(p.Add(a, base.MemoryEA(m, v(u(lB)), 0, 1))))
	if (lA|lC)&255 == 0 {
		goto D
	}
	lD = 1
	a4 = lA
	a5 = lC
	dM = lz + lD
	dN = lB + lD
dr:
	lE = base.I32_extend8_s(a4)
	lF = base.I32_extend8_s(a5)
	if lF <= lE {
		goto ds
	}
	lG = 1
	if a5&255 != 95 {
		dO = lG
		goto by
	}
	if a4&255 == 45 {
		goto aF
	}
	dO = lG
by:
	s = e + -216
	lK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	lL = i(*B(p.Add(a, base.MemoryEA(m, v(u(lK)), 0, 1))))
	lM = *I(p.Add(a, u(g)))
	lN = i(*B(p.Add(a, base.MemoryEA(m, v(u(lM)), 0, 1))))
	if (lL|lN)&255 == 0 {
		goto E
	}
	lO = 1
	a6 = lL
	a7 = lN
	dP = lK + lO
	dQ = lM + lO
dt:
	lP = base.I32_extend8_s(a6)
	lQ = base.I32_extend8_s(a7)
	if lQ <= lP {
		goto du
	}
	lR = 1
	if a7&255 != 95 {
		a8 = lR
		goto bz
	}
	if a6&255 == 45 {
		goto aG
	}
	a8 = lR
bz:
	if dO != 0 {
		goto dv
	}
	if a8 == 0 {
		goto e
	}
	lV = 72
	base.MemoryCopy(m, b+lV, g, lV)
	base.MemoryCopy(m, g, s, i(72))
	lW = 72
	base.MemoryCopy(m, s, b+lW, lW)
	lX = *I(p.Add(a, u(g)))
	lY = i(*B(p.Add(a, base.MemoryEA(m, v(u(lX)), 0, 1))))
	lZ = *I(p.Add(a, u(r)))
	l4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(lZ)), 0, 1))))
	if (lY|l4)&255 == 0 {
		goto F
	}
	l5 = 1
	a9 = lY
	ba = l4
	dR = lX + l5
	dS = lZ + l5
dw:
	l6 = base.I32_extend8_s(a9)
	l7 = base.I32_extend8_s(ba)
	if l7 <= l6 {
		goto dx
	}
	l8 = 1
	if ba&255 != 95 {
		dT = l8
		goto bA
	}
	if a9&255 == 45 {
		goto aH
	}
	dT = l8
bA:
	if dT == 0 {
		goto e
	}
	mc = 72
	base.MemoryCopy(m, b+mc, r, mc)
	base.MemoryCopy(m, r, g, i(72))
	md = 72
	base.MemoryCopy(m, g, b+md, md)
e:
	mv = *I(p.Add(a, u(d)))
	mw = i(*B(p.Add(a, base.MemoryEA(m, v(u(mv)), 0, 1))))
	mx = *I(p.Add(a, u(f)))
	my = i(*B(p.Add(a, base.MemoryEA(m, v(u(mx)), 0, 1))))
	if (mw|my)&255 == 0 {
		goto G
	}
	mz = 1
	bd = mw
	be = my
	dX = mv + mz
	dY = mx + mz
dy:
	mA = base.I32_extend8_s(bd)
	mB = base.I32_extend8_s(be)
	if mB <= mA {
		goto dz
	}
	mC = 1
	if be&255 != 95 {
		dZ = mC
		goto bB
	}
	if bd&255 == 45 {
		goto aI
	}
	dZ = mC
bB:
	mG = *I(p.Add(a, u(g)))
	mH = i(*B(p.Add(a, base.MemoryEA(m, v(u(mG)), 0, 1))))
	mI = *I(p.Add(a, u(d)))
	mJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(mI)), 0, 1))))
	if (mH|mJ)&255 == 0 {
		goto H
	}
	mK = 1
	bf = mH
	bg = mJ
	d0 = mG + mK
	d1 = mI + mK
dA:
	mL = base.I32_extend8_s(bf)
	mM = base.I32_extend8_s(bg)
	if mM <= mL {
		goto dB
	}
	mN = 1
	if bg&255 != 95 {
		bh = mN
		goto bC
	}
	if bf&255 == 45 {
		goto aJ
	}
	bh = mN
bC:
	if dZ != 0 {
		goto dC
	}
	if bh == 0 {
		goto f
	}
	mR = 72
	base.MemoryCopy(m, b+mR, d, mR)
	base.MemoryCopy(m, d, g, i(72))
	mS = 72
	base.MemoryCopy(m, g, b+mS, mS)
	mT = *I(p.Add(a, u(d)))
	mU = i(*B(p.Add(a, base.MemoryEA(m, v(u(mT)), 0, 1))))
	mV = *I(p.Add(a, u(f)))
	mW = i(*B(p.Add(a, base.MemoryEA(m, v(u(mV)), 0, 1))))
	if (mU|mW)&255 == 0 {
		goto I
	}
	mX = 1
	bi = mU
	bj = mW
	d2 = mT + mX
	d3 = mV + mX
dD:
	mY = base.I32_extend8_s(bi)
	mZ = base.I32_extend8_s(bj)
	if mZ <= mY {
		goto dE
	}
	m0 = 1
	if bj&255 != 95 {
		d4 = m0
		goto bD
	}
	if bi&255 == 45 {
		goto aK
	}
	d4 = m0
bD:
	if d4 == 0 {
		goto f
	}
	m4 = 72
	base.MemoryCopy(m, b+m4, f, m4)
	base.MemoryCopy(m, f, d, i(72))
	m5 = 72
	base.MemoryCopy(m, d, b+m5, m5)
f:
	nn = 72
	base.MemoryCopy(m, b+nn, c, nn)
	base.MemoryCopy(m, c, d, i(72))
	no = 72
	base.MemoryCopy(m, d, b+no, no)
b:
	bv = E + -1
	oh = b2 & 1
	if oh != 0 {
		goto bE
	}
	oi = *I(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 4)))
	oj = i(*B(p.Add(a, base.MemoryEA(m, v(u(oi)), 0, 1))))
	ok = *I(p.Add(a, u(c)))
	ol = i(*B(p.Add(a, base.MemoryEA(m, v(u(ok)), 0, 1))))
	if (oj|ol)&255 == 0 {
		goto J
	}
	om = 1
	bw = oj
	bx = ol
	ej = oi + om
	ek = ok + om
dF:
	on = base.I32_extend8_s(bw)
	oo = base.I32_extend8_s(bx)
	if oo <= on {
		goto dG
	}
	op = 1
	if bx&255 != 95 {
		el = op
		goto bF
	}
	if bw&255 == 45 {
		goto aL
	}
	el = op
bF:
	if el != 0 {
		goto bE
	}
	base.MemoryCopy(m, b, c, i(72))
	ot = *I(p.Add(a, u(c)))
	ou = i(*B(p.Add(a, base.MemoryEA(m, v(u(ot)), 0, 1))))
	ov = *I(p.Add(a, u(h)))
	ow = i(*B(p.Add(a, base.MemoryEA(m, v(u(ov)), 0, 1))))
	if (ou|ow)&255 == 0 {
		goto K
	}
	ox = 1
	by = ou
	bz = ow
	em = ot + ox
	en = ov + ox
dH:
	oy = base.I32_extend8_s(by)
	oz = base.I32_extend8_s(bz)
	if oz <= oy {
		goto dI
	}
	oA = 1
	if bz&255 != 95 {
		eo = oA
		goto bG
	}
	if by&255 == 45 {
		goto aM
	}
	eo = oA
bG:
	if eo != 0 {
		goto dJ
	}
	A = c + 72
dK:
	if u(e) <= u(A) {
		C = A
		goto bH
	}
	oE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	oF = i(*B(p.Add(a, base.MemoryEA(m, v(u(oE)), 0, 1))))
	oG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	oH = i(*B(p.Add(a, base.MemoryEA(m, v(u(oG)), 0, 1))))
	if (oF|oH)&255 == 0 {
		goto L
	}
	oI = 1
	bA = oF
	bB = oH
	ep = oE + oI
	eq = oG + oI
dL:
	oJ = base.I32_extend8_s(bA)
	oK = base.I32_extend8_s(bB)
	if oK <= oJ {
		goto dM
	}
	oL = 1
	if bB&255 != 95 {
		er = oL
		goto bI
	}
	if bA&255 == 45 {
		goto aN
	}
	er = oL
bI:
	if er == 0 {
		A = A + 72
		goto dK
	}
	C = A
bH:
	if u(e) <= u(C) {
		eA = e
		goto dN
	}
	o1 = e
dO:
	ew = o1 + -72
	o2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o2)), 0, 1))))
	o4 = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 0, 4)))
	o5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o4)), 0, 1))))
	if (o3|o5)&255 == 0 {
		goto M
	}
	o6 = 1
	bE = o3
	bF = o5
	ex = o2 + o6
	ey = o4 + o6
dP:
	o7 = base.I32_extend8_s(bE)
	o8 = base.I32_extend8_s(bF)
	if o8 <= o7 {
		goto dQ
	}
	o9 = 1
	if bF&255 != 95 {
		ez = o9
		goto bJ
	}
	if bE&255 == 45 {
		goto aO
	}
	ez = o9
bJ:
	if ez != 0 {
		o1 = ew
		goto dO
	}
	eA = ew
dN:
	if u(eA) <= u(C) {
		eH = C
		goto dR
	}
	bG = C
	bH = eA
dS:
	pd = 72
	base.MemoryCopy(m, b+pd, bG, pd)
	base.MemoryCopy(m, bG, bH, i(72))
	pe = 72
	base.MemoryCopy(m, bH, b+pe, pe)
	pf = bG
dT:
	K = pf + 72
	pg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ph = i(*B(p.Add(a, base.MemoryEA(m, v(u(pg)), 0, 1))))
	pi = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	pj = i(*B(p.Add(a, base.MemoryEA(m, v(u(pi)), 0, 1))))
	if (ph|pj)&255 == 0 {
		goto N
	}
	pk = 1
	bI = ph
	bJ = pj
	eB = pg + pk
	eC = pi + pk
dU:
	pl = base.I32_extend8_s(bI)
	pm = base.I32_extend8_s(bJ)
	if pm <= pl {
		goto dV
	}
	pn = 1
	if bJ&255 != 95 {
		eD = pn
		goto bK
	}
	if bI&255 == 45 {
		goto aP
	}
	eD = pn
bK:
	if eD == 0 {
		pf = K
		goto dT
	}
	pr = bH
dW:
	bK = pr + -72
	ps = *I(p.Add(a, u(b)))
	pt = i(*B(p.Add(a, base.MemoryEA(m, v(u(ps)), 0, 1))))
	pu = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	pv = i(*B(p.Add(a, base.MemoryEA(m, v(u(pu)), 0, 1))))
	if (pt|pv)&255 == 0 {
		goto O
	}
	pw = 1
	bL = pt
	bM = pv
	eE = ps + pw
	eF = pu + pw
dX:
	px = base.I32_extend8_s(bL)
	py = base.I32_extend8_s(bM)
	if py <= px {
		goto dY
	}
	pz = 1
	if bM&255 != 95 {
		eG = pz
		goto bL
	}
	if bL&255 == 45 {
		goto aQ
	}
	eG = pz
bL:
	if eG != 0 {
		pr = bK
		goto dW
	}
	if u(K) < u(bK) {
		bG = K
		bH = bK
		goto dS
	}
	eH = K
dR:
	eI = eH + -72
	if c == eI {
		goto dZ
	}
	base.MemoryCopy(m, c, eI, i(72))
dZ:
	base.MemoryCopy(m, eI, b, i(72))
	qD = eH
	goto ba
q:
	at = 0
	goto bl
ar:
	ia = 1
	ib = i(*B(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 1))))
	ic = i(*B(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 1))))
	if (ib|ic)&255 != 0 {
		ar = ib
		as = ic
		cT = cT + ia
		cU = cU + ia
		goto cE
	}
	goto q
cF:
	if h7 <= h8 {
		goto ar
	}
	if as&255 != 45 {
		goto q
	}
	if ar&255 != 95 {
		goto q
	}
	goto ar
cG:
	id = h1
	goto cH
cI:
	ie = h0
	goto cJ
r:
	cY = 0
	goto bm
as:
	ip = 1
	iq = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 1))))
	ir = i(*B(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 1))))
	if (iq|ir)&255 != 0 {
		au = iq
		av = ir
		cW = cW + ip
		cX = cX + ip
		goto cK
	}
	goto r
cL:
	if im <= in {
		goto as
	}
	if av&255 != 45 {
		goto r
	}
	if au&255 != 95 {
		goto r
	}
	goto as
s:
	aA = 0
	goto bn
at:
	iG = 1
	iH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 1))))
	iI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 1))))
	if (iH|iI)&255 != 0 {
		ay = iH
		az = iI
		c4 = c4 + iG
		c5 = c5 + iG
		goto cP
	}
	goto s
cQ:
	if iD <= iE {
		goto at
	}
	if az&255 != 45 {
		goto s
	}
	if ay&255 != 95 {
		goto s
	}
	goto at
cR:
	iJ = ix
	goto cS
cT:
	iK = iw
	goto cU
t:
	c9 = 0
	goto bo
au:
	iU = 1
	iV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 1))))
	iW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 1))))
	if (iV|iW)&255 != 0 {
		aB = iV
		aC = iW
		c7 = c7 + iU
		c8 = c8 + iU
		goto cV
	}
	goto t
cW:
	if iR <= iS {
		goto au
	}
	if aC&255 != 45 {
		goto t
	}
	if aB&255 != 95 {
		goto t
	}
	goto au
cZ:
	i5 = i3 + 144
	i6 = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	i7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i6)), 0, 1))))
	i8 = *I(p.Add(a, base.MemoryEA(m, v(u(i5)), 0, 4)))
	i9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i8)), 0, 1))))
	if (i7|i9)&255 == 0 {
		goto P
	}
	ja = 1
	aD = i7
	aE = i9
	dd = i6 + ja
	de = i8 + ja
d0:
	jb = base.I32_extend8_s(aD)
	jc = base.I32_extend8_s(aE)
	if jc <= jb {
		goto d1
	}
	jd = 1
	if aE&255 != 95 {
		aF = jd
		goto bM
	}
	if aD&255 == 45 {
		goto aR
	}
	aF = jd
bM:
	if aF != 0 {
		goto d2
	}
	jh = dc
d3:
	if aF != 0 {
		goto d4
	}
	ji = i1
d5:
	k = jh
	df = ji
	goto c0
P:
	aF = 0
	goto bM
aR:
	je = 1
	jf = i(*B(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 1))))
	jg = i(*B(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 1))))
	if (jf|jg)&255 != 0 {
		aD = jf
		aE = jg
		dd = dd + je
		de = de + je
		goto d0
	}
	goto P
d1:
	if jb <= jc {
		goto aR
	}
	if aE&255 != 45 {
		goto P
	}
	if aD&255 != 95 {
		goto P
	}
	goto aR
d2:
	jh = i5
	goto d3
d4:
	ji = i4
	goto d5
c1:
	base.MemoryCopy(m, k, aG, i(72))
	base.MemoryCopy(m, aG, b, i(72))
	jj = k - c + 72
	if jj < 73 {
		goto av
	}
	jk = 72
	qH = base.I32_div_u_s(jj, jk)
	jl = i(u(qH+-2) >> 1)
	jm = c + jl*jk
	jn = *I(p.Add(a, base.MemoryEA(m, v(u(jm)), 0, 4)))
	jo = i(*B(p.Add(a, base.MemoryEA(m, v(u(jn)), 0, 1))))
	jp = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	jq = i(*B(p.Add(a, base.MemoryEA(m, v(u(jp)), 0, 1))))
	if (jo|jq)&255 == 0 {
		goto Q
	}
	jr = 1
	aH = jo
	aI = jq
	dg = jn + jr
	dh = jp + jr
d6:
	js = base.I32_extend8_s(aH)
	jt = base.I32_extend8_s(aI)
	if jt <= js {
		goto d7
	}
	ju = 1
	if aI&255 != 95 {
		di = ju
		goto bN
	}
	if aH&255 == 45 {
		goto aS
	}
	di = ju
bN:
	if di == 0 {
		goto av
	}
	jy = 72
	base.MemoryCopy(m, b+jy, k, jy)
	dj = k
	dk = jm
	dm = jl
	jz = dj
	aJ = dk
	dl = dm
d8:
	base.MemoryCopy(m, jz, aJ, i(72))
	if dl == 0 {
		goto d9
	}
	jA = i(u(dl+-1) >> 1)
	jB = 72
	jC = c + jA*jB
	jD = *I(p.Add(a, base.MemoryEA(m, v(u(jC)), 0, 4)))
	jE = i(*B(p.Add(a, base.MemoryEA(m, v(u(jD)), 0, 1))))
	jF = *I(p.Add(a, base.MemoryEA(m, v(u(b+jB)), 0, 4)))
	jG = i(*B(p.Add(a, base.MemoryEA(m, v(u(jF)), 0, 1))))
	if (jE|jG)&255 == 0 {
		goto R
	}
	jH = 1
	aK = jE
	aL = jG
	dn = jD + jH
	do = jF + jH
ea:
	jI = base.I32_extend8_s(aK)
	jJ = base.I32_extend8_s(aL)
	if jJ <= jI {
		goto eb
	}
	jK = 1
	if aL&255 != 95 {
		dp = jK
		goto bO
	}
	if aK&255 == 45 {
		goto aT
	}
	dp = jK
bO:
	if dp != 0 {
		dj = aJ
		dk = jC
		dm = jA
		jz = dj
		aJ = dk
		dl = dm
		goto d8
	}
d9:
	jO = 72
	base.MemoryCopy(m, aJ, b+jO, jO)
	goto av
Q:
	di = 0
	goto bN
aS:
	jv = 1
	jw = i(*B(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 1))))
	jx = i(*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 0, 1))))
	if (jw|jx)&255 != 0 {
		aH = jw
		aI = jx
		dg = dg + jv
		dh = dh + jv
		goto d6
	}
	goto Q
d7:
	if js <= jt {
		goto aS
	}
	if aI&255 != 45 {
		goto Q
	}
	if aH&255 != 95 {
		goto Q
	}
	goto aS
R:
	dp = 0
	goto bO
aT:
	jL = 1
	jM = i(*B(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 1))))
	jN = i(*B(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 1))))
	if (jM|jN)&255 != 0 {
		aK = jM
		aL = jN
		dn = dn + jL
		do = do + jL
		goto ea
	}
	goto R
eb:
	if jI <= jJ {
		goto aT
	}
	if aL&255 != 45 {
		goto R
	}
	if aK&255 != 95 {
		goto R
	}
	goto aT
dc:
	np = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	nq = i(*B(p.Add(a, base.MemoryEA(m, v(u(np)), 0, 1))))
	nr = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ns = i(*B(p.Add(a, base.MemoryEA(m, v(u(nr)), 0, 1))))
	if (nq|ns)&255 == 0 {
		goto S
	}
	nt = 1
	bm = nq
	bn = ns
	d8 = np + nt
	d9 = nr + nt
ec:
	nu = base.I32_extend8_s(bm)
	nv = base.I32_extend8_s(bn)
	if nv <= nu {
		goto ed
	}
	nw = 1
	if bn&255 != 95 {
		ea = nw
		goto bP
	}
	if bm&255 == 45 {
		goto aU
	}
	ea = nw
bP:
	nA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	nB = i(*B(p.Add(a, base.MemoryEA(m, v(u(nA)), 0, 1))))
	nC = *I(p.Add(a, u(c)))
	nD = i(*B(p.Add(a, base.MemoryEA(m, v(u(nC)), 0, 1))))
	if (nB|nD)&255 == 0 {
		goto T
	}
	nE = 1
	bo = nB
	bp = nD
	eb = nA + nE
	ec = nC + nE
ee:
	nF = base.I32_extend8_s(bo)
	nG = base.I32_extend8_s(bp)
	if nG <= nF {
		goto ef
	}
	nH = 1
	if bp&255 != 95 {
		bq = nH
		goto bQ
	}
	if bo&255 == 45 {
		goto aV
	}
	bq = nH
bQ:
	if ea != 0 {
		goto eg
	}
	if bq == 0 {
		goto b
	}
	nL = 72
	base.MemoryCopy(m, b+nL, c, nL)
	base.MemoryCopy(m, c, h, i(72))
	nM = 72
	base.MemoryCopy(m, h, b+nM, nM)
	nN = *I(p.Add(a, u(c)))
	nO = i(*B(p.Add(a, base.MemoryEA(m, v(u(nN)), 0, 1))))
	nP = *I(p.Add(a, u(d)))
	nQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(nP)), 0, 1))))
	if (nO|nQ)&255 == 0 {
		goto U
	}
	nR = 1
	br = nO
	bs = nQ
	ed = nN + nR
	ee = nP + nR
eh:
	nS = base.I32_extend8_s(br)
	nT = base.I32_extend8_s(bs)
	if nT <= nS {
		goto ei
	}
	nU = 1
	if bs&255 != 95 {
		ef = nU
		goto bR
	}
	if br&255 == 45 {
		goto aW
	}
	ef = nU
bR:
	if ef == 0 {
		goto b
	}
	nY = 72
	base.MemoryCopy(m, b+nY, d, nY)
	base.MemoryCopy(m, d, c, i(72))
	nZ = 72
	base.MemoryCopy(m, c, b+nZ, nZ)
	goto b
x:
	ds = 0
	goto bs
az:
	jX = 1
	jY = i(*B(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 1))))
	jZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 1))))
	if (jY|jZ)&255 != 0 {
		aM = jY
		aN = jZ
		dq = dq + jX
		dr = dr + jX
		goto dd
	}
	goto x
de:
	if jU <= jV {
		goto az
	}
	if aN&255 != 45 {
		goto x
	}
	if aM&255 != 95 {
		goto x
	}
	goto az
y:
	aQ = 0
	goto bt
aA:
	j8 = 1
	j9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dt)), 0, 1))))
	ka = i(*B(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 1))))
	if (j9|ka)&255 != 0 {
		aO = j9
		aP = ka
		dt = dt + j8
		du = du + j8
		goto df
	}
	goto y
dg:
	if j5 <= j6 {
		goto aA
	}
	if aP&255 != 45 {
		goto y
	}
	if aO&255 != 95 {
		goto y
	}
	goto aA
dh:
	if aQ == 0 {
		goto ej
	}
	kq = 72
	base.MemoryCopy(m, b+kq, c, kq)
	base.MemoryCopy(m, c, h, i(72))
	kr = 72
	base.MemoryCopy(m, h, b+kr, kr)
	goto c
z:
	dx = 0
	goto bu
aB:
	kl = 1
	km = i(*B(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 1))))
	kn = i(*B(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 1))))
	if (km|kn)&255 != 0 {
		aR = km
		aS = kn
		dv = dv + kl
		dw = dw + kl
		goto di
	}
	goto z
dj:
	if ki <= kj {
		goto aB
	}
	if aS&255 != 45 {
		goto z
	}
	if aR&255 != 95 {
		goto z
	}
	goto aB
ej:
	ks = 72
	base.MemoryCopy(m, b+ks, c, ks)
	base.MemoryCopy(m, c, d, i(72))
	kt = 72
	base.MemoryCopy(m, d, b+kt, kt)
	ku = *I(p.Add(a, u(h)))
	kv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ku)), 0, 1))))
	kw = *I(p.Add(a, u(d)))
	kx = i(*B(p.Add(a, base.MemoryEA(m, v(u(kw)), 0, 1))))
	if (kv|kx)&255 == 0 {
		goto V
	}
	ky = 1
	aT = kv
	aU = kx
	dy = ku + ky
	dz = kw + ky
ek:
	kz = base.I32_extend8_s(aT)
	kA = base.I32_extend8_s(aU)
	if kA <= kz {
		goto el
	}
	kB = 1
	if aU&255 != 95 {
		dA = kB
		goto bS
	}
	if aT&255 == 45 {
		goto aX
	}
	dA = kB
bS:
	if dA == 0 {
		goto c
	}
	kF = 72
	base.MemoryCopy(m, b+kF, d, kF)
	base.MemoryCopy(m, d, h, i(72))
	kG = 72
	base.MemoryCopy(m, h, b+kG, kG)
	goto c
V:
	dA = 0
	goto bS
aX:
	kC = 1
	kD = i(*B(p.Add(a, base.MemoryEA(m, v(u(dy)), 0, 1))))
	kE = i(*B(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 1))))
	if (kD|kE)&255 != 0 {
		aT = kD
		aU = kE
		dy = dy + kC
		dz = dz + kC
		goto ek
	}
	goto V
el:
	if kz <= kA {
		goto aX
	}
	if aU&255 != 45 {
		goto V
	}
	if aT&255 != 95 {
		goto V
	}
	goto aX
A:
	dD = 0
	goto bv
aC:
	kP = 1
	kQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 1))))
	kR = i(*B(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 1))))
	if (kQ|kR)&255 != 0 {
		aV = kQ
		aW = kR
		dB = dB + kP
		dC = dC + kP
		goto dk
	}
	goto A
dl:
	if kM <= kN {
		goto aC
	}
	if aW&255 != 45 {
		goto A
	}
	if aV&255 != 95 {
		goto A
	}
	goto aC
B:
	aZ = 0
	goto bw
aD:
	k0 = 1
	k1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 1))))
	k2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 1))))
	if (k1|k2)&255 != 0 {
		aX = k1
		aY = k2
		dE = dE + k0
		dF = dF + k0
		goto dm
	}
	goto B
dn:
	if kX <= kY {
		goto aD
	}
	if aY&255 != 45 {
		goto B
	}
	if aX&255 != 95 {
		goto B
	}
	goto aD
do:
	if aZ == 0 {
		goto em
	}
	li = 72
	base.MemoryCopy(m, b+li, o, li)
	base.MemoryCopy(m, o, q, i(72))
	lj = 72
	base.MemoryCopy(m, q, b+lj, lj)
	goto d
C:
	dI = 0
	goto bx
aE:
	ld = 1
	le = i(*B(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 1))))
	lf = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 1))))
	if (le|lf)&255 != 0 {
		a0 = le
		a1 = lf
		dG = dG + ld
		dH = dH + ld
		goto dp
	}
	goto C
dq:
	if la <= lb {
		goto aE
	}
	if a1&255 != 45 {
		goto C
	}
	if a0&255 != 95 {
		goto C
	}
	goto aE
em:
	lk = 72
	base.MemoryCopy(m, b+lk, o, lk)
	base.MemoryCopy(m, o, f, i(72))
	ll = 72
	base.MemoryCopy(m, f, b+ll, ll)
	lm = *I(p.Add(a, u(q)))
	ln = i(*B(p.Add(a, base.MemoryEA(m, v(u(lm)), 0, 1))))
	lo = *I(p.Add(a, u(f)))
	lp = i(*B(p.Add(a, base.MemoryEA(m, v(u(lo)), 0, 1))))
	if (ln|lp)&255 == 0 {
		goto W
	}
	lq = 1
	a2 = ln
	a3 = lp
	dJ = lm + lq
	dK = lo + lq
en:
	lr = base.I32_extend8_s(a2)
	ls = base.I32_extend8_s(a3)
	if ls <= lr {
		goto eo
	}
	lt = 1
	if a3&255 != 95 {
		dL = lt
		goto bT
	}
	if a2&255 == 45 {
		goto aY
	}
	dL = lt
bT:
	if dL == 0 {
		goto d
	}
	lx = 72
	base.MemoryCopy(m, b+lx, f, lx)
	base.MemoryCopy(m, f, q, i(72))
	ly = 72
	base.MemoryCopy(m, q, b+ly, ly)
	goto d
W:
	dL = 0
	goto bT
aY:
	lu = 1
	lv = i(*B(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 1))))
	lw = i(*B(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 1))))
	if (lv|lw)&255 != 0 {
		a2 = lv
		a3 = lw
		dJ = dJ + lu
		dK = dK + lu
		goto en
	}
	goto W
eo:
	if lr <= ls {
		goto aY
	}
	if a3&255 != 45 {
		goto W
	}
	if a2&255 != 95 {
		goto W
	}
	goto aY
D:
	dO = 0
	goto by
aF:
	lH = 1
	lI = i(*B(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 1))))
	lJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 1))))
	if (lI|lJ)&255 != 0 {
		a4 = lI
		a5 = lJ
		dM = dM + lH
		dN = dN + lH
		goto dr
	}
	goto D
ds:
	if lE <= lF {
		goto aF
	}
	if a5&255 != 45 {
		goto D
	}
	if a4&255 != 95 {
		goto D
	}
	goto aF
E:
	a8 = 0
	goto bz
aG:
	lS = 1
	lT = i(*B(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 1))))
	lU = i(*B(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 1))))
	if (lT|lU)&255 != 0 {
		a6 = lT
		a7 = lU
		dP = dP + lS
		dQ = dQ + lS
		goto dt
	}
	goto E
du:
	if lP <= lQ {
		goto aG
	}
	if a7&255 != 45 {
		goto E
	}
	if a6&255 != 95 {
		goto E
	}
	goto aG
dv:
	if a8 == 0 {
		goto ep
	}
	me = 72
	base.MemoryCopy(m, b+me, r, me)
	base.MemoryCopy(m, r, s, i(72))
	mf = 72
	base.MemoryCopy(m, s, b+mf, mf)
	goto e
F:
	dT = 0
	goto bA
aH:
	l9 = 1
	ma = i(*B(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 1))))
	mb = i(*B(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 1))))
	if (ma|mb)&255 != 0 {
		a9 = ma
		ba = mb
		dR = dR + l9
		dS = dS + l9
		goto dw
	}
	goto F
dx:
	if l6 <= l7 {
		goto aH
	}
	if ba&255 != 45 {
		goto F
	}
	if a9&255 != 95 {
		goto F
	}
	goto aH
ep:
	mg = 72
	base.MemoryCopy(m, b+mg, r, mg)
	base.MemoryCopy(m, r, g, i(72))
	mh = 72
	base.MemoryCopy(m, g, b+mh, mh)
	mi = *I(p.Add(a, u(s)))
	mj = i(*B(p.Add(a, base.MemoryEA(m, v(u(mi)), 0, 1))))
	mk = *I(p.Add(a, u(g)))
	ml = i(*B(p.Add(a, base.MemoryEA(m, v(u(mk)), 0, 1))))
	if (mj|ml)&255 == 0 {
		goto X
	}
	mm = 1
	bb = mj
	bc = ml
	dU = mi + mm
	dV = mk + mm
eq:
	mn = base.I32_extend8_s(bb)
	mo = base.I32_extend8_s(bc)
	if mo <= mn {
		goto er
	}
	mp = 1
	if bc&255 != 95 {
		dW = mp
		goto bU
	}
	if bb&255 == 45 {
		goto aZ
	}
	dW = mp
bU:
	if dW == 0 {
		goto e
	}
	mt = 72
	base.MemoryCopy(m, b+mt, g, mt)
	base.MemoryCopy(m, g, s, i(72))
	mu = 72
	base.MemoryCopy(m, s, b+mu, mu)
	goto e
X:
	dW = 0
	goto bU
aZ:
	mq = 1
	mr = i(*B(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 1))))
	ms = i(*B(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 1))))
	if (mr|ms)&255 != 0 {
		bb = mr
		bc = ms
		dU = dU + mq
		dV = dV + mq
		goto eq
	}
	goto X
er:
	if mn <= mo {
		goto aZ
	}
	if bc&255 != 45 {
		goto X
	}
	if bb&255 != 95 {
		goto X
	}
	goto aZ
G:
	dZ = 0
	goto bB
aI:
	mD = 1
	mE = i(*B(p.Add(a, base.MemoryEA(m, v(u(dX)), 0, 1))))
	mF = i(*B(p.Add(a, base.MemoryEA(m, v(u(dY)), 0, 1))))
	if (mE|mF)&255 != 0 {
		bd = mE
		be = mF
		dX = dX + mD
		dY = dY + mD
		goto dy
	}
	goto G
dz:
	if mA <= mB {
		goto aI
	}
	if be&255 != 45 {
		goto G
	}
	if bd&255 != 95 {
		goto G
	}
	goto aI
H:
	bh = 0
	goto bC
aJ:
	mO = 1
	mP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d0)), 0, 1))))
	mQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 1))))
	if (mP|mQ)&255 != 0 {
		bf = mP
		bg = mQ
		d0 = d0 + mO
		d1 = d1 + mO
		goto dA
	}
	goto H
dB:
	if mL <= mM {
		goto aJ
	}
	if bg&255 != 45 {
		goto H
	}
	if bf&255 != 95 {
		goto H
	}
	goto aJ
dC:
	if bh == 0 {
		goto es
	}
	m6 = 72
	base.MemoryCopy(m, b+m6, f, m6)
	base.MemoryCopy(m, f, g, i(72))
	m7 = 72
	base.MemoryCopy(m, g, b+m7, m7)
	goto f
I:
	d4 = 0
	goto bD
aK:
	m1 = 1
	m2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 1))))
	m3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 1))))
	if (m2|m3)&255 != 0 {
		bi = m2
		bj = m3
		d2 = d2 + m1
		d3 = d3 + m1
		goto dD
	}
	goto I
dE:
	if mY <= mZ {
		goto aK
	}
	if bj&255 != 45 {
		goto I
	}
	if bi&255 != 95 {
		goto I
	}
	goto aK
es:
	m8 = 72
	base.MemoryCopy(m, b+m8, f, m8)
	base.MemoryCopy(m, f, d, i(72))
	m9 = 72
	base.MemoryCopy(m, d, b+m9, m9)
	na = *I(p.Add(a, u(g)))
	nb = i(*B(p.Add(a, base.MemoryEA(m, v(u(na)), 0, 1))))
	nc = *I(p.Add(a, u(d)))
	nd = i(*B(p.Add(a, base.MemoryEA(m, v(u(nc)), 0, 1))))
	if (nb|nd)&255 == 0 {
		goto Y
	}
	ne = 1
	bk = nb
	bl = nd
	d5 = na + ne
	d6 = nc + ne
et:
	nf = base.I32_extend8_s(bk)
	ng = base.I32_extend8_s(bl)
	if ng <= nf {
		goto eu
	}
	nh = 1
	if bl&255 != 95 {
		d7 = nh
		goto bV
	}
	if bk&255 == 45 {
		goto a0
	}
	d7 = nh
bV:
	if d7 == 0 {
		goto f
	}
	nl = 72
	base.MemoryCopy(m, b+nl, d, nl)
	base.MemoryCopy(m, d, g, i(72))
	nm = 72
	base.MemoryCopy(m, g, b+nm, nm)
	goto f
Y:
	d7 = 0
	goto bV
a0:
	ni = 1
	nj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 1))))
	nk = i(*B(p.Add(a, base.MemoryEA(m, v(u(d6)), 0, 1))))
	if (nj|nk)&255 != 0 {
		bk = nj
		bl = nk
		d5 = d5 + ni
		d6 = d6 + ni
		goto et
	}
	goto Y
eu:
	if nf <= ng {
		goto a0
	}
	if bl&255 != 45 {
		goto Y
	}
	if bk&255 != 95 {
		goto Y
	}
	goto a0
S:
	ea = 0
	goto bP
aU:
	nx = 1
	ny = i(*B(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 1))))
	nz = i(*B(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 1))))
	if (ny|nz)&255 != 0 {
		bm = ny
		bn = nz
		d8 = d8 + nx
		d9 = d9 + nx
		goto ec
	}
	goto S
ed:
	if nu <= nv {
		goto aU
	}
	if bn&255 != 45 {
		goto S
	}
	if bm&255 != 95 {
		goto S
	}
	goto aU
T:
	bq = 0
	goto bQ
aV:
	nI = 1
	nJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 1))))
	nK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 1))))
	if (nJ|nK)&255 != 0 {
		bo = nJ
		bp = nK
		eb = eb + nI
		ec = ec + nI
		goto ee
	}
	goto T
ef:
	if nF <= nG {
		goto aV
	}
	if bp&255 != 45 {
		goto T
	}
	if bo&255 != 95 {
		goto T
	}
	goto aV
eg:
	if bq == 0 {
		goto ev
	}
	n0 = 72
	base.MemoryCopy(m, b+n0, d, n0)
	base.MemoryCopy(m, d, h, i(72))
	n1 = 72
	base.MemoryCopy(m, h, b+n1, n1)
	goto b
U:
	ef = 0
	goto bR
aW:
	nV = 1
	nW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 1))))
	nX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 1))))
	if (nW|nX)&255 != 0 {
		br = nW
		bs = nX
		ed = ed + nV
		ee = ee + nV
		goto eh
	}
	goto U
ei:
	if nS <= nT {
		goto aW
	}
	if bs&255 != 45 {
		goto U
	}
	if br&255 != 95 {
		goto U
	}
	goto aW
ev:
	n2 = 72
	base.MemoryCopy(m, b+n2, d, n2)
	base.MemoryCopy(m, d, c, i(72))
	n3 = 72
	base.MemoryCopy(m, c, b+n3, n3)
	n4 = *I(p.Add(a, u(h)))
	n5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n4)), 0, 1))))
	n6 = *I(p.Add(a, u(c)))
	n7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n6)), 0, 1))))
	if (n5|n7)&255 == 0 {
		goto Z
	}
	n8 = 1
	bt = n5
	bu = n7
	eg = n4 + n8
	eh = n6 + n8
ew:
	n9 = base.I32_extend8_s(bt)
	oa = base.I32_extend8_s(bu)
	if oa <= n9 {
		goto ex
	}
	ob = 1
	if bu&255 != 95 {
		ei = ob
		goto bW
	}
	if bt&255 == 45 {
		goto a1
	}
	ei = ob
bW:
	if ei == 0 {
		goto b
	}
	of = 72
	base.MemoryCopy(m, b+of, c, of)
	base.MemoryCopy(m, c, h, i(72))
	og = 72
	base.MemoryCopy(m, h, b+og, og)
	goto b
Z:
	ei = 0
	goto bW
a1:
	oc = 1
	od = i(*B(p.Add(a, base.MemoryEA(m, v(u(eg)), 0, 1))))
	oe = i(*B(p.Add(a, base.MemoryEA(m, v(u(eh)), 0, 1))))
	if (od|oe)&255 != 0 {
		bt = od
		bu = oe
		eg = eg + oc
		eh = eh + oc
		goto ew
	}
	goto Z
ex:
	if n9 <= oa {
		goto a1
	}
	if bu&255 != 45 {
		goto Z
	}
	if bt&255 != 95 {
		goto Z
	}
	goto a1
bE:
	base.MemoryCopy(m, b, c, i(72))
	pD = 0
ey:
	eJ = pD + 72
	D = eJ + c
	pE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	pF = i(*B(p.Add(a, base.MemoryEA(m, v(u(pE)), 0, 1))))
	pG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	pH = i(*B(p.Add(a, base.MemoryEA(m, v(u(pG)), 0, 1))))
	if (pF|pH)&255 == 0 {
		goto aa
	}
	pI = 1
	bN = pF
	bO = pH
	eK = pE + pI
	eL = pG + pI
ez:
	pJ = base.I32_extend8_s(bN)
	pK = base.I32_extend8_s(bO)
	if pK <= pJ {
		goto eA
	}
	pL = 1
	if bO&255 != 95 {
		eM = pL
		goto bX
	}
	if bN&255 == 45 {
		goto a2
	}
	eM = pL
bX:
	if eM != 0 {
		pD = eJ
		goto ey
	}
	if eJ != 72 {
		goto eB
	}
	bP = e
eC:
	if u(bP) <= u(D) {
		L = bP
		goto bY
	}
	eN = bP + -72
	pP = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 0, 4)))
	pQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(pP)), 0, 1))))
	pR = *I(p.Add(a, u(b)))
	pS = i(*B(p.Add(a, base.MemoryEA(m, v(u(pR)), 0, 1))))
	if (pQ|pS)&255 == 0 {
		goto ab
	}
	pT = 1
	bQ = pQ
	bR = pS
	eO = pP + pT
	eP = pR + pT
eD:
	pU = base.I32_extend8_s(bQ)
	pV = base.I32_extend8_s(bR)
	if pV <= pU {
		goto eE
	}
	pW = 1
	if bR&255 != 95 {
		eQ = pW
		goto bZ
	}
	if bQ&255 == 45 {
		goto a3
	}
	eQ = pW
bZ:
	if eQ == 0 {
		bP = eN
		goto eC
	}
	L = eN
bY:
	if u(D) < u(L) {
		goto eF
	}
	l = D + -72
eG:
	if c == l {
		goto eH
	}
	base.MemoryCopy(m, c, l, i(72))
eH:
	base.MemoryCopy(m, l, b, i(72))
	if u(D) < u(L) {
		goto a4
	}
	qB = Fn9776(m, c, l)
	a = m.M
	qC = l + 72
	qI = Fn9776(m, qC, e)
	a = m.M
	if qI == 0 {
		goto eI
	}
	if qB == 0 {
		e = l
		E = bv
		goto ag
	}
	goto a
J:
	el = 0
	goto bF
aL:
	oq = 1
	or = i(*B(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 1))))
	os = i(*B(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 1))))
	if (or|os)&255 != 0 {
		bw = or
		bx = os
		ej = ej + oq
		ek = ek + oq
		goto dF
	}
	goto J
dG:
	if on <= oo {
		goto aL
	}
	if bx&255 != 45 {
		goto J
	}
	if bw&255 != 95 {
		goto J
	}
	goto aL
dJ:
	oP = c
eJ:
	es = oP + 72
	oQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	oR = i(*B(p.Add(a, base.MemoryEA(m, v(u(oQ)), 0, 1))))
	oS = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 0, 4)))
	oT = i(*B(p.Add(a, base.MemoryEA(m, v(u(oS)), 0, 1))))
	if (oR|oT)&255 == 0 {
		goto ac
	}
	oU = 1
	bC = oR
	bD = oT
	et = oQ + oU
	eu = oS + oU
eK:
	oV = base.I32_extend8_s(bC)
	oW = base.I32_extend8_s(bD)
	if oW <= oV {
		goto eL
	}
	oX = 1
	if bD&255 != 95 {
		ev = oX
		goto b0
	}
	if bC&255 == 45 {
		goto a5
	}
	ev = oX
b0:
	if ev == 0 {
		oP = es
		goto eJ
	}
	C = es
	goto bH
K:
	eo = 0
	goto bG
aM:
	oB = 1
	oC = i(*B(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 1))))
	oD = i(*B(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 1))))
	if (oC|oD)&255 != 0 {
		by = oC
		bz = oD
		em = em + oB
		en = en + oB
		goto dH
	}
	goto K
dI:
	if oy <= oz {
		goto aM
	}
	if bz&255 != 45 {
		goto K
	}
	if by&255 != 95 {
		goto K
	}
	goto aM
L:
	er = 0
	goto bI
aN:
	oM = 1
	oN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ep)), 0, 1))))
	oO = i(*B(p.Add(a, base.MemoryEA(m, v(u(eq)), 0, 1))))
	if (oN|oO)&255 != 0 {
		bA = oN
		bB = oO
		ep = ep + oM
		eq = eq + oM
		goto dL
	}
	goto L
dM:
	if oJ <= oK {
		goto aN
	}
	if bB&255 != 45 {
		goto L
	}
	if bA&255 != 95 {
		goto L
	}
	goto aN
ac:
	ev = 0
	goto b0
a5:
	oY = 1
	oZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 1))))
	o0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(eu)), 0, 1))))
	if (oZ|o0)&255 != 0 {
		bC = oZ
		bD = o0
		et = et + oY
		eu = eu + oY
		goto eK
	}
	goto ac
eL:
	if oV <= oW {
		goto a5
	}
	if bD&255 != 45 {
		goto ac
	}
	if bC&255 != 95 {
		goto ac
	}
	goto a5
M:
	ez = 0
	goto bJ
aO:
	pa = 1
	pb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ex)), 0, 1))))
	pc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ey)), 0, 1))))
	if (pb|pc)&255 != 0 {
		bE = pb
		bF = pc
		ex = ex + pa
		ey = ey + pa
		goto dP
	}
	goto M
dQ:
	if o7 <= o8 {
		goto aO
	}
	if bF&255 != 45 {
		goto M
	}
	if bE&255 != 95 {
		goto M
	}
	goto aO
N:
	eD = 0
	goto bK
aP:
	po = 1
	pp = i(*B(p.Add(a, base.MemoryEA(m, v(u(eB)), 0, 1))))
	pq = i(*B(p.Add(a, base.MemoryEA(m, v(u(eC)), 0, 1))))
	if (pp|pq)&255 != 0 {
		bI = pp
		bJ = pq
		eB = eB + po
		eC = eC + po
		goto dU
	}
	goto N
dV:
	if pl <= pm {
		goto aP
	}
	if bJ&255 != 45 {
		goto N
	}
	if bI&255 != 95 {
		goto N
	}
	goto aP
O:
	eG = 0
	goto bL
aQ:
	pA = 1
	pB = i(*B(p.Add(a, base.MemoryEA(m, v(u(eE)), 0, 1))))
	pC = i(*B(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 1))))
	if (pB|pC)&255 != 0 {
		bL = pB
		bM = pC
		eE = eE + pA
		eF = eF + pA
		goto dX
	}
	goto O
dY:
	if px <= py {
		goto aQ
	}
	if bM&255 != 45 {
		goto O
	}
	if bL&255 != 95 {
		goto O
	}
	goto aQ
aa:
	eM = 0
	goto bX
a2:
	pM = 1
	pN = i(*B(p.Add(a, base.MemoryEA(m, v(u(eK)), 0, 1))))
	pO = i(*B(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 1))))
	if (pN|pO)&255 != 0 {
		bN = pN
		bO = pO
		eK = eK + pM
		eL = eL + pM
		goto ez
	}
	goto aa
eA:
	if pJ <= pK {
		goto a2
	}
	if bO&255 != 45 {
		goto aa
	}
	if bN&255 != 95 {
		goto aa
	}
	goto a2
eB:
	p0 = e
eM:
	eR = p0 + -72
	p1 = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 0, 4)))
	p2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(p1)), 0, 1))))
	p3 = *I(p.Add(a, u(b)))
	p4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(p3)), 0, 1))))
	if (p2|p4)&255 == 0 {
		goto ad
	}
	p5 = 1
	bS = p2
	bT = p4
	eS = p1 + p5
	eT = p3 + p5
eN:
	p6 = base.I32_extend8_s(bS)
	p7 = base.I32_extend8_s(bT)
	if p7 <= p6 {
		goto eO
	}
	p8 = 1
	if bT&255 != 95 {
		eU = p8
		goto b1
	}
	if bS&255 == 45 {
		goto a6
	}
	eU = p8
b1:
	if eU == 0 {
		p0 = eR
		goto eM
	}
	L = eR
	goto bY
ab:
	eQ = 0
	goto bZ
a3:
	pX = 1
	pY = i(*B(p.Add(a, base.MemoryEA(m, v(u(eO)), 0, 1))))
	pZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(eP)), 0, 1))))
	if (pY|pZ)&255 != 0 {
		bQ = pY
		bR = pZ
		eO = eO + pX
		eP = eP + pX
		goto eD
	}
	goto ab
eE:
	if pU <= pV {
		goto a3
	}
	if bR&255 != 45 {
		goto ab
	}
	if bQ&255 != 95 {
		goto ab
	}
	goto a3
ad:
	eU = 0
	goto b1
a6:
	p9 = 1
	qa = i(*B(p.Add(a, base.MemoryEA(m, v(u(eS)), 0, 1))))
	qb = i(*B(p.Add(a, base.MemoryEA(m, v(u(eT)), 0, 1))))
	if (qa|qb)&255 != 0 {
		bS = qa
		bT = qb
		eS = eS + p9
		eT = eT + p9
		goto eN
	}
	goto ad
eO:
	if p6 <= p7 {
		goto a6
	}
	if bT&255 != 45 {
		goto ad
	}
	if bS&255 != 95 {
		goto ad
	}
	goto a6
eF:
	bU = D
	bV = L
eP:
	qc = 72
	base.MemoryCopy(m, b+qc, bU, qc)
	base.MemoryCopy(m, bU, bV, i(72))
	qd = 72
	base.MemoryCopy(m, bV, b+qd, qd)
	eV = bU
eQ:
	bW = eV + 72
	qe = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	qf = i(*B(p.Add(a, base.MemoryEA(m, v(u(qe)), 0, 1))))
	qg = *I(p.Add(a, u(b)))
	qh = i(*B(p.Add(a, base.MemoryEA(m, v(u(qg)), 0, 1))))
	if (qf|qh)&255 == 0 {
		goto ae
	}
	qi = 1
	bX = qf
	bY = qh
	eW = qe + qi
	eX = qg + qi
eR:
	qj = base.I32_extend8_s(bX)
	qk = base.I32_extend8_s(bY)
	if qk <= qj {
		goto eS
	}
	ql = 1
	if bY&255 != 95 {
		eY = ql
		goto b2
	}
	if bX&255 == 45 {
		goto a7
	}
	eY = ql
b2:
	if eY != 0 {
		eV = bW
		goto eQ
	}
	qp = bV
eT:
	bZ = qp + -72
	qq = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	qr = i(*B(p.Add(a, base.MemoryEA(m, v(u(qq)), 0, 1))))
	qs = *I(p.Add(a, u(b)))
	qt = i(*B(p.Add(a, base.MemoryEA(m, v(u(qs)), 0, 1))))
	if (qr|qt)&255 == 0 {
		goto af
	}
	qu = 1
	b0 = qr
	b1 = qt
	eZ = qq + qu
	e0 = qs + qu
eU:
	qv = base.I32_extend8_s(b0)
	qw = base.I32_extend8_s(b1)
	if qw <= qv {
		goto eV
	}
	qx = 1
	if b1&255 != 95 {
		e1 = qx
		goto b3
	}
	if b0&255 == 45 {
		goto a8
	}
	e1 = qx
b3:
	if e1 == 0 {
		qp = bZ
		goto eT
	}
	if u(bW) < u(bZ) {
		bU = bW
		bV = bZ
		goto eP
	}
	l = eV + 0
	goto eG
ae:
	eY = 0
	goto b2
a7:
	qm = 1
	qn = i(*B(p.Add(a, base.MemoryEA(m, v(u(eW)), 0, 1))))
	qo = i(*B(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 1))))
	if (qn|qo)&255 != 0 {
		bX = qn
		bY = qo
		eW = eW + qm
		eX = eX + qm
		goto eR
	}
	goto ae
eS:
	if qj <= qk {
		goto a7
	}
	if bY&255 != 45 {
		goto ae
	}
	if bX&255 != 95 {
		goto ae
	}
	goto a7
af:
	e1 = 0
	goto b3
a8:
	qy = 1
	qz = i(*B(p.Add(a, base.MemoryEA(m, v(u(eZ)), 0, 1))))
	qA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e0)), 0, 1))))
	if (qz|qA)&255 != 0 {
		b0 = qz
		b1 = qA
		eZ = eZ + qy
		e0 = e0 + qy
		goto eU
	}
	goto af
eV:
	if qv <= qw {
		goto a8
	}
	if b1&255 != 45 {
		goto af
	}
	if b0&255 != 95 {
		goto af
	}
	goto a8
a4:
	Fn9657(m, c, l, bv, oh)
	a = m.M
	qD = l + 72
	goto ba
eI:
	if qB != 0 {
		c = qC
		E = bv
		goto ag
	}
	goto a4
	goto a4
}
func Fn15200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var dp, c, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, bw i
	var bx, dD, by, bz, dE, bA, bB, dF, bC, bD, dG, dH, dI, bE, dJ, dK i
	var dL, bF, dM, bG, aI, ap, bH, bI, bJ, bK, x, dN, dO, aq, aJ, dP i
	var dQ, ar, dR, bL, bM, e, as, dS, dT, dU, dV, at, dW, dX, dY, dZ i
	var d0, d1, d2, d3, bN, d4, d5, aK, d6, bO, bP, bQ, d7, d, d8, d9 i
	var ea, bR, eb, ec, ed, bS, ee, ef, eg, eh, bT, ei, ej, ek, el, em i
	var V, en, eo, H, ep, eq, er, es, g, et, eu, ev, ew, ex, ey, ez i
	var eA, eB, eC, eD, eE, aL, eF, bU, eG, bV, eH, bW, eI, eJ, bX, bY i
	var bZ, eK, b0, eL, b1, eM, b2, b3, au, b4, b5, b6, b7, b8, W, X i
	var b9, Y, K, t, ca, eN, cb, av, eO, cc, eP, cd, eQ, eR, eS, eT i
	var ce, aw, eU, cf, eV, cg, eW, ch, eX, aM, ci, eY, eZ, e0, aN, aO i
	var e1, cj, e2, e3, e4, e5, e6, e7, e8, e9, ck, fa, fb, fc, fd, cl i
	var cm, fe, ff, ax, L, cn, Z, co, fg, fh, fi, fj, fk, fl, h, fm i
	var fn, y, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aP, fA i
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, cp, aa, cq, fK, fL, fM, fN i
	var l, fO, fP, n, fQ, fR, aQ, fS, fT, o, fU, fV, aR, fW, cr, cs i
	var fX, aS, fY, fZ, ct, f0, s, f1, f2, aT, f3, f4, f5, f6, f7, cu i
	var cv, aU, f8, cw, cx, f9, ga, gb, gc, cy, cz, cA, ab, ay, gd, ge i
	var gf, aV, gg, cB, cC, cD, gh, gi, gj, gk, cE, gl, gm, az, aW, gn i
	var gp, gq, gr, aX, aY, aA, gs, gt, gu, gv, gw, gx, gy, gz, cF, gA i
	var gB, gC, gD, gE, cG, gF, gG, gH, gI, gJ, gK, gL, gM, cH, aZ, cI i
	var a0, a1, gN, a2, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ i
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf i
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, a3, ac, a4, a5, a6, a7 i
	var a8, a9, hq, z, cJ, ba, cK, cL, hr, hs, aB, cM, cN, cO, bb, bc i
	var cP, cQ, bd, ht, cR, cS, be, bf, hu, hv, hw, hx, hy, hz, hA, hB i
	var hC, hD, D, P, ad, ae, af, cT, cU, cV, hE, hF, hG, hH, hI, hJ i
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, G, Q, N, O, hU, hV i
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib i
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is i
	var it, iu, A, cW, bg, cX, cY, iv, iw, aC, cZ, c0, c1, bh, bi, c2 i
	var c3, bj, ix, c4, c5, bk, bl, iy, iz, iA, iB, iC, iD, iE, iF, iG i
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW i
	var iX, iY, iZ, i0, i1, c6, c7, c8, aD, c9, bm, i2, ag, da, db, i3 i
	var i4, i5, i6, i7, aE, i8, i9, ja, jb, jc, jd, f, q, r, je, jf i
	var dc, jg, jh, ji, jj, jk, dd, jl, de, bn, df, bo, bp, jm, jn, jo i
	var jp, jq, jr, js, jt, ju, jv, jw, E, F, w, jx, jy, jz, jA, jB i
	var jC, jD, jE, jF, jG, aF, dg, jH, jI, jJ, C, jK, ah, jL, jM, jN i
	var ai, jO, jP, jQ, aj, jR, jS, jT, R, jU, jV, jW, jX, T, jY, dh i
	var aG, ak, di, bq, jZ, dj, j0, br, dk, j1, j2, j3, j4, j5, j6, j7 i
	var j8, j9, ka, kb, kc, al, kd, ke, kf, am, kg, kh, ki, an, kj, kk i
	var kl, km, kn, ko, dl, aH, ao, dm, bs, kp, dn, kq, bt, do, kr i
	var ks, bu, kt, ku, kv, kw, kx, ky, kz, kA, bv, kB, kC, kD, kE, kF j
	var kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dA, dU, d2, d4, eO, eR, eU, fg, fh, fi, fj, fA, fK, fL, fM, fS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fW, f3, gj, gR, g3, hf, hF, hH, hJ, hV, hX, h8, ik, iI, iK, iM
	_, _, _, _, _, _, _, _, _, _ = iX, i2, jI, jN, jQ, jT, kb, kf, ki, kl
	dp = m.G0
	c = dp - 752
	m.G0 = c
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = dq
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = l8
	Fn15128(m, l0, l3, l4)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	Fn15113(m, l0, l5)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	dt = *I(p.Add(a, base.MemoryEA(m, 0, 17822432, 4)))
	Fn15111(m, l0, l6, dt)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	dv = *I(p.Add(a, base.MemoryEA(m, 0, 17822436, 4)))
	Fn15111(m, l0, l7, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	Fn15123(m, l0, l10)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	dy = *I(p.Add(a, k[0]))
	Fn15809(m, c+32, dy, l0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	if l11 == c+32 {
		goto C
	}
	dA = Fn15676(m, l11, c+32)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto D
	}
C:
	bA = c + 32
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4, 4)))
	if bB == 0 {
		goto E
	}
	dF = Fn15674(m, bB)
	a = m.M
	Fn9018(m, dF, 20)
	a = m.M
E:
	*I(p.Add(a, v(u(bA))+4)) = 0
	bC = c + 32
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	if bD == 0 {
		goto F
	}
	dG = Fn15674(m, bD)
	a = m.M
	Fn9018(m, dG, 20)
	a = m.M
F:
	*I(p.Add(a, v(u(bC))+4)) = 0
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if dH == 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+308)) = 0
	*J(p.Add(a, v(u(c))+300)) = 0
	Fn15062(m, c+300)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		T = c
		goto k
	}
	bE = *I(p.Add(a, k[1]))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 4, 4)))
	Fn15072(m, c+284, l0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		T = c
		goto k
	}
	dL = *I(p.Add(a, k[2]))
	bF = Fn15069(m, dL, c+284)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		R = c
		goto p
	}
	bu = 0
	*J(p.Add(a, v(u(c))+276)) = bu
	bG = c + 276
	*I(p.Add(a, v(u(c))+272)) = bG
	aI = c + 264
	*I(p.Add(a, v(u(c))+260)) = aI
	*J(p.Add(a, v(u(c))+264)) = bu
	ap = c + 252
	*I(p.Add(a, v(u(c))+248)) = ap
	*J(p.Add(a, v(u(c))+252)) = bu
	bH = *I(p.Add(a, k[1]))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 16, 4)))
	bJ = *I(p.Add(a, v(u(bH))+12))
	bK = base.I32_div_s(bI-bJ, i(272))
	x = Fn9012(m, 12)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		C = c
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = 0
	*J(p.Add(a, u(x))) = 0
	if bI == bJ {
		goto q
	}
	if u(bK) < 1073741824 {
		goto G
	}
	Fn15201(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
D:
	dC = i(m.ExcTag)
	ks = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = c + 32
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	if bx == 0 {
		goto H
	}
	dD = Fn15674(m, bx)
	a = m.M
	Fn9018(m, dD, 20)
	a = m.M
H:
	*I(p.Add(a, v(u(bw))+4)) = 0
	by = c + 32
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	if bz == 0 {
		goto I
	}
	dE = Fn15674(m, bz)
	a = m.M
	Fn9018(m, dE, 20)
	a = m.M
I:
	*I(p.Add(a, v(u(by))+4)) = 0
	{
		m.ExcTag = u(dC)
		m.ExcVals[0] = v(ks)
		m.ExcPending = 1
	}
	goto b
o:
	m.G0 = c + 752
	return
l:
	j2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < j2 {
		goto J
	}
	j3 = *I(p.Add(a, v(u(d))+24))
	j4 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, j3, j4&2147483647)
	a = m.M
J:
	j5 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < j5 {
		goto K
	}
	j6 = *I(p.Add(a, v(u(d))+12))
	j7 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, j6, j7&2147483647)
	a = m.M
K:
	j8 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < j8 {
		goto L
	}
	j9 = *I(p.Add(a, u(d)))
	ka = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, j9, ka&2147483647)
	a = m.M
L:
	kb = Fn15203(m, e)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(c))+252))
	if al == 0 {
		goto M
	}
	kd = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	Fn15213(m, kd)
	a = m.M
	ke = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn15213(m, ke)
	a = m.M
	kf = Fn15513(m, al+16)
	a = m.M
	Fn9018(m, al, 52)
	a = m.M
M:
	am = *I(p.Add(a, v(u(c))+264))
	if am == 0 {
		goto N
	}
	kg = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	Fn15213(m, kg)
	a = m.M
	kh = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	Fn15213(m, kh)
	a = m.M
	ki = Fn15513(m, am+16)
	a = m.M
	Fn9018(m, am, 52)
	a = m.M
N:
	an = *I(p.Add(a, v(u(c))+276))
	if an == 0 {
		goto O
	}
	kj = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	Fn15213(m, kj)
	a = m.M
	kk = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	Fn15213(m, kk)
	a = m.M
	kl = Fn15513(m, an+16)
	a = m.M
	Fn9018(m, an, 52)
	a = m.M
O:
	km = i(*S(p.Add(a, v(u(c))+295)))
	if -1 < km {
		goto P
	}
	kn = *I(p.Add(a, v(u(c))+284))
	ko = *I(p.Add(a, v(u(c))+292))
	Fn9018(m, kn, ko&2147483647)
	a = m.M
P:
	*I(p.Add(a, v(u(c))+32)) = c + 300
	dl = c + 32
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if ao == 0 {
		goto Q
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if ao == dm {
		bt = ao
		do = aH
		goto R
	}
	bs = dm + -36
S:
	kp = Fn15513(m, bs)
	a = m.M
	if ao != kp {
		bs = bs + -36
		goto S
	}
	dn = *I(p.Add(a, u(dl)))
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 4)))
	bt = kq
	do = dn
R:
	*I(p.Add(a, v(u(aH))+4)) = ao
	kr = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 8, 4)))
	Fn9018(m, bt, kr-bt)
	a = m.M
Q:
	goto o
k:
	jY = i(m.ExcTag)
	kP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = T
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 160, 4))) = T + 300
	dh = T + 160
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if ak == 0 {
		goto T
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	if ak == di {
		br = ak
		dk = aG
		goto U
	}
	bq = di + -36
V:
	jZ = Fn15513(m, bq)
	a = m.M
	if ak != jZ {
		bq = bq + -36
		goto V
	}
	dj = *I(p.Add(a, u(dh)))
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 4)))
	br = j0
	dk = dj
U:
	*I(p.Add(a, v(u(aG))+4)) = ak
	j1 = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 8, 4)))
	Fn9018(m, br, j1-br)
	a = m.M
T:
	{
		m.ExcTag = u(jY)
		m.ExcVals[0] = v(kP)
		m.ExcPending = 1
	}
	goto b
p:
	jU = i(m.ExcTag)
	kO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = R
	jV = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 295, 1))))
	if -1 < jV {
		goto W
	}
	jW = *I(p.Add(a, v(u(R))+284))
	jX = *I(p.Add(a, v(u(R))+292))
	Fn9018(m, jW, jX&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(jU)
		m.ExcVals[0] = v(kO)
		m.ExcPending = 1
	}
	T = R
	goto k
e:
	jK = i(m.ExcTag)
	kN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = C
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 252, 4)))
	if ah == 0 {
		goto X
	}
	jL = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	Fn15213(m, jL)
	a = m.M
	jM = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn15213(m, jM)
	a = m.M
	jN = Fn15513(m, ah+16)
	a = m.M
	Fn9018(m, ah, 52)
	a = m.M
X:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 264, 4)))
	if ai == 0 {
		goto Y
	}
	jO = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	Fn15213(m, jO)
	a = m.M
	jP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	Fn15213(m, jP)
	a = m.M
	jQ = Fn15513(m, ai+16)
	a = m.M
	Fn9018(m, ai, 52)
	a = m.M
Y:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 276, 4)))
	if aj == 0 {
		goto Z
	}
	jR = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	Fn15213(m, jR)
	a = m.M
	jS = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	Fn15213(m, jS)
	a = m.M
	jT = Fn15513(m, aj+16)
	a = m.M
	Fn9018(m, aj, 52)
	a = m.M
Z:
	{
		m.ExcTag = u(jK)
		m.ExcVals[0] = v(kN)
		m.ExcPending = 1
	}
	R = C
	goto p
q:
	bM = 0
	*I(p.Add(a, v(u(c))+240)) = bM
	*I(p.Add(a, v(u(c))+236)) = x
	*I(p.Add(a, v(u(c))+32)) = bM
	e = c + 240
	as = Fn9012(m, 16)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4))) = x
	*I(p.Add(a, u(as))) = 9960808
	*J(p.Add(a, v(u(as))+4)) = 4294967297
	*I(p.Add(a, v(u(c))+240)) = as
	bN = 0
	*I(p.Add(a, v(u(c))+32)) = bN
	d4 = Fn15203(m, c+32)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		C = c
		goto e
	}
	*I(p.Add(a, v(u(c))+196)) = l11
	*I(p.Add(a, v(u(c))+192)) = l10
	*I(p.Add(a, v(u(c))+188)) = l9
	*I(p.Add(a, v(u(c))+184)) = l7
	*I(p.Add(a, v(u(c))+180)) = l6
	*I(p.Add(a, v(u(c))+176)) = l5
	*I(p.Add(a, v(u(c))+172)) = l4
	*I(p.Add(a, v(u(c))+168)) = l3
	*I(p.Add(a, v(u(c))+164)) = l2
	aK = *I(p.Add(a, v(u(l0))+48))
	if aK == 0 {
		bO = bN
		goto ab
	}
	d6 = Fn9478(m, aK)
	a = m.M
	bO = d6
ab:
	bP = *I(p.Add(a, u(l0)))
	if bP != 0 {
		goto ac
	}
	bQ = 9359917
ad:
	d7 = *I(p.Add(a, v(u(l0))+4))
	d = Fn15509(m, c+200, aK, bO, bQ, d7)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		aF = c
		dg = e
		goto s
	}
	if dJ != bE {
		goto ae
	}
	d9 = *I(p.Add(a, v(u(c))+304))
	ea = *I(p.Add(a, v(u(c))+300))
	if d9 == ea {
		goto l
	}
ae:
	if bF == 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+156)) = 9960948
	*I(p.Add(a, v(u(c))+152)) = 8675
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 20, 4)))
	*I(p.Add(a, v(u(c))+296)) = bR
	*I(p.Add(a, v(u(c))+148)) = c + 312
	*I(p.Add(a, v(u(c))+144)) = c + 260
	Fn15096(m, c+296, c+144)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto af
	}
	eh = *I(p.Add(a, v(u(c))+156))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 4, 4)))
	if bT == 0 {
		goto ag
	}
	ei = *I(p.Add(a, v(u(c))+144))
	m.T0[bT].(func(*base.Module, i))(m, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto ah
	}
ag:
	el = *I(p.Add(a, v(u(c))+304))
	em = *I(p.Add(a, v(u(c))+300))
	V = em
ai:
	if V != el {
		goto aj
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	eo = *I(p.Add(a, u(l1)))
	H = eo
ak:
	if H == en {
		goto al
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	g = Fn15509(m, c+32, ep, eq, er, es)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		E = c
		F = e
		w = d
		goto c
	}
	Fn15205(m, c+632, c+248, g, g)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto am
	}
	jn = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < jn {
		goto an
	}
	jo = *I(p.Add(a, v(u(g))+24))
	jp = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, jo, jp&2147483647)
	a = m.M
an:
	jq = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < jq {
		goto ao
	}
	jr = *I(p.Add(a, v(u(g))+12))
	js = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, jr, js&2147483647)
	a = m.M
ao:
	jt = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < jt {
		goto ap
	}
	ju = *I(p.Add(a, u(g)))
	jv = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ju, jv&2147483647)
	a = m.M
ap:
	H = H + 16
	goto ak
aq:
	*I(p.Add(a, u(x))) = aJ
	bL = aJ + aq
	*I(p.Add(a, v(u(x))+8)) = bL
	if aq == 0 {
		goto ar
	}
	base.MemoryFill(m, aJ, i(0), aq)
ar:
	*I(p.Add(a, v(u(x))+4)) = bL
	goto q
r:
	dQ = i(m.ExcTag)
	kt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ar == 0 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = ar
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn9018(m, ar, dR-ar)
	a = m.M
as:
	Fn9018(m, x, 12)
	a = m.M
	{
		m.ExcTag = u(dQ)
		m.ExcVals[0] = v(kt)
		m.ExcPending = 1
	}
	C = c
	goto e
G:
	aq = bK << 2
	aJ = Fn9012(m, aq)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto r
	}
	goto aq
i:
	d1 = i(m.ExcTag)
	kw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d2 = Fn15203(m, e)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		C = c
		goto e
	}
	{
		m.ExcTag = u(d1)
		m.ExcVals[0] = v(kw)
		m.ExcPending = 1
	}
	C = c
	goto e
aa:
	dT = i(m.ExcTag)
	ku = j(m.ExcVals[0])
	m.ExcPending = 0
	if dT != 0 {
		m.ExcPending = 1
		goto i
	}
	m.G0 = c
	dU = Fn9042(m, i(ku))
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto i
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if at == 0 {
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = at
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn9018(m, at, dW-at)
	a = m.M
at:
	Fn9018(m, x, 12)
	a = m.M
	Fn9045(m)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dY = i(m.ExcTag)
	kv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	dZ = m.ExcPending
	if dZ == 0 {
		{
			m.ExcTag = u(dY)
			m.ExcVals[0] = v(kv)
			m.ExcPending = 1
		}
		goto i
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jH = i(m.ExcTag)
	kM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = aF
	jI = Fn15203(m, dg)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		C = aF
		goto e
	}
	{
		m.ExcTag = u(jH)
		m.ExcVals[0] = v(kM)
		m.ExcPending = 1
	}
	C = aF
	goto e
ac:
	bQ = bP
	goto ad
c:
	jx = i(m.ExcTag)
	kL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = E
	jy = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 35, 1))))
	if -1 < jy {
		goto av
	}
	jz = *I(p.Add(a, v(u(w))+24))
	jA = *I(p.Add(a, v(u(w))+32))
	Fn9018(m, jz, jA&2147483647)
	a = m.M
av:
	jB = i(*S(p.Add(a, v(u(w))+23)))
	if -1 < jB {
		goto aw
	}
	jC = *I(p.Add(a, v(u(w))+12))
	jD = *I(p.Add(a, v(u(w))+20))
	Fn9018(m, jC, jD&2147483647)
	a = m.M
aw:
	jE = i(*S(p.Add(a, v(u(w))+11)))
	if -1 < jE {
		goto ax
	}
	jF = *I(p.Add(a, u(w)))
	jG = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, jF, jG&2147483647)
	a = m.M
ax:
	{
		m.ExcTag = u(jx)
		m.ExcVals[0] = v(kL)
		m.ExcPending = 1
	}
	aF = E
	dg = F
	goto s
af:
	ec = i(m.ExcTag)
	kx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 4, 4)))
	if bS == 0 {
		goto ay
	}
	ee = *I(p.Add(a, v(u(c))+144))
	m.T0[bS].(func(*base.Module, i))(m, ee)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto az
	}
ay:
	{
		m.ExcTag = u(ec)
		m.ExcVals[0] = v(kx)
		m.ExcPending = 1
	}
	E = c
	F = e
	w = d
	goto c
az:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		E = c
		F = e
		w = d
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		E = c
		F = e
		w = d
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn15205(m, c+32, c+260, V, V)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		E = c
		F = e
		w = d
		goto c
	}
	V = V + 36
	goto ai
al:
	aL = *I(p.Add(a, v(u(c))+248))
	eF = *I(p.Add(a, v(u(c))+260))
	bU = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+36)) = bU
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 4))) = eF
	*I(p.Add(a, v(u(c))+544)) = aL
	*I(p.Add(a, v(u(c))+32)) = c + 272
	eG = 0
	*B(p.Add(a, v(u(c))+428)) = b(eG)
	if aL == ap {
		b1 = bU
		goto aA
	}
	bV = aL
aB:
	eH = *I(p.Add(a, v(u(c))+632))
	bW = Fn15206(m, eH, aI, bV+16)
	a = m.M
	eI = *I(p.Add(a, v(u(c))+632))
	*I(p.Add(a, v(u(c))+632)) = bW
	Fn15207(m, base.B2i32(bW == eI), c+632, c+544, c+32, c+428)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		E = c
		F = e
		w = d
		goto c
	}
	bX = *I(p.Add(a, v(u(c))+632))
	if bX == aI {
		goto aC
	}
	bY = *I(p.Add(a, v(u(c))+544))
	bZ = Fn15206(m, bY, ap, bX+16)
	a = m.M
	*I(p.Add(a, v(u(c))+544)) = bZ
	Fn15207(m, base.B2i32(bZ == bY), c+632, c+544, c+32, c+428)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		E = c
		F = e
		w = d
		goto c
	}
	b0 = *I(p.Add(a, v(u(c))+544))
	if b0 != ap {
		bV = b0
		goto aB
	}
aC:
	eL = *I(p.Add(a, v(u(c))+272))
	b1 = eL
aA:
	eM = m.G1
	b2 = c + 624
	b3 = c + 672
	au = c + 636
	b4 = c + 536
	b5 = c + 548
	b6 = c + 420
	b7 = c + 432
	b8 = c + 332
	W = c + 408
	X = c + 320
	b9 = c + 36
	Y = c + 112
	K = c + 20
	t = b1
t:
	if t == bG {
		goto l
	}
	ca = 0
	*B(p.Add(a, v(u(c))+140)) = b(ca)
	*I(p.Add(a, v(u(c))+136)) = ca
	*I(p.Add(a, v(u(c))+132)) = 15060140
	*J(p.Add(a, v(u(c))+124)) = 0
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	cb = t + 16
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 27, 1))))
	eO = base.B2i32(av < 0)
	if av < 0 {
		goto aD
	}
	cc = cb
aE:
	eP = *I(p.Add(a, v(u(t))+20))
	if av < 0 {
		goto aF
	}
	cd = av
aG:
	Fn26874(m, c+124, cc, cd)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	eR = Fn9813(m, c+124, 64)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	ce = t + 28
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 39, 1))))
	eU = base.B2i32(aw < 0)
	if aw < 0 {
		goto aH
	}
	cf = ce
aI:
	eV = *I(p.Add(a, v(u(t))+32))
	if aw < 0 {
		goto aJ
	}
	cg = aw
aK:
	Fn26874(m, c+124, cf, cg)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	ch = 0
	eX = *I(p.Add(a, k[2]))
	aM = *I(p.Add(a, v(u(c))+124))
	if aM == ch {
		aN = ch
		goto u
	}
	ci = *I(p.Add(a, v(u(c))+128))
	eY = *I(p.Add(a, v(u(c))+136))
	if u(ci) < u(eY) {
		goto aL
	}
	aN = aM
u:
	aO = Fn9646(m, c+32, aN)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	cj = Fn15069(m, eX, aO)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto aM
	}
	e7 = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < e7 {
		goto aN
	}
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	e9 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, e8, e9&2147483647)
	a = m.M
aN:
	if cj != 0 {
		goto aO
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(eM+384)), 0, 4)))
	if ck == 0 {
		goto f
	}
	fa = *I(p.Add(a, v(u(t))+16))
	fb = i(*S(p.Add(a, v(u(t))+27)))
	fc = *I(p.Add(a, v(u(t))+28))
	fd = i(*S(p.Add(a, v(u(t))+39)))
	if fd < 0 {
		goto aP
	}
	cl = ce
aQ:
	*I(p.Add(a, v(u(c))+4)) = cl
	if fb < 0 {
		goto aR
	}
	cm = cb
aS:
	*I(p.Add(a, u(c))) = cm
	Fn25222(m, ck, 1, 3523, 1322149, c)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		f = c
		q = e
		r = d
		goto a
	}
f:
	jk = i(*B(p.Add(a, v(u(c))+140)))
	if jk != 1 {
		goto aT
	}
	dd = 0
	*I(p.Add(a, v(u(c))+136)) = dd
	*B(p.Add(a, v(u(c))+140)) = b(dd)
	jl = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, jl)
	a = m.M
aT:
	de = *I(p.Add(a, v(u(t))+4))
	if de == 0 {
		goto aU
	}
	bn = de
aV:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	if df != 0 {
		bn = df
		goto aV
	}
	t = bn
	goto t
am:
	ev = i(m.ExcTag)
	ky = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ew = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < ew {
		goto aW
	}
	ex = *I(p.Add(a, v(u(g))+24))
	ey = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, ex, ey&2147483647)
	a = m.M
aW:
	ez = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < ez {
		goto aX
	}
	eA = *I(p.Add(a, v(u(g))+12))
	eB = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, eA, eB&2147483647)
	a = m.M
aX:
	eC = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < eC {
		goto aY
	}
	eD = *I(p.Add(a, u(g)))
	eE = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, eD, eE&2147483647)
	a = m.M
aY:
	{
		m.ExcTag = u(ev)
		m.ExcVals[0] = v(ky)
		m.ExcPending = 1
	}
	E = c
	F = e
	w = d
	goto c
aZ:
	jh = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < jh {
		goto f
	}
	ji = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	jj = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ji, jj&2147483647)
	a = m.M
	goto f
a:
	je = i(m.ExcTag)
	kK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	jf = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 140, 1))))
	if jf != 1 {
		goto a0
	}
	dc = 0
	*I(p.Add(a, v(u(f))+136)) = dc
	*B(p.Add(a, v(u(f))+140)) = b(dc)
	jg = *I(p.Add(a, v(u(f))+124))
	Fn9058(m, jg)
	a = m.M
a0:
	{
		m.ExcTag = u(je)
		m.ExcVals[0] = v(kK)
		m.ExcPending = 1
	}
	E = f
	F = q
	w = r
	goto c
aD:
	cc = eN
	goto aE
aF:
	cd = eP
	goto aG
aH:
	cf = eT
	goto aI
aJ:
	cg = eV
	goto aK
aL:
	eZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aM+ci)), 0, 1))) = b(eZ)
	e0 = *I(p.Add(a, v(u(c))+124))
	aN = e0
	goto u
aM:
	e3 = i(m.ExcTag)
	kz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < e4 {
		goto a1
	}
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	e6 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, e5, e6&2147483647)
	a = m.M
a1:
	{
		m.ExcTag = u(e3)
		m.ExcVals[0] = v(kz)
		m.ExcPending = 1
	}
	f = c
	q = e
	r = d
	goto a
aO:
	ff = 0
	ax = *I(p.Add(a, k[1]))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 20, 4)))
	cn = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+632)) = cn
	Z = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 636, 4))) = Z
	if Z == ff {
		goto a2
	}
	co = 1
	fg = 4
	fh = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, Z, i(4), 4))), base.Ui32(co)))
	fi = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, Z, i(4), 4))), base.Ui32(co)))
a2:
	*I(p.Add(a, v(u(c))+20)) = Z
	*I(p.Add(a, v(u(c))+16)) = cn
	fj = Fn15203(m, au)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	fl = i(*B(p.Add(a, v(u(c))+160)))
	*B(p.Add(a, v(u(c))+632)) = b(fl)
	base.MemoryCopy(m, au, c+164, i(36))
	h = Fn15512(m, b3, d)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		G = c
		Q = K
		N = e
		O = d
		goto g
	}
	fn = i(*B(p.Add(a, v(u(c))+632)))
	*B(p.Add(a, v(u(c))+32)) = b(fn)
	base.MemoryCopy(m, b9, au, i(36))
	y = Fn15512(m, c+72, h)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a3
	}
	fz = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+108)) = fz
	aP = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+112)) = aP
	if aP == 0 {
		goto a4
	}
	fA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aP, i(4), 4))), base.Ui32(i(1))))
a4:
	fB = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 35, 1))))
	if -1 < fB {
		goto a5
	}
	fC = *I(p.Add(a, v(u(h))+24))
	fD = *I(p.Add(a, v(u(h))+32))
	Fn9018(m, fC, fD&2147483647)
	a = m.M
a5:
	fE = i(*S(p.Add(a, v(u(h))+23)))
	if -1 < fE {
		goto a6
	}
	fF = *I(p.Add(a, v(u(h))+12))
	fG = *I(p.Add(a, v(u(h))+20))
	Fn9018(m, fF, fG&2147483647)
	a = m.M
a6:
	fH = i(*S(p.Add(a, v(u(h))+11)))
	if -1 < fH {
		goto a7
	}
	fI = *I(p.Add(a, u(h)))
	fJ = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, fI, fJ&2147483647)
	a = m.M
a7:
	cp = *I(p.Add(a, v(u(c))+108))
	*I(p.Add(a, v(u(c))+316)) = cp
	aa = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, v(u(c))+320)) = aa
	if aa != 0 {
		goto a8
	}
	*I(p.Add(a, v(u(c))+408)) = 0
a9:
	*I(p.Add(a, v(u(c))+404)) = cp
	fN = i(*B(p.Add(a, v(u(c))+32)))
	*B(p.Add(a, v(u(c))+328)) = b(fN)
	base.MemoryCopy(m, b8, b9, i(36))
	l = Fn15512(m, c+368, y)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		D = y
		P = c
		ad = K
		ae = e
		af = d
		cT = W
		cU = X
		cV = Y
		goto v
	}
	bv = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = bv
	*J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8))) = bv
	fP = i(*B(p.Add(a, v(u(c))+328)))
	*B(p.Add(a, v(u(c))+428)) = b(fP)
	*J(p.Add(a, v(u(c))+504)) = bv
	base.MemoryCopy(m, b7, b8, i(36))
	n = Fn15512(m, c+468, l)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		a3 = y
		ac = c
		a4 = K
		a5 = e
		a6 = d
		a7 = W
		a8 = X
		a9 = Y
		goto m
	}
	fR = *I(p.Add(a, v(u(c))+404))
	*I(p.Add(a, v(u(c))+416)) = fR
	aQ = *I(p.Add(a, v(u(c))+408))
	*I(p.Add(a, v(u(c))+420)) = aQ
	if aQ == 0 {
		goto ba
	}
	fS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aQ, i(4), 4))), base.Ui32(i(1))))
ba:
	fT = i(*B(p.Add(a, v(u(c))+428)))
	*B(p.Add(a, v(u(c))+544)) = b(fT)
	base.MemoryCopy(m, b5, b7, i(36))
	o = Fn15512(m, c+584, n)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto n
	}
	fV = *I(p.Add(a, v(u(c))+416))
	*I(p.Add(a, v(u(c))+532)) = fV
	aR = *I(p.Add(a, v(u(c))+420))
	*I(p.Add(a, v(u(c))+536)) = aR
	if aR == 0 {
		goto bb
	}
	fW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aR, i(4), 4))), base.Ui32(i(1))))
bb:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 4)))
	cs = *I(p.Add(a, v(u(ax))+12))
	fX = base.I32_div_s(cr-cs, i(272))
	if cr == cs {
		goto bc
	}
	aS = 0
bd:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4))) = aS
	fY = Fn15208(m, c+532, c+724)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fY)), 0, 4))) = 0
	ct = aS + 1
	if ct != fX {
		aS = ct
		goto bd
	}
bc:
	f0 = i(*B(p.Add(a, v(u(c))+544)))
	*B(p.Add(a, v(u(c))+632)) = b(f0)
	base.MemoryCopy(m, au, b5, i(36))
	s = Fn15512(m, b3, o)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto j
	}
	f2 = *I(p.Add(a, v(u(c))+532))
	*I(p.Add(a, v(u(c))+620)) = f2
	aT = *I(p.Add(a, v(u(c))+536))
	*I(p.Add(a, v(u(c))+624)) = aT
	if aT == 0 {
		goto be
	}
	f3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aT, i(4), 4))), base.Ui32(i(1))))
be:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4))) = L
	f4 = Fn15208(m, c+620, c+724)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f4)), 0, 4))) = 1
	Fn15209(m, c+632, L)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto d
	}
	Fn15210(m, c+504, c+712)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto d
	}
bf:
	cu = *I(p.Add(a, v(u(c))+524))
	if cu == 0 {
		goto bg
	}
	cv = *I(p.Add(a, v(u(c))+508))
	aU = *I(p.Add(a, v(u(c))+520))
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(cv+i(u(aU)>>8)&16777212)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(f8+aU&1023<<2)), 0, 4)))
	*I(p.Add(a, v(u(c))+524)) = cu + -1
	cx = aU + 1
	*I(p.Add(a, v(u(c))+520)) = cx
	if u(cx) < 2048 {
		goto bh
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	Fn9018(m, f9, 4096)
	a = m.M
	ga = *I(p.Add(a, v(u(c))+508))
	*I(p.Add(a, v(u(c))+508)) = ga + 4
	gb = *I(p.Add(a, v(u(c))+520))
	*I(p.Add(a, v(u(c))+520)) = gb + -1024
bh:
	gc = *I(p.Add(a, v(u(ax))+12))
	cy = gc + cw*272
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	cA = cy + 4
	if cz == cA {
		goto bi
	}
	ab = cz
bj:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	*I(p.Add(a, v(u(c))+708)) = ay
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(gd)), 16, 4)))
	if ge == 0 {
		goto w
	}
	gf = *I(p.Add(a, v(u(ax))+12))
	aV = gf + ay*272
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 28, 4)))
	cB = *I(p.Add(a, v(u(aV))+24))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aV+24)), 48, 4)))
	cD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 740, 1))) = b(cD)
	*I(p.Add(a, v(u(c))+736)) = cD
	*I(p.Add(a, v(u(c))+732)) = 15060140
	*J(p.Add(a, v(u(c))+724)) = 0
	gh = Fn9478(m, cC)
	a = m.M
	Fn26874(m, c+724, cC, gh)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto h
	}
	gj = Fn9813(m, c+724, 64)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto h
	}
	if cB != 0 {
		goto bk
	}
	cE = 9359917
bl:
	Fn26874(m, c+724, cE, gg)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto h
	}
	gm = *I(p.Add(a, v(u(c))+660))
	az = *I(p.Add(a, v(u(c))+728))
	aW = *I(p.Add(a, v(u(c))+724))
	if aW != 0 {
		goto bm
	}
	aX = az
	aY = 0
x:
	aA = Fn9782(m, c+712, aY, aX)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto h
	}
	Fn15211(m, c+744, gm, aA, aA)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto bn
	}
	gB = i(*S(p.Add(a, v(u(c))+723)))
	if -1 < gB {
		goto bo
	}
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	gD = *I(p.Add(a, v(u(c))+720))
	Fn9018(m, gC, gD&2147483647)
	a = m.M
bo:
	gE = i(*B(p.Add(a, v(u(c))+740)))
	if gE != 1 {
		goto w
	}
	cG = 0
	*I(p.Add(a, v(u(c))+736)) = cG
	*B(p.Add(a, v(u(c))+740)) = b(cG)
	gF = *I(p.Add(a, v(u(c))+724))
	Fn9058(m, gF)
	a = m.M
w:
	gG = Fn15208(m, c+620, c+708)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto d
	}
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(gG)), 0, 4)))
	if gI != 0 {
		goto bp
	}
	*I(p.Add(a, v(u(c))+724)) = ay
	gJ = Fn15208(m, c+620, c+724)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gJ)), 0, 4))) = 1
	Fn15209(m, c+632, ay)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto d
	}
	Fn15210(m, c+504, c+708)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto d
	}
bp:
	cH = *I(p.Add(a, v(u(ab))+4))
	if cH == 0 {
		goto bq
	}
	aZ = cH
br:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	if cI != 0 {
		aZ = cI
		goto br
	}
	a2 = aZ
bs:
	if a2 != cA {
		ab = a2
		goto bj
	}
bi:
	*I(p.Add(a, v(u(c))+724)) = cw
	gO = Fn15208(m, c+620, c+724)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gO)), 0, 4))) = 4
	goto bf
aP:
	cl = fc
	goto aQ
aR:
	cm = fa
	goto aS
bg:
	hX = Fn15203(m, b2)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	hZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 35, 1))))
	if -1 < hZ {
		goto bt
	}
	h0 = *I(p.Add(a, v(u(s))+24))
	h1 = *I(p.Add(a, v(u(s))+32))
	Fn9018(m, h0, h1&2147483647)
	a = m.M
bt:
	h2 = i(*S(p.Add(a, v(u(s))+23)))
	if -1 < h2 {
		goto bu
	}
	h3 = *I(p.Add(a, v(u(s))+12))
	h4 = *I(p.Add(a, v(u(s))+20))
	Fn9018(m, h3, h4&2147483647)
	a = m.M
bu:
	h5 = i(*S(p.Add(a, v(u(s))+11)))
	if -1 < h5 {
		goto bv
	}
	h6 = *I(p.Add(a, u(s)))
	h7 = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, h6, h7&2147483647)
	a = m.M
bv:
	h8 = Fn15203(m, b4)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	ia = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 35, 1))))
	if -1 < ia {
		goto bw
	}
	ib = *I(p.Add(a, v(u(o))+24))
	ic = *I(p.Add(a, v(u(o))+32))
	Fn9018(m, ib, ic&2147483647)
	a = m.M
bw:
	id = i(*S(p.Add(a, v(u(o))+23)))
	if -1 < id {
		goto bx
	}
	ie = *I(p.Add(a, v(u(o))+12))
	ig = *I(p.Add(a, v(u(o))+20))
	Fn9018(m, ie, ig&2147483647)
	a = m.M
bx:
	ih = i(*S(p.Add(a, v(u(o))+11)))
	if -1 < ih {
		goto by
	}
	ii = *I(p.Add(a, u(o)))
	ij = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, ii, ij&2147483647)
	a = m.M
by:
	ik = Fn15203(m, b6)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	im = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 35, 1))))
	if -1 < im {
		goto bz
	}
	in = *I(p.Add(a, v(u(n))+24))
	io = *I(p.Add(a, v(u(n))+32))
	Fn9018(m, in, io&2147483647)
	a = m.M
bz:
	ip = i(*S(p.Add(a, v(u(n))+23)))
	if -1 < ip {
		goto bA
	}
	iq = *I(p.Add(a, v(u(n))+12))
	ir = *I(p.Add(a, v(u(n))+20))
	Fn9018(m, iq, ir&2147483647)
	a = m.M
bA:
	is = i(*S(p.Add(a, v(u(n))+11)))
	if -1 < is {
		goto bB
	}
	it = *I(p.Add(a, u(n)))
	iu = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, it, iu&2147483647)
	a = m.M
bB:
	A = c + 504
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4))) = 0
	cW = *I(p.Add(a, v(u(A))+8))
	bg = *I(p.Add(a, v(u(A))+4))
	cX = (cW - bg) >> 2
	if u(cX) < 3 {
		bh = cW
		bi = bg
		c2 = cX
		goto bC
	}
	cY = bg
bD:
	iv = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 4)))
	Fn9018(m, iv, 4096)
	a = m.M
	iw = *I(p.Add(a, v(u(A))+4))
	aC = iw + 4
	*I(p.Add(a, v(u(A))+4)) = aC
	cZ = *I(p.Add(a, v(u(A))+8))
	c0 = 2
	c1 = (cZ - aC) >> (uint(c0) % 32)
	if u(c0) < u(c1) {
		cY = aC
		goto bD
	}
	bh = cZ
	bi = aC
	c2 = c1
bC:
	switch c2 + -1 {
	case 0:
		c3 = 512
		goto y
	case 1:
		goto bE
	default:
	}
bF:
	if bi == bh {
		goto z
	}
	bj = bi
bG:
	ix = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	Fn9018(m, ix, 4096)
	a = m.M
	c4 = bj + 4
	if c4 != bh {
		bj = c4
		goto bG
	}
	c5 = *I(p.Add(a, v(u(A))+4))
	bk = *I(p.Add(a, v(u(A))+8))
	if c5 == bk {
		goto z
	}
	*I(p.Add(a, v(u(A))+8)) = bk + (c5-bk+3)&-4
z:
	bl = *I(p.Add(a, u(A)))
	if bl == 0 {
		goto bH
	}
	iy = *I(p.Add(a, v(u(A))+12))
	Fn9018(m, bl, iy-bl)
	a = m.M
bH:
	iz = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 35, 1))))
	if -1 < iz {
		goto bI
	}
	iA = *I(p.Add(a, v(u(l))+24))
	iB = *I(p.Add(a, v(u(l))+32))
	Fn9018(m, iA, iB&2147483647)
	a = m.M
bI:
	iC = i(*S(p.Add(a, v(u(l))+23)))
	if -1 < iC {
		goto bJ
	}
	iD = *I(p.Add(a, v(u(l))+12))
	iE = *I(p.Add(a, v(u(l))+20))
	Fn9018(m, iD, iE&2147483647)
	a = m.M
bJ:
	iF = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < iF {
		goto bK
	}
	iG = *I(p.Add(a, u(l)))
	iH = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, iG, iH&2147483647)
	a = m.M
bK:
	iI = Fn15203(m, W)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	iK = Fn15203(m, X)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	iM = Fn15203(m, Y)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	iO = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 35, 1))))
	if -1 < iO {
		goto bL
	}
	iP = *I(p.Add(a, v(u(y))+24))
	iQ = *I(p.Add(a, v(u(y))+32))
	Fn9018(m, iP, iQ&2147483647)
	a = m.M
bL:
	iR = i(*S(p.Add(a, v(u(y))+23)))
	if -1 < iR {
		goto bM
	}
	iS = *I(p.Add(a, v(u(y))+12))
	iT = *I(p.Add(a, v(u(y))+20))
	Fn9018(m, iS, iT&2147483647)
	a = m.M
bM:
	iU = i(*S(p.Add(a, v(u(y))+11)))
	if -1 < iU {
		goto bN
	}
	iV = *I(p.Add(a, u(y)))
	iW = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, iV, iW&2147483647)
	a = m.M
bN:
	iX = Fn15203(m, K)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	iZ = 0
	i0 = *I(p.Add(a, k[1]))
	i1 = *I(p.Add(a, base.MemoryEA(m, v(u(i0)), 12, 4)))
	c6 = i1 + bR*272
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 4, 4)))
	if c7 == iZ {
		goto f
	}
	c8 = c6 + 4
	aD = c7
	c9 = c8
bO:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 16, 4)))
	i2 = base.B2i32(u(bm) < u(L))
	if u(bm) < u(L) {
		goto bP
	}
	ag = aD
bQ:
	if u(bm) < u(L) {
		goto bR
	}
	da = 0
bS:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aD+da)), 0, 4)))
	if db != 0 {
		aD = db
		c9 = ag
		goto bO
	}
	if ag == c8 {
		goto f
	}
	i3 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	if u(L) < u(i3) {
		goto f
	}
	i4 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	i5 = *I(p.Add(a, base.MemoryEA(m, v(u(i4)), 16, 4)))
	if i5 == 0 {
		goto f
	}
	i6 = Fn9694(m, c+124)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	aE = Fn9646(m, c+32, i6)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		f = c
		q = e
		r = d
		goto a
	}
	Fn15211(m, c+632, l9, aE, aE)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto bT
	}
	goto aZ
g:
	hU = i(m.ExcTag)
	kI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = G
	hV = Fn15203(m, Q)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		f = G
		q = N
		r = O
		goto a
	}
	{
		m.ExcTag = u(hU)
		m.ExcVals[0] = v(kI)
		m.ExcPending = 1
	}
	f = G
	q = N
	r = O
	goto a
a3:
	fp = i(m.ExcTag)
	kA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fq = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 35, 1))))
	if -1 < fq {
		goto bU
	}
	fr = *I(p.Add(a, v(u(h))+24))
	fs = *I(p.Add(a, v(u(h))+32))
	Fn9018(m, fr, fs&2147483647)
	a = m.M
bU:
	ft = i(*S(p.Add(a, v(u(h))+23)))
	if -1 < ft {
		goto bV
	}
	fu = *I(p.Add(a, v(u(h))+12))
	fv = *I(p.Add(a, v(u(h))+20))
	Fn9018(m, fu, fv&2147483647)
	a = m.M
bV:
	fw = i(*S(p.Add(a, v(u(h))+11)))
	if -1 < fw {
		goto bW
	}
	fx = *I(p.Add(a, u(h)))
	fy = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, fx, fy&2147483647)
	a = m.M
bW:
	{
		m.ExcTag = u(fp)
		m.ExcVals[0] = v(kA)
		m.ExcPending = 1
	}
	G = c
	Q = K
	N = e
	O = d
	goto g
a8:
	cq = 1
	fK = 4
	fL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aa, i(4), 4))), base.Ui32(cq)))
	*I(p.Add(a, v(u(c))+408)) = aa
	fM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aa, i(4), 4))), base.Ui32(cq)))
	goto a9
v:
	hE = i(m.ExcTag)
	kH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = P
	hF = Fn15203(m, cT)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		G = P
		Q = ad
		N = ae
		O = af
		goto g
	}
	hH = Fn15203(m, cU)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		G = P
		Q = ad
		N = ae
		O = af
		goto g
	}
	hJ = Fn15203(m, cV)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		G = P
		Q = ad
		N = ae
		O = af
		goto g
	}
	hL = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 35, 1))))
	if -1 < hL {
		goto bX
	}
	hM = *I(p.Add(a, v(u(D))+24))
	hN = *I(p.Add(a, v(u(D))+32))
	Fn9018(m, hM, hN&2147483647)
	a = m.M
bX:
	hO = i(*S(p.Add(a, v(u(D))+23)))
	if -1 < hO {
		goto bY
	}
	hP = *I(p.Add(a, v(u(D))+12))
	hQ = *I(p.Add(a, v(u(D))+20))
	Fn9018(m, hP, hQ&2147483647)
	a = m.M
bY:
	hR = i(*S(p.Add(a, v(u(D))+11)))
	if -1 < hR {
		goto bZ
	}
	hS = *I(p.Add(a, u(D)))
	hT = *I(p.Add(a, v(u(D))+8))
	Fn9018(m, hS, hT&2147483647)
	a = m.M
bZ:
	{
		m.ExcTag = u(hE)
		m.ExcVals[0] = v(kH)
		m.ExcPending = 1
	}
	G = P
	Q = ad
	N = ae
	O = af
	goto g
m:
	hq = i(m.ExcTag)
	kG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = ac
	z = ac + 504
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4))) = 0
	cJ = *I(p.Add(a, v(u(z))+8))
	ba = *I(p.Add(a, v(u(z))+4))
	cK = (cJ - ba) >> 2
	if u(cK) < 3 {
		bb = cJ
		bc = ba
		cP = cK
		goto b0
	}
	cL = ba
b1:
	hr = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	Fn9018(m, hr, 4096)
	a = m.M
	hs = *I(p.Add(a, v(u(z))+4))
	aB = hs + 4
	*I(p.Add(a, v(u(z))+4)) = aB
	cM = *I(p.Add(a, v(u(z))+8))
	cN = 2
	cO = (cM - aB) >> (uint(cN) % 32)
	if u(cN) < u(cO) {
		cL = aB
		goto b1
	}
	bb = cM
	bc = aB
	cP = cO
b0:
	switch cP + -1 {
	case 0:
		cQ = 512
		goto A
	case 1:
		goto b2
	default:
	}
b3:
	if bc == bb {
		goto B
	}
	bd = bc
b4:
	ht = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	Fn9018(m, ht, 4096)
	a = m.M
	cR = bd + 4
	if cR != bb {
		bd = cR
		goto b4
	}
	cS = *I(p.Add(a, v(u(z))+4))
	be = *I(p.Add(a, v(u(z))+8))
	if cS == be {
		goto B
	}
	*I(p.Add(a, v(u(z))+8)) = be + (cS-be+3)&-4
B:
	bf = *I(p.Add(a, u(z)))
	if bf == 0 {
		goto b5
	}
	hu = *I(p.Add(a, v(u(z))+12))
	Fn9018(m, bf, hu-bf)
	a = m.M
b5:
	hv = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 35, 1))))
	if -1 < hv {
		goto b6
	}
	hw = *I(p.Add(a, v(u(l))+24))
	hx = *I(p.Add(a, v(u(l))+32))
	Fn9018(m, hw, hx&2147483647)
	a = m.M
b6:
	hy = i(*S(p.Add(a, v(u(l))+23)))
	if -1 < hy {
		goto b7
	}
	hz = *I(p.Add(a, v(u(l))+12))
	hA = *I(p.Add(a, v(u(l))+20))
	Fn9018(m, hz, hA&2147483647)
	a = m.M
b7:
	hB = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < hB {
		goto b8
	}
	hC = *I(p.Add(a, u(l)))
	hD = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, hC, hD&2147483647)
	a = m.M
b8:
	{
		m.ExcTag = u(hq)
		m.ExcVals[0] = v(kG)
		m.ExcPending = 1
	}
	D = a3
	P = ac
	ad = a4
	ae = a5
	af = a6
	cT = a7
	cU = a8
	cV = a9
	goto v
n:
	he = i(m.ExcTag)
	kF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hf = Fn15203(m, b6)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		a3 = y
		ac = c
		a4 = K
		a5 = e
		a6 = d
		a7 = W
		a8 = X
		a9 = Y
		goto m
	}
	hh = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 35, 1))))
	if -1 < hh {
		goto b9
	}
	hi = *I(p.Add(a, v(u(n))+24))
	hj = *I(p.Add(a, v(u(n))+32))
	Fn9018(m, hi, hj&2147483647)
	a = m.M
b9:
	hk = i(*S(p.Add(a, v(u(n))+23)))
	if -1 < hk {
		goto ca
	}
	hl = *I(p.Add(a, v(u(n))+12))
	hm = *I(p.Add(a, v(u(n))+20))
	Fn9018(m, hl, hm&2147483647)
	a = m.M
ca:
	hn = i(*S(p.Add(a, v(u(n))+11)))
	if -1 < hn {
		goto cb
	}
	ho = *I(p.Add(a, u(n)))
	hp = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, ho, hp&2147483647)
	a = m.M
cb:
	{
		m.ExcTag = u(he)
		m.ExcVals[0] = v(kF)
		m.ExcPending = 1
	}
	a3 = y
	ac = c
	a4 = K
	a5 = e
	a6 = d
	a7 = W
	a8 = X
	a9 = Y
	goto m
j:
	g2 = i(m.ExcTag)
	kE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g3 = Fn15203(m, b4)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto n
	}
	g5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 35, 1))))
	if -1 < g5 {
		goto cc
	}
	g6 = *I(p.Add(a, v(u(o))+24))
	g7 = *I(p.Add(a, v(u(o))+32))
	Fn9018(m, g6, g7&2147483647)
	a = m.M
cc:
	g8 = i(*S(p.Add(a, v(u(o))+23)))
	if -1 < g8 {
		goto cd
	}
	g9 = *I(p.Add(a, v(u(o))+12))
	ha = *I(p.Add(a, v(u(o))+20))
	Fn9018(m, g9, ha&2147483647)
	a = m.M
cd:
	hb = i(*S(p.Add(a, v(u(o))+11)))
	if -1 < hb {
		goto ce
	}
	hc = *I(p.Add(a, u(o)))
	hd = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, hc, hd&2147483647)
	a = m.M
ce:
	{
		m.ExcTag = u(g2)
		m.ExcVals[0] = v(kE)
		m.ExcPending = 1
	}
	goto n
d:
	gQ = i(m.ExcTag)
	kD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gR = Fn15203(m, b2)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto j
	}
	gT = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 35, 1))))
	if -1 < gT {
		goto cf
	}
	gU = *I(p.Add(a, v(u(s))+24))
	gV = *I(p.Add(a, v(u(s))+32))
	Fn9018(m, gU, gV&2147483647)
	a = m.M
cf:
	gW = i(*S(p.Add(a, v(u(s))+23)))
	if -1 < gW {
		goto cg
	}
	gX = *I(p.Add(a, v(u(s))+12))
	gY = *I(p.Add(a, v(u(s))+20))
	Fn9018(m, gX, gY&2147483647)
	a = m.M
cg:
	gZ = i(*S(p.Add(a, v(u(s))+11)))
	if -1 < gZ {
		goto ch
	}
	g0 = *I(p.Add(a, u(s)))
	g1 = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, g0, g1&2147483647)
	a = m.M
ch:
	{
		m.ExcTag = u(gQ)
		m.ExcVals[0] = v(kD)
		m.ExcPending = 1
	}
	goto j
h:
	gy = i(m.ExcTag)
	kC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gz = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 740, 1))))
	if gz != 1 {
		goto ci
	}
	cF = 0
	*I(p.Add(a, v(u(c))+736)) = cF
	*B(p.Add(a, v(u(c))+740)) = b(cF)
	gA = *I(p.Add(a, v(u(c))+724))
	Fn9058(m, gA)
	a = m.M
ci:
	{
		m.ExcTag = u(gy)
		m.ExcVals[0] = v(kC)
		m.ExcPending = 1
	}
	goto d
bk:
	cE = cB
	goto bl
bm:
	gn = *I(p.Add(a, v(u(c))+736))
	if u(gn) <= u(az) {
		aX = az
		aY = aW
		goto x
	}
	gp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aW+az)), 0, 1))) = b(gp)
	gq = *I(p.Add(a, v(u(c))+728))
	gr = *I(p.Add(a, v(u(c))+724))
	aX = gq
	aY = gr
	goto x
bn:
	gu = i(m.ExcTag)
	kB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 723, 1))))
	if -1 < gv {
		goto cj
	}
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	gx = *I(p.Add(a, v(u(c))+720))
	Fn9018(m, gw, gx&2147483647)
	a = m.M
cj:
	{
		m.ExcTag = u(gu)
		m.ExcVals[0] = v(kB)
		m.ExcPending = 1
	}
	goto h
bq:
	a0 = ab
ck:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a0 != gN {
		a0 = a1
		goto ck
	}
	a2 = a1
	goto bs
A:
	*I(p.Add(a, v(u(z))+16)) = cQ
	goto b3
b2:
	cQ = 1024
	goto A
y:
	*I(p.Add(a, v(u(A))+16)) = c3
	goto bF
bE:
	c3 = 1024
	goto y
bP:
	ag = c9
	goto bQ
bR:
	da = 4
	goto bS
bT:
	ja = i(m.ExcTag)
	kJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	jb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < jb {
		goto cl
	}
	jc = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	jd = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, jc, jd&2147483647)
	a = m.M
cl:
	{
		m.ExcTag = u(ja)
		m.ExcVals[0] = v(kJ)
		m.ExcPending = 1
	}
	f = c
	q = e
	r = d
	goto a
aU:
	bo = t
cm:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	jm = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	if base.B2i32(bo == jm) == 0 {
		bo = bp
		goto cm
	}
	t = bp
	goto t
}
func Fn16567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, bU, c, d, G, h, ar, bV, bW, as, bX, H, A, at, au, bY i
	var av, r, K, bZ, b0, b1, b2, b3, aw, L, b4, b5, ax, ay, az, b6 i
	var b7, N, b8, b9, aA, ca, cb, aB, cc, aC, O, P, cd, ce, aD, aE i
	var aF, cf, cg, aG, aH, aI, ch, ci, l, n, o, cj, ck, cl, cm, cn i
	var aJ, Q, co, cp, aK, cq, cr, cs, ct, q, cu, cv, cw, C, cx, cy i
	var cz, aL, cA, cB, aM, cC, cD, aN, aO, cE, cF, cG, cH, cI, R, T i
	var aP, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, aQ, db, V i
	var aR, aS, s, aT, dc, dd, de, df, dg, dh, di, dj, dk, dl, aU, dm i
	var dn, do, aV, dp, dq, dr, ds, dt, aW, W, aX, du, dv, dw, dx, dy i
	var aY, dz, aZ, dA, dB, dC, dD, dE, a0, dF, dG, dH, a1, a2, dI, dJ i
	var dK, dL, dM, a3, a4, dN, dO, dP, dQ, a5, dR, dS, dT, a6, dU, dV i
	var dW, dX, dY, a7, dZ, X, a8, a9, d0, e, d1, d2, d3, d4, d5, d6 i
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, ba, eg, bb, eh, ei, ej, ek i
	var bc, el, em, en, f, bd, eo, ep, eq, er, be, Y, bf, bg, D, es i
	var Z, et, eu, ev, ew, bh, ex, ey, ez, eA, eB, eC, eD, aa, eE, eF i
	var eG, ab, eH, eI, eJ, eK, eL, eM, eN, bi, eO, bj, eP, eQ, eR, eS i
	var bk, eT, eU, eV, g, bl, eW, eX, eY, eZ, bm, ac, bn, bo, E, e0 i
	var ad, e1, e2, e3, e4, bp, e5, e6, e7, e8, e9, fa, fb, bq, fc, t i
	var fd, fe, ff, fg, fh, fi, fj, ae, br, fk, fl, fm, fn, fo, fp, fq i
	var fr, bs, fs, bt, ft, fu, fv, fw, fx, fy, af, fz, fA, fB, ag, bu i
	var fC, fD, fE, fF, fG, fH, fI, bv, fJ, bw, fK, fL, fM, fN, fO, fP i
	var bx, fQ, by, fR, fS, fT, fU, ah, fV, fW, fX, ai, fY, fZ, f0, f1 i
	var f2, f3, f4, bz, f5, bA, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf i
	var bB, gg, gh, aj, gi, bC, gj, gk, gl, gm, gn, gp, bD, gq, gr, gs i
	var w, bE, gt, gu, gv, gw, bF, gx, bG, gy, x, gz, ak, gA, gB, gC i
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS i
	var gT, gU, gV, gW, gX, gY, gZ, g0, y, g1, g2, g3, g4, bH, g5, g6 i
	var g7, g8, g9, bI, ha, hb, hc, hd, he, hf, hg, hh, bJ, hi, hj, hk i
	var hl, hm, hn, ho, hp, bK, hq, hr, hs, ht, hu, hv, hw, hx, bL, hy i
	var hz, hA, hB, hC, hD, hE, hF, bM, hG, hH, hI, hJ, hK, hL, hM, hN i
	var bN, hO, hP, hQ, z i
	var hR, hS, hT, hU, hV, hW, F, hX, bO, hY, hZ, bP, al, am, h0, bQ j
	var h1, h2, an, h3, h4, bR, h5, h6, bS, h7, ao, ap, h8, bT, h9, ia j
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b2, dd, dj, dr, dv, dC, dK, dP, dW, d3, eb, ev, ex, eJ, e3, e5
	_, _, _, _, _, _, _, _, _, _, _, _ = ff, fn, fE, fT, f0, gC, gK, gN, gQ, gT, gW, gZ
	aq = 0
	bU = m.G0
	c = bU - 128
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = 0
	z = G + i(k[3])
	h = G + 6936
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6936, 4)))
	if ar == aq {
		goto r
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if bV == 0 {
		goto r
	}
	Fn20658(m, c+96, h, 1, 0, 128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto d
	}
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 4)))
	if as != 0 {
		A = as
		goto B
	}
	bX = i(*B(p.Add(a, v(u(d))+204)))
	if bX != 0 {
		goto C
	}
	H = 1
D:
	*I(p.Add(a, v(u(d))+208)) = H
	A = H
B:
	if 6 < u(A) {
		r = 0
		goto h
	}
	at = i(1) << (uint(A) % 32)
	if at&6 != 0 {
		goto E
	}
	if at&24 != 0 {
		goto F
	}
	au = 0
	if i(1)<<(uint(A)%32)&96 == au {
		r = au
		goto h
	}
	r = 70909
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+80)) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if K != 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+64)) = 0
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
l:
	N = *I(p.Add(a, v(u(d))+200))
	if N != 0 {
		goto I
	}
	b8 = *I(p.Add(a, v(u(d))+184))
	if b8 == 0 {
		goto J
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if b9 != 0 {
		goto K
	}
	aA = 450151
L:
	O = aA
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	P = *I(p.Add(a, u(z)))
	if P != 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
m:
	aG = *I(p.Add(a, v(u(d))+200))
	if aG != 0 {
		goto N
	}
	aH = 0
	l = aH
	n = aH
O:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if o == 0 {
		goto i
	}
	cj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 605, 1))) = b(cj)
	ck = *I(p.Add(a, v(u(o))+520))
	if ck == 0 {
		goto i
	}
	cl = i(*B(p.Add(a, v(u(o))+525)))
	if cl != 0 {
		goto i
	}
	cm = *I(p.Add(a, v(u(o))+516))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4)))
	aJ = o + 512
P:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if Q == cn {
		goto i
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	Fn13864(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto f
	}
	aJ = Q
	goto P
d:
	return 0
C:
	H = 2
	goto D
E:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if bY == 1 {
		goto Q
	}
	av = 286171
R:
	r = av
	goto h
F:
	r = 97092
	goto h
Q:
	av = 367141
	goto R
t:
	g5 = i(*B(p.Add(a, v(u(c))+16)))
	if g5&1 == 0 {
		goto S
	}
	g6 = *I(p.Add(a, v(u(c))+20))
	g7 = *I(p.Add(a, v(u(c))+24))
	g8 = i(*B(p.Add(a, v(u(c))+18)))
	g9 = i(*B(p.Add(a, v(u(c))+17)))
	if g9 != 0 {
		goto T
	}
	bI = 2
U:
	ha = i(*S(p.Add(a, base.MemoryEA(m, v(u(bI)), 10214465, 1))))
	Fn20663(m, g6, g7, g8, ha)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto V
	}
S:
	hd = i(*B(p.Add(a, v(u(c))+32)))
	if hd&1 == 0 {
		goto W
	}
	he = *I(p.Add(a, v(u(c))+36))
	hf = *I(p.Add(a, v(u(c))+40))
	hg = i(*B(p.Add(a, v(u(c))+34)))
	hh = i(*B(p.Add(a, v(u(c))+33)))
	if hh != 0 {
		goto X
	}
	bJ = 2
Y:
	hi = i(*S(p.Add(a, base.MemoryEA(m, v(u(bJ)), 10214465, 1))))
	Fn20663(m, he, hf, hg, hi)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto Z
	}
W:
	hl = i(*B(p.Add(a, v(u(c))+48)))
	if hl&1 == 0 {
		goto aa
	}
	hm = *I(p.Add(a, v(u(c))+52))
	hn = *I(p.Add(a, v(u(c))+56))
	ho = i(*B(p.Add(a, v(u(c))+50)))
	hp = i(*B(p.Add(a, v(u(c))+49)))
	if hp != 0 {
		goto ab
	}
	bK = 2
ac:
	hq = i(*S(p.Add(a, base.MemoryEA(m, v(u(bK)), 10214465, 1))))
	Fn20663(m, hm, hn, ho, hq)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto ad
	}
aa:
	ht = i(*B(p.Add(a, v(u(c))+64)))
	if ht&1 == 0 {
		goto ae
	}
	hu = *I(p.Add(a, v(u(c))+68))
	hv = *I(p.Add(a, v(u(c))+72))
	hw = i(*B(p.Add(a, v(u(c))+66)))
	hx = i(*B(p.Add(a, v(u(c))+65)))
	if hx != 0 {
		goto af
	}
	bL = 2
ag:
	hy = i(*S(p.Add(a, base.MemoryEA(m, v(u(bL)), 10214465, 1))))
	Fn20663(m, hu, hv, hw, hy)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto ah
	}
ae:
	hB = i(*B(p.Add(a, v(u(c))+80)))
	if hB&1 == 0 {
		goto ai
	}
	hC = *I(p.Add(a, v(u(c))+84))
	hD = *I(p.Add(a, v(u(c))+88))
	hE = i(*B(p.Add(a, v(u(c))+82)))
	hF = i(*B(p.Add(a, v(u(c))+81)))
	if hF != 0 {
		goto aj
	}
	bM = 2
ak:
	hG = i(*S(p.Add(a, base.MemoryEA(m, v(u(bM)), 10214465, 1))))
	Fn20663(m, hC, hD, hE, hG)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto al
	}
ai:
	hJ = i(*B(p.Add(a, v(u(c))+96)))
	if hJ&1 == 0 {
		goto am
	}
	hK = *I(p.Add(a, v(u(c))+100))
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	hM = i(*B(p.Add(a, v(u(c))+98)))
	hN = i(*B(p.Add(a, v(u(c))+97)))
	if hN != 0 {
		goto an
	}
	bN = 2
ao:
	hO = i(*S(p.Add(a, base.MemoryEA(m, v(u(bN)), 10214465, 1))))
	Fn20663(m, hK, hL, hM, hO)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto ap
	}
am:
	m.G0 = c + 128
	return bH
g:
	g1 = *I(p.Add(a, u(q)))
	g2 = *I(p.Add(a, base.MemoryEA(m, v(u(g1)), 36, 4)))
	m.T0[g2].(func(*base.Module, i))(m, q)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto aq
	}
	bH = y
	goto t
c:
	y = 1
	goto g
n:
	gY = i(m.ExcTag)
	im = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gZ = Fn10058(m, c+96)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto d
	}
	{
		m.ExcTag = u(gY)
		m.ExcVals[0] = v(im)
		m.ExcPending = 1
	}
	goto d
j:
	gV = i(m.ExcTag)
	il = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gW = Fn10058(m, c+80)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto n
	}
	{
		m.ExcTag = u(gV)
		m.ExcVals[0] = v(il)
		m.ExcPending = 1
	}
	goto n
o:
	gS = i(m.ExcTag)
	ik = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gT = Fn10058(m, c+64)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto j
	}
	{
		m.ExcTag = u(gS)
		m.ExcVals[0] = v(ik)
		m.ExcPending = 1
	}
	goto j
u:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if b4 != 0 {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	az = L
as:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if b6 == 0 {
		goto l
	}
	Fn20658(m, c+48, h, 1, 0, 128)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto o
	}
	goto l
G:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if bZ == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
		*J(p.Add(a, v(u(c))+64)) = 0
		L = K
		goto u
	}
	Fn20658(m, c+80, h, 1, r, 128)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto n
	}
	b1 = i(*B(p.Add(a, v(u(c))+80)))
	if b1&1 == 0 {
		goto at
	}
	hR = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	b2 = Fn20667(m, c+80, 1499119, hR)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto j
	}
at:
	aw = *I(p.Add(a, u(z)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+64)) = 0
	if aw != 0 {
		L = aw
		goto u
	}
	goto H
ar:
	Fn20658(m, c+64, h, 0, 123816, 128)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto j
	}
	ax = *I(p.Add(a, u(z)))
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ay
	*J(p.Add(a, v(u(c))+48)) = 0
	if ax == ay {
		goto l
	}
	az = ax
	goto as
I:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if cc != 0 {
		goto au
	}
	aC = 36453
av:
	O = aC
	goto s
J:
	ca = *I(p.Add(a, u(d)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 372, 4)))
	if cb != 0 {
		goto aw
	}
	aB = 279619
ax:
	O = aB
	goto s
K:
	aA = 279619
	goto L
aw:
	aB = 36453
	goto ax
au:
	aC = 416571
	goto av
p:
	gP = i(m.ExcTag)
	ij = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gQ = Fn10058(m, c+48)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto o
	}
	{
		m.ExcTag = u(gP)
		m.ExcVals[0] = v(ij)
		m.ExcPending = 1
	}
	goto o
q:
	gM = i(m.ExcTag)
	ii = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gN = Fn10058(m, c+32)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto p
	}
	{
		m.ExcTag = u(gM)
		m.ExcVals[0] = v(ii)
		m.ExcPending = 1
	}
	goto p
M:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if cd != 0 {
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	aF = P
az:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if cf == 0 {
		goto m
	}
	Fn20658(m, c+16, h, 0, 123816, 128)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto q
	}
	goto m
ay:
	Fn20658(m, c+32, h, 1, O, 128)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto p
	}
	aD = *I(p.Add(a, u(z)))
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aE
	*J(p.Add(a, v(u(c))+16)) = 0
	if aD == aE {
		goto m
	}
	aF = aD
	goto az
N:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	ch = *I(p.Add(a, u(d)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 368, 4)))
	l = aI
	n = aI + ci
	goto O
f:
	gJ = i(m.ExcTag)
	ih = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gK = Fn10058(m, c+16)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto q
	}
	{
		m.ExcTag = u(gJ)
		m.ExcVals[0] = v(ih)
		m.ExcPending = 1
	}
	goto q
i:
	aK = *I(p.Add(a, u(l1)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 8, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, aK)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto f
	}
	if cs != 0 {
		bH = 1
		goto t
	}
	q = *I(p.Add(a, u(l1)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 32, 4)))
	m.T0[cv].(func(*base.Module, i))(m, q)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto f
	}
	C = 0
b:
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if v(hT) <= v(hS) {
		y = C
		goto g
	}
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 1))))
	if cx == 0 {
		goto aA
	}
	cy = Fn16577(m, l0+576, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	R = cy
aB:
	if 0 < R {
		goto c
	}
	T = R
v:
	aP = *I(p.Add(a, v(u(l0))+4))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8964, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 72, 4)))
	if cK == 3 {
		goto c
	}
	if -1 < T {
		goto aC
	}
	cL = i(*B(p.Add(a, v(u(l0))+176)))
	if cL != 1 {
		y = C
		goto g
	}
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	hV = *J(p.Add(a, v(u(l1))+16))
	if hU+1 != hV {
		y = C
		goto g
	}
	cM = Fn16578(m, l0, d, l2)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto c
	}
	y = C
	goto g
a:
	gE = i(m.ExcTag)
	ig = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(gF)), 36, 4)))
	m.T0[gG].(func(*base.Module, i))(m, q)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto aD
	}
	{
		m.ExcTag = u(gE)
		m.ExcVals[0] = v(ig)
		m.ExcPending = 1
	}
	goto f
aA:
	aL = *I(p.Add(a, u(l1)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 12, 4)))
	aM = m.T0[cB].(func(*base.Module, i) i)(m, aL)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if aM != 0 {
		R = aM
		goto aB
	}
	cD = *I(p.Add(a, v(u(l0))+200))
	aN = 1
	*I(p.Add(a, v(u(l0))+200)) = cD + aN
	aO = 0
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))))
	if cE != aN {
		T = aO
		goto v
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	cG = *I(p.Add(a, v(u(l0))+4))
	cH = Fn25240(m, cF, cG, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto c
	}
	T = aO
	goto v
aC:
	cO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aP, i(6288), 4)))))
	if cO == 0 {
		goto aE
	}
	cP = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
aE:
	if N != 0 {
		goto aF
	}
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if cR != 0 {
		goto e
	}
	cS = Fn25290(m, d)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 0 {
		goto b
	}
e:
	gg = *I(p.Add(a, v(u(d))+4))
	gh = *I(p.Add(a, v(u(d))+56))
	aj = Fn14820(m, gg, gh)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if aj != 0 {
		goto aG
	}
	ib = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l2))) = ib + 1
	goto b
aF:
	cU = i(*B(p.Add(a, v(u(l0))+176)))
	if cU != 1 {
		goto aH
	}
	cV = i(*B(p.Add(a, v(u(l0))+580)))
	if cV != 4 {
		goto aI
	}
	cW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))) = b(cW)
	cX = *I(p.Add(a, v(u(l0))+8))
	cY = Fn16579(m, l0, cX, 1, c+112, c+127)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto c
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))))
	if c0 != 0 {
		goto aJ
	}
	c1 = Fn16580(m, l0, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
aJ:
	c3 = *I(p.Add(a, v(u(l0))+4))
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(c3)), 2008, 8)))
	*J(p.Add(a, u(c))) = hW
	Fn52178(m, 1037, 1024, c)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
w:
	if bB == 0 {
		goto b
	}
	goto c
k:
	gc = Fn16580(m, l0, 0)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc == 0 {
		goto b
	}
	ge = Fn16581(m, l0, l1, l2)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bB = ge
	goto w
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = l0 + 12
	*I(p.Add(a, v(u(c))+112)) = l0
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*I(p.Add(a, v(u(c))+116)) = d
	a7 = *I(p.Add(a, v(u(d))+208))
	if a7 != 0 {
		a8 = a7
		goto aK
	}
	dZ = i(*B(p.Add(a, v(u(d))+204)))
	if dZ != 0 {
		goto aL
	}
	X = 1
aM:
	*I(p.Add(a, v(u(d))+208)) = X
	a8 = X
aK:
	switch a8 + -3 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2, 3:
		goto aP
	default:
		goto e
	}
aI:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	c5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))) = b(c5)
	c6 = Fn16579(m, l0, d, base.B2i32(F == 0), c+112, c+127)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto c
	}
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))))
	if c8 != 1 {
		goto aQ
	}
	c9 = Fn16581(m, l0, l1, l2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bB = c9
	goto w
aQ:
	aQ = *I(p.Add(a, v(u(d))+208))
	if aQ != 0 {
		aR = aQ
		goto aR
	}
	db = i(*B(p.Add(a, v(u(d))+204)))
	if db != 0 {
		goto aS
	}
	V = 1
aT:
	*I(p.Add(a, v(u(d))+208)) = V
	aR = V
aR:
	switch aR + -3 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2, 3:
		goto aW
	default:
		goto k
	}
aS:
	V = 2
	goto aT
aV:
	a3 = i(*B(p.Add(a, v(u(c))+112)))
	if F != 0 {
		goto aX
	}
	if a3&1 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(d))+200))
	h0 = *J(p.Add(a, v(u(l1))+16))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 32, 4)))
	dP = m.T0[dO].(func(*base.Module, i, j, i) i)(m, a4, h0+-1, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto k
aU:
	aW = i(*B(p.Add(a, v(u(c))+112)))
	if F != 0 {
		goto aY
	}
	W = *I(p.Add(a, v(u(d))+200))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aW&1 != 0 {
		goto aZ
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 32, 4)))
	dv = m.T0[du].(func(*base.Module, i, j, i) i)(m, W, 1, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto k
aW:
	aS = i(*B(p.Add(a, v(u(c))+112)))
	if F != 0 {
		goto a0
	}
	s = *I(p.Add(a, v(u(d))+200))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aS&1 != 0 {
		goto a1
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	dd = m.T0[dc].(func(*base.Module, i, j, i) i)(m, s, 1, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto k
a0:
	if aS&1 == 0 {
		goto b
	}
	aU = *I(p.Add(a, v(u(d))+200))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 52, 4)))
	bO = m.T0[dn].(func(*base.Module, i) j)(m, aU)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if bO == 0 {
		goto b
	}
	aV = *I(p.Add(a, v(u(d))+200))
	hY = *J(p.Add(a, v(u(l1))+24))
	hZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	if v(hY) < v(hZ) {
		goto a2
	}
	bP = 0
a3:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 32, 4)))
	dr = m.T0[dq].(func(*base.Module, i, j, i) i)(m, aV, bP, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn16582(m, l0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
a1:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 52, 4)))
	hX = m.T0[df].(func(*base.Module, i) j)(m, s)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *I(p.Add(a, u(s)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 32, 4)))
	dj = m.T0[di].(func(*base.Module, i, j, i) i)(m, s, hX+1, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn16582(m, l0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
a2:
	bP = bO + -1
	goto a3
aY:
	if aW&1 == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(d))+200))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 52, 4)))
	am = m.T0[dG].(func(*base.Module, i) j)(m, a0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	a1 = base.I32_wrap_i64(j(v(am)>>32)) + 1
	if u(base.I32_wrap_i64(am)) < u(a1) {
		goto b
	}
	a2 = *I(p.Add(a, v(u(d))+200))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 32, 4)))
	dK = m.T0[dJ].(func(*base.Module, i, j, i) i)(m, a2, base.I64_extend_i32_u(a1)<<32|am&4294967295, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn16582(m, l0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
aZ:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 52, 4)))
	al = m.T0[dx].(func(*base.Module, i) j)(m, W)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if base.I32_wrap_i64(al) != -1 {
		goto a4
	}
	aY = 0
	Fn52178(m, 4120, aY, aY)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
a4:
	aZ = *I(p.Add(a, v(u(d))+200))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 32, 4)))
	dC = m.T0[dB].(func(*base.Module, i, j, i) i)(m, aZ, (al+1)&4294967295|al&-4294967296, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn16582(m, l0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto b
aX:
	if a3&1 == 0 {
		goto b
	}
	a5 = *I(p.Add(a, v(u(d))+200))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 52, 4)))
	bQ = m.T0[dS].(func(*base.Module, i) j)(m, a5)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	h1 = *J(p.Add(a, v(u(l1))+16))
	h2 = *J(p.Add(a, v(u(l1))+24))
	if bQ != h1-h2 {
		goto b
	}
	a6 = *I(p.Add(a, v(u(d))+200))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 32, 4)))
	dW = m.T0[dV].(func(*base.Module, i, j, i) i)(m, a6, bQ+-1, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn16582(m, l0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
aL:
	X = 2
	goto aM
aO:
	bx = Fn25290(m, d)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if an != 0 {
		goto a5
	}
	if bx == 0 {
		goto b
	}
	by = *I(p.Add(a, v(u(d))+200))
	h8 = *J(p.Add(a, v(u(l1))+16))
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(fR)), 32, 4)))
	fT = m.T0[fS].(func(*base.Module, i, j, i) i)(m, by, h8+-1, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto e
aN:
	bq = Fn25290(m, d)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if an != 0 {
		goto a6
	}
	t = *I(p.Add(a, v(u(d))+200))
	if bq == 0 {
		goto a7
	}
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(fd)), 32, 4)))
	ff = m.T0[fe].(func(*base.Module, i, j, i) i)(m, t, 1, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto e
aP:
	a9 = Fn25290(m, d)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if an != 0 {
		goto a8
	}
	e = *I(p.Add(a, v(u(d))+200))
	if a9 == 0 {
		goto a9
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 32, 4)))
	d3 = m.T0[d2].(func(*base.Module, i, j, i) i)(m, e, 1, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto e
a8:
	if a9 != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = n
	eE = *I(p.Add(a, u(aa)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 52, 4)))
	bR = m.T0[eF].(func(*base.Module, i) j)(m, aa)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = l
	if bR == 0 {
		goto b
	}
	h5 = *J(p.Add(a, v(u(l1))+24))
	h6 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	if v(h5) < v(h6) {
		goto ba
	}
	bS = 0
bb:
	eH = *I(p.Add(a, u(ab)))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 32, 4)))
	eJ = m.T0[eI].(func(*base.Module, i, j, i) i)(m, ab, bS, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *I(p.Add(a, v(u(d))+4))
	eM = *I(p.Add(a, v(u(d))+60))
	eN = *I(p.Add(a, v(u(d))+56))
	bi = Fn14821(m, eL, eM, eN)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(d))+4))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 116, 4)))
	eR = m.T0[eQ].(func(*base.Module, i, i) i)(m, bj, bi)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		goto b
	}
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))) = b(bk)
	eT = *I(p.Add(a, v(u(l0))+4))
	eU = Fn27328(m, eT, d, bi, bk, 1, c+127)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(d))+4))
	bl = 0
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(eW)), 468, 4)))
	eY = m.T0[eX].(func(*base.Module, i, i, i) i)(m, g, bl, bl)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto bc
	}
	bm = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = bm
	*B(p.Add(a, v(u(g))+177)) = b(bm)
	goto c
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = n
	d5 = *I(p.Add(a, u(e)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 52, 4)))
	h3 = m.T0[d6].(func(*base.Module, i) j)(m, e)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(d8)), 4, 4))) = l
	d9 = *I(p.Add(a, u(e)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 32, 4)))
	eb = m.T0[ea].(func(*base.Module, i, j, i) i)(m, e, h3+1, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *I(p.Add(a, v(u(d))+4))
	ee = *I(p.Add(a, v(u(d))+60))
	ef = *I(p.Add(a, v(u(d))+56))
	ba = Fn14821(m, ed, ee, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(d))+4))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 116, 4)))
	ej = m.T0[ei].(func(*base.Module, i, i) i)(m, bb, ba)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		goto b
	}
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))) = b(bc)
	el = *I(p.Add(a, v(u(l0))+4))
	em = Fn27328(m, el, d, ba, bc, 1, c+127)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(d))+4))
	bd = 0
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 468, 4)))
	eq = m.T0[ep].(func(*base.Module, i, i, i) i)(m, f, bd, bd)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 0 {
		be = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 260, 4))) = be
		*B(p.Add(a, v(u(f))+177)) = b(be)
		goto c
	}
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 260, 4))) = Y
	*B(p.Add(a, v(u(f))+177)) = b(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4))) = 1
	bf = *I(p.Add(a, v(u(l0))+20))
	if bf == Y {
		goto bd
	}
	bg = *I(p.Add(a, v(u(l0))+16))
	D = bg
be:
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 1))))
	if es != 1 {
		goto x
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if et != 1 {
		goto x
	}
	eu = *I(p.Add(a, v(u(Z))+8))
	h4 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 8)))
	ev = Fn27329(m, eu, h4)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
x:
	bh = D + 56
	if bh != bg+bf*56 {
		D = bh
		goto be
	}
bd:
	ex = Fn25290(m, d)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *I(p.Add(a, v(u(d))+4))
	eA = *I(p.Add(a, v(u(d))+60))
	eB = *I(p.Add(a, v(u(d))+56))
	eC = Fn14821(m, ez, eA, eB)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		goto b
	}
	goto c
ba:
	bS = bR + -1
	goto bb
bc:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = ac
	*B(p.Add(a, v(u(g))+177)) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 4))) = 1
	bn = *I(p.Add(a, v(u(l0))+20))
	if bn == ac {
		goto bf
	}
	bo = *I(p.Add(a, v(u(l0))+16))
	E = bo
bg:
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 1))))
	if e0 != 1 {
		goto y
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))))
	if e1 != 1 {
		goto y
	}
	e2 = *I(p.Add(a, v(u(ad))+8))
	h7 = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 8)))
	e3 = Fn27329(m, e2, h7)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
y:
	bp = E + 56
	if bp != bo+bn*56 {
		E = bp
		goto bg
	}
bf:
	e5 = Fn25290(m, d)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *I(p.Add(a, v(u(d))+4))
	e8 = *I(p.Add(a, v(u(d))+60))
	e9 = *I(p.Add(a, v(u(d))+56))
	fa = Fn14821(m, e7, e8, e9)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		goto b
	}
	goto c
a6:
	if bq != 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = n
	fz = *I(p.Add(a, u(af)))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(fz)), 52, 4)))
	ap = m.T0[fA].(func(*base.Module, i) j)(m, af)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = l
	bu = base.I32_wrap_i64(j(v(ap)>>32)) + 1
	if u(base.I32_wrap_i64(ap)) < u(bu) {
		goto b
	}
	fC = *I(p.Add(a, u(ag)))
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(fC)), 32, 4)))
	fE = m.T0[fD].(func(*base.Module, i, j, i) i)(m, ag, base.I64_extend_i32_u(bu)<<32|ap&4294967295, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *I(p.Add(a, v(u(d))+4))
	fH = *I(p.Add(a, v(u(d))+60))
	fI = *I(p.Add(a, v(u(d))+56))
	bv = Fn14821(m, fG, fH, fI)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(d))+4))
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(fK)), 116, 4)))
	fM = m.T0[fL].(func(*base.Module, i, i) i)(m, bw, bv)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM != 0 {
		goto b
	}
	fO = Fn16583(m, c+112, bv)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if fO == 0 {
		goto b
	}
	goto c
a7:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = n
	fh = *I(p.Add(a, u(t)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(fh)), 52, 4)))
	ao = m.T0[fi].(func(*base.Module, i) j)(m, t)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = l
	if base.I32_wrap_i64(ao) != -1 {
		goto bh
	}
	br = 0
	Fn52178(m, 4120, br, br)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto c
bh:
	fl = *I(p.Add(a, u(ae)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 32, 4)))
	fn = m.T0[fm].(func(*base.Module, i, j, i) i)(m, ae, (ao+1)&4294967295|ao&-4294967296, 1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *I(p.Add(a, v(u(d))+4))
	fq = *I(p.Add(a, v(u(d))+60))
	fr = *I(p.Add(a, v(u(d))+56))
	bs = Fn14821(m, fp, fq, fr)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(d))+4))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ft)), 116, 4)))
	fv = m.T0[fu].(func(*base.Module, i, i) i)(m, bt, bs)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != 0 {
		goto e
	}
	fx = Fn16583(m, c+112, bs)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx != 0 {
		goto c
	}
	goto e
a5:
	if bx != 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = n
	fV = *I(p.Add(a, u(ah)))
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(fV)), 52, 4)))
	bT = m.T0[fW].(func(*base.Module, i) j)(m, ah)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = l
	h9 = *J(p.Add(a, v(u(l1))+16))
	ia = *J(p.Add(a, v(u(l1))+24))
	if bT != h9-ia {
		goto b
	}
	fY = *I(p.Add(a, u(ai)))
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(fY)), 32, 4)))
	f0 = m.T0[fZ].(func(*base.Module, i, j, i) i)(m, ai, bT+-1, 1)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *I(p.Add(a, v(u(d))+4))
	f3 = *I(p.Add(a, v(u(d))+60))
	f4 = *I(p.Add(a, v(u(d))+56))
	bz = Fn14821(m, f2, f3, f4)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(d))+4))
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(f6)), 116, 4)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, bA, bz)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 != 0 {
		goto b
	}
	ga = Fn16583(m, c+112, bz)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga == 0 {
		goto b
	}
	goto c
aG:
	bC = *I(p.Add(a, v(u(d))+4))
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(gj)), 116, 4)))
	gl = m.T0[gk].(func(*base.Module, i, i) i)(m, bC, aj)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if gl != 0 {
		goto b
	}
	gn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))) = b(gn)
	gp = *I(p.Add(a, v(u(l0))+4))
	bD = 1
	gq = Fn27328(m, gp, d, aj, bD, bD, c+112)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq != 0 {
		goto c
	}
	gs = *I(p.Add(a, v(u(d))+184))
	if gs == 0 {
		goto bi
	}
	w = *I(p.Add(a, v(u(d))+4))
	bE = 0
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(gt)), 468, 4)))
	gv = m.T0[gu].(func(*base.Module, i, i, i) i)(m, w, bE, bE)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv != 0 {
		goto bj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 288, 4))) = 1
bj:
	bF = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 260, 4))) = bF
	*B(p.Add(a, v(u(w))+177)) = b(bF)
bi:
	gx = i(*B(p.Add(a, v(u(c))+112)))
	if gx != 0 {
		goto z
	}
	if N == 0 {
		goto bk
	}
	ic = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if ic != 0 {
		goto z
	}
bk:
	id = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l2))) = id + 1
z:
	bG = *I(p.Add(a, v(u(l0))+16))
	gy = *I(p.Add(a, v(u(l0))+20))
	x = bG
bl:
	if x == bG+gy*56 {
		goto b
	}
	gz = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 1))))
	if gz != 1 {
		goto A
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	gA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 1))))
	if gA != 1 {
		goto A
	}
	gB = *I(p.Add(a, v(u(ak))+8))
	ie = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 8)))
	gC = Fn27329(m, gB, ie)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
A:
	x = x + 56
	goto bl
aD:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bI = 3
	goto U
Z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bJ = 3
	goto Y
ad:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bK = 3
	goto ac
ah:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bL = 3
	goto ag
al:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bM = 3
	goto ak
ap:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bN = 3
	goto ao
}
func Fn16619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, bU, c, d, G, h, ar, bV, bW, as, bX, H, A, at, au, bY i
	var av, r, K, bZ, b0, b1, b2, b3, aw, L, b4, b5, ax, ay, az, b6 i
	var b7, N, b8, b9, aA, ca, cb, aB, cc, aC, O, P, cd, ce, aD, aE i
	var aF, cf, cg, aG, aH, aI, ch, ci, l, n, o, cj, ck, cl, cm, cn i
	var aJ, Q, co, cp, aK, cq, cr, cs, ct, q, cu, cv, cw, C, cx, cy i
	var cz, aL, cA, cB, aM, cC, cD, aN, aO, cE, cF, cG, cH, cI, R, T i
	var aP, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, aQ, db, V i
	var aR, aS, s, aT, dc, dd, de, df, dg, dh, di, dj, dk, dl, aU, dm i
	var dn, do, aV, dp, dq, dr, ds, dt, aW, W, aX, du, dv, dw, dx, dy i
	var aY, dz, aZ, dA, dB, dC, dD, dE, a0, dF, dG, dH, a1, a2, dI, dJ i
	var dK, dL, dM, a3, a4, dN, dO, dP, dQ, a5, dR, dS, dT, a6, dU, dV i
	var dW, dX, dY, a7, dZ, X, a8, a9, d0, e, d1, d2, d3, d4, d5, d6 i
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, ba, eg, bb, eh, ei, ej, ek i
	var bc, el, em, en, f, bd, eo, ep, eq, er, be, Y, bf, bg, D, es i
	var Z, et, eu, ev, ew, bh, ex, ey, ez, eA, eB, eC, eD, aa, eE, eF i
	var eG, ab, eH, eI, eJ, eK, eL, eM, eN, bi, eO, bj, eP, eQ, eR, eS i
	var bk, eT, eU, eV, g, bl, eW, eX, eY, eZ, bm, ac, bn, bo, E, e0 i
	var ad, e1, e2, e3, e4, bp, e5, e6, e7, e8, e9, fa, fb, bq, fc, t i
	var fd, fe, ff, fg, fh, fi, fj, ae, br, fk, fl, fm, fn, fo, fp, fq i
	var fr, bs, fs, bt, ft, fu, fv, fw, fx, fy, af, fz, fA, fB, ag, bu i
	var fC, fD, fE, fF, fG, fH, fI, bv, fJ, bw, fK, fL, fM, fN, fO, fP i
	var bx, fQ, by, fR, fS, fT, fU, ah, fV, fW, fX, ai, fY, fZ, f0, f1 i
	var f2, f3, f4, bz, f5, bA, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf i
	var bB, gg, gh, aj, gi, bC, gj, gk, gl, gm, gn, gp, bD, gq, gr, gs i
	var w, bE, gt, gu, gv, gw, bF, gx, bG, gy, x, gz, ak, gA, gB, gC i
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS i
	var gT, gU, gV, gW, gX, gY, gZ, g0, y, g1, g2, g3, g4, bH, g5, g6 i
	var g7, g8, g9, bI, ha, hb, hc, hd, he, hf, hg, hh, bJ, hi, hj, hk i
	var hl, hm, hn, ho, hp, bK, hq, hr, hs, ht, hu, hv, hw, hx, bL, hy i
	var hz, hA, hB, hC, hD, hE, hF, bM, hG, hH, hI, hJ, hK, hL, hM, hN i
	var bN, hO, hP, hQ, z i
	var hR, hS, hT, hU, hV, hW, F, hX, bO, hY, hZ, bP, al, am, h0, bQ j
	var h1, h2, an, h3, h4, bR, h5, h6, bS, h7, ao, ap, h8, bT, h9, ia j
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b2, dd, dj, dr, dv, dC, dK, dP, dW, d3, eb, ev, ex, eJ, e3, e5
	_, _, _, _, _, _, _, _, _, _, _, _ = ff, fn, fE, fT, f0, gC, gK, gN, gQ, gT, gW, gZ
	aq = 0
	bU = m.G0
	c = bU - 128
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = 0
	z = G + i(k[3])
	h = G + 6936
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6936, 4)))
	if ar == aq {
		goto r
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if bV == 0 {
		goto r
	}
	Fn20658(m, c+96, h, 1, 0, 128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto d
	}
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 4)))
	if as != 0 {
		A = as
		goto B
	}
	bX = i(*B(p.Add(a, v(u(d))+204)))
	if bX != 0 {
		goto C
	}
	H = 1
D:
	*I(p.Add(a, v(u(d))+208)) = H
	A = H
B:
	if 6 < u(A) {
		r = 0
		goto h
	}
	at = i(1) << (uint(A) % 32)
	if at&6 != 0 {
		goto E
	}
	if at&24 != 0 {
		goto F
	}
	au = 0
	if i(1)<<(uint(A)%32)&96 == au {
		r = au
		goto h
	}
	r = 70909
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+80)) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if K != 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+64)) = 0
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
l:
	N = *I(p.Add(a, v(u(d))+200))
	if N != 0 {
		goto I
	}
	b8 = *I(p.Add(a, v(u(d))+184))
	if b8 == 0 {
		goto J
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if b9 != 0 {
		goto K
	}
	aA = 450151
L:
	O = aA
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	P = *I(p.Add(a, u(z)))
	if P != 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
m:
	aG = *I(p.Add(a, v(u(d))+200))
	if aG != 0 {
		goto N
	}
	aH = 0
	l = aH
	n = aH
O:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if o == 0 {
		goto i
	}
	cj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 605, 1))) = b(cj)
	ck = *I(p.Add(a, v(u(o))+520))
	if ck == 0 {
		goto i
	}
	cl = i(*B(p.Add(a, v(u(o))+525)))
	if cl != 0 {
		goto i
	}
	cm = *I(p.Add(a, v(u(o))+516))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4)))
	aJ = o + 512
P:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if Q == cn {
		goto i
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	Fn13864(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto f
	}
	aJ = Q
	goto P
d:
	return 0
C:
	H = 2
	goto D
E:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if bY == 1 {
		goto Q
	}
	av = 286171
R:
	r = av
	goto h
F:
	r = 97092
	goto h
Q:
	av = 367141
	goto R
t:
	g5 = i(*B(p.Add(a, v(u(c))+16)))
	if g5&1 == 0 {
		goto S
	}
	g6 = *I(p.Add(a, v(u(c))+20))
	g7 = *I(p.Add(a, v(u(c))+24))
	g8 = i(*B(p.Add(a, v(u(c))+18)))
	g9 = i(*B(p.Add(a, v(u(c))+17)))
	if g9 != 0 {
		goto T
	}
	bI = 2
U:
	ha = i(*S(p.Add(a, base.MemoryEA(m, v(u(bI)), 10214465, 1))))
	Fn20663(m, g6, g7, g8, ha)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto V
	}
S:
	hd = i(*B(p.Add(a, v(u(c))+32)))
	if hd&1 == 0 {
		goto W
	}
	he = *I(p.Add(a, v(u(c))+36))
	hf = *I(p.Add(a, v(u(c))+40))
	hg = i(*B(p.Add(a, v(u(c))+34)))
	hh = i(*B(p.Add(a, v(u(c))+33)))
	if hh != 0 {
		goto X
	}
	bJ = 2
Y:
	hi = i(*S(p.Add(a, base.MemoryEA(m, v(u(bJ)), 10214465, 1))))
	Fn20663(m, he, hf, hg, hi)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto Z
	}
W:
	hl = i(*B(p.Add(a, v(u(c))+48)))
	if hl&1 == 0 {
		goto aa
	}
	hm = *I(p.Add(a, v(u(c))+52))
	hn = *I(p.Add(a, v(u(c))+56))
	ho = i(*B(p.Add(a, v(u(c))+50)))
	hp = i(*B(p.Add(a, v(u(c))+49)))
	if hp != 0 {
		goto ab
	}
	bK = 2
ac:
	hq = i(*S(p.Add(a, base.MemoryEA(m, v(u(bK)), 10214465, 1))))
	Fn20663(m, hm, hn, ho, hq)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto ad
	}
aa:
	ht = i(*B(p.Add(a, v(u(c))+64)))
	if ht&1 == 0 {
		goto ae
	}
	hu = *I(p.Add(a, v(u(c))+68))
	hv = *I(p.Add(a, v(u(c))+72))
	hw = i(*B(p.Add(a, v(u(c))+66)))
	hx = i(*B(p.Add(a, v(u(c))+65)))
	if hx != 0 {
		goto af
	}
	bL = 2
ag:
	hy = i(*S(p.Add(a, base.MemoryEA(m, v(u(bL)), 10214465, 1))))
	Fn20663(m, hu, hv, hw, hy)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto ah
	}
ae:
	hB = i(*B(p.Add(a, v(u(c))+80)))
	if hB&1 == 0 {
		goto ai
	}
	hC = *I(p.Add(a, v(u(c))+84))
	hD = *I(p.Add(a, v(u(c))+88))
	hE = i(*B(p.Add(a, v(u(c))+82)))
	hF = i(*B(p.Add(a, v(u(c))+81)))
	if hF != 0 {
		goto aj
	}
	bM = 2
ak:
	hG = i(*S(p.Add(a, base.MemoryEA(m, v(u(bM)), 10214465, 1))))
	Fn20663(m, hC, hD, hE, hG)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto al
	}
ai:
	hJ = i(*B(p.Add(a, v(u(c))+96)))
	if hJ&1 == 0 {
		goto am
	}
	hK = *I(p.Add(a, v(u(c))+100))
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	hM = i(*B(p.Add(a, v(u(c))+98)))
	hN = i(*B(p.Add(a, v(u(c))+97)))
	if hN != 0 {
		goto an
	}
	bN = 2
ao:
	hO = i(*S(p.Add(a, base.MemoryEA(m, v(u(bN)), 10214465, 1))))
	Fn20663(m, hK, hL, hM, hO)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto ap
	}
am:
	m.G0 = c + 128
	return bH
g:
	g1 = *I(p.Add(a, u(q)))
	g2 = *I(p.Add(a, base.MemoryEA(m, v(u(g1)), 36, 4)))
	m.T0[g2].(func(*base.Module, i))(m, q)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto aq
	}
	bH = y
	goto t
c:
	y = 1
	goto g
n:
	gY = i(m.ExcTag)
	im = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gZ = Fn10058(m, c+96)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto d
	}
	{
		m.ExcTag = u(gY)
		m.ExcVals[0] = v(im)
		m.ExcPending = 1
	}
	goto d
j:
	gV = i(m.ExcTag)
	il = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gW = Fn10058(m, c+80)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto n
	}
	{
		m.ExcTag = u(gV)
		m.ExcVals[0] = v(il)
		m.ExcPending = 1
	}
	goto n
o:
	gS = i(m.ExcTag)
	ik = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gT = Fn10058(m, c+64)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto j
	}
	{
		m.ExcTag = u(gS)
		m.ExcVals[0] = v(ik)
		m.ExcPending = 1
	}
	goto j
u:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if b4 != 0 {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	az = L
as:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if b6 == 0 {
		goto l
	}
	Fn20658(m, c+48, h, 1, 0, 128)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto o
	}
	goto l
G:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if bZ == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
		*J(p.Add(a, v(u(c))+64)) = 0
		L = K
		goto u
	}
	Fn20658(m, c+80, h, 1, r, 128)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto n
	}
	b1 = i(*B(p.Add(a, v(u(c))+80)))
	if b1&1 == 0 {
		goto at
	}
	hR = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	b2 = Fn20667(m, c+80, 1499119, hR)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto j
	}
at:
	aw = *I(p.Add(a, u(z)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+64)) = 0
	if aw != 0 {
		L = aw
		goto u
	}
	goto H
ar:
	Fn20658(m, c+64, h, 0, 123816, 128)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto j
	}
	ax = *I(p.Add(a, u(z)))
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ay
	*J(p.Add(a, v(u(c))+48)) = 0
	if ax == ay {
		goto l
	}
	az = ax
	goto as
I:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	if cc != 0 {
		goto au
	}
	aC = 36453
av:
	O = aC
	goto s
J:
	ca = *I(p.Add(a, u(d)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 372, 4)))
	if cb != 0 {
		goto aw
	}
	aB = 279619
ax:
	O = aB
	goto s
K:
	aA = 279619
	goto L
aw:
	aB = 36453
	goto ax
au:
	aC = 416571
	goto av
p:
	gP = i(m.ExcTag)
	ij = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gQ = Fn10058(m, c+48)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto o
	}
	{
		m.ExcTag = u(gP)
		m.ExcVals[0] = v(ij)
		m.ExcPending = 1
	}
	goto o
q:
	gM = i(m.ExcTag)
	ii = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gN = Fn10058(m, c+32)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto p
	}
	{
		m.ExcTag = u(gM)
		m.ExcVals[0] = v(ii)
		m.ExcPending = 1
	}
	goto p
M:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if cd != 0 {
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	aF = P
az:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if cf == 0 {
		goto m
	}
	Fn20658(m, c+16, h, 0, 123816, 128)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto q
	}
	goto m
ay:
	Fn20658(m, c+32, h, 1, O, 128)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto p
	}
	aD = *I(p.Add(a, u(z)))
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aE
	*J(p.Add(a, v(u(c))+16)) = 0
	if aD == aE {
		goto m
	}
	aF = aD
	goto az
N:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	ch = *I(p.Add(a, u(d)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 368, 4)))
	l = aI
	n = aI + ci
	goto O
f:
	gJ = i(m.ExcTag)
	ih = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gK = Fn10058(m, c+16)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto q
	}
	{
		m.ExcTag = u(gJ)
		m.ExcVals[0] = v(ih)
		m.ExcPending = 1
	}
	goto q
i:
	aK = *I(p.Add(a, u(l1)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 8, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, aK)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto f
	}
	if cs != 0 {
		bH = 1
		goto t
	}
	q = *I(p.Add(a, u(l1)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 32, 4)))
	m.T0[cv].(func(*base.Module, i))(m, q)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto f
	}
	C = 0
b:
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if v(hT) <= v(hS) {
		y = C
		goto g
	}
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 1))))
	if cx == 0 {
		goto aA
	}
	cy = Fn16577(m, l0+488, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	R = cy
aB:
	if 0 < R {
		goto c
	}
	T = R
v:
	aP = *I(p.Add(a, v(u(l0))+4))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8964, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 72, 4)))
	if cK == 3 {
		goto c
	}
	if -1 < T {
		goto aC
	}
	cL = i(*B(p.Add(a, v(u(l0))+88)))
	if cL != 1 {
		y = C
		goto g
	}
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	hV = *J(p.Add(a, v(u(l1))+16))
	if hU+1 != hV {
		y = C
		goto g
	}
	cM = Fn16632(m, l0, d, l2)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto c
	}
	y = C
	goto g
a:
	gE = i(m.ExcTag)
	ig = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(gF)), 36, 4)))
	m.T0[gG].(func(*base.Module, i))(m, q)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto aD
	}
	{
		m.ExcTag = u(gE)
		m.ExcVals[0] = v(ig)
		m.ExcPending = 1
	}
	goto f
aA:
	aL = *I(p.Add(a, u(l1)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 12, 4)))
	aM = m.T0[cB].(func(*base.Module, i) i)(m, aL)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if aM != 0 {
		R = aM
		goto aB
	}
	cD = *I(p.Add(a, v(u(l0))+112))
	aN = 1
	*I(p.Add(a, v(u(l0))+112)) = cD + aN
	aO = 0
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))))
	if cE != aN {
		T = aO
		goto v
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	cG = *I(p.Add(a, v(u(l0))+4))
	cH = Fn25240(m, cF, cG, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto c
	}
	T = aO
	goto v
aC:
	cO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aP, i(6288), 4)))))
	if cO == 0 {
		goto aE
	}
	cP = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
aE:
	if N != 0 {
		goto aF
	}
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if cR != 0 {
		goto e
	}
	cS = Fn25290(m, d)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 0 {
		goto b
	}
e:
	gg = *I(p.Add(a, v(u(d))+4))
	gh = *I(p.Add(a, v(u(d))+56))
	aj = Fn14820(m, gg, gh)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if aj != 0 {
		goto aG
	}
	ib = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l2))) = ib + 1
	goto b
aF:
	cU = i(*B(p.Add(a, v(u(l0))+88)))
	if cU != 1 {
		goto aH
	}
	cV = i(*B(p.Add(a, v(u(l0))+492)))
	if cV != 4 {
		goto aI
	}
	cW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))) = b(cW)
	cX = *I(p.Add(a, v(u(l0))+8))
	cY = Fn16633(m, l0, cX, 1, c+112, c+127)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto c
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))))
	if c0 != 0 {
		goto aJ
	}
	c1 = Fn16634(m, l0, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
aJ:
	c3 = *I(p.Add(a, v(u(l0))+4))
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(c3)), 2008, 8)))
	*J(p.Add(a, u(c))) = hW
	Fn52178(m, 1037, 1024, c)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
w:
	if bB == 0 {
		goto b
	}
	goto c
k:
	gc = Fn16634(m, l0, 0)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc == 0 {
		goto b
	}
	ge = Fn16635(m, l0, l1, l2)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bB = ge
	goto w
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = l0 + 12
	*I(p.Add(a, v(u(c))+112)) = l0
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*I(p.Add(a, v(u(c))+116)) = d
	a7 = *I(p.Add(a, v(u(d))+208))
	if a7 != 0 {
		a8 = a7
		goto aK
	}
	dZ = i(*B(p.Add(a, v(u(d))+204)))
	if dZ != 0 {
		goto aL
	}
	X = 1
aM:
	*I(p.Add(a, v(u(d))+208)) = X
	a8 = X
aK:
	switch a8 + -3 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2, 3:
		goto aP
	default:
		goto e
	}
aI:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	c5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))) = b(c5)
	c6 = Fn16633(m, l0, d, base.B2i32(F == 0), c+112, c+127)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto c
	}
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))))
	if c8 != 1 {
		goto aQ
	}
	c9 = Fn16635(m, l0, l1, l2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bB = c9
	goto w
aQ:
	aQ = *I(p.Add(a, v(u(d))+208))
	if aQ != 0 {
		aR = aQ
		goto aR
	}
	db = i(*B(p.Add(a, v(u(d))+204)))
	if db != 0 {
		goto aS
	}
	V = 1
aT:
	*I(p.Add(a, v(u(d))+208)) = V
	aR = V
aR:
	switch aR + -3 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2, 3:
		goto aW
	default:
		goto k
	}
aS:
	V = 2
	goto aT
aV:
	a3 = i(*B(p.Add(a, v(u(c))+112)))
	if F != 0 {
		goto aX
	}
	if a3&1 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(d))+200))
	h0 = *J(p.Add(a, v(u(l1))+16))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 32, 4)))
	dP = m.T0[dO].(func(*base.Module, i, j, i) i)(m, a4, h0+-1, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto k
aU:
	aW = i(*B(p.Add(a, v(u(c))+112)))
	if F != 0 {
		goto aY
	}
	W = *I(p.Add(a, v(u(d))+200))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aW&1 != 0 {
		goto aZ
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 32, 4)))
	dv = m.T0[du].(func(*base.Module, i, j, i) i)(m, W, 1, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto k
aW:
	aS = i(*B(p.Add(a, v(u(c))+112)))
	if F != 0 {
		goto a0
	}
	s = *I(p.Add(a, v(u(d))+200))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aS&1 != 0 {
		goto a1
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	dd = m.T0[dc].(func(*base.Module, i, j, i) i)(m, s, 1, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto k
a0:
	if aS&1 == 0 {
		goto b
	}
	aU = *I(p.Add(a, v(u(d))+200))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 52, 4)))
	bO = m.T0[dn].(func(*base.Module, i) j)(m, aU)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if bO == 0 {
		goto b
	}
	aV = *I(p.Add(a, v(u(d))+200))
	hY = *J(p.Add(a, v(u(l1))+24))
	hZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	if v(hY) < v(hZ) {
		goto a2
	}
	bP = 0
a3:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 32, 4)))
	dr = m.T0[dq].(func(*base.Module, i, j, i) i)(m, aV, bP, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn16636(m, l0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
a1:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 52, 4)))
	hX = m.T0[df].(func(*base.Module, i) j)(m, s)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *I(p.Add(a, u(s)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 32, 4)))
	dj = m.T0[di].(func(*base.Module, i, j, i) i)(m, s, hX+1, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn16636(m, l0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
a2:
	bP = bO + -1
	goto a3
aY:
	if aW&1 == 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(d))+200))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 52, 4)))
	am = m.T0[dG].(func(*base.Module, i) j)(m, a0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	a1 = base.I32_wrap_i64(j(v(am)>>32)) + 1
	if u(base.I32_wrap_i64(am)) < u(a1) {
		goto b
	}
	a2 = *I(p.Add(a, v(u(d))+200))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 32, 4)))
	dK = m.T0[dJ].(func(*base.Module, i, j, i) i)(m, a2, base.I64_extend_i32_u(a1)<<32|am&4294967295, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn16636(m, l0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
aZ:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 52, 4)))
	al = m.T0[dx].(func(*base.Module, i) j)(m, W)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if base.I32_wrap_i64(al) != -1 {
		goto a4
	}
	aY = 0
	Fn52178(m, 4120, aY, aY)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
a4:
	aZ = *I(p.Add(a, v(u(d))+200))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 32, 4)))
	dC = m.T0[dB].(func(*base.Module, i, j, i) i)(m, aZ, (al+1)&4294967295|al&-4294967296, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn16636(m, l0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto b
aX:
	if a3&1 == 0 {
		goto b
	}
	a5 = *I(p.Add(a, v(u(d))+200))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 52, 4)))
	bQ = m.T0[dS].(func(*base.Module, i) j)(m, a5)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	h1 = *J(p.Add(a, v(u(l1))+16))
	h2 = *J(p.Add(a, v(u(l1))+24))
	if bQ != h1-h2 {
		goto b
	}
	a6 = *I(p.Add(a, v(u(d))+200))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 32, 4)))
	dW = m.T0[dV].(func(*base.Module, i, j, i) i)(m, a6, bQ+-1, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn16636(m, l0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
aL:
	X = 2
	goto aM
aO:
	bx = Fn25290(m, d)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if an != 0 {
		goto a5
	}
	if bx == 0 {
		goto b
	}
	by = *I(p.Add(a, v(u(d))+200))
	h8 = *J(p.Add(a, v(u(l1))+16))
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(fR)), 32, 4)))
	fT = m.T0[fS].(func(*base.Module, i, j, i) i)(m, by, h8+-1, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto e
aN:
	bq = Fn25290(m, d)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if an != 0 {
		goto a6
	}
	t = *I(p.Add(a, v(u(d))+200))
	if bq == 0 {
		goto a7
	}
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(fd)), 32, 4)))
	ff = m.T0[fe].(func(*base.Module, i, j, i) i)(m, t, 1, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto e
aP:
	a9 = Fn25290(m, d)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if an != 0 {
		goto a8
	}
	e = *I(p.Add(a, v(u(d))+200))
	if a9 == 0 {
		goto a9
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 32, 4)))
	d3 = m.T0[d2].(func(*base.Module, i, j, i) i)(m, e, 1, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto e
a8:
	if a9 != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = n
	eE = *I(p.Add(a, u(aa)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 52, 4)))
	bR = m.T0[eF].(func(*base.Module, i) j)(m, aa)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = l
	if bR == 0 {
		goto b
	}
	h5 = *J(p.Add(a, v(u(l1))+24))
	h6 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	if v(h5) < v(h6) {
		goto ba
	}
	bS = 0
bb:
	eH = *I(p.Add(a, u(ab)))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 32, 4)))
	eJ = m.T0[eI].(func(*base.Module, i, j, i) i)(m, ab, bS, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *I(p.Add(a, v(u(d))+4))
	eM = *I(p.Add(a, v(u(d))+60))
	eN = *I(p.Add(a, v(u(d))+56))
	bi = Fn14821(m, eL, eM, eN)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(d))+4))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 116, 4)))
	eR = m.T0[eQ].(func(*base.Module, i, i) i)(m, bj, bi)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		goto b
	}
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))) = b(bk)
	eT = *I(p.Add(a, v(u(l0))+4))
	eU = Fn27328(m, eT, d, bi, bk, 1, c+127)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(d))+4))
	bl = 0
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(eW)), 468, 4)))
	eY = m.T0[eX].(func(*base.Module, i, i, i) i)(m, g, bl, bl)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto bc
	}
	bm = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = bm
	*B(p.Add(a, v(u(g))+177)) = b(bm)
	goto c
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = n
	d5 = *I(p.Add(a, u(e)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 52, 4)))
	h3 = m.T0[d6].(func(*base.Module, i) j)(m, e)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(d8)), 4, 4))) = l
	d9 = *I(p.Add(a, u(e)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 32, 4)))
	eb = m.T0[ea].(func(*base.Module, i, j, i) i)(m, e, h3+1, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *I(p.Add(a, v(u(d))+4))
	ee = *I(p.Add(a, v(u(d))+60))
	ef = *I(p.Add(a, v(u(d))+56))
	ba = Fn14821(m, ed, ee, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(d))+4))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 116, 4)))
	ej = m.T0[ei].(func(*base.Module, i, i) i)(m, bb, ba)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		goto b
	}
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))) = b(bc)
	el = *I(p.Add(a, v(u(l0))+4))
	em = Fn27328(m, el, d, ba, bc, 1, c+127)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(d))+4))
	bd = 0
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 468, 4)))
	eq = m.T0[ep].(func(*base.Module, i, i, i) i)(m, f, bd, bd)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 0 {
		be = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 260, 4))) = be
		*B(p.Add(a, v(u(f))+177)) = b(be)
		goto c
	}
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 260, 4))) = Y
	*B(p.Add(a, v(u(f))+177)) = b(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4))) = 1
	bf = *I(p.Add(a, v(u(l0))+20))
	if bf == Y {
		goto bd
	}
	bg = *I(p.Add(a, v(u(l0))+16))
	D = bg
be:
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 1))))
	if es != 1 {
		goto x
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if et != 1 {
		goto x
	}
	eu = *I(p.Add(a, v(u(Z))+8))
	h4 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 8)))
	ev = Fn27329(m, eu, h4)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
x:
	bh = D + 56
	if bh != bg+bf*56 {
		D = bh
		goto be
	}
bd:
	ex = Fn25290(m, d)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *I(p.Add(a, v(u(d))+4))
	eA = *I(p.Add(a, v(u(d))+60))
	eB = *I(p.Add(a, v(u(d))+56))
	eC = Fn14821(m, ez, eA, eB)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		goto b
	}
	goto c
ba:
	bS = bR + -1
	goto bb
bc:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = ac
	*B(p.Add(a, v(u(g))+177)) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 4))) = 1
	bn = *I(p.Add(a, v(u(l0))+20))
	if bn == ac {
		goto bf
	}
	bo = *I(p.Add(a, v(u(l0))+16))
	E = bo
bg:
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 1))))
	if e0 != 1 {
		goto y
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))))
	if e1 != 1 {
		goto y
	}
	e2 = *I(p.Add(a, v(u(ad))+8))
	h7 = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 8)))
	e3 = Fn27329(m, e2, h7)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
y:
	bp = E + 56
	if bp != bo+bn*56 {
		E = bp
		goto bg
	}
bf:
	e5 = Fn25290(m, d)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *I(p.Add(a, v(u(d))+4))
	e8 = *I(p.Add(a, v(u(d))+60))
	e9 = *I(p.Add(a, v(u(d))+56))
	fa = Fn14821(m, e7, e8, e9)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		goto b
	}
	goto c
a6:
	if bq != 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = n
	fz = *I(p.Add(a, u(af)))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(fz)), 52, 4)))
	ap = m.T0[fA].(func(*base.Module, i) j)(m, af)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = l
	bu = base.I32_wrap_i64(j(v(ap)>>32)) + 1
	if u(base.I32_wrap_i64(ap)) < u(bu) {
		goto b
	}
	fC = *I(p.Add(a, u(ag)))
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(fC)), 32, 4)))
	fE = m.T0[fD].(func(*base.Module, i, j, i) i)(m, ag, base.I64_extend_i32_u(bu)<<32|ap&4294967295, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *I(p.Add(a, v(u(d))+4))
	fH = *I(p.Add(a, v(u(d))+60))
	fI = *I(p.Add(a, v(u(d))+56))
	bv = Fn14821(m, fG, fH, fI)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(d))+4))
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(fK)), 116, 4)))
	fM = m.T0[fL].(func(*base.Module, i, i) i)(m, bw, bv)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM != 0 {
		goto b
	}
	fO = Fn16637(m, c+112, bv)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if fO == 0 {
		goto b
	}
	goto c
a7:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = n
	fh = *I(p.Add(a, u(t)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(fh)), 52, 4)))
	ao = m.T0[fi].(func(*base.Module, i) j)(m, t)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = l
	if base.I32_wrap_i64(ao) != -1 {
		goto bh
	}
	br = 0
	Fn52178(m, 4120, br, br)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto c
bh:
	fl = *I(p.Add(a, u(ae)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 32, 4)))
	fn = m.T0[fm].(func(*base.Module, i, j, i) i)(m, ae, (ao+1)&4294967295|ao&-4294967296, 1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *I(p.Add(a, v(u(d))+4))
	fq = *I(p.Add(a, v(u(d))+60))
	fr = *I(p.Add(a, v(u(d))+56))
	bs = Fn14821(m, fp, fq, fr)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(d))+4))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ft)), 116, 4)))
	fv = m.T0[fu].(func(*base.Module, i, i) i)(m, bt, bs)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != 0 {
		goto e
	}
	fx = Fn16637(m, c+112, bs)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx != 0 {
		goto c
	}
	goto e
a5:
	if bx != 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = n
	fV = *I(p.Add(a, u(ah)))
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(fV)), 52, 4)))
	bT = m.T0[fW].(func(*base.Module, i) j)(m, ah)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(d))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = l
	h9 = *J(p.Add(a, v(u(l1))+16))
	ia = *J(p.Add(a, v(u(l1))+24))
	if bT != h9-ia {
		goto b
	}
	fY = *I(p.Add(a, u(ai)))
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(fY)), 32, 4)))
	f0 = m.T0[fZ].(func(*base.Module, i, j, i) i)(m, ai, bT+-1, 1)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *I(p.Add(a, v(u(d))+4))
	f3 = *I(p.Add(a, v(u(d))+60))
	f4 = *I(p.Add(a, v(u(d))+56))
	bz = Fn14821(m, f2, f3, f4)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(d))+4))
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(f6)), 116, 4)))
	f8 = m.T0[f7].(func(*base.Module, i, i) i)(m, bA, bz)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 != 0 {
		goto b
	}
	ga = Fn16637(m, c+112, bz)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga == 0 {
		goto b
	}
	goto c
aG:
	bC = *I(p.Add(a, v(u(d))+4))
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(gj)), 116, 4)))
	gl = m.T0[gk].(func(*base.Module, i, i) i)(m, bC, aj)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if gl != 0 {
		goto b
	}
	gn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))) = b(gn)
	gp = *I(p.Add(a, v(u(l0))+4))
	bD = 1
	gq = Fn27328(m, gp, d, aj, bD, bD, c+112)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq != 0 {
		goto c
	}
	gs = *I(p.Add(a, v(u(d))+184))
	if gs == 0 {
		goto bi
	}
	w = *I(p.Add(a, v(u(d))+4))
	bE = 0
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(gt)), 468, 4)))
	gv = m.T0[gu].(func(*base.Module, i, i, i) i)(m, w, bE, bE)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv != 0 {
		goto bj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 288, 4))) = 1
bj:
	bF = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 260, 4))) = bF
	*B(p.Add(a, v(u(w))+177)) = b(bF)
bi:
	gx = i(*B(p.Add(a, v(u(c))+112)))
	if gx != 0 {
		goto z
	}
	if N == 0 {
		goto bk
	}
	ic = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if ic != 0 {
		goto z
	}
bk:
	id = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l2))) = id + 1
z:
	bG = *I(p.Add(a, v(u(l0))+16))
	gy = *I(p.Add(a, v(u(l0))+20))
	x = bG
bl:
	if x == bG+gy*56 {
		goto b
	}
	gz = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 1))))
	if gz != 1 {
		goto A
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	gA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 1))))
	if gA != 1 {
		goto A
	}
	gB = *I(p.Add(a, v(u(ak))+8))
	ie = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 8)))
	gC = Fn27329(m, gB, ie)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
A:
	x = x + 56
	goto bl
aD:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bI = 3
	goto U
Z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bJ = 3
	goto Y
ad:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bK = 3
	goto ac
ah:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bL = 3
	goto ag
al:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bM = 3
	goto ak
ap:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bN = 3
	goto ao
}
func Fn20224(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g, h, j, k, l, n, o, q, r, s, t, e, w i
	var x, y, z, A, B, C, D, E, F, b i
	f = m.G0
	c = f - 16
	m.G0 = c
	d = 1
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	j = Fn16390(m, h, 20000, c+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		b = d
		goto b
	}
	l = Fn20272(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	o = Fn20225(m, l0, 68)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		b = d
		goto b
	}
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	s = Fn20272(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	e = Fn9798(m, 184)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	x = Fn20273(m, r)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+52))
	A = Fn20273(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn10092(m, e, x, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 9760504
e:
	*I(p.Add(a, v(u(l0))+52)) = e
	E = Fn20225(m, l0, 68)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	b = d
b:
	m.G0 = c + 16
	return b
a:
	return 0
c:
	b = 0
	goto b
}
func Fn20272(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, c, n, o, q, r, s, t, b, w i
	var d, x, y i
	e = Fn20312(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	g = Fn20225(m, l0, 67)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	k = Fn20312(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 1
c:
	return 0
a:
	return 0
b:
	return 1
e:
	c = Fn9798(m, 200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	o = Fn20273(m, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+52))
	s = Fn20273(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = Fn10092(m, c, o, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4))) = d
	*I(p.Add(a, u(b))) = 9761284
	*I(p.Add(a, v(u(b))+188)) = 14814388
	*I(p.Add(a, v(u(b))+184)) = d
	*I(p.Add(a, v(u(b))+192)) = b + 188
f:
	*I(p.Add(a, v(u(l0))+52)) = c
	x = Fn20225(m, l0, 67)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn20312(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, b, r, s, h, t, e, k, l, f, w, x, y, z, A i
	var B, C, n, D, E, g, F, G, H, K, o, L, N, c i
	var O, P, Q, R, S j
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	r = Fn20313(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = d
		goto b
	}
	h = b + 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = t
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = O
	e = l0 + 28
	k = l0 + 16
d:
	l = b + 24
	f = l0 + 36
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = w
	P = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	x = Fn20225(m, l0, 33)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	z = Fn20225(m, l0, 61)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	Q = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = Q
	R = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(e))) = R
	B = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = B
	C = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(f))) = C
e:
	n = 61
	D = Fn20225(m, l0, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		g = n
		goto c
	}
	c = 1
b:
	m.G0 = b + 32
	return c
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = g
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	G = Fn20313(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 1
	c = d
	goto b
f:
	g = 33
	goto c
g:
	K = *I(p.Add(a, v(u(l0))+52))
	o = Fn20314(m, l0, g, b, F, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	if o == 0 {
		c = d
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4)))
	*I(p.Add(a, u(h))) = N
	S = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(b))) = S
	goto d
}
func Fn20313(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, b, n, o, f, q, r, s, t, w, g, x, y, z, A i
	var h, e, B, C, D, E, k, F, G, c i
	var H, K j
	d = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn20315(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
	f = b + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = q
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = H
c:
	r = Fn20225(m, l0, 60)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	t = Fn20225(m, l0, 61)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	g = 60
f:
	e = g
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = e
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	C = Fn20315(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 1
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	x = Fn20225(m, l0, 62)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	c = 1
	goto b
e:
	g = 74
	goto f
i:
	z = Fn20225(m, l0, 61)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	h = 62
k:
	e = h
	goto g
j:
	h = 75
	goto k
h:
	E = *I(p.Add(a, v(u(l0))+52))
	k = Fn20314(m, l0, e, b, B, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	if k == 0 {
		c = d
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4)))
	*I(p.Add(a, u(f))) = G
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, u(b))) = K
	goto c
}
func Fn20315(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, f, x, y, z, d, A, g, h, c, k i
	var e, C, D, l i
	var n j
	o = Fn20317(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
d:
	r = Fn20225(m, l0, 43)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	t = Fn20225(m, l0, 45)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	return 1
b:
	return 0
a:
	return 0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	x = *I(p.Add(a, v(u(l0))+28))
	y = Fn20317(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 1
		goto b
	}
	d = Fn9798(m, 168)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+52))
	h = 0
	c = Fn12990(m, d)
	a = m.M
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = n
	*B(p.Add(a, v(u(c))+111)) = b(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = n
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(k)
	e = 1
	*I(p.Add(a, v(u(c))+136)) = e
	*B(p.Add(a, v(u(c))+132)) = b(e)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = h
	*I(p.Add(a, v(u(c))+124)) = g
	*I(p.Add(a, v(u(c))+120)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = e
	*I(p.Add(a, u(c))) = 9832664
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 111, 1))))
	D = k | C
	*B(p.Add(a, v(u(c))+111)) = b(D)
	if x == 43 {
		goto f
	}
	l = 9836780
g:
	*I(p.Add(a, u(c))) = l
e:
	*I(p.Add(a, v(u(l0))+52)) = d
	goto d
f:
	l = 9835976
	goto g
}
func Fn20317(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, K, L, N, O, P, Q, R, f, n, S, T, o, U, q, r i
	var c, s, h, V, W, t, X, w, x, d, y, k, Y, Z, z, aa i
	var A, C, e, D, l, ab, ac, g i
	var E, F, G j
	H = Fn20318(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
f:
	L = Fn20225(m, l0, 42)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	O = Fn20225(m, l0, 69)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	Q = Fn20225(m, l0, 70)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	return 1
e:
	return 0
a:
	return 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	n = *I(p.Add(a, v(u(l0))+28))
	S = Fn20318(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 1
		goto e
	}
	switch n + -69 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if n != 42 {
		goto f
	}
	o = Fn9798(m, 168)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+52))
	r = 0
	c = Fn12990(m, o)
	a = m.M
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = E
	*B(p.Add(a, v(u(c))+111)) = b(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = E
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(s)
	h = 1
	*I(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(h)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+124)) = q
	*I(p.Add(a, v(u(c))+120)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = h
	*I(p.Add(a, u(c))) = 9832664
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 111, 1))))
	W = s | V
	*B(p.Add(a, v(u(c))+111)) = b(W)
	*I(p.Add(a, u(c))) = 9837584
	g = c
d:
	*I(p.Add(a, v(u(l0))+52)) = g
	goto f
c:
	g = 0
	goto d
h:
	z = Fn9798(m, 168)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+52))
	C = 0
	e = Fn12990(m, z)
	a = m.M
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = G
	*B(p.Add(a, v(u(e))+111)) = b(C)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = G
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	*B(p.Add(a, v(u(e))+111)) = b(D)
	l = 1
	*I(p.Add(a, v(u(e))+136)) = l
	*B(p.Add(a, v(u(e))+132)) = b(l)
	*I(p.Add(a, v(u(e))+128)) = 2
	*I(p.Add(a, v(u(e))+112)) = C
	*I(p.Add(a, v(u(e))+124)) = A
	*I(p.Add(a, v(u(e))+120)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4))) = l
	*I(p.Add(a, u(e))) = 9832664
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*I(p.Add(a, v(u(e))+116)) = e + 120
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 111, 1))))
	ac = D | ab
	*B(p.Add(a, v(u(e))+111)) = b(ac)
	*I(p.Add(a, u(e))) = 9840024
	g = e
	goto d
g:
	t = Fn9798(m, 168)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+52))
	x = 0
	d = Fn12990(m, t)
	a = m.M
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = F
	*B(p.Add(a, v(u(d))+111)) = b(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = F
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(y)
	k = 1
	*I(p.Add(a, v(u(d))+136)) = k
	*B(p.Add(a, v(u(d))+132)) = b(k)
	*I(p.Add(a, v(u(d))+128)) = 2
	*I(p.Add(a, v(u(d))+112)) = x
	*I(p.Add(a, v(u(d))+124)) = w
	*I(p.Add(a, v(u(d))+120)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = k
	*I(p.Add(a, u(d))) = 9832664
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 111, 1))))
	Z = y | Y
	*B(p.Add(a, v(u(d))+111)) = b(Z)
	*I(p.Add(a, u(d))) = 9839220
	g = d
	goto d
}
func Fn20318(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, q, r, T, U, V, W, X, Y, Z, aa, ab, ac, w, k, ad i
	var ae, af, ag, ah, ai, x, aj, ak, al, am, c, an, ao, ap, y, l i
	var aq, z, ar, s, as, A, at, C, au, D, E, F, av, aw, ax, ay i
	var az, aA, d, aB, G, n, aC, K, aD, t, aE, L, aF, N, aG, o i
	var aH, e i
	var f, O, P, g, Q, R j
	S = m.G0
	q = S - 16
	m.G0 = q
	r = 0
	T = m.G1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	V = Fn16390(m, U, 20000, q+15)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		e = r
		goto b
	}
	X = Fn20225(m, l0, 45)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto d
	}
	Z = Fn20319(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		e = r
		goto b
	}
	ab = Fn20225(m, l0, 124)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	w = 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 116, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 22 {
		e = w
		goto b
	}
	ah = Fn20319(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto f
	}
	x = *I(p.Add(a, v(u(l0))+52))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 116, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 22 {
		goto g
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 1
	e = w
b:
	m.G0 = q + 16
	return e
a:
	return 0
c:
	e = 1
	goto b
d:
	az = Fn20318(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		e = r
		goto b
	}
	d = Fn9798(m, 168)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	n = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = g
	aC = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aC)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	K = 15060140
	*I(p.Add(a, v(u(d))+44)) = K
	*B(p.Add(a, v(u(d))+40)) = b(n)
	*I(p.Add(a, v(u(d))+36)) = n
	*I(p.Add(a, v(u(d))+32)) = K
	*I(p.Add(a, v(u(d))+28)) = n
	*J(p.Add(a, v(u(d))+20)) = g
	*I(p.Add(a, u(d))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(aD)
	*H(p.Add(a, v(u(d))+96)) = h(n)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = g
	t = 1
	*B(p.Add(a, v(u(d))+76)) = b(t)
	*J(p.Add(a, v(u(d))+68)) = g
	*B(p.Add(a, v(u(d))+64)) = b(t)
	*J(p.Add(a, v(u(d))+56)) = g
	aE = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aE&4096 != 0 {
		goto i
	}
	L = 3
j:
	*I(p.Add(a, v(u(d))+52)) = L
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = Q
	aF = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aF+384)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = aG
	*I(p.Add(a, v(u(N))+8)) = d
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = R
	o = 1
	*I(p.Add(a, v(u(d))+136)) = o
	*B(p.Add(a, v(u(d))+132)) = b(o)
	*I(p.Add(a, v(u(d))+128)) = o
	*I(p.Add(a, v(u(d))+112)) = 0
	*I(p.Add(a, v(u(d))+120)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = o
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, u(d))) = 9840824
	*I(p.Add(a, v(u(d))+116)) = d + 120
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(aH)
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = d
	goto c
g:
	c = Fn9798(m, 168)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	ap = *I(p.Add(a, v(u(l0))+64))
	y = *I(p.Add(a, v(u(l0))+52))
	l = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = f
	aq = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aq)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	z = 15060140
	*I(p.Add(a, v(u(c))+44)) = z
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = z
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	ar = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ar)
	*H(p.Add(a, v(u(c))+96)) = h(l)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	s = 1
	*B(p.Add(a, v(u(c))+76)) = b(s)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(s)
	*J(p.Add(a, v(u(c))+56)) = f
	as = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if as&4096 != 0 {
		goto l
	}
	A = 3
m:
	*I(p.Add(a, v(u(c))+52)) = A
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = O
	at = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(at+384)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = au
	*I(p.Add(a, v(u(C))+8)) = c
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = P
	D = 0
	*B(p.Add(a, v(u(c))+111)) = b(D)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = P
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(E)
	F = 1
	*I(p.Add(a, v(u(c))+136)) = F
	*B(p.Add(a, v(u(c))+132)) = b(F)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = D
	*I(p.Add(a, v(u(c))+124)) = y
	*I(p.Add(a, v(u(c))+120)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = ap
	*I(p.Add(a, v(u(c))+44)) = ao
	*I(p.Add(a, u(c))) = 10186332
	*I(p.Add(a, v(u(c))+116)) = c + 120
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 111, 1))))
	aw = E | av
	*B(p.Add(a, v(u(c))+111)) = b(aw)
k:
	*I(p.Add(a, v(u(l0))+52)) = c
	ax = Fn20225(m, l0, 124)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto e
	}
	goto c
l:
	A = s
	goto m
i:
	L = t
	goto j
}
func Fn20319(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, f, k, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, c, aS, aT i
	var aU, X, x, aV, Y, aW, D, aX, Z, aY, aa, aZ, r, a0, a1, a2 i
	var a3, a4, a5, a6, a7, s, a8, a9, ba, bb, bc, bd, be, bf, E, bg i
	var bh, bi, bj, bk, bl, F, bm, bn, bo, ab, ac, ad, G, bp, y, bq i
	var br, bs, K, bt, L, g, ae, N, af, ag, ah, bu, e, bv, bw, bx i
	var z, by, ai, bz, O, bA, aj, bB, ak, bC, al, P, t, bD, am, an i
	var ao, bE, bF, ap, bG, bH, Q, bI, aq, bJ, bK, bL, bM, bN, bO, ar i
	var bP, bQ, as, bR, at, bS, bT, bU, bV, bW, au, bX, bY, bZ, b0, b1 i
	var b2, A, b3, b4, l, R, b5, b6, b7, b8, b9, S, ca, cb, cc, T i
	var cd, ce, cf, av, cg, U, ch, ci, aw, cj, ck, cl, cm, cn, co, cp i
	var cq, d, cr, cs, ct, ax, C, cu, ay, cv, V, cw, az, cx, aA, cy i
	var w, cz, cA, cB, cC, W i
	var n, aB, aC, cD, cE, cF, o, aD, aE, cG, q, aF, aG j
	_, _, _ = a4, bL, bV
	aH = m.G0
	f = aH - 1056
	m.G0 = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if k != 0 {
		goto n
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l0))+56)) = aI
n:
	aJ = Fn20320(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto o
	}
	aL = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = k
	*I(p.Add(a, v(u(l0))+52)) = aL
d:
	W = 1
i:
	m.G0 = f + 1056
	return W
o:
	aM = Fn20225(m, l0, 47)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto p
	}
	aO = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = k
	*I(p.Add(a, v(u(l0))+52)) = aO
	s = l0 + 52
j:
	a8 = Fn20225(m, l0, 40)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto k
	}
	ba = Fn20224(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto k
	}
	bc = Fn20225(m, l0, 41)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto c
	}
k:
	be = Fn20225(m, l0, 36)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+32))
	if E == 0 {
		goto e
	}
	bg = Fn20225(m, l0, 64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto q
	}
	bi = Fn20225(m, l0, 105)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto r
	}
q:
	bk = Fn20225(m, l0, 105)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(l0))+32))
	bm = *I(p.Add(a, v(u(l0))+36))
	bn = m.G1
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+384)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 1024, 4)))
	if ab == 0 {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 1108, 4)))
	if ac == 0 {
		goto f
	}
	ad = bm - F
	G = Fn23435(m, ac, F, ad, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	y = Fn9798(m, 140)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if y == 0 {
		t = y
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 0
	br = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13055(m, f+24, F, ad, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	cD = *J(p.Add(a, v(u(f))+24))
	*J(p.Add(a, v(u(f))+16)) = cD
	L = 0
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8)))
	g = Fn12990(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 136, 4))) = L
	*I(p.Add(a, v(u(g))+132)) = L
	*B(p.Add(a, v(u(g))+128)) = b(L)
	*I(p.Add(a, v(u(g))+124)) = bt
	*I(p.Add(a, v(u(g))+120)) = 9919836
	*I(p.Add(a, u(g))) = 9919164
	*J(p.Add(a, v(u(g))+112)) = cE
	ae = 1
	*B(p.Add(a, v(u(g))+105)) = b(ae)
	N = K + -14
	if i(base.Ui32(i(57))>>(uint(N&255)%32))&ae != 0 {
		goto s
	}
	af = K
t:
	if u(N) < 6 {
		goto u
	}
	ag = K
v:
	*B(p.Add(a, v(u(g))+98)) = b(ag)
	t = y
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = t
	ap = t
w:
	if ap != 0 {
		goto c
	}
e:
	bG = Fn20225(m, l0, 115)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto x
	}
	Q = Fn9798(m, 128)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if Q == 0 {
		goto y
	}
	aq = *I(p.Add(a, v(u(l0))+32))
	bJ = *I(p.Add(a, v(u(l0))+36))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	bL = Fn11994(m, Q, aq+1, bJ-aq+-2, bK, 4, 3)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = Q
c:
	ch = Fn20225(m, l0, 47)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 116, 4)))
	cl = m.T0[ck].(func(*base.Module, i) i)(m, aw)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 22 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 1
	cG = *J(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, v(u(l0))+16)) = cG
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = cn
b:
	W = 0
	goto i
a:
	return 0
p:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l0))+56)) = aP
	aQ = Fn20225(m, l0, 47)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto A
	}
	c = Fn9798(m, 176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c == 0 {
		goto B
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aU = *I(p.Add(a, v(u(l0))+64))
	X = *I(p.Add(a, v(u(l0))+56))
	x = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = n
	aV = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aV)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	Y = 15060140
	*I(p.Add(a, v(u(c))+44)) = Y
	*B(p.Add(a, v(u(c))+40)) = b(x)
	*I(p.Add(a, v(u(c))+36)) = x
	*I(p.Add(a, v(u(c))+32)) = Y
	*I(p.Add(a, v(u(c))+28)) = x
	*J(p.Add(a, v(u(c))+20)) = n
	*I(p.Add(a, u(c))) = 9948048
	aW = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aW)
	*H(p.Add(a, v(u(c))+96)) = h(x)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = n
	D = 1
	*B(p.Add(a, v(u(c))+76)) = b(D)
	*J(p.Add(a, v(u(c))+68)) = n
	*B(p.Add(a, v(u(c))+64)) = b(D)
	*J(p.Add(a, v(u(c))+56)) = n
	aX = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aX&4096 != 0 {
		goto C
	}
	Z = 3
D:
	*I(p.Add(a, v(u(c))+52)) = Z
	aB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aB
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = aB
	aY = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aY+384)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = aZ
	*I(p.Add(a, v(u(aa))+8)) = c
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aC
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = aU
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = r
	*I(p.Add(a, v(u(c))+164)) = 1410103
	*I(p.Add(a, v(u(c))+44)) = aT
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(r)
	*I(p.Add(a, u(c))) = 10188736
	*I(p.Add(a, v(u(c))+116)) = c + 120
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(a0)
B:
	*I(p.Add(a, v(u(l0))+56)) = c
	a1 = Fn20320(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = k
	*I(p.Add(a, v(u(l0))+52)) = a3
	if a1 != 0 {
		goto d
	}
	s = l0 + 52
	goto j
A:
	a4 = Fn20320(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = k
	*I(p.Add(a, v(u(l0))+52)) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if a7 == 0 {
		goto d
	}
	s = l0 + 52
	goto j
C:
	Z = D
	goto D
f:
	*I(p.Add(a, v(u(l0))+52)) = 0
	bD = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = E
	am = bD - E
	an = 32
	if u(am) < u(an) {
		goto E
	}
	ao = an
F:
	*I(p.Add(a, u(f))) = ao
	Fn52179(m, 1105, 1484901, 0, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(l0))+52))
	ap = bF
	goto w
r:
	ah = *I(p.Add(a, v(u(l0))+32))
	bu = *I(p.Add(a, v(u(l0))+36))
	e = Fn9798(m, 184)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if e == 0 {
		t = e
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = 0
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13055(m, f+32, ah, bu-ah, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cF = *J(p.Add(a, v(u(f))+32))
	z = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = o
	by = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(e+by)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 4
	ai = 15060140
	*I(p.Add(a, v(u(e))+44)) = ai
	*B(p.Add(a, v(u(e))+40)) = b(z)
	*I(p.Add(a, v(u(e))+36)) = z
	*I(p.Add(a, v(u(e))+32)) = ai
	*I(p.Add(a, v(u(e))+28)) = z
	*J(p.Add(a, v(u(e))+20)) = o
	*I(p.Add(a, u(e))) = 9948048
	bz = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(bz)
	*H(p.Add(a, v(u(e))+96)) = h(z)
	*J(p.Add(a, v(u(e))+88)) = 4294967295
	*J(p.Add(a, v(u(e))+80)) = o
	O = 1
	*B(p.Add(a, v(u(e))+76)) = b(O)
	*J(p.Add(a, v(u(e))+68)) = o
	*B(p.Add(a, v(u(e))+64)) = b(O)
	*J(p.Add(a, v(u(e))+56)) = o
	bA = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bA&4096 != 0 {
		goto G
	}
	aj = 3
H:
	*I(p.Add(a, v(u(e))+52)) = aj
	aD = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 99, 8))) = aD
	bB = m.G1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bB+384)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	*I(p.Add(a, v(u(e))+20)) = bC
	*I(p.Add(a, v(u(ak))+8)) = e
	aE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = aE
	al = 1
	*I(p.Add(a, v(u(e))+136)) = al
	*B(p.Add(a, v(u(e))+132)) = b(al)
	P = 0
	*I(p.Add(a, v(u(e))+128)) = P
	*I(p.Add(a, v(u(e))+112)) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 8))) = cF
	*I(p.Add(a, v(u(e))+168)) = P
	*I(p.Add(a, v(u(e))+160)) = 9904504
	*I(p.Add(a, u(e))) = 9903760
	*I(p.Add(a, v(u(e))+116)) = e + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = aE
	t = e
	goto g
s:
	af = base.I32_wrap_i64(j(base.Ui64(j(12146284953610)) >> (uint(base.I64_extend_i32_u(N)<<3) % 64)))
	goto t
u:
	ag = af
	goto v
G:
	aj = O
	goto H
E:
	ao = am
	goto F
x:
	bN = Fn20225(m, l0, 100)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto I
	}
	ar = *I(p.Add(a, v(u(l0))+32))
	bP = Fn20225(m, l0, 46)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto J
	}
	as = Fn9798(m, 128)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if as == 0 {
		goto l
	}
	at = *I(p.Add(a, v(u(l0))+32))
	bS = *I(p.Add(a, v(u(l0))+36))
	bT = Fn20321(m, as, at, bS-at)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	U = bT
m:
	*I(p.Add(a, v(u(l0))+52)) = U
	goto c
l:
	U = 0
	goto m
I:
	b1 = Fn20225(m, l0, 71)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+48))
	b3 = Fn20225(m, l0, 40)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto b
	}
	l = 0
	R = f + 32
K:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if u(b5) <= u(l) {
		T = l
		goto h
	}
	b6 = Fn20224(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto L
	}
	b8 = *I(p.Add(a, v(u(A))+8))
	if u(b8) <= u(l) {
		T = l
		goto h
	}
	goto b
J:
	bV = Fn20225(m, l0, 100)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	au = Fn9798(m, 136)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if au == 0 {
		goto l
	}
	bY = *I(p.Add(a, v(u(l0))+36))
	bZ = Fn20322(m, au, ar, bY-ar)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	U = bZ
	goto m
h:
	cd = Fn20225(m, l0, 41)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto b
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	av = m.T0[cf].(func(*base.Module, i, i, i) i)(m, l0, f+32, T)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = av
	if av == 0 {
		goto b
	}
	goto c
M:
	cc = *I(p.Add(a, v(u(A))+8))
	if u(S) < u(cc) {
		goto b
	}
	T = S
	goto h
L:
	b9 = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = b9
	S = l + 1
	ca = Fn20225(m, l0, 44)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		l = S
		R = R + 4
		goto K
	}
	goto M
z:
	co = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+56)) = co
	cp = Fn20225(m, l0, 47)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto N
	}
	d = Fn9798(m, 176)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if d == 0 {
		goto O
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	ct = *I(p.Add(a, v(u(l0))+64))
	ax = *I(p.Add(a, v(u(l0))+56))
	C = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = q
	cu = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+cu)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	ay = 15060140
	*I(p.Add(a, v(u(d))+44)) = ay
	*B(p.Add(a, v(u(d))+40)) = b(C)
	*I(p.Add(a, v(u(d))+36)) = C
	*I(p.Add(a, v(u(d))+32)) = ay
	*I(p.Add(a, v(u(d))+28)) = C
	*J(p.Add(a, v(u(d))+20)) = q
	*I(p.Add(a, u(d))) = 9948048
	cv = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(cv)
	*H(p.Add(a, v(u(d))+96)) = h(C)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = q
	V = 1
	*B(p.Add(a, v(u(d))+76)) = b(V)
	*J(p.Add(a, v(u(d))+68)) = q
	*B(p.Add(a, v(u(d))+64)) = b(V)
	*J(p.Add(a, v(u(d))+56)) = q
	cw = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cw&4096 != 0 {
		goto P
	}
	az = 3
Q:
	*I(p.Add(a, v(u(d))+52)) = az
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = aF
	cx = m.G1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(cx+384)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = cy
	*I(p.Add(a, v(u(aA))+8)) = d
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = aG
	w = 1
	*I(p.Add(a, v(u(d))+136)) = w
	*B(p.Add(a, v(u(d))+132)) = b(w)
	*I(p.Add(a, v(u(d))+128)) = w
	*I(p.Add(a, v(u(d))+112)) = 0
	*I(p.Add(a, v(u(d))+120)) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = ct
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 4))) = w
	*I(p.Add(a, v(u(d))+164)) = 1410103
	*I(p.Add(a, v(u(d))+44)) = cs
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 1))) = b(w)
	*I(p.Add(a, u(d))) = 10188736
	*I(p.Add(a, v(u(d))+116)) = d + 120
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(cz)
O:
	*I(p.Add(a, v(u(l0))+56)) = d
N:
	cA = Fn20320(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = k
	*I(p.Add(a, v(u(l0))+52)) = cC
	W = cA
	goto i
P:
	az = V
	goto Q
}
func Fn20320(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, w, x, y, z, A, C, c, D, E, F, k, f, G, l i
	var K, g, L, n, N, o, O, e, P, Q, R, S, T, U, V i
	var d, q, r j
	s = Fn20323(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	w = Fn20324(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
d:
	y = Fn20225(m, l0, 47)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
f:
	A = Fn20225(m, l0, 47)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	c = Fn9798(m, 176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	F = *I(p.Add(a, v(u(l0))+64))
	k = *I(p.Add(a, v(u(l0))+56))
	f = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	G = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(c))+44)) = l
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	K = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(K)
	*H(p.Add(a, v(u(c))+96)) = h(f)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = d
	L = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if L&4096 != 0 {
		goto i
	}
	n = 3
j:
	*I(p.Add(a, v(u(c))+52)) = n
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = q
	N = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = O
	*I(p.Add(a, v(u(o))+8)) = c
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = r
	e = 1
	*I(p.Add(a, v(u(c))+136)) = e
	*B(p.Add(a, v(u(c))+132)) = b(e)
	*I(p.Add(a, v(u(c))+128)) = e
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = e
	*I(p.Add(a, v(u(c))+164)) = 1410103
	*I(p.Add(a, v(u(c))+44)) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(e)
	*I(p.Add(a, u(c))) = 10188736
	*I(p.Add(a, v(u(c))+116)) = c + 120
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(P)
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = c
g:
	Q = Fn20323(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto k
	}
	S = Fn20324(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
k:
	U = Fn20225(m, l0, 47)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto f
	}
e:
	return 1
b:
	return 0
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 1
	goto b
i:
	n = g
	goto j
	goto c
}
func Fn20323(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, W, X, Y, Z, aa, ab, ac, y, ad, ae, af, ag, ah, ai i
	var aj, ak, z, al, am, an, ao, ap, n, aq, ar, as, at, au, o, av i
	var aw, ax, ay, az, aA, aB, aC, A, d, aD, aE, aF, g, aG, C, aH i
	var q, aI, D, aJ, E, aK, r, s, aL, aM, aN, aO, aP, t, aQ, aR i
	var aS, aT, aU, c, aV, aW, aX, F, k, aY, G, aZ, w, a0, K, a1 i
	var L, a2, N, O, P, Q, a3, a4, a5, a6, l i
	var e, R, x, f, S, T j
	U = Fn20225(m, l0, 73)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l0))+40)) = W
	if U == 0 {
		goto c
	}
	X = Fn20225(m, l0, 58)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto c
	}
	Z = Fn20225(m, l0, 58)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
c:
	ab = Fn20225(m, l0, 64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto i
	}
	y = 3
j:
	*I(p.Add(a, v(u(l0))+40)) = y
h:
	ad = Fn20225(m, l0, 42)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto k
	}
	af = *I(p.Add(a, v(u(l0))+40))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	ah = Fn20325(m, l0, af, ag, 1410103, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = ah
d:
	aB = Fn20225(m, l0, 91)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto e
	}
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	d = Fn9798(m, 184)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aF = *I(p.Add(a, v(u(l0))+64))
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = e
	aG = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aG)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	C = 15060140
	*I(p.Add(a, v(u(d))+44)) = C
	*B(p.Add(a, v(u(d))+40)) = b(g)
	*I(p.Add(a, v(u(d))+36)) = g
	*I(p.Add(a, v(u(d))+32)) = C
	*I(p.Add(a, v(u(d))+28)) = g
	*J(p.Add(a, v(u(d))+20)) = e
	*I(p.Add(a, u(d))) = 9948048
	aH = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(aH)
	*H(p.Add(a, v(u(d))+96)) = h(g)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = e
	q = 1
	*B(p.Add(a, v(u(d))+76)) = b(q)
	*J(p.Add(a, v(u(d))+68)) = e
	*B(p.Add(a, v(u(d))+64)) = b(q)
	*J(p.Add(a, v(u(d))+56)) = e
	aI = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aI&4096 != 0 {
		goto n
	}
	D = 3
o:
	*I(p.Add(a, v(u(d))+52)) = D
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = R
	aJ = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+384)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = aK
	*I(p.Add(a, v(u(E))+8)) = d
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = x
	r = 1
	*I(p.Add(a, v(u(d))+136)) = r
	*B(p.Add(a, v(u(d))+132)) = b(r)
	s = 0
	*I(p.Add(a, v(u(d))+128)) = s
	*I(p.Add(a, v(u(d))+112)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = aF
	*I(p.Add(a, v(u(d))+44)) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4))) = s
	*J(p.Add(a, v(u(d))+168)) = x
	*B(p.Add(a, v(u(d))+164)) = b(r)
	*I(p.Add(a, u(d))) = 10198208
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = x
m:
	*I(p.Add(a, v(u(l0))+56)) = d
	aL = Fn20224(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto f
	}
	aN = Fn20225(m, l0, 93)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto f
	}
	aP = *I(p.Add(a, v(u(l0))+52))
	t = Fn20273(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = t
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 264, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, t)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = Fn9798(m, 168)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aX = *I(p.Add(a, v(u(l0))+64))
	F = *I(p.Add(a, v(u(l0))+52))
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = f
	aY = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aY)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	G = 15060140
	*I(p.Add(a, v(u(c))+44)) = G
	*B(p.Add(a, v(u(c))+40)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = k
	*I(p.Add(a, v(u(c))+32)) = G
	*I(p.Add(a, v(u(c))+28)) = k
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aZ = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aZ)
	*H(p.Add(a, v(u(c))+96)) = h(k)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	w = 1
	*B(p.Add(a, v(u(c))+76)) = b(w)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(w)
	*J(p.Add(a, v(u(c))+56)) = f
	a0 = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if a0&4096 != 0 {
		goto q
	}
	K = 3
r:
	*I(p.Add(a, v(u(c))+52)) = K
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = S
	a1 = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(a1+384)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = a2
	*I(p.Add(a, v(u(L))+8)) = c
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = T
	N = 0
	*B(p.Add(a, v(u(c))+111)) = b(N)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = T
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(O)
	P = 1
	*I(p.Add(a, v(u(c))+136)) = P
	*B(p.Add(a, v(u(c))+132)) = b(P)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = N
	*I(p.Add(a, v(u(c))+124)) = F
	*I(p.Add(a, v(u(c))+120)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = aX
	*I(p.Add(a, v(u(c))+44)) = aW
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = d
	if aT != 0 {
		goto s
	}
	Q = 10192696
t:
	*I(p.Add(a, u(c))) = Q
	*I(p.Add(a, v(u(c))+116)) = c + 120
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 111, 1))))
	a4 = O | a3
	*B(p.Add(a, v(u(c))+111)) = b(a4)
p:
	*I(p.Add(a, v(u(l0))+56)) = c
	a5 = Fn20225(m, l0, 91)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto e
	}
	goto l
a:
	return 0
i:
	y = 2
	goto j
e:
	return 1
b:
	return l
k:
	aj = Fn20326(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+32))
	al = Fn20225(m, l0, 58)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto u
	}
	an = *I(p.Add(a, v(u(l0))+32))
	n = an
v:
	aq = *I(p.Add(a, v(u(l0))+40))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	as = *I(p.Add(a, v(u(l0))+36))
	at = Fn20325(m, l0, aq, ar, n, as-n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = at
	goto d
g:
	o = 0
	av = Fn20225(m, l0, 72)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		l = o
		goto b
	}
	ax = Fn20225(m, l0, 40)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		l = o
		goto b
	}
	az = Fn20225(m, l0, 41)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		l = o
		goto b
	}
	goto d
u:
	ao = Fn20326(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+32)) = z
	n = z
	goto v
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 1
	l = 0
	goto b
n:
	D = q
	goto o
f:
	goto w
q:
	K = w
	goto r
s:
	Q = 10191908
	goto t
}
func Fn40247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ew, c, b5, ex, b6, b7, a4, b8, a5, e, b9, r, aq, ey, ez, eA i
	var ar, eB, eC, eD, eE, eF, eG, eH, ca, W, t, E, eI, eJ, cb, eK i
	var eL, eM, cc, a6, cd, ce, a7, eN, cf, eO, a8, cg, ch, ci, a9, as i
	var eP, eQ, eR, eS, eT, eU, cj, X, ck, eV, eW, eX, eY, eZ, e0, e1 i
	var e2, cl, e3, e4, e5, e6, e7, e8, e9, cm, fa, fb, fc, cn, co, fd i
	var cp, fe, ff, fg, fh, fi, F, Y, f, cq, cr, fj, ba, fk, fl, cs i
	var fm, ct, bb, fn, cu, cv, bc, cw, fo, bd, be, fp, fq, Z, cx, cy i
	var fr, cz, at, bf, bg, cA, cB, cC, aa, fs, ft, fu, cD, fv, fw, fx i
	var cE, fy, bh, au, G, fz, fA, cF, fB, fC, fD, bi, bj, fE, fF, av i
	var K, fG, L, N, O, bk, n, x, cG, fH, fI, fJ, fK, bl, bm, fL i
	var fM, fN, fO, bn, cH, cI, fP, g, cJ, cK, aw, fQ, fR, cL, bo, cM i
	var cN, fS, l, cO, cP, ax, fT, fU, cQ, ay, cR, fV, fW, cS, cT, cU i
	var cV, cW, cX, fX, fY, fZ, f0, f1, f2, f3, cY, f4, f5, f6, f7, f8 i
	var cZ, c0, c1, c2, c3, f9, ga, c4, gb, gc, gd, bp, c5, ge, az, c6 i
	var gf, gg, c7, aA, o, q, gh, gi, ab, bq, aB, br, bs, gj, gk, gl i
	var bt, bu, ac, bv, gm, c8, ad, gn, gp, c9, gq, da, db, gr, dc, bw i
	var aC, dd, de, gs, gt, gu, aD, gv, aE, gw, df, bx, by, dg, dh, P i
	var Q, ae, af, gx, gy, gz, gA, di, gB, gC, gD, gE, y, gF, gG, gH i
	var gI, dj, dk, gJ, gK, gL, gM, z, gN, gO, gP, gQ, dl, dm, gR, bz i
	var bA, gS, dn, gT, gU, do, aF, bB, aG, dp, gV, gW, gX, bC, R, bD i
	var bE, ag, gY, dq, gZ, dr, ds, g0, g1, dt, du, dv, dw, aH, g2, dx i
	var ah, g3, g4, dy, g5, bF, S, dz, g6, g7, g8, dA, g9, ha, hb, bG i
	var bH, bI, dB, bJ, s, hc, aI, dC, hd, he, hf, dD, dE, dF, dG, dH i
	var hg, aJ, hh, hi, hj, dI, dJ, dK, dL, bK, aK, dM, dN, dO, bL, hk i
	var hl, A, hm, hn, aL, dP, ho, hp, hq, bM, T, bN, bO, ai, hr, dQ i
	var hs, dR, dS, ht, hu, dT, dU, dV, dW, aM, aN, hv, aO, hw, hx, dX i
	var aP, aQ, hy, aR, hz, hA, dY, aS, hB, hC, dZ, hD, bP, bQ, hE, d0 i
	var d1, hF, d2, hG, aT, hH, hI, hJ, hK, bR, d3, aU, aj, bS, d4, hL i
	var hM, d5, ak, hN, bT, hO, bU, d6, d7, d8, U, hP, bV, d9, ea, hQ i
	var bW, aV, bX, eb, hR, hS, hT, ec, ed, ee, ef, al, am, an, ao, hU i
	var hV, eg, hW, aW, aX, aY, aZ, eh, w, ei, hX, hY, hZ, a0, ej, h0 i
	var a1, h1, h2, h3, h4, a2, ek, h5, el, em, h6, bY, en, h7, bZ, b0 i
	var h8, h9, b1, ia, ap, ib, ic, id, a3, eo, ie, b2, b3, ig, ep, eq i
	var er, ih, ii, C i
	var ij, ik, il, im, in, es, io, et, V, ip, iq, eu, ir, is, it, iu j
	var iv, iw, ix, iy, iz, iA, iB, iC, ev, iD, iE, b4, iF, iG j
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW d
	_, _, _, _, _ = fJ, fV, fY, f2, gf
	ew = m.G0
	c = ew - 272
	m.G0 = c
	b5 = -1
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	a4 = b6 + b7*280
	b8 = a4 + 40
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	e = b8 + a5*112
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	if b5 < b9 {
		t = b5
		E = b9
		goto g
	}
	r = *I(p.Add(a, v(u(e))+56))
	if r < 0 {
		goto u
	}
	aq = *I(p.Add(a, v(u(e))+60))
	if aq < 0 {
		goto u
	}
	if l6 == 0 {
		t = r
		E = aq
		goto g
	}
	if aq != l1 {
		t = r
		E = aq
		goto g
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 40, 4)))
	if ey != 1 {
		goto R
	}
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 152, 4)))
	if ez == 1 {
		W = r
		goto h
	}
R:
	eA = *I(p.Add(a, v(u(e))+4))
	ar = b8 + (l2^1)*112
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if eA != eB {
		W = r
		goto h
	}
	eC = *I(p.Add(a, v(u(e))+8))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	if eC != eD {
		W = r
		goto h
	}
	eE = *I(p.Add(a, v(u(e))+12))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	if eE != eF {
		W = r
		goto h
	}
	eG = *I(p.Add(a, v(u(e))+16))
	if eG != r {
		t = r
		E = l1
		goto g
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 56, 4)))
	W = eH
h:
	t = W
	E = l1
g:
	*I(p.Add(a, u(l3))) = E
	ij = *J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ij
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = eI
	ik = *J(p.Add(a, v(u(e))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ik
	if t < 0 {
		cn = b6
		co = E
		goto v
	}
	eJ = *I(p.Add(a, v(u(e))+4))
	if eJ != 0 {
		goto S
	}
	cb = 48
T:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(l0+cb)), 0, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(eK)), 0, 4)))
	eM = *I(p.Add(a, v(u(e))+8))
	cc = eL + eM*28
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	a7 = *I(p.Add(a, v(u(e))+16))
	eN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(eN)
	*I(p.Add(a, v(u(c))+40)) = cd
	*I(p.Add(a, v(u(c))+36)) = a6
	cf = a7 + 1
	*I(p.Add(a, v(u(c))+32)) = a6 + cf*24
	if t <= a7 {
		goto U
	}
	a8 = t - cf
V:
	cg = l5 + 4
	ch = -1
	if ch < a8 {
		goto W
	}
	ci = ch
X:
	a9 = 0
Y:
	if a9 == ci+1 {
		goto Z
	}
	as = *I(p.Add(a, v(u(c))+32))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 44, 4)))
	eR = m.T0[eQ].(func(*base.Module, i) i)(m, l5)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 1 {
		goto w
	}
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	eU = m.G0
	cj = 32
	X = eU - cj
	m.G0 = X
	ck = X + 16
	Fn29839(m, eT, ck)
	a = m.M
	Fn29839(m, as, X)
	a = m.M
	eV = Fn29840(m, ck, X)
	a = m.M
	m.G0 = X + cj
	if eV != 0 {
		goto n
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = 10841392
	iH = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = iH
	iI = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = iI
	eW = *I(p.Add(a, u(l5)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(eW)), 32, 4)))
	m.T0[eX].(func(*base.Module, i, i))(m, l5, c+192)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = *I(p.Add(a, u(l5)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 44, 4)))
	e1 = m.T0[e0].(func(*base.Module, i) i)(m, l5)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if u(e1) < 3 {
		goto n
	}
	il = *J(p.Add(a, base.MemoryEA(m, v(u(ce+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = il
	im = *J(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 8)))
	*J(p.Add(a, v(u(c))+192)) = im
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	e3 = Fn33583(m, as, cl+-72, cl+-48, c+192)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		goto n
	}
	e5 = *I(p.Add(a, u(l5)))
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e5)), 44, 4)))
	e7 = m.T0[e6].(func(*base.Module, i) i)(m, l5)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	Fn33556(m, cg, e7+-2)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto w
c:
	m.G0 = c + 272
	return C
u:
	if l6 != 0 {
		goto aa
	}
	ca = 2
ab:
	C = ca
	goto c
aa:
	ca = 1
	goto ab
v:
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(cn+co*280)), 36, 1))))
	if fd != 1 {
		goto ac
	}
	if l6 != 0 {
		goto ad
	}
	cp = 4
ae:
	C = cp
	goto c
S:
	cb = 52
	goto T
U:
	eO = base.I32_div_s(cd-a6, i(24))
	a8 = t + (a7 ^ -1) + eO
	goto V
W:
	ci = a8
	goto X
Z:
	fa = *I(p.Add(a, u(l3)))
	fb = *I(p.Add(a, v(u(l0))+56))
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 4)))
	cn = fc
	co = fa
	goto v
n:
	cm = 1
	Fn30113(m, c+32, cm)
	a = m.M
	a9 = a9 + cm
	goto Y
a:
	return 0
ac:
	if l6 == 0 {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 1
af:
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(fe)), 44, 4)))
	fg = m.T0[ff].(func(*base.Module, i) i)(m, l5)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(fi)), 0, 4)))
	Y = *I(p.Add(a, u(l3)))
	f = F + Y*280
	cq = 0
	if u(fg) < 2 {
		ba = cq
		goto x
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if cr < 1 {
		ba = cq
		goto x
	}
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(F+l1*280)), 32, 4)))
	ba = base.B2i32(fj == cr)
x:
	if Y == l1 {
		goto y
	}
	if ba != 0 {
		goto y
	}
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	cv = fk
ag:
	if cv < 1 {
		goto ah
	}
	bc = *I(p.Add(a, v(u(l0))+12))
	cw = F + Y*280 + 32
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	bd = bc + 4
	be = Fn31453(m, bc, cw, fo, bd)
	a = m.M
	if be == bd {
		goto ai
	}
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 4)))
	if fq <= fp {
		Z = be
		goto aj
	}
ai:
	Z = bd
aj:
	in = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = in
	es = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = es
	io = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = io
	et = 9221120237041090560
	*J(p.Add(a, v(u(c))+64)) = et
	*J(p.Add(a, v(u(c))+56)) = et
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, v(u(c))+32)) = es
	*I(p.Add(a, v(u(c))+48)) = 10841392
	cx = Z + 24
	cy = Z + 20
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	cz = c + 248
	at = c + 200
	bf = c + 128
	bg = c + 104
	cA = c + 80
	cB = c + 48
	cC = *I(p.Add(a, u(l3)))
	aa = fr
ak:
	if aa != cx {
		goto al
	}
	fs = *I(p.Add(a, v(u(c))+72))
	if fs == 0 {
		goto am
	}
	ft = *I(p.Add(a, v(u(l0))+8))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = cA
	cD = fu + cC*280
	*I(p.Add(a, v(u(c))+172)) = cD
	*I(p.Add(a, v(u(c))+168)) = cB
	fv = *I(p.Add(a, v(u(c))+32))
	fw = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = cA
	*I(p.Add(a, v(u(c))+196)) = cD
	*I(p.Add(a, v(u(c))+192)) = cB
	Fn36415(m, fv, fw, c+192)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto d
	}
	cE = 0
	fy = *I(p.Add(a, v(u(c))+32))
	bh = cE
	au = fy
	G = cE
an:
	fz = *I(p.Add(a, v(u(c))+36))
	fA = base.I32_div_s(fz-au, i(80))
	if u(fA) <= u(G) {
		goto ao
	}
	if G == 0 {
		bi = bh
		bj = au
		goto ap
	}
	cF = au + G*80
	fB = Fn36416(m, c+168, cF+-80, cF)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto d
	}
	fD = *I(p.Add(a, v(u(c))+32))
	bi = bh + fB
	bj = fD
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(bj+G*80)), 24, 4))) = bi
	bh = bi
	au = bj
	G = G + 1
	goto an
ad:
	cp = 3
	goto ae
b:
	ei = 5
	hX = *I(p.Add(a, v(u(l0))+56))
	hY = *I(p.Add(a, base.MemoryEA(m, v(u(hX)), 0, 4)))
	hZ = *I(p.Add(a, u(l3)))
	a0 = hY + hZ*280
	ej = a0 + w*112
	h0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ej)), 141, 1))))
	if h0 != 0 {
		C = ei
		goto c
	}
	a1 = ej + 40
	h1 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 96, 4)))
	if h1 == 2 {
		C = ei
		goto c
	}
	h2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn40246(m, l5, a0, h2)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *I(p.Add(a, u(a1)))
	if h4 != 4 {
		goto aq
	}
	a2 = 0
ar:
	if a2 == 224 {
		goto z
	}
	ek = a0 + 136 + a2
	h5 = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4)))
	if h5 != 0 {
		goto as
	}
	*I(p.Add(a, u(ek))) = 2
as:
	a2 = a2 + 112
	goto ar
y:
	fl = *I(p.Add(a, u(l4)))
	cs = f + fl*112
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(cs+100)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs+104)), 0, 4)))
	if ct == -1 {
		goto at
	}
	bb = ct
au:
	if bb < 0 {
		goto av
	}
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(F+bb*280)), 32, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if fn != cu {
		cv = cu
		goto ag
	}
av:
	*I(p.Add(a, u(l4))) = l2
	*I(p.Add(a, u(l3))) = l1
	w = l2
	goto b
at:
	bb = fm
	goto au
f:
	if l6 != 0 {
		goto aw
	}
	eh = 2
ax:
	C = eh
	goto c
ah:
	d1 = 1
	hF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 248, 4)))
	if hF == d1 {
		goto ay
	}
	d2 = -1
az:
	hG = *I(p.Add(a, v(u(f))+136))
	if hG == 1 {
		goto aA
	}
	aT = d2
aB:
	*I(p.Add(a, u(l4))) = aT
	if aT != -1 {
		w = aT
		goto b
	}
	hH = *I(p.Add(a, v(u(f))+136))
	if hH != 3 {
		goto aC
	}
	hI = *I(p.Add(a, v(u(f))+248))
	if hI == 3 {
		goto f
	}
aC:
	*I(p.Add(a, u(l4))) = -1
	hJ = *I(p.Add(a, v(u(f))+40))
	if hJ != 4 {
		goto A
	}
	hK = *I(p.Add(a, v(u(f))+152))
	if hK != 4 {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	bR = 0
	*H(p.Add(a, v(u(c))+32)) = h(bR)
	*H(p.Add(a, v(u(c))+168)) = h(bR)
	d3 = *I(p.Add(a, v(u(l0))+8))
	aU = Y*280 + F + 100
	aj = bR
	bS = c + 192
aD:
	if aj != 2 {
		goto aE
	}
	d4 = i(*B(p.Add(a, v(u(c))+168)))
	hL = i(*B(p.Add(a, v(u(c))+169)))
	if d4 == hL {
		goto aF
	}
	aZ = d4 ^ 1
B:
	*I(p.Add(a, u(l4))) = aZ
	w = aZ
	goto b
C:
	dZ = *I(p.Add(a, v(u(aa))+4))
	if dZ == 0 {
		goto aG
	}
	hD = Fn31424(m, dZ)
	a = m.M
	d0 = hD
aH:
	aa = d0
	goto ak
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(bB)
	aG = c + 192
	dp = 1
	gV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 28, 1))))
	if gV != dp {
		aH = 0
		goto i
	}
	gW = *I(p.Add(a, v(u(aG))+8))
	gX = *I(p.Add(a, v(u(aG))+4))
	bC = -1
	R = gX
	bD = bC
	bE = bC
	ag = bC
aI:
	if R == gW {
		goto aJ
	}
	gY = *I(p.Add(a, u(aG)))
	dq = R + 8
	gZ = Fn31572(m, gY, dq)
	a = m.M
	if gZ != 0 {
		dt = bD
		du = bE
		dv = ag
		goto aK
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 4)))
	ds = 0
	if ag < ds {
		goto aL
	}
	if dp|base.B2i32(bD != dr) != 0 {
		aH = ds
		goto i
	}
aL:
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(R+4)), 0, 4)))
	g1 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	dt = dr
	du = g0
	dv = g1
aK:
	R = R + 16
	bD = dt
	bE = du
	ag = dv
	goto aI
p:
	bB = 0
	goto o
d:
	gT = i(m.ExcTag)
	iG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gU = m.G0
	do = 16
	aF = gU - do
	m.G0 = aF
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4))) = c + 32
	Fn33451(m, aF+12)
	a = m.M
	m.G0 = aF + do
	{
		m.ExcTag = u(gT)
		m.ExcVals[0] = v(iG)
		m.ExcPending = 1
	}
	goto a
ao:
	b4 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 8))) = b4
	*J(p.Add(a, base.MemoryEA(m, v(u(c+212)), 0, 8))) = b4
	*J(p.Add(a, v(u(c))+196)) = b4
	o = c + 208
	q = c + 196
	gh = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(c))+192)) = cy
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	ab = gi
aM:
	if ab == cx {
		goto aN
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(gh)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	br = aB * 280
	bs = bq + br
	gj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 36, 1))))
	if gj != 0 {
		goto D
	}
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 40, 4)))
	if gk != 1 {
		goto aO
	}
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 152, 4)))
	if gl == 1 {
		goto p
	}
aO:
	bt = bq
	bu = bq
	ac = 0
aP:
	if ac == 2 {
		goto D
	}
	bv = bt + br
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(bv+100)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(bv+104)), 0, 4)))
	if c8 == -1 {
		goto aQ
	}
	ad = c8
aR:
	*I(p.Add(a, v(u(c))+144)) = ad
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(bv+40)), 0, 4)))
	switch gn + -1 {
	case 0, 3:
		goto aS
	default:
	case 2:
		goto aT
	}
j:
	bt = bt + 112
	bu = bu + -112
	ac = ac + 1
	goto aP
am:
	gg = m.G0
	c7 = 16
	aA = gg - c7
	m.G0 = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4))) = c + 32
	Fn33451(m, aA+12)
	a = m.M
	m.G0 = aA + c7
	goto f
al:
	fE = *I(p.Add(a, v(u(l0))+8))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(fE)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	K = fF + av*280
	fG = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 1))))
	if fG != 0 {
		goto C
	}
	L = 0
aU:
	if L == 2 {
		goto C
	}
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, u(l0)))
	V = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = V
	*J(p.Add(a, v(u(c))+104)) = V
	bk = 10841392
	*I(p.Add(a, v(u(c))+96)) = bk
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = V
	*J(p.Add(a, v(u(c))+176)) = V
	*I(p.Add(a, v(u(c))+168)) = bk
	*J(p.Add(a, v(u(c))+160)) = V
	*J(p.Add(a, v(u(c))+152)) = V
	*I(p.Add(a, v(u(c))+144)) = bk
	n = K + 40 + L*112
	x = n + 4
	cG = 0
	fH = Fn40241(m, O, N, x, cG, c+96)
	a = m.M
	if fH == cG {
		goto E
	}
	fI = Fn40241(m, O, N, x, 1, c+168)
	a = m.M
	if fI == 0 {
		goto E
	}
	fJ = Fn40241(m, O, N, x, 2, c+144)
	a = m.M
E:
	fK = Fn29370(m, n+24, n+32)
	a = m.M
	if fK != 0 {
		goto aV
	}
	bl = c + 176
aW:
	ip = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8))) = ip
	bm = c + 136
	iq = *J(p.Add(a, base.MemoryEA(m, v(u(bl+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = iq
	*I(p.Add(a, v(u(c))+120)) = 10841392
	fL = base.AtomicLoad32_8u(m, i(0), i(18368208))
	if fL&1 != 0 {
		goto F
	}
	fM = Fn8947(m, 18368208)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto d
	}
	if fM == 0 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368200, 8))) = 4636737291354636288
	Fn8949(m, 18368208)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto d
	}
F:
	bn = 0
aX:
	cH = c + 96
	cI = 0
	fP = m.G0
	g = fP - 48
	m.G0 = g
	iJ = *D(p.Add(a, base.MemoryEA(m, v(u(cH)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = iJ
	iK = *D(p.Add(a, v(u(K))+8))
	*D(p.Add(a, v(u(g))+32)) = iK
	iL = *D(p.Add(a, base.MemoryEA(m, v(u(cH)), 16, 8)))
	*D(p.Add(a, v(u(g))+24)) = iL
	iM = *D(p.Add(a, v(u(K))+16))
	*D(p.Add(a, v(u(g))+16)) = iM
	cJ = g + 40
	cK = g + 32
	aw = Fn29573(m, g+8, cJ, cK, g+24, g+16)
	a = m.M
	iN = *D(p.Add(a, base.MemoryEA(m, 18368200, 0, 8)))
	iO = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*D(p.Add(a, u(aw))) = base.F64_mul(iN, iO)
	fQ = Fn29574(m, cJ, cK, aw)
	a = m.M
	if fQ == cI {
		cL = cI
		goto aY
	}
	fR = Fn29574(m, g+24, g+16, aw)
	a = m.M
	cL = fR
aY:
	m.G0 = g + 48
	if cL&base.B2i32(-10 < bn) != 0 {
		goto aZ
	}
	bo = 0
a0:
	cM = c + 120
	cN = 0
	fS = m.G0
	l = fS - 48
	m.G0 = l
	iP = *D(p.Add(a, base.MemoryEA(m, v(u(cM)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8))) = iP
	iQ = *D(p.Add(a, v(u(K))+8))
	*D(p.Add(a, v(u(l))+32)) = iQ
	iR = *D(p.Add(a, base.MemoryEA(m, v(u(cM)), 16, 8)))
	*D(p.Add(a, v(u(l))+24)) = iR
	iS = *D(p.Add(a, v(u(K))+16))
	*D(p.Add(a, v(u(l))+16)) = iS
	cO = l + 40
	cP = l + 32
	ax = Fn29573(m, l+8, cO, cP, l+24, l+16)
	a = m.M
	iT = *D(p.Add(a, k[4]))
	iU = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*D(p.Add(a, u(ax))) = base.F64_mul(iT, iU)
	fT = Fn29574(m, cO, cP, ax)
	a = m.M
	if fT == cN {
		cQ = cN
		goto a1
	}
	fU = Fn29574(m, l+24, l+16, ax)
	a = m.M
	cQ = fU
a1:
	m.G0 = l + 48
	if cQ&base.B2i32(u(bo) < 10) != 1 {
		goto a2
	}
	ay = c + 192
	cR = bo + 1
	eu = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 8))) = eu
	*J(p.Add(a, v(u(ay))+8)) = eu
	*I(p.Add(a, u(ay))) = 10841392
	fV = Fn40241(m, O, N, n+4, cR, ay)
	a = m.M
	ir = *J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8)))
	*J(p.Add(a, u(bm))) = ir
	is = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(bf))) = is
	bo = cR
	goto a0
aV:
	bl = c + 152
	goto aW
aZ:
	az = c + 192
	c6 = bn + -1
	ev = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 8))) = ev
	*J(p.Add(a, v(u(az))+8)) = ev
	*I(p.Add(a, u(az))) = 10841392
	gf = Fn40241(m, O, N, n+4, c6, az)
	a = m.M
	iD = *J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = iD
	iE = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = iE
	bn = c6
	goto aX
a2:
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	it = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = it
	cS = c + 208
	cT = c + 112
	iu = *J(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 8))) = iu
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 0
	*J(p.Add(a, v(u(c))+232)) = 0
	*I(p.Add(a, v(u(c))+228)) = L
	*I(p.Add(a, v(u(c))+224)) = av
	*J(p.Add(a, v(u(c))+216)) = -4294967296
	*I(p.Add(a, v(u(c))+192)) = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4))) = fW
	iv = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 8))) = iv
	cU = c + 256
	cV = n + 12
	iw = *J(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 8))) = iw
	cW = c + 264
	cX = n + 20
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4))) = fX
	fY = Fn33457(m, c+32, c+192)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto d
	}
	f0 = *I(p.Add(a, u(n)))
	ix = *J(p.Add(a, u(bm)))
	*J(p.Add(a, u(cS))) = ix
	iy = *J(p.Add(a, u(bf)))
	*J(p.Add(a, u(at))) = iy
	*I(p.Add(a, v(u(c))+240)) = 0
	*J(p.Add(a, v(u(c))+232)) = 1
	*I(p.Add(a, v(u(c))+228)) = L
	*I(p.Add(a, v(u(c))+224)) = av
	*J(p.Add(a, v(u(c))+216)) = -4294967296
	*I(p.Add(a, v(u(c))+192)) = 10841392
	*I(p.Add(a, v(u(c))+244)) = f0
	iz = *J(p.Add(a, u(x)))
	*J(p.Add(a, u(cz))) = iz
	iA = *J(p.Add(a, u(cV)))
	*J(p.Add(a, u(cU))) = iA
	f1 = *I(p.Add(a, u(cX)))
	*I(p.Add(a, u(cW))) = f1
	f2 = Fn33457(m, c+32, c+192)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto d
	}
	if av != cC {
		goto k
	}
	cY = *I(p.Add(a, u(x)))
	f4 = *I(p.Add(a, v(u(c))+8))
	if cY != f4 {
		goto k
	}
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	f6 = *I(p.Add(a, v(u(c))+16))
	if f5 != f6 {
		goto k
	}
	f7 = *I(p.Add(a, v(u(n))+8))
	f8 = *I(p.Add(a, v(u(c))+12))
	if f7 != f8 {
		goto k
	}
	if cY != 0 {
		goto a3
	}
	cZ = O
a4:
	c0 = c + 8
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 12, 4)))
	c3 = c1 - c2
	if c2 <= c1 {
		bp = c3
		goto a5
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	ga = *I(p.Add(a, v(u(c0))+4))
	c4 = f9 + ga*28
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 8, 4)))
	gc = *I(p.Add(a, v(u(c4))+4))
	gd = base.I32_div_s(gb-gc, i(24))
	bp = c3 + gd + -1
a5:
	c5 = *I(p.Add(a, v(u(c))+72))
	if c5 == 0 {
		goto a6
	}
	ge = *I(p.Add(a, v(u(c))+76))
	if ge <= bp {
		goto a7
	}
a6:
	iB = *J(p.Add(a, u(bg)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = iB
	iC = *J(p.Add(a, u(cT)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = iC
	*I(p.Add(a, v(u(c))+76)) = bp
a7:
	*I(p.Add(a, v(u(c))+72)) = c5 + 1
k:
	L = L + 1
	goto aU
a3:
	cZ = N
	goto a4
D:
	dm = *I(p.Add(a, v(u(ab))+4))
	if dm == 0 {
		goto a8
	}
	gR = Fn31424(m, dm)
	a = m.M
	dn = gR
a9:
	ab = dn
	goto aM
aN:
	df = 1
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if bx == by {
		bB = df
		goto o
	}
	dg = *I(p.Add(a, v(u(c))+200))
	dh = *I(p.Add(a, v(u(c))+196))
	P = dh
ba:
	if P != dg {
		goto bb
	}
	Q = bx
bc:
	if Q != by {
		goto bd
	}
	ae = dh
be:
	if ae == dg {
		bB = df
		goto o
	}
	af = bx
bf:
	if af == by {
		goto bg
	}
	gx = *I(p.Add(a, base.MemoryEA(m, v(u(af+8)), 0, 4)))
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	if gx != gy {
		goto bh
	}
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(af+12)), 0, 4)))
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	if gz == gA {
		goto p
	}
bh:
	af = af + 16
	goto bf
aQ:
	ad = gm
	goto aR
G:
	gu = i(m.ExcTag)
	iF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aD == 0 {
		goto bi
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aD
	gv = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn9018(m, aD, gv-aD)
	a = m.M
bi:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aE == 0 {
		goto bj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = aE
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9018(m, aE, gw-aE)
	a = m.M
bj:
	{
		m.ExcTag = u(gu)
		m.ExcVals[0] = v(iF)
		m.ExcPending = 1
	}
	goto d
aT:
	c9 = bu + br
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(c9+212)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9+216)), 0, 4)))
	if da == -1 {
		goto bk
	}
	db = da
bl:
	if ad == db {
		goto j
	}
	gr = *I(p.Add(a, v(u(c))+192))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4)))
	bw = gr + 4
H:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if aC != 0 {
		goto bm
	}
	de = 0
bn:
	if de != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+180)) = -1
	gs = *I(p.Add(a, v(u(c))+144))
	*I(p.Add(a, v(u(c))+176)) = gs
	*I(p.Add(a, v(u(c))+172)) = ac
	*I(p.Add(a, v(u(c))+168)) = aB
	Fn40253(m, o, c+168)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto G
	}
	goto j
aS:
	if ad == aB {
		goto p
	}
	*I(p.Add(a, v(u(c))+180)) = -1
	*I(p.Add(a, v(u(c))+176)) = ad
	*I(p.Add(a, v(u(c))+172)) = ac
	*I(p.Add(a, v(u(c))+168)) = aB
	Fn40253(m, q, c+168)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto G
	}
	goto j
bk:
	db = gq
	goto bl
bm:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 16, 4)))
	if dc < dd {
		bw = aC
		goto H
	}
	if !(dd < dc) {
		de = 1
		goto bn
	}
	bw = aC + 4
	goto H
bb:
	dk = c + 32
	gJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	gK = *I(p.Add(a, u(P)))
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 4, 4)))
	gM = *I(p.Add(a, u(dk)))
	z = gM
bo:
	if z != gL {
		goto bp
	}
	dl = -1
bq:
	*I(p.Add(a, base.MemoryEA(m, v(u(P+12)), 0, 4))) = dl
	P = P + 16
	goto ba
bd:
	di = c + 32
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	gC = *I(p.Add(a, u(Q)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 4, 4)))
	gE = *I(p.Add(a, u(di)))
	y = gE
br:
	if y != gD {
		goto bs
	}
	dj = -1
bt:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+12)), 0, 4))) = dj
	Q = Q + 16
	goto bc
bg:
	ae = ae + 16
	goto be
bs:
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	if gF != gC {
		goto I
	}
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(y+36)), 0, 4)))
	if gG != gB {
		goto I
	}
	gH = *I(p.Add(a, base.MemoryEA(m, v(u(y+40)), 0, 4)))
	if gH == 1 {
		gI = *I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4)))
		dj = gI
		goto bt
	}
I:
	y = y + 80
	goto br
bp:
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(z+32)), 0, 4)))
	if gN != gK {
		goto J
	}
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(z+36)), 0, 4)))
	if gO != gJ {
		goto J
	}
	gP = *I(p.Add(a, base.MemoryEA(m, v(u(z+40)), 0, 4)))
	if gP == 1 {
		gQ = *I(p.Add(a, base.MemoryEA(m, v(u(z+24)), 0, 4)))
		dl = gQ
		goto bq
	}
J:
	z = z + 80
	goto bo
a8:
	bz = ab
bu:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	gS = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	if bz != gS {
		bz = bA
		goto bu
	}
	dn = bA
	goto a9
K:
	if l6 == 0 {
		goto bv
	}
	hB = *I(p.Add(a, u(l3)))
	if hB == b7 {
		goto bw
	}
bv:
	hC = *I(p.Add(a, u(l4)))
	w = hC
	goto b
L:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aQ == 0 {
		goto bx
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aQ
	hy = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn9018(m, aQ, hy-aQ)
	a = m.M
bx:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aR == 0 {
		goto by
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = aR
	hz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9018(m, aR, hz-aR)
	a = m.M
by:
	hA = m.G0
	dY = 16
	aS = hA - dY
	m.G0 = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4))) = c + 32
	Fn33451(m, aS+12)
	a = m.M
	m.G0 = aS + dY
	goto K
bz:
	if aH != 0 {
		goto L
	}
	g2 = *I(p.Add(a, v(u(l0))+8))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(g2)), 0, 4)))
	ah = *I(p.Add(a, v(u(c))+32))
	g3 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 32, 4)))
	g4 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 36, 4)))
	dy = *I(p.Add(a, v(u(c))+36))
	g5 = base.I32_div_s(dy-ah, i(80))
	bF = g5
	S = ah + 40
bA:
	if bF != 0 {
		goto bB
	}
	bG = -1
bC:
	bH = 120
	bI = ah
	dB = dy
	bJ = 1
	s = 0
bD:
	hc = base.I32_div_s(dB-bI, i(80))
	if u(hc) <= u(bJ) {
		goto M
	}
	aI = bI + bH
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(aI+-16)), 0, 4)))
	if bG < dC {
		goto M
	}
	if dC != bG {
		A = s
		goto e
	}
	hd = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if hd != 1 {
		A = s
		goto e
	}
	he = *I(p.Add(a, v(u(l0))+8))
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(he)), 0, 4)))
	dD = aI + -8
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 4)))
	dF = aI + -4
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 4)))
	dH = hf + dE*280 + dG*112
	hg = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 141, 1))))
	if hg != 0 {
		A = s
		goto e
	}
	aJ = dH + 40
	hh = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 72, 4)))
	if hh != 0 {
		A = s
		goto e
	}
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 76, 4)))
	if hi == 0 {
		A = s
		goto e
	}
	hj = *I(p.Add(a, v(u(aJ))+60))
	dI = *I(p.Add(a, v(u(aJ))+64))
	if dI == -1 {
		goto bE
	}
	dJ = dI
bF:
	*I(p.Add(a, v(u(c))+168)) = dJ
	if dG == l2 {
		goto bG
	}
	dK = 3
bH:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4)))
	bK = Z + 24
N:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	if aK != 0 {
		goto bI
	}
	dN = 0
bJ:
	if dN != 0 {
		goto bK
	}
	dO = 2
bL:
	if dE == l1 {
		goto bM
	}
	bL = dO
bN:
	if u(bL) <= u(s) {
		A = s
		goto e
	}
	hk = *I(p.Add(a, u(dD)))
	*I(p.Add(a, u(l3))) = hk
	hl = *I(p.Add(a, u(dF)))
	*I(p.Add(a, u(l4))) = hl
	A = bL
e:
	hm = *I(p.Add(a, v(u(c))+32))
	hn = *I(p.Add(a, v(u(c))+36))
	bH = bH + 80
	bI = hm
	dB = hn
	bJ = bJ + 1
	s = A
	goto bD
i:
	goto bz
aJ:
	dw = 0
	if ag < dw {
		aH = dw
		goto i
	}
	*I(p.Add(a, u(l4))) = bE
	*I(p.Add(a, u(l3))) = ag
	aH = 1
	goto i
bB:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(S+-16)), 0, 4)))
	if dz == 0 {
		goto q
	}
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if g6 == 0 {
		goto q
	}
	g7 = *I(p.Add(a, base.MemoryEA(m, v(u(S+-8)), 0, 4)))
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(S+-4)), 0, 4)))
	dA = dx + g7*280 + g8*112
	g9 = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 40, 4)))
	switch g9 + -1 {
	case 0, 3:
		goto bO
	default:
	}
q:
	bF = bF + -1
	S = S + 80
	goto bA
bO:
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(dx+g3*280+g4*112+128)), 0, 4)))
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(dA+40)), 88, 4)))
	if ha == hb {
		bG = dz
		goto bC
	}
	goto q
M:
	if s != 0 {
		goto L
	}
	aL = c + 192
	dP = 0
	ho = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 28, 1))))
	if ho != 1 {
		aM = dP
		goto l
	}
	hp = *I(p.Add(a, v(u(aL))+8))
	hq = *I(p.Add(a, v(u(aL))+4))
	bM = -1
	T = hq
	bN = bM
	bO = bM
	ai = bM
bP:
	if T == hp {
		goto bQ
	}
	hr = *I(p.Add(a, u(aL)))
	dQ = T + 8
	hs = Fn31572(m, hr, dQ)
	a = m.M
	if hs != 0 {
		dT = bN
		dU = bO
		dV = ai
		goto bR
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 4)))
	dS = 0
	if ai < dS {
		goto bS
	}
	if dP|base.B2i32(bN != dR) != 0 {
		aM = dS
		goto l
	}
bS:
	ht = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	hu = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dT = dR
	dU = ht
	dV = hu
bR:
	T = T + 16
	bN = dT
	bO = dU
	ai = dV
	goto bP
bE:
	dJ = hj
	goto bF
bG:
	dK = 4
	goto bH
bI:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 16, 4)))
	if dL < dM {
		bK = aK
		goto N
	}
	if !(dM < dL) {
		dN = 1
		goto bJ
	}
	bK = aK + 4
	goto N
bK:
	dO = 1
	goto bL
bM:
	bL = dK
	goto bN
bT:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aN == 0 {
		goto bU
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aN
	hv = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn9018(m, aN, hv-aN)
	a = m.M
bU:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aO == 0 {
		goto bV
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = aO
	hw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9018(m, aO, hw-aO)
	a = m.M
bV:
	hx = m.G0
	dX = 16
	aP = hx - dX
	m.G0 = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4))) = c + 32
	Fn33451(m, aP+12)
	a = m.M
	m.G0 = aP + dX
	if aM != 0 {
		goto K
	}
	goto f
l:
	goto bT
bQ:
	dW = 0
	if ai < dW {
		aM = dW
		goto l
	}
	*I(p.Add(a, u(l4))) = bO
	*I(p.Add(a, u(l3))) = ai
	aM = 1
	goto l
bw:
	*I(p.Add(a, u(l4))) = a5
	w = a5
	goto b
aG:
	bP = aa
bW:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	hE = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	if bP != hE {
		bP = bQ
		goto bW
	}
	d0 = bQ
	goto aH
ay:
	d2 = d1
	goto az
aA:
	aT = 0
	goto aB
r:
	if d9 == 0 {
		goto bX
	}
	aY = 0
	*I(p.Add(a, u(l4))) = aY
	if bV&1 == aY {
		w = aY
		goto b
	}
	iV = *D(p.Add(a, v(u(f))+200))
	iW = *D(p.Add(a, v(u(f))+88))
	if base.F64_gt(iV, iW) != 0 {
		goto O
	}
	w = aY
	goto b
A:
	ed = *I(p.Add(a, v(u(f))+128))
	ee = 0
	ef = *I(p.Add(a, v(u(c))+12))
	al = -1
	am = ee
	an = Y*280 + F + 136
	ao = ee
bY:
	if am == 2 {
		goto bZ
	}
	hU = *I(p.Add(a, base.MemoryEA(m, v(u(an+-96)), 0, 4)))
	if hU != 1 {
		aW = al
		aX = ao
		goto s
	}
	hV = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if hV&-2 == 2 {
		aW = al
		aX = ao
		goto s
	}
	if ao&1 == 0 {
		goto t
	}
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(an+-88)), 0, 4)))
	if ed == -1 {
		goto P
	}
	hW = *I(p.Add(a, v(u(f))+240))
	if ed != hW {
		goto P
	}
	if eg != ef {
		goto t
	}
b0:
	aW = al
	aX = 1
s:
	al = aW
	am = am + 1
	an = an + 112
	ao = aX
	goto bY
aF:
	bV = i(*B(p.Add(a, v(u(c))+33)))
	d9 = i(*B(p.Add(a, v(u(c))+32)))
	if d9 != 1 {
		goto r
	}
	if bV&1 == 0 {
		goto r
	}
	ea = 0
	*H(p.Add(a, v(u(c))+144)) = h(ea)
	hQ = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 4)))
	bW = hQ + 40
	aV = ea
	bX = c + 192
b1:
	if aV != 2 {
		goto b2
	}
	eb = i(*B(p.Add(a, v(u(c))+144)))
	hR = i(*B(p.Add(a, v(u(c))+145)))
	if eb == hR {
		goto r
	}
	aZ = eb ^ 1
	goto B
aE:
	hM = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(aU+4)), 0, 4)))
	if d5 == -1 {
		goto b3
	}
	ak = d5
b4:
	*I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4))) = ak
	if ak != -1 {
		goto b5
	}
	U = 0
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32+aj)), 0, 1))) = b(U)
	hP = base.B2i32(ak == l1) & U
	*B(p.Add(a, base.MemoryEA(m, v(u(c+168+aj)), 0, 1))) = b(hP)
	aU = aU + 112
	aj = aj + 1
	bS = bS + 4
	goto aD
b3:
	ak = hM
	goto b4
b5:
	hN = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 4)))
	bT = hN + ak*280
	hO = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 32, 4)))
	if !(hO <= 0) {
		U = 1
		goto m
	}
	bU = 1
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 40, 4)))
	if d6 == bU {
		U = bU
		goto m
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 152, 4)))
	if d7 == 1 {
		U = bU
		goto m
	}
	d8 = 4
	U = base.B2i32(d6 == d8) | base.B2i32(d7 == d8)
	goto m
b2:
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	hT = *I(p.Add(a, base.MemoryEA(m, v(u(bW+hS*280)), 0, 4)))
	ec = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+144+aV)), 0, 1))) = b(base.B2i32(hT == ec))
	bW = bW + 112
	aV = aV + ec
	bX = bX + 4
	goto b1
bZ:
	if ao&1 == 0 {
		goto f
	}
	w = al
	goto b
t:
	*I(p.Add(a, u(l4))) = am
	aW = am
	aX = 1
	goto s
P:
	if eg != ef {
		goto b0
	}
	goto t
O:
	aZ = 1
	goto B
bX:
	if bV&1 == 0 {
		goto f
	}
	goto O
aw:
	eh = 1
	goto ax
z:
	el = 0
	em = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 32, 4)))
	if em < 1 {
		C = el
		goto c
	}
	h6 = *I(p.Add(a, v(u(a1))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = em
	bY = *I(p.Add(a, v(u(l0))+12))
	en = c + 192
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	bZ = bY + 4
	b0 = Fn31453(m, bY, en, h7, bZ)
	a = m.M
	if b0 == bZ {
		goto b6
	}
	h8 = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 4)))
	h9 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 16, 4)))
	if h9 <= h8 {
		b1 = b0
		goto b7
	}
b6:
	b1 = bZ
b7:
	ia = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 20, 4)))
	ap = ia
b8:
	if ap == b1+24 {
		C = el
		goto c
	}
	ib = *I(p.Add(a, v(u(l0))+8))
	ic = *I(p.Add(a, base.MemoryEA(m, v(u(ib)), 0, 4)))
	id = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4)))
	a3 = 0
b9:
	if a3 != 224 {
		goto ca
	}
	eo = *I(p.Add(a, v(u(ap))+4))
	if eo == 0 {
		goto cb
	}
	ie = Fn31424(m, eo)
	a = m.M
	ep = ie
cc:
	ap = ep
	goto b8
aq:
	*I(p.Add(a, v(u(a1))+96)) = 2
	goto z
ca:
	eq = ic + id*280 + a3
	er = eq + 136
	ih = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 0, 4)))
	if ih != 0 {
		goto Q
	}
	ii = *I(p.Add(a, base.MemoryEA(m, v(u(eq+120)), 0, 4)))
	if ii != h6 {
		goto Q
	}
	*I(p.Add(a, u(er))) = 2
Q:
	a3 = a3 + 112
	goto b9
cb:
	b2 = ap
cd:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 8, 4)))
	ig = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	if b2 != ig {
		b2 = b3
		goto cd
	}
	ep = b3
	goto cc
}
func Fn40640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var K, c, L, f, N, l, O, P, q, r, n, Q, R, S, s, t i
	var w, k, T, x, y, z, A, V, e, g, W, X, Y, Z, aa, h i
	var ab, o, C, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, E, an i
	var ao i
	var F, G, ap, aq, ar, as d
	var at, au, av, H, aw, ax, ay, az, aA, aB, aC, aD, aE, aF j
	_, _, _, _, _ = O, Z, aj, al, an
	K = m.G0
	c = K - 256
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 1 < u(L) {
		goto d
	}
	f = Fn9012(m, 376)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = l6
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l
	*I(p.Add(a, u(f))) = l
	*I(p.Add(a, v(u(c))+24)) = l
	O = Fn40647(m, c+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	*I(p.Add(a, v(u(c))+248)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 4)))
	if r == q {
		goto e
	}
	Fn9018(m, r, 376)
	a = m.M
e:
	*I(p.Add(a, v(u(c))+252)) = l6
	*I(p.Add(a, v(u(c))+248)) = f
	n = Fn40469(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	R = 1
	*B(p.Add(a, v(u(c))+57)) = b(R)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	G = *D(p.Add(a, v(u(s))+8))
	*D(p.Add(a, v(u(c))+40)) = G
	*D(p.Add(a, v(u(c))+48)) = F
	*D(p.Add(a, v(u(c))+32)) = F
	*D(p.Add(a, v(u(c))+24)) = G
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	w = 24
	k = n + 8 + t*w
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10842776
	T = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = at
	y = 16
	au = *J(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+y)), 0, 8))) = au
	z = *I(p.Add(a, u(l1)))
	A = z + w
	*I(p.Add(a, u(l1))) = A
	*I(p.Add(a, u(n))) = t + 1
	*I(p.Add(a, u(k))) = 10841320
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if A == V {
		goto h
	}
	e = c + 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if W != 0 {
		goto i
	}
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(e))) = ap
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(e))+8)) = aq
	ar = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(e))+16)) = ar
	X = 1
	*B(p.Add(a, v(u(e))+33)) = b(X)
	as = *D(p.Add(a, v(u(g))+16))
	*D(p.Add(a, v(u(e))+24)) = as
j:
	goto g
b:
	m.G0 = c + 256
	return
k:
	aC = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = h
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = aD
	E = 16
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+E)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = aF
	*I(p.Add(a, v(u(c))+16)) = 0
	an = Fn40649(m, c+E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
h:
	ay = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = aB
	*I(p.Add(a, v(u(c))+248)) = 0
	al = Fn40649(m, c+248)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
d:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	aw = j(v(H) >> 35)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = u(aw)
	*I(p.Add(a, v(u(c))+248)) = i(u(base.I32_wrap_i64(H)) >> 3)
	h = Fn9012(m, 376)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = o
	*I(p.Add(a, u(h))) = 1
	*I(p.Add(a, v(u(c))+28)) = l6
	*I(p.Add(a, v(u(c))+24)) = o
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	if C == o {
		goto l
	}
	Fn9018(m, C, 376)
	a = m.M
l:
	*I(p.Add(a, v(u(c))+20)) = l6
	*I(p.Add(a, v(u(c))+16)) = h
	ac = Fn40465(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = 0
	*B(p.Add(a, v(u(c))+57)) = b(ae)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = ag
	Fn40650(m, c+12, c+8, l3, l4, l5, c+248, ac, c+24, l6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	goto k
a:
	return
f:
	Y = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn40649(m, c+248)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
i:
	Fn32292(m, e, g)
	a = m.M
	goto j
c:
	ai = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = Fn40649(m, c+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
}
func Fn40650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var dk, c, r, dl, dm, dn, a7, a8, do, dp, a9, aE, ba, bb, bc, aF i
	var aG, bd, be, C, aH, h, ar, bf, k, bg, x, f, bh, bi, aI, bj i
	var bk, bl, dq, bm, dr, o, aJ, X, s, aK, bn, bo, bp, bq, br, bs i
	var bt, ds, dt, bu, as, Y, E, Z, du, dv, dw, bv, dx, dy, bw, dz i
	var dA, at, au, F, bx, by, bz, bA, aL, dB, bB, dC, bC, aM, aN, av i
	var bD, t, bE, bF, bG, bH, dD, dE, aa, G, ab, dF, dG, dH, dI, dJ i
	var dK, dL, ac, bI, aO, bJ, ad, H, aw, K, bK, bL, bM, bN, dM, bO i
	var dN, bP, aP, bQ, bR, ae, L, ax, R, bS, bT, bU, bV, dO, bW, dP i
	var l, y, ay, bX, bY, bZ, b0, dQ, dR, aQ, af, ag, dS, b1, b2, b3 i
	var b4, g, b5, N, e, b6, b7, b8, b9, ca, cb, dT, cc, dU, q, aR i
	var az, w, aS, cd, ce, cf, cg, ch, ci, cj, ck, dV, dW, cl, aA, ah i
	var O, ai, dX, dY, dZ, cm, d0, d1, cn, d2, d3, aB, aC, P, co, cp i
	var cq, cr, aT, d4, cs, d5, ct, aU, aV, aW, cu, aj, cv, aX, S, T i
	var ak, U, cw, cx, cy, cz, d6, cA, d7, cB, al, Q, am, d8, d9, ea i
	var eb, ec, ed, ee, cC, z, aY, cD, cE, cF, ef, eg, aZ, cG, cH, V i
	var W, an, ao, cI, cJ, cK, cL, eh, cM, ei, A, n, aD, cN, cO, cP i
	var cQ, ej, ek, a0, ap, aq, el, cR, cS, cT, em, en, eo, ep, eq, er i
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH j
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX j
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, cU, cV j
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr j
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH j
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, cW, fU, fV, cX j
	var fW, cY, cZ, fX, c0, c1, fY, fZ, f0, f1, c2, a1, f2, f3, f4, f5 d
	var f6, a2, c3, f7, f8, f9, c4, a3, ga, gb, gc, gd, ge, c5, gf, gg d
	var c6, gh, gi, gj, gk, gl, gm, gn, gp, gq, c7, c8, c9, da, gr, gs d
	var gt, gu, db, a4, gv, gw, gx, gy, gz, a5, dc, gA, dd, gB, gC, de d
	var a6, gD, gE, gF, gG, gH, gI, gJ, df, gK, gL, gM, gN, gO, gP, gQ d
	var gR, gS, dg, dh, di, dj d
	_, _, _ = dS, el, eq
	dk = m.G0
	c = dk - 112
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(r) < u(l3) {
		goto y
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = dl
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+48)) = dm
	Fn40640(m, c+56, c+52, c+48, l2, l3, l5, l8)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+20)) = l8
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	a8 = 40
	base.MemoryCopy(m, l6+a7*a8+8, c+56, a8)
	*I(p.Add(a, u(l6))) = a7 + 1
	*I(p.Add(a, v(u(c))+16)) = 0
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 33, 1))))
	if do != 0 {
		goto z
	}
	es = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, u(l7))) = es
	dp = 1
	*B(p.Add(a, v(u(l7))+33)) = b(dp)
	et = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+24)), 0, 8))) = et
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+16)), 0, 8))) = eu
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 8))) = ev
A:
	eq = Fn40649(m, c+16)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto c
	}
B:
	m.G0 = c + 112
	return
y:
	aE = base.I32_div_u_s(l3, r)
	ba = l3 - aE*r
	if ba != 0 {
		goto C
	}
	C = i(u(aE)>>1) * r
d:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = aH + C*24
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	fW = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	cY = *D(p.Add(a, u(l2)))
	cZ = base.F64_sub(fW, cY)
	fX = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	c0 = *D(p.Add(a, v(u(l2))+8))
	c1 = base.F64_sub(fX, c0)
	if base.F64_lt(cZ, c1) != 0 {
		goto D
	}
	if h == ar {
		c8 = cY
		c9 = cZ
		goto k
	}
	bf = aH
	k = ar
E:
	bg = k + -8
	x = k + -24
	f = bf
F:
	if h == k {
		goto a
	}
	bh = k - f
	bi = base.I32_div_s(bh, i(24))
	switch bi {
	case 0, 1:
		goto a
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	if 191 < bh {
		goto I
	}
	o = f
	aJ = f + 24
J:
	if o == k+-24 {
		goto a
	}
	if o == k {
		goto i
	}
	X = aJ
	s = o
	aK = k
K:
	if X == aK {
		goto L
	}
	f0 = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	f1 = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	bn = base.F64_lt(f0, f1)
	if bn != 0 {
		goto M
	}
	bo = s
N:
	if bn != 0 {
		goto O
	}
	bp = aK
P:
	X = X + 24
	s = bo
	aK = bp
	goto K
c:
	return
z:
	a9 = c + 56
	Fn29492(m, l7, a9)
	a = m.M
	Fn29493(m, l7, a9)
	a = m.M
	goto A
C:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if !(u(ba) < u(bb)) {
		bc = 1
		C = i(u(aE+bc)>>(uint(bc)%32)) * r
		goto d
	}
	aF = l3 - bb
	aG = base.I32_div_u_s(aF, r)
	bd = aF - aG*r
	if bd == 0 {
		be = 1
		C = i(u(aG+be)>>(uint(be)%32)) * r
		goto d
	}
	if u(aF) < u(r) {
		C = bd
		goto d
	}
	C = i(u(aG+2)>>1) * r
	goto d
l:
	*I(p.Add(a, v(u(c))+8)) = h
	em = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+12)) = em
	Fn40650(m, c+12, c+8, c+56, C, l4, l5, l6, l7, l8)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = h
	eo = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(c))) = eo
	Fn40650(m, c+4, c, c+16, l3-C, l4, l5, l6, l7, l8)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto c
	}
	goto B
D:
	if h == ar {
		dh = c0
		di = c1
		goto m
	}
	b4 = aH
	g = ar
Q:
	b5 = g + -8
	N = g + -24
	e = b4
R:
	if h == g {
		goto b
	}
	b6 = g - e
	b7 = base.I32_div_s(b6, i(24))
	switch b7 {
	case 0, 1:
		goto b
	case 2:
		goto S
	case 3:
		goto T
	default:
	}
	if 191 < b6 {
		goto U
	}
	q = e
	aR = e + 32
V:
	if q == g+-24 {
		goto b
	}
	if q == g {
		goto j
	}
	az = aR
	w = q
	aS = g
W:
	cd = az + -8
	if cd == aS {
		goto X
	}
	gt = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	gu = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	ce = base.F64_lt(gt, gu)
	if ce != 0 {
		goto Y
	}
	cf = w
Z:
	if ce != 0 {
		goto aa
	}
	cg = aS
ab:
	az = az + 24
	w = cf
	aS = cg
	goto W
k:
	b3 = 24
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cU
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = cV
	*J(p.Add(a, base.MemoryEA(m, v(u(c+b3)), 0, 8))) = cV
	fc = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = fc
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = cU
	da = base.F64_add(c8, base.F64_mul(c9, d(0.5)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = da
	fd = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = fd
	*D(p.Add(a, v(u(c))+16)) = da
	goto l
ac:
	gq = *D(p.Add(a, v(u(l2))+16))
	c7 = *D(p.Add(a, u(l2)))
	c8 = c7
	c9 = base.F64_sub(gq, c7)
	goto k
a:
	goto ac
ad:
	if l == y {
		aQ = ay
		goto n
	}
	gj = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	gk = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_lt(gj, gk) == 0 {
		aQ = ay
		goto n
	}
	bX = 8
	bY = c + 64
	bZ = l + bX
	e6 = *J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8))) = e6
	e7 = *J(p.Add(a, u(l)))
	*J(p.Add(a, v(u(c))+56)) = e7
	b0 = y + bX
	e8 = *J(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 8)))
	*J(p.Add(a, u(bZ))) = e8
	e9 = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(l))) = e9
	fa = *J(p.Add(a, u(bY)))
	*J(p.Add(a, u(b0))) = fa
	fb = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(y))) = fb
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	*I(p.Add(a, v(u(l))+16)) = dR
	*I(p.Add(a, v(u(y))+16)) = dQ
	aQ = ay + 1
n:
	if h == l {
		goto a
	}
	if aQ != 0 {
		goto o
	}
	if u(h) < u(l) {
		goto ae
	}
	af = l + 24
af:
	if af == k {
		goto a
	}
	gl = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	gm = *D(p.Add(a, base.MemoryEA(m, v(u(af+-24)), 0, 8)))
	if base.F64_lt(gl, gm) == 0 {
		af = af + 24
		goto af
	}
o:
	dS = base.B2i32(u(h) < u(l))
	if u(h) < u(l) {
		goto ag
	}
	b1 = l + 24
ah:
	if u(h) < u(l) {
		goto ai
	}
	b2 = k
aj:
	bf = b1
	k = b2
	goto E
p:
	goto ad
q:
	if aP == x {
		goto a
	}
	bQ = x
	bR = aP
ak:
	c6 = *D(p.Add(a, u(f)))
	ae = bR + -24
al:
	L = ae + 24
	gh = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	if base.F64_lt(c6, gh) == 0 {
		ae = L
		goto al
	}
	ax = bQ
am:
	R = ax + -24
	gi = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	if base.F64_lt(c6, gi) != 0 {
		ax = R
		goto am
	}
	if u(R) <= u(L) {
		goto an
	}
	bS = c + 64
	bT = ae + 32
	e0 = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8))) = e0
	e1 = *J(p.Add(a, u(L)))
	*J(p.Add(a, v(u(c))+56)) = e1
	bU = ax + -16
	e2 = *J(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8)))
	*J(p.Add(a, u(bT))) = e2
	e3 = *J(p.Add(a, u(R)))
	*J(p.Add(a, u(L))) = e3
	e4 = *J(p.Add(a, u(bS)))
	*J(p.Add(a, u(bU))) = e4
	e5 = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(R))) = e5
	bV = ae + 40
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	bW = ax + -8
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	*I(p.Add(a, u(bV))) = dP
	*I(p.Add(a, u(bW))) = dO
	bQ = R
	bR = ae + 48
	goto ak
ao:
	ac = as
	bI = aM
	aO = aN
	bJ = av
ap:
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	ad = bJ + -24
aq:
	H = ad + 24
	gf = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	if base.F64_lt(gf, c5) != 0 {
		ad = H
		goto aq
	}
	aw = bI
ar:
	K = aw + -24
	gg = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	if base.F64_lt(gg, c5) == 0 {
		aw = K
		goto ar
	}
	if u(K) <= u(H) {
		l = H
		y = ac
		ay = aO
		goto p
	}
	bK = c + 64
	bL = ad + 32
	eU = *J(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = eU
	eV = *J(p.Add(a, u(H)))
	*J(p.Add(a, v(u(c))+56)) = eV
	bM = aw + -16
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8)))
	*J(p.Add(a, u(bL))) = eW
	eX = *J(p.Add(a, u(K)))
	*J(p.Add(a, u(H))) = eX
	eY = *J(p.Add(a, u(bK)))
	*J(p.Add(a, u(bM))) = eY
	eZ = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(K))) = eZ
	bN = ad + 40
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	bO = aw + -8
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	*I(p.Add(a, u(bN))) = dN
	*I(p.Add(a, u(bO))) = dM
	if H == ac {
		goto as
	}
	bP = ac
at:
	ac = bP
	bI = K
	aO = aO + 1
	bJ = ad + 48
	goto ap
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = k + -24
	*I(p.Add(a, v(u(c))+56)) = f
	*I(p.Add(a, v(u(c))+16)) = f + 24
	aa = c + 56
	G = c + 16
	ab = c + 108
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 8)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 8)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ga = *D(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 8)))
	if base.F64_lt(a3, ga) != 0 {
		goto au
	}
	if base.F64_lt(c4, a3) == 0 {
		goto e
	}
	Fn40656(m, G, ab)
	a = m.M
	dI = *I(p.Add(a, u(G)))
	gb = *D(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 8)))
	dJ = *I(p.Add(a, u(aa)))
	gc = *D(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8)))
	if base.F64_lt(gb, gc) == 0 {
		goto e
	}
	Fn40656(m, aa, G)
	a = m.M
r:
	goto a
G:
	aI = k + -24
	fY = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	fZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(fY, fZ) == 0 {
		goto a
	}
	bj = c + 64
	bk = f + 8
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = ew
	ex = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ex
	bl = k + -16
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	*J(p.Add(a, u(bk))) = ey
	ez = *J(p.Add(a, u(aI)))
	*J(p.Add(a, u(f))) = ez
	eA = *J(p.Add(a, u(bj)))
	*J(p.Add(a, u(bl))) = eA
	eB = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(aI))) = eB
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	bm = k + -8
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	*I(p.Add(a, v(u(f))+16)) = dr
	*I(p.Add(a, u(bm))) = dq
	goto a
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = f
	as = f + i(u(bi)>>1)*24
	*I(p.Add(a, v(u(c))+100)) = as
	Y = c + 104
	E = c + 100
	Z = c + 96
	du = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	c2 = *D(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 8)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 8)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	f2 = *D(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 8)))
	if base.F64_lt(a1, f2) != 0 {
		goto av
	}
	bv = 0
	if base.F64_lt(c2, a1) == bv {
		at = bv
		goto f
	}
	Fn40656(m, E, Z)
	a = m.M
	dx = *I(p.Add(a, u(E)))
	f3 = *D(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 8)))
	dy = *I(p.Add(a, u(Y)))
	f4 = *D(p.Add(a, base.MemoryEA(m, v(u(dy)), 0, 8)))
	if base.F64_lt(f3, f4) == 0 {
		at = 1
		goto f
	}
	Fn40656(m, Y, E)
	a = m.M
	au = 1
s:
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	c3 = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	if base.F64_lt(a2, c3) != 0 {
		aM = x
		aN = au
		goto aw
	}
	F = k + -48
ax:
	if F == f {
		goto ay
	}
	f7 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	if base.F64_lt(f7, c3) == 0 {
		F = F + -24
		goto ax
	}
	bx = 8
	by = c + 64
	bz = f + bx
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8))) = eI
	eJ = *J(p.Add(a, u(f)))
	*J(p.Add(a, v(u(c))+56)) = eJ
	bA = F + bx
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	*J(p.Add(a, u(bz))) = eK
	aL = F + 0
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, u(f))) = eL
	eM = *J(p.Add(a, u(by)))
	*J(p.Add(a, u(bA))) = eM
	eN = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(aL))) = eN
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	bB = F + 16
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	*I(p.Add(a, v(u(f))+16)) = dC
	*I(p.Add(a, u(bB))) = dB
	if au != 0 {
		goto az
	}
	bC = 1
aA:
	aM = aL
	aN = bC
aw:
	av = f + 24
	if u(av) < u(aM) {
		goto ao
	}
	l = av
	y = as
	ay = aN
	goto p
i:
	bu = 24
	o = o + bu
	aJ = aJ + bu
	goto J
L:
	if s == o {
		goto i
	}
	bq = 8
	br = c + 64
	bs = o + bq
	eC = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8))) = eC
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = eD
	bt = s + bq
	eE = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8)))
	*J(p.Add(a, u(bs))) = eE
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(o))) = eF
	eG = *J(p.Add(a, u(br)))
	*J(p.Add(a, u(bt))) = eG
	eH = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(s))) = eH
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	*I(p.Add(a, v(u(o))+16)) = dt
	*I(p.Add(a, v(u(s))+16)) = ds
	goto i
M:
	bo = X
	goto N
O:
	bp = k
	goto P
f:
	au = at
	goto s
av:
	if base.F64_lt(c2, a1) != 0 {
		Fn40656(m, Y, Z)
		a = m.M
		au = 1
		goto s
	}
	Fn40656(m, Y, E)
	a = m.M
	bw = 1
	dz = *I(p.Add(a, u(Z)))
	f5 = *D(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 8)))
	dA = *I(p.Add(a, u(E)))
	f6 = *D(p.Add(a, base.MemoryEA(m, v(u(dA)), 0, 8)))
	if base.F64_lt(f5, f6) == 0 {
		at = bw
		goto f
	}
	Fn40656(m, E, Z)
	a = m.M
	at = bw
	goto f
ay:
	bD = f + 24
	f8 = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	if base.F64_lt(a2, f8) != 0 {
		aP = bD
		goto q
	}
	t = bD
aB:
	if t == x {
		goto a
	}
	f9 = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	if base.F64_lt(a2, f9) == 0 {
		goto aC
	}
	bE = c + 64
	bF = t + 8
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8))) = eO
	eP = *J(p.Add(a, u(t)))
	*J(p.Add(a, v(u(c))+56)) = eP
	bG = k + -16
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	*J(p.Add(a, u(bF))) = eQ
	eR = *J(p.Add(a, u(x)))
	*J(p.Add(a, u(t))) = eR
	eS = *J(p.Add(a, u(bE)))
	*J(p.Add(a, u(bG))) = eS
	eT = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(x))) = eT
	bH = t + 16
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	*I(p.Add(a, u(bH))) = dE
	*I(p.Add(a, u(bg))) = dD
	aP = t + 24
	goto q
az:
	bC = 2
	goto aA
aC:
	t = t + 24
	goto aB
e:
	goto r
au:
	if base.F64_lt(c4, a3) != 0 {
		Fn40656(m, aa, ab)
		a = m.M
		goto r
	}
	Fn40656(m, aa, G)
	a = m.M
	dK = *I(p.Add(a, u(ab)))
	gd = *D(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 8)))
	dL = *I(p.Add(a, u(G)))
	ge = *D(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 8)))
	if base.F64_lt(gd, ge) == 0 {
		goto e
	}
	Fn40656(m, G, ab)
	a = m.M
	goto e
as:
	bP = K
	goto at
an:
	if u(L) <= u(h) {
		f = L
		goto F
	}
	goto a
ae:
	ag = av
aD:
	if ag == l {
		goto a
	}
	gn = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	gp = *D(p.Add(a, base.MemoryEA(m, v(u(ag+-24)), 0, 8)))
	if base.F64_lt(gn, gp) == 0 {
		ag = ag + 24
		goto aD
	}
	goto o
ag:
	b1 = f
	goto ah
ai:
	b2 = l
	goto aj
m:
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = cW
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = fU
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cW
	cT = 24
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(l2+cT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fV
	dj = base.F64_add(dh, base.F64_mul(di, d(0.5)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+cT)), 0, 8))) = dj
	cX = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = cX
	*J(p.Add(a, v(u(c))+16)) = cX
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = dj
	goto l
aE:
	gS = *D(p.Add(a, v(u(l2))+24))
	dg = *D(p.Add(a, v(u(l2))+8))
	dh = dg
	di = base.F64_sub(gS, dg)
	goto m
b:
	goto aE
aF:
	if n == A {
		a0 = aD
		goto t
	}
	gM = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	gN = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if base.F64_lt(gM, gN) == 0 {
		a0 = aD
		goto t
	}
	cN = 8
	cO = c + 64
	cP = n + cN
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 8))) = fO
	fP = *J(p.Add(a, u(n)))
	*J(p.Add(a, v(u(c))+56)) = fP
	cQ = A + cN
	fQ = *J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 8)))
	*J(p.Add(a, u(cP))) = fQ
	fR = *J(p.Add(a, u(A)))
	*J(p.Add(a, u(n))) = fR
	fS = *J(p.Add(a, u(cO)))
	*J(p.Add(a, u(cQ))) = fS
	fT = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(A))) = fT
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	*I(p.Add(a, v(u(n))+16)) = ek
	*I(p.Add(a, v(u(A))+16)) = ej
	a0 = aD + 1
t:
	if h == n {
		goto b
	}
	if a0 != 0 {
		goto u
	}
	if u(h) < u(n) {
		goto aG
	}
	ap = n + 32
aH:
	if ap+-8 == g {
		goto b
	}
	gO = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	gP = *D(p.Add(a, base.MemoryEA(m, v(u(ap+-24)), 0, 8)))
	if base.F64_lt(gO, gP) == 0 {
		ap = ap + 24
		goto aH
	}
u:
	el = base.B2i32(u(h) < u(n))
	if u(h) < u(n) {
		goto aI
	}
	cR = n + 24
aJ:
	if u(h) < u(n) {
		goto aK
	}
	cS = g
aL:
	b4 = cR
	g = cS
	goto Q
v:
	goto aF
aM:
	cC = e + 24
	gI = *D(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 8)))
	if base.F64_lt(a5, gI) != 0 {
		aZ = cC
		goto aN
	}
	z = cC
aO:
	if z == N {
		goto b
	}
	aY = z + 8
	gJ = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	if base.F64_lt(a5, gJ) == 0 {
		goto aP
	}
	cD = c + 64
	fC = *J(p.Add(a, u(aY)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 8))) = fC
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = fD
	cE = g + -16
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8)))
	*J(p.Add(a, u(aY))) = fE
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, u(z))) = fF
	fG = *J(p.Add(a, u(cD)))
	*J(p.Add(a, u(cE))) = fG
	fH = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(N))) = fH
	cF = z + 16
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	*I(p.Add(a, u(cF))) = eg
	*I(p.Add(a, u(b5))) = ef
	aZ = z + 24
aN:
	if aZ == N {
		goto b
	}
	cG = N
	cH = aZ
aQ:
	df = *D(p.Add(a, v(u(e))+8))
	V = cH + -24
aR:
	W = V + 24
	gK = *D(p.Add(a, base.MemoryEA(m, v(u(V+32)), 0, 8)))
	if base.F64_lt(df, gK) == 0 {
		V = W
		goto aR
	}
	an = cG
aS:
	ao = an + -24
	gL = *D(p.Add(a, base.MemoryEA(m, v(u(an+-16)), 0, 8)))
	if base.F64_lt(df, gL) != 0 {
		an = ao
		goto aS
	}
	if u(ao) <= u(W) {
		goto aT
	}
	cI = c + 64
	cJ = V + 32
	fI = *J(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 8))) = fI
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = fJ
	cK = an + -16
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 8)))
	*J(p.Add(a, u(cJ))) = fK
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, u(W))) = fL
	fM = *J(p.Add(a, u(cI)))
	*J(p.Add(a, u(cK))) = fM
	fN = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(ao))) = fN
	cL = V + 40
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	cM = an + -8
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	*I(p.Add(a, u(cL))) = ei
	*I(p.Add(a, u(cM))) = eh
	cG = ao
	cH = V + 48
	goto aQ
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = g + -24
	*I(p.Add(a, v(u(c))+56)) = e
	*I(p.Add(a, v(u(c))+16)) = e + 24
	al = c + 56
	Q = c + 16
	am = c + 108
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	de = *D(p.Add(a, base.MemoryEA(m, v(u(d8)), 8, 8)))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(d9)), 8, 8)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	gD = *D(p.Add(a, base.MemoryEA(m, v(u(ea)), 8, 8)))
	if base.F64_lt(a6, gD) != 0 {
		goto aU
	}
	if base.F64_lt(de, a6) == 0 {
		goto g
	}
	Fn40656(m, Q, am)
	a = m.M
	eb = *I(p.Add(a, u(Q)))
	gE = *D(p.Add(a, base.MemoryEA(m, v(u(eb)), 8, 8)))
	ec = *I(p.Add(a, u(al)))
	gF = *D(p.Add(a, base.MemoryEA(m, v(u(ec)), 8, 8)))
	if base.F64_lt(gE, gF) == 0 {
		goto g
	}
	Fn40656(m, al, Q)
	a = m.M
w:
	goto b
S:
	gr = *D(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 8)))
	gs = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(gr, gs) == 0 {
		goto b
	}
	b8 = c + 64
	b9 = e + 8
	fe = *J(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8))) = fe
	ff = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ff
	ca = g + -24
	cb = g + -16
	fg = *J(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 8)))
	*J(p.Add(a, u(b9))) = fg
	fh = *J(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 8)))
	*J(p.Add(a, u(e))) = fh
	fi = *J(p.Add(a, u(b8)))
	*J(p.Add(a, u(cb))) = fi
	fj = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(ca))) = fj
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	cc = g + -8
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = dU
	*I(p.Add(a, u(cc))) = dT
	goto b
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = e
	aA = e + i(u(b7)>>1)*24
	*I(p.Add(a, v(u(c))+100)) = aA
	ah = c + 104
	O = c + 100
	ai = c + 96
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	db = *D(p.Add(a, base.MemoryEA(m, v(u(dX)), 8, 8)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(dY)), 8, 8)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	gv = *D(p.Add(a, base.MemoryEA(m, v(u(dZ)), 8, 8)))
	if base.F64_lt(a4, gv) != 0 {
		goto aV
	}
	cm = 0
	if base.F64_lt(db, a4) == cm {
		aB = cm
		goto h
	}
	Fn40656(m, O, ai)
	a = m.M
	d0 = *I(p.Add(a, u(O)))
	gw = *D(p.Add(a, base.MemoryEA(m, v(u(d0)), 8, 8)))
	d1 = *I(p.Add(a, u(ah)))
	gx = *D(p.Add(a, base.MemoryEA(m, v(u(d1)), 8, 8)))
	if base.F64_lt(gw, gx) == 0 {
		aB = 1
		goto h
	}
	Fn40656(m, ah, O)
	a = m.M
	aC = 1
x:
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	dc = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 8)))
	if base.F64_lt(a5, dc) != 0 {
		aU = N
		aV = aC
		goto aW
	}
	P = g + -48
aX:
	if P == e {
		goto aM
	}
	gA = *D(p.Add(a, base.MemoryEA(m, v(u(P+8)), 0, 8)))
	if base.F64_lt(gA, dc) == 0 {
		P = P + -24
		goto aX
	}
	co = 8
	cp = c + 64
	cq = e + co
	fq = *J(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 8))) = fq
	fr = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+56)) = fr
	cr = P + co
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8)))
	*J(p.Add(a, u(cq))) = fs
	aT = P + 0
	ft = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	*J(p.Add(a, u(e))) = ft
	fu = *J(p.Add(a, u(cp)))
	*J(p.Add(a, u(cr))) = fu
	fv = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(aT))) = fv
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	cs = P + 16
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = d5
	*I(p.Add(a, u(cs))) = d4
	if aC != 0 {
		goto aY
	}
	ct = 1
aZ:
	aU = aT
	aV = ct
aW:
	aW = e + 24
	if u(aU) <= u(aW) {
		A = aA
		n = aW
		aD = aV
		goto v
	}
	cu = aU
	aj = aA
	cv = aW
	aX = aV
a0:
	dd = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	S = cv + -24
a1:
	T = S + 24
	gB = *D(p.Add(a, base.MemoryEA(m, v(u(S+32)), 0, 8)))
	if base.F64_lt(gB, dd) != 0 {
		S = T
		goto a1
	}
	ak = cu
a2:
	U = ak + -24
	gC = *D(p.Add(a, base.MemoryEA(m, v(u(ak+-16)), 0, 8)))
	if base.F64_lt(gC, dd) == 0 {
		ak = U
		goto a2
	}
	if u(T) < u(U) {
		goto a3
	}
	A = aj
	n = T
	aD = aX
	goto v
j:
	cl = 24
	q = q + cl
	aR = aR + cl
	goto V
X:
	if w == q {
		goto j
	}
	ch = 8
	ci = c + 64
	cj = q + ch
	fk = *J(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = fk
	fl = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = fl
	ck = w + ch
	fm = *J(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8)))
	*J(p.Add(a, u(cj))) = fm
	fn = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(q))) = fn
	fo = *J(p.Add(a, u(ci)))
	*J(p.Add(a, u(ck))) = fo
	fp = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(w))) = fp
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	*I(p.Add(a, v(u(q))+16)) = dW
	*I(p.Add(a, v(u(w))+16)) = dV
	goto j
Y:
	cf = cd
	goto Z
aa:
	cg = g
	goto ab
h:
	aC = aB
	goto x
aV:
	if base.F64_lt(db, a4) != 0 {
		Fn40656(m, ah, ai)
		a = m.M
		aC = 1
		goto x
	}
	Fn40656(m, ah, O)
	a = m.M
	cn = 1
	d2 = *I(p.Add(a, u(ai)))
	gy = *D(p.Add(a, base.MemoryEA(m, v(u(d2)), 8, 8)))
	d3 = *I(p.Add(a, u(O)))
	gz = *D(p.Add(a, base.MemoryEA(m, v(u(d3)), 8, 8)))
	if base.F64_lt(gy, gz) == 0 {
		aB = cn
		goto h
	}
	Fn40656(m, O, ai)
	a = m.M
	aB = cn
	goto h
aY:
	ct = 2
	goto aZ
a3:
	cw = c + 64
	cx = S + 32
	fw = *J(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 8))) = fw
	fx = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = fx
	cy = ak + -16
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8)))
	*J(p.Add(a, u(cx))) = fy
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, u(T))) = fz
	fA = *J(p.Add(a, u(cw)))
	*J(p.Add(a, u(cy))) = fA
	fB = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(U))) = fB
	cz = S + 40
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	cA = ak + -8
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	*I(p.Add(a, u(cz))) = d7
	*I(p.Add(a, u(cA))) = d6
	if T == aj {
		goto a4
	}
	cB = aj
a5:
	cu = U
	aj = cB
	cv = S + 48
	aX = aX + 1
	goto a0
a4:
	cB = U
	goto a5
g:
	goto w
aU:
	if base.F64_lt(de, a6) != 0 {
		Fn40656(m, al, am)
		a = m.M
		goto w
	}
	Fn40656(m, al, Q)
	a = m.M
	ed = *I(p.Add(a, u(am)))
	gG = *D(p.Add(a, base.MemoryEA(m, v(u(ed)), 8, 8)))
	ee = *I(p.Add(a, u(Q)))
	gH = *D(p.Add(a, base.MemoryEA(m, v(u(ee)), 8, 8)))
	if base.F64_lt(gG, gH) == 0 {
		goto g
	}
	Fn40656(m, Q, am)
	a = m.M
	goto g
aP:
	z = z + 24
	goto aO
aT:
	if u(W) <= u(h) {
		e = W
		goto R
	}
	goto b
aG:
	aq = e + 32
a6:
	if aq+-8 == n {
		goto b
	}
	gQ = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	gR = *D(p.Add(a, base.MemoryEA(m, v(u(aq+-24)), 0, 8)))
	if base.F64_lt(gQ, gR) == 0 {
		aq = aq + 24
		goto a6
	}
	goto u
aI:
	cR = e
	goto aJ
aK:
	cS = n
	goto aL
}
func Fn52421(m *base.Module, l0 int32) int32 {
	var bq u
	a := m.M
	var fs, c, w, ft, fu, aA, fv, fw, aB, fx, fy, cX, fz, br, cY, bs i
	var cZ, fA, fB, X, Y, bt, aC, fC, bu, c0, c1, bv, fD, fE, fF, aD i
	var fG, c2, fH, Z, fI, aE, fJ, fK, aF, bw, fL, fM, c3, bx, fN, fO i
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aG, fZ, f0, by, c4, bz i
	var f1, f2, f3, aH, f4, c5, f5, aa, f6, c6, f7, f8, f9, ga, gb, gc i
	var aI, gd, c7, ge, gf, gg, gh, gi, aJ, gj, c8, c9, gk, gl, gm, gn i
	var gp, gq, gr, da, gs, bA, bB, bC, db, gt, dc, gu, ab, gv, bD, aK i
	var gw, dd, aL, de, bE, gx, ac, df, dg, gy, gz, dh, ad, ae, bF, aM i
	var gA, bG, di, dj, aN, gB, gC, gD, gE, gF, gG, gH, gI, aO, gJ, aP i
	var gK, dk, gL, gM, aQ, af, ag, dl, dm, gN, dn, gO, gP, do, dp, gQ i
	var gR, gS, gT, gU, dq, dr, aR, aS, bH, bI, gV, gW, bJ, ds, dt, bK i
	var gX, gY, du, bL, bM, gZ, aT, dv, g0, g1, aU, g2, bN, dw, g3, bO i
	var ah, g4, dx, g5, g6, dy, aV, aW, bP, bQ, dz, g7, bR, dA, bS, dB i
	var dC, g8, g9, ha, hb, hc, hd, he, hf, aX, hg, bT, dD, hh, ai, bU i
	var hi, dE, hj, hk, bV, bW, bX, bY, dF, aj, hl, dG, hm, dH, bZ, hn i
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, dI, A, hz, hA, hB i
	var dJ, hC, dK, dL, dM, aY, hD, dN, ak, dO, hE, hF, d, dP, L, aZ i
	var N, hG, a0, hH, dQ, O, dR, b0, b1, b2, hI, dS, dT, hJ, dU, hK i
	var P, dV, hL, b3, a1, Q, al, hM, dW, hN, b4, dX, am, hO, dY, hP i
	var dZ, E, a2, d0, hQ, hR, b5, d1, d2, b6, d3, b7, b8, hS, d4, hT i
	var hU, hV, b9, d5, d6, ca, d7, an, d8, hW, cb, cc, d9, g, ao, ap i
	var ea, eb, hX, aq, cd, hY, a3, hZ, ec, ce, h0, ed, cf, F, l, ee i
	var e, G, h1, ef, R, cg, a4, h2, eg, eh, h3, ch, f, q, h4, ci i
	var h5, h6, a5, h7, h8, cj, h9, ei, ia, ej, ck, a6, ib, ek, cl, x i
	var ic, el, T, cm, a7, id, ie, em, cn, a8, ig, en, eo, ih, co, h i
	var ar, ii, r, ij, ik, a9, il, im, in, io, ep, cp, ba, ip, eq, cq i
	var er, iq, es, ir, is, et, cr, y, it, eu, U, cs, bb, iu, as, ev i
	var iv, iw, ix, iy, iz, iA, ew, iB, iC, iD, iE, iF, iG, ex, iH, iI i
	var iJ, iK, iL, ey, iM, iN, iO, ct, ez, eA, iP, iQ, iR, iS, iT, iU i
	var iV, iW, iX, at, iY, iZ, i0, i1, i2, i3, i4, i5, cu, i6, i7, bc i
	var i8, i9, bd, ja, H, jb, jc, be, jd, je, eB, jf, jg, jh, ji, eC i
	var jj, jk, eD, jl, bf, jm, cv, jn, jo, cw, eE, cx, eF, eG, eH, s i
	var eI, eJ, eK, cy, cz, C, jp, jq, eL, jr, eM, js, jt, cA, ju, jv i
	var bg, eN, jw, jx, jy, jz, eO, eP, cB, eQ, eR, jA, eS, jB, jC, jD i
	var bh, jE, jF, au, jG, jH, jI, av, jJ, cC, eT, cD, jK, eU, jL, jM i
	var jN, jO, jP, bi, jQ, eV, jR, aw, jS, jT, n, eW, cE, eX, eY, jU i
	var jV, bj, eZ, e0, e1, cF, cG, e2, e3, cH, jW, e4, e5, cI, cJ, jX i
	var t, jY, bk, jZ, j0, bl, j1, o, e6, cK, e7, e8, j2, j3, bm, e9 i
	var fa, fb, cL, cM, fc, fd, cN, j4, fe, ff, cO, cP, j5, j6, j7, cQ i
	var fg, cR, j8, D, j9, ka, bn, kb, cS, fh, fi, z, fj, fk, fl, cT i
	var cU, kc, fm, kd, ke, fn, W, kf, K, kg, kh, bo, ki, kj, ax, kk i
	var fo, kl, fp, km, kn, ko, cV, kp, ay, kq, fq, az, bp, kr, ks, kt j
	var ku, kv, kw, cW, fr, kx, ky, kz, kA, kB, kC, kD j
	_, _, _, _, _, _, _, _, _ = fC, gg, gm, gx, gA, iS, iW, i0, i6
	fs = m.G0
	c = fs - 160
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = 0
	w = c + 88
	*I(p.Add(a, v(u(c))+84)) = w
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	fu = *I(p.Add(a, u(l0)))
	aA = fu
aa:
	if aA != ft {
		goto ab
	}
	fv = *I(p.Add(a, v(u(l0))+4))
	fw = *I(p.Add(a, u(l0)))
	aB = fw
ac:
	if aB != fv {
		goto ad
	}
	*I(p.Add(a, v(u(c))+80)) = 0
	fo = 0
	*J(p.Add(a, v(u(c))+72)) = fo
	*I(p.Add(a, v(u(c))+60)) = c + 64
	*J(p.Add(a, v(u(c))+64)) = fo
	fx = *I(p.Add(a, v(u(l0))+4))
	fy = *I(p.Add(a, u(l0)))
	aE = fy
ae:
	if aE != fx {
		goto af
	}
	fp = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fp
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = fp
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = 1065353216
	fJ = *I(p.Add(a, v(u(c))+76))
	fK = *I(p.Add(a, v(u(c))+72))
	aF = fK
ag:
	if aF == fJ {
		goto ah
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 24, 4)))
	fM = i(*S(p.Add(a, base.MemoryEA(m, v(u(bw)), 35, 1))))
	if fM < 0 {
		goto ai
	}
	c3 = bw + 24
aj:
	bx = Fn9646(m, c+148, c3)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto b
	}
	fO = Fn52424(m, bx, c+128, c+96)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto ak
	}
	i3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))))
	if -1 < i3 {
		goto al
	}
	i4 = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	i5 = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, i4, i5&2147483647)
	a = m.M
al:
	if fO == 0 {
		aF = aF + 4
		goto ag
	}
am:
	cu = 1
o:
	i6 = Fn52428(m, c+96)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		t = c
		goto c
	}
	bc = *I(p.Add(a, v(u(c))+64))
	if bc == 0 {
		goto an
	}
	i8 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	Fn52429(m, i8)
	a = m.M
	i9 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	Fn52429(m, i9)
	a = m.M
	Fn9018(m, bc, 20)
	a = m.M
an:
	bd = *I(p.Add(a, v(u(c))+72))
	if bd == 0 {
		goto ao
	}
	*I(p.Add(a, v(u(c))+76)) = bd
	ja = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, bd, ja-bd)
	a = m.M
ao:
	H = *I(p.Add(a, v(u(c))+88))
	if H == 0 {
		goto ap
	}
	jb = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn52430(m, jb)
	a = m.M
	jc = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	Fn52430(m, jc)
	a = m.M
	be = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	if be == 0 {
		goto aq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 4))) = be
	jd = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	Fn9018(m, be, jd-be)
	a = m.M
aq:
	Fn9018(m, H, 32)
	a = m.M
ap:
	m.G0 = c + 160
	return cu & 1
p:
	if ax == 0 {
		goto ar
	}
	*I(p.Add(a, v(u(c))+100)) = ax
	kk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	Fn9018(m, ax, kk-ax)
	a = m.M
ar:
	aA = aA + 4
	goto aa
as:
	kj = *I(p.Add(a, v(u(c))+96))
	ax = kj
	goto p
d:
	kf = i(m.ExcTag)
	kD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = W
	K = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 88, 4)))
	if K == 0 {
		goto at
	}
	kg = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn52430(m, kg)
	a = m.M
	kh = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Fn52430(m, kh)
	a = m.M
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	if bo == 0 {
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4))) = bo
	ki = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	Fn9018(m, bo, ki-bo)
	a = m.M
au:
	Fn9018(m, K, 32)
	a = m.M
at:
	{
		m.ExcTag = u(kf)
		m.ExcVals[0] = v(kD)
		m.ExcPending = 1
	}
	return 0
ab:
	j6 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	Fn52502(m, c+96, j6)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		W = c
		goto d
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if cQ == fg {
		ax = cQ
		goto p
	}
	cR = cQ
av:
	j8 = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	D = Fn9012(m, 32)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto aw
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(j8)), 4, 4)))
	fh = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 28, 4))) = fh
	*J(p.Add(a, v(u(D))+20)) = 0
	*I(p.Add(a, v(u(D))+16)) = cS
	fi = *I(p.Add(a, v(u(c))+88))
	if fi == fh {
		cT = w
		cU = w
		goto q
	}
	z = fi
r:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	if u(fj) <= u(cS) {
		goto ax
	}
	fk = *I(p.Add(a, u(z)))
	if fk != 0 {
		z = fk
		goto r
	}
	cT = z
	cU = z
q:
	*J(p.Add(a, u(D))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4))) = D
	*I(p.Add(a, v(u(D))+8)) = cT
	kc = *I(p.Add(a, v(u(c))+84))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(kc)), 0, 4)))
	if fm == 0 {
		goto ay
	}
	*I(p.Add(a, v(u(c))+84)) = fm
ay:
	kd = *I(p.Add(a, v(u(c))+88))
	Fn13373(m, kd, D)
	a = m.M
	ke = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = ke + 1
az:
	fn = cR + 4
	if fn == fg {
		goto as
	}
	cR = fn
	goto av
ad:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = cX
	Fn52507(m, c+96, cX)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		W = c
		goto d
	}
	br = *I(p.Add(a, v(u(c))+96))
	cY = *I(p.Add(a, v(u(c))+100))
	if br == cY {
		Z = br
		goto aA
	}
	bs = br
aB:
	cZ = *I(p.Add(a, v(u(c))+88))
	if cZ == 0 {
		goto i
	}
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(fA)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(fB)), 0, 4)))
	Y = cZ
	bt = w
aC:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	fC = base.B2i32(u(aC) < u(X))
	if u(aC) < u(X) {
		goto aD
	}
	bu = Y
aE:
	if u(aC) < u(X) {
		goto aF
	}
	c0 = 0
aG:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(Y+c0)), 0, 4)))
	if c1 != 0 {
		Y = c1
		bt = bu
		goto aC
	}
	if bu == w {
		goto i
	}
	if u(aC) < u(X) {
		goto aH
	}
	bv = Y
aI:
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 16, 4)))
	if u(X) < u(fD) {
		goto i
	}
	Fn52423(m, bv+20, c+148)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto aJ
	}
i:
	c2 = bs + 4
	if c2 != cY {
		bs = c2
		goto aB
	}
	fH = *I(p.Add(a, v(u(c))+96))
	Z = fH
aA:
	if Z == 0 {
		goto aK
	}
	*I(p.Add(a, v(u(c))+100)) = Z
	fI = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, Z, fI-Z)
	a = m.M
aK:
	aB = aB + 4
	goto ac
aD:
	bu = bt
	goto aE
aF:
	c0 = 4
	goto aG
aH:
	bv = bt
	goto aI
aJ:
	fF = i(m.ExcTag)
	kl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if aD == 0 {
		goto aL
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = aD
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	Fn9018(m, aD, fG-aD)
	a = m.M
aL:
	{
		m.ExcTag = u(fF)
		m.ExcVals[0] = v(kl)
		m.ExcPending = 1
	}
	W = c
	goto d
s:
	o = c + 96
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = 0
	e6 = *I(p.Add(a, v(u(o))+8))
	cK = *I(p.Add(a, v(u(o))+4))
	e7 = (e6 - cK) >> 2
	if u(e7) < 3 {
		cL = e6
		cM = cK
		fc = e7
		goto aM
	}
	e8 = cK
aN:
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 0, 4)))
	Fn9018(m, j2, 4096)
	a = m.M
	j3 = *I(p.Add(a, v(u(o))+4))
	bm = j3 + 4
	*I(p.Add(a, v(u(o))+4)) = bm
	e9 = *I(p.Add(a, v(u(o))+8))
	fa = 2
	fb = (e9 - bm) >> (uint(fa) % 32)
	if u(fa) < u(fb) {
		e8 = bm
		goto aN
	}
	cL = e9
	cM = bm
	fc = fb
aM:
	switch fc + -1 {
	case 0:
		fd = 256
		goto t
	case 1:
		goto aO
	default:
	}
aP:
	if cM == cL {
		goto u
	}
	cN = cM
aQ:
	j4 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	Fn9018(m, j4, 4096)
	a = m.M
	fe = cN + 4
	if fe != cL {
		cN = fe
		goto aQ
	}
	ff = *I(p.Add(a, v(u(o))+4))
	cO = *I(p.Add(a, v(u(o))+8))
	if ff == cO {
		goto u
	}
	*I(p.Add(a, v(u(o))+8)) = cO + (ff-cO+3)&-4
u:
	cP = *I(p.Add(a, u(o)))
	if cP == 0 {
		goto aR
	}
	j5 = *I(p.Add(a, v(u(o))+12))
	Fn9018(m, cP, j5-cP)
	a = m.M
aR:
	aE = aE + 4
	goto ae
c:
	jY = i(m.ExcTag)
	kB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 4)))
	if bk == 0 {
		goto aS
	}
	jZ = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	Fn52429(m, jZ)
	a = m.M
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
	Fn52429(m, j0)
	a = m.M
	Fn9018(m, bk, 20)
	a = m.M
aS:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if bl == 0 {
		goto aT
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 76, 4))) = bl
	j1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 4)))
	Fn9018(m, bl, j1-bl)
	a = m.M
aT:
	{
		m.ExcTag = u(jY)
		m.ExcVals[0] = v(kB)
		m.ExcPending = 1
	}
	W = t
	goto d
af:
	je = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = je
	cW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = cW
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = cW
	*J(p.Add(a, v(u(c))+96)) = cW
	eB = c + 124
	Fn52431(m, c+148, c+60, eB, eB)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto e
	}
	jg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))))
	if jg != 1 {
		goto s
	}
	jh = 1
	*B(p.Add(a, v(u(c))+148)) = b(jh)
	Fn52432(m, c+96, c+148, c+124)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto e
	}
f:
	eC = *I(p.Add(a, v(u(c))+116))
	if eC == 0 {
		goto s
	}
	jj = *I(p.Add(a, v(u(c))+100))
	jk = *I(p.Add(a, v(u(c))+112))
	eD = eC + jk + -1
	jl = *I(p.Add(a, base.MemoryEA(m, v(u(jj+i(u(eD)>>7)&33554428)), 0, 4)))
	bf = jl + eD&511<<3
	jm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	if jm != 1 {
		goto aU
	}
	cv = 0
	*B(p.Add(a, u(bf))) = b(cv)
	*I(p.Add(a, v(u(c))+136)) = cv
	*J(p.Add(a, v(u(c))+128)) = 0
	jn = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	Fn52502(m, c+148, jn)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto aV
	}
	cw = *I(p.Add(a, v(u(c))+148))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	if cw == eE {
		av = cw
		goto v
	}
	cx = cw
aW:
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	eG = *I(p.Add(a, v(u(c))+88))
	if eG == 0 {
		cy = w
		cz = w
		goto w
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 4, 4)))
	s = eG
x:
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if u(eI) <= u(eH) {
		goto aX
	}
	eJ = *I(p.Add(a, u(s)))
	if eJ != 0 {
		s = eJ
		goto x
	}
	cy = s
	cz = s
w:
	C = Fn9012(m, 32)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto y
	}
	jq = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 4, 4)))
	fr = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = fr
	*I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4))) = C
	eL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4))) = eL
	*J(p.Add(a, v(u(C))+20)) = fr
	*I(p.Add(a, v(u(C))+16)) = jq
	*I(p.Add(a, v(u(C))+8)) = cy
	jr = *I(p.Add(a, v(u(c))+84))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(jr)), 0, 4)))
	if eM == eL {
		goto aY
	}
	*I(p.Add(a, v(u(c))+84)) = eM
aY:
	js = *I(p.Add(a, v(u(c))+88))
	Fn13373(m, js, C)
	a = m.M
	jt = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = jt + 1
	cA = C
aZ:
	ju = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 24, 4)))
	jv = *I(p.Add(a, v(u(cA))+20))
	bg = jv
a0:
	if bg != ju {
		goto a1
	}
	eN = cx + 4
	if eN == eE {
		goto a2
	}
	cx = eN
	goto aW
g:
	if da != 0 {
		cu = at
		goto o
	}
	iY = *I(p.Add(a, k[5]))
	iZ = *I(p.Add(a, base.MemoryEA(m, v(u(iY)), 44, 4)))
	i0 = m.T0[iZ].(func(*base.Module, i, i, i) i)(m, 18402880, 512737, 71)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a3
	}
	cu = at
	goto o
b:
	iV = i(m.ExcTag)
	kw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iW = Fn52428(m, c+96)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		t = c
		goto c
	}
	{
		m.ExcTag = u(iV)
		m.ExcVals[0] = v(kw)
		m.ExcPending = 1
	}
	t = c
	goto c
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 11144196
	fU = Fn52512(m, 280824, c+140)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto b
	}
	if fU == 0 {
		goto a4
	}
	*I(p.Add(a, v(u(c))+140)) = 0
z:
	c8 = 1
a5:
	c9 = *I(p.Add(a, v(u(c))+140))
	if c9 == 0 {
		goto a6
	}
	gk = *I(p.Add(a, v(u(c))+144))
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(gk)), 8, 4)))
	gm = m.T0[gl].(func(*base.Module, i) i)(m, c9)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a7
	}
a6:
	if c8 == 0 {
		goto am
	}
	gq = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(gq)), 28, 4)))
	da = m.T0[gr].(func(*base.Module, i, i, i) i)(m, 18402880, 503009, 104)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto b
	}
	bA = *I(p.Add(a, v(u(c))+72))
	bB = *I(p.Add(a, v(u(c))+76))
	if bA == bB {
		aQ = bA
		af = bB
		goto A
	}
	bC = bA
a8:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	Fn52502(m, c+148, db)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	gu = *I(p.Add(a, v(u(c))+148))
	ab = gu
a9:
	bq++
	if bq&4095 == 0 {
		base.SpinRelax()
	}
	gv = base.B2i32(ab == dc)
	if ab == dc {
		goto ba
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	gw = 0
	cV = -1
	dd = *I(p.Add(a, base.MemoryEA(m, 0, 18402932, 4)))
	if dd == gw {
		ay = cV
		goto j
	}
	aL = dd
	de = 18402932
bb:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	gx = base.B2i32(u(bE) < u(aK))
	if u(bE) < u(aK) {
		goto bc
	}
	ac = aL
bd:
	if u(bE) < u(aK) {
		goto be
	}
	df = 0
bf:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(aL+df)), 0, 4)))
	if dg != 0 {
		aL = dg
		de = ac
		goto bb
	}
	if ac == 18402932 {
		ay = cV
		goto j
	}
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	if u(aK) < u(gy) {
		ay = cV
		goto j
	}
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	kp = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, gz, i(8), 8)))))
	ay = kp
j:
	if ay == 0 {
		goto B
	}
	dh = *I(p.Add(a, v(u(c))+88))
	if dh == 0 {
		goto k
	}
	ad = *I(p.Add(a, v(u(bD))+4))
	ae = dh
	bF = w
bg:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	gA = base.B2i32(u(aM) < u(ad))
	if u(aM) < u(ad) {
		goto bh
	}
	bG = ae
bi:
	if u(aM) < u(ad) {
		goto bj
	}
	di = 0
bk:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(ae+di)), 0, 4)))
	if dj != 0 {
		ae = dj
		bF = bG
		goto bg
	}
	if bG == w {
		goto k
	}
	if u(aM) < u(ad) {
		goto bl
	}
	aN = ae
bm:
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	if u(ad) < u(gB) {
		goto k
	}
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 24, 4)))
	gD = *I(p.Add(a, v(u(aN))+20))
	if ay == base.I64_extend_i32_u((gC-gD)>>2) {
		goto B
	}
k:
	gE = *I(p.Add(a, u(bD)))
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 20, 4)))
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(gF)), 0, 4)))
	*I(p.Add(a, v(u(c))+52)) = gG
	*I(p.Add(a, v(u(c))+48)) = gE
	Fn52425(m, 3540, 0, c+48)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto bn
	}
ba:
	aP = *I(p.Add(a, v(u(c))+148))
	if aP == 0 {
		goto bo
	}
	*I(p.Add(a, v(u(c))+152)) = aP
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	Fn9018(m, aP, gK-aP)
	a = m.M
bo:
	if gv == 0 {
		goto bp
	}
	dk = bC + 4
	if dk == bB {
		goto bq
	}
	bC = dk
	goto a8
ai:
	c3 = fL
	goto aj
ak:
	fQ = i(m.ExcTag)
	km = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))))
	if -1 < fR {
		goto br
	}
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	fT = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, fS, fT&2147483647)
	a = m.M
br:
	{
		m.ExcTag = u(fQ)
		m.ExcVals[0] = v(km)
		m.ExcPending = 1
	}
	goto b
a4:
	fW = *I(p.Add(a, v(u(c))+140))
	if fW == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = 0
	*J(p.Add(a, v(u(c))+148)) = 0
	fX = *I(p.Add(a, v(u(c))+76))
	fY = *I(p.Add(a, v(u(c))+72))
	aG = fY
bs:
	if aG == fX {
		goto bt
	}
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	Fn52502(m, c+128, fZ)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto l
	}
	by = *I(p.Add(a, v(u(c))+128))
	c4 = *I(p.Add(a, v(u(c))+132))
	if by == c4 {
		aa = by
		goto bu
	}
	bz = by
bv:
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	Fn24838(m, c+148, f1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto bw
	}
	c5 = bz + 4
	if c5 != c4 {
		bz = c5
		goto bv
	}
	f5 = *I(p.Add(a, v(u(c))+128))
	aa = f5
bu:
	if aa == 0 {
		goto bx
	}
	*I(p.Add(a, v(u(c))+132)) = aa
	f6 = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, aa, f6-aa)
	a = m.M
bx:
	aG = aG + 4
	goto bs
by:
	aJ = *I(p.Add(a, v(u(c))+148))
	if aJ == 0 {
		goto bz
	}
	*I(p.Add(a, v(u(c))+152)) = aJ
	gj = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, aJ, gj-aJ)
	a = m.M
bz:
	if ga != 0 {
		c8 = 0
		goto a5
	}
	goto z
l:
	gc = i(m.ExcTag)
	ko = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	if aI == 0 {
		goto bA
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = aI
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	Fn9018(m, aI, gd-aI)
	a = m.M
bA:
	c7 = *I(p.Add(a, v(u(c))+140))
	if c7 == 0 {
		goto bB
	}
	ge = *I(p.Add(a, v(u(c))+144))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(ge)), 8, 4)))
	gg = m.T0[gf].(func(*base.Module, i) i)(m, c7)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto bC
	}
bB:
	{
		m.ExcTag = u(gc)
		m.ExcVals[0] = v(ko)
		m.ExcPending = 1
	}
	goto b
bt:
	c6 = *I(p.Add(a, v(u(c))+148))
	f7 = *I(p.Add(a, v(u(c))+152))
	f8 = *I(p.Add(a, v(u(c))+140))
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(f8)), 0, 4)))
	ga = m.T0[f9].(func(*base.Module, i, i) i)(m, c6, (f7-c6)>>2)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto l
	}
	goto by
bw:
	f3 = i(m.ExcTag)
	kn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	if aH == 0 {
		goto bD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = aH
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	Fn9018(m, aH, f4-aH)
	a = m.M
bD:
	{
		m.ExcTag = u(f3)
		m.ExcVals[0] = v(kn)
		m.ExcPending = 1
	}
	goto l
bC:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	at = eA | dy
	goto g
a:
	iP = i(m.ExcTag)
	kv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if da != 0 {
		goto bF
	}
	iQ = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	iR = *I(p.Add(a, base.MemoryEA(m, v(u(iQ)), 44, 4)))
	iS = m.T0[iR].(func(*base.Module, i, i, i) i)(m, 18402880, 512737, 71)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto bG
	}
bF:
	{
		m.ExcTag = u(iP)
		m.ExcVals[0] = v(kv)
		m.ExcPending = 1
	}
	goto b
A:
	if aQ == af {
		aR = aQ
		aS = af
		goto bH
	}
	ag = aQ
	dl = 0
C:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 20, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(gN)), 20, 4)))
	if dn == 0 {
		goto bI
	}
	gO = m.T0[dn].(func(*base.Module) i)(m)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO != 0 {
		goto bJ
	}
bI:
	do = ag + 4
	if do != af {
		ag = do
		goto C
	}
	dp = 1
	if dl&dp != 0 {
		at = dp
		goto g
	}
	gQ = *I(p.Add(a, v(u(c))+76))
	gR = *I(p.Add(a, v(u(c))+72))
	aR = gR
	aS = gQ
bH:
	if aR != aS {
		goto bK
	}
	dy = 0
	aV = aR
	aW = aS
bL:
	if aV == aW {
		bV = aV
		bW = 0
		bX = aW
		goto bM
	}
	bP = aV
	bQ = 0
bN:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	Fn52502(m, c+148, dz)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	if bR == dA {
		ai = bR
		bU = bQ
		goto bO
	}
	bS = bR
	dB = bQ
bP:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4)))
	g9 = Fn52545(m, g8)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto D
	}
	if g9 == 0 {
		bT = dB
		goto bQ
	}
	hb = *I(p.Add(a, u(dC)))
	hc = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 20, 4)))
	hd = *I(p.Add(a, base.MemoryEA(m, v(u(hc)), 0, 4)))
	*I(p.Add(a, v(u(c))+20)) = hd
	*I(p.Add(a, v(u(c))+16)) = hb
	Fn52425(m, 3540, 0, c+16)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto D
	}
	bT = 1
bQ:
	dD = bS + 4
	if dD != dA {
		bS = dD
		dB = bT
		goto bP
	}
	hh = *I(p.Add(a, v(u(c))+148))
	ai = hh
	bU = bT
bO:
	if ai == 0 {
		goto bR
	}
	*I(p.Add(a, v(u(c))+152)) = ai
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	Fn9018(m, ai, hi-ai)
	a = m.M
bR:
	dE = bP + 4
	if dE != aW {
		bP = dE
		bQ = bU
		goto bN
	}
	hj = *I(p.Add(a, v(u(c))+76))
	hk = *I(p.Add(a, v(u(c))+72))
	bV = hk
	bW = bU
	bX = hj
bM:
	if bV == bX {
		eA = bW
		goto bS
	}
	bY = bV
	dF = 0
bT:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	dG = aj + 24
	hm = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 35, 1))))
	if hm < 0 {
		goto bU
	}
	dH = dG
bV:
	bZ = Fn9646(m, c+148, dH)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = Fn52424(m, bZ, c+128, c+96)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto bW
	}
	hu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))))
	if -1 < hu {
		goto bX
	}
	hv = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	hw = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, hv, hw&2147483647)
	a = m.M
bX:
	if ho != 0 {
		ct = 1
		goto bY
	}
	hx = *I(p.Add(a, v(u(aj))+24))
	hy = i(*S(p.Add(a, v(u(aj))+35)))
	if hy < 0 {
		goto bZ
	}
	dI = dG
b0:
	A = Fn9646(m, c+148, dI)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	hA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	hB = i(*S(p.Add(a, v(u(c))+159)))
	if hB < 0 {
		goto b1
	}
	dJ = A
b2:
	*I(p.Add(a, v(u(c))+140)) = dJ
	hC = 0
	dK = *I(p.Add(a, base.MemoryEA(m, 0, 18402792, 4)))
	if dK == hC {
		goto E
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 4)))
	dM = 18402792
	aY = dK
b3:
	hD = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 4)))
	dN = Fn9471(m, hD, dL)
	a = m.M
	if dN < 0 {
		goto b4
	}
	ak = aY
b5:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(aY+i(u(dN)>>29)&4)), 0, 4)))
	if dO != 0 {
		dM = ak
		aY = dO
		goto b3
	}
	if ak == 18402792 {
		goto E
	}
	hE = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	hF = Fn9471(m, dL, hE)
	a = m.M
	if -1 < hF {
		d = ak
		goto b6
	}
E:
	d = 18402792
b6:
	dP = 18402800
b7:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 4)))
	if L == 0 {
		goto F
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if aZ == N {
		O = aZ
		goto G
	}
	hG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	a0 = aZ
b8:
	hH = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if hH == hG {
		O = a0
		goto G
	}
	dQ = a0 + 4
	if dQ != N {
		a0 = dQ
		goto b8
	}
	O = N
G:
	if O == N {
		dP = L
		goto b7
	}
	dR = 4
	b0 = L + dR
	b1 = O + dR
	b2 = N - b1
	if N == b1 {
		dS = aZ
		goto b9
	}
	if b2 == 0 {
		goto ca
	}
	base.MemoryCopy(m, O, b1, b2)
ca:
	hI = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	dS = hI
b9:
	dT = O + b2
	*I(p.Add(a, v(u(L))+8)) = dT
	if dT != dS {
		goto F
	}
	hJ = 18402800
	dU = 0
	hK = m.G0
	P = hK - 16
	m.G0 = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = dU
	dV = *I(p.Add(a, base.MemoryEA(m, 18402800, 0, 4)))
	if dV == dU {
		goto H
	}
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	b3 = *I(p.Add(a, u(b0)))
	a1 = hL - b3
	Q = hJ
	al = dV
cb:
	hM = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	dW = *I(p.Add(a, v(u(al))+4))
	if hM-dW != a1 {
		goto I
	}
	hN = Fn9463(m, dW, b3, a1)
	a = m.M
	if hN != 0 {
		goto I
	}
	b4 = 0
	dX = *I(p.Add(a, u(al)))
	if dX == b4 {
		E = b4
		goto J
	}
	am = dX
cc:
	hO = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	dY = *I(p.Add(a, v(u(am))+4))
	if hO-dY != a1 {
		goto K
	}
	hP = Fn9463(m, dY, b3, a1)
	a = m.M
	if hP != 0 {
		goto K
	}
	dZ = *I(p.Add(a, u(am)))
	if dZ != 0 {
		am = dZ
		goto cc
	}
	E = b4
J:
	if Q == E {
		goto L
	}
	a2 = Q
cd:
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if d0 != E {
		a2 = d0
		goto cd
	}
	if Q == a2 {
		goto L
	}
	hQ = *I(p.Add(a, v(u(P))+12))
	*I(p.Add(a, u(a2))) = hQ
	hR = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, v(u(P))+12)) = hR
	*I(p.Add(a, u(Q))) = E
L:
	if E == 0 {
		goto H
	}
	b5 = E
ce:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	if d1 != 0 {
		Q = b5
		al = d1
		goto cb
	}
H:
	Fn52434(m, P+12)
	a = m.M
	m.G0 = P + 16
F:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if d2 == 0 {
		goto cf
	}
	b6 = d2
cg:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	if d3 != 0 {
		b6 = d3
		goto cg
	}
	d4 = b6
ch:
	hT = *I(p.Add(a, k[6]))
	if hT != d {
		goto ci
	}
	*I(p.Add(a, k[6])) = d4
ci:
	hU = 0
	hV = *I(p.Add(a, base.MemoryEA(m, 0, 18402796, 4)))
	*I(p.Add(a, k[7])) = hV + -1
	b9 = *I(p.Add(a, k[8]))
	d5 = *I(p.Add(a, u(d)))
	if d5 == hU {
		an = d
		goto cj
	}
	d6 = *I(p.Add(a, v(u(d))+4))
	if d6 == 0 {
		cb = d
		cc = d5
		goto M
	}
	ca = d6
ck:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	if d7 != 0 {
		ca = d7
		goto ck
	}
	an = ca
cj:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if d8 != 0 {
		cb = an
		cc = d8
		goto M
	}
	hW = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	g = an
	ao = 0
	ap = hW
	ea = 1
cl:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if g != eb {
		goto cm
	}
	*I(p.Add(a, u(ap))) = ao
	if g != b9 {
		goto cn
	}
	aq = ao
	cd = 0
N:
	hY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	if g == d {
		cf = aq
		goto co
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(g))+8)) = a3
	hZ = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if d != hZ {
		goto cp
	}
	*I(p.Add(a, u(a3))) = g
cq:
	ec = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ec)), 8, 4))) = g
	*I(p.Add(a, u(g))) = ec
	ce = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(g))+4)) = ce
	if ce == 0 {
		goto cr
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ce)), 8, 4))) = g
cr:
	h0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	*B(p.Add(a, v(u(g))+12)) = b(h0)
	if aq == d {
		goto cs
	}
	ed = aq
ct:
	cf = ed
co:
	if cf == 0 {
		goto m
	}
	if hY&1 == 0 {
		goto m
	}
	if ea == 0 {
		goto cu
	}
	F = cf
	l = cd
cv:
	ee = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	e = *I(p.Add(a, v(u(l))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l == G {
		goto cw
	}
	if ee&1 != 0 {
		ch = F
		f = l
		goto cx
	}
	h1 = 1
	*B(p.Add(a, v(u(l))+12)) = b(h1)
	ef = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(ef)
	R = *I(p.Add(a, v(u(e))+4))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, v(u(e))+4)) = cg
	if cg == ef {
		goto cy
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cg)), 8, 4))) = e
cy:
	a4 = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4))) = a4
	h2 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	if e != h2 {
		goto cz
	}
	*I(p.Add(a, u(a4))) = R
cA:
	*I(p.Add(a, u(R))) = e
	*I(p.Add(a, v(u(e))+8)) = R
	eg = *I(p.Add(a, u(l)))
	if F == eg {
		goto cB
	}
	eh = F
cC:
	h3 = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 4, 4)))
	ch = eh
	f = h3
cx:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q == 0 {
		goto cD
	}
	h4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	if h4 != 1 {
		goto cE
	}
cD:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ci == 0 {
		goto cF
	}
	h5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 12, 1))))
	if h5 != 1 {
		ei = ci
		goto O
	}
cF:
	h6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(h6)
	a5 = *I(p.Add(a, v(u(f))+8))
	if a5 == ch {
		goto cG
	}
	h7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 12, 1))))
	if h7 != 0 {
		eq = ch
		cq = a5
		goto P
	}
cG:
	h8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 12, 1))) = b(h8)
h:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	ev = 0
	*I(p.Add(a, v(u(d))+20)) = ev
	if as == ev {
		goto cH
	}
	iv = i(*S(p.Add(a, base.MemoryEA(m, v(u(as)), 35, 1))))
	if -1 < iv {
		goto cI
	}
	iw = *I(p.Add(a, v(u(as))+24))
	ix = *I(p.Add(a, v(u(as))+32))
	Fn9018(m, iw, ix&2147483647)
	a = m.M
cI:
	iy = Fn52465(m, as)
	a = m.M
	Fn9018(m, iy, 36)
	a = m.M
cH:
	Fn9018(m, d, 24)
	a = m.M
	iz = *I(p.Add(a, u(A)))
	iA = i(*S(p.Add(a, v(u(c))+159)))
	if iA < 0 {
		goto cJ
	}
	ew = A
cK:
	iB = *I(p.Add(a, v(u(c))+128))
	iC = *I(p.Add(a, base.MemoryEA(m, v(u(iB)), 4, 4)))
	iD = m.T0[iC].(func(*base.Module, i) i)(m, ew)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto Q
	}
	if iD == 0 {
		ey = dF
		goto cL
	}
	iF = *I(p.Add(a, u(A)))
	iG = i(*S(p.Add(a, v(u(c))+159)))
	if iG < 0 {
		goto cM
	}
	ex = A
cN:
	*I(p.Add(a, u(c))) = ex
	Fn52425(m, 3541, 0, c)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto Q
	}
	ey = 1
cL:
	iM = i(*S(p.Add(a, v(u(c))+159)))
	if -1 < iM {
		goto cO
	}
	iN = *I(p.Add(a, u(A)))
	iO = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, iN, iO&2147483647)
	a = m.M
cO:
	ct = ey
bY:
	ez = bY + 4
	if ez != bX {
		bY = ez
		dF = ct
		goto bT
	}
	eA = ct | bW
bS:
	goto bE
bq:
	gL = *I(p.Add(a, v(u(c))+76))
	gM = *I(p.Add(a, v(u(c))+72))
	aQ = gM
	af = gL
	goto A
bp:
	at = 1
	goto g
B:
	ab = ab + 4
	goto a9
bn:
	gI = i(m.ExcTag)
	kq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	if aO == 0 {
		goto cP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = aO
	gJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	Fn9018(m, aO, gJ-aO)
	a = m.M
cP:
	{
		m.ExcTag = u(gI)
		m.ExcVals[0] = v(kq)
		m.ExcPending = 1
	}
	goto a
bc:
	ac = de
	goto bd
be:
	df = 4
	goto bf
bh:
	bG = bF
	goto bi
bj:
	di = 4
	goto bk
bl:
	aN = bF
	goto bm
bJ:
	gS = *I(p.Add(a, v(u(dm))+20))
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(gS)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = gT
	Fn52425(m, 3538, 0, c+32)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dq = 1
	dr = ag + 4
	if dr != af {
		ag = dr
		dl = dq
		goto C
	}
	at = dq
	goto g
bK:
	bH = 0
	bI = aR
cQ:
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	Fn52507(m, c+148, gV)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	if bJ == ds {
		bO = bH
		ah = bJ
		goto cR
	}
	dt = bH
	bK = bJ
cS:
	gX = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(gX)), 4, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(gY)), 0, 4)))
	bL = 1
	if du == 0 {
		aT = bL
		goto n
	}
	bM = Fn52536(m, du)
	a = m.M
	if bM == 0 {
		aT = bL
		goto n
	}
	fq = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bM, i(8), 8)))))
	if fq == 0 {
		aT = bL
		goto n
	}
	az = fq
cT:
	bq++
	if bq&16383 == 0 {
		base.SpinRelax()
	}
	bp = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, bM, i(8), 8))), base.Ui64(az), base.Ui64(az+-1)))
	gZ = base.B2i32(bp == az)
	if bp == az {
		goto cU
	}
	if bp != 0 {
		az = bp
		goto cT
	}
cU:
	aT = gZ ^ 1
n:
	if aT == 0 {
		bN = dt
		goto cV
	}
	dv = 0
	Fn52425(m, 3539, dv, dv)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto cW
	}
	bN = 1
cV:
	dw = bK + 4
	if dw != ds {
		dt = bN
		bK = dw
		goto cS
	}
	g3 = *I(p.Add(a, v(u(c))+148))
	bO = bN
	ah = g3
cR:
	if ah == 0 {
		goto cX
	}
	*I(p.Add(a, v(u(c))+152)) = ah
	g4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	Fn9018(m, ah, g4-ah)
	a = m.M
cX:
	dx = bI + 4
	if dx != aS {
		bH = bO
		bI = dx
		goto cQ
	}
	g5 = *I(p.Add(a, v(u(c))+76))
	g6 = *I(p.Add(a, v(u(c))+72))
	dy = bO
	aV = g6
	aW = g5
	goto bL
cW:
	g1 = i(m.ExcTag)
	kr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	if aU == 0 {
		goto cY
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = aU
	g2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	Fn9018(m, aU, g2-aU)
	a = m.M
cY:
	{
		m.ExcTag = u(g1)
		m.ExcVals[0] = v(kr)
		m.ExcPending = 1
	}
	goto a
D:
	hf = i(m.ExcTag)
	ks = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	if aX == 0 {
		goto cZ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = aX
	hg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	Fn9018(m, aX, hg-aX)
	a = m.M
cZ:
	{
		m.ExcTag = u(hf)
		m.ExcVals[0] = v(ks)
		m.ExcPending = 1
	}
	goto a
bU:
	dH = hl
	goto bV
bW:
	hq = i(m.ExcTag)
	kt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hr = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))))
	if -1 < hr {
		goto c0
	}
	hs = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	ht = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, hs, ht&2147483647)
	a = m.M
c0:
	{
		m.ExcTag = u(hq)
		m.ExcVals[0] = v(kt)
		m.ExcPending = 1
	}
	goto a
bZ:
	dI = hx
	goto b0
b1:
	dJ = hA
	goto b2
b4:
	ak = dM
	goto b5
Q:
	iI = i(m.ExcTag)
	ku = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))))
	if -1 < iJ {
		goto c1
	}
	iK = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	iL = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, iK, iL&2147483647)
	a = m.M
c1:
	{
		m.ExcTag = u(iI)
		m.ExcVals[0] = v(ku)
		m.ExcPending = 1
	}
	goto a
I:
	b5 = al
	goto ce
K:
	E = am
	goto J
cf:
	b7 = d
c2:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 8, 4)))
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	if b7 != hS {
		b7 = b8
		goto c2
	}
	d4 = b8
	goto ch
M:
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 4))) = d9
	g = cb
	ao = cc
	ap = d9
	ea = 0
	goto cl
cm:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = ao
	aq = b9
	cd = eb
	goto N
cn:
	hX = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	aq = b9
	cd = hX
	goto N
cp:
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4))) = g
	goto cq
cs:
	ed = g
	goto ct
R:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 8, 4)))
	it = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 12, 1))) = b(it)
	eu = 1
	*B(p.Add(a, v(u(y))+12)) = b(eu)
	U = *I(p.Add(a, u(y)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	*I(p.Add(a, u(y))) = cs
	*B(p.Add(a, base.MemoryEA(m, v(u(et)), 12, 1))) = b(eu)
	if cs == 0 {
		goto c3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cs)), 8, 4))) = y
c3:
	bb = *I(p.Add(a, v(u(y))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4))) = bb
	iu = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if y != iu {
		goto c4
	}
	*I(p.Add(a, u(bb))) = U
c5:
	*I(p.Add(a, v(u(y))+8)) = U
	*I(p.Add(a, v(u(U))+4)) = y
	goto h
S:
	et = ar
	cr = h
	goto R
m:
	goto h
cu:
	is = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 1))) = b(is)
	goto m
P:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 8, 4)))
	iq = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 0, 4)))
	if cq == iq {
		goto c6
	}
	es = 0
c7:
	ir = *I(p.Add(a, base.MemoryEA(m, v(u(er+es)), 0, 4)))
	F = eq
	l = ir
	goto cv
cw:
	if ee&1 != 0 {
		co = F
		h = l
		goto c8
	}
	ie = 1
	*B(p.Add(a, v(u(l))+12)) = b(ie)
	em = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(em)
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, u(e))) = cn
	if cn == em {
		goto c9
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cn)), 8, 4))) = e
c9:
	a8 = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4))) = a8
	ig = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	if e != ig {
		goto da
	}
	*I(p.Add(a, u(a8))) = G
db:
	*I(p.Add(a, v(u(G))+4)) = e
	*I(p.Add(a, v(u(e))+8)) = G
	en = *I(p.Add(a, v(u(l))+4))
	if F == en {
		goto dc
	}
	eo = F
dd:
	ih = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 4)))
	co = eo
	h = ih
c8:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ar == 0 {
		goto de
	}
	ii = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 1))))
	if ii != 1 {
		goto S
	}
de:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if r == 0 {
		goto df
	}
	ij = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	if ij != 1 {
		goto dg
	}
df:
	ik = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(ik)
	a9 = *I(p.Add(a, v(u(h))+8))
	il = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 12, 1))))
	if il != 1 {
		goto dh
	}
	if a9 != co {
		eq = co
		cq = a9
		goto P
	}
dh:
	im = 1
	*B(p.Add(a, v(u(a9))+12)) = b(im)
	goto h
cz:
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4))) = R
	goto cA
cB:
	eh = l
	goto cC
T:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 8, 4)))
	ic = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 12, 1))) = b(ic)
	el = 1
	*B(p.Add(a, v(u(x))+12)) = b(el)
	T = *I(p.Add(a, v(u(x))+4))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, v(u(x))+4)) = cm
	*B(p.Add(a, base.MemoryEA(m, v(u(ek)), 12, 1))) = b(el)
	if cm == 0 {
		goto di
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cm)), 8, 4))) = x
di:
	a7 = *I(p.Add(a, v(u(x))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = a7
	id = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if x != id {
		goto dj
	}
	*I(p.Add(a, u(a7))) = T
dk:
	*I(p.Add(a, v(u(x))+8)) = T
	*I(p.Add(a, u(T))) = x
	goto h
U:
	ia = 1
	*B(p.Add(a, v(u(q))+12)) = b(ia)
	ej = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(ej)
	ck = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, u(f))) = ck
	if ck == ej {
		goto dl
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ck)), 8, 4))) = f
dl:
	a6 = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(q))+8)) = a6
	ib = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	if f != ib {
		goto dm
	}
	*I(p.Add(a, u(a6))) = q
dn:
	*I(p.Add(a, v(u(f))+8)) = q
	*I(p.Add(a, v(u(q))+4)) = f
	ek = f
	cl = q
	goto T
O:
	ek = ei
	cl = f
	goto T
cE:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if cj == 0 {
		goto U
	}
	h9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj)), 12, 1))))
	if h9 == 1 {
		goto U
	}
	ei = cj
	goto O
dm:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4))) = q
	goto dn
dj:
	*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4))) = T
	goto dk
da:
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4))) = G
	goto db
dc:
	eo = l
	goto dd
dg:
	if ar == 0 {
		goto do
	}
	in = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 1))))
	if in != 1 {
		goto S
	}
do:
	io = 1
	*B(p.Add(a, v(u(r))+12)) = b(io)
	ep = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(ep)
	cp = *I(p.Add(a, u(r)))
	*I(p.Add(a, v(u(h))+4)) = cp
	if cp == ep {
		goto dp
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cp)), 8, 4))) = h
dp:
	ba = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, v(u(r))+8)) = ba
	ip = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if h != ip {
		goto dq
	}
	*I(p.Add(a, u(ba))) = r
dr:
	*I(p.Add(a, v(u(h))+8)) = r
	*I(p.Add(a, u(r))) = h
	et = h
	cr = r
	goto R
dq:
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4))) = r
	goto dr
c6:
	es = 4
	goto c7
c4:
	*I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4))) = U
	goto c5
cJ:
	ew = iz
	goto cK
cM:
	ex = iF
	goto cN
bG:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		t = c
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jT = i(m.ExcTag)
	kA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = c + 96
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = 0
	eW = *I(p.Add(a, v(u(n))+8))
	cE = *I(p.Add(a, v(u(n))+4))
	eX = (eW - cE) >> 2
	if u(eX) < 3 {
		cF = eW
		cG = cE
		e2 = eX
		goto ds
	}
	eY = cE
dt:
	jU = *I(p.Add(a, base.MemoryEA(m, v(u(eY)), 0, 4)))
	Fn9018(m, jU, 4096)
	a = m.M
	jV = *I(p.Add(a, v(u(n))+4))
	bj = jV + 4
	*I(p.Add(a, v(u(n))+4)) = bj
	eZ = *I(p.Add(a, v(u(n))+8))
	e0 = 2
	e1 = (eZ - bj) >> (uint(e0) % 32)
	if u(e0) < u(e1) {
		eY = bj
		goto dt
	}
	cF = eZ
	cG = bj
	e2 = e1
ds:
	switch e2 + -1 {
	case 0:
		e3 = 256
		goto V
	case 1:
		goto du
	default:
	}
dv:
	if cG == cF {
		goto W
	}
	cH = cG
dw:
	jW = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	Fn9018(m, jW, 4096)
	a = m.M
	e4 = cH + 4
	if e4 != cF {
		cH = e4
		goto dw
	}
	e5 = *I(p.Add(a, v(u(n))+4))
	cI = *I(p.Add(a, v(u(n))+8))
	if e5 == cI {
		goto W
	}
	*I(p.Add(a, v(u(n))+8)) = cI + (e5-cI+3)&-4
W:
	cJ = *I(p.Add(a, u(n)))
	if cJ == 0 {
		goto dx
	}
	jX = *I(p.Add(a, v(u(n))+12))
	Fn9018(m, cJ, jX-cJ)
	a = m.M
dx:
	{
		m.ExcTag = u(jT)
		m.ExcVals[0] = v(kA)
		m.ExcPending = 1
	}
	t = c
	goto c
v:
	if av == 0 {
		goto dy
	}
	*I(p.Add(a, v(u(c))+152)) = av
	jJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	Fn9018(m, av, jJ-av)
	a = m.M
dy:
	cC = *I(p.Add(a, v(u(c))+128))
	eT = *I(p.Add(a, v(u(c))+132))
	if cC == eT {
		aw = cC
		goto dz
	}
	cD = cC
dA:
	jK = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	*I(p.Add(a, v(u(c))+140)) = jK
	eU = c + 140
	Fn52431(m, c+148, c+60, eU, eU)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto X
	}
	jM = i(*B(p.Add(a, v(u(c))+152)))
	if jM != 1 {
		goto dB
	}
	jN = 1
	*B(p.Add(a, v(u(c))+148)) = b(jN)
	Fn52432(m, c+96, c+148, c+140)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto X
	}
dB:
	eV = cD + 4
	if eV != eT {
		cD = eV
		goto dA
	}
	jR = *I(p.Add(a, v(u(c))+128))
	aw = jR
dz:
	if aw == 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+132)) = aw
	jS = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, aw, jS-aw)
	a = m.M
	goto f
a2:
	jI = *I(p.Add(a, v(u(c))+148))
	av = jI
	goto v
Y:
	jG = i(m.ExcTag)
	ky = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if au == 0 {
		goto dC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = au
	jH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	Fn9018(m, au, jH-au)
	a = m.M
dC:
	{
		m.ExcTag = u(jG)
		m.ExcVals[0] = v(ky)
		m.ExcPending = 1
	}
	goto e
y:
	jD = i(m.ExcTag)
	kx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	if bh == 0 {
		goto dD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = bh
	jE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	Fn9018(m, bh, jE-bh)
	a = m.M
dD:
	jF = *I(p.Add(a, v(u(c))+128))
	{
		m.ExcTag = u(jD)
		m.ExcVals[0] = v(kx)
		m.ExcPending = 1
	}
	au = jF
	goto Y
aU:
	jy = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	*I(p.Add(a, v(u(c))+148)) = jy
	Fn52423(m, c+72, c+148)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto e
	}
	eO = *I(p.Add(a, v(u(c))+116))
	eP = -1
	*I(p.Add(a, v(u(c))+116)) = eO + eP
	cB = *I(p.Add(a, v(u(c))+104))
	eQ = *I(p.Add(a, v(u(c))+100))
	if cB == eQ {
		goto dE
	}
	eR = (cB-eQ)<<7 + eP
dF:
	jA = *I(p.Add(a, v(u(c))+112))
	if 4294966271 < u(eR-(eO+jA)+-1023) {
		goto f
	}
	eS = -4
	jB = *I(p.Add(a, base.MemoryEA(m, v(u(cB+eS)), 0, 4)))
	Fn9018(m, jB, 4096)
	a = m.M
	jC = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, v(u(c))+104)) = jC + eS
	goto f
aV:
	au = cv
	goto Y
dG:
	cy = s
	cz = s + 4
	goto w
aX:
	if !(u(eI) < u(eH)) {
		cA = s
		goto aZ
	}
	eK = *I(p.Add(a, v(u(s))+4))
	if eK != 0 {
		s = eK
		goto x
	}
	goto dG
a1:
	jw = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	*I(p.Add(a, v(u(c))+140)) = jw
	Fn52423(m, c+128, c+140)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto y
	}
	bg = bg + 4
	goto a0
dE:
	eR = 0
	goto dF
X:
	jP = i(m.ExcTag)
	kz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	if bi == 0 {
		goto dH
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = bi
	jQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	Fn9018(m, bi, jQ-bi)
	a = m.M
dH:
	{
		m.ExcTag = u(jP)
		m.ExcVals[0] = v(kz)
		m.ExcPending = 1
	}
	goto e
V:
	*I(p.Add(a, v(u(n))+16)) = e3
	goto dv
du:
	e3 = 512
	goto V
t:
	*I(p.Add(a, v(u(o))+16)) = fd
	goto aP
aO:
	fd = 512
	goto t
aw:
	ka = i(m.ExcTag)
	kC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if bn == 0 {
		goto dI
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = bn
	kb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	Fn9018(m, bn, kb-bn)
	a = m.M
dI:
	{
		m.ExcTag = u(ka)
		m.ExcVals[0] = v(kC)
		m.ExcPending = 1
	}
	W = c
	goto d
dJ:
	Fn9018(m, D, 32)
	a = m.M
	goto az
Z:
	cT = z
	cU = z + 4
	goto q
ax:
	if u(cS) <= u(fj) {
		goto dJ
	}
	fl = *I(p.Add(a, v(u(z))+4))
	if fl != 0 {
		z = fl
		goto r
	}
	goto Z
	goto Z
}
func Fn53578(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, cB, c, cC, au, cD, cE, e, aY, aZ, a0, av, a1, cF, a2, cG i
	var X, cH, F, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU i
	var cV, cW, cX, cY, aw, cZ, c0, Y, c1, a3, c2, a4, a5, c3, ax, c4 i
	var c5, c6, c7, Z, c8, a6, c9, a7, da, db, dc, dd, de, df, dg, dh i
	var di, dj, dk, dl, a8, dm, dn, do, dp, dq, dr, ds, dt, a9, du, dv i
	var dw, dx, dy, dz, dA, dB, dC, dD, ba, dE, dF, bb, bc, dG, dH, aa i
	var dI, s, dJ, dK, bd, ay, az, be, aA, dL, dM, dN, dO, dP, dQ, dR i
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, l, ab, d2, bf, bg, bh i
	var d3, ac, d4, bi, t, d5, d6, d7, d8, d9, ea, ad, eb, ec, ed, bj i
	var ee, aB, ef, aC, aD, eg, bk, eh, bl, ei, ej, d, ek, el, bm, bn i
	var bo, em, en, eo, ep, eq, er, bp, bq, br, es, et, eu, ev, ew, ex i
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN i
	var eO, G, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 i
	var K, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh i
	var bs, fi, fj, fk, ae, fl, aE, fm, fn, fo, fp, fq, fr, fs, ft, fu i
	var fv, fw, fx, fy, af, fz, fA, fB, fC, fD, fE, fF, fG, bt, fH, fI i
	var w, aF, bu, bv, fJ, fK, ag, aG, aH, fL, bw, fM, fN, fO, fP, bx i
	var x, n, y, by, fQ, ah, fR, bz, bA, L, N, fS, aI, fT, bB, o i
	var bC, aJ, O, fU, bD, f, fV, fW, fX, q, fY, fZ, f0, f1, f2, f3 i
	var f4, P, f5, f6, f7, ai, f8, f9, ga, gb, bE, gc, gd, ge, gf, gg i
	var gh, gi, gj, gk, gl, gm, aj, gn, ak, gp, bF, gq, bG, gr, gs, gt i
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, aK, gG, gH, gI i
	var al, gJ, bH, gK, bI, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV i
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, bJ, bK i
	var bL, bM, bN, ha, bO, aL, bP, aM, aN, hb, bQ, bR, aO, hc, bS, bT i
	var bU, bV, g, hd, bW, bX, z, r, bY, he, bZ, hf, hg, hh, hi, hj i
	var hk, aP, hl, b0, b1, hm, b2, hn, ho, hp, b3, aQ, hq, b4, aR, hr i
	var hs, aS, ht, hu, b5, b6, b7, b8, b9, hv, hw, hx, ca, hy, hz, hA i
	var hB, hC, hD, hE, cb, am, hF, hG, cc, an, hH, hI, hJ, cd, ao, Q i
	var ce, A, hK, hL, hM, cf, hN, aT, cg, hO, ch, ap, R, ci, C, hP i
	var hQ, hR, cj, hS, aU, ck, hT, cl, hU, cm, hV, hW, hX, hY, hZ, cn i
	var aq, h0, h1, co, ar, h2, h3, cp, as, T, cq, D, h4, h5, h6, cr i
	var h7, aV, cs, h8, ct, at, V, cu, E, h9, ia, ib, cv, ic, aW, cw i
	var id i
	var cx, ie, ig, ih, ii, ij, cy, ik, aX, il, im, cz, in, io, cA, ip j
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF j
	var iG, iH, iI, iJ, iK j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cI, cM, cO, cS, cU, cX, c1, c5, c8, da, dc, df, dh, dC, dJ, dL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dN, dP, dT, dV, dY, d0, ef, eg, ep, eC, eF, eH, eJ, eL, eN, eU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eZ, e1, e8, fm, fp, fr, fu, fw, fA, fD, fF, f3, gb, gi, gp, gt
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gA, gC, gE, gJ, gL, gS, gV, g0, g6, g8, hC, hY
	W = 0
	cx = 0
	cB = m.G0
	c = cB - 432
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = W
	*J(p.Add(a, v(u(c))+100)) = cx
	*I(p.Add(a, v(u(c))+96)) = W
	*J(p.Add(a, v(u(c))+88)) = cx
	*H(p.Add(a, v(u(c))+86)) = h(W)
	*B(p.Add(a, v(u(c))+85)) = b(W)
	ie = Fn7923(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto h
	}
	*J(p.Add(a, v(u(c))+72)) = ie
	au = c + 132
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cE = *I(p.Add(a, u(l0)))
	e = cE
E:
	if e != cD {
		goto F
	}
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 88, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 92, 4)))
	if aZ == a0 {
		goto G
	}
	av = aZ
H:
	a1 = 0
	Fn53421(m, av, 1, a1, a1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto e
	}
	a2 = av + 12
	if a2 != a0 {
		av = a2
		goto H
	}
G:
	cG = i(*B(p.Add(a, v(u(c))+85)))
	if cG != 1 {
		goto I
	}
	X = Fn52838(m, c+128, 3, 12206)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 11150376
	F = X + 4
	cI = Fn9639(m, F, 1527269, 6)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto l
	}
	cK = *I(p.Add(a, v(u(c))+104))
	cL = *I(p.Add(a, v(u(c))+100))
	cM = Fn8123(m, F, (cK-cL)>>4)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto l
	}
	cO = Fn9639(m, F, 1527342, 12)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto l
	}
	cQ = *I(p.Add(a, v(u(c))+92))
	cR = *I(p.Add(a, v(u(c))+88))
	cS = Fn8123(m, F, (cQ-cR)>>4)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto l
	}
	cU = Fn9639(m, F, 151113, 11)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto l
	}
	dC = Fn59015(m, X)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto e
	}
I:
	cy = 0
	*J(p.Add(a, v(u(c))+64)) = cy
	*I(p.Add(a, v(u(c))+60)) = c + 64
	ba = c + 52
	*I(p.Add(a, v(u(c))+48)) = ba
	*J(p.Add(a, v(u(c))+52)) = cy
	dE = *I(p.Add(a, v(u(c))+104))
	dF = *I(p.Add(a, v(u(c))+100))
	bb = (dE - dF) >> 4
	if u(bb) < 8000 {
		l = 0
		goto J
	}
	bc = base.I32_div_u_s(bb, i(8000))
	dG = Fn8051(m)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto f
	}
	aa = Fn52838(m, c+128, 3, 12207)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 11150376
	s = aa + 4
	dJ = Fn9639(m, s, 1520021, 6)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto i
	}
	bd = dG << 1
	if bd != 0 {
		goto K
	}
	ay = 16
L:
	if u(bc) < u(ay) {
		goto M
	}
	az = ay
N:
	be = 16
	if u(az) < u(be) {
		goto O
	}
	aA = be
P:
	dL = Fn8123(m, s, aA+1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto i
	}
	dN = Fn9639(m, s, 253391, 11)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto i
	}
	dP = Fn9639(m, s, 1518271, 6)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto i
	}
	dR = *I(p.Add(a, v(u(c))+104))
	dS = *I(p.Add(a, v(u(c))+100))
	dT = Fn8123(m, s, (dR-dS)>>4)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto i
	}
	dV = Fn9639(m, s, 151781, 17)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto i
	}
	d0 = Fn59015(m, aa)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto f
	}
	l = aA
J:
	aX = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aX
	*J(p.Add(a, v(u(c))+24)) = aX
	*I(p.Add(a, v(u(c))+20)) = 11151472
	*I(p.Add(a, v(u(c))+16)) = 23061
	ab = Fn9012(m, 12)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = l0
	bf = 0
	*I(p.Add(a, v(u(ab))+4)) = bf
	*I(p.Add(a, u(ab))) = 23062
	*I(p.Add(a, v(u(c))+8)) = ab
	bg = *I(p.Add(a, v(u(c))+100))
	bh = *I(p.Add(a, v(u(c))+104))
	if bg == bh {
		goto Q
	}
	if l == 0 {
		ac = bf
		goto R
	}
	d3 = base.I32_div_u_s((bh-bg)>>4, l)
	ac = d3
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 0
	*J(p.Add(a, v(u(c))+280)) = 0
	Fn53166(m, c+280, l)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bi = c + 424
	t = 0
S:
	if u(t) < u(l) {
		goto T
	}
	d5 = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+128)) = d5 + ac*l<<4
	d6 = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = d6
	d7 = *I(p.Add(a, v(u(c))+16))
	m.T0[d7].(func(*base.Module, i, i, i, i, i, i, i))(m, c+8, c+128, c+420, l, c+24, c+60, c+48)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *I(p.Add(a, v(u(c))+284))
	ea = *I(p.Add(a, v(u(c))+280))
	ad = ea
U:
	if ad != d9 {
		goto V
	}
	*I(p.Add(a, v(u(c))+128)) = c + 280
	Fn53167(m, c+128)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
Q:
	fc = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = fc
	fd = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = fd
	Fn53571(m, l0, c+128, c+280, l, c+24, c+60, c+48)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto c
	}
	ff = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4)))))
	fg = *I(p.Add(a, v(u(c))+92))
	fh = *I(p.Add(a, v(u(c))+88))
	bs = 4
	fi = *I(p.Add(a, v(u(c))+104))
	fj = *I(p.Add(a, v(u(c))+100))
	if ff == (fg-fh)>>(uint(bs)%32)+(fi-fj)>>(uint(bs)%32) {
		goto W
	}
	Fn58989(m, 1468915, 512239, 11481)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto c
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return 0
s:
	hU = *I(p.Add(a, v(u(c))+20))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(hU)), 4, 4)))
	if cm == 0 {
		goto X
	}
	hV = *I(p.Add(a, v(u(c))+8))
	m.T0[cm].(func(*base.Module, i))(m, hV)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto Y
	}
X:
	hY = Fn8038(m, c+24)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto h
	}
	cn = c + 48
	aq = *I(p.Add(a, v(u(c))+52))
	if aq == 0 {
		goto Z
	}
	h0 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	Fn46664(m, cn, h0)
	a = m.M
	h1 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	Fn46664(m, cn, h1)
	a = m.M
	Fn9018(m, aq, 20)
	a = m.M
Z:
	co = c + 60
	ar = *I(p.Add(a, v(u(c))+64))
	if ar == 0 {
		goto aa
	}
	h2 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	Fn46664(m, co, h2)
	a = m.M
	h3 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	Fn46664(m, co, h3)
	a = m.M
	Fn9018(m, ar, 20)
	a = m.M
aa:
	*I(p.Add(a, v(u(c))+128)) = c + 88
	cp = c + 128
	as = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if T == 0 {
		goto ab
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if T == cq {
		aV = T
		cs = as
		goto ac
	}
	D = cq + -12
ad:
	h4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D+11)), 0, 1))))
	if -1 < h4 {
		goto ae
	}
	h5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	h6 = *I(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 4)))
	Fn9018(m, h5, h6&2147483647)
	a = m.M
ae:
	if D+-4 != T {
		D = D + -16
		goto ad
	}
	cr = *I(p.Add(a, u(cp)))
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 4)))
	aV = h7
	cs = cr
ac:
	*I(p.Add(a, v(u(as))+4)) = T
	h8 = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 8, 4)))
	Fn9018(m, aV, h8-aV)
	a = m.M
ab:
	*I(p.Add(a, v(u(c))+128)) = c + 100
	ct = c + 128
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if V == 0 {
		goto af
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if V == cu {
		aW = V
		cw = at
		goto ag
	}
	E = cu + -12
ah:
	h9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E+11)), 0, 1))))
	if -1 < h9 {
		goto ai
	}
	ia = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ib = *I(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 4)))
	Fn9018(m, ia, ib&2147483647)
	a = m.M
ai:
	if E+-4 != V {
		E = E + -16
		goto ah
	}
	cv = *I(p.Add(a, u(ct)))
	ic = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	aW = ic
	cw = cv
ag:
	*I(p.Add(a, v(u(at))+4)) = V
	id = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 4)))
	Fn9018(m, aW, id-aW)
	a = m.M
af:
	m.G0 = c + 432
	return cl
e:
	hJ = i(m.ExcTag)
	iK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = c + 88
	cd = c + 8
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if Q == 0 {
		goto aj
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if Q == ce {
		aT = Q
		cg = ao
		goto ak
	}
	A = ce + -12
al:
	hK = i(*S(p.Add(a, base.MemoryEA(m, v(u(A+11)), 0, 1))))
	if -1 < hK {
		goto am
	}
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	hM = *I(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 4)))
	Fn9018(m, hL, hM&2147483647)
	a = m.M
am:
	if A+-4 != Q {
		A = A + -16
		goto al
	}
	cf = *I(p.Add(a, u(cd)))
	hN = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	aT = hN
	cg = cf
ak:
	*I(p.Add(a, v(u(ao))+4)) = Q
	hO = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 8, 4)))
	Fn9018(m, aT, hO-aT)
	a = m.M
aj:
	*I(p.Add(a, v(u(c))+8)) = c + 100
	ch = c + 8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if R == 0 {
		goto an
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if R == ci {
		aU = R
		ck = ap
		goto ao
	}
	C = ci + -12
ap:
	hP = i(*S(p.Add(a, base.MemoryEA(m, v(u(C+11)), 0, 1))))
	if -1 < hP {
		goto aq
	}
	hQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	hR = *I(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 4)))
	Fn9018(m, hQ, hR&2147483647)
	a = m.M
aq:
	if C+-4 != R {
		C = C + -16
		goto ap
	}
	cj = *I(p.Add(a, u(ch)))
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	aU = hS
	ck = cj
ao:
	*I(p.Add(a, v(u(ap))+4)) = R
	hT = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 8, 4)))
	Fn9018(m, aU, hT-aU)
	a = m.M
an:
	{
		m.ExcTag = u(hJ)
		m.ExcVals[0] = v(iK)
		m.ExcPending = 1
	}
	goto h
F:
	aw = e + 60
	Fn53197(m, c+24, aw)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto e
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 71, 1))))
	c1 = base.B2i32(Y < 0)
	if Y < 0 {
		goto ar
	}
	a3 = aw
as:
	c2 = *I(p.Add(a, v(u(e))+64))
	if Y < 0 {
		goto at
	}
	a4 = Y
au:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3+a4+-1)), 0, 1))))
	if a5 == 47 {
		goto t
	}
	if a5 == 92 {
		goto t
	}
	Fn58989(m, 1463388, 512239, 11386)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto g
	}
	goto m
l:
	cW = i(m.ExcTag)
	ig = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = Fn59015(m, X)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto e
	}
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(ig)
		m.ExcPending = 1
	}
	goto e
av:
	dt = *I(p.Add(a, v(u(c))+292))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 4, 4)))
	if a9 == 0 {
		goto aw
	}
	du = *I(p.Add(a, v(u(c))+280))
	m.T0[a9].(func(*base.Module, i))(m, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto ax
	}
aw:
	dx = i(*H(p.Add(a, v(u(c))+86)))
	dy = dx + 1
	*H(p.Add(a, v(u(c))+86)) = h(dy)
	dz = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < dz {
		goto ay
	}
	dA = *I(p.Add(a, v(u(c))+24))
	dB = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, dA, dB&2147483647)
	a = m.M
ay:
	e = e + 84
	goto E
g:
	dp = i(m.ExcTag)
	ij = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < dq {
		goto az
	}
	dr = *I(p.Add(a, v(u(c))+24))
	ds = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, dr, ds&2147483647)
	a = m.M
az:
	{
		m.ExcTag = u(dp)
		m.ExcVals[0] = v(ij)
		m.ExcPending = 1
	}
	goto e
t:
	ax = Fn52838(m, c+128, 3, 12204)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = 11150376
	c5 = Fn9639(m, au, 1496598, 10)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto q
	}
	c7 = *I(p.Add(a, v(u(e))+60))
	Z = i(*S(p.Add(a, v(u(e))+71)))
	c8 = base.B2i32(Z < 0)
	if Z < 0 {
		goto aA
	}
	a6 = aw
aB:
	c9 = *I(p.Add(a, v(u(e))+64))
	if Z < 0 {
		goto aC
	}
	a7 = Z
aD:
	da = Fn9639(m, au, a6, a7)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto q
	}
	dc = Fn9639(m, au, 1498852, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto q
	}
	dh = Fn59015(m, ax)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = c + 85
	*I(p.Add(a, v(u(c))+144)) = c + 72
	*I(p.Add(a, v(u(c))+140)) = c + 88
	*I(p.Add(a, v(u(c))+136)) = c + 86
	*I(p.Add(a, v(u(c))+132)) = c + 100
	*I(p.Add(a, v(u(c))+128)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = 11151312
	*I(p.Add(a, v(u(c))+288)) = 23060
	*I(p.Add(a, v(u(c))+280)) = c + 128
	Fn57608(m, c+24, 1, c+280)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto aE
	}
	goto av
ar:
	a3 = c0
	goto as
at:
	a4 = c2
	goto au
q:
	de = i(m.ExcTag)
	ih = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	df = Fn59015(m, ax)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto g
	}
	{
		m.ExcTag = u(de)
		m.ExcVals[0] = v(ih)
		m.ExcPending = 1
	}
	goto g
aA:
	a6 = c7
	goto aB
aC:
	a7 = c9
	goto aD
aE:
	dk = i(m.ExcTag)
	ii = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 4)))
	if a8 == 0 {
		goto aF
	}
	dm = *I(p.Add(a, v(u(c))+280))
	m.T0[a8].(func(*base.Module, i))(m, dm)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto aG
	}
aF:
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(ii)
		m.ExcPending = 1
	}
	goto g
aG:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hE = i(m.ExcTag)
	iJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = c + 48
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if am == 0 {
		goto aH
	}
	hF = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	Fn46664(m, cb, hF)
	a = m.M
	hG = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	Fn46664(m, cb, hG)
	a = m.M
	Fn9018(m, am, 20)
	a = m.M
aH:
	cc = c + 60
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if an == 0 {
		goto aI
	}
	hH = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	Fn46664(m, cc, hH)
	a = m.M
	hI = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	Fn46664(m, cc, hI)
	a = m.M
	Fn9018(m, an, 20)
	a = m.M
aI:
	{
		m.ExcTag = u(hE)
		m.ExcVals[0] = v(iJ)
		m.ExcPending = 1
	}
	goto e
i:
	dX = i(m.ExcTag)
	ik = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dY = Fn59015(m, aa)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto f
	}
	{
		m.ExcTag = u(dX)
		m.ExcVals[0] = v(ik)
		m.ExcPending = 1
	}
	goto f
K:
	ay = bd
	goto L
M:
	az = bc
	goto N
O:
	aA = az
	goto P
p:
	hB = i(m.ExcTag)
	iI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hC = Fn8038(m, c+24)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto f
	}
	{
		m.ExcTag = u(hB)
		m.ExcVals[0] = v(iI)
		m.ExcPending = 1
	}
	goto f
c:
	hw = i(m.ExcTag)
	iH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(hx)), 4, 4)))
	if ca == 0 {
		goto aJ
	}
	hy = *I(p.Add(a, v(u(c))+8))
	m.T0[ca].(func(*base.Module, i))(m, hy)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto aK
	}
aJ:
	{
		m.ExcTag = u(hw)
		m.ExcVals[0] = v(iH)
		m.ExcPending = 1
	}
	goto p
a:
	fa = i(m.ExcTag)
	iv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = c + 280
	Fn53167(m, c+112)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto c
	}
	{
		m.ExcTag = u(fa)
		m.ExcVals[0] = v(iv)
		m.ExcPending = 1
	}
	goto c
T:
	ed = *I(p.Add(a, v(u(c))+100))
	bj = Fn53168(m, c+128, 0, t)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = aB
	if aB == 0 {
		goto aL
	}
	ef = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aB, i(4), 4))), base.Ui32(i(1))))
aL:
	aC = *I(p.Add(a, v(u(c))+140))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 4))) = aC
	aD = *I(p.Add(a, v(u(c))+144))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = aD
	if aD == 0 {
		goto aM
	}
	eg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aD, i(4), 4))), base.Ui32(i(1))))
aM:
	bk = Fn9012(m, 4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto j
	}
	bl = Fn8057(m, bk)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto aN
	}
	*I(p.Add(a, v(u(c))+116)) = bl
	d = Fn9012(m, 68)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto k
	}
	im = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = im
	cz = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8))) = cz
	el = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = el
	in = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	*J(p.Add(a, v(u(d))+4)) = in
	*I(p.Add(a, u(d))) = bl
	io = *J(p.Add(a, v(u(c))+136))
	*J(p.Add(a, v(u(d))+12)) = io
	bm = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = bm
	cA = 0
	*J(p.Add(a, v(u(c))+144)) = cA
	bn = 0
	*I(p.Add(a, v(u(c))+116)) = bn
	*J(p.Add(a, v(u(c))+136)) = cA
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	if bo == bn {
		goto aO
	}
	em = m.T0[bo].(func(*base.Module, i) i)(m, base.I32_wrap_i64(cz))
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto aP
	}
	*I(p.Add(a, v(u(d))+28)) = em
aO:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = t
	bp = 4
	bq = ed + t*ac<<(uint(bp)%32)
	*I(p.Add(a, v(u(d))+48)) = bq + ac<<(uint(bp)%32)
	*I(p.Add(a, v(u(d))+44)) = bq
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = c + 48
	*I(p.Add(a, v(u(d))+60)) = c + 60
	*I(p.Add(a, v(u(d))+56)) = c + 24
	br = Fn9533(m, c+112, 0, 23063, d)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto u
	}
	if br == 0 {
		goto aQ
	}
	Fn8001(m, br, 476932)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto u
	}
	goto m
V:
	Fn59064(m, ad, 4)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ad = ad + 12
	goto U
aR:
	eL = Fn8048(m, c+112)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = Fn8028(m, c+148)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(c))+144))
	if G == 0 {
		goto v
	}
	eP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, G, i(4), 4))), base.Ui32(i(-1))))
	if eP != 0 {
		goto v
	}
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 8, 4)))
	m.T0[eR].(func(*base.Module, i))(m, G)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto h
	}
	Fn7929(m, G)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
v:
	eU = Fn8033(m, c+136)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	Fn59063(m, c+420)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto w
	}
	Fn53175(m, c+280, c+420)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto w
	}
	K = *I(p.Add(a, v(u(c))+428))
	if K == 0 {
		goto x
	}
	e3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, K, i(4), 4))), base.Ui32(i(-1))))
	if e3 != 0 {
		goto x
	}
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(e4)), 8, 4)))
	m.T0[e5].(func(*base.Module, i))(m, K)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto h
	}
	Fn7929(m, K)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
x:
	e8 = Fn8033(m, c+420)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	t = t + 1
	goto S
j:
	eE = i(m.ExcTag)
	it = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eF = Fn53173(m, bi)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = Fn8033(m, c+420)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = Fn53174(m, bj)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	{
		m.ExcTag = u(eE)
		m.ExcVals[0] = v(it)
		m.ExcPending = 1
	}
	goto a
aN:
	ej = i(m.ExcTag)
	il = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, bk, 4)
	a = m.M
	{
		m.ExcTag = u(ej)
		m.ExcVals[0] = v(il)
		m.ExcPending = 1
	}
	goto j
aQ:
	Fn8050(m, c+112)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto y
	}
	if aC == 0 {
		goto aS
	}
	ez = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aC, i(0), 4)))))
	if ez == 1 {
		goto aR
	}
aS:
	Fn58989(m, 975403, 340155, 312)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto y
	}
	goto m
k:
	ew = i(m.ExcTag)
	ir = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn53170(m, c+116, 0)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto j
	}
	{
		m.ExcTag = u(ew)
		m.ExcVals[0] = v(ir)
		m.ExcPending = 1
	}
	goto j
aP:
	eo = i(m.ExcTag)
	ip = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ep = Fn53169(m, d+4)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto k
	}
	Fn53170(m, d, 0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto k
	}
	Fn9018(m, d, 68)
	a = m.M
	{
		m.ExcTag = u(eo)
		m.ExcVals[0] = v(ip)
		m.ExcPending = 1
	}
	goto k
u:
	eu = i(m.ExcTag)
	iq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn53582(m, d)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto k
	}
	{
		m.ExcTag = u(eu)
		m.ExcVals[0] = v(iq)
		m.ExcPending = 1
	}
	goto k
y:
	eB = i(m.ExcTag)
	is = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eC = Fn8048(m, c+112)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto j
	}
	{
		m.ExcTag = u(eB)
		m.ExcVals[0] = v(is)
		m.ExcPending = 1
	}
	goto j
w:
	eY = i(m.ExcTag)
	iu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eZ = Fn53173(m, bi)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = Fn8033(m, c+420)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(eY)
		m.ExcVals[0] = v(iu)
		m.ExcPending = 1
	}
	goto a
W:
	ae = Fn52838(m, c+128, 3, 12208)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = 11150376
	aE = ae + 4
	fm = Fn9639(m, aE, 1520411, 28)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto r
	}
	fo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4)))))
	fp = Fn8123(m, aE, fo)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto r
	}
	fr = Fn9639(m, aE, 1161659, 7)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto r
	}
	fw = Fn59015(m, ae)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto c
	}
	fy = *I(p.Add(a, v(u(c))+56))
	if fy != 0 {
		goto aT
	}
	cl = 10
	goto s
r:
	ft = i(m.ExcTag)
	iw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fu = Fn59015(m, ae)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto c
	}
	{
		m.ExcTag = u(ft)
		m.ExcVals[0] = v(iw)
		m.ExcPending = 1
	}
	goto c
aT:
	af = Fn52838(m, c+128, 1, 12209)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = 11150416
	fA = Fn9639(m, af+4, 1028426, 48)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto aU
	}
	fF = Fn59015(m, af)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto c
	}
	bt = *I(p.Add(a, k[9]))
	fH = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	fI = *I(p.Add(a, v(u(c))+48))
	w = fI
z:
	if w != ba {
		goto aV
	}
	cl = 1000
	goto s
aU:
	fC = i(m.ExcTag)
	ix = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fD = Fn59015(m, af)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto c
	}
	{
		m.ExcTag = u(fC)
		m.ExcVals[0] = v(ix)
		m.ExcPending = 1
	}
	goto c
aV:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 8))) = 0
	bu = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = bu
	if u(aF+50800016) < 50800000 {
		goto aW
	}
	bv = bu
aX:
	fJ = *I(p.Add(a, v(u(l0))+4))
	fK = *I(p.Add(a, u(l0)))
	ag = fK
aY:
	if ag != fJ {
		goto aZ
	}
	aG = *I(p.Add(a, v(u(c))+420))
	aH = *I(p.Add(a, v(u(c))+424))
	fL = base.I32_div_s(aH-aG, i(12))
	if aH == aG {
		goto a0
	}
	bw = 62 - base.I32_clz(fL)<<1
a1:
	Fn53583(m, aG, aH, bw, 1)
	a = m.M
	fM = *I(p.Add(a, v(u(c))+424))
	fN = *I(p.Add(a, v(u(c))+420))
	fO = base.I32_div_s(fM-fN, i(12))
	if 2 <= u(fO) {
		goto a2
	}
	Fn58989(m, 1076227, 512239, 11218)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto d
	}
	goto m
aW:
	bv = 20
	goto aX
o:
	ag = ag + 84
	goto aY
a3:
	*I(p.Add(a, v(u(c))+424)) = fV
	goto o
d:
	hu = i(m.ExcTag)
	iG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = c + 420
	b5 = c + 116
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	if b7 == 0 {
		goto a4
	}
	Fn14958(m, b6, b7)
	a = m.M
	b8 = *I(p.Add(a, u(b5)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	hv = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 4)))
	Fn9018(m, b9, hv-b9)
	a = m.M
a4:
	{
		m.ExcTag = u(hu)
		m.ExcVals[0] = v(iG)
		m.ExcPending = 1
	}
	goto c
a5:
	bQ = *I(p.Add(a, v(u(c))+420))
	bR = base.I32_div_s(f-bQ, i(12))
	aO = bR + fU
	if u(aO) < 357913942 {
		goto a6
	}
	Fn14965(m)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto d
	}
	goto m
a2:
	q = Fn15420(m, c+280)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto d
	}
	fZ = Fn9639(m, q, 1548117, 15)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto b
	}
	f1 = Fn8119(m, fZ, aF)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto b
	}
	f3 = Fn9639(m, f1, 747462, 4)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto b
	}
	P = 0
a7:
	f5 = *I(p.Add(a, v(u(c))+424))
	f6 = *I(p.Add(a, v(u(c))+420))
	f7 = base.I32_div_s(f5-f6, i(12))
	if u(P) < u(f7) {
		goto a8
	}
	ai = Fn9639(m, q, 747386, 1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto b
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(f9+-12)), 0, 4)))
	gb = Fn8422(m, c+128, ai+ga+28)
	a = m.M
	bE = Fn8427(m, c+128, 17640416)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto A
	}
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(gd)), 28, 4)))
	gf = m.T0[ge].(func(*base.Module, i, i) i)(m, bE, 10)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto A
	}
	gA = Fn8423(m, c+128)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
	gC = Fn8135(m, ai, gf)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	gE = Fn8097(m, ai)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto b
	}
	aK = Fn52838(m, c+128, 1, 12202)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = 11150416
	Fn15195(m, c+116, c+284, c+112)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto B
	}
	gI = *I(p.Add(a, v(u(c))+116))
	al = i(*S(p.Add(a, v(u(c))+127)))
	gJ = base.B2i32(al < 0)
	if al < 0 {
		goto a9
	}
	bH = c + 116
ba:
	gK = *I(p.Add(a, v(u(c))+120))
	if al < 0 {
		goto bb
	}
	bI = al
bc:
	gL = Fn9639(m, c+132, bH, bI)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto bd
	}
	gX = i(*S(p.Add(a, v(u(c))+127)))
	if -1 < gX {
		goto be
	}
	gY = *I(p.Add(a, v(u(c))+116))
	gZ = *I(p.Add(a, v(u(c))+124))
	Fn9018(m, gY, gZ&2147483647)
	a = m.M
be:
	g0 = Fn59015(m, aK)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bt
	g2 = *I(p.Add(a, base.MemoryEA(m, v(u(bt+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+g2)), 0, 4))) = fH
	*I(p.Add(a, v(u(c))+284)) = 9686584
	g3 = i(*S(p.Add(a, v(u(c))+327)))
	if -1 < g3 {
		goto bf
	}
	g4 = *I(p.Add(a, v(u(c))+316))
	g5 = *I(p.Add(a, v(u(c))+324))
	Fn9018(m, g4, g5&2147483647)
	a = m.M
bf:
	*I(p.Add(a, v(u(c))+284)) = 9686480
	g6 = Fn8423(m, c+288)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto d
	}
	g8 = Fn8075(m, c+336)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+128)) = c + 420
	bJ = c + 128
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	if bL == 0 {
		goto bg
	}
	Fn14958(m, bK, bL)
	a = m.M
	bM = *I(p.Add(a, u(bJ)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	Fn9018(m, bN, ha-bN)
	a = m.M
bg:
	bO = *I(p.Add(a, v(u(w))+4))
	if bO == 0 {
		goto bh
	}
	aL = bO
bi:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if bP != 0 {
		aL = bP
		goto bi
	}
	w = aL
	goto z
aZ:
	*I(p.Add(a, v(u(c))+128)) = aF
	bx = ag + bv
	x = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	if n == x {
		o = x
		goto n
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4)))
	by = base.I32_popcnt(n)
	if 1 < u(by) {
		goto bj
	}
	ah = (n + -1) & y
C:
	fR = *I(p.Add(a, u(bx)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(fR+ah<<2)), 0, 4)))
	if bz == 0 {
		o = x
		goto n
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	if bA == 0 {
		o = x
		goto n
	}
	L = bA
bk:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if N == y {
		goto bl
	}
	if 1 < u(by) {
		goto bm
	}
	aI = N & (n + -1)
D:
	if aI != ah {
		o = x
		goto n
	}
bn:
	bB = *I(p.Add(a, u(L)))
	if bB != 0 {
		L = bB
		goto bk
	}
	o = x
n:
	if o == 0 {
		goto o
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	aJ = *I(p.Add(a, v(u(o))+12))
	O = bC - aJ
	fU = base.I32_div_s(O, i(12))
	if O < 1 {
		goto o
	}
	bD = *I(p.Add(a, v(u(c))+428))
	f = *I(p.Add(a, v(u(c))+424))
	if bD-f < O {
		goto a5
	}
	fV = Fn22318(m, c+420, aJ, bC, f)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto bo
	}
	goto a3
a0:
	bw = 0
	goto a1
bj:
	if u(y) < u(n) {
		ah = y
		goto C
	}
	fQ = base.I32_rem_u_s(y, n)
	ah = fQ
	goto C
bl:
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if fT != y {
		goto bn
	}
	o = L
	goto n
bm:
	if u(N) < u(n) {
		aI = N
		goto D
	}
	fS = base.I32_rem_u_s(N, n)
	aI = fS
	goto D
bo:
	fX = i(m.ExcTag)
	iy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 4))) = f
	{
		m.ExcTag = u(fX)
		m.ExcVals[0] = v(iy)
		m.ExcPending = 1
	}
	goto d
b:
	gU = i(m.ExcTag)
	iC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gV = Fn15421(m, q)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto d
	}
	{
		m.ExcTag = u(gU)
		m.ExcVals[0] = v(iC)
		m.ExcPending = 1
	}
	goto d
a8:
	gk = Fn9639(m, q, 1498852, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto b
	}
	gm = *I(p.Add(a, v(u(c))+420))
	aj = gm + P*12
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 11, 1))))
	gp = base.B2i32(ak < 0)
	if ak < 0 {
		goto bp
	}
	bF = aj
bq:
	gq = *I(p.Add(a, v(u(aj))+4))
	if ak < 0 {
		goto br
	}
	bG = ak
bs:
	gr = Fn9639(m, gk, bF, bG)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto b
	}
	gt = Fn9639(m, gr, 1498852, 1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	gv = *I(p.Add(a, v(u(c))+424))
	gw = *I(p.Add(a, v(u(c))+420))
	gx = base.I32_div_s(gv-gw, i(12))
	if u(gx+-1) <= u(P) {
		goto bt
	}
	gy = Fn9639(m, q, 1553880, 2)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto b
	}
bt:
	P = P + 1
	goto a7
A:
	gh = i(m.ExcTag)
	iz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gi = Fn8423(m, c+128)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto b
	}
	{
		m.ExcTag = u(gh)
		m.ExcVals[0] = v(iz)
		m.ExcPending = 1
	}
	goto b
bp:
	bF = gn
	goto bq
br:
	bG = gq
	goto bs
B:
	gR = i(m.ExcTag)
	iB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gS = Fn59015(m, aK)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto b
	}
	{
		m.ExcTag = u(gR)
		m.ExcVals[0] = v(iB)
		m.ExcPending = 1
	}
	goto b
bd:
	gN = i(m.ExcTag)
	iA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))))
	if -1 < gO {
		goto bu
	}
	gP = *I(p.Add(a, v(u(c))+116))
	gQ = *I(p.Add(a, v(u(c))+124))
	Fn9018(m, gP, gQ&2147483647)
	a = m.M
bu:
	{
		m.ExcTag = u(gN)
		m.ExcVals[0] = v(iA)
		m.ExcPending = 1
	}
	goto B
a9:
	bH = gI
	goto ba
bb:
	bI = gK
	goto bc
bh:
	aM = w
bv:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if base.B2i32(aM == hb) == 0 {
		aM = aN
		goto bv
	}
	w = aN
	goto z
a6:
	bS = base.I32_div_s(bD-bQ, i(12))
	bT = bS << 1
	if u(aO) < u(bT) {
		goto bw
	}
	bU = aO
bx:
	if u(bS) < 178956970 {
		goto by
	}
	bV = 357913941
bz:
	g = Fn14963(m, c+128, bV, bR, c+420)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto d
	}
	bW = *I(p.Add(a, v(u(c))+136))
	bX = bW + O
	z = bW
	r = aJ
	bY = O
bA:
	he = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+11)), 0, 1))))
	if he < 0 {
		goto bB
	}
	iD = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = iD
	bZ = 8
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(r+bZ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+bZ)), 0, 4))) = hf
bC:
	b0 = 12
	b1 = bY + -12
	if b1 != 0 {
		z = z + b0
		r = r + b0
		bY = b1
		goto bA
	}
	*I(p.Add(a, v(u(c))+136)) = bX
	hm = *I(p.Add(a, v(u(c))+424))
	b2 = hm - f
	if b2 == 0 {
		goto bD
	}
	base.MemoryCopy(m, bX, f, b2)
bD:
	hn = *I(p.Add(a, v(u(c))+424))
	*I(p.Add(a, v(u(c))+424)) = f
	ho = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+136)) = ho + (hn - f)
	hp = *I(p.Add(a, v(u(c))+132))
	b3 = *I(p.Add(a, v(u(c))+420))
	aQ = f - b3
	hq = base.I32_div_s(aQ, i(-12))
	b4 = hp + hq*12
	if aQ == 0 {
		goto bE
	}
	base.MemoryCopy(m, b4, b3, aQ)
bE:
	aR = *I(p.Add(a, v(u(c))+420))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aR
	*I(p.Add(a, v(u(c))+132)) = aR
	*I(p.Add(a, v(u(c))+420)) = b4
	iF = *J(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+136)) = aR
	hr = *I(p.Add(a, v(u(c))+428))
	*J(p.Add(a, v(u(c))+424)) = iF
	*I(p.Add(a, v(u(c))+140)) = hr
	hs = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn14966(m, g, hs)
	a = m.M
	aS = *I(p.Add(a, u(g)))
	if aS == 0 {
		goto bF
	}
	ht = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn9018(m, aS, ht-aS)
	a = m.M
bF:
	goto o
bw:
	bU = bT
	goto bx
by:
	bV = bU
	goto bz
bB:
	hg = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	hh = *I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4)))
	Fn7948(m, z, hg, hh)
	a = m.M
	hi = m.ExcPending
	if hi == 0 {
		goto bC
	}
	hj = i(m.ExcTag)
	iE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = z
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn14966(m, g, hk)
	a = m.M
	aP = *I(p.Add(a, u(g)))
	if aP == 0 {
		goto bG
	}
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn9018(m, aP, hl-aP)
	a = m.M
bG:
	{
		m.ExcTag = u(hj)
		m.ExcVals[0] = v(iE)
		m.ExcPending = 1
	}
	goto d
aK:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53751(m *base.Module, l0 int32) int32 {
	var ab u
	a := m.M
	var bB, c, ay, bC, bD, C, bE, bF, bG, ac, bH, az, bI, bJ, o, q i
	var bK, aA, G, ad, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, K i
	var bW, bX, aB, aC, bY, L, ae, aD, bZ, aE, aF, b0, aG, b1, b2, b3 i
	var b4, b5, b6, aH, b7, af, b8, b9, ca, cb, d, cc, aI, cd, aJ, ag i
	var ce, cf, cg, ch, aK, ci, cj, ck, cl, ah, cm, cn, co, cp, cq, aL i
	var cr, aM, cs, ct, cu, cv, cw, cx, w, cy, cz, cA, cB, ai, cC, aN i
	var cD, cE, cF, cG, cH, cI, aj, cJ, cK, cL, aO, cM, aP, cN, aQ, cO i
	var cP, cQ, x, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, N, c1, c2 i
	var c3, c4, c5, y, c6, c7, c8, c9, da, db, dc, dd, de, z, df, dg i
	var dh, di, e, dj, dk, dl, dm, dn, ak, do, aR, dp, dq, aS, dr, ds i
	var aT, dt, du, dv, dw, dx, O, dy, dz, dA, dB, dC, dD, dE, P, dF i
	var dG, dH, dI, dJ, dK, dL, g, dM, dN, dO, dP, dQ, aU, dR, dS, dT i
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 i
	var ea, eb, Q, ec, aV, ed, ee, ef, eg, R, eh, ei, ej, ek, el, em i
	var en, eo, n, ep, l, eq, er, es, et, eu, aW, ev, ew, ex, ey, ez i
	var eA, eB, eC, eD, eE, eF, eG, S, eH, eI, eJ, eK, eL, eM, eN, eO i
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 i
	var aX, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aY, fi i
	var fj, aZ, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, al, r, D, fu i
	var f, fv, am, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI i
	var fJ, T, W, an, fK, a0, fL, a1, X, ao, fM, fN, fO, fP, fQ, fR i
	var fS, fT, fU, fV, fW, fX, fY, fZ, Y, f0, a2, f1, f2, f3, f4, f5 i
	var f6, f7, f8, ap, f9, ga, gb, a3, gc, a4, gd, ge, gf, gg, a5, gh i
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, a6, A, gt, gu, a7, gv i
	var gw, gx, aq, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI i
	var gJ, gK, gL, gM, gN, a8, ar, a9, E, s, Z, ba, bb, bc, bd, be j
	var bf, bg, as, gO, bh, bi, gP, bj, at, bk, gQ, gR, au, bl, gS, av j
	var bm, gT, gU, bn, aw, bo, F, t, aa, bp, bq, br, bs, bt, bu, bv j
	var ax, gV, bw, bx, gW, gX, gY, gZ, by, g0, g1, bz, g2, g3, g4, bA j
	var g5, g6 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bP, ca, cg, ck, cB, cD, cH, cY, c0, c4, da, dd, ds, dD, dK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dU, dX, d1, d2, d8, em, ey, eB, eF, eG, eM, eT, eW, e9, fc, fl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fo, fs, ft, fD, fL, fZ, f7, gr, gv, gz, gB, gD, gF, gH, gJ, gK
	_, _, _ = gL, gM, gN
	bB = m.G0
	c = bB - 336
	m.G0 = c
	ay = *I(p.Add(a, base.MemoryEA32(m, u(l0), 44, 48)))
	bC = *I(p.Add(a, u(l0)))
	bD = *I(p.Add(a, base.MemoryEA32(m, u(bC), 4, 8)))
	C = ay + bD<<6&4032 + 504
	bE = *I(p.Add(a, base.MemoryEA32(m, u(ay), 4544, 4548)))
	switch bE + -1 {
	case 0, 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	default:
	}
	gJ = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
c:
	bF = *I(p.Add(a, u(l0)))
	a8 = *J(p.Add(a, base.MemoryEA32(m, u(bF), 0, 8)))
	bG = *I(p.Add(a, v(u(l0))+44))
	ac = *I(p.Add(a, base.MemoryEA32(m, u(bG), 252, 256)))
	Fn52871(m, c+152, ac+16, c+328)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	az = c + 112
	ar = *J(p.Add(a, base.MemoryEA32(m, u(c), 160, 168)))
	a9 = 0
	E = 4294967295
	s = 32
	Z = a8&E*1048577 + j(v(a8)>>(uint(s)%64)) ^ 1653893711
	ba = j(v(Z) >> (uint(s) % 64))
	bb = j(v(ar) >> (uint(s) % 64))
	bc = Z & E
	bd = ar & E
	be = bc * bd
	bf = j(v(be)>>(uint(s)%64)) + bc*bb
	bg = bf&E + ba*bd
	*J(p.Add(a, base.MemoryEA32(m, u(az), 8, 16))) = a9*ar + a9*Z + ba*bb + j(v(bf)>>(uint(s)%64)) + j(v(bg)>>(uint(s)%64))
	*J(p.Add(a, u(az))) = bg<<(uint(s)%64) | be&E
	bI = *I(p.Add(a, base.MemoryEA32(m, u(ac), 48, 52)))
	bJ = *I(p.Add(a, v(u(ac))+44))
	as = *J(p.Add(a, v(u(c))+152))
	gO = *J(p.Add(a, v(u(c))+120))
	bh = Z - as*gO
	if v(bh) < v(as) {
		goto K
	}
	bi = as
L:
	o = bI + (bJ+-1)&base.I32_wrap_i64(bh-bi)*72
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 48, 52))) = o
	q = *I(p.Add(a, v(u(l0))+16))
	bK = base.AtomicFence(m)
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aA < 1 {
		goto M
	}
	G = aA
N:
	ab++
	if ab&16383 == 0 {
		base.SpinRelax()
	}
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(G), base.Ui32(G+-1)))
	if ad == G {
		goto O
	}
	if 0 < ad {
		G = ad
		goto N
	}
M:
	*J(p.Add(a, v(u(c))+152)) = base.I64_extend_i32_u(i(513838)) | 16522739187712
	gP = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, v(u(c))+104)) = gP
	Fn58609(m, o, 0, c+104)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
P:
	bQ = *I(p.Add(a, v(u(l0))+48))
	bR = *I(p.Add(a, v(u(l0))+44))
	bS = *I(p.Add(a, base.MemoryEA32(m, u(bR), 252, 256)))
	bT = *I(p.Add(a, u(l0)))
	bj = *J(p.Add(a, base.MemoryEA32(m, u(bT), 0, 8)))
	bU = Fn53737(m, bQ, bS, bj&4294967295*1048577+j(v(bj)>>32)^1653893711)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+48)) = bU
	if q == 0 {
		goto Q
	}
	K = *I(p.Add(a, v(u(l0))+44))
	bW = *I(p.Add(a, base.MemoryEA32(m, u(K), 228, 232)))
	bX = *I(p.Add(a, v(u(K))+224))
	if u(bW) < u(bX) {
		goto R
	}
	aB = 224
S:
	aC = *I(p.Add(a, base.MemoryEA32(m, u(K+aB), 0, 4)))
	if aC != 0 {
		goto T
	}
	aF = 0
U:
	if aF == 0 {
		goto h
	}
	b0 = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	aG = *I(p.Add(a, u(l0)))
	b1 = *I(p.Add(a, base.MemoryEA32(m, u(aG), 0, 4)))
	if b0 != b1 {
		goto h
	}
	b2 = *I(p.Add(a, base.MemoryEA32(m, u(q), 4, 8)))
	b3 = *I(p.Add(a, base.MemoryEA32(m, u(aG), 4, 8)))
	if b2 != b3 {
		goto h
	}
	b4 = i(*B(p.Add(a, base.MemoryEA32(m, u(q), 21, 22))))
	if b4 == 5 {
		d = q
		goto n
	}
h:
	*I(p.Add(a, v(u(l0))+16)) = 0
Q:
	b5 = *I(p.Add(a, v(u(l0))+44))
	b6 = *I(p.Add(a, u(l0)))
	aH = Fn53734(m, b5, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if aH != 0 {
		d = aH
		goto n
	}
	af = *I(p.Add(a, v(u(l0))+48))
	b8 = m.G1
	b9 = *I(p.Add(a, base.MemoryEA32(m, u(b8+376), 0, 4)))
	ca = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, af, i(20), 4))), base.Ui32(b9)))
	cb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, af, i(0), 4))), base.Ui32(i(1))))
	if cb|268435456 == -1 {
		aK = af
		goto o
	}
p:
	gh = *I(p.Add(a, u(l0)))
	gi = *I(p.Add(a, v(u(l0))+4))
	gj = Fn54535(m, gh, gi)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto b
	}
	if gj == 0 {
		goto V
	}
	gl = *I(p.Add(a, v(u(l0))+20))
	if gl == 1 {
		goto W
	}
	gm = *I(p.Add(a, u(l0)))
	gn = *I(p.Add(a, v(u(l0))+4))
	gp = *I(p.Add(a, v(u(l0))+32))
	gq = i(*B(p.Add(a, base.MemoryEA32(m, u(gp), 1088, 1089))))
	gr = Fn54532(m, gm, gn, gq)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto b
	}
W:
	*I(p.Add(a, v(u(l0))+40)) = 0
	goto c
J:
	gN = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
	goto c
I:
	gM = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
	goto c
H:
	gL = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
	goto c
G:
	gK = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
	goto c
X:
	*I(p.Add(a, base.MemoryEA32(m, u(A), 156, 160))) = 4149
	*I(p.Add(a, v(u(A))+152)) = 513838
	*I(p.Add(a, u(A))) = 11200404
	a7 = A + 4
	gv = Fn9639(m, a7, 1525950, 20)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto e
	}
	gx = *I(p.Add(a, u(l0)))
	aq = Fn59032(m, a7, gx)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto e
	}
	gz = Fn9639(m, aq, 1515131, 28)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto e
	}
	gB = Fn8123(m, aq, 100)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto e
	}
	gD = Fn9639(m, aq, 1377022, 362)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto e
	}
	gH = Fn59017(m, A)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	A = Fn52838(m, c+152, 1, 11899)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto b
	}
	goto X
K:
	bi = 0
	goto L
O:
	bM = 3847
	*H(p.Add(a, base.MemoryEA32(m, u(o), 50, 52))) = h(bM)
	*I(p.Add(a, v(u(o))+40)) = 513838
	bN = m.G1
	bO = *I(p.Add(a, base.MemoryEA32(m, u(bN+376), 0, 4)))
	bP = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, o, i(20), 4))), base.Ui32(bO)))
	goto P
q:
	ah = *I(p.Add(a, base.MemoryEA32(m, u(d), 80, 84)))
	if ah != 0 {
		goto Z
	}
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ci = *I(p.Add(a, base.MemoryEA32(m, u(aK), 28, 32)))
	Fn57688(m, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	ck = 0
	cl = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = cl + 1
	goto p
n:
	cc = *I(p.Add(a, v(u(l0))+44))
	aI = *I(p.Add(a, base.MemoryEA32(m, u(cc), 9112, 9116)))
	if u(d) < u(aI) {
		goto q
	}
	cd = *I(p.Add(a, base.MemoryEA32(m, 0, 14870628, 14870632)))
	aJ = 112
	if u(aI+cd*aJ+aJ) <= u(d) {
		goto q
	}
	ag = *I(p.Add(a, v(u(l0))+48))
	ce = m.G1
	cf = *I(p.Add(a, base.MemoryEA32(m, u(ce+376), 0, 4)))
	cg = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, ag, i(20), 4))), base.Ui32(cf)))
	ch = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ag, i(0), 4))), base.Ui32(i(1))))
	if ch|268435456 != -1 {
		goto p
	}
	aK = ag
	goto o
T:
	bY = *I(p.Add(a, base.MemoryEA32(m, u(K), 232, 236)))
	L = bY
	ae = aC + -1
aa:
	aD = *I(p.Add(a, base.MemoryEA32(m, u(L+8), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA32(m, u(L), 0, 4)))
	aE = base.B2i32(u(aD) <= u(q)) & base.B2i32(u(q) < u(aD+bZ*264))
	if aE != 0 {
		goto ab
	}
	if ae != 0 {
		L = L + 12
		ae = ae + -1
		goto aa
	}
ab:
	aF = aE
	goto U
R:
	aB = 228
	goto S
Z:
	cn = *I(p.Add(a, u(d)))
	co = *I(p.Add(a, base.MemoryEA32(m, u(ah), 20, 24)))
	if cn == co {
		goto ac
	}
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	goto r
ac:
	cq = base.AtomicLoad32_8u(m, ah, i(32))
	aL = *I(p.Add(a, base.MemoryEA32(m, u(d), 88, 92)))
	cr = *I(p.Add(a, v(u(d))+80))
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cr, i(24), 4)))))
	if aL != aM {
		goto s
	}
	if cq == 0 {
		goto s
	}
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	goto r
s:
	if aL == aM {
		goto ad
	}
	ct = *I(p.Add(a, v(u(l0))+44))
	cu = *I(p.Add(a, v(u(l0))+48))
	cv = Fn53742(m, ct, d, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if cv != 0 {
		goto c
	}
	*J(p.Add(a, v(u(c))+152)) = 100000
	cx = m.G0
	w = cx - 16
	m.G0 = w
	at = *J(p.Add(a, base.MemoryEA32(m, u(c+152), 0, 8)))
	if at < 1 {
		goto t
	}
	bk = base.I64_div_u_s(at, j(1000000000))
	*J(p.Add(a, base.MemoryEA32(m, u(w), 0, 8))) = bk
	gQ = bk*3294967296 + at
	*U(p.Add(a, base.MemoryEA32(m, u(w), 8, 12))) = u(gQ)
	cy = m.G1
ae:
	cz = Fn9094(m, w, w)
	a = m.M
	if cz != -1 {
		goto t
	}
	cA = *I(p.Add(a, base.MemoryEA32(m, u(cy+28), 0, 4)))
	if cA == 27 {
		goto ae
	}
t:
	m.G0 = w + 16
	goto c
ad:
	cB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(i(1))))
	ai = *I(p.Add(a, v(u(l0))+48))
	cC = m.G1
	aN = *I(p.Add(a, base.MemoryEA32(m, u(cC+376), 0, 4)))
	cD = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, ai, i(20), 4))), base.Ui32(aN)))
	cE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ai, i(0), 4))), base.Ui32(i(1))))
	if cE|268435456 != -1 {
		goto af
	}
	cF = *I(p.Add(a, base.MemoryEA32(m, u(ai), 28, 32)))
	Fn57688(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	cH = 0
	cI = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = cI + 1
af:
	aj = *I(p.Add(a, v(u(d))+80))
	if aj == 0 {
		goto ag
	}
	cJ = *I(p.Add(a, u(d)))
	cK = *I(p.Add(a, base.MemoryEA32(m, u(aj), 20, 24)))
	if cJ != cK {
		goto ah
	}
	cL = base.AtomicLoad32_8u(m, aj, i(32))
	aO = *I(p.Add(a, v(u(d))+88))
	cM = *I(p.Add(a, v(u(d))+80))
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cM, i(24), 4)))))
	if aO != aP {
		goto ai
	}
	if cL != 0 {
		goto aj
	}
ai:
	if aO != aP {
		goto ak
	}
	cN = *I(p.Add(a, v(u(l0))+20))
	if cN&-2 != 2 {
		goto u
	}
	aQ = i(*B(p.Add(a, v(u(d))+21)))
	if u(aQ+-1) < 2 {
		goto al
	}
	if aQ != 0 {
		goto am
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = c + 336
	return a5
w:
	a5 = 0
	goto v
g:
	f0 = *I(p.Add(a, v(u(l0))+32))
	a2 = Fn53755(m, f0, 8)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(a2), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA32(m, u(a2), 4, 8))) = Y
	f2 = *I(p.Add(a, v(u(l0))+20))
	switch f2 + -3 {
	case 0, 4:
		goto x
	default:
	}
	if bz != 0 {
		goto x
	}
	f3 = *I(p.Add(a, u(l0)))
	f4 = *I(p.Add(a, v(u(l0))+4))
	f5 = *I(p.Add(a, v(u(l0))+32))
	f6 = i(*B(p.Add(a, base.MemoryEA32(m, u(f5), 1088, 1089))))
	f7 = Fn54536(m, f3, f4, f6)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
x:
	ap = *I(p.Add(a, v(u(f))+80))
	if ap == 0 {
		goto an
	}
	f9 = *I(p.Add(a, u(f)))
	ga = *I(p.Add(a, base.MemoryEA32(m, u(ap), 20, 24)))
	if f9 != ga {
		goto ao
	}
	gb = base.AtomicLoad32_8u(m, ap, i(32))
	a3 = *I(p.Add(a, v(u(f))+88))
	gc = *I(p.Add(a, v(u(f))+80))
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, gc, i(24), 4)))))
	if a3 != a4 {
		goto ap
	}
	if gb != 0 {
		goto aq
	}
ap:
	if a3 == a4 {
		a5 = f
		goto v
	}
	Fn58989(m, 1469781, 513838, 4460)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Y = 1
	goto g
as:
	*H(p.Add(a, base.MemoryEA32(m, u(f), 162, 164))) = h(T)
	*I(p.Add(a, v(u(f))+152)) = W
	fZ = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, f, i(132), 4))), base.Ui32(aN)))
	goto y
at:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn58989(m, 116002, 513838, 4056)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn58989(m, 207208, 513838, 3469)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn58989(m, 1469781, 513838, 4324)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	N = i(*B(p.Add(a, v(u(d))+21)))
	if u(N+-1) < 2 {
		goto az
	}
	if 7 < u(N) {
		goto i
	}
	if N == 5 {
		goto aA
	}
	if i(1)<<(uint(N)%32)&217 == 0 {
		goto i
	}
	Fn58989(m, 0, 513838, 4125)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*I(p.Add(a, v(u(c))+148)) = 4330
	*I(p.Add(a, v(u(c))+144)) = 513838
	gR = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, v(u(c))+96)) = gR
	Fn53641(m, x, c+96)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = base.AtomicLoad32_8u(m, d, i(20))
	cT = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), u(cT))
	cU = base.AtomicLoad32_8u(m, x, i(16))
	if cU != 1 {
		goto aB
	}
	cV = 0
	base.AtomicStore32_8(m, x, i(16), cV)
	cW = *I(p.Add(a, base.MemoryEA32(m, u(x), 4, 8)))
	Fn57688(m, cW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = 0
	cZ = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = cZ + 1
aB:
	if cS != 1 {
		goto u
	}
	c0 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(i(1))))
	goto w
am:
	x = d + 240
	goto z
al:
	cP = *I(p.Add(a, base.MemoryEA32(m, 0, 18406540, 18406544)))
	cQ = i(*B(p.Add(a, v(u(d))+23)))
	x = cP + cQ*9120 + 192
	goto z
a:
	return 0
j:
	bz = *J(p.Add(a, base.MemoryEA32(m, u(f), 96, 104)))
	if bz != 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+140)) = 4409
	*I(p.Add(a, v(u(c))+136)) = 513838
	g2 = *J(p.Add(a, v(u(c))+136))
	*J(p.Add(a, v(u(c))+24)) = g2
	Fn53641(m, f+240, c+24)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	am = i(*B(p.Add(a, v(u(f))+21)))
	if u(am+-1) < 2 {
		goto A
	}
	if am == 5 {
		goto A
	}
	if am == 0 {
		goto at
	}
	Fn58989(m, 1434845, 501420, 575)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 0, 513838, 4355)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if r == 1000 {
		goto c
	}
	if r == 10 {
		f = D
		goto j
	}
	if r == 1504 {
		goto w
	}
	goto i
az:
	c9 = *I(p.Add(a, v(u(l0))+20))
	if c9 != 3 {
		goto aC
	}
	da = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(i(1))))
	r = 1504
	D = d
	goto f
aA:
	c2 = i(*B(p.Add(a, v(u(l0))+8)))
	if c2 != 1 {
		f = d
		goto j
	}
	c3 = base.AtomicLoad32_8u(m, d, i(20))
	if c3 == 0 {
		f = d
		goto j
	}
	c4 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(i(1))))
	*J(p.Add(a, v(u(c))+152)) = 100000
	c5 = m.G0
	y = c5 - 16
	m.G0 = y
	au = *J(p.Add(a, base.MemoryEA32(m, u(c+152), 0, 8)))
	if au < 1 {
		goto B
	}
	bl = base.I64_div_u_s(au, j(1000000000))
	*J(p.Add(a, base.MemoryEA32(m, u(y), 0, 8))) = bl
	gS = bl*3294967296 + au
	*U(p.Add(a, base.MemoryEA32(m, u(y), 8, 12))) = u(gS)
	c6 = m.G1
aD:
	c7 = Fn9094(m, y, y)
	a = m.M
	if c7 != -1 {
		goto B
	}
	c8 = *I(p.Add(a, base.MemoryEA32(m, u(c6+28), 0, 4)))
	if c8 == 27 {
		goto aD
	}
B:
	m.G0 = y + 16
	r = 1000
	D = d
	goto f
aC:
	db = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	if 1 < u(db) {
		goto aE
	}
	dc = base.AtomicLoad32_8u(m, d, i(20))
	if dc == 0 {
		goto aF
	}
aE:
	dd = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(i(1))))
	*J(p.Add(a, v(u(c))+152)) = 100000
	de = m.G0
	z = de - 16
	m.G0 = z
	av = *J(p.Add(a, base.MemoryEA32(m, u(c+152), 0, 8)))
	if av < 1 {
		goto C
	}
	bm = base.I64_div_u_s(av, j(1000000000))
	*J(p.Add(a, base.MemoryEA32(m, u(z), 0, 8))) = bm
	gT = bm*3294967296 + av
	*U(p.Add(a, base.MemoryEA32(m, u(z), 8, 12))) = u(gT)
	df = m.G1
aG:
	dg = Fn9094(m, z, z)
	a = m.M
	if dg != -1 {
		goto C
	}
	dh = *I(p.Add(a, base.MemoryEA32(m, u(df+28), 0, 4)))
	if dh == 27 {
		goto aG
	}
C:
	m.G0 = z + 16
	r = 1000
	D = d
	goto f
aF:
	di = *I(p.Add(a, v(u(l0))+44))
	e = Fn53650(m, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 332, 336))) = 3962
	*I(p.Add(a, v(u(c))+328)) = 513838
	dk = *I(p.Add(a, v(u(l0))+44))
	gU = *J(p.Add(a, v(u(c))+328))
	*J(p.Add(a, v(u(c))+88)) = gU
	Fn52839(m, dk+32, c+88)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto d
	}
	dm = *I(p.Add(a, u(l0)))
	bn = *J(p.Add(a, base.MemoryEA32(m, u(dm), 0, 8)))
	dn = *I(p.Add(a, v(u(l0))+44))
	ak = *I(p.Add(a, base.MemoryEA32(m, u(dn), 252, 256)))
	Fn52871(m, c+152, ak+16, c+320)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto d
	}
	aR = c + 48
	aw = *J(p.Add(a, v(u(c))+160))
	bo = 0
	F = 4294967295
	t = 32
	aa = bn&F*1048577 + j(v(bn)>>(uint(t)%64)) ^ 1653893711
	bp = j(v(aa) >> (uint(t) % 64))
	bq = j(v(aw) >> (uint(t) % 64))
	br = aa & F
	bs = aw & F
	bt = br * bs
	bu = j(v(bt)>>(uint(t)%64)) + br*bq
	bv = bu&F + bp*bs
	*J(p.Add(a, base.MemoryEA32(m, u(aR), 8, 16))) = bo*aw + bo*aa + bp*bq + j(v(bu)>>(uint(t)%64)) + j(v(bv)>>(uint(t)%64))
	*J(p.Add(a, u(aR))) = bv<<(uint(t)%64) | bt&F
	dp = *I(p.Add(a, base.MemoryEA32(m, u(ak), 48, 52)))
	dq = *I(p.Add(a, v(u(ak))+44))
	ax = *J(p.Add(a, v(u(c))+152))
	gV = *J(p.Add(a, v(u(c))+56))
	bw = aa - ax*gV
	if v(bw) < v(ax) {
		goto aH
	}
	bx = ax
aI:
	aS = dp + (dq+-1)&base.I32_wrap_i64(bw-bx)*72
	*I(p.Add(a, v(u(l0))+48)) = aS
	*I(p.Add(a, v(u(c))+156)) = 3967
	*I(p.Add(a, v(u(c))+152)) = 513838
	gW = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, v(u(c))+80)) = gW
	Fn58611(m, aS, 0, c+80)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto d
	}
	ds = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+324)) = 3974
	*I(p.Add(a, v(u(c))+320)) = 513838
	gX = *J(p.Add(a, v(u(c))+320))
	*J(p.Add(a, v(u(c))+72)) = gX
	aT = e + 240
	Fn53641(m, aT, c+72)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+316)) = 3976
	*I(p.Add(a, v(u(c))+312)) = 513838
	du = *I(p.Add(a, v(u(l0))+44))
	gY = *J(p.Add(a, v(u(c))+312))
	*J(p.Add(a, v(u(c))+64)) = gY
	Fn53641(m, du+192, c+64)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto d
	}
	dw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	if dw != 0 {
		goto aJ
	}
	dx = base.AtomicLoad32_8u(m, d, i(20))
	if dx == 0 {
		goto aK
	}
aJ:
	O = *I(p.Add(a, v(u(l0))+44))
	dy = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(192), 4))), u(dy))
	dz = base.AtomicLoad32_8u(m, O, i(208))
	if dz != 1 {
		goto aL
	}
	dA = 0
	base.AtomicStore32_8(m, O, i(208), dA)
	dB = *I(p.Add(a, base.MemoryEA32(m, u(O), 196, 200)))
	Fn57688(m, dB)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = 0
	dE = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = dE + 1
aL:
	P = *I(p.Add(a, v(u(l0))+44))
	dF = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, P, i(32), 4))), u(dF))
	dG = base.AtomicLoad32_8u(m, P, i(60))
	if dG != 1 {
		goto aM
	}
	dH = 0
	base.AtomicStore32_8(m, P, i(60), dH)
	dI = *I(p.Add(a, base.MemoryEA32(m, u(P), 36, 40)))
	Fn57688(m, dI)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = 0
	dL = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = dL + 1
aM:
	g = *I(p.Add(a, v(u(l0))+48))
	dM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if dM != 0 {
		goto aN
	}
	dN = 0
	base.AtomicStore32_8(m, g, i(5), dN)
aN:
	dO = 0
	dP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if dP == dO {
		goto aO
	}
	dQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if dQ != -268435456 {
		goto aP
	}
aO:
	aU = 536870912
	dR = 0
	dS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(aU)))
	if dS+aU <= dR {
		goto ay
	}
	dT = base.AtomicLoad32_8u(m, g, i(4))
	if dT != 1 {
		goto l
	}
	dU = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, g, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	dV = *I(p.Add(a, base.MemoryEA32(m, u(g), 24, 28)))
	Fn57688(m, dV)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = 0
	dY = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = dY + 1
l:
	d3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(240), 4))), u(d3))
	d4 = base.AtomicLoad32_8u(m, e, i(256))
	if d4 != 1 {
		goto aQ
	}
	d5 = 0
	base.AtomicStore32_8(m, e, i(256), d5)
	d6 = *I(p.Add(a, base.MemoryEA32(m, u(e), 244, 248)))
	Fn57688(m, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = 0
	d9 = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = d9 + 1
aQ:
	Fn53643(m, e)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	r = 1000
	D = d
	goto f
d:
	goto a
aH:
	bx = 0
	goto aI
aK:
	Fn53753(m, d, e)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), u(Q))
	*B(p.Add(a, base.MemoryEA32(m, u(e), 228, 229))) = b(Q)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), u(Q))
	gZ = 281479271677952
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(200), 8))), v(gZ))
	ec = *I(p.Add(a, v(u(e))+80))
	if ec == Q {
		goto ax
	}
	aV = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4))), u(aV))
	ed = i(*B(p.Add(a, v(u(e))+21)))
	if ed == aV {
		goto aR
	}
	Fn54928(m, d, e)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
aR:
	ef = 5
	*B(p.Add(a, v(u(e))+21)) = b(ef)
	Fn53651(m, e, 0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+44))
	eh = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(32), 4))), u(eh))
	ei = base.AtomicLoad32_8u(m, R, i(60))
	if ei != 1 {
		goto aS
	}
	ej = 0
	base.AtomicStore32_8(m, R, i(60), ej)
	ek = *I(p.Add(a, base.MemoryEA32(m, u(R), 36, 40)))
	Fn57688(m, ek)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = 0
	en = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = en + 1
aS:
	eo = 1
	base.AtomicStore32_8(m, e, i(20), eo)
	by = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(c))+40)) = by
	*J(p.Add(a, v(u(c))+152)) = by
	n = e + 112
	Fn58611(m, n, 0, c+40)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+48))
	eq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if eq != 0 {
		goto aT
	}
	er = 0
	base.AtomicStore32_8(m, l, i(5), er)
aT:
	es = 0
	et = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if et == es {
		goto aU
	}
	eu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if eu != -268435456 {
		goto aV
	}
aU:
	aW = 536870912
	ev = 0
	ew = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(aW)))
	if ew+aW <= ev {
		goto aw
	}
	ex = base.AtomicLoad32_8u(m, l, i(4))
	if ex != 1 {
		goto m
	}
	ey = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ez = *I(p.Add(a, base.MemoryEA32(m, u(l), 24, 28)))
	Fn57688(m, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = 0
	eC = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = eC + 1
m:
	S = *I(p.Add(a, v(u(l0))+44))
	eH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, S, i(192), 4))), u(eH))
	eI = base.AtomicLoad32_8u(m, S, i(208))
	if eI != 1 {
		goto aW
	}
	eJ = 0
	base.AtomicStore32_8(m, S, i(208), eJ)
	eK = *I(p.Add(a, base.MemoryEA32(m, u(S), 196, 200)))
	Fn57688(m, eK)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = 0
	eN = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = eN + 1
aW:
	g0 = *J(p.Add(a, v(u(e))+96))
	eO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(240), 4))), u(eO))
	eP = base.AtomicLoad32_8u(m, e, i(256))
	if eP != 1 {
		goto aX
	}
	eQ = 0
	base.AtomicStore32_8(m, e, i(256), eQ)
	eR = *I(p.Add(a, base.MemoryEA32(m, u(e), 244, 248)))
	Fn57688(m, eR)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = 0
	eU = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = eU + 1
aX:
	eV = *I(p.Add(a, v(u(l0))+44))
	eW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, eV, i(264), 4))), base.Ui32(i(1))))
	Fn53709(m, d)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto b
	}
	eY = Fn53746(m, e, 0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto av
	}
	e0 = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18416392, 18416393))))
	if e0 != 0 {
		goto D
	}
	if g0 != 0 {
		goto D
	}
	e1 = *I(p.Add(a, u(l0)))
	e2 = *I(p.Add(a, v(u(l0))+4))
	Fn56623(m, e, e1, e2, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
D:
	*I(p.Add(a, v(u(c))+156)) = 4069
	*I(p.Add(a, v(u(c))+152)) = 513838
	g1 = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, v(u(c))+32)) = g1
	Fn53641(m, aT, c+32)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aX = 0
	base.AtomicStore32_8(m, e, i(20), aX)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(240), 4))), u(aX))
	e5 = base.AtomicLoad32_8u(m, e, i(256))
	if e5 != 1 {
		goto aY
	}
	e6 = 0
	base.AtomicStore32_8(m, e, i(256), e6)
	e7 = *I(p.Add(a, base.MemoryEA32(m, u(e), 244, 248)))
	Fn57688(m, e7)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = 0
	fa = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = fa + 1
aY:
	fb = *I(p.Add(a, v(u(l0))+44))
	fc = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, fb, i(264), 4))), base.Ui32(i(1))))
	fd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if fd != 0 {
		goto aZ
	}
	fe = 0
	base.AtomicStore32_8(m, e, i(117), fe)
aZ:
	ff = 0
	fg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if fg == ff {
		goto a0
	}
	fh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if fh != -268435456 {
		goto a1
	}
a0:
	aY = 536870912
	fi = 0
	fj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(aY)))
	if fj+aY <= fi {
		goto au
	}
	aZ = 10
	fk = base.AtomicLoad32_8u(m, e, i(116))
	if fk != 1 {
		al = aZ
		goto E
	}
	fl = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, e, i(116), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	fm = *I(p.Add(a, v(u(e))+136))
	Fn57688(m, fm)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = 0
	fp = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = fp + 1
	al = aZ
E:
	r = al
	D = e
	goto f
aP:
	dZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if dZ == -536870912 {
		goto a2
	}
	d0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if d0 != -805306368 {
		goto a3
	}
a2:
	d1 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(i(536870912))))
	goto l
a3:
	d2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(i(1))))
	goto l
aV:
	eD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if eD == -536870912 {
		goto a4
	}
	eE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if eE != -805306368 {
		goto a5
	}
a4:
	eF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(i(536870912))))
	goto m
a5:
	eG = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(i(1))))
	goto m
a1:
	fq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if fq == -536870912 {
		goto a6
	}
	fr = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if fr != -805306368 {
		goto a7
	}
a6:
	fs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(i(536870912))))
a8:
	al = 10
	goto E
a7:
	ft = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(i(1))))
	goto a8
k:
	fF = *I(p.Add(a, v(u(l0))+20))
	switch fF + -1 {
	case 0, 2:
		goto a9
	default:
	}
	Fn53743(m, f)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
a9:
	Fn53754(m, f)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = i(*B(p.Add(a, v(u(l0))+36)))
	if fI != 1 {
		goto ba
	}
	fJ = 1
	*B(p.Add(a, base.MemoryEA32(m, u(f), 228, 229))) = b(fJ)
ba:
	T = *I(p.Add(a, v(u(l0))+28))
	W = *I(p.Add(a, v(u(l0))+24))
	an = *I(p.Add(a, v(u(l0))+12))
	switch an + -4 {
	case 0:
		goto bb
	case 1, 2, 3:
		goto F
	case 4:
		Y = an
		goto g
	default:
	}
	if an != 1 {
		goto F
	}
	fK = 112
	a0 = f + fK
	fL = base.AtomicFence(m)
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(112), 4)))))
	if a1 < 1 {
		goto bc
	}
	X = a1
bd:
	ab++
	if ab&16383 == 0 {
		base.SpinRelax()
	}
	ao = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, a0, i(0), 4))), base.Ui32(X), base.Ui32(X+-1)))
	if ao == X {
		goto as
	}
	if 0 < ao {
		X = ao
		goto bd
	}
bc:
	bA = base.I64_extend_i32_u(T)<<32 | base.I64_extend_i32_u(W)
	*J(p.Add(a, v(u(c))+8)) = bA
	*J(p.Add(a, v(u(c))+152)) = bA
	Fn58609(m, a0, 0, c+8)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto y
A:
	g3 = *J(p.Add(a, v(u(f))+96))
	if g3 != 0 {
		goto be
	}
	g4 = Fn7923(m)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
	*J(p.Add(a, v(u(f))+96)) = g4
be:
	fy = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(240), 4))), u(fy))
	fz = base.AtomicLoad32_8u(m, f, i(256))
	if fz != 1 {
		goto k
	}
	fA = 0
	base.AtomicStore32_8(m, f, i(256), fA)
	fB = *I(p.Add(a, base.MemoryEA32(m, u(f), 244, 248)))
	Fn57688(m, fB)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = 0
	fE = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[10])) = fE + 1
	goto k
F:
	*I(p.Add(a, v(u(c))+156)) = T
	*I(p.Add(a, v(u(c))+152)) = W
	g6 = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, u(c))) = g6
	Fn58611(m, f+112, 0, c)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Y = 2
	goto g
bb:
	*I(p.Add(a, v(u(c))+156)) = T
	*I(p.Add(a, v(u(c))+152)) = W
	g5 = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, v(u(c))+16)) = g5
	Fn58614(m, f+112, 0, c+16)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	Y = 4
	goto g
aq:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	goto a
V:
	a6 = *I(p.Add(a, v(u(l0))+40))
	if 99 < u(a6) {
		goto Y
	}
	*I(p.Add(a, v(u(l0))+40)) = a6 + 1
	goto c
e:
	m.ExcPending = 0
	m.G0 = c
	gF = Fn59017(m, A)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dY, c, dZ, bl, bm, bn, d0, ah, ai, aj, bo, bp, bq, br, bs, bt i
	var d1, ak, al, bu, bv, bw, bx, by, bz, bA, d2, bB, bC, bD, d3, d4 i
	var d5, d6, bE, bF, d7, d8, d9, bG, bH, r, ea, eb, bI, ec, bJ, ed i
	var bK, ee, bL, ef, bM, am, eg, bN, eh, ei, ej, ek, el, an, n, ao i
	var em, en, bO, eo, bP, ep, bQ, bR, bS, bT, d, eq, bU, ap, er, es i
	var et, aq, bV, L, bW, ar, eu, ev, as, at, g, au, bX, bY, bZ, av i
	var ew, ex, aw, ax, z, b0, b1, ay, b2, az, b3, aA, ey, ez, aB, aC i
	var N, b4, eA, eB, eC, eD, aD, aE, eE, eF, aF, eG, aG, eH, b5, eI i
	var b6, eJ, b7, eK, aH, eL, O, aI, eM, eN, b8, b9, eO, aJ, ca, aK i
	var s, cb, P, o, Q, aL, f, e, aM, eP, aN, cc, eQ, cd, R, eR i
	var T, eS, ce, cf, aO, cg, ch, aP, ci, aQ, cj, ck, cl, cm, aR, cn i
	var aS, co, aT, cp, cq, cr, cs, aU, ct, cu, cv, eT, eU, cw, A, cx i
	var W, cy, cz, cA, cB, cC, X, Y, q, cD, aV, cE, cF, cG, aW, cH i
	var eV, eW, eX, eY, aX, C, l, D, cI, cJ, aY, cK, cL, cM, t, aZ i
	var eZ, E, cN, cO, e0, e1, cP, a0, e2, cQ, Z, cR, cS, cT, a1, aa i
	var cU, a2, cV, e3, e4, a3, ab, a4, F, cW, e5, cX, cY, cZ, c0, c1 i
	var w, G, c2, c3, c4, c5, a5, a6, c6, c7, e6, c8, e7, e8, e9, fa i
	var fb, c9, da, a7, ac, x, fc, db, dc, dd, fd, de, fe, df, ff, a8 i
	var dg, dh, di, fg, dj, a9, ba, dk, fh, dl, dm, bb, y, bc, fi, dn i
	var do, fj, fk, fl, fm, dp, fn, fo, fp, dq, bd, fq, fr, fs, dr, ds i
	var be, dt, bf, ad, du, ft, fu, dv, fv, fw, fx, fy, fz, ae, fA, fB i
	var dw, fC, fD, fE, fF, fG, dx, fH, bg, dy, fI, fJ, fK, fL, fM, dz i
	var fN, dA, fO, dB, af, fP, bh, fQ, fR, fS, fT, fU, fV, fW, dC, fX i
	var fY, fZ, f0, f1, f2, f3, f4, f5, dD, dE, dF, bi, f6, dG, f7, bj i
	var dH, f8, f9, ga, ag, gb, dI, gc, gd, dJ, ge, dK, gf, dL, gg, dM i
	var bk, gh, dN, gi, gj, gk, gl, gm, gn, K, gp, gq, gr, gs, gt, gu i
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK i
	var dO, dP, dQ, dR i
	var dS, gL, gM, gN, dT, dU, gO, dV, gP, gQ, gR, gS, gT, gU, dW, gV j
	var gW, gX, gY, gZ, dX, g0, g1 j
	_, _, _, _, _ = ej, eo, fF, fS, gk
	dY = m.G0
	c = dY - 144
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = 0
	dS = Fn7923(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 42, 1))))
	if 0 <= bl {
		goto y
	}
	bm = i(*H(p.Add(a, v(u(l1))+24)))
	bn = 8
	if 3 <= u((bm<<(uint(bn)%32)|i(u(bm)>>(uint(bn)%32))+-17853)&65535) {
		goto z
	}
	d0 = 0
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459634, 1))))
	ai = l1 + 94
	aj = 11179860
	bo = 3
A:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if bp != bq {
		goto B
	}
	br = 1
	bs = bo + -1
	if bs != 0 {
		ai = ai + br
		aj = aj + br
		bo = bs
		goto A
	}
	bt = d0
C:
	if bt != 0 {
		goto D
	}
	gL = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 99, 8)))
	if gL != 30809885241667177 {
		goto E
	}
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 107, 1))))
	if 9 <= u(d1) {
		goto F
	}
	ak = l1 + 108
	al = 11179863
	bu = 12
G:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if bv != bw {
		goto H
	}
	bx = 1
	by = bu + -1
	if by != 0 {
		ak = ak + bx
		al = al + bx
		bu = by
		goto G
	}
	bz = 0
I:
	if bz != 0 {
		goto J
	}
	bA = l1 + 99
	d2 = i(*H(p.Add(a, v(u(l1))+54)))
	if d2 != 0 {
		goto K
	}
	bB = i(*H(p.Add(a, v(u(l1))+97)))
	bC = 8
	bD = (bB<<(uint(bC)%32) | i(u(bB)>>(uint(bC)%32))) & 65535
	if bD == 0 {
		goto g
	}
	d3 = *I(p.Add(a, k[11]))
	if (d3+-1)&(bA+bD) != 112 {
		goto g
	}
K:
	d4 = i(*H(p.Add(a, v(u(l1))+64)))
	if d4 != 0 {
		goto L
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if d6&4 != 0 {
		goto M
	}
	bE = 10
N:
	r = i(u(d5)>>(uint(bE)%32)) & 1023
h:
	ea = i(*B(p.Add(a, v(u(l1))+43)))
	eb = *I(p.Add(a, v(u(l2))+24))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	dO = bI<<5 + i(k[12])
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 4)))
	bJ = 1
	*I(p.Add(a, u(dO))) = ec + bJ
	gM = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+64)) = gM
	*I(p.Add(a, v(u(c))+56)) = eb
	if ah&bJ == 0 {
		an = bI
		goto O
	}
	*I(p.Add(a, v(u(c))+52)) = 1027
	*I(p.Add(a, v(u(c))+48)) = 510303
	gN = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+24)) = gN
	Fn52839(m, 18459636, c+24)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bK = c + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bK
	Fn57754(m, c+76, bK, c+136)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bL = *I(p.Add(a, v(u(c))+76))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 32, 4)))
	bM = 1
	*I(p.Add(a, v(u(bL))+32)) = ef + bM
	am = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, am, i(18459636), 4))), u(am))
	eg = base.AtomicLoad32_8u(m, am, i(18459664))
	if eg != bM {
		goto P
	}
	bN = 0
	base.AtomicStore32_8(m, bN, i(18459664), bN)
	eh = *I(p.Add(a, base.MemoryEA(m, 0, 18459640, 4)))
	Fn57688(m, eh)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = 0
	ek = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[10])) = ek + 1
P:
	el = i(*B(p.Add(a, v(u(l0))+9)))
	an = el
O:
	if an == 0 {
		goto d
	}
	n = bl&255<<8&32512 | ea + -2
	ao = n << 1
	if u(i(512)<<(uint(an)%32)) <= u(ao) {
		goto d
	}
	em = 0
	en = i(*B(p.Add(a, k[13])))
	if en&2 == em {
		goto i
	}
	bO = 0
	eo = 18450232
	dT = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bO, i(18450232), 8)))))
	dU = dT + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bO, i(18450232), 8))), v(dU))
	gO = *J(p.Add(a, k[14]))
	if dT < gO {
		goto i
	}
	*J(p.Add(a, k[14])) = dU
i:
	bP = 0
	ep = *I(p.Add(a, k[11]))
	bQ = i(*B(p.Add(a, v(u(l0))+9)))
	if bQ != 0 {
		goto Q
	}
	bR = bP
R:
	bS = r*6 + ao + ep<<2 + bR + 262146
	if bS != 0 {
		goto S
	}
	bT = 64
T:
	d = Fn59055(m, bP, bT, 0)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if d == 0 {
		goto U
	}
	bU = d + 16
	dV = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8))) = dV
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = dV
	ap = d + 24
	er = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = er
	*I(p.Add(a, u(bU))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	es = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ap, i(0), 4)))))
	et = es + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ap, i(0), 4))), u(et))
U:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 40, 4)))
	L = n << 2
	bW = (L + 7) & -8
	gP = j(*U(p.Add(a, v(u(aq))+28)))
	if v(base.I64_extend_i32_u(bV)+base.I64_extend_i32_u(bW)) <= v(gP) {
		as = aq
		at = bV
		goto j
	}
	ar = Fn59052(m, d, L)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if ar != 0 {
		goto V
	}
	g = 0
W:
	if L == 0 {
		goto X
	}
	base.MemoryFill(m, g, i(0), L)
X:
	au = *I(p.Add(a, v(u(d))+20))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	bY = r << 1
	bZ = (bY + 9) & 4088
	gQ = j(*U(p.Add(a, v(u(au))+28)))
	if v(base.I64_extend_i32_u(bX)+base.I64_extend_i32_u(bZ)) <= v(gQ) {
		aw = au
		ax = bX
		goto k
	}
	av = Fn59052(m, d, bY+2)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if av != 0 {
		goto Y
	}
	z = 0
Z:
	b0 = i(*B(p.Add(a, v(u(l0))+9)))
	b1 = -94
	if b0 != 0 {
		goto aa
	}
	ay = b1
ab:
	b2 = (ay + 7) & -88
	az = *I(p.Add(a, v(u(d))+20))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 40, 4)))
	gR = j(*U(p.Add(a, v(u(az))+28)))
	if v(base.I64_extend_i32_u(b2)+base.I64_extend_i32_u(b3)) <= v(gR) {
		aB = az
		aC = b3
		goto l
	}
	aA = Fn59052(m, d, ay)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if aA != 0 {
		goto ac
	}
	N = 0
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = d
	*I(p.Add(a, v(u(c))+112)) = 23864
	*I(p.Add(a, v(u(c))+108)) = 23865
	b4 = i(*B(p.Add(a, v(u(l0))+9)))
	eA = 0
	eB = *I(p.Add(a, k[15]))
	eC = Fn66511(m, c+76, l3, 8, eB, 9, eA, 1068516, 56)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != 0 {
		goto ae
	}
	*I(p.Add(a, v(u(c))+88)) = N
	if b4 != 0 {
		goto af
	}
	aD = 0
ag:
	aE = aD + -95
	*I(p.Add(a, v(u(c))+92)) = aE
	eE = i(*H(p.Add(a, v(u(l1))+64)))
	if eE == 0 {
		goto ah
	}
	aK = 6
	s = -1
m:
	cb = aK * n
	if u(aE) <= u(cb+6) {
		goto b
	}
	*I(p.Add(a, v(u(c))+92)) = aE - cb
	if r != 0 {
		goto ai
	}
	t = z
	aZ = 0
n:
	if s != -1 {
		E = aZ
		goto aj
	}
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	E = eZ & 1023
aj:
	if 127 < u(E) {
		goto ak
	}
	cN = t + 1
	cO = E
al:
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(cO)
	*I(p.Add(a, v(u(c))+76)) = z
	*I(p.Add(a, v(u(c))+80)) = cN - z
	e0 = Fn66518(m, c+76, 3)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 != 0 {
		goto b
	}
	cP = N + aD
	a0 = 0
	e2 = i(*H(p.Add(a, v(u(l1))+64)))
	if e2 == a0 {
		a1 = a0
		aa = a0
		goto o
	}
	cQ = 1
	Z = *I(p.Add(a, v(u(l1))+8))
	cR = 24
	cS = 65280
	cT = 8
	if Z<<(uint(cR)%32)|Z&cS<<(uint(cT)%32)|(i(u(Z)>>(uint(cT)%32))&cS|i(u(Z)>>(uint(cR)%32))) == -1 {
		goto am
	}
	a1 = 0
	aa = cQ
o:
	cU = cP + -94
	if s != 0 {
		goto an
	}
	a2 = -1
ao:
	cV = g + -8
	e3 = i(*B(p.Add(a, v(u(l1))+42)))
	e4 = i(*B(p.Add(a, v(u(l1))+43)))
	a3 = e3<<8&32512 | e4
	ab = 0
	a4 = bA
	F = cP + -96
	cW = a1
ap:
	e5 = 0
	cX = *I(p.Add(a, k[11]))
	cY = i(*H(p.Add(a, base.MemoryEA(m, v(u(a4+-2)), 0, 2))))
	cZ = 8
	c0 = (cY<<(uint(cZ)%32) | i(u(cY)>>(uint(cZ)%32))) & 65535
	c1 = (cX + -1) & (a4 + c0)
	if c0 != 0 {
		goto aq
	}
	w = e5
ar:
	if w == 112 {
		goto as
	}
	G = l1 + w
	c2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+-4)), 0, 2))))
	c3 = 8
	c4 = (c2<<(uint(c3)%32) | i(u(c2)>>(uint(c3)%32))) & 65535
	if u(c4) <= 15 {
		goto at
	}
	c5 = i(u(c4) >> 3)
	if u(a3) <= u(c5) {
		goto au
	}
	if u(cX+-8) <= u(w) {
		goto av
	}
	if u(w) <= 119 {
		goto aw
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-5)), 0, 1))))
	if a5&15 == 0 {
		a6 = c1
		goto ax
	}
	a6 = w | 16384
ax:
	c6 = a5 & 32
	if c6 != 0 {
		goto ay
	}
	c7 = 240
az:
	if a5&c7 != cW {
		goto aA
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(F+1)), 0, 1))) = b(a6)
	e6 = i(u(a6|c6<<10) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(e6)
	if g == 0 {
		goto aB
	}
	c8 = cV + c5<<2
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	if e7 != 0 {
		goto aC
	}
	*I(p.Add(a, u(c8))) = G
aB:
	e8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-3)), 0, 1))))
	if aa == e8&7 {
		ab = ab + 1
		a4 = G
		F = F + -2
		cW = 0
		goto ap
	}
	Fn58989(m, 103543, 510303, 505)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
y:
	Fn58989(m, 1435340, 510303, 962)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn58989(m, 1435925, 510303, 963)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn58989(m, 1446195, 510303, 973)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bt = bp - bq
	goto C
E:
	Fn58989(m, 1444662, 510303, 974)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn58989(m, 982474, 510303, 977)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn58989(m, 1446082, 510303, 979)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bz = bv - bw
	goto I
g:
	Fn58989(m, 863242, 510303, 982)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if bF&4096 != 0 {
		r = 1
		goto h
	}
	if bF&64 == 0 {
		goto aD
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	bH = i(u(d7) >> 13)
aE:
	r = bH & 1023
	goto h
M:
	bE = 20
	goto N
aD:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if d9&4 != 0 {
		goto aF
	}
	bG = 10
aG:
	bH = i(u(d8) >> (uint(bG) % 32))
	goto aE
aF:
	bG = 20
	goto aG
ae:
	Fn58989(m, 884031, 510303, 1062)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn58989(m, 884031, 510303, 1187)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn58989(m, 823759, 510303, 1153)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn58989(m, 252307, 510303, 535)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn58989(m, 569002, 510303, 526)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn58989(m, 103543, 510303, 520)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn58989(m, 569041, 510303, 519)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn58989(m, 252343, 510303, 517)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn58989(m, 764476, 510303, 516)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn58989(m, 569002, 510303, 500)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn58989(m, 315683, 510303, 491)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn58989(m, 771917, 510303, 477)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn58989(m, 823823, 510303, 476)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn58989(m, 252343, 510303, 475)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn58989(m, 764476, 510303, 474)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 144
	return K
aP:
	fU = Fn66512(m, c+76)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU != 0 {
		goto aH
	}
	fW = *I(p.Add(a, v(u(c))+92))
	dC = fW + 1
	if dC == 0 {
		goto aQ
	}
	fX = *I(p.Add(a, v(u(c))+88))
	base.MemoryFill(m, fX, i(0), dC)
aQ:
	fY = 0
	*B(p.Add(a, v(u(l0))+8)) = b(fY)
	fZ = *I(p.Add(a, v(u(c))+72))
	*H(p.Add(a, v(u(l0))+6)) = h(fZ)
	f0 = i(*H(p.Add(a, v(u(c))+96)))
	f1 = f0 + 94
	*H(p.Add(a, v(u(l0))+4)) = h(f1)
	f2 = *I(p.Add(a, u(l0)))
	gX = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f2)), 8, 8))) = gX
	f3 = *I(p.Add(a, u(l0)))
	f4 = i(*H(p.Add(a, v(u(l1))+24)))
	*H(p.Add(a, base.MemoryEA(m, v(u(f3)), 24, 2))) = h(f4)
	f5 = *I(p.Add(a, u(l0)))
	dD = 38
	base.MemoryCopy(m, f5+dD, l1+dD, i(56))
	dE = i(*B(p.Add(a, v(u(l0))+9)))
	dF = -94
	if dE != 0 {
		goto aR
	}
	bi = dF
aS:
	if bi == 0 {
		goto aT
	}
	f6 = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, f6+94, N, bi)
aT:
	dG = *I(p.Add(a, v(u(d))+20))
	Fn59059(m, d)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if dG == 0 {
		goto aU
	}
	bj = dG
aV:
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 8, 4)))
	Fn59057(m, d, bj)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if dH != 0 {
		bj = dH
		goto aV
	}
aU:
	if l4 == 0 {
		goto aW
	}
	Fn57756(m, l0, l1, l2, l4)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
aW:
	gY = Fn7923(m)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	ag = 1
	gb = i(*B(p.Add(a, v(u(l0))+9)))
	dI = gb << 5
	dQ = dI + i(k[16])
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 4)))
	*I(p.Add(a, u(dQ))) = gc + ag
	dR = dI + i(k[17])
	gZ = *J(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 8)))
	dX = base.I64_div_s(gY-dS, j(1000))
	*J(p.Add(a, u(dR))) = gZ + dX
	if ah&ag == 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+36)) = 1248
	*I(p.Add(a, v(u(c))+32)) = 510303
	g0 = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, u(c))) = g0
	Fn52839(m, 18459636, c)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dJ = c + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = dJ
	Fn57754(m, c+136, dJ, c+132)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 36, 4)))
	*I(p.Add(a, v(u(dK))+36)) = gf + 1
	dL = c + 56
	*I(p.Add(a, v(u(c))+132)) = dL
	Fn57754(m, c+136, dL, c+132)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	dM = *I(p.Add(a, v(u(c))+136))
	g1 = *J(p.Add(a, base.MemoryEA(m, v(u(dM)), 48, 8)))
	*J(p.Add(a, v(u(dM))+48)) = g1 + dX
	bk = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bk, i(18459636), 4))), u(bk))
	gh = base.AtomicLoad32_8u(m, bk, i(18459664))
	if gh != 1 {
		goto p
	}
	dN = 0
	base.AtomicStore32_8(m, dN, i(18459664), dN)
	gi = *I(p.Add(a, base.MemoryEA(m, 0, 18459640, 4)))
	Fn57688(m, gi)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = 0
	gl = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[10])) = gl + 1
p:
	gm = i(*H(p.Add(a, v(u(l1))+64)))
	if gm != 0 {
		K = ag
		goto c
	}
	Fn53986(m, l2)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	K = ag
	goto c
d:
	fJ = i(*H(p.Add(a, v(u(l1))+64)))
	if fJ != 0 {
		goto aX
	}
	Fn53989(m, l2)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
aX:
	gT = Fn7923(m)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = i(*B(p.Add(a, v(u(l0))+9)))
	dP = fM<<5 + i(k[17])
	gU = *J(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 8)))
	dW = base.I64_div_s(gT-dS, j(1000))
	*J(p.Add(a, u(dP))) = gU + dW
	dz = 0
	if ah&1 == dz {
		K = dz
		goto c
	}
	*I(p.Add(a, v(u(c))+44)) = 1178
	*I(p.Add(a, v(u(c))+40)) = 510303
	gV = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = gV
	Fn52839(m, 18459636, c+8)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dA = c + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = dA
	Fn57754(m, c+136, dA, c+132)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	gW = *J(p.Add(a, base.MemoryEA(m, v(u(dB)), 48, 8)))
	*J(p.Add(a, v(u(dB))+48)) = gW + dW
	af = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, af, i(18459636), 4))), u(af))
	fP = base.AtomicLoad32_8u(m, af, i(18459664))
	if fP != 1 {
		K = af
		goto c
	}
	bh = 0
	base.AtomicStore32_8(m, bh, i(18459664), bh)
	fQ = *I(p.Add(a, base.MemoryEA(m, 0, 18459640, 4)))
	Fn57688(m, fQ)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = 0
	fT = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[10])) = fT + 1
	K = bh
	goto c
Q:
	bR = i(512) << (uint(bQ) % 32)
	goto R
S:
	bT = bS
	goto T
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 40, 4))) = at + bW
	g = as + at
	goto W
V:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 40, 4)))
	as = ar
	at = ev
	goto j
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 4))) = ax + bZ
	z = aw + ax
	goto Z
Y:
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 4)))
	aw = av
	ax = ex
	goto k
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 40, 4))) = aC + b2
	N = aB + aC
	goto ad
aa:
	ay = i(j(i(512)<<(uint(b0)%32)) + j(b1))
	goto ab
ac:
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 40, 4)))
	aB = aA
	aC = ez
	goto l
af:
	aD = i(512) << (uint(b4) % 32)
	goto ag
ah:
	eF = i(*B(p.Add(a, v(u(l2))+32)))
	if eF&64 == 0 {
		aK = 2
		s = 0
		goto m
	}
	aF = *I(p.Add(a, v(u(l2))+20))
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 49, 1))))
	if eG&128 != 0 {
		goto aY
	}
	aG = -3
aZ:
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 52, 4)))
	b5 = i(u(eH)>>10) & 1023
	eI = i(*B(p.Add(a, v(u(l2))+32)))
	if eI&64 == 0 {
		goto a0
	}
	b6 = -1
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	b7 = eJ & 1023
	if b7 == 0 {
		aJ = b6
		goto e
	}
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 64, 4)))
	aH = 24
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	O = eL
	aI = 0
a1:
	eM = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+8)), 0, 2))))
	if eM&4095 != 0 {
		goto q
	}
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if eN != eK+aG*aH+b5*aH+aH {
		goto q
	}
	ca = aI
a2:
	aK = 15
	s = ca
	goto m
aY:
	aG = -2
	goto aZ
e:
	ca = aJ
	goto a2
a0:
	b9 = 0
	eO = Fn54283(m, l2, b5+1+aG, b9, b9)
	a = m.M
	aJ = eO
	goto e
q:
	b8 = aI + 1
	if b7 != b8 {
		O = O + 12
		aI = b8
		goto a1
	}
	aJ = b6
	goto e
b:
	fF = Fn66512(m, c+76)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	dx = *I(p.Add(a, v(u(d))+20))
	Fn59059(m, d)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if dx == 0 {
		goto d
	}
	bg = dx
a3:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 4)))
	Fn59057(m, d, bg)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if dy != 0 {
		bg = dy
		goto a3
	}
	goto d
ai:
	P = 0
	o = P
	Q = P
	aL = s
	f = P
	e = z
	aM = P
a4:
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	aN = eP + Q
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	cd = eQ & 256
	R = aN + 8
	eR = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	T = aN + 10
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	ce = eR | eS<<16
	cf = i(u(ce)>>12) & 1023
	if cf != 0 {
		goto a5
	}
	aO = i(u(cd) >> 8)
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 4)))
	if cg&16711680 != 0 {
		goto r
	}
	ch = cg & 255
	switch ch + -14 {
	case 0, 2:
		goto r
	case 1:
		aP = aO
		goto s
	default:
	}
	if ch != 5 {
		aP = aO
		goto s
	}
r:
	aP = aO | 126
s:
	if f != 0 {
		goto a6
	}
	cm = o
	aR = e
a7:
	*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))) = b(aP)
	cn = 1
	cA = cm + cn
	cB = aR + cn
a8:
	aX = cA
	C = 0
	l = cB
	D = aM
t:
	cI = Q + 12
	if r*12 != cI {
		o = aX
		Q = cI
		aL = aL + -1
		f = C
		e = l
		aM = D
		goto a4
	}
	if C != 0 {
		goto a9
	}
	t = l
	aZ = D
	goto n
u:
	if Q == 0 {
		goto v
	}
	if aL != 0 {
		goto v
	}
	if X != 0 {
		goto ba
	}
	aW = Y
	cH = q
bb:
	eV = i(*H(p.Add(a, u(R))))
	eW = i(*B(p.Add(a, u(T))))
	aX = aW
	C = i(u(eV|eW<<16)>>12) & 1023
	l = cH
	D = aW
	goto t
w:
	X = cC
	Y = o
	q = e
	goto u
a5:
	if cd == 0 {
		goto bc
	}
	aS = 0
	if f == aS {
		cC = aS
		goto w
	}
	if 769 <= u(f+cf) {
		goto bd
	}
	cC = f
	goto w
a6:
	ci = 1
	aQ = f << (uint(ci) % 32)
	cj = aQ | ci
	if 125 < u(aQ) {
		goto be
	}
	ck = cj
	cl = e + 1
bf:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ck)
	cm = o + 1
	aR = cl
	goto a7
be:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(cj)
	ck = i(u(aQ)>>8) | -128
	cl = e + 2
	goto bf
bc:
	if f != 0 {
		goto bg
	}
	cw = o
	A = e
	cx = ce
bh:
	W = i(u(cx)>>11) & 2046
	if 125 < u(W) {
		goto bi
	}
	cy = W
	cz = A + 1
bj:
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(cy)
	cA = cw + 1
	cB = cz
	goto a8
bd:
	co = 1
	aT = f << (uint(co) % 32)
	cp = aT | co
	if 125 < u(aT) {
		goto bk
	}
	cq = cp
	cr = e + 1
bl:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(cq)
	X = aS
	Y = o + 1
	q = cr
	goto u
bk:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(cp)
	cq = i(u(aT)>>8) | -128
	cr = e + 2
	goto bl
bg:
	cs = 1
	aU = f << (uint(cs) % 32)
	ct = aU | cs
	if 125 < u(aU) {
		goto bm
	}
	cu = ct
	cv = e + 1
bn:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(cu)
	eT = i(*H(p.Add(a, u(R))))
	eU = i(*B(p.Add(a, u(T))))
	cw = o + 1
	A = cv
	cx = eT | eU<<16
	goto bh
bm:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(ct)
	cu = i(u(aU)>>8) | -128
	cv = e + 2
	goto bn
bi:
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))) = b(W)
	cy = i(u(W)>>8) | -128
	cz = A + 2
	goto bj
v:
	eX = i(*H(p.Add(a, u(R))))
	eY = i(*B(p.Add(a, u(T))))
	aX = Y
	C = X + i(u(eX|eY<<16)>>12)&1023
	l = q
	D = aM
	goto t
ba:
	cD = 1
	aV = X << (uint(cD) % 32)
	cE = aV | cD
	if 125 < u(aV) {
		goto bo
	}
	cF = cE
	cG = q + 1
bp:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(cF)
	aW = Y + 1
	cH = cG
	goto bb
bo:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))) = b(cE)
	cF = i(u(aV)>>8) | -128
	cG = q + 2
	goto bp
a9:
	cJ = 1
	aY = C << (uint(cJ) % 32)
	cK = aY | cJ
	if 125 < u(aY) {
		goto bq
	}
	cL = l + 1
	cM = cK
br:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(cM)
	t = cL
	aZ = D
	goto n
bq:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))) = b(cK)
	cL = l + 2
	cM = i(u(aY)>>8) | -128
	goto br
ak:
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))) = b(E)
	cN = t + 2
	cO = i(u(E)>>8) | -128
	goto al
am:
	a1 = 16
	aa = cQ
	goto o
an:
	a2 = s
	goto ao
as:
	fa = i(*B(p.Add(a, v(u(l1))+44)))
	fb = i(*B(p.Add(a, v(u(l1))+45)))
	c9 = fa<<8 | fb
	if c9 == 0 {
		a9 = ab
		goto x
	}
	da = ab
	a7 = F
	ac = c9
bs:
	x = l1 + ac
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 1))))
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-3)), 0, 1))))
	dc = (fc<<8 | db) & 65535
	if u(dc) <= 15 {
		goto aO
	}
	dd = i(u(dc) >> 3)
	if u(a3) <= u(dd) {
		goto aN
	}
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-5)), 0, 1))))
	if fd != 0 {
		goto aM
	}
	if aa != db&7 {
		goto aL
	}
	de = 8
	fe = ac<<(uint(de)%32) | i(u(ac&65280)>>(uint(de)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 2))) = h(fe)
	if g == 0 {
		goto bt
	}
	df = cV + dd<<2
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 4)))
	if ff != 0 {
		goto aK
	}
	*I(p.Add(a, u(df))) = x
bt:
	a8 = da + 1
	dg = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+-2)), 0, 2))))
	dh = 8
	di = (dg<<(uint(dh)%32) | i(u(dg)>>(uint(dh)%32))) & 65535
	if di == 0 {
		a9 = a8
		goto x
	}
	fg = *I(p.Add(a, k[11]))
	dj = (fg + -1) & (x + di)
	if dj != 0 {
		da = a8
		a7 = a7 + -2
		ac = dj
		goto bs
	}
	a9 = a8
x:
	if a9+2 != a3 {
		goto aJ
	}
	ba = l1 + 120
	*I(p.Add(a, v(u(c))+76)) = ba
	if n != 0 {
		goto bu
	}
	ae = ba
f:
	fA = i(*B(p.Add(a, v(u(l1))+40)))
	fB = i(*B(p.Add(a, v(u(l1))+41)))
	dw = fA<<8 | fB + (l1 - ae)
	*I(p.Add(a, v(u(c))+80)) = dw
	fC = *I(p.Add(a, k[11]))
	if u(fC+-128) < u(dw) {
		goto aI
	}
	fD = Fn66518(m, c+76, 4)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD == 1 {
		goto aP
	}
	goto b
aq:
	w = c1
	goto ar
ay:
	c7 = 208
	goto az
bu:
	dk = cU - ao
	fh = i(*H(p.Add(a, v(u(l1))+64)))
	if fh == 0 {
		goto bv
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = d
	dl = 0
	dm = n
	bb = g
bw:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = 613
	y = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	*I(p.Add(a, v(u(c))+136)) = 510303
	gS = *J(p.Add(a, v(u(c))+136))
	*J(p.Add(a, v(u(c))+16)) = gS
	bc = Fn59087(m, y, l2, dl, -1, c+16, c+132)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	dn = y + -5
	do = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+80)) = dn - do
	if dn == do {
		goto bx
	}
	fj = Fn66518(m, c+76, 0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj != 0 {
		goto b
	}
bx:
	*I(p.Add(a, v(u(c))+76)) = y
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(bc+fl<<2)), 8, 4)))
	dp = fm&268435455 + -4
	*I(p.Add(a, v(u(c))+80)) = dp
	if dp == 0 {
		dq = y
		goto by
	}
	fn = Fn66518(m, c+76, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn != 0 {
		goto b
	}
	fp = *I(p.Add(a, v(u(c))+76))
	dq = fp
by:
	bd = 4
	fq = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 1))))
	fr = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-3)), 0, 1))))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dk-i(u(fq<<8|fr)>>1)&32764+bd)), 0, 4))) = fs
	dr = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = dr + bd
	ds = dm + -1
	if ds != 0 {
		dl = bc
		dm = ds
		bb = bb + bd
		goto bw
	}
	ae = dr + 4
	goto f
bv:
	if a2 != -1 {
		goto bz
	}
	be = ba
	dt = n
	bf = g
bA:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	du = ad + -5
	*I(p.Add(a, v(u(c))+80)) = du - be
	if du == be {
		goto bB
	}
	ft = Fn66518(m, c+76, 0)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft != 0 {
		goto b
	}
bB:
	*I(p.Add(a, v(u(c))+76)) = ad
	dv = dt + -1
	if dv != 0 {
		be = ad
		dt = dv
		bf = bf + 4
		goto bA
	}
	ae = ad
	goto f
bz:
	fv = i(*B(p.Add(a, v(u(l1))+54)))
	fw = i(*B(p.Add(a, v(u(l1))+55)))
	fx = Fn57755(m, c+76, g, n, l2, c+72, a2, cU-(fv<<9|fw<<1), dk, d)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx != 0 {
		goto b
	}
	fz = *I(p.Add(a, v(u(c))+76))
	ae = fz
	goto f
aR:
	bi = i(j(i(512)<<(uint(dE)%32)) + j(dF))
	goto aS
}
func Fn61223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, cv, fM, fN, e, fO, k, l, n, U, g, c, cw, fP, fQ, cx i
	var fR, fS, cy, cz, cA, cB, cC, bB, cD, cE, cF, cG, cH, cI, cJ, fT i
	var fU, cK, bC, bD, cL, cM, cN, fV, fW, cO, cP, cQ, cR, cS, bE, cT i
	var cU, cV, cW, cX, cY, cZ, c0, fX, fY, c1, bF, bG, c2, c3, c4, fZ i
	var f0, c5, ab, c6, c7, c8, c9, da, db, bH, dc, dd, de, df, dg, ac i
	var dh, di, dj, dk, f1, f2, dl, ad, ae, dm, dn, do, dp, dq, dr, ds i
	var f3, f4, dt, af, du, dv, dw, dx, dy, dz, bI, dA, dB, ag, dC, dD i
	var dE, ah, dF, dG, dH, dI, f5, f6, dJ, ai, aj, dK, dL, dM, dN, dO i
	var dP, P, dQ, dR, dS, f7, f8, dT, dU, dV, dW, dX, f9, ga, dY, gb i
	var gc, dZ, bJ, bK, d0, bL, bM, bN, Q, d1, gd, ge, d2, bO, d3, gf i
	var gg, d4, bP, gh, gi, d5, bQ, bR, d6, ak, al, d7, gj, bS, gk, gl i
	var gm, R, gn, d8, gp, gq, d9, gr, gs, gt, gu, gv, ea, eb, ec, ed i
	var bT, bU, bV, T, gw, ee, gx, gy, ef, eg, gz, gA, gB, eh, gC, gD i
	var ei, bW, bX, ej, am, an, ek, gE, bY, gF, gG, gH, el, ao, ap, aq i
	var ar, as, gI, gJ, em, en, eo, ep, bZ, b0, b1, eq, at, au, av, aw i
	var er, ax, es, gK, gL, et, b2, b3, eu, V, W, ev, gM, ew, gN, ay i
	var gO, gP, gQ, gR, ex, az, aA, aB, aC, aD, gS, gT, ey, ez, eA, eB i
	var b4, b5, b6, eC, aE, aF, aG, aH, eD, aI, eE, gU, gV, eF, b7, b8 i
	var eG, X, Y, eH, gW, eI, gX, aJ, gY, gZ, g0, g1, eJ, g2, g3, eK i
	var eL, b9, eM, g4, g5, eN, eO, eP, g6, g7, eQ, eR, ca, eS, g8, g9 i
	var eT, eU, eV, aK, aL, aM, aN, aO, ha, hb, eW, eX, eY, eZ, cb, e0 i
	var aP, aQ, aR, aS, aT, hc, hd, e1, e2, Z, aa, cc, he, e3, hf, e4 i
	var hg, hh, hi, hj, e5, hk, hl, e6, e7, cd, e8, hm, hn, e9, fa, o i
	var fb, fc, aU i
	var y, aV, aW, aX, aY, aZ, a0, a1, z, fd, fe, ce, cf, A, a2, a3 j
	var a4, a5, a6, a7, a8, ff, C, fg, cg, ch, q, r, fh, ho, fi, hp j
	var fj, hq, fk, hr, fl, hs, fm, ht, hu, fn, hv, hw, hx, hy, hz, hA j
	var hB, D, a9, ba, bb, bc, bd, be, bf, E, fo, fp, ci, cj, F, bg j
	var bh, bi, bj, bk, bl, bm, fq, G, fr, ck, cl, s, t, fs, hC, ft j
	var hD, fu, hE, fv, hF, fw, hG, fx, hH, hI, fy, hJ, hK, hL, hM, hN j
	var hO, hP, K, bn, bo, bp, bq, br, bs, bt, L, fz, fA, N, bu, bv j
	var bw, bx, by, bz, bA, O, w, x, fB, hQ, fC, hR, fD, hS, fE, hT j
	var fF, hU, fG, hV, fH, hW, hX, hY, hZ, h0, h1, h2, h3 j
	var cm, cn, fI, fJ, co, cp f
	var cq, cr, fK, fL, cs, ct d
	cu = 0
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if -1 < cv {
		e = cu
		goto d
	}
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(fM)), 300, 4)))
	e = fN
d:
	if l4 < 1 {
		aU = cu
		goto b
	}
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	k = l2 + cv&255<<8&32512 + fO
	l = l2 + e + 2
	n = l + l4
	U = l1
	g = 0
	c = l3
	cw = l4
e:
	fP = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 21, 1))))
	if fP != 0 {
		goto f
	}
	fQ = i(*H(p.Add(a, v(u(U))+16)))
	cx = i(*B(p.Add(a, v(u(U))+20)))
	switch cx {
	case 0:
		aU = cx
		goto b
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 8:
		goto l
	case 9:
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
	}
f:
	aU = 1
b:
	return aU
a:
	fb = 0
	fc = cw - fQ<<1
	if fb < fc {
		U = U + 56
		g = o + g
		c = c + o
		cw = fc
		goto e
	}
	aU = fb
	goto b
c:
	o = 16
	goto a
k:
	e5 = l + g
	K = *J(p.Add(a, base.MemoryEA(m, v(u(e5)), 8, 8)))
	bn = 8
	bo = 4278190080
	bp = 24
	bq = 16711680
	br = 40
	bs = 65280
	bt = 56
	L = *J(p.Add(a, u(e5)))
	if e != 0 {
		e6 = e
		goto s
	}
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(hk)), 296, 4)))
	e6 = hl
s:
	fz = K<<(uint(bt)%64) | K&bs<<(uint(br)%64) | (K&bq<<(uint(bp)%64) | K&bo<<(uint(bn)%64)) | (j(v(K)>>(uint(bn)%64))&bo | j(v(K)>>(uint(bp)%64))&bq | (j(v(K)>>(uint(br)%64))&bs | j(v(K)>>(uint(bt)%64))))
	fA = L<<(uint(bt)%64) | L&bs<<(uint(br)%64) | (L&bq<<(uint(bp)%64) | L&bo<<(uint(bn)%64)) | (j(v(L)>>(uint(bn)%64))&bo | j(v(L)>>(uint(bp)%64))&bq | (j(v(L)>>(uint(br)%64))&bs | j(v(L)>>(uint(bt)%64))))
	e7 = n + e6
	if u(k) <= u(e7) {
		w = fz
		x = fA
		goto t
	}
	cd = e7
	cq = base.F64_reinterpret_i64(fz)
	cr = base.F64_reinterpret_i64(fA)
u:
	e8 = cd + g
	N = *J(p.Add(a, base.MemoryEA(m, v(u(e8)), 8, 8)))
	bu = 56
	bv = 65280
	bw = 40
	bx = 16711680
	by = 24
	bz = 4278190080
	bA = 8
	fK = base.F64_reinterpret_i64(N<<(uint(bu)%64) | N&bv<<(uint(bw)%64) | (N&bx<<(uint(by)%64) | N&bz<<(uint(bA)%64)) | (j(v(N)>>(uint(bA)%64))&bz | j(v(N)>>(uint(by)%64))&bx | (j(v(N)>>(uint(bw)%64))&bv | j(v(N)>>(uint(bu)%64)))))
	O = *J(p.Add(a, u(e8)))
	fL = base.F64_reinterpret_i64(O<<(uint(bu)%64) | O&bv<<(uint(bw)%64) | (O&bx<<(uint(by)%64) | O&bz<<(uint(bA)%64)) | (j(v(O)>>(uint(bA)%64))&bz | j(v(O)>>(uint(by)%64))&bx | (j(v(O)>>(uint(bw)%64))&bv | j(v(O)>>(uint(bu)%64)))))
	if e != 0 {
		e9 = e
		goto v
	}
	hm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	hn = *I(p.Add(a, base.MemoryEA(m, v(u(hm)), 296, 4)))
	e9 = hn
v:
	if base.F64_lt(cq, fK) != 0 {
		goto w
	}
	cs = cq
x:
	if base.F64_gt(cr, fL) != 0 {
		goto y
	}
	ct = cr
z:
	fa = cd + l4 + e9
	if u(fa) < u(k) {
		cd = fa
		cq = cs
		cr = ct
		goto u
	}
	w = base.I64_reinterpret_f64(cs)
	x = base.I64_reinterpret_f64(ct)
t:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(w)
	*B(p.Add(a, v(u(c))+7)) = b(x)
	fB = 8
	hQ = j(v(w) >> (uint(fB) % 64))
	*B(p.Add(a, v(u(c))+14)) = b(hQ)
	fC = 16
	hR = j(v(w) >> (uint(fC) % 64))
	*B(p.Add(a, v(u(c))+13)) = b(hR)
	fD = 24
	hS = j(v(w) >> (uint(fD) % 64))
	*B(p.Add(a, v(u(c))+12)) = b(hS)
	fE = 32
	hT = j(v(w) >> (uint(fE) % 64))
	*B(p.Add(a, v(u(c))+11)) = b(hT)
	fF = 40
	hU = j(v(w) >> (uint(fF) % 64))
	*B(p.Add(a, v(u(c))+10)) = b(hU)
	fG = 48
	hV = j(v(w) >> (uint(fG) % 64))
	*B(p.Add(a, v(u(c))+9)) = b(hV)
	fH = 56
	hW = j(v(w) >> (uint(fH) % 64))
	*B(p.Add(a, v(u(c))+8)) = b(hW)
	hX = j(v(x) >> (uint(fB) % 64))
	*B(p.Add(a, v(u(c))+6)) = b(hX)
	hY = j(v(x) >> (uint(fC) % 64))
	*B(p.Add(a, v(u(c))+5)) = b(hY)
	hZ = j(v(x) >> (uint(fD) % 64))
	*B(p.Add(a, v(u(c))+4)) = b(hZ)
	h0 = j(v(x) >> (uint(fE) % 64))
	*B(p.Add(a, v(u(c))+3)) = b(h0)
	h1 = j(v(x) >> (uint(fF) % 64))
	*B(p.Add(a, v(u(c))+2)) = b(h1)
	h2 = j(v(x) >> (uint(fG) % 64))
	*B(p.Add(a, v(u(c))+1)) = b(h2)
	h3 = j(v(x) >> (uint(fH) % 64))
	*B(p.Add(a, u(c))) = b(h3)
	goto c
j:
	eV = l + g
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 4, 4)))
	aL = 8
	aM = 65280
	aN = 24
	aO = *I(p.Add(a, u(eV)))
	if e != 0 {
		eW = e
		goto A
	}
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(ha)), 296, 4)))
	eW = hb
A:
	eX = aK<<(uint(aN)%32) | aK&aM<<(uint(aL)%32) | (i(u(aK)>>(uint(aL)%32))&aM | i(u(aK)>>(uint(aN)%32)))
	eY = aO<<(uint(aN)%32) | aO&aM<<(uint(aL)%32) | (i(u(aO)>>(uint(aL)%32))&aM | i(u(aO)>>(uint(aN)%32)))
	eZ = n + eW
	if u(k) <= u(eZ) {
		Z = eX
		aa = eY
		goto B
	}
	cb = eZ
	cm = base.F32_reinterpret_i32(eX)
	cn = base.F32_reinterpret_i32(eY)
C:
	e0 = cb + g
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e0)), 4, 4)))
	aQ = 24
	aR = 65280
	aS = 8
	fI = base.F32_reinterpret_i32(aP<<(uint(aQ)%32) | aP&aR<<(uint(aS)%32) | (i(u(aP)>>(uint(aS)%32))&aR | i(u(aP)>>(uint(aQ)%32))))
	aT = *I(p.Add(a, u(e0)))
	fJ = base.F32_reinterpret_i32(aT<<(uint(aQ)%32) | aT&aR<<(uint(aS)%32) | (i(u(aT)>>(uint(aS)%32))&aR | i(u(aT)>>(uint(aQ)%32))))
	if e != 0 {
		e1 = e
		goto D
	}
	hc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	hd = *I(p.Add(a, base.MemoryEA(m, v(u(hc)), 296, 4)))
	e1 = hd
D:
	if base.F32_lt(cm, fI) != 0 {
		goto E
	}
	co = cm
F:
	if base.F32_gt(cn, fJ) != 0 {
		goto G
	}
	cp = cn
H:
	e2 = cb + l4 + e1
	if u(e2) < u(k) {
		cb = e2
		cm = co
		cn = cp
		goto C
	}
	Z = base.I32_reinterpret_f32(co)
	aa = base.I32_reinterpret_f32(cp)
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(Z)
	*B(p.Add(a, v(u(c))+3)) = b(aa)
	cc = 8
	he = i(u(Z) >> (uint(cc) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(he)
	e3 = 16
	hf = i(u(Z) >> (uint(e3) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(hf)
	e4 = 24
	hg = i(u(Z) >> (uint(e4) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(hg)
	hh = i(u(aa) >> (uint(cc) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(hh)
	hi = i(u(aa) >> (uint(e3) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(hi)
	hj = i(u(aa) >> (uint(e4) % 32))
	*B(p.Add(a, u(c))) = b(hj)
	o = cc
	goto a
o:
	eP = l + g
	D = *J(p.Add(a, base.MemoryEA(m, v(u(eP)), 8, 8)))
	a9 = 8
	ba = 4278190080
	bb = 24
	bc = 16711680
	bd = 40
	be = 65280
	bf = 56
	E = *J(p.Add(a, u(eP)))
	if e != 0 {
		eQ = e
		goto I
	}
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g7 = *I(p.Add(a, base.MemoryEA(m, v(u(g6)), 296, 4)))
	eQ = g7
I:
	fo = D<<(uint(bf)%64) | D&be<<(uint(bd)%64) | (D&bc<<(uint(bb)%64) | D&ba<<(uint(a9)%64)) | (j(v(D)>>(uint(a9)%64))&ba | j(v(D)>>(uint(bb)%64))&bc | (j(v(D)>>(uint(bd)%64))&be | j(v(D)>>(uint(bf)%64))))
	fp = E<<(uint(bf)%64) | E&be<<(uint(bd)%64) | (E&bc<<(uint(bb)%64) | E&ba<<(uint(a9)%64)) | (j(v(E)>>(uint(a9)%64))&ba | j(v(E)>>(uint(bb)%64))&bc | (j(v(E)>>(uint(bd)%64))&be | j(v(E)>>(uint(bf)%64))))
	eR = n + eQ
	if u(k) <= u(eR) {
		s = fo
		t = fp
		goto J
	}
	ca = eR
	ci = fo
	cj = fp
K:
	eS = ca + g
	F = *J(p.Add(a, base.MemoryEA(m, v(u(eS)), 8, 8)))
	bg = 56
	bh = 65280
	bi = 40
	bj = 16711680
	bk = 24
	bl = 4278190080
	bm = 8
	fq = F<<(uint(bg)%64) | F&bh<<(uint(bi)%64) | (F&bj<<(uint(bk)%64) | F&bl<<(uint(bm)%64)) | (j(v(F)>>(uint(bm)%64))&bl | j(v(F)>>(uint(bk)%64))&bj | (j(v(F)>>(uint(bi)%64))&bh | j(v(F)>>(uint(bg)%64))))
	G = *J(p.Add(a, u(eS)))
	fr = G<<(uint(bg)%64) | G&bh<<(uint(bi)%64) | (G&bj<<(uint(bk)%64) | G&bl<<(uint(bm)%64)) | (j(v(G)>>(uint(bm)%64))&bl | j(v(G)>>(uint(bk)%64))&bj | (j(v(G)>>(uint(bi)%64))&bh | j(v(G)>>(uint(bg)%64))))
	if e != 0 {
		eT = e
		goto L
	}
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g9 = *I(p.Add(a, base.MemoryEA(m, v(u(g8)), 296, 4)))
	eT = g9
L:
	if v(fq) < v(ci) {
		goto M
	}
	ck = fq
N:
	if v(cj) < v(fr) {
		goto O
	}
	cl = fr
P:
	eU = ca + l4 + eT
	if u(eU) < u(k) {
		ca = eU
		ci = ck
		cj = cl
		goto K
	}
	s = ck
	t = cl
J:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(t)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(s)
	fs = 40
	hC = j(v(t) >> (uint(fs) % 64))
	*B(p.Add(a, v(u(c))+2)) = b(hC)
	ft = 32
	hD = j(v(t) >> (uint(ft) % 64))
	*B(p.Add(a, v(u(c))+3)) = b(hD)
	fu = 48
	hE = j(v(t) >> (uint(fu) % 64))
	*B(p.Add(a, v(u(c))+1)) = b(hE)
	fv = 56
	hF = j(v(t) >> (uint(fv) % 64))
	*B(p.Add(a, u(c))) = b(hF)
	fw = 8
	hG = j(v(t) >> (uint(fw) % 64))
	*B(p.Add(a, v(u(c))+6)) = b(hG)
	fx = 16
	hH = j(v(t) >> (uint(fx) % 64))
	*B(p.Add(a, v(u(c))+5)) = b(hH)
	hI = j(v(s) >> (uint(ft) % 64))
	*B(p.Add(a, v(u(c))+11)) = b(hI)
	fy = 24
	hJ = j(v(t) >> (uint(fy) % 64))
	*B(p.Add(a, v(u(c))+4)) = b(hJ)
	hK = j(v(s) >> (uint(fs) % 64))
	*B(p.Add(a, v(u(c))+10)) = b(hK)
	hL = j(v(s) >> (uint(fu) % 64))
	*B(p.Add(a, v(u(c))+9)) = b(hL)
	hM = j(v(s) >> (uint(fv) % 64))
	*B(p.Add(a, v(u(c))+8)) = b(hM)
	hN = j(v(s) >> (uint(fw) % 64))
	*B(p.Add(a, v(u(c))+14)) = b(hN)
	hO = j(v(s) >> (uint(fx) % 64))
	*B(p.Add(a, v(u(c))+13)) = b(hO)
	hP = j(v(s) >> (uint(fy) % 64))
	*B(p.Add(a, v(u(c))+12)) = b(hP)
	goto c
n:
	eJ = l + g
	y = *J(p.Add(a, base.MemoryEA(m, v(u(eJ)), 8, 8)))
	aV = 8
	aW = 4278190080
	aX = 24
	aY = 16711680
	aZ = 40
	a0 = 65280
	a1 = 56
	z = *J(p.Add(a, u(eJ)))
	if e != 0 {
		eK = e
		goto Q
	}
	g2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g3 = *I(p.Add(a, base.MemoryEA(m, v(u(g2)), 296, 4)))
	eK = g3
Q:
	fd = y<<(uint(a1)%64) | y&a0<<(uint(aZ)%64) | (y&aY<<(uint(aX)%64) | y&aW<<(uint(aV)%64)) | (j(v(y)>>(uint(aV)%64))&aW | j(v(y)>>(uint(aX)%64))&aY | (j(v(y)>>(uint(aZ)%64))&a0 | j(v(y)>>(uint(a1)%64))))
	fe = z<<(uint(a1)%64) | z&a0<<(uint(aZ)%64) | (z&aY<<(uint(aX)%64) | z&aW<<(uint(aV)%64)) | (j(v(z)>>(uint(aV)%64))&aW | j(v(z)>>(uint(aX)%64))&aY | (j(v(z)>>(uint(aZ)%64))&a0 | j(v(z)>>(uint(a1)%64))))
	eL = n + eK
	if u(k) <= u(eL) {
		q = fd
		r = fe
		goto R
	}
	b9 = eL
	ce = fd
	cf = fe
S:
	eM = b9 + g
	A = *J(p.Add(a, base.MemoryEA(m, v(u(eM)), 8, 8)))
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	ff = A<<(uint(a2)%64) | A&a3<<(uint(a4)%64) | (A&a5<<(uint(a6)%64) | A&a7<<(uint(a8)%64)) | (j(v(A)>>(uint(a8)%64))&a7 | j(v(A)>>(uint(a6)%64))&a5 | (j(v(A)>>(uint(a4)%64))&a3 | j(v(A)>>(uint(a2)%64))))
	C = *J(p.Add(a, u(eM)))
	fg = C<<(uint(a2)%64) | C&a3<<(uint(a4)%64) | (C&a5<<(uint(a6)%64) | C&a7<<(uint(a8)%64)) | (j(v(C)>>(uint(a8)%64))&a7 | j(v(C)>>(uint(a6)%64))&a5 | (j(v(C)>>(uint(a4)%64))&a3 | j(v(C)>>(uint(a2)%64))))
	if e != 0 {
		eN = e
		goto T
	}
	g4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(g4)), 296, 4)))
	eN = g5
T:
	if ff < ce {
		goto U
	}
	cg = ff
V:
	if cf < fg {
		goto W
	}
	ch = fg
X:
	eO = b9 + l4 + eN
	if u(eO) < u(k) {
		b9 = eO
		ce = cg
		cf = ch
		goto S
	}
	q = cg
	r = ch
R:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(r)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(q)
	fh = 40
	ho = j(v(r) >> (uint(fh) % 64))
	*B(p.Add(a, v(u(c))+2)) = b(ho)
	fi = 32
	hp = j(v(r) >> (uint(fi) % 64))
	*B(p.Add(a, v(u(c))+3)) = b(hp)
	fj = 48
	hq = j(v(r) >> (uint(fj) % 64))
	*B(p.Add(a, v(u(c))+1)) = b(hq)
	fk = 56
	hr = j(v(r) >> (uint(fk) % 64))
	*B(p.Add(a, u(c))) = b(hr)
	fl = 8
	hs = j(v(r) >> (uint(fl) % 64))
	*B(p.Add(a, v(u(c))+6)) = b(hs)
	fm = 16
	ht = j(v(r) >> (uint(fm) % 64))
	*B(p.Add(a, v(u(c))+5)) = b(ht)
	hu = j(v(q) >> (uint(fi) % 64))
	*B(p.Add(a, v(u(c))+11)) = b(hu)
	fn = 24
	hv = j(v(r) >> (uint(fn) % 64))
	*B(p.Add(a, v(u(c))+4)) = b(hv)
	hw = j(v(q) >> (uint(fh) % 64))
	*B(p.Add(a, v(u(c))+10)) = b(hw)
	hx = j(v(q) >> (uint(fj) % 64))
	*B(p.Add(a, v(u(c))+9)) = b(hx)
	hy = j(v(q) >> (uint(fk) % 64))
	*B(p.Add(a, v(u(c))+8)) = b(hy)
	hz = j(v(q) >> (uint(fl) % 64))
	*B(p.Add(a, v(u(c))+14)) = b(hz)
	hA = j(v(q) >> (uint(fm) % 64))
	*B(p.Add(a, v(u(c))+13)) = b(hA)
	hB = j(v(q) >> (uint(fn) % 64))
	*B(p.Add(a, v(u(c))+12)) = b(hB)
	goto c
m:
	ex = l + g
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 4, 4)))
	aA = 8
	aB = 65280
	aC = 24
	aD = *I(p.Add(a, u(ex)))
	if e != 0 {
		ey = e
		goto Y
	}
	gS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(gS)), 296, 4)))
	ey = gT
Y:
	ez = az<<(uint(aC)%32) | az&aB<<(uint(aA)%32) | (i(u(az)>>(uint(aA)%32))&aB | i(u(az)>>(uint(aC)%32)))
	eA = aD<<(uint(aC)%32) | aD&aB<<(uint(aA)%32) | (i(u(aD)>>(uint(aA)%32))&aB | i(u(aD)>>(uint(aC)%32)))
	eB = n + ey
	if u(k) <= u(eB) {
		X = ez
		Y = eA
		goto Z
	}
	b4 = ez
	b5 = eA
	b6 = eB
aa:
	eC = b6 + g
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 4, 4)))
	aF = 24
	aG = 65280
	aH = 8
	eD = aE<<(uint(aF)%32) | aE&aG<<(uint(aH)%32) | (i(u(aE)>>(uint(aH)%32))&aG | i(u(aE)>>(uint(aF)%32)))
	aI = *I(p.Add(a, u(eC)))
	eE = aI<<(uint(aF)%32) | aI&aG<<(uint(aH)%32) | (i(u(aI)>>(uint(aH)%32))&aG | i(u(aI)>>(uint(aF)%32)))
	if e != 0 {
		eF = e
		goto ab
	}
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(gU)), 296, 4)))
	eF = gV
ab:
	if u(eD) < u(b4) {
		goto ac
	}
	b7 = eD
ad:
	if u(b5) < u(eE) {
		goto ae
	}
	b8 = eE
af:
	eG = b6 + l4 + eF
	if u(eG) < u(k) {
		b4 = b7
		b5 = b8
		b6 = eG
		goto aa
	}
	X = b7
	Y = b8
Z:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(X)
	eH = 16
	gW = i(u(Y) >> (uint(eH) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(gW)
	eI = 24
	gX = i(u(Y) >> (uint(eI) % 32))
	*B(p.Add(a, u(c))) = b(gX)
	aJ = 8
	gY = i(u(X) >> (uint(aJ) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(gY)
	gZ = i(u(X) >> (uint(eH) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(gZ)
	g0 = i(u(X) >> (uint(eI) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(g0)
	g1 = Y<<(uint(aJ)%32) | i(u(Y&65280)>>(uint(aJ)%32))
	*H(p.Add(a, v(u(c))+2)) = h(g1)
	o = aJ
	goto a
i:
	el = l + g
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 4, 4)))
	ap = 8
	aq = 65280
	ar = 24
	as = *I(p.Add(a, u(el)))
	if e != 0 {
		em = e
		goto ag
	}
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	gJ = *I(p.Add(a, base.MemoryEA(m, v(u(gI)), 296, 4)))
	em = gJ
ag:
	en = ao<<(uint(ar)%32) | ao&aq<<(uint(ap)%32) | (i(u(ao)>>(uint(ap)%32))&aq | i(u(ao)>>(uint(ar)%32)))
	eo = as<<(uint(ar)%32) | as&aq<<(uint(ap)%32) | (i(u(as)>>(uint(ap)%32))&aq | i(u(as)>>(uint(ar)%32)))
	ep = n + em
	if u(k) <= u(ep) {
		V = en
		W = eo
		goto ah
	}
	bZ = en
	b0 = eo
	b1 = ep
ai:
	eq = b1 + g
	at = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 4, 4)))
	au = 24
	av = 65280
	aw = 8
	er = at<<(uint(au)%32) | at&av<<(uint(aw)%32) | (i(u(at)>>(uint(aw)%32))&av | i(u(at)>>(uint(au)%32)))
	ax = *I(p.Add(a, u(eq)))
	es = ax<<(uint(au)%32) | ax&av<<(uint(aw)%32) | (i(u(ax)>>(uint(aw)%32))&av | i(u(ax)>>(uint(au)%32)))
	if e != 0 {
		et = e
		goto aj
	}
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(gK)), 296, 4)))
	et = gL
aj:
	if er < bZ {
		goto ak
	}
	b2 = er
al:
	if b0 < es {
		goto am
	}
	b3 = es
an:
	eu = b1 + l4 + et
	if u(eu) < u(k) {
		bZ = b2
		b0 = b3
		b1 = eu
		goto ai
	}
	V = b2
	W = b3
ah:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(V)
	ev = 16
	gM = i(u(W) >> (uint(ev) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(gM)
	ew = 24
	gN = i(u(W) >> (uint(ew) % 32))
	*B(p.Add(a, u(c))) = b(gN)
	ay = 8
	gO = i(u(V) >> (uint(ay) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(gO)
	gP = i(u(V) >> (uint(ev) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(gP)
	gQ = i(u(V) >> (uint(ew) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(gQ)
	gR = W<<(uint(ay)%32) | i(u(W&65280)>>(uint(ay)%32))
	*H(p.Add(a, v(u(c))+2)) = h(gR)
	o = ay
	goto a
q:
	R = l + g
	gn = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 1))))
	d8 = 8
	gp = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 5, 1))))
	gq = i(*B(p.Add(a, v(u(R))+3)))
	d9 = 16
	gr = i(*B(p.Add(a, v(u(R))+1)))
	gs = i(*B(p.Add(a, v(u(R))+2)))
	gt = i(*B(p.Add(a, u(R))))
	if e != 0 {
		ea = e
		goto ao
	}
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	gv = *I(p.Add(a, base.MemoryEA(m, v(u(gu)), 296, 4)))
	ea = gv
ao:
	eb = gn<<(uint(d8)%32) | gp | gq<<(uint(d9)%32)
	ec = gr<<(uint(d8)%32) | gs | gt<<(uint(d9)%32)
	ed = n + ea
	if u(k) <= u(ed) {
		am = eb
		an = ec
		goto ap
	}
	bT = eb
	bU = ec
	bV = ed
aq:
	T = bV + g
	gw = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 1))))
	ee = 8
	gx = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 5, 1))))
	gy = i(*B(p.Add(a, v(u(T))+3)))
	ef = 16
	eg = gw<<(uint(ee)%32) | gx | gy<<(uint(ef)%32)
	gz = i(*B(p.Add(a, v(u(T))+1)))
	gA = i(*B(p.Add(a, v(u(T))+2)))
	gB = i(*B(p.Add(a, u(T))))
	eh = gz<<(uint(ee)%32) | gA | gB<<(uint(ef)%32)
	if e != 0 {
		ei = e
		goto ar
	}
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(gC)), 296, 4)))
	ei = gD
ar:
	if u(eg) < u(bT) {
		goto as
	}
	bW = eg
at:
	if u(bU) < u(eh) {
		goto au
	}
	bX = eh
av:
	ej = bV + l4 + ei
	if u(ej) < u(k) {
		bT = bW
		bU = bX
		bV = ej
		goto aq
	}
	am = bW
	an = bX
ap:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(am)
	ek = 16
	gE = i(u(an) >> (uint(ek) % 32))
	*B(p.Add(a, u(c))) = b(gE)
	bY = 8
	gF = i(u(am) >> (uint(bY) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(gF)
	gG = i(u(am) >> (uint(ek) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(gG)
	gH = an<<(uint(bY)%32) | i(u(an&65280)>>(uint(bY)%32))
	*H(p.Add(a, v(u(c))+1)) = h(gH)
	o = 6
	goto a
p:
	P = l + g
	dQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 3, 1))))
	dR = 255
	dS = 16
	f7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 5, 1))))
	f8 = i(*B(p.Add(a, v(u(P))+4)))
	dT = 8
	dU = dQ&dR<<(uint(dS)%32) | f7 | f8<<(uint(dT)%32)
	dV = -16777216
	dW = 0
	dX = i(*S(p.Add(a, u(P))))
	f9 = i(*B(p.Add(a, v(u(P))+2)))
	ga = i(*B(p.Add(a, v(u(P))+1)))
	dY = dX&dR<<(uint(dS)%32) | f9 | ga<<(uint(dT)%32)
	if e != 0 {
		dZ = e
		goto aw
	}
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(gb)), 296, 4)))
	dZ = gc
aw:
	if dQ < dW {
		goto ax
	}
	bJ = dU
ay:
	if dX < dW {
		goto az
	}
	bK = dY
aA:
	d0 = n + dZ
	if u(k) <= u(d0) {
		ak = bJ
		al = bK
		goto aB
	}
	bL = bJ
	bM = bK
	bN = d0
aC:
	Q = bN + g
	d1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 3, 1))))
	gd = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 5, 1))))
	ge = i(*B(p.Add(a, v(u(Q))+4)))
	d2 = d1&255<<16 | gd | ge<<8
	if d1 < 0 {
		goto aD
	}
	bO = d2
aE:
	d3 = i(*S(p.Add(a, u(Q))))
	gf = i(*B(p.Add(a, v(u(Q))+2)))
	gg = i(*B(p.Add(a, v(u(Q))+1)))
	d4 = d3&255<<16 | gf | gg<<8
	if d3 < 0 {
		goto aF
	}
	bP = d4
aG:
	if e != 0 {
		d5 = e
		goto aH
	}
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(gh)), 296, 4)))
	d5 = gi
aH:
	if bO < bL {
		goto aI
	}
	bQ = bO
aJ:
	if bM < bP {
		goto aK
	}
	bR = bP
aL:
	d6 = bN + l4 + d5
	if u(d6) < u(k) {
		bL = bQ
		bM = bR
		bN = d6
		goto aC
	}
	ak = bQ
	al = bR
aB:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(ak)
	d7 = 16
	gj = i(u(al) >> (uint(d7) % 32))
	*B(p.Add(a, u(c))) = b(gj)
	bS = 8
	gk = i(u(ak) >> (uint(bS) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(gk)
	gl = i(u(ak) >> (uint(d7) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(gl)
	gm = al<<(uint(bS)%32) | i(u(al&65280)>>(uint(bS)%32))
	*H(p.Add(a, v(u(c))+1)) = h(gm)
	o = 6
	goto a
l:
	if e != 0 {
		dt = e
		goto aM
	}
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(f3)), 296, 4)))
	dt = f4
aM:
	af = l + g
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 2, 1))))
	dv = i(*B(p.Add(a, u(af))))
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 3, 1))))
	dx = i(*B(p.Add(a, v(u(af))+1)))
	dy = n + dt
	if u(k) <= u(dy) {
		dM = du
		dN = dw
		dO = dx
		dP = dv
		goto aN
	}
	dz = 8
	bI = dy
	dA = du<<(uint(dz)%32) | dw
	dB = dv<<(uint(dz)%32) | dx
aO:
	ag = 65535
	dC = dA & ag
	dD = bI + g
	dE = i(*H(p.Add(a, base.MemoryEA(m, v(u(dD)), 2, 2))))
	ah = 8
	dF = (dE<<(uint(ah)%32) | i(u(dE)>>(uint(ah)%32))) & ag
	dG = dB & ag
	dH = i(*H(p.Add(a, u(dD))))
	dI = (dH<<(uint(ah)%32) | i(u(dH)>>(uint(ah)%32))) & ag
	if e != 0 {
		dJ = e
		goto aP
	}
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(f5)), 296, 4)))
	dJ = f6
aP:
	if u(dF) < u(dC) {
		goto aQ
	}
	ai = dF
aR:
	if u(dG) < u(dI) {
		goto aS
	}
	aj = dI
aT:
	dK = bI + l4 + dJ
	if u(dK) < u(k) {
		bI = dK
		dA = ai
		dB = aj
		goto aO
	}
	dL = 8
	dM = i(u(ai) >> (uint(dL) % 32))
	dN = ai
	dO = aj
	dP = i(u(aj) >> (uint(dL) % 32))
aN:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(dN)
	*B(p.Add(a, u(c))) = b(dP)
	*B(p.Add(a, v(u(c))+1)) = b(dO)
	*B(p.Add(a, v(u(c))+2)) = b(dM)
	o = 4
	goto a
h:
	if e != 0 {
		c5 = e
		goto aU
	}
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(fZ)), 296, 4)))
	c5 = f0
aU:
	ab = l + g
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 2, 1))))
	c7 = i(*B(p.Add(a, u(ab))))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 3, 1))))
	c9 = i(*B(p.Add(a, v(u(ab))+1)))
	da = n + c5
	if u(k) <= u(da) {
		dp = c6
		dq = c8
		dr = c9
		ds = c7
		goto aV
	}
	db = 8
	bH = da
	dc = c6<<(uint(db)%32) | c8
	dd = c7<<(uint(db)%32) | c9
aW:
	de = base.I32_extend16_s(dc)
	df = bH + g
	dg = i(*H(p.Add(a, base.MemoryEA(m, v(u(df)), 2, 2))))
	ac = 8
	dh = base.I32_extend16_s(dg<<(uint(ac)%32) | i(u(dg)>>(uint(ac)%32)))
	di = base.I32_extend16_s(dd)
	dj = i(*H(p.Add(a, u(df))))
	dk = base.I32_extend16_s(dj<<(uint(ac)%32) | i(u(dj)>>(uint(ac)%32)))
	if e != 0 {
		dl = e
		goto aX
	}
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(f1)), 296, 4)))
	dl = f2
aX:
	if dh < de {
		goto aY
	}
	ad = dh
aZ:
	if di < dk {
		goto a0
	}
	ae = dk
a1:
	dm = bH + l4 + dl
	if u(dm) < u(k) {
		bH = dm
		dc = ad
		dd = ae
		goto aW
	}
	dn = 65280
	do = 8
	dp = i(u(ad&dn) >> (uint(do) % 32))
	dq = ad
	dr = ae
	ds = i(u(ae&dn) >> (uint(do) % 32))
aV:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(dq)
	*B(p.Add(a, u(c))) = b(ds)
	*B(p.Add(a, v(u(c))+1)) = b(dr)
	*B(p.Add(a, v(u(c))+2)) = b(dp)
	o = 4
	goto a
g:
	if e != 0 {
		cO = e
		goto a2
	}
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(fV)), 296, 4)))
	cO = fW
a2:
	cP = l + g
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 1, 1))))
	cR = i(*B(p.Add(a, u(cP))))
	cS = n + cO
	if u(k) <= u(cS) {
		c3 = cQ
		c4 = cR
		goto a3
	}
	bE = cS
	cT = cQ
	cU = cR
a4:
	cV = 255
	cW = cT & cV
	cX = bE + g
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(cX)), 1, 1))))
	cZ = cU & cV
	c0 = i(*B(p.Add(a, u(cX))))
	if e != 0 {
		c1 = e
		goto a5
	}
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 296, 4)))
	c1 = fY
a5:
	if u(cY) < u(cW) {
		goto a6
	}
	bF = cY
a7:
	if u(cZ) < u(c0) {
		goto a8
	}
	bG = c0
a9:
	c2 = bE + l4 + c1
	if u(c2) < u(k) {
		bE = c2
		cT = bF
		cU = bG
		goto a4
	}
	c3 = bF
	c4 = bG
a3:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(c3)
	*B(p.Add(a, u(c))) = b(c4)
	o = 2
	goto a
r:
	if e != 0 {
		cy = e
		goto ba
	}
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(fR)), 296, 4)))
	cy = fS
ba:
	cz = l + g
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(cz)), 1, 1))))
	cB = i(*B(p.Add(a, u(cz))))
	cC = n + cy
	if u(k) <= u(cC) {
		cM = cA
		cN = cB
		goto bb
	}
	bB = cC
	cD = cA
	cE = cB
bc:
	cF = base.I32_extend8_s(cD)
	cG = bB + g
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(cG)), 1, 1))))
	cI = base.I32_extend8_s(cE)
	cJ = i(*S(p.Add(a, u(cG))))
	if e != 0 {
		cK = e
		goto bd
	}
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(fT)), 296, 4)))
	cK = fU
bd:
	if cH < cF {
		goto be
	}
	bC = cH
bf:
	if cI < cJ {
		goto bg
	}
	bD = cJ
bh:
	cL = bB + l4 + cK
	if u(cL) < u(k) {
		bB = cL
		cD = bC
		cE = bD
		goto bc
	}
	cM = bC
	cN = bD
bb:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(cM)
	*B(p.Add(a, u(c))) = b(cN)
	o = 2
	goto a
be:
	bC = cF
	goto bf
bg:
	bD = cI
	goto bh
a6:
	bF = cW
	goto a7
a8:
	bG = cZ
	goto a9
aY:
	ad = de
	goto aZ
a0:
	ae = di
	goto a1
aQ:
	ai = dC
	goto aR
aS:
	aj = dG
	goto aT
ax:
	bJ = dU | dV
	goto ay
az:
	bK = dY | dV
	goto aA
aD:
	bO = d2 | -16777216
	goto aE
aF:
	bP = d4 | -16777216
	goto aG
aI:
	bQ = bL
	goto aJ
aK:
	bR = bM
	goto aL
as:
	bW = bT
	goto at
au:
	bX = bU
	goto av
ak:
	b2 = bZ
	goto al
am:
	b3 = b0
	goto an
ac:
	b7 = b4
	goto ad
ae:
	b8 = b5
	goto af
U:
	cg = ce
	goto V
W:
	ch = cf
	goto X
M:
	ck = ci
	goto N
O:
	cl = cj
	goto P
E:
	co = fI
	goto F
G:
	cp = fJ
	goto H
w:
	cs = fK
	goto x
y:
	ct = fL
	goto z
}
func Fn64575(m *base.Module, l0 int32) int32 {
	a := m.M
	var a1, c, A, ae, a2, a3, a4, e, a5, a6, a7, a8, a9, ba, af, ag i
	var ah, bb, bc, bd, f, be, bf, bg, ai, bh, C, D, E, aj, bi, ak i
	var F, al, am, an, bj, q, G, H, ao, ap, bk, bl, bm, bn, g, aq i
	var bo, ar, bp, bq, br, as, bs, at, bt, bu, K, L, N, au, bv, av i
	var r, O, s, aw, P, ax, ay, az, bw, aA, t, aB, aC, bx, Q, R i
	var S, aD, by, aE, bz, aF, bA, aG, bB, h, T, V, aH, aI, bC, W i
	var X, aJ, bD, aK, bE, bF, bG, bH, l, Y, w, aL, Z, aM, aN, bI i
	var x, aO, aP, bJ, bK, bL, aQ, aR, bM, bN, bO, aS, aT, aU, aV, bP i
	var aW i
	var bQ, aa, bR, n, bS, bT, bU, aX, aY, ab, bV, o, bW, bX, bY, aZ j
	var bZ, b0, y, z, b1, b2, d, ac, ad, a0 j
	_, _, _, _, _, _, _ = a5, a8, a9, be, bl, bu, bN
	a1 = m.G0
	c = a1 - 176
	m.G0 = c
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*I(p.Add(a, v(u(l0))+8)) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if A < 1 {
		aW = A
		goto m
	}
	aa = *J(p.Add(a, u(l0)))
	if aa&65536 != 0 {
		n = aa
		goto f
	}
	if 63 < u(A) {
		n = aa
		goto f
	}
	ae = 0
	a2 = Fn64572(m, l0, 65536, ae, ae)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = 1
	bR = *J(p.Add(a, u(l0)))
	n = bR
f:
	if n&2097152 != 0 {
		o = n
		goto g
	}
	a3 = *I(p.Add(a, v(u(l0))+48))
	if 63 < a3 {
		o = n
		goto g
	}
	a4 = m.G0
	e = a4 - 16
	m.G0 = e
	if c == 0 {
		goto n
	}
	a5 = Fn9092(m, 0, e)
	a = m.M
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bS
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	a7 = base.I32_div_s(a6, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_s(a7)
n:
	m.G0 = e + 16
	a8 = 0
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	aX = bT*1000000 + bU
	aY = *J(p.Add(a, base.MemoryEA(m, 0, 23987792, 8)))
	if v(aY) < v(aX) {
		goto o
	}
	ab = aY + 1
p:
	*J(p.Add(a, k[18])) = ab
	a9 = Fn64576(m, c+128, ab, -1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	af = 0
	ag = Fn64572(m, l0, 2097152, af, af)
	a = m.M
	ah = c + 128
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = ah
	bb = Fn9478(m, ah)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = bb
	bV = *J(p.Add(a, u(l0)))
	o = bV
g:
	if o&4194304 != 0 {
		y = o
		goto h
	}
	bc = *I(p.Add(a, v(u(l0))+48))
	if 63 < bc {
		y = o
		goto h
	}
	bd = m.G0
	f = bd - 16
	m.G0 = f
	if c == 0 {
		goto q
	}
	be = Fn9092(m, 0, f)
	a = m.M
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bW
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	bg = base.I32_div_s(bf, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_s(bg)
q:
	m.G0 = f + 16
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	ai = 0
	bh = Fn64572(m, l0, 4194304, ai, ai)
	a = m.M
	aZ = 1000
	bZ = base.I64_div_s(bY, aZ)
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = bZ + bX*aZ
	b0 = *J(p.Add(a, u(l0)))
	y = b0
h:
	if y&32 != 0 {
		goto d
	}
	if y&16 == 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+48))
	if 63 < C {
		goto d
	}
	D = C
	E = C<<5 + l0 + 24
r:
	if D != 0 {
		goto s
	}
	ak = -1
t:
	F = 0
	al = Fn64572(m, l0, 32, F, F)
	a = m.M
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0+ak<<5+72)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(F)
	an = am + -120
	if 89 < u(an) {
		goto u
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(an<<2)), 11141184, 4)))
	q = c
	G = bj
	H = 127
v:
	if H == 0 {
		goto w
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ao)
	ap = 1
	if ao != 0 {
		q = q + ap
		G = G + ap
		H = H + -1
		goto v
	}
i:
	bm = i(*B(p.Add(a, u(c))))
	if bm == 0 {
		goto x
	}
	bn = Fn9471(m, c, 276951)
	a = m.M
	if bn != 0 {
		goto j
	}
x:
	g = 0
y:
	aq = c + g
	if 127 == g {
		goto z
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[19]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(bo)
	ar = g + 1
	if ar != 14 {
		g = ar
		goto y
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = c
	bq = Fn9478(m, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4))) = bq
d:
	z = *J(p.Add(a, u(l0)))
	br = m.G1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(br+384)), 0, 4)))
	if as == 0 {
		d = z
		goto e
	}
	if z&8192 != 0 {
		d = z
		goto e
	}
	bs = *I(p.Add(a, v(u(l0))+48))
	if 63 < bs {
		d = z
		goto e
	}
	b1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(as)), 6208, 4))))
	at = 0
	bt = Fn64572(m, l0, 8192, at, at)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8))) = b1
	b2 = *J(p.Add(a, u(l0)))
	d = b2
e:
	bu = base.B2i32(d&4 == 0)
	if d&4 == 0 {
		goto A
	}
	ad = d & 2
k:
	if ad != 0 {
		goto a
	}
	if d&4 == 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+48))
	if 63 < Q {
		goto a
	}
	R = Q
	S = Q<<5 + l0 + 24
B:
	if R != 0 {
		goto C
	}
	aE = -1
D:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aE<<5+72)), 0, 4)))
	aF = Fn26976(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	if aF < 1 {
		goto a
	}
	aG = 0
	bB = Fn64572(m, l0, 2, aG, aG)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8))) = base.I64_extend_i32_u(aF)
a:
	a0 = *J(p.Add(a, u(l0)))
	if a0&8 != 0 {
		goto b
	}
	if a0&2 == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+48))
	if 63 < h {
		goto b
	}
	T = h
	V = h<<5 + l0 + 72
E:
	if T == 0 {
		goto F
	}
	aH = T + -1
	aI = V + -32
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(V+-48)), 0, 4)))
	if bC != 2 {
		T = aH
		V = aI
		goto E
	}
	if -1 < aH {
		goto G
	}
F:
	W = h<<5 + l0 + 24
	X = h
H:
	if X != 0 {
		goto I
	}
	aK = -1
J:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aK<<5+72)), 0, 4)))
	bF = Fn26976(m, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	l = bF
K:
	if l < 1 {
		goto b
	}
	Y = 0
	w = -40
L:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[20]))), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[21]))), 0, 4)))
	if l < Z {
		goto M
	}
	if l < aL+Z {
		goto N
	}
M:
	aM = w + 4
	if aM != 0 {
		Y = aL + Y
		w = aM
		goto L
	}
O:
	x = 1081172
P:
	if x == 0 {
		goto b
	}
	aO = 0
	aP = Fn64572(m, l0, 8, aO, aO)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = x
	bJ = Fn9478(m, x)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4))) = bJ
b:
	bK = i(*B(p.Add(a, v(u(l0))+1)))
	if bK&2 != 0 {
		goto l
	}
	bL = *I(p.Add(a, v(u(l0))+48))
	if 63 < bL {
		goto l
	}
	aQ = 0
	aR = Fn64572(m, l0, 512, aQ, aQ)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4))) = 6
	*I(p.Add(a, u(aR))) = 224781
l:
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 15056624, 4)))
	bN = m.T0[bM].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	aS = *I(p.Add(a, v(u(l0))+48))
	if aS < 1 {
		goto Q
	}
	aT = aS
R:
	aU = aT + -1
	*I(p.Add(a, v(u(l0))+48)) = aU
	Fn64568(m, l0+56+aU<<5)
	a = m.M
	aV = *I(p.Add(a, v(u(l0))+48))
	if 0 < aV {
		aT = aV
		goto R
	}
Q:
	*J(p.Add(a, u(l0))) = 0
	bP = *I(p.Add(a, v(u(l0))+48))
	aW = bP
m:
	*J(p.Add(a, v(u(l0))+8)) = bQ
	m.G0 = c + 176
	return aW
o:
	ab = aX
	goto p
c:
	return 0
S:
	ak = aj
	goto t
s:
	aj = D + -1
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if bi != 16 {
		D = aj
		E = E + -32
		goto r
	}
	goto S
u:
	bl = Fn9475(m, am, c, 128)
	a = m.M
	goto i
w:
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(bk)
	goto i
z:
	bp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(bp)
	goto j
A:
	ac = d & 2
	if ac == 0 {
		ad = ac
		goto k
	}
	K = *I(p.Add(a, v(u(l0))+48))
	if 63 < K {
		ad = ac
		goto k
	}
	L = K
	N = K<<5 + l0 + 24
T:
	if L != 0 {
		goto U
	}
	av = -1
V:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0+av<<5+72)), 0, 4)))
	if r == 0 {
		goto a
	}
	O = 0
	s = -40
W:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[20]))), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[21]))), 0, 4)))
	if r < P {
		goto X
	}
	if r < aw+P {
		goto Y
	}
X:
	ax = s + 4
	if ax != 0 {
		O = aw + O
		s = ax
		goto W
	}
	t = 0
Z:
	if t == 0 {
		goto a
	}
	aB = 0
	aC = Fn64572(m, l0, 4, aB, aB)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = t
	bx = Fn9478(m, t)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4))) = bx
	goto a
aa:
	av = au
	goto V
U:
	au = L + -1
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if bv != 2 {
		L = au
		N = N + -32
		goto T
	}
	goto aa
Y:
	ay = 0
	az = O + r - P
	if az < ay {
		aA = ay
		goto ab
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(az*24)), 14892680, 4)))
	aA = bw
ab:
	t = aA
	goto Z
ac:
	aE = aD
	goto D
C:
	aD = R + -1
	by = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if by != 4 {
		R = aD
		S = S + -32
		goto B
	}
	goto ac
G:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	l = bH
	goto K
ad:
	aK = aJ
	goto J
I:
	aJ = X + -1
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if bD != 4 {
		W = W + -32
		X = aJ
		goto H
	}
	goto ad
N:
	aN = Y + l - Z
	if aN < 0 {
		goto O
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aN*24+i(k[22]))), 0, 4)))
	x = bI
	goto P
}
func Fn65443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dl, b, dm, bI, y, bJ, bK, bL, bM, aw, bN, bO, q, ag, R, ah i
	var bP, ax, bQ, ay, bR, bS, ai, bT, bU, d, T, dn, z, do, dp, bV i
	var bW, U, dq, bX, az, aA, dr, aB, aC, aD, bY, bZ, aE, ds, L, aF i
	var dt, aG, aH, du, aI, aJ, aK, b0, b1, aL, dv, A, aM, dw, b2, dx i
	var b3, dy, b4, dz, dA, b5, aN, dB, b6, b7, dC, dD, b8, dE, dF, aj i
	var b9, dG, dH, dI, dJ, k, aO, ca, cb, r, ak, V, al, cc, aP, cd i
	var aQ, ce, cf, am, cg, ch, e, W, dK, C, dL, dM, ci, cj, X, dN i
	var ck, aR, aS, dO, aT, aU, aV, cl, cm, aW, dP, N, aX, dQ, aY, aZ i
	var dR, a0, a1, a2, cn, co, a3, dS, D, a4, dT, cp, dU, cq, dV, cr i
	var dW, dX, cs, a5, dY, ct, cu, dZ, d0, cv, d1, d2, an, cw, d3, d4 i
	var d5, d6, l, Y, d7, d8, d9, ea, eb, ec, ed, cx, cy, a6, a7, cz i
	var cA, n, s, ao, Z, ap, cB, a8, cC, a9, cD, cE, aq, cF, cG, f i
	var aa, ee, E, ef, eg, cH, cI, ab, eh, cJ, ba, bb, ei, bc, bd, be i
	var cK, cL, bf, ej, O, bg, ek, bh, bi, el, bj, bk, bl, cM, cN, bm i
	var em, F, bn, en, cO, eo, cP, ep, cQ, eq, er, cR, bo, es, cS, cT i
	var et, eu, cU, ev, ew, ar, cV, ex, ey, ez, t, eA, eB, ac, eC, eD i
	var eE, eF, eG, eH, eI, cW, cX, bp, bq, cY, cZ, o, w, as, ad, at i
	var c0, br, c1, bs, c2, c3, au, c4, c5, g, ae, eJ, G, eK, eL, c6 i
	var c7, af, eM, c8, bt, bu, eN, bv, bw, bx, c9, da, by, eO, P, bz i
	var eP, bA, bB, eQ, bC, bD, bE, db, dc, bF, eR, K, bG, eS, dd, eT i
	var de, eU, df, eV, eW, dg, bH, eX, dh, di, eY, eZ, dj, e0, e1, av i
	var dk, e2, e3, e4, x, c i
	var Q, e5 j
	_, _, _, _, _, _, _, _ = ds, dv, dP, dS, ej, em, eO, eR
	dl = m.G0
	b = dl - 160
	m.G0 = b
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 32, 4)))
	if bI != 28511 {
		goto z
	}
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = l1
	y = 0
	*I(p.Add(a, v(u(b))+96)) = y
	bJ = 14050636
	*I(p.Add(a, v(u(b))+92)) = bJ
	*I(p.Add(a, v(u(b))+88)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = y
	*I(p.Add(a, v(u(b))+144)) = l1
	*I(p.Add(a, v(u(b))+140)) = y
	*I(p.Add(a, v(u(b))+136)) = l0
	*I(p.Add(a, v(u(b))+104)) = l1 + l2
	bK = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(b))+108)) = bK
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = Q
	*J(p.Add(a, v(u(b))+44)) = Q
	*I(p.Add(a, v(u(b))+40)) = bK
	*I(p.Add(a, v(u(b))+36)) = l3 + l4
	*I(p.Add(a, v(u(b))+32)) = l3
	*I(p.Add(a, v(u(b))+28)) = y
	*I(p.Add(a, v(u(b))+24)) = bJ
	*I(p.Add(a, v(u(b))+20)) = y
	*I(p.Add(a, v(u(b))+80)) = y
	*I(p.Add(a, v(u(b))+76)) = l3
	*I(p.Add(a, v(u(b))+72)) = y
	*I(p.Add(a, v(u(b))+68)) = l0
	bL = b + 44
	bM = b + 112
A:
	aw = *I(p.Add(a, v(u(b))+92))
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	if bN == 0 {
		goto B
	}
	*I(p.Add(a, v(u(b))+92)) = aw + 2
	k = bN
h:
	aO = *I(p.Add(a, v(u(b))+24))
	ca = i(*H(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 2))))
	if ca == 0 {
		goto C
	}
	*I(p.Add(a, v(u(b))+24)) = aO + 2
	l = ca
i:
	if k < 1 {
		goto D
	}
	if k == l {
		goto A
	}
D:
	if k < 1 {
		goto q
	}
	if -1 < l {
		goto q
	}
	Y = *I(p.Add(a, v(u(l0))+52))
	if Y == 0 {
		goto r
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if d7 != 2 {
		goto r
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 4)))
	cx = d9 + 576
E:
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 2))))
	a6 = k
F:
	if a6 == cy {
		goto G
	}
	c = a6 - cy
a:
	m.G0 = b + 160
	return c
s:
	c = 0
	goto a
q:
	if -1 < k {
		goto t
	}
	if l < 1 {
		goto t
	}
	ac = *I(p.Add(a, v(u(l0))+52))
	if ac == 0 {
		goto u
	}
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if eC != 2 {
		goto u
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 0, 4)))
	cW = eE + 576
H:
	cX = i(*H(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 2))))
	bp = l
I:
	if cX == bp {
		goto J
	}
	c = cX - bp
	goto a
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, v(u(b))+12)) = bI
	e5 = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = e5
	eA = Fn65435(m, l0, b, l1, l2, l3, l4)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto l
	}
	c = eA
	goto a
B:
	bO = aw
K:
	q = *I(p.Add(a, v(u(b))+100))
	ag = *I(p.Add(a, v(u(b))+104))
	if u(ag) <= u(q) {
		goto b
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ah = R & 255
	if -1 < R {
		d = ah
		T = 1
		goto m
	}
	if 4294967263 < u(R) {
		goto L
	}
	if u(R) < 4294967234 {
		goto b
	}
	if u(ag) < u(q+2) {
		goto b
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	if bP&192 != 128 {
		goto b
	}
	d = bP&63 | ah<<6&1984
	T = 2
m:
	*I(p.Add(a, v(u(b))+100)) = q + T
	dn = *I(p.Add(a, v(u(b))+148))
	*I(p.Add(a, v(u(b))+148)) = dn + 1
	z = *I(p.Add(a, v(u(b))+108))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if u(d) <= u(do) {
		goto M
	}
	*I(p.Add(a, v(u(b))+96)) = 0
	*I(p.Add(a, v(u(b))+92)) = 14050636
	k = 65533
	goto h
b:
	dJ = *I(p.Add(a, v(u(b))+88))
	*I(p.Add(a, v(u(b))+88)) = dJ + 1
	k = -1
	goto h
N:
	dG = *I(p.Add(a, v(u(b))+148))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	*I(p.Add(a, v(u(b))+148)) = dG + dH
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 2))))
	k = dI
	goto h
O:
	*I(p.Add(a, v(u(b))+92)) = aj + 2
	k = b9
	goto h
L:
	if 4294967279 < u(R) {
		goto P
	}
	if u(ag) < u(q+3) {
		goto b
	}
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 2))))
	if ax&49344 != 32896 {
		goto b
	}
	bQ = ah << 12 & 61440
	ay = bQ | ax<<6&4032
	if u(ay) < 2048 {
		goto b
	}
	bR = ay | i(u(ax)>>8)&63
	bS = 3
	if u(ay) < 55296 {
		d = bR
		T = bS
		goto m
	}
	if 57344 <= u(bQ) {
		d = bR
		T = bS
		goto m
	}
	goto b
P:
	if u(ag) < u(q+4) {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ai&-1061109512 != -2139062032 {
		goto b
	}
	bT = 4
	bU = ai<<(uint(bT)%32)&258048 | ah<<18&1835008
	if u(bU+-1114112) <= 4293918719 {
		goto b
	}
	d = i(u(ai)>>10)&4032 | i(u(ai)>>24)&63 | bU
	T = bT
	goto m
M:
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 1))))
	if dp != 1 {
		aN = z
		goto v
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(bV+d&4095)), 0, 1))))
	if bO == 14050636 {
		goto d
	}
	if -1 < bW {
		goto d
	}
	U = *I(p.Add(a, v(u(b))+132))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV+U&4095)), 0, 1))))
	if dq&64 == 0 {
		goto d
	}
	bX = *I(p.Add(a, v(u(z))+28))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 4, 4)))
	if az == aA {
		goto d
	}
	dr = base.I32_div_s(aA-az, i(84))
	aB = az
	aC = dr
Q:
	aD = i(u(aC) >> 1)
	bY = 84
	bZ = aB + aD*bY
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	ds = base.B2i32(u(aE) < u(d))
	if u(aE) < u(d) {
		goto R
	}
	L = aB
S:
	if u(aE) < u(d) {
		goto T
	}
	aF = aD
U:
	if aF != 0 {
		aB = L
		aC = aF
		goto Q
	}
	if L == aA {
		goto d
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if dt != d {
		goto d
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	if aG == aH {
		goto d
	}
	du = base.I32_div_s(aH-aG, i(84))
	aI = du
	aJ = aG
V:
	aK = i(u(aI) >> 1)
	b0 = 84
	b1 = aJ + aK*b0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	dv = base.B2i32(u(aL) < u(U))
	if u(aL) < u(U) {
		goto W
	}
	A = aJ
X:
	if u(aL) < u(U) {
		goto Y
	}
	aM = aK
Z:
	if aM != 0 {
		aI = aM
		aJ = A
		goto V
	}
	if A == aH {
		goto d
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if dw != U {
		goto d
	}
	b2 = *I(p.Add(a, v(u(b))+88))
	dx = *I(p.Add(a, u(z)))
	if dx != 2 {
		goto aa
	}
	*I(p.Add(a, v(u(b))+140)) = 7
	b3 = A + b2<<1 + 34
ab:
	*I(p.Add(a, v(u(b))+132)) = 0
	*I(p.Add(a, v(u(b))+96)) = 3
	*I(p.Add(a, v(u(b))+92)) = b3
	dy = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+b2<<1)), 28, 2))))
	k = dy
	goto h
v:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	b6 = i(u(d) >> 8)
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(dB+b6<<2)), 0, 4)))
	if b7 != 0 {
		goto ac
	}
	dC = 0
	*H(p.Add(a, v(u(b))+114)) = h(dC)
	*I(p.Add(a, v(u(b))+96)) = 3
	*I(p.Add(a, v(u(b))+92)) = bM
	dD = d | 32768
	*H(p.Add(a, v(u(b))+112)) = h(dD)
	if u(d+-13312) < 6582 {
		k = 64384
		goto h
	}
	b8 = i(u(d) >> 15)
	if 20901 < u(d+-19968) {
		goto ad
	}
	k = b8 | 64320
	goto h
d:
	if bW&1 == 0 {
		b5 = z
		goto ae
	}
	b4 = Fn65415(m, b+88, d, b+156)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto l
	}
	if b4 != 0 {
		goto N
	}
	dA = *I(p.Add(a, v(u(b))+108))
	b5 = dA
ae:
	*I(p.Add(a, v(u(b))+132)) = d
	aN = b5
	goto v
R:
	L = bZ + bY
	goto S
T:
	aF = aC + (aD ^ -1)
	goto U
W:
	A = b1 + b0
	goto X
Y:
	aM = aI + (aK ^ -1)
	goto Z
aa:
	b3 = A + 30
	goto ab
l:
	return 0
ac:
	dE = *I(p.Add(a, v(u(aN))+12))
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(dE+b6)), 0, 1))))
	*I(p.Add(a, v(u(b))+96)) = 768
	aj = b7 + dF*(d&255)<<1
	*I(p.Add(a, v(u(b))+92)) = aj
	b9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	if b9 == 0 {
		bO = aj
		goto K
	}
	goto O
ad:
	k = b8 | 64448
	goto h
C:
	cb = aO
af:
	r = *I(p.Add(a, v(u(b))+32))
	ak = *I(p.Add(a, v(u(b))+36))
	if u(ak) <= u(r) {
		goto c
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	al = V & 255
	if -1 < V {
		e = al
		W = 1
		goto n
	}
	if 4294967263 < u(V) {
		goto ag
	}
	if u(V) < 4294967234 {
		goto c
	}
	if u(ak) < u(r+2) {
		goto c
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	if cc&192 != 128 {
		goto c
	}
	e = cc&63 | al<<6&1984
	W = 2
n:
	*I(p.Add(a, v(u(b))+32)) = r + W
	dK = *I(p.Add(a, v(u(b))+80))
	*I(p.Add(a, v(u(b))+80)) = dK + 1
	C = *I(p.Add(a, v(u(b))+40))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if u(e) <= u(dL) {
		goto ah
	}
	*I(p.Add(a, v(u(b))+28)) = 0
	*I(p.Add(a, v(u(b))+24)) = 14050636
	l = 65533
	goto i
c:
	d6 = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = d6 + 1
	l = -1
	goto i
ai:
	d3 = *I(p.Add(a, v(u(b))+80))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	*I(p.Add(a, v(u(b))+80)) = d3 + d4
	d5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 2))))
	l = d5
	goto i
aj:
	*I(p.Add(a, v(u(b))+24)) = an + 2
	l = cw
	goto i
ag:
	if 4294967279 < u(V) {
		goto ak
	}
	if u(ak) < u(r+3) {
		goto c
	}
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 2))))
	if aP&49344 != 32896 {
		goto c
	}
	cd = al << 12 & 61440
	aQ = cd | aP<<6&4032
	if u(aQ) < 2048 {
		goto c
	}
	ce = aQ | i(u(aP)>>8)&63
	cf = 3
	if u(aQ) < 55296 {
		e = ce
		W = cf
		goto n
	}
	if 57344 <= u(cd) {
		e = ce
		W = cf
		goto n
	}
	goto c
ak:
	if u(ak) < u(r+4) {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if am&-1061109512 != -2139062032 {
		goto c
	}
	cg = 4
	ch = am<<(uint(cg)%32)&258048 | al<<18&1835008
	if u(ch+-1114112) <= 4293918719 {
		goto c
	}
	e = i(u(am)>>10)&4032 | i(u(am)>>24)&63 | ch
	W = cg
	goto n
ah:
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 1))))
	if dM != 1 {
		a5 = C
		goto w
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(ci+e&4095)), 0, 1))))
	if cb == 14050636 {
		goto e
	}
	if -1 < cj {
		goto e
	}
	X = *I(p.Add(a, v(u(b))+64))
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci+X&4095)), 0, 1))))
	if dN&64 == 0 {
		goto e
	}
	ck = *I(p.Add(a, v(u(C))+28))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 4, 4)))
	if aR == aS {
		goto e
	}
	dO = base.I32_div_s(aS-aR, i(84))
	aT = aR
	aU = dO
al:
	aV = i(u(aU) >> 1)
	cl = 84
	cm = aT + aV*cl
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4)))
	dP = base.B2i32(u(aW) < u(e))
	if u(aW) < u(e) {
		goto am
	}
	N = aT
an:
	if u(aW) < u(e) {
		goto ao
	}
	aX = aV
ap:
	if aX != 0 {
		aT = N
		aU = aX
		goto al
	}
	if N == aS {
		goto e
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if dQ != e {
		goto e
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	if aY == aZ {
		goto e
	}
	dR = base.I32_div_s(aZ-aY, i(84))
	a0 = dR
	a1 = aY
aq:
	a2 = i(u(a0) >> 1)
	cn = 84
	co = a1 + a2*cn
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	dS = base.B2i32(u(a3) < u(X))
	if u(a3) < u(X) {
		goto ar
	}
	D = a1
as:
	if u(a3) < u(X) {
		goto at
	}
	a4 = a2
au:
	if a4 != 0 {
		a0 = a4
		a1 = D
		goto aq
	}
	if D == aZ {
		goto e
	}
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if dT != X {
		goto e
	}
	cp = *I(p.Add(a, v(u(b))+20))
	dU = *I(p.Add(a, u(C)))
	if dU != 2 {
		goto av
	}
	*I(p.Add(a, v(u(b))+72)) = 7
	cq = D + cp<<1 + 34
aw:
	*I(p.Add(a, v(u(b))+64)) = 0
	*I(p.Add(a, v(u(b))+28)) = 3
	*I(p.Add(a, v(u(b))+24)) = cq
	dV = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+cp<<1)), 28, 2))))
	l = dV
	goto i
w:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 20, 4)))
	ct = i(u(e) >> 8)
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(dY+ct<<2)), 0, 4)))
	if cu != 0 {
		goto ax
	}
	dZ = 0
	*H(p.Add(a, v(u(b))+46)) = h(dZ)
	*I(p.Add(a, v(u(b))+28)) = 3
	*I(p.Add(a, v(u(b))+24)) = bL
	d0 = e | 32768
	*H(p.Add(a, v(u(b))+44)) = h(d0)
	if u(e+-13312) < 6582 {
		l = 64384
		goto i
	}
	cv = i(u(e) >> 15)
	if 20901 < u(e+-19968) {
		goto ay
	}
	l = cv | 64320
	goto i
e:
	if cj&1 == 0 {
		cs = C
		goto az
	}
	cr = Fn65415(m, b+20, e, b+156)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto l
	}
	if cr != 0 {
		goto ai
	}
	dX = *I(p.Add(a, v(u(b))+40))
	cs = dX
az:
	*I(p.Add(a, v(u(b))+64)) = e
	a5 = cs
	goto w
am:
	N = cm + cl
	goto an
ao:
	aX = aU + (aV ^ -1)
	goto ap
ar:
	D = co + cn
	goto as
at:
	a4 = a0 + (a2 ^ -1)
	goto au
av:
	cq = D + 30
	goto aw
ax:
	d1 = *I(p.Add(a, v(u(a5))+12))
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d1+ct)), 0, 1))))
	*I(p.Add(a, v(u(b))+28)) = 768
	an = cu + d2*(e&255)<<1
	*I(p.Add(a, v(u(b))+24)) = an
	cw = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))))
	if cw == 0 {
		cb = an
		goto af
	}
	goto aj
ay:
	l = cv | 64448
	goto i
r:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 0, 4)))
	ec = *I(p.Add(a, v(u(Y))+12))
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 1))))
	cx = eb + ed<<6
	goto E
G:
	a7 = *I(p.Add(a, v(u(b))+92))
	cz = i(*H(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 2))))
	if cz == 0 {
		goto aA
	}
	*I(p.Add(a, v(u(b))+92)) = a7 + 2
	t = cz
j:
	if t != 0 {
		a6 = t
		goto F
	}
	goto s
aA:
	cA = a7
aB:
	n = 0
	s = *I(p.Add(a, v(u(b))+100))
	ao = *I(p.Add(a, v(u(b))+104))
	if u(ao) <= u(s) {
		c = n
		goto a
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ap = Z & 255
	if -1 < Z {
		f = ap
		aa = 1
		goto o
	}
	if 4294967263 < u(Z) {
		goto aC
	}
	if u(Z) < 4294967234 {
		c = n
		goto a
	}
	if u(ao) < u(s+2) {
		c = n
		goto a
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	if cB&192 != 128 {
		c = n
		goto a
	}
	f = cB&63 | ap<<6&1984
	aa = 2
o:
	*I(p.Add(a, v(u(b))+100)) = s + aa
	ee = *I(p.Add(a, v(u(b))+148))
	*I(p.Add(a, v(u(b))+148)) = ee + 1
	E = *I(p.Add(a, v(u(b))+108))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if u(f) <= u(ef) {
		goto aD
	}
	*I(p.Add(a, v(u(b))+96)) = 0
	*I(p.Add(a, v(u(b))+92)) = 14050636
	t = 65533
	goto j
aE:
	ex = *I(p.Add(a, v(u(b))+148))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	*I(p.Add(a, v(u(b))+148)) = ex + ey
	ez = i(*H(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 2))))
	t = ez
	goto j
aF:
	*I(p.Add(a, v(u(b))+92)) = ar + 2
	t = cV
	goto j
aC:
	if 4294967279 < u(Z) {
		goto aG
	}
	if u(ao) < u(s+3) {
		c = n
		goto a
	}
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 2))))
	if a8&49344 != 32896 {
		c = n
		goto a
	}
	cC = ap << 12 & 61440
	a9 = cC | a8<<6&4032
	if u(a9) < 2048 {
		c = n
		goto a
	}
	cD = a9 | i(u(a8)>>8)&63
	cE = 3
	if u(a9) < 55296 {
		f = cD
		aa = cE
		goto o
	}
	if 57344 <= u(cC) {
		f = cD
		aa = cE
		goto o
	}
	c = n
	goto a
aG:
	if u(ao) < u(s+4) {
		c = n
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aq&-1061109512 != -2139062032 {
		c = n
		goto a
	}
	cF = 4
	cG = aq<<(uint(cF)%32)&258048 | ap<<18&1835008
	if u(cG+-1114112) < 4293918720 {
		c = n
		goto a
	}
	f = i(u(aq)>>10)&4032 | i(u(aq)>>24)&63 | cG
	aa = cF
	goto o
aD:
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 1))))
	if eg != 1 {
		bo = E
		goto x
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(cH+f&4095)), 0, 1))))
	if cA == 14050636 {
		goto f
	}
	if -1 < cI {
		goto f
	}
	ab = *I(p.Add(a, v(u(b))+132))
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(cH+ab&4095)), 0, 1))))
	if eh&64 == 0 {
		goto f
	}
	cJ = *I(p.Add(a, v(u(E))+28))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 4, 4)))
	if ba == bb {
		goto f
	}
	ei = base.I32_div_s(bb-ba, i(84))
	bc = ba
	bd = ei
aH:
	be = i(u(bd) >> 1)
	cK = 84
	cL = bc + be*cK
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	ej = base.B2i32(u(bf) < u(f))
	if u(bf) < u(f) {
		goto aI
	}
	O = bc
aJ:
	if u(bf) < u(f) {
		goto aK
	}
	bg = be
aL:
	if bg != 0 {
		bc = O
		bd = bg
		goto aH
	}
	if O == bb {
		goto f
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if ek != f {
		goto f
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if bh == bi {
		goto f
	}
	el = base.I32_div_s(bi-bh, i(84))
	bj = el
	bk = bh
aM:
	bl = i(u(bj) >> 1)
	cM = 84
	cN = bk + bl*cM
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	em = base.B2i32(u(bm) < u(ab))
	if u(bm) < u(ab) {
		goto aN
	}
	F = bk
aO:
	if u(bm) < u(ab) {
		goto aP
	}
	bn = bl
aQ:
	if bn != 0 {
		bj = bn
		bk = F
		goto aM
	}
	if F == bi {
		goto f
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if en != ab {
		goto f
	}
	cO = *I(p.Add(a, v(u(b))+88))
	eo = *I(p.Add(a, u(E)))
	if eo != 2 {
		goto aR
	}
	*I(p.Add(a, v(u(b))+140)) = 7
	cP = F + cO<<1 + 34
aS:
	*I(p.Add(a, v(u(b))+132)) = 0
	*I(p.Add(a, v(u(b))+96)) = 3
	*I(p.Add(a, v(u(b))+92)) = cP
	ep = i(*H(p.Add(a, base.MemoryEA(m, v(u(F+cO<<1)), 28, 2))))
	t = ep
	goto j
x:
	es = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 20, 4)))
	cS = i(u(f) >> 8)
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(es+cS<<2)), 0, 4)))
	if cT != 0 {
		goto aT
	}
	et = 0
	*H(p.Add(a, v(u(b))+114)) = h(et)
	*I(p.Add(a, v(u(b))+96)) = 3
	*I(p.Add(a, v(u(b))+92)) = bM
	eu = f | 32768
	*H(p.Add(a, v(u(b))+112)) = h(eu)
	if u(f+-13312) < 6582 {
		t = 64384
		goto j
	}
	cU = i(u(f) >> 15)
	if 20901 < u(f+-19968) {
		goto aU
	}
	t = cU | 64320
	goto j
f:
	if cI&1 == 0 {
		cR = E
		goto aV
	}
	cQ = Fn65415(m, b+88, f, b+156)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto l
	}
	if cQ != 0 {
		goto aE
	}
	er = *I(p.Add(a, v(u(b))+108))
	cR = er
aV:
	*I(p.Add(a, v(u(b))+132)) = f
	bo = cR
	goto x
aI:
	O = cL + cK
	goto aJ
aK:
	bg = bd + (be ^ -1)
	goto aL
aN:
	F = cN + cM
	goto aO
aP:
	bn = bj + (bl ^ -1)
	goto aQ
aR:
	cP = F + 30
	goto aS
aT:
	ev = *I(p.Add(a, v(u(bo))+12))
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(ev+cS)), 0, 1))))
	*I(p.Add(a, v(u(b))+96)) = 768
	ar = cT + ew*(f&255)<<1
	*I(p.Add(a, v(u(b))+92)) = ar
	cV = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 2))))
	if cV == 0 {
		cA = ar
		goto aB
	}
	goto aF
aU:
	t = cU | 64448
	goto j
t:
	c = k - l
	goto a
u:
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 4)))
	eH = *I(p.Add(a, v(u(ac))+12))
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(eH)), 0, 1))))
	cW = eG + eI<<6
	goto H
J:
	bq = *I(p.Add(a, v(u(b))+24))
	cY = i(*H(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 2))))
	if cY == 0 {
		goto aW
	}
	*I(p.Add(a, v(u(b))+24)) = bq + 2
	x = cY
k:
	if x == 0 {
		goto s
	}
	bp = x
	goto I
aW:
	cZ = bq
aX:
	o = 0
	w = *I(p.Add(a, v(u(b))+32))
	as = *I(p.Add(a, v(u(b))+36))
	if u(as) <= u(w) {
		c = o
		goto a
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	at = ad & 255
	if -1 < ad {
		g = at
		ae = 1
		goto p
	}
	if 4294967263 < u(ad) {
		goto aY
	}
	if u(ad) < 4294967234 {
		c = o
		goto a
	}
	if u(as) < u(w+2) {
		c = o
		goto a
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	if c0&192 != 128 {
		c = o
		goto a
	}
	g = c0&63 | at<<6&1984
	ae = 2
p:
	*I(p.Add(a, v(u(b))+32)) = w + ae
	eJ = *I(p.Add(a, v(u(b))+80))
	*I(p.Add(a, v(u(b))+80)) = eJ + 1
	G = *I(p.Add(a, v(u(b))+40))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if u(g) <= u(eK) {
		goto aZ
	}
	*I(p.Add(a, v(u(b))+28)) = 0
	*I(p.Add(a, v(u(b))+24)) = 14050636
	x = 65533
	goto k
a0:
	e2 = *I(p.Add(a, v(u(b))+80))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	*I(p.Add(a, v(u(b))+80)) = e2 + e3
	e4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 2))))
	x = e4
	goto k
a1:
	*I(p.Add(a, v(u(b))+24)) = av + 2
	x = dk
	goto k
aY:
	if 4294967279 < u(ad) {
		goto a2
	}
	if u(as) < u(w+3) {
		c = o
		goto a
	}
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 2))))
	if br&49344 != 32896 {
		c = o
		goto a
	}
	c1 = at << 12 & 61440
	bs = c1 | br<<6&4032
	if u(bs) < 2048 {
		c = o
		goto a
	}
	c2 = bs | i(u(br)>>8)&63
	c3 = 3
	if u(bs) < 55296 {
		g = c2
		ae = c3
		goto p
	}
	if 57344 <= u(c1) {
		g = c2
		ae = c3
		goto p
	}
	c = o
	goto a
a2:
	if u(as) < u(w+4) {
		c = o
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if au&-1061109512 != -2139062032 {
		c = o
		goto a
	}
	c4 = 4
	c5 = au<<(uint(c4)%32)&258048 | at<<18&1835008
	if u(c5+-1114112) < 4293918720 {
		c = o
		goto a
	}
	g = i(u(au)>>10)&4032 | i(u(au)>>24)&63 | c5
	ae = c4
	goto p
aZ:
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 1))))
	if eL != 1 {
		bH = G
		goto y
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	c7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c6+g&4095)), 0, 1))))
	if cZ == 14050636 {
		goto g
	}
	if -1 < c7 {
		goto g
	}
	af = *I(p.Add(a, v(u(b))+64))
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c6+af&4095)), 0, 1))))
	if eM&64 == 0 {
		goto g
	}
	c8 = *I(p.Add(a, v(u(G))+28))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 4, 4)))
	if bt == bu {
		goto g
	}
	eN = base.I32_div_s(bu-bt, i(84))
	bv = bt
	bw = eN
a3:
	bx = i(u(bw) >> 1)
	c9 = 84
	da = bv + bx*c9
	by = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 4)))
	eO = base.B2i32(u(by) < u(g))
	if u(by) < u(g) {
		goto a4
	}
	P = bv
a5:
	if u(by) < u(g) {
		goto a6
	}
	bz = bx
a7:
	if bz != 0 {
		bv = P
		bw = bz
		goto a3
	}
	if P == bu {
		goto g
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if eP != g {
		goto g
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	if bA == bB {
		goto g
	}
	eQ = base.I32_div_s(bB-bA, i(84))
	bC = eQ
	bD = bA
a8:
	bE = i(u(bC) >> 1)
	db = 84
	dc = bD + bE*db
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	eR = base.B2i32(u(bF) < u(af))
	if u(bF) < u(af) {
		goto a9
	}
	K = bD
ba:
	if u(bF) < u(af) {
		goto bb
	}
	bG = bE
bc:
	if bG != 0 {
		bC = bG
		bD = K
		goto a8
	}
	if K == bB {
		goto g
	}
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if eS != af {
		goto g
	}
	dd = *I(p.Add(a, v(u(b))+20))
	eT = *I(p.Add(a, u(G)))
	if eT != 2 {
		goto bd
	}
	*I(p.Add(a, v(u(b))+72)) = 7
	de = K + dd<<1 + 34
be:
	*I(p.Add(a, v(u(b))+64)) = 0
	*I(p.Add(a, v(u(b))+28)) = 3
	*I(p.Add(a, v(u(b))+24)) = de
	eU = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+dd<<1)), 28, 2))))
	x = eU
	goto k
y:
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 20, 4)))
	dh = i(u(g) >> 8)
	di = *I(p.Add(a, base.MemoryEA(m, v(u(eX+dh<<2)), 0, 4)))
	if di != 0 {
		goto bf
	}
	eY = 0
	*H(p.Add(a, v(u(b))+46)) = h(eY)
	*I(p.Add(a, v(u(b))+28)) = 3
	*I(p.Add(a, v(u(b))+24)) = bL
	eZ = g | 32768
	*H(p.Add(a, v(u(b))+44)) = h(eZ)
	if u(g+-13312) < 6582 {
		x = 64384
		goto k
	}
	dj = i(u(g) >> 15)
	if 20901 < u(g+-19968) {
		goto bg
	}
	x = dj | 64320
	goto k
g:
	if c7&1 == 0 {
		dg = G
		goto bh
	}
	df = Fn65415(m, b+20, g, b+156)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto l
	}
	if df != 0 {
		goto a0
	}
	eW = *I(p.Add(a, v(u(b))+40))
	dg = eW
bh:
	*I(p.Add(a, v(u(b))+64)) = g
	bH = dg
	goto y
a4:
	P = da + c9
	goto a5
a6:
	bz = bw + (bx ^ -1)
	goto a7
a9:
	K = dc + db
	goto ba
bb:
	bG = bC + (bE ^ -1)
	goto bc
bd:
	de = K + 30
	goto be
bf:
	e0 = *I(p.Add(a, v(u(bH))+12))
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e0+dh)), 0, 1))))
	*I(p.Add(a, v(u(b))+28)) = 768
	av = di + e1*(g&255)<<1
	*I(p.Add(a, v(u(b))+24)) = av
	dk = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	if dk == 0 {
		cZ = av
		goto aX
	}
	goto a1
bg:
	x = dj | 64448
	goto k
}
