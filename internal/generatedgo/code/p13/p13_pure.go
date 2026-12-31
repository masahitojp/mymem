package p13

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p12"
	"sync/atomic"
	p "unsafe"
)

func Fn9164(m *base.Module, l0 int32) {
	m.Wasix_32v1.Proc_exit2(m, l0)
	return
}
func Fn58549(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, dk, c, aL, aM, dl, dm, aN, dn, aO, aP, do, dp, dq, dr, ds i
	var dt, aQ, du, dv, dw, aR, dx, dy, dz, aS, dA, dB, dC, aT, dD, dE i
	var K, dF, dG, dH, dI, dJ, dK, dL, dM, L, dN, dO, dP, dQ, dR, dS i
	var dT, dU, dV, dW, N, dX, af, dY, dZ, d0, d1, d2, d3, d4, d5, d6 i
	var d7, d8, d9, aU, ea, O, aV, aW, aX, eb, ec, ag, P, aY, ah, aZ i
	var a0, a1, ed, a2, ai, ee, ef, aj, a3, eg, eh, ei, ej, ek, el, em i
	var en, eo, ep, A, a4, a5, eq, a6, a7, er, es, et, eu, ev, ew, ex i
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, a8, eH, eI, eJ, eK, a9, eL i
	var Q, eM, ba, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ i
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ak i
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, bb, fr, fs, ft i
	var fu, fv, bc, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, R, fH i
	var al, fI, fJ, fK, fL, fM, T, fN, bd, fO, be, fP, fQ, fR, fS, fT i
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, bf, f5, f6, f7, f8 i
	var bg, f9, ga, gb, gc, bh, gd, ge, gf, gg, am, bi, bj, gh, bk, gi i
	var gj, C, bl, gk, gl, bm, bn, gm, gn, gp, gq, bo, gr, gs, bp, bq i
	var br, bs, bt, bu, bv, gt, gu, gv, bw, gw, gx, gy, bx, gz, gA, gB i
	var by, gC, bz, gD, gE, bA, gF, bB, gG, bC, gH, gI, gJ, gK, gL, gM i
	var gN, bD, gO, gP, gQ, bE, gR, gS, gT, W, bF, gU, X, bG, bH, bI i
	var gV, gW, an, Y, bJ, ao, bK, bL, bM, gX, bN, ap, gY, bO, gZ, bP i
	var g0, g1, g2, bQ, bR, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, E i
	var bS, bT, hd, bU, bV, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho i
	var hp, hq, hr, hs, ht, hu, hv, hw, bW, hx, hy, hz, bX, hA, hB, bY i
	var hC, hD, hE, hF, bZ, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ i
	var aq, hR, b0, hS, hT, hU, hV, hW, b1, hX, hY, hZ, b2, h0, h1, h2 i
	var b3, b4, b5, s, h3, b6, b7, h4, h5, h6, b8, h7, h8, h9, ia, ib i
	var ic, id, ie, b9, ig, ar, ca, ih, cb, ii, ij, ik, il, im, in, io i
	var cc, ip, iq, ir, is, it, cd, iu, iv, iw, t, as, w, ce, cf, ix i
	var iy, iz, cg, ch, iA, iB, iC, iD, iE, iF, iG, ci, iH, iI, iJ, iK i
	var iL, iM, iN, iO, iP, iQ, cj, iR, iS, ck, iT, iU, iV, iW, cl, iX i
	var iY, iZ, i0, cm, i1, i2, i3, i4, i5, at, Z, i6, i7, cn, i8, i9 i
	var ja, co, jb, jc, cp, jd, je, jf, cq, jg, jh, cr, cs, ji, jj, jk i
	var jl, jm, ct, jn, jo, jp, jq, F, cu, jr, js, jt, ju, cv, cw, jv i
	var jw, cx, cy, jx, jy, jz, cz, jA, cA, jB, jC, jD, jE, jF, jG, jH i
	var jI, jJ, au, jK, cB, jL, jM, jN, jO, jP, jQ, l, jR, jS, cC, jT i
	var jU, jV, jW, jX, jY, cD, jZ, j0, j1, j2, j3, j4, j5, cE, j6, cF i
	var j7, j8, j9, ka, kb, kc, cG, kd, ke, kf, cH, kg, kh, ki, kj, kk i
	var kl, km, kn, ko, cI, cJ, aa, ab, av, cK, aw, cL, ax, ay, kp, az i
	var kq, kr, ks, kt, cM, ku, kv, kw, kx, ky, kz, cN, kA, kB, kC, kD i
	var kE, kF, kG, kH, kI, kJ, x, aA, y, cO, cP, kK, kL, kM, cQ, cR i
	var kN, kO, kP, kQ, kR, kS, kT, kU, cS, kV, kW, kX, kY, kZ, aB, k0 i
	var k1, k2, k3, cT, k4, k5, k6, k7, k8, k9, la, lb, cU, lc, ld, le i
	var cV, lf, lg, lh, aC, li, lj, lk, ll, cW, lm, ln, lo, lp, lq, cX i
	var lr, ls, ac, lt, lu, lv, lw, lx, cY, ly, lz, lA, lB, lC, lD, lE i
	var lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU i
	var lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, cZ i
	var mb, ad, mc, aD, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo i
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, c0, c1, aE, c2, my, c3, c4 i
	var z, mz, mA, G, mB, mC, aF, c5, mD, mE, mF, mG, c6, mH, mI, mJ i
	var c7, mK, mL, mM, mN, aG, c8, mO, mP, mQ, mR, c9, mS, mT, mU, da i
	var mV, mW, mX, db, dc, mY, mZ, m0, m1, m2, m3, e, m4, m5, f, g i
	var r, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, aH, aI, ae j
	var ni, nj, nk, aJ, nl, nm, nn, no, np, nq, nr, ns, dd, n, de, nt j
	var o, nu, df, nv, aK, nw, nx j
	var dg, dh, di, dj d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dl, do, dv, dx, dB, dD, dG, dJ, dL, dO, dR, dT, dY, d1, d3, d6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d8, eh, eq, er, ey, eD, eI, eK, eN, eP, eS, eU, fI, fN, fP, fR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fY, f3, gm, gp, gx, gz, gD, gH, gJ, gP, gR, gY, gZ, g4, hd, he
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hl, hq, hs, hy, hA, hD, hT, hY, h0, ic, ix, iA, iH, iR, iT, iX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i1, i9, jb, jq, ju, jB, jD, jM, jU, jZ, ke, kg, kr, kK, kN, k5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k8, lm, lF, lH, lJ, lP, lR, lT, lZ, l2, l4, md, mf, mh, mk, mo
	_, _, _, _, _, _, _, _, _, _ = mx, mE, mI, mK, mP, mT, mV, m0, m2, m4
	q = 0
	r = 0
	dk = m.G0
	c = dk - 12608
	m.G0 = c
	aL = c + 3272
	*J(p.Add(a, base.MemoryEA32(m, u(aL), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(c+3280), 0, 4))) = q
	aM = c + 3284
	*I(p.Add(a, u(aL))) = aM
	*J(p.Add(a, base.MemoryEA32(m, u(c), 3264, 3272))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(c), 3804, 3808))) = q
	*J(p.Add(a, v(u(c))+3796)) = r
	*I(p.Add(a, v(u(c))+3268)) = aM
	dl = 3276
	dm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(3276), 4)))))
	aN = 1
	dn = dm + aN
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3276), 4))), u(dn))
	aO = c + 3816
	*J(p.Add(a, base.MemoryEA32(m, u(aO), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(c+3824), 0, 4))) = q
	aP = c + 3828
	*I(p.Add(a, u(aO))) = aP
	*J(p.Add(a, base.MemoryEA32(m, u(c), 3808, 3816))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(c), 4348, 4352))) = q
	*J(p.Add(a, v(u(c))+v(k[0]))) = r
	*I(p.Add(a, v(u(c))+3812)) = aP
	do = 3820
	dp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(3820), 4)))))
	dq = dp + aN
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3820), 4))), u(dq))
	*J(p.Add(a, base.MemoryEA32(m, 0, 18514968, 18514976))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(c), 4356, 4360))) = q
	*B(p.Add(a, v(u(c))+v(k[1]))) = b(q)
	*I(p.Add(a, base.MemoryEA32(m, u(c), 4368, 4372))) = q
	dr = i(*B(p.Add(a, k[2])))
	if dr != 1 {
		goto p
	}
	ds = 0
	dt = *I(p.Add(a, k[3]))
	if dt == ds {
		goto M
	}
	aQ = Fn52838(m, c+3112, 1, 12936)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aQ), 0, 4))) = 11150416
	dv = Fn59015(m, aQ)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aR = 11
	dx = Fn58550(m, l0, aR)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	e = aR
b:
	m4 = Fn53157(m, c+3264)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto f
	}
	m.G0 = c + 12608
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*I(p.Add(a, base.MemoryEA32(m, u(dc), 0, 4))) = 11150376
	m2 = Fn59015(m, dc)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto f
	}
	e = 10
	goto b
a:
	mZ = i(m.ExcTag)
	nx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	m0 = Fn53157(m, c+3264)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto f
	}
	{
		m.ExcTag = u(mZ)
		m.ExcVals[0] = v(nx)
		m.ExcPending = 1
	}
f:
	return 0
p:
	K = Fn52838(m, c+4416, 3, 12944)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(K), 0, 4))) = 11150376
	dG = Fn9639(m, K+4, 141153, 18)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto O
	}
	dL = Fn59015(m, K)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	L = Fn52838(m, c+4416, 3, 12945)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(L), 0, 4))) = 11150376
	dO = Fn9639(m, L+4, 230658, 62)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto P
	}
	dT = Fn59015(m, L)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = 0
	dW = *I(p.Add(a, k[3]))
	if dW == dV {
		goto Q
	}
	N = Fn52838(m, c+4416, 3, 12946)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(N), 0, 4))) = 11150376
	af = N + 4
	dY = Fn9639(m, af, 1515709, 36)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto g
	}
	d0 = *I(p.Add(a, k[3]))
	d1 = Fn8123(m, af, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto g
	}
	d3 = Fn9639(m, af, 1508907, 4)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto g
	}
	d8 = Fn59015(m, N)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
Q:
	*I(p.Add(a, v(u(c))+2808)) = 11200428
	aU = Fn15420(m, c+2812)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+2952)) = 12884914836
	O = 12948
	aV = 0
	aW = *I(p.Add(a, k[4]))
	if aW == aV {
		goto q
	}
	aX = *I(p.Add(a, base.MemoryEA32(m, u(aW), 52, 56)))
	eb = *I(p.Add(a, base.MemoryEA32(m, u(aX), 4, 8)))
	if eb == 0 {
		goto q
	}
	ec = Fn11504(m, aX, O)
	a = m.M
	ai = ec
r:
	*I(p.Add(a, v(u(c))+48)) = 1068516
	ee = Fn9423(m, c+4416, 8192, ai, c+48)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c), 4400, 4408))) = 0
	if u(ee+-1) <= 8190 {
		goto R
	}
	aj = 0
	A = aj
	a4 = aj
	a5 = aj
S:
	eq = base.B2i32(base.I32_extend8_s(A) < 0)
	if base.I32_extend8_s(A) < 0 {
		goto T
	}
	a6 = c + 4400
U:
	if base.I32_extend8_s(A) < 0 {
		goto V
	}
	a7 = A & 255
W:
	er = Fn9639(m, aU, a6, a7)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto X
	}
	eA = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4411, 4412))))
	if -1 < eA {
		goto Y
	}
	eB = *I(p.Add(a, v(u(c))+v(k[6])))
	eC = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, eB, eC&2147483647)
	a = m.M
Y:
	*I(p.Add(a, v(u(c))+2808)) = 11150376
	eD = Fn59015(m, c+2808)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = 0
	eG = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514976, 18514977))))
	if eG == eF {
		goto Z
	}
	a8 = Fn52838(m, c+2656, 1, 12950)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(a8), 0, 4))) = 11150416
	eI = Fn59015(m, a8)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
Z:
	eK = 0
	a9 = 1
	*B(p.Add(a, base.MemoryEA32(m, 0, 18515084, 18515085))) = b(a9)
	*B(p.Add(a, k[7])) = b(a9)
	Fn58497(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Q = Fn52838(m, c+4416, 3, 12951)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(Q), 0, 4))) = 11150376
	ba = Q + 4
	eN = Fn9639(m, ba, 1520021, 6)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto s
	}
	eP = Fn9639(m, ba, 1371607, 15)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto s
	}
	eU = Fn59015(m, Q)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	Fn57636(m)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *I(p.Add(a, k[8]))
	Fn53414(m, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = 0
	e0 = *I(p.Add(a, k[9]))
	Fn53576(m, e0+72, 18405948, eZ)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *I(p.Add(a, k[10]))
	Fn58551(m, c+4416, e2)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = 0
	e5 = *I(p.Add(a, k[9]))
	Fn53576(m, e5+72, c+4416, e4)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto aa
	}
	fb = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4427, 4428))))
	if -1 < fb {
		goto ab
	}
	fc = *I(p.Add(a, v(u(c))+v(k[11])))
	fd = *I(p.Add(a, v(u(c))+v(k[12])))
	Fn9018(m, fc, fd&2147483647)
	a = m.M
ab:
	fe = 0
	ak = *I(p.Add(a, k[13]))
	if ak == fe {
		goto h
	}
	ff = i(*B(p.Add(a, base.MemoryEA32(m, u(ak), 0, 1))))
	if ff == 0 {
		goto h
	}
	Fn58551(m, c+4416, ak)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *I(p.Add(a, k[9]))
	Fn53577(m, fh+72, c+4416)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto ac
	}
	fn = i(*S(p.Add(a, v(u(c))+v(k[14]))))
	if -1 < fn {
		goto h
	}
	fo = *I(p.Add(a, v(u(c))+v(k[11])))
	fp = *I(p.Add(a, v(u(c))+v(k[12])))
	Fn9018(m, fo, fp&2147483647)
	a = m.M
h:
	fq = *I(p.Add(a, k[9]))
	bb = Fn53539(m, fq+72, 18405976)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = bb ^ 1
	*B(p.Add(a, k[15])) = b(fs)
	if bb != 0 {
		goto t
	}
	ft = 0
	fu = *I(p.Add(a, k[16]))
	fv = i(*S(p.Add(a, k[17])))
	if fv < ft {
		goto ad
	}
	bc = 18405976
ae:
	Fn58551(m, c+4416, bc)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = 0
	fy = *I(p.Add(a, k[9]))
	Fn53576(m, fy+72, c+4416, fx)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto af
	}
	fE = i(*S(p.Add(a, v(u(c))+v(k[14]))))
	if -1 < fE {
		goto t
	}
	fF = *I(p.Add(a, v(u(c))+v(k[11])))
	fG = *I(p.Add(a, v(u(c))+v(k[12])))
	Fn9018(m, fF, fG&2147483647)
	a = m.M
t:
	R = Fn52838(m, c+4416, 3, 12203)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(R), 0, 4))) = 11150376
	al = R + 4
	fI = Fn9639(m, al, 1496537, 21)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto i
	}
	fK = *I(p.Add(a, k[9]))
	Fn53585(m, c+4400, fK+72)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto i
	}
	fM = *I(p.Add(a, v(u(c))+v(k[6])))
	T = i(*S(p.Add(a, v(u(c))+v(k[18]))))
	fN = base.B2i32(T < 0)
	if T < 0 {
		goto ag
	}
	bd = c + 4400
ah:
	fO = *I(p.Add(a, v(u(c))+v(k[19])))
	if T < 0 {
		goto ai
	}
	be = T
aj:
	fP = Fn9639(m, al, bd, be)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto u
	}
	fR = Fn9639(m, al, 1498852, 1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto u
	}
	f0 = i(*S(p.Add(a, v(u(c))+v(k[18]))))
	if -1 < f0 {
		goto ak
	}
	f1 = *I(p.Add(a, v(u(c))+v(k[6])))
	f2 = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, f1, f2&2147483647)
	a = m.M
ak:
	f3 = Fn59015(m, R)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bf = Fn55493(m)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if bf == 10 {
		goto al
	}
	f6 = Fn58550(m, l0, bf)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	e = f6
	goto b
M:
	dz = i(*B(p.Add(a, k[20])))
	if dz != 1 {
		goto p
	}
	aS = Fn52838(m, c+2960, 1, 12935)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aS), 0, 4))) = 11150416
	dB = Fn59015(m, aS)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aT = 11
	dD = Fn58550(m, l0, aT)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	e = aT
	goto b
O:
	dI = i(m.ExcTag)
	m6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dJ = Fn59015(m, K)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	{
		m.ExcTag = u(dI)
		m.ExcVals[0] = v(m6)
		m.ExcPending = 1
	}
	goto a
P:
	dQ = i(m.ExcTag)
	m7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dR = Fn59015(m, L)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	{
		m.ExcTag = u(dQ)
		m.ExcVals[0] = v(m7)
		m.ExcPending = 1
	}
	goto a
g:
	d5 = i(m.ExcTag)
	m8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d6 = Fn59015(m, N)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(d5)
		m.ExcVals[0] = v(m8)
		m.ExcPending = 1
	}
	goto a
q:
	ag = aV
	P = -40
am:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(k[21]))), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(k[22]))), 0, 4)))
	if O < ah {
		goto an
	}
	if O < aY+ah {
		goto ao
	}
an:
	aZ = P + 4
	if aZ != 0 {
		ag = aY + ag
		P = aZ
		goto am
	}
	ai = 0
	goto r
ao:
	a0 = 0
	a1 = ag + O - ah
	if a1 < a0 {
		a2 = a0
		goto ap
	}
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(a1*24+i(k[23]))), 0, 4)))
	a2 = ed
ap:
	ai = a2
	goto r
v:
	ex = i(m.ExcTag)
	nb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ey = Fn15421(m, aU)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	{
		m.ExcTag = u(ex)
		m.ExcVals[0] = v(nb)
		m.ExcPending = 1
	}
	goto a
R:
	a3 = c + 4416
	eg = Fn9478(m, a3)
	a = m.M
	eh = Fn7953(m, c+4400, a3, eg)
	a = m.M
	ei = m.ExcPending
	if ei == 0 {
		en = *I(p.Add(a, v(u(c))+v(k[19])))
		eo = *I(p.Add(a, v(u(c))+v(k[6])))
		ep = i(*B(p.Add(a, base.MemoryEA32(m, u(c), 4411, 4412))))
		A = ep
		a4 = en
		a5 = eo
		goto S
	}
	ej = i(m.ExcTag)
	m9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ek = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4411, 4412))))
	if -1 < ek {
		goto aq
	}
	el = *I(p.Add(a, v(u(c))+v(k[6])))
	em = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, el, em&2147483647)
	a = m.M
aq:
	{
		m.ExcTag = u(ej)
		m.ExcVals[0] = v(m9)
		m.ExcPending = 1
	}
	goto v
X:
	et = i(m.ExcTag)
	na = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eu = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4411, 4412))))
	if -1 < eu {
		goto ar
	}
	ev = *I(p.Add(a, v(u(c))+v(k[6])))
	ew = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, ev, ew&2147483647)
	a = m.M
ar:
	{
		m.ExcTag = u(et)
		m.ExcVals[0] = v(na)
		m.ExcPending = 1
	}
	goto v
T:
	a6 = a5
	goto U
V:
	a7 = a4
	goto W
s:
	eR = i(m.ExcTag)
	nc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eS = Fn59015(m, Q)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	{
		m.ExcTag = u(eR)
		m.ExcVals[0] = v(nc)
		m.ExcPending = 1
	}
	goto a
aa:
	e7 = i(m.ExcTag)
	nd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e8 = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4427, 4428))))
	if -1 < e8 {
		goto as
	}
	e9 = *I(p.Add(a, v(u(c))+v(k[11])))
	fa = *I(p.Add(a, v(u(c))+v(k[12])))
	Fn9018(m, e9, fa&2147483647)
	a = m.M
as:
	{
		m.ExcTag = u(e7)
		m.ExcVals[0] = v(nd)
		m.ExcPending = 1
	}
	goto a
ac:
	fj = i(m.ExcTag)
	ne = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fk = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4427, 4428))))
	if -1 < fk {
		goto at
	}
	fl = *I(p.Add(a, v(u(c))+v(k[11])))
	fm = *I(p.Add(a, v(u(c))+v(k[12])))
	Fn9018(m, fl, fm&2147483647)
	a = m.M
at:
	{
		m.ExcTag = u(fj)
		m.ExcVals[0] = v(ne)
		m.ExcPending = 1
	}
	goto a
ad:
	bc = fu
	goto ae
af:
	fA = i(m.ExcTag)
	nf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fB = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4427, 4428))))
	if -1 < fB {
		goto au
	}
	fC = *I(p.Add(a, v(u(c))+v(k[11])))
	fD = *I(p.Add(a, v(u(c))+v(k[12])))
	Fn9018(m, fC, fD&2147483647)
	a = m.M
au:
	{
		m.ExcTag = u(fA)
		m.ExcVals[0] = v(nf)
		m.ExcPending = 1
	}
	goto a
i:
	fX = i(m.ExcTag)
	nh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fY = Fn59015(m, R)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(fX)
		m.ExcVals[0] = v(nh)
		m.ExcPending = 1
	}
	goto a
u:
	fT = i(m.ExcTag)
	ng = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fU = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4411, 4412))))
	if -1 < fU {
		goto av
	}
	fV = *I(p.Add(a, v(u(c))+v(k[6])))
	fW = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, fV, fW&2147483647)
	a = m.M
av:
	{
		m.ExcTag = u(fT)
		m.ExcVals[0] = v(ng)
		m.ExcPending = 1
	}
	goto i
ag:
	bd = fM
	goto ah
ai:
	be = fO
	goto aj
al:
	f8 = *I(p.Add(a, k[9]))
	bg = Fn53578(m, f8+72)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if bg == 10 {
		goto aw
	}
	ga = Fn58550(m, l0, bg)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	e = ga
	goto b
aw:
	gc = i(*B(p.Add(a, k[20])))
	if gc != 0 {
		goto w
	}
	bh = 0
	aH = 0
	*J(p.Add(a, k[24])) = aH
	*J(p.Add(a, k[25])) = aH
	*J(p.Add(a, k[26])) = aH
	*B(p.Add(a, k[27])) = b(bh)
	*I(p.Add(a, k[28])) = bh
	Fn53123(m, 18514204, 71, 504676, 1720)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = i(*B(p.Add(a, k[29])))
	if ge != 1 {
		goto ax
	}
	gf = 0
	gg = *I(p.Add(a, k[30]))
	am = i(*S(p.Add(a, k[31])))
	if am < gf {
		goto ay
	}
	bi = am
az:
	bj = Fn9055(m, bi+36)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*I(p.Add(a, k[32])) = bj
	bk = 0
	gi = *I(p.Add(a, k[33]))
	gj = m.G0
	C = gj - 16
	m.G0 = C
	*I(p.Add(a, base.MemoryEA32(m, u(C), 12, 16))) = bk
	bl = Fn9165(m, C+12)
	a = m.M
	if bl == bk {
		goto aA
	}
	gk = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(gk+28), 0, 4))) = bl
	bm = -1
aB:
	m.G0 = C + 16
	*I(p.Add(a, v(u(c))+36)) = bm
	if am < 0 {
		goto aC
	}
	bn = 18405948
aD:
	*I(p.Add(a, v(u(c))+32)) = bn
	gm = Fn9424(m, bj, 47859, c+32)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = 0
	gq = *I(p.Add(a, k[32]))
	bo = Fn9385(m, gq, 1409936)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*I(p.Add(a, k[34])) = bo
	if bo != 0 {
		goto x
	}
	gs = m.G4
	bp = *I(p.Add(a, base.MemoryEA32(m, u(gs), 0, 4)))
	bq = *I(p.Add(a, k[35]))
	if bq != 0 {
		bs = bq
		goto aE
	}
	br = 17643464
	*I(p.Add(a, k[35])) = br
	bs = br
aE:
	bt = bp >> 31
	bu = bp ^ bt - bt
	if 79 < u(bu) {
		goto aF
	}
	bv = bu
aG:
	gt = i(*H(p.Add(a, base.MemoryEA32(m, u(bv<<1), 9714976, 9714978))))
	gu = *I(p.Add(a, base.MemoryEA32(m, u(bs), 20, 24)))
	gv = Fn9264(m, gt+9713392, gu)
	a = m.M
	*I(p.Add(a, v(u(c))+v(k[11]))) = gv
	bw = Fn58552(m, c+2504, c+4416)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bw), 0, 4))) = 11150416
	gx = Fn59015(m, bw)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	bx = 11
	gz = Fn58550(m, l0, bx)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	e = bx
	goto b
w:
	gJ = 0
	gK = *I(p.Add(a, k[36]))
	gL = *I(p.Add(a, k[37]))
	gM = Fn57631(m, 256, gK, gL)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM != 0 {
		goto aH
	}
	bD = Fn52838(m, c+2352, 1, 12954)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bD), 0, 4))) = 11150416
	gP = Fn59015(m, bD)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	bE = 11
	gR = Fn58550(m, l0, bE)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	e = bE
	goto b
x:
	bA = 0
	aI = 0
	*J(p.Add(a, k[38])) = aI
	*J(p.Add(a, k[39])) = aI
	*J(p.Add(a, k[40])) = aI
	*B(p.Add(a, k[41])) = b(bA)
	*I(p.Add(a, k[42])) = bA
	Fn53123(m, 18514244, 70, 504676, 1747)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	bB = Fn57584(m)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*I(p.Add(a, k[43])) = bB
	if bB != 0 {
		goto w
	}
	bC = 11
	gH = Fn58550(m, l0, bC)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	e = bC
	goto b
ax:
	gB = 0
	*I(p.Add(a, k[32])) = gB
	by = Fn57584(m)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*I(p.Add(a, k[34])) = by
	if by != 0 {
		goto x
	}
	bz = 11
	gD = Fn58550(m, l0, bz)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	e = bz
	goto b
ay:
	bi = gg
	goto az
aA:
	gl = *I(p.Add(a, v(u(C))+12))
	bm = gl
	goto aB
aC:
	bn = gi
	goto aD
aF:
	bv = 0
	goto aG
aH:
	*I(p.Add(a, v(u(c))+2200)) = 11200428
	gT = 0
	ae = *J(p.Add(a, k[44]))
	W = *I(p.Add(a, k[45]))
	bF = Fn15420(m, c+2204)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+2344)) = 12884914843
	X = 12955
	bG = 0
	bH = *I(p.Add(a, k[4]))
	if bH == bG {
		goto y
	}
	bI = *I(p.Add(a, base.MemoryEA32(m, u(bH), 52, 56)))
	gV = *I(p.Add(a, base.MemoryEA32(m, u(bI), 4, 8)))
	if gV == 0 {
		goto y
	}
	gW = Fn11504(m, bI, X)
	a = m.M
	ap = gW
z:
	gY = base.B2i32(1073741823 < v(ae))
	if 1073741823 < v(ae) {
		goto aI
	}
	bO = 77
aJ:
	*I(p.Add(a, base.MemoryEA32(m, u(c+24), 0, 4))) = bO
	dg = base.F64_convert_i64_u(ae)
	if 1073741823 < v(ae) {
		goto aK
	}
	dh = dg
aL:
	di = d(0.0009765625)
	*D(p.Add(a, base.MemoryEA32(m, u(c+16), 0, 8))) = base.F64_mul(base.F64_mul(dh, di), di)
	gZ = base.B2i32(1073741823 < u(W))
	if 1073741823 < u(W) {
		goto aM
	}
	dj = d(9.5367431640625e-07)
aN:
	*D(p.Add(a, u(c))) = base.F64_mul(dj, base.F64_convert_i32_u(W))
	if 1073741823 < u(W) {
		goto aO
	}
	bP = 77
aP:
	*I(p.Add(a, v(u(c))+8)) = bP
	g0 = *I(p.Add(a, k[46]))
	*I(p.Add(a, v(u(c))+12)) = g0
	g1 = Fn9423(m, c+4416, 8192, ap, c)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+v(k[6]))) = 0
	if u(g1+-1) <= 8190 {
		goto aQ
	}
	bQ = 0
	E = bQ
	bS = gT
	bT = bQ
aR:
	hd = base.B2i32(base.I32_extend8_s(E) < 0)
	if base.I32_extend8_s(E) < 0 {
		goto aS
	}
	bU = c + 4400
aT:
	if base.I32_extend8_s(E) < 0 {
		goto aU
	}
	bV = E & 255
aV:
	he = Fn9639(m, bF, bU, bV)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto aW
	}
	hn = i(*S(p.Add(a, v(u(c))+v(k[18]))))
	if -1 < hn {
		goto aX
	}
	ho = *I(p.Add(a, v(u(c))+v(k[6])))
	hp = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, ho, hp&2147483647)
	a = m.M
aX:
	*I(p.Add(a, v(u(c))+2200)) = 11150376
	hq = Fn59015(m, c+2200)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = 0
	ht = *I(p.Add(a, k[45]))
	hu = *I(p.Add(a, k[46]))
	hv = Fn53710(m, ht, hu)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if hv == 10 {
		goto aY
	}
	bW = Fn52838(m, c+2048, 1, 12956)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bW), 0, 4))) = 11150416
	hy = Fn59015(m, bW)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	bX = 11
	hA = Fn58550(m, l0, bX)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	e = bX
	goto b
y:
	an = bG
	Y = -40
aZ:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(Y+i(k[21]))), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(Y+i(k[22]))), 0, 4)))
	if X < ao {
		goto a0
	}
	if X < bJ+ao {
		goto a1
	}
a0:
	bK = Y + 4
	if bK != 0 {
		an = bJ + an
		Y = bK
		goto aZ
	}
	ap = 0
	goto z
a1:
	bL = 0
	bM = an + X - ao
	if bM < bL {
		bN = bL
		goto a2
	}
	gX = *I(p.Add(a, base.MemoryEA(m, v(u(bM*24+i(k[23]))), 0, 4)))
	bN = gX
a2:
	ap = bN
	goto z
aI:
	bO = 71
	goto aJ
aK:
	dh = base.F64_mul(dg, d(0.0009765625))
	goto aL
aM:
	dj = d(9.313225746154785e-10)
	goto aN
aO:
	bP = 71
	goto aP
A:
	hk = i(m.ExcTag)
	nk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hl = Fn15421(m, bF)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	{
		m.ExcTag = u(hk)
		m.ExcVals[0] = v(nk)
		m.ExcPending = 1
	}
	goto a
aQ:
	bR = c + 4416
	g3 = Fn9478(m, bR)
	a = m.M
	g4 = Fn7953(m, c+4400, bR, g3)
	a = m.M
	g5 = m.ExcPending
	if g5 == 0 {
		ha = *I(p.Add(a, v(u(c))+v(k[19])))
		hb = *I(p.Add(a, v(u(c))+v(k[6])))
		hc = i(*B(p.Add(a, v(u(c))+v(k[18]))))
		E = hc
		bS = ha
		bT = hb
		goto aR
	}
	g6 = i(m.ExcTag)
	ni = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g7 = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4411, 4412))))
	if -1 < g7 {
		goto a3
	}
	g8 = *I(p.Add(a, v(u(c))+v(k[6])))
	g9 = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, g8, g9&2147483647)
	a = m.M
a3:
	{
		m.ExcTag = u(g6)
		m.ExcVals[0] = v(ni)
		m.ExcPending = 1
	}
	goto A
aW:
	hg = i(m.ExcTag)
	nj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hh = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 4411, 4412))))
	if -1 < hh {
		goto a4
	}
	hi = *I(p.Add(a, v(u(c))+v(k[6])))
	hj = *I(p.Add(a, v(u(c))+v(k[5])))
	Fn9018(m, hi, hj&2147483647)
	a = m.M
a4:
	{
		m.ExcTag = u(hg)
		m.ExcVals[0] = v(nj)
		m.ExcPending = 1
	}
	goto A
aS:
	bU = bT
	goto aT
aU:
	bV = bS
	goto aV
aY:
	bY = Fn52838(m, c+1896, 3, 12957)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(bY), 0, 4))) = 11150376
	hD = Fn59015(m, bY)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	Fn53279(m)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	bZ = 0
	aJ = 0
	*J(p.Add(a, k[47])) = aJ
	*J(p.Add(a, k[48])) = aJ
	*J(p.Add(a, k[49])) = aJ
	*B(p.Add(a, k[50])) = b(bZ)
	*I(p.Add(a, k[51])) = bZ
	Fn53123(m, 18425304, 46, 506371, 98)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	Fn57463(m)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	Fn57467(m)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	Fn58842(m)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *I(p.Add(a, k[52]))
	Fn56925(m, hK)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	Fn57633(m)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	Fn54941(m)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = 0
	hP = l0 ^ 1
	*B(p.Add(a, k[53])) = b(hP)
	nl = *J(p.Add(a, k[54]))
	*J(p.Add(a, k[54])) = nl | 1
	if l0 == hO {
		goto a5
	}
	Fn57469(m)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
a5:
	aq = Fn54843(m, 18408256, 0, l0, c+1892, c+4400)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	if aq == 10 {
		goto a6
	}
	if aq != 65 {
		goto a7
	}
	b0 = Fn52838(m, c+1740, 1, 12959)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(b0), 0, 4))) = 11150416
	hT = Fn59015(m, b0)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
a7:
	hV = Fn58550(m, l0, aq)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	e = hV
	goto b
a6:
	nm = *J(p.Add(a, v(u(c))+v(k[6])))
	if 8191 < v(nm) {
		goto a8
	}
	b1 = Fn52838(m, c+1588, 1, 12960)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(b1), 0, 4))) = 11150416
	hY = Fn59015(m, b1)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	b2 = 11
	h0 = Fn58550(m, l0, b2)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	e = b2
	goto b
a8:
	Fn53962(m)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	b3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b3, i(18416520), 4))), u(b3))
	b4 = 5
	*I(p.Add(a, k[55])) = b4
	b5 = b4
	s = 64
a9:
	switch b5 + -3 {
	case 0:
		goto ba
	default:
	case 2:
		goto bb
	}
	nn = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s+18416520, i(0), 8))), v(nn))
B:
	if s != 8192 {
		h3 = *I(p.Add(a, k[55]))
		b5 = h3
		s = s + 64
		goto a9
	}
	b6 = *I(p.Add(a, k[56]))
	if 5 < u(b6) {
		goto j
	}
	if i(1)<<(uint(b6)%32)&46 == 0 {
		goto j
	}
	b7 = Fn54597(m)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if b7 == 10 {
		goto j
	}
	h5 = Fn58550(m, l0, b7)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	e = h5
	goto b
bb:
	np = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s+18416520, i(0), 8))), v(np))
	goto B
ba:
	no = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s+18416520, i(0), 8))), v(no))
	goto B
j:
	nq = *J(p.Add(a, v(u(c))+v(k[6])))
	b8 = Fn57347(m, l0, nq, c+1576)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if b8 == 10 {
		goto bc
	}
	h8 = Fn58550(m, l0, b8)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	e = h8
	goto b
bc:
	ia = *I(p.Add(a, k[57]))
	if ia != 0 {
		goto bd
	}
	Fn58989(m, 205307, 504676, 1874)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto c
bd:
	ic = Fn55061(m)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if l0 == 0 {
		goto be
	}
	ie = 0
	b9 = *I(p.Add(a, k[46]))
	if b9 == ie {
		goto C
	}
	ig = *I(p.Add(a, k[58]))
	ar = ig + 8872
	ca = b9
bf:
	ih = *I(p.Add(a, base.MemoryEA32(m, u(ar), 0, 4)))
	if ih != 0 {
		goto bg
	}
	cb = ca + -1
	if cb == 0 {
		goto C
	}
	ar = ar + 9120
	ca = cb
	goto bf
d:
	mq = 0
	*B(p.Add(a, k[59])) = b(mq)
	mr = Fn58715(m)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if mr == 0 {
		goto bh
	}
	Fn58989(m, 781298, 504676, 2327)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	goto c
bi:
	mo = Fn59015(m, ad)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto d
bj:
	mm = Fn58550(m, 0, cq)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	e = mm
	goto b
D:
	cU = Fn58556(m, l0)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if cU == 10 {
		goto bk
	}
	ld = Fn58550(m, l0, cU)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	e = ld
	goto b
be:
	iZ = Fn54572(m, 18407788, 18407792)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if iZ != 0 {
		goto bl
	}
	cm = 117
	i1 = Fn58550(m, 0, cm)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	e = cm
	goto b
C:
	ij = i(*B(p.Add(a, k[20])))
	if ij != 1 {
		goto bm
	}
	Fn58989(m, 427958, 504676, 1881)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto c
bg:
	Fn58989(m, 1469661, 504676, 1879)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto c
bm:
	il = *I(p.Add(a, k[57]))
	nr = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, il, i(2856), 8)))))
	if nr == 8204 {
		goto bn
	}
	Fn58989(m, 907326, 504676, 1884)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto c
bn:
	ns = *J(p.Add(a, v(u(c))+1576))
	if ns == 8204 {
		goto bo
	}
	Fn58989(m, 907274, 504676, 1886)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto c
bo:
	io = *I(p.Add(a, k[57]))
	dd = 8204
	cc = Fn57318(m, io, dd, dd, 1)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if cc == 10 {
		goto bp
	}
	iq = Fn58550(m, 1, cc)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	e = iq
	goto b
bp:
	is = *I(p.Add(a, k[57]))
	Fn57322(m, is)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	cd = Fn58554(m, 1)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if cd == 10 {
		goto bq
	}
	iv = Fn58550(m, 1, cd)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	e = iv
	goto b
bq:
	f = c + i(k[60])
	t = c + 3264
	as = 1
	w = 0
	n = 0
	*J(p.Add(a, base.MemoryEA32(m, u(f), 544, 552))) = n
	ce = c + 3816
	*J(p.Add(a, base.MemoryEA32(m, u(ce), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA32(m, u(f), 1120, 1128))) = n
	*B(p.Add(a, base.MemoryEA32(m, u(f), 1128, 1129))) = b(as)
	*I(p.Add(a, v(u(f))+1084)) = w
	*J(p.Add(a, v(u(f))+1076)) = n
	cf = c + 3828
	*I(p.Add(a, v(u(f))+548)) = cf
	*I(p.Add(a, base.MemoryEA32(m, u(c+3824), 0, 4))) = w
	*I(p.Add(a, u(ce))) = cf
	ix = 556
	iy = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(556), 4)))))
	iz = iy + as
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(556), 4))), u(iz))
	*J(p.Add(a, u(f))) = n
	cg = c + 3272
	*J(p.Add(a, base.MemoryEA32(m, u(cg), 0, 8))) = n
	*I(p.Add(a, v(u(f))+540)) = w
	*J(p.Add(a, v(u(f))+532)) = n
	*I(p.Add(a, base.MemoryEA32(m, u(c+3280), 0, 4))) = w
	ch = c + 3284
	*I(p.Add(a, v(u(f))+4)) = ch
	*I(p.Add(a, u(cg))) = ch
	iA = 12
	iB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(12), 4)))))
	iC = iB + as
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(12), 4))), u(iC))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = n
	*H(p.Add(a, v(u(f))+1088)) = h(w)
	*B(p.Add(a, v(u(f))+1090)) = b(w)
	*I(p.Add(a, v(u(f))+1112)) = t
	Fn57559(m, t)
	a = m.M
	iD = *I(p.Add(a, v(u(c))+1892))
	iE = Fn53285(m, 0, iD, c+3264)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	Fn57561(m, c+3264)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if iE != 0 {
		goto br
	}
	ci = 11
	iH = Fn58550(m, 1, ci)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	e = ci
	goto b
br:
	Fn58844(m)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	Fn58690(m)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = Fn58841(m)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = *I(p.Add(a, k[61]))
	Fn58691(m, iN, iL)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = Fn54890(m)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if iP == 10 {
		goto bs
	}
	cj = 11
	iR = Fn58550(m, 1, cj)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	e = cj
	goto b
bs:
	ck = 0
	iT = Fn54497(m, ck, ck)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	iV = Fn54573(m, 18407788, 18407792)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if iV != 0 {
		goto D
	}
	cl = 118
	iX = Fn58550(m, 1, cl)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	e = cl
	goto b
bl:
	Fn53767(m)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *I(p.Add(a, k[9]))
	Fn53418(m, i4)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	de = *J(p.Add(a, v(u(c))+1576))
	if de == 0 {
		goto bt
	}
	*J(p.Add(a, v(u(c))+v(k[6]))) = de
bt:
	at = *I(p.Add(a, k[57]))
	Z = *I(p.Add(a, base.MemoryEA32(m, u(at), 2608, 2612)))
	if u(Z) < 7 {
		goto bu
	}
	Fn58989(m, 776646, 504676, 1976)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	goto c
bu:
	if Z == 6 {
		cr = at
		goto E
	}
	i7 = i(*B(p.Add(a, k[20])))
	if i7 != 1 {
		goto bv
	}
	*I(p.Add(a, v(u(c))+v(k[11]))) = Z
	cn = Fn53425(m, c+1424, 1, 13872, c+4416)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(cn), 0, 4))) = 11150416
	i9 = Fn59015(m, cn)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	co = 11
	jb = Fn58550(m, 0, co)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	e = co
	goto b
E:
	nt = *J(p.Add(a, v(u(c))+v(k[6])))
	cs = Fn57483(m, cr, nt)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if cs == 10 {
		goto bw
	}
	jj = Fn58550(m, 0, cs)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	e = jj
	goto b
bv:
	cp = Fn57470(m, at)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if cp == 10 {
		goto bx
	}
	je = Fn58550(m, 0, cp)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	e = je
	goto b
bx:
	cq = Fn58555(m, c+4400)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if cq != 10 {
		goto bj
	}
	jh = *I(p.Add(a, k[57]))
	cr = jh
	goto E
bw:
	jl = *I(p.Add(a, k[62]))
	Fn55030(m, jl)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	ct = Fn54889(m)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if ct == 10 {
		goto by
	}
	jo = Fn58550(m, 0, ct)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	e = jo
	goto b
by:
	jq = 0
	F = i(*B(p.Add(a, k[20])))
	cu = *I(p.Add(a, k[3]))
	if u(cu) < 6 {
		goto F
	}
	if F&1 != 0 {
		goto F
	}
	Fn58989(m, 460721, 504676, 2021)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto c
F:
	if F&1 != 0 {
		cx = cu
		goto bz
	}
	js = *I(p.Add(a, k[57]))
	Fn57322(m, js)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	ju = 0
	cv = i(*B(p.Add(a, k[63])))
	cw = i(*B(p.Add(a, k[64])))
	if cv == cw {
		goto bA
	}
	*B(p.Add(a, k[64])) = b(cv)
	Fn57197(m)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	*B(p.Add(a, k[64])) = b(cw)
bA:
	jw = *I(p.Add(a, k[3]))
	cx = jw
bz:
	cy = *I(p.Add(a, k[65]))
	if 5 < u(cx) {
		au = cy
		goto k
	}
	jx = *I(p.Add(a, k[57]))
	jy = i(*B(p.Add(a, base.MemoryEA32(m, u(cy), 154, 155))))
	Fn57471(m, jx, base.B2i32(Z == 6)&(jy^1))
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	cz = *I(p.Add(a, k[65]))
	jA = i(*B(p.Add(a, base.MemoryEA32(m, u(cz), 152, 153))))
	if jA != 1 {
		goto bB
	}
	cA = 11
	jB = Fn58550(m, 0, cA)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	e = cA
	goto b
bC:
	j1 = *I(p.Add(a, k[65]))
	j2 = i(*B(p.Add(a, base.MemoryEA32(m, u(j1), 154, 155))))
	if j2 != 0 {
		goto l
	}
	j3 = *I(p.Add(a, base.MemoryEA32(m, u(l), 8, 12)))
	if j3 == 0 {
		goto l
	}
	if F&1 == 0 {
		goto bD
	}
	Fn58989(m, 460768, 504676, 2121)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto c
bE:
	cC = Fn52838(m, c+1272, 1, 12964)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(cC), 0, 4))) = 11150416
	jU = Fn59015(m, cC)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	jW = Fn57492(m, 1)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW == 0 {
		goto bF
	}
	Fn58989(m, 204216, 504676, 2087)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto c
k:
	jK = i(*B(p.Add(a, base.MemoryEA32(m, u(au), 152, 153))))
	if jK != 1 {
		goto bG
	}
	cB = Fn52838(m, c+1120, 2, 12965)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(cB), 0, 4))) = 11150336
	jM = Fn59015(m, cB)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
bG:
	jO = *I(p.Add(a, k[3]))
	if jO != 0 {
		goto G
	}
	jP = i(*B(p.Add(a, k[20])))
	if jP&1 != 0 {
		goto G
	}
	Fn54954(m)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
G:
	l = Fn57492(m, 0)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if l != 0 {
		goto bC
	}
	Fn58989(m, 207149, 504676, 2106)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	goto c
bB:
	jD = 0
	jE = 1
	*B(p.Add(a, k[66])) = b(jE)
	jF = *I(p.Add(a, k[3]))
	if jF != 0 {
		au = cz
		goto k
	}
	jG = *I(p.Add(a, k[9]))
	jH = Fn53549(m, jG)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if jH != 0 {
		goto bE
	}
	jJ = *I(p.Add(a, k[65]))
	au = jJ
	goto k
bF:
	cD = 11
	jZ = Fn58550(m, 0, cD)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	e = cD
	goto b
l:
	cI = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	cJ = l + 4
	if cI == cJ {
		goto bH
	}
	aa = cI
bI:
	ab = *I(p.Add(a, base.MemoryEA32(m, u(aa), 24, 28)))
	if ab == 0 {
		goto bJ
	}
	av = *I(p.Add(a, base.MemoryEA32(m, u(ab), 16, 20)))
	if av == 0 {
		goto bK
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ab), 20, 24))) = av
	Fn9058(m, av)
	a = m.M
bK:
	Fn9058(m, ab)
	a = m.M
bJ:
	cK = *I(p.Add(a, v(u(aa))+4))
	if cK == 0 {
		goto bL
	}
	aw = cK
bM:
	cL = *I(p.Add(a, base.MemoryEA32(m, u(aw), 0, 4)))
	if cL != 0 {
		aw = cL
		goto bM
	}
	az = aw
bN:
	if az != cJ {
		aa = az
		goto bI
	}
bH:
	kq = *I(p.Add(a, base.MemoryEA32(m, u(l), 4, 8)))
	Fn57462(m, l, kq)
	a = m.M
	Fn9058(m, l)
	a = m.M
	kr = 0
	ks = *I(p.Add(a, k[57]))
	kt = 1
	base.AtomicStore32_8(m, ks, i(2745), kt)
	cM = *I(p.Add(a, k[65]))
	ku = i(*B(p.Add(a, base.MemoryEA32(m, u(cM), 154, 155))))
	if ku != 0 {
		goto bO
	}
	kv = i(*B(p.Add(a, base.MemoryEA32(m, u(cM), 155, 156))))
	if kv != 1 {
		goto bP
	}
bO:
	Fn53778(m)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if F&1 != 0 {
		goto bQ
	}
	kx = *I(p.Add(a, k[57]))
	Fn57328(m, kx)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
bQ:
	kz = *I(p.Add(a, k[57]))
	cN = Fn57259(m, kz)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if cN == 10 {
		goto bR
	}
	kB = Fn58550(m, 0, cN)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	e = kB
	goto b
bD:
	j5 = *I(p.Add(a, k[9]))
	cE = Fn53429(m, j5, -2, 1)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if cE != 0 {
		goto bS
	}
	cF = 1
	j7 = 0
	j8 = *I(p.Add(a, k[67]))
	j9 = *I(p.Add(a, k[68]))
	ka = *I(p.Add(a, k[69]))
	kb = Fn53472(m, cF, 4, -2, j8, j9, ka, cF, j7)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb == 10 {
		goto H
	}
	cG = Fn52838(m, c+968, 1, 12967)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(cG), 0, 4))) = 11150416
	ke = Fn59015(m, cG)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	cH = 11
	kg = Fn58550(m, 0, cH)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	e = cH
	goto b
H:
	kj = Fn53164(m, 0)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	kl = *I(p.Add(a, k[70]))
	*I(p.Add(a, base.MemoryEA32(m, u(kl), 52, 56))) = kj
	Fn57468(m, l)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *I(p.Add(a, k[57]))
	Fn57097(m, kn, 1)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto l
bS:
	Fn53430(m, cE)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto H
bL:
	ax = aa
bT:
	ay = *I(p.Add(a, base.MemoryEA32(m, u(ax), 8, 12)))
	kp = *I(p.Add(a, base.MemoryEA32(m, u(ay), 0, 4)))
	if ax != kp {
		ax = ay
		goto bT
	}
	az = ay
	goto bN
m:
	kH = *I(p.Add(a, v(u(c))+1892))
	if kH == 0 {
		goto I
	}
	kI = i(*B(p.Add(a, k[20])))
	if kI != 1 {
		goto bU
	}
	Fn58989(m, 427958, 504676, 2180)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	goto c
bR:
	kF = *I(p.Add(a, k[57]))
	Fn57322(m, kF)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto m
bP:
	if F&1 == 0 {
		goto m
	}
	kD = i(*B(p.Add(a, k[20])))
	if kD&255 != 0 {
		goto m
	}
	Fn58989(m, 427978, 504676, 2176)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto c
I:
	cS = Fn58554(m, 0)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if cS == 10 {
		goto J
	}
	kW = *I(p.Add(a, k[3]))
	if 4 < u(kW) {
		goto J
	}
	kX = Fn58550(m, 0, cS)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	e = kX
	goto b
bU:
	g = c + i(k[60])
	x = c + 3264
	aA = 1
	y = 0
	o = 0
	*J(p.Add(a, base.MemoryEA32(m, u(g), 544, 552))) = o
	cO = c + 3816
	*J(p.Add(a, base.MemoryEA32(m, u(cO), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA32(m, u(g), 1120, 1128))) = o
	*B(p.Add(a, base.MemoryEA32(m, u(g), 1128, 1129))) = b(aA)
	*I(p.Add(a, v(u(g))+1084)) = y
	*J(p.Add(a, v(u(g))+1076)) = o
	cP = c + 3828
	*I(p.Add(a, v(u(g))+548)) = cP
	*I(p.Add(a, base.MemoryEA32(m, u(c+3824), 0, 4))) = y
	*I(p.Add(a, u(cO))) = cP
	kK = 556
	kL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(556), 4)))))
	kM = kL + aA
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(556), 4))), u(kM))
	*J(p.Add(a, u(g))) = o
	cQ = c + 3272
	*J(p.Add(a, base.MemoryEA32(m, u(cQ), 0, 8))) = o
	*I(p.Add(a, v(u(g))+540)) = y
	*J(p.Add(a, v(u(g))+532)) = o
	*I(p.Add(a, base.MemoryEA32(m, u(c+3280), 0, 4))) = y
	cR = c + 3284
	*I(p.Add(a, v(u(g))+4)) = cR
	*I(p.Add(a, u(cQ))) = cR
	kN = 12
	kO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(12), 4)))))
	kP = kO + aA
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(12), 4))), u(kP))
	*J(p.Add(a, v(u(g))+1104)) = 12231
	*J(p.Add(a, v(u(g))+1096)) = o
	*H(p.Add(a, v(u(g))+1088)) = h(y)
	*B(p.Add(a, v(u(g))+1090)) = b(y)
	*I(p.Add(a, v(u(g))+1112)) = x
	Fn57559(m, x)
	a = m.M
	kQ = *I(p.Add(a, v(u(c))+1892))
	Fn53294(m, 0, kQ, c+3264)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	Fn57561(m, c+3264)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = *I(p.Add(a, k[57]))
	Fn57097(m, kT, 1)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	goto I
J:
	Fn58690(m)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	aB = Fn58841(m)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = i(*B(p.Add(a, k[2])))
	if k1 != 1 {
		goto bV
	}
	k2 = *I(p.Add(a, base.MemoryEA32(m, u(aB), 0, 4)))
	k3 = *I(p.Add(a, base.MemoryEA32(m, u(aB), 4, 8)))
	if k2 == k3 {
		goto K
	}
	cT = Fn52838(m, c+816, 3, 12969)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(cT), 0, 4))) = 11150376
	k5 = Fn59015(m, cT)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	k7 = 1
	*B(p.Add(a, k[71])) = b(k7)
K:
	la = *I(p.Add(a, k[61]))
	Fn58691(m, la, aB)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto D
bV:
	k8 = Fn58542(m)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto K
bk:
	cV = Fn58584(m, l0)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	if cV == 10 {
		goto bW
	}
	lg = Fn58550(m, l0, cV)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	e = lg
	goto b
bW:
	aC = *I(p.Add(a, k[72]))
	if aC != 0 {
		goto bX
	}
	Fn58989(m, 1082785, 504676, 2256)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	goto c
bX:
	if u(aC) < 129 {
		goto bY
	}
	Fn58989(m, 801751, 504676, 2257)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto c
bY:
	lk = Fn58825(m, aC)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if lk != 0 {
		goto bZ
	}
	cW = 11
	lm = Fn58550(m, l0, cW)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	e = cW
	goto b
bZ:
	Fn58541(m)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = *I(p.Add(a, base.MemoryEA32(m, 0, 18516456, 18516460)))
	Fn52827(m, lp)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	cX = *I(p.Add(a, k[73]))
	lr = *I(p.Add(a, base.MemoryEA32(m, u(cX), 4, 8)))
	ls = *I(p.Add(a, u(cX)))
	ac = ls
b0:
	if ac != lr {
		goto b1
	}
	lt = *I(p.Add(a, k[73]))
	Fn52836(m, lt)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lv = 0
	*B(p.Add(a, k[53])) = b(lv)
	lw = i(*B(p.Add(a, k[20])))
	if lw == 1 {
		lx = 1
		*B(p.Add(a, k[74])) = b(lx)
		goto d
	}
	if l0 == 0 {
		goto b2
	}
	lB = 0
	*B(p.Add(a, k[75])) = b(lB)
b2:
	lC = 0
	lD = *I(p.Add(a, k[76]))
	Fn54945(m, c+4416, lD, lC, 24198)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	lF = Fn57407(m, 18514512, c+4416)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = Fn53173(m, c+4420)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = Fn8033(m, c+4416)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	Fn59063(m, 18514512)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = 0
	lN = *I(p.Add(a, k[77]))
	Fn54945(m, c+4416, lN, lM, 24199)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	lP = Fn57407(m, 18514380, c+4416)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	lR = Fn53173(m, c+4420)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = Fn8033(m, c+4416)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	Fn59063(m, 18514380)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	lW = 0
	lX = *I(p.Add(a, k[78]))
	Fn54945(m, c+4416, lX, lW, 24200)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	lZ = Fn57407(m, 18514368, c+4416)
	a = m.M
	l1 = m.ExcPending
	if l1 != 0 {
		goto a
	}
	l2 = Fn53173(m, c+4420)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	l4 = Fn8033(m, c+4416)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	Fn59063(m, 18514368)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	l7 = 1
	*B(p.Add(a, k[74])) = b(l7)
	if l0 != 0 {
		goto d
	}
	l8 = i(*B(p.Add(a, k[20])))
	if l8&1 != 0 {
		goto d
	}
	l9 = *I(p.Add(a, k[3]))
	if 5 < u(l9) {
		goto d
	}
	ma = *I(p.Add(a, k[9]))
	cZ = Fn53514(m, ma)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if cZ == 0 {
		goto d
	}
	ad = Fn52838(m, c+4416, 3, 12971)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ad), 0, 4))) = 11150376
	aD = ad + 4
	md = Fn9639(m, aD, 1514777, 52)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto n
	}
	mf = Fn8123(m, aD, cZ)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto n
	}
	mh = Fn9639(m, aD, 1382119, 15)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto n
	}
	goto bi
b1:
	cY = *I(p.Add(a, base.MemoryEA32(m, u(ac), 0, 4)))
	ly = Fn52829(m, cY)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly != 0 {
		goto b3
	}
	Fn52832(m, cY)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
b3:
	ac = ac + 4
	goto b0
n:
	mj = i(m.ExcTag)
	nu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mk = Fn59015(m, ad)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	{
		m.ExcTag = u(mj)
		m.ExcVals[0] = v(nu)
		m.ExcPending = 1
	}
	goto a
bh:
	mu = 0
	mv = *I(p.Add(a, k[79]))
	Fn57688(m, mv)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	mx = 0
	c0 = *I(p.Add(a, k[80]))
	c1 = *I(p.Add(a, k[81]))
	if c0 == c1 {
		z = mu
		goto b4
	}
	aE = c0
	c2 = 0
b5:
	my = *I(p.Add(a, base.MemoryEA32(m, u(aE+16), 0, 4)))
	c3 = my + c2
	c4 = aE + 224
	if c4 != c1 {
		aE = c4
		c2 = c3
		goto b5
	}
	z = c3
b4:
	mz = *I(p.Add(a, v(u(c))+1892))
	if mz != -1 {
		goto b6
	}
	Fn58989(m, 869850, 504676, 2333)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	goto c
b6:
	G = Fn53295(m)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	mC = i(*B(p.Add(a, k[20])))
	if mC != 0 {
		goto e
	}
	aF = i(*B(p.Add(a, k[82])))
	if z == G {
		aG = aF
		goto o
	}
	if aF&255 != 0 {
		aG = aF
		goto o
	}
	*I(p.Add(a, v(u(c))+v(k[11]))) = G
	*I(p.Add(a, v(u(c))+660)) = z
	c5 = Fn53387(m, c+664, 1, 12972, c+4416, c+660)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c5), 0, 4))) = 11150416
	mE = Fn59015(m, c5)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if u(G) <= u(z) {
		goto L
	}
	mG = *I(p.Add(a, k[3]))
	if mG != 0 {
		goto L
	}
	c6 = Fn52838(m, c+508, 1, 12973)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c6), 0, 4))) = 11150416
	mI = Fn59015(m, c6)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	c7 = 11
	mK = Fn58550(m, l0, c7)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	e = c7
	goto b
e:
	Fn55491(m, 1)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	db = *I(p.Add(a, k[57]))
	df = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, db, i(64), 8)))))
	if -1 < df {
		aK = df
		goto b7
	}
	nv = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, db, i(72), 8)))))
	aK = nv
b7:
	nw = base.I64_div_u_s(aK, j(496))
	*J(p.Add(a, v(u(c))+v(k[11]))) = aK + nw<<4 + 12
	dc = Fn58557(m, c+52, c+4416)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	goto N
o:
	if u(G) <= u(z) {
		goto e
	}
	if aG&255 == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+v(k[11]))) = G
	*I(p.Add(a, v(u(c))+660)) = z
	c8 = Fn53387(m, c+356, 1, 12974, c+4416, c+660)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c8), 0, 4))) = 11150416
	mP = Fn59015(m, c8)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	mR = *I(p.Add(a, k[3]))
	if mR != 0 {
		goto e
	}
	c9 = Fn52838(m, c+204, 1, 12975)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c9), 0, 4))) = 11150416
	mT = Fn59015(m, c9)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	da = 11
	mV = Fn58550(m, l0, da)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	e = da
	goto b
L:
	mM = i(*B(p.Add(a, k[20])))
	if mM != 0 {
		goto e
	}
	mN = i(*B(p.Add(a, k[82])))
	aG = mN
	goto o
}
func Fn65465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Ca, c, oD, Cb, oE, aB, en, gH, oF, oG, bF, oH, Cc, Cd, Ce, O i
	var oI, Cf, oJ, Cg, eo, gI, oK, oL, gJ, an, ep, c9, eq, oM, gK, oN i
	var gL, oO, oP, er, oQ, oR, n, da, cn, Ch, oS, oT, db, Ci, oU, gM i
	var gN, Cj, gO, gP, gQ, oV, oW, gR, Ck, co, gS, Cl, gT, gU, Cm, gV i
	var gW, gX, oX, oY, gY, Cn, bG, gZ, Co, oZ, Cp, o0, Cq, o1, Cr, Cs i
	var o2, o3, Ct, o4, o5, o6, g0, o7, o8, o9, Cu, pa, es, Cv, Cw, g1 i
	var dc, pb, pc, pd, Cx, g2, Cy, Cz, CA, pe, CB, CC, g3, aC, CD, CE i
	var bH, pf, pg, CF, ph, CG, pi, pj, CH, g4, pk, CI, cp, dd, CJ, g5 i
	var CK, CL, aD, R, CM, pl, et, CN, pm, de, pn, po, CO, pp, CP, pq i
	var CQ, pr, CR, CS, ps, aE, T, CT, CU, CV, CW, CX, ao, pt, CY, g6 i
	var aF, eu, g7, pu, pv, bI, pw, CZ, C0, C1, ev, px, C2, py, C3, ew i
	var g8, pz, pA, g9, C4, C5, C6, C7, pB, C8, C9, Da, aG, cq, Db, pC i
	var pD, df, Dc, pE, ha, hb, Dd, hc, hd, he, pF, pG, hf, De, cr, hg i
	var Df, hh, hi, Dg, hj, hk, hl, pH, pI, hm, Dh, bJ, hn, Di, pJ, Dj i
	var pK, Dk, pL, Dl, Dm, Dn, ho, pM, A, pN, Do, pO, pP, pQ, pR, hp i
	var pS, Dp, pT, ex, Dq, Dr, hq, dg, pU, pV, pW, Ds, hr, Dt, Du, Dv i
	var pX, Dw, Dx, hs, dh, Dy, Dz, ey, bK, pY, pZ, DA, p0, DB, p1, p2 i
	var DC, ht, p3, DD, z, DE, hu, DF, DG, aH, DH, p4, ez, DI, p5, di i
	var p6, p7, DJ, p8, DK, p9, DL, qa, DM, DN, qb, aI, U, DO, DP, DQ i
	var DR, DS, aJ, qc, DT, hv, hw, qd, qe, bL, qf, DU, DV, DW, eA, qg i
	var DX, qh, DY, eB, hx, qi, qj, hy, DZ, D0, D1, D2, qk, D3, D4, hz i
	var ql, D5, D6, D7, D8, D9, aK, eC, Ea, qm, qn, aL, Eb, qo, hA, hB i
	var Ec, hC, hD, hE, qp, qq, hF, Ed, cs, hG, Ee, hH, hI, Ef, hJ, hK i
	var hL, qr, qs, hM, Eg, bM, hN, Eh, hO, Ei, qt, Ej, Ek, qu, hP, qv i
	var El, Em, hQ, k, En, qw, Eo, Ep, Eq, Er, Es, qx, qy, qz, qA, hR i
	var qB, Et, qC, eD, Eu, Ev, hS, dj, qD, qE, qF, Ew, hT, Ex, Ey, Ez i
	var qG, hU, qH, EA, EB, hV, dk, eE, bN, qI, qJ, EC, qK, ED, qL, qM i
	var EE, qN, EF, EG, hW, qO, qP, EH, f, EI, hX, EJ, EK, aM, EL, qQ i
	var eF, EM, qR, dl, qS, qT, EN, qU, EO, qV, EP, qW, EQ, ER, qX, aN i
	var V, ES, ET, EU, EV, EW, aO, qY, EX, hY, hZ, qZ, EY, EZ, L, aP i
	var q0, E0, q1, E1, eG, h0, h1, q2, h2, q3, dm, aQ, ct, eH, q4, h3 i
	var q5, h4, q6, q7, E2, q8, E3, q9, E4, ra, E5, eI, eJ, eK, cu, rb i
	var E6, rc, E7, eL, h5, rd, re, h6, P, E8, E9, Fa, Fb, rf, Fc, Fd i
	var h7, Fe, Ff, Fg, Fh, Fi, aR, eM, Fj, rg, rh, aS, Fk, ri, h8, h9 i
	var Fl, ia, ib, ic, rj, rk, id, Fm, cv, ie, Fn, ig, ih, Fo, ii, ij i
	var ik, rl, rm, il, Fp, bO, im, Fq, in, Fr, rn, Fs, Ft, ro, io, rp i
	var Fu, Fv, ip, l, Fw, rq, Fx, Fy, Fz, FA, FB, rr, rs, rt, ru, iq i
	var rv, FC, rw, eN, FD, FE, ir, dn, rx, ry, rz, FF, is, FG, FH, FI i
	var rA, it, rB, FJ, FK, iu, do, eO, bP, rC, rD, FL, rE, FM, rF, rG i
	var FN, rH, iv, rI, rJ, FO, FP, rK, FQ, iw, FR, eP, rL, af, ag, W i
	var rM, rN, rO, FS, ix, ap, rP, iy, iz, rQ, rR, bQ, rS, FT, FU, FV i
	var eQ, rT, FW, rU, FX, eR, iA, rV, rW, iB, FY, FZ, F0, F1, rX, F2 i
	var F3, rY, F4, F5, aT, cw, F6, rZ, r0, dp, F7, r1, iC, iD, F8, iE i
	var iF, iG, r2, r3, iH, F9, cx, iI, Ga, iJ, iK, Gb, iL, iM, iN, r4 i
	var r5, iO, Gc, bR, iP, Gd, r6, Ge, r7, Gf, r8, Gg, Gh, Gi, iQ, r9 i
	var C, sa, Gj, sb, sc, sd, se, iR, sf, Gk, sg, eS, Gl, Gm, iS, dq i
	var sh, si, sj, Gn, iT, Go, Gp, Gq, sk, Gr, Gs, iU, dr, Gt, Gu, eT i
	var bS, sl, sm, Gv, sn, Gw, so, sp, Gx, iV, sq, Gy, x, Gz, iW, GA i
	var GB, aU, GC, sr, eU, GD, ss, ds, st, su, GE, sv, GF, sw, GG, sx i
	var GH, GI, sy, aV, X, GJ, GK, GL, GM, GN, aW, sz, GO, iX, iY, sA i
	var GP, GQ, aq, aX, sB, GR, sC, GS, eV, iZ, i0, sD, i1, sE, dt, aY i
	var cy, eW, sF, i2, sG, i3, sH, sI, GT, sJ, GU, sK, GV, sL, GW, eX i
	var eY, eZ, cz, sM, GX, sN, GY, e0, i4, sO, sP, i5, bT, GZ, G1, G2 i
	var G3, sQ, G4, G5, sR, G6, G7, aZ, cA, G8, sS, sT, du, G9, sU, i6 i
	var i7, Ha, i8, i9, ja, sV, sW, jb, Hb, cB, jc, Hc, jd, je, Hd, jf i
	var jg, jh, sX, sY, ji, He, bU, jj, Hf, sZ, Hg, s0, Hh, s1, Hi, Hj i
	var Hk, jk, s2, D, s3, Hl, s4, s5, s6, s7, jl, s8, Hm, s9, e1, Hn i
	var Ho, jm, dv, ta, tb, tc, Hp, jn, Hq, Hr, Hs, td, Ht, Hu, jo, dw i
	var Hv, Hw, e2, bV, te, tf, Hx, tg, Hy, th, ti, Hz, jp, tj, HA, e3 i
	var tk, e4, e5, dx, tl, tm, tn, HB, jq, to, HC, jr, a0, tp, js, jt i
	var tq, tr, bW, ts, HD, HE, HF, e6, tt, HG, tu, HH, e7, ju, tv, tw i
	var jv, HI, HJ, HK, HL, tx, HM, HN, ty, tz, HO, HP, a1, cC, HQ, tA i
	var tB, dy, HR, tC, jw, jx, HS, jy, jz, jA, tD, tE, jB, HT, cD, jC i
	var HU, jD, jE, HV, jF, jG, jH, tF, tG, jI, HW, bX, jJ, HX, tH, HY i
	var tI, HZ, tJ, H0, H1, H2, jK, tK, E, tL, H3, tM, tN, tO, tP, jL i
	var tQ, H4, tR, e8, H5, H6, jM, dz, tS, tT, tU, H7, jN, H8, H9, Ia i
	var tV, Ib, Ic, jO, dA, Id, Ie, e9, bY, tW, tX, If, tY, Ig, tZ, t0 i
	var Ih, jP, t1, Ii, y, Ij, jQ, Ik, Il, a2, Im, t2, fa, In, t3, dB i
	var t4, t5, Io, t6, Ip, t7, Iq, t8, Ir, Is, t9, a3, Y, It, Iu, Iv i
	var Iw, Ix, a4, ua, Iy, jR, jS, ub, Iz, IA, ar, a5, uc, IB, ud, IC i
	var fb, jT, jU, ue, jV, uf, dC, a6, cE, fc, ug, jW, uh, jX, ui, uj i
	var ID, uk, IE, ul, IF, um, IG, fd, fe, ff, cF, un, IH, uo, II, fg i
	var jY, up, uq, jZ, bZ, IJ, IK, IL, IM, ur, IN, IO, us, ut, IP, IQ i
	var a7, cG, IR, uu, uv, dD, IS, uw, j0, j1, IT, j2, j3, j4, ux, uy i
	var j5, IU, cH, j6, IV, j7, j8, IW, j9, ka, kb, uz, uA, kc, IX, b0 i
	var kd, IY, uB, IZ, uC, I0, uD, I1, I2, I3, ke, uE, F, uF, I4, uG i
	var uH, uI, uJ, kf, uK, I5, uL, fh, I6, I7, kg, dE, uM, uN, uO, I8 i
	var kh, I9, Ja, Jb, uP, Jc, Jd, ki, dF, Je, Jf, fi, b1, uQ, uR, Jg i
	var uS, Jh, uT, uU, Ji, kj, uV, Jj, fj, uW, fk, fl, dG, uX, uY, uZ i
	var Jk, kk, u0, Jl, kl, a8, u1, km, kn, u2, Jm, Jn, a9, ba, u3, Jo i
	var u4, Jp, fm, ko, kp, u5, kq, u6, dH, bb, cI, fn, u7, kr, u8, ks i
	var u9, va, Jq, vb, Jr, vc, Js, vd, Jt, fo, fp, fq, cJ, ve, Ju, vf i
	var Jv, fr, kt, vg, vh, ku, cK, Jw, Jx, Jy, Jz, vi, JA, JB, bc, cL i
	var JC, vj, vk, dI, JD, vl, kv, kw, JE, kx, ky, kz, vm, vn, kA, JF i
	var cM, kB, JG, kC, kD, JH, kE, kF, kG, vo, vp, kH, JI, b2, kI, JJ i
	var vq, JK, vr, JL, vs, JM, JN, JO, kJ, vt, G, vu, JP, vv, vw, vx i
	var vy, kK, vz, JQ, vA, fs, JR, JS, kL, dJ, vB, vC, vD, JT, kM, JU i
	var JV, JW, vE, JX, JY, kN, dK, JZ, J0, ft, b3, vF, vG, J1, vH, J2 i
	var vI, vJ, J3, kO, vK, J4, fu, vL, kP, kQ, fv, vM, vN, vO, J5, kR i
	var vP, J6, kS, bd, vQ, kT, kU, vR, vS, b4, vT, J7, J8, J9, dL, vU i
	var Ka, vV, Kb, fw, kV, vW, vX, kW, as, fx, dM, fy, vY, kX, vZ, kY i
	var v0, v1, fz, v2, v3, d, dN, fA, Kc, v4, v5, be, Kd, v6, kZ, k0 i
	var Ke, k1, k2, k3, v7, v8, k4, Kf, cN, k5, Kg, k6, k7, Kh, k8, k9 i
	var la, v9, wa, lb, Ki, b5, lc, Kj, ld, Kk, wb, Kl, Km, wc, le, Kn i
	var wd, Ko, Kp, Kq, we, Kr, Ks, Kt, Ku, Kv, wf, wg, wh, lf, wi, wj i
	var wk, Kw, wl, fB, Kx, Ky, lg, dO, wm, wn, wo, Kz, lh, KA, KB, KC i
	var wp, li, wq, KD, KE, lj, bf, b6, wr, ws, KF, wt, KG, wu, wv, KH i
	var ww, lk, wx, wy, KI, o, KJ, ll, KK, KL, bg, KM, wz, fC, KN, wA i
	var dP, wB, wC, KO, wD, KP, wE, KQ, wF, KR, KS, wG, bh, Z, KT, KU i
	var KV, KW, KX, KY, lm, KZ, K0, K1, K2, ah, wH, K3, ln, lo, wI, K4 i
	var K5, N, bi, wJ, K6, wK, K7, fD, lp, lq, wL, lr, wM, dQ, bj, cO i
	var fE, wN, ls, wO, lt, wP, wQ, K8, wR, K9, wS, La, wT, Lb, fF, fG i
	var fH, cP, wU, Lc, wV, Ld, fI, lu, wW, wX, lv, Q, at, fJ, dR, fK i
	var wY, lw, wZ, lx, w0, w1, fL, w2, w3, e, dS, fM, Le, w4, w5, bk i
	var Lf, w6, ly, lz, Lg, lA, lB, lC, w7, w8, lD, Lh, cQ, lE, Li, lF i
	var lG, Lj, lH, lI, lJ, w9, xa, lK, Lk, b7, lL, Ll, lM, Lm, xb, Ln i
	var Lo, xc, lN, xd, Lp, Lq, Lr, xe, Ls, Lt, Lu, Lv, Lw, xf, xg, xh i
	var lO, xi, xj, xk, Lx, xl, fN, Ly, Lz, lP, dT, xm, xn, xo, LA, lQ i
	var LB, LC, LD, xp, lR, xq, LE, LF, lS, bl, b8, xr, xs, LG, xt, LH i
	var xu, xv, LI, xw, lT, xx, xy, LJ, LK, fO, xz, xA, LL, lU, LM, lV i
	var LN, LO, LP, LQ, ai, aj, aa, xB, xC, xD, LR, lW, ak, xE, lX, lY i
	var xF, xG, b9, xH, LS, LT, LU, fP, xI, LV, xJ, LW, fQ, lZ, xK, xL i
	var l7, au, fR, dU, fS, xM, l8, xN, l9, xO, xP, fT, xQ, xR, q, dV i
	var cR, LX, xS, xT, dW, LY, xU, ma, mb, LZ, mc, md, me, xV, xW, mf i
	var L0, cS, mg, L5, mh, mi, L8, mj, mk, ml, xX, xY, mm, Ma, ca, mn i
	var Mb, xZ, Mc, x0, Md, x1, Me, Mf, x2, x3, Mg, x4, x5, x6, mo, x7 i
	var x8, x9, Mh, ya, fU, Mi, Mj, mp, dX, yb, yc, yd, Mk, mq, Ml, Mm i
	var Mn, ye, Mo, Mp, mr, bm, Mq, Mr, cb, yf, yg, Ms, yh, Mt, yi, yj i
	var Mu, ms, yk, Mv, cT, dY, Mw, mt, Mx, My, bn, ab, Mz, yl, fV, MA i
	var ym, dZ, yn, yo, MB, yp, MC, yq, MD, yr, ME, MF, ys, bo, ac, MG i
	var MH, MI, MJ, MK, ML, yt, MM, al, yu, MN, mu, mv, yv, MO, MP, av i
	var bp, yw, MQ, yx, MR, fW, mw, mx, yy, my, yz, d0, bq, cU, fX, yA i
	var mz, yB, mA, yC, yD, MS, yE, MT, yF, MU, yG, MV, fY, fZ, f0, cV i
	var yH, MW, yI, MX, f1, mB, yJ, yK, mC, cc, aw, f2, d1, f3, yL, mD i
	var yM, mE, yN, yO, f4, yP, yQ, r, d2, cW, MY, yR, yS, d3, MZ, yT i
	var mF, mG, M0, mH, mI, mJ, yU, yV, mK, M1, cX, mL, M2, mM, mN, M3 i
	var mO, mP, mQ, yW, yX, mR, M4, cd, mS, M5, yY, M6, yZ, M7, y0, M8 i
	var M9, y1, y2, Na, y3, y4, y5, mT, y6, y7, y8, Nb, y9, f5, Nc, Nd i
	var mU, d4, za, zb, zc, Ne, mV, Nf, Ng, Nh, zd, Ni, Nj, mW, br, Nk i
	var Nl, ce, ze, zf, Nm, zg, Nn, zh, zi, No, mX, zj, Np, f6, zk, zl i
	var Nq, mY, Nr, zm, Ns, f7, f8, d5, zn, zo, zp, Nt, mZ, bs, zq, m0 i
	var m1, zr, zs, cf, zt, Nu, Nv, Nw, f9, zu, Nx, zv, Ny, ga, m2, zw i
	var zx, m3, ax, gb, d6, gc, zy, m4, zz, m5, zA, zB, gd, zC, zD, s i
	var d7, cY, Nz, zE, zF, d8, NA, zG, m6, m7, NB, m8, m9, na, zH, zI i
	var nb, NC, cZ, nc, ND, nd, ne, NE, nf, ng, nh, zJ, zK, ni, NF, cg i
	var nj, NG, zL, NH, zM, NI, zN, NJ, NK, zO, zP, NL, zQ, zR, zS, nk i
	var zT, zU, zV, NM, zW, ge, NN, NO, nl, d9, zX, zY, zZ, NP, nm, NQ i
	var NR, NS, z0, NT, NU, nn, bt, NV, NW, ch, z1, z2, NX, z3, NY, z4 i
	var z5, NZ, no, z6, N0, c0, ea, N1, np, N2, N3, bu, ad, N4, z7, gf i
	var N5, z8, eb, z9, Aa, N6, Ab, N7, Ac, N8, Ad, N9, Oa, Ae, bv, ae i
	var Ob, Oc, Od, Oe, Of, Og, Af, Ag, Oh, am, Ah, Oi, nq, nr, Ai, Oj i
	var Ok, ay, bw, Aj, Ol, Ak, Om, gg, ns, nt, Al, nu, Am, ec, bx, c1 i
	var gh, An, nv, Ao, nw, Ap, Aq, On, Ar, Oo, As, Op, At, Oq, gi, gj i
	var gk, c2, Au, Or, Av, Os, gl, nx, Aw, Ax, ny, ci, az, gm, ed, gn i
	var Ay, nz, Az, nA, AA, AB, gp, AC, AD, t, ee, c3, Ot, AE, AF, ef i
	var Ou, AG, nB, nC, Ov, nD, nE, nF, AH, AI, nG, Ow, c4, nH, Ox, nI i
	var nJ, Oy, nK, nL, nM, AJ, AK, nN, Oz, cj, nO, OA, AL, OB, AM, OC i
	var AN, OD, OE, AO, AP, OF, AQ, AR, AS, nP, AT, AU, AV, OG, AW, gq i
	var OH, OI, nQ, eg, AX, AY, AZ, OJ, nR, OK, OL, OM, A0, ON, OO, nS i
	var by, OP, OQ, ck, A1, A2, OR, A3, OS, A4, A5, OT, nT, A6, OU, gr i
	var A7, A8, OV, nU, OW, A9, Ba, OX, gs, gt, eh, Bb, Bc, Bd, OY, nV i
	var bz, Be, nW, nX, Bf, OZ, O0, bA, bB, Bg, O1, Bh, O2, gu, nY, nZ i
	var Bi, n0, Bj, ei, bC, c5, gv, Bk, n1, Bl, n2, Bm, Bn, O3, Bo, O4 i
	var Bp, O5, Bq, O6, gw, gx, gy, c6, Br, O7, Bs, O8, gz, n3, Bt, Bu i
	var n4, K, aA, gA, ej, gB, Bv, n5, Bw, n6, Bx, By, gC, Bz, BA, w i
	var ek, c7, O9, BB, BC, el, Pa, BD, n7, n8, Pb, n9, oa, ob, BE, BF i
	var oc, Pc, c8, od, Pd, oe, of, Pe, og, oh, oi, BG, BH, oj, Pf, cl i
	var ok, Pg, BI, Ph, BJ, Pi, BK, Pj, Pk, BL, BM, Pl, BN, BO, BP, ol i
	var BQ, BR, BS, Pm, BT, gD, Pn, Po, om, em, BU, BV, BW, Pp, on, Pq i
	var Pr, Ps, BX, Pt, Pu, oo, bD, Pv, Pw, cm, BY, BZ, Px, B0, Py, B1 i
	var B2, Pz, op, B3, PA, gE, B4, oq, or, gF, B5, B6, B7, PB, os, B8 i
	var PC, ot, g, B9, ou, bE i
	var ov, gG, ow, ox, oy, oz, oA, oB, oC j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ck, Cn, De, Dh, Ed, Eg, Fm, Fp, F9, Gc, Hb, He, HT, HW, IU, IX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = JF, JI, Kf, Ki, Lh, Lk, L0, Ma, M1, M4, NC, NF, Ow, Oz, Pc, Pf
	Ca = m.G0
	c = Ca - 96
	m.G0 = c
	oD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	Cb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	oE = *I(p.Add(a, base.MemoryEA(m, v(u(Cb)), 32, 4)))
	if oE != 28511 {
		goto dq
	}
	aB = l4 + l5
	en = l1 + l2
	switch oD + -1 {
	case 0:
		goto dr
	case 1:
		goto ds
	default:
	case 3:
		goto dt
	}
	oB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = oB
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = oB
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aB
	*I(p.Add(a, v(u(c))+20)) = l4
	lY = 0
	*I(p.Add(a, v(u(c))+16)) = lY
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = lY
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = oB
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l4
	*I(p.Add(a, v(u(c))+60)) = lY
	*I(p.Add(a, v(u(c))+56)) = l0
	xF = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = xF
	xG = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 2))) = h(xG)
	b9 = en - l2&xG
	if u(l2) < 2 {
		bs = l1
		goto ao
	}
	xH = c + 32
	LS = *I(p.Add(a, v(u(l0))+28))
	if LS != 0 {
		goto bK
	}
	LT = *I(p.Add(a, v(u(l0))+84))
	if LT != 1 {
		goto bK
	}
	LU = *I(p.Add(a, v(u(l0))+32))
	if LU == 0 {
		goto du
	}
bK:
	fP = l1
dv:
	xI = *I(p.Add(a, v(u(c))+60))
	if xI == 0 {
		goto bL
	}
	LV = *I(p.Add(a, v(u(c))+16))
	xJ = LV << 1
	LW = *I(p.Add(a, v(u(c))+12))
	fQ = LW
	lZ = xI
dw:
	xK = i(*H(p.Add(a, base.MemoryEA(m, v(u(fQ)), 0, 2))))
	if xK != 0 {
		goto dx
	}
	xL = fQ + xJ
	l7 = lZ + -1
	if l7 != 0 {
		fQ = xL
		lZ = l7
		goto dw
	}
	*I(p.Add(a, v(u(c))+60)) = l7
	*I(p.Add(a, v(u(c))+12)) = xL
bL:
	au = *I(p.Add(a, v(u(c))+20))
	fR = *I(p.Add(a, v(u(c))+24))
	if u(fR) <= u(au) {
		goto d
	}
	dU = i(*S(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	fS = dU & 255
	if -1 < dU {
		q = fS
		dV = 1
		goto ax
	}
	if 4294967263 < u(dU) {
		goto dy
	}
	if u(dU) < 4294967234 {
		goto d
	}
	if u(fR) < u(au+2) {
		goto d
	}
	xM = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 1, 1))))
	if xM&192 != 128 {
		goto d
	}
	q = xM&63 | fS<<6&1984
	dV = 2
ax:
	*I(p.Add(a, v(u(c))+20)) = au + dV
	cR = *I(p.Add(a, v(u(c))+28))
	LX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cR)), 24, 1))))
	if LX != 1 {
		x3 = cR
		goto bM
	}
	xS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 32, 4)))
	xT = i(*S(p.Add(a, base.MemoryEA(m, v(u(xS+q&4095)), 0, 1))))
	if -1 < xT {
		goto m
	}
	dW = *I(p.Add(a, v(u(c))+52))
	LY = i(*B(p.Add(a, base.MemoryEA(m, v(u(xS+dW&4095)), 0, 1))))
	if LY&64 == 0 {
		goto m
	}
	xU = *I(p.Add(a, v(u(cR))+28))
	ma = *I(p.Add(a, base.MemoryEA(m, v(u(xU)), 0, 4)))
	mb = *I(p.Add(a, base.MemoryEA(m, v(u(xU)), 4, 4)))
	if ma == mb {
		goto m
	}
	LZ = base.I32_div_s(mb-ma, i(84))
	mc = LZ
	md = ma
dz:
	me = i(u(mc) >> 1)
	xV = 84
	xW = md + me*xV
	mf = *I(p.Add(a, base.MemoryEA(m, v(u(xW)), 0, 4)))
	L0 = base.B2i32(u(mf) < u(q))
	if u(mf) < u(q) {
		goto dA
	}
	cS = md
dB:
	if u(mf) < u(q) {
		goto dC
	}
	mg = me
dD:
	if mg != 0 {
		mc = mg
		md = cS
		goto dz
	}
	if cS == mb {
		goto m
	}
	L5 = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	if L5 != q {
		goto m
	}
	mh = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 16, 4)))
	mi = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 20, 4)))
	if mh == mi {
		goto m
	}
	L8 = base.I32_div_s(mi-mh, i(84))
	mj = mh
	mk = L8
dE:
	ml = i(u(mk) >> 1)
	xX = 84
	xY = mj + ml*xX
	mm = *I(p.Add(a, base.MemoryEA(m, v(u(xY)), 0, 4)))
	Ma = base.B2i32(u(mm) < u(dW))
	if u(mm) < u(dW) {
		goto dF
	}
	ca = mj
dG:
	if u(mm) < u(dW) {
		goto dH
	}
	mn = ml
dI:
	if mn != 0 {
		mj = ca
		mk = mn
		goto dE
	}
	if ca == mi {
		goto m
	}
	Mb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	if Mb != dW {
		goto m
	}
	xZ = *I(p.Add(a, v(u(c))+8))
	Mc = *I(p.Add(a, u(cR)))
	if Mc != 2 {
		goto dJ
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	x0 = ca + xZ<<1 + 34
dK:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = x0
	Md = i(*H(p.Add(a, base.MemoryEA(m, v(u(ca+xZ<<1)), 28, 2))))
	cT = Md
ay:
	dY = cT & 65535
	if dY == 0 {
		al = dY
		goto n
	}
	Mw = *I(p.Add(a, v(u(c))+56))
	mt = *I(p.Add(a, base.MemoryEA(m, v(u(Mw)), 32, 4)))
	if mt == 0 {
		al = dY
		goto n
	}
	Mx = *I(p.Add(a, base.MemoryEA(m, v(u(mt)), 0, 4)))
	if Mx == 0 {
		ac = dY
		goto bN
	}
	My = *I(p.Add(a, v(u(c))+8))
	if My != 0 {
		ac = dY
		goto bN
	}
	bn = c + 8
	ab = cT & 65535
	Mz = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 48, 4)))
	yl = *I(p.Add(a, base.MemoryEA(m, v(u(Mz)), 32, 4)))
	if yl == 15995908 {
		bo = ab
		goto F
	}
	if u(ab) < 7239 {
		bo = ab
		goto F
	}
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(yl)), 0, 4)))
	MA = i(*H(p.Add(a, base.MemoryEA(m, v(u(fV)), 84, 2))))
	if u(MA) < u(ab) {
		bo = ab
		goto F
	}
	ym = *I(p.Add(a, v(u(fV))+80))
	if ym < 1 {
		bo = ab
		goto F
	}
	dZ = fV + 20
	yn = ym
dL:
	yo = i(*H(p.Add(a, base.MemoryEA(m, v(u(dZ+-4)), 0, 2))))
	if u(ab) < u(yo) {
		goto bO
	}
	MB = i(*H(p.Add(a, base.MemoryEA(m, v(u(dZ+-2)), 0, 2))))
	if u(MB) < u(ab) {
		goto bO
	}
	yp = i(*H(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 2))))
	if fV != 15995968 {
		goto bP
	}
	if yp&65535 != 0 {
		goto bP
	}
	MC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 61, 1))))
	yq = (MC ^ -1) & 1
	*B(p.Add(a, v(u(bn))+61)) = b(yq)
	if yq != 0 {
		bo = ab
		goto F
	}
	MD = *I(p.Add(a, v(u(bn))+52))
	yr = 1
	*I(p.Add(a, v(u(bn))+52)) = MD + yr
	ME = *I(p.Add(a, v(u(bn))+4))
	MF = *I(p.Add(a, v(u(bn))+8))
	*I(p.Add(a, v(u(bn))+4)) = ME - MF<<(uint(yr)%32)
	bo = 64390
F:
	ac = bo & 65535
bN:
	MG = *I(p.Add(a, base.MemoryEA(m, v(u(mt)), 8, 4)))
	if MG == 0 {
		al = ac
		goto n
	}
	MH = *I(p.Add(a, v(u(c))+56))
	MI = *I(p.Add(a, base.MemoryEA(m, v(u(MH)), 32, 4)))
	MJ = *I(p.Add(a, base.MemoryEA(m, v(u(MI)), 8, 4)))
	if MJ != 1 {
		al = ac
		goto n
	}
	if 31 < u(ac) {
		al = ac
		goto n
	}
	MK = *I(p.Add(a, v(u(c))+8))
	if MK != 2 {
		al = ac
		goto n
	}
	if 29 < u(ac) {
		goto bQ
	}
	if i(1)<<(uint(ac)%32)&537288448 == 0 {
		goto bQ
	}
	al = ac | 256
n:
	yu = 8
	MN = (al<<(uint(yu)%32) | i(u(al)>>(uint(yu)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(fP)), 0, 2))) = h(MN)
	mu = fP + 2
	if u(mu) < u(b9) {
		fP = mu
		goto dv
	}
	bs = mu
ao:
	if l6&128 != 0 {
		goto dM
	}
	m0 = bs
bR:
	bE = m0 - l1
G:
	m.G0 = c + 96
	return bE
a:
	if l6&128 != 0 {
		goto dN
	}
	ou = g
bS:
	bE = ou - l1
	goto G
dO:
	if 3 < l5 {
		goto dP
	}
	nX = l4
dQ:
	Bf = bF + -8
	OZ = *I(p.Add(a, base.MemoryEA(m, v(u(oF)), 20, 4)))
	O0 = *I(p.Add(a, base.MemoryEA(m, v(u(OZ)), 0, 4)))
	bA = O0 + 512
	bB = l1
bT:
	Bg = *I(p.Add(a, v(u(c))+60))
	if Bg == 0 {
		goto dR
	}
	O1 = *I(p.Add(a, v(u(c))+16))
	Bh = O1 << 1
	O2 = *I(p.Add(a, v(u(c))+12))
	gu = O2
	nY = Bg
dS:
	nZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(gu)), 0, 2))))
	if nZ != 0 {
		goto dT
	}
	Bi = gu + Bh
	n0 = nY + -1
	if n0 != 0 {
		gu = Bi
		nY = n0
		goto dS
	}
	*I(p.Add(a, v(u(c))+60)) = n0
	*I(p.Add(a, v(u(c))+12)) = Bi
dR:
	Bj = *I(p.Add(a, v(u(c))+20))
	if u(nX) <= u(Bj) {
		K = bB
		goto az
	}
	if u(Bf) <= u(bB) {
		K = bB
		goto az
	}
	ei = Bj
	bC = bB
dU:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4)))
	if (c5+16843009)&-2139062144 != 0 {
		gy = ei
		c6 = bC
		goto ba
	}
	if (c5+-538976288)&-2139062144 != 0 {
		gy = ei
		c6 = bC
		goto ba
	}
	gv = 1
	Bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(bA+i(u(c5)>>24)<<(uint(gv)%32))), 0, 2))))
	n1 = 255
	Bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(bA+i(u(c5)>>16)&n1<<(uint(gv)%32))), 0, 2))))
	n2 = 8
	Bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(bA+i(u(c5)>>(uint(n2)%32))&n1<<(uint(gv)%32))), 0, 2))))
	Bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(bA+c5&n1<<(uint(gv)%32))), 0, 2))))
	O3 = (Bn<<(uint(n2)%32) | i(u(Bn)>>(uint(n2)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 2))) = h(O3)
	Bo = 8
	O4 = (Bm<<(uint(Bo)%32) | i(u(Bm)>>(uint(Bo)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bC+2)), 0, 2))) = h(O4)
	Bp = 8
	O5 = (Bl<<(uint(Bp)%32) | i(u(Bl)>>(uint(Bp)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bC+4)), 0, 2))) = h(O5)
	Bq = 8
	O6 = (Bk<<(uint(Bq)%32) | i(u(Bk)>>(uint(Bq)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bC+6)), 0, 2))) = h(O6)
	gw = bC + 8
	gx = ei + 4
	if u(nX) <= u(gx) {
		gy = gx
		c6 = gw
		goto ba
	}
	if u(gw) < u(Bf) {
		ei = gx
		bC = gw
		goto dU
	}
	gy = gx
	c6 = gw
ba:
	*I(p.Add(a, v(u(c))+20)) = gy
	Br = *I(p.Add(a, v(u(c))+60))
	if Br == 0 {
		K = c6
		goto az
	}
	O7 = *I(p.Add(a, v(u(c))+16))
	Bs = O7 << 1
	O8 = *I(p.Add(a, v(u(c))+12))
	gz = O8
	n3 = Br
dV:
	Bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(gz)), 0, 2))))
	if Bt != 0 {
		goto dW
	}
	Bu = gz + Bs
	n4 = n3 + -1
	if n4 != 0 {
		gz = Bu
		n3 = n4
		goto dV
	}
	*I(p.Add(a, v(u(c))+60)) = n4
	*I(p.Add(a, v(u(c))+12)) = Bu
	K = c6
az:
	aA = *I(p.Add(a, v(u(c))+20))
	gA = *I(p.Add(a, v(u(c))+24))
	if u(gA) <= u(aA) {
		g = K
		goto a
	}
	ej = i(*S(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	gB = ej & 255
	if -1 < ej {
		w = gB
		ek = 1
		goto aA
	}
	if 4294967263 < u(ej) {
		goto dX
	}
	if u(ej) < 4294967234 {
		g = K
		goto a
	}
	if u(gA) < u(aA+2) {
		g = K
		goto a
	}
	Bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 1, 1))))
	if Bv&192 != 128 {
		g = K
		goto a
	}
	w = Bv&63 | gB<<6&1984
	ek = 2
aA:
	*I(p.Add(a, v(u(c))+20)) = aA + ek
	c7 = *I(p.Add(a, v(u(c))+28))
	O9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 24, 1))))
	if O9 != 1 {
		BM = c7
		goto bU
	}
	BB = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 32, 4)))
	BC = i(*S(p.Add(a, base.MemoryEA(m, v(u(BB+w&4095)), 0, 1))))
	if -1 < BC {
		goto o
	}
	el = *I(p.Add(a, v(u(c))+52))
	Pa = i(*B(p.Add(a, base.MemoryEA(m, v(u(BB+el&4095)), 0, 1))))
	if Pa&64 == 0 {
		goto o
	}
	BD = *I(p.Add(a, v(u(c7))+28))
	n7 = *I(p.Add(a, base.MemoryEA(m, v(u(BD)), 0, 4)))
	n8 = *I(p.Add(a, base.MemoryEA(m, v(u(BD)), 4, 4)))
	if n7 == n8 {
		goto o
	}
	Pb = base.I32_div_s(n8-n7, i(84))
	n9 = Pb
	oa = n7
dY:
	ob = i(u(n9) >> 1)
	BE = 84
	BF = oa + ob*BE
	oc = *I(p.Add(a, base.MemoryEA(m, v(u(BF)), 0, 4)))
	Pc = base.B2i32(u(oc) < u(w))
	if u(oc) < u(w) {
		goto dZ
	}
	c8 = oa
d0:
	if u(oc) < u(w) {
		goto d1
	}
	od = ob
d2:
	if od != 0 {
		n9 = od
		oa = c8
		goto dY
	}
	if c8 == n8 {
		goto o
	}
	Pd = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	if Pd != w {
		goto o
	}
	oe = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 16, 4)))
	of = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 20, 4)))
	if oe == of {
		goto o
	}
	Pe = base.I32_div_s(of-oe, i(84))
	og = oe
	oh = Pe
d3:
	oi = i(u(oh) >> 1)
	BG = 84
	BH = og + oi*BG
	oj = *I(p.Add(a, base.MemoryEA(m, v(u(BH)), 0, 4)))
	Pf = base.B2i32(u(oj) < u(el))
	if u(oj) < u(el) {
		goto d4
	}
	cl = og
d5:
	if u(oj) < u(el) {
		goto d6
	}
	ok = oi
d7:
	if ok != 0 {
		og = cl
		oh = ok
		goto d3
	}
	if cl == of {
		goto o
	}
	Pg = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4)))
	if Pg != el {
		goto o
	}
	BI = *I(p.Add(a, v(u(c))+8))
	Ph = *I(p.Add(a, u(c7)))
	if Ph != 2 {
		goto d8
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	BJ = cl + BI<<1 + 34
d9:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = BJ
	Pi = i(*H(p.Add(a, base.MemoryEA(m, v(u(cl+BI<<1)), 28, 2))))
	gE = Pi
bV:
	if gE&65535 != 0 {
		goto ea
	}
	B4 = 512
eb:
	oq = gE
	or = bA + B4
	gF = K
bW:
	B5 = 65535
	B6 = oq & B5
	B7 = 8
	PB = (B6<<(uint(B7)%32) | i(u(B6)>>(uint(B7)%32))) & B5
	*H(p.Add(a, base.MemoryEA(m, v(u(gF)), 0, 2))) = h(PB)
	os = gF + 2
	if u(os) < u(bF) {
		bA = or
		bB = os
		goto bT
	}
	g = os
	goto a
ds:
	oC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = oC
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = oC
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aB
	*I(p.Add(a, v(u(c))+20)) = l4
	m1 = 0
	*I(p.Add(a, v(u(c))+16)) = m1
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = m1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = oC
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l4
	*I(p.Add(a, v(u(c))+60)) = m1
	*I(p.Add(a, v(u(c))+56)) = l0
	zr = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = zr
	zs = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 2))) = h(zs)
	cf = en - l2&zs
	if u(l2) < 2 {
		bz = l1
		goto ap
	}
	zt = c + 32
	Nu = *I(p.Add(a, v(u(l0))+28))
	if Nu != 0 {
		goto bX
	}
	Nv = *I(p.Add(a, v(u(l0))+84))
	if Nv != 1 {
		goto bX
	}
	Nw = *I(p.Add(a, v(u(l0))+32))
	if Nw == 0 {
		goto ec
	}
bX:
	f9 = l1
ed:
	zu = *I(p.Add(a, v(u(c))+60))
	if zu == 0 {
		goto bY
	}
	Nx = *I(p.Add(a, v(u(c))+16))
	zv = Nx << 1
	Ny = *I(p.Add(a, v(u(c))+12))
	ga = Ny
	m2 = zu
ee:
	zw = i(*H(p.Add(a, base.MemoryEA(m, v(u(ga)), 0, 2))))
	if zw != 0 {
		goto ef
	}
	zx = ga + zv
	m3 = m2 + -1
	if m3 != 0 {
		ga = zx
		m2 = m3
		goto ee
	}
	*I(p.Add(a, v(u(c))+60)) = m3
	*I(p.Add(a, v(u(c))+12)) = zx
bY:
	ax = *I(p.Add(a, v(u(c))+20))
	gb = *I(p.Add(a, v(u(c))+24))
	if u(gb) <= u(ax) {
		goto e
	}
	d6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	gc = d6 & 255
	if -1 < d6 {
		s = gc
		d7 = 1
		goto aB
	}
	if 4294967263 < u(d6) {
		goto eg
	}
	if u(d6) < 4294967234 {
		goto e
	}
	if u(gb) < u(ax+2) {
		goto e
	}
	zy = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 1, 1))))
	if zy&192 != 128 {
		goto e
	}
	s = zy&63 | gc<<6&1984
	d7 = 2
aB:
	*I(p.Add(a, v(u(c))+20)) = ax + d7
	cY = *I(p.Add(a, v(u(c))+28))
	Nz = i(*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 24, 1))))
	if Nz != 1 {
		zP = cY
		goto bZ
	}
	zE = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 32, 4)))
	zF = i(*S(p.Add(a, base.MemoryEA(m, v(u(zE+s&4095)), 0, 1))))
	if -1 < zF {
		goto p
	}
	d8 = *I(p.Add(a, v(u(c))+52))
	NA = i(*B(p.Add(a, base.MemoryEA(m, v(u(zE+d8&4095)), 0, 1))))
	if NA&64 == 0 {
		goto p
	}
	zG = *I(p.Add(a, v(u(cY))+28))
	m6 = *I(p.Add(a, base.MemoryEA(m, v(u(zG)), 0, 4)))
	m7 = *I(p.Add(a, base.MemoryEA(m, v(u(zG)), 4, 4)))
	if m6 == m7 {
		goto p
	}
	NB = base.I32_div_s(m7-m6, i(84))
	m8 = NB
	m9 = m6
eh:
	na = i(u(m8) >> 1)
	zH = 84
	zI = m9 + na*zH
	nb = *I(p.Add(a, base.MemoryEA(m, v(u(zI)), 0, 4)))
	NC = base.B2i32(u(nb) < u(s))
	if u(nb) < u(s) {
		goto ei
	}
	cZ = m9
ej:
	if u(nb) < u(s) {
		goto ek
	}
	nc = na
el:
	if nc != 0 {
		m8 = nc
		m9 = cZ
		goto eh
	}
	if cZ == m7 {
		goto p
	}
	ND = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	if ND != s {
		goto p
	}
	nd = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 16, 4)))
	ne = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 20, 4)))
	if nd == ne {
		goto p
	}
	NE = base.I32_div_s(ne-nd, i(84))
	nf = nd
	ng = NE
em:
	nh = i(u(ng) >> 1)
	zJ = 84
	zK = nf + nh*zJ
	ni = *I(p.Add(a, base.MemoryEA(m, v(u(zK)), 0, 4)))
	NF = base.B2i32(u(ni) < u(d8))
	if u(ni) < u(d8) {
		goto en
	}
	cg = nf
eo:
	if u(ni) < u(d8) {
		goto ep
	}
	nj = nh
eq:
	if nj != 0 {
		nf = cg
		ng = nj
		goto em
	}
	if cg == ne {
		goto p
	}
	NG = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	if NG != d8 {
		goto p
	}
	zL = *I(p.Add(a, v(u(c))+8))
	NH = *I(p.Add(a, u(cY)))
	if NH != 2 {
		goto er
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	zM = cg + zL<<1 + 34
es:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = zM
	NI = i(*H(p.Add(a, base.MemoryEA(m, v(u(cg+zL<<1)), 28, 2))))
	c0 = NI
aC:
	ea = c0 & 65535
	if ea == 0 {
		am = ea
		goto q
	}
	N1 = *I(p.Add(a, v(u(c))+56))
	np = *I(p.Add(a, base.MemoryEA(m, v(u(N1)), 32, 4)))
	if np == 0 {
		am = ea
		goto q
	}
	N2 = *I(p.Add(a, base.MemoryEA(m, v(u(np)), 0, 4)))
	if N2 == 0 {
		ae = ea
		goto b0
	}
	N3 = *I(p.Add(a, v(u(c))+8))
	if N3 != 0 {
		ae = ea
		goto b0
	}
	bu = c + 8
	ad = c0 & 65535
	N4 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 48, 4)))
	z7 = *I(p.Add(a, base.MemoryEA(m, v(u(N4)), 32, 4)))
	if z7 == 15995908 {
		bv = ad
		goto H
	}
	if u(ad) < 7239 {
		bv = ad
		goto H
	}
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(z7)), 0, 4)))
	N5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(gf)), 84, 2))))
	if u(N5) < u(ad) {
		bv = ad
		goto H
	}
	z8 = *I(p.Add(a, v(u(gf))+80))
	if z8 < 1 {
		bv = ad
		goto H
	}
	eb = gf + 20
	z9 = z8
et:
	Aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(eb+-4)), 0, 2))))
	if u(ad) < u(Aa) {
		goto b1
	}
	N6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eb+-2)), 0, 2))))
	if u(N6) < u(ad) {
		goto b1
	}
	Ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 2))))
	if gf != 15995968 {
		goto b2
	}
	if Ab&65535 != 0 {
		goto b2
	}
	N7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 61, 1))))
	Ac = (N7 ^ -1) & 1
	*B(p.Add(a, v(u(bu))+61)) = b(Ac)
	if Ac != 0 {
		bv = ad
		goto H
	}
	N8 = *I(p.Add(a, v(u(bu))+52))
	Ad = 1
	*I(p.Add(a, v(u(bu))+52)) = N8 + Ad
	N9 = *I(p.Add(a, v(u(bu))+4))
	Oa = *I(p.Add(a, v(u(bu))+8))
	*I(p.Add(a, v(u(bu))+4)) = N9 - Oa<<(uint(Ad)%32)
	bv = 64390
H:
	ae = bv & 65535
b0:
	Ob = *I(p.Add(a, base.MemoryEA(m, v(u(np)), 8, 4)))
	if Ob == 0 {
		am = ae
		goto q
	}
	Oc = *I(p.Add(a, v(u(c))+56))
	Od = *I(p.Add(a, base.MemoryEA(m, v(u(Oc)), 32, 4)))
	Oe = *I(p.Add(a, base.MemoryEA(m, v(u(Od)), 8, 4)))
	if Oe != 1 {
		am = ae
		goto q
	}
	if 31 < u(ae) {
		am = ae
		goto q
	}
	Of = *I(p.Add(a, v(u(c))+8))
	if Of != 2 {
		am = ae
		goto q
	}
	if 29 < u(ae) {
		goto b3
	}
	if i(1)<<(uint(ae)%32)&537288448 == 0 {
		goto b3
	}
	am = ae | 256
q:
	Ah = 8
	Oi = (am<<(uint(Ah)%32) | i(u(am)>>(uint(Ah)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(f9)), 0, 2))) = h(Oi)
	nq = f9 + 2
	if u(nq) < u(cf) {
		f9 = nq
		goto ed
	}
	bz = nq
ap:
	if l6&128 != 0 {
		goto eu
	}
	nW = bz
b4:
	bE = nW - l1
	goto G
dt:
	oA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = oA
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = oA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aB
	*I(p.Add(a, v(u(c))+20)) = l4
	kU = 0
	*I(p.Add(a, v(u(c))+16)) = kU
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = kU
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = oA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l4
	*I(p.Add(a, v(u(c))+60)) = kU
	*I(p.Add(a, v(u(c))+56)) = l0
	vR = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = vR
	vS = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 2))) = h(vS)
	b4 = en - l2&vS
	if u(l2) < 2 {
		ak = l1
		goto I
	}
	vT = c + 32
	J7 = *I(p.Add(a, v(u(l0))+28))
	if J7 != 0 {
		goto b5
	}
	J8 = *I(p.Add(a, v(u(l0))+84))
	if J8 != 1 {
		goto b5
	}
	J9 = *I(p.Add(a, v(u(l0))+32))
	if J9 == 0 {
		goto ev
	}
b5:
	dL = l1
ew:
	vU = *I(p.Add(a, v(u(c))+60))
	if vU == 0 {
		goto b6
	}
	Ka = *I(p.Add(a, v(u(c))+16))
	vV = Ka << 1
	Kb = *I(p.Add(a, v(u(c))+12))
	fw = Kb
	kV = vU
ex:
	vW = i(*H(p.Add(a, base.MemoryEA(m, v(u(fw)), 0, 2))))
	if vW != 0 {
		goto ey
	}
	vX = fw + vV
	kW = kV + -1
	if kW != 0 {
		fw = vX
		kV = kW
		goto ex
	}
	*I(p.Add(a, v(u(c))+60)) = kW
	*I(p.Add(a, v(u(c))+12)) = vX
b6:
	as = *I(p.Add(a, v(u(c))+20))
	fx = *I(p.Add(a, v(u(c))+24))
	if u(fx) <= u(as) {
		goto f
	}
	dM = i(*S(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	fy = dM & 255
	if -1 < dM {
		d = fy
		dN = 1
		goto aD
	}
	if 4294967263 < u(dM) {
		goto ez
	}
	if u(dM) < 4294967234 {
		goto f
	}
	if u(fx) < u(as+2) {
		goto f
	}
	vY = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 1, 1))))
	if vY&192 != 128 {
		goto f
	}
	d = vY&63 | fy<<6&1984
	dN = 2
aD:
	*I(p.Add(a, v(u(c))+20)) = as + dN
	fA = *I(p.Add(a, v(u(c))+28))
	Kc = i(*B(p.Add(a, base.MemoryEA(m, v(u(fA)), 24, 1))))
	if Kc != 1 {
		goto b7
	}
	v4 = *I(p.Add(a, base.MemoryEA(m, v(u(fA)), 32, 4)))
	v5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(v4+d&4095)), 0, 1))))
	if -1 < v5 {
		goto r
	}
	be = *I(p.Add(a, v(u(c))+52))
	Kd = i(*B(p.Add(a, base.MemoryEA(m, v(u(v4+be&4095)), 0, 1))))
	if Kd&64 == 0 {
		goto r
	}
	v6 = *I(p.Add(a, v(u(fA))+28))
	kZ = *I(p.Add(a, base.MemoryEA(m, v(u(v6)), 0, 4)))
	k0 = *I(p.Add(a, base.MemoryEA(m, v(u(v6)), 4, 4)))
	if kZ == k0 {
		goto r
	}
	Ke = base.I32_div_s(k0-kZ, i(84))
	k1 = Ke
	k2 = kZ
eA:
	k3 = i(u(k1) >> 1)
	v7 = 84
	v8 = k2 + k3*v7
	k4 = *I(p.Add(a, base.MemoryEA(m, v(u(v8)), 0, 4)))
	Kf = base.B2i32(u(k4) < u(d))
	if u(k4) < u(d) {
		goto eB
	}
	cN = k2
eC:
	if u(k4) < u(d) {
		goto eD
	}
	k5 = k3
eE:
	if k5 != 0 {
		k1 = k5
		k2 = cN
		goto eA
	}
	if cN == k0 {
		goto r
	}
	Kg = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	if Kg != d {
		goto r
	}
	k6 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 16, 4)))
	k7 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 20, 4)))
	if k6 == k7 {
		goto r
	}
	Kh = base.I32_div_s(k7-k6, i(84))
	k8 = Kh
	k9 = k6
eF:
	la = i(u(k8) >> 1)
	v9 = 84
	wa = k9 + la*v9
	lb = *I(p.Add(a, base.MemoryEA(m, v(u(wa)), 0, 4)))
	Ki = base.B2i32(u(lb) < u(be))
	if u(lb) < u(be) {
		goto eG
	}
	b5 = k9
eH:
	if u(lb) < u(be) {
		goto eI
	}
	lc = la
eJ:
	if lc != 0 {
		k8 = lc
		k9 = b5
		goto eF
	}
	if b5 == k7 {
		goto r
	}
	Kj = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	if Kj != be {
		goto r
	}
	ld = *I(p.Add(a, v(u(c))+8))
	Kk = *I(p.Add(a, u(fA)))
	if Kk != 2 {
		goto eK
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	wb = b5 + ld<<1 + 34
eL:
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = wb
	Kl = *I(p.Add(a, v(u(c))+56))
	Km = *I(p.Add(a, base.MemoryEA(m, v(u(Kl)), 32, 4)))
	if Km != 15995884 {
		goto bb
	}
	if ld != 3 {
		goto bb
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	wc = 8
	if u(be+-12449) < 90 {
		le = wc
		goto b8
	}
	if u(be+-65382) < 56 {
		le = wc
		goto b8
	}
	if 85 < u(be+-12353) {
		goto bb
	}
	le = 2
b8:
	*I(p.Add(a, v(u(c))+52)) = 0
	o = le
j:
	if o == 0 {
		ah = o
		goto s
	}
	KJ = *I(p.Add(a, v(u(c))+56))
	ll = *I(p.Add(a, base.MemoryEA(m, v(u(KJ)), 32, 4)))
	if ll == 0 {
		ah = o
		goto s
	}
	KK = *I(p.Add(a, base.MemoryEA(m, v(u(ll)), 0, 4)))
	if KK == 0 {
		Z = o
		goto b9
	}
	KL = *I(p.Add(a, v(u(c))+8))
	if KL != 0 {
		Z = o
		goto b9
	}
	bg = c + 8
	KM = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 48, 4)))
	wz = *I(p.Add(a, base.MemoryEA(m, v(u(KM)), 32, 4)))
	if wz == 15995908 {
		bh = o
		goto J
	}
	if u(o) < 7239 {
		bh = o
		goto J
	}
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(wz)), 0, 4)))
	KN = i(*H(p.Add(a, base.MemoryEA(m, v(u(fC)), 84, 2))))
	if u(KN) < u(o) {
		bh = o
		goto J
	}
	wA = *I(p.Add(a, v(u(fC))+80))
	if wA < 1 {
		bh = o
		goto J
	}
	dP = fC + 20
	wB = wA
eM:
	wC = i(*H(p.Add(a, base.MemoryEA(m, v(u(dP+-4)), 0, 2))))
	if u(o) < u(wC) {
		goto ca
	}
	KO = i(*H(p.Add(a, base.MemoryEA(m, v(u(dP+-2)), 0, 2))))
	if u(KO) < u(o) {
		goto ca
	}
	wD = i(*H(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 2))))
	if fC != 15995968 {
		goto cb
	}
	if wD&65535 != 0 {
		goto cb
	}
	KP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 61, 1))))
	wE = (KP ^ -1) & 1
	*B(p.Add(a, v(u(bg))+61)) = b(wE)
	if wE != 0 {
		bh = o
		goto J
	}
	KQ = *I(p.Add(a, v(u(bg))+52))
	wF = 1
	*I(p.Add(a, v(u(bg))+52)) = KQ + wF
	KR = *I(p.Add(a, v(u(bg))+4))
	KS = *I(p.Add(a, v(u(bg))+8))
	*I(p.Add(a, v(u(bg))+4)) = KR - KS<<(uint(wF)%32)
	bh = 64390
J:
	Z = bh & 65535
b9:
	KT = *I(p.Add(a, base.MemoryEA(m, v(u(ll)), 8, 4)))
	if KT == 0 {
		ah = Z
		goto s
	}
	KU = *I(p.Add(a, v(u(c))+56))
	KV = *I(p.Add(a, base.MemoryEA(m, v(u(KU)), 32, 4)))
	KW = *I(p.Add(a, base.MemoryEA(m, v(u(KV)), 8, 4)))
	if KW != 1 {
		ah = Z
		goto s
	}
	if 31 < u(Z) {
		ah = Z
		goto s
	}
	KX = *I(p.Add(a, v(u(c))+8))
	if KX != 2 {
		ah = Z
		goto s
	}
	if 29 < u(Z) {
		goto cc
	}
	if i(1)<<(uint(Z)%32)&537288448 == 0 {
		goto cc
	}
	ah = Z | 256
s:
	wH = 8
	K3 = (ah<<(uint(wH)%32) | i(u(ah)>>(uint(wH)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 2))) = h(K3)
	ln = dL + 2
	if u(ln) < u(b4) {
		dL = ln
		goto ew
	}
	ak = ln
I:
	if l6&128 != 0 {
		goto eN
	}
	lX = ak
cd:
	bE = lX - l1
	goto G
dq:
	aF = l4 + l5
	eu = l1 + l2
	gG = base.I64_extend_i32_u(l0)<<32 | base.I64_extend_i32_u(oE)
	switch oD + -1 {
	case 0:
		goto eO
	case 1:
		goto eP
	default:
	case 3:
		goto eQ
	}
	oy = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = oy
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = oy
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aF
	*I(p.Add(a, v(u(c))+20)) = l4
	iz = 0
	*I(p.Add(a, v(u(c))+16)) = iz
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = iz
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = oy
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = gG
	*I(p.Add(a, v(u(c))+64)) = l4
	*I(p.Add(a, v(u(c))+60)) = iz
	*I(p.Add(a, v(u(c))+56)) = l0
	rQ = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = rQ
	rR = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(rR)
	bQ = eu - l2&rR
	if u(l2) < 2 {
		a0 = l1
		goto aq
	}
	rS = c + 32
	FT = *I(p.Add(a, v(u(l0))+28))
	if FT != 0 {
		goto ce
	}
	FU = *I(p.Add(a, v(u(l0))+84))
	if FU != 1 {
		goto ce
	}
	FV = *I(p.Add(a, v(u(l0))+32))
	if FV == 0 {
		goto eR
	}
ce:
	eQ = l1
eS:
	rT = *I(p.Add(a, v(u(c))+60))
	if rT == 0 {
		goto cf
	}
	FW = *I(p.Add(a, v(u(c))+16))
	rU = FW << 1
	FX = *I(p.Add(a, v(u(c))+12))
	eR = FX
	iA = rT
eT:
	rV = i(*H(p.Add(a, base.MemoryEA(m, v(u(eR)), 0, 2))))
	if rV != 0 {
		goto eU
	}
	rW = eR + rU
	iB = iA + -1
	if iB != 0 {
		eR = rW
		iA = iB
		goto eT
	}
	*I(p.Add(a, v(u(c))+60)) = iB
	*I(p.Add(a, v(u(c))+12)) = rW
cf:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	FY = *I(p.Add(a, v(u(c))+72))
	FZ = *I(p.Add(a, v(u(c))+20))
	F0 = *I(p.Add(a, v(u(c))+24))
	F1 = *I(p.Add(a, v(u(c))+68))
	rX = m.T0[F1].(func(*base.Module, i, i, i, i) i)(m, FY, c+80, FZ, F0)
	a = m.M
	F2 = m.ExcPending
	if F2 != 0 {
		goto b
	}
	if 0 < rX {
		goto eV
	}
	F3 = *I(p.Add(a, v(u(c))+8))
	rY = F3 + 1
	*I(p.Add(a, v(u(c))+8)) = rY
	if 2 < u(rY) {
		x = -1
		goto Q
	}
	F4 = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = F4
	x = 0
Q:
	if x < 1 {
		goto cg
	}
	Gz = *I(p.Add(a, v(u(c))+56))
	iW = *I(p.Add(a, base.MemoryEA(m, v(u(Gz)), 32, 4)))
	if iW == 0 {
		goto cg
	}
	GA = *I(p.Add(a, base.MemoryEA(m, v(u(iW)), 0, 4)))
	if GA == 0 {
		X = x
		goto ch
	}
	GB = *I(p.Add(a, v(u(c))+8))
	if GB != 0 {
		X = x
		goto ch
	}
	aU = c + 8
	GC = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 48, 4)))
	sr = *I(p.Add(a, base.MemoryEA(m, v(u(GC)), 32, 4)))
	if sr == 15995908 {
		aV = x
		goto K
	}
	if u(x) < 7239 {
		aV = x
		goto K
	}
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(sr)), 0, 4)))
	GD = i(*H(p.Add(a, base.MemoryEA(m, v(u(eU)), 84, 2))))
	if u(GD) < u(x) {
		aV = x
		goto K
	}
	ss = *I(p.Add(a, v(u(eU))+80))
	if ss < 1 {
		aV = x
		goto K
	}
	ds = eU + 20
	st = ss
eW:
	su = i(*H(p.Add(a, base.MemoryEA(m, v(u(ds+-4)), 0, 2))))
	if u(x) < u(su) {
		goto ci
	}
	GE = i(*H(p.Add(a, base.MemoryEA(m, v(u(ds+-2)), 0, 2))))
	if u(GE) < u(x) {
		goto ci
	}
	sv = i(*H(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 2))))
	if eU != 15995968 {
		goto cj
	}
	if sv&65535 != 0 {
		goto cj
	}
	GF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 68, 1))))
	sw = (GF ^ -1) & 1
	*B(p.Add(a, v(u(aU))+68)) = b(sw)
	if sw != 0 {
		aV = x
		goto K
	}
	GG = *I(p.Add(a, v(u(aU))+52))
	sx = 1
	*I(p.Add(a, v(u(aU))+52)) = GG + sx
	GH = *I(p.Add(a, v(u(aU))+4))
	GI = *I(p.Add(a, v(u(aU))+8))
	*I(p.Add(a, v(u(aU))+4)) = GH - GI<<(uint(sx)%32)
	aV = 64390
K:
	X = aV & 65535
ch:
	GJ = *I(p.Add(a, base.MemoryEA(m, v(u(iW)), 8, 4)))
	if GJ == 0 {
		aW = X
		goto R
	}
	GK = *I(p.Add(a, v(u(c))+56))
	GL = *I(p.Add(a, base.MemoryEA(m, v(u(GK)), 32, 4)))
	GM = *I(p.Add(a, base.MemoryEA(m, v(u(GL)), 8, 4)))
	if GM != 1 {
		aW = X
		goto R
	}
	if 31 < u(X) {
		aW = X
		goto R
	}
	GN = *I(p.Add(a, v(u(c))+8))
	if GN != 2 {
		aW = X
		goto R
	}
	if 29 < u(X&65535) {
		goto ck
	}
	if i(1)<<(uint(X)%32)&537288448 == 0 {
		goto ck
	}
	aW = X | 256
R:
	sz = 8
	GO = (aW<<(uint(sz)%32) | i(u(aW)>>(uint(sz)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(eQ)), 0, 2))) = h(GO)
	iX = eQ + 2
	if u(iX) < u(bQ) {
		eQ = iX
		goto eS
	}
	a0 = iX
aq:
	if l6&128 != 0 {
		goto eX
	}
	js = a0
cl:
	bE = js - l1
	goto G
dr:
	ov = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ov
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = ov
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aB
	*I(p.Add(a, v(u(c))+20)) = l4
	gH = 0
	*I(p.Add(a, v(u(c))+16)) = gH
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = gH
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ov
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l4
	*I(p.Add(a, v(u(c))+60)) = gH
	*I(p.Add(a, v(u(c))+56)) = l0
	oF = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = oF
	oG = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 2))) = h(oG)
	bF = en - l2&oG
	if u(l2) < 2 {
		g = l1
		goto a
	}
	oH = c + 32
	Cc = *I(p.Add(a, v(u(l0))+28))
	if Cc != 0 {
		goto cm
	}
	Cd = *I(p.Add(a, v(u(l0))+84))
	if Cd != 1 {
		goto cm
	}
	Ce = *I(p.Add(a, v(u(l0))+32))
	if Ce == 0 {
		goto dO
	}
cm:
	O = l1
eY:
	oI = *I(p.Add(a, v(u(c))+60))
	if oI == 0 {
		goto cn
	}
	Cf = *I(p.Add(a, v(u(c))+16))
	oJ = Cf << 1
	Cg = *I(p.Add(a, v(u(c))+12))
	eo = Cg
	gI = oI
eZ:
	oK = i(*H(p.Add(a, base.MemoryEA(m, v(u(eo)), 0, 2))))
	if oK != 0 {
		goto e0
	}
	oL = eo + oJ
	gJ = gI + -1
	if gJ != 0 {
		eo = oL
		gI = gJ
		goto eZ
	}
	*I(p.Add(a, v(u(c))+60)) = gJ
	*I(p.Add(a, v(u(c))+12)) = oL
cn:
	an = *I(p.Add(a, v(u(c))+20))
	ep = *I(p.Add(a, v(u(c))+24))
	if u(ep) <= u(an) {
		g = O
		goto a
	}
	c9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	eq = c9 & 255
	if -1 < c9 {
		n = eq
		da = 1
		goto aE
	}
	if 4294967263 < u(c9) {
		goto e1
	}
	if u(c9) < 4294967234 {
		g = O
		goto a
	}
	if u(ep) < u(an+2) {
		g = O
		goto a
	}
	oM = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 1, 1))))
	if oM&192 != 128 {
		g = O
		goto a
	}
	n = oM&63 | eq<<6&1984
	da = 2
aE:
	*I(p.Add(a, v(u(c))+20)) = an + da
	cn = *I(p.Add(a, v(u(c))+28))
	Ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(cn)), 24, 1))))
	if Ch != 1 {
		o3 = cn
		goto co
	}
	oS = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 32, 4)))
	oT = i(*S(p.Add(a, base.MemoryEA(m, v(u(oS+n&4095)), 0, 1))))
	if -1 < oT {
		goto t
	}
	db = *I(p.Add(a, v(u(c))+52))
	Ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(oS+db&4095)), 0, 1))))
	if Ci&64 == 0 {
		goto t
	}
	oU = *I(p.Add(a, v(u(cn))+28))
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(oU)), 0, 4)))
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(oU)), 4, 4)))
	if gM == gN {
		goto t
	}
	Cj = base.I32_div_s(gN-gM, i(84))
	gO = Cj
	gP = gM
e2:
	gQ = i(u(gO) >> 1)
	oV = 84
	oW = gP + gQ*oV
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(oW)), 0, 4)))
	Ck = base.B2i32(u(gR) < u(n))
	if u(gR) < u(n) {
		goto e3
	}
	co = gP
e4:
	if u(gR) < u(n) {
		goto e5
	}
	gS = gQ
e6:
	if gS != 0 {
		gO = gS
		gP = co
		goto e2
	}
	if co == gN {
		goto t
	}
	Cl = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	if Cl != n {
		goto t
	}
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 16, 4)))
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 20, 4)))
	if gT == gU {
		goto t
	}
	Cm = base.I32_div_s(gU-gT, i(84))
	gV = gT
	gW = Cm
e7:
	gX = i(u(gW) >> 1)
	oX = 84
	oY = gV + gX*oX
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(oY)), 0, 4)))
	Cn = base.B2i32(u(gY) < u(db))
	if u(gY) < u(db) {
		goto e8
	}
	bG = gV
e9:
	if u(gY) < u(db) {
		goto fa
	}
	gZ = gX
fb:
	if gZ != 0 {
		gV = bG
		gW = gZ
		goto e7
	}
	if bG == gU {
		goto t
	}
	Co = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	if Co != db {
		goto t
	}
	oZ = *I(p.Add(a, v(u(c))+8))
	Cp = *I(p.Add(a, u(cn)))
	if Cp != 2 {
		goto fc
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	o0 = bG + oZ<<1 + 34
fd:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = o0
	Cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(bG+oZ<<1)), 28, 2))))
	cp = Cq
aF:
	dd = cp & 65535
	if dd == 0 {
		ao = dd
		goto L
	}
	CJ = *I(p.Add(a, v(u(c))+56))
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(CJ)), 32, 4)))
	if g5 == 0 {
		ao = dd
		goto L
	}
	CK = *I(p.Add(a, base.MemoryEA(m, v(u(g5)), 0, 4)))
	if CK == 0 {
		T = dd
		goto cp
	}
	CL = *I(p.Add(a, v(u(c))+8))
	if CL != 0 {
		T = dd
		goto cp
	}
	aD = c + 8
	R = cp & 65535
	CM = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 48, 4)))
	pl = *I(p.Add(a, base.MemoryEA(m, v(u(CM)), 32, 4)))
	if pl == 15995908 {
		aE = R
		goto M
	}
	if u(R) < 7239 {
		aE = R
		goto M
	}
	et = *I(p.Add(a, base.MemoryEA(m, v(u(pl)), 0, 4)))
	CN = i(*H(p.Add(a, base.MemoryEA(m, v(u(et)), 84, 2))))
	if u(CN) < u(R) {
		aE = R
		goto M
	}
	pm = *I(p.Add(a, v(u(et))+80))
	if pm < 1 {
		aE = R
		goto M
	}
	de = et + 20
	pn = pm
fe:
	po = i(*H(p.Add(a, base.MemoryEA(m, v(u(de+-4)), 0, 2))))
	if u(R) < u(po) {
		goto cq
	}
	CO = i(*H(p.Add(a, base.MemoryEA(m, v(u(de+-2)), 0, 2))))
	if u(CO) < u(R) {
		goto cq
	}
	pp = i(*H(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 2))))
	if et != 15995968 {
		goto cr
	}
	if pp&65535 != 0 {
		goto cr
	}
	CP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 61, 1))))
	pq = (CP ^ -1) & 1
	*B(p.Add(a, v(u(aD))+61)) = b(pq)
	if pq != 0 {
		aE = R
		goto M
	}
	CQ = *I(p.Add(a, v(u(aD))+52))
	pr = 1
	*I(p.Add(a, v(u(aD))+52)) = CQ + pr
	CR = *I(p.Add(a, v(u(aD))+4))
	CS = *I(p.Add(a, v(u(aD))+8))
	*I(p.Add(a, v(u(aD))+4)) = CR - CS<<(uint(pr)%32)
	aE = 64390
M:
	T = aE & 65535
cp:
	CT = *I(p.Add(a, base.MemoryEA(m, v(u(g5)), 8, 4)))
	if CT == 0 {
		ao = T
		goto L
	}
	CU = *I(p.Add(a, v(u(c))+56))
	CV = *I(p.Add(a, base.MemoryEA(m, v(u(CU)), 32, 4)))
	CW = *I(p.Add(a, base.MemoryEA(m, v(u(CV)), 8, 4)))
	if CW != 1 {
		ao = T
		goto L
	}
	if 31 < u(T) {
		ao = T
		goto L
	}
	CX = *I(p.Add(a, v(u(c))+8))
	if CX != 2 {
		ao = T
		goto L
	}
	if 29 < u(T) {
		goto cs
	}
	if i(1)<<(uint(T)%32)&537288448 == 0 {
		goto cs
	}
	ao = T | 256
L:
	pt = 8
	CY = (ao<<(uint(pt)%32) | i(u(ao)>>(uint(pt)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))) = h(CY)
	g6 = O + 2
	if u(g6) < u(bF) {
		O = g6
		goto eY
	}
	g = g6
	goto a
ff:
	CI = i(*H(p.Add(a, base.MemoryEA(m, v(u(o1)), 0, 2))))
	cp = CI
	goto aF
e0:
	*I(p.Add(a, v(u(c))+60)) = gI + -1
	*I(p.Add(a, v(u(c))+12)) = eo + oJ
	cp = oK
	goto aF
fg:
	*I(p.Add(a, v(u(c))+60)) = pj + -1
	*I(p.Add(a, v(u(c))+12)) = g4 + 2048
	cp = pk
	goto aF
e1:
	if 4294967279 < u(c9) {
		goto fh
	}
	if u(ep) < u(an+3) {
		g = O
		goto a
	}
	gK = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 1, 2))))
	if gK&49344 != 32896 {
		g = O
		goto a
	}
	oN = eq << 12 & 61440
	gL = oN | gK<<6&4032
	if u(gL) < 2048 {
		g = O
		goto a
	}
	oO = gL | i(u(gK)>>8)&63
	oP = 3
	if u(gL) < 55296 {
		n = oO
		da = oP
		goto aE
	}
	if 57344 <= u(oN) {
		n = oO
		da = oP
		goto aE
	}
	g = O
	goto a
fh:
	if u(ep) < u(an+4) {
		g = O
		goto a
	}
	er = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if er&-1061109512 != -2139062032 {
		g = O
		goto a
	}
	oQ = 4
	oR = er<<(uint(oQ)%32)&258048 | eq<<18&1835008
	if u(oR+-1114112) < 4293918720 {
		g = O
		goto a
	}
	n = i(u(er)>>10)&4032 | i(u(er)>>24)&63 | oR
	da = oQ
	goto aE
co:
	Ct = *I(p.Add(a, base.MemoryEA(m, v(u(o3)), 20, 4)))
	o4 = *I(p.Add(a, base.MemoryEA(m, v(u(Ct+i(u(n)>>6)&32764)), 0, 4)))
	if o4 != 0 {
		goto fi
	}
	if u(n+-55216) < 4294956112 {
		goto fj
	}
	o5 = n + 21504
	o6 = o5 & 65535
	g0 = base.I32_rem_u_s(o6, i(28))
	if g0 != 0 {
		goto fk
	}
	o7 = 0
fl:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = o7
	o8 = 588
	o9 = base.I32_div_u_s(o6, o8)
	*I(p.Add(a, v(u(c))+84)) = o9 | 4352
	Cu = base.I32_div_u_s((o5-o9*o8)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Cu + 4449
	pa = c + 8
	if g0 != 0 {
		goto fm
	}
	es = 2
fn:
	Cv = *I(p.Add(a, base.MemoryEA(m, v(u(pa)), 20, 4)))
	Cw = *I(p.Add(a, base.MemoryEA(m, v(u(Cv)), 20, 4)))
	g1 = c + 84
	dc = c + 36
	pb = es
fo:
	pc = *I(p.Add(a, base.MemoryEA(m, v(u(g1)), 0, 4)))
	pd = 6
	Cx = *I(p.Add(a, base.MemoryEA(m, v(u(Cw+i(u(pc)>>(uint(pd)%32))&67108860)), 0, 4)))
	g2 = Cx + pc&255<<1
	Cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(g2)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dc+-4)), 0, 2))) = h(Cy)
	Cz = i(*H(p.Add(a, base.MemoryEA(m, v(u(g2)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dc+-2)), 0, 2))) = h(Cz)
	CA = i(*H(p.Add(a, base.MemoryEA(m, v(u(g2)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 2))) = h(CA)
	pe = pb + -1
	if pe != 0 {
		g1 = g1 + 4
		dc = dc + pd
		pb = pe
		goto fo
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(pa)), 42, 2))) = h(es)
	pg = es + -1
fp:
	*I(p.Add(a, v(u(c))+60)) = pg
	*I(p.Add(a, v(u(c))+16)) = 3
	CF = *I(p.Add(a, v(u(c))+8))
	ph = CF << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + ph
	CG = i(*H(p.Add(a, base.MemoryEA(m, v(u(oH+ph)), 0, 2))))
	cp = CG
	goto aF
t:
	if oT&1 == 0 {
		o2 = cn
		goto fq
	}
	o1 = Fn65415(m, c+8, n, c+84)
	a = m.M
	Cr = m.ExcPending
	if Cr != 0 {
		goto b
	}
	if o1 != 0 {
		goto ff
	}
	Cs = *I(p.Add(a, v(u(c))+28))
	o2 = Cs
fq:
	*I(p.Add(a, v(u(c))+52)) = n
	o3 = o2
	goto co
e3:
	co = oW + oV
	goto e4
e5:
	gS = gO + (gQ ^ -1)
	goto e6
e8:
	bG = oY + oX
	goto e9
fa:
	gZ = gW + (gX ^ -1)
	goto fb
fc:
	o0 = bG + 30
	goto fd
b:
	return 0
fi:
	*I(p.Add(a, v(u(c))+16)) = 768
	pi = o4 + n&255<<1
	pj = i(*H(p.Add(a, base.MemoryEA(m, v(u(pi)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = pj
	CH = *I(p.Add(a, v(u(c))+8))
	g4 = pi + CH<<9
	*I(p.Add(a, v(u(c))+12)) = g4 + 512
	pk = i(*H(p.Add(a, base.MemoryEA(m, v(u(g4)), 512, 2))))
	if pk == 0 {
		goto cn
	}
	goto fg
fj:
	if 6911 < u(n+-94208) {
		goto fr
	}
	CB = n + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(CB)
	aC = 64256
bc:
	CD = *I(p.Add(a, v(u(c))+56))
	CE = *I(p.Add(a, base.MemoryEA(m, v(u(CD)), 32, 4)))
	if CE != 15995908 {
		pf = aC
		goto fs
	}
	switch aC + -64384 {
	case 0:
		goto ft
	case 1, 2, 3:
		goto fu
	case 4:
		goto fv
	case 5:
		goto fw
	default:
	}
	switch aC + -64320 {
	case 0:
		goto fx
	case 1:
		goto fy
	default:
	}
	if aC == 64256 {
		bH = 63009
		goto S
	}
fu:
	bH = aC + -1438
S:
	pf = bH & 65535
fs:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(pf)
	pg = 1
	goto fp
fk:
	o7 = g0 + 4519
	goto fl
fm:
	es = 3
	goto fn
fr:
	CC = n | 32768
	*H(p.Add(a, v(u(c))+38)) = h(CC)
	g3 = i(u(n) >> 15)
	if u(n+-178208) < 5762 {
		goto aG
	}
	if u(n+-177984) < 222 {
		goto aG
	}
	if u(n+-173824) < 4149 {
		goto aG
	}
	if u(n+-13312) < 6582 {
		goto aG
	}
	if 42710 < u(n+-131072) {
		goto fz
	}
aG:
	aC = g3 | 64384
	goto bc
fz:
	if u(n+-19968) < 20950 {
		goto fA
	}
	if 27 < u(n+-64014) {
		goto fB
	}
fA:
	aC = g3 | 64320
	goto bc
fB:
	aC = g3 | 64448
	goto bc
fw:
	bH = 48579
	goto S
fv:
	bH = 48578
	goto S
ft:
	bH = 48577
	goto S
fy:
	bH = 48576
	goto S
fx:
	bH = 48575
	goto S
fC:
	aE = R
	goto M
cq:
	ps = pn + -1
	if ps != 0 {
		de = de + 8
		pn = ps
		goto fe
	}
	goto fC
cr:
	aE = R - po + pp
	goto M
cs:
	ao = T | 768
	goto L
T:
	if l6&128 != 0 {
		goto fD
	}
	kT = bd
ct:
	bE = kT - l1
	goto G
fE:
	if 3 < l5 {
		goto fF
	}
	kn = l4
fG:
	u2 = bI + -8
	Jm = *I(p.Add(a, base.MemoryEA(m, v(u(pu)), 20, 4)))
	Jn = *I(p.Add(a, base.MemoryEA(m, v(u(Jm)), 0, 4)))
	a9 = Jn + 512
	ba = l1
cu:
	u3 = *I(p.Add(a, v(u(c))+60))
	if u3 == 0 {
		goto fH
	}
	Jo = *I(p.Add(a, v(u(c))+16))
	u4 = Jo << 1
	Jp = *I(p.Add(a, v(u(c))+12))
	fm = Jp
	ko = u3
fI:
	kp = i(*H(p.Add(a, base.MemoryEA(m, v(u(fm)), 0, 2))))
	if kp != 0 {
		goto fJ
	}
	u5 = fm + u4
	kq = ko + -1
	if kq != 0 {
		fm = u5
		ko = kq
		goto fI
	}
	*I(p.Add(a, v(u(c))+60)) = kq
	*I(p.Add(a, v(u(c))+12)) = u5
fH:
	u6 = *I(p.Add(a, v(u(c))+20))
	if u(kn) <= u(u6) {
		cK = ba
		goto aH
	}
	if u(u2) <= u(ba) {
		cK = ba
		goto aH
	}
	dH = u6
	bb = ba
fK:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 4)))
	if (cI+16843009)&-2139062144 != 0 {
		fq = dH
		cJ = bb
		goto bd
	}
	if (cI+-538976288)&-2139062144 != 0 {
		fq = dH
		cJ = bb
		goto bd
	}
	fn = 1
	u7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9+i(u(cI)>>24)<<(uint(fn)%32))), 0, 2))))
	kr = 255
	u8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9+i(u(cI)>>16)&kr<<(uint(fn)%32))), 0, 2))))
	ks = 8
	u9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9+i(u(cI)>>(uint(ks)%32))&kr<<(uint(fn)%32))), 0, 2))))
	va = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9+cI&kr<<(uint(fn)%32))), 0, 2))))
	Jq = (va<<(uint(ks)%32) | i(u(va)>>(uint(ks)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 2))) = h(Jq)
	vb = 8
	Jr = (u9<<(uint(vb)%32) | i(u(u9)>>(uint(vb)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bb+2)), 0, 2))) = h(Jr)
	vc = 8
	Js = (u8<<(uint(vc)%32) | i(u(u8)>>(uint(vc)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bb+4)), 0, 2))) = h(Js)
	vd = 8
	Jt = (u7<<(uint(vd)%32) | i(u(u7)>>(uint(vd)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bb+6)), 0, 2))) = h(Jt)
	fo = bb + 8
	fp = dH + 4
	if u(kn) <= u(fp) {
		fq = fp
		cJ = fo
		goto bd
	}
	if u(fo) < u(u2) {
		dH = fp
		bb = fo
		goto fK
	}
	fq = fp
	cJ = fo
bd:
	*I(p.Add(a, v(u(c))+20)) = fq
	ve = *I(p.Add(a, v(u(c))+60))
	if ve == 0 {
		cK = cJ
		goto aH
	}
	Ju = *I(p.Add(a, v(u(c))+16))
	vf = Ju << 1
	Jv = *I(p.Add(a, v(u(c))+12))
	fr = Jv
	kt = ve
fL:
	vg = i(*H(p.Add(a, base.MemoryEA(m, v(u(fr)), 0, 2))))
	if vg != 0 {
		goto fM
	}
	vh = fr + vf
	ku = kt + -1
	if ku != 0 {
		fr = vh
		kt = ku
		goto fL
	}
	*I(p.Add(a, v(u(c))+60)) = ku
	*I(p.Add(a, v(u(c))+12)) = vh
	cK = cJ
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	Jw = *I(p.Add(a, v(u(c))+72))
	Jx = *I(p.Add(a, v(u(c))+20))
	Jy = *I(p.Add(a, v(u(c))+24))
	Jz = *I(p.Add(a, v(u(c))+68))
	vi = m.T0[Jz].(func(*base.Module, i, i, i, i) i)(m, Jw, c+80, Jx, Jy)
	a = m.M
	JA = m.ExcPending
	if JA != 0 {
		goto b
	}
	if vi < 1 {
		bd = cK
		goto T
	}
	JB = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = JB + vi
	bc = *I(p.Add(a, v(u(c))+80))
	cL = *I(p.Add(a, v(u(c))+28))
	JC = i(*B(p.Add(a, base.MemoryEA(m, v(u(cL)), 24, 1))))
	if JC != 1 {
		G = bc
		vu = cL
		goto cv
	}
	vj = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 32, 4)))
	vk = i(*S(p.Add(a, base.MemoryEA(m, v(u(vj+bc&4095)), 0, 1))))
	if -1 < vk {
		goto u
	}
	dI = *I(p.Add(a, v(u(c))+52))
	JD = i(*B(p.Add(a, base.MemoryEA(m, v(u(vj+dI&4095)), 0, 1))))
	if JD&64 == 0 {
		goto u
	}
	vl = *I(p.Add(a, v(u(cL))+28))
	kv = *I(p.Add(a, base.MemoryEA(m, v(u(vl)), 0, 4)))
	kw = *I(p.Add(a, base.MemoryEA(m, v(u(vl)), 4, 4)))
	if kv == kw {
		goto u
	}
	JE = base.I32_div_s(kw-kv, i(84))
	kx = JE
	ky = kv
fN:
	kz = i(u(kx) >> 1)
	vm = 84
	vn = ky + kz*vm
	kA = *I(p.Add(a, base.MemoryEA(m, v(u(vn)), 0, 4)))
	JF = base.B2i32(u(kA) < u(bc))
	if u(kA) < u(bc) {
		goto fO
	}
	cM = ky
fP:
	if u(kA) < u(bc) {
		goto fQ
	}
	kB = kz
fR:
	if kB != 0 {
		kx = kB
		ky = cM
		goto fN
	}
	if cM == kw {
		goto u
	}
	JG = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	if JG != bc {
		goto u
	}
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 16, 4)))
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 20, 4)))
	if kC == kD {
		goto u
	}
	JH = base.I32_div_s(kD-kC, i(84))
	kE = kC
	kF = JH
fS:
	kG = i(u(kF) >> 1)
	vo = 84
	vp = kE + kG*vo
	kH = *I(p.Add(a, base.MemoryEA(m, v(u(vp)), 0, 4)))
	JI = base.B2i32(u(kH) < u(dI))
	if u(kH) < u(dI) {
		goto fT
	}
	b2 = kE
fU:
	if u(kH) < u(dI) {
		goto fV
	}
	kI = kG
fW:
	if kI != 0 {
		kE = b2
		kF = kI
		goto fS
	}
	if b2 == kD {
		goto u
	}
	JJ = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	if JJ != dI {
		goto u
	}
	vq = *I(p.Add(a, v(u(c))+8))
	JK = *I(p.Add(a, u(cL)))
	if JK != 2 {
		goto fX
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	vr = b2 + vq<<1 + 34
fY:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = vr
	JL = i(*H(p.Add(a, base.MemoryEA(m, v(u(b2+vq<<1)), 28, 2))))
	fu = JL
cw:
	if fu&65535 != 0 {
		goto fZ
	}
	vL = 512
f0:
	kP = fu
	kQ = a9 + vL
	fv = cK
cx:
	vM = 65535
	vN = kP & vM
	vO = 8
	J5 = (vN<<(uint(vO)%32) | i(u(vN)>>(uint(vO)%32))) & vM
	*H(p.Add(a, base.MemoryEA(m, v(u(fv)), 0, 2))) = h(J5)
	kR = fv + 2
	if u(kR) < u(bI) {
		a9 = kQ
		ba = kR
		goto cu
	}
	bd = kR
	goto T
eP:
	oz = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = oz
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = oz
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aF
	*I(p.Add(a, v(u(c))+20)) = l4
	jt = 0
	*I(p.Add(a, v(u(c))+16)) = jt
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = jt
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = oz
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = gG
	*I(p.Add(a, v(u(c))+64)) = l4
	*I(p.Add(a, v(u(c))+60)) = jt
	*I(p.Add(a, v(u(c))+56)) = l0
	tq = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = tq
	tr = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(tr)
	bW = eu - l2&tr
	if u(l2) < 2 {
		a8 = l1
		goto ar
	}
	ts = c + 32
	HD = *I(p.Add(a, v(u(l0))+28))
	if HD != 0 {
		goto cy
	}
	HE = *I(p.Add(a, v(u(l0))+84))
	if HE != 1 {
		goto cy
	}
	HF = *I(p.Add(a, v(u(l0))+32))
	if HF == 0 {
		goto f1
	}
cy:
	e6 = l1
f2:
	tt = *I(p.Add(a, v(u(c))+60))
	if tt == 0 {
		goto cz
	}
	HG = *I(p.Add(a, v(u(c))+16))
	tu = HG << 1
	HH = *I(p.Add(a, v(u(c))+12))
	e7 = HH
	ju = tt
f3:
	tv = i(*H(p.Add(a, base.MemoryEA(m, v(u(e7)), 0, 2))))
	if tv != 0 {
		goto f4
	}
	tw = e7 + tu
	jv = ju + -1
	if jv != 0 {
		e7 = tw
		ju = jv
		goto f3
	}
	*I(p.Add(a, v(u(c))+60)) = jv
	*I(p.Add(a, v(u(c))+12)) = tw
cz:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	HI = *I(p.Add(a, v(u(c))+72))
	HJ = *I(p.Add(a, v(u(c))+20))
	HK = *I(p.Add(a, v(u(c))+24))
	HL = *I(p.Add(a, v(u(c))+68))
	tx = m.T0[HL].(func(*base.Module, i, i, i, i) i)(m, HI, c+80, HJ, HK)
	a = m.M
	HM = m.ExcPending
	if HM != 0 {
		goto b
	}
	if 0 < tx {
		goto f5
	}
	HN = *I(p.Add(a, v(u(c))+8))
	ty = 1
	tz = HN + ty
	*I(p.Add(a, v(u(c))+8)) = tz
	if u(ty) < u(tz) {
		y = -1
		goto U
	}
	HO = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = HO
	y = 0
U:
	if y < 1 {
		goto cA
	}
	Ij = *I(p.Add(a, v(u(c))+56))
	jQ = *I(p.Add(a, base.MemoryEA(m, v(u(Ij)), 32, 4)))
	if jQ == 0 {
		goto cA
	}
	Ik = *I(p.Add(a, base.MemoryEA(m, v(u(jQ)), 0, 4)))
	if Ik == 0 {
		Y = y
		goto cB
	}
	Il = *I(p.Add(a, v(u(c))+8))
	if Il != 0 {
		Y = y
		goto cB
	}
	a2 = c + 8
	Im = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 48, 4)))
	t2 = *I(p.Add(a, base.MemoryEA(m, v(u(Im)), 32, 4)))
	if t2 == 15995908 {
		a3 = y
		goto N
	}
	if u(y) < 7239 {
		a3 = y
		goto N
	}
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(t2)), 0, 4)))
	In = i(*H(p.Add(a, base.MemoryEA(m, v(u(fa)), 84, 2))))
	if u(In) < u(y) {
		a3 = y
		goto N
	}
	t3 = *I(p.Add(a, v(u(fa))+80))
	if t3 < 1 {
		a3 = y
		goto N
	}
	dB = fa + 20
	t4 = t3
f6:
	t5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(dB+-4)), 0, 2))))
	if u(y) < u(t5) {
		goto cC
	}
	Io = i(*H(p.Add(a, base.MemoryEA(m, v(u(dB+-2)), 0, 2))))
	if u(Io) < u(y) {
		goto cC
	}
	t6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 2))))
	if fa != 15995968 {
		goto cD
	}
	if t6&65535 != 0 {
		goto cD
	}
	Ip = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 68, 1))))
	t7 = (Ip ^ -1) & 1
	*B(p.Add(a, v(u(a2))+68)) = b(t7)
	if t7 != 0 {
		a3 = y
		goto N
	}
	Iq = *I(p.Add(a, v(u(a2))+52))
	t8 = 1
	*I(p.Add(a, v(u(a2))+52)) = Iq + t8
	Ir = *I(p.Add(a, v(u(a2))+4))
	Is = *I(p.Add(a, v(u(a2))+8))
	*I(p.Add(a, v(u(a2))+4)) = Ir - Is<<(uint(t8)%32)
	a3 = 64390
N:
	Y = a3 & 65535
cB:
	It = *I(p.Add(a, base.MemoryEA(m, v(u(jQ)), 8, 4)))
	if It == 0 {
		a4 = Y
		goto V
	}
	Iu = *I(p.Add(a, v(u(c))+56))
	Iv = *I(p.Add(a, base.MemoryEA(m, v(u(Iu)), 32, 4)))
	Iw = *I(p.Add(a, base.MemoryEA(m, v(u(Iv)), 8, 4)))
	if Iw != 1 {
		a4 = Y
		goto V
	}
	if 31 < u(Y) {
		a4 = Y
		goto V
	}
	Ix = *I(p.Add(a, v(u(c))+8))
	if Ix != 2 {
		a4 = Y
		goto V
	}
	if 29 < u(Y&65535) {
		goto cE
	}
	if i(1)<<(uint(Y)%32)&537288448 == 0 {
		goto cE
	}
	a4 = Y | 256
V:
	ua = 8
	Iy = (a4<<(uint(ua)%32) | i(u(a4)>>(uint(ua)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(e6)), 0, 2))) = h(Iy)
	jR = e6 + 2
	if u(jR) < u(bW) {
		e6 = jR
		goto f2
	}
	a8 = jR
ar:
	if l6&128 != 0 {
		goto f7
	}
	km = a8
cF:
	bE = km - l1
	goto G
eQ:
	ox = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ox
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = ox
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aF
	*I(p.Add(a, v(u(c))+20)) = l4
	hw = 0
	*I(p.Add(a, v(u(c))+16)) = hw
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = hw
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ox
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = gG
	*I(p.Add(a, v(u(c))+64)) = l4
	*I(p.Add(a, v(u(c))+60)) = hw
	*I(p.Add(a, v(u(c))+56)) = l0
	qd = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = qd
	qe = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(qe)
	bL = eu - l2&qe
	if u(l2) < 2 {
		ap = l1
		goto W
	}
	qf = c + 32
	DU = *I(p.Add(a, v(u(l0))+28))
	if DU != 0 {
		goto cG
	}
	DV = *I(p.Add(a, v(u(l0))+84))
	if DV != 1 {
		goto cG
	}
	DW = *I(p.Add(a, v(u(l0))+32))
	if DW == 0 {
		goto f8
	}
cG:
	eA = l1
f9:
	qg = *I(p.Add(a, v(u(c))+60))
	if qg == 0 {
		goto cH
	}
	DX = *I(p.Add(a, v(u(c))+16))
	qh = DX << 1
	DY = *I(p.Add(a, v(u(c))+12))
	eB = DY
	hx = qg
ga:
	qi = i(*H(p.Add(a, base.MemoryEA(m, v(u(eB)), 0, 2))))
	if qi != 0 {
		goto gb
	}
	qj = eB + qh
	hy = hx + -1
	if hy != 0 {
		eB = qj
		hx = hy
		goto ga
	}
	*I(p.Add(a, v(u(c))+60)) = hy
	*I(p.Add(a, v(u(c))+12)) = qj
cH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	DZ = *I(p.Add(a, v(u(c))+72))
	D0 = *I(p.Add(a, v(u(c))+20))
	D1 = *I(p.Add(a, v(u(c))+24))
	D2 = *I(p.Add(a, v(u(c))+68))
	qk = m.T0[D2].(func(*base.Module, i, i, i, i) i)(m, DZ, c+80, D0, D1)
	a = m.M
	D3 = m.ExcPending
	if D3 != 0 {
		goto b
	}
	if 0 < qk {
		goto gc
	}
	D4 = *I(p.Add(a, v(u(c))+8))
	hz = D4 + 1
	*I(p.Add(a, v(u(c))+8)) = hz
	ql = -1
	if 3 < u(hz) {
		f = ql
		goto c
	}
	if hz != 3 {
		goto cI
	}
	D5 = *I(p.Add(a, v(u(c))+56))
	D6 = *I(p.Add(a, base.MemoryEA(m, v(u(D5)), 32, 4)))
	if D6 != 15995884 {
		goto cI
	}
	D7 = i(*B(p.Add(a, v(u(c))+77)))
	if D7&1 == 0 {
		f = ql
		goto c
	}
cI:
	D8 = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = D8
	f = 0
c:
	if f < 1 {
		goto cJ
	}
	EI = *I(p.Add(a, v(u(c))+56))
	hX = *I(p.Add(a, base.MemoryEA(m, v(u(EI)), 32, 4)))
	if hX == 0 {
		goto cJ
	}
	EJ = *I(p.Add(a, base.MemoryEA(m, v(u(hX)), 0, 4)))
	if EJ == 0 {
		V = f
		goto cK
	}
	EK = *I(p.Add(a, v(u(c))+8))
	if EK != 0 {
		V = f
		goto cK
	}
	aM = c + 8
	EL = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 4)))
	qQ = *I(p.Add(a, base.MemoryEA(m, v(u(EL)), 32, 4)))
	if qQ == 15995908 {
		aN = f
		goto O
	}
	if u(f) < 7239 {
		aN = f
		goto O
	}
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(qQ)), 0, 4)))
	EM = i(*H(p.Add(a, base.MemoryEA(m, v(u(eF)), 84, 2))))
	if u(EM) < u(f) {
		aN = f
		goto O
	}
	qR = *I(p.Add(a, v(u(eF))+80))
	if qR < 1 {
		aN = f
		goto O
	}
	dl = eF + 20
	qS = qR
gd:
	qT = i(*H(p.Add(a, base.MemoryEA(m, v(u(dl+-4)), 0, 2))))
	if u(f) < u(qT) {
		goto cL
	}
	EN = i(*H(p.Add(a, base.MemoryEA(m, v(u(dl+-2)), 0, 2))))
	if u(EN) < u(f) {
		goto cL
	}
	qU = i(*H(p.Add(a, base.MemoryEA(m, v(u(dl)), 0, 2))))
	if eF != 15995968 {
		goto cM
	}
	if qU&65535 != 0 {
		goto cM
	}
	EO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 68, 1))))
	qV = (EO ^ -1) & 1
	*B(p.Add(a, v(u(aM))+68)) = b(qV)
	if qV != 0 {
		aN = f
		goto O
	}
	EP = *I(p.Add(a, v(u(aM))+52))
	qW = 1
	*I(p.Add(a, v(u(aM))+52)) = EP + qW
	EQ = *I(p.Add(a, v(u(aM))+4))
	ER = *I(p.Add(a, v(u(aM))+8))
	*I(p.Add(a, v(u(aM))+4)) = EQ - ER<<(uint(qW)%32)
	aN = 64390
O:
	V = aN & 65535
cK:
	ES = *I(p.Add(a, base.MemoryEA(m, v(u(hX)), 8, 4)))
	if ES == 0 {
		aO = V
		goto X
	}
	ET = *I(p.Add(a, v(u(c))+56))
	EU = *I(p.Add(a, base.MemoryEA(m, v(u(ET)), 32, 4)))
	EV = *I(p.Add(a, base.MemoryEA(m, v(u(EU)), 8, 4)))
	if EV != 1 {
		aO = V
		goto X
	}
	if 31 < u(V) {
		aO = V
		goto X
	}
	EW = *I(p.Add(a, v(u(c))+8))
	if EW != 2 {
		aO = V
		goto X
	}
	if 29 < u(V&65535) {
		goto cN
	}
	if i(1)<<(uint(V)%32)&537288448 == 0 {
		goto cN
	}
	aO = V | 256
X:
	qY = 8
	EX = (aO<<(uint(qY)%32) | i(u(aO)>>(uint(qY)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(eA)), 0, 2))) = h(EX)
	hY = eA + 2
	if u(hY) < u(bL) {
		eA = hY
		goto f9
	}
	ap = hY
W:
	if l6&128 != 0 {
		goto ge
	}
	iy = ap
cO:
	bE = iy - l1
	goto G
eO:
	ow = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ow
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = ow
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aF
	*I(p.Add(a, v(u(c))+20)) = l4
	g7 = 0
	*I(p.Add(a, v(u(c))+16)) = g7
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = g7
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ow
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = gG
	*I(p.Add(a, v(u(c))+64)) = l4
	*I(p.Add(a, v(u(c))+60)) = g7
	*I(p.Add(a, v(u(c))+56)) = l0
	pu = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = pu
	pv = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(pv)
	bI = eu - l2&pv
	if u(l2) < 2 {
		bd = l1
		goto T
	}
	pw = c + 32
	CZ = *I(p.Add(a, v(u(l0))+28))
	if CZ != 0 {
		goto cP
	}
	C0 = *I(p.Add(a, v(u(l0))+84))
	if C0 != 1 {
		goto cP
	}
	C1 = *I(p.Add(a, v(u(l0))+32))
	if C1 == 0 {
		goto fE
	}
cP:
	ev = l1
gf:
	px = *I(p.Add(a, v(u(c))+60))
	if px == 0 {
		goto cQ
	}
	C2 = *I(p.Add(a, v(u(c))+16))
	py = C2 << 1
	C3 = *I(p.Add(a, v(u(c))+12))
	ew = C3
	g8 = px
gg:
	pz = i(*H(p.Add(a, base.MemoryEA(m, v(u(ew)), 0, 2))))
	if pz != 0 {
		goto gh
	}
	pA = ew + py
	g9 = g8 + -1
	if g9 != 0 {
		ew = pA
		g8 = g9
		goto gg
	}
	*I(p.Add(a, v(u(c))+60)) = g9
	*I(p.Add(a, v(u(c))+12)) = pA
cQ:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	C4 = *I(p.Add(a, v(u(c))+72))
	C5 = *I(p.Add(a, v(u(c))+20))
	C6 = *I(p.Add(a, v(u(c))+24))
	C7 = *I(p.Add(a, v(u(c))+68))
	pB = m.T0[C7].(func(*base.Module, i, i, i, i) i)(m, C4, c+80, C5, C6)
	a = m.M
	C8 = m.ExcPending
	if C8 != 0 {
		goto b
	}
	if 0 < pB {
		goto gi
	}
	C9 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = C9 + 1
	z = -1
as:
	if z < 1 {
		goto cR
	}
	DE = *I(p.Add(a, v(u(c))+56))
	hu = *I(p.Add(a, base.MemoryEA(m, v(u(DE)), 32, 4)))
	if hu == 0 {
		goto cR
	}
	DF = *I(p.Add(a, base.MemoryEA(m, v(u(hu)), 0, 4)))
	if DF == 0 {
		U = z
		goto cS
	}
	DG = *I(p.Add(a, v(u(c))+8))
	if DG != 0 {
		U = z
		goto cS
	}
	aH = c + 8
	DH = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 48, 4)))
	p4 = *I(p.Add(a, base.MemoryEA(m, v(u(DH)), 32, 4)))
	if p4 == 15995908 {
		aI = z
		goto P
	}
	if u(z) < 7239 {
		aI = z
		goto P
	}
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(p4)), 0, 4)))
	DI = i(*H(p.Add(a, base.MemoryEA(m, v(u(ez)), 84, 2))))
	if u(DI) < u(z) {
		aI = z
		goto P
	}
	p5 = *I(p.Add(a, v(u(ez))+80))
	if p5 < 1 {
		aI = z
		goto P
	}
	di = ez + 20
	p6 = p5
gj:
	p7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(di+-4)), 0, 2))))
	if u(z) < u(p7) {
		goto cT
	}
	DJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(di+-2)), 0, 2))))
	if u(DJ) < u(z) {
		goto cT
	}
	p8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 2))))
	if ez != 15995968 {
		goto cU
	}
	if p8&65535 != 0 {
		goto cU
	}
	DK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 68, 1))))
	p9 = (DK ^ -1) & 1
	*B(p.Add(a, v(u(aH))+68)) = b(p9)
	if p9 != 0 {
		aI = z
		goto P
	}
	DL = *I(p.Add(a, v(u(aH))+52))
	qa = 1
	*I(p.Add(a, v(u(aH))+52)) = DL + qa
	DM = *I(p.Add(a, v(u(aH))+4))
	DN = *I(p.Add(a, v(u(aH))+8))
	*I(p.Add(a, v(u(aH))+4)) = DM - DN<<(uint(qa)%32)
	aI = 64390
P:
	U = aI & 65535
cS:
	DO = *I(p.Add(a, base.MemoryEA(m, v(u(hu)), 8, 4)))
	if DO == 0 {
		aJ = U
		goto Y
	}
	DP = *I(p.Add(a, v(u(c))+56))
	DQ = *I(p.Add(a, base.MemoryEA(m, v(u(DP)), 32, 4)))
	DR = *I(p.Add(a, base.MemoryEA(m, v(u(DQ)), 8, 4)))
	if DR != 1 {
		aJ = U
		goto Y
	}
	if 31 < u(U) {
		aJ = U
		goto Y
	}
	DS = *I(p.Add(a, v(u(c))+8))
	if DS != 2 {
		aJ = U
		goto Y
	}
	if 29 < u(U&65535) {
		goto cV
	}
	if i(1)<<(uint(U)%32)&537288448 == 0 {
		goto cV
	}
	aJ = U | 256
Y:
	qc = 8
	DT = (aJ<<(uint(qc)%32) | i(u(aJ)>>(uint(qc)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(ev)), 0, 2))) = h(DT)
	hv = ev + 2
	if u(hv) < u(bI) {
		ev = hv
		goto gf
	}
	bd = hv
	goto T
gk:
	DD = i(*H(p.Add(a, base.MemoryEA(m, v(u(pL)), 0, 2))))
	z = DD
	goto as
gh:
	*I(p.Add(a, v(u(c))+60)) = g8 + -1
	*I(p.Add(a, v(u(c))+12)) = ew + py
	z = pz
	goto as
gl:
	*I(p.Add(a, v(u(c))+60)) = p2 + -1
	*I(p.Add(a, v(u(c))+12)) = ht + 2048
	z = p3
	goto as
gi:
	Da = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = Da + pB
	aG = *I(p.Add(a, v(u(c))+80))
	cq = *I(p.Add(a, v(u(c))+28))
	Db = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 24, 1))))
	if Db != 1 {
		A = aG
		pN = cq
		goto cW
	}
	pC = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 32, 4)))
	pD = i(*S(p.Add(a, base.MemoryEA(m, v(u(pC+aG&4095)), 0, 1))))
	if -1 < pD {
		goto v
	}
	df = *I(p.Add(a, v(u(c))+52))
	Dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(pC+df&4095)), 0, 1))))
	if Dc&64 == 0 {
		goto v
	}
	pE = *I(p.Add(a, v(u(cq))+28))
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(pE)), 0, 4)))
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(pE)), 4, 4)))
	if ha == hb {
		goto v
	}
	Dd = base.I32_div_s(hb-ha, i(84))
	hc = Dd
	hd = ha
gm:
	he = i(u(hc) >> 1)
	pF = 84
	pG = hd + he*pF
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(pG)), 0, 4)))
	De = base.B2i32(u(hf) < u(aG))
	if u(hf) < u(aG) {
		goto gn
	}
	cr = hd
gp:
	if u(hf) < u(aG) {
		goto gq
	}
	hg = he
gr:
	if hg != 0 {
		hc = hg
		hd = cr
		goto gm
	}
	if cr == hb {
		goto v
	}
	Df = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 4)))
	if Df != aG {
		goto v
	}
	hh = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 16, 4)))
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 20, 4)))
	if hh == hi {
		goto v
	}
	Dg = base.I32_div_s(hi-hh, i(84))
	hj = hh
	hk = Dg
gs:
	hl = i(u(hk) >> 1)
	pH = 84
	pI = hj + hl*pH
	hm = *I(p.Add(a, base.MemoryEA(m, v(u(pI)), 0, 4)))
	Dh = base.B2i32(u(hm) < u(df))
	if u(hm) < u(df) {
		goto gt
	}
	bJ = hj
gu:
	if u(hm) < u(df) {
		goto gv
	}
	hn = hl
gw:
	if hn != 0 {
		hj = bJ
		hk = hn
		goto gs
	}
	if bJ == hi {
		goto v
	}
	Di = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	if Di != df {
		goto v
	}
	pJ = *I(p.Add(a, v(u(c))+8))
	Dj = *I(p.Add(a, u(cq)))
	if Dj != 2 {
		goto gx
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	pK = bJ + pJ<<1 + 34
gy:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = pK
	Dk = i(*H(p.Add(a, base.MemoryEA(m, v(u(bJ+pJ<<1)), 28, 2))))
	z = Dk
	goto as
cW:
	Do = *I(p.Add(a, base.MemoryEA(m, v(u(pN)), 20, 4)))
	pO = *I(p.Add(a, base.MemoryEA(m, v(u(Do+i(u(A)>>6)&67108860)), 0, 4)))
	if pO != 0 {
		goto gz
	}
	if u(A+-55216) < 4294956112 {
		goto gA
	}
	pP = A + 21504
	pQ = pP & 65535
	pR = base.I32_div_u_s(pQ, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = pR | 4352
	hp = base.I32_rem_u_s(pQ, i(28))
	if hp != 0 {
		goto gB
	}
	pS = 0
gC:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = pS
	Dp = base.I32_div_u_s((pP-pR*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Dp + 4449
	pT = c + 8
	if hp != 0 {
		goto gD
	}
	ex = 2
gE:
	Dq = *I(p.Add(a, base.MemoryEA(m, v(u(pT)), 20, 4)))
	Dr = *I(p.Add(a, base.MemoryEA(m, v(u(Dq)), 20, 4)))
	hq = c + 84
	dg = c + 36
	pU = ex
gF:
	pV = *I(p.Add(a, base.MemoryEA(m, v(u(hq)), 0, 4)))
	pW = 6
	Ds = *I(p.Add(a, base.MemoryEA(m, v(u(Dr+i(u(pV)>>(uint(pW)%32))&67108860)), 0, 4)))
	hr = Ds + pV&255<<1
	Dt = i(*H(p.Add(a, base.MemoryEA(m, v(u(hr)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dg+-4)), 0, 2))) = h(Dt)
	Du = i(*H(p.Add(a, base.MemoryEA(m, v(u(hr)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dg+-2)), 0, 2))) = h(Du)
	Dv = i(*H(p.Add(a, base.MemoryEA(m, v(u(hr)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 2))) = h(Dv)
	pX = pU + -1
	if pX != 0 {
		hq = hq + 4
		dg = dg + pW
		pU = pX
		goto gF
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(pT)), 42, 2))) = h(ex)
	pZ = ex + -1
gG:
	*I(p.Add(a, v(u(c))+60)) = pZ
	*I(p.Add(a, v(u(c))+16)) = 3
	DA = *I(p.Add(a, v(u(c))+8))
	p0 = DA << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + p0
	DB = i(*H(p.Add(a, base.MemoryEA(m, v(u(pw+p0)), 0, 2))))
	z = DB
	goto as
v:
	if pD&1 == 0 {
		ho = aG
		pM = cq
		goto gH
	}
	pL = Fn65415(m, c+8, aG, c+84)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto b
	}
	if pL != 0 {
		goto gk
	}
	Dm = *I(p.Add(a, v(u(c))+28))
	Dn = *I(p.Add(a, v(u(c))+80))
	ho = Dn
	pM = Dm
gH:
	*I(p.Add(a, v(u(c))+52)) = ho
	A = ho
	pN = pM
	goto cW
gn:
	cr = pG + pF
	goto gp
gq:
	hg = hc + (he ^ -1)
	goto gr
gt:
	bJ = pI + pH
	goto gu
gv:
	hn = hk + (hl ^ -1)
	goto gw
gx:
	pK = bJ + 30
	goto gy
gz:
	*I(p.Add(a, v(u(c))+16)) = 768
	p1 = pO + A<<1&510
	p2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(p1)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = p2
	DC = *I(p.Add(a, v(u(c))+8))
	ht = p1 + DC<<9
	*I(p.Add(a, v(u(c))+12)) = ht + 512
	p3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ht)), 512, 2))))
	if p3 == 0 {
		goto cQ
	}
	goto gl
gA:
	if 6911 < u(A+-94208) {
		goto gI
	}
	Dw = A + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Dw)
	dh = 64256
be:
	Dy = *I(p.Add(a, v(u(c))+56))
	Dz = *I(p.Add(a, base.MemoryEA(m, v(u(Dy)), 32, 4)))
	if Dz != 15995908 {
		pY = dh
		goto gJ
	}
	ey = dh & 65535
	switch ey + -64384 {
	case 0:
		goto gK
	case 1, 2, 3:
		goto gL
	case 4:
		goto gM
	case 5:
		goto gN
	default:
	}
	switch ey + -64320 {
	case 0:
		goto gO
	case 1:
		goto gP
	default:
	}
	if ey == 64256 {
		bK = 63009
		goto Z
	}
gL:
	bK = ey + -1438
Z:
	pY = bK & 65535
gJ:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(pY)
	pZ = 1
	goto gG
gB:
	pS = hp + 4519
	goto gC
gD:
	ex = 3
	goto gE
gI:
	Dx = A | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Dx)
	hs = i(u(A) >> 15)
	if u(A+-178208) < 5762 {
		goto aI
	}
	if u(A+-177984) < 222 {
		goto aI
	}
	if u(A+-173824) < 4149 {
		goto aI
	}
	if u(A+-13312) < 6582 {
		goto aI
	}
	if 42710 < u(A+-131072) {
		goto gQ
	}
aI:
	dh = hs | 64384
	goto be
gQ:
	if u(A+-19968) < 20950 {
		goto gR
	}
	if 27 < u(A+-64014) {
		goto gS
	}
gR:
	dh = hs | 64320
	goto be
gS:
	dh = hs + 64448
	goto be
gN:
	bK = 48579
	goto Z
gM:
	bK = 48578
	goto Z
gK:
	bK = 48577
	goto Z
gP:
	bK = 48576
	goto Z
gO:
	bK = 48575
	goto Z
cV:
	aJ = U | 768
	goto Y
cR:
	if 0 <= z {
		aJ = z
		goto Y
	}
	bd = ev
	goto T
gT:
	aI = z
	goto P
cT:
	qb = p6 + -1
	if qb != 0 {
		di = di + 8
		p6 = qb
		goto gj
	}
	goto gT
cU:
	aI = z - p7 + p8
	goto P
f8:
	if 3 < l5 {
		goto gU
	}
	hZ = l4
gV:
	qZ = bL + -8
	EY = *I(p.Add(a, base.MemoryEA(m, v(u(qd)), 20, 4)))
	EZ = *I(p.Add(a, base.MemoryEA(m, v(u(EY)), 0, 4)))
	L = EZ + 512
	aP = l1
cX:
	q0 = *I(p.Add(a, v(u(c))+60))
	if q0 == 0 {
		goto gW
	}
	E0 = *I(p.Add(a, v(u(c))+16))
	q1 = E0 << 1
	E1 = *I(p.Add(a, v(u(c))+12))
	eG = E1
	h0 = q0
gX:
	h1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eG)), 0, 2))))
	if h1 != 0 {
		goto gY
	}
	q2 = eG + q1
	h2 = h0 + -1
	if h2 != 0 {
		eG = q2
		h0 = h2
		goto gX
	}
	*I(p.Add(a, v(u(c))+60)) = h2
	*I(p.Add(a, v(u(c))+12)) = q2
gW:
	q3 = *I(p.Add(a, v(u(c))+20))
	if u(hZ) <= u(q3) {
		P = aP
		goto aJ
	}
	if u(qZ) <= u(aP) {
		P = aP
		goto aJ
	}
	dm = q3
	aQ = aP
gZ:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 4)))
	if (ct+16843009)&-2139062144 != 0 {
		eK = dm
		cu = aQ
		goto bf
	}
	if (ct+-538976288)&-2139062144 != 0 {
		eK = dm
		cu = aQ
		goto bf
	}
	eH = 1
	q4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+i(u(ct)>>24)<<(uint(eH)%32))), 0, 2))))
	h3 = 255
	q5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+i(u(ct)>>16)&h3<<(uint(eH)%32))), 0, 2))))
	h4 = 8
	q6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+i(u(ct)>>(uint(h4)%32))&h3<<(uint(eH)%32))), 0, 2))))
	q7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+ct&h3<<(uint(eH)%32))), 0, 2))))
	E2 = (q7<<(uint(h4)%32) | i(u(q7)>>(uint(h4)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 2))) = h(E2)
	q8 = 8
	E3 = (q6<<(uint(q8)%32) | i(u(q6)>>(uint(q8)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aQ+2)), 0, 2))) = h(E3)
	q9 = 8
	E4 = (q5<<(uint(q9)%32) | i(u(q5)>>(uint(q9)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aQ+4)), 0, 2))) = h(E4)
	ra = 8
	E5 = (q4<<(uint(ra)%32) | i(u(q4)>>(uint(ra)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aQ+6)), 0, 2))) = h(E5)
	eI = aQ + 8
	eJ = dm + 4
	if u(hZ) <= u(eJ) {
		eK = eJ
		cu = eI
		goto bf
	}
	if u(eI) < u(qZ) {
		dm = eJ
		aQ = eI
		goto gZ
	}
	eK = eJ
	cu = eI
bf:
	*I(p.Add(a, v(u(c))+20)) = eK
	rb = *I(p.Add(a, v(u(c))+60))
	if rb == 0 {
		P = cu
		goto aJ
	}
	E6 = *I(p.Add(a, v(u(c))+16))
	rc = E6 << 1
	E7 = *I(p.Add(a, v(u(c))+12))
	eL = E7
	h5 = rb
g0:
	rd = i(*H(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 2))))
	if rd != 0 {
		goto g1
	}
	re = eL + rc
	h6 = h5 + -1
	if h6 != 0 {
		eL = re
		h5 = h6
		goto g0
	}
	*I(p.Add(a, v(u(c))+60)) = h6
	*I(p.Add(a, v(u(c))+12)) = re
	P = cu
aJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	E8 = *I(p.Add(a, v(u(c))+72))
	E9 = *I(p.Add(a, v(u(c))+20))
	Fa = *I(p.Add(a, v(u(c))+24))
	Fb = *I(p.Add(a, v(u(c))+68))
	rf = m.T0[Fb].(func(*base.Module, i, i, i, i) i)(m, E8, c+80, E9, Fa)
	a = m.M
	Fc = m.ExcPending
	if Fc != 0 {
		goto b
	}
	if 0 < rf {
		goto g2
	}
	Fd = *I(p.Add(a, v(u(c))+8))
	h7 = Fd + 1
	*I(p.Add(a, v(u(c))+8)) = h7
	if 3 < u(h7) {
		ap = P
		goto W
	}
	if h7 != 3 {
		goto cY
	}
	Fe = *I(p.Add(a, v(u(c))+56))
	Ff = *I(p.Add(a, base.MemoryEA(m, v(u(Fe)), 32, 4)))
	if Ff != 15995884 {
		goto cY
	}
	Fg = i(*B(p.Add(a, v(u(c))+77)))
	if Fg&1 == 0 {
		ap = P
		goto W
	}
cY:
	Fh = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = Fh
	af = 0
	ag = L + 512
	W = P
k:
	rM = 65535
	rN = af & rM
	rO = 8
	FS = (rN<<(uint(rO)%32) | i(u(rN)>>(uint(rO)%32))) & rM
	*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))) = h(FS)
	ix = W + 2
	if u(ix) < u(bL) {
		L = ag
		aP = ix
		goto cX
	}
	ap = ix
	goto W
gb:
	*I(p.Add(a, v(u(c))+60)) = hx + -1
	*I(p.Add(a, v(u(c))+12)) = eB + qh
	f = qi
	goto c
g3:
	*I(p.Add(a, v(u(c))+60)) = qO
	EH = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = hW + EH<<1
	f = qP
	goto c
gc:
	D9 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = D9 + qk
	aK = *I(p.Add(a, v(u(c))+80))
	eC = *I(p.Add(a, v(u(c))+28))
	Ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(eC)), 24, 1))))
	if Ea != 1 {
		k = aK
		goto cZ
	}
	qm = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 32, 4)))
	qn = i(*S(p.Add(a, base.MemoryEA(m, v(u(qm+aK&4095)), 0, 1))))
	if -1 < qn {
		goto w
	}
	aL = *I(p.Add(a, v(u(c))+52))
	Eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(qm+aL&4095)), 0, 1))))
	if Eb&64 == 0 {
		goto w
	}
	qo = *I(p.Add(a, v(u(eC))+28))
	hA = *I(p.Add(a, base.MemoryEA(m, v(u(qo)), 0, 4)))
	hB = *I(p.Add(a, base.MemoryEA(m, v(u(qo)), 4, 4)))
	if hA == hB {
		goto w
	}
	Ec = base.I32_div_s(hB-hA, i(84))
	hC = Ec
	hD = hA
g4:
	hE = i(u(hC) >> 1)
	qp = 84
	qq = hD + hE*qp
	hF = *I(p.Add(a, base.MemoryEA(m, v(u(qq)), 0, 4)))
	Ed = base.B2i32(u(hF) < u(aK))
	if u(hF) < u(aK) {
		goto g5
	}
	cs = hD
g6:
	if u(hF) < u(aK) {
		goto g7
	}
	hG = hE
g8:
	if hG != 0 {
		hC = hG
		hD = cs
		goto g4
	}
	if cs == hB {
		goto w
	}
	Ee = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 4)))
	if Ee != aK {
		goto w
	}
	hH = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 16, 4)))
	hI = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 20, 4)))
	if hH == hI {
		goto w
	}
	Ef = base.I32_div_s(hI-hH, i(84))
	hJ = hH
	hK = Ef
g9:
	hL = i(u(hK) >> 1)
	qr = 84
	qs = hJ + hL*qr
	hM = *I(p.Add(a, base.MemoryEA(m, v(u(qs)), 0, 4)))
	Eg = base.B2i32(u(hM) < u(aL))
	if u(hM) < u(aL) {
		goto ha
	}
	bM = hJ
hb:
	if u(hM) < u(aL) {
		goto hc
	}
	hN = hL
hd:
	if hN != 0 {
		hJ = bM
		hK = hN
		goto g9
	}
	if bM == hI {
		goto w
	}
	Eh = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	if Eh != aL {
		goto w
	}
	hO = *I(p.Add(a, v(u(c))+8))
	Ei = *I(p.Add(a, u(eC)))
	if Ei != 2 {
		goto he
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	qt = bM + hO<<1 + 34
hf:
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = qt
	Ej = *I(p.Add(a, v(u(c))+56))
	Ek = *I(p.Add(a, base.MemoryEA(m, v(u(Ej)), 32, 4)))
	if Ek != 15995884 {
		goto bg
	}
	if hO != 3 {
		goto bg
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	qu = 8
	if u(aL+-12449) < 90 {
		hP = qu
		goto c0
	}
	if u(aL+-65382) < 56 {
		hP = qu
		goto c0
	}
	if 85 < u(aL+-12353) {
		goto bg
	}
	hP = 2
c0:
	*I(p.Add(a, v(u(c))+52)) = 0
	f = hP
	goto c
c1:
	qP = i(*H(p.Add(a, base.MemoryEA(m, v(u(hW)), 0, 2))))
	if qP == 0 {
		goto cH
	}
	goto g3
hg:
	EG = i(*H(p.Add(a, base.MemoryEA(m, v(u(qv)), 0, 2))))
	f = EG
	goto c
bg:
	*I(p.Add(a, v(u(c))+52)) = 0
	EF = i(*H(p.Add(a, base.MemoryEA(m, v(u(bM+hO<<1+28)), 0, 2))))
	f = EF
	goto c
cZ:
	En = *I(p.Add(a, v(u(c))+56))
	qw = *I(p.Add(a, base.MemoryEA(m, v(u(En)), 32, 4)))
	if qw != 15995884 {
		goto aK
	}
	Eo = *I(p.Add(a, v(u(c))+8))
	switch Eo {
	case 0:
		goto hh
	default:
	case 3:
		goto hi
	}
aK:
	Er = *I(p.Add(a, v(u(c))+28))
	Es = *I(p.Add(a, base.MemoryEA(m, v(u(Er)), 20, 4)))
	qx = *I(p.Add(a, base.MemoryEA(m, v(u(Es+i(u(k)>>6)&67108860)), 0, 4)))
	if qx != 0 {
		goto hj
	}
	if u(k+-55216) < 4294956112 {
		goto hk
	}
	qy = k + 21504
	qz = qy & 65535
	qA = base.I32_div_u_s(qz, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = qA | 4352
	hR = base.I32_rem_u_s(qz, i(28))
	if hR != 0 {
		goto hl
	}
	qB = 0
hm:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = qB
	Et = base.I32_div_u_s((qy-qA*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Et + 4449
	qC = c + 8
	if hR != 0 {
		goto hn
	}
	eD = 2
ho:
	Eu = *I(p.Add(a, base.MemoryEA(m, v(u(qC)), 20, 4)))
	Ev = *I(p.Add(a, base.MemoryEA(m, v(u(Eu)), 20, 4)))
	hS = c + 84
	dj = c + 36
	qD = eD
hp:
	qE = *I(p.Add(a, base.MemoryEA(m, v(u(hS)), 0, 4)))
	qF = 6
	Ew = *I(p.Add(a, base.MemoryEA(m, v(u(Ev+i(u(qE)>>(uint(qF)%32))&67108860)), 0, 4)))
	hT = Ew + qE&255<<1
	Ex = i(*H(p.Add(a, base.MemoryEA(m, v(u(hT)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dj+-4)), 0, 2))) = h(Ex)
	Ey = i(*H(p.Add(a, base.MemoryEA(m, v(u(hT)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dj+-2)), 0, 2))) = h(Ey)
	Ez = i(*H(p.Add(a, base.MemoryEA(m, v(u(hT)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 2))) = h(Ez)
	qG = qD + -1
	if qG != 0 {
		hS = hS + 4
		dj = dj + qF
		qD = qG
		goto hp
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(qC)), 42, 2))) = h(eD)
	qJ = eD + -1
hq:
	*I(p.Add(a, v(u(c))+60)) = qJ
	*I(p.Add(a, v(u(c))+16)) = 3
	EC = *I(p.Add(a, v(u(c))+8))
	qK = EC << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + qK
	ED = i(*H(p.Add(a, base.MemoryEA(m, v(u(qf+qK)), 0, 2))))
	f = ED
	goto c
w:
	if qn&1 == 0 {
		hQ = aK
		goto hr
	}
	qv = Fn65415(m, c+8, aK, c+84)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto b
	}
	if qv != 0 {
		goto hg
	}
	Em = *I(p.Add(a, v(u(c))+80))
	hQ = Em
hr:
	*I(p.Add(a, v(u(c))+52)) = hQ
	k = hQ
	goto cZ
g5:
	cs = qq + qp
	goto g6
g7:
	hG = hC + (hE ^ -1)
	goto g8
ha:
	bM = qs + qr
	goto hb
hc:
	hN = hK + (hL ^ -1)
	goto hd
he:
	qt = bM + 30
	goto hf
hj:
	*I(p.Add(a, v(u(c))+16)) = 768
	qL = qx + k<<1&510
	qM = i(*H(p.Add(a, base.MemoryEA(m, v(u(qL)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = qM
	EE = *I(p.Add(a, v(u(c))+8))
	qN = qL + EE<<9 + 512
	*I(p.Add(a, v(u(c))+12)) = qN
	hW = qN
	qO = qM + -1
	goto c1
hk:
	if 6911 < u(k+-94208) {
		goto hs
	}
	EA = k + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(EA)
	dk = 64256
bh:
	if qw != 15995908 {
		qI = dk
		goto ht
	}
	eE = dk & 65535
	switch eE + -64384 {
	case 0:
		goto hu
	case 1, 2, 3:
		goto hv
	case 4:
		goto hw
	case 5:
		goto hx
	default:
	}
	switch eE + -64320 {
	case 0:
		goto hy
	case 1:
		goto hz
	default:
	}
	if eE == 64256 {
		bN = 63009
		goto aa
	}
hv:
	bN = eE + -1438
aa:
	qI = bN & 65535
ht:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(qI)
	qJ = 1
	goto hq
hi:
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	hU = 8
	if u(k+-12449) < 90 {
		f = hU
		goto c
	}
	if u(k+-65382) < 56 {
		f = hU
		goto c
	}
	if u(k+-12540) < 3 {
		f = hU
		goto c
	}
	qH = 2
	if u(k+-12353) < 86 {
		f = qH
		goto c
	}
	if u(k+-12445) < 2 {
		f = qH
		goto c
	}
	hW = 14050636
	qO = -1
	goto c1
hh:
	Ep = i(*B(p.Add(a, v(u(c))+77)))
	if Ep != 0 {
		goto aK
	}
	if u(k+-12449) < 90 {
		goto at
	}
	if u(k+-65382) < 56 {
		goto at
	}
	if u(k+-12541) < 2 {
		goto at
	}
	if u(k+-12353) < 86 {
		goto at
	}
	if k == 12540 {
		goto at
	}
	if 1 < u(k+-12445) {
		goto aK
	}
at:
	Eq = 1
	*B(p.Add(a, v(u(c))+77)) = b(Eq)
	goto aK
hl:
	qB = hR + 4519
	goto hm
hn:
	eD = 3
	goto ho
hs:
	EB = k | 32768
	*H(p.Add(a, v(u(c))+38)) = h(EB)
	hV = i(u(k) >> 15)
	if u(k+-178208) < 5762 {
		goto aL
	}
	if u(k+-177984) < 222 {
		goto aL
	}
	if u(k+-173824) < 4149 {
		goto aL
	}
	if u(k+-13312) < 6582 {
		goto aL
	}
	if 42710 < u(k+-131072) {
		goto hA
	}
aL:
	dk = hV | 64384
	goto bh
hA:
	if u(k+-19968) < 20950 {
		goto hB
	}
	if 27 < u(k+-64014) {
		goto hC
	}
hB:
	dk = hV | 64320
	goto bh
hC:
	dk = hV + 64448
	goto bh
hx:
	bN = 48579
	goto aa
hw:
	bN = 48578
	goto aa
hu:
	bN = 48577
	goto aa
hz:
	bN = 48576
	goto aa
hy:
	bN = 48575
	goto aa
cN:
	aO = V | 768
	goto X
cJ:
	if 0 <= f {
		aO = f
		goto X
	}
	ap = eA
	goto W
hD:
	aN = f
	goto O
cL:
	qX = qS + -1
	if qX != 0 {
		dl = dl + 8
		qS = qX
		goto gd
	}
	goto hD
cM:
	aN = f - qT + qU
	goto O
gU:
	hZ = aF + -3
	goto gV
bi:
	if eP&65535 != 0 {
		goto hE
	}
	rL = 512
hF:
	af = eP
	ag = L + rL
	W = P
	goto k
hG:
	FR = i(*H(p.Add(a, base.MemoryEA(m, v(u(rp)), 0, 2))))
	eP = FR
	goto bi
gY:
	*I(p.Add(a, v(u(c))+60)) = h0 + -1
	*I(p.Add(a, v(u(c))+12)) = eG + q1
	rK = 8
	FQ = (h1<<(uint(rK)%32) | i(u(h1)>>(uint(rK)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 2))) = h(FQ)
	iw = aP + 2
	if u(iw) < u(bL) {
		aP = iw
		goto cX
	}
	ap = iw
	goto W
g1:
	*I(p.Add(a, v(u(c))+60)) = h5 + -1
	*I(p.Add(a, v(u(c))+12)) = eL + rc
	af = rd
	ag = L
	W = cu
	goto k
bj:
	*I(p.Add(a, v(u(c))+52)) = 0
	FP = i(*H(p.Add(a, base.MemoryEA(m, v(u(bO+in<<1+28)), 0, 2))))
	eP = FP
	goto bi
hH:
	*I(p.Add(a, v(u(c))+60)) = rI
	FO = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = iv + FO<<1
	af = rJ
	ag = L
	W = P
	goto k
g2:
	Fi = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = Fi + rf
	aR = *I(p.Add(a, v(u(c))+80))
	eM = *I(p.Add(a, v(u(c))+28))
	Fj = i(*B(p.Add(a, base.MemoryEA(m, v(u(eM)), 24, 1))))
	if Fj != 1 {
		l = aR
		goto c2
	}
	rg = *I(p.Add(a, base.MemoryEA(m, v(u(eM)), 32, 4)))
	rh = i(*S(p.Add(a, base.MemoryEA(m, v(u(rg+aR&4095)), 0, 1))))
	if -1 < rh {
		goto x
	}
	aS = *I(p.Add(a, v(u(c))+52))
	Fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(rg+aS&4095)), 0, 1))))
	if Fk&64 == 0 {
		goto x
	}
	ri = *I(p.Add(a, v(u(eM))+28))
	h8 = *I(p.Add(a, base.MemoryEA(m, v(u(ri)), 0, 4)))
	h9 = *I(p.Add(a, base.MemoryEA(m, v(u(ri)), 4, 4)))
	if h8 == h9 {
		goto x
	}
	Fl = base.I32_div_s(h9-h8, i(84))
	ia = Fl
	ib = h8
hI:
	ic = i(u(ia) >> 1)
	rj = 84
	rk = ib + ic*rj
	id = *I(p.Add(a, base.MemoryEA(m, v(u(rk)), 0, 4)))
	Fm = base.B2i32(u(id) < u(aR))
	if u(id) < u(aR) {
		goto hJ
	}
	cv = ib
hK:
	if u(id) < u(aR) {
		goto hL
	}
	ie = ic
hM:
	if ie != 0 {
		ia = ie
		ib = cv
		goto hI
	}
	if cv == h9 {
		goto x
	}
	Fn = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	if Fn != aR {
		goto x
	}
	ig = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 16, 4)))
	ih = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 20, 4)))
	if ig == ih {
		goto x
	}
	Fo = base.I32_div_s(ih-ig, i(84))
	ii = ig
	ij = Fo
hN:
	ik = i(u(ij) >> 1)
	rl = 84
	rm = ii + ik*rl
	il = *I(p.Add(a, base.MemoryEA(m, v(u(rm)), 0, 4)))
	Fp = base.B2i32(u(il) < u(aS))
	if u(il) < u(aS) {
		goto hO
	}
	bO = ii
hP:
	if u(il) < u(aS) {
		goto hQ
	}
	im = ik
hR:
	if im != 0 {
		ii = bO
		ij = im
		goto hN
	}
	if bO == ih {
		goto x
	}
	Fq = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	if Fq != aS {
		goto x
	}
	in = *I(p.Add(a, v(u(c))+8))
	Fr = *I(p.Add(a, u(eM)))
	if Fr != 2 {
		goto hS
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	rn = bO + in<<1 + 34
hT:
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = rn
	Fs = *I(p.Add(a, v(u(c))+56))
	Ft = *I(p.Add(a, base.MemoryEA(m, v(u(Fs)), 32, 4)))
	if Ft != 15995884 {
		goto bj
	}
	if in != 3 {
		goto bj
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	ro = 8
	if u(aS+-12449) < 90 {
		io = ro
		goto c3
	}
	if u(aS+-65382) < 56 {
		io = ro
		goto c3
	}
	if 85 < u(aS+-12353) {
		goto bj
	}
	io = 2
c3:
	*I(p.Add(a, v(u(c))+52)) = 0
	af = io
	ag = L
	W = P
	goto k
c2:
	Fw = *I(p.Add(a, v(u(c))+56))
	rq = *I(p.Add(a, base.MemoryEA(m, v(u(Fw)), 32, 4)))
	if rq != 15995884 {
		goto aM
	}
	Fx = *I(p.Add(a, v(u(c))+8))
	switch Fx {
	case 0:
		goto hU
	default:
	case 3:
		goto hV
	}
aM:
	FA = *I(p.Add(a, v(u(c))+28))
	FB = *I(p.Add(a, base.MemoryEA(m, v(u(FA)), 20, 4)))
	rr = *I(p.Add(a, base.MemoryEA(m, v(u(FB+i(u(l)>>6)&67108860)), 0, 4)))
	if rr != 0 {
		goto hW
	}
	if u(l+-55216) < 4294956112 {
		goto hX
	}
	rs = l + 21504
	rt = rs & 65535
	ru = base.I32_div_u_s(rt, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = ru | 4352
	iq = base.I32_rem_u_s(rt, i(28))
	if iq != 0 {
		goto hY
	}
	rv = 0
hZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = rv
	FC = base.I32_div_u_s((rs-ru*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = FC + 4449
	rw = c + 8
	if iq != 0 {
		goto h0
	}
	eN = 2
h1:
	FD = *I(p.Add(a, base.MemoryEA(m, v(u(rw)), 20, 4)))
	FE = *I(p.Add(a, base.MemoryEA(m, v(u(FD)), 20, 4)))
	ir = c + 84
	dn = c + 36
	rx = eN
h2:
	ry = *I(p.Add(a, base.MemoryEA(m, v(u(ir)), 0, 4)))
	rz = 6
	FF = *I(p.Add(a, base.MemoryEA(m, v(u(FE+i(u(ry)>>(uint(rz)%32))&67108860)), 0, 4)))
	is = FF + ry&255<<1
	FG = i(*H(p.Add(a, base.MemoryEA(m, v(u(is)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dn+-4)), 0, 2))) = h(FG)
	FH = i(*H(p.Add(a, base.MemoryEA(m, v(u(is)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dn+-2)), 0, 2))) = h(FH)
	FI = i(*H(p.Add(a, base.MemoryEA(m, v(u(is)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 2))) = h(FI)
	rA = rx + -1
	if rA != 0 {
		ir = ir + 4
		dn = dn + rz
		rx = rA
		goto h2
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(rw)), 42, 2))) = h(eN)
	rD = eN + -1
h3:
	*I(p.Add(a, v(u(c))+60)) = rD
	*I(p.Add(a, v(u(c))+16)) = 3
	FL = *I(p.Add(a, v(u(c))+8))
	rE = FL << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + rE
	FM = i(*H(p.Add(a, base.MemoryEA(m, v(u(qf+rE)), 0, 2))))
	eP = FM
	goto bi
x:
	if rh&1 == 0 {
		ip = aR
		goto h4
	}
	rp = Fn65415(m, c+8, aR, c+84)
	a = m.M
	Fu = m.ExcPending
	if Fu != 0 {
		goto b
	}
	if rp != 0 {
		goto hG
	}
	Fv = *I(p.Add(a, v(u(c))+80))
	ip = Fv
h4:
	*I(p.Add(a, v(u(c))+52)) = ip
	l = ip
	goto c2
hJ:
	cv = rk + rj
	goto hK
hL:
	ie = ia + (ic ^ -1)
	goto hM
hO:
	bO = rm + rl
	goto hP
hQ:
	im = ij + (ik ^ -1)
	goto hR
hS:
	rn = bO + 30
	goto hT
c4:
	rJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(iv)), 0, 2))))
	if rJ == 0 {
		goto aJ
	}
	goto hH
hW:
	*I(p.Add(a, v(u(c))+16)) = 768
	rF = rr + l<<1&510
	rG = i(*H(p.Add(a, base.MemoryEA(m, v(u(rF)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = rG
	FN = *I(p.Add(a, v(u(c))+8))
	rH = rF + FN<<9 + 512
	*I(p.Add(a, v(u(c))+12)) = rH
	iv = rH
	rI = rG + -1
	goto c4
hX:
	if 6911 < u(l+-94208) {
		goto h5
	}
	FJ = l + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(FJ)
	do = 64256
bk:
	if rq != 15995908 {
		rC = do
		goto h6
	}
	eO = do & 65535
	switch eO + -64384 {
	case 0:
		goto h7
	case 1, 2, 3:
		goto h8
	case 4:
		goto h9
	case 5:
		goto ia
	default:
	}
	switch eO + -64320 {
	case 0:
		goto ib
	case 1:
		goto ic
	default:
	}
	if eO == 64256 {
		bP = 63009
		goto ab
	}
h8:
	bP = eO + -1438
ab:
	rC = bP & 65535
h6:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(rC)
	rD = 1
	goto h3
hV:
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	it = 8
	if u(l+-12449) < 90 {
		af = it
		ag = L
		W = P
		goto k
	}
	if u(l+-65382) < 56 {
		af = it
		ag = L
		W = P
		goto k
	}
	if u(l+-12540) < 3 {
		af = it
		ag = L
		W = P
		goto k
	}
	rB = 2
	if u(l+-12353) < 86 {
		af = rB
		ag = L
		W = P
		goto k
	}
	if u(l+-12445) < 2 {
		af = rB
		ag = L
		W = P
		goto k
	}
	iv = 14050636
	rI = -1
	goto c4
hU:
	Fy = i(*B(p.Add(a, v(u(c))+77)))
	if Fy != 0 {
		goto aM
	}
	if u(l+-12449) < 90 {
		goto au
	}
	if u(l+-65382) < 56 {
		goto au
	}
	if u(l+-12541) < 2 {
		goto au
	}
	if u(l+-12353) < 86 {
		goto au
	}
	if l == 12540 {
		goto au
	}
	if 1 < u(l+-12445) {
		goto aM
	}
au:
	Fz = 1
	*B(p.Add(a, v(u(c))+77)) = b(Fz)
	goto aM
hY:
	rv = iq + 4519
	goto hZ
h0:
	eN = 3
	goto h1
h5:
	FK = l | 32768
	*H(p.Add(a, v(u(c))+38)) = h(FK)
	iu = i(u(l) >> 15)
	if u(l+-178208) < 5762 {
		goto aN
	}
	if u(l+-177984) < 222 {
		goto aN
	}
	if u(l+-173824) < 4149 {
		goto aN
	}
	if u(l+-13312) < 6582 {
		goto aN
	}
	if 42710 < u(l+-131072) {
		goto id
	}
aN:
	do = iu | 64384
	goto bk
id:
	if u(l+-19968) < 20950 {
		goto ie
	}
	if 27 < u(l+-64014) {
		goto ig
	}
ie:
	do = iu | 64320
	goto bk
ig:
	do = iu + 64448
	goto bk
ia:
	bP = 48579
	goto ab
h9:
	bP = 48578
	goto ab
h7:
	bP = 48577
	goto ab
ic:
	bP = 48576
	goto ab
ib:
	bP = 48575
	goto ab
hE:
	rL = 0
	goto hF
ge:
	rP = bL - ap
	if rP == 0 {
		iy = bL
		goto cO
	}
	base.MemoryFill(m, ap, i(0), rP)
	iy = bL
	goto cO
eR:
	if 3 < l5 {
		goto ih
	}
	iY = l4
ii:
	sA = bQ + -8
	GP = *I(p.Add(a, base.MemoryEA(m, v(u(rQ)), 20, 4)))
	GQ = *I(p.Add(a, base.MemoryEA(m, v(u(GP)), 0, 4)))
	aq = GQ + 512
	aX = l1
c5:
	sB = *I(p.Add(a, v(u(c))+60))
	if sB == 0 {
		goto ij
	}
	GR = *I(p.Add(a, v(u(c))+16))
	sC = GR << 1
	GS = *I(p.Add(a, v(u(c))+12))
	eV = GS
	iZ = sB
ik:
	i0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eV)), 0, 2))))
	if i0 != 0 {
		goto il
	}
	sD = eV + sC
	i1 = iZ + -1
	if i1 != 0 {
		eV = sD
		iZ = i1
		goto ik
	}
	*I(p.Add(a, v(u(c))+60)) = i1
	*I(p.Add(a, v(u(c))+12)) = sD
ij:
	sE = *I(p.Add(a, v(u(c))+20))
	if u(iY) <= u(sE) {
		bT = aX
		goto aO
	}
	if u(sA) <= u(aX) {
		bT = aX
		goto aO
	}
	dt = sE
	aY = aX
im:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 0, 4)))
	if (cy+16843009)&-2139062144 != 0 {
		eZ = dt
		cz = aY
		goto bl
	}
	if (cy+-538976288)&-2139062144 != 0 {
		eZ = dt
		cz = aY
		goto bl
	}
	eW = 1
	sF = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq+i(u(cy)>>24)<<(uint(eW)%32))), 0, 2))))
	i2 = 255
	sG = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq+i(u(cy)>>16)&i2<<(uint(eW)%32))), 0, 2))))
	i3 = 8
	sH = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq+i(u(cy)>>(uint(i3)%32))&i2<<(uint(eW)%32))), 0, 2))))
	sI = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq+cy&i2<<(uint(eW)%32))), 0, 2))))
	GT = (sI<<(uint(i3)%32) | i(u(sI)>>(uint(i3)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))) = h(GT)
	sJ = 8
	GU = (sH<<(uint(sJ)%32) | i(u(sH)>>(uint(sJ)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aY+2)), 0, 2))) = h(GU)
	sK = 8
	GV = (sG<<(uint(sK)%32) | i(u(sG)>>(uint(sK)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aY+4)), 0, 2))) = h(GV)
	sL = 8
	GW = (sF<<(uint(sL)%32) | i(u(sF)>>(uint(sL)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aY+6)), 0, 2))) = h(GW)
	eX = aY + 8
	eY = dt + 4
	if u(iY) <= u(eY) {
		eZ = eY
		cz = eX
		goto bl
	}
	if u(eX) < u(sA) {
		dt = eY
		aY = eX
		goto im
	}
	eZ = eY
	cz = eX
bl:
	*I(p.Add(a, v(u(c))+20)) = eZ
	sM = *I(p.Add(a, v(u(c))+60))
	if sM == 0 {
		bT = cz
		goto aO
	}
	GX = *I(p.Add(a, v(u(c))+16))
	sN = GX << 1
	GY = *I(p.Add(a, v(u(c))+12))
	e0 = GY
	i4 = sM
in:
	sO = i(*H(p.Add(a, base.MemoryEA(m, v(u(e0)), 0, 2))))
	if sO != 0 {
		goto io
	}
	sP = e0 + sN
	i5 = i4 + -1
	if i5 != 0 {
		e0 = sP
		i4 = i5
		goto in
	}
	*I(p.Add(a, v(u(c))+60)) = i5
	*I(p.Add(a, v(u(c))+12)) = sP
	bT = cz
aO:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	GZ = *I(p.Add(a, v(u(c))+72))
	G1 = *I(p.Add(a, v(u(c))+20))
	G2 = *I(p.Add(a, v(u(c))+24))
	G3 = *I(p.Add(a, v(u(c))+68))
	sQ = m.T0[G3].(func(*base.Module, i, i, i, i) i)(m, GZ, c+80, G1, G2)
	a = m.M
	G4 = m.ExcPending
	if G4 != 0 {
		goto b
	}
	if 0 < sQ {
		goto ip
	}
	G5 = *I(p.Add(a, v(u(c))+8))
	sR = G5 + 1
	*I(p.Add(a, v(u(c))+8)) = sR
	if 2 < u(sR) {
		a0 = bT
		goto aq
	}
	G6 = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = G6
	e4 = 0
	e5 = aq + 512
	dx = bT
bm:
	tl = 65535
	tm = e4 & tl
	tn = 8
	HB = (tm<<(uint(tn)%32) | i(u(tm)>>(uint(tn)%32))) & tl
	*H(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 2))) = h(HB)
	jq = dx + 2
	if u(jq) < u(bQ) {
		aq = e5
		aX = jq
		goto c5
	}
	a0 = jq
	goto aq
iq:
	Gy = i(*H(p.Add(a, base.MemoryEA(m, v(u(r8)), 0, 2))))
	x = Gy
	goto Q
eU:
	*I(p.Add(a, v(u(c))+60)) = iA + -1
	*I(p.Add(a, v(u(c))+12)) = eR + rU
	x = rV
	goto Q
ir:
	*I(p.Add(a, v(u(c))+60)) = sp + -1
	*I(p.Add(a, v(u(c))+12)) = iV + 2048
	x = sq
	goto Q
eV:
	F5 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = F5 + rX
	aT = *I(p.Add(a, v(u(c))+80))
	cw = *I(p.Add(a, v(u(c))+28))
	F6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cw)), 24, 1))))
	if F6 != 1 {
		C = aT
		sa = cw
		goto c6
	}
	rZ = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 32, 4)))
	r0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(rZ+aT&4095)), 0, 1))))
	if -1 < r0 {
		goto y
	}
	dp = *I(p.Add(a, v(u(c))+52))
	F7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(rZ+dp&4095)), 0, 1))))
	if F7&64 == 0 {
		goto y
	}
	r1 = *I(p.Add(a, v(u(cw))+28))
	iC = *I(p.Add(a, base.MemoryEA(m, v(u(r1)), 0, 4)))
	iD = *I(p.Add(a, base.MemoryEA(m, v(u(r1)), 4, 4)))
	if iC == iD {
		goto y
	}
	F8 = base.I32_div_s(iD-iC, i(84))
	iE = F8
	iF = iC
is:
	iG = i(u(iE) >> 1)
	r2 = 84
	r3 = iF + iG*r2
	iH = *I(p.Add(a, base.MemoryEA(m, v(u(r3)), 0, 4)))
	F9 = base.B2i32(u(iH) < u(aT))
	if u(iH) < u(aT) {
		goto it
	}
	cx = iF
iu:
	if u(iH) < u(aT) {
		goto iv
	}
	iI = iG
iw:
	if iI != 0 {
		iE = iI
		iF = cx
		goto is
	}
	if cx == iD {
		goto y
	}
	Ga = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	if Ga != aT {
		goto y
	}
	iJ = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 16, 4)))
	iK = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 20, 4)))
	if iJ == iK {
		goto y
	}
	Gb = base.I32_div_s(iK-iJ, i(84))
	iL = iJ
	iM = Gb
ix:
	iN = i(u(iM) >> 1)
	r4 = 84
	r5 = iL + iN*r4
	iO = *I(p.Add(a, base.MemoryEA(m, v(u(r5)), 0, 4)))
	Gc = base.B2i32(u(iO) < u(dp))
	if u(iO) < u(dp) {
		goto iy
	}
	bR = iL
iz:
	if u(iO) < u(dp) {
		goto iA
	}
	iP = iN
iB:
	if iP != 0 {
		iL = bR
		iM = iP
		goto ix
	}
	if bR == iK {
		goto y
	}
	Gd = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	if Gd != dp {
		goto y
	}
	r6 = *I(p.Add(a, v(u(c))+8))
	Ge = *I(p.Add(a, u(cw)))
	if Ge != 2 {
		goto iC
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	r7 = bR + r6<<1 + 34
iD:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = r7
	Gf = i(*H(p.Add(a, base.MemoryEA(m, v(u(bR+r6<<1)), 28, 2))))
	x = Gf
	goto Q
c6:
	Gj = *I(p.Add(a, base.MemoryEA(m, v(u(sa)), 20, 4)))
	sb = *I(p.Add(a, base.MemoryEA(m, v(u(Gj+i(u(C)>>6)&67108860)), 0, 4)))
	if sb != 0 {
		goto iE
	}
	if u(C+-55216) < 4294956112 {
		goto iF
	}
	sc = C + 21504
	sd = sc & 65535
	se = base.I32_div_u_s(sd, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = se | 4352
	iR = base.I32_rem_u_s(sd, i(28))
	if iR != 0 {
		goto iG
	}
	sf = 0
iH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = sf
	Gk = base.I32_div_u_s((sc-se*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Gk + 4449
	sg = c + 8
	if iR != 0 {
		goto iI
	}
	eS = 2
iJ:
	Gl = *I(p.Add(a, base.MemoryEA(m, v(u(sg)), 20, 4)))
	Gm = *I(p.Add(a, base.MemoryEA(m, v(u(Gl)), 20, 4)))
	iS = c + 84
	dq = c + 36
	sh = eS
iK:
	si = *I(p.Add(a, base.MemoryEA(m, v(u(iS)), 0, 4)))
	sj = 6
	Gn = *I(p.Add(a, base.MemoryEA(m, v(u(Gm+i(u(si)>>(uint(sj)%32))&67108860)), 0, 4)))
	iT = Gn + si&255<<1
	Go = i(*H(p.Add(a, base.MemoryEA(m, v(u(iT)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dq+-4)), 0, 2))) = h(Go)
	Gp = i(*H(p.Add(a, base.MemoryEA(m, v(u(iT)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dq+-2)), 0, 2))) = h(Gp)
	Gq = i(*H(p.Add(a, base.MemoryEA(m, v(u(iT)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 2))) = h(Gq)
	sk = sh + -1
	if sk != 0 {
		iS = iS + 4
		dq = dq + sj
		sh = sk
		goto iK
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(sg)), 42, 2))) = h(eS)
	sm = eS + -1
iL:
	*I(p.Add(a, v(u(c))+60)) = sm
	*I(p.Add(a, v(u(c))+16)) = 3
	Gv = *I(p.Add(a, v(u(c))+8))
	sn = Gv << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + sn
	Gw = i(*H(p.Add(a, base.MemoryEA(m, v(u(rS+sn)), 0, 2))))
	x = Gw
	goto Q
y:
	if r0&1 == 0 {
		iQ = aT
		r9 = cw
		goto iM
	}
	r8 = Fn65415(m, c+8, aT, c+84)
	a = m.M
	Gg = m.ExcPending
	if Gg != 0 {
		goto b
	}
	if r8 != 0 {
		goto iq
	}
	Gh = *I(p.Add(a, v(u(c))+28))
	Gi = *I(p.Add(a, v(u(c))+80))
	iQ = Gi
	r9 = Gh
iM:
	*I(p.Add(a, v(u(c))+52)) = iQ
	C = iQ
	sa = r9
	goto c6
it:
	cx = r3 + r2
	goto iu
iv:
	iI = iE + (iG ^ -1)
	goto iw
iy:
	bR = r5 + r4
	goto iz
iA:
	iP = iM + (iN ^ -1)
	goto iB
iC:
	r7 = bR + 30
	goto iD
iE:
	*I(p.Add(a, v(u(c))+16)) = 768
	so = sb + C<<1&510
	sp = i(*H(p.Add(a, base.MemoryEA(m, v(u(so)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = sp
	Gx = *I(p.Add(a, v(u(c))+8))
	iV = so + Gx<<9
	*I(p.Add(a, v(u(c))+12)) = iV + 512
	sq = i(*H(p.Add(a, base.MemoryEA(m, v(u(iV)), 512, 2))))
	if sq == 0 {
		goto cf
	}
	goto ir
iF:
	if 6911 < u(C+-94208) {
		goto iN
	}
	Gr = C + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Gr)
	dr = 64256
bn:
	Gt = *I(p.Add(a, v(u(c))+56))
	Gu = *I(p.Add(a, base.MemoryEA(m, v(u(Gt)), 32, 4)))
	if Gu != 15995908 {
		sl = dr
		goto iO
	}
	eT = dr & 65535
	switch eT + -64384 {
	case 0:
		goto iP
	case 1, 2, 3:
		goto iQ
	case 4:
		goto iR
	case 5:
		goto iS
	default:
	}
	switch eT + -64320 {
	case 0:
		goto iT
	case 1:
		goto iU
	default:
	}
	if eT == 64256 {
		bS = 63009
		goto ac
	}
iQ:
	bS = eT + -1438
ac:
	sl = bS & 65535
iO:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(sl)
	sm = 1
	goto iL
iG:
	sf = iR + 4519
	goto iH
iI:
	eS = 3
	goto iJ
iN:
	Gs = C | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Gs)
	iU = i(u(C) >> 15)
	if u(C+-178208) < 5762 {
		goto aP
	}
	if u(C+-177984) < 222 {
		goto aP
	}
	if u(C+-173824) < 4149 {
		goto aP
	}
	if u(C+-13312) < 6582 {
		goto aP
	}
	if 42710 < u(C+-131072) {
		goto iV
	}
aP:
	dr = iU | 64384
	goto bn
iV:
	if u(C+-19968) < 20950 {
		goto iW
	}
	if 27 < u(C+-64014) {
		goto iX
	}
iW:
	dr = iU | 64320
	goto bn
iX:
	dr = iU + 64448
	goto bn
iS:
	bS = 48579
	goto ac
iR:
	bS = 48578
	goto ac
iP:
	bS = 48577
	goto ac
iU:
	bS = 48576
	goto ac
iT:
	bS = 48575
	goto ac
ck:
	aW = X | 768
	goto R
cg:
	if 0 <= x {
		aW = x
		goto R
	}
	a0 = eQ
	goto aq
iY:
	aV = x
	goto K
ci:
	sy = st + -1
	if sy != 0 {
		ds = ds + 8
		st = sy
		goto eW
	}
	goto iY
cj:
	aV = x - su + sv
	goto K
ih:
	iY = aF + -3
	goto ii
iZ:
	a0 = jr
	goto aq
il:
	*I(p.Add(a, v(u(c))+60)) = iZ + -1
	*I(p.Add(a, v(u(c))+12)) = eV + sC
	to = 8
	HC = (i0<<(uint(to)%32) | i(u(i0)>>(uint(to)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 2))) = h(HC)
	jr = aX + 2
	if u(jr) < u(bQ) {
		aX = jr
		goto c5
	}
	goto iZ
io:
	*I(p.Add(a, v(u(c))+60)) = i4 + -1
	*I(p.Add(a, v(u(c))+12)) = e0 + sN
	e4 = sO
	e5 = aq
	dx = cz
	goto bm
bo:
	if e3&65535 != 0 {
		goto i0
	}
	tk = 512
i1:
	e4 = e3
	e5 = aq + tk
	dx = bT
	goto bm
i2:
	HA = i(*H(p.Add(a, base.MemoryEA(m, v(u(s1)), 0, 2))))
	e3 = HA
	goto bo
i3:
	*I(p.Add(a, v(u(c))+60)) = ti + -1
	*I(p.Add(a, v(u(c))+12)) = jp + 2048
	e4 = tj
	e5 = aq
	dx = bT
	goto bm
ip:
	G7 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = G7 + sQ
	aZ = *I(p.Add(a, v(u(c))+80))
	cA = *I(p.Add(a, v(u(c))+28))
	G8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 24, 1))))
	if G8 != 1 {
		D = aZ
		s3 = cA
		goto c7
	}
	sS = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 32, 4)))
	sT = i(*S(p.Add(a, base.MemoryEA(m, v(u(sS+aZ&4095)), 0, 1))))
	if -1 < sT {
		goto z
	}
	du = *I(p.Add(a, v(u(c))+52))
	G9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(sS+du&4095)), 0, 1))))
	if G9&64 == 0 {
		goto z
	}
	sU = *I(p.Add(a, v(u(cA))+28))
	i6 = *I(p.Add(a, base.MemoryEA(m, v(u(sU)), 0, 4)))
	i7 = *I(p.Add(a, base.MemoryEA(m, v(u(sU)), 4, 4)))
	if i6 == i7 {
		goto z
	}
	Ha = base.I32_div_s(i7-i6, i(84))
	i8 = Ha
	i9 = i6
i4:
	ja = i(u(i8) >> 1)
	sV = 84
	sW = i9 + ja*sV
	jb = *I(p.Add(a, base.MemoryEA(m, v(u(sW)), 0, 4)))
	Hb = base.B2i32(u(jb) < u(aZ))
	if u(jb) < u(aZ) {
		goto i5
	}
	cB = i9
i6:
	if u(jb) < u(aZ) {
		goto i7
	}
	jc = ja
i8:
	if jc != 0 {
		i8 = jc
		i9 = cB
		goto i4
	}
	if cB == i7 {
		goto z
	}
	Hc = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	if Hc != aZ {
		goto z
	}
	jd = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 16, 4)))
	je = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 20, 4)))
	if jd == je {
		goto z
	}
	Hd = base.I32_div_s(je-jd, i(84))
	jf = jd
	jg = Hd
i9:
	jh = i(u(jg) >> 1)
	sX = 84
	sY = jf + jh*sX
	ji = *I(p.Add(a, base.MemoryEA(m, v(u(sY)), 0, 4)))
	He = base.B2i32(u(ji) < u(du))
	if u(ji) < u(du) {
		goto ja
	}
	bU = jf
jb:
	if u(ji) < u(du) {
		goto jc
	}
	jj = jh
jd:
	if jj != 0 {
		jf = bU
		jg = jj
		goto i9
	}
	if bU == je {
		goto z
	}
	Hf = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	if Hf != du {
		goto z
	}
	sZ = *I(p.Add(a, v(u(c))+8))
	Hg = *I(p.Add(a, u(cA)))
	if Hg != 2 {
		goto je
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	s0 = bU + sZ<<1 + 34
jf:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = s0
	Hh = i(*H(p.Add(a, base.MemoryEA(m, v(u(bU+sZ<<1)), 28, 2))))
	e3 = Hh
	goto bo
c7:
	Hl = *I(p.Add(a, base.MemoryEA(m, v(u(s3)), 20, 4)))
	s4 = *I(p.Add(a, base.MemoryEA(m, v(u(Hl+i(u(D)>>6)&67108860)), 0, 4)))
	if s4 != 0 {
		goto jg
	}
	if u(D+-55216) < 4294956112 {
		goto jh
	}
	s5 = D + 21504
	s6 = s5 & 65535
	s7 = base.I32_div_u_s(s6, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = s7 | 4352
	jl = base.I32_rem_u_s(s6, i(28))
	if jl != 0 {
		goto ji
	}
	s8 = 0
jj:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = s8
	Hm = base.I32_div_u_s((s5-s7*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Hm + 4449
	s9 = c + 8
	if jl != 0 {
		goto jk
	}
	e1 = 2
jl:
	Hn = *I(p.Add(a, base.MemoryEA(m, v(u(s9)), 20, 4)))
	Ho = *I(p.Add(a, base.MemoryEA(m, v(u(Hn)), 20, 4)))
	jm = c + 84
	dv = c + 36
	ta = e1
jm:
	tb = *I(p.Add(a, base.MemoryEA(m, v(u(jm)), 0, 4)))
	tc = 6
	Hp = *I(p.Add(a, base.MemoryEA(m, v(u(Ho+i(u(tb)>>(uint(tc)%32))&67108860)), 0, 4)))
	jn = Hp + tb&255<<1
	Hq = i(*H(p.Add(a, base.MemoryEA(m, v(u(jn)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dv+-4)), 0, 2))) = h(Hq)
	Hr = i(*H(p.Add(a, base.MemoryEA(m, v(u(jn)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dv+-2)), 0, 2))) = h(Hr)
	Hs = i(*H(p.Add(a, base.MemoryEA(m, v(u(jn)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 2))) = h(Hs)
	td = ta + -1
	if td != 0 {
		jm = jm + 4
		dv = dv + tc
		ta = td
		goto jm
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(s9)), 42, 2))) = h(e1)
	tf = e1 + -1
jn:
	*I(p.Add(a, v(u(c))+60)) = tf
	*I(p.Add(a, v(u(c))+16)) = 3
	Hx = *I(p.Add(a, v(u(c))+8))
	tg = Hx << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + tg
	Hy = i(*H(p.Add(a, base.MemoryEA(m, v(u(rS+tg)), 0, 2))))
	e3 = Hy
	goto bo
z:
	if sT&1 == 0 {
		jk = aZ
		s2 = cA
		goto jo
	}
	s1 = Fn65415(m, c+8, aZ, c+84)
	a = m.M
	Hi = m.ExcPending
	if Hi != 0 {
		goto b
	}
	if s1 != 0 {
		goto i2
	}
	Hj = *I(p.Add(a, v(u(c))+28))
	Hk = *I(p.Add(a, v(u(c))+80))
	jk = Hk
	s2 = Hj
jo:
	*I(p.Add(a, v(u(c))+52)) = jk
	D = jk
	s3 = s2
	goto c7
i5:
	cB = sW + sV
	goto i6
i7:
	jc = i8 + (ja ^ -1)
	goto i8
ja:
	bU = sY + sX
	goto jb
jc:
	jj = jg + (jh ^ -1)
	goto jd
je:
	s0 = bU + 30
	goto jf
jg:
	*I(p.Add(a, v(u(c))+16)) = 768
	th = s4 + D<<1&510
	ti = i(*H(p.Add(a, base.MemoryEA(m, v(u(th)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = ti
	Hz = *I(p.Add(a, v(u(c))+8))
	jp = th + Hz<<9
	*I(p.Add(a, v(u(c))+12)) = jp + 512
	tj = i(*H(p.Add(a, base.MemoryEA(m, v(u(jp)), 512, 2))))
	if tj == 0 {
		goto aO
	}
	goto i3
jh:
	if 6911 < u(D+-94208) {
		goto jp
	}
	Ht = D + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Ht)
	dw = 64256
bp:
	Hv = *I(p.Add(a, v(u(c))+56))
	Hw = *I(p.Add(a, base.MemoryEA(m, v(u(Hv)), 32, 4)))
	if Hw != 15995908 {
		te = dw
		goto jq
	}
	e2 = dw & 65535
	switch e2 + -64384 {
	case 0:
		goto jr
	case 1, 2, 3:
		goto js
	case 4:
		goto jt
	case 5:
		goto ju
	default:
	}
	switch e2 + -64320 {
	case 0:
		goto jv
	case 1:
		goto jw
	default:
	}
	if e2 == 64256 {
		bV = 63009
		goto ad
	}
js:
	bV = e2 + -1438
ad:
	te = bV & 65535
jq:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(te)
	tf = 1
	goto jn
ji:
	s8 = jl + 4519
	goto jj
jk:
	e1 = 3
	goto jl
jp:
	Hu = D | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Hu)
	jo = i(u(D) >> 15)
	if u(D+-178208) < 5762 {
		goto aQ
	}
	if u(D+-177984) < 222 {
		goto aQ
	}
	if u(D+-173824) < 4149 {
		goto aQ
	}
	if u(D+-13312) < 6582 {
		goto aQ
	}
	if 42710 < u(D+-131072) {
		goto jx
	}
aQ:
	dw = jo | 64384
	goto bp
jx:
	if u(D+-19968) < 20950 {
		goto jy
	}
	if 27 < u(D+-64014) {
		goto jz
	}
jy:
	dw = jo | 64320
	goto bp
jz:
	dw = jo + 64448
	goto bp
ju:
	bV = 48579
	goto ad
jt:
	bV = 48578
	goto ad
jr:
	bV = 48577
	goto ad
jw:
	bV = 48576
	goto ad
jv:
	bV = 48575
	goto ad
i0:
	tk = 0
	goto i1
eX:
	tp = bQ - a0
	if tp == 0 {
		js = bQ
		goto cl
	}
	base.MemoryFill(m, a0, i(0), tp)
	js = bQ
	goto cl
f1:
	if 3 < l5 {
		goto jA
	}
	jS = l4
jB:
	ub = bW + -8
	Iz = *I(p.Add(a, base.MemoryEA(m, v(u(tq)), 20, 4)))
	IA = *I(p.Add(a, base.MemoryEA(m, v(u(Iz)), 0, 4)))
	ar = IA + 512
	a5 = l1
c8:
	uc = *I(p.Add(a, v(u(c))+60))
	if uc == 0 {
		goto jC
	}
	IB = *I(p.Add(a, v(u(c))+16))
	ud = IB << 1
	IC = *I(p.Add(a, v(u(c))+12))
	fb = IC
	jT = uc
jD:
	jU = i(*H(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 2))))
	if jU != 0 {
		goto jE
	}
	ue = fb + ud
	jV = jT + -1
	if jV != 0 {
		fb = ue
		jT = jV
		goto jD
	}
	*I(p.Add(a, v(u(c))+60)) = jV
	*I(p.Add(a, v(u(c))+12)) = ue
jC:
	uf = *I(p.Add(a, v(u(c))+20))
	if u(jS) <= u(uf) {
		bZ = a5
		goto aR
	}
	if u(ub) <= u(a5) {
		bZ = a5
		goto aR
	}
	dC = uf
	a6 = a5
jF:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4)))
	if (cE+16843009)&-2139062144 != 0 {
		ff = dC
		cF = a6
		goto bq
	}
	if (cE+-538976288)&-2139062144 != 0 {
		ff = dC
		cF = a6
		goto bq
	}
	fc = 1
	ug = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(cE)>>24)<<(uint(fc)%32))), 0, 2))))
	jW = 255
	uh = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(cE)>>16)&jW<<(uint(fc)%32))), 0, 2))))
	jX = 8
	ui = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(cE)>>(uint(jX)%32))&jW<<(uint(fc)%32))), 0, 2))))
	uj = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar+cE&jW<<(uint(fc)%32))), 0, 2))))
	ID = (uj<<(uint(jX)%32) | i(u(uj)>>(uint(jX)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 2))) = h(ID)
	uk = 8
	IE = (ui<<(uint(uk)%32) | i(u(ui)>>(uint(uk)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(a6+2)), 0, 2))) = h(IE)
	ul = 8
	IF = (uh<<(uint(ul)%32) | i(u(uh)>>(uint(ul)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(a6+4)), 0, 2))) = h(IF)
	um = 8
	IG = (ug<<(uint(um)%32) | i(u(ug)>>(uint(um)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(a6+6)), 0, 2))) = h(IG)
	fd = a6 + 8
	fe = dC + 4
	if u(jS) <= u(fe) {
		ff = fe
		cF = fd
		goto bq
	}
	if u(fd) < u(ub) {
		dC = fe
		a6 = fd
		goto jF
	}
	ff = fe
	cF = fd
bq:
	*I(p.Add(a, v(u(c))+20)) = ff
	un = *I(p.Add(a, v(u(c))+60))
	if un == 0 {
		bZ = cF
		goto aR
	}
	IH = *I(p.Add(a, v(u(c))+16))
	uo = IH << 1
	II = *I(p.Add(a, v(u(c))+12))
	fg = II
	jY = un
jG:
	up = i(*H(p.Add(a, base.MemoryEA(m, v(u(fg)), 0, 2))))
	if up != 0 {
		goto jH
	}
	uq = fg + uo
	jZ = jY + -1
	if jZ != 0 {
		fg = uq
		jY = jZ
		goto jG
	}
	*I(p.Add(a, v(u(c))+60)) = jZ
	*I(p.Add(a, v(u(c))+12)) = uq
	bZ = cF
aR:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	IJ = *I(p.Add(a, v(u(c))+72))
	IK = *I(p.Add(a, v(u(c))+20))
	IL = *I(p.Add(a, v(u(c))+24))
	IM = *I(p.Add(a, v(u(c))+68))
	ur = m.T0[IM].(func(*base.Module, i, i, i, i) i)(m, IJ, c+80, IK, IL)
	a = m.M
	IN = m.ExcPending
	if IN != 0 {
		goto b
	}
	if 0 < ur {
		goto jI
	}
	IO = *I(p.Add(a, v(u(c))+8))
	us = 1
	ut = IO + us
	*I(p.Add(a, v(u(c))+8)) = ut
	if u(us) < u(ut) {
		a8 = bZ
		goto ar
	}
	IP = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = IP
	fk = 0
	fl = ar + 512
	dG = bZ
br:
	uX = 65535
	uY = fk & uX
	uZ = 8
	Jk = (uY<<(uint(uZ)%32) | i(u(uY)>>(uint(uZ)%32))) & uX
	*H(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 2))) = h(Jk)
	kk = dG + 2
	if u(kk) < u(bW) {
		ar = fl
		a5 = kk
		goto c8
	}
	a8 = kk
	goto ar
jJ:
	Ii = i(*H(p.Add(a, base.MemoryEA(m, v(u(tJ)), 0, 2))))
	y = Ii
	goto U
f4:
	*I(p.Add(a, v(u(c))+60)) = ju + -1
	*I(p.Add(a, v(u(c))+12)) = e7 + tu
	y = tv
	goto U
jK:
	*I(p.Add(a, v(u(c))+60)) = t0 + -1
	*I(p.Add(a, v(u(c))+12)) = jP + 2048
	y = t1
	goto U
f5:
	HP = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = HP + tx
	a1 = *I(p.Add(a, v(u(c))+80))
	cC = *I(p.Add(a, v(u(c))+28))
	HQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC)), 24, 1))))
	if HQ != 1 {
		E = a1
		tL = cC
		goto c9
	}
	tA = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 32, 4)))
	tB = i(*S(p.Add(a, base.MemoryEA(m, v(u(tA+a1&4095)), 0, 1))))
	if -1 < tB {
		goto A
	}
	dy = *I(p.Add(a, v(u(c))+52))
	HR = i(*B(p.Add(a, base.MemoryEA(m, v(u(tA+dy&4095)), 0, 1))))
	if HR&64 == 0 {
		goto A
	}
	tC = *I(p.Add(a, v(u(cC))+28))
	jw = *I(p.Add(a, base.MemoryEA(m, v(u(tC)), 0, 4)))
	jx = *I(p.Add(a, base.MemoryEA(m, v(u(tC)), 4, 4)))
	if jw == jx {
		goto A
	}
	HS = base.I32_div_s(jx-jw, i(84))
	jy = HS
	jz = jw
jL:
	jA = i(u(jy) >> 1)
	tD = 84
	tE = jz + jA*tD
	jB = *I(p.Add(a, base.MemoryEA(m, v(u(tE)), 0, 4)))
	HT = base.B2i32(u(jB) < u(a1))
	if u(jB) < u(a1) {
		goto jM
	}
	cD = jz
jN:
	if u(jB) < u(a1) {
		goto jO
	}
	jC = jA
jP:
	if jC != 0 {
		jy = jC
		jz = cD
		goto jL
	}
	if cD == jx {
		goto A
	}
	HU = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	if HU != a1 {
		goto A
	}
	jD = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 16, 4)))
	jE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 20, 4)))
	if jD == jE {
		goto A
	}
	HV = base.I32_div_s(jE-jD, i(84))
	jF = jD
	jG = HV
jQ:
	jH = i(u(jG) >> 1)
	tF = 84
	tG = jF + jH*tF
	jI = *I(p.Add(a, base.MemoryEA(m, v(u(tG)), 0, 4)))
	HW = base.B2i32(u(jI) < u(dy))
	if u(jI) < u(dy) {
		goto jR
	}
	bX = jF
jS:
	if u(jI) < u(dy) {
		goto jT
	}
	jJ = jH
jU:
	if jJ != 0 {
		jF = bX
		jG = jJ
		goto jQ
	}
	if bX == jE {
		goto A
	}
	HX = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	if HX != dy {
		goto A
	}
	tH = *I(p.Add(a, v(u(c))+8))
	HY = *I(p.Add(a, u(cC)))
	if HY != 2 {
		goto jV
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	tI = bX + tH<<1 + 34
jW:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = tI
	HZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bX+tH<<1)), 28, 2))))
	y = HZ
	goto U
c9:
	H3 = *I(p.Add(a, base.MemoryEA(m, v(u(tL)), 20, 4)))
	tM = *I(p.Add(a, base.MemoryEA(m, v(u(H3+i(u(E)>>6)&67108860)), 0, 4)))
	if tM != 0 {
		goto jX
	}
	if u(E+-55216) < 4294956112 {
		goto jY
	}
	tN = E + 21504
	tO = tN & 65535
	tP = base.I32_div_u_s(tO, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = tP | 4352
	jL = base.I32_rem_u_s(tO, i(28))
	if jL != 0 {
		goto jZ
	}
	tQ = 0
j0:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = tQ
	H4 = base.I32_div_u_s((tN-tP*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = H4 + 4449
	tR = c + 8
	if jL != 0 {
		goto j1
	}
	e8 = 2
j2:
	H5 = *I(p.Add(a, base.MemoryEA(m, v(u(tR)), 20, 4)))
	H6 = *I(p.Add(a, base.MemoryEA(m, v(u(H5)), 20, 4)))
	jM = c + 84
	dz = c + 36
	tS = e8
j3:
	tT = *I(p.Add(a, base.MemoryEA(m, v(u(jM)), 0, 4)))
	tU = 6
	H7 = *I(p.Add(a, base.MemoryEA(m, v(u(H6+i(u(tT)>>(uint(tU)%32))&67108860)), 0, 4)))
	jN = H7 + tT&255<<1
	H8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(jN)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dz+-4)), 0, 2))) = h(H8)
	H9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(jN)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dz+-2)), 0, 2))) = h(H9)
	Ia = i(*H(p.Add(a, base.MemoryEA(m, v(u(jN)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 2))) = h(Ia)
	tV = tS + -1
	if tV != 0 {
		jM = jM + 4
		dz = dz + tU
		tS = tV
		goto j3
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(tR)), 42, 2))) = h(e8)
	tX = e8 + -1
j4:
	*I(p.Add(a, v(u(c))+60)) = tX
	*I(p.Add(a, v(u(c))+16)) = 3
	If = *I(p.Add(a, v(u(c))+8))
	tY = If << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + tY
	Ig = i(*H(p.Add(a, base.MemoryEA(m, v(u(ts+tY)), 0, 2))))
	y = Ig
	goto U
A:
	if tB&1 == 0 {
		jK = a1
		tK = cC
		goto j5
	}
	tJ = Fn65415(m, c+8, a1, c+84)
	a = m.M
	H0 = m.ExcPending
	if H0 != 0 {
		goto b
	}
	if tJ != 0 {
		goto jJ
	}
	H1 = *I(p.Add(a, v(u(c))+28))
	H2 = *I(p.Add(a, v(u(c))+80))
	jK = H2
	tK = H1
j5:
	*I(p.Add(a, v(u(c))+52)) = jK
	E = jK
	tL = tK
	goto c9
jM:
	cD = tE + tD
	goto jN
jO:
	jC = jy + (jA ^ -1)
	goto jP
jR:
	bX = tG + tF
	goto jS
jT:
	jJ = jG + (jH ^ -1)
	goto jU
jV:
	tI = bX + 30
	goto jW
jX:
	*I(p.Add(a, v(u(c))+16)) = 768
	tZ = tM + E<<1&510
	t0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(tZ)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = t0
	Ih = *I(p.Add(a, v(u(c))+8))
	jP = tZ + Ih<<9
	*I(p.Add(a, v(u(c))+12)) = jP + 512
	t1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(jP)), 512, 2))))
	if t1 == 0 {
		goto cz
	}
	goto jK
jY:
	if 6911 < u(E+-94208) {
		goto j6
	}
	Ib = E + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Ib)
	dA = 64256
bs:
	Id = *I(p.Add(a, v(u(c))+56))
	Ie = *I(p.Add(a, base.MemoryEA(m, v(u(Id)), 32, 4)))
	if Ie != 15995908 {
		tW = dA
		goto j7
	}
	e9 = dA & 65535
	switch e9 + -64384 {
	case 0:
		goto j8
	case 1, 2, 3:
		goto j9
	case 4:
		goto ka
	case 5:
		goto kb
	default:
	}
	switch e9 + -64320 {
	case 0:
		goto kc
	case 1:
		goto kd
	default:
	}
	if e9 == 64256 {
		bY = 63009
		goto ae
	}
j9:
	bY = e9 + -1438
ae:
	tW = bY & 65535
j7:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(tW)
	tX = 1
	goto j4
jZ:
	tQ = jL + 4519
	goto j0
j1:
	e8 = 3
	goto j2
j6:
	Ic = E | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Ic)
	jO = i(u(E) >> 15)
	if u(E+-178208) < 5762 {
		goto aS
	}
	if u(E+-177984) < 222 {
		goto aS
	}
	if u(E+-173824) < 4149 {
		goto aS
	}
	if u(E+-13312) < 6582 {
		goto aS
	}
	if 42710 < u(E+-131072) {
		goto ke
	}
aS:
	dA = jO | 64384
	goto bs
ke:
	if u(E+-19968) < 20950 {
		goto kf
	}
	if 27 < u(E+-64014) {
		goto kg
	}
kf:
	dA = jO | 64320
	goto bs
kg:
	dA = jO + 64448
	goto bs
kb:
	bY = 48579
	goto ae
ka:
	bY = 48578
	goto ae
j8:
	bY = 48577
	goto ae
kd:
	bY = 48576
	goto ae
kc:
	bY = 48575
	goto ae
cE:
	a4 = Y | 768
	goto V
cA:
	if 0 <= y {
		a4 = y
		goto V
	}
	a8 = e6
	goto ar
kh:
	a3 = y
	goto N
cC:
	t9 = t4 + -1
	if t9 != 0 {
		dB = dB + 8
		t4 = t9
		goto f6
	}
	goto kh
cD:
	a3 = y - t5 + t6
	goto N
jA:
	jS = aF + -3
	goto jB
ki:
	a8 = kl
	goto ar
jE:
	*I(p.Add(a, v(u(c))+60)) = jT + -1
	*I(p.Add(a, v(u(c))+12)) = fb + ud
	u0 = 8
	Jl = (jU<<(uint(u0)%32) | i(u(jU)>>(uint(u0)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 2))) = h(Jl)
	kl = a5 + 2
	if u(kl) < u(bW) {
		a5 = kl
		goto c8
	}
	goto ki
jH:
	*I(p.Add(a, v(u(c))+60)) = jY + -1
	*I(p.Add(a, v(u(c))+12)) = fg + uo
	fk = up
	fl = ar
	dG = cF
	goto br
bt:
	if fj&65535 != 0 {
		goto kj
	}
	uW = 512
kk:
	fk = fj
	fl = ar + uW
	dG = bZ
	goto br
kl:
	Jj = i(*H(p.Add(a, base.MemoryEA(m, v(u(uD)), 0, 2))))
	fj = Jj
	goto bt
km:
	*I(p.Add(a, v(u(c))+60)) = uU + -1
	*I(p.Add(a, v(u(c))+12)) = kj + 2048
	fk = uV
	fl = ar
	dG = bZ
	goto br
jI:
	IQ = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = IQ + ur
	a7 = *I(p.Add(a, v(u(c))+80))
	cG = *I(p.Add(a, v(u(c))+28))
	IR = i(*B(p.Add(a, base.MemoryEA(m, v(u(cG)), 24, 1))))
	if IR != 1 {
		F = a7
		uF = cG
		goto da
	}
	uu = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 32, 4)))
	uv = i(*S(p.Add(a, base.MemoryEA(m, v(u(uu+a7&4095)), 0, 1))))
	if -1 < uv {
		goto B
	}
	dD = *I(p.Add(a, v(u(c))+52))
	IS = i(*B(p.Add(a, base.MemoryEA(m, v(u(uu+dD&4095)), 0, 1))))
	if IS&64 == 0 {
		goto B
	}
	uw = *I(p.Add(a, v(u(cG))+28))
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(uw)), 0, 4)))
	j1 = *I(p.Add(a, base.MemoryEA(m, v(u(uw)), 4, 4)))
	if j0 == j1 {
		goto B
	}
	IT = base.I32_div_s(j1-j0, i(84))
	j2 = IT
	j3 = j0
kn:
	j4 = i(u(j2) >> 1)
	ux = 84
	uy = j3 + j4*ux
	j5 = *I(p.Add(a, base.MemoryEA(m, v(u(uy)), 0, 4)))
	IU = base.B2i32(u(j5) < u(a7))
	if u(j5) < u(a7) {
		goto ko
	}
	cH = j3
kp:
	if u(j5) < u(a7) {
		goto kq
	}
	j6 = j4
kr:
	if j6 != 0 {
		j2 = j6
		j3 = cH
		goto kn
	}
	if cH == j1 {
		goto B
	}
	IV = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	if IV != a7 {
		goto B
	}
	j7 = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 16, 4)))
	j8 = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 20, 4)))
	if j7 == j8 {
		goto B
	}
	IW = base.I32_div_s(j8-j7, i(84))
	j9 = j7
	ka = IW
ks:
	kb = i(u(ka) >> 1)
	uz = 84
	uA = j9 + kb*uz
	kc = *I(p.Add(a, base.MemoryEA(m, v(u(uA)), 0, 4)))
	IX = base.B2i32(u(kc) < u(dD))
	if u(kc) < u(dD) {
		goto kt
	}
	b0 = j9
ku:
	if u(kc) < u(dD) {
		goto kv
	}
	kd = kb
kw:
	if kd != 0 {
		j9 = b0
		ka = kd
		goto ks
	}
	if b0 == j8 {
		goto B
	}
	IY = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	if IY != dD {
		goto B
	}
	uB = *I(p.Add(a, v(u(c))+8))
	IZ = *I(p.Add(a, u(cG)))
	if IZ != 2 {
		goto kx
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	uC = b0 + uB<<1 + 34
ky:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = uC
	I0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(b0+uB<<1)), 28, 2))))
	fj = I0
	goto bt
da:
	I4 = *I(p.Add(a, base.MemoryEA(m, v(u(uF)), 20, 4)))
	uG = *I(p.Add(a, base.MemoryEA(m, v(u(I4+i(u(F)>>6)&67108860)), 0, 4)))
	if uG != 0 {
		goto kz
	}
	if u(F+-55216) < 4294956112 {
		goto kA
	}
	uH = F + 21504
	uI = uH & 65535
	uJ = base.I32_div_u_s(uI, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = uJ | 4352
	kf = base.I32_rem_u_s(uI, i(28))
	if kf != 0 {
		goto kB
	}
	uK = 0
kC:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = uK
	I5 = base.I32_div_u_s((uH-uJ*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = I5 + 4449
	uL = c + 8
	if kf != 0 {
		goto kD
	}
	fh = 2
kE:
	I6 = *I(p.Add(a, base.MemoryEA(m, v(u(uL)), 20, 4)))
	I7 = *I(p.Add(a, base.MemoryEA(m, v(u(I6)), 20, 4)))
	kg = c + 84
	dE = c + 36
	uM = fh
kF:
	uN = *I(p.Add(a, base.MemoryEA(m, v(u(kg)), 0, 4)))
	uO = 6
	I8 = *I(p.Add(a, base.MemoryEA(m, v(u(I7+i(u(uN)>>(uint(uO)%32))&67108860)), 0, 4)))
	kh = I8 + uN&255<<1
	I9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(kh)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dE+-4)), 0, 2))) = h(I9)
	Ja = i(*H(p.Add(a, base.MemoryEA(m, v(u(kh)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dE+-2)), 0, 2))) = h(Ja)
	Jb = i(*H(p.Add(a, base.MemoryEA(m, v(u(kh)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 2))) = h(Jb)
	uP = uM + -1
	if uP != 0 {
		kg = kg + 4
		dE = dE + uO
		uM = uP
		goto kF
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(uL)), 42, 2))) = h(fh)
	uR = fh + -1
kG:
	*I(p.Add(a, v(u(c))+60)) = uR
	*I(p.Add(a, v(u(c))+16)) = 3
	Jg = *I(p.Add(a, v(u(c))+8))
	uS = Jg << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + uS
	Jh = i(*H(p.Add(a, base.MemoryEA(m, v(u(ts+uS)), 0, 2))))
	fj = Jh
	goto bt
B:
	if uv&1 == 0 {
		ke = a7
		uE = cG
		goto kH
	}
	uD = Fn65415(m, c+8, a7, c+84)
	a = m.M
	I1 = m.ExcPending
	if I1 != 0 {
		goto b
	}
	if uD != 0 {
		goto kl
	}
	I2 = *I(p.Add(a, v(u(c))+28))
	I3 = *I(p.Add(a, v(u(c))+80))
	ke = I3
	uE = I2
kH:
	*I(p.Add(a, v(u(c))+52)) = ke
	F = ke
	uF = uE
	goto da
ko:
	cH = uy + ux
	goto kp
kq:
	j6 = j2 + (j4 ^ -1)
	goto kr
kt:
	b0 = uA + uz
	goto ku
kv:
	kd = ka + (kb ^ -1)
	goto kw
kx:
	uC = b0 + 30
	goto ky
kz:
	*I(p.Add(a, v(u(c))+16)) = 768
	uT = uG + F<<1&510
	uU = i(*H(p.Add(a, base.MemoryEA(m, v(u(uT)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = uU
	Ji = *I(p.Add(a, v(u(c))+8))
	kj = uT + Ji<<9
	*I(p.Add(a, v(u(c))+12)) = kj + 512
	uV = i(*H(p.Add(a, base.MemoryEA(m, v(u(kj)), 512, 2))))
	if uV == 0 {
		goto aR
	}
	goto km
kA:
	if 6911 < u(F+-94208) {
		goto kI
	}
	Jc = F + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Jc)
	dF = 64256
bu:
	Je = *I(p.Add(a, v(u(c))+56))
	Jf = *I(p.Add(a, base.MemoryEA(m, v(u(Je)), 32, 4)))
	if Jf != 15995908 {
		uQ = dF
		goto kJ
	}
	fi = dF & 65535
	switch fi + -64384 {
	case 0:
		goto kK
	case 1, 2, 3:
		goto kL
	case 4:
		goto kM
	case 5:
		goto kN
	default:
	}
	switch fi + -64320 {
	case 0:
		goto kO
	case 1:
		goto kP
	default:
	}
	if fi == 64256 {
		b1 = 63009
		goto af
	}
kL:
	b1 = fi + -1438
af:
	uQ = b1 & 65535
kJ:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(uQ)
	uR = 1
	goto kG
kB:
	uK = kf + 4519
	goto kC
kD:
	fh = 3
	goto kE
kI:
	Jd = F | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Jd)
	ki = i(u(F) >> 15)
	if u(F+-178208) < 5762 {
		goto aT
	}
	if u(F+-177984) < 222 {
		goto aT
	}
	if u(F+-173824) < 4149 {
		goto aT
	}
	if u(F+-13312) < 6582 {
		goto aT
	}
	if 42710 < u(F+-131072) {
		goto kQ
	}
aT:
	dF = ki | 64384
	goto bu
kQ:
	if u(F+-19968) < 20950 {
		goto kR
	}
	if 27 < u(F+-64014) {
		goto kS
	}
kR:
	dF = ki | 64320
	goto bu
kS:
	dF = ki + 64448
	goto bu
kN:
	b1 = 48579
	goto af
kM:
	b1 = 48578
	goto af
kK:
	b1 = 48577
	goto af
kP:
	b1 = 48576
	goto af
kO:
	b1 = 48575
	goto af
kj:
	uW = 0
	goto kk
f7:
	u1 = bW - a8
	if u1 == 0 {
		km = bW
		goto cF
	}
	base.MemoryFill(m, a8, i(0), u1)
	km = bW
	goto cF
fF:
	kn = aF + -3
	goto fG
kT:
	bd = kS
	goto T
fJ:
	*I(p.Add(a, v(u(c))+60)) = ko + -1
	*I(p.Add(a, v(u(c))+12)) = fm + u4
	vP = 8
	J6 = (kp<<(uint(vP)%32) | i(u(kp)>>(uint(vP)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 2))) = h(J6)
	kS = ba + 2
	if u(kS) < u(bI) {
		ba = kS
		goto cu
	}
	goto kT
fM:
	*I(p.Add(a, v(u(c))+60)) = kt + -1
	*I(p.Add(a, v(u(c))+12)) = fr + vf
	kP = vg
	kQ = a9
	fv = cJ
	goto cx
kU:
	J4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(vs)), 0, 2))))
	fu = J4
	goto cw
kV:
	*I(p.Add(a, v(u(c))+60)) = vJ + -1
	*I(p.Add(a, v(u(c))+12)) = kO + 2048
	kP = vK
	kQ = a9
	fv = cK
	goto cx
cv:
	JP = *I(p.Add(a, base.MemoryEA(m, v(u(vu)), 20, 4)))
	vv = *I(p.Add(a, base.MemoryEA(m, v(u(JP+i(u(G)>>6)&67108860)), 0, 4)))
	if vv != 0 {
		goto kW
	}
	if u(G+-55216) < 4294956112 {
		goto kX
	}
	vw = G + 21504
	vx = vw & 65535
	vy = base.I32_div_u_s(vx, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = vy | 4352
	kK = base.I32_rem_u_s(vx, i(28))
	if kK != 0 {
		goto kY
	}
	vz = 0
kZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = vz
	JQ = base.I32_div_u_s((vw-vy*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = JQ + 4449
	vA = c + 8
	if kK != 0 {
		goto k0
	}
	fs = 2
k1:
	JR = *I(p.Add(a, base.MemoryEA(m, v(u(vA)), 20, 4)))
	JS = *I(p.Add(a, base.MemoryEA(m, v(u(JR)), 20, 4)))
	kL = c + 84
	dJ = c + 36
	vB = fs
k2:
	vC = *I(p.Add(a, base.MemoryEA(m, v(u(kL)), 0, 4)))
	vD = 6
	JT = *I(p.Add(a, base.MemoryEA(m, v(u(JS+i(u(vC)>>(uint(vD)%32))&67108860)), 0, 4)))
	kM = JT + vC&255<<1
	JU = i(*H(p.Add(a, base.MemoryEA(m, v(u(kM)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dJ+-4)), 0, 2))) = h(JU)
	JV = i(*H(p.Add(a, base.MemoryEA(m, v(u(kM)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dJ+-2)), 0, 2))) = h(JV)
	JW = i(*H(p.Add(a, base.MemoryEA(m, v(u(kM)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 2))) = h(JW)
	vE = vB + -1
	if vE != 0 {
		kL = kL + 4
		dJ = dJ + vD
		vB = vE
		goto k2
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(vA)), 42, 2))) = h(fs)
	vG = fs + -1
k3:
	*I(p.Add(a, v(u(c))+60)) = vG
	*I(p.Add(a, v(u(c))+16)) = 3
	J1 = *I(p.Add(a, v(u(c))+8))
	vH = J1 << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + vH
	J2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(pw+vH)), 0, 2))))
	fu = J2
	goto cw
u:
	if vk&1 == 0 {
		kJ = bc
		vt = cL
		goto k4
	}
	vs = Fn65415(m, c+8, bc, c+84)
	a = m.M
	JM = m.ExcPending
	if JM != 0 {
		goto b
	}
	if vs != 0 {
		goto kU
	}
	JN = *I(p.Add(a, v(u(c))+28))
	JO = *I(p.Add(a, v(u(c))+80))
	kJ = JO
	vt = JN
k4:
	*I(p.Add(a, v(u(c))+52)) = kJ
	G = kJ
	vu = vt
	goto cv
fO:
	cM = vn + vm
	goto fP
fQ:
	kB = kx + (kz ^ -1)
	goto fR
fT:
	b2 = vp + vo
	goto fU
fV:
	kI = kF + (kG ^ -1)
	goto fW
fX:
	vr = b2 + 30
	goto fY
kW:
	*I(p.Add(a, v(u(c))+16)) = 768
	vI = vv + G<<1&510
	vJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(vI)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = vJ
	J3 = *I(p.Add(a, v(u(c))+8))
	kO = vI + J3<<9
	*I(p.Add(a, v(u(c))+12)) = kO + 512
	vK = i(*H(p.Add(a, base.MemoryEA(m, v(u(kO)), 512, 2))))
	if vK == 0 {
		goto aH
	}
	goto kV
kX:
	if 6911 < u(G+-94208) {
		goto k5
	}
	JX = G + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(JX)
	dK = 64256
bv:
	JZ = *I(p.Add(a, v(u(c))+56))
	J0 = *I(p.Add(a, base.MemoryEA(m, v(u(JZ)), 32, 4)))
	if J0 != 15995908 {
		vF = dK
		goto k6
	}
	ft = dK & 65535
	switch ft + -64384 {
	case 0:
		goto k7
	case 1, 2, 3:
		goto k8
	case 4:
		goto k9
	case 5:
		goto la
	default:
	}
	switch ft + -64320 {
	case 0:
		goto lb
	case 1:
		goto lc
	default:
	}
	if ft == 64256 {
		b3 = 63009
		goto ag
	}
k8:
	b3 = ft + -1438
ag:
	vF = b3 & 65535
k6:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(vF)
	vG = 1
	goto k3
kY:
	vz = kK + 4519
	goto kZ
k0:
	fs = 3
	goto k1
k5:
	JY = G | 32768
	*H(p.Add(a, v(u(c))+38)) = h(JY)
	kN = i(u(G) >> 15)
	if u(G+-178208) < 5762 {
		goto aU
	}
	if u(G+-177984) < 222 {
		goto aU
	}
	if u(G+-173824) < 4149 {
		goto aU
	}
	if u(G+-13312) < 6582 {
		goto aU
	}
	if 42710 < u(G+-131072) {
		goto ld
	}
aU:
	dK = kN | 64384
	goto bv
ld:
	if u(G+-19968) < 20950 {
		goto le
	}
	if 27 < u(G+-64014) {
		goto lf
	}
le:
	dK = kN | 64320
	goto bv
lf:
	dK = kN + 64448
	goto bv
la:
	b3 = 48579
	goto ag
k9:
	b3 = 48578
	goto ag
k7:
	b3 = 48577
	goto ag
lc:
	b3 = 48576
	goto ag
lb:
	b3 = 48575
	goto ag
fZ:
	vL = 0
	goto f0
fD:
	vQ = bI - bd
	if vQ == 0 {
		kT = bI
		goto ct
	}
	base.MemoryFill(m, bd, i(0), vQ)
	kT = bI
	goto ct
ev:
	if 3 < l5 {
		goto lg
	}
	lo = l4
lh:
	wI = b4 + -8
	K4 = *I(p.Add(a, base.MemoryEA(m, v(u(vR)), 20, 4)))
	K5 = *I(p.Add(a, base.MemoryEA(m, v(u(K4)), 0, 4)))
	N = K5 + 512
	bi = l1
db:
	wJ = *I(p.Add(a, v(u(c))+60))
	if wJ == 0 {
		goto li
	}
	K6 = *I(p.Add(a, v(u(c))+16))
	wK = K6 << 1
	K7 = *I(p.Add(a, v(u(c))+12))
	fD = K7
	lp = wJ
lj:
	lq = i(*H(p.Add(a, base.MemoryEA(m, v(u(fD)), 0, 2))))
	if lq != 0 {
		goto lk
	}
	wL = fD + wK
	lr = lp + -1
	if lr != 0 {
		fD = wL
		lp = lr
		goto lj
	}
	*I(p.Add(a, v(u(c))+60)) = lr
	*I(p.Add(a, v(u(c))+12)) = wL
li:
	wM = *I(p.Add(a, v(u(c))+20))
	if u(lo) <= u(wM) {
		Q = bi
		goto aV
	}
	if u(wI) <= u(bi) {
		Q = bi
		goto aV
	}
	dQ = wM
	bj = bi
ll:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 4)))
	if (cO+16843009)&-2139062144 != 0 {
		fH = dQ
		cP = bj
		goto bw
	}
	if (cO+-538976288)&-2139062144 != 0 {
		fH = dQ
		cP = bj
		goto bw
	}
	fE = 1
	wN = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+i(u(cO)>>24)<<(uint(fE)%32))), 0, 2))))
	ls = 255
	wO = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+i(u(cO)>>16)&ls<<(uint(fE)%32))), 0, 2))))
	lt = 8
	wP = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+i(u(cO)>>(uint(lt)%32))&ls<<(uint(fE)%32))), 0, 2))))
	wQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+cO&ls<<(uint(fE)%32))), 0, 2))))
	K8 = (wQ<<(uint(lt)%32) | i(u(wQ)>>(uint(lt)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 2))) = h(K8)
	wR = 8
	K9 = (wP<<(uint(wR)%32) | i(u(wP)>>(uint(wR)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bj+2)), 0, 2))) = h(K9)
	wS = 8
	La = (wO<<(uint(wS)%32) | i(u(wO)>>(uint(wS)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bj+4)), 0, 2))) = h(La)
	wT = 8
	Lb = (wN<<(uint(wT)%32) | i(u(wN)>>(uint(wT)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bj+6)), 0, 2))) = h(Lb)
	fF = bj + 8
	fG = dQ + 4
	if u(lo) <= u(fG) {
		fH = fG
		cP = fF
		goto bw
	}
	if u(fF) < u(wI) {
		dQ = fG
		bj = fF
		goto ll
	}
	fH = fG
	cP = fF
bw:
	*I(p.Add(a, v(u(c))+20)) = fH
	wU = *I(p.Add(a, v(u(c))+60))
	if wU == 0 {
		Q = cP
		goto aV
	}
	Lc = *I(p.Add(a, v(u(c))+16))
	wV = Lc << 1
	Ld = *I(p.Add(a, v(u(c))+12))
	fI = Ld
	lu = wU
lm:
	wW = i(*H(p.Add(a, base.MemoryEA(m, v(u(fI)), 0, 2))))
	if wW != 0 {
		goto ln
	}
	wX = fI + wV
	lv = lu + -1
	if lv != 0 {
		fI = wX
		lu = lv
		goto lm
	}
	*I(p.Add(a, v(u(c))+60)) = lv
	*I(p.Add(a, v(u(c))+12)) = wX
	Q = cP
aV:
	at = *I(p.Add(a, v(u(c))+20))
	fJ = *I(p.Add(a, v(u(c))+24))
	if u(fJ) <= u(at) {
		goto g
	}
	dR = i(*S(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	fK = dR & 255
	if -1 < dR {
		e = fK
		dS = 1
		goto aW
	}
	if 4294967263 < u(dR) {
		goto lo
	}
	if u(dR) < 4294967234 {
		goto g
	}
	if u(fJ) < u(at+2) {
		goto g
	}
	wY = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 1, 1))))
	if wY&192 != 128 {
		goto g
	}
	e = wY&63 | fK<<6&1984
	dS = 2
aW:
	*I(p.Add(a, v(u(c))+20)) = at + dS
	fM = *I(p.Add(a, v(u(c))+28))
	Le = i(*B(p.Add(a, base.MemoryEA(m, v(u(fM)), 24, 1))))
	if Le != 1 {
		goto dc
	}
	w4 = *I(p.Add(a, base.MemoryEA(m, v(u(fM)), 32, 4)))
	w5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(w4+e&4095)), 0, 1))))
	if -1 < w5 {
		goto C
	}
	bk = *I(p.Add(a, v(u(c))+52))
	Lf = i(*B(p.Add(a, base.MemoryEA(m, v(u(w4+bk&4095)), 0, 1))))
	if Lf&64 == 0 {
		goto C
	}
	w6 = *I(p.Add(a, v(u(fM))+28))
	ly = *I(p.Add(a, base.MemoryEA(m, v(u(w6)), 0, 4)))
	lz = *I(p.Add(a, base.MemoryEA(m, v(u(w6)), 4, 4)))
	if ly == lz {
		goto C
	}
	Lg = base.I32_div_s(lz-ly, i(84))
	lA = Lg
	lB = ly
lp:
	lC = i(u(lA) >> 1)
	w7 = 84
	w8 = lB + lC*w7
	lD = *I(p.Add(a, base.MemoryEA(m, v(u(w8)), 0, 4)))
	Lh = base.B2i32(u(lD) < u(e))
	if u(lD) < u(e) {
		goto lq
	}
	cQ = lB
lr:
	if u(lD) < u(e) {
		goto ls
	}
	lE = lC
lt:
	if lE != 0 {
		lA = lE
		lB = cQ
		goto lp
	}
	if cQ == lz {
		goto C
	}
	Li = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	if Li != e {
		goto C
	}
	lF = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 16, 4)))
	lG = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 20, 4)))
	if lF == lG {
		goto C
	}
	Lj = base.I32_div_s(lG-lF, i(84))
	lH = lF
	lI = Lj
lu:
	lJ = i(u(lI) >> 1)
	w9 = 84
	xa = lH + lJ*w9
	lK = *I(p.Add(a, base.MemoryEA(m, v(u(xa)), 0, 4)))
	Lk = base.B2i32(u(lK) < u(bk))
	if u(lK) < u(bk) {
		goto lv
	}
	b7 = lH
lw:
	if u(lK) < u(bk) {
		goto lx
	}
	lL = lJ
ly:
	if lL != 0 {
		lH = b7
		lI = lL
		goto lu
	}
	if b7 == lG {
		goto C
	}
	Ll = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if Ll != bk {
		goto C
	}
	lM = *I(p.Add(a, v(u(c))+8))
	Lm = *I(p.Add(a, u(fM)))
	if Lm != 2 {
		goto lz
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	xb = b7 + lM<<1 + 34
lA:
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = xb
	Ln = *I(p.Add(a, v(u(c))+56))
	Lo = *I(p.Add(a, base.MemoryEA(m, v(u(Ln)), 32, 4)))
	if Lo != 15995884 {
		goto bx
	}
	if lM != 3 {
		goto bx
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	xc = 8
	if u(bk+-12449) < 90 {
		lN = xc
		goto dd
	}
	if u(bk+-65382) < 56 {
		lN = xc
		goto dd
	}
	if 85 < u(bk+-12353) {
		goto bx
	}
	lN = 2
dd:
	*I(p.Add(a, v(u(c))+52)) = 0
	ai = lN
	aj = N
	aa = Q
l:
	xB = 65535
	xC = ai & xB
	xD = 8
	LR = (xC<<(uint(xD)%32) | i(u(xC)>>(uint(xD)%32))) & xB
	*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))) = h(LR)
	lW = aa + 2
	if u(lW) < u(b4) {
		N = aj
		bi = lW
		goto db
	}
	ak = lW
	goto I
f:
	KY = *I(p.Add(a, v(u(c))+8))
	lm = KY + 1
	*I(p.Add(a, v(u(c))+8)) = lm
	if 3 < u(lm) {
		ak = dL
		goto I
	}
	if lm != 3 {
		goto de
	}
	KZ = *I(p.Add(a, v(u(c))+56))
	K0 = *I(p.Add(a, base.MemoryEA(m, v(u(KZ)), 32, 4)))
	if K0 != 15995884 {
		goto de
	}
	K1 = i(*B(p.Add(a, v(u(c))+70)))
	if K1&1 == 0 {
		ak = dL
		goto I
	}
de:
	K2 = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = K2
	ah = 0
	goto s
ey:
	*I(p.Add(a, v(u(c))+60)) = kV + -1
	*I(p.Add(a, v(u(c))+12)) = fw + vV
	o = vW
	goto j
lB:
	*I(p.Add(a, v(u(c))+60)) = wx
	KI = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = lk + KI<<1
	o = wy
	goto j
ez:
	if 4294967279 < u(dM) {
		goto lC
	}
	if u(fx) < u(as+3) {
		goto f
	}
	kX = i(*H(p.Add(a, base.MemoryEA(m, v(u(as)), 1, 2))))
	if kX&49344 != 32896 {
		goto f
	}
	vZ = fy << 12 & 61440
	kY = vZ | kX<<6&4032
	if u(kY) < 2048 {
		goto f
	}
	v0 = kY | i(u(kX)>>8)&63
	v1 = 3
	if u(kY) < 55296 {
		d = v0
		dN = v1
		goto aD
	}
	if 57344 <= u(vZ) {
		d = v0
		dN = v1
		goto aD
	}
	goto f
lC:
	if u(fx) < u(as+4) {
		goto f
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if fz&-1061109512 != -2139062032 {
		goto f
	}
	v2 = 4
	v3 = fz<<(uint(v2)%32)&258048 | fy<<18&1835008
	if u(v3+-1114112) <= 4293918719 {
		goto f
	}
	d = i(u(fz)>>10)&4032 | i(u(fz)>>24)&63 | v3
	dN = v2
	goto aD
b7:
	Kq = *I(p.Add(a, v(u(c))+56))
	we = *I(p.Add(a, base.MemoryEA(m, v(u(Kq)), 32, 4)))
	if we != 15995884 {
		goto aX
	}
	Kr = *I(p.Add(a, v(u(c))+8))
	switch Kr {
	case 0:
		goto lD
	default:
	case 3:
		goto lE
	}
aX:
	Ku = *I(p.Add(a, v(u(c))+28))
	Kv = *I(p.Add(a, base.MemoryEA(m, v(u(Ku)), 20, 4)))
	wf = *I(p.Add(a, base.MemoryEA(m, v(u(Kv+i(u(d)>>6)&32764)), 0, 4)))
	if wf != 0 {
		goto lF
	}
	if u(d+-55216) < 4294956112 {
		goto lG
	}
	wg = d + 21504
	wh = wg & 65535
	lf = base.I32_rem_u_s(wh, i(28))
	if lf != 0 {
		goto lH
	}
	wi = 0
lI:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = wi
	wj = 588
	wk = base.I32_div_u_s(wh, wj)
	*I(p.Add(a, v(u(c))+84)) = wk | 4352
	Kw = base.I32_div_u_s((wg-wk*wj)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Kw + 4449
	wl = c + 8
	if lf != 0 {
		goto lJ
	}
	fB = 2
lK:
	Kx = *I(p.Add(a, base.MemoryEA(m, v(u(wl)), 20, 4)))
	Ky = *I(p.Add(a, base.MemoryEA(m, v(u(Kx)), 20, 4)))
	lg = c + 84
	dO = c + 36
	wm = fB
lL:
	wn = *I(p.Add(a, base.MemoryEA(m, v(u(lg)), 0, 4)))
	wo = 6
	Kz = *I(p.Add(a, base.MemoryEA(m, v(u(Ky+i(u(wn)>>(uint(wo)%32))&67108860)), 0, 4)))
	lh = Kz + wn&255<<1
	KA = i(*H(p.Add(a, base.MemoryEA(m, v(u(lh)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dO+-4)), 0, 2))) = h(KA)
	KB = i(*H(p.Add(a, base.MemoryEA(m, v(u(lh)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dO+-2)), 0, 2))) = h(KB)
	KC = i(*H(p.Add(a, base.MemoryEA(m, v(u(lh)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 2))) = h(KC)
	wp = wm + -1
	if wp != 0 {
		lg = lg + 4
		dO = dO + wo
		wm = wp
		goto lL
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(wl)), 42, 2))) = h(fB)
	ws = fB + -1
lM:
	*I(p.Add(a, v(u(c))+60)) = ws
	*I(p.Add(a, v(u(c))+16)) = 3
	KF = *I(p.Add(a, v(u(c))+8))
	wt = KF << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + wt
	KG = i(*H(p.Add(a, base.MemoryEA(m, v(u(vT+wt)), 0, 2))))
	o = KG
	goto j
r:
	if v5&1 == 0 {
		goto df
	}
	wd = Fn65415(m, c+8, d, c+84)
	a = m.M
	Ko = m.ExcPending
	if Ko != 0 {
		goto b
	}
	if wd == 0 {
		goto df
	}
	Kp = i(*H(p.Add(a, base.MemoryEA(m, v(u(wd)), 0, 2))))
	o = Kp
	goto j
eB:
	cN = v8 + v7
	goto eC
eD:
	k5 = k1 + (k3 ^ -1)
	goto eE
eG:
	b5 = wa + v9
	goto eH
eI:
	lc = k8 + (la ^ -1)
	goto eJ
eK:
	wb = b5 + 30
	goto eL
bb:
	*I(p.Add(a, v(u(c))+52)) = 0
	Kn = i(*H(p.Add(a, base.MemoryEA(m, v(u(b5+ld<<1+28)), 0, 2))))
	o = Kn
	goto j
df:
	*I(p.Add(a, v(u(c))+52)) = d
	goto b7
dg:
	wy = i(*H(p.Add(a, base.MemoryEA(m, v(u(lk)), 0, 2))))
	if wy == 0 {
		goto b6
	}
	goto lB
lF:
	*I(p.Add(a, v(u(c))+16)) = 768
	wu = wf + d&255<<1
	wv = i(*H(p.Add(a, base.MemoryEA(m, v(u(wu)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = wv
	KH = *I(p.Add(a, v(u(c))+8))
	ww = wu + KH<<9 + 512
	*I(p.Add(a, v(u(c))+12)) = ww
	lk = ww
	wx = wv + -1
	goto dg
lG:
	if 6911 < u(d+-94208) {
		goto lN
	}
	KD = d + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(KD)
	bf = 64256
by:
	if we != 15995908 {
		wr = bf
		goto lO
	}
	switch bf + -64384 {
	case 0:
		goto lP
	case 1, 2, 3:
		goto lQ
	case 4:
		goto lR
	case 5:
		goto lS
	default:
	}
	switch bf + -64320 {
	case 0:
		goto lT
	case 1:
		goto lU
	default:
	}
	if bf == 64256 {
		b6 = 63009
		goto ah
	}
lQ:
	b6 = bf + -1438
ah:
	wr = b6 & 65535
lO:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(wr)
	ws = 1
	goto lM
lE:
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	li = 8
	if u(d+-12449) < 90 {
		o = li
		goto j
	}
	if u(d+-65382) < 56 {
		o = li
		goto j
	}
	if u(d+-12540) < 3 {
		o = li
		goto j
	}
	wq = 2
	if u(d+-12353) < 86 {
		o = wq
		goto j
	}
	if u(d+-12445) < 2 {
		o = wq
		goto j
	}
	lk = 14050636
	wx = -1
	goto dg
lD:
	Ks = i(*B(p.Add(a, v(u(c))+70)))
	if Ks != 0 {
		goto aX
	}
	if u(d+-12449) < 90 {
		goto av
	}
	if u(d+-65382) < 56 {
		goto av
	}
	if u(d+-12541) < 2 {
		goto av
	}
	if u(d+-12353) < 86 {
		goto av
	}
	if d == 12540 {
		goto av
	}
	if 1 < u(d+-12445) {
		goto aX
	}
av:
	Kt = 1
	*B(p.Add(a, v(u(c))+70)) = b(Kt)
	goto aX
lH:
	wi = lf + 4519
	goto lI
lJ:
	fB = 3
	goto lK
lN:
	KE = d | 32768
	*H(p.Add(a, v(u(c))+38)) = h(KE)
	lj = i(u(d) >> 15)
	if u(d+-178208) < 5762 {
		goto aY
	}
	if u(d+-177984) < 222 {
		goto aY
	}
	if u(d+-173824) < 4149 {
		goto aY
	}
	if u(d+-13312) < 6582 {
		goto aY
	}
	if 42710 < u(d+-131072) {
		goto lV
	}
aY:
	bf = lj | 64384
	goto by
lV:
	if u(d+-19968) < 20950 {
		goto lW
	}
	if 27 < u(d+-64014) {
		goto lX
	}
lW:
	bf = lj | 64320
	goto by
lX:
	bf = lj | 64448
	goto by
lS:
	b6 = 48579
	goto ah
lR:
	b6 = 48578
	goto ah
lP:
	b6 = 48577
	goto ah
lU:
	b6 = 48576
	goto ah
lT:
	b6 = 48575
	goto ah
lY:
	bh = o
	goto J
ca:
	wG = wB + -1
	if wG != 0 {
		dP = dP + 8
		wB = wG
		goto eM
	}
	goto lY
cb:
	bh = o - wC + wD
	goto J
cc:
	ah = Z | 768
	goto s
lg:
	lo = aB + -3
	goto lh
g:
	LM = *I(p.Add(a, v(u(c))+8))
	lV = LM + 1
	*I(p.Add(a, v(u(c))+8)) = lV
	if 3 < u(lV) {
		ak = Q
		goto I
	}
	if lV != 3 {
		goto dh
	}
	LN = *I(p.Add(a, v(u(c))+56))
	LO = *I(p.Add(a, base.MemoryEA(m, v(u(LN)), 32, 4)))
	if LO != 15995884 {
		goto dh
	}
	LP = i(*B(p.Add(a, v(u(c))+70)))
	if LP&1 == 0 {
		ak = Q
		goto I
	}
dh:
	LQ = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = LQ
	ai = 0
	aj = N + 512
	aa = Q
	goto l
lk:
	*I(p.Add(a, v(u(c))+60)) = lp + -1
	*I(p.Add(a, v(u(c))+12)) = fD + wK
	xA = 8
	LL = (lq<<(uint(xA)%32) | i(u(lq)>>(uint(xA)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 2))) = h(LL)
	lU = bi + 2
	if u(lU) < u(b4) {
		bi = lU
		goto db
	}
	ak = lU
	goto I
ln:
	*I(p.Add(a, v(u(c))+60)) = lu + -1
	*I(p.Add(a, v(u(c))+12)) = fI + wV
	ai = wW
	aj = N
	aa = cP
	goto l
bz:
	if fO&65535 != 0 {
		goto lZ
	}
	xz = 512
l0:
	ai = fO
	aj = N + xz
	aa = Q
	goto l
bx:
	*I(p.Add(a, v(u(c))+52)) = 0
	LK = i(*H(p.Add(a, base.MemoryEA(m, v(u(b7+lM<<1+28)), 0, 2))))
	fO = LK
	goto bz
l1:
	*I(p.Add(a, v(u(c))+60)) = xx
	LJ = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = lT + LJ<<1
	ai = xy
	aj = N
	aa = Q
	goto l
lo:
	if 4294967279 < u(dR) {
		goto l2
	}
	if u(fJ) < u(at+3) {
		goto g
	}
	lw = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 1, 2))))
	if lw&49344 != 32896 {
		goto g
	}
	wZ = fK << 12 & 61440
	lx = wZ | lw<<6&4032
	if u(lx) < 2048 {
		goto g
	}
	w0 = lx | i(u(lw)>>8)&63
	w1 = 3
	if u(lx) < 55296 {
		e = w0
		dS = w1
		goto aW
	}
	if 57344 <= u(wZ) {
		e = w0
		dS = w1
		goto aW
	}
	goto g
l2:
	if u(fJ) < u(at+4) {
		goto g
	}
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if fL&-1061109512 != -2139062032 {
		goto g
	}
	w2 = 4
	w3 = fL<<(uint(w2)%32)&258048 | fK<<18&1835008
	if u(w3+-1114112) <= 4293918719 {
		goto g
	}
	e = i(u(fL)>>10)&4032 | i(u(fL)>>24)&63 | w3
	dS = w2
	goto aW
dc:
	Lr = *I(p.Add(a, v(u(c))+56))
	xe = *I(p.Add(a, base.MemoryEA(m, v(u(Lr)), 32, 4)))
	if xe != 15995884 {
		goto aZ
	}
	Ls = *I(p.Add(a, v(u(c))+8))
	switch Ls {
	case 0:
		goto l3
	default:
	case 3:
		goto l4
	}
aZ:
	Lv = *I(p.Add(a, v(u(c))+28))
	Lw = *I(p.Add(a, base.MemoryEA(m, v(u(Lv)), 20, 4)))
	xf = *I(p.Add(a, base.MemoryEA(m, v(u(Lw+i(u(e)>>6)&32764)), 0, 4)))
	if xf != 0 {
		goto l5
	}
	if u(e+-55216) < 4294956112 {
		goto l6
	}
	xg = e + 21504
	xh = xg & 65535
	lO = base.I32_rem_u_s(xh, i(28))
	if lO != 0 {
		goto l7
	}
	xi = 0
l8:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = xi
	xj = 588
	xk = base.I32_div_u_s(xh, xj)
	*I(p.Add(a, v(u(c))+84)) = xk | 4352
	Lx = base.I32_div_u_s((xg-xk*xj)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Lx + 4449
	xl = c + 8
	if lO != 0 {
		goto l9
	}
	fN = 2
ma:
	Ly = *I(p.Add(a, base.MemoryEA(m, v(u(xl)), 20, 4)))
	Lz = *I(p.Add(a, base.MemoryEA(m, v(u(Ly)), 20, 4)))
	lP = c + 84
	dT = c + 36
	xm = fN
mb:
	xn = *I(p.Add(a, base.MemoryEA(m, v(u(lP)), 0, 4)))
	xo = 6
	LA = *I(p.Add(a, base.MemoryEA(m, v(u(Lz+i(u(xn)>>(uint(xo)%32))&67108860)), 0, 4)))
	lQ = LA + xn&255<<1
	LB = i(*H(p.Add(a, base.MemoryEA(m, v(u(lQ)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dT+-4)), 0, 2))) = h(LB)
	LC = i(*H(p.Add(a, base.MemoryEA(m, v(u(lQ)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dT+-2)), 0, 2))) = h(LC)
	LD = i(*H(p.Add(a, base.MemoryEA(m, v(u(lQ)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 2))) = h(LD)
	xp = xm + -1
	if xp != 0 {
		lP = lP + 4
		dT = dT + xo
		xm = xp
		goto mb
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(xl)), 42, 2))) = h(fN)
	xs = fN + -1
mc:
	*I(p.Add(a, v(u(c))+60)) = xs
	*I(p.Add(a, v(u(c))+16)) = 3
	LG = *I(p.Add(a, v(u(c))+8))
	xt = LG << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + xt
	LH = i(*H(p.Add(a, base.MemoryEA(m, v(u(vT+xt)), 0, 2))))
	fO = LH
	goto bz
C:
	if w5&1 == 0 {
		goto di
	}
	xd = Fn65415(m, c+8, e, c+84)
	a = m.M
	Lp = m.ExcPending
	if Lp != 0 {
		goto b
	}
	if xd == 0 {
		goto di
	}
	Lq = i(*H(p.Add(a, base.MemoryEA(m, v(u(xd)), 0, 2))))
	fO = Lq
	goto bz
lq:
	cQ = w8 + w7
	goto lr
ls:
	lE = lA + (lC ^ -1)
	goto lt
lv:
	b7 = xa + w9
	goto lw
lx:
	lL = lI + (lJ ^ -1)
	goto ly
lz:
	xb = b7 + 30
	goto lA
di:
	*I(p.Add(a, v(u(c))+52)) = e
	goto dc
dj:
	xy = i(*H(p.Add(a, base.MemoryEA(m, v(u(lT)), 0, 2))))
	if xy == 0 {
		goto aV
	}
	goto l1
l5:
	*I(p.Add(a, v(u(c))+16)) = 768
	xu = xf + e&255<<1
	xv = i(*H(p.Add(a, base.MemoryEA(m, v(u(xu)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = xv
	LI = *I(p.Add(a, v(u(c))+8))
	xw = xu + LI<<9 + 512
	*I(p.Add(a, v(u(c))+12)) = xw
	lT = xw
	xx = xv + -1
	goto dj
l6:
	if 6911 < u(e+-94208) {
		goto md
	}
	LE = e + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(LE)
	bl = 64256
bA:
	if xe != 15995908 {
		xr = bl
		goto me
	}
	switch bl + -64384 {
	case 0:
		goto mf
	case 1, 2, 3:
		goto mg
	case 4:
		goto mh
	case 5:
		goto mi
	default:
	}
	switch bl + -64320 {
	case 0:
		goto mj
	case 1:
		goto mk
	default:
	}
	if bl == 64256 {
		b8 = 63009
		goto ai
	}
mg:
	b8 = bl + -1438
ai:
	xr = b8 & 65535
me:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(xr)
	xs = 1
	goto mc
l4:
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	lR = 8
	if u(e+-12449) < 90 {
		ai = lR
		aj = N
		aa = Q
		goto l
	}
	if u(e+-65382) < 56 {
		ai = lR
		aj = N
		aa = Q
		goto l
	}
	if u(e+-12540) < 3 {
		ai = lR
		aj = N
		aa = Q
		goto l
	}
	xq = 2
	if u(e+-12353) < 86 {
		ai = xq
		aj = N
		aa = Q
		goto l
	}
	if u(e+-12445) < 2 {
		ai = xq
		aj = N
		aa = Q
		goto l
	}
	lT = 14050636
	xx = -1
	goto dj
l3:
	Lt = i(*B(p.Add(a, v(u(c))+70)))
	if Lt != 0 {
		goto aZ
	}
	if u(e+-12449) < 90 {
		goto aw
	}
	if u(e+-65382) < 56 {
		goto aw
	}
	if u(e+-12541) < 2 {
		goto aw
	}
	if u(e+-12353) < 86 {
		goto aw
	}
	if e == 12540 {
		goto aw
	}
	if 1 < u(e+-12445) {
		goto aZ
	}
aw:
	Lu = 1
	*B(p.Add(a, v(u(c))+70)) = b(Lu)
	goto aZ
l7:
	xi = lO + 4519
	goto l8
l9:
	fN = 3
	goto ma
md:
	LF = e | 32768
	*H(p.Add(a, v(u(c))+38)) = h(LF)
	lS = i(u(e) >> 15)
	if u(e+-178208) < 5762 {
		goto a0
	}
	if u(e+-177984) < 222 {
		goto a0
	}
	if u(e+-173824) < 4149 {
		goto a0
	}
	if u(e+-13312) < 6582 {
		goto a0
	}
	if 42710 < u(e+-131072) {
		goto ml
	}
a0:
	bl = lS | 64384
	goto bA
ml:
	if u(e+-19968) < 20950 {
		goto mm
	}
	if 27 < u(e+-64014) {
		goto mn
	}
mm:
	bl = lS | 64320
	goto bA
mn:
	bl = lS | 64448
	goto bA
mi:
	b8 = 48579
	goto ai
mh:
	b8 = 48578
	goto ai
mf:
	b8 = 48577
	goto ai
mk:
	b8 = 48576
	goto ai
mj:
	b8 = 48575
	goto ai
lZ:
	xz = 0
	goto l0
eN:
	xE = b4 - ak
	if xE == 0 {
		lX = b4
		goto cd
	}
	base.MemoryFill(m, ak, i(0), xE)
	lX = b4
	goto cd
du:
	if 3 < l5 {
		goto mo
	}
	mv = l4
mp:
	yv = b9 + -8
	MO = *I(p.Add(a, base.MemoryEA(m, v(u(xF)), 20, 4)))
	MP = *I(p.Add(a, base.MemoryEA(m, v(u(MO)), 0, 4)))
	av = MP + 512
	bp = l1
dk:
	yw = *I(p.Add(a, v(u(c))+60))
	if yw == 0 {
		goto mq
	}
	MQ = *I(p.Add(a, v(u(c))+16))
	yx = MQ << 1
	MR = *I(p.Add(a, v(u(c))+12))
	fW = MR
	mw = yw
mr:
	mx = i(*H(p.Add(a, base.MemoryEA(m, v(u(fW)), 0, 2))))
	if mx != 0 {
		goto ms
	}
	yy = fW + yx
	my = mw + -1
	if my != 0 {
		fW = yy
		mw = my
		goto mr
	}
	*I(p.Add(a, v(u(c))+60)) = my
	*I(p.Add(a, v(u(c))+12)) = yy
mq:
	yz = *I(p.Add(a, v(u(c))+20))
	if u(mv) <= u(yz) {
		cc = bp
		goto a1
	}
	if u(yv) <= u(bp) {
		cc = bp
		goto a1
	}
	d0 = yz
	bq = bp
mt:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 0, 4)))
	if (cU+16843009)&-2139062144 != 0 {
		f0 = d0
		cV = bq
		goto bB
	}
	if (cU+-538976288)&-2139062144 != 0 {
		f0 = d0
		cV = bq
		goto bB
	}
	fX = 1
	yA = i(*H(p.Add(a, base.MemoryEA(m, v(u(av+i(u(cU)>>24)<<(uint(fX)%32))), 0, 2))))
	mz = 255
	yB = i(*H(p.Add(a, base.MemoryEA(m, v(u(av+i(u(cU)>>16)&mz<<(uint(fX)%32))), 0, 2))))
	mA = 8
	yC = i(*H(p.Add(a, base.MemoryEA(m, v(u(av+i(u(cU)>>(uint(mA)%32))&mz<<(uint(fX)%32))), 0, 2))))
	yD = i(*H(p.Add(a, base.MemoryEA(m, v(u(av+cU&mz<<(uint(fX)%32))), 0, 2))))
	MS = (yD<<(uint(mA)%32) | i(u(yD)>>(uint(mA)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 2))) = h(MS)
	yE = 8
	MT = (yC<<(uint(yE)%32) | i(u(yC)>>(uint(yE)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bq+2)), 0, 2))) = h(MT)
	yF = 8
	MU = (yB<<(uint(yF)%32) | i(u(yB)>>(uint(yF)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bq+4)), 0, 2))) = h(MU)
	yG = 8
	MV = (yA<<(uint(yG)%32) | i(u(yA)>>(uint(yG)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bq+6)), 0, 2))) = h(MV)
	fY = bq + 8
	fZ = d0 + 4
	if u(mv) <= u(fZ) {
		f0 = fZ
		cV = fY
		goto bB
	}
	if u(fY) < u(yv) {
		d0 = fZ
		bq = fY
		goto mt
	}
	f0 = fZ
	cV = fY
bB:
	*I(p.Add(a, v(u(c))+20)) = f0
	yH = *I(p.Add(a, v(u(c))+60))
	if yH == 0 {
		cc = cV
		goto a1
	}
	MW = *I(p.Add(a, v(u(c))+16))
	yI = MW << 1
	MX = *I(p.Add(a, v(u(c))+12))
	f1 = MX
	mB = yH
mu:
	yJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(f1)), 0, 2))))
	if yJ != 0 {
		goto mv
	}
	yK = f1 + yI
	mC = mB + -1
	if mC != 0 {
		f1 = yK
		mB = mC
		goto mu
	}
	*I(p.Add(a, v(u(c))+60)) = mC
	*I(p.Add(a, v(u(c))+12)) = yK
	cc = cV
a1:
	aw = *I(p.Add(a, v(u(c))+20))
	f2 = *I(p.Add(a, v(u(c))+24))
	if u(f2) <= u(aw) {
		goto h
	}
	d1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	f3 = d1 & 255
	if -1 < d1 {
		r = f3
		d2 = 1
		goto a2
	}
	if 4294967263 < u(d1) {
		goto mw
	}
	if u(d1) < 4294967234 {
		goto h
	}
	if u(f2) < u(aw+2) {
		goto h
	}
	yL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 1, 1))))
	if yL&192 != 128 {
		goto h
	}
	r = yL&63 | f3<<6&1984
	d2 = 2
a2:
	*I(p.Add(a, v(u(c))+20)) = aw + d2
	cW = *I(p.Add(a, v(u(c))+28))
	MY = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 24, 1))))
	if MY != 1 {
		y2 = cW
		goto dl
	}
	yR = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 32, 4)))
	yS = i(*S(p.Add(a, base.MemoryEA(m, v(u(yR+r&4095)), 0, 1))))
	if -1 < yS {
		goto D
	}
	d3 = *I(p.Add(a, v(u(c))+52))
	MZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(yR+d3&4095)), 0, 1))))
	if MZ&64 == 0 {
		goto D
	}
	yT = *I(p.Add(a, v(u(cW))+28))
	mF = *I(p.Add(a, base.MemoryEA(m, v(u(yT)), 0, 4)))
	mG = *I(p.Add(a, base.MemoryEA(m, v(u(yT)), 4, 4)))
	if mF == mG {
		goto D
	}
	M0 = base.I32_div_s(mG-mF, i(84))
	mH = M0
	mI = mF
mx:
	mJ = i(u(mH) >> 1)
	yU = 84
	yV = mI + mJ*yU
	mK = *I(p.Add(a, base.MemoryEA(m, v(u(yV)), 0, 4)))
	M1 = base.B2i32(u(mK) < u(r))
	if u(mK) < u(r) {
		goto my
	}
	cX = mI
mz:
	if u(mK) < u(r) {
		goto mA
	}
	mL = mJ
mB:
	if mL != 0 {
		mH = mL
		mI = cX
		goto mx
	}
	if cX == mG {
		goto D
	}
	M2 = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4)))
	if M2 != r {
		goto D
	}
	mM = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 16, 4)))
	mN = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 20, 4)))
	if mM == mN {
		goto D
	}
	M3 = base.I32_div_s(mN-mM, i(84))
	mO = mM
	mP = M3
mC:
	mQ = i(u(mP) >> 1)
	yW = 84
	yX = mO + mQ*yW
	mR = *I(p.Add(a, base.MemoryEA(m, v(u(yX)), 0, 4)))
	M4 = base.B2i32(u(mR) < u(d3))
	if u(mR) < u(d3) {
		goto mD
	}
	cd = mO
mE:
	if u(mR) < u(d3) {
		goto mF
	}
	mS = mQ
mG:
	if mS != 0 {
		mO = cd
		mP = mS
		goto mC
	}
	if cd == mN {
		goto D
	}
	M5 = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if M5 != d3 {
		goto D
	}
	yY = *I(p.Add(a, v(u(c))+8))
	M6 = *I(p.Add(a, u(cW)))
	if M6 != 2 {
		goto mH
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	yZ = cd + yY<<1 + 34
mI:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = yZ
	M7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cd+yY<<1)), 28, 2))))
	f6 = M7
dm:
	if f6&65535 != 0 {
		goto mJ
	}
	zk = 512
mK:
	f7 = f6
	f8 = av + zk
	d5 = cc
bC:
	zn = 65535
	zo = f7 & zn
	zp = 8
	Nt = (zo<<(uint(zp)%32) | i(u(zo)>>(uint(zp)%32))) & zn
	*H(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 2))) = h(Nt)
	mZ = d5 + 2
	if u(mZ) < u(b9) {
		av = f8
		bp = mZ
		goto dk
	}
	bs = mZ
	goto ao
d:
	ML = *I(p.Add(a, v(u(c))+8))
	yt = ML + 1
	*I(p.Add(a, v(u(c))+8)) = yt
	if 2 < u(yt) {
		bs = fP
		goto ao
	}
	MM = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = MM
	al = 0
	goto n
mL:
	Mv = i(*H(p.Add(a, base.MemoryEA(m, v(u(x1)), 0, 2))))
	cT = Mv
	goto ay
dx:
	*I(p.Add(a, v(u(c))+60)) = lZ + -1
	*I(p.Add(a, v(u(c))+12)) = fQ + xJ
	cT = xK
	goto ay
mM:
	*I(p.Add(a, v(u(c))+60)) = yj + -1
	*I(p.Add(a, v(u(c))+12)) = ms + 2048
	cT = yk
	goto ay
dy:
	if 4294967279 < u(dU) {
		goto mN
	}
	if u(fR) < u(au+3) {
		goto d
	}
	l8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 1, 2))))
	if l8&49344 != 32896 {
		goto d
	}
	xN = fS << 12 & 61440
	l9 = xN | l8<<6&4032
	if u(l9) < 2048 {
		goto d
	}
	xO = l9 | i(u(l8)>>8)&63
	xP = 3
	if u(l9) < 55296 {
		q = xO
		dV = xP
		goto ax
	}
	if 57344 <= u(xN) {
		q = xO
		dV = xP
		goto ax
	}
	goto d
mN:
	if u(fR) < u(au+4) {
		goto d
	}
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if fT&-1061109512 != -2139062032 {
		goto d
	}
	xQ = 4
	xR = fT<<(uint(xQ)%32)&258048 | fS<<18&1835008
	if u(xR+-1114112) <= 4293918719 {
		goto d
	}
	q = i(u(fT)>>10)&4032 | i(u(fT)>>24)&63 | xR
	dV = xQ
	goto ax
bM:
	Mg = *I(p.Add(a, base.MemoryEA(m, v(u(x3)), 20, 4)))
	x4 = *I(p.Add(a, base.MemoryEA(m, v(u(Mg+i(u(q)>>6)&32764)), 0, 4)))
	if x4 != 0 {
		goto mO
	}
	if u(q+-55216) < 4294956112 {
		goto mP
	}
	x5 = q + 21504
	x6 = x5 & 65535
	mo = base.I32_rem_u_s(x6, i(28))
	if mo != 0 {
		goto mQ
	}
	x7 = 0
mR:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = x7
	x8 = 588
	x9 = base.I32_div_u_s(x6, x8)
	*I(p.Add(a, v(u(c))+84)) = x9 | 4352
	Mh = base.I32_div_u_s((x5-x9*x8)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Mh + 4449
	ya = c + 8
	if mo != 0 {
		goto mS
	}
	fU = 2
mT:
	Mi = *I(p.Add(a, base.MemoryEA(m, v(u(ya)), 20, 4)))
	Mj = *I(p.Add(a, base.MemoryEA(m, v(u(Mi)), 20, 4)))
	mp = c + 84
	dX = c + 36
	yb = fU
mU:
	yc = *I(p.Add(a, base.MemoryEA(m, v(u(mp)), 0, 4)))
	yd = 6
	Mk = *I(p.Add(a, base.MemoryEA(m, v(u(Mj+i(u(yc)>>(uint(yd)%32))&67108860)), 0, 4)))
	mq = Mk + yc&255<<1
	Ml = i(*H(p.Add(a, base.MemoryEA(m, v(u(mq)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dX+-4)), 0, 2))) = h(Ml)
	Mm = i(*H(p.Add(a, base.MemoryEA(m, v(u(mq)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dX+-2)), 0, 2))) = h(Mm)
	Mn = i(*H(p.Add(a, base.MemoryEA(m, v(u(mq)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dX)), 0, 2))) = h(Mn)
	ye = yb + -1
	if ye != 0 {
		mp = mp + 4
		dX = dX + yd
		yb = ye
		goto mU
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(ya)), 42, 2))) = h(fU)
	yg = fU + -1
mV:
	*I(p.Add(a, v(u(c))+60)) = yg
	*I(p.Add(a, v(u(c))+16)) = 3
	Ms = *I(p.Add(a, v(u(c))+8))
	yh = Ms << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + yh
	Mt = i(*H(p.Add(a, base.MemoryEA(m, v(u(xH+yh)), 0, 2))))
	cT = Mt
	goto ay
m:
	if xT&1 == 0 {
		x2 = cR
		goto mW
	}
	x1 = Fn65415(m, c+8, q, c+84)
	a = m.M
	Me = m.ExcPending
	if Me != 0 {
		goto b
	}
	if x1 != 0 {
		goto mL
	}
	Mf = *I(p.Add(a, v(u(c))+28))
	x2 = Mf
mW:
	*I(p.Add(a, v(u(c))+52)) = q
	x3 = x2
	goto bM
dA:
	cS = xW + xV
	goto dB
dC:
	mg = mc + (me ^ -1)
	goto dD
dF:
	ca = xY + xX
	goto dG
dH:
	mn = mk + (ml ^ -1)
	goto dI
dJ:
	x0 = ca + 30
	goto dK
mO:
	*I(p.Add(a, v(u(c))+16)) = 768
	yi = x4 + q&255<<1
	yj = i(*H(p.Add(a, base.MemoryEA(m, v(u(yi)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = yj
	Mu = *I(p.Add(a, v(u(c))+8))
	ms = yi + Mu<<9
	*I(p.Add(a, v(u(c))+12)) = ms + 512
	yk = i(*H(p.Add(a, base.MemoryEA(m, v(u(ms)), 512, 2))))
	if yk == 0 {
		goto bL
	}
	goto mM
mP:
	if 6911 < u(q+-94208) {
		goto mX
	}
	Mo = q + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Mo)
	bm = 64256
bD:
	Mq = *I(p.Add(a, v(u(c))+56))
	Mr = *I(p.Add(a, base.MemoryEA(m, v(u(Mq)), 32, 4)))
	if Mr != 15995908 {
		yf = bm
		goto mY
	}
	switch bm + -64384 {
	case 0:
		goto mZ
	case 1, 2, 3:
		goto m0
	case 4:
		goto m1
	case 5:
		goto m2
	default:
	}
	switch bm + -64320 {
	case 0:
		goto m3
	case 1:
		goto m4
	default:
	}
	if bm == 64256 {
		cb = 63009
		goto aj
	}
m0:
	cb = bm + -1438
aj:
	yf = cb & 65535
mY:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(yf)
	yg = 1
	goto mV
mQ:
	x7 = mo + 4519
	goto mR
mS:
	fU = 3
	goto mT
mX:
	Mp = q | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Mp)
	mr = i(u(q) >> 15)
	if u(q+-178208) < 5762 {
		goto a3
	}
	if u(q+-177984) < 222 {
		goto a3
	}
	if u(q+-173824) < 4149 {
		goto a3
	}
	if u(q+-13312) < 6582 {
		goto a3
	}
	if 42710 < u(q+-131072) {
		goto m5
	}
a3:
	bm = mr | 64384
	goto bD
m5:
	if u(q+-19968) < 20950 {
		goto m6
	}
	if 27 < u(q+-64014) {
		goto m7
	}
m6:
	bm = mr | 64320
	goto bD
m7:
	bm = mr | 64448
	goto bD
m2:
	cb = 48579
	goto aj
m1:
	cb = 48578
	goto aj
mZ:
	cb = 48577
	goto aj
m4:
	cb = 48576
	goto aj
m3:
	cb = 48575
	goto aj
m8:
	bo = ab
	goto F
bO:
	ys = yn + -1
	if ys != 0 {
		dZ = dZ + 8
		yn = ys
		goto dL
	}
	goto m8
bP:
	bo = ab - yo + yp
	goto F
bQ:
	al = ac | 768
	goto n
mo:
	mv = aB + -3
	goto mp
h:
	Nr = *I(p.Add(a, v(u(c))+8))
	zm = Nr + 1
	*I(p.Add(a, v(u(c))+8)) = zm
	if 2 < u(zm) {
		bs = cc
		goto ao
	}
	Ns = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = Ns
	f7 = 0
	f8 = av + 512
	d5 = cc
	goto bC
ms:
	*I(p.Add(a, v(u(c))+60)) = mw + -1
	*I(p.Add(a, v(u(c))+12)) = fW + yx
	zl = 8
	Nq = (mx<<(uint(zl)%32) | i(u(mx)>>(uint(zl)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 2))) = h(Nq)
	mY = bp + 2
	if u(mY) < u(b9) {
		bp = mY
		goto dk
	}
	bs = mY
	goto ao
mv:
	*I(p.Add(a, v(u(c))+60)) = mB + -1
	*I(p.Add(a, v(u(c))+12)) = f1 + yI
	f7 = yJ
	f8 = av
	d5 = cV
	goto bC
m9:
	Np = i(*H(p.Add(a, base.MemoryEA(m, v(u(y0)), 0, 2))))
	f6 = Np
	goto dm
na:
	*I(p.Add(a, v(u(c))+60)) = zi + -1
	*I(p.Add(a, v(u(c))+12)) = mX + 2048
	f7 = zj
	f8 = av
	d5 = cc
	goto bC
mw:
	if 4294967279 < u(d1) {
		goto nb
	}
	if u(f2) < u(aw+3) {
		goto h
	}
	mD = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 1, 2))))
	if mD&49344 != 32896 {
		goto h
	}
	yM = f3 << 12 & 61440
	mE = yM | mD<<6&4032
	if u(mE) < 2048 {
		goto h
	}
	yN = mE | i(u(mD)>>8)&63
	yO = 3
	if u(mE) < 55296 {
		r = yN
		d2 = yO
		goto a2
	}
	if 57344 <= u(yM) {
		r = yN
		d2 = yO
		goto a2
	}
	goto h
nb:
	if u(f2) < u(aw+4) {
		goto h
	}
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if f4&-1061109512 != -2139062032 {
		goto h
	}
	yP = 4
	yQ = f4<<(uint(yP)%32)&258048 | f3<<18&1835008
	if u(yQ+-1114112) <= 4293918719 {
		goto h
	}
	r = i(u(f4)>>10)&4032 | i(u(f4)>>24)&63 | yQ
	d2 = yP
	goto a2
dl:
	Na = *I(p.Add(a, base.MemoryEA(m, v(u(y2)), 20, 4)))
	y3 = *I(p.Add(a, base.MemoryEA(m, v(u(Na+i(u(r)>>6)&32764)), 0, 4)))
	if y3 != 0 {
		goto nc
	}
	if u(r+-55216) < 4294956112 {
		goto nd
	}
	y4 = r + 21504
	y5 = y4 & 65535
	mT = base.I32_rem_u_s(y5, i(28))
	if mT != 0 {
		goto ne
	}
	y6 = 0
nf:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = y6
	y7 = 588
	y8 = base.I32_div_u_s(y5, y7)
	*I(p.Add(a, v(u(c))+84)) = y8 | 4352
	Nb = base.I32_div_u_s((y4-y8*y7)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Nb + 4449
	y9 = c + 8
	if mT != 0 {
		goto ng
	}
	f5 = 2
nh:
	Nc = *I(p.Add(a, base.MemoryEA(m, v(u(y9)), 20, 4)))
	Nd = *I(p.Add(a, base.MemoryEA(m, v(u(Nc)), 20, 4)))
	mU = c + 84
	d4 = c + 36
	za = f5
ni:
	zb = *I(p.Add(a, base.MemoryEA(m, v(u(mU)), 0, 4)))
	zc = 6
	Ne = *I(p.Add(a, base.MemoryEA(m, v(u(Nd+i(u(zb)>>(uint(zc)%32))&67108860)), 0, 4)))
	mV = Ne + zb&255<<1
	Nf = i(*H(p.Add(a, base.MemoryEA(m, v(u(mV)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d4+-4)), 0, 2))) = h(Nf)
	Ng = i(*H(p.Add(a, base.MemoryEA(m, v(u(mV)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d4+-2)), 0, 2))) = h(Ng)
	Nh = i(*H(p.Add(a, base.MemoryEA(m, v(u(mV)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d4)), 0, 2))) = h(Nh)
	zd = za + -1
	if zd != 0 {
		mU = mU + 4
		d4 = d4 + zc
		za = zd
		goto ni
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(y9)), 42, 2))) = h(f5)
	zf = f5 + -1
nj:
	*I(p.Add(a, v(u(c))+60)) = zf
	*I(p.Add(a, v(u(c))+16)) = 3
	Nm = *I(p.Add(a, v(u(c))+8))
	zg = Nm << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + zg
	Nn = i(*H(p.Add(a, base.MemoryEA(m, v(u(xH+zg)), 0, 2))))
	f6 = Nn
	goto dm
D:
	if yS&1 == 0 {
		y1 = cW
		goto nk
	}
	y0 = Fn65415(m, c+8, r, c+84)
	a = m.M
	M8 = m.ExcPending
	if M8 != 0 {
		goto b
	}
	if y0 != 0 {
		goto m9
	}
	M9 = *I(p.Add(a, v(u(c))+28))
	y1 = M9
nk:
	*I(p.Add(a, v(u(c))+52)) = r
	y2 = y1
	goto dl
my:
	cX = yV + yU
	goto mz
mA:
	mL = mH + (mJ ^ -1)
	goto mB
mD:
	cd = yX + yW
	goto mE
mF:
	mS = mP + (mQ ^ -1)
	goto mG
mH:
	yZ = cd + 30
	goto mI
nc:
	*I(p.Add(a, v(u(c))+16)) = 768
	zh = y3 + r&255<<1
	zi = i(*H(p.Add(a, base.MemoryEA(m, v(u(zh)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = zi
	No = *I(p.Add(a, v(u(c))+8))
	mX = zh + No<<9
	*I(p.Add(a, v(u(c))+12)) = mX + 512
	zj = i(*H(p.Add(a, base.MemoryEA(m, v(u(mX)), 512, 2))))
	if zj == 0 {
		goto a1
	}
	goto na
nd:
	if 6911 < u(r+-94208) {
		goto nl
	}
	Ni = r + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Ni)
	br = 64256
bE:
	Nk = *I(p.Add(a, v(u(c))+56))
	Nl = *I(p.Add(a, base.MemoryEA(m, v(u(Nk)), 32, 4)))
	if Nl != 15995908 {
		ze = br
		goto nm
	}
	switch br + -64384 {
	case 0:
		goto nn
	case 1, 2, 3:
		goto no
	case 4:
		goto np
	case 5:
		goto nq
	default:
	}
	switch br + -64320 {
	case 0:
		goto nr
	case 1:
		goto ns
	default:
	}
	if br == 64256 {
		ce = 63009
		goto ak
	}
no:
	ce = br + -1438
ak:
	ze = ce & 65535
nm:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(ze)
	zf = 1
	goto nj
ne:
	y6 = mT + 4519
	goto nf
ng:
	f5 = 3
	goto nh
nl:
	Nj = r | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Nj)
	mW = i(u(r) >> 15)
	if u(r+-178208) < 5762 {
		goto a4
	}
	if u(r+-177984) < 222 {
		goto a4
	}
	if u(r+-173824) < 4149 {
		goto a4
	}
	if u(r+-13312) < 6582 {
		goto a4
	}
	if 42710 < u(r+-131072) {
		goto nt
	}
a4:
	br = mW | 64384
	goto bE
nt:
	if u(r+-19968) < 20950 {
		goto nu
	}
	if 27 < u(r+-64014) {
		goto nv
	}
nu:
	br = mW | 64320
	goto bE
nv:
	br = mW | 64448
	goto bE
nq:
	ce = 48579
	goto ak
np:
	ce = 48578
	goto ak
nn:
	ce = 48577
	goto ak
ns:
	ce = 48576
	goto ak
nr:
	ce = 48575
	goto ak
mJ:
	zk = 0
	goto mK
dM:
	zq = b9 - bs
	if zq == 0 {
		m0 = b9
		goto bR
	}
	base.MemoryFill(m, bs, i(0), zq)
	m0 = b9
	goto bR
ec:
	if 3 < l5 {
		goto nw
	}
	nr = l4
nx:
	Ai = cf + -8
	Oj = *I(p.Add(a, base.MemoryEA(m, v(u(zr)), 20, 4)))
	Ok = *I(p.Add(a, base.MemoryEA(m, v(u(Oj)), 0, 4)))
	ay = Ok + 512
	bw = l1
dn:
	Aj = *I(p.Add(a, v(u(c))+60))
	if Aj == 0 {
		goto ny
	}
	Ol = *I(p.Add(a, v(u(c))+16))
	Ak = Ol << 1
	Om = *I(p.Add(a, v(u(c))+12))
	gg = Om
	ns = Aj
nz:
	nt = i(*H(p.Add(a, base.MemoryEA(m, v(u(gg)), 0, 2))))
	if nt != 0 {
		goto nA
	}
	Al = gg + Ak
	nu = ns + -1
	if nu != 0 {
		gg = Al
		ns = nu
		goto nz
	}
	*I(p.Add(a, v(u(c))+60)) = nu
	*I(p.Add(a, v(u(c))+12)) = Al
ny:
	Am = *I(p.Add(a, v(u(c))+20))
	if u(nr) <= u(Am) {
		ci = bw
		goto a5
	}
	if u(Ai) <= u(bw) {
		ci = bw
		goto a5
	}
	ec = Am
	bx = bw
nB:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 4)))
	if (c1+16843009)&-2139062144 != 0 {
		gk = ec
		c2 = bx
		goto bF
	}
	if (c1+-538976288)&-2139062144 != 0 {
		gk = ec
		c2 = bx
		goto bF
	}
	gh = 1
	An = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(c1)>>24)<<(uint(gh)%32))), 0, 2))))
	nv = 255
	Ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(c1)>>16)&nv<<(uint(gh)%32))), 0, 2))))
	nw = 8
	Ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(c1)>>(uint(nw)%32))&nv<<(uint(gh)%32))), 0, 2))))
	Aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay+c1&nv<<(uint(gh)%32))), 0, 2))))
	On = (Aq<<(uint(nw)%32) | i(u(Aq)>>(uint(nw)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 2))) = h(On)
	Ar = 8
	Oo = (Ap<<(uint(Ar)%32) | i(u(Ap)>>(uint(Ar)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bx+2)), 0, 2))) = h(Oo)
	As = 8
	Op = (Ao<<(uint(As)%32) | i(u(Ao)>>(uint(As)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bx+4)), 0, 2))) = h(Op)
	At = 8
	Oq = (An<<(uint(At)%32) | i(u(An)>>(uint(At)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bx+6)), 0, 2))) = h(Oq)
	gi = bx + 8
	gj = ec + 4
	if u(nr) <= u(gj) {
		gk = gj
		c2 = gi
		goto bF
	}
	if u(gi) < u(Ai) {
		ec = gj
		bx = gi
		goto nB
	}
	gk = gj
	c2 = gi
bF:
	*I(p.Add(a, v(u(c))+20)) = gk
	Au = *I(p.Add(a, v(u(c))+60))
	if Au == 0 {
		ci = c2
		goto a5
	}
	Or = *I(p.Add(a, v(u(c))+16))
	Av = Or << 1
	Os = *I(p.Add(a, v(u(c))+12))
	gl = Os
	nx = Au
nC:
	Aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(gl)), 0, 2))))
	if Aw != 0 {
		goto nD
	}
	Ax = gl + Av
	ny = nx + -1
	if ny != 0 {
		gl = Ax
		nx = ny
		goto nC
	}
	*I(p.Add(a, v(u(c))+60)) = ny
	*I(p.Add(a, v(u(c))+12)) = Ax
	ci = c2
a5:
	az = *I(p.Add(a, v(u(c))+20))
	gm = *I(p.Add(a, v(u(c))+24))
	if u(gm) <= u(az) {
		goto i
	}
	ed = i(*S(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	gn = ed & 255
	if -1 < ed {
		t = gn
		ee = 1
		goto a6
	}
	if 4294967263 < u(ed) {
		goto nE
	}
	if u(ed) < 4294967234 {
		goto i
	}
	if u(gm) < u(az+2) {
		goto i
	}
	Ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 1, 1))))
	if Ay&192 != 128 {
		goto i
	}
	t = Ay&63 | gn<<6&1984
	ee = 2
a6:
	*I(p.Add(a, v(u(c))+20)) = az + ee
	c3 = *I(p.Add(a, v(u(c))+28))
	Ot = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 24, 1))))
	if Ot != 1 {
		AP = c3
		goto do
	}
	AE = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 32, 4)))
	AF = i(*S(p.Add(a, base.MemoryEA(m, v(u(AE+t&4095)), 0, 1))))
	if -1 < AF {
		goto E
	}
	ef = *I(p.Add(a, v(u(c))+52))
	Ou = i(*B(p.Add(a, base.MemoryEA(m, v(u(AE+ef&4095)), 0, 1))))
	if Ou&64 == 0 {
		goto E
	}
	AG = *I(p.Add(a, v(u(c3))+28))
	nB = *I(p.Add(a, base.MemoryEA(m, v(u(AG)), 0, 4)))
	nC = *I(p.Add(a, base.MemoryEA(m, v(u(AG)), 4, 4)))
	if nB == nC {
		goto E
	}
	Ov = base.I32_div_s(nC-nB, i(84))
	nD = Ov
	nE = nB
nF:
	nF = i(u(nD) >> 1)
	AH = 84
	AI = nE + nF*AH
	nG = *I(p.Add(a, base.MemoryEA(m, v(u(AI)), 0, 4)))
	Ow = base.B2i32(u(nG) < u(t))
	if u(nG) < u(t) {
		goto nG
	}
	c4 = nE
nH:
	if u(nG) < u(t) {
		goto nI
	}
	nH = nF
nJ:
	if nH != 0 {
		nD = nH
		nE = c4
		goto nF
	}
	if c4 == nC {
		goto E
	}
	Ox = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4)))
	if Ox != t {
		goto E
	}
	nI = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 16, 4)))
	nJ = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 20, 4)))
	if nI == nJ {
		goto E
	}
	Oy = base.I32_div_s(nJ-nI, i(84))
	nK = nI
	nL = Oy
nK:
	nM = i(u(nL) >> 1)
	AJ = 84
	AK = nK + nM*AJ
	nN = *I(p.Add(a, base.MemoryEA(m, v(u(AK)), 0, 4)))
	Oz = base.B2i32(u(nN) < u(ef))
	if u(nN) < u(ef) {
		goto nL
	}
	cj = nK
nM:
	if u(nN) < u(ef) {
		goto nN
	}
	nO = nM
nO:
	if nO != 0 {
		nK = cj
		nL = nO
		goto nK
	}
	if cj == nJ {
		goto E
	}
	OA = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	if OA != ef {
		goto E
	}
	AL = *I(p.Add(a, v(u(c))+8))
	OB = *I(p.Add(a, u(c3)))
	if OB != 2 {
		goto nP
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	AM = cj + AL<<1 + 34
nQ:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = AM
	OC = i(*H(p.Add(a, base.MemoryEA(m, v(u(cj+AL<<1)), 28, 2))))
	gr = OC
dp:
	if gr&65535 != 0 {
		goto nR
	}
	A7 = 512
nS:
	gs = gr
	gt = ay + A7
	eh = ci
bG:
	Bb = 65535
	Bc = gs & Bb
	Bd = 8
	OY = (Bc<<(uint(Bd)%32) | i(u(Bc)>>(uint(Bd)%32))) & Bb
	*H(p.Add(a, base.MemoryEA(m, v(u(eh)), 0, 2))) = h(OY)
	nV = eh + 2
	if u(nV) < u(cf) {
		ay = gt
		bw = nV
		goto dn
	}
	bz = nV
	goto ap
e:
	Og = *I(p.Add(a, v(u(c))+8))
	Af = 1
	Ag = Og + Af
	*I(p.Add(a, v(u(c))+8)) = Ag
	if u(Af) < u(Ag) {
		bz = f9
		goto ap
	}
	Oh = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = Oh
	am = 0
	goto q
nT:
	N0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(zN)), 0, 2))))
	c0 = N0
	goto aC
ef:
	*I(p.Add(a, v(u(c))+60)) = m2 + -1
	*I(p.Add(a, v(u(c))+12)) = ga + zv
	c0 = zw
	goto aC
nU:
	*I(p.Add(a, v(u(c))+60)) = z5 + -1
	*I(p.Add(a, v(u(c))+12)) = no + 2048
	c0 = z6
	goto aC
eg:
	if 4294967279 < u(d6) {
		goto nV
	}
	if u(gb) < u(ax+3) {
		goto e
	}
	m4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 1, 2))))
	if m4&49344 != 32896 {
		goto e
	}
	zz = gc << 12 & 61440
	m5 = zz | m4<<6&4032
	if u(m5) < 2048 {
		goto e
	}
	zA = m5 | i(u(m4)>>8)&63
	zB = 3
	if u(m5) < 55296 {
		s = zA
		d7 = zB
		goto aB
	}
	if 57344 <= u(zz) {
		s = zA
		d7 = zB
		goto aB
	}
	goto e
nV:
	if u(gb) < u(ax+4) {
		goto e
	}
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if gd&-1061109512 != -2139062032 {
		goto e
	}
	zC = 4
	zD = gd<<(uint(zC)%32)&258048 | gc<<18&1835008
	if u(zD+-1114112) <= 4293918719 {
		goto e
	}
	s = i(u(gd)>>10)&4032 | i(u(gd)>>24)&63 | zD
	d7 = zC
	goto aB
bZ:
	NL = *I(p.Add(a, base.MemoryEA(m, v(u(zP)), 20, 4)))
	zQ = *I(p.Add(a, base.MemoryEA(m, v(u(NL+i(u(s)>>6)&32764)), 0, 4)))
	if zQ != 0 {
		goto nW
	}
	if u(s+-55216) < 4294956112 {
		goto nX
	}
	zR = s + 21504
	zS = zR & 65535
	nk = base.I32_rem_u_s(zS, i(28))
	if nk != 0 {
		goto nY
	}
	zT = 0
nZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = zT
	zU = 588
	zV = base.I32_div_u_s(zS, zU)
	*I(p.Add(a, v(u(c))+84)) = zV | 4352
	NM = base.I32_div_u_s((zR-zV*zU)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = NM + 4449
	zW = c + 8
	if nk != 0 {
		goto n0
	}
	ge = 2
n1:
	NN = *I(p.Add(a, base.MemoryEA(m, v(u(zW)), 20, 4)))
	NO = *I(p.Add(a, base.MemoryEA(m, v(u(NN)), 20, 4)))
	nl = c + 84
	d9 = c + 36
	zX = ge
n2:
	zY = *I(p.Add(a, base.MemoryEA(m, v(u(nl)), 0, 4)))
	zZ = 6
	NP = *I(p.Add(a, base.MemoryEA(m, v(u(NO+i(u(zY)>>(uint(zZ)%32))&67108860)), 0, 4)))
	nm = NP + zY&255<<1
	NQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(nm)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d9+-4)), 0, 2))) = h(NQ)
	NR = i(*H(p.Add(a, base.MemoryEA(m, v(u(nm)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d9+-2)), 0, 2))) = h(NR)
	NS = i(*H(p.Add(a, base.MemoryEA(m, v(u(nm)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 2))) = h(NS)
	z0 = zX + -1
	if z0 != 0 {
		nl = nl + 4
		d9 = d9 + zZ
		zX = z0
		goto n2
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(zW)), 42, 2))) = h(ge)
	z2 = ge + -1
n3:
	*I(p.Add(a, v(u(c))+60)) = z2
	*I(p.Add(a, v(u(c))+16)) = 3
	NX = *I(p.Add(a, v(u(c))+8))
	z3 = NX << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + z3
	NY = i(*H(p.Add(a, base.MemoryEA(m, v(u(zt+z3)), 0, 2))))
	c0 = NY
	goto aC
p:
	if zF&1 == 0 {
		zO = cY
		goto n4
	}
	zN = Fn65415(m, c+8, s, c+84)
	a = m.M
	NJ = m.ExcPending
	if NJ != 0 {
		goto b
	}
	if zN != 0 {
		goto nT
	}
	NK = *I(p.Add(a, v(u(c))+28))
	zO = NK
n4:
	*I(p.Add(a, v(u(c))+52)) = s
	zP = zO
	goto bZ
ei:
	cZ = zI + zH
	goto ej
ek:
	nc = m8 + (na ^ -1)
	goto el
en:
	cg = zK + zJ
	goto eo
ep:
	nj = ng + (nh ^ -1)
	goto eq
er:
	zM = cg + 30
	goto es
nW:
	*I(p.Add(a, v(u(c))+16)) = 768
	z4 = zQ + s&255<<1
	z5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(z4)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = z5
	NZ = *I(p.Add(a, v(u(c))+8))
	no = z4 + NZ<<9
	*I(p.Add(a, v(u(c))+12)) = no + 512
	z6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(no)), 512, 2))))
	if z6 == 0 {
		goto bY
	}
	goto nU
nX:
	if 6911 < u(s+-94208) {
		goto n5
	}
	NT = s + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(NT)
	bt = 64256
bH:
	NV = *I(p.Add(a, v(u(c))+56))
	NW = *I(p.Add(a, base.MemoryEA(m, v(u(NV)), 32, 4)))
	if NW != 15995908 {
		z1 = bt
		goto n6
	}
	switch bt + -64384 {
	case 0:
		goto n7
	case 1, 2, 3:
		goto n8
	case 4:
		goto n9
	case 5:
		goto oa
	default:
	}
	switch bt + -64320 {
	case 0:
		goto ob
	case 1:
		goto oc
	default:
	}
	if bt == 64256 {
		ch = 63009
		goto al
	}
n8:
	ch = bt + -1438
al:
	z1 = ch & 65535
n6:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(z1)
	z2 = 1
	goto n3
nY:
	zT = nk + 4519
	goto nZ
n0:
	ge = 3
	goto n1
n5:
	NU = s | 32768
	*H(p.Add(a, v(u(c))+38)) = h(NU)
	nn = i(u(s) >> 15)
	if u(s+-178208) < 5762 {
		goto a7
	}
	if u(s+-177984) < 222 {
		goto a7
	}
	if u(s+-173824) < 4149 {
		goto a7
	}
	if u(s+-13312) < 6582 {
		goto a7
	}
	if 42710 < u(s+-131072) {
		goto od
	}
a7:
	bt = nn | 64384
	goto bH
od:
	if u(s+-19968) < 20950 {
		goto oe
	}
	if 27 < u(s+-64014) {
		goto of
	}
oe:
	bt = nn | 64320
	goto bH
of:
	bt = nn | 64448
	goto bH
oa:
	ch = 48579
	goto al
n9:
	ch = 48578
	goto al
n7:
	ch = 48577
	goto al
oc:
	ch = 48576
	goto al
ob:
	ch = 48575
	goto al
og:
	bv = ad
	goto H
b1:
	Ae = z9 + -1
	if Ae != 0 {
		eb = eb + 8
		z9 = Ae
		goto et
	}
	goto og
b2:
	bv = ad - Aa + Ab
	goto H
b3:
	am = ae | 768
	goto q
nw:
	nr = aB + -3
	goto nx
i:
	OW = *I(p.Add(a, v(u(c))+8))
	A9 = 1
	Ba = OW + A9
	*I(p.Add(a, v(u(c))+8)) = Ba
	if u(A9) < u(Ba) {
		bz = ci
		goto ap
	}
	OX = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = OX
	gs = 0
	gt = ay + 512
	eh = ci
	goto bG
nA:
	*I(p.Add(a, v(u(c))+60)) = ns + -1
	*I(p.Add(a, v(u(c))+12)) = gg + Ak
	A8 = 8
	OV = (nt<<(uint(A8)%32) | i(u(nt)>>(uint(A8)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 2))) = h(OV)
	nU = bw + 2
	if u(nU) < u(cf) {
		bw = nU
		goto dn
	}
	bz = nU
	goto ap
nD:
	*I(p.Add(a, v(u(c))+60)) = nx + -1
	*I(p.Add(a, v(u(c))+12)) = gl + Av
	gs = Aw
	gt = ay
	eh = c2
	goto bG
oh:
	OU = i(*H(p.Add(a, base.MemoryEA(m, v(u(AN)), 0, 2))))
	gr = OU
	goto dp
oi:
	*I(p.Add(a, v(u(c))+60)) = A5 + -1
	*I(p.Add(a, v(u(c))+12)) = nT + 2048
	gs = A6
	gt = ay
	eh = ci
	goto bG
nE:
	if 4294967279 < u(ed) {
		goto oj
	}
	if u(gm) < u(az+3) {
		goto i
	}
	nz = i(*H(p.Add(a, base.MemoryEA(m, v(u(az)), 1, 2))))
	if nz&49344 != 32896 {
		goto i
	}
	Az = gn << 12 & 61440
	nA = Az | nz<<6&4032
	if u(nA) < 2048 {
		goto i
	}
	AA = nA | i(u(nz)>>8)&63
	AB = 3
	if u(nA) < 55296 {
		t = AA
		ee = AB
		goto a6
	}
	if 57344 <= u(Az) {
		t = AA
		ee = AB
		goto a6
	}
	goto i
oj:
	if u(gm) < u(az+4) {
		goto i
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if gp&-1061109512 != -2139062032 {
		goto i
	}
	AC = 4
	AD = gp<<(uint(AC)%32)&258048 | gn<<18&1835008
	if u(AD+-1114112) <= 4293918719 {
		goto i
	}
	t = i(u(gp)>>10)&4032 | i(u(gp)>>24)&63 | AD
	ee = AC
	goto a6
do:
	OF = *I(p.Add(a, base.MemoryEA(m, v(u(AP)), 20, 4)))
	AQ = *I(p.Add(a, base.MemoryEA(m, v(u(OF+i(u(t)>>6)&32764)), 0, 4)))
	if AQ != 0 {
		goto ok
	}
	if u(t+-55216) < 4294956112 {
		goto ol
	}
	AR = t + 21504
	AS = AR & 65535
	nP = base.I32_rem_u_s(AS, i(28))
	if nP != 0 {
		goto om
	}
	AT = 0
on:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = AT
	AU = 588
	AV = base.I32_div_u_s(AS, AU)
	*I(p.Add(a, v(u(c))+84)) = AV | 4352
	OG = base.I32_div_u_s((AR-AV*AU)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = OG + 4449
	AW = c + 8
	if nP != 0 {
		goto oo
	}
	gq = 2
op:
	OH = *I(p.Add(a, base.MemoryEA(m, v(u(AW)), 20, 4)))
	OI = *I(p.Add(a, base.MemoryEA(m, v(u(OH)), 20, 4)))
	nQ = c + 84
	eg = c + 36
	AX = gq
oq:
	AY = *I(p.Add(a, base.MemoryEA(m, v(u(nQ)), 0, 4)))
	AZ = 6
	OJ = *I(p.Add(a, base.MemoryEA(m, v(u(OI+i(u(AY)>>(uint(AZ)%32))&67108860)), 0, 4)))
	nR = OJ + AY&255<<1
	OK = i(*H(p.Add(a, base.MemoryEA(m, v(u(nR)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(eg+-4)), 0, 2))) = h(OK)
	OL = i(*H(p.Add(a, base.MemoryEA(m, v(u(nR)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(eg+-2)), 0, 2))) = h(OL)
	OM = i(*H(p.Add(a, base.MemoryEA(m, v(u(nR)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(eg)), 0, 2))) = h(OM)
	A0 = AX + -1
	if A0 != 0 {
		nQ = nQ + 4
		eg = eg + AZ
		AX = A0
		goto oq
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(AW)), 42, 2))) = h(gq)
	A2 = gq + -1
or:
	*I(p.Add(a, v(u(c))+60)) = A2
	*I(p.Add(a, v(u(c))+16)) = 3
	OR = *I(p.Add(a, v(u(c))+8))
	A3 = OR << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + A3
	OS = i(*H(p.Add(a, base.MemoryEA(m, v(u(zt+A3)), 0, 2))))
	gr = OS
	goto dp
E:
	if AF&1 == 0 {
		AO = c3
		goto os
	}
	AN = Fn65415(m, c+8, t, c+84)
	a = m.M
	OD = m.ExcPending
	if OD != 0 {
		goto b
	}
	if AN != 0 {
		goto oh
	}
	OE = *I(p.Add(a, v(u(c))+28))
	AO = OE
os:
	*I(p.Add(a, v(u(c))+52)) = t
	AP = AO
	goto do
nG:
	c4 = AI + AH
	goto nH
nI:
	nH = nD + (nF ^ -1)
	goto nJ
nL:
	cj = AK + AJ
	goto nM
nN:
	nO = nL + (nM ^ -1)
	goto nO
nP:
	AM = cj + 30
	goto nQ
ok:
	*I(p.Add(a, v(u(c))+16)) = 768
	A4 = AQ + t&255<<1
	A5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(A4)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = A5
	OT = *I(p.Add(a, v(u(c))+8))
	nT = A4 + OT<<9
	*I(p.Add(a, v(u(c))+12)) = nT + 512
	A6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(nT)), 512, 2))))
	if A6 == 0 {
		goto a5
	}
	goto oi
ol:
	if 6911 < u(t+-94208) {
		goto ot
	}
	ON = t + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(ON)
	by = 64256
bI:
	OP = *I(p.Add(a, v(u(c))+56))
	OQ = *I(p.Add(a, base.MemoryEA(m, v(u(OP)), 32, 4)))
	if OQ != 15995908 {
		A1 = by
		goto ou
	}
	switch by + -64384 {
	case 0:
		goto ov
	case 1, 2, 3:
		goto ow
	case 4:
		goto ox
	case 5:
		goto oy
	default:
	}
	switch by + -64320 {
	case 0:
		goto oz
	case 1:
		goto oA
	default:
	}
	if by == 64256 {
		ck = 63009
		goto am
	}
ow:
	ck = by + -1438
am:
	A1 = ck & 65535
ou:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(A1)
	A2 = 1
	goto or
om:
	AT = nP + 4519
	goto on
oo:
	gq = 3
	goto op
ot:
	OO = t | 32768
	*H(p.Add(a, v(u(c))+38)) = h(OO)
	nS = i(u(t) >> 15)
	if u(t+-178208) < 5762 {
		goto a8
	}
	if u(t+-177984) < 222 {
		goto a8
	}
	if u(t+-173824) < 4149 {
		goto a8
	}
	if u(t+-13312) < 6582 {
		goto a8
	}
	if 42710 < u(t+-131072) {
		goto oB
	}
a8:
	by = nS | 64384
	goto bI
oB:
	if u(t+-19968) < 20950 {
		goto oC
	}
	if 27 < u(t+-64014) {
		goto oD
	}
oC:
	by = nS | 64320
	goto bI
oD:
	by = nS | 64448
	goto bI
oy:
	ck = 48579
	goto am
ox:
	ck = 48578
	goto am
ov:
	ck = 48577
	goto am
oA:
	ck = 48576
	goto am
oz:
	ck = 48575
	goto am
nR:
	A7 = 0
	goto nS
eu:
	Be = cf - bz
	if Be == 0 {
		nW = cf
		goto b4
	}
	base.MemoryFill(m, bz, i(0), Be)
	nW = cf
	goto b4
dP:
	nX = aB + -3
	goto dQ
oE:
	g = ot
	goto a
dT:
	*I(p.Add(a, v(u(c))+60)) = nY + -1
	*I(p.Add(a, v(u(c))+12)) = gu + Bh
	B8 = 8
	PC = (nZ<<(uint(B8)%32) | i(u(nZ)>>(uint(B8)%32))) & 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 2))) = h(PC)
	ot = bB + 2
	if u(ot) < u(bF) {
		bB = ot
		goto bT
	}
	goto oE
dW:
	*I(p.Add(a, v(u(c))+60)) = n3 + -1
	*I(p.Add(a, v(u(c))+12)) = gz + Bs
	oq = Bt
	or = bA
	gF = c6
	goto bW
oF:
	PA = i(*H(p.Add(a, base.MemoryEA(m, v(u(BK)), 0, 2))))
	gE = PA
	goto bV
oG:
	*I(p.Add(a, v(u(c))+60)) = B2 + -1
	*I(p.Add(a, v(u(c))+12)) = op + 2048
	oq = B3
	or = bA
	gF = K
	goto bW
dX:
	if 4294967279 < u(ej) {
		goto oH
	}
	if u(gA) < u(aA+3) {
		g = K
		goto a
	}
	n5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 1, 2))))
	if n5&49344 != 32896 {
		g = K
		goto a
	}
	Bw = gB << 12 & 61440
	n6 = Bw | n5<<6&4032
	if u(n6) < 2048 {
		g = K
		goto a
	}
	Bx = n6 | i(u(n5)>>8)&63
	By = 3
	if u(n6) < 55296 {
		w = Bx
		ek = By
		goto aA
	}
	if 57344 <= u(Bw) {
		w = Bx
		ek = By
		goto aA
	}
	g = K
	goto a
oH:
	if u(gA) < u(aA+4) {
		g = K
		goto a
	}
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if gC&-1061109512 != -2139062032 {
		g = K
		goto a
	}
	Bz = 4
	BA = gC<<(uint(Bz)%32)&258048 | gB<<18&1835008
	if u(BA+-1114112) < 4293918720 {
		g = K
		goto a
	}
	w = i(u(gC)>>10)&4032 | i(u(gC)>>24)&63 | BA
	ek = Bz
	goto aA
bU:
	Pl = *I(p.Add(a, base.MemoryEA(m, v(u(BM)), 20, 4)))
	BN = *I(p.Add(a, base.MemoryEA(m, v(u(Pl+i(u(w)>>6)&32764)), 0, 4)))
	if BN != 0 {
		goto oI
	}
	if u(w+-55216) < 4294956112 {
		goto oJ
	}
	BO = w + 21504
	BP = BO & 65535
	ol = base.I32_rem_u_s(BP, i(28))
	if ol != 0 {
		goto oK
	}
	BQ = 0
oL:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = BQ
	BR = 588
	BS = base.I32_div_u_s(BP, BR)
	*I(p.Add(a, v(u(c))+84)) = BS | 4352
	Pm = base.I32_div_u_s((BO-BS*BR)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Pm + 4449
	BT = c + 8
	if ol != 0 {
		goto oM
	}
	gD = 2
oN:
	Pn = *I(p.Add(a, base.MemoryEA(m, v(u(BT)), 20, 4)))
	Po = *I(p.Add(a, base.MemoryEA(m, v(u(Pn)), 20, 4)))
	om = c + 84
	em = c + 36
	BU = gD
oO:
	BV = *I(p.Add(a, base.MemoryEA(m, v(u(om)), 0, 4)))
	BW = 6
	Pp = *I(p.Add(a, base.MemoryEA(m, v(u(Po+i(u(BV)>>(uint(BW)%32))&67108860)), 0, 4)))
	on = Pp + BV&255<<1
	Pq = i(*H(p.Add(a, base.MemoryEA(m, v(u(on)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(em+-4)), 0, 2))) = h(Pq)
	Pr = i(*H(p.Add(a, base.MemoryEA(m, v(u(on)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(em+-2)), 0, 2))) = h(Pr)
	Ps = i(*H(p.Add(a, base.MemoryEA(m, v(u(on)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 2))) = h(Ps)
	BX = BU + -1
	if BX != 0 {
		om = om + 4
		em = em + BW
		BU = BX
		goto oO
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(BT)), 42, 2))) = h(gD)
	BZ = gD + -1
oP:
	*I(p.Add(a, v(u(c))+60)) = BZ
	*I(p.Add(a, v(u(c))+16)) = 3
	Px = *I(p.Add(a, v(u(c))+8))
	B0 = Px << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + B0
	Py = i(*H(p.Add(a, base.MemoryEA(m, v(u(oH+B0)), 0, 2))))
	gE = Py
	goto bV
o:
	if BC&1 == 0 {
		BL = c7
		goto oQ
	}
	BK = Fn65415(m, c+8, w, c+84)
	a = m.M
	Pj = m.ExcPending
	if Pj != 0 {
		goto b
	}
	if BK != 0 {
		goto oF
	}
	Pk = *I(p.Add(a, v(u(c))+28))
	BL = Pk
oQ:
	*I(p.Add(a, v(u(c))+52)) = w
	BM = BL
	goto bU
dZ:
	c8 = BF + BE
	goto d0
d1:
	od = n9 + (ob ^ -1)
	goto d2
d4:
	cl = BH + BG
	goto d5
d6:
	ok = oh + (oi ^ -1)
	goto d7
d8:
	BJ = cl + 30
	goto d9
oI:
	*I(p.Add(a, v(u(c))+16)) = 768
	B1 = BN + w&255<<1
	B2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(B1)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = B2
	Pz = *I(p.Add(a, v(u(c))+8))
	op = B1 + Pz<<9
	*I(p.Add(a, v(u(c))+12)) = op + 512
	B3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(op)), 512, 2))))
	if B3 == 0 {
		goto az
	}
	goto oG
oJ:
	if 6911 < u(w+-94208) {
		goto oR
	}
	Pt = w + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Pt)
	bD = 64256
bJ:
	Pv = *I(p.Add(a, v(u(c))+56))
	Pw = *I(p.Add(a, base.MemoryEA(m, v(u(Pv)), 32, 4)))
	if Pw != 15995908 {
		BY = bD
		goto oS
	}
	switch bD + -64384 {
	case 0:
		goto oT
	case 1, 2, 3:
		goto oU
	case 4:
		goto oV
	case 5:
		goto oW
	default:
	}
	switch bD + -64320 {
	case 0:
		goto oX
	case 1:
		goto oY
	default:
	}
	if bD == 64256 {
		cm = 63009
		goto an
	}
oU:
	cm = bD + -1438
an:
	BY = cm & 65535
oS:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(BY)
	BZ = 1
	goto oP
oK:
	BQ = ol + 4519
	goto oL
oM:
	gD = 3
	goto oN
oR:
	Pu = w | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Pu)
	oo = i(u(w) >> 15)
	if u(w+-178208) < 5762 {
		goto a9
	}
	if u(w+-177984) < 222 {
		goto a9
	}
	if u(w+-173824) < 4149 {
		goto a9
	}
	if u(w+-13312) < 6582 {
		goto a9
	}
	if 42710 < u(w+-131072) {
		goto oZ
	}
a9:
	bD = oo | 64384
	goto bJ
oZ:
	if u(w+-19968) < 20950 {
		goto o0
	}
	if 27 < u(w+-64014) {
		goto o1
	}
o0:
	bD = oo | 64320
	goto bJ
o1:
	bD = oo | 64448
	goto bJ
oW:
	cm = 48579
	goto an
oV:
	cm = 48578
	goto an
oT:
	cm = 48577
	goto an
oY:
	cm = 48576
	goto an
oX:
	cm = 48575
	goto an
ea:
	B4 = 0
	goto eb
dN:
	B9 = bF - g
	if B9 == 0 {
		ou = bF
		goto bS
	}
	base.MemoryFill(m, g, i(0), B9)
	ou = bF
	goto bS
}
func Fn65467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Ai, c, n2, Aj, n3, aA, f4, Ak, n4, n5, Al, Am, An, f5, Ao, n6 i
	var Ap, d8, f6, n7, n8, f7, an, d9, cE, ea, n9, f8, oa, f9, ob, oc i
	var eb, od, oe, l, cF, bT, Aq, of, og, cG, Ar, oh, ga, gb, As, gc i
	var gd, ge, oi, oj, gf, At, bU, gg, Au, gh, gi, Av, gj, gk, gl, ok i
	var ol, gm, Aw, bh, gn, Ax, om, Ay, on, Az, oo, AA, AB, op, oq, AC i
	var or, os, ot, gp, ou, ov, ow, AD, ox, ec, AE, AF, gq, cH, oy, oz i
	var oA, AG, gr, AH, AI, AJ, oB, AK, AL, gs, aB, AM, AN, bi, oC, oD i
	var AO, oE, AP, oF, oG, AQ, gt, oH, AR, bV, cI, AS, gu, AT, AU, aC i
	var Y, AV, oI, ed, AW, oJ, cJ, oK, oL, AX, oM, AY, oN, AZ, oO, A0 i
	var A1, oP, aD, Z, A2, A3, A4, A5, A6, aE, A7, aF, gv, A8, oQ, oR i
	var A9, Ba, Bb, gw, Bc, oS, Bd, ee, gx, oT, oU, gy, Be, Bf, Bg, Bh i
	var oV, Bi, Bj, Bk, aG, bW, Bl, oW, oX, cK, Bm, oY, gz, gA, Bn, gB i
	var gC, gD, oZ, o0, gE, Bo, bX, gF, Bp, gG, gH, Bq, gI, gJ, gK, o1 i
	var o2, gL, Br, bj, gM, Bs, o3, Bt, o4, Bu, o5, Bv, Bw, Bx, gN, o6 i
	var A, o7, By, o8, o9, pa, pb, gO, pc, Bz, pd, ef, BA, BB, gP, cL i
	var pe, pf, pg, BC, gQ, BD, BE, BF, ph, BG, BH, gR, cM, BI, BJ, eg i
	var bk, pi, pj, BK, pk, BL, pl, pm, BM, gS, pn, BN, z, BO, gT, BP i
	var BQ, aH, BR, po, eh, BS, pp, cN, pq, pr, BT, ps, BU, pt, BV, pu i
	var BW, BX, pv, aI, aa, BY, BZ, B0, B1, B2, bl, B3, gU, B4, pw, px i
	var B5, B6, B7, gV, B8, py, B9, ei, gW, pz, pA, gX, Ca, Cb, Cc, Cd i
	var pB, Ce, Cf, gY, pC, Cg, Ch, Ci, Cj, Ck, aJ, ej, Cl, pD, pE, aK i
	var Cm, pF, gZ, g0, Cn, g1, g2, g3, pG, pH, g4, Co, bY, g5, Cp, g6 i
	var g7, Cq, g8, g9, ha, pI, pJ, hb, Cr, bm, hc, Cs, hd, Ct, pK, Cu i
	var Cv, pL, he, pM, Cw, Cx, hf, g, Cy, pN, Cz, CA, CB, CC, CD, pO i
	var pP, pQ, pR, hg, pS, CE, pT, ek, CF, CG, hh, cO, pU, pV, pW, CH i
	var hi, CI, CJ, CK, pX, hj, pY, CL, CM, hk, cP, el, bn, pZ, p0, CN i
	var p1, CO, p2, p3, CP, p4, CQ, CR, hl, p5, p6, CS, f, CT, hm, CU i
	var CV, aL, CW, p7, em, CX, p8, cQ, p9, qa, CY, qb, CZ, qc, C0, qd i
	var C1, C2, qe, aM, ab, C3, C4, C5, C6, C7, bo, C8, hn, C9, Da, ho i
	var L, Db, qf, Dc, cR, cS, qg, hp, qh, qi, hq, cT, bZ, hr, en, hs i
	var eo, Dd, De, Df, Dg, qj, Dh, Di, ht, Dj, Dk, Dl, Dm, Dn, aN, ep i
	var Do, qk, ql, aO, Dp, qm, hu, hv, Dq, hw, hx, hy, qn, qo, hz, Dr i
	var b0, hA, Ds, hB, hC, Dt, hD, hE, hF, qp, qq, hG, Du, bp, hH, Dv i
	var hI, Dw, qr, Dx, Dy, qs, Dz, DA, hJ, k, DB, qt, DC, DD, DE, DF i
	var DG, qu, qv, qw, qx, hK, qy, DH, qz, eq, DI, DJ, hL, cU, qA, qB i
	var qC, DK, hM, DL, DM, DN, qD, DO, DP, hN, cV, er, bq, qE, qF, DQ i
	var qG, DR, qH, qI, DS, qJ, hO, qK, DT, DU, DV, es, qL, ao, DW, hP i
	var DX, qM, qN, DY, DZ, D0, hQ, D1, qO, D2, et, hR, qP, qQ, hS, D3 i
	var D4, D5, D6, qR, D7, D8, qS, D9, Ea, aP, b1, Eb, qT, qU, cW, Ec i
	var qV, hT, hU, Ed, hV, hW, hX, qW, qX, hY, Ee, b2, hZ, Ef, h0, h1 i
	var Eg, h2, h3, h4, qY, qZ, h5, Eh, br, h6, Ei, q0, Ej, q1, Ek, q2 i
	var El, Em, En, h7, q3, C, q4, Eo, q5, q6, q7, q8, h8, q9, Ep, ra i
	var eu, Eq, Er, h9, cX, rb, rc, rd, Es, ia, Et, Eu, Ev, re, Ew, Ex i
	var ib, cY, Ey, Ez, ev, bs, rf, rg, EA, rh, EB, ri, rj, EC, ic, rk i
	var ED, w, EE, id, EF, EG, aQ, EH, rl, ew, EI, rm, cZ, rn, ro, EJ i
	var rp, EK, rq, EL, rr, EM, EN, rs, aR, ac, EO, EP, EQ, ER, ES, bt i
	var ET, ie, EU, EV, ig, aS, EW, rt, EX, c0, c1, ru, ih, rv, rw, ii i
	var c2, b3, ij, ex, ik, ey, EY, EZ, E0, E1, rx, E2, E3, ry, E4, E5 i
	var aT, b4, E6, rz, rA, c3, E7, rB, il, im, E8, in, io, ip, rC, rD i
	var iq, E9, b5, ir, Fa, is, it, Fb, iu, iv, iw, rE, rF, ix, Fc, bu i
	var iy, Fd, rG, Fe, rH, Ff, rI, Fg, Fh, Fi, iz, rJ, D, rK, Fj, rL i
	var rM, rN, rO, iA, rP, Fk, rQ, ez, Fl, Fm, iB, c4, rR, rS, rT, Fn i
	var iC, Fo, Fp, Fq, rU, Fr, Fs, iD, c5, Ft, Fu, eA, bv, rV, rW, Fv i
	var rX, Fw, rY, rZ, Fx, iE, r0, Fy, eB, r1, iF, iG, Fz, iH, FA, r2 i
	var r3, FB, FC, FD, iI, FE, r4, FF, eC, iJ, r5, r6, iK, FG, FH, FI i
	var FJ, r7, FK, FL, r8, r9, FM, FN, aU, b6, FO, sa, sb, c6, FP, sc i
	var iL, iM, FQ, iN, iO, iP, sd, se, iQ, FR, b7, iR, FS, iS, iT, FT i
	var iU, iV, iW, sf, sg, iX, FU, bw, iY, FV, sh, FW, si, FX, sj, FY i
	var FZ, F0, iZ, sk, E, sl, F1, sm, sn, so, sp, i0, sq, F2, sr, eD i
	var F3, F4, i1, c7, ss, st, su, F5, i2, F6, F7, F8, sv, F9, Ga, i3 i
	var c8, Gb, Gc, eE, bx, sw, sx, Gd, sy, Ge, sz, sA, Gf, i4, sB, Gg i
	var x, Gh, i5, Gi, Gj, aV, Gk, sC, eF, Gl, sD, c9, sE, sF, Gm, sG i
	var Gn, sH, Go, sI, Gp, Gq, sJ, aW, ad, Gr, Gs, Gt, Gu, Gv, by, Gw i
	var i6, Gx, Gy, i7, aX, Gz, sK, GA, da, db, sL, i8, sM, sN, i9, dc i
	var b8, ja, eG, jb, eH, GB, GC, GD, GE, sO, GF, GG, sP, sQ, GH, GI i
	var aY, b9, GJ, sR, sS, dd, GK, sT, jc, jd, GL, je, jf, jg, sU, sV i
	var jh, GM, ca, ji, GN, jj, jk, GO, jl, jm, jn, sW, sX, jo, GP, bz i
	var jp, GQ, sY, GR, sZ, GS, s0, GT, GU, GV, jq, s1, F, s2, GW, s3 i
	var s4, s5, s6, jr, s7, GX, s8, eI, GY, GZ, js, de, s9, ta, tb, G1 i
	var jt, G2, G3, G4, tc, G5, G6, ju, df, G7, G8, eJ, bA, td, te, G9 i
	var tf, Ha, tg, th, Hb, jv, ti, Hc, eK, tj, jw, jx, Hd, jy, He, Hf i
	var jz, bB, Hg, tk, Hh, dg, dh, tl, jA, tm, tn, jB, di, cb, jC, eL i
	var jD, eM, Hi, Hj, Hk, Hl, to, Hm, Hn, aZ, cc, Ho, tp, tq, dj, Hp i
	var tr, jE, jF, Hq, jG, jH, jI, ts, tt, jJ, Hr, cd, jK, Hs, jL, jM i
	var Ht, jN, jO, jP, tu, tv, jQ, Hu, bC, jR, Hv, tw, Hw, tx, Hx, ty i
	var Hy, Hz, HA, jS, tz, G, tA, HB, tB, tC, tD, tE, jT, tF, HC, tG i
	var eN, HD, HE, jU, dk, tH, tI, tJ, HF, jV, HG, HH, HI, tK, HJ, HK i
	var jW, dl, HL, HM, eO, bD, tL, tM, HN, tN, HO, tO, tP, HP, jX, tQ i
	var tR, HQ, eP, tS, HR, tT, tU, tV, jY, HS, tW, tX, HT, HU, HV, jZ i
	var HW, tY, HX, eQ, j0, tZ, t0, j1, ap, eR, dm, eS, t1, j2, t2, j3 i
	var t3, t4, eT, t5, t6, d, dn, eU, HY, t7, t8, a0, HZ, t9, j4, j5 i
	var H0, j6, j7, j8, ua, ub, j9, H1, ce, ka, H2, kb, kc, H3, kd, ke i
	var kf, uc, ud, kg, H4, bE, kh, H5, ki, H6, ue, H7, H8, uf, kj, H9 i
	var ug, Ia, Ib, Ic, uh, Id, Ie, If, Ig, Ih, ui, uj, uk, kk, ul, um i
	var un, Ii, uo, eV, Ij, Ik, kl, do, up, uq, ur, Il, km, Im, In, Io i
	var us, kn, ut, Ip, Iq, ko, a1, bF, uu, uv, Ir, uw, Is, ux, uy, It i
	var uz, kp, uA, uB, Iu, n, Iv, kq, Iw, Ix, a2, Iy, uC, eW, Iz, uD i
	var dp, uE, uF, IA, uG, IB, uH, IC, uI, ID, IE, uJ, a3, ae, IF, IG i
	var IH, II, IJ, IK, kr, IL, IM, IN, IO, aq, IP, ks, IQ, IR, uK, kt i
	var am, uL, IS, uM, IT, dq, dr, uN, ku, uO, uP, kv, kw, ds, cf, kx i
	var eX, ky, cg, uQ, ar, af, eY, O, dt, eZ, uR, kz, uS, kA, uT, uU i
	var e0, uV, uW, e, du, e1, IU, uX, uY, a4, IV, uZ, kB, kC, IW, kD i
	var kE, kF, u0, u1, kG, IX, ch, kH, IY, kI, kJ, IZ, kK, kL, kM, u2 i
	var u3, kN, I0, bG, kO, I1, kP, I2, u4, u5, kQ, I3, I4, u6, u7, I5 i
	var I6, I7, I8, u8, I9, Ja, Jb, Jc, Jd, u9, va, vb, kR, vc, vd, ve i
	var Je, vf, e2, Jf, Jg, kS, dv, vg, vh, vi, Jh, kT, Ji, Jj, Jk, vj i
	var e3, vk, Jl, Jm, kU, a5, bH, vl, kV, Jn, vm, Jo, vn, vo, Jp, vp i
	var kW, ci, vq, vr, P, Q, Jq, kX, Jr, Js, Jt, Ju, vs, Jv, kY, Jw i
	var e4, kZ, vt, vu, k0, e5, e6, e7, e8, k1, Jx, vv, vw, Jy, Jz, JA i
	var k2, JB, vx, JC, e9, k3, vy, vz, k4, as, fa, dw, fb, vA, k5, vB i
	var k6, vC, vD, fc, vE, vF, o, dx, cj, JD, vG, vH, dy, JE, vI, k7 i
	var k8, JF, k9, la, lb, vJ, vK, lc, JG, ck, ld, JH, le, lf, JI, lg i
	var lh, li, vL, vM, lj, JJ, bI, lk, JK, vN, JL, vO, JM, vP, JN, JO i
	var vQ, vR, JP, vS, vT, vU, ll, vV, vW, vX, JQ, vY, fd, JR, JS, lm i
	var dz, vZ, v0, v1, JT, ln, JU, JV, JW, v2, JX, JY, lo, a6, JZ, J0 i
	var bJ, v3, v4, J1, v5, J2, v6, v7, J3, lp, v8, J4, cl, dA, J5, lq i
	var J6, J7, a7, ag, J8, v9, fe, J9, wa, dB, wb, wc, Ka, wd, Kb, we i
	var Kc, wf, Kd, Ke, wg, a8, ah, Kf, Kg, Kh, Ki, Kj, Kk, wh, Kl, at i
	var Km, lr, Kn, Ko, wi, ls, a9, wj, Kp, wk, Kq, dC, dD, wl, lt, wm i
	var wn, lu, lv, dE, cm, lw, ff, lx, cn, wo, au, ai, fg, R, dF, fh i
	var wp, ly, wq, lz, wr, ws, fi, wt, wu, q, dG, co, Kr, wv, ww, dH i
	var Ks, wx, lA, lB, Kt, lC, lD, lE, wy, wz, lF, Ku, cp, lG, Kv, lH i
	var lI, Kw, lJ, lK, lL, wA, wB, lM, Kx, bK, lN, Ky, wC, Kz, wD, wE i
	var wF, KA, wG, KB, KC, wH, wI, KD, wJ, wK, wL, lO, wM, wN, wO, KE i
	var wP, fj, KF, KG, lP, dI, wQ, wR, wS, KH, lQ, KI, KJ, KK, wT, KL i
	var KM, lR, ba, KN, KO, bL, wU, lS, KP, wV, KQ, wW, cq, KR, lT, wX i
	var wY, wZ, T, U, KS, w0, KT, w1, KU, KV, fk, lU, w2, w3, w4, lV i
	var w5, w6, w7, w8, lW, KW, w9, xa, KX, KY, KZ, lX, K0, xb, K1, fl i
	var lY, xc, xd, lZ, av, fm, dJ, fn, xe, l5, xf, l6, xg, xh, fo, xi i
	var xj, r, dK, cr, K2, xk, xl, dL, K3, xm, l7, l8, K4, l9, ma, mb i
	var xn, xo, mc, K5, cs, md, K6, me, mf, K7, mg, mh, mi, xp, xq, mj i
	var K8, bM, mk, K9, xr, La, xs, Lb, xt, Lc, Ld, xu, xv, Le, xw, xx i
	var xy, ml, xz, xA, xB, Lf, xC, fp, Lg, Lh, mm, dM, xD, xE, xF, Li i
	var mn, Lj, Lk, Ll, xG, Lm, Ln, mo, bb, Lo, Lp, bN, xH, xI, Lq, xJ i
	var Lr, xK, xL, Ls, mp, xM, Lt, ct, dN, Lu, mq, Lv, Lw, bc, aj, Lx i
	var xN, fq, Ly, xO, dO, xP, xQ, Lz, xR, LA, xS, LB, xT, LC, LD, xU i
	var bd, ak, LE, LF, LG, LH, LI, LJ, xV, xW, LK, aw, LL, mr, LM, LN i
	var xX, ms, be, xY, LO, xZ, LP, dP, dQ, x0, mt, x1, x2, mu, mv, dR i
	var cu, mw, fr, mx, cv, x3, ax, al, fs, V, dS, ft, x4, my, x5, mz i
	var x6, x7, fu, x8, x9, s, dT, cw, LQ, ya, yb, dU, LR, yc, mA, mB i
	var LS, mC, mD, mE, yd, ye, mF, LT, cx, mG, LU, mH, mI, LV, mJ, mK i
	var mL, yf, yg, mM, LW, bO, mN, LX, yh, LY, yi, yj, yk, LZ, yl, L0 i
	var L5, ym, yn, L8, yo, yp, yq, mO, yr, ys, yt, Ma, yu, fv, Mb, Mc i
	var mP, dV, yv, yw, yx, Md, mQ, Me, Mf, Mg, yy, Mh, Mi, mR, bf, Mj i
	var Mk, bP, yz, mS, Ml, yA, Mm, yB, cy, Mn, mT, yC, yD, yE, W, X i
	var Mo, yF, yG, Mp, yH, Mq, Mr, fw, mU, yI, yJ, yK, mV, yL, yM, yN i
	var yO, mW, Ms, Mt, mX, bQ, Mu, yP, Mv, dW, dX, yQ, mY, yR, yS, mZ i
	var dY, cz, m0, fx, m1, fy, yT, ay, fz, dZ, fA, yU, m2, yV, m3, yW i
	var yX, fB, yY, yZ, t, d0, cA, Mw, y0, y1, d1, Mx, y2, m4, m5, My i
	var m6, m7, m8, y3, y4, m9, Mz, cB, na, MA, nb, nc, MB, nd, ne, nf i
	var y5, y6, ng, MC, bR, nh, MD, y7, ME, y8, y9, za, MF, zb, MG, MH i
	var zc, zd, MI, ze, zf, zg, ni, zh, zi, zj, MJ, zk, fC, MK, ML, nj i
	var d2, zl, zm, zn, MM, nk, MN, MO, MP, zo, MQ, MR, nl, bg, MS, MT i
	var bS, zp, nm, MU, zq, MV, zr, nn, MW, no, zs, zt, MX, MY, fD, np i
	var zu, zv, zw, zx i
	var nq, MZ, zy, N, fE, nr, M0, zz, ns, nt, M1, zA, nu, nv, nw, zB j
	var zC, fF, fG, M2, fH, M3, M4, M5, zD, cC, zE, nx, ny, zF, zG, az j
	var nz, nA, M6, zH, nB, nC, nD, zI, zJ, fI, fJ, M7, fK, M8, M9, Na j
	var zK, d3, zL, nE, Nb, zM, nF, nG, nH, zN, zO, fL, fM, Nc, fN, Nd j
	var Ne, Nf, zP, d4, zQ, nI, nJ, zR, zS, fO, fP, Ng, fQ, Nh, Ni, Nj j
	var zT, d5, zU, nK, Nk, zV, fR, nL, nM, zW, zX, zY, nN, fS, Nl, fT j
	var Nm, Nn, No, zZ, cD, z0, nO, nP, z1, z2, fU, fV, fW, nQ, Np, z3 j
	var nR, nS, nT, z4, z5, z6, nU, fX, Nq, fY, Nr, Ns, Nt, z7, d6, z8 j
	var nV, Nu, z9, nW, nX, nY, Aa, Ab, Ac, nZ, fZ, Nv, f0, Nw, Nx, Ny j
	var Ad, d7, Ae, n0, n1, Af, Ag, f1, f2, Nz, f3, NA, NB, NC, Ah, K j
	var y j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = At, Aw, Bo, Br, Co, Cr, Dr, Du, Ee, Eh, E9, Fc, FR, FU, GM, GP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Hr, Hu, H1, H4, IX, I0, JG, JJ, Ku, Kx, K5, K8, LT, LW, Mz, MC
	Ai = m.G0
	c = Ai - 96
	m.G0 = c
	n2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	Aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n3 = *I(p.Add(a, base.MemoryEA(m, v(u(Aj)), 32, 4)))
	if n3 != 28511 {
		goto de
	}
	aA = l1 + l2
	switch n2 + -1 {
	case 0:
		goto df
	case 1:
		goto dg
	default:
	case 3:
		goto dh
	}
	nQ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = nQ
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = nQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aA
	*I(p.Add(a, v(u(c))+20)) = l1
	k1 = 0
	*I(p.Add(a, v(u(c))+16)) = k1
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = k1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = nQ
	Jx = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 2))) = h(Jx)
	*I(p.Add(a, v(u(c))+64)) = l1
	*I(p.Add(a, v(u(c))+60)) = k1
	*I(p.Add(a, v(u(c))+56)) = l0
	vv = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = vv
	Np = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	z3 = Np ^ -3750763034362895579
	vw = c + 32
	Jy = *I(p.Add(a, v(u(l0))+28))
	if Jy != 0 {
		goto bu
	}
	Jz = *I(p.Add(a, v(u(l0))+84))
	if Jz != 1 {
		goto bu
	}
	JA = *I(p.Add(a, v(u(l0))+32))
	if JA == 0 {
		goto di
	}
bu:
	k2 = 0
	nR = z3
dj:
	if k2 == 0 {
		goto bv
	}
	JB = *I(p.Add(a, v(u(c))+16))
	vx = JB << 1
	JC = *I(p.Add(a, v(u(c))+12))
	e9 = JC
	k3 = k2
dk:
	vy = i(*H(p.Add(a, base.MemoryEA(m, v(u(e9)), 0, 2))))
	if vy != 0 {
		goto dl
	}
	vz = e9 + vx
	k4 = k3 + -1
	if k4 != 0 {
		e9 = vz
		k3 = k4
		goto dk
	}
	*I(p.Add(a, v(u(c))+60)) = k4
	*I(p.Add(a, v(u(c))+12)) = vz
bv:
	as = *I(p.Add(a, v(u(c))+20))
	fa = *I(p.Add(a, v(u(c))+24))
	if u(fa) <= u(as) {
		goto g
	}
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	fb = dw & 255
	if -1 < dw {
		o = fb
		dx = 1
		goto ap
	}
	if 4294967263 < u(dw) {
		goto dm
	}
	if u(dw) < 4294967234 {
		goto g
	}
	if u(fa) < u(as+2) {
		goto g
	}
	vA = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 1, 1))))
	if vA&192 != 128 {
		goto g
	}
	o = vA&63 | fb<<6&1984
	dx = 2
ap:
	*I(p.Add(a, v(u(c))+20)) = as + dx
	cj = *I(p.Add(a, v(u(c))+28))
	JD = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj)), 24, 1))))
	if JD != 1 {
		vR = cj
		goto bw
	}
	vG = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 32, 4)))
	vH = i(*S(p.Add(a, base.MemoryEA(m, v(u(vG+o&4095)), 0, 1))))
	if -1 < vH {
		goto k
	}
	dy = *I(p.Add(a, v(u(c))+52))
	JE = i(*B(p.Add(a, base.MemoryEA(m, v(u(vG+dy&4095)), 0, 1))))
	if JE&64 == 0 {
		goto k
	}
	vI = *I(p.Add(a, v(u(cj))+28))
	k7 = *I(p.Add(a, base.MemoryEA(m, v(u(vI)), 0, 4)))
	k8 = *I(p.Add(a, base.MemoryEA(m, v(u(vI)), 4, 4)))
	if k7 == k8 {
		goto k
	}
	JF = base.I32_div_s(k8-k7, i(84))
	k9 = k7
	la = JF
dn:
	lb = i(u(la) >> 1)
	vJ = 84
	vK = k9 + lb*vJ
	lc = *I(p.Add(a, base.MemoryEA(m, v(u(vK)), 0, 4)))
	JG = base.B2i32(u(lc) < u(o))
	if u(lc) < u(o) {
		goto do
	}
	ck = k9
dp:
	if u(lc) < u(o) {
		goto dq
	}
	ld = lb
dr:
	if ld != 0 {
		k9 = ck
		la = ld
		goto dn
	}
	if ck == k8 {
		goto k
	}
	JH = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	if JH != o {
		goto k
	}
	le = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 16, 4)))
	lf = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 20, 4)))
	if le == lf {
		goto k
	}
	JI = base.I32_div_s(lf-le, i(84))
	lg = JI
	lh = le
ds:
	li = i(u(lg) >> 1)
	vL = 84
	vM = lh + li*vL
	lj = *I(p.Add(a, base.MemoryEA(m, v(u(vM)), 0, 4)))
	JJ = base.B2i32(u(lj) < u(dy))
	if u(lj) < u(dy) {
		goto dt
	}
	bI = lh
du:
	if u(lj) < u(dy) {
		goto dv
	}
	lk = li
dw:
	if lk != 0 {
		lg = lk
		lh = bI
		goto ds
	}
	if bI == lf {
		goto k
	}
	JK = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	if JK != dy {
		goto k
	}
	vN = *I(p.Add(a, v(u(c))+8))
	JL = *I(p.Add(a, u(cj)))
	if JL != 2 {
		goto dx
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	vO = bI + vN<<1 + 34
dy:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = vO
	JM = i(*H(p.Add(a, base.MemoryEA(m, v(u(bI+vN<<1)), 28, 2))))
	cl = JM
aq:
	dA = cl & 65535
	if dA == 0 {
		at = dA
		goto l
	}
	J5 = *I(p.Add(a, v(u(c))+56))
	lq = *I(p.Add(a, base.MemoryEA(m, v(u(J5)), 32, 4)))
	if lq == 0 {
		at = dA
		goto l
	}
	J6 = *I(p.Add(a, base.MemoryEA(m, v(u(lq)), 0, 4)))
	if J6 == 0 {
		ah = dA
		goto bx
	}
	J7 = *I(p.Add(a, v(u(c))+8))
	if J7 != 0 {
		ah = dA
		goto bx
	}
	a7 = c + 8
	ag = cl & 65535
	J8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 48, 4)))
	v9 = *I(p.Add(a, base.MemoryEA(m, v(u(J8)), 32, 4)))
	if v9 == 15995908 {
		a8 = ag
		goto F
	}
	if u(ag) < 7239 {
		a8 = ag
		goto F
	}
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(v9)), 0, 4)))
	J9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(fe)), 84, 2))))
	if u(J9) < u(ag) {
		a8 = ag
		goto F
	}
	wa = *I(p.Add(a, v(u(fe))+80))
	if wa < 1 {
		a8 = ag
		goto F
	}
	dB = fe + 20
	wb = wa
dz:
	wc = i(*H(p.Add(a, base.MemoryEA(m, v(u(dB+-4)), 0, 2))))
	if u(ag) < u(wc) {
		goto by
	}
	Ka = i(*H(p.Add(a, base.MemoryEA(m, v(u(dB+-2)), 0, 2))))
	if u(Ka) < u(ag) {
		goto by
	}
	wd = i(*H(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 2))))
	if fe != 15995968 {
		goto bz
	}
	if wd&65535 != 0 {
		goto bz
	}
	Kb = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 61, 1))))
	we = (Kb ^ -1) & 1
	*B(p.Add(a, v(u(a7))+61)) = b(we)
	if we != 0 {
		a8 = ag
		goto F
	}
	Kc = *I(p.Add(a, v(u(a7))+52))
	wf = 1
	*I(p.Add(a, v(u(a7))+52)) = Kc + wf
	Kd = *I(p.Add(a, v(u(a7))+4))
	Ke = *I(p.Add(a, v(u(a7))+8))
	*I(p.Add(a, v(u(a7))+4)) = Kd - Ke<<(uint(wf)%32)
	a8 = 64390
F:
	ah = a8 & 65535
bx:
	Kf = *I(p.Add(a, base.MemoryEA(m, v(u(lq)), 8, 4)))
	if Kf == 0 {
		at = ah
		goto l
	}
	Kg = *I(p.Add(a, v(u(c))+56))
	Kh = *I(p.Add(a, base.MemoryEA(m, v(u(Kg)), 32, 4)))
	Ki = *I(p.Add(a, base.MemoryEA(m, v(u(Kh)), 8, 4)))
	if Ki != 1 {
		at = ah
		goto l
	}
	if 31 < u(ah) {
		at = ah
		goto l
	}
	Kj = *I(p.Add(a, v(u(c))+8))
	if Kj != 2 {
		at = ah
		goto l
	}
	if 29 < u(ah) {
		goto bA
	}
	if i(1)<<(uint(ah)%32)&537288448 == 0 {
		goto bA
	}
	at = ah | 256
l:
	Km = *I(p.Add(a, v(u(c))+60))
	k2 = Km
	nR = (nR ^ base.I64_extend_i32_u(at)) * 1099511628211
	goto dj
m:
	m.G0 = c + 96
	return
b:
	*J(p.Add(a, u(l3))) = y
	goto m
dA:
	if 3 < l2 {
		goto dB
	}
	mW = l1
dC:
	Ms = *I(p.Add(a, base.MemoryEA(m, v(u(n4)), 20, 4)))
	Mt = *I(p.Add(a, base.MemoryEA(m, v(u(Ms)), 0, 4)))
	mX = 0
	n0 = zy
	bQ = Mt + 512
dD:
	if mX == 0 {
		f1 = n0
		goto bB
	}
	Mu = *I(p.Add(a, v(u(c))+16))
	yP = Mu << 1
	Mv = *I(p.Add(a, v(u(c))+12))
	dW = Mv
	dX = mX
	n1 = n0
bC:
	Af = j(*H(p.Add(a, base.MemoryEA(m, v(u(dW)), 0, 2))))
	if Af != 0 {
		goto dE
	}
	yQ = dW + yP
	mY = dX + -1
	if mY != 0 {
		dW = yQ
		dX = mY
		goto bC
	}
	*I(p.Add(a, v(u(c))+60)) = mY
	*I(p.Add(a, v(u(c))+12)) = yQ
	f1 = n1
bB:
	mZ = *I(p.Add(a, v(u(c))+20))
	if u(mW) <= u(mZ) {
		fy = mZ
		K = f1
		goto aV
	}
	dY = mZ
	f2 = f1
dF:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 0, 4)))
	if (cz+16843009)&-2139062144 != 0 {
		fy = dY
		K = f2
		goto aV
	}
	if (cz+-538976288)&-2139062144 != 0 {
		fy = dY
		K = f2
		goto aV
	}
	m0 = 255
	fx = 1
	Nz = j(*H(p.Add(a, base.MemoryEA(m, v(u(bQ+cz&m0<<(uint(fx)%32))), 0, 2))))
	f3 = 1099511628211
	NA = j(*H(p.Add(a, base.MemoryEA(m, v(u(bQ+i(u(cz)>>8)&m0<<(uint(fx)%32))), 0, 2))))
	NB = j(*H(p.Add(a, base.MemoryEA(m, v(u(bQ+i(u(cz)>>16)&m0<<(uint(fx)%32))), 0, 2))))
	NC = j(*H(p.Add(a, base.MemoryEA(m, v(u(bQ+i(u(cz)>>24)<<(uint(fx)%32))), 0, 2))))
	Ah = ((((f2^Nz)*f3^NA)*f3^NB)*f3 ^ NC) * f3
	m1 = dY + 4
	if u(m1) < u(mW) {
		dY = m1
		f2 = Ah
		goto dF
	}
	fy = m1
	K = Ah
aV:
	*I(p.Add(a, v(u(c))+20)) = fy
	yT = 0
dG:
	ay = *I(p.Add(a, v(u(c))+20))
	fz = *I(p.Add(a, v(u(c))+24))
	if u(fz) <= u(ay) {
		y = K
		goto b
	}
	dZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	fA = dZ & 255
	if -1 < dZ {
		t = fA
		d0 = 1
		goto ar
	}
	if 4294967263 < u(dZ) {
		goto dH
	}
	if u(dZ) < 4294967234 {
		y = K
		goto b
	}
	if u(fz) < u(ay+2) {
		y = K
		goto b
	}
	yU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 1, 1))))
	if yU&192 != 128 {
		y = K
		goto b
	}
	t = yU&63 | fA<<6&1984
	d0 = 2
ar:
	*I(p.Add(a, v(u(c))+20)) = ay + d0
	cA = *I(p.Add(a, v(u(c))+28))
	Mw = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 24, 1))))
	if Mw != 1 {
		zd = cA
		goto bD
	}
	y0 = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 32, 4)))
	y1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y0+t&4095)), 0, 1))))
	if -1 < y1 {
		goto n
	}
	d1 = *I(p.Add(a, v(u(c))+52))
	Mx = i(*B(p.Add(a, base.MemoryEA(m, v(u(y0+d1&4095)), 0, 1))))
	if Mx&64 == 0 {
		goto n
	}
	y2 = *I(p.Add(a, v(u(cA))+28))
	m4 = *I(p.Add(a, base.MemoryEA(m, v(u(y2)), 0, 4)))
	m5 = *I(p.Add(a, base.MemoryEA(m, v(u(y2)), 4, 4)))
	if m4 == m5 {
		goto n
	}
	My = base.I32_div_s(m5-m4, i(84))
	m6 = m4
	m7 = My
dI:
	m8 = i(u(m7) >> 1)
	y3 = 84
	y4 = m6 + m8*y3
	m9 = *I(p.Add(a, base.MemoryEA(m, v(u(y4)), 0, 4)))
	Mz = base.B2i32(u(m9) < u(t))
	if u(m9) < u(t) {
		goto dJ
	}
	cB = m6
dK:
	if u(m9) < u(t) {
		goto dL
	}
	na = m8
dM:
	if na != 0 {
		m6 = cB
		m7 = na
		goto dI
	}
	if cB == m5 {
		goto n
	}
	MA = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	if MA != t {
		goto n
	}
	nb = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 16, 4)))
	nc = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 20, 4)))
	if nb == nc {
		goto n
	}
	MB = base.I32_div_s(nc-nb, i(84))
	nd = MB
	ne = nb
dN:
	nf = i(u(nd) >> 1)
	y5 = 84
	y6 = ne + nf*y5
	ng = *I(p.Add(a, base.MemoryEA(m, v(u(y6)), 0, 4)))
	MC = base.B2i32(u(ng) < u(d1))
	if u(ng) < u(d1) {
		goto dO
	}
	bR = ne
dP:
	if u(ng) < u(d1) {
		goto dQ
	}
	nh = nf
dR:
	if nh != 0 {
		nd = nh
		ne = bR
		goto dN
	}
	if bR == nc {
		goto n
	}
	MD = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	if MD != d1 {
		goto n
	}
	y7 = *I(p.Add(a, v(u(c))+8))
	ME = *I(p.Add(a, u(cA)))
	if ME != 2 {
		goto dS
	}
	y8 = 7
	*I(p.Add(a, v(u(c))+60)) = y8
	y9 = y8
	za = bR + y7<<1 + 34
dT:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = za
	MF = i(*H(p.Add(a, base.MemoryEA(m, v(u(bR+y7<<1)), 28, 2))))
	fD = MF
	np = y9
bE:
	if fD&65535 != 0 {
		goto dU
	}
	zu = 512
dV:
	zv = fD
	zw = np
	zx = bQ + zu
dW:
	mX = zw
	n0 = (K ^ base.I64_extend_i32_u(zv)&65535) * 1099511628211
	bQ = zx
	goto dD
dg:
	nV = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = nV
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = nV
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aA
	*I(p.Add(a, v(u(c))+20)) = l1
	lW = 0
	*I(p.Add(a, v(u(c))+16)) = lW
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = lW
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = nV
	KW = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 2))) = h(KW)
	*I(p.Add(a, v(u(c))+64)) = l1
	*I(p.Add(a, v(u(c))+60)) = lW
	*I(p.Add(a, v(u(c))+56)) = l0
	w9 = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = w9
	Nu = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	z9 = Nu ^ -3750763034362895579
	xa = c + 32
	KX = *I(p.Add(a, v(u(l0))+28))
	if KX != 0 {
		goto bF
	}
	KY = *I(p.Add(a, v(u(l0))+84))
	if KY != 1 {
		goto bF
	}
	KZ = *I(p.Add(a, v(u(l0))+32))
	if KZ == 0 {
		goto dX
	}
bF:
	lX = 0
	nW = z9
dY:
	if lX == 0 {
		goto bG
	}
	K0 = *I(p.Add(a, v(u(c))+16))
	xb = K0 << 1
	K1 = *I(p.Add(a, v(u(c))+12))
	fl = K1
	lY = lX
dZ:
	xc = i(*H(p.Add(a, base.MemoryEA(m, v(u(fl)), 0, 2))))
	if xc != 0 {
		goto d0
	}
	xd = fl + xb
	lZ = lY + -1
	if lZ != 0 {
		fl = xd
		lY = lZ
		goto dZ
	}
	*I(p.Add(a, v(u(c))+60)) = lZ
	*I(p.Add(a, v(u(c))+12)) = xd
bG:
	av = *I(p.Add(a, v(u(c))+20))
	fm = *I(p.Add(a, v(u(c))+24))
	if u(fm) <= u(av) {
		goto h
	}
	dJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	fn = dJ & 255
	if -1 < dJ {
		r = fn
		dK = 1
		goto as
	}
	if 4294967263 < u(dJ) {
		goto d1
	}
	if u(dJ) < 4294967234 {
		goto h
	}
	if u(fm) < u(av+2) {
		goto h
	}
	xe = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))))
	if xe&192 != 128 {
		goto h
	}
	r = xe&63 | fn<<6&1984
	dK = 2
as:
	*I(p.Add(a, v(u(c))+20)) = av + dK
	cr = *I(p.Add(a, v(u(c))+28))
	K2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 24, 1))))
	if K2 != 1 {
		xv = cr
		goto bH
	}
	xk = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 32, 4)))
	xl = i(*S(p.Add(a, base.MemoryEA(m, v(u(xk+r&4095)), 0, 1))))
	if -1 < xl {
		goto o
	}
	dL = *I(p.Add(a, v(u(c))+52))
	K3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(xk+dL&4095)), 0, 1))))
	if K3&64 == 0 {
		goto o
	}
	xm = *I(p.Add(a, v(u(cr))+28))
	l7 = *I(p.Add(a, base.MemoryEA(m, v(u(xm)), 0, 4)))
	l8 = *I(p.Add(a, base.MemoryEA(m, v(u(xm)), 4, 4)))
	if l7 == l8 {
		goto o
	}
	K4 = base.I32_div_s(l8-l7, i(84))
	l9 = l7
	ma = K4
d2:
	mb = i(u(ma) >> 1)
	xn = 84
	xo = l9 + mb*xn
	mc = *I(p.Add(a, base.MemoryEA(m, v(u(xo)), 0, 4)))
	K5 = base.B2i32(u(mc) < u(r))
	if u(mc) < u(r) {
		goto d3
	}
	cs = l9
d4:
	if u(mc) < u(r) {
		goto d5
	}
	md = mb
d6:
	if md != 0 {
		l9 = cs
		ma = md
		goto d2
	}
	if cs == l8 {
		goto o
	}
	K6 = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 4)))
	if K6 != r {
		goto o
	}
	me = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 16, 4)))
	mf = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 20, 4)))
	if me == mf {
		goto o
	}
	K7 = base.I32_div_s(mf-me, i(84))
	mg = K7
	mh = me
d7:
	mi = i(u(mg) >> 1)
	xp = 84
	xq = mh + mi*xp
	mj = *I(p.Add(a, base.MemoryEA(m, v(u(xq)), 0, 4)))
	K8 = base.B2i32(u(mj) < u(dL))
	if u(mj) < u(dL) {
		goto d8
	}
	bM = mh
d9:
	if u(mj) < u(dL) {
		goto ea
	}
	mk = mi
eb:
	if mk != 0 {
		mg = mk
		mh = bM
		goto d7
	}
	if bM == mf {
		goto o
	}
	K9 = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	if K9 != dL {
		goto o
	}
	xr = *I(p.Add(a, v(u(c))+8))
	La = *I(p.Add(a, u(cr)))
	if La != 2 {
		goto ec
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	xs = bM + xr<<1 + 34
ed:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = xs
	Lb = i(*H(p.Add(a, base.MemoryEA(m, v(u(bM+xr<<1)), 28, 2))))
	ct = Lb
at:
	dN = ct & 65535
	if dN == 0 {
		aw = dN
		goto p
	}
	Lu = *I(p.Add(a, v(u(c))+56))
	mq = *I(p.Add(a, base.MemoryEA(m, v(u(Lu)), 32, 4)))
	if mq == 0 {
		aw = dN
		goto p
	}
	Lv = *I(p.Add(a, base.MemoryEA(m, v(u(mq)), 0, 4)))
	if Lv == 0 {
		ak = dN
		goto bI
	}
	Lw = *I(p.Add(a, v(u(c))+8))
	if Lw != 0 {
		ak = dN
		goto bI
	}
	bc = c + 8
	aj = ct & 65535
	Lx = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 48, 4)))
	xN = *I(p.Add(a, base.MemoryEA(m, v(u(Lx)), 32, 4)))
	if xN == 15995908 {
		bd = aj
		goto G
	}
	if u(aj) < 7239 {
		bd = aj
		goto G
	}
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(xN)), 0, 4)))
	Ly = i(*H(p.Add(a, base.MemoryEA(m, v(u(fq)), 84, 2))))
	if u(Ly) < u(aj) {
		bd = aj
		goto G
	}
	xO = *I(p.Add(a, v(u(fq))+80))
	if xO < 1 {
		bd = aj
		goto G
	}
	dO = fq + 20
	xP = xO
ee:
	xQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(dO+-4)), 0, 2))))
	if u(aj) < u(xQ) {
		goto bJ
	}
	Lz = i(*H(p.Add(a, base.MemoryEA(m, v(u(dO+-2)), 0, 2))))
	if u(Lz) < u(aj) {
		goto bJ
	}
	xR = i(*H(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 2))))
	if fq != 15995968 {
		goto bK
	}
	if xR&65535 != 0 {
		goto bK
	}
	LA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 61, 1))))
	xS = (LA ^ -1) & 1
	*B(p.Add(a, v(u(bc))+61)) = b(xS)
	if xS != 0 {
		bd = aj
		goto G
	}
	LB = *I(p.Add(a, v(u(bc))+52))
	xT = 1
	*I(p.Add(a, v(u(bc))+52)) = LB + xT
	LC = *I(p.Add(a, v(u(bc))+4))
	LD = *I(p.Add(a, v(u(bc))+8))
	*I(p.Add(a, v(u(bc))+4)) = LC - LD<<(uint(xT)%32)
	bd = 64390
G:
	ak = bd & 65535
bI:
	LE = *I(p.Add(a, base.MemoryEA(m, v(u(mq)), 8, 4)))
	if LE == 0 {
		aw = ak
		goto p
	}
	LF = *I(p.Add(a, v(u(c))+56))
	LG = *I(p.Add(a, base.MemoryEA(m, v(u(LF)), 32, 4)))
	LH = *I(p.Add(a, base.MemoryEA(m, v(u(LG)), 8, 4)))
	if LH != 1 {
		aw = ak
		goto p
	}
	if 31 < u(ak) {
		aw = ak
		goto p
	}
	LI = *I(p.Add(a, v(u(c))+8))
	if LI != 2 {
		aw = ak
		goto p
	}
	if 29 < u(ak) {
		goto bL
	}
	if i(1)<<(uint(ak)%32)&537288448 == 0 {
		goto bL
	}
	aw = ak | 256
p:
	LL = *I(p.Add(a, v(u(c))+60))
	lX = LL
	nW = (nW ^ base.I64_extend_i32_u(aw)) * 1099511628211
	goto dY
dh:
	nK = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = nK
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = nK
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aA
	*I(p.Add(a, v(u(c))+20)) = l1
	jY = 0
	*I(p.Add(a, v(u(c))+16)) = jY
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = jY
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = nK
	HS = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 2))) = h(HS)
	*I(p.Add(a, v(u(c))+64)) = l1
	*I(p.Add(a, v(u(c))+60)) = jY
	*I(p.Add(a, v(u(c))+56)) = l0
	tW = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = tW
	Nk = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	zV = Nk ^ -3750763034362895579
	tX = c + 32
	HT = *I(p.Add(a, v(u(l0))+28))
	if HT != 0 {
		goto bM
	}
	HU = *I(p.Add(a, v(u(l0))+84))
	if HU != 1 {
		goto bM
	}
	HV = *I(p.Add(a, v(u(l0))+32))
	if HV == 0 {
		goto ef
	}
bM:
	jZ = 0
	fR = zV
eg:
	if jZ == 0 {
		goto bN
	}
	HW = *I(p.Add(a, v(u(c))+16))
	tY = HW << 1
	HX = *I(p.Add(a, v(u(c))+12))
	eQ = HX
	j0 = jZ
eh:
	tZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(eQ)), 0, 2))))
	if tZ != 0 {
		goto ei
	}
	t0 = eQ + tY
	j1 = j0 + -1
	if j1 != 0 {
		eQ = t0
		j0 = j1
		goto eh
	}
	*I(p.Add(a, v(u(c))+60)) = j1
	*I(p.Add(a, v(u(c))+12)) = t0
bN:
	ap = *I(p.Add(a, v(u(c))+20))
	eR = *I(p.Add(a, v(u(c))+24))
	if u(eR) <= u(ap) {
		goto i
	}
	dm = i(*S(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	eS = dm & 255
	if -1 < dm {
		d = eS
		dn = 1
		goto au
	}
	if 4294967263 < u(dm) {
		goto ej
	}
	if u(dm) < 4294967234 {
		goto i
	}
	if u(eR) < u(ap+2) {
		goto i
	}
	t1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 1, 1))))
	if t1&192 != 128 {
		goto i
	}
	d = t1&63 | eS<<6&1984
	dn = 2
au:
	*I(p.Add(a, v(u(c))+20)) = ap + dn
	eU = *I(p.Add(a, v(u(c))+28))
	HY = i(*B(p.Add(a, base.MemoryEA(m, v(u(eU)), 24, 1))))
	if HY != 1 {
		goto bO
	}
	t7 = *I(p.Add(a, base.MemoryEA(m, v(u(eU)), 32, 4)))
	t8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t7+d&4095)), 0, 1))))
	if -1 < t8 {
		goto q
	}
	a0 = *I(p.Add(a, v(u(c))+52))
	HZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t7+a0&4095)), 0, 1))))
	if HZ&64 == 0 {
		goto q
	}
	t9 = *I(p.Add(a, v(u(eU))+28))
	j4 = *I(p.Add(a, base.MemoryEA(m, v(u(t9)), 0, 4)))
	j5 = *I(p.Add(a, base.MemoryEA(m, v(u(t9)), 4, 4)))
	if j4 == j5 {
		goto q
	}
	H0 = base.I32_div_s(j5-j4, i(84))
	j6 = j4
	j7 = H0
ek:
	j8 = i(u(j7) >> 1)
	ua = 84
	ub = j6 + j8*ua
	j9 = *I(p.Add(a, base.MemoryEA(m, v(u(ub)), 0, 4)))
	H1 = base.B2i32(u(j9) < u(d))
	if u(j9) < u(d) {
		goto el
	}
	ce = j6
em:
	if u(j9) < u(d) {
		goto en
	}
	ka = j8
eo:
	if ka != 0 {
		j6 = ce
		j7 = ka
		goto ek
	}
	if ce == j5 {
		goto q
	}
	H2 = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	if H2 != d {
		goto q
	}
	kb = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 16, 4)))
	kc = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 20, 4)))
	if kb == kc {
		goto q
	}
	H3 = base.I32_div_s(kc-kb, i(84))
	kd = H3
	ke = kb
ep:
	kf = i(u(kd) >> 1)
	uc = 84
	ud = ke + kf*uc
	kg = *I(p.Add(a, base.MemoryEA(m, v(u(ud)), 0, 4)))
	H4 = base.B2i32(u(kg) < u(a0))
	if u(kg) < u(a0) {
		goto eq
	}
	bE = ke
er:
	if u(kg) < u(a0) {
		goto es
	}
	kh = kf
et:
	if kh != 0 {
		kd = kh
		ke = bE
		goto ep
	}
	if bE == kc {
		goto q
	}
	H5 = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	if H5 != a0 {
		goto q
	}
	ki = *I(p.Add(a, v(u(c))+8))
	H6 = *I(p.Add(a, u(eU)))
	if H6 != 2 {
		goto eu
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	ue = bE + ki<<1 + 34
ev:
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = ue
	H7 = *I(p.Add(a, v(u(c))+56))
	H8 = *I(p.Add(a, base.MemoryEA(m, v(u(H7)), 32, 4)))
	if H8 != 15995884 {
		goto aW
	}
	if ki != 3 {
		goto aW
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	uf = 8
	if u(a0+-12449) < 90 {
		kj = uf
		goto bP
	}
	if u(a0+-65382) < 56 {
		kj = uf
		goto bP
	}
	if 85 < u(a0+-12353) {
		goto aW
	}
	kj = 2
bP:
	*I(p.Add(a, v(u(c))+52)) = 0
	n = kj
j:
	if n == 0 {
		aq = n
		goto r
	}
	Iv = *I(p.Add(a, v(u(c))+56))
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(Iv)), 32, 4)))
	if kq == 0 {
		aq = n
		goto r
	}
	Iw = *I(p.Add(a, base.MemoryEA(m, v(u(kq)), 0, 4)))
	if Iw == 0 {
		ae = n
		goto bQ
	}
	Ix = *I(p.Add(a, v(u(c))+8))
	if Ix != 0 {
		ae = n
		goto bQ
	}
	a2 = c + 8
	Iy = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 48, 4)))
	uC = *I(p.Add(a, base.MemoryEA(m, v(u(Iy)), 32, 4)))
	if uC == 15995908 {
		a3 = n
		goto H
	}
	if u(n) < 7239 {
		a3 = n
		goto H
	}
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(uC)), 0, 4)))
	Iz = i(*H(p.Add(a, base.MemoryEA(m, v(u(eW)), 84, 2))))
	if u(Iz) < u(n) {
		a3 = n
		goto H
	}
	uD = *I(p.Add(a, v(u(eW))+80))
	if uD < 1 {
		a3 = n
		goto H
	}
	dp = eW + 20
	uE = uD
ew:
	uF = i(*H(p.Add(a, base.MemoryEA(m, v(u(dp+-4)), 0, 2))))
	if u(n) < u(uF) {
		goto bR
	}
	IA = i(*H(p.Add(a, base.MemoryEA(m, v(u(dp+-2)), 0, 2))))
	if u(IA) < u(n) {
		goto bR
	}
	uG = i(*H(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 2))))
	if eW != 15995968 {
		goto bS
	}
	if uG&65535 != 0 {
		goto bS
	}
	IB = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 61, 1))))
	uH = (IB ^ -1) & 1
	*B(p.Add(a, v(u(a2))+61)) = b(uH)
	if uH != 0 {
		a3 = n
		goto H
	}
	IC = *I(p.Add(a, v(u(a2))+52))
	uI = 1
	*I(p.Add(a, v(u(a2))+52)) = IC + uI
	ID = *I(p.Add(a, v(u(a2))+4))
	IE = *I(p.Add(a, v(u(a2))+8))
	*I(p.Add(a, v(u(a2))+4)) = ID - IE<<(uint(uI)%32)
	a3 = 64390
H:
	ae = a3 & 65535
bQ:
	IF = *I(p.Add(a, base.MemoryEA(m, v(u(kq)), 8, 4)))
	if IF == 0 {
		aq = ae
		goto r
	}
	IG = *I(p.Add(a, v(u(c))+56))
	IH = *I(p.Add(a, base.MemoryEA(m, v(u(IG)), 32, 4)))
	II = *I(p.Add(a, base.MemoryEA(m, v(u(IH)), 8, 4)))
	if II != 1 {
		aq = ae
		goto r
	}
	if 31 < u(ae) {
		aq = ae
		goto r
	}
	IJ = *I(p.Add(a, v(u(c))+8))
	if IJ != 2 {
		aq = ae
		goto r
	}
	if 29 < u(ae) {
		goto bT
	}
	if i(1)<<(uint(ae)%32)&537288448 == 0 {
		goto bT
	}
	aq = ae | 256
r:
	IP = *I(p.Add(a, v(u(c))+60))
	jZ = IP
	fR = (fR ^ base.I64_extend_i32_u(aq)) * 1099511628211
	goto eg
de:
	aF = l1 + l2
	fE = base.I64_extend_i32_u(l0)<<32 | base.I64_extend_i32_u(n3)
	switch n2 + -1 {
	case 0:
		goto ex
	case 1:
		goto ey
	default:
	case 3:
		goto ez
	}
	nA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = nA
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = nA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aF
	*I(p.Add(a, v(u(c))+20)) = l1
	hP = 0
	*I(p.Add(a, v(u(c))+16)) = hP
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = hP
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = nA
	DX = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(DX)
	*J(p.Add(a, v(u(c))+68)) = fE
	*I(p.Add(a, v(u(c))+64)) = l1
	*I(p.Add(a, v(u(c))+60)) = hP
	*I(p.Add(a, v(u(c))+56)) = l0
	qM = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = qM
	M6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	zH = M6 ^ -3750763034362895579
	qN = c + 32
	DY = *I(p.Add(a, v(u(l0))+28))
	if DY != 0 {
		goto bU
	}
	DZ = *I(p.Add(a, v(u(l0))+84))
	if DZ != 1 {
		goto bU
	}
	D0 = *I(p.Add(a, v(u(l0))+32))
	if D0 == 0 {
		goto eA
	}
bU:
	hQ = 0
	nB = zH
eB:
	if hQ == 0 {
		goto bV
	}
	D1 = *I(p.Add(a, v(u(c))+16))
	qO = D1 << 1
	D2 = *I(p.Add(a, v(u(c))+12))
	et = D2
	hR = hQ
eC:
	qP = i(*H(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 2))))
	if qP != 0 {
		goto eD
	}
	qQ = et + qO
	hS = hR + -1
	if hS != 0 {
		et = qQ
		hR = hS
		goto eC
	}
	*I(p.Add(a, v(u(c))+60)) = hS
	*I(p.Add(a, v(u(c))+12)) = qQ
bV:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	D3 = *I(p.Add(a, v(u(c))+72))
	D4 = *I(p.Add(a, v(u(c))+20))
	D5 = *I(p.Add(a, v(u(c))+24))
	D6 = *I(p.Add(a, v(u(c))+68))
	qR = m.T0[D6].(func(*base.Module, i, i, i, i) i)(m, D3, c+80, D4, D5)
	a = m.M
	D7 = m.ExcPending
	if D7 != 0 {
		goto a
	}
	if 0 < qR {
		goto eE
	}
	D8 = *I(p.Add(a, v(u(c))+8))
	qS = D8 + 1
	*I(p.Add(a, v(u(c))+8)) = qS
	if 2 < u(qS) {
		w = -1
		goto O
	}
	D9 = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = D9
	w = 0
O:
	if w < 1 {
		goto bW
	}
	EE = *I(p.Add(a, v(u(c))+56))
	id = *I(p.Add(a, base.MemoryEA(m, v(u(EE)), 32, 4)))
	if id == 0 {
		goto bW
	}
	EF = *I(p.Add(a, base.MemoryEA(m, v(u(id)), 0, 4)))
	if EF == 0 {
		ac = w
		goto bX
	}
	EG = *I(p.Add(a, v(u(c))+8))
	if EG != 0 {
		ac = w
		goto bX
	}
	aQ = c + 8
	EH = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 48, 4)))
	rl = *I(p.Add(a, base.MemoryEA(m, v(u(EH)), 32, 4)))
	if rl == 15995908 {
		aR = w
		goto I
	}
	if u(w) < 7239 {
		aR = w
		goto I
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(rl)), 0, 4)))
	EI = i(*H(p.Add(a, base.MemoryEA(m, v(u(ew)), 84, 2))))
	if u(EI) < u(w) {
		aR = w
		goto I
	}
	rm = *I(p.Add(a, v(u(ew))+80))
	if rm < 1 {
		aR = w
		goto I
	}
	cZ = ew + 20
	rn = rm
eF:
	ro = i(*H(p.Add(a, base.MemoryEA(m, v(u(cZ+-4)), 0, 2))))
	if u(w) < u(ro) {
		goto bY
	}
	EJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(cZ+-2)), 0, 2))))
	if u(EJ) < u(w) {
		goto bY
	}
	rp = i(*H(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 2))))
	if ew != 15995968 {
		goto bZ
	}
	if rp&65535 != 0 {
		goto bZ
	}
	EK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 68, 1))))
	rq = (EK ^ -1) & 1
	*B(p.Add(a, v(u(aQ))+68)) = b(rq)
	if rq != 0 {
		aR = w
		goto I
	}
	EL = *I(p.Add(a, v(u(aQ))+52))
	rr = 1
	*I(p.Add(a, v(u(aQ))+52)) = EL + rr
	EM = *I(p.Add(a, v(u(aQ))+4))
	EN = *I(p.Add(a, v(u(aQ))+8))
	*I(p.Add(a, v(u(aQ))+4)) = EM - EN<<(uint(rr)%32)
	aR = 64390
I:
	ac = aR & 65535
bX:
	EO = *I(p.Add(a, base.MemoryEA(m, v(u(id)), 8, 4)))
	if EO == 0 {
		bt = ac
		goto P
	}
	EP = *I(p.Add(a, v(u(c))+56))
	EQ = *I(p.Add(a, base.MemoryEA(m, v(u(EP)), 32, 4)))
	ER = *I(p.Add(a, base.MemoryEA(m, v(u(EQ)), 8, 4)))
	if ER != 1 {
		bt = ac
		goto P
	}
	if 31 < u(ac) {
		bt = ac
		goto P
	}
	ES = *I(p.Add(a, v(u(c))+8))
	if ES != 2 {
		bt = ac
		goto P
	}
	if 29 < u(ac&65535) {
		goto b0
	}
	if i(1)<<(uint(ac)%32)&537288448 == 0 {
		goto b0
	}
	bt = ac | 256
P:
	ET = *I(p.Add(a, v(u(c))+60))
	hQ = ET
	nB = (nB ^ base.I64_extend_i32_u(bt)) * 1099511628211
	goto eB
df:
	nq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = nq
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = nq
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aA
	*I(p.Add(a, v(u(c))+20)) = l1
	f4 = 0
	*I(p.Add(a, v(u(c))+16)) = f4
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = f4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = nq
	Ak = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 2))) = h(Ak)
	*I(p.Add(a, v(u(c))+64)) = l1
	*I(p.Add(a, v(u(c))+60)) = f4
	*I(p.Add(a, v(u(c))+56)) = l0
	n4 = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = n4
	MZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	zy = MZ ^ -3750763034362895579
	n5 = c + 32
	Al = *I(p.Add(a, v(u(l0))+28))
	if Al != 0 {
		goto b1
	}
	Am = *I(p.Add(a, v(u(l0))+84))
	if Am != 1 {
		goto b1
	}
	An = *I(p.Add(a, v(u(l0))+32))
	if An == 0 {
		goto dA
	}
b1:
	f5 = 0
	N = zy
eG:
	if f5 == 0 {
		goto b2
	}
	Ao = *I(p.Add(a, v(u(c))+16))
	n6 = Ao << 1
	Ap = *I(p.Add(a, v(u(c))+12))
	d8 = Ap
	f6 = f5
eH:
	n7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 2))))
	if n7 != 0 {
		goto eI
	}
	n8 = d8 + n6
	f7 = f6 + -1
	if f7 != 0 {
		d8 = n8
		f6 = f7
		goto eH
	}
	*I(p.Add(a, v(u(c))+60)) = f7
	*I(p.Add(a, v(u(c))+12)) = n8
b2:
	an = *I(p.Add(a, v(u(c))+20))
	d9 = *I(p.Add(a, v(u(c))+24))
	if u(d9) <= u(an) {
		y = N
		goto b
	}
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	ea = cE & 255
	if -1 < cE {
		l = ea
		cF = 1
		goto av
	}
	if 4294967263 < u(cE) {
		goto eJ
	}
	if u(cE) < 4294967234 {
		y = N
		goto b
	}
	if u(d9) < u(an+2) {
		y = N
		goto b
	}
	n9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 1, 1))))
	if n9&192 != 128 {
		y = N
		goto b
	}
	l = n9&63 | ea<<6&1984
	cF = 2
av:
	*I(p.Add(a, v(u(c))+20)) = an + cF
	bT = *I(p.Add(a, v(u(c))+28))
	Aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 24, 1))))
	if Aq != 1 {
		oq = bT
		goto b3
	}
	of = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 32, 4)))
	og = i(*S(p.Add(a, base.MemoryEA(m, v(u(of+l&4095)), 0, 1))))
	if -1 < og {
		goto s
	}
	cG = *I(p.Add(a, v(u(c))+52))
	Ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(of+cG&4095)), 0, 1))))
	if Ar&64 == 0 {
		goto s
	}
	oh = *I(p.Add(a, v(u(bT))+28))
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(oh)), 0, 4)))
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(oh)), 4, 4)))
	if ga == gb {
		goto s
	}
	As = base.I32_div_s(gb-ga, i(84))
	gc = ga
	gd = As
eK:
	ge = i(u(gd) >> 1)
	oi = 84
	oj = gc + ge*oi
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(oj)), 0, 4)))
	At = base.B2i32(u(gf) < u(l))
	if u(gf) < u(l) {
		goto eL
	}
	bU = gc
eM:
	if u(gf) < u(l) {
		goto eN
	}
	gg = ge
eO:
	if gg != 0 {
		gc = bU
		gd = gg
		goto eK
	}
	if bU == gb {
		goto s
	}
	Au = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	if Au != l {
		goto s
	}
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 16, 4)))
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 20, 4)))
	if gh == gi {
		goto s
	}
	Av = base.I32_div_s(gi-gh, i(84))
	gj = Av
	gk = gh
eP:
	gl = i(u(gj) >> 1)
	ok = 84
	ol = gk + gl*ok
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(ol)), 0, 4)))
	Aw = base.B2i32(u(gm) < u(cG))
	if u(gm) < u(cG) {
		goto eQ
	}
	bh = gk
eR:
	if u(gm) < u(cG) {
		goto eS
	}
	gn = gl
eT:
	if gn != 0 {
		gj = gn
		gk = bh
		goto eP
	}
	if bh == gi {
		goto s
	}
	Ax = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if Ax != cG {
		goto s
	}
	om = *I(p.Add(a, v(u(c))+8))
	Ay = *I(p.Add(a, u(bT)))
	if Ay != 2 {
		goto eU
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	on = bh + om<<1 + 34
eV:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = on
	Az = i(*H(p.Add(a, base.MemoryEA(m, v(u(bh+om<<1)), 28, 2))))
	bV = Az
aw:
	cI = bV & 65535
	if cI == 0 {
		aE = cI
		goto J
	}
	AS = *I(p.Add(a, v(u(c))+56))
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(AS)), 32, 4)))
	if gu == 0 {
		aE = cI
		goto J
	}
	AT = *I(p.Add(a, base.MemoryEA(m, v(u(gu)), 0, 4)))
	if AT == 0 {
		Z = cI
		goto b4
	}
	AU = *I(p.Add(a, v(u(c))+8))
	if AU != 0 {
		Z = cI
		goto b4
	}
	aC = c + 8
	Y = bV & 65535
	AV = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 48, 4)))
	oI = *I(p.Add(a, base.MemoryEA(m, v(u(AV)), 32, 4)))
	if oI == 15995908 {
		aD = Y
		goto K
	}
	if u(Y) < 7239 {
		aD = Y
		goto K
	}
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(oI)), 0, 4)))
	AW = i(*H(p.Add(a, base.MemoryEA(m, v(u(ed)), 84, 2))))
	if u(AW) < u(Y) {
		aD = Y
		goto K
	}
	oJ = *I(p.Add(a, v(u(ed))+80))
	if oJ < 1 {
		aD = Y
		goto K
	}
	cJ = ed + 20
	oK = oJ
eW:
	oL = i(*H(p.Add(a, base.MemoryEA(m, v(u(cJ+-4)), 0, 2))))
	if u(Y) < u(oL) {
		goto b5
	}
	AX = i(*H(p.Add(a, base.MemoryEA(m, v(u(cJ+-2)), 0, 2))))
	if u(AX) < u(Y) {
		goto b5
	}
	oM = i(*H(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 2))))
	if ed != 15995968 {
		goto b6
	}
	if oM&65535 != 0 {
		goto b6
	}
	AY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 61, 1))))
	oN = (AY ^ -1) & 1
	*B(p.Add(a, v(u(aC))+61)) = b(oN)
	if oN != 0 {
		aD = Y
		goto K
	}
	AZ = *I(p.Add(a, v(u(aC))+52))
	oO = 1
	*I(p.Add(a, v(u(aC))+52)) = AZ + oO
	A0 = *I(p.Add(a, v(u(aC))+4))
	A1 = *I(p.Add(a, v(u(aC))+8))
	*I(p.Add(a, v(u(aC))+4)) = A0 - A1<<(uint(oO)%32)
	aD = 64390
K:
	Z = aD & 65535
b4:
	A2 = *I(p.Add(a, base.MemoryEA(m, v(u(gu)), 8, 4)))
	if A2 == 0 {
		aE = Z
		goto J
	}
	A3 = *I(p.Add(a, v(u(c))+56))
	A4 = *I(p.Add(a, base.MemoryEA(m, v(u(A3)), 32, 4)))
	A5 = *I(p.Add(a, base.MemoryEA(m, v(u(A4)), 8, 4)))
	if A5 != 1 {
		aE = Z
		goto J
	}
	if 31 < u(Z) {
		aE = Z
		goto J
	}
	A6 = *I(p.Add(a, v(u(c))+8))
	if A6 != 2 {
		aE = Z
		goto J
	}
	if 29 < u(Z) {
		goto b7
	}
	if i(1)<<(uint(Z)%32)&537288448 == 0 {
		goto b7
	}
	aE = Z | 256
J:
	A7 = *I(p.Add(a, v(u(c))+60))
	f5 = A7
	N = (N ^ base.I64_extend_i32_u(aE)) * 1099511628211
	goto eG
eX:
	AR = i(*H(p.Add(a, base.MemoryEA(m, v(u(oo)), 0, 2))))
	bV = AR
	goto aw
eI:
	*I(p.Add(a, v(u(c))+60)) = f6 + -1
	*I(p.Add(a, v(u(c))+12)) = d8 + n6
	bV = n7
	goto aw
eY:
	*I(p.Add(a, v(u(c))+60)) = oG + -1
	*I(p.Add(a, v(u(c))+12)) = gt + 2048
	bV = oH
	goto aw
eJ:
	if 4294967279 < u(cE) {
		goto eZ
	}
	if u(d9) < u(an+3) {
		y = N
		goto b
	}
	f8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 1, 2))))
	if f8&49344 != 32896 {
		y = N
		goto b
	}
	oa = ea << 12 & 61440
	f9 = oa | f8<<6&4032
	if u(f9) < 2048 {
		y = N
		goto b
	}
	ob = f9 | i(u(f8)>>8)&63
	oc = 3
	if u(f9) < 55296 {
		l = ob
		cF = oc
		goto av
	}
	if 57344 <= u(oa) {
		l = ob
		cF = oc
		goto av
	}
	y = N
	goto b
eZ:
	if u(d9) < u(an+4) {
		y = N
		goto b
	}
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if eb&-1061109512 != -2139062032 {
		y = N
		goto b
	}
	od = 4
	oe = eb<<(uint(od)%32)&258048 | ea<<18&1835008
	if u(oe+-1114112) < 4293918720 {
		y = N
		goto b
	}
	l = i(u(eb)>>10)&4032 | i(u(eb)>>24)&63 | oe
	cF = od
	goto av
b3:
	AC = *I(p.Add(a, base.MemoryEA(m, v(u(oq)), 20, 4)))
	or = *I(p.Add(a, base.MemoryEA(m, v(u(AC+i(u(l)>>6)&32764)), 0, 4)))
	if or != 0 {
		goto e0
	}
	if u(l+-55216) < 4294956112 {
		goto e1
	}
	os = l + 21504
	ot = os & 65535
	gp = base.I32_rem_u_s(ot, i(28))
	if gp != 0 {
		goto e2
	}
	ou = 0
e3:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = ou
	ov = 588
	ow = base.I32_div_u_s(ot, ov)
	*I(p.Add(a, v(u(c))+84)) = ow | 4352
	AD = base.I32_div_u_s((os-ow*ov)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = AD + 4449
	ox = c + 8
	if gp != 0 {
		goto e4
	}
	ec = 2
e5:
	AE = *I(p.Add(a, base.MemoryEA(m, v(u(ox)), 20, 4)))
	AF = *I(p.Add(a, base.MemoryEA(m, v(u(AE)), 20, 4)))
	gq = c + 84
	cH = c + 36
	oy = ec
e6:
	oz = *I(p.Add(a, base.MemoryEA(m, v(u(gq)), 0, 4)))
	oA = 6
	AG = *I(p.Add(a, base.MemoryEA(m, v(u(AF+i(u(oz)>>(uint(oA)%32))&67108860)), 0, 4)))
	gr = AG + oz&255<<1
	AH = i(*H(p.Add(a, base.MemoryEA(m, v(u(gr)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cH+-4)), 0, 2))) = h(AH)
	AI = i(*H(p.Add(a, base.MemoryEA(m, v(u(gr)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cH+-2)), 0, 2))) = h(AI)
	AJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(gr)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 2))) = h(AJ)
	oB = oy + -1
	if oB != 0 {
		gq = gq + 4
		cH = cH + oA
		oy = oB
		goto e6
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(ox)), 42, 2))) = h(ec)
	oD = ec + -1
e7:
	*I(p.Add(a, v(u(c))+60)) = oD
	*I(p.Add(a, v(u(c))+16)) = 3
	AO = *I(p.Add(a, v(u(c))+8))
	oE = AO << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + oE
	AP = i(*H(p.Add(a, base.MemoryEA(m, v(u(n5+oE)), 0, 2))))
	bV = AP
	goto aw
s:
	if og&1 == 0 {
		op = bT
		goto e8
	}
	oo = Fn65415(m, c+8, l, c+84)
	a = m.M
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	if oo != 0 {
		goto eX
	}
	AB = *I(p.Add(a, v(u(c))+28))
	op = AB
e8:
	*I(p.Add(a, v(u(c))+52)) = l
	oq = op
	goto b3
eL:
	bU = oj + oi
	goto eM
eN:
	gg = gd + (ge ^ -1)
	goto eO
eQ:
	bh = ol + ok
	goto eR
eS:
	gn = gj + (gl ^ -1)
	goto eT
eU:
	on = bh + 30
	goto eV
a:
	return
e0:
	*I(p.Add(a, v(u(c))+16)) = 768
	oF = or + l&255<<1
	oG = i(*H(p.Add(a, base.MemoryEA(m, v(u(oF)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = oG
	AQ = *I(p.Add(a, v(u(c))+8))
	gt = oF + AQ<<9
	*I(p.Add(a, v(u(c))+12)) = gt + 512
	oH = i(*H(p.Add(a, base.MemoryEA(m, v(u(gt)), 512, 2))))
	if oH == 0 {
		goto b2
	}
	goto eY
e1:
	if 6911 < u(l+-94208) {
		goto e9
	}
	AK = l + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(AK)
	aB = 64256
aX:
	AM = *I(p.Add(a, v(u(c))+56))
	AN = *I(p.Add(a, base.MemoryEA(m, v(u(AM)), 32, 4)))
	if AN != 15995908 {
		oC = aB
		goto fa
	}
	switch aB + -64384 {
	case 0:
		goto fb
	case 1, 2, 3:
		goto fc
	case 4:
		goto fd
	case 5:
		goto fe
	default:
	}
	switch aB + -64320 {
	case 0:
		goto ff
	case 1:
		goto fg
	default:
	}
	if aB == 64256 {
		bi = 63009
		goto Q
	}
fc:
	bi = aB + -1438
Q:
	oC = bi & 65535
fa:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(oC)
	oD = 1
	goto e7
e2:
	ou = gp + 4519
	goto e3
e4:
	ec = 3
	goto e5
e9:
	AL = l | 32768
	*H(p.Add(a, v(u(c))+38)) = h(AL)
	gs = i(u(l) >> 15)
	if u(l+-178208) < 5762 {
		goto ax
	}
	if u(l+-177984) < 222 {
		goto ax
	}
	if u(l+-173824) < 4149 {
		goto ax
	}
	if u(l+-13312) < 6582 {
		goto ax
	}
	if 42710 < u(l+-131072) {
		goto fh
	}
ax:
	aB = gs | 64384
	goto aX
fh:
	if u(l+-19968) < 20950 {
		goto fi
	}
	if 27 < u(l+-64014) {
		goto fj
	}
fi:
	aB = gs | 64320
	goto aX
fj:
	aB = gs | 64448
	goto aX
fe:
	bi = 48579
	goto Q
fd:
	bi = 48578
	goto Q
fb:
	bi = 48577
	goto Q
fg:
	bi = 48576
	goto Q
ff:
	bi = 48575
	goto Q
fk:
	aD = Y
	goto K
b5:
	oP = oK + -1
	if oP != 0 {
		cJ = cJ + 8
		oK = oP
		goto eW
	}
	goto fk
b6:
	aD = Y - oL + oM
	goto K
b7:
	aE = Z | 768
	goto J
b8:
	*J(p.Add(a, u(l3))) = zU
	goto m
fl:
	if 3 < l2 {
		goto fm
	}
	jy = l1
fn:
	He = *I(p.Add(a, base.MemoryEA(m, v(u(oQ)), 20, 4)))
	Hf = *I(p.Add(a, base.MemoryEA(m, v(u(He)), 0, 4)))
	jz = 0
	nI = zz
	bB = Hf + 512
fo:
	if jz == 0 {
		fO = nI
		goto b9
	}
	Hg = *I(p.Add(a, v(u(c))+16))
	tk = Hg << 1
	Hh = *I(p.Add(a, v(u(c))+12))
	dg = Hh
	dh = jz
	nJ = nI
ca:
	zR = j(*H(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 2))))
	if zR != 0 {
		goto fp
	}
	tl = dg + tk
	jA = dh + -1
	if jA != 0 {
		dg = tl
		dh = jA
		goto ca
	}
	*I(p.Add(a, v(u(c))+60)) = jA
	*I(p.Add(a, v(u(c))+12)) = tl
	fO = nJ
b9:
	jB = *I(p.Add(a, v(u(c))+20))
	if u(jy) <= u(jB) {
		eM = jB
		d5 = fO
		goto aY
	}
	di = jB
	fP = fO
fq:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 4)))
	if (cb+16843009)&-2139062144 != 0 {
		eM = di
		d5 = fP
		goto aY
	}
	if (cb+-538976288)&-2139062144 != 0 {
		eM = di
		d5 = fP
		goto aY
	}
	jC = 255
	eL = 1
	Ng = j(*H(p.Add(a, base.MemoryEA(m, v(u(bB+cb&jC<<(uint(eL)%32))), 0, 2))))
	fQ = 1099511628211
	Nh = j(*H(p.Add(a, base.MemoryEA(m, v(u(bB+i(u(cb)>>8)&jC<<(uint(eL)%32))), 0, 2))))
	Ni = j(*H(p.Add(a, base.MemoryEA(m, v(u(bB+i(u(cb)>>16)&jC<<(uint(eL)%32))), 0, 2))))
	Nj = j(*H(p.Add(a, base.MemoryEA(m, v(u(bB+i(u(cb)>>24)<<(uint(eL)%32))), 0, 2))))
	zT = ((((fP^Ng)*fQ^Nh)*fQ^Ni)*fQ ^ Nj) * fQ
	jD = di + 4
	if u(jD) < u(jy) {
		di = jD
		fP = zT
		goto fq
	}
	eM = jD
	d5 = zT
aY:
	*I(p.Add(a, v(u(c))+20)) = eM
fr:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	Hi = *I(p.Add(a, v(u(c))+72))
	Hj = *I(p.Add(a, v(u(c))+20))
	Hk = *I(p.Add(a, v(u(c))+24))
	Hl = *I(p.Add(a, v(u(c))+68))
	to = m.T0[Hl].(func(*base.Module, i, i, i, i) i)(m, Hi, c+80, Hj, Hk)
	a = m.M
	Hm = m.ExcPending
	if Hm != 0 {
		goto a
	}
	if to < 1 {
		zU = d5
		goto b8
	}
	Hn = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = Hn + to
	aZ = *I(p.Add(a, v(u(c))+80))
	cc = *I(p.Add(a, v(u(c))+28))
	Ho = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 24, 1))))
	if Ho != 1 {
		G = aZ
		tA = cc
		goto cb
	}
	tp = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 32, 4)))
	tq = i(*S(p.Add(a, base.MemoryEA(m, v(u(tp+aZ&4095)), 0, 1))))
	if -1 < tq {
		goto t
	}
	dj = *I(p.Add(a, v(u(c))+52))
	Hp = i(*B(p.Add(a, base.MemoryEA(m, v(u(tp+dj&4095)), 0, 1))))
	if Hp&64 == 0 {
		goto t
	}
	tr = *I(p.Add(a, v(u(cc))+28))
	jE = *I(p.Add(a, base.MemoryEA(m, v(u(tr)), 0, 4)))
	jF = *I(p.Add(a, base.MemoryEA(m, v(u(tr)), 4, 4)))
	if jE == jF {
		goto t
	}
	Hq = base.I32_div_s(jF-jE, i(84))
	jG = jE
	jH = Hq
fs:
	jI = i(u(jH) >> 1)
	ts = 84
	tt = jG + jI*ts
	jJ = *I(p.Add(a, base.MemoryEA(m, v(u(tt)), 0, 4)))
	Hr = base.B2i32(u(jJ) < u(aZ))
	if u(jJ) < u(aZ) {
		goto ft
	}
	cd = jG
fu:
	if u(jJ) < u(aZ) {
		goto fv
	}
	jK = jI
fw:
	if jK != 0 {
		jG = cd
		jH = jK
		goto fs
	}
	if cd == jF {
		goto t
	}
	Hs = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if Hs != aZ {
		goto t
	}
	jL = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 16, 4)))
	jM = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 20, 4)))
	if jL == jM {
		goto t
	}
	Ht = base.I32_div_s(jM-jL, i(84))
	jN = Ht
	jO = jL
fx:
	jP = i(u(jN) >> 1)
	tu = 84
	tv = jO + jP*tu
	jQ = *I(p.Add(a, base.MemoryEA(m, v(u(tv)), 0, 4)))
	Hu = base.B2i32(u(jQ) < u(dj))
	if u(jQ) < u(dj) {
		goto fy
	}
	bC = jO
fz:
	if u(jQ) < u(dj) {
		goto fA
	}
	jR = jP
fB:
	if jR != 0 {
		jN = jR
		jO = bC
		goto fx
	}
	if bC == jM {
		goto t
	}
	Hv = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	if Hv != dj {
		goto t
	}
	tw = *I(p.Add(a, v(u(c))+8))
	Hw = *I(p.Add(a, u(cc)))
	if Hw != 2 {
		goto fC
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	tx = bC + tw<<1 + 34
fD:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = tx
	Hx = i(*H(p.Add(a, base.MemoryEA(m, v(u(bC+tw<<1)), 28, 2))))
	eP = Hx
cc:
	if eP&65535 != 0 {
		goto fE
	}
	tS = 512
fF:
	HR = *I(p.Add(a, v(u(c))+60))
	tT = eP
	tU = HR
	tV = bB + tS
fG:
	jz = tU
	nI = (d5 ^ base.I64_extend_i32_u(tT)&65535) * 1099511628211
	bB = tV
	goto fo
ey:
	nE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = nE
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = nE
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aF
	*I(p.Add(a, v(u(c))+20)) = l1
	iH = 0
	*I(p.Add(a, v(u(c))+16)) = iH
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = iH
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = nE
	FA = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(FA)
	*J(p.Add(a, v(u(c))+68)) = fE
	*I(p.Add(a, v(u(c))+64)) = l1
	*I(p.Add(a, v(u(c))+60)) = iH
	*I(p.Add(a, v(u(c))+56)) = l0
	r2 = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = r2
	Nb = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	zM = Nb ^ -3750763034362895579
	r3 = c + 32
	FB = *I(p.Add(a, v(u(l0))+28))
	if FB != 0 {
		goto cd
	}
	FC = *I(p.Add(a, v(u(l0))+84))
	if FC != 1 {
		goto cd
	}
	FD = *I(p.Add(a, v(u(l0))+32))
	if FD == 0 {
		goto fH
	}
cd:
	iI = 0
	nF = zM
fI:
	if iI == 0 {
		goto ce
	}
	FE = *I(p.Add(a, v(u(c))+16))
	r4 = FE << 1
	FF = *I(p.Add(a, v(u(c))+12))
	eC = FF
	iJ = iI
fJ:
	r5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eC)), 0, 2))))
	if r5 != 0 {
		goto fK
	}
	r6 = eC + r4
	iK = iJ + -1
	if iK != 0 {
		eC = r6
		iJ = iK
		goto fJ
	}
	*I(p.Add(a, v(u(c))+60)) = iK
	*I(p.Add(a, v(u(c))+12)) = r6
ce:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	FG = *I(p.Add(a, v(u(c))+72))
	FH = *I(p.Add(a, v(u(c))+20))
	FI = *I(p.Add(a, v(u(c))+24))
	FJ = *I(p.Add(a, v(u(c))+68))
	r7 = m.T0[FJ].(func(*base.Module, i, i, i, i) i)(m, FG, c+80, FH, FI)
	a = m.M
	FK = m.ExcPending
	if FK != 0 {
		goto a
	}
	if 0 < r7 {
		goto fL
	}
	FL = *I(p.Add(a, v(u(c))+8))
	r8 = 1
	r9 = FL + r8
	*I(p.Add(a, v(u(c))+8)) = r9
	if u(r8) < u(r9) {
		x = -1
		goto R
	}
	FM = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = FM
	x = 0
R:
	if x < 1 {
		goto cf
	}
	Gh = *I(p.Add(a, v(u(c))+56))
	i5 = *I(p.Add(a, base.MemoryEA(m, v(u(Gh)), 32, 4)))
	if i5 == 0 {
		goto cf
	}
	Gi = *I(p.Add(a, base.MemoryEA(m, v(u(i5)), 0, 4)))
	if Gi == 0 {
		ad = x
		goto cg
	}
	Gj = *I(p.Add(a, v(u(c))+8))
	if Gj != 0 {
		ad = x
		goto cg
	}
	aV = c + 8
	Gk = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 48, 4)))
	sC = *I(p.Add(a, base.MemoryEA(m, v(u(Gk)), 32, 4)))
	if sC == 15995908 {
		aW = x
		goto L
	}
	if u(x) < 7239 {
		aW = x
		goto L
	}
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(sC)), 0, 4)))
	Gl = i(*H(p.Add(a, base.MemoryEA(m, v(u(eF)), 84, 2))))
	if u(Gl) < u(x) {
		aW = x
		goto L
	}
	sD = *I(p.Add(a, v(u(eF))+80))
	if sD < 1 {
		aW = x
		goto L
	}
	c9 = eF + 20
	sE = sD
fM:
	sF = i(*H(p.Add(a, base.MemoryEA(m, v(u(c9+-4)), 0, 2))))
	if u(x) < u(sF) {
		goto ch
	}
	Gm = i(*H(p.Add(a, base.MemoryEA(m, v(u(c9+-2)), 0, 2))))
	if u(Gm) < u(x) {
		goto ch
	}
	sG = i(*H(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 2))))
	if eF != 15995968 {
		goto ci
	}
	if sG&65535 != 0 {
		goto ci
	}
	Gn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 68, 1))))
	sH = (Gn ^ -1) & 1
	*B(p.Add(a, v(u(aV))+68)) = b(sH)
	if sH != 0 {
		aW = x
		goto L
	}
	Go = *I(p.Add(a, v(u(aV))+52))
	sI = 1
	*I(p.Add(a, v(u(aV))+52)) = Go + sI
	Gp = *I(p.Add(a, v(u(aV))+4))
	Gq = *I(p.Add(a, v(u(aV))+8))
	*I(p.Add(a, v(u(aV))+4)) = Gp - Gq<<(uint(sI)%32)
	aW = 64390
L:
	ad = aW & 65535
cg:
	Gr = *I(p.Add(a, base.MemoryEA(m, v(u(i5)), 8, 4)))
	if Gr == 0 {
		by = ad
		goto S
	}
	Gs = *I(p.Add(a, v(u(c))+56))
	Gt = *I(p.Add(a, base.MemoryEA(m, v(u(Gs)), 32, 4)))
	Gu = *I(p.Add(a, base.MemoryEA(m, v(u(Gt)), 8, 4)))
	if Gu != 1 {
		by = ad
		goto S
	}
	if 31 < u(ad) {
		by = ad
		goto S
	}
	Gv = *I(p.Add(a, v(u(c))+8))
	if Gv != 2 {
		by = ad
		goto S
	}
	if 29 < u(ad&65535) {
		goto cj
	}
	if i(1)<<(uint(ad)%32)&537288448 == 0 {
		goto cj
	}
	by = ad | 256
S:
	Gw = *I(p.Add(a, v(u(c))+60))
	iI = Gw
	nF = (nF ^ base.I64_extend_i32_u(by)) * 1099511628211
	goto fI
ez:
	nt = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = nt
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = nt
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aF
	*I(p.Add(a, v(u(c))+20)) = l1
	gU = 0
	*I(p.Add(a, v(u(c))+16)) = gU
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = gU
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = nt
	B4 = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(B4)
	*J(p.Add(a, v(u(c))+68)) = fE
	*I(p.Add(a, v(u(c))+64)) = l1
	*I(p.Add(a, v(u(c))+60)) = gU
	*I(p.Add(a, v(u(c))+56)) = l0
	pw = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = pw
	M1 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	zA = M1 ^ -3750763034362895579
	px = c + 32
	B5 = *I(p.Add(a, v(u(l0))+28))
	if B5 != 0 {
		goto ck
	}
	B6 = *I(p.Add(a, v(u(l0))+84))
	if B6 != 1 {
		goto ck
	}
	B7 = *I(p.Add(a, v(u(l0))+32))
	if B7 == 0 {
		goto fN
	}
ck:
	gV = 0
	nu = zA
fO:
	if gV == 0 {
		goto cl
	}
	B8 = *I(p.Add(a, v(u(c))+16))
	py = B8 << 1
	B9 = *I(p.Add(a, v(u(c))+12))
	ei = B9
	gW = gV
fP:
	pz = i(*H(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 2))))
	if pz != 0 {
		goto fQ
	}
	pA = ei + py
	gX = gW + -1
	if gX != 0 {
		ei = pA
		gW = gX
		goto fP
	}
	*I(p.Add(a, v(u(c))+60)) = gX
	*I(p.Add(a, v(u(c))+12)) = pA
cl:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	Ca = *I(p.Add(a, v(u(c))+72))
	Cb = *I(p.Add(a, v(u(c))+20))
	Cc = *I(p.Add(a, v(u(c))+24))
	Cd = *I(p.Add(a, v(u(c))+68))
	pB = m.T0[Cd].(func(*base.Module, i, i, i, i) i)(m, Ca, c+80, Cb, Cc)
	a = m.M
	Ce = m.ExcPending
	if Ce != 0 {
		goto a
	}
	if 0 < pB {
		goto fR
	}
	Cf = *I(p.Add(a, v(u(c))+8))
	gY = Cf + 1
	*I(p.Add(a, v(u(c))+8)) = gY
	pC = -1
	if 3 < u(gY) {
		f = pC
		goto c
	}
	if gY != 3 {
		goto cm
	}
	Cg = *I(p.Add(a, v(u(c))+56))
	Ch = *I(p.Add(a, base.MemoryEA(m, v(u(Cg)), 32, 4)))
	if Ch != 15995884 {
		goto cm
	}
	Ci = i(*B(p.Add(a, v(u(c))+77)))
	if Ci&1 == 0 {
		f = pC
		goto c
	}
cm:
	Cj = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = Cj
	f = 0
c:
	if f < 1 {
		goto cn
	}
	CT = *I(p.Add(a, v(u(c))+56))
	hm = *I(p.Add(a, base.MemoryEA(m, v(u(CT)), 32, 4)))
	if hm == 0 {
		goto cn
	}
	CU = *I(p.Add(a, base.MemoryEA(m, v(u(hm)), 0, 4)))
	if CU == 0 {
		ab = f
		goto co
	}
	CV = *I(p.Add(a, v(u(c))+8))
	if CV != 0 {
		ab = f
		goto co
	}
	aL = c + 8
	CW = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 48, 4)))
	p7 = *I(p.Add(a, base.MemoryEA(m, v(u(CW)), 32, 4)))
	if p7 == 15995908 {
		aM = f
		goto M
	}
	if u(f) < 7239 {
		aM = f
		goto M
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(p7)), 0, 4)))
	CX = i(*H(p.Add(a, base.MemoryEA(m, v(u(em)), 84, 2))))
	if u(CX) < u(f) {
		aM = f
		goto M
	}
	p8 = *I(p.Add(a, v(u(em))+80))
	if p8 < 1 {
		aM = f
		goto M
	}
	cQ = em + 20
	p9 = p8
fS:
	qa = i(*H(p.Add(a, base.MemoryEA(m, v(u(cQ+-4)), 0, 2))))
	if u(f) < u(qa) {
		goto cp
	}
	CY = i(*H(p.Add(a, base.MemoryEA(m, v(u(cQ+-2)), 0, 2))))
	if u(CY) < u(f) {
		goto cp
	}
	qb = i(*H(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 2))))
	if em != 15995968 {
		goto cq
	}
	if qb&65535 != 0 {
		goto cq
	}
	CZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 68, 1))))
	qc = (CZ ^ -1) & 1
	*B(p.Add(a, v(u(aL))+68)) = b(qc)
	if qc != 0 {
		aM = f
		goto M
	}
	C0 = *I(p.Add(a, v(u(aL))+52))
	qd = 1
	*I(p.Add(a, v(u(aL))+52)) = C0 + qd
	C1 = *I(p.Add(a, v(u(aL))+4))
	C2 = *I(p.Add(a, v(u(aL))+8))
	*I(p.Add(a, v(u(aL))+4)) = C1 - C2<<(uint(qd)%32)
	aM = 64390
M:
	ab = aM & 65535
co:
	C3 = *I(p.Add(a, base.MemoryEA(m, v(u(hm)), 8, 4)))
	if C3 == 0 {
		bo = ab
		goto T
	}
	C4 = *I(p.Add(a, v(u(c))+56))
	C5 = *I(p.Add(a, base.MemoryEA(m, v(u(C4)), 32, 4)))
	C6 = *I(p.Add(a, base.MemoryEA(m, v(u(C5)), 8, 4)))
	if C6 != 1 {
		bo = ab
		goto T
	}
	if 31 < u(ab) {
		bo = ab
		goto T
	}
	C7 = *I(p.Add(a, v(u(c))+8))
	if C7 != 2 {
		bo = ab
		goto T
	}
	if 29 < u(ab&65535) {
		goto cr
	}
	if i(1)<<(uint(ab)%32)&537288448 == 0 {
		goto cr
	}
	bo = ab | 256
T:
	C8 = *I(p.Add(a, v(u(c))+60))
	gV = C8
	nu = (nu ^ base.I64_extend_i32_u(bo)) * 1099511628211
	goto fO
ex:
	nr = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = nr
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = nr
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aF
	*I(p.Add(a, v(u(c))+20)) = l1
	gv = 0
	*I(p.Add(a, v(u(c))+16)) = gv
	*I(p.Add(a, v(u(c))+12)) = 14050636
	*I(p.Add(a, v(u(c))+8)) = gv
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = nr
	A8 = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(A8)
	*J(p.Add(a, v(u(c))+68)) = fE
	*I(p.Add(a, v(u(c))+64)) = l1
	*I(p.Add(a, v(u(c))+60)) = gv
	*I(p.Add(a, v(u(c))+56)) = l0
	oQ = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+28)) = oQ
	M0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	zz = M0 ^ -3750763034362895579
	oR = c + 32
	A9 = *I(p.Add(a, v(u(l0))+28))
	if A9 != 0 {
		goto cs
	}
	Ba = *I(p.Add(a, v(u(l0))+84))
	if Ba != 1 {
		goto cs
	}
	Bb = *I(p.Add(a, v(u(l0))+32))
	if Bb == 0 {
		goto fl
	}
cs:
	gw = 0
	ns = zz
fT:
	if gw == 0 {
		goto ct
	}
	Bc = *I(p.Add(a, v(u(c))+16))
	oS = Bc << 1
	Bd = *I(p.Add(a, v(u(c))+12))
	ee = Bd
	gx = gw
fU:
	oT = i(*H(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 2))))
	if oT != 0 {
		goto fV
	}
	oU = ee + oS
	gy = gx + -1
	if gy != 0 {
		ee = oU
		gx = gy
		goto fU
	}
	*I(p.Add(a, v(u(c))+60)) = gy
	*I(p.Add(a, v(u(c))+12)) = oU
ct:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	Be = *I(p.Add(a, v(u(c))+72))
	Bf = *I(p.Add(a, v(u(c))+20))
	Bg = *I(p.Add(a, v(u(c))+24))
	Bh = *I(p.Add(a, v(u(c))+68))
	oV = m.T0[Bh].(func(*base.Module, i, i, i, i) i)(m, Be, c+80, Bf, Bg)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	if 0 < oV {
		goto fW
	}
	Bj = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = Bj + 1
	z = -1
ak:
	if z < 1 {
		goto cu
	}
	BO = *I(p.Add(a, v(u(c))+56))
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(BO)), 32, 4)))
	if gT == 0 {
		goto cu
	}
	BP = *I(p.Add(a, base.MemoryEA(m, v(u(gT)), 0, 4)))
	if BP == 0 {
		aa = z
		goto cv
	}
	BQ = *I(p.Add(a, v(u(c))+8))
	if BQ != 0 {
		aa = z
		goto cv
	}
	aH = c + 8
	BR = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 48, 4)))
	po = *I(p.Add(a, base.MemoryEA(m, v(u(BR)), 32, 4)))
	if po == 15995908 {
		aI = z
		goto N
	}
	if u(z) < 7239 {
		aI = z
		goto N
	}
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(po)), 0, 4)))
	BS = i(*H(p.Add(a, base.MemoryEA(m, v(u(eh)), 84, 2))))
	if u(BS) < u(z) {
		aI = z
		goto N
	}
	pp = *I(p.Add(a, v(u(eh))+80))
	if pp < 1 {
		aI = z
		goto N
	}
	cN = eh + 20
	pq = pp
fX:
	pr = i(*H(p.Add(a, base.MemoryEA(m, v(u(cN+-4)), 0, 2))))
	if u(z) < u(pr) {
		goto cw
	}
	BT = i(*H(p.Add(a, base.MemoryEA(m, v(u(cN+-2)), 0, 2))))
	if u(BT) < u(z) {
		goto cw
	}
	ps = i(*H(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 2))))
	if eh != 15995968 {
		goto cx
	}
	if ps&65535 != 0 {
		goto cx
	}
	BU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 68, 1))))
	pt = (BU ^ -1) & 1
	*B(p.Add(a, v(u(aH))+68)) = b(pt)
	if pt != 0 {
		aI = z
		goto N
	}
	BV = *I(p.Add(a, v(u(aH))+52))
	pu = 1
	*I(p.Add(a, v(u(aH))+52)) = BV + pu
	BW = *I(p.Add(a, v(u(aH))+4))
	BX = *I(p.Add(a, v(u(aH))+8))
	*I(p.Add(a, v(u(aH))+4)) = BW - BX<<(uint(pu)%32)
	aI = 64390
N:
	aa = aI & 65535
cv:
	BY = *I(p.Add(a, base.MemoryEA(m, v(u(gT)), 8, 4)))
	if BY == 0 {
		bl = aa
		goto U
	}
	BZ = *I(p.Add(a, v(u(c))+56))
	B0 = *I(p.Add(a, base.MemoryEA(m, v(u(BZ)), 32, 4)))
	B1 = *I(p.Add(a, base.MemoryEA(m, v(u(B0)), 8, 4)))
	if B1 != 1 {
		bl = aa
		goto U
	}
	if 31 < u(aa) {
		bl = aa
		goto U
	}
	B2 = *I(p.Add(a, v(u(c))+8))
	if B2 != 2 {
		bl = aa
		goto U
	}
	if 29 < u(aa&65535) {
		goto cy
	}
	if i(1)<<(uint(aa)%32)&537288448 == 0 {
		goto cy
	}
	bl = aa | 256
U:
	B3 = *I(p.Add(a, v(u(c))+60))
	gw = B3
	ns = (ns ^ base.I64_extend_i32_u(bl)) * 1099511628211
	goto fT
fY:
	BN = i(*H(p.Add(a, base.MemoryEA(m, v(u(o5)), 0, 2))))
	z = BN
	goto ak
fV:
	*I(p.Add(a, v(u(c))+60)) = gx + -1
	*I(p.Add(a, v(u(c))+12)) = ee + oS
	z = oT
	goto ak
fZ:
	*I(p.Add(a, v(u(c))+60)) = pm + -1
	*I(p.Add(a, v(u(c))+12)) = gS + 2048
	z = pn
	goto ak
fW:
	Bk = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = Bk + oV
	aG = *I(p.Add(a, v(u(c))+80))
	bW = *I(p.Add(a, v(u(c))+28))
	Bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 24, 1))))
	if Bl != 1 {
		A = aG
		o7 = bW
		goto cz
	}
	oW = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 32, 4)))
	oX = i(*S(p.Add(a, base.MemoryEA(m, v(u(oW+aG&4095)), 0, 1))))
	if -1 < oX {
		goto u
	}
	cK = *I(p.Add(a, v(u(c))+52))
	Bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(oW+cK&4095)), 0, 1))))
	if Bm&64 == 0 {
		goto u
	}
	oY = *I(p.Add(a, v(u(bW))+28))
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(oY)), 0, 4)))
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(oY)), 4, 4)))
	if gz == gA {
		goto u
	}
	Bn = base.I32_div_s(gA-gz, i(84))
	gB = gz
	gC = Bn
f0:
	gD = i(u(gC) >> 1)
	oZ = 84
	o0 = gB + gD*oZ
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(o0)), 0, 4)))
	Bo = base.B2i32(u(gE) < u(aG))
	if u(gE) < u(aG) {
		goto f1
	}
	bX = gB
f2:
	if u(gE) < u(aG) {
		goto f3
	}
	gF = gD
f4:
	if gF != 0 {
		gB = bX
		gC = gF
		goto f0
	}
	if bX == gA {
		goto u
	}
	Bp = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	if Bp != aG {
		goto u
	}
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 16, 4)))
	gH = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 20, 4)))
	if gG == gH {
		goto u
	}
	Bq = base.I32_div_s(gH-gG, i(84))
	gI = Bq
	gJ = gG
f5:
	gK = i(u(gI) >> 1)
	o1 = 84
	o2 = gJ + gK*o1
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(o2)), 0, 4)))
	Br = base.B2i32(u(gL) < u(cK))
	if u(gL) < u(cK) {
		goto f6
	}
	bj = gJ
f7:
	if u(gL) < u(cK) {
		goto f8
	}
	gM = gK
f9:
	if gM != 0 {
		gI = gM
		gJ = bj
		goto f5
	}
	if bj == gH {
		goto u
	}
	Bs = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if Bs != cK {
		goto u
	}
	o3 = *I(p.Add(a, v(u(c))+8))
	Bt = *I(p.Add(a, u(bW)))
	if Bt != 2 {
		goto ga
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	o4 = bj + o3<<1 + 34
gb:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = o4
	Bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj+o3<<1)), 28, 2))))
	z = Bu
	goto ak
cz:
	By = *I(p.Add(a, base.MemoryEA(m, v(u(o7)), 20, 4)))
	o8 = *I(p.Add(a, base.MemoryEA(m, v(u(By+i(u(A)>>6)&67108860)), 0, 4)))
	if o8 != 0 {
		goto gc
	}
	if u(A+-55216) < 4294956112 {
		goto gd
	}
	o9 = A + 21504
	pa = o9 & 65535
	pb = base.I32_div_u_s(pa, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = pb | 4352
	gO = base.I32_rem_u_s(pa, i(28))
	if gO != 0 {
		goto ge
	}
	pc = 0
gf:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = pc
	Bz = base.I32_div_u_s((o9-pb*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Bz + 4449
	pd = c + 8
	if gO != 0 {
		goto gg
	}
	ef = 2
gh:
	BA = *I(p.Add(a, base.MemoryEA(m, v(u(pd)), 20, 4)))
	BB = *I(p.Add(a, base.MemoryEA(m, v(u(BA)), 20, 4)))
	gP = c + 84
	cL = c + 36
	pe = ef
gi:
	pf = *I(p.Add(a, base.MemoryEA(m, v(u(gP)), 0, 4)))
	pg = 6
	BC = *I(p.Add(a, base.MemoryEA(m, v(u(BB+i(u(pf)>>(uint(pg)%32))&67108860)), 0, 4)))
	gQ = BC + pf&255<<1
	BD = i(*H(p.Add(a, base.MemoryEA(m, v(u(gQ)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cL+-4)), 0, 2))) = h(BD)
	BE = i(*H(p.Add(a, base.MemoryEA(m, v(u(gQ)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cL+-2)), 0, 2))) = h(BE)
	BF = i(*H(p.Add(a, base.MemoryEA(m, v(u(gQ)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 2))) = h(BF)
	ph = pe + -1
	if ph != 0 {
		gP = gP + 4
		cL = cL + pg
		pe = ph
		goto gi
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(pd)), 42, 2))) = h(ef)
	pj = ef + -1
gj:
	*I(p.Add(a, v(u(c))+60)) = pj
	*I(p.Add(a, v(u(c))+16)) = 3
	BK = *I(p.Add(a, v(u(c))+8))
	pk = BK << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + pk
	BL = i(*H(p.Add(a, base.MemoryEA(m, v(u(oR+pk)), 0, 2))))
	z = BL
	goto ak
u:
	if oX&1 == 0 {
		gN = aG
		o6 = bW
		goto gk
	}
	o5 = Fn65415(m, c+8, aG, c+84)
	a = m.M
	Bv = m.ExcPending
	if Bv != 0 {
		goto a
	}
	if o5 != 0 {
		goto fY
	}
	Bw = *I(p.Add(a, v(u(c))+28))
	Bx = *I(p.Add(a, v(u(c))+80))
	gN = Bx
	o6 = Bw
gk:
	*I(p.Add(a, v(u(c))+52)) = gN
	A = gN
	o7 = o6
	goto cz
f1:
	bX = o0 + oZ
	goto f2
f3:
	gF = gC + (gD ^ -1)
	goto f4
f6:
	bj = o2 + o1
	goto f7
f8:
	gM = gI + (gK ^ -1)
	goto f9
ga:
	o4 = bj + 30
	goto gb
gc:
	*I(p.Add(a, v(u(c))+16)) = 768
	pl = o8 + A<<1&510
	pm = i(*H(p.Add(a, base.MemoryEA(m, v(u(pl)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = pm
	BM = *I(p.Add(a, v(u(c))+8))
	gS = pl + BM<<9
	*I(p.Add(a, v(u(c))+12)) = gS + 512
	pn = i(*H(p.Add(a, base.MemoryEA(m, v(u(gS)), 512, 2))))
	if pn == 0 {
		goto ct
	}
	goto fZ
gd:
	if 6911 < u(A+-94208) {
		goto gl
	}
	BG = A + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(BG)
	cM = 64256
aZ:
	BI = *I(p.Add(a, v(u(c))+56))
	BJ = *I(p.Add(a, base.MemoryEA(m, v(u(BI)), 32, 4)))
	if BJ != 15995908 {
		pi = cM
		goto gm
	}
	eg = cM & 65535
	switch eg + -64384 {
	case 0:
		goto gn
	case 1, 2, 3:
		goto gp
	case 4:
		goto gq
	case 5:
		goto gr
	default:
	}
	switch eg + -64320 {
	case 0:
		goto gs
	case 1:
		goto gt
	default:
	}
	if eg == 64256 {
		bk = 63009
		goto V
	}
gp:
	bk = eg + -1438
V:
	pi = bk & 65535
gm:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(pi)
	pj = 1
	goto gj
ge:
	pc = gO + 4519
	goto gf
gg:
	ef = 3
	goto gh
gl:
	BH = A | 32768
	*H(p.Add(a, v(u(c))+38)) = h(BH)
	gR = i(u(A) >> 15)
	if u(A+-178208) < 5762 {
		goto ay
	}
	if u(A+-177984) < 222 {
		goto ay
	}
	if u(A+-173824) < 4149 {
		goto ay
	}
	if u(A+-13312) < 6582 {
		goto ay
	}
	if 42710 < u(A+-131072) {
		goto gu
	}
ay:
	cM = gR | 64384
	goto aZ
gu:
	if u(A+-19968) < 20950 {
		goto gv
	}
	if 27 < u(A+-64014) {
		goto gw
	}
gv:
	cM = gR | 64320
	goto aZ
gw:
	cM = gR + 64448
	goto aZ
gr:
	bk = 48579
	goto V
gq:
	bk = 48578
	goto V
gn:
	bk = 48577
	goto V
gt:
	bk = 48576
	goto V
gs:
	bk = 48575
	goto V
cy:
	bl = aa | 768
	goto U
cu:
	if 0 <= z {
		bl = z
		goto U
	}
	zU = ns
	goto b8
gx:
	aI = z
	goto N
cw:
	pv = pq + -1
	if pv != 0 {
		cN = cN + 8
		pq = pv
		goto fX
	}
	goto gx
cx:
	aI = z - pr + ps
	goto N
a0:
	*J(p.Add(a, u(l3))) = nz
	goto m
fN:
	if 3 < l2 {
		goto gy
	}
	hn = l1
gz:
	C9 = *I(p.Add(a, base.MemoryEA(m, v(u(pw)), 20, 4)))
	Da = *I(p.Add(a, base.MemoryEA(m, v(u(C9)), 0, 4)))
	ho = 0
	nv = zA
	L = Da + 512
gA:
	if ho == 0 {
		fF = nv
		goto cA
	}
	Db = *I(p.Add(a, v(u(c))+16))
	qf = Db << 1
	Dc = *I(p.Add(a, v(u(c))+12))
	cR = Dc
	cS = ho
	nw = nv
cB:
	zB = j(*H(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 2))))
	if zB != 0 {
		goto gB
	}
	qg = cR + qf
	hp = cS + -1
	if hp != 0 {
		cR = qg
		cS = hp
		goto cB
	}
	*I(p.Add(a, v(u(c))+60)) = hp
	*I(p.Add(a, v(u(c))+12)) = qg
	fF = nw
cA:
	hq = *I(p.Add(a, v(u(c))+20))
	if u(hn) <= u(hq) {
		eo = hq
		cC = fF
		goto a1
	}
	cT = hq
	fG = fF
gC:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	if (bZ+16843009)&-2139062144 != 0 {
		eo = cT
		cC = fG
		goto a1
	}
	if (bZ+-538976288)&-2139062144 != 0 {
		eo = cT
		cC = fG
		goto a1
	}
	hr = 255
	en = 1
	M2 = j(*H(p.Add(a, base.MemoryEA(m, v(u(L+bZ&hr<<(uint(en)%32))), 0, 2))))
	fH = 1099511628211
	M3 = j(*H(p.Add(a, base.MemoryEA(m, v(u(L+i(u(bZ)>>8)&hr<<(uint(en)%32))), 0, 2))))
	M4 = j(*H(p.Add(a, base.MemoryEA(m, v(u(L+i(u(bZ)>>16)&hr<<(uint(en)%32))), 0, 2))))
	M5 = j(*H(p.Add(a, base.MemoryEA(m, v(u(L+i(u(bZ)>>24)<<(uint(en)%32))), 0, 2))))
	zD = ((((fG^M2)*fH^M3)*fH^M4)*fH ^ M5) * fH
	hs = cT + 4
	if u(hs) < u(hn) {
		cT = hs
		fG = zD
		goto gC
	}
	eo = hs
	cC = zD
a1:
	*I(p.Add(a, v(u(c))+20)) = eo
gD:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	Dd = *I(p.Add(a, v(u(c))+72))
	De = *I(p.Add(a, v(u(c))+20))
	Df = *I(p.Add(a, v(u(c))+24))
	Dg = *I(p.Add(a, v(u(c))+68))
	qj = m.T0[Dg].(func(*base.Module, i, i, i, i) i)(m, Dd, c+80, De, Df)
	a = m.M
	Dh = m.ExcPending
	if Dh != 0 {
		goto a
	}
	if 0 < qj {
		goto gE
	}
	Di = *I(p.Add(a, v(u(c))+8))
	ht = Di + 1
	*I(p.Add(a, v(u(c))+8)) = ht
	if 3 < u(ht) {
		nz = cC
		goto a0
	}
	if ht != 3 {
		goto cC
	}
	Dj = *I(p.Add(a, v(u(c))+56))
	Dk = *I(p.Add(a, base.MemoryEA(m, v(u(Dj)), 32, 4)))
	if Dk != 15995884 {
		goto cC
	}
	Dl = i(*B(p.Add(a, v(u(c))+77)))
	if Dl&1 == 0 {
		nz = cC
		goto a0
	}
cC:
	Dm = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = Dm
	ao = L + 512
	az = 0
v:
	DW = *I(p.Add(a, v(u(c))+60))
	ho = DW
	nv = (az ^ cC) * 1099511628211
	L = ao
	goto gA
fQ:
	*I(p.Add(a, v(u(c))+60)) = gW + -1
	*I(p.Add(a, v(u(c))+12)) = ei + py
	f = pz
	goto c
gF:
	*I(p.Add(a, v(u(c))+60)) = p5
	CS = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = hl + CS<<1
	f = p6
	goto c
fR:
	Ck = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = Ck + pB
	aJ = *I(p.Add(a, v(u(c))+80))
	ej = *I(p.Add(a, v(u(c))+28))
	Cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ej)), 24, 1))))
	if Cl != 1 {
		g = aJ
		goto cD
	}
	pD = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 32, 4)))
	pE = i(*S(p.Add(a, base.MemoryEA(m, v(u(pD+aJ&4095)), 0, 1))))
	if -1 < pE {
		goto w
	}
	aK = *I(p.Add(a, v(u(c))+52))
	Cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(pD+aK&4095)), 0, 1))))
	if Cm&64 == 0 {
		goto w
	}
	pF = *I(p.Add(a, v(u(ej))+28))
	gZ = *I(p.Add(a, base.MemoryEA(m, v(u(pF)), 0, 4)))
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(pF)), 4, 4)))
	if gZ == g0 {
		goto w
	}
	Cn = base.I32_div_s(g0-gZ, i(84))
	g1 = gZ
	g2 = Cn
gG:
	g3 = i(u(g2) >> 1)
	pG = 84
	pH = g1 + g3*pG
	g4 = *I(p.Add(a, base.MemoryEA(m, v(u(pH)), 0, 4)))
	Co = base.B2i32(u(g4) < u(aJ))
	if u(g4) < u(aJ) {
		goto gH
	}
	bY = g1
gI:
	if u(g4) < u(aJ) {
		goto gJ
	}
	g5 = g3
gK:
	if g5 != 0 {
		g1 = bY
		g2 = g5
		goto gG
	}
	if bY == g0 {
		goto w
	}
	Cp = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	if Cp != aJ {
		goto w
	}
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 16, 4)))
	g7 = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 20, 4)))
	if g6 == g7 {
		goto w
	}
	Cq = base.I32_div_s(g7-g6, i(84))
	g8 = Cq
	g9 = g6
gL:
	ha = i(u(g8) >> 1)
	pI = 84
	pJ = g9 + ha*pI
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(pJ)), 0, 4)))
	Cr = base.B2i32(u(hb) < u(aK))
	if u(hb) < u(aK) {
		goto gM
	}
	bm = g9
gN:
	if u(hb) < u(aK) {
		goto gO
	}
	hc = ha
gP:
	if hc != 0 {
		g8 = hc
		g9 = bm
		goto gL
	}
	if bm == g7 {
		goto w
	}
	Cs = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	if Cs != aK {
		goto w
	}
	hd = *I(p.Add(a, v(u(c))+8))
	Ct = *I(p.Add(a, u(ej)))
	if Ct != 2 {
		goto gQ
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	pK = bm + hd<<1 + 34
gR:
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = pK
	Cu = *I(p.Add(a, v(u(c))+56))
	Cv = *I(p.Add(a, base.MemoryEA(m, v(u(Cu)), 32, 4)))
	if Cv != 15995884 {
		goto a2
	}
	if hd != 3 {
		goto a2
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	pL = 8
	if u(aK+-12449) < 90 {
		he = pL
		goto cE
	}
	if u(aK+-65382) < 56 {
		he = pL
		goto cE
	}
	if 85 < u(aK+-12353) {
		goto a2
	}
	he = 2
cE:
	*I(p.Add(a, v(u(c))+52)) = 0
	f = he
	goto c
cF:
	p6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(hl)), 0, 2))))
	if p6 == 0 {
		goto cl
	}
	goto gF
gS:
	CR = i(*H(p.Add(a, base.MemoryEA(m, v(u(pM)), 0, 2))))
	f = CR
	goto c
a2:
	*I(p.Add(a, v(u(c))+52)) = 0
	CQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bm+hd<<1+28)), 0, 2))))
	f = CQ
	goto c
cD:
	Cy = *I(p.Add(a, v(u(c))+56))
	pN = *I(p.Add(a, base.MemoryEA(m, v(u(Cy)), 32, 4)))
	if pN != 15995884 {
		goto az
	}
	Cz = *I(p.Add(a, v(u(c))+8))
	switch Cz {
	case 0:
		goto gT
	default:
	case 3:
		goto gU
	}
az:
	CC = *I(p.Add(a, v(u(c))+28))
	CD = *I(p.Add(a, base.MemoryEA(m, v(u(CC)), 20, 4)))
	pO = *I(p.Add(a, base.MemoryEA(m, v(u(CD+i(u(g)>>6)&67108860)), 0, 4)))
	if pO != 0 {
		goto gV
	}
	if u(g+-55216) < 4294956112 {
		goto gW
	}
	pP = g + 21504
	pQ = pP & 65535
	pR = base.I32_div_u_s(pQ, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = pR | 4352
	hg = base.I32_rem_u_s(pQ, i(28))
	if hg != 0 {
		goto gX
	}
	pS = 0
gY:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = pS
	CE = base.I32_div_u_s((pP-pR*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = CE + 4449
	pT = c + 8
	if hg != 0 {
		goto gZ
	}
	ek = 2
g0:
	CF = *I(p.Add(a, base.MemoryEA(m, v(u(pT)), 20, 4)))
	CG = *I(p.Add(a, base.MemoryEA(m, v(u(CF)), 20, 4)))
	hh = c + 84
	cO = c + 36
	pU = ek
g1:
	pV = *I(p.Add(a, base.MemoryEA(m, v(u(hh)), 0, 4)))
	pW = 6
	CH = *I(p.Add(a, base.MemoryEA(m, v(u(CG+i(u(pV)>>(uint(pW)%32))&67108860)), 0, 4)))
	hi = CH + pV&255<<1
	CI = i(*H(p.Add(a, base.MemoryEA(m, v(u(hi)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cO+-4)), 0, 2))) = h(CI)
	CJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(hi)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cO+-2)), 0, 2))) = h(CJ)
	CK = i(*H(p.Add(a, base.MemoryEA(m, v(u(hi)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 2))) = h(CK)
	pX = pU + -1
	if pX != 0 {
		hh = hh + 4
		cO = cO + pW
		pU = pX
		goto g1
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(pT)), 42, 2))) = h(ek)
	p0 = ek + -1
g2:
	*I(p.Add(a, v(u(c))+60)) = p0
	*I(p.Add(a, v(u(c))+16)) = 3
	CN = *I(p.Add(a, v(u(c))+8))
	p1 = CN << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + p1
	CO = i(*H(p.Add(a, base.MemoryEA(m, v(u(px+p1)), 0, 2))))
	f = CO
	goto c
w:
	if pE&1 == 0 {
		hf = aJ
		goto g3
	}
	pM = Fn65415(m, c+8, aJ, c+84)
	a = m.M
	Cw = m.ExcPending
	if Cw != 0 {
		goto a
	}
	if pM != 0 {
		goto gS
	}
	Cx = *I(p.Add(a, v(u(c))+80))
	hf = Cx
g3:
	*I(p.Add(a, v(u(c))+52)) = hf
	g = hf
	goto cD
gH:
	bY = pH + pG
	goto gI
gJ:
	g5 = g2 + (g3 ^ -1)
	goto gK
gM:
	bm = pJ + pI
	goto gN
gO:
	hc = g8 + (ha ^ -1)
	goto gP
gQ:
	pK = bm + 30
	goto gR
gV:
	*I(p.Add(a, v(u(c))+16)) = 768
	p2 = pO + g<<1&510
	p3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(p2)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = p3
	CP = *I(p.Add(a, v(u(c))+8))
	p4 = p2 + CP<<9 + 512
	*I(p.Add(a, v(u(c))+12)) = p4
	hl = p4
	p5 = p3 + -1
	goto cF
gW:
	if 6911 < u(g+-94208) {
		goto g4
	}
	CL = g + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(CL)
	cP = 64256
a3:
	if pN != 15995908 {
		pZ = cP
		goto g5
	}
	el = cP & 65535
	switch el + -64384 {
	case 0:
		goto g6
	case 1, 2, 3:
		goto g7
	case 4:
		goto g8
	case 5:
		goto g9
	default:
	}
	switch el + -64320 {
	case 0:
		goto ha
	case 1:
		goto hb
	default:
	}
	if el == 64256 {
		bn = 63009
		goto W
	}
g7:
	bn = el + -1438
W:
	pZ = bn & 65535
g5:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(pZ)
	p0 = 1
	goto g2
gU:
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	hj = 8
	if u(g+-12449) < 90 {
		f = hj
		goto c
	}
	if u(g+-65382) < 56 {
		f = hj
		goto c
	}
	if u(g+-12540) < 3 {
		f = hj
		goto c
	}
	pY = 2
	if u(g+-12353) < 86 {
		f = pY
		goto c
	}
	if u(g+-12445) < 2 {
		f = pY
		goto c
	}
	hl = 14050636
	p5 = -1
	goto cF
gT:
	CA = i(*B(p.Add(a, v(u(c))+77)))
	if CA != 0 {
		goto az
	}
	if u(g+-12449) < 90 {
		goto al
	}
	if u(g+-65382) < 56 {
		goto al
	}
	if u(g+-12541) < 2 {
		goto al
	}
	if u(g+-12353) < 86 {
		goto al
	}
	if g == 12540 {
		goto al
	}
	if 1 < u(g+-12445) {
		goto az
	}
al:
	CB = 1
	*B(p.Add(a, v(u(c))+77)) = b(CB)
	goto az
gX:
	pS = hg + 4519
	goto gY
gZ:
	ek = 3
	goto g0
g4:
	CM = g | 32768
	*H(p.Add(a, v(u(c))+38)) = h(CM)
	hk = i(u(g) >> 15)
	if u(g+-178208) < 5762 {
		goto aA
	}
	if u(g+-177984) < 222 {
		goto aA
	}
	if u(g+-173824) < 4149 {
		goto aA
	}
	if u(g+-13312) < 6582 {
		goto aA
	}
	if 42710 < u(g+-131072) {
		goto hc
	}
aA:
	cP = hk | 64384
	goto a3
hc:
	if u(g+-19968) < 20950 {
		goto hd
	}
	if 27 < u(g+-64014) {
		goto he
	}
hd:
	cP = hk | 64320
	goto a3
he:
	cP = hk + 64448
	goto a3
g9:
	bn = 48579
	goto W
g8:
	bn = 48578
	goto W
g6:
	bn = 48577
	goto W
hb:
	bn = 48576
	goto W
ha:
	bn = 48575
	goto W
cr:
	bo = ab | 768
	goto T
cn:
	if 0 <= f {
		bo = f
		goto T
	}
	nz = nu
	goto a0
hf:
	aM = f
	goto M
cp:
	qe = p9 + -1
	if qe != 0 {
		cQ = cQ + 8
		p9 = qe
		goto fS
	}
	goto hf
cq:
	aM = f - qa + qb
	goto M
gy:
	hn = aF + -3
	goto gz
hg:
	fF = zC
	goto cA
gB:
	qh = cS + -1
	*I(p.Add(a, v(u(c))+60)) = qh
	qi = cR + qf
	*I(p.Add(a, v(u(c))+12)) = qi
	zC = (nw ^ zB) * 1099511628211
	if base.B2i32(cS == 1) == 0 {
		cR = qi
		cS = qh
		nw = zC
		goto cB
	}
	goto hg
a4:
	if es&65535 != 0 {
		goto hh
	}
	qL = 512
hi:
	ao = L + qL
	az = base.I64_extend_i32_u(es) & 65535
	goto v
hj:
	DV = i(*H(p.Add(a, base.MemoryEA(m, v(u(qs)), 0, 2))))
	es = DV
	goto a4
a5:
	*I(p.Add(a, v(u(c))+52)) = 0
	DU = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp+hI<<1+28)), 0, 2))))
	es = DU
	goto a4
hk:
	*I(p.Add(a, v(u(c))+60)) = qK
	DT = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = hO + DT<<1
	ao = L
	az = zG
	goto v
gE:
	Dn = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = Dn + qj
	aN = *I(p.Add(a, v(u(c))+80))
	ep = *I(p.Add(a, v(u(c))+28))
	Do = i(*B(p.Add(a, base.MemoryEA(m, v(u(ep)), 24, 1))))
	if Do != 1 {
		k = aN
		goto cG
	}
	qk = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 32, 4)))
	ql = i(*S(p.Add(a, base.MemoryEA(m, v(u(qk+aN&4095)), 0, 1))))
	if -1 < ql {
		goto x
	}
	aO = *I(p.Add(a, v(u(c))+52))
	Dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(qk+aO&4095)), 0, 1))))
	if Dp&64 == 0 {
		goto x
	}
	qm = *I(p.Add(a, v(u(ep))+28))
	hu = *I(p.Add(a, base.MemoryEA(m, v(u(qm)), 0, 4)))
	hv = *I(p.Add(a, base.MemoryEA(m, v(u(qm)), 4, 4)))
	if hu == hv {
		goto x
	}
	Dq = base.I32_div_s(hv-hu, i(84))
	hw = hu
	hx = Dq
hl:
	hy = i(u(hx) >> 1)
	qn = 84
	qo = hw + hy*qn
	hz = *I(p.Add(a, base.MemoryEA(m, v(u(qo)), 0, 4)))
	Dr = base.B2i32(u(hz) < u(aN))
	if u(hz) < u(aN) {
		goto hm
	}
	b0 = hw
hn:
	if u(hz) < u(aN) {
		goto ho
	}
	hA = hy
hp:
	if hA != 0 {
		hw = b0
		hx = hA
		goto hl
	}
	if b0 == hv {
		goto x
	}
	Ds = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	if Ds != aN {
		goto x
	}
	hB = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 16, 4)))
	hC = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 20, 4)))
	if hB == hC {
		goto x
	}
	Dt = base.I32_div_s(hC-hB, i(84))
	hD = Dt
	hE = hB
hq:
	hF = i(u(hD) >> 1)
	qp = 84
	qq = hE + hF*qp
	hG = *I(p.Add(a, base.MemoryEA(m, v(u(qq)), 0, 4)))
	Du = base.B2i32(u(hG) < u(aO))
	if u(hG) < u(aO) {
		goto hr
	}
	bp = hE
hs:
	if u(hG) < u(aO) {
		goto ht
	}
	hH = hF
hu:
	if hH != 0 {
		hD = hH
		hE = bp
		goto hq
	}
	if bp == hC {
		goto x
	}
	Dv = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	if Dv != aO {
		goto x
	}
	hI = *I(p.Add(a, v(u(c))+8))
	Dw = *I(p.Add(a, u(ep)))
	if Dw != 2 {
		goto hv
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	qr = bp + hI<<1 + 34
hw:
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = qr
	Dx = *I(p.Add(a, v(u(c))+56))
	Dy = *I(p.Add(a, base.MemoryEA(m, v(u(Dx)), 32, 4)))
	if Dy != 15995884 {
		goto a5
	}
	if hI != 3 {
		goto a5
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	zE = 8
	if u(aO+-12449) < 90 {
		nx = zE
		goto cH
	}
	if u(aO+-65382) < 56 {
		nx = zE
		goto cH
	}
	if 85 < u(aO+-12353) {
		goto a5
	}
	nx = 2
cH:
	*I(p.Add(a, v(u(c))+52)) = 0
	ao = L
	az = nx
	goto v
cG:
	DB = *I(p.Add(a, v(u(c))+56))
	qt = *I(p.Add(a, base.MemoryEA(m, v(u(DB)), 32, 4)))
	if qt != 15995884 {
		goto aB
	}
	DC = *I(p.Add(a, v(u(c))+8))
	switch DC {
	case 0:
		goto hx
	default:
	case 3:
		goto hy
	}
aB:
	DF = *I(p.Add(a, v(u(c))+28))
	DG = *I(p.Add(a, base.MemoryEA(m, v(u(DF)), 20, 4)))
	qu = *I(p.Add(a, base.MemoryEA(m, v(u(DG+i(u(k)>>6)&67108860)), 0, 4)))
	if qu != 0 {
		goto hz
	}
	if u(k+-55216) < 4294956112 {
		goto hA
	}
	qv = k + 21504
	qw = qv & 65535
	qx = base.I32_div_u_s(qw, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = qx | 4352
	hK = base.I32_rem_u_s(qw, i(28))
	if hK != 0 {
		goto hB
	}
	qy = 0
hC:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = qy
	DH = base.I32_div_u_s((qv-qx*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = DH + 4449
	qz = c + 8
	if hK != 0 {
		goto hD
	}
	eq = 2
hE:
	DI = *I(p.Add(a, base.MemoryEA(m, v(u(qz)), 20, 4)))
	DJ = *I(p.Add(a, base.MemoryEA(m, v(u(DI)), 20, 4)))
	hL = c + 84
	cU = c + 36
	qA = eq
hF:
	qB = *I(p.Add(a, base.MemoryEA(m, v(u(hL)), 0, 4)))
	qC = 6
	DK = *I(p.Add(a, base.MemoryEA(m, v(u(DJ+i(u(qB)>>(uint(qC)%32))&67108860)), 0, 4)))
	hM = DK + qB&255<<1
	DL = i(*H(p.Add(a, base.MemoryEA(m, v(u(hM)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cU+-4)), 0, 2))) = h(DL)
	DM = i(*H(p.Add(a, base.MemoryEA(m, v(u(hM)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cU+-2)), 0, 2))) = h(DM)
	DN = i(*H(p.Add(a, base.MemoryEA(m, v(u(hM)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 2))) = h(DN)
	qD = qA + -1
	if qD != 0 {
		hL = hL + 4
		cU = cU + qC
		qA = qD
		goto hF
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(qz)), 42, 2))) = h(eq)
	qF = eq + -1
hG:
	*I(p.Add(a, v(u(c))+60)) = qF
	*I(p.Add(a, v(u(c))+16)) = 3
	DQ = *I(p.Add(a, v(u(c))+8))
	qG = DQ << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + qG
	DR = i(*H(p.Add(a, base.MemoryEA(m, v(u(px+qG)), 0, 2))))
	es = DR
	goto a4
x:
	if ql&1 == 0 {
		hJ = aN
		goto hH
	}
	qs = Fn65415(m, c+8, aN, c+84)
	a = m.M
	Dz = m.ExcPending
	if Dz != 0 {
		goto a
	}
	if qs != 0 {
		goto hj
	}
	DA = *I(p.Add(a, v(u(c))+80))
	hJ = DA
hH:
	*I(p.Add(a, v(u(c))+52)) = hJ
	k = hJ
	goto cG
hm:
	b0 = qo + qn
	goto hn
ho:
	hA = hx + (hy ^ -1)
	goto hp
hr:
	bp = qq + qp
	goto hs
ht:
	hH = hD + (hF ^ -1)
	goto hu
hv:
	qr = bp + 30
	goto hw
cI:
	zG = j(*H(p.Add(a, base.MemoryEA(m, v(u(hO)), 0, 2))))
	if zG == 0 {
		goto gD
	}
	goto hk
hz:
	*I(p.Add(a, v(u(c))+16)) = 768
	qH = qu + k<<1&510
	qI = i(*H(p.Add(a, base.MemoryEA(m, v(u(qH)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = qI
	DS = *I(p.Add(a, v(u(c))+8))
	qJ = qH + DS<<9 + 512
	*I(p.Add(a, v(u(c))+12)) = qJ
	hO = qJ
	qK = qI + -1
	goto cI
hA:
	if 6911 < u(k+-94208) {
		goto hI
	}
	DO = k + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(DO)
	cV = 64256
a6:
	if qt != 15995908 {
		qE = cV
		goto hJ
	}
	er = cV & 65535
	switch er + -64384 {
	case 0:
		goto hK
	case 1, 2, 3:
		goto hL
	case 4:
		goto hM
	case 5:
		goto hN
	default:
	}
	switch er + -64320 {
	case 0:
		goto hO
	case 1:
		goto hP
	default:
	}
	if er == 64256 {
		bq = 63009
		goto X
	}
hL:
	bq = er + -1438
X:
	qE = bq & 65535
hJ:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(qE)
	qF = 1
	goto hG
hy:
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	ny = 8
	if u(k+-12449) < 90 {
		ao = L
		az = ny
		goto v
	}
	if u(k+-65382) < 56 {
		ao = L
		az = ny
		goto v
	}
	if u(k+-12540) < 3 {
		ao = L
		az = ny
		goto v
	}
	zF = 2
	if u(k+-12353) < 86 {
		ao = L
		az = zF
		goto v
	}
	if u(k+-12445) < 2 {
		ao = L
		az = zF
		goto v
	}
	hO = 14050636
	qK = -1
	goto cI
hx:
	DD = i(*B(p.Add(a, v(u(c))+77)))
	if DD != 0 {
		goto aB
	}
	if u(k+-12449) < 90 {
		goto am
	}
	if u(k+-65382) < 56 {
		goto am
	}
	if u(k+-12541) < 2 {
		goto am
	}
	if u(k+-12353) < 86 {
		goto am
	}
	if k == 12540 {
		goto am
	}
	if 1 < u(k+-12445) {
		goto aB
	}
am:
	DE = 1
	*B(p.Add(a, v(u(c))+77)) = b(DE)
	goto aB
hB:
	qy = hK + 4519
	goto hC
hD:
	eq = 3
	goto hE
hI:
	DP = k | 32768
	*H(p.Add(a, v(u(c))+38)) = h(DP)
	hN = i(u(k) >> 15)
	if u(k+-178208) < 5762 {
		goto aC
	}
	if u(k+-177984) < 222 {
		goto aC
	}
	if u(k+-173824) < 4149 {
		goto aC
	}
	if u(k+-13312) < 6582 {
		goto aC
	}
	if 42710 < u(k+-131072) {
		goto hQ
	}
aC:
	cV = hN | 64384
	goto a6
hQ:
	if u(k+-19968) < 20950 {
		goto hR
	}
	if 27 < u(k+-64014) {
		goto hS
	}
hR:
	cV = hN | 64320
	goto a6
hS:
	cV = hN + 64448
	goto a6
hN:
	bq = 48579
	goto X
hM:
	bq = 48578
	goto X
hK:
	bq = 48577
	goto X
hP:
	bq = 48576
	goto X
hO:
	bq = 48575
	goto X
hh:
	qL = 0
	goto hi
cJ:
	*J(p.Add(a, u(l3))) = zL
	goto m
eA:
	if 3 < l2 {
		goto hT
	}
	ie = l1
hU:
	EU = *I(p.Add(a, base.MemoryEA(m, v(u(qM)), 20, 4)))
	EV = *I(p.Add(a, base.MemoryEA(m, v(u(EU)), 0, 4)))
	ig = 0
	nC = zH
	aS = EV + 512
hV:
	if ig == 0 {
		fI = nC
		goto cK
	}
	EW = *I(p.Add(a, v(u(c))+16))
	rt = EW << 1
	EX = *I(p.Add(a, v(u(c))+12))
	c0 = EX
	c1 = ig
	nD = nC
cL:
	zI = j(*H(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 2))))
	if zI != 0 {
		goto hW
	}
	ru = c0 + rt
	ih = c1 + -1
	if ih != 0 {
		c0 = ru
		c1 = ih
		goto cL
	}
	*I(p.Add(a, v(u(c))+60)) = ih
	*I(p.Add(a, v(u(c))+12)) = ru
	fI = nD
cK:
	ii = *I(p.Add(a, v(u(c))+20))
	if u(ie) <= u(ii) {
		ey = ii
		d3 = fI
		goto a7
	}
	c2 = ii
	fJ = fI
hX:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	if (b3+16843009)&-2139062144 != 0 {
		ey = c2
		d3 = fJ
		goto a7
	}
	if (b3+-538976288)&-2139062144 != 0 {
		ey = c2
		d3 = fJ
		goto a7
	}
	ij = 255
	ex = 1
	M7 = j(*H(p.Add(a, base.MemoryEA(m, v(u(aS+b3&ij<<(uint(ex)%32))), 0, 2))))
	fK = 1099511628211
	M8 = j(*H(p.Add(a, base.MemoryEA(m, v(u(aS+i(u(b3)>>8)&ij<<(uint(ex)%32))), 0, 2))))
	M9 = j(*H(p.Add(a, base.MemoryEA(m, v(u(aS+i(u(b3)>>16)&ij<<(uint(ex)%32))), 0, 2))))
	Na = j(*H(p.Add(a, base.MemoryEA(m, v(u(aS+i(u(b3)>>24)<<(uint(ex)%32))), 0, 2))))
	zK = ((((fJ^M7)*fK^M8)*fK^M9)*fK ^ Na) * fK
	ik = c2 + 4
	if u(ik) < u(ie) {
		c2 = ik
		fJ = zK
		goto hX
	}
	ey = ik
	d3 = zK
a7:
	*I(p.Add(a, v(u(c))+20)) = ey
hY:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	EY = *I(p.Add(a, v(u(c))+72))
	EZ = *I(p.Add(a, v(u(c))+20))
	E0 = *I(p.Add(a, v(u(c))+24))
	E1 = *I(p.Add(a, v(u(c))+68))
	rx = m.T0[E1].(func(*base.Module, i, i, i, i) i)(m, EY, c+80, EZ, E0)
	a = m.M
	E2 = m.ExcPending
	if E2 != 0 {
		goto a
	}
	if 0 < rx {
		goto hZ
	}
	E3 = *I(p.Add(a, v(u(c))+8))
	ry = E3 + 1
	*I(p.Add(a, v(u(c))+8)) = ry
	if 2 < u(ry) {
		zL = d3
		goto cJ
	}
	E4 = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = E4
	iF = 0
	iG = aS + 512
cM:
	Fz = *I(p.Add(a, v(u(c))+60))
	ig = Fz
	nC = (d3 ^ base.I64_extend_i32_u(iF)&65535) * 1099511628211
	aS = iG
	goto hV
h0:
	ED = i(*H(p.Add(a, base.MemoryEA(m, v(u(q2)), 0, 2))))
	w = ED
	goto O
eD:
	*I(p.Add(a, v(u(c))+60)) = hR + -1
	*I(p.Add(a, v(u(c))+12)) = et + qO
	w = qP
	goto O
h1:
	*I(p.Add(a, v(u(c))+60)) = rj + -1
	*I(p.Add(a, v(u(c))+12)) = ic + 2048
	w = rk
	goto O
eE:
	Ea = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = Ea + qR
	aP = *I(p.Add(a, v(u(c))+80))
	b1 = *I(p.Add(a, v(u(c))+28))
	Eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 24, 1))))
	if Eb != 1 {
		C = aP
		q4 = b1
		goto cN
	}
	qT = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 32, 4)))
	qU = i(*S(p.Add(a, base.MemoryEA(m, v(u(qT+aP&4095)), 0, 1))))
	if -1 < qU {
		goto y
	}
	cW = *I(p.Add(a, v(u(c))+52))
	Ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(qT+cW&4095)), 0, 1))))
	if Ec&64 == 0 {
		goto y
	}
	qV = *I(p.Add(a, v(u(b1))+28))
	hT = *I(p.Add(a, base.MemoryEA(m, v(u(qV)), 0, 4)))
	hU = *I(p.Add(a, base.MemoryEA(m, v(u(qV)), 4, 4)))
	if hT == hU {
		goto y
	}
	Ed = base.I32_div_s(hU-hT, i(84))
	hV = hT
	hW = Ed
h2:
	hX = i(u(hW) >> 1)
	qW = 84
	qX = hV + hX*qW
	hY = *I(p.Add(a, base.MemoryEA(m, v(u(qX)), 0, 4)))
	Ee = base.B2i32(u(hY) < u(aP))
	if u(hY) < u(aP) {
		goto h3
	}
	b2 = hV
h4:
	if u(hY) < u(aP) {
		goto h5
	}
	hZ = hX
h6:
	if hZ != 0 {
		hV = b2
		hW = hZ
		goto h2
	}
	if b2 == hU {
		goto y
	}
	Ef = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	if Ef != aP {
		goto y
	}
	h0 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 16, 4)))
	h1 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 20, 4)))
	if h0 == h1 {
		goto y
	}
	Eg = base.I32_div_s(h1-h0, i(84))
	h2 = Eg
	h3 = h0
h7:
	h4 = i(u(h2) >> 1)
	qY = 84
	qZ = h3 + h4*qY
	h5 = *I(p.Add(a, base.MemoryEA(m, v(u(qZ)), 0, 4)))
	Eh = base.B2i32(u(h5) < u(cW))
	if u(h5) < u(cW) {
		goto h8
	}
	br = h3
h9:
	if u(h5) < u(cW) {
		goto ia
	}
	h6 = h4
ib:
	if h6 != 0 {
		h2 = h6
		h3 = br
		goto h7
	}
	if br == h1 {
		goto y
	}
	Ei = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	if Ei != cW {
		goto y
	}
	q0 = *I(p.Add(a, v(u(c))+8))
	Ej = *I(p.Add(a, u(b1)))
	if Ej != 2 {
		goto ic
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	q1 = br + q0<<1 + 34
id:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = q1
	Ek = i(*H(p.Add(a, base.MemoryEA(m, v(u(br+q0<<1)), 28, 2))))
	w = Ek
	goto O
cN:
	Eo = *I(p.Add(a, base.MemoryEA(m, v(u(q4)), 20, 4)))
	q5 = *I(p.Add(a, base.MemoryEA(m, v(u(Eo+i(u(C)>>6)&67108860)), 0, 4)))
	if q5 != 0 {
		goto ie
	}
	if u(C+-55216) < 4294956112 {
		goto ig
	}
	q6 = C + 21504
	q7 = q6 & 65535
	q8 = base.I32_div_u_s(q7, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = q8 | 4352
	h8 = base.I32_rem_u_s(q7, i(28))
	if h8 != 0 {
		goto ih
	}
	q9 = 0
ii:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = q9
	Ep = base.I32_div_u_s((q6-q8*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Ep + 4449
	ra = c + 8
	if h8 != 0 {
		goto ij
	}
	eu = 2
ik:
	Eq = *I(p.Add(a, base.MemoryEA(m, v(u(ra)), 20, 4)))
	Er = *I(p.Add(a, base.MemoryEA(m, v(u(Eq)), 20, 4)))
	h9 = c + 84
	cX = c + 36
	rb = eu
il:
	rc = *I(p.Add(a, base.MemoryEA(m, v(u(h9)), 0, 4)))
	rd = 6
	Es = *I(p.Add(a, base.MemoryEA(m, v(u(Er+i(u(rc)>>(uint(rd)%32))&67108860)), 0, 4)))
	ia = Es + rc&255<<1
	Et = i(*H(p.Add(a, base.MemoryEA(m, v(u(ia)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cX+-4)), 0, 2))) = h(Et)
	Eu = i(*H(p.Add(a, base.MemoryEA(m, v(u(ia)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cX+-2)), 0, 2))) = h(Eu)
	Ev = i(*H(p.Add(a, base.MemoryEA(m, v(u(ia)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 2))) = h(Ev)
	re = rb + -1
	if re != 0 {
		h9 = h9 + 4
		cX = cX + rd
		rb = re
		goto il
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(ra)), 42, 2))) = h(eu)
	rg = eu + -1
im:
	*I(p.Add(a, v(u(c))+60)) = rg
	*I(p.Add(a, v(u(c))+16)) = 3
	EA = *I(p.Add(a, v(u(c))+8))
	rh = EA << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + rh
	EB = i(*H(p.Add(a, base.MemoryEA(m, v(u(qN+rh)), 0, 2))))
	w = EB
	goto O
y:
	if qU&1 == 0 {
		h7 = aP
		q3 = b1
		goto in
	}
	q2 = Fn65415(m, c+8, aP, c+84)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto a
	}
	if q2 != 0 {
		goto h0
	}
	Em = *I(p.Add(a, v(u(c))+28))
	En = *I(p.Add(a, v(u(c))+80))
	h7 = En
	q3 = Em
in:
	*I(p.Add(a, v(u(c))+52)) = h7
	C = h7
	q4 = q3
	goto cN
h3:
	b2 = qX + qW
	goto h4
h5:
	hZ = hW + (hX ^ -1)
	goto h6
h8:
	br = qZ + qY
	goto h9
ia:
	h6 = h2 + (h4 ^ -1)
	goto ib
ic:
	q1 = br + 30
	goto id
ie:
	*I(p.Add(a, v(u(c))+16)) = 768
	ri = q5 + C<<1&510
	rj = i(*H(p.Add(a, base.MemoryEA(m, v(u(ri)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = rj
	EC = *I(p.Add(a, v(u(c))+8))
	ic = ri + EC<<9
	*I(p.Add(a, v(u(c))+12)) = ic + 512
	rk = i(*H(p.Add(a, base.MemoryEA(m, v(u(ic)), 512, 2))))
	if rk == 0 {
		goto bV
	}
	goto h1
ig:
	if 6911 < u(C+-94208) {
		goto io
	}
	Ew = C + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Ew)
	cY = 64256
a8:
	Ey = *I(p.Add(a, v(u(c))+56))
	Ez = *I(p.Add(a, base.MemoryEA(m, v(u(Ey)), 32, 4)))
	if Ez != 15995908 {
		rf = cY
		goto ip
	}
	ev = cY & 65535
	switch ev + -64384 {
	case 0:
		goto iq
	case 1, 2, 3:
		goto ir
	case 4:
		goto is
	case 5:
		goto it
	default:
	}
	switch ev + -64320 {
	case 0:
		goto iu
	case 1:
		goto iv
	default:
	}
	if ev == 64256 {
		bs = 63009
		goto Y
	}
ir:
	bs = ev + -1438
Y:
	rf = bs & 65535
ip:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(rf)
	rg = 1
	goto im
ih:
	q9 = h8 + 4519
	goto ii
ij:
	eu = 3
	goto ik
io:
	Ex = C | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Ex)
	ib = i(u(C) >> 15)
	if u(C+-178208) < 5762 {
		goto aD
	}
	if u(C+-177984) < 222 {
		goto aD
	}
	if u(C+-173824) < 4149 {
		goto aD
	}
	if u(C+-13312) < 6582 {
		goto aD
	}
	if 42710 < u(C+-131072) {
		goto iw
	}
aD:
	cY = ib | 64384
	goto a8
iw:
	if u(C+-19968) < 20950 {
		goto ix
	}
	if 27 < u(C+-64014) {
		goto iy
	}
ix:
	cY = ib | 64320
	goto a8
iy:
	cY = ib + 64448
	goto a8
it:
	bs = 48579
	goto Y
is:
	bs = 48578
	goto Y
iq:
	bs = 48577
	goto Y
iv:
	bs = 48576
	goto Y
iu:
	bs = 48575
	goto Y
b0:
	bt = ac | 768
	goto P
bW:
	if 0 <= w {
		bt = w
		goto P
	}
	zL = nB
	goto cJ
iz:
	aR = w
	goto I
bY:
	rs = rn + -1
	if rs != 0 {
		cZ = cZ + 8
		rn = rs
		goto eF
	}
	goto iz
bZ:
	aR = w - ro + rp
	goto I
hT:
	ie = aF + -3
	goto hU
iA:
	fI = zJ
	goto cK
hW:
	rv = c1 + -1
	*I(p.Add(a, v(u(c))+60)) = rv
	rw = c0 + rt
	*I(p.Add(a, v(u(c))+12)) = rw
	zJ = (nD ^ zI) * 1099511628211
	if base.B2i32(c1 == 1) == 0 {
		c0 = rw
		c1 = rv
		nD = zJ
		goto cL
	}
	goto iA
a9:
	if eB&65535 != 0 {
		goto iB
	}
	r1 = 512
iC:
	iF = eB
	iG = aS + r1
	goto cM
iD:
	Fy = i(*H(p.Add(a, base.MemoryEA(m, v(u(rI)), 0, 2))))
	eB = Fy
	goto a9
iE:
	*I(p.Add(a, v(u(c))+60)) = rZ + -1
	*I(p.Add(a, v(u(c))+12)) = iE + 2048
	iF = r0
	iG = aS
	goto cM
hZ:
	E5 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = E5 + rx
	aT = *I(p.Add(a, v(u(c))+80))
	b4 = *I(p.Add(a, v(u(c))+28))
	E6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 24, 1))))
	if E6 != 1 {
		D = aT
		rK = b4
		goto cO
	}
	rz = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 32, 4)))
	rA = i(*S(p.Add(a, base.MemoryEA(m, v(u(rz+aT&4095)), 0, 1))))
	if -1 < rA {
		goto z
	}
	c3 = *I(p.Add(a, v(u(c))+52))
	E7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(rz+c3&4095)), 0, 1))))
	if E7&64 == 0 {
		goto z
	}
	rB = *I(p.Add(a, v(u(b4))+28))
	il = *I(p.Add(a, base.MemoryEA(m, v(u(rB)), 0, 4)))
	im = *I(p.Add(a, base.MemoryEA(m, v(u(rB)), 4, 4)))
	if il == im {
		goto z
	}
	E8 = base.I32_div_s(im-il, i(84))
	in = il
	io = E8
iF:
	ip = i(u(io) >> 1)
	rC = 84
	rD = in + ip*rC
	iq = *I(p.Add(a, base.MemoryEA(m, v(u(rD)), 0, 4)))
	E9 = base.B2i32(u(iq) < u(aT))
	if u(iq) < u(aT) {
		goto iG
	}
	b5 = in
iH:
	if u(iq) < u(aT) {
		goto iI
	}
	ir = ip
iJ:
	if ir != 0 {
		in = b5
		io = ir
		goto iF
	}
	if b5 == im {
		goto z
	}
	Fa = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	if Fa != aT {
		goto z
	}
	is = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 16, 4)))
	it = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 20, 4)))
	if is == it {
		goto z
	}
	Fb = base.I32_div_s(it-is, i(84))
	iu = Fb
	iv = is
iK:
	iw = i(u(iu) >> 1)
	rE = 84
	rF = iv + iw*rE
	ix = *I(p.Add(a, base.MemoryEA(m, v(u(rF)), 0, 4)))
	Fc = base.B2i32(u(ix) < u(c3))
	if u(ix) < u(c3) {
		goto iL
	}
	bu = iv
iM:
	if u(ix) < u(c3) {
		goto iN
	}
	iy = iw
iO:
	if iy != 0 {
		iu = iy
		iv = bu
		goto iK
	}
	if bu == it {
		goto z
	}
	Fd = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if Fd != c3 {
		goto z
	}
	rG = *I(p.Add(a, v(u(c))+8))
	Fe = *I(p.Add(a, u(b4)))
	if Fe != 2 {
		goto iP
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	rH = bu + rG<<1 + 34
iQ:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = rH
	Ff = i(*H(p.Add(a, base.MemoryEA(m, v(u(bu+rG<<1)), 28, 2))))
	eB = Ff
	goto a9
cO:
	Fj = *I(p.Add(a, base.MemoryEA(m, v(u(rK)), 20, 4)))
	rL = *I(p.Add(a, base.MemoryEA(m, v(u(Fj+i(u(D)>>6)&67108860)), 0, 4)))
	if rL != 0 {
		goto iR
	}
	if u(D+-55216) < 4294956112 {
		goto iS
	}
	rM = D + 21504
	rN = rM & 65535
	rO = base.I32_div_u_s(rN, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = rO | 4352
	iA = base.I32_rem_u_s(rN, i(28))
	if iA != 0 {
		goto iT
	}
	rP = 0
iU:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = rP
	Fk = base.I32_div_u_s((rM-rO*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Fk + 4449
	rQ = c + 8
	if iA != 0 {
		goto iV
	}
	ez = 2
iW:
	Fl = *I(p.Add(a, base.MemoryEA(m, v(u(rQ)), 20, 4)))
	Fm = *I(p.Add(a, base.MemoryEA(m, v(u(Fl)), 20, 4)))
	iB = c + 84
	c4 = c + 36
	rR = ez
iX:
	rS = *I(p.Add(a, base.MemoryEA(m, v(u(iB)), 0, 4)))
	rT = 6
	Fn = *I(p.Add(a, base.MemoryEA(m, v(u(Fm+i(u(rS)>>(uint(rT)%32))&67108860)), 0, 4)))
	iC = Fn + rS&255<<1
	Fo = i(*H(p.Add(a, base.MemoryEA(m, v(u(iC)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c4+-4)), 0, 2))) = h(Fo)
	Fp = i(*H(p.Add(a, base.MemoryEA(m, v(u(iC)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c4+-2)), 0, 2))) = h(Fp)
	Fq = i(*H(p.Add(a, base.MemoryEA(m, v(u(iC)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 2))) = h(Fq)
	rU = rR + -1
	if rU != 0 {
		iB = iB + 4
		c4 = c4 + rT
		rR = rU
		goto iX
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(rQ)), 42, 2))) = h(ez)
	rW = ez + -1
iY:
	*I(p.Add(a, v(u(c))+60)) = rW
	*I(p.Add(a, v(u(c))+16)) = 3
	Fv = *I(p.Add(a, v(u(c))+8))
	rX = Fv << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + rX
	Fw = i(*H(p.Add(a, base.MemoryEA(m, v(u(qN+rX)), 0, 2))))
	eB = Fw
	goto a9
z:
	if rA&1 == 0 {
		iz = aT
		rJ = b4
		goto iZ
	}
	rI = Fn65415(m, c+8, aT, c+84)
	a = m.M
	Fg = m.ExcPending
	if Fg != 0 {
		goto a
	}
	if rI != 0 {
		goto iD
	}
	Fh = *I(p.Add(a, v(u(c))+28))
	Fi = *I(p.Add(a, v(u(c))+80))
	iz = Fi
	rJ = Fh
iZ:
	*I(p.Add(a, v(u(c))+52)) = iz
	D = iz
	rK = rJ
	goto cO
iG:
	b5 = rD + rC
	goto iH
iI:
	ir = io + (ip ^ -1)
	goto iJ
iL:
	bu = rF + rE
	goto iM
iN:
	iy = iu + (iw ^ -1)
	goto iO
iP:
	rH = bu + 30
	goto iQ
iR:
	*I(p.Add(a, v(u(c))+16)) = 768
	rY = rL + D<<1&510
	rZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(rY)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = rZ
	Fx = *I(p.Add(a, v(u(c))+8))
	iE = rY + Fx<<9
	*I(p.Add(a, v(u(c))+12)) = iE + 512
	r0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(iE)), 512, 2))))
	if r0 == 0 {
		goto hY
	}
	goto iE
iS:
	if 6911 < u(D+-94208) {
		goto i0
	}
	Fr = D + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Fr)
	c5 = 64256
ba:
	Ft = *I(p.Add(a, v(u(c))+56))
	Fu = *I(p.Add(a, base.MemoryEA(m, v(u(Ft)), 32, 4)))
	if Fu != 15995908 {
		rV = c5
		goto i1
	}
	eA = c5 & 65535
	switch eA + -64384 {
	case 0:
		goto i2
	case 1, 2, 3:
		goto i3
	case 4:
		goto i4
	case 5:
		goto i5
	default:
	}
	switch eA + -64320 {
	case 0:
		goto i6
	case 1:
		goto i7
	default:
	}
	if eA == 64256 {
		bv = 63009
		goto Z
	}
i3:
	bv = eA + -1438
Z:
	rV = bv & 65535
i1:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(rV)
	rW = 1
	goto iY
iT:
	rP = iA + 4519
	goto iU
iV:
	ez = 3
	goto iW
i0:
	Fs = D | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Fs)
	iD = i(u(D) >> 15)
	if u(D+-178208) < 5762 {
		goto aE
	}
	if u(D+-177984) < 222 {
		goto aE
	}
	if u(D+-173824) < 4149 {
		goto aE
	}
	if u(D+-13312) < 6582 {
		goto aE
	}
	if 42710 < u(D+-131072) {
		goto i8
	}
aE:
	c5 = iD | 64384
	goto ba
i8:
	if u(D+-19968) < 20950 {
		goto i9
	}
	if 27 < u(D+-64014) {
		goto ja
	}
i9:
	c5 = iD | 64320
	goto ba
ja:
	c5 = iD + 64448
	goto ba
i5:
	bv = 48579
	goto Z
i4:
	bv = 48578
	goto Z
i2:
	bv = 48577
	goto Z
i7:
	bv = 48576
	goto Z
i6:
	bv = 48575
	goto Z
iB:
	r1 = 0
	goto iC
cP:
	*J(p.Add(a, u(l3))) = zQ
	goto m
fH:
	if 3 < l2 {
		goto jb
	}
	i6 = l1
jc:
	Gx = *I(p.Add(a, base.MemoryEA(m, v(u(r2)), 20, 4)))
	Gy = *I(p.Add(a, base.MemoryEA(m, v(u(Gx)), 0, 4)))
	i7 = 0
	nG = zM
	aX = Gy + 512
jd:
	if i7 == 0 {
		fL = nG
		goto cQ
	}
	Gz = *I(p.Add(a, v(u(c))+16))
	sK = Gz << 1
	GA = *I(p.Add(a, v(u(c))+12))
	da = GA
	db = i7
	nH = nG
cR:
	zN = j(*H(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 2))))
	if zN != 0 {
		goto je
	}
	sL = da + sK
	i8 = db + -1
	if i8 != 0 {
		da = sL
		db = i8
		goto cR
	}
	*I(p.Add(a, v(u(c))+60)) = i8
	*I(p.Add(a, v(u(c))+12)) = sL
	fL = nH
cQ:
	i9 = *I(p.Add(a, v(u(c))+20))
	if u(i6) <= u(i9) {
		eH = i9
		d4 = fL
		goto bb
	}
	dc = i9
	fM = fL
jf:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	if (b8+16843009)&-2139062144 != 0 {
		eH = dc
		d4 = fM
		goto bb
	}
	if (b8+-538976288)&-2139062144 != 0 {
		eH = dc
		d4 = fM
		goto bb
	}
	ja = 255
	eG = 1
	Nc = j(*H(p.Add(a, base.MemoryEA(m, v(u(aX+b8&ja<<(uint(eG)%32))), 0, 2))))
	fN = 1099511628211
	Nd = j(*H(p.Add(a, base.MemoryEA(m, v(u(aX+i(u(b8)>>8)&ja<<(uint(eG)%32))), 0, 2))))
	Ne = j(*H(p.Add(a, base.MemoryEA(m, v(u(aX+i(u(b8)>>16)&ja<<(uint(eG)%32))), 0, 2))))
	Nf = j(*H(p.Add(a, base.MemoryEA(m, v(u(aX+i(u(b8)>>24)<<(uint(eG)%32))), 0, 2))))
	zP = ((((fM^Nc)*fN^Nd)*fN^Ne)*fN ^ Nf) * fN
	jb = dc + 4
	if u(jb) < u(i6) {
		dc = jb
		fM = zP
		goto jf
	}
	eH = jb
	d4 = zP
bb:
	*I(p.Add(a, v(u(c))+20)) = eH
jg:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	GB = *I(p.Add(a, v(u(c))+72))
	GC = *I(p.Add(a, v(u(c))+20))
	GD = *I(p.Add(a, v(u(c))+24))
	GE = *I(p.Add(a, v(u(c))+68))
	sO = m.T0[GE].(func(*base.Module, i, i, i, i) i)(m, GB, c+80, GC, GD)
	a = m.M
	GF = m.ExcPending
	if GF != 0 {
		goto a
	}
	if 0 < sO {
		goto jh
	}
	GG = *I(p.Add(a, v(u(c))+8))
	sP = 1
	sQ = GG + sP
	*I(p.Add(a, v(u(c))+8)) = sQ
	if u(sP) < u(sQ) {
		zQ = d4
		goto cP
	}
	GH = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = GH
	jw = 0
	jx = aX + 512
cS:
	Hd = *I(p.Add(a, v(u(c))+60))
	i7 = Hd
	nG = (d4 ^ base.I64_extend_i32_u(jw)&65535) * 1099511628211
	aX = jx
	goto jd
ji:
	Gg = i(*H(p.Add(a, base.MemoryEA(m, v(u(sj)), 0, 2))))
	x = Gg
	goto R
fK:
	*I(p.Add(a, v(u(c))+60)) = iJ + -1
	*I(p.Add(a, v(u(c))+12)) = eC + r4
	x = r5
	goto R
jj:
	*I(p.Add(a, v(u(c))+60)) = sA + -1
	*I(p.Add(a, v(u(c))+12)) = i4 + 2048
	x = sB
	goto R
fL:
	FN = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = FN + r7
	aU = *I(p.Add(a, v(u(c))+80))
	b6 = *I(p.Add(a, v(u(c))+28))
	FO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 24, 1))))
	if FO != 1 {
		E = aU
		sl = b6
		goto cT
	}
	sa = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 32, 4)))
	sb = i(*S(p.Add(a, base.MemoryEA(m, v(u(sa+aU&4095)), 0, 1))))
	if -1 < sb {
		goto A
	}
	c6 = *I(p.Add(a, v(u(c))+52))
	FP = i(*B(p.Add(a, base.MemoryEA(m, v(u(sa+c6&4095)), 0, 1))))
	if FP&64 == 0 {
		goto A
	}
	sc = *I(p.Add(a, v(u(b6))+28))
	iL = *I(p.Add(a, base.MemoryEA(m, v(u(sc)), 0, 4)))
	iM = *I(p.Add(a, base.MemoryEA(m, v(u(sc)), 4, 4)))
	if iL == iM {
		goto A
	}
	FQ = base.I32_div_s(iM-iL, i(84))
	iN = iL
	iO = FQ
jk:
	iP = i(u(iO) >> 1)
	sd = 84
	se = iN + iP*sd
	iQ = *I(p.Add(a, base.MemoryEA(m, v(u(se)), 0, 4)))
	FR = base.B2i32(u(iQ) < u(aU))
	if u(iQ) < u(aU) {
		goto jl
	}
	b7 = iN
jm:
	if u(iQ) < u(aU) {
		goto jn
	}
	iR = iP
jo:
	if iR != 0 {
		iN = b7
		iO = iR
		goto jk
	}
	if b7 == iM {
		goto A
	}
	FS = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if FS != aU {
		goto A
	}
	iS = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 16, 4)))
	iT = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 20, 4)))
	if iS == iT {
		goto A
	}
	FT = base.I32_div_s(iT-iS, i(84))
	iU = FT
	iV = iS
jp:
	iW = i(u(iU) >> 1)
	sf = 84
	sg = iV + iW*sf
	iX = *I(p.Add(a, base.MemoryEA(m, v(u(sg)), 0, 4)))
	FU = base.B2i32(u(iX) < u(c6))
	if u(iX) < u(c6) {
		goto jq
	}
	bw = iV
jr:
	if u(iX) < u(c6) {
		goto js
	}
	iY = iW
jt:
	if iY != 0 {
		iU = iY
		iV = bw
		goto jp
	}
	if bw == iT {
		goto A
	}
	FV = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if FV != c6 {
		goto A
	}
	sh = *I(p.Add(a, v(u(c))+8))
	FW = *I(p.Add(a, u(b6)))
	if FW != 2 {
		goto ju
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	si = bw + sh<<1 + 34
jv:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = si
	FX = i(*H(p.Add(a, base.MemoryEA(m, v(u(bw+sh<<1)), 28, 2))))
	x = FX
	goto R
cT:
	F1 = *I(p.Add(a, base.MemoryEA(m, v(u(sl)), 20, 4)))
	sm = *I(p.Add(a, base.MemoryEA(m, v(u(F1+i(u(E)>>6)&67108860)), 0, 4)))
	if sm != 0 {
		goto jw
	}
	if u(E+-55216) < 4294956112 {
		goto jx
	}
	sn = E + 21504
	so = sn & 65535
	sp = base.I32_div_u_s(so, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = sp | 4352
	i0 = base.I32_rem_u_s(so, i(28))
	if i0 != 0 {
		goto jy
	}
	sq = 0
jz:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = sq
	F2 = base.I32_div_u_s((sn-sp*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = F2 + 4449
	sr = c + 8
	if i0 != 0 {
		goto jA
	}
	eD = 2
jB:
	F3 = *I(p.Add(a, base.MemoryEA(m, v(u(sr)), 20, 4)))
	F4 = *I(p.Add(a, base.MemoryEA(m, v(u(F3)), 20, 4)))
	i1 = c + 84
	c7 = c + 36
	ss = eD
jC:
	st = *I(p.Add(a, base.MemoryEA(m, v(u(i1)), 0, 4)))
	su = 6
	F5 = *I(p.Add(a, base.MemoryEA(m, v(u(F4+i(u(st)>>(uint(su)%32))&67108860)), 0, 4)))
	i2 = F5 + st&255<<1
	F6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(i2)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c7+-4)), 0, 2))) = h(F6)
	F7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(i2)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c7+-2)), 0, 2))) = h(F7)
	F8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(i2)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 2))) = h(F8)
	sv = ss + -1
	if sv != 0 {
		i1 = i1 + 4
		c7 = c7 + su
		ss = sv
		goto jC
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(sr)), 42, 2))) = h(eD)
	sx = eD + -1
jD:
	*I(p.Add(a, v(u(c))+60)) = sx
	*I(p.Add(a, v(u(c))+16)) = 3
	Gd = *I(p.Add(a, v(u(c))+8))
	sy = Gd << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + sy
	Ge = i(*H(p.Add(a, base.MemoryEA(m, v(u(r3+sy)), 0, 2))))
	x = Ge
	goto R
A:
	if sb&1 == 0 {
		iZ = aU
		sk = b6
		goto jE
	}
	sj = Fn65415(m, c+8, aU, c+84)
	a = m.M
	FY = m.ExcPending
	if FY != 0 {
		goto a
	}
	if sj != 0 {
		goto ji
	}
	FZ = *I(p.Add(a, v(u(c))+28))
	F0 = *I(p.Add(a, v(u(c))+80))
	iZ = F0
	sk = FZ
jE:
	*I(p.Add(a, v(u(c))+52)) = iZ
	E = iZ
	sl = sk
	goto cT
jl:
	b7 = se + sd
	goto jm
jn:
	iR = iO + (iP ^ -1)
	goto jo
jq:
	bw = sg + sf
	goto jr
js:
	iY = iU + (iW ^ -1)
	goto jt
ju:
	si = bw + 30
	goto jv
jw:
	*I(p.Add(a, v(u(c))+16)) = 768
	sz = sm + E<<1&510
	sA = i(*H(p.Add(a, base.MemoryEA(m, v(u(sz)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = sA
	Gf = *I(p.Add(a, v(u(c))+8))
	i4 = sz + Gf<<9
	*I(p.Add(a, v(u(c))+12)) = i4 + 512
	sB = i(*H(p.Add(a, base.MemoryEA(m, v(u(i4)), 512, 2))))
	if sB == 0 {
		goto ce
	}
	goto jj
jx:
	if 6911 < u(E+-94208) {
		goto jF
	}
	F9 = E + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(F9)
	c8 = 64256
bc:
	Gb = *I(p.Add(a, v(u(c))+56))
	Gc = *I(p.Add(a, base.MemoryEA(m, v(u(Gb)), 32, 4)))
	if Gc != 15995908 {
		sw = c8
		goto jG
	}
	eE = c8 & 65535
	switch eE + -64384 {
	case 0:
		goto jH
	case 1, 2, 3:
		goto jI
	case 4:
		goto jJ
	case 5:
		goto jK
	default:
	}
	switch eE + -64320 {
	case 0:
		goto jL
	case 1:
		goto jM
	default:
	}
	if eE == 64256 {
		bx = 63009
		goto aa
	}
jI:
	bx = eE + -1438
aa:
	sw = bx & 65535
jG:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(sw)
	sx = 1
	goto jD
jy:
	sq = i0 + 4519
	goto jz
jA:
	eD = 3
	goto jB
jF:
	Ga = E | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Ga)
	i3 = i(u(E) >> 15)
	if u(E+-178208) < 5762 {
		goto aF
	}
	if u(E+-177984) < 222 {
		goto aF
	}
	if u(E+-173824) < 4149 {
		goto aF
	}
	if u(E+-13312) < 6582 {
		goto aF
	}
	if 42710 < u(E+-131072) {
		goto jN
	}
aF:
	c8 = i3 | 64384
	goto bc
jN:
	if u(E+-19968) < 20950 {
		goto jO
	}
	if 27 < u(E+-64014) {
		goto jP
	}
jO:
	c8 = i3 | 64320
	goto bc
jP:
	c8 = i3 + 64448
	goto bc
jK:
	bx = 48579
	goto aa
jJ:
	bx = 48578
	goto aa
jH:
	bx = 48577
	goto aa
jM:
	bx = 48576
	goto aa
jL:
	bx = 48575
	goto aa
cj:
	by = ad | 768
	goto S
cf:
	if 0 <= x {
		by = x
		goto S
	}
	zQ = nF
	goto cP
jQ:
	aW = x
	goto L
ch:
	sJ = sE + -1
	if sJ != 0 {
		c9 = c9 + 8
		sE = sJ
		goto fM
	}
	goto jQ
ci:
	aW = x - sF + sG
	goto L
jb:
	i6 = aF + -3
	goto jc
jR:
	fL = zO
	goto cQ
je:
	sM = db + -1
	*I(p.Add(a, v(u(c))+60)) = sM
	sN = da + sK
	*I(p.Add(a, v(u(c))+12)) = sN
	zO = (nH ^ zN) * 1099511628211
	if base.B2i32(db == 1) == 0 {
		da = sN
		db = sM
		nH = zO
		goto cR
	}
	goto jR
bd:
	if eK&65535 != 0 {
		goto jS
	}
	tj = 512
jT:
	jw = eK
	jx = aX + tj
	goto cS
jU:
	Hc = i(*H(p.Add(a, base.MemoryEA(m, v(u(s0)), 0, 2))))
	eK = Hc
	goto bd
jV:
	*I(p.Add(a, v(u(c))+60)) = th + -1
	*I(p.Add(a, v(u(c))+12)) = jv + 2048
	jw = ti
	jx = aX
	goto cS
jh:
	GI = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = GI + sO
	aY = *I(p.Add(a, v(u(c))+80))
	b9 = *I(p.Add(a, v(u(c))+28))
	GJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 24, 1))))
	if GJ != 1 {
		F = aY
		s2 = b9
		goto cU
	}
	sR = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 32, 4)))
	sS = i(*S(p.Add(a, base.MemoryEA(m, v(u(sR+aY&4095)), 0, 1))))
	if -1 < sS {
		goto B
	}
	dd = *I(p.Add(a, v(u(c))+52))
	GK = i(*B(p.Add(a, base.MemoryEA(m, v(u(sR+dd&4095)), 0, 1))))
	if GK&64 == 0 {
		goto B
	}
	sT = *I(p.Add(a, v(u(b9))+28))
	jc = *I(p.Add(a, base.MemoryEA(m, v(u(sT)), 0, 4)))
	jd = *I(p.Add(a, base.MemoryEA(m, v(u(sT)), 4, 4)))
	if jc == jd {
		goto B
	}
	GL = base.I32_div_s(jd-jc, i(84))
	je = jc
	jf = GL
jW:
	jg = i(u(jf) >> 1)
	sU = 84
	sV = je + jg*sU
	jh = *I(p.Add(a, base.MemoryEA(m, v(u(sV)), 0, 4)))
	GM = base.B2i32(u(jh) < u(aY))
	if u(jh) < u(aY) {
		goto jX
	}
	ca = je
jY:
	if u(jh) < u(aY) {
		goto jZ
	}
	ji = jg
j0:
	if ji != 0 {
		je = ca
		jf = ji
		goto jW
	}
	if ca == jd {
		goto B
	}
	GN = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	if GN != aY {
		goto B
	}
	jj = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 16, 4)))
	jk = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 20, 4)))
	if jj == jk {
		goto B
	}
	GO = base.I32_div_s(jk-jj, i(84))
	jl = GO
	jm = jj
j1:
	jn = i(u(jl) >> 1)
	sW = 84
	sX = jm + jn*sW
	jo = *I(p.Add(a, base.MemoryEA(m, v(u(sX)), 0, 4)))
	GP = base.B2i32(u(jo) < u(dd))
	if u(jo) < u(dd) {
		goto j2
	}
	bz = jm
j3:
	if u(jo) < u(dd) {
		goto j4
	}
	jp = jn
j5:
	if jp != 0 {
		jl = jp
		jm = bz
		goto j1
	}
	if bz == jk {
		goto B
	}
	GQ = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	if GQ != dd {
		goto B
	}
	sY = *I(p.Add(a, v(u(c))+8))
	GR = *I(p.Add(a, u(b9)))
	if GR != 2 {
		goto j6
	}
	*I(p.Add(a, v(u(c))+60)) = 7
	sZ = bz + sY<<1 + 34
j7:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = sZ
	GS = i(*H(p.Add(a, base.MemoryEA(m, v(u(bz+sY<<1)), 28, 2))))
	eK = GS
	goto bd
cU:
	GW = *I(p.Add(a, base.MemoryEA(m, v(u(s2)), 20, 4)))
	s3 = *I(p.Add(a, base.MemoryEA(m, v(u(GW+i(u(F)>>6)&67108860)), 0, 4)))
	if s3 != 0 {
		goto j8
	}
	if u(F+-55216) < 4294956112 {
		goto j9
	}
	s4 = F + 21504
	s5 = s4 & 65535
	s6 = base.I32_div_u_s(s5, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = s6 | 4352
	jr = base.I32_rem_u_s(s5, i(28))
	if jr != 0 {
		goto ka
	}
	s7 = 0
kb:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = s7
	GX = base.I32_div_u_s((s4-s6*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = GX + 4449
	s8 = c + 8
	if jr != 0 {
		goto kc
	}
	eI = 2
kd:
	GY = *I(p.Add(a, base.MemoryEA(m, v(u(s8)), 20, 4)))
	GZ = *I(p.Add(a, base.MemoryEA(m, v(u(GY)), 20, 4)))
	js = c + 84
	de = c + 36
	s9 = eI
ke:
	ta = *I(p.Add(a, base.MemoryEA(m, v(u(js)), 0, 4)))
	tb = 6
	G1 = *I(p.Add(a, base.MemoryEA(m, v(u(GZ+i(u(ta)>>(uint(tb)%32))&67108860)), 0, 4)))
	jt = G1 + ta&255<<1
	G2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(jt)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(de+-4)), 0, 2))) = h(G2)
	G3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(jt)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(de+-2)), 0, 2))) = h(G3)
	G4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(jt)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 2))) = h(G4)
	tc = s9 + -1
	if tc != 0 {
		js = js + 4
		de = de + tb
		s9 = tc
		goto ke
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(s8)), 42, 2))) = h(eI)
	te = eI + -1
kf:
	*I(p.Add(a, v(u(c))+60)) = te
	*I(p.Add(a, v(u(c))+16)) = 3
	G9 = *I(p.Add(a, v(u(c))+8))
	tf = G9 << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + tf
	Ha = i(*H(p.Add(a, base.MemoryEA(m, v(u(r3+tf)), 0, 2))))
	eK = Ha
	goto bd
B:
	if sS&1 == 0 {
		jq = aY
		s1 = b9
		goto kg
	}
	s0 = Fn65415(m, c+8, aY, c+84)
	a = m.M
	GT = m.ExcPending
	if GT != 0 {
		goto a
	}
	if s0 != 0 {
		goto jU
	}
	GU = *I(p.Add(a, v(u(c))+28))
	GV = *I(p.Add(a, v(u(c))+80))
	jq = GV
	s1 = GU
kg:
	*I(p.Add(a, v(u(c))+52)) = jq
	F = jq
	s2 = s1
	goto cU
jX:
	ca = sV + sU
	goto jY
jZ:
	ji = jf + (jg ^ -1)
	goto j0
j2:
	bz = sX + sW
	goto j3
j4:
	jp = jl + (jn ^ -1)
	goto j5
j6:
	sZ = bz + 30
	goto j7
j8:
	*I(p.Add(a, v(u(c))+16)) = 768
	tg = s3 + F<<1&510
	th = i(*H(p.Add(a, base.MemoryEA(m, v(u(tg)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = th
	Hb = *I(p.Add(a, v(u(c))+8))
	jv = tg + Hb<<9
	*I(p.Add(a, v(u(c))+12)) = jv + 512
	ti = i(*H(p.Add(a, base.MemoryEA(m, v(u(jv)), 512, 2))))
	if ti == 0 {
		goto jg
	}
	goto jV
j9:
	if 6911 < u(F+-94208) {
		goto kh
	}
	G5 = F + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(G5)
	df = 64256
be:
	G7 = *I(p.Add(a, v(u(c))+56))
	G8 = *I(p.Add(a, base.MemoryEA(m, v(u(G7)), 32, 4)))
	if G8 != 15995908 {
		td = df
		goto ki
	}
	eJ = df & 65535
	switch eJ + -64384 {
	case 0:
		goto kj
	case 1, 2, 3:
		goto kk
	case 4:
		goto kl
	case 5:
		goto km
	default:
	}
	switch eJ + -64320 {
	case 0:
		goto kn
	case 1:
		goto ko
	default:
	}
	if eJ == 64256 {
		bA = 63009
		goto ab
	}
kk:
	bA = eJ + -1438
ab:
	td = bA & 65535
ki:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(td)
	te = 1
	goto kf
ka:
	s7 = jr + 4519
	goto kb
kc:
	eI = 3
	goto kd
kh:
	G6 = F | 32768
	*H(p.Add(a, v(u(c))+38)) = h(G6)
	ju = i(u(F) >> 15)
	if u(F+-178208) < 5762 {
		goto aG
	}
	if u(F+-177984) < 222 {
		goto aG
	}
	if u(F+-173824) < 4149 {
		goto aG
	}
	if u(F+-13312) < 6582 {
		goto aG
	}
	if 42710 < u(F+-131072) {
		goto kp
	}
aG:
	df = ju | 64384
	goto be
kp:
	if u(F+-19968) < 20950 {
		goto kq
	}
	if 27 < u(F+-64014) {
		goto kr
	}
kq:
	df = ju | 64320
	goto be
kr:
	df = ju + 64448
	goto be
km:
	bA = 48579
	goto ab
kl:
	bA = 48578
	goto ab
kj:
	bA = 48577
	goto ab
ko:
	bA = 48576
	goto ab
kn:
	bA = 48575
	goto ab
jS:
	tj = 0
	goto jT
fm:
	jy = aF + -3
	goto fn
ks:
	fO = zS
	goto b9
fp:
	tm = dh + -1
	*I(p.Add(a, v(u(c))+60)) = tm
	tn = dg + tk
	*I(p.Add(a, v(u(c))+12)) = tn
	zS = (nJ ^ zR) * 1099511628211
	if base.B2i32(dh == 1) == 0 {
		dg = tn
		dh = tm
		nJ = zS
		goto ca
	}
	goto ks
kt:
	HQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(ty)), 0, 2))))
	eP = HQ
	goto cc
ku:
	tR = tP + -1
	*I(p.Add(a, v(u(c))+60)) = tR
	*I(p.Add(a, v(u(c))+12)) = jX + 2048
	tT = tQ
	tU = tR
	tV = bB
	goto fG
cb:
	HB = *I(p.Add(a, base.MemoryEA(m, v(u(tA)), 20, 4)))
	tB = *I(p.Add(a, base.MemoryEA(m, v(u(HB+i(u(G)>>6)&67108860)), 0, 4)))
	if tB != 0 {
		goto kv
	}
	if u(G+-55216) < 4294956112 {
		goto kw
	}
	tC = G + 21504
	tD = tC & 65535
	tE = base.I32_div_u_s(tD, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = tE | 4352
	jT = base.I32_rem_u_s(tD, i(28))
	if jT != 0 {
		goto kx
	}
	tF = 0
ky:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = tF
	HC = base.I32_div_u_s((tC-tE*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = HC + 4449
	tG = c + 8
	if jT != 0 {
		goto kz
	}
	eN = 2
kA:
	HD = *I(p.Add(a, base.MemoryEA(m, v(u(tG)), 20, 4)))
	HE = *I(p.Add(a, base.MemoryEA(m, v(u(HD)), 20, 4)))
	jU = c + 84
	dk = c + 36
	tH = eN
kB:
	tI = *I(p.Add(a, base.MemoryEA(m, v(u(jU)), 0, 4)))
	tJ = 6
	HF = *I(p.Add(a, base.MemoryEA(m, v(u(HE+i(u(tI)>>(uint(tJ)%32))&67108860)), 0, 4)))
	jV = HF + tI&255<<1
	HG = i(*H(p.Add(a, base.MemoryEA(m, v(u(jV)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dk+-4)), 0, 2))) = h(HG)
	HH = i(*H(p.Add(a, base.MemoryEA(m, v(u(jV)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dk+-2)), 0, 2))) = h(HH)
	HI = i(*H(p.Add(a, base.MemoryEA(m, v(u(jV)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 2))) = h(HI)
	tK = tH + -1
	if tK != 0 {
		jU = jU + 4
		dk = dk + tJ
		tH = tK
		goto kB
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(tG)), 42, 2))) = h(eN)
	tM = eN + -1
kC:
	*I(p.Add(a, v(u(c))+60)) = tM
	*I(p.Add(a, v(u(c))+16)) = 3
	HN = *I(p.Add(a, v(u(c))+8))
	tN = HN << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + tN
	HO = i(*H(p.Add(a, base.MemoryEA(m, v(u(oR+tN)), 0, 2))))
	eP = HO
	goto cc
t:
	if tq&1 == 0 {
		jS = aZ
		tz = cc
		goto kD
	}
	ty = Fn65415(m, c+8, aZ, c+84)
	a = m.M
	Hy = m.ExcPending
	if Hy != 0 {
		goto a
	}
	if ty != 0 {
		goto kt
	}
	Hz = *I(p.Add(a, v(u(c))+28))
	HA = *I(p.Add(a, v(u(c))+80))
	jS = HA
	tz = Hz
kD:
	*I(p.Add(a, v(u(c))+52)) = jS
	G = jS
	tA = tz
	goto cb
ft:
	cd = tt + ts
	goto fu
fv:
	jK = jH + (jI ^ -1)
	goto fw
fy:
	bC = tv + tu
	goto fz
fA:
	jR = jN + (jP ^ -1)
	goto fB
fC:
	tx = bC + 30
	goto fD
kv:
	*I(p.Add(a, v(u(c))+16)) = 768
	tO = tB + G<<1&510
	tP = i(*H(p.Add(a, base.MemoryEA(m, v(u(tO)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = tP
	HP = *I(p.Add(a, v(u(c))+8))
	jX = tO + HP<<9
	*I(p.Add(a, v(u(c))+12)) = jX + 512
	tQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(jX)), 512, 2))))
	if tQ == 0 {
		goto fr
	}
	goto ku
kw:
	if 6911 < u(G+-94208) {
		goto kE
	}
	HJ = G + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(HJ)
	dl = 64256
bf:
	HL = *I(p.Add(a, v(u(c))+56))
	HM = *I(p.Add(a, base.MemoryEA(m, v(u(HL)), 32, 4)))
	if HM != 15995908 {
		tL = dl
		goto kF
	}
	eO = dl & 65535
	switch eO + -64384 {
	case 0:
		goto kG
	case 1, 2, 3:
		goto kH
	case 4:
		goto kI
	case 5:
		goto kJ
	default:
	}
	switch eO + -64320 {
	case 0:
		goto kK
	case 1:
		goto kL
	default:
	}
	if eO == 64256 {
		bD = 63009
		goto ac
	}
kH:
	bD = eO + -1438
ac:
	tL = bD & 65535
kF:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(tL)
	tM = 1
	goto kC
kx:
	tF = jT + 4519
	goto ky
kz:
	eN = 3
	goto kA
kE:
	HK = G | 32768
	*H(p.Add(a, v(u(c))+38)) = h(HK)
	jW = i(u(G) >> 15)
	if u(G+-178208) < 5762 {
		goto aH
	}
	if u(G+-177984) < 222 {
		goto aH
	}
	if u(G+-173824) < 4149 {
		goto aH
	}
	if u(G+-13312) < 6582 {
		goto aH
	}
	if 42710 < u(G+-131072) {
		goto kM
	}
aH:
	dl = jW | 64384
	goto bf
kM:
	if u(G+-19968) < 20950 {
		goto kN
	}
	if 27 < u(G+-64014) {
		goto kO
	}
kN:
	dl = jW | 64320
	goto bf
kO:
	dl = jW + 64448
	goto bf
kJ:
	bD = 48579
	goto ac
kI:
	bD = 48578
	goto ac
kG:
	bD = 48577
	goto ac
kL:
	bD = 48576
	goto ac
kK:
	bD = 48575
	goto ac
fE:
	tS = 0
	goto fF
aI:
	*J(p.Add(a, u(l3))) = fW
	goto m
ef:
	if 3 < l2 {
		goto kP
	}
	ks = l1
kQ:
	IQ = *I(p.Add(a, base.MemoryEA(m, v(u(tW)), 20, 4)))
	IR = *I(p.Add(a, base.MemoryEA(m, v(u(IQ)), 0, 4)))
	uK = 0
	kt = uK
	am = IR + 512
	nL = zV
	uL = uK
kR:
	if kt == 0 {
		nN = nL
		kv = uL
		goto kS
	}
	IS = *I(p.Add(a, v(u(c))+16))
	uM = IS << 1
	IT = *I(p.Add(a, v(u(c))+12))
	dq = IT
	dr = kt
	nM = nL
cV:
	zW = j(*H(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 2))))
	if zW != 0 {
		goto kT
	}
	uN = dq + uM
	ku = dr + -1
	if ku != 0 {
		dq = uN
		dr = ku
		goto cV
	}
	*I(p.Add(a, v(u(c))+60)) = ku
	*I(p.Add(a, v(u(c))+12)) = uN
	zY = nM
kU:
	nN = zY
	kv = 0
kS:
	kw = *I(p.Add(a, v(u(c))+20))
	if u(ks) <= u(kw) {
		cg = kw
		cD = nN
		goto bg
	}
	ds = kw
	fS = nN
kV:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 4)))
	if (cf+16843009)&-2139062144 != 0 {
		cg = ds
		cD = fS
		goto bg
	}
	if (cf+-538976288)&-2139062144 != 0 {
		cg = ds
		cD = fS
		goto bg
	}
	kx = 255
	eX = 1
	Nl = j(*H(p.Add(a, base.MemoryEA(m, v(u(am+cf&kx<<(uint(eX)%32))), 0, 2))))
	fT = 1099511628211
	Nm = j(*H(p.Add(a, base.MemoryEA(m, v(u(am+i(u(cf)>>8)&kx<<(uint(eX)%32))), 0, 2))))
	Nn = j(*H(p.Add(a, base.MemoryEA(m, v(u(am+i(u(cf)>>16)&kx<<(uint(eX)%32))), 0, 2))))
	No = j(*H(p.Add(a, base.MemoryEA(m, v(u(am+i(u(cf)>>24)<<(uint(eX)%32))), 0, 2))))
	zZ = ((((fS^Nl)*fT^Nm)*fT^Nn)*fT ^ No) * fT
	ky = ds + 4
	if u(ky) < u(ks) {
		ds = ky
		fS = zZ
		goto kV
	}
	cg = ky
	cD = zZ
bg:
	*I(p.Add(a, v(u(c))+20)) = cg
	uQ = *I(p.Add(a, v(u(c))+24))
	if u(uQ) <= u(cg) {
		P = 0
		Q = kv
		goto d
	}
	ar = cg
	af = 0
	eY = uQ
	O = kv
kW:
	dt = i(*S(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	eZ = dt & 255
	if -1 < dt {
		e = eZ
		du = 1
		goto aJ
	}
	if 4294967263 < u(dt) {
		goto kX
	}
	if u(dt) < 4294967234 {
		P = af
		Q = O
		goto d
	}
	if u(eY) < u(ar+2) {
		P = af
		Q = O
		goto d
	}
	uR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 1, 1))))
	if uR&192 != 128 {
		P = af
		Q = O
		goto d
	}
	e = uR&63 | eZ<<6&1984
	du = 2
aJ:
	*I(p.Add(a, v(u(c))+20)) = ar + du
	e1 = *I(p.Add(a, v(u(c))+28))
	IU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e1)), 24, 1))))
	if IU != 1 {
		goto cW
	}
	uX = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 32, 4)))
	uY = i(*S(p.Add(a, base.MemoryEA(m, v(u(uX+e&4095)), 0, 1))))
	if -1 < uY {
		goto C
	}
	a4 = *I(p.Add(a, v(u(c))+52))
	IV = i(*B(p.Add(a, base.MemoryEA(m, v(u(uX+a4&4095)), 0, 1))))
	if IV&64 == 0 {
		goto C
	}
	uZ = *I(p.Add(a, v(u(e1))+28))
	kB = *I(p.Add(a, base.MemoryEA(m, v(u(uZ)), 0, 4)))
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(uZ)), 4, 4)))
	if kB == kC {
		goto C
	}
	IW = base.I32_div_s(kC-kB, i(84))
	kD = kB
	kE = IW
kY:
	kF = i(u(kE) >> 1)
	u0 = 84
	u1 = kD + kF*u0
	kG = *I(p.Add(a, base.MemoryEA(m, v(u(u1)), 0, 4)))
	IX = base.B2i32(u(kG) < u(e))
	if u(kG) < u(e) {
		goto kZ
	}
	ch = kD
k0:
	if u(kG) < u(e) {
		goto k1
	}
	kH = kF
k2:
	if kH != 0 {
		kD = ch
		kE = kH
		goto kY
	}
	if ch == kC {
		goto C
	}
	IY = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	if IY != e {
		goto C
	}
	kI = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 16, 4)))
	kJ = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 20, 4)))
	if kI == kJ {
		goto C
	}
	IZ = base.I32_div_s(kJ-kI, i(84))
	kK = IZ
	kL = kI
k3:
	kM = i(u(kK) >> 1)
	u2 = 84
	u3 = kL + kM*u2
	kN = *I(p.Add(a, base.MemoryEA(m, v(u(u3)), 0, 4)))
	I0 = base.B2i32(u(kN) < u(a4))
	if u(kN) < u(a4) {
		goto k4
	}
	bG = kL
k5:
	if u(kN) < u(a4) {
		goto k6
	}
	kO = kM
k7:
	if kO != 0 {
		kK = kO
		kL = bG
		goto k3
	}
	if bG == kJ {
		goto C
	}
	I1 = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	if I1 != a4 {
		goto C
	}
	kP = *I(p.Add(a, v(u(c))+8))
	I2 = *I(p.Add(a, u(e1)))
	if I2 != 2 {
		goto k8
	}
	u4 = 7
	*I(p.Add(a, v(u(c))+60)) = u4
	u5 = bG + kP<<1 + 34
	kQ = u4
k9:
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = u5
	I3 = *I(p.Add(a, v(u(c))+56))
	I4 = *I(p.Add(a, base.MemoryEA(m, v(u(I3)), 32, 4)))
	if I4 != 15995884 {
		kY = kQ
		goto bh
	}
	if kP != 3 {
		kY = kQ
		goto bh
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	z0 = 8
	if u(a4+-12449) < 90 {
		nO = z0
		goto cX
	}
	if u(a4+-65382) < 56 {
		nO = z0
		goto cX
	}
	if 85 < u(a4+-12353) {
		kY = 0
		goto bh
	}
	nO = 2
cX:
	u6 = 0
	*I(p.Add(a, v(u(c))+52)) = u6
	e5 = u6
	fU = nO
bi:
	e6 = 0
	e7 = am
	e8 = e5
	fV = fU
bj:
	kt = e6
	am = e7
	nL = (fV ^ cD) * 1099511628211
	uL = e8
	goto kR
i:
	IK = *I(p.Add(a, v(u(c))+8))
	kr = IK + 1
	*I(p.Add(a, v(u(c))+8)) = kr
	if 3 < u(kr) {
		fW = fR
		goto aI
	}
	if kr != 3 {
		goto cY
	}
	IL = *I(p.Add(a, v(u(c))+56))
	IM = *I(p.Add(a, base.MemoryEA(m, v(u(IL)), 32, 4)))
	if IM != 15995884 {
		goto cY
	}
	IN = i(*B(p.Add(a, v(u(c))+70)))
	if IN&1 == 0 {
		fW = fR
		goto aI
	}
cY:
	IO = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = IO
	aq = 0
	goto r
ei:
	*I(p.Add(a, v(u(c))+60)) = j0 + -1
	*I(p.Add(a, v(u(c))+12)) = eQ + tY
	n = tZ
	goto j
la:
	*I(p.Add(a, v(u(c))+60)) = uA
	Iu = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = kp + Iu<<1
	n = uB
	goto j
ej:
	if 4294967279 < u(dm) {
		goto lb
	}
	if u(eR) < u(ap+3) {
		goto i
	}
	j2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 1, 2))))
	if j2&49344 != 32896 {
		goto i
	}
	t2 = eS << 12 & 61440
	j3 = t2 | j2<<6&4032
	if u(j3) < 2048 {
		goto i
	}
	t3 = j3 | i(u(j2)>>8)&63
	t4 = 3
	if u(j3) < 55296 {
		d = t3
		dn = t4
		goto au
	}
	if 57344 <= u(t2) {
		d = t3
		dn = t4
		goto au
	}
	goto i
lb:
	if u(eR) < u(ap+4) {
		goto i
	}
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if eT&-1061109512 != -2139062032 {
		goto i
	}
	t5 = 4
	t6 = eT<<(uint(t5)%32)&258048 | eS<<18&1835008
	if u(t6+-1114112) <= 4293918719 {
		goto i
	}
	d = i(u(eT)>>10)&4032 | i(u(eT)>>24)&63 | t6
	dn = t5
	goto au
bO:
	Ic = *I(p.Add(a, v(u(c))+56))
	uh = *I(p.Add(a, base.MemoryEA(m, v(u(Ic)), 32, 4)))
	if uh != 15995884 {
		goto aK
	}
	Id = *I(p.Add(a, v(u(c))+8))
	switch Id {
	case 0:
		goto lc
	default:
	case 3:
		goto ld
	}
aK:
	Ig = *I(p.Add(a, v(u(c))+28))
	Ih = *I(p.Add(a, base.MemoryEA(m, v(u(Ig)), 20, 4)))
	ui = *I(p.Add(a, base.MemoryEA(m, v(u(Ih+i(u(d)>>6)&32764)), 0, 4)))
	if ui != 0 {
		goto le
	}
	if u(d+-55216) < 4294956112 {
		goto lf
	}
	uj = d + 21504
	uk = uj & 65535
	kk = base.I32_rem_u_s(uk, i(28))
	if kk != 0 {
		goto lg
	}
	ul = 0
lh:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = ul
	um = 588
	un = base.I32_div_u_s(uk, um)
	*I(p.Add(a, v(u(c))+84)) = un | 4352
	Ii = base.I32_div_u_s((uj-un*um)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Ii + 4449
	uo = c + 8
	if kk != 0 {
		goto li
	}
	eV = 2
lj:
	Ij = *I(p.Add(a, base.MemoryEA(m, v(u(uo)), 20, 4)))
	Ik = *I(p.Add(a, base.MemoryEA(m, v(u(Ij)), 20, 4)))
	kl = c + 84
	do = c + 36
	up = eV
lk:
	uq = *I(p.Add(a, base.MemoryEA(m, v(u(kl)), 0, 4)))
	ur = 6
	Il = *I(p.Add(a, base.MemoryEA(m, v(u(Ik+i(u(uq)>>(uint(ur)%32))&67108860)), 0, 4)))
	km = Il + uq&255<<1
	Im = i(*H(p.Add(a, base.MemoryEA(m, v(u(km)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(do+-4)), 0, 2))) = h(Im)
	In = i(*H(p.Add(a, base.MemoryEA(m, v(u(km)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(do+-2)), 0, 2))) = h(In)
	Io = i(*H(p.Add(a, base.MemoryEA(m, v(u(km)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 2))) = h(Io)
	us = up + -1
	if us != 0 {
		kl = kl + 4
		do = do + ur
		up = us
		goto lk
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(uo)), 42, 2))) = h(eV)
	uv = eV + -1
ll:
	*I(p.Add(a, v(u(c))+60)) = uv
	*I(p.Add(a, v(u(c))+16)) = 3
	Ir = *I(p.Add(a, v(u(c))+8))
	uw = Ir << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + uw
	Is = i(*H(p.Add(a, base.MemoryEA(m, v(u(tX+uw)), 0, 2))))
	n = Is
	goto j
q:
	if t8&1 == 0 {
		goto cZ
	}
	ug = Fn65415(m, c+8, d, c+84)
	a = m.M
	Ia = m.ExcPending
	if Ia != 0 {
		goto a
	}
	if ug == 0 {
		goto cZ
	}
	Ib = i(*H(p.Add(a, base.MemoryEA(m, v(u(ug)), 0, 2))))
	n = Ib
	goto j
el:
	ce = ub + ua
	goto em
en:
	ka = j7 + (j8 ^ -1)
	goto eo
eq:
	bE = ud + uc
	goto er
es:
	kh = kd + (kf ^ -1)
	goto et
eu:
	ue = bE + 30
	goto ev
aW:
	*I(p.Add(a, v(u(c))+52)) = 0
	H9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bE+ki<<1+28)), 0, 2))))
	n = H9
	goto j
cZ:
	*I(p.Add(a, v(u(c))+52)) = d
	goto bO
c0:
	uB = i(*H(p.Add(a, base.MemoryEA(m, v(u(kp)), 0, 2))))
	if uB == 0 {
		goto bN
	}
	goto la
le:
	*I(p.Add(a, v(u(c))+16)) = 768
	ux = ui + d&255<<1
	uy = i(*H(p.Add(a, base.MemoryEA(m, v(u(ux)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = uy
	It = *I(p.Add(a, v(u(c))+8))
	uz = ux + It<<9 + 512
	*I(p.Add(a, v(u(c))+12)) = uz
	kp = uz
	uA = uy + -1
	goto c0
lf:
	if 6911 < u(d+-94208) {
		goto lm
	}
	Ip = d + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Ip)
	a1 = 64256
bk:
	if uh != 15995908 {
		uu = a1
		goto ln
	}
	switch a1 + -64384 {
	case 0:
		goto lo
	case 1, 2, 3:
		goto lp
	case 4:
		goto lq
	case 5:
		goto lr
	default:
	}
	switch a1 + -64320 {
	case 0:
		goto ls
	case 1:
		goto lt
	default:
	}
	if a1 == 64256 {
		bF = 63009
		goto ad
	}
lp:
	bF = a1 + -1438
ad:
	uu = bF & 65535
ln:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(uu)
	uv = 1
	goto ll
ld:
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = 14050636
	kn = 8
	if u(d+-12449) < 90 {
		n = kn
		goto j
	}
	if u(d+-65382) < 56 {
		n = kn
		goto j
	}
	if u(d+-12540) < 3 {
		n = kn
		goto j
	}
	ut = 2
	if u(d+-12353) < 86 {
		n = ut
		goto j
	}
	if u(d+-12445) < 2 {
		n = ut
		goto j
	}
	kp = 14050636
	uA = -1
	goto c0
lc:
	Ie = i(*B(p.Add(a, v(u(c))+70)))
	if Ie != 0 {
		goto aK
	}
	if u(d+-12449) < 90 {
		goto an
	}
	if u(d+-65382) < 56 {
		goto an
	}
	if u(d+-12541) < 2 {
		goto an
	}
	if u(d+-12353) < 86 {
		goto an
	}
	if d == 12540 {
		goto an
	}
	if 1 < u(d+-12445) {
		goto aK
	}
an:
	If = 1
	*B(p.Add(a, v(u(c))+70)) = b(If)
	goto aK
lg:
	ul = kk + 4519
	goto lh
li:
	eV = 3
	goto lj
lm:
	Iq = d | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Iq)
	ko = i(u(d) >> 15)
	if u(d+-178208) < 5762 {
		goto aL
	}
	if u(d+-177984) < 222 {
		goto aL
	}
	if u(d+-173824) < 4149 {
		goto aL
	}
	if u(d+-13312) < 6582 {
		goto aL
	}
	if 42710 < u(d+-131072) {
		goto lu
	}
aL:
	a1 = ko | 64384
	goto bk
lu:
	if u(d+-19968) < 20950 {
		goto lv
	}
	if 27 < u(d+-64014) {
		goto lw
	}
lv:
	a1 = ko | 64320
	goto bk
lw:
	a1 = ko | 64448
	goto bk
lr:
	bF = 48579
	goto ad
lq:
	bF = 48578
	goto ad
lo:
	bF = 48577
	goto ad
lt:
	bF = 48576
	goto ad
ls:
	bF = 48575
	goto ad
lx:
	a3 = n
	goto H
bR:
	uJ = uE + -1
	if uJ != 0 {
		dp = dp + 8
		uE = uJ
		goto ew
	}
	goto lx
bS:
	a3 = n - uF + uG
	goto H
bT:
	aq = ae | 768
	goto r
kP:
	ks = aA + -3
	goto kQ
ly:
	zY = zX
	goto kU
kT:
	uO = dr + -1
	*I(p.Add(a, v(u(c))+60)) = uO
	uP = dq + uM
	*I(p.Add(a, v(u(c))+12)) = uP
	zX = (nM ^ zW) * 1099511628211
	if base.B2i32(dr == 1) == 0 {
		dq = uP
		dr = uO
		nM = zX
		goto cV
	}
	goto ly
c1:
	e6 = vk
	e7 = am
	e8 = 0
	fV = 2
	goto bj
c2:
	e6 = k0
	e7 = vu
	e8 = k0
	fV = z2
	goto bj
bl:
	if e4&65535 != 0 {
		goto lz
	}
	vt = 512
lA:
	vu = am + vt
	k0 = kZ
	z2 = base.I64_extend_i32_u(e4) & 65535
	goto c2
bh:
	*I(p.Add(a, v(u(c))+52)) = 0
	Jw = i(*H(p.Add(a, base.MemoryEA(m, v(u(bG+kP<<1+28)), 0, 2))))
	e4 = Jw
	kZ = kY
	goto bl
lB:
	vs = ci + -1
	*I(p.Add(a, v(u(c))+60)) = vs
	Jv = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = kW + Jv<<1
	vu = am
	k0 = vs
	z2 = z1
	goto c2
d:
	Jq = *I(p.Add(a, v(u(c))+8))
	kX = Jq + 1
	*I(p.Add(a, v(u(c))+8)) = kX
	if 3 < u(kX) {
		fW = cD
		goto aI
	}
	if kX != 3 {
		goto c3
	}
	Jr = *I(p.Add(a, v(u(c))+56))
	Js = *I(p.Add(a, base.MemoryEA(m, v(u(Jr)), 32, 4)))
	if Js != 15995884 {
		goto c3
	}
	Jt = i(*B(p.Add(a, v(u(c))+70)))
	if Jt&1 == 0 {
		fW = cD
		goto aI
	}
c3:
	Ju = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = Ju
	e6 = P
	e7 = am + 512
	e8 = Q
	fV = 0
	goto bj
lC:
	P = ci
	Q = ci
	goto d
kX:
	if 4294967279 < u(dt) {
		goto lD
	}
	if u(eY) < u(ar+3) {
		P = af
		Q = O
		goto d
	}
	kz = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar)), 1, 2))))
	if kz&49344 != 32896 {
		P = af
		Q = O
		goto d
	}
	uS = eZ << 12 & 61440
	kA = uS | kz<<6&4032
	if u(kA) < 2048 {
		P = af
		Q = O
		goto d
	}
	uT = kA | i(u(kz)>>8)&63
	uU = 3
	if u(kA) < 55296 {
		e = uT
		du = uU
		goto aJ
	}
	if 57344 <= u(uS) {
		e = uT
		du = uU
		goto aJ
	}
	P = af
	Q = O
	goto d
lD:
	if u(eY) < u(ar+4) {
		P = af
		Q = O
		goto d
	}
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if e0&-1061109512 != -2139062032 {
		P = af
		Q = O
		goto d
	}
	uV = 4
	uW = e0<<(uint(uV)%32)&258048 | eZ<<18&1835008
	if u(uW+-1114112) <= 4293918719 {
		P = af
		Q = O
		goto d
	}
	e = i(u(e0)>>10)&4032 | i(u(e0)>>24)&63 | uW
	du = uV
	goto aJ
cW:
	I8 = *I(p.Add(a, v(u(c))+56))
	u8 = *I(p.Add(a, base.MemoryEA(m, v(u(I8)), 32, 4)))
	if u8 != 15995884 {
		goto aM
	}
	I9 = *I(p.Add(a, v(u(c))+8))
	switch I9 {
	case 0:
		goto lE
	default:
	case 3:
		goto lF
	}
aM:
	Jc = *I(p.Add(a, v(u(c))+28))
	Jd = *I(p.Add(a, base.MemoryEA(m, v(u(Jc)), 20, 4)))
	u9 = *I(p.Add(a, base.MemoryEA(m, v(u(Jd+i(u(e)>>6)&32764)), 0, 4)))
	if u9 != 0 {
		goto lG
	}
	if u(e+-55216) < 4294956112 {
		goto lH
	}
	va = e + 21504
	vb = va & 65535
	kR = base.I32_rem_u_s(vb, i(28))
	if kR != 0 {
		goto lI
	}
	vc = 0
lJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = vc
	vd = 588
	ve = base.I32_div_u_s(vb, vd)
	*I(p.Add(a, v(u(c))+84)) = ve | 4352
	Je = base.I32_div_u_s((va-ve*vd)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Je + 4449
	vf = c + 8
	if kR != 0 {
		goto lK
	}
	e2 = 2
lL:
	Jf = *I(p.Add(a, base.MemoryEA(m, v(u(vf)), 20, 4)))
	Jg = *I(p.Add(a, base.MemoryEA(m, v(u(Jf)), 20, 4)))
	kS = c + 84
	dv = c + 36
	vg = e2
lM:
	vh = *I(p.Add(a, base.MemoryEA(m, v(u(kS)), 0, 4)))
	vi = 6
	Jh = *I(p.Add(a, base.MemoryEA(m, v(u(Jg+i(u(vh)>>(uint(vi)%32))&67108860)), 0, 4)))
	kT = Jh + vh&255<<1
	Ji = i(*H(p.Add(a, base.MemoryEA(m, v(u(kT)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dv+-4)), 0, 2))) = h(Ji)
	Jj = i(*H(p.Add(a, base.MemoryEA(m, v(u(kT)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dv+-2)), 0, 2))) = h(Jj)
	Jk = i(*H(p.Add(a, base.MemoryEA(m, v(u(kT)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 2))) = h(Jk)
	vj = vg + -1
	if vj != 0 {
		kS = kS + 4
		dv = dv + vi
		vg = vj
		goto lM
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(vf)), 42, 2))) = h(e2)
	kV = e2 + -1
lN:
	*I(p.Add(a, v(u(c))+60)) = kV
	*I(p.Add(a, v(u(c))+16)) = 3
	Jn = *I(p.Add(a, v(u(c))+8))
	vm = Jn << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + vm
	Jo = i(*H(p.Add(a, base.MemoryEA(m, v(u(tX+vm)), 0, 2))))
	e4 = Jo
	kZ = kV
	goto bl
C:
	if uY&1 == 0 {
		goto c4
	}
	u7 = Fn65415(m, c+8, e, c+84)
	a = m.M
	I5 = m.ExcPending
	if I5 != 0 {
		goto a
	}
	if u7 == 0 {
		goto c4
	}
	I6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(u7)), 0, 2))))
	I7 = *I(p.Add(a, v(u(c))+60))
	e4 = I6
	kZ = I7
	goto bl
kZ:
	ch = u1 + u0
	goto k0
k1:
	kH = kE + (kF ^ -1)
	goto k2
k4:
	bG = u3 + u2
	goto k5
k6:
	kO = kK + (kM ^ -1)
	goto k7
k8:
	u5 = bG + 30
	kQ = O
	goto k9
c4:
	*I(p.Add(a, v(u(c))+52)) = e
	goto cW
c5:
	z1 = j(*H(p.Add(a, base.MemoryEA(m, v(u(kW)), 0, 2))))
	if base.B2i32(z1 == 0) == 0 {
		goto lB
	}
	vq = *I(p.Add(a, v(u(c))+20))
	vr = *I(p.Add(a, v(u(c))+24))
	if u(vq) < u(vr) {
		ar = vq
		af = ci
		eY = vr
		O = ci
		goto kW
	}
	goto lC
lG:
	*I(p.Add(a, v(u(c))+16)) = 768
	vn = u9 + e&255<<1
	vo = i(*H(p.Add(a, base.MemoryEA(m, v(u(vn)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = vo
	Jp = *I(p.Add(a, v(u(c))+8))
	vp = vn + Jp<<9 + 512
	*I(p.Add(a, v(u(c))+12)) = vp
	kW = vp
	ci = vo
	goto c5
lH:
	if 6911 < u(e+-94208) {
		goto lO
	}
	Jl = e + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Jl)
	a5 = 64256
bm:
	if u8 != 15995908 {
		vl = a5
		goto lP
	}
	switch a5 + -64384 {
	case 0:
		goto lQ
	case 1, 2, 3:
		goto lR
	case 4:
		goto lS
	case 5:
		goto lT
	default:
	}
	switch a5 + -64320 {
	case 0:
		goto lU
	case 1:
		goto lV
	default:
	}
	if a5 == 64256 {
		bH = 63009
		goto ae
	}
lR:
	bH = a5 + -1438
ae:
	vl = bH & 65535
lP:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(vl)
	kV = 1
	goto lN
lF:
	e3 = 0
	*I(p.Add(a, v(u(c))+60)) = e3
	*I(p.Add(a, v(u(c))+12)) = 14050636
	nP = 8
	if u(e+-12449) < 90 {
		e5 = e3
		fU = nP
		goto bi
	}
	if u(e+-65382) < 56 {
		e5 = e3
		fU = nP
		goto bi
	}
	if u(e+-12540) < 3 {
		e5 = e3
		fU = nP
		goto bi
	}
	vk = 0
	if u(e+-12353) < 86 {
		goto c1
	}
	if u(e+-12445) < 2 {
		goto c1
	}
	kW = 14050636
	ci = vk
	goto c5
lE:
	Ja = i(*B(p.Add(a, v(u(c))+70)))
	if Ja != 0 {
		goto aM
	}
	if u(e+-12449) < 90 {
		goto ao
	}
	if u(e+-65382) < 56 {
		goto ao
	}
	if u(e+-12541) < 2 {
		goto ao
	}
	if u(e+-12353) < 86 {
		goto ao
	}
	if e == 12540 {
		goto ao
	}
	if 1 < u(e+-12445) {
		goto aM
	}
ao:
	Jb = 1
	*B(p.Add(a, v(u(c))+70)) = b(Jb)
	goto aM
lI:
	vc = kR + 4519
	goto lJ
lK:
	e2 = 3
	goto lL
lO:
	Jm = e | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Jm)
	kU = i(u(e) >> 15)
	if u(e+-178208) < 5762 {
		goto aN
	}
	if u(e+-177984) < 222 {
		goto aN
	}
	if u(e+-173824) < 4149 {
		goto aN
	}
	if u(e+-13312) < 6582 {
		goto aN
	}
	if 42710 < u(e+-131072) {
		goto lW
	}
aN:
	a5 = kU | 64384
	goto bm
lW:
	if u(e+-19968) < 20950 {
		goto lX
	}
	if 27 < u(e+-64014) {
		goto lY
	}
lX:
	a5 = kU | 64320
	goto bm
lY:
	a5 = kU | 64448
	goto bm
lT:
	bH = 48579
	goto ae
lS:
	bH = 48578
	goto ae
lQ:
	bH = 48577
	goto ae
lV:
	bH = 48576
	goto ae
lU:
	bH = 48575
	goto ae
lz:
	vt = 0
	goto lA
c6:
	*J(p.Add(a, u(l3))) = z8
	goto m
di:
	if 3 < l2 {
		goto lZ
	}
	lr = l1
l0:
	Kn = *I(p.Add(a, base.MemoryEA(m, v(u(vv)), 20, 4)))
	Ko = *I(p.Add(a, base.MemoryEA(m, v(u(Kn)), 0, 4)))
	wi = 0
	ls = wi
	a9 = Ko + 512
	nS = z3
	wj = wi
l1:
	if ls == 0 {
		nU = nS
		lu = wj
		goto l2
	}
	Kp = *I(p.Add(a, v(u(c))+16))
	wk = Kp << 1
	Kq = *I(p.Add(a, v(u(c))+12))
	dC = Kq
	dD = ls
	nT = nS
c7:
	z4 = j(*H(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 2))))
	if z4 != 0 {
		goto l3
	}
	wl = dC + wk
	lt = dD + -1
	if lt != 0 {
		dC = wl
		dD = lt
		goto c7
	}
	*I(p.Add(a, v(u(c))+60)) = lt
	*I(p.Add(a, v(u(c))+12)) = wl
	z6 = nT
l4:
	nU = z6
	lu = 0
l2:
	lv = *I(p.Add(a, v(u(c))+20))
	if u(lr) <= u(lv) {
		cn = lv
		d6 = nU
		goto bn
	}
	dE = lv
	fX = nU
l5:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 4)))
	if (cm+16843009)&-2139062144 != 0 {
		cn = dE
		d6 = fX
		goto bn
	}
	if (cm+-538976288)&-2139062144 != 0 {
		cn = dE
		d6 = fX
		goto bn
	}
	lw = 255
	ff = 1
	Nq = j(*H(p.Add(a, base.MemoryEA(m, v(u(a9+cm&lw<<(uint(ff)%32))), 0, 2))))
	fY = 1099511628211
	Nr = j(*H(p.Add(a, base.MemoryEA(m, v(u(a9+i(u(cm)>>8)&lw<<(uint(ff)%32))), 0, 2))))
	Ns = j(*H(p.Add(a, base.MemoryEA(m, v(u(a9+i(u(cm)>>16)&lw<<(uint(ff)%32))), 0, 2))))
	Nt = j(*H(p.Add(a, base.MemoryEA(m, v(u(a9+i(u(cm)>>24)<<(uint(ff)%32))), 0, 2))))
	z7 = ((((fX^Nq)*fY^Nr)*fY^Ns)*fY ^ Nt) * fY
	lx = dE + 4
	if u(lx) < u(lr) {
		dE = lx
		fX = z7
		goto l5
	}
	cn = lx
	d6 = z7
bn:
	*I(p.Add(a, v(u(c))+20)) = cn
	wo = *I(p.Add(a, v(u(c))+24))
	if u(wo) <= u(cn) {
		T = 0
		U = lu
		goto e
	}
	au = cn
	ai = 0
	fg = wo
	R = lu
l6:
	dF = i(*S(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	fh = dF & 255
	if -1 < dF {
		q = fh
		dG = 1
		goto aO
	}
	if 4294967263 < u(dF) {
		goto l7
	}
	if u(dF) < 4294967234 {
		T = ai
		U = R
		goto e
	}
	if u(fg) < u(au+2) {
		T = ai
		U = R
		goto e
	}
	wp = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 1, 1))))
	if wp&192 != 128 {
		T = ai
		U = R
		goto e
	}
	q = wp&63 | fh<<6&1984
	dG = 2
aO:
	*I(p.Add(a, v(u(c))+20)) = au + dG
	co = *I(p.Add(a, v(u(c))+28))
	Kr = i(*B(p.Add(a, base.MemoryEA(m, v(u(co)), 24, 1))))
	if Kr != 1 {
		wI = co
		goto c8
	}
	wv = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 32, 4)))
	ww = i(*S(p.Add(a, base.MemoryEA(m, v(u(wv+q&4095)), 0, 1))))
	if -1 < ww {
		goto D
	}
	dH = *I(p.Add(a, v(u(c))+52))
	Ks = i(*B(p.Add(a, base.MemoryEA(m, v(u(wv+dH&4095)), 0, 1))))
	if Ks&64 == 0 {
		goto D
	}
	wx = *I(p.Add(a, v(u(co))+28))
	lA = *I(p.Add(a, base.MemoryEA(m, v(u(wx)), 0, 4)))
	lB = *I(p.Add(a, base.MemoryEA(m, v(u(wx)), 4, 4)))
	if lA == lB {
		goto D
	}
	Kt = base.I32_div_s(lB-lA, i(84))
	lC = lA
	lD = Kt
l8:
	lE = i(u(lD) >> 1)
	wy = 84
	wz = lC + lE*wy
	lF = *I(p.Add(a, base.MemoryEA(m, v(u(wz)), 0, 4)))
	Ku = base.B2i32(u(lF) < u(q))
	if u(lF) < u(q) {
		goto l9
	}
	cp = lC
ma:
	if u(lF) < u(q) {
		goto mb
	}
	lG = lE
mc:
	if lG != 0 {
		lC = cp
		lD = lG
		goto l8
	}
	if cp == lB {
		goto D
	}
	Kv = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	if Kv != q {
		goto D
	}
	lH = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 16, 4)))
	lI = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 20, 4)))
	if lH == lI {
		goto D
	}
	Kw = base.I32_div_s(lI-lH, i(84))
	lJ = Kw
	lK = lH
md:
	lL = i(u(lJ) >> 1)
	wA = 84
	wB = lK + lL*wA
	lM = *I(p.Add(a, base.MemoryEA(m, v(u(wB)), 0, 4)))
	Kx = base.B2i32(u(lM) < u(dH))
	if u(lM) < u(dH) {
		goto me
	}
	bK = lK
mf:
	if u(lM) < u(dH) {
		goto mg
	}
	lN = lL
mh:
	if lN != 0 {
		lJ = lN
		lK = bK
		goto md
	}
	if bK == lI {
		goto D
	}
	Ky = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	if Ky != dH {
		goto D
	}
	wC = *I(p.Add(a, v(u(c))+8))
	Kz = *I(p.Add(a, u(co)))
	if Kz != 2 {
		goto mi
	}
	wD = 7
	*I(p.Add(a, v(u(c))+60)) = wD
	wE = bK + wC<<1 + 34
	wF = wD
mj:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = wE
	KA = i(*H(p.Add(a, base.MemoryEA(m, v(u(bK+wC<<1)), 28, 2))))
	fk = KA
	lU = wF
c9:
	if fk&65535 != 0 {
		goto mk
	}
	w2 = 512
ml:
	w3 = fk
	w4 = a9 + w2
	lV = lU
mm:
	w5 = w3
	w6 = lV
	w7 = w4
	w8 = lV
mn:
	ls = w6
	a9 = w7
	nS = (d6 ^ base.I64_extend_i32_u(w5)&65535) * 1099511628211
	wj = w8
	goto l1
g:
	Kk = *I(p.Add(a, v(u(c))+8))
	wh = Kk + 1
	*I(p.Add(a, v(u(c))+8)) = wh
	if 2 < u(wh) {
		z8 = nR
		goto c6
	}
	Kl = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = Kl
	at = 0
	goto l
mo:
	J4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(vP)), 0, 2))))
	cl = J4
	goto aq
dl:
	*I(p.Add(a, v(u(c))+60)) = k3 + -1
	*I(p.Add(a, v(u(c))+12)) = e9 + vx
	cl = vy
	goto aq
mp:
	*I(p.Add(a, v(u(c))+60)) = v7 + -1
	*I(p.Add(a, v(u(c))+12)) = lp + 2048
	cl = v8
	goto aq
dm:
	if 4294967279 < u(dw) {
		goto mq
	}
	if u(fa) < u(as+3) {
		goto g
	}
	k5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(as)), 1, 2))))
	if k5&49344 != 32896 {
		goto g
	}
	vB = fb << 12 & 61440
	k6 = vB | k5<<6&4032
	if u(k6) < 2048 {
		goto g
	}
	vC = k6 | i(u(k5)>>8)&63
	vD = 3
	if u(k6) < 55296 {
		o = vC
		dx = vD
		goto ap
	}
	if 57344 <= u(vB) {
		o = vC
		dx = vD
		goto ap
	}
	goto g
mq:
	if u(fa) < u(as+4) {
		goto g
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if fc&-1061109512 != -2139062032 {
		goto g
	}
	vE = 4
	vF = fc<<(uint(vE)%32)&258048 | fb<<18&1835008
	if u(vF+-1114112) <= 4293918719 {
		goto g
	}
	o = i(u(fc)>>10)&4032 | i(u(fc)>>24)&63 | vF
	dx = vE
	goto ap
bw:
	JP = *I(p.Add(a, base.MemoryEA(m, v(u(vR)), 20, 4)))
	vS = *I(p.Add(a, base.MemoryEA(m, v(u(JP+i(u(o)>>6)&32764)), 0, 4)))
	if vS != 0 {
		goto mr
	}
	if u(o+-55216) < 4294956112 {
		goto ms
	}
	vT = o + 21504
	vU = vT & 65535
	ll = base.I32_rem_u_s(vU, i(28))
	if ll != 0 {
		goto mt
	}
	vV = 0
mu:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = vV
	vW = 588
	vX = base.I32_div_u_s(vU, vW)
	*I(p.Add(a, v(u(c))+84)) = vX | 4352
	JQ = base.I32_div_u_s((vT-vX*vW)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = JQ + 4449
	vY = c + 8
	if ll != 0 {
		goto mv
	}
	fd = 2
mw:
	JR = *I(p.Add(a, base.MemoryEA(m, v(u(vY)), 20, 4)))
	JS = *I(p.Add(a, base.MemoryEA(m, v(u(JR)), 20, 4)))
	lm = c + 84
	dz = c + 36
	vZ = fd
mx:
	v0 = *I(p.Add(a, base.MemoryEA(m, v(u(lm)), 0, 4)))
	v1 = 6
	JT = *I(p.Add(a, base.MemoryEA(m, v(u(JS+i(u(v0)>>(uint(v1)%32))&67108860)), 0, 4)))
	ln = JT + v0&255<<1
	JU = i(*H(p.Add(a, base.MemoryEA(m, v(u(ln)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dz+-4)), 0, 2))) = h(JU)
	JV = i(*H(p.Add(a, base.MemoryEA(m, v(u(ln)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dz+-2)), 0, 2))) = h(JV)
	JW = i(*H(p.Add(a, base.MemoryEA(m, v(u(ln)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 2))) = h(JW)
	v2 = vZ + -1
	if v2 != 0 {
		lm = lm + 4
		dz = dz + v1
		vZ = v2
		goto mx
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(vY)), 42, 2))) = h(fd)
	v4 = fd + -1
my:
	*I(p.Add(a, v(u(c))+60)) = v4
	*I(p.Add(a, v(u(c))+16)) = 3
	J1 = *I(p.Add(a, v(u(c))+8))
	v5 = J1 << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + v5
	J2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(vw+v5)), 0, 2))))
	cl = J2
	goto aq
k:
	if vH&1 == 0 {
		vQ = cj
		goto mz
	}
	vP = Fn65415(m, c+8, o, c+84)
	a = m.M
	JN = m.ExcPending
	if JN != 0 {
		goto a
	}
	if vP != 0 {
		goto mo
	}
	JO = *I(p.Add(a, v(u(c))+28))
	vQ = JO
mz:
	*I(p.Add(a, v(u(c))+52)) = o
	vR = vQ
	goto bw
do:
	ck = vK + vJ
	goto dp
dq:
	ld = la + (lb ^ -1)
	goto dr
dt:
	bI = vM + vL
	goto du
dv:
	lk = lg + (li ^ -1)
	goto dw
dx:
	vO = bI + 30
	goto dy
mr:
	*I(p.Add(a, v(u(c))+16)) = 768
	v6 = vS + o&255<<1
	v7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(v6)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = v7
	J3 = *I(p.Add(a, v(u(c))+8))
	lp = v6 + J3<<9
	*I(p.Add(a, v(u(c))+12)) = lp + 512
	v8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(lp)), 512, 2))))
	if v8 == 0 {
		goto bv
	}
	goto mp
ms:
	if 6911 < u(o+-94208) {
		goto mA
	}
	JX = o + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(JX)
	a6 = 64256
bo:
	JZ = *I(p.Add(a, v(u(c))+56))
	J0 = *I(p.Add(a, base.MemoryEA(m, v(u(JZ)), 32, 4)))
	if J0 != 15995908 {
		v3 = a6
		goto mB
	}
	switch a6 + -64384 {
	case 0:
		goto mC
	case 1, 2, 3:
		goto mD
	case 4:
		goto mE
	case 5:
		goto mF
	default:
	}
	switch a6 + -64320 {
	case 0:
		goto mG
	case 1:
		goto mH
	default:
	}
	if a6 == 64256 {
		bJ = 63009
		goto af
	}
mD:
	bJ = a6 + -1438
af:
	v3 = bJ & 65535
mB:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(v3)
	v4 = 1
	goto my
mt:
	vV = ll + 4519
	goto mu
mv:
	fd = 3
	goto mw
mA:
	JY = o | 32768
	*H(p.Add(a, v(u(c))+38)) = h(JY)
	lo = i(u(o) >> 15)
	if u(o+-178208) < 5762 {
		goto aP
	}
	if u(o+-177984) < 222 {
		goto aP
	}
	if u(o+-173824) < 4149 {
		goto aP
	}
	if u(o+-13312) < 6582 {
		goto aP
	}
	if 42710 < u(o+-131072) {
		goto mI
	}
aP:
	a6 = lo | 64384
	goto bo
mI:
	if u(o+-19968) < 20950 {
		goto mJ
	}
	if 27 < u(o+-64014) {
		goto mK
	}
mJ:
	a6 = lo | 64320
	goto bo
mK:
	a6 = lo | 64448
	goto bo
mF:
	bJ = 48579
	goto af
mE:
	bJ = 48578
	goto af
mC:
	bJ = 48577
	goto af
mH:
	bJ = 48576
	goto af
mG:
	bJ = 48575
	goto af
mL:
	a8 = ag
	goto F
by:
	wg = wb + -1
	if wg != 0 {
		dB = dB + 8
		wb = wg
		goto dz
	}
	goto mL
bz:
	a8 = ag - wc + wd
	goto F
bA:
	at = ah | 768
	goto l
lZ:
	lr = aA + -3
	goto l0
mM:
	z6 = z5
	goto l4
l3:
	wm = dD + -1
	*I(p.Add(a, v(u(c))+60)) = wm
	wn = dC + wk
	*I(p.Add(a, v(u(c))+12)) = wn
	z5 = (nT ^ z4) * 1099511628211
	if base.B2i32(dD == 1) == 0 {
		dC = wn
		dD = wm
		nT = z5
		goto c7
	}
	goto mM
mN:
	KU = i(*H(p.Add(a, base.MemoryEA(m, v(u(wG)), 0, 2))))
	KV = *I(p.Add(a, v(u(c))+60))
	fk = KU
	lU = KV
	goto c9
mO:
	w1 = cq + -1
	*I(p.Add(a, v(u(c))+60)) = w1
	*I(p.Add(a, v(u(c))+12)) = lT + 2048
	w3 = wX
	w4 = a9
	lV = w1
	goto mm
e:
	KS = *I(p.Add(a, v(u(c))+8))
	w0 = KS + 1
	*I(p.Add(a, v(u(c))+8)) = w0
	if 2 < u(w0) {
		z8 = d6
		goto c6
	}
	KT = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = KT
	w5 = 0
	w6 = T
	w7 = a9 + 512
	w8 = U
	goto mn
mP:
	T = cq
	U = cq
	goto e
l7:
	if 4294967279 < u(dF) {
		goto mQ
	}
	if u(fg) < u(au+3) {
		T = ai
		U = R
		goto e
	}
	ly = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 1, 2))))
	if ly&49344 != 32896 {
		T = ai
		U = R
		goto e
	}
	wq = fh << 12 & 61440
	lz = wq | ly<<6&4032
	if u(lz) < 2048 {
		T = ai
		U = R
		goto e
	}
	wr = lz | i(u(ly)>>8)&63
	ws = 3
	if u(lz) < 55296 {
		q = wr
		dG = ws
		goto aO
	}
	if 57344 <= u(wq) {
		q = wr
		dG = ws
		goto aO
	}
	T = ai
	U = R
	goto e
mQ:
	if u(fg) < u(au+4) {
		T = ai
		U = R
		goto e
	}
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if fi&-1061109512 != -2139062032 {
		T = ai
		U = R
		goto e
	}
	wt = 4
	wu = fi<<(uint(wt)%32)&258048 | fh<<18&1835008
	if u(wu+-1114112) <= 4293918719 {
		T = ai
		U = R
		goto e
	}
	q = i(u(fi)>>10)&4032 | i(u(fi)>>24)&63 | wu
	dG = wt
	goto aO
c8:
	KD = *I(p.Add(a, base.MemoryEA(m, v(u(wI)), 20, 4)))
	wJ = *I(p.Add(a, base.MemoryEA(m, v(u(KD+i(u(q)>>6)&32764)), 0, 4)))
	if wJ != 0 {
		goto mR
	}
	if u(q+-55216) < 4294956112 {
		goto mS
	}
	wK = q + 21504
	wL = wK & 65535
	lO = base.I32_rem_u_s(wL, i(28))
	if lO != 0 {
		goto mT
	}
	wM = 0
mU:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = wM
	wN = 588
	wO = base.I32_div_u_s(wL, wN)
	*I(p.Add(a, v(u(c))+84)) = wO | 4352
	KE = base.I32_div_u_s((wK-wO*wN)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = KE + 4449
	wP = c + 8
	if lO != 0 {
		goto mV
	}
	fj = 2
mW:
	KF = *I(p.Add(a, base.MemoryEA(m, v(u(wP)), 20, 4)))
	KG = *I(p.Add(a, base.MemoryEA(m, v(u(KF)), 20, 4)))
	lP = c + 84
	dI = c + 36
	wQ = fj
mX:
	wR = *I(p.Add(a, base.MemoryEA(m, v(u(lP)), 0, 4)))
	wS = 6
	KH = *I(p.Add(a, base.MemoryEA(m, v(u(KG+i(u(wR)>>(uint(wS)%32))&67108860)), 0, 4)))
	lQ = KH + wR&255<<1
	KI = i(*H(p.Add(a, base.MemoryEA(m, v(u(lQ)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dI+-4)), 0, 2))) = h(KI)
	KJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(lQ)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dI+-2)), 0, 2))) = h(KJ)
	KK = i(*H(p.Add(a, base.MemoryEA(m, v(u(lQ)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 2))) = h(KK)
	wT = wQ + -1
	if wT != 0 {
		lP = lP + 4
		dI = dI + wS
		wQ = wT
		goto mX
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(wP)), 42, 2))) = h(fj)
	lS = fj + -1
mY:
	*I(p.Add(a, v(u(c))+60)) = lS
	*I(p.Add(a, v(u(c))+16)) = 3
	KP = *I(p.Add(a, v(u(c))+8))
	wV = KP << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + wV
	KQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(vw+wV)), 0, 2))))
	fk = KQ
	lU = lS
	goto c9
D:
	if ww&1 == 0 {
		wH = co
		goto mZ
	}
	wG = Fn65415(m, c+8, q, c+84)
	a = m.M
	KB = m.ExcPending
	if KB != 0 {
		goto a
	}
	if wG != 0 {
		goto mN
	}
	KC = *I(p.Add(a, v(u(c))+28))
	wH = KC
mZ:
	*I(p.Add(a, v(u(c))+52)) = q
	wI = wH
	goto c8
l9:
	cp = wz + wy
	goto ma
mb:
	lG = lD + (lE ^ -1)
	goto mc
me:
	bK = wB + wA
	goto mf
mg:
	lN = lJ + (lL ^ -1)
	goto mh
mi:
	wE = bK + 30
	wF = R
	goto mj
mR:
	*I(p.Add(a, v(u(c))+16)) = 768
	wW = wJ + q&255<<1
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(wW)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = cq
	KR = *I(p.Add(a, v(u(c))+8))
	lT = wW + KR<<9
	*I(p.Add(a, v(u(c))+12)) = lT + 512
	wX = i(*H(p.Add(a, base.MemoryEA(m, v(u(lT)), 512, 2))))
	if wX != 0 {
		goto mO
	}
	wY = *I(p.Add(a, v(u(c))+20))
	wZ = *I(p.Add(a, v(u(c))+24))
	if u(wY) < u(wZ) {
		au = wY
		ai = cq
		fg = wZ
		R = cq
		goto l6
	}
	goto mP
mS:
	if 6911 < u(q+-94208) {
		goto m0
	}
	KL = q + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(KL)
	ba = 64256
bp:
	KN = *I(p.Add(a, v(u(c))+56))
	KO = *I(p.Add(a, base.MemoryEA(m, v(u(KN)), 32, 4)))
	if KO != 15995908 {
		wU = ba
		goto m1
	}
	switch ba + -64384 {
	case 0:
		goto m2
	case 1, 2, 3:
		goto m3
	case 4:
		goto m4
	case 5:
		goto m5
	default:
	}
	switch ba + -64320 {
	case 0:
		goto m6
	case 1:
		goto m7
	default:
	}
	if ba == 64256 {
		bL = 63009
		goto ag
	}
m3:
	bL = ba + -1438
ag:
	wU = bL & 65535
m1:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(wU)
	lS = 1
	goto mY
mT:
	wM = lO + 4519
	goto mU
mV:
	fj = 3
	goto mW
m0:
	KM = q | 32768
	*H(p.Add(a, v(u(c))+38)) = h(KM)
	lR = i(u(q) >> 15)
	if u(q+-178208) < 5762 {
		goto aQ
	}
	if u(q+-177984) < 222 {
		goto aQ
	}
	if u(q+-173824) < 4149 {
		goto aQ
	}
	if u(q+-13312) < 6582 {
		goto aQ
	}
	if 42710 < u(q+-131072) {
		goto m8
	}
aQ:
	ba = lR | 64384
	goto bp
m8:
	if u(q+-19968) < 20950 {
		goto m9
	}
	if 27 < u(q+-64014) {
		goto na
	}
m9:
	ba = lR | 64320
	goto bp
na:
	ba = lR | 64448
	goto bp
m5:
	bL = 48579
	goto ag
m4:
	bL = 48578
	goto ag
m2:
	bL = 48577
	goto ag
m7:
	bL = 48576
	goto ag
m6:
	bL = 48575
	goto ag
mk:
	w2 = 0
	goto ml
da:
	*J(p.Add(a, u(l3))) = Ae
	goto m
dX:
	if 3 < l2 {
		goto nb
	}
	mr = l1
nc:
	LM = *I(p.Add(a, base.MemoryEA(m, v(u(w9)), 20, 4)))
	LN = *I(p.Add(a, base.MemoryEA(m, v(u(LM)), 0, 4)))
	xX = 0
	ms = xX
	be = LN + 512
	nX = z9
	xY = xX
nd:
	if ms == 0 {
		nZ = nX
		mu = xY
		goto ne
	}
	LO = *I(p.Add(a, v(u(c))+16))
	xZ = LO << 1
	LP = *I(p.Add(a, v(u(c))+12))
	dP = LP
	dQ = ms
	nY = nX
db:
	Aa = j(*H(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 2))))
	if Aa != 0 {
		goto nf
	}
	x0 = dP + xZ
	mt = dQ + -1
	if mt != 0 {
		dP = x0
		dQ = mt
		goto db
	}
	*I(p.Add(a, v(u(c))+60)) = mt
	*I(p.Add(a, v(u(c))+12)) = x0
	Ac = nY
ng:
	nZ = Ac
	mu = 0
ne:
	mv = *I(p.Add(a, v(u(c))+20))
	if u(mr) <= u(mv) {
		cv = mv
		d7 = nZ
		goto bq
	}
	dR = mv
	fZ = nZ
nh:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 4)))
	if (cu+16843009)&-2139062144 != 0 {
		cv = dR
		d7 = fZ
		goto bq
	}
	if (cu+-538976288)&-2139062144 != 0 {
		cv = dR
		d7 = fZ
		goto bq
	}
	mw = 255
	fr = 1
	Nv = j(*H(p.Add(a, base.MemoryEA(m, v(u(be+cu&mw<<(uint(fr)%32))), 0, 2))))
	f0 = 1099511628211
	Nw = j(*H(p.Add(a, base.MemoryEA(m, v(u(be+i(u(cu)>>8)&mw<<(uint(fr)%32))), 0, 2))))
	Nx = j(*H(p.Add(a, base.MemoryEA(m, v(u(be+i(u(cu)>>16)&mw<<(uint(fr)%32))), 0, 2))))
	Ny = j(*H(p.Add(a, base.MemoryEA(m, v(u(be+i(u(cu)>>24)<<(uint(fr)%32))), 0, 2))))
	Ad = ((((fZ^Nv)*f0^Nw)*f0^Nx)*f0 ^ Ny) * f0
	mx = dR + 4
	if u(mx) < u(mr) {
		dR = mx
		fZ = Ad
		goto nh
	}
	cv = mx
	d7 = Ad
bq:
	*I(p.Add(a, v(u(c))+20)) = cv
	x3 = *I(p.Add(a, v(u(c))+24))
	if u(x3) <= u(cv) {
		W = 0
		X = mu
		goto f
	}
	ax = cv
	al = 0
	fs = x3
	V = mu
ni:
	dS = i(*S(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	ft = dS & 255
	if -1 < dS {
		s = ft
		dT = 1
		goto aR
	}
	if 4294967263 < u(dS) {
		goto nj
	}
	if u(dS) < 4294967234 {
		W = al
		X = V
		goto f
	}
	if u(fs) < u(ax+2) {
		W = al
		X = V
		goto f
	}
	x4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 1, 1))))
	if x4&192 != 128 {
		W = al
		X = V
		goto f
	}
	s = x4&63 | ft<<6&1984
	dT = 2
aR:
	*I(p.Add(a, v(u(c))+20)) = ax + dT
	cw = *I(p.Add(a, v(u(c))+28))
	LQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cw)), 24, 1))))
	if LQ != 1 {
		yn = cw
		goto dc
	}
	ya = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 32, 4)))
	yb = i(*S(p.Add(a, base.MemoryEA(m, v(u(ya+s&4095)), 0, 1))))
	if -1 < yb {
		goto E
	}
	dU = *I(p.Add(a, v(u(c))+52))
	LR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ya+dU&4095)), 0, 1))))
	if LR&64 == 0 {
		goto E
	}
	yc = *I(p.Add(a, v(u(cw))+28))
	mA = *I(p.Add(a, base.MemoryEA(m, v(u(yc)), 0, 4)))
	mB = *I(p.Add(a, base.MemoryEA(m, v(u(yc)), 4, 4)))
	if mA == mB {
		goto E
	}
	LS = base.I32_div_s(mB-mA, i(84))
	mC = mA
	mD = LS
nk:
	mE = i(u(mD) >> 1)
	yd = 84
	ye = mC + mE*yd
	mF = *I(p.Add(a, base.MemoryEA(m, v(u(ye)), 0, 4)))
	LT = base.B2i32(u(mF) < u(s))
	if u(mF) < u(s) {
		goto nl
	}
	cx = mC
nm:
	if u(mF) < u(s) {
		goto nn
	}
	mG = mE
no:
	if mG != 0 {
		mC = cx
		mD = mG
		goto nk
	}
	if cx == mB {
		goto E
	}
	LU = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	if LU != s {
		goto E
	}
	mH = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 16, 4)))
	mI = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 20, 4)))
	if mH == mI {
		goto E
	}
	LV = base.I32_div_s(mI-mH, i(84))
	mJ = LV
	mK = mH
np:
	mL = i(u(mJ) >> 1)
	yf = 84
	yg = mK + mL*yf
	mM = *I(p.Add(a, base.MemoryEA(m, v(u(yg)), 0, 4)))
	LW = base.B2i32(u(mM) < u(dU))
	if u(mM) < u(dU) {
		goto nq
	}
	bO = mK
nr:
	if u(mM) < u(dU) {
		goto ns
	}
	mN = mL
nt:
	if mN != 0 {
		mJ = mN
		mK = bO
		goto np
	}
	if bO == mI {
		goto E
	}
	LX = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	if LX != dU {
		goto E
	}
	yh = *I(p.Add(a, v(u(c))+8))
	LY = *I(p.Add(a, u(cw)))
	if LY != 2 {
		goto nu
	}
	yi = 7
	*I(p.Add(a, v(u(c))+60)) = yi
	yj = bO + yh<<1 + 34
	yk = yi
nv:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+16)) = 3
	*I(p.Add(a, v(u(c))+12)) = yj
	LZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bO+yh<<1)), 28, 2))))
	fw = LZ
	mU = yk
dd:
	if fw&65535 != 0 {
		goto nw
	}
	yI = 512
nx:
	yJ = fw
	yK = be + yI
	mV = mU
ny:
	yL = yJ
	yM = mV
	yN = yK
	yO = mV
nz:
	ms = yM
	be = yN
	nX = (d7 ^ base.I64_extend_i32_u(yL)&65535) * 1099511628211
	xY = yO
	goto nd
h:
	LJ = *I(p.Add(a, v(u(c))+8))
	xV = 1
	xW = LJ + xV
	*I(p.Add(a, v(u(c))+8)) = xW
	if u(xV) < u(xW) {
		Ae = nW
		goto da
	}
	LK = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = LK
	aw = 0
	goto p
nA:
	Lt = i(*H(p.Add(a, base.MemoryEA(m, v(u(xt)), 0, 2))))
	ct = Lt
	goto at
d0:
	*I(p.Add(a, v(u(c))+60)) = lY + -1
	*I(p.Add(a, v(u(c))+12)) = fl + xb
	ct = xc
	goto at
nB:
	*I(p.Add(a, v(u(c))+60)) = xL + -1
	*I(p.Add(a, v(u(c))+12)) = mp + 2048
	ct = xM
	goto at
d1:
	if 4294967279 < u(dJ) {
		goto nC
	}
	if u(fm) < u(av+3) {
		goto h
	}
	l5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 2))))
	if l5&49344 != 32896 {
		goto h
	}
	xf = fn << 12 & 61440
	l6 = xf | l5<<6&4032
	if u(l6) < 2048 {
		goto h
	}
	xg = l6 | i(u(l5)>>8)&63
	xh = 3
	if u(l6) < 55296 {
		r = xg
		dK = xh
		goto as
	}
	if 57344 <= u(xf) {
		r = xg
		dK = xh
		goto as
	}
	goto h
nC:
	if u(fm) < u(av+4) {
		goto h
	}
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if fo&-1061109512 != -2139062032 {
		goto h
	}
	xi = 4
	xj = fo<<(uint(xi)%32)&258048 | fn<<18&1835008
	if u(xj+-1114112) <= 4293918719 {
		goto h
	}
	r = i(u(fo)>>10)&4032 | i(u(fo)>>24)&63 | xj
	dK = xi
	goto as
bH:
	Le = *I(p.Add(a, base.MemoryEA(m, v(u(xv)), 20, 4)))
	xw = *I(p.Add(a, base.MemoryEA(m, v(u(Le+i(u(r)>>6)&32764)), 0, 4)))
	if xw != 0 {
		goto nD
	}
	if u(r+-55216) < 4294956112 {
		goto nE
	}
	xx = r + 21504
	xy = xx & 65535
	ml = base.I32_rem_u_s(xy, i(28))
	if ml != 0 {
		goto nF
	}
	xz = 0
nG:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = xz
	xA = 588
	xB = base.I32_div_u_s(xy, xA)
	*I(p.Add(a, v(u(c))+84)) = xB | 4352
	Lf = base.I32_div_u_s((xx-xB*xA)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Lf + 4449
	xC = c + 8
	if ml != 0 {
		goto nH
	}
	fp = 2
nI:
	Lg = *I(p.Add(a, base.MemoryEA(m, v(u(xC)), 20, 4)))
	Lh = *I(p.Add(a, base.MemoryEA(m, v(u(Lg)), 20, 4)))
	mm = c + 84
	dM = c + 36
	xD = fp
nJ:
	xE = *I(p.Add(a, base.MemoryEA(m, v(u(mm)), 0, 4)))
	xF = 6
	Li = *I(p.Add(a, base.MemoryEA(m, v(u(Lh+i(u(xE)>>(uint(xF)%32))&67108860)), 0, 4)))
	mn = Li + xE&255<<1
	Lj = i(*H(p.Add(a, base.MemoryEA(m, v(u(mn)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dM+-4)), 0, 2))) = h(Lj)
	Lk = i(*H(p.Add(a, base.MemoryEA(m, v(u(mn)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dM+-2)), 0, 2))) = h(Lk)
	Ll = i(*H(p.Add(a, base.MemoryEA(m, v(u(mn)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 2))) = h(Ll)
	xG = xD + -1
	if xG != 0 {
		mm = mm + 4
		dM = dM + xF
		xD = xG
		goto nJ
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(xC)), 42, 2))) = h(fp)
	xI = fp + -1
nK:
	*I(p.Add(a, v(u(c))+60)) = xI
	*I(p.Add(a, v(u(c))+16)) = 3
	Lq = *I(p.Add(a, v(u(c))+8))
	xJ = Lq << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + xJ
	Lr = i(*H(p.Add(a, base.MemoryEA(m, v(u(xa+xJ)), 0, 2))))
	ct = Lr
	goto at
o:
	if xl&1 == 0 {
		xu = cr
		goto nL
	}
	xt = Fn65415(m, c+8, r, c+84)
	a = m.M
	Lc = m.ExcPending
	if Lc != 0 {
		goto a
	}
	if xt != 0 {
		goto nA
	}
	Ld = *I(p.Add(a, v(u(c))+28))
	xu = Ld
nL:
	*I(p.Add(a, v(u(c))+52)) = r
	xv = xu
	goto bH
d3:
	cs = xo + xn
	goto d4
d5:
	md = ma + (mb ^ -1)
	goto d6
d8:
	bM = xq + xp
	goto d9
ea:
	mk = mg + (mi ^ -1)
	goto eb
ec:
	xs = bM + 30
	goto ed
nD:
	*I(p.Add(a, v(u(c))+16)) = 768
	xK = xw + r&255<<1
	xL = i(*H(p.Add(a, base.MemoryEA(m, v(u(xK)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = xL
	Ls = *I(p.Add(a, v(u(c))+8))
	mp = xK + Ls<<9
	*I(p.Add(a, v(u(c))+12)) = mp + 512
	xM = i(*H(p.Add(a, base.MemoryEA(m, v(u(mp)), 512, 2))))
	if xM == 0 {
		goto bG
	}
	goto nB
nE:
	if 6911 < u(r+-94208) {
		goto nM
	}
	Lm = r + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Lm)
	bb = 64256
br:
	Lo = *I(p.Add(a, v(u(c))+56))
	Lp = *I(p.Add(a, base.MemoryEA(m, v(u(Lo)), 32, 4)))
	if Lp != 15995908 {
		xH = bb
		goto nN
	}
	switch bb + -64384 {
	case 0:
		goto nO
	case 1, 2, 3:
		goto nP
	case 4:
		goto nQ
	case 5:
		goto nR
	default:
	}
	switch bb + -64320 {
	case 0:
		goto nS
	case 1:
		goto nT
	default:
	}
	if bb == 64256 {
		bN = 63009
		goto ah
	}
nP:
	bN = bb + -1438
ah:
	xH = bN & 65535
nN:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(xH)
	xI = 1
	goto nK
nF:
	xz = ml + 4519
	goto nG
nH:
	fp = 3
	goto nI
nM:
	Ln = r | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Ln)
	mo = i(u(r) >> 15)
	if u(r+-178208) < 5762 {
		goto aS
	}
	if u(r+-177984) < 222 {
		goto aS
	}
	if u(r+-173824) < 4149 {
		goto aS
	}
	if u(r+-13312) < 6582 {
		goto aS
	}
	if 42710 < u(r+-131072) {
		goto nU
	}
aS:
	bb = mo | 64384
	goto br
nU:
	if u(r+-19968) < 20950 {
		goto nV
	}
	if 27 < u(r+-64014) {
		goto nW
	}
nV:
	bb = mo | 64320
	goto br
nW:
	bb = mo | 64448
	goto br
nR:
	bN = 48579
	goto ah
nQ:
	bN = 48578
	goto ah
nO:
	bN = 48577
	goto ah
nT:
	bN = 48576
	goto ah
nS:
	bN = 48575
	goto ah
nX:
	bd = aj
	goto G
bJ:
	xU = xP + -1
	if xU != 0 {
		dO = dO + 8
		xP = xU
		goto ee
	}
	goto nX
bK:
	bd = aj - xQ + xR
	goto G
bL:
	aw = ak | 768
	goto p
nb:
	mr = aA + -3
	goto nc
nY:
	Ac = Ab
	goto ng
nf:
	x1 = dQ + -1
	*I(p.Add(a, v(u(c))+60)) = x1
	x2 = dP + xZ
	*I(p.Add(a, v(u(c))+12)) = x2
	Ab = (nY ^ Aa) * 1099511628211
	if base.B2i32(dQ == 1) == 0 {
		dP = x2
		dQ = x1
		nY = Ab
		goto db
	}
	goto nY
nZ:
	Mq = i(*H(p.Add(a, base.MemoryEA(m, v(u(yl)), 0, 2))))
	Mr = *I(p.Add(a, v(u(c))+60))
	fw = Mq
	mU = Mr
	goto dd
n0:
	yH = cy + -1
	*I(p.Add(a, v(u(c))+60)) = yH
	*I(p.Add(a, v(u(c))+12)) = mT + 2048
	yJ = yC
	yK = be
	mV = yH
	goto ny
f:
	Mo = *I(p.Add(a, v(u(c))+8))
	yF = 1
	yG = Mo + yF
	*I(p.Add(a, v(u(c))+8)) = yG
	if u(yF) < u(yG) {
		Ae = d7
		goto da
	}
	Mp = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+20)) = Mp
	yL = 0
	yM = W
	yN = be + 512
	yO = X
	goto nz
n1:
	W = cy
	X = cy
	goto f
nj:
	if 4294967279 < u(dS) {
		goto n2
	}
	if u(fs) < u(ax+3) {
		W = al
		X = V
		goto f
	}
	my = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 1, 2))))
	if my&49344 != 32896 {
		W = al
		X = V
		goto f
	}
	x5 = ft << 12 & 61440
	mz = x5 | my<<6&4032
	if u(mz) < 2048 {
		W = al
		X = V
		goto f
	}
	x6 = mz | i(u(my)>>8)&63
	x7 = 3
	if u(mz) < 55296 {
		s = x6
		dT = x7
		goto aR
	}
	if 57344 <= u(x5) {
		s = x6
		dT = x7
		goto aR
	}
	W = al
	X = V
	goto f
n2:
	if u(fs) < u(ax+4) {
		W = al
		X = V
		goto f
	}
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if fu&-1061109512 != -2139062032 {
		W = al
		X = V
		goto f
	}
	x8 = 4
	x9 = fu<<(uint(x8)%32)&258048 | ft<<18&1835008
	if u(x9+-1114112) <= 4293918719 {
		W = al
		X = V
		goto f
	}
	s = i(u(fu)>>10)&4032 | i(u(fu)>>24)&63 | x9
	dT = x8
	goto aR
dc:
	L8 = *I(p.Add(a, base.MemoryEA(m, v(u(yn)), 20, 4)))
	yo = *I(p.Add(a, base.MemoryEA(m, v(u(L8+i(u(s)>>6)&32764)), 0, 4)))
	if yo != 0 {
		goto n3
	}
	if u(s+-55216) < 4294956112 {
		goto n4
	}
	yp = s + 21504
	yq = yp & 65535
	mO = base.I32_rem_u_s(yq, i(28))
	if mO != 0 {
		goto n5
	}
	yr = 0
n6:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = yr
	ys = 588
	yt = base.I32_div_u_s(yq, ys)
	*I(p.Add(a, v(u(c))+84)) = yt | 4352
	Ma = base.I32_div_u_s((yp-yt*ys)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = Ma + 4449
	yu = c + 8
	if mO != 0 {
		goto n7
	}
	fv = 2
n8:
	Mb = *I(p.Add(a, base.MemoryEA(m, v(u(yu)), 20, 4)))
	Mc = *I(p.Add(a, base.MemoryEA(m, v(u(Mb)), 20, 4)))
	mP = c + 84
	dV = c + 36
	yv = fv
n9:
	yw = *I(p.Add(a, base.MemoryEA(m, v(u(mP)), 0, 4)))
	yx = 6
	Md = *I(p.Add(a, base.MemoryEA(m, v(u(Mc+i(u(yw)>>(uint(yx)%32))&67108860)), 0, 4)))
	mQ = Md + yw&255<<1
	Me = i(*H(p.Add(a, base.MemoryEA(m, v(u(mQ)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dV+-4)), 0, 2))) = h(Me)
	Mf = i(*H(p.Add(a, base.MemoryEA(m, v(u(mQ)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dV+-2)), 0, 2))) = h(Mf)
	Mg = i(*H(p.Add(a, base.MemoryEA(m, v(u(mQ)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 2))) = h(Mg)
	yy = yv + -1
	if yy != 0 {
		mP = mP + 4
		dV = dV + yx
		yv = yy
		goto n9
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(yu)), 42, 2))) = h(fv)
	mS = fv + -1
oa:
	*I(p.Add(a, v(u(c))+60)) = mS
	*I(p.Add(a, v(u(c))+16)) = 3
	Ml = *I(p.Add(a, v(u(c))+8))
	yA = Ml << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + yA
	Mm = i(*H(p.Add(a, base.MemoryEA(m, v(u(xa+yA)), 0, 2))))
	fw = Mm
	mU = mS
	goto dd
E:
	if yb&1 == 0 {
		ym = cw
		goto ob
	}
	yl = Fn65415(m, c+8, s, c+84)
	a = m.M
	L0 = m.ExcPending
	if L0 != 0 {
		goto a
	}
	if yl != 0 {
		goto nZ
	}
	L5 = *I(p.Add(a, v(u(c))+28))
	ym = L5
ob:
	*I(p.Add(a, v(u(c))+52)) = s
	yn = ym
	goto dc
nl:
	cx = ye + yd
	goto nm
nn:
	mG = mD + (mE ^ -1)
	goto no
nq:
	bO = yg + yf
	goto nr
ns:
	mN = mJ + (mL ^ -1)
	goto nt
nu:
	yj = bO + 30
	yk = V
	goto nv
n3:
	*I(p.Add(a, v(u(c))+16)) = 768
	yB = yo + s&255<<1
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(yB)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = cy
	Mn = *I(p.Add(a, v(u(c))+8))
	mT = yB + Mn<<9
	*I(p.Add(a, v(u(c))+12)) = mT + 512
	yC = i(*H(p.Add(a, base.MemoryEA(m, v(u(mT)), 512, 2))))
	if yC != 0 {
		goto n0
	}
	yD = *I(p.Add(a, v(u(c))+20))
	yE = *I(p.Add(a, v(u(c))+24))
	if u(yD) < u(yE) {
		ax = yD
		al = cy
		fs = yE
		V = cy
		goto ni
	}
	goto n1
n4:
	if 6911 < u(s+-94208) {
		goto oc
	}
	Mh = s + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Mh)
	bf = 64256
bs:
	Mj = *I(p.Add(a, v(u(c))+56))
	Mk = *I(p.Add(a, base.MemoryEA(m, v(u(Mj)), 32, 4)))
	if Mk != 15995908 {
		yz = bf
		goto od
	}
	switch bf + -64384 {
	case 0:
		goto oe
	case 1, 2, 3:
		goto of
	case 4:
		goto og
	case 5:
		goto oh
	default:
	}
	switch bf + -64320 {
	case 0:
		goto oi
	case 1:
		goto oj
	default:
	}
	if bf == 64256 {
		bP = 63009
		goto ai
	}
of:
	bP = bf + -1438
ai:
	yz = bP & 65535
od:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(yz)
	mS = 1
	goto oa
n5:
	yr = mO + 4519
	goto n6
n7:
	fv = 3
	goto n8
oc:
	Mi = s | 32768
	*H(p.Add(a, v(u(c))+38)) = h(Mi)
	mR = i(u(s) >> 15)
	if u(s+-178208) < 5762 {
		goto aT
	}
	if u(s+-177984) < 222 {
		goto aT
	}
	if u(s+-173824) < 4149 {
		goto aT
	}
	if u(s+-13312) < 6582 {
		goto aT
	}
	if 42710 < u(s+-131072) {
		goto ok
	}
aT:
	bf = mR | 64384
	goto bs
ok:
	if u(s+-19968) < 20950 {
		goto ol
	}
	if 27 < u(s+-64014) {
		goto om
	}
ol:
	bf = mR | 64320
	goto bs
om:
	bf = mR | 64448
	goto bs
oh:
	bP = 48579
	goto ai
og:
	bP = 48578
	goto ai
oe:
	bP = 48577
	goto ai
oj:
	bP = 48576
	goto ai
oi:
	bP = 48575
	goto ai
nw:
	yI = 0
	goto nx
dB:
	mW = aA + -3
	goto dC
on:
	f1 = Ag
	goto bB
dE:
	yR = dX + -1
	*I(p.Add(a, v(u(c))+60)) = yR
	yS = dW + yP
	*I(p.Add(a, v(u(c))+12)) = yS
	Ag = (n1 ^ Af) * 1099511628211
	if base.B2i32(dX == 1) == 0 {
		dW = yS
		dX = yR
		n1 = Ag
		goto bC
	}
	goto on
oo:
	MX = i(*H(p.Add(a, base.MemoryEA(m, v(u(zb)), 0, 2))))
	MY = *I(p.Add(a, v(u(c))+60))
	fD = MX
	np = MY
	goto bE
op:
	zt = nn + -1
	*I(p.Add(a, v(u(c))+60)) = zt
	*I(p.Add(a, v(u(c))+12)) = no + 2048
	zv = zs
	zw = zt
	zx = bQ
	goto dW
dH:
	if 4294967279 < u(dZ) {
		goto oq
	}
	if u(fz) < u(ay+3) {
		y = K
		goto b
	}
	m2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 1, 2))))
	if m2&49344 != 32896 {
		y = K
		goto b
	}
	yV = fA << 12 & 61440
	m3 = yV | m2<<6&4032
	if u(m3) < 2048 {
		y = K
		goto b
	}
	yW = m3 | i(u(m2)>>8)&63
	yX = 3
	if u(m3) < 55296 {
		t = yW
		d0 = yX
		goto ar
	}
	if u(yV) < 57344 {
		y = K
		goto b
	}
	t = yW
	d0 = yX
	goto ar
oq:
	if u(fz) < u(ay+4) {
		y = K
		goto b
	}
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if fB&-1061109512 != -2139062032 {
		y = K
		goto b
	}
	yY = 4
	yZ = fB<<(uint(yY)%32)&258048 | fA<<18&1835008
	if u(yZ+-1114112) < 4293918720 {
		y = K
		goto b
	}
	t = i(u(fB)>>10)&4032 | i(u(fB)>>24)&63 | yZ
	d0 = yY
	goto ar
bD:
	MI = *I(p.Add(a, base.MemoryEA(m, v(u(zd)), 20, 4)))
	ze = *I(p.Add(a, base.MemoryEA(m, v(u(MI+i(u(t)>>6)&32764)), 0, 4)))
	if ze != 0 {
		goto or
	}
	if u(t+-55216) < 4294956112 {
		goto os
	}
	zf = t + 21504
	zg = zf & 65535
	ni = base.I32_rem_u_s(zg, i(28))
	if ni != 0 {
		goto ot
	}
	zh = 0
ou:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = zh
	zi = 588
	zj = base.I32_div_u_s(zg, zi)
	*I(p.Add(a, v(u(c))+84)) = zj | 4352
	MJ = base.I32_div_u_s((zf-zj*zi)&65535, i(28))
	*I(p.Add(a, v(u(c))+88)) = MJ + 4449
	zk = c + 8
	if ni != 0 {
		goto ov
	}
	fC = 2
ow:
	MK = *I(p.Add(a, base.MemoryEA(m, v(u(zk)), 20, 4)))
	ML = *I(p.Add(a, base.MemoryEA(m, v(u(MK)), 20, 4)))
	nj = c + 84
	d2 = c + 36
	zl = fC
ox:
	zm = *I(p.Add(a, base.MemoryEA(m, v(u(nj)), 0, 4)))
	zn = 6
	MM = *I(p.Add(a, base.MemoryEA(m, v(u(ML+i(u(zm)>>(uint(zn)%32))&67108860)), 0, 4)))
	nk = MM + zm&255<<1
	MN = i(*H(p.Add(a, base.MemoryEA(m, v(u(nk)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d2+-4)), 0, 2))) = h(MN)
	MO = i(*H(p.Add(a, base.MemoryEA(m, v(u(nk)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d2+-2)), 0, 2))) = h(MO)
	MP = i(*H(p.Add(a, base.MemoryEA(m, v(u(nk)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 2))) = h(MP)
	zo = zl + -1
	if zo != 0 {
		nj = nj + 4
		d2 = d2 + zn
		zl = zo
		goto ox
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(zk)), 42, 2))) = h(fC)
	nm = fC + -1
oy:
	*I(p.Add(a, v(u(c))+60)) = nm
	*I(p.Add(a, v(u(c))+16)) = 3
	MU = *I(p.Add(a, v(u(c))+8))
	zq = MU << 1
	*I(p.Add(a, v(u(c))+12)) = c + 38 + zq
	MV = i(*H(p.Add(a, base.MemoryEA(m, v(u(n5+zq)), 0, 2))))
	fD = MV
	np = nm
	goto bE
n:
	if y1&1 == 0 {
		zc = cA
		goto oz
	}
	zb = Fn65415(m, c+8, t, c+84)
	a = m.M
	MG = m.ExcPending
	if MG != 0 {
		goto a
	}
	if zb != 0 {
		goto oo
	}
	MH = *I(p.Add(a, v(u(c))+28))
	zc = MH
oz:
	*I(p.Add(a, v(u(c))+52)) = t
	zd = zc
	goto bD
dJ:
	cB = y4 + y3
	goto dK
dL:
	na = m7 + (m8 ^ -1)
	goto dM
dO:
	bR = y6 + y5
	goto dP
dQ:
	nh = nd + (nf ^ -1)
	goto dR
dS:
	y9 = yT
	za = bR + 30
	goto dT
or:
	*I(p.Add(a, v(u(c))+16)) = 768
	zr = ze + t&255<<1
	nn = i(*H(p.Add(a, base.MemoryEA(m, v(u(zr)), 0, 2))))
	*I(p.Add(a, v(u(c))+60)) = nn
	MW = *I(p.Add(a, v(u(c))+8))
	no = zr + MW<<9
	*I(p.Add(a, v(u(c))+12)) = no + 512
	zs = i(*H(p.Add(a, base.MemoryEA(m, v(u(no)), 512, 2))))
	if zs == 0 {
		yT = nn
		goto dG
	}
	goto op
os:
	if 6911 < u(t+-94208) {
		goto oA
	}
	MQ = t + 4096 | 32768
	*H(p.Add(a, v(u(c))+38)) = h(MQ)
	bg = 64256
bt:
	MS = *I(p.Add(a, v(u(c))+56))
	MT = *I(p.Add(a, base.MemoryEA(m, v(u(MS)), 32, 4)))
	if MT != 15995908 {
		zp = bg
		goto oB
	}
	switch bg + -64384 {
	case 0:
		goto oC
	case 1, 2, 3:
		goto oD
	case 4:
		goto oE
	case 5:
		goto oF
	default:
	}
	switch bg + -64320 {
	case 0:
		goto oG
	case 1:
		goto oH
	default:
	}
	if bg == 64256 {
		bS = 63009
		goto aj
	}
oD:
	bS = bg + -1438
aj:
	zp = bS & 65535
oB:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+34)) = 131104
	*H(p.Add(a, v(u(c))+32)) = h(zp)
	nm = 1
	goto oy
ot:
	zh = ni + 4519
	goto ou
ov:
	fC = 3
	goto ow
oA:
	MR = t | 32768
	*H(p.Add(a, v(u(c))+38)) = h(MR)
	nl = i(u(t) >> 15)
	if u(t+-178208) < 5762 {
		goto aU
	}
	if u(t+-177984) < 222 {
		goto aU
	}
	if u(t+-173824) < 4149 {
		goto aU
	}
	if u(t+-13312) < 6582 {
		goto aU
	}
	if 42710 < u(t+-131072) {
		goto oI
	}
aU:
	bg = nl | 64384
	goto bt
oI:
	if u(t+-19968) < 20950 {
		goto oJ
	}
	if 27 < u(t+-64014) {
		goto oK
	}
oJ:
	bg = nl | 64320
	goto bt
oK:
	bg = nl | 64448
	goto bt
oF:
	bS = 48579
	goto aj
oE:
	bS = 48578
	goto aj
oC:
	bS = 48577
	goto aj
oH:
	bS = 48576
	goto aj
oG:
	bS = 48575
	goto aj
dU:
	zu = 0
	goto dV
}
